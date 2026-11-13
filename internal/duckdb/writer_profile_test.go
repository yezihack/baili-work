package duckdb

import (
	"database/sql"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

// GetProfileZH 只用 database/sql 与标准 SQL，不依赖 CGO，
// 因此用 SQLite 内存库就能验证它的查询与 NULL 处理，测试文件无需 duckdb build tag。
func openProfileTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("打开内存 SQLite 失败: %v", err)
	}
	// :memory: 是每连接独立的，固定单连接避免连接池换连接后表消失。
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Exec(`
		CREATE TABLE repo_profiles (
			repo              VARCHAR PRIMARY KEY,
			repo_url          VARCHAR NOT NULL DEFAULT '',
			description_zh    VARCHAR,
			problem_solved_zh VARCHAR,
			profile_updated_at DATE
		)`); err != nil {
		t.Fatalf("建表失败: %v", err)
	}
	return db
}

func TestGetProfileZH(t *testing.T) {
	conn := openProfileTestDB(t)

	// 空连接与不存在的仓库都应安静地返回 ok=false。
	if _, _, ok, err := GetProfileZH(nil, "a/b"); err != nil || ok {
		t.Fatalf("空连接应返回 ok=false: ok=%v err=%v", ok, err)
	}
	if _, _, ok, err := GetProfileZH(conn, "missing/repo"); err != nil || ok {
		t.Fatalf("不存在的仓库应返回 ok=false: ok=%v err=%v", ok, err)
	}

	if _, err := conn.Exec(`
		INSERT INTO repo_profiles(repo, description_zh, problem_solved_zh) VALUES
			('a/b', '中文简介', '解决了什么'),
			('c/d', NULL, NULL),
			('e/f', '', '只有问题')`); err != nil {
		t.Fatalf("插入测试数据失败: %v", err)
	}

	desc, problem, ok, err := GetProfileZH(conn, "a/b")
	if err != nil || !ok || desc != "中文简介" || problem != "解决了什么" {
		t.Fatalf("读取解读失败: desc=%q problem=%q ok=%v err=%v", desc, problem, ok, err)
	}

	// 两列为 NULL 时视为没有解读，且不能把 NULL 扫成报错。
	desc, problem, ok, err = GetProfileZH(conn, "c/d")
	if err != nil || ok || desc != "" || problem != "" {
		t.Fatalf("NULL 应降级为空串并返回 ok=false: desc=%q problem=%q ok=%v err=%v", desc, problem, ok, err)
	}

	// 只有一列有值也算命中，另一列保持空串（调用方按列补空即可）。
	desc, problem, ok, err = GetProfileZH(conn, "e/f")
	if err != nil || !ok || desc != "" || problem != "只有问题" {
		t.Fatalf("单列解读读取失败: desc=%q problem=%q ok=%v err=%v", desc, problem, ok, err)
	}
}

// TestBackfillProfiles 验证「只补空、不覆盖」的合并语义与新建画像兜底。
// 回填是历史 JSON 副本迁入 repo_profiles 的唯一入口，绝不能把数据库已有解读覆盖掉。
func TestBackfillProfiles(t *testing.T) {
	conn := openProfileTestDB(t)

	if _, err := BackfillProfiles(nil, []ProfileZH{{Repo: "a/b"}}, time.Now()); err == nil {
		t.Fatal("空连接应返回错误")
	}
	if _, err := BackfillProfiles(conn, nil, time.Now()); err != nil {
		t.Fatalf("空批次不应报错: %v", err)
	}

	if _, err := conn.Exec(`
		INSERT INTO repo_profiles(repo, description_zh, problem_solved_zh) VALUES
			('has/both', '库里的简介', '库里的问题'),
			('has/empty', NULL, NULL),
			('has/one', '', '库里的问题')`); err != nil {
		t.Fatalf("插入测试数据失败: %v", err)
	}

	rows := []ProfileZH{
		{Repo: "has/both", DescriptionZH: "文件里的简介", ProblemSolvedZH: "文件里的问题"},
		{Repo: "has/empty", DescriptionZH: "文件里的简介", ProblemSolvedZH: "文件里的问题"},
		{Repo: "has/one", DescriptionZH: "文件里的简介", ProblemSolvedZH: "文件里的问题"},
		{Repo: "brand/new", DescriptionZH: "新仓库简介", ProblemSolvedZH: "新仓库问题"},
		{Repo: "  ", DescriptionZH: "无仓库名", ProblemSolvedZH: "应跳过"},
		{Repo: "no/interpretation"},
	}
	stats, err := BackfillProfiles(conn, rows, time.Now())
	if err != nil {
		t.Fatalf("回填失败: %v", err)
	}
	if stats.Inserted != 1 || stats.Filled != 2 || stats.Skipped != 1 {
		t.Fatalf("回填统计不符: %+v", stats)
	}

	check := func(repo, wantDesc, wantProblem string) {
		t.Helper()
		var desc, problem string
		if err := conn.QueryRow(`
			SELECT COALESCE(description_zh, ''), COALESCE(problem_solved_zh, '')
			FROM repo_profiles WHERE repo = ?`, repo).Scan(&desc, &problem); err != nil {
			t.Fatalf("查询 %s 失败: %v", repo, err)
		}
		if desc != wantDesc || problem != wantProblem {
			t.Errorf("%s 解读不符: desc=%q problem=%q", repo, desc, problem)
		}
	}
	check("has/both", "库里的简介", "库里的问题")
	check("has/empty", "文件里的简介", "文件里的问题")
	check("has/one", "文件里的简介", "库里的问题")
	check("brand/new", "新仓库简介", "新仓库问题")

	var url string
	if err := conn.QueryRow(`SELECT repo_url FROM repo_profiles WHERE repo = 'brand/new'`).Scan(&url); err != nil {
		t.Fatalf("新建画像缺少兜底 URL: %v", err)
	}
	if url != "https://github.com/brand/new" {
		t.Errorf("兜底 URL 不符: %q", url)
	}

	// 再跑一次应完全幂等：全部命中 Skipped，不重复插入也不改动内容。
	again, err := BackfillProfiles(conn, rows, time.Now())
	if err != nil {
		t.Fatalf("重复回填失败: %v", err)
	}
	if again.Inserted != 0 || again.Filled != 0 || again.Skipped != 4 {
		t.Fatalf("重复回填统计不符: %+v", again)
	}
	check("has/both", "库里的简介", "库里的问题")
}

// TestSetProfileZHUpsert 新仓库自动建画像、再次生成解读时覆盖旧值。
// 中文解读只在这里持久化，维度表缺行不能成为丢解读的理由。
func TestSetProfileZHUpsert(t *testing.T) {
	conn := openProfileTestDB(t)
	now := time.Now()

	if err := SetProfileZH(nil, "a/b", "简介", "问题", now); err == nil {
		t.Error("空连接应返回错误")
	}
	if err := SetProfileZH(conn, "  ", "简介", "问题", now); err == nil {
		t.Error("空仓库名应返回错误")
	}

	// 库里没有该 repo：应新建一行并带上兜底 URL。
	if err := SetProfileZH(conn, "brand/new", "第一次简介", "第一次问题", now); err != nil {
		t.Fatalf("新仓库写入解读失败: %v", err)
	}
	var url, desc, problem string
	if err := conn.QueryRow(`
		SELECT repo_url, COALESCE(description_zh, ''), COALESCE(problem_solved_zh, '')
		FROM repo_profiles WHERE repo = 'brand/new'`).Scan(&url, &desc, &problem); err != nil {
		t.Fatalf("查询新建画像失败: %v", err)
	}
	if url != "https://github.com/brand/new" || desc != "第一次简介" || problem != "第一次问题" {
		t.Errorf("新建画像内容不符: url=%q desc=%q problem=%q", url, desc, problem)
	}

	// 重新生成解读必须覆盖旧值（与回填的「只补空」语义相反）。
	if err := SetProfileZH(conn, "brand/new", "第二次简介", "第二次问题", now); err != nil {
		t.Fatalf("覆盖解读失败: %v", err)
	}
	if err := conn.QueryRow(`
		SELECT COALESCE(description_zh, ''), COALESCE(problem_solved_zh, '')
		FROM repo_profiles WHERE repo = 'brand/new'`).Scan(&desc, &problem); err != nil {
		t.Fatalf("查询覆盖结果失败: %v", err)
	}
	if desc != "第二次简介" || problem != "第二次问题" {
		t.Errorf("解读未被覆盖: desc=%q problem=%q", desc, problem)
	}
	var count int
	_ = conn.QueryRow(`SELECT COUNT(*) FROM repo_profiles WHERE repo = 'brand/new'`).Scan(&count)
	if count != 1 {
		t.Errorf("重复写入不应新增行，实际 %d 行", count)
	}
}

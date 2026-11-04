//go:build duckdb

package trendshift

import (
	"testing"
	"time"

	"workbench/internal/duckdb"
)

// TestLoadFromDuckDBInMemory 用内存 DuckDB 验证「DuckDB → 内存 Snapshot」重建，
// 含历史上下文（is_new / prev_rank / rank_change / times_listed）。
// 需要 CGO 构建（go test -tags duckdb）才能运行；默认构建跳过本文件。
func TestLoadFromDuckDBInMemory(t *testing.T) {
	db, err := duckdb.Open(":memory:")
	if err != nil {
		t.Fatalf("打开内存 DuckDB 失败: %v", err)
	}
	defer db.Close()

	conn := db.Conn()
	if conn == nil {
		t.Fatal("conn 为空")
	}
	if err := duckdb.InitSchema(conn); err != nil {
		t.Fatalf("InitSchema 失败: %v", err)
	}

	insert := `
	INSERT INTO snapshots (source, snapshot_date, rank, repo, repo_url, stars, score, language, description) VALUES
	('daily', '2026-09-23', 1, 'a/b', 'https://github.com/a/b', 100, 50, 'Go', 'old'),
	('daily', '2026-10-31', 1, 'a/b', 'https://github.com/a/b', 200, 90, 'Go', 'new'),
	('daily', '2026-10-31', 2, 'c/d', 'https://github.com/c/d', 50, 30, 'Rust', 'fresh');`
	if _, err := conn.Exec(insert); err != nil {
		t.Fatalf("插入 fixture 失败: %v", err)
	}

	s := &Service{duckdbDB: db}
	snap, err := s.loadFromDuckDB()
	if err != nil {
		t.Fatalf("loadFromDuckDB 失败: %v", err)
	}
	if len(snap.Boards) != 1 {
		t.Fatalf("期望 1 个榜单，实际 %d", len(snap.Boards))
	}
	b := snap.Boards[0]
	if b.Source != "daily" || b.Label != "今日榜" {
		t.Fatalf("榜单元数据错误: %+v", b)
	}
	if b.LatestDate != "2026-10-31" || b.SnapshotDays != 2 || !b.HasHistory {
		t.Fatalf("榜单日期/历史错误: %+v", b)
	}
	if len(b.Items) != 2 {
		t.Fatalf("期望 2 条（最新一天），实际 %d", len(b.Items))
	}
	if snap.Overall.SnapshotDays != 2 || snap.Overall.DistinctRepos != 2 {
		t.Fatalf("全局概况错误: %+v", snap.Overall)
	}

	byRepo := map[string]Item{}
	for _, it := range b.Items {
		byRepo[it.Repo] = it
	}
	ab, ok := byRepo["a/b"]
	if !ok {
		t.Fatal("缺少 a/b")
	}
	if ab.IsNew {
		t.Error("a/b 应不是首次上榜 (times_listed=2)")
	}
	if ab.PrevRank != 1 {
		t.Errorf("a/b prev_rank 期望 1，实际 %d", ab.PrevRank)
	}
	if ab.RankChange != 0 {
		t.Errorf("a/b rank_change 期望 0，实际 %d", ab.RankChange)
	}
	if ab.TimesListed != 2 {
		t.Errorf("a/b times_listed 期望 2，实际 %d", ab.TimesListed)
	}

	cd, ok := byRepo["c/d"]
	if !ok {
		t.Fatal("缺少 c/d")
	}
	if !cd.IsNew {
		t.Error("c/d 应为首次上榜")
	}
	if cd.PrevRank != 0 {
		t.Errorf("c/d prev_rank 期望 0，实际 %d", cd.PrevRank)
	}
	if cd.TimesListed != 1 {
		t.Errorf("c/d times_listed 期望 1，实际 %d", cd.TimesListed)
	}
}

// TestLoadFromDuckDBHistoricalDateIsNew 锁定「查历史日期时 is_new 的语义」：
// e/f 首次上榜于 2026-09-23（历史日），之后又在 2026-10-31 出现过。
// 由于 hist CTE 带 snapshot_date <= D 约束，查 09-23 时 times_listed 应为 1、
// is_new 应为 true；若去掉该约束就会误判为 false（Python 原版 list_view 的缺陷）。
func TestLoadFromDuckDBHistoricalDateIsNew(t *testing.T) {
	db, err := duckdb.Open(":memory:")
	if err != nil {
		t.Fatalf("打开内存 DuckDB 失败: %v", err)
	}
	defer db.Close()
	conn := db.Conn()
	if conn == nil {
		t.Fatal("conn 为空")
	}
	if err := duckdb.InitSchema(conn); err != nil {
		t.Fatalf("InitSchema 失败: %v", err)
	}
	if _, err := conn.Exec(`
		INSERT INTO snapshots (source, snapshot_date, rank, repo, repo_url) VALUES
		('daily', '2026-09-23', 1, 'e/f', 'https://github.com/e/f'),
		('daily', '2026-10-31', 1, 'e/f', 'https://github.com/e/f'),
		('daily', '2026-10-31', 2, 'g/h', 'https://github.com/g/h');`); err != nil {
		t.Fatalf("插入 fixture 失败: %v", err)
	}

	s := &Service{duckdbDB: db}
	// 直接按历史日期查（绕过 loadFromDuckDB 的「取最新一天」逻辑）
	items, err := s.queryBoard(conn, "daily", time.Date(2026, 9, 23, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("queryBoard 失败: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("期望 1 条，实际 %d", len(items))
	}
	it := items[0]
	if it.Repo != "e/f" {
		t.Fatalf("仓库不对: %s", it.Repo)
	}
	if !it.IsNew {
		t.Error("e/f 在 2026-09-23 应为首次上榜")
	}
	if it.TimesListed != 1 {
		t.Errorf("e/f times_listed 期望 1（截至该日），实际 %d", it.TimesListed)
	}
	if it.PrevRank != 0 {
		t.Errorf("e/f prev_rank 期望 0，实际 %d", it.PrevRank)
	}
	if it.FirstSeenAt != "2026-09-23" {
		t.Errorf("e/f first_seen_date 期望 2026-09-23，实际 %q", it.FirstSeenAt)
	}
}

// TestCalendarFromDuckDB 验证日历查询返回全部历史日期（升序）。
func TestCalendarFromDuckDB(t *testing.T) {
	db, err := duckdb.Open(":memory:")
	if err != nil {
		t.Fatalf("打开内存 DuckDB 失败: %v", err)
	}
	defer db.Close()
	conn := db.Conn()
	if conn == nil {
		t.Fatal("conn 为空")
	}
	if err := duckdb.InitSchema(conn); err != nil {
		t.Fatalf("InitSchema 失败: %v", err)
	}
	if _, err := conn.Exec(
		`INSERT INTO snapshots (source, snapshot_date, rank, repo, repo_url) VALUES
		 ('daily', '2026-09-23', 1, 'a/b', 'https://github.com/a/b'),
		 ('daily', '2026-10-31', 1, 'a/b', 'https://github.com/a/b');`); err != nil {
		t.Fatalf("插入失败: %v", err)
	}
	s := &Service{duckdbDB: db}
	days, err := s.Calendar("daily")
	if err != nil {
		t.Fatalf("Calendar 失败: %v", err)
	}
	want := []string{"2026-09-23", "2026-10-31"}
	if len(days) != len(want) {
		t.Fatalf("期望 %v，实际 %v", want, days)
	}
	for i := range want {
		if days[i] != want[i] {
			t.Fatalf("期望 %v，实际 %v", want, days)
		}
	}
}

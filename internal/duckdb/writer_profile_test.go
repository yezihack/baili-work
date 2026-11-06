package duckdb

import (
	"database/sql"
	"testing"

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
			description_zh    VARCHAR,
			problem_solved_zh VARCHAR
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

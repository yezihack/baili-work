//go:build duckdb

package trendshift

import (
	"path/filepath"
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

// newCalendarFixtureDB 建一个跨两个日期、两个榜单的库，供日历/历史查询测试复用。
// 历史日的 a/b 故意把 repo_url 留空，用来验证历史直查也走 normalizeItems 的兜底。
func newCalendarFixtureDB(t *testing.T) *duckdb.DB {
	t.Helper()
	db, err := duckdb.Open(":memory:")
	if err != nil {
		t.Fatalf("打开内存 DuckDB 失败: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	conn := db.Conn()
	if conn == nil {
		t.Fatal("conn 为空")
	}
	if err := duckdb.InitSchema(conn); err != nil {
		t.Fatalf("InitSchema 失败: %v", err)
	}
	if _, err := conn.Exec(`
		INSERT INTO snapshots (source, snapshot_date, rank, repo, repo_url, stars, score, language, description) VALUES
		('daily',  '2026-09-23', 1, 'a/b', '',                          100, 50, 'Go',   'old'),
		('daily',  '2026-10-31', 1, 'a/b', 'https://github.com/a/b',   200, 90, 'Go',   'new'),
		('daily',  '2026-10-31', 2, 'c/d', 'https://github.com/c/d',    50, 30, 'Rust', 'fresh'),
		('weekly', '2026-10-31', 1, 'w/x', 'https://github.com/w/x',    10,  5, 'Go',   'weekly');`); err != nil {
		t.Fatalf("插入 fixture 失败: %v", err)
	}
	return db
}

// TestCalendarDaysFromDuckDB 日历应按榜单分组返回日期与当天条数（升序）。
func TestCalendarDaysFromDuckDB(t *testing.T) {
	s := New(filepath.Join(t.TempDir(), "nope.json"), newCalendarFixtureDB(t))

	days, err := s.CalendarDays("daily")
	if err != nil {
		t.Fatalf("CalendarDays 失败: %v", err)
	}
	want := []CalendarDay{{Date: "2026-09-23", Count: 1}, {Date: "2026-10-31", Count: 2}}
	if len(days) != len(want) {
		t.Fatalf("期望 %v，实际 %v", want, days)
	}
	for i := range want {
		if days[i] != want[i] {
			t.Fatalf("期望 %v，实际 %v", want, days)
		}
	}

	weekly, err := s.CalendarDays("weekly")
	if err != nil {
		t.Fatalf("CalendarDays(weekly) 失败: %v", err)
	}
	if len(weekly) != 1 || weekly[0].Date != "2026-10-31" || weekly[0].Count != 1 {
		t.Fatalf("日历必须按榜单过滤，实际 %v", weekly)
	}
}

// TestListHistoricalDateFromDuckDB 前端点选历史日期时，List 应直查该日快照，
// 且产出与「最新一天」同构的 Item（含 URL 兜底 / times_listed / is_new）。
func TestListHistoricalDateFromDuckDB(t *testing.T) {
	s := New(filepath.Join(t.TempDir(), "nope.json"), newCalendarFixtureDB(t))

	res, err := s.List(ListOptions{Source: "daily", Date: "2026-09-23"})
	if err != nil {
		t.Fatalf("查历史日期失败: %v", err)
	}
	if res.Date != "2026-09-23" || !res.IsHistorical {
		t.Fatalf("日期/历史标记错误: date=%q historical=%v", res.Date, res.IsHistorical)
	}
	if res.LatestDate != "2026-10-31" {
		t.Fatalf("latest_date 应始终是最新一天，实际 %q", res.LatestDate)
	}
	if res.Total != 1 {
		t.Fatalf("历史日应有 1 条，实际 %d", res.Total)
	}
	it := res.Items[0]
	if it.Repo != "a/b" {
		t.Fatalf("仓库不对: %s", it.Repo)
	}
	if it.RepoURL != "https://github.com/a/b" {
		t.Errorf("历史直查也应补 repo_url，实际 %q", it.RepoURL)
	}
	if it.TimesListed != 1 || !it.IsNew {
		t.Errorf("历史日上下文错误: times_listed=%d is_new=%v", it.TimesListed, it.IsNew)
	}
	if it.Stars != 100 {
		t.Errorf("应取历史日的数据（stars=100），实际 %d", it.Stars)
	}

	// 显式传最新日期仍走内存模型，不应被标记为历史
	latest, err := s.List(ListOptions{Source: "daily", Date: "2026-10-31"})
	if err != nil {
		t.Fatalf("查最新一天失败: %v", err)
	}
	if latest.IsHistorical || latest.Total != 2 {
		t.Fatalf("最新一天结果错误: historical=%v total=%d", latest.IsHistorical, latest.Total)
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

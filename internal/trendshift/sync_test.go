package trendshift

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"

	"workbench/internal/collector"
)

// TestToSnapshotRowsNullSemantics 验证空值转 NULL 而非空串。
//
// 这是必须的：DuckDB 对空串转 DATE/TIMESTAMP 会直接报
// 「invalid date field format: ""」，空串会让整批写入失败。
func TestToSnapshotRowsNullSemantics(t *testing.T) {
	recs := []collector.RepoRecord{{
		Source:       "daily",
		SnapshotDate: "2026-11-04",
		Rank:         1,
		Repo:         "a/b",
		RepoURL:      "https://github.com/a/b",
		// 以下全部为空
		Language:         "",
		Description:      "",
		RepoCreatedAt:    "",
		PeriodLabel:      "",
		LicenseName:      "",
		CapturedAt:       "",
		Tags:             nil,
		MentionPlatforms: nil,
	}}
	rows := toSnapshotRows(recs)
	if len(rows) != 1 {
		t.Fatalf("期望 1 行，实际 %d", len(rows))
	}
	r := rows[0]
	if r.Language != nil || r.Description != nil || r.RepoCreatedAt != nil ||
		r.PeriodLabel != nil || r.LicenseName != nil || r.CapturedAt != nil {
		t.Errorf("空字符串字段应转成 NULL，实际 %+v", r)
	}
	// 切片字段写空数组而非 NULL（与 Python 版 v or [] 一致）
	if r.Tags == nil || len(r.Tags) != 0 {
		t.Errorf("tags 应为空数组，实际 %v", r.Tags)
	}
	if r.MentionPlatforms == nil || len(r.MentionPlatforms) != 0 {
		t.Errorf("mention_platforms 应为空数组，实际 %v", r.MentionPlatforms)
	}
	// 必填字段不能为 NULL
	if r.Source != "daily" || r.SnapshotDate != "2026-11-04" || r.Repo != "a/b" {
		t.Errorf("必填字段异常: %+v", r)
	}
}

// TestToSnapshotRowsKeepsValues 验证有值字段被正确保留。
func TestToSnapshotRowsKeepsValues(t *testing.T) {
	score := int64(982)
	stars := int64(1441)
	recs := []collector.RepoRecord{{
		Source:        "daily",
		SnapshotDate:  "2026-11-04",
		Rank:          3,
		Repo:          "x/y",
		RepoURL:       "https://github.com/x/y",
		Score:         &score,
		Stars:         &stars,
		Language:      "Rust",
		Description:   "desc",
		RepoCreatedAt: "2026-07-08T06:17:59Z",
		PeriodLabel:   "2026-11-04",
		Tags:          []string{"ai-agent", "cli"},
		CapturedAt:    "2026-11-04 10:00:00",
	}}
	r := toSnapshotRows(recs)[0]
	if r.Score == nil || *r.Score != 982 {
		t.Errorf("score 应为 982，实际 %v", r.Score)
	}
	if r.Stars == nil || *r.Stars != 1441 {
		t.Errorf("stars 应为 1441，实际 %v", r.Stars)
	}
	if r.Language == nil || *r.Language != "Rust" {
		t.Errorf("language 应为 Rust，实际 %v", r.Language)
	}
	if r.PeriodLabel == nil || *r.PeriodLabel != "2026-11-04" {
		t.Errorf("period_label 应为 2026-11-04，实际 %v", r.PeriodLabel)
	}
	if len(r.Tags) != 2 || r.Tags[0] != "ai-agent" {
		t.Errorf("tags 应为 [ai-agent cli]，实际 %v", r.Tags)
	}
}

// TestSnapshotDateFormat 验证快照日期为 YYYY-MM-DD。
func TestSnapshotDateFormat(t *testing.T) {
	d := snapshotDate()
	if len(d) != 10 || d[4] != '-' || d[7] != '-' {
		t.Errorf("快照日期格式应为 YYYY-MM-DD，实际 %q", d)
	}
}

// TestBuildItemsWithHistory 验证 JSON 降级模式的历史上下文推导。
//
// 这是无 DuckDB 构建下「是否首次上榜 / 名次变化」的唯一来源，
// 语义必须与 DuckDB 读层一致。
func TestBuildItemsWithHistory(t *testing.T) {
	prev := map[string]Item{
		"a/b": {Repo: "a/b", Rank: 5, TimesListed: 3, FirstSeenAt: "2026-10-30", LastSeenAt: "2026-11-03"},
	}
	recs := []collector.RepoRecord{
		{Source: "daily", Rank: 2, Repo: "a/b", RepoURL: "https://github.com/a/b", Stars: int64Ptr(100)},
		{Source: "daily", Rank: 1, Repo: "c/d", RepoURL: "https://github.com/c/d"},
	}
	items := buildItemsWithHistory(recs, prev, "2026-11-04")
	if len(items) != 2 {
		t.Fatalf("期望 2 条，实际 %d", len(items))
	}

	// a/b 上一期在榜 → 非新上榜，名次变化 = 5-2 = 3（上升）
	ab := items[0]
	if ab.IsNew {
		t.Error("a/b 上一期在榜，不应判为新上榜")
	}
	if ab.PrevRank != 5 {
		t.Errorf("a/b prev_rank 期望 5，实际 %d", ab.PrevRank)
	}
	if !ab.HasPrevRank {
		t.Error("a/b 应有上期名次")
	}
	if ab.RankChange != 3 {
		t.Errorf("a/b rank_change 期望 3（5→2 名次上升），实际 %d", ab.RankChange)
	}
	if ab.TimesListed != 4 {
		t.Errorf("a/b times_listed 期望 4（3+1），实际 %d", ab.TimesListed)
	}
	if ab.FirstSeenAt != "2026-10-30" {
		t.Errorf("a/b first_seen_at 应沿用上一期的 2026-10-30，实际 %s", ab.FirstSeenAt)
	}

	// c/d 上一期不在榜 → 新上榜
	cd := items[1]
	if !cd.IsNew {
		t.Error("c/d 上一期不在榜，应判为新上榜")
	}
	if cd.PrevRank != 0 || cd.HasPrevRank {
		t.Error("c/d 不应有上期名次")
	}
	if cd.RankChange != 0 {
		t.Errorf("c/d rank_change 期望 0，实际 %d", cd.RankChange)
	}
	if cd.FirstSeenAt != "2026-11-04" {
		t.Errorf("c/d first_seen_at 期望 2026-11-04，实际 %s", cd.FirstSeenAt)
	}
	if cd.TimesListed != 1 {
		t.Errorf("c/d times_listed 期望 1，实际 %d", cd.TimesListed)
	}
}

// int64Ptr 返回指向 v 的指针。
func int64Ptr(v int64) *int64 { return &v }

// TestSyncWithoutDuckDB 未连接 DuckDB 时应返回明确错误。
//
// 该场景是「默认构建（无 -tags duckdb）」——采集能抓但没地方写，
// 必须给出可理解的错误，而不是静默失败。
//
// 注意：Update 层会自动降级到 JSON 模式，所以只有直接调 Sync 才应报错。
func TestSyncWithoutDuckDB(t *testing.T) {
	s := &Service{byID: map[string]*Board{}}
	_, err := s.Sync(nil, nil)
	if err == nil {
		t.Fatal("未连接 DuckDB 时 Sync 应返回错误")
	}
	if !contains(err.Error(), "DuckDB") {
		t.Errorf("错误信息应提到 DuckDB，实际 %q", err.Error())
	}
}

// TestUpdateWithoutDuckDB 无 DuckDB 时 Update 应走 JSON 降级模式而非直接失败。
//
// 这是默认构建（无 CGO）下「更新数据」仍可用的关键保证。
// 用注入的假采集器，不依赖网络。
func TestUpdateWithoutDuckDB(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "snap.json")
	// 一个最小的旧快照，供历史上下文推导使用
	content := `{
  "schema_version": 1, "generated_at": "2026-11-03 10:00:00",
  "overall": {"total_snapshots": 1, "distinct_repos": 1, "snapshot_days": 1,
    "profiles": 0, "profiles_with_zh": 0, "latest_date": "2026-11-03",
    "oldest_date": "2026-11-03", "has_history": false},
  "source_order": ["daily"],
  "boards": [{
    "source": "daily", "label": "今日榜", "url": "https://trendshift.io/",
    "latest_date": "2026-11-03", "oldest_date": "2026-11-03",
    "snapshot_days": 1, "stale_days": 0, "is_stale": false,
    "has_history": false, "count": 1,
    "items": [{"rank": 1, "repo": "a/b", "repo_url": "https://github.com/a/b",
      "stars": 10, "is_new": true, "times_listed": 1}]
  }]
}`
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatalf("写临时快照失败: %v", err)
	}

	s := New(p, nil)
	s.fetcher = fakeFetcher()

	res := s.UpdateWithProgress(context.Background(), nil)
	if !res.Success {
		t.Fatalf("无 DuckDB 时应降级为 JSON 模式并成功，实际失败：%s", res.Error)
	}
	if !strings.Contains(res.Output, "JSON") {
		t.Errorf("输出摘要应说明走了 JSON 模式，实际 %q", res.Output)
	}

	// 降级后内存模型应已更新为新抓到的数据
	res2, err := s.List(ListOptions{Source: "daily"})
	if err != nil {
		t.Fatalf("List 失败: %v", err)
	}
	if res2.Total != 2 {
		t.Fatalf("期望 2 条，实际 %d", res2.Total)
	}
	// a/b 上一期在榜 → 非新上榜
	for _, it := range res2.Items {
		if it.Repo == "a/b" {
			if it.IsNew {
				t.Error("a/b 上一期在榜，不应判为新上榜")
			}
			if it.PrevRank != 1 {
				t.Errorf("a/b prev_rank 期望 1，实际 %d", it.PrevRank)
			}
		}
	}

	// 导出的 JSON 应存在且能被重新读回
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("JSON 快照未导出: %v", err)
	}
	s2 := New(p, nil)
	if err := s2.Err(); err != nil {
		t.Fatalf("导出的快照无法读回: %v", err)
	}
}

// TestSyncJSONMetaFields 验证 JSON 降级模式的元数据完整。
//
// 回归测试：早期版本没有填 Overall，导致前端「数据截至」显示为空、
// 「已积累 N 天快照」永远显示 1 天。
func TestSyncJSONMetaFields(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "snap.json")

	s := New(p, nil)
	s.fetcher = fakeFetcher()

	res, err := s.SyncJSON(context.Background(), nil)
	if err != nil {
		t.Fatalf("SyncJSON 失败: %v", err)
	}
	if res.Total != 2 {
		t.Errorf("期望采集 2 条，实际 %d", res.Total)
	}

	ov := s.Meta()
	if ov.LatestDate == "" {
		t.Error("Overall.LatestDate 不应为空（前端「数据截至」依赖它）")
	}
	if ov.OldestDate == "" {
		t.Error("Overall.OldestDate 不应为空")
	}
	if ov.SnapshotDays != 1 {
		t.Errorf("首次采集 SnapshotDays 期望 1，实际 %d", ov.SnapshotDays)
	}
	if ov.TotalRows != 2 {
		t.Errorf("TotalRows 期望 2，实际 %d", ov.TotalRows)
	}
	if ov.TotalRepos != 2 {
		t.Errorf("TotalRepos 期望 2，实际 %d", ov.TotalRepos)
	}
	if ov.HasHistory {
		t.Error("首次采集不应有历史")
	}
	// 各榜的元数据也要完整
	s.mu.RLock()
	for _, b := range s.snap.Boards {
		if b.LatestDate == "" || b.OldestDate == "" {
			t.Errorf("%s 榜的日期元数据不应为空: %+v", b.Source, b)
		}
	}
	s.mu.RUnlock()
}

// TestSyncJSONSnapshotDaysAccumulate 验证 JSON 降级模式的快照天数会随采集次数累积。
//
// JSON 模式没有 DuckDB 历史表，但至少不该把「已积累天数」永远钉在 1。
func TestSyncJSONSnapshotDaysAccumulate(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "snap.json")

	s := New(p, nil)
	s.fetcher = fakeFetcher()

	if _, err := s.SyncJSON(context.Background(), nil); err != nil {
		t.Fatalf("首次 SyncJSON 失败: %v", err)
	}
	if got := s.Meta().SnapshotDays; got != 1 {
		t.Fatalf("首次采集 SnapshotDays 期望 1，实际 %d", got)
	}

	// 模拟「第二天再采一次」：把上一版的 latest_date 改成昨天
	s.mu.Lock()
	for i := range s.snap.Boards {
		s.snap.Boards[i].LatestDate = "2026-11-03"
		s.snap.Boards[i].OldestDate = "2026-11-03"
	}
	s.mu.Unlock()

	if _, err := s.SyncJSON(context.Background(), nil); err != nil {
		t.Fatalf("二次 SyncJSON 失败: %v", err)
	}
	ov := s.Meta()
	if ov.SnapshotDays != 2 {
		t.Errorf("二次采集 SnapshotDays 期望 2，实际 %d", ov.SnapshotDays)
	}
	if !ov.HasHistory {
		t.Error("二次采集后应有历史")
	}
	// OldestDate 应沿用上一版（历史最早日期），不被本次采集日覆盖
	if ov.OldestDate != "2026-11-03" {
		t.Errorf("OldestDate 应保持上一版的 2026-11-03，实际 %q", ov.OldestDate)
	}
}

// fakeFetcher 返回一个假采集器：产出两个仓库，其中 a/b 是旧快照里出现过的。
func fakeFetcher() func(context.Context, func(string, int, error)) []collector.SourceResult {
	return func(_ context.Context, onProgress func(string, int, error)) []collector.SourceResult {
		stars := int64(100)
		out := []collector.SourceResult{
			{
				Source: "daily",
				Records: []collector.RepoRecord{
					{Source: "daily", Rank: 2, Repo: "a/b", RepoURL: "https://github.com/a/b", Stars: &stars},
					{Source: "daily", Rank: 1, Repo: "c/d", RepoURL: "https://github.com/c/d"},
				},
			},
		}
		if onProgress != nil {
			for _, r := range out {
				onProgress(r.Source, len(r.Records), nil)
			}
		}
		return out
	}
}

// TestExportJSONSnapshot 验证导出的 JSON 能被读回（自洽）。
func TestExportJSONSnapshot(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "trendshift.snapshot.json")
	content := `{
  "schema_version": 1,
  "generated_at": "2026-11-04 10:00:00",
  "overall": {"total_snapshots": 1, "distinct_repos": 1, "snapshot_days": 1,
    "profiles": 0, "profiles_with_zh": 0, "latest_date": "2026-11-04",
    "oldest_date": "2026-11-04", "has_history": false},
  "source_order": ["daily"],
  "boards": [{
    "source": "daily", "label": "今日榜", "url": "https://trendshift.io/",
    "latest_date": "2026-11-04", "oldest_date": "2026-11-04",
    "snapshot_days": 1, "stale_days": 0, "is_stale": false,
    "has_history": false, "count": 1,
    "items": [{"rank": 1, "repo": "a/b", "repo_url": "https://github.com/a/b",
      "stars": 10, "score": 5, "language": "Go", "description": "sample",
      "is_new": true, "times_listed": 1, "tags": [], "mention_platforms": []}]
  }]
}`
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatalf("写临时快照失败: %v", err)
	}

	s := New(p, nil)
	if err := s.ExportJSONSnapshot(); err != nil {
		t.Fatalf("导出失败: %v", err)
	}

	// 导出的文件应能被读回，且内容等价
	s2 := New(p, nil)
	if err := s2.Err(); err != nil {
		t.Fatalf("导出后的快照无法读回: %v", err)
	}
	meta := s2.Meta()
	if len(meta.Boards) != 1 {
		t.Fatalf("期望 1 个榜单，实际 %d", len(meta.Boards))
	}
	res, err := s2.List(ListOptions{Source: "daily"})
	if err != nil {
		t.Fatalf("List 失败: %v", err)
	}
	if res.Total != 1 || res.Items[0].Repo != "a/b" {
		t.Errorf("导出内容异常: %+v", res.Items)
	}
}

// contains 判断字符串是否包含子串（避免为测试引入额外依赖）。
func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// 中文解读：只存 DuckDB repo_profiles，JSON 里不留副本
// ---------------------------------------------------------------------------

const interpTestSnapshot = `{
  "schema_version": 1,
  "generated_at": "2026-11-13 10:00:00",
  "source_order": ["daily"],
  "boards": [{
    "source": "daily", "label": "今日榜", "url": "https://trendshift.io/",
    "latest_date": "2026-11-13", "oldest_date": "2026-11-13",
    "snapshot_days": 1, "stale_days": 0, "is_stale": false,
    "has_history": false, "count": 2,
    "items": [
      {"rank": 1, "repo": "a/b", "repo_url": "https://github.com/a/b",
       "description": "english", "description_zh": "快照里的简介", "problem_solved_zh": "快照里的问题"},
      {"rank": 2, "repo": "e/f", "repo_url": "https://github.com/e/f",
       "description": "english 2", "description_zh": "只在快照里的简介", "problem_solved_zh": ""}
    ]
  }]
}`

const interpTestCache = `{
  "a/b": {"description_zh": "缓存里的简介", "problem_solved_zh": "缓存里的问题"},
  "c/d": {"description_zh": "只在缓存里的简介", "problem_solved_zh": "只在缓存里的问题"},
  "empty/repo": {"description_zh": "", "problem_solved_zh": ""}
}`

// TestCollectLegacyInterps 快照与缓存两份副本合并，缓存（较新）优先。
func TestCollectLegacyInterps(t *testing.T) {
	rows, hasZH := collectLegacyInterps([]byte(interpTestCache), []byte(interpTestSnapshot))
	if !hasZH {
		t.Fatal("快照里带中文，hasZH 应为 true")
	}
	if len(rows) != 3 {
		t.Fatalf("期望 3 条（a/b, c/d, e/f），实际 %d: %+v", len(rows), rows)
	}
	byRepo := map[string]struct{ desc, problem string }{}
	for _, r := range rows {
		byRepo[r.Repo] = struct{ desc, problem string }{r.DescriptionZH, r.ProblemSolvedZH}
	}
	if got := byRepo["a/b"]; got.desc != "缓存里的简介" || got.problem != "缓存里的问题" {
		t.Errorf("缓存应覆盖快照: %+v", got)
	}
	if got := byRepo["e/f"]; got.desc != "只在快照里的简介" {
		t.Errorf("快照独有仓库应保留: %+v", got)
	}
	if got := byRepo["c/d"]; got.desc != "只在缓存里的简介" {
		t.Errorf("缓存独有仓库应保留: %+v", got)
	}

	// 解析失败不能 panic，也不能误判为「快照带中文」。
	rows, hasZH = collectLegacyInterps([]byte("{bad json"), []byte("{bad json"))
	if len(rows) != 0 || hasZH {
		t.Errorf("坏 JSON 应安静降级: rows=%+v hasZH=%v", rows, hasZH)
	}
}

// TestExportJSONSnapshotStripsInterpretations 导出快照不得再带中文解读，
// 且不能就地改动内存模型（界面还正显示着这些解读）。
func TestExportJSONSnapshotStripsInterpretations(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "trendshift.snapshot.json")
	if err := os.WriteFile(p, []byte(interpTestSnapshot), 0o644); err != nil {
		t.Fatalf("写临时快照失败: %v", err)
	}

	s := New(p, nil)
	if got := s.snap.Boards[0].Items[0].DescriptionZh; got != "快照里的简介" {
		t.Fatalf("内存模型里的解读丢失: %q", got)
	}
	if err := s.ExportJSONSnapshot(); err != nil {
		t.Fatalf("导出失败: %v", err)
	}
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("读取导出文件失败: %v", err)
	}
	if strings.Contains(string(data), "description_zh") ||
		strings.Contains(string(data), "problem_solved_zh") ||
		strings.Contains(string(data), "快照里的简介") {
		t.Errorf("导出快照仍带中文解读字段/内容:\n%s", data)
	}
	if got := s.snap.Boards[0].Items[0].DescriptionZh; got != "快照里的简介" {
		t.Errorf("导出不应改动内存模型: %q", got)
	}
	// 榜单数据本身必须完整保留。
	if !strings.Contains(string(data), `"repo": "a/b"`) {
		t.Errorf("导出快照丢了榜单数据:\n%s", data)
	}
}

// openLegacyProfileDB 用 SQLite 内存库模拟 repo_profiles（BackfillProfiles 只用标准 SQL）。
func openLegacyProfileDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("打开内存 SQLite 失败: %v", err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Exec(`
		CREATE TABLE repo_profiles (
			repo VARCHAR PRIMARY KEY,
			repo_url VARCHAR NOT NULL DEFAULT '',
			description_zh VARCHAR,
			problem_solved_zh VARCHAR,
			first_seen_at DATE,
			first_seen_source VARCHAR,
			profile_updated_at DATE,
			raw_description VARCHAR
		)`); err != nil {
		t.Fatalf("建表失败: %v", err)
	}
	return db
}

// TestMigrateLegacyInterps 端到端：回填数据库 → 清洗快照 → 删除缓存文件，且幂等。
func TestMigrateLegacyInterps(t *testing.T) {
	dir := t.TempDir()
	snapPath := filepath.Join(dir, "trendshift.snapshot.json")
	cachePath := filepath.Join(dir, legacyInterpFileName)
	if err := os.WriteFile(snapPath, []byte(interpTestSnapshot), 0o644); err != nil {
		t.Fatalf("写快照失败: %v", err)
	}
	if err := os.WriteFile(cachePath, []byte(interpTestCache), 0o644); err != nil {
		t.Fatalf("写缓存失败: %v", err)
	}

	conn := openLegacyProfileDB(t)
	if _, err := conn.Exec(`INSERT INTO repo_profiles (repo, description_zh, problem_solved_zh)
		VALUES ('a/b', '库里的简介', '库里的问题')`); err != nil {
		t.Fatalf("插入已有解读失败: %v", err)
	}

	cleaned := 0
	export := func() error {
		cleaned++
		return os.WriteFile(snapPath, []byte(`{"boards":[]}`), 0o644)
	}

	note, ok := migrateLegacyInterps(conn, snapPath, export)
	if !ok || !contains(note, "已迁入") {
		t.Fatalf("迁移应成功: ok=%v note=%q", ok, note)
	}
	if cleaned != 1 {
		t.Errorf("快照应被清洗一次，实际 %d", cleaned)
	}
	if _, err := os.Stat(cachePath); !os.IsNotExist(err) {
		t.Errorf("旧缓存文件应被删除，实际 err=%v", err)
	}

	// 数据库是真相源：已有解读不被覆盖，其余仓库按 repo 补齐/新建。
	check := func(repo, wantDesc, wantProblem string) {
		t.Helper()
		var desc, problem string
		if err := conn.QueryRow(`
			SELECT COALESCE(description_zh, ''), COALESCE(problem_solved_zh, '')
			FROM repo_profiles WHERE repo = ?`, repo).Scan(&desc, &problem); err != nil {
			t.Fatalf("查询 %s 失败: %v", repo, err)
		}
		if desc != wantDesc || problem != wantProblem {
			t.Errorf("%s = %q / %q，期望 %q / %q", repo, desc, problem, wantDesc, wantProblem)
		}
	}
	check("a/b", "库里的简介", "库里的问题")
	check("c/d", "只在缓存里的简介", "只在缓存里的问题")
	check("e/f", "只在快照里的简介", "")

	// 再跑一次应完全幂等：文件已删除、快照已清洗，不做任何事。
	note, ok = migrateLegacyInterps(conn, snapPath, export)
	if !ok || note != "" || cleaned != 1 {
		t.Fatalf("重复迁移应空转: ok=%v note=%q cleaned=%d", ok, note, cleaned)
	}
	check("a/b", "库里的简介", "库里的问题")
}

// TestMigrateLegacyInterpsWithoutDB 默认构建（无 DuckDB）时文件必须原样保留，等下次重试。
func TestMigrateLegacyInterpsWithoutDB(t *testing.T) {
	dir := t.TempDir()
	snapPath := filepath.Join(dir, "trendshift.snapshot.json")
	cachePath := filepath.Join(dir, legacyInterpFileName)
	_ = os.WriteFile(snapPath, []byte(interpTestSnapshot), 0o644)
	_ = os.WriteFile(cachePath, []byte(interpTestCache), 0o644)

	called := false
	note, ok := migrateLegacyInterps(nil, snapPath, func() error { called = true; return nil })
	if ok || !contains(note, "未连接 DuckDB") {
		t.Fatalf("无 DuckDB 应标记未完成: ok=%v note=%q", ok, note)
	}
	if called {
		t.Error("无 DuckDB 时不应清洗快照")
	}
	if _, err := os.Stat(cachePath); err != nil {
		t.Errorf("缓存文件必须保留，实际 err=%v", err)
	}
	if data, _ := os.ReadFile(snapPath); !strings.Contains(string(data), "快照里的简介") {
		t.Error("快照必须保留，等下次有 DuckDB 时再迁移")
	}
}

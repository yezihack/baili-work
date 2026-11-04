package trendshift

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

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
	s := &Service{byID: map[string]*Board{}, interps: map[string]ZhInterp{}}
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

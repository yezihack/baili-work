package trendshift

import (
	"testing"

	"github.com/yezihack/baili-work/internal/collector"
)

// TestToSnapshotRowsNullSemantics 验证空值转 NULL 而非空串。
//
// 统一用 NULL 表达「无值」更干净：SQLite 的 DATE/TIMESTAMP 列虽能容忍空串，
// 但 NULL 避免了 "invalid date" 之类的歧义，也让数组列与标量列语义统一。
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

// TestSyncWithoutTrendDB 未连接工作台库时应返回明确错误。
//
// 没有数据库就没有地方落历史数据，也不再退化为写 JSON 文件。
func TestSyncWithoutTrendDB(t *testing.T) {
	s := &Service{byID: map[string]*Board{}}
	_, err := s.Sync(nil, nil)
	if err == nil {
		t.Fatal("未连接工作台库时 Sync 应返回错误")
	}
	if !contains(err.Error(), "工作台库") {
		t.Errorf("错误信息应提到工作台库，实际 %q", err.Error())
	}
}

// TestUpdateWithoutTrendDBFails 无工作台库时「更新数据」必须明确失败，
// 不再偷偷降级成写文件；cli 启动阶段本就会拒绝这种构建。
func TestUpdateWithoutTrendDBFails(t *testing.T) {
	s := &Service{byID: map[string]*Board{}}
	res := s.Update(nil)
	if res.Success || res.Error == "" {
		t.Fatalf("未连接工作台库时 Update 应明确失败，实际 %+v", res)
	}
	if !contains(res.Error, "工作台库") {
		t.Errorf("错误信息应提到工作台库，实际 %q", res.Error)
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

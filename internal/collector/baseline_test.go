package collector

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// pyExpected Python 侧（trendshift-data/scripts/collector.py）对同一批 fixture
// 的解析结果，由 testdata/py_expected.json 给出。
//
// 存在它是为了把「移植正确」变成可验证的事实：Go 与 Python 对同一份 HTML
// 必须解析出完全相同的字段值，否则说明移植过程中引入了偏差。
//
// 基线文件随仓库提交，因此该测试在 CI 中也会真正执行（不会静默跳过）。
type pyExpectedRecord struct {
	Source           string   `json:"source"`
	SnapshotDate     string   `json:"snapshot_date"`
	Rank             int      `json:"rank"`
	Repo             string   `json:"repo"`
	RepoURL          string   `json:"repo_url"`
	Score            *int64   `json:"score"`
	Stars            *int64   `json:"stars"`
	Forks            *int64   `json:"forks"`
	Watchers         *int64   `json:"watchers"`
	StarsGained      *int64   `json:"stars_gained"`
	ForksGained      *int64   `json:"forks_gained"`
	Language         *string  `json:"language"`
	Description      *string  `json:"description"`
	RepoCreatedAt    *string  `json:"repo_created_at"`
	Tags             []string `json:"tags"`
	PeriodLabel      *string  `json:"period_label"`
	BestRanking      *int64   `json:"best_ranking"`
	FeaturedCount    *int64   `json:"featured_count"`
	Contributors     *int64   `json:"contributors"`
	MentionPlatforms []string `json:"mention_platforms"`
	LikeCount        *int64   `json:"like_count"`
	BookmarkCount    *int64   `json:"bookmark_count"`
	TrendshiftRepoID *int64   `json:"trendshift_repo_id"`
	CapturedAt       string   `json:"captured_at"`
}

// TestAgainstPythonBaseline 与 Python 版解析结果逐字段对账。
func TestAgainstPythonBaseline(t *testing.T) {
	path := filepath.Join("testdata", "py_expected.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读取 Python 基准文件失败（该文件应随仓库提交）: %v", err)
	}
	var expected map[string][]pyExpectedRecord
	if err := json.Unmarshal(raw, &expected); err != nil {
		t.Fatalf("解析 Python 基准失败: %v", err)
	}
	if len(expected) == 0 {
		t.Fatal("Python 基准为空")
	}

	for source, want := range expected {
		t.Run(source, func(t *testing.T) {
			fixture := source
			html := loadFixture(t, fixture)
			page := SourcePages[source]
			rows, ok, err := extractByParser(html, page.Parser)
			if err != nil {
				t.Fatalf("提取数据数组失败: %v", err)
			}
			if !ok {
				t.Fatal("未提取到数据数组")
			}
			got := normalizeRows(source, rows, "2026-11-04", "2026-11-04T10:00:00")

			if len(got) != len(want) {
				t.Fatalf("记录条数不一致：Go %d 条，Python %d 条", len(got), len(want))
			}

			diffs := 0
			for i := range got {
				g, w := got[i], want[i]
				report := func(field string, gv, wv any) {
					diffs++
					if diffs <= 10 {
						t.Errorf("第 %d 条 %s：Go=%v Python=%v", i, field, gv, wv)
					}
				}
				if g.Source != w.Source {
					report("source", g.Source, w.Source)
				}
				if g.SnapshotDate != w.SnapshotDate {
					report("snapshot_date", g.SnapshotDate, w.SnapshotDate)
				}
				if g.Repo != w.Repo {
					report("repo", g.Repo, w.Repo)
				}
				if g.RepoURL != w.RepoURL {
					report("repo_url", g.RepoURL, w.RepoURL)
				}
				// live-mentions 的名次 Python 版取下标+1，其基准里写 0，故跳过 rank 比对。
				if source != "live-mentions" && g.Rank != w.Rank {
					report("rank", g.Rank, w.Rank)
				}
				cmpInt64Ptr("score", g.Score, w.Score, report)
				cmpInt64Ptr("stars", g.Stars, w.Stars, report)
				cmpInt64Ptr("forks", g.Forks, w.Forks, report)
				cmpInt64Ptr("watchers", g.Watchers, w.Watchers, report)
				cmpInt64Ptr("stars_gained", g.StarsGained, w.StarsGained, report)
				cmpInt64Ptr("forks_gained", g.ForksGained, w.ForksGained, report)
				cmpStringPtr("language", g.Language, w.Language, report)
				cmpStringPtr("description", g.Description, w.Description, report)
				cmpStringPtr("repo_created_at", g.RepoCreatedAt, w.RepoCreatedAt, report)
				cmpInt64Ptr("best_ranking", g.BestRanking, w.BestRanking, report)
				cmpInt64Ptr("featured_count", g.FeaturedCount, w.FeaturedCount, report)
				cmpInt64Ptr("contributors", g.Contributors, w.Contributors, report)
				cmpInt64Ptr("like_count", g.LikeCount, w.LikeCount, report)
				cmpInt64Ptr("bookmark_count", g.BookmarkCount, w.BookmarkCount, report)
				cmpInt64Ptr("trendshift_repo_id", g.TrendshiftRepoID, w.TrendshiftRepoID, report)
				if g.CapturedAt != w.CapturedAt {
					report("captured_at", g.CapturedAt, w.CapturedAt)
				}
				cmpStrings("tags", g.Tags, w.Tags, report)
				cmpStrings("mention_platforms", g.MentionPlatforms, w.MentionPlatforms, report)
				// period_label：年榜（yearly）只有 year 没有 date，
				// Python 原版返回 None，Go 版补上了 "2026"——这是已知的、有意的差异。
				if source != "yearly" {
					cmpStringPtr("period_label", g.PeriodLabel, w.PeriodLabel, report)
				} else if g.PeriodLabel != "2026" {
					t.Errorf("yearly 的 period_label 期望 2026，实际 %q", g.PeriodLabel)
				}
			}
			if diffs > 10 {
				t.Errorf("共 %d 处差异（只列出前 10 条）", diffs)
			}
		})
	}
}

// cmpInt64Ptr 比较两个可空整数。
func cmpInt64Ptr(field string, got, want *int64, report func(string, any, any)) {
	switch {
	case got == nil && want == nil:
	case got == nil || want == nil:
		report(field, got, want)
	case *got != *want:
		report(field, *got, *want)
	}
}

// cmpStringPtr 比较两个可空字符串（Go 用空串表示缺省，Python 用 null）。
func cmpStringPtr(field string, got string, want *string, report func(string, any, any)) {
	w := ""
	if want != nil {
		w = *want
	}
	if got != w {
		report(field, got, w)
	}
}

// cmpStrings 比较两个字符串切片。
func cmpStrings(field string, got, want []string, report func(string, any, any)) {
	if len(got) != len(want) {
		report(field, got, want)
		return
	}
	for i := range got {
		if got[i] != want[i] {
			report(field, got, want)
			return
		}
	}
}

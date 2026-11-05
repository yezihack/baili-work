package trendshift

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"workbench/internal/duckdb"
)

// sampleSnapshotJSON 一个最小但结构合法的 JSON 快照，用于 JSON 回退路径测试。
const sampleSnapshotJSON = `{
  "schema_version": 1,
  "generated_at": "2026-10-31 12:00:00",
  "overall": {
    "total_snapshots": 2,
    "distinct_repos": 2,
    "snapshot_days": 1,
    "profiles": 0,
    "profiles_with_zh": 0,
    "latest_date": "2026-10-31",
    "oldest_date": "2026-10-31",
    "has_history": false
  },
  "source_order": ["daily"],
  "boards": [
    {
      "source": "daily",
      "label": "今日榜",
      "url": "https://trendshift.io/",
      "latest_date": "2026-10-31",
      "oldest_date": "2026-10-31",
      "snapshot_days": 1,
      "count": 1,
      "items": [
        {
          "rank": 1,
          "repo": "a/b",
          "repo_url": "https://github.com/a/b",
          "stars": 10,
          "score": 5,
          "language": "Go",
          "description": "sample",
          "is_new": true,
          "times_listed": 1
        }
      ]
    }
  ]
}`

func writeTempSnapshot(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, "trendshift.snapshot.json")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatalf("写临时快照失败: %v", err)
	}
	return p
}

// TestJSONFallbackLoads 验证纯 JSON 路径（无 DuckDB）能正常加载。
func TestJSONFallbackLoads(t *testing.T) {
	p := writeTempSnapshot(t, sampleSnapshotJSON)
	s := New(p, nil)
	if err := s.Err(); err != nil {
		t.Fatalf("加载不应报错: %v", err)
	}
	meta := s.Meta()
	if len(meta.Boards) != 1 {
		t.Fatalf("期望 1 个榜单，实际 %d", len(meta.Boards))
	}
	if meta.TotalRepos != 2 {
		t.Fatalf("期望 distinct_repos=2，实际 %d", meta.TotalRepos)
	}
	// List 走内存模型，应拿到 1 条
	res, err := s.List(ListOptions{Source: "daily"})
	if err != nil {
		t.Fatalf("List 不应报错: %v", err)
	}
	if res.Total != 1 {
		t.Fatalf("期望 1 条记录，实际 %d", res.Total)
	}
}

// TestMissingFileSetsLoadError 缺失文件不应 panic，应记录 LoadError。
func TestMissingFileSetsLoadError(t *testing.T) {
	s := New(filepath.Join(t.TempDir(), "nope.json"), nil)
	if s.Err() == nil {
		t.Fatal("缺失文件应产生 LoadError")
	}
	meta := s.Meta()
	if meta.LoadError == "" {
		t.Fatal("Meta.LoadError 应为非空")
	}
}

// TestDuckDBStubFallsBackToJSON 默认构建下 duckdb.Open 返回 stub（Conn=nil），
// 应回退 JSON 而非崩溃。
func TestDuckDBStubFallsBackToJSON(t *testing.T) {
	p := writeTempSnapshot(t, sampleSnapshotJSON)
	stub, _ := duckdb.Open(filepath.Join(t.TempDir(), "nope.duckdb")) // 默认构建 = stub，Conn()=nil
	s := New(p, stub)
	if err := s.Err(); err != nil {
		t.Fatalf("stub 下应回退 JSON 成功，但报错: %v", err)
	}
	if len(s.Meta().Boards) != 1 {
		t.Fatalf("stub 回退后应有 1 个榜单，实际 %d", len(s.Meta().Boards))
	}
}

// TestCalendarJSONFallback JSON 回退只能给出最新一天。
func TestCalendarJSONFallback(t *testing.T) {
	p := writeTempSnapshot(t, sampleSnapshotJSON)
	s := New(p, nil)
	days, err := s.Calendar("daily")
	if err != nil {
		t.Fatalf("Calendar 不应报错: %v", err)
	}
	if len(days) != 1 || days[0] != "2026-10-31" {
		t.Fatalf("JSON 回退应返回 [2026-10-31]，实际 %v", days)
	}
}

// TestCalendarDaysJSONFallback JSON 回退时日历只给出最新一天，且带当天条数。
func TestCalendarDaysJSONFallback(t *testing.T) {
	p := writeTempSnapshot(t, sampleSnapshotJSON)
	s := New(p, nil)

	days, err := s.CalendarDays("daily")
	if err != nil {
		t.Fatalf("CalendarDays 不应报错: %v", err)
	}
	if len(days) != 1 || days[0].Date != "2026-10-31" || days[0].Count != 1 {
		t.Fatalf("期望 [{2026-10-31 1}]，实际 %v", days)
	}

	// 库里没有的榜单应返回空列表，而不是报错
	empty, err := s.CalendarDays("weekly")
	if err != nil {
		t.Fatalf("未知榜单不应报错: %v", err)
	}
	if len(empty) != 0 {
		t.Fatalf("未知榜单应返回空，实际 %v", empty)
	}
}

// TestListExplicitLatestDate 显式传最新日期时应直接走内存模型（不要求 DuckDB）。
// 日历上点击「最新一天」也必须能正常展示。
func TestListExplicitLatestDate(t *testing.T) {
	p := writeTempSnapshot(t, sampleSnapshotJSON)
	s := New(p, nil)

	res, err := s.List(ListOptions{Source: "daily", Date: "2026-10-31"})
	if err != nil {
		t.Fatalf("查最新一天不应报错: %v", err)
	}
	if res.Date != "2026-10-31" || res.IsHistorical {
		t.Fatalf("日期/历史标记错误: date=%q historical=%v", res.Date, res.IsHistorical)
	}
	if res.Total != 1 {
		t.Fatalf("期望 1 条，实际 %d", res.Total)
	}
}

// TestListHistoricalRequiresDuckDB JSON 快照不含历史明细，查其他日期必须给出可操作的错误。
func TestListHistoricalRequiresDuckDB(t *testing.T) {
	p := writeTempSnapshot(t, sampleSnapshotJSON)
	s := New(p, nil)

	_, err := s.List(ListOptions{Source: "daily", Date: "2026-10-30"})
	if err == nil {
		t.Fatal("JSON 模式下查历史日期应报错")
	}
	if !strings.Contains(err.Error(), "DuckDB") {
		t.Fatalf("错误信息应说明需要 DuckDB，实际: %v", err)
	}
}

// TestListInvalidDate 非法日期不能被拼进 SQL 参数。
func TestListInvalidDate(t *testing.T) {
	p := writeTempSnapshot(t, sampleSnapshotJSON)
	s := New(p, nil)

	for _, bad := range []string{"2026/10/31", "not-a-date", "2026-13-01"} {
		if _, err := s.List(ListOptions{Source: "daily", Date: bad}); err == nil {
			t.Errorf("%q 应被拒绝", bad)
		}
	}
}

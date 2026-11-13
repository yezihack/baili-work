package trendshift

import (
	"encoding/json"
	"strings"
	"testing"
)

// sampleSnapshot 一个最小但结构合法的内存快照，用于 List/Meta/Detail 测试。
// 这里保留 JSON 字面量只是为了省去逐字段构造，不再涉及任何快照文件读写。
const sampleSnapshot = `{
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

// newTestService 直接把样例解析成内存模型，绕过文件与数据库。
// 生产里这个模型由 loadFromDuckDB 产出，两条路径结构同构。
func newTestService(t *testing.T) *Service {
	t.Helper()
	var snap Snapshot
	if err := json.Unmarshal([]byte(sampleSnapshot), &snap); err != nil {
		t.Fatalf("解析样例快照失败: %v", err)
	}
	s := &Service{byID: map[string]*Board{}}
	s.applySnapshot(&snap)
	return s
}

// TestMemoryModelLoads 内存模型能正常支撑 Meta / List。
func TestMemoryModelLoads(t *testing.T) {
	s := newTestService(t)
	if err := s.Err(); err != nil {
		t.Fatalf("构造内存模型不应报错: %v", err)
	}
	meta := s.Meta()
	if len(meta.Boards) != 1 {
		t.Fatalf("期望 1 个榜单，实际 %d", len(meta.Boards))
	}
	if meta.TotalRepos != 2 {
		t.Fatalf("期望 distinct_repos=2，实际 %d", meta.TotalRepos)
	}
	res, err := s.List(ListOptions{Source: "daily"})
	if err != nil {
		t.Fatalf("List 不应报错: %v", err)
	}
	if res.Total != 1 {
		t.Fatalf("期望 1 条记录，实际 %d", res.Total)
	}
}

// TestNoDuckDBReportsError 没有 DuckDB 连接时 New 必须记录可理解的错误，
// 而不是静默展示空数据或回退到任何文件。
// cli 在 duckdb.Open 失败时已经终止启动，这里是单测入口的防御性兜底。
func TestNoDuckDBReportsError(t *testing.T) {
	s := New(nil)
	if err := s.Err(); err == nil {
		t.Fatal("没有可用 DuckDB 连接时应记录 LoadError")
	}
	if !strings.Contains(s.Meta().LoadError, "DuckDB") {
		t.Fatalf("错误应提到 DuckDB，实际 %q", s.Meta().LoadError)
	}
	if len(s.Meta().Boards) != 0 {
		t.Fatalf("不应有榜单数据，实际 %+v", s.Meta().Boards)
	}
}

// TestCalendarWithoutDuckDBReportsError 日历数据只来自 DuckDB，
// 库不可用时必须报错，不再伪造「只有最新一天」。
func TestCalendarWithoutDuckDBReportsError(t *testing.T) {
	s := newTestService(t)
	if _, err := s.Calendar("daily"); err == nil {
		t.Error("无 DuckDB 时 Calendar 应报错")
	}
	if _, err := s.CalendarDays("daily"); err == nil {
		t.Error("无 DuckDB 时 CalendarDays 应报错")
	}
}

// TestListExplicitLatestDate 显式传最新日期时应直接走内存模型（不要求 DuckDB）。
// 日历上点击「最新一天」也必须能正常展示。
func TestListExplicitLatestDate(t *testing.T) {
	s := newTestService(t)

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

// TestListHistoricalRequiresDuckDB 查历史日期必须走 DuckDB 的 snapshots 表。
func TestListHistoricalRequiresDuckDB(t *testing.T) {
	s := newTestService(t)

	_, err := s.List(ListOptions{Source: "daily", Date: "2026-10-30"})
	if err == nil {
		t.Fatal("无 DuckDB 时查历史日期应报错")
	}
	if !strings.Contains(err.Error(), "DuckDB") {
		t.Fatalf("错误信息应说明需要 DuckDB，实际: %v", err)
	}
}

// TestListInvalidDate 非法日期不能被拼进 SQL 参数。
func TestListInvalidDate(t *testing.T) {
	s := newTestService(t)

	for _, bad := range []string{"2026/10/31", "not-a-date", "2026-13-01"} {
		if _, err := s.List(ListOptions{Source: "daily", Date: bad}); err == nil {
			t.Errorf("%q 应被拒绝", bad)
		}
	}
}

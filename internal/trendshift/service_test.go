package trendshift

import (
	"os"
	"path/filepath"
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

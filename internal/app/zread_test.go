package app

import (
	"strings"
	"testing"
)

// TestParseZreadHTML 验证从概览页里只取定位、亮点与最新进展三块要点。
func TestParseZreadHTML(t *testing.T) {
	page := `<html><head><script>var junk = "ignore me";</script><style>.x{}</style></head><body>
    <h1>Overview</h1>
    <p>VoxelCore is a cross-platform voxel game engine written in modern C++17 that provides a complete framework for voxel games.</p>
    <p>Report Issue</p>
    <h2>Key Features</h2>
    <ul>
      <li><strong>Voxel World System</strong>: chunk-based world storage with efficient memory management</li>
      <li>Lua scripting integration for game logic and customization</li>
      <li>Content packs support hot-reloading and dependency management</li>
    </ul>
    <p>Sources: README.md</p>
    <h2>Architecture Overview</h2>
    <p>This section should not leak into highlights when Key Features has enough bullets.</p>
    <h2>Latest Developments (Version 0.29)</h2>
    <ul><li>A* pathfinding with agent-based navigation</li><li>UDP networking for multiplayer</li></ul>
    <h2>Next Steps</h2><p>Quick Start guide</p>
  </body></html>`

	brief := parseZreadHTML(page)
	if !strings.Contains(brief.Overview, "cross-platform voxel game engine") {
		t.Fatalf("Overview 提取错误: %q", brief.Overview)
	}
	if len(brief.Highlights) != 3 {
		t.Fatalf("Highlights 应取 3 条，实际 %d 条 %q", len(brief.Highlights), brief.Highlights)
	}
	if strings.Contains(strings.Join(brief.Highlights, " "), "should not leak") {
		t.Fatalf("不应回退到 Architecture Overview: %+v", brief.Highlights)
	}
	if len(brief.Latest) != 2 || !strings.Contains(brief.Latest[0], "pathfinding") {
		t.Fatalf("Latest 提取错误: %+v", brief.Latest)
	}
	if strings.Contains(strings.Join(brief.Latest, " "), "Quick Start") {
		t.Fatalf("不应串入 Next Steps: %+v", brief.Latest)
	}
}

// TestZreadRepoValidation 只放行 owner/name，挡住协议、路径穿越等注入。
func TestZreadRepoValidation(t *testing.T) {
	for _, repo := range []string{
		"MihailRis/voxelcore",
		"Stirling-Tools/Stirling-PDF",
		"a/b.c_d-e",
	} {
		if !zreadRepoRE.MatchString(repo) {
			t.Fatalf("应放行 %q", repo)
		}
	}
	for _, bad := range []string{
		"",
		"https://evil.com/x",
		"../etc/passwd",
		"owner/name/extra",
		"owner/名字",
	} {
		if zreadRepoRE.MatchString(bad) {
			t.Fatalf("应拒绝 %q", bad)
		}
	}
}

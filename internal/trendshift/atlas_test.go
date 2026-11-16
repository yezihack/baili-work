package trendshift

import (
	"testing"

	"workbench/internal/trendstore"
)

// strPtr 构造 *string，便于给可空文本列赋值。
func strPtr(v string) *string { return &v }

// TestAtlasAcrossBoardsAndDates 验证星图数据跨榜、跨快照按仓库去重，
// 且展示值取最近一次快照、来源标签取并集。
func TestAtlasAcrossBoardsAndDates(t *testing.T) {
	db := openTestTrendDB(t)
	defer db.Close()

	rows := []trendstore.SnapshotRow{
		{Source: "daily", SnapshotDate: "2026-01-01", Rank: 1, Repo: "o/agent", RepoURL: "https://github.com/o/agent", Stars: i64(100), Tags: []string{"AI agent"}},
		{Source: "weekly", SnapshotDate: "2026-01-02", Rank: 2, Repo: "o/agent", RepoURL: "https://github.com/o/agent", Stars: i64(180), Language: strPtr("Go"), Tags: []string{"MCP"}},
		{Source: "daily", SnapshotDate: "2026-01-02", Rank: 3, Repo: "o/skill", RepoURL: "https://github.com/o/skill", Stars: i64(50), Tags: []string{"AI skills"}},
		{Source: "daily", SnapshotDate: "2026-01-01", Rank: 4, Repo: "o/misc", RepoURL: "https://github.com/o/misc", Stars: i64(20), Description: strPtr("Linux kernel source tree")},
	}
	if _, err := trendstore.UpsertSnapshots(db, rows); err != nil {
		t.Fatalf("写入快照失败: %v", err)
	}

	s := New(db)
	atlas, err := s.Atlas()
	if err != nil {
		t.Fatalf("Atlas 不应报错: %v", err)
	}
	if atlas.Total != 3 || len(atlas.Repos) != 3 {
		t.Fatalf("期望 3 个去重仓库，实际 total=%d repos=%d", atlas.Total, len(atlas.Repos))
	}
	if atlas.LatestDate != "2026-01-02" {
		t.Fatalf("期望最新日期 2026-01-02，实际 %q", atlas.LatestDate)
	}

	byRepo := make(map[string]AtlasRepo, len(atlas.Repos))
	for _, r := range atlas.Repos {
		byRepo[r.Repo] = r
	}
	agent, ok := byRepo["o/agent"]
	if !ok {
		t.Fatal("缺少 o/agent")
	}
	if agent.Stars != 180 || agent.Language != "Go" {
		t.Fatalf("o/agent 应取最近一次快照的 stars=180/language=Go，实际 %+v", agent)
	}
	if agent.TimesListed != 2 || len(agent.Sources) != 2 || agent.Sources[0] != "daily" || agent.Sources[1] != "weekly" {
		t.Fatalf("o/agent 应跨两榜出现两次，实际 times=%d sources=%v", agent.TimesListed, agent.Sources)
	}
	if agent.Topic != "agent" {
		t.Fatalf("o/agent 主题应为 agent，实际 %q", agent.Topic)
	}
	if byRepo["o/skill"].Topic != "skills" {
		t.Fatalf("o/skill 主题应为 skills，实际 %q", byRepo["o/skill"].Topic)
	}
	if byRepo["o/misc"].Topic != "other" {
		t.Fatalf("o/misc 主题应为 other，实际 %q", byRepo["o/misc"].Topic)
	}

	counts := make(map[string]int, len(atlas.Topics))
	for _, topic := range atlas.Topics {
		counts[topic.Key] = topic.Count
	}
	if counts["agent"] != 1 || counts["skills"] != 1 || counts["other"] != 1 {
		t.Fatalf("主题计数错误: %+v", counts)
	}
}

// TestClassifyAtlasTopic 验证「标签优先、描述关键词兜底」的归类规则。
func TestClassifyAtlasTopic(t *testing.T) {
	cases := []struct {
		name        string
		repo        string
		tags        []string
		description string
		want        string
	}{
		{"标签命中多模态", "o/v", []string{"AI video generation", "AI agent"}, "", "multimodal"},
		{"技能标签优先于智能体", "o/a", []string{"AI agent", "AI skills"}, "", "skills"},
		{"关键词兜底技能", "o/s", nil, "A collection of Claude Code skills and prompts", "skills"},
		{"关键词兜底智能体", "o/b", nil, "An open-source autonomous agent framework", "agent"},
		{"中文描述兜底", "o/c", nil, "一个 RAG 知识库系统", "llm"},
		{"未命中归入其他", "o/x", nil, "Linux kernel source tree", "other"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := classifyAtlasTopic(tc.repo, tc.tags, "", tc.description)
			if got != tc.want {
				t.Fatalf("期望 %q，实际 %q", tc.want, got)
			}
		})
	}
}

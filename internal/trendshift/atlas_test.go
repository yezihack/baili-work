package trendshift

import (
	"testing"
	"time"

	"github.com/yezihack/baili-work/internal/trendstore"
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

// TestDetailFromHistoricalSnapshots 验证只在历史快照出现过的仓库也能打开详情。
//
// 回归点：内存模型只装各榜最新一天，星图却展示全库仓库；Detail 必须有全表兜底，
// 否则像 Stirling-PDF 这类历史-only 仓库会误报「未找到仓库的数据」。
func TestDetailFromHistoricalSnapshots(t *testing.T) {
	db := openTestTrendDB(t)
	defer db.Close()

	rows := []trendstore.SnapshotRow{
		{Source: "github-trending", SnapshotDate: "2026-09-23", Rank: 1, Repo: "Stirling-Tools/Stirling-PDF", RepoURL: "https://github.com/Stirling-Tools/Stirling-PDF", Stars: i64(90000), Language: strPtr("Java"), Description: strPtr("PDF app")},
		{Source: "daily", SnapshotDate: "2026-09-24", Rank: 1, Repo: "o/current", RepoURL: "https://github.com/o/current", Stars: i64(10)},
	}
	if _, err := trendstore.UpsertSnapshots(db, rows); err != nil {
		t.Fatalf("写入快照失败: %v", err)
	}
	if err := trendstore.SetProfileZH(db, "Stirling-Tools/Stirling-PDF", "中文简介", "解决了什么", time.Now()); err != nil {
		t.Fatalf("写入中文解读失败: %v", err)
	}

	s := New(db)
	detail, err := s.Detail("Stirling-Tools/Stirling-PDF")
	if err != nil {
		t.Fatalf("历史仓库的 Detail 不应报错: %v", err)
	}
	if detail.Repo != "Stirling-Tools/Stirling-PDF" || detail.Language != "Java" {
		t.Fatalf("详情主字段错误: %+v", detail)
	}
	if detail.DescriptionZh != "中文简介" || detail.ProblemSolvedZh != "解决了什么" {
		t.Fatalf("中文解读应从 repo_profiles 补齐: %+v", detail)
	}
	if len(detail.Records) != 1 || detail.Records[0].Source != "github-trending" || detail.Records[0].Rank != 1 {
		t.Fatalf("跨榜记录错误: %+v", detail.Records)
	}

	// 真正不在库里的仓库仍要明确报错。
	if _, err := s.Detail("o/missing"); err == nil {
		t.Fatal("不存在的仓库应返回错误")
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

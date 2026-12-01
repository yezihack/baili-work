package trendshift

import "github.com/yezihack/baili-work/internal/navigation"

// 视图键与榜单标识的映射关系：
// 一个分组下挂六个页面，viewKey 与 source 一一对应。
const (
	ViewDaily        = "trend-daily"
	ViewWeekly       = "trend-weekly"
	ViewMonthly      = "trend-monthly"
	ViewYearly       = "trend-yearly"
	ViewLiveMentions = "trend-live-mentions"
	ViewTrending     = "trend-github-trending"
	ViewAtlas        = "trend-atlas"
	ViewFavorites    = "trend-favorites"
)

// SourceByViewKey 视图键 → 榜单标识。
var SourceByViewKey = map[string]string{
	ViewDaily:        "daily",
	ViewWeekly:       "weekly",
	ViewMonthly:      "monthly",
	ViewYearly:       "yearly",
	ViewLiveMentions: "live-mentions",
	ViewTrending:     "github-trending",
}

// pageSpec 页面定义。
type pageSpec struct {
	id          string
	viewKey     string
	label       string
	icon        string
	description string
}

var pages = []pageSpec{
	{
		id:      "page.trend.shift.daily",
		viewKey: ViewDaily,
		label:   "今日榜",
		icon:    "TrendCharts",
		description: "TrendShift 日榜：过去 24 小时内 GitHub 上增长最快的仓库。" +
			"标注「首次上榜」与名次变化，可据此发现新爆点。",
	},
	{
		id:          "page.trend.shift.weekly",
		viewKey:     ViewWeekly,
		label:       "周榜",
		icon:        "Histogram",
		description: "TrendShift 周榜：最近一周增长最快的仓库，噪声比日榜低，更适合判断持续趋势。",
	},
	{
		id:          "page.trend.shift.monthly",
		viewKey:     ViewMonthly,
		label:       "月榜",
		icon:        "DataLine",
		description: "TrendShift 月榜：最近一个月增长最快的仓库，反映中期技术关注度迁移。",
	},
	{
		id:          "page.trend.shift.yearly",
		viewKey:     ViewYearly,
		label:       "年榜",
		icon:        "Trophy",
		description: "TrendShift 年榜：年度增长最快的仓库，是年度技术风向的总结。",
	},
	{
		id:      "page.trend.shift.live",
		viewKey: ViewLiveMentions,
		label:   "实时提及",
		icon:    "Bell",
		description: "TrendShift 实时提及榜：来自 Reddit、X、Hacker News 等平台的即时讨论热度。" +
			"变化极快，适合捕捉正在发酵的话题。",
	},
	{
		id:      "page.trend.shift.trending",
		viewKey: ViewTrending,
		label:   "GitHub 趋势",
		icon:    "Star",
		description: "GitHub Trending 历史榜：按历史上榜热度排序的常青仓库，" +
			"附最佳名次与推荐次数，适合发掘长期值得收藏的项目。",
	},
	{
		id:      "page.trend.atlas",
		viewKey: ViewAtlas,
		label:   "仓库星图",
		icon:    "Connection",
		description: "工作台库里全部仓库的主题星图：跨六个榜单、跨快照去重后按 AI 智能体、" +
			"技能资源、多模态创作等主题聚类，可切换主题查看每个类别下的所有仓库。",
	},
	{
		id:      "page.trend.favorites",
		viewKey: ViewFavorites,
		label:   "收藏",
		icon:    "Collection",
		description: "我收藏的仓库：从任意榜单一键收藏，集中查看地址、简介、" +
			"「解决了什么」与可编辑备注；数据保存在本机，不随榜单更新而丢失。",
	},
}

// Nodes 返回本模块要挂载到导航树上的节点。
//
// 按项目约定：模块自带 Nodes()，由 cli.go 通过 navSvc.Mount 挂载，
// 不需要改动 internal/navigation/defaults.go。
func Nodes() []*navigation.Node {
	group := &navigation.Node{
		ID:          "group.trendshift",
		Label:       "GitHub 榜单",
		Icon:        "DataAnalysis",
		Kind:        navigation.KindGroup,
		Description: "TrendShift 各周期榜单数据，由 Agent 侧定时采集并生成中文解读。",
		Children:    make([]*navigation.Node, 0, len(pages)),
	}

	for _, p := range pages {
		group.Children = append(group.Children, &navigation.Node{
			ID:          p.id,
			Label:       p.label,
			Icon:        p.icon,
			Kind:        navigation.KindPage,
			ViewKey:     p.viewKey,
			Description: p.description,
		})
	}

	return []*navigation.Node{group}
}

// GroupID 本模块挂载的分组 ID。
const GroupID = "group.trendshift"

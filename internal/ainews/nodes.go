package ainews

import "github.com/yezihack/baili-work/internal/navigation"

// GroupID 是 AI 新闻模块在导航树中的父分组 ID，
// 与 internal/modules.groupToModule 保持一致。
const GroupID = "group.ainews"

// 视图键常量，与前端 frontend/src/views/registry.ts 一一对应。
const (
	ViewFeed    = "ainews-feed"
	ViewHot     = "ainews-hot"
	ViewReports = "ainews-reports"
	ViewResets  = "ainews-resets"
)

type pageSpec struct {
	id          string
	viewKey     string
	label       string
	icon        string
	description string
}

var pages = []pageSpec{
	{
		id:      "page.ainews.feed",
		viewKey: ViewFeed,
		label:   "最新资讯",
		icon:    "Postcard",
		description: "AIHOT 编辑精选与全部公开 AI 动态，支持按分类、时间范围、排序与关键词筛选浏览。",
	},
	{
		id:      "page.ainews.hot",
		viewKey: ViewHot,
		label:   "热点事件",
		icon:    "Lightning",
		description: "当前多信源交叉验证的 Top 10 AI 热点事件，点击可查看 AI 综述与事件报道脉络。",
	},
	{
		id:      "page.ainews.reports",
		viewKey: ViewReports,
		label:   "周期简报",
		icon:    "Memo",
		description: "AIHOT 日报、周报与月报中文简报，涵盖头条导读、今日看点、分类摘要与历史归档。",
	},
	{
		id:      "page.ainews.resets",
		viewKey: ViewResets,
		label:   "额度重置",
		icon:    "Refresh",
		description: "Codex、Antigravity、Claude 与 Grok Bot 的官方额度重置与重置卡事件监控。",
	},
}

// Nodes 返回本模块要挂载到导航树上的节点。
//
// 按项目约定：模块自带 Nodes()，由 cli.go 通过 navSvc.Mount 挂载，
// 导航树下发前由 internal/modules.Config 过滤。
func Nodes() []*navigation.Node {
	group := &navigation.Node{
		ID:          GroupID,
		Label:       "AI 新闻",
		Icon:        "Reading",
		Kind:        navigation.KindGroup,
		Description: "基于 AIHOT 公共 REST API 的中文 AI 资讯、热点事件、周期简报与模型额度重置监控。",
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

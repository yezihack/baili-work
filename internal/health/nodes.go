package health

import "github.com/yezihack/baili-work/internal/navigation"

// GroupID 是健康管理模块在导航树中的父分组 ID，
// 与 internal/modules.groupToModule 保持一致。
const GroupID = "group.health"

// 视图键常量，与前端 frontend/src/views/registry.ts 一一对应。
const (
	ViewOverview = "health-overview"
	ViewSettings = "health-settings"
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
		id:          "page.health.overview",
		viewKey:     ViewOverview,
		label:       "健康提醒",
		icon:        "AlarmClock",
		description: "久坐、喝水、护眼与自定义排程倒计时，支持空闲检测、临近任务合并与强制锁屏休息。",
	},
	{
		id:          "page.health.settings",
		viewKey:     ViewSettings,
		label:       "提醒设置",
		icon:        "Setting",
		description: "配置强制休息模式、锁屏媒体处理、最大推迟次数、提示音（3 款内置 + 自定义）与空闲策略。",
	},
}

// Nodes 返回本模块要挂载到导航树上的节点。
func Nodes() []*navigation.Node {
	group := &navigation.Node{
		ID:          GroupID,
		Label:       "健康管理",
		Icon:        "Timer",
		Kind:        navigation.KindGroup,
		Description: "科学管理久坐、补水与用眼休息：多维排程、强制锁屏、媒体处理与多提示音。",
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

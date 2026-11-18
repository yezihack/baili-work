package navigation

// DefaultTree 返回内置的默认导航树骨架。
//
// 这里是新增功能菜单的推荐入口：业务模块只需在此追加分组/页面，
// 或在自己的包内调用 Service.Mount 挂载，无需改动前端结构。
//
// 注意：「系统管理」在此排在最后；即便如此，业务模块（趋势榜、系统工具）通过
// Mount 追加到末尾后，cli.go 会再调用 MoveToEnd("group.system") 把它固定置底。
func DefaultTree() []*Node {
	return []*Node{
		// 「仪表盘」直接是一级页面节点（不再包一层「总览」子项）：
		// 一级叶子节点同样渲染在根层级，点击即打开首页视图。
		{
			ID:          "page.home",
			Label:       "仪表盘",
			Icon:        "Odometer",
			Kind:        KindPage,
			ViewKey:     "home",
			Description: "系统仪表盘：汇总榜单、端口、GPU 与运行状态。",
		},
		{
			ID:    "group.demo",
			Label: "TODO",
			Icon:  "List",
			Kind:  KindGroup,
			Children: []*Node{
				{
					ID:          "page.todo",
					Label:       "新增",
					Icon:        "Plus",
					Kind:        KindPage,
					ViewKey:     "todo",
					Description: "新增任务与子任务，树形管理、级联完成，支持人性化相对时间。",
				},
				{
					ID:          "page.todo.board",
					Label:       "任务列表",
					Icon:        "Tickets",
					Kind:        KindPage,
					ViewKey:     "todo-board",
					Description: "按优先级（元婴期 / 结丹期 / 练气期）分列的卡片看板，可直接拖动切换档位。",
				},
				{
					ID:          "page.todo.calendar",
					Label:       "日历",
					Icon:        "Calendar",
					Kind:        KindPage,
					ViewKey:     "todo-calendar",
					Description: "月历概览：有截止日期的任务铺在对应日期上，未设日期的不显示。",
				},
				{
					ID:          "page.todo.stats",
					Label:       "统计",
					Icon:        "DataLine",
					Kind:        KindPage,
					ViewKey:     "todo-stats",
					Description: "完成情况统计：昨日完成、未完成挂起时长分布、近 14 天完成趋势。",
				},
				{
					ID:          "page.todo.game",
					Label:       "修行",
					Icon:        "MagicStick",
					Kind:        KindPage,
					ViewKey:     "todo-game",
					Description: "修行成长：完成任务攒灵石与修为，提升境界，用灵石兑换奖励并跟踪兑现。",
				},
			},
		},
		{
			ID:    "group.system",
			Label: "系统管理",
			Icon:  "Setting",
			Kind:  KindGroup,
			Children: []*Node{
				{
					ID:          "page.settings",
					Label:       "基础设置",
					Icon:        "Tools",
					Kind:        KindPage,
					ViewKey:     "settings",
					Description: "AI 大模型接入（多协议）与 GitHub 榜单自动更新等配置。",
				},
				{
					ID:          "page.about",
					Label:       "关于",
					Icon:        "InfoFilled",
					Kind:        KindPage,
					ViewKey:     "about",
					Description: "应用版本与构建信息。",
				},
			},
		},
	}
}

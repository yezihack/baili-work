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
		{
			ID:    "group.overview",
			Label: "概览",
			Icon:  "Odometer",
			Kind:  KindGroup,
			Children: []*Node{
				{
					ID:          "page.home",
					Label:       "工作台首页",
					Icon:        "HomeFilled",
					Kind:        KindPage,
					ViewKey:     "home",
					Description: "欢迎页，展示应用信息与框架能力概览。",
				},
				{
					ID:          "page.status",
					Label:       "运行状态",
					Icon:        "Monitor",
					Kind:        KindPage,
					ViewKey:     "status",
					Description: "运行状态面板占位页，可在此接入指标采集与展示。",
				},
			},
		},
		{
			ID:    "group.demo",
			Label: "扩展示例",
			Icon:  "Grid",
			Kind:  KindGroup,
			Children: []*Node{
				{
					ID:          "page.demo",
					Label:       "功能占位",
					Icon:        "MagicStick",
					Kind:        KindPage,
					ViewKey:     "demo",
					Description: "用于演示「新增页面只需注册一个视图组件」。",
				},
				{
					ID:          "page.blank",
					Label:       "空白页",
					Icon:        "Document",
					Kind:        KindPage,
					ViewKey:     "blank",
					Description: "空白页占位。",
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

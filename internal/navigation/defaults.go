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
					ID:      "page.todo",
					Label:   "任务",
					Icon:    "Tickets",
					Kind:    KindPage,
					ViewKey: "todo",
					// 录入 + 列表 + 看板已合并为一页，页内切换视图；描述里点明两种看法，
					// 让用户从导航就能知道看板在这里，而不必再找独立的「任务列表」入口。
					Description: "自然语言录入与树形管理，列表 / 看板两种看法自由切换，支持拖拽、计时与级联完成。",
				},
				{
					ID:          "page.todo.checkin",
					Label:       "打卡",
					Icon:        "Timer",
					Kind:        KindPage,
					ViewKey:     "todo-checkin",
					Description: "独立打卡：为习惯设定时限，按日打卡并查看年度贡献热力图。",
				},
				{
					ID:          "page.todo.countdown",
					Label:       "倒计时",
					Icon:        "AlarmClock",
					Kind:        KindPage,
					ViewKey:     "todo-countdown",
					Description: "日程、纪念日、生日与倒数日管理，支持公农历、自定义重复、多档提醒与仪表盘临期上墙。",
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
			ID:    "group.invest",
			Label: "投资管理",
			Icon:  "Wallet",
			Kind:  KindGroup,
			Children: []*Node{
				{
					ID:          "page.invest.ledger",
					Label:       "持仓管理",
					Icon:        "TrendCharts",
					Kind:        KindPage,
					ViewKey:     "invest-ledger",
					Description: "跨平台记录基金 / 股票持仓，自动补昨日收益，计算累计与年化收益，生成历史分析与 AI 报告。",
				},
				{
					ID:          "page.invest.market",
					Label:       "股票市场",
					Icon:        "DataLine",
					Kind:        KindPage,
					ViewKey:     "invest-market",
					Description: "按上交所、深交所与北交所分类浏览全部在市 A 股，检索代码与名称，可一键加入持仓。",
				},
			},
		},
		{
			ID:    "group.music",
			Label: "音乐",
			Icon:  "Headset",
			Kind:  KindGroup,
			Children: []*Node{
				{
					ID:          "page.music.discover",
					Label:       "发现音乐",
					Icon:        "Compass",
					Kind:        KindPage,
					ViewKey:     "music-discover",
					Description: "发现音乐：热门推荐、个性化推荐、每日推荐与榜单，一次浏览并直接播放。",
				},
				{
					ID:          "page.music.player",
					Label:       "播放",
					Icon:        "VideoPlay",
					Kind:        KindPage,
					ViewKey:     "music-player",
					Description: "播放页左侧展示当前曲目封面、信息与控制，右侧展示带时间轴的逐字歌词。",
				},
				{
					ID:          "page.music.search",
					Label:       "搜索",
					Icon:        "Search",
					Kind:        KindPage,
					ViewKey:     "music-search",
					Description: "按关键词检索曲目，点击结果立即播放；播放器条常驻底部，切换页面不中断。",
				},
				{
					ID:          "page.music.playlists",
					Label:       "歌单",
					Icon:        "List",
					Kind:        KindPage,
					ViewKey:     "music-playlists",
					Description: "浏览「我创建的 / 我收藏的」歌单，进入详情按云端顺序播放全部曲目并调整本地播放队列。",
				},
				{
					ID:          "page.music.liked",
					Label:       "我的喜欢",
					Icon:        "Star",
					Kind:        KindPage,
					ViewKey:     "music-liked",
					Description: "我喜欢的音乐：集中查看红心曲目，保存在本机、离线可看，登录曲库服务账号后尽力同步到云端。",
				},
			},
		},
		{
			ID:    "group.notes",
			Label: "笔记",
			Icon:  "Notebook",
			Kind:  KindGroup,
			Children: []*Node{
				{
					ID:          "page.notes.all",
					Label:       "全部笔记",
					Icon:        "Document",
					Kind:        KindPage,
					ViewKey:     "notes",
					Description: "自由撰写 Markdown 笔记：记录想法与代码片段，粘贴图片、自动生成目录，按标签与全文检索。",
				},
				{
					ID:          "page.notes.trash",
					Label:       "回收站",
					Icon:        "Delete",
					Kind:        KindPage,
					ViewKey:     "notes-trash",
					Description: "已删除的笔记：可恢复或彻底删除，图片资源保留。",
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

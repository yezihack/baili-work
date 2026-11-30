package badge

// Catalog 首版 16 枚徽章（任务 6 / 打卡 10）。判据全部可由现有任务/打卡/专注数据重算。
// 调整名称或阈值时，必须同步前端 utils/badge-rules.js 与对应测试。
var Catalog = []Definition{
	{ID: "todo-first-done", Name: "初露锋芒", Category: CategoryTodo, Description: "完成第一个任务", Icon: "一", Unit: "个任务", Target: 1, metric: metricTodosDone, step: 1},
	{ID: "todo-fifty-done", Name: "百战之姿", Category: CategoryTodo, Description: "累计完成 50 个任务", Icon: "百", Unit: "个任务", Target: 50, metric: metricTodosDone, step: 1},
	{ID: "todo-important-ten", Name: "迎难而上", Category: CategoryTodo, Description: "完成 10 个重要任务", Icon: "艰", Unit: "个任务", Target: 10, metric: metricImportantDone, step: 1},
	{ID: "todo-on-time-ten", Name: "惜时如金", Category: CategoryTodo, Description: "准时完成 10 个任务", Icon: "时", Unit: "个任务", Target: 10, metric: metricOnTimeDone, step: 1},
	{ID: "todo-focus-day", Name: "聚沙成塔", Category: CategoryTodo, Description: "累计专注 24 小时", Icon: "专", Unit: "小时", Target: 24, metric: metricFocusSeconds, step: 3600},
	{ID: "todo-streak-seven", Name: "连战连捷", Category: CategoryTodo, Description: "连续完成 7 天", Icon: "连", Unit: "天", Target: 7, metric: metricBestCompletionStreak, step: 1},

	{ID: "checkin-first", Name: "迈出第一步", Category: CategoryCheckin, Description: "完成首次打卡", Icon: "始", Unit: "次打卡", Target: 1, metric: metricCheckinsTotal, step: 1},
	{ID: "checkin-streak-seven", Name: "七日不辍", Category: CategoryCheckin, Description: "单个目标连续打卡 7 天", Icon: "七", Unit: "天", Target: 7, metric: metricCheckinBestStreak, step: 1},
	{ID: "checkin-streak-thirty", Name: "月度坚守", Category: CategoryCheckin, Description: "单个目标连续打卡 30 天", Icon: "月", Unit: "天", Target: 30, metric: metricCheckinBestStreak, step: 1},
	{ID: "checkin-backfill-ten", Name: "拾遗补缺", Category: CategoryCheckin, Description: "累计补签 10 次", Icon: "补", Unit: "次", Target: 10, metric: metricCheckinBackfills, step: 1},
	{ID: "checkin-three-goals", Name: "三线并进", Category: CategoryCheckin, Description: "同一天为 3 个目标打卡", Icon: "三", Unit: "个目标", Target: 3, metric: metricCheckinSameDay, step: 1},
	{ID: "checkin-goal-complete", Name: "圆满收官", Category: CategoryCheckin, Description: "某个目标在时限内打满天数", Icon: "圆", Unit: "个目标", Target: 1, metric: metricCheckinCompletedGoal, step: 1},

	// 续期成就：同一目标可以多次续期，前四枚按累计续期次数解锁。
	{ID: "checkin-renew-one", Name: "再启新程", Category: CategoryCheckin, Description: "累计续期打卡目标 1 次", Icon: "续", Unit: "次续期", Target: 1, metric: metricCheckinRenewals, step: 1},
	{ID: "checkin-renew-three", Name: "三度扬帆", Category: CategoryCheckin, Description: "累计续期打卡目标 3 次", Icon: "帆", Unit: "次续期", Target: 3, metric: metricCheckinRenewals, step: 1},
	{ID: "checkin-renew-five", Name: "五轮不倦", Category: CategoryCheckin, Description: "累计续期打卡目标 5 次", Icon: "轮", Unit: "次续期", Target: 5, metric: metricCheckinRenewals, step: 1},
	{ID: "checkin-renew-ten", Name: "十期恒心", Category: CategoryCheckin, Description: "累计续期打卡目标 10 次", Icon: "恒", Unit: "次续期", Target: 10, metric: metricCheckinRenewals, step: 1},
}

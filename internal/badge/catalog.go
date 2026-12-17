package badge

// Catalog 24 枚徽章（任务 6 / 打卡 10 / 养生 8）。判据全部可由现有任务/打卡/专注/健康休息数据重算。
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

	// 养生徽章：打通健康管理休息与推迟记录，劳逸结合亦是修行。
	{ID: "health-first-rest", Name: "起身证道", Category: CategoryHealth, Description: "完成首次健康休息，打破椅子封印", Icon: "起", Unit: "次休息", Target: 1, metric: metricHealthRestsTotal, step: 1},
	{ID: "health-sit-thirty", Name: "铁臀破壁", Category: CategoryHealth, Description: "累计完成 30 次久坐起身休息", Icon: "站", Unit: "次久坐", Target: 30, metric: metricHealthSitBreaks, step: 1},
	{ID: "health-water-fifty", Name: "水系修士", Category: CategoryHealth, Description: "累计完成 50 次喝水提醒，吨吨续命", Icon: "水", Unit: "杯水", Target: 50, metric: metricHealthWaterCups, step: 1},
	{ID: "health-eye-fifty", Name: "火眼金睛", Category: CategoryHealth, Description: "累计完成 50 次护眼远眺，明目护道", Icon: "目", Unit: "次护眼", Target: 50, metric: metricHealthEyeRests, step: 1},
	{ID: "health-rest-hour", Name: "摸鱼宗师", Category: CategoryHealth, Description: "累计认真休息满 60 分钟，劳逸皆修行", Icon: "闲", Unit: "分钟", Target: 60, metric: metricHealthRestSeconds, step: 60},
	{ID: "health-trifecta-day", Name: "养生大满贯", Category: CategoryHealth, Description: "同一天内完成久坐、喝水、护眼三项休息", Icon: "全", Unit: "天", Target: 1, metric: metricHealthTrifectaDays, step: 1},
	{ID: "health-streak-seven", Name: "七日养生诀", Category: CategoryHealth, Description: "连续 7 天均有完成健康休息", Icon: "养", Unit: "天", Target: 7, metric: metricHealthBestStreak, step: 1},
	{ID: "health-snooze-ten", Name: "再写一行", Category: CategoryHealth, Description: "累计推迟提醒 10 次（下次一定按时歇）", Icon: "拖", Unit: "次推迟", Target: 10, metric: metricHealthSnoozes, step: 1},
}

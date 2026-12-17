// Package badge 提供任务、打卡与健康养生荣誉的记录与判定。
//
// 徽章不发放灵石/修为、不写流水账、不影响境界；它只记录达成时刻并供修行页展示。
// 判定所需指标全部从现有表的当前数据重算，本包不反向依赖 todo / checkin / health 包。
package badge

// 分类常量。任务、打卡与养生各成一组，便于前端分组与筛选。
const (
	CategoryTodo    = "todo"
	CategoryCheckin = "checkin"
	CategoryHealth  = "health"
)

// metric 是判定条件读取的指标键，仅用于 Go 侧规则，不下发前端。
type metric string

const (
	metricTodosDone            metric = "todos_done"
	metricImportantDone        metric = "important_done"
	metricOnTimeDone           metric = "on_time_done"
	metricFocusSeconds         metric = "focus_seconds"
	metricBestCompletionStreak metric = "completion_streak"
	metricCheckinsTotal        metric = "checkins_total"
	metricCheckinBestStreak    metric = "checkin_streak"
	metricCheckinBackfills     metric = "checkin_backfills"
	metricCheckinSameDay       metric = "checkin_same_day"
	metricCheckinCompletedGoal metric = "checkin_completed_goal"
	metricCheckinRenewals      metric = "checkin_renewals"
	metricHealthRestsTotal     metric = "health_rests_total"
	metricHealthSitBreaks      metric = "health_sit_breaks"
	metricHealthWaterCups      metric = "health_water_cups"
	metricHealthEyeRests       metric = "health_eye_rests"
	metricHealthRestSeconds    metric = "health_rest_seconds"
	metricHealthTrifectaDays   metric = "health_trifecta_days"
	metricHealthBestStreak     metric = "health_best_streak"
	metricHealthSnoozes        metric = "health_snoozes"
)

// Definition 一枚徽章的静态定义。Step 把原始指标换算成展示单位（专注秒 → 小时）。
type Definition struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Category    string `json:"category"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	Unit        string `json:"unit"`
	Target      int64  `json:"target"`

	metric metric
	step   int64
}

// Status 一枚徽章对当前用户的展示状态。
type Status struct {
	Definition
	Earned   bool  `json:"earned"`
	EarnedAt int64 `json:"earnedAt"`
	Progress int64 `json:"progress"`
}

// Summary 徽章墙的完整数据：目录、达成状态与总数。
type Summary struct {
	Earned int      `json:"earned"`
	Total  int      `json:"total"`
	Badges []Status `json:"badges"`
}

// Award 一次获得记录。badge_id 唯一，重复达标不改写获得时刻。
type Award struct {
	BadgeID   string `json:"badgeId"`
	AwardedAt int64  `json:"awardedAt"`
	Detail    string `json:"detail"`
}

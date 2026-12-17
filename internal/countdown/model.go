// Package countdown 实现 TODO 分组下独立的倒计时领域模块（日程 / 纪念日 / 生日 / 倒数日）。
//
// 本包仅依赖标准库、modernc.org/sqlite 与 github.com/6tail/lunar-go，严禁依赖
// internal/todo、internal/game 或 internal/checkin（见 ADR-0010 与 check-conventions.mjs）。
package countdown

import "time"

// Category 倒计时类别。
type Category string

const (
	CategorySchedule    Category = "schedule"    // 日程
	CategoryAnniversary Category = "anniversary" // 纪念日
	CategoryBirthday    Category = "birthday"    // 生日
	CategoryCountdown   Category = "countdown"   // 倒数日
)

// CalendarType 历法类型。
type CalendarType string

const (
	CalendarSolar CalendarType = "solar" // 公历
	CalendarLunar CalendarType = "lunar" // 农历
)

// RepeatMode 重复模式。
type RepeatMode string

const (
	RepeatNone     RepeatMode = "none"     // 不重复
	RepeatDaily    RepeatMode = "daily"    // 每天
	RepeatWeekdays RepeatMode = "weekdays" // 周一至周五
	RepeatMonthly  RepeatMode = "monthly"  // 每月
	RepeatYearly   RepeatMode = "yearly"   // 每年
	RepeatCustom   RepeatMode = "custom"   // 自定义
)

// CustomFreq 自定义重复的频率单位。
type CustomFreq string

const (
	FreqDay   CustomFreq = "day"   // 天
	FreqWeek  CustomFreq = "week"  // 周
	FreqMonth CustomFreq = "month" // 月
	FreqYear  CustomFreq = "year"  // 年
)

// MonthRuleMode 按月自定义的子模式。
type MonthRuleMode string

const (
	MonthByDay        MonthRuleMode = "by_day"         // 每月第几日（可多选）
	MonthByNthWeekday MonthRuleMode = "by_nth_weekday" // 每月第几个周几（仅公历）
)

// YearRuleMode 按年自定义的子模式。
type YearRuleMode string

const (
	YearByDate       YearRuleMode = "by_date"        // 指定月份 + 起始日（农历沿用起始月日）
	YearByNthWeekday YearRuleMode = "by_nth_weekday" // 指定月份 + 第几个周几（仅公历）
)

// EndType 结束重复条件。
type EndType string

const (
	EndNever EndType = "never" // 永不
	EndUntil EndType = "until" // 截止日期（YYYY-MM-DD，含当天）
	EndCount EndType = "count" // 次数（1~99，含首次发生本身）
)

// ReminderUnit 提醒提前量单位。
type ReminderUnit string

const (
	UnitMinute ReminderUnit = "minute"
	UnitHour   ReminderUnit = "hour"
	UnitDay    ReminderUnit = "day"
	UnitWeek   ReminderUnit = "week"
)

// 派生运行态常量。
const (
	StateUpcoming = "upcoming" // 未到，展示「还有 N 天」
	StateToday    = "today"    // 今天发生
	StateCountup  = "countup"  // 非重复纪念日/倒数日已过，转正数日「已过去 N 天」
	StateFinished = "finished" // 已结束（非重复日程/生日已过，或重复已达上限）
	StateArchived = "archived" // 用户手动归档
)

// 仪表盘上墙原因常量。
const (
	DashboardReasonToday    = "today"
	DashboardReasonSoon     = "soon"
	DashboardReasonReminder = "reminder"
	DashboardReasonPinned   = "pinned"
)

// 领域边界常量。
const (
	MinSolarYear      = 1900
	MaxSolarYear      = 2199
	MinLunarYear      = 1900
	MaxLunarYear      = 2100
	MinRepeatInterval = 1
	MaxRepeatInterval = 99
	MinRepeatCount    = 1
	MaxRepeatCount    = 99
	MaxReminders      = 5
	MaxReminderDays   = 365
	MaxTitleRunes     = 120
	MaxNoteRunes      = 4000
	AllDayAnchorHour  = 9
	DashboardSoonDays = 7
	dateLayout        = "2006-01-02"
)

// RecurrenceRule 描述一条倒计时的重复规则与结束条件。
type RecurrenceRule struct {
	Mode       RepeatMode    `json:"mode"`
	Freq       CustomFreq    `json:"freq,omitempty"`
	Interval   int           `json:"interval,omitempty"`
	Weekdays   []int         `json:"weekdays,omitempty"`   // 1=周一 .. 7=周日
	MonthMode  MonthRuleMode `json:"monthMode,omitempty"`  // by_day / by_nth_weekday
	MonthDays  []int         `json:"monthDays,omitempty"`  // 1..31（农历 1..30）
	YearMode   YearRuleMode  `json:"yearMode,omitempty"`   // by_date / by_nth_weekday
	YearMonths []int         `json:"yearMonths,omitempty"` // 1..12
	NthWeek    int           `json:"nthWeek,omitempty"`    // 1..4 或 -1（最后一个）
	NthWeekday int           `json:"nthWeekday,omitempty"` // 1=周一 .. 7=周日
	EndType    EndType       `json:"endType,omitempty"`    // never / until / count
	EndUntil   string        `json:"endUntil,omitempty"`   // YYYY-MM-DD
	EndCount   int           `json:"endCount,omitempty"`   // 1..99
}

// Reminder 描述一条提醒配置（支持预设与自定义，单条倒计时最多 5 条）。
type Reminder struct {
	Preset string       `json:"preset,omitempty"` // at_start / 5m / 10m / 15m / 30m / 1h / 1d / 2d / 1w / custom
	Value  int          `json:"value"`            // >= 0（at_start 为 0）
	Unit   ReminderUnit `json:"unit"`             // minute / hour / day / week
}

// OffsetSec 返回本条提醒相对发生时刻的提前秒数。
func (r Reminder) OffsetSec() int64 {
	if r.Value <= 0 {
		return 0
	}
	v := int64(r.Value)
	switch r.Unit {
	case UnitMinute:
		return v * 60
	case UnitHour:
		return v * 3600
	case UnitDay:
		return v * 86400
	case UnitWeek:
		return v * 7 * 86400
	default:
		return 0
	}
}

// Countdown 持久化在工作台库的倒计时实体。
type Countdown struct {
	ID             int64          `json:"id"`
	Title          string         `json:"title"`
	Category       Category       `json:"category"`
	CalendarType   CalendarType   `json:"calendarType"`
	AllDay         bool           `json:"allDay"`
	TargetYear     int            `json:"targetYear"`
	TargetMonth    int            `json:"targetMonth"`
	TargetDay      int            `json:"targetDay"`
	TargetLeap     bool           `json:"targetLeap"`
	TimeOfDay      string         `json:"timeOfDay"`      // "HH:MM" 或 ""（全天）
	StartSolarDate string         `json:"startSolarDate"` // 基准公历日 "YYYY-MM-DD"
	Recurrence     RecurrenceRule `json:"recurrence"`
	Reminders      []Reminder     `json:"reminders"`
	Pinned         bool           `json:"pinned"`
	Note           string         `json:"note"`
	CreatedAt      int64          `json:"createdAt"`
	UpdatedAt      int64          `json:"updatedAt"`
	ArchivedAt     int64          `json:"archivedAt"`
}

// Input 创建或更新倒计时时的请求体。
type Input struct {
	Title        string         `json:"title"`
	Category     Category       `json:"category"`
	CalendarType CalendarType   `json:"calendarType"`
	AllDay       bool           `json:"allDay"`
	TargetYear   int            `json:"targetYear"`
	TargetMonth  int            `json:"targetMonth"`
	TargetDay    int            `json:"targetDay"`
	TargetLeap   bool           `json:"targetLeap"`
	TimeOfDay    string         `json:"timeOfDay"`
	Recurrence   RecurrenceRule `json:"recurrence"`
	Reminders    []Reminder     `json:"reminders"`
	Pinned       bool           `json:"pinned"`
	Note         string         `json:"note"`
}

// Detail 供列表页与仪表盘渲染的完整倒计时视图（单一真相源由后端计算）。
type Detail struct {
	Countdown
	NextOccurrenceAt   int64  `json:"nextOccurrenceAt"`   // 下次发生时刻（unix 秒），0 表示无后续
	NextSolarDate      string `json:"nextSolarDate"`      // YYYY-MM-DD
	NextLunarLabel     string `json:"nextLunarLabel"`     // 如 "八月十五" / "闰四月初八"
	StartLunarLabel    string `json:"startLunarLabel"`    // 基准日完整农历文案，如 "一九九五年八月十五"
	DaysRemaining      int    `json:"daysRemaining"`      // >0 还有 N 天；0 今天；<0 正数日已过天数取负
	ElapsedDays        int    `json:"elapsedDays"`        // 正数日模式下已过去的天数（>0）
	State              string `json:"state"`              // upcoming / today / countup / finished / archived
	CycleNumber        int    `json:"cycleNumber"`        // 历史年份生日满 N 岁 / 纪念日第 N 周年
	OccurrenceIndex    int    `json:"occurrenceIndex"`    // 次数限制模式下的当前序号（1..endCount）
	DashboardEligible  bool   `json:"dashboardEligible"`  // 是否满足仪表盘智能上墙条件
	DashboardReason    string `json:"dashboardReason"`    // today / soon / reminder / pinned / ""
	EarliestReminderAt int64  `json:"earliestReminderAt"` // 下次发生的最早提醒时间戳（0 表示无提醒）
}

// PreviewOccurrence 编辑弹窗实时展示的未来触发日期预览。
type PreviewOccurrence struct {
	SolarDate   string `json:"solarDate"`
	TimeOfDay   string `json:"timeOfDay"`
	LunarLabel  string `json:"lunarLabel"`
	CycleNumber int    `json:"cycleNumber"`
	Index       int    `json:"index"`
	At          int64  `json:"at"`
}

// CalendarOccurrence 投影到「TODO · 日历」月历格中的单次发生。
type CalendarOccurrence struct {
	CountdownID  int64        `json:"countdownId"`
	Title        string       `json:"title"`
	Category     Category     `json:"category"`
	Date         string       `json:"date"` // YYYY-MM-DD
	TimeOfDay    string       `json:"timeOfDay"`
	AllDay       bool         `json:"allDay"`
	CalendarType CalendarType `json:"calendarType"`
	LunarLabel   string       `json:"lunarLabel"`
	CycleNumber  int          `json:"cycleNumber"`
	Note         string       `json:"note"`
}

// DueReminder 一条已到点且已原子认领（去重落库）的待发送提醒。
type DueReminder struct {
	CountdownID  int64    `json:"countdownId"`
	Title        string   `json:"title"`
	Category     Category `json:"category"`
	AllDay       bool     `json:"allDay"`
	OccurrenceAt int64    `json:"occurrenceAt"`
	SolarDate    string   `json:"solarDate"`
	TimeOfDay    string   `json:"timeOfDay"`
	LunarLabel   string   `json:"lunarLabel"`
	CycleNumber  int      `json:"cycleNumber"`
	OffsetSec    int64    `json:"offsetSec"`
	Reminder     Reminder `json:"reminder"`
}

// Occurrence 内部发生点结构，保留公历日期、触发时刻与序号信息。
type Occurrence struct {
	Date        civilDate
	At          int64
	CycleNumber int
	Index       int
	LunarLabel  string
}

// IsValidCategory 判断类别合法性。
func IsValidCategory(c Category) bool {
	switch c {
	case CategorySchedule, CategoryAnniversary, CategoryBirthday, CategoryCountdown:
		return true
	}
	return false
}

// IsValidCalendarType 判断历法合法性。
func IsValidCalendarType(c CalendarType) bool {
	return c == CalendarSolar || c == CalendarLunar
}

// civilDate 无时区偏移风险的自然日表示。
type civilDate struct {
	y int
	m int
	d int
}

func (c civilDate) String() string {
	return time.Date(c.y, time.Month(c.m), c.d, 0, 0, 0, 0, time.UTC).Format(dateLayout)
}

func (c civilDate) before(o civilDate) bool {
	if c.y != o.y {
		return c.y < o.y
	}
	if c.m != o.m {
		return c.m < o.m
	}
	return c.d < o.d
}

func (c civilDate) after(o civilDate) bool {
	return o.before(c)
}

func (c civilDate) equal(o civilDate) bool {
	return c.y == o.y && c.m == o.m && c.d == o.d
}

func (c civilDate) addDays(n int) civilDate {
	t := time.Date(c.y, time.Month(c.m), c.d+n, 0, 0, 0, 0, time.UTC)
	return civilDate{y: t.Year(), m: int(t.Month()), d: t.Day()}
}

// weekdayISO 返回 ISO 星期：1=周一 .. 7=周日。
func (c civilDate) weekdayISO() int {
	w := int(time.Date(c.y, time.Month(c.m), c.d, 0, 0, 0, 0, time.UTC).Weekday())
	if w == 0 {
		return 7
	}
	return w
}

// daysBetween 返回 b - a 的自然日差（DST 无关）。
func daysBetween(a, b civilDate) int {
	ta := time.Date(a.y, time.Month(a.m), a.d, 0, 0, 0, 0, time.UTC)
	tb := time.Date(b.y, time.Month(b.m), b.d, 0, 0, 0, 0, time.UTC)
	return int(tb.Sub(ta) / (24 * time.Hour))
}

func civilDateOf(t time.Time) civilDate {
	return civilDate{y: t.Year(), m: int(t.Month()), d: t.Day()}
}

func daysInSolarMonth(year, month int) int {
	return time.Date(year, time.Month(month+1), 0, 0, 0, 0, 0, time.UTC).Day()
}

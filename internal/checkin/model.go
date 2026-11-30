// Package checkin 实现与 TODO 任务完全独立的打卡模块。
//
// 打卡目标自带标题与时限，不引用 todos 表；每天每个目标最多一条记录，
// 可补签过去日期、可撤销。奖励走游戏化账本，本包只依赖窄接口 AwardSink。
package checkin

const (
	// MinDurationDays / MaxDurationDays 时限边界（自然日）。
	MinDurationDays = 1
	MaxDurationDays = 3650
	// DefaultDurationDays 快速录入默认时限。
	DefaultDurationDays = 7
	dateLayout          = "2006-01-02"

	// 一次打卡命中的发放阶段。base 每次都有，其余阶段每周期最多一次。
	StageBase       = "base"
	StageStreak3    = "streak3"
	StageMilestone  = "milestone"
	StageCompletion = "completion"
	// legacyAwardedRecordID 表示升级前已达成的阶段：标为已达成但不补发。
	legacyAwardedRecordID int64 = -1
)

// Goal 一个独立的打卡目标。时限从 StartDay 起算，EndDay 为含当天的最后一天。
// RenewCount 记录该目标累计续期次数，游戏重置不清零。
type Goal struct {
	ID           int64  `json:"id"`
	Title        string `json:"title"`
	DurationDays int    `json:"durationDays"`
	StartDay     string `json:"startDay"`
	EndDay       string `json:"endDay"`
	CreatedAt    int64  `json:"createdAt"`
	ArchivedAt   int64  `json:"archivedAt"`
	RenewCount   int64  `json:"renewCount"`
}

// Archived 是否已归档（归档后不再出现在默认列表，热力图仍统计历史）。
func (g Goal) Archived() bool { return g.ArchivedAt > 0 }

// Record 一个自然日的打卡记录。金额是当时快照，撤销按原额冲正。
type Record struct {
	ID                  int64  `json:"id"`
	GoalID              int64  `json:"goalId"`
	Day                 string `json:"day"`
	At                  int64  `json:"at"`
	Backfill            bool   `json:"backfill"`
	Streak              int    `json:"streak"`
	Stone               int64  `json:"stone"`
	Cultivation         int64  `json:"cultivation"`
	StoneLedgerID       int64  `json:"stoneLedgerId"`
	CultivationLedgerID int64  `json:"cultivationLedgerId"`
}

// AwardPreview 下一次打卡预计奖励。
type AwardPreview struct {
	Streak      int   `json:"streak"`
	Stone       int64 `json:"stone"`
	Cultivation int64 `json:"cultivation"`
}

// GoalDetail 卡片渲染所需的完整状态。
type GoalDetail struct {
	Goal          Goal         `json:"goal"`
	Records       []Record     `json:"records"`
	CurrentStreak int          `json:"currentStreak"`
	BestStreak    int          `json:"bestStreak"`
	CheckedToday  bool         `json:"checkedToday"`
	NextAward     AwardPreview `json:"nextAward"`
	// RemainingDays 时限剩余天数，已到期为 0。
	RemainingDays int `json:"remainingDays"`
	// ElapsedDays 已走过天数（含今天），用于进度条。
	ElapsedDays int `json:"elapsedDays"`
	// Progress 时限进度 0~1。
	Progress float64 `json:"progress"`
}

// HeatCell 热力图单日数据，date 为 YYYY-MM-DD。
type HeatCell struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

// Heatmap 全部打卡目标的年度贡献热力图。
type Heatmap struct {
	Heatmap   []HeatCell `json:"heatmap"`
	HeatStart string     `json:"heatStart"`
	HeatEnd   string     `json:"heatEnd"`
	Total     int        `json:"total"`
}

// Credit 一次打卡发奖结果；流水行 ID 供撤销冲正定位。
type Credit struct {
	Stone               int64
	Cultivation         int64
	StoneLedgerID       int64
	CultivationLedgerID int64
}

// AwardContext 一次打卡发奖的业务上下文；Stages 由打卡模块按目标周期判定。
type AwardContext struct {
	RecordID int64
	GoalID   int64
	Streak   int
	Day      string
	At       int64
	Stages   []string
}

// AwardSink 把打卡事件翻译成灵石/修为流水。由 app 层装配，checkin 不依赖 game。
type AwardSink interface {
	// Preview 只算数不写库，返回基础发放。
	Preview(streak int) (stone, cultivation int64)
	// Credit 发放一次打卡及其命中的阶段；recordID 是本条记录的唯一 ID，作幂等键。
	Credit(ctx AwardContext) (Credit, error)
	// Reverse 按原流水行 ID 追加负向冲正流水。
	Reverse(record Record, at int64) error
}

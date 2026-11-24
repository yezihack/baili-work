package game

// 灵石（可消费）与修为（只增）是两种独立的数值，绝不共用同一种货币。
const (
	CurrencyStone       = "stone"
	CurrencyCultivation = "cultivation"
)

// 流水的 kind 与 reason。kind 描述资金方向，reason 描述业务来源。
const (
	KindEarn  = "earn"
	KindSpend = "spend"

	ReasonTaskDone         = "task_done"
	ReasonTaskDoneReversal = "task_done_reversal"
	ReasonCheckin          = "checkin"
	ReasonCheckinReversal  = "checkin_reversal"
	ReasonFocus            = "focus"
	ReasonStarter          = "starter"
	ReasonRedeem           = "redeem"
)

// 引用对象类型，配合 RefID 定位来源。
const (
	RefTypeTodo       = "todo"
	RefTypeReward     = "reward"
	RefTypeRedemption = "redemption"
	RefTypeSystem     = "system"
)

// 兑换状态。
const (
	RedemptionPending   = "pending"
	RedemptionFulfilled = "fulfilled"
)

// 数值常量：集中定义，便于按实际使用数据微调。
const (
	StarterStone       int64 = 50
	FocusBlockSec      int64 = 24 * 60 * 60 // 跨会话累计满 24 小时发一块
	FocusStone         int64 = 1
	FocusCultivation   int64 = 1    // 参考基准 0.5 修为，按整数进位为 1
	OnTimeBonusPermill int64 = 1200 // 千分比：1200 = 1.2 倍
)

// Realm 境界阶梯，按修为阈值升序。阈值 0 为练气，登顶后不再有下一境。
type Realm struct {
	Name  string
	At    int64
	Index int
}

// Realms 全部境界。修为只增，境界只能前移。
// 难度按倍率累乘：筑基 100 起步，之后每级门槛依次 ×4、×8、×16。
var Realms = []Realm{
	{Name: "练气", At: 0, Index: 0},
	{Name: "筑基", At: 100, Index: 1},
	{Name: "结丹", At: 400, Index: 2},
	{Name: "元婴", At: 3200, Index: 3},
	{Name: "化神", At: 51200, Index: 4},
}

// DoneAward 按优先级（1 次要 / 2 一般 / 3 重要）的一次完成发放量。
type DoneAward struct {
	Stone       int64
	Cultivation int64
}

// DoneAwards 下标即优先级；越界一律按最低档处理。
var DoneAwards = []DoneAward{
	{},
	{Stone: 10, Cultivation: 5},
	{Stone: 25, Cultivation: 15},
	{Stone: 60, Cultivation: 40},
}

// 独立打卡发放：每次有效打卡固定基础量，阶段达成时额外叠加一次性发放。
const (
	CheckinBaseStone       int64 = 2
	CheckinBaseCultivation int64 = 1

	CheckinStageBase       = "base"
	CheckinStageStreak3    = "streak3"
	CheckinStageMilestone  = "milestone"
	CheckinStageCompletion = "completion"

	CheckinStreak3Stone          int64 = 4
	CheckinStreak3Cultivation    int64 = 2
	CheckinMilestoneStone        int64 = 8
	CheckinMilestoneCultivation  int64 = 4
	CheckinCompletionStone       int64 = 10
	CheckinCompletionCultivation int64 = 5
)

// CheckinAward 返回每次有效打卡的基础发放；保留 streak 入参只为兼容既有调用点。
func CheckinAward(_ int) (stone, cultivation int64) {
	return CheckinBaseStone, CheckinBaseCultivation
}

// CheckinAwardForStages 汇总一次打卡命中的全部发放阶段。
func CheckinAwardForStages(stages []string) (stone, cultivation int64) {
	stone, cultivation = CheckinAward(0)
	for _, stage := range stages {
		switch stage {
		case CheckinStageStreak3:
			stone += CheckinStreak3Stone
			cultivation += CheckinStreak3Cultivation
		case CheckinStageMilestone:
			stone += CheckinMilestoneStone
			cultivation += CheckinMilestoneCultivation
		case CheckinStageCompletion:
			stone += CheckinCompletionStone
			cultivation += CheckinCompletionCultivation
		}
	}
	return stone, cultivation
}

// pairEntry 一次发放中的单币种分量。
type pairEntry struct {
	currency string
	amount   int64
	suffix   string
}

// awardPair 把（灵石, 修为）拆成两条流水的统一形状，供完成/专注共用。
func awardPair(stone, cultivation int64) [2]pairEntry {
	return [2]pairEntry{
		{CurrencyStone, stone, CurrencyStone},
		{CurrencyCultivation, cultivation, CurrencyCultivation},
	}
}

// Profile 修行档案：全部由流水派生，不落库。
type Profile struct {
	Stone         int64   `json:"stone"`
	Cultivation   int64   `json:"cultivation"`
	Realm         string  `json:"realm"`
	RealmIndex    int     `json:"realmIndex"`
	RealmProgress float64 `json:"realmProgress"`
	NextRealmAt   int64   `json:"nextRealmAt"`
	CurrentStreak int     `json:"currentStreak"`
	BestStreak    int     `json:"bestStreak"`
}

// LedgerEntry 一笔流水。append-only：写入后不修改、不删除。
type LedgerEntry struct {
	ID       int64  `json:"id"`
	At       int64  `json:"at"`
	Kind     string `json:"kind"`
	Currency string `json:"currency"`
	Amount   int64  `json:"amount"`
	Reason   string `json:"reason"`
	RefType  string `json:"refType"`
	RefID    int64  `json:"refId"`
	Priority int    `json:"priority"`
	Meta     string `json:"meta"`
}

// Reward 一项可兑换的奖励。删除通过归档实现，历史兑换靠快照保留。
type Reward struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	Cost      int64  `json:"cost"`
	Icon      string `json:"icon"`
	Preset    bool   `json:"preset"`
	SortOrder int64  `json:"sortOrder"`
	Archived  bool   `json:"archived"`
}

// Redemption 一次兑换。两步：先 pending，用户实际享受后 fulfilled。
type Redemption struct {
	ID          int64  `json:"id"`
	RewardID    int64  `json:"rewardId"`
	Title       string `json:"title"`
	Cost        int64  `json:"cost"`
	Status      string `json:"status"`
	CreatedAt   int64  `json:"createdAt"`
	FulfilledAt int64  `json:"fulfilledAt"`
}

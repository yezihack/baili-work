// Package todo 个人 TODO 领域包：任务与子任务的树形管理 + 完成度统计。
//
// 持久化使用 modernc.org/sqlite（纯 Go，无 CGO）。工作台库模式下通过 NewWithDB
// 复用 store 的共享 *sql.DB，New(path) 仅供单测独立使用。
// 时间戳统一以「unix 秒」整型落库，避免不同 locale 下日期解析的歧义。
package todo

// 优先级取值。数字越大越重要，用于「任务列表」看板的分列与配色。
const (
	PriorityMinor     = 1 // 次要（默认，最低）
	PriorityNormal    = 2 // 一般
	PriorityImportant = 3 // 重要（最高）
)

// 任务状态。status 列是唯一真相源，done 列仅作兼容镜像（同一条 UPDATE 里同步写）。
//
//	todo    待办（默认）
//	done    已完成
//	dropped 已放弃：中途不做了，不再计入完成度与挂起天数，可恢复
//	frozen  已冻结：挂起封存，语义同放弃但不表示「不做」，可恢复
//	failed  已失败：开始计时后计划时间用完仍未完成，用户判定失败，可恢复
//
// 只有 todo / done 参与完成度分母；dropped / frozen / failed 单独折叠展示。
//
// 「进行中」不是独立状态：仍是 status=todo，靠 started_at > 0 标记（见 Task.StartedAt），
// 这样所有既有的「在办」查询、完成度口径、封存级联都不用改。
const (
	StatusTodo    = "todo"
	StatusDone    = "done"
	StatusDropped = "dropped"
	StatusFrozen  = "frozen"
	StatusFailed  = "failed"
)

// 进行中会话的参数。
const (
	// DefaultFocusSec 没有截止时刻时，开始任务给的默认计划时长（25 分钟番茄钟）。
	DefaultFocusSec = int64(25 * 60)
	// MinFocusSec 计划时长下限：截止只剩几秒时也至少给 1 分钟，避免一按开始就「到点」。
	MinFocusSec = int64(60)
	// MaxFocusExtendSec 单次追加时长的上限：与到点弹窗滑块的最高档一致（48 小时）。
	// 滑块是离散档位而非自由输入，不存在误输入推到很远的情形。
	MaxFocusExtendSec = int64(48 * 60 * 60)
)

// IsValidStatus 判断状态取值是否合法。
func IsValidStatus(s string) bool {
	switch s {
	case StatusTodo, StatusDone, StatusDropped, StatusFrozen, StatusFailed:
		return true
	}
	return false
}

// IsClosedStatus 判断是否为「不参与完成度」的封存类状态。
func IsClosedStatus(s string) bool {
	return s == StatusDropped || s == StatusFrozen || s == StatusFailed
}

// Task 单条待办。parent_id 为 0 表示根任务；子任务通过 parent_id 指向父任务形成树。
type Task struct {
	ID        int64  `json:"id"`
	ParentID  int64  `json:"parentId"`
	Title     string `json:"title"`
	Done      bool   `json:"done"`      // 由 Status 派生（status == done），保留以兼容前端既有渲染
	Status    string `json:"status"`    // todo / done / dropped / frozen / failed
	CreatedAt int64  `json:"createdAt"` // unix 秒
	DoneAt    int64  `json:"doneAt"`    // unix 秒；0 表示未完成
	OrderNo   int64  `json:"orderNo"`   // 同层排序权重（越大越靠前；默认取创建时刻）
	Note      string `json:"note"`      // 备注（可选，最多 32K 字）
	DueAt     int64  `json:"dueAt"`     // 截止时刻（unix 秒）；0 表示无截止日期
	Priority  int    `json:"priority"`  // 优先级：1 次要 / 2 一般 / 3 重要
	DroppedAt int64  `json:"droppedAt"` // 放弃时刻（unix 秒）；0 表示未放弃
	FrozenAt  int64  `json:"frozenAt"`  // 冻结时刻（unix 秒）；0 表示未冻结
	FailedAt  int64  `json:"failedAt"`  // 失败时刻（unix 秒）；0 表示未失败

	// StartedAt / FocusSec 描述「进行中」会话：开始计时的时刻与本次计划总时长（秒）。
	// StartedAt == 0 表示没在计时；进度与倒计时都由这两个值算，改截止日期不会打断已开始的会话。
	StartedAt int64 `json:"startedAt"`
	FocusSec  int64 `json:"focusSec"`

	// FocusTotalSec 是跨会话累计的专注秒数，不含当前正在进行的会话。
	// 每次暂停 / 完成 / 封存离开在办时把本次会话的实际用时累加进来；
	// 当前会话的用时由前端实时叠加到这个值上展示，不落库。
	FocusTotalSec int64 `json:"focusTotalSec"`
}

// Running 判断任务是否处于「进行中」（未完成且已开始计时）。
func (t Task) Running() bool {
	return t.StartedAt > 0 && t.Status == StatusTodo
}

// FocusExpiredAt 返回本次会话的到点时刻（unix 秒）；没在计时返回 0。
func (t Task) FocusExpiredAt() int64 {
	if !t.Running() || t.FocusSec <= 0 {
		return 0
	}
	return t.StartedAt + t.FocusSec
}

// TaskNode 树形节点，前端递归渲染。
type TaskNode struct {
	Task
	Children []*TaskNode `json:"children"`
}

// AgeBucket 未完成任务按「已挂起天数」分桶。
type AgeBucket struct {
	Label string `json:"label"`
	Count int    `json:"count"`
}

// DailyCount 某一天的计数（完成 / 新建），用于趋势折线。
type DailyCount struct {
	Date  string `json:"date"` // MM-DD
	Count int    `json:"count"`
}

// HeatCell 热力图的单日数据。date 用 YYYY-MM-DD，供 ECharts calendar 直接消费。
type HeatCell struct {
	Date  string `json:"date"` // YYYY-MM-DD
	Count int    `json:"count"`
}

// PriorityBucket 按优先级统计在办任务的完成情况，供堆叠柱状图使用。
type PriorityBucket struct {
	Priority int `json:"priority"` // 1 次要 / 2 一般 / 3 重要
	Total    int `json:"total"`    // 该优先级在办任务数（todo + done）
	Done     int `json:"done"`     // 其中已完成
	Todo     int `json:"todo"`     // 其中待办
}

// DueBucket 未完成任务的截止健康度分组：按「距现在还剩多久」分档，
// 已逾期单列，让「今天到期」与「早就该做完的」不会糊在一起。
type DueBucket struct {
	Key   string `json:"key"` // overdue / today / d3 / d7 / later / none
	Label string `json:"label"`
	Count int    `json:"count"`
}

// Stats 统计聚合结果，供前端图表直接使用。
//
// 口径：Total = todo + done，只统计「在办」任务；Dropped / Frozen / Failed 单列，
// 既不进完成度分母，也不进「未完成挂起天数」分桶。比率类指标（OnTimeRate 等）
// 全部在 0~1 区间，前端自行乘 100 展示，避免一个字段两种含义。
type Stats struct {
	Total              int `json:"total"`              // 任务总数（todo + done，含子任务）
	Done               int `json:"done"`               // 已完成数
	Unfinished         int `json:"unfinished"`         // 未完成数（status=todo）
	Dropped            int `json:"dropped"`            // 已放弃数（不计入完成度）
	Frozen             int `json:"frozen"`             // 已冻结数（不计入完成度）
	Failed             int `json:"failed"`             // 已失败数（不计入完成度）
	Running            int `json:"running"`            // 进行中数（status=todo 且已开始计时）
	CompletedYesterday int `json:"completedYesterday"` // 昨日完成
	CreatedYesterday   int `json:"createdYesterday"`   // 昨日新建
	CompletedLast7Days int `json:"completedLast7Days"` // 近 7 天完成
	CompletedPrev7Days int `json:"completedPrev7Days"` // 前 7 天完成（用于环比）
	CreatedLast7Days   int `json:"createdLast7Days"`   // 近 7 天新建

	UnfinishedByAge     []AgeBucket  `json:"unfinishedByAge"`     // 未完成按挂起天数分桶
	UnfinishedWithin3d  int          `json:"unfinishedWithin3d"`  // 未完成且挂起 ≤3 天
	UnfinishedWithin7d  int          `json:"unfinishedWithin7d"`  // 未完成且挂起 ≤7 天
	UnfinishedWithin30d int          `json:"unfinishedWithin30d"` // 未完成且挂起 ≤30 天
	AvgAgeDays          float64      `json:"avgAgeDays"`          // 未完成任务的平均挂起天数
	DailyCompleted      []DailyCount `json:"dailyCompleted"`      // 近 14 天每日完成数
	DailyCreated        []DailyCount `json:"dailyCreated"`        // 近 14 天每日新建数

	Heatmap   []HeatCell `json:"heatmap"`   // 近一年（53 周）每日完成数，按周对齐到周日
	HeatStart string     `json:"heatStart"` // 热力图起始日 YYYY-MM-DD
	HeatEnd   string     `json:"heatEnd"`   // 热力图结束日 YYYY-MM-DD

	ByPriority []PriorityBucket `json:"byPriority"` // 按优先级统计在办任务
	DueHealth  []DueBucket      `json:"dueHealth"`  // 未完成任务的截止健康度
	// OverdueUnfinished 已逾期未完成数（DueHealth 里 overdue 档的重复字段，方便前端直接取）。
	OverdueUnfinished int `json:"overdueUnfinished"`

	CurrentStreak int     `json:"currentStreak"` // 当前连续完成天数（今天没完成则从昨天起算）
	BestStreak    int     `json:"bestStreak"`    // 历史最长连续完成天数
	ActiveDays30  int     `json:"activeDays30"`  // 近 30 天里有完成记录的天数
	AvgCycleHours float64 `json:"avgCycleHours"` // 已完成任务「创建→完成」平均耗时（小时）
	// MedianCycleHours 同一批任务耗时中位数，抗极端值，和平均值一起看更有说服力。
	MedianCycleHours float64 `json:"medianCycleHours"`
	DueDone          int     `json:"dueDone"`    // 设了截止日期且已完成的样本数
	OnTimeDone       int     `json:"onTimeDone"` // 其中在截止前完成（守约）
	OnTimeRate       float64 `json:"onTimeRate"` // 守约率 = OnTimeDone / DueDone（0~1）
}

// ListOptions 任务查询条件，零值表示全部返回。由 List(opts...) 使用，
// 主列表（树形渲染）传零值，搜索 / 提醒调度传具体条件。
type ListOptions struct {
	Search      string `json:"search"`       // 标题或备注模糊匹配
	UndoneOnly  bool   `json:"undone_only"`  // 仅未完成
	DoneOnly    bool   `json:"done_only"`    // 仅已完成
	HasDue      bool   `json:"has_due"`      // 仅设置了截止日期的任务
	DueBefore   int64  `json:"due_before"`   // >0 时只取 due_at < 该时刻
	DueAfter    int64  `json:"due_after"`    // >0 时只取 due_at > 该时刻
	RunningOnly bool   `json:"running_only"` // 仅「进行中」（未完成且已开始计时）
}

// ReorderItem 一次拖拽后单条任务的新位置。前端提交受影响兄弟组的全量顺序，
// 后端在一个事务里批量更新，避免逐条写产生中间态。
type ReorderItem struct {
	ID       int64 `json:"id"`
	ParentID int64 `json:"parent_id"`
	OrderNo  int64 `json:"order_no"`
}

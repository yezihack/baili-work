// Package todo 个人 TODO 领域包：任务与子任务的树形管理 + 完成度统计。
//
// 持久化使用 modernc.org/sqlite（纯 Go，无 CGO）。工作台库模式下通过 NewWithDB
// 复用 store 的共享 *sql.DB，New(path) 仅供单测独立使用。
// 时间戳统一以「unix 秒」整型落库，避免不同 locale 下日期解析的歧义。
package todo

// 优先级（境界）取值。数字越大越高，用于「任务列表」看板的分列与配色。
const (
	PriorityQi       = 1 // 练气期（默认，最低）
	PriorityJindan   = 2 // 结丹期
	PriorityYuanying = 3 // 元婴期（最高）
)

// Task 单条待办。parent_id 为 0 表示根任务；子任务通过 parent_id 指向父任务形成树。
type Task struct {
	ID        int64  `json:"id"`
	ParentID  int64  `json:"parentId"`
	Title     string `json:"title"`
	Done      bool   `json:"done"`
	CreatedAt int64  `json:"createdAt"` // unix 秒
	DoneAt    int64  `json:"doneAt"`    // unix 秒；0 表示未完成
	OrderNo   int64  `json:"orderNo"`   // 同层排序权重（越大越靠前；默认取创建时刻）
	Note      string `json:"note"`      // 备注（可选，最多 32K 字）
	DueAt     int64  `json:"dueAt"`     // 截止时刻（unix 秒）；0 表示无截止日期
	Priority  int    `json:"priority"`  // 优先级（境界）：1 练气期 / 2 结丹期 / 3 元婴期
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

// DailyCount 某一天的完成数，用于趋势折线。
type DailyCount struct {
	Date  string `json:"date"` // MM-DD
	Count int    `json:"count"`
}

// Stats 统计聚合结果，供前端图表直接使用。
type Stats struct {
	Total               int          `json:"total"`               // 任务总数（含子任务）
	Done                int          `json:"done"`                // 已完成数
	Unfinished          int          `json:"unfinished"`          // 未完成数
	CompletedYesterday  int          `json:"completedYesterday"`  // 昨日完成
	CompletedLast7Days  int          `json:"completedLast7Days"`  // 近 7 天完成
	CreatedLast7Days    int          `json:"createdLast7Days"`    // 近 7 天新建
	UnfinishedByAge     []AgeBucket  `json:"unfinishedByAge"`     // 未完成按挂起天数分桶
	UnfinishedWithin3d  int          `json:"unfinishedWithin3d"`  // 未完成且挂起 ≤3 天
	UnfinishedWithin7d  int          `json:"unfinishedWithin7d"`  // 未完成且挂起 ≤7 天
	UnfinishedWithin30d int          `json:"unfinishedWithin30d"` // 未完成且挂起 ≤30 天
	DailyCompleted      []DailyCount `json:"dailyCompleted"`      // 近 14 天每日完成数
}

// ListOptions 任务查询条件，零值表示全部返回。由 List(opts...) 使用，
// 主列表（树形渲染）传零值，搜索 / 提醒调度传具体条件。
type ListOptions struct {
	Search     string `json:"search"`      // 标题或备注模糊匹配
	UndoneOnly bool   `json:"undone_only"` // 仅未完成
	DoneOnly   bool   `json:"done_only"`   // 仅已完成
	HasDue     bool   `json:"has_due"`     // 仅设置了截止日期的任务
	DueBefore  int64  `json:"due_before"`  // >0 时只取 due_at < 该时刻
	DueAfter   int64  `json:"due_after"`   // >0 时只取 due_at > 该时刻
}

// ReorderItem 一次拖拽后单条任务的新位置。前端提交受影响兄弟组的全量顺序，
// 后端在一个事务里批量更新，避免逐条写产生中间态。
type ReorderItem struct {
	ID       int64 `json:"id"`
	ParentID int64 `json:"parent_id"`
	OrderNo  int64 `json:"order_no"`
}

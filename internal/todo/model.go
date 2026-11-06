// Package todo 个人 TODO 领域包：任务与子任务的树形管理 + 完成度统计。
//
// 持久化使用 modernc.org/sqlite（纯 Go，无 CGO），与配置库（store）相互独立、
// 各开一个库文件，避免复用连接带来的并发/锁耦合。时间戳统一以「unix 秒」整型
// 落库，避免不同 locale 下日期解析的歧义，也方便前端直接做「x 分钟前」之类的换算。
package todo

// Task 单条待办。parent_id 为 0 表示根任务；子任务通过 parent_id 指向父任务形成树。
type Task struct {
	ID        int64  `json:"id"`
	ParentID  int64  `json:"parentId"`
	Title     string `json:"title"`
	Done      bool   `json:"done"`
	CreatedAt int64  `json:"createdAt"` // unix 秒
	DoneAt    int64  `json:"doneAt"`    // unix 秒；0 表示未完成
	OrderNo   int64  `json:"orderNo"`   // 同层排序（默认取创建时刻，越大越靠后）
	Note      string `json:"note"`      // 备注（可选，最多 32K 字）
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
	CompletedYesterday  int          `json:"completedYesterday"`   // 昨日完成
	CompletedLast7Days  int          `json:"completedLast7Days"`  // 近 7 天完成
	CreatedLast7Days    int          `json:"createdLast7Days"`    // 近 7 天新建
	UnfinishedByAge     []AgeBucket  `json:"unfinishedByAge"`     // 未完成按挂起天数分桶
	UnfinishedWithin3d  int          `json:"unfinishedWithin3d"`  // 未完成且挂起 ≤3 天
	UnfinishedWithin7d  int          `json:"unfinishedWithin7d"`  // 未完成且挂起 ≤7 天
	UnfinishedWithin30d int          `json:"unfinishedWithin30d"` // 未完成且挂起 ≤30 天
	DailyCompleted      []DailyCount `json:"dailyCompleted"`      // 近 14 天每日完成数
}

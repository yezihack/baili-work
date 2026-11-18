package todo

// AwardSink 是 TODO 领域向游戏化记账暴露的窄接口。
//
// 刻意定义在 todo 包、由 App 装配时注入实现，避免 todo 依赖 game 造成循环引用。
// 三个方法都返回 error，但 todo 领域刻意忽略（不引入日志依赖、不回滚已提交的任务状态）：
// 若记账失败需要可观测性，由注入的实现方（App 侧适配器）在方法内部记录日志。
type AwardSink interface {
	// OnTaskDone 本次从非 done 转为 done 的任务（含级联命中的子孙），at 为完成时刻（unix 秒）。
	OnTaskDone(tasks []Task, at int64) error
	// OnFocusSettled 一段专注会话结算，accruedSec 为本次有效累计秒数。
	OnFocusSettled(task Task, accruedSec int64) error
	// OnStatusClosed 本次进入 dropped/frozen/failed 的任务（含级联命中的子孙）。
	OnStatusClosed(tasks []Task) error
}

// SetAwardSink 注入奖励记账器；nil 表示不记账（兼容独立使用与预览模式）。
func (s *Service) SetAwardSink(sink AwardSink) {
	s.awardSink = sink
}

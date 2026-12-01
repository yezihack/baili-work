package app

import (
	"time"

	"github.com/rs/zerolog"

	"github.com/yezihack/baili-work/internal/game"
	"github.com/yezihack/baili-work/internal/todo"
)

// gameAwardSink 把 TODO 领域事件翻译成修行记账。
//
// 定义在 app 层而非 game/todo 内部：todo 只认窄接口 AwardSink，game 只提供记账方法，
// 两者之间的映射（优先级、截止时间、会话起点、连续完成中断）属于装配职责。
// 方法返回 error 供单测断言；TODO 层刻意忽略它，日志在本适配器内落地。
type gameAwardSink struct {
	game *game.Service
	log  zerolog.Logger
}

// NewGameAwardSink 构造 TODO → 修行的记账适配器。
func NewGameAwardSink(gameSvc *game.Service, log zerolog.Logger) todo.AwardSink {
	return &gameAwardSink{game: gameSvc, log: log}
}

// OnTaskDone 按任务优先级与截止时间发放完成奖励。
// 一次批量调用对应 game 层的一个事务，同一任务终身只发一次，取消完成后再完成不重复发。
func (s *gameAwardSink) OnTaskDone(tasks []todo.Task, at int64) error {
	if len(tasks) == 0 || s.game == nil {
		return nil
	}
	ids := make([]int64, 0, len(tasks))
	priorityByID := make(map[int64]int, len(tasks))
	dueByID := make(map[int64]int64, len(tasks))
	for _, task := range tasks {
		ids = append(ids, task.ID)
		priorityByID[task.ID] = task.Priority
		dueByID[task.ID] = task.DueAt
	}
	err := s.game.CreditForDone(ids,
		func(id int64) int { return priorityByID[id] },
		at,
		func(id int64) int64 { return dueByID[id] },
	)
	if err != nil {
		s.log.Warn().Err(err).Int("tasks", len(tasks)).Msg("TODO 完成记账失败")
	}
	return err
}

// OnFocusSettled 按会话起始时刻发放专注奖励；跨会话累计不足 24 小时由 game 层记账不发。
func (s *gameAwardSink) OnFocusSettled(task todo.Task, accruedSec int64) error {
	if s.game == nil || accruedSec <= 0 {
		return nil
	}
	err := s.game.CreditForFocus(task.ID, task.StartedAt, accruedSec)
	if err != nil {
		s.log.Warn().Err(err).Int64("taskID", task.ID).Int64("startedAt", task.StartedAt).
			Msg("TODO 专注结算记账失败")
	}
	return err
}

// OnStatusClosed 记录连续完成中断。中断是「自然日」级事实，不随任务数重复写入；
// 不产生灵石/修为流水，最佳连续天数由 game 层保留。
func (s *gameAwardSink) OnStatusClosed(tasks []todo.Task) error {
	if len(tasks) == 0 || s.game == nil {
		return nil
	}
	err := s.game.BreakStreak(time.Now().Unix())
	if err != nil {
		s.log.Warn().Err(err).Int("tasks", len(tasks)).Msg("TODO 负向状态中断连续完成失败")
	}
	return err
}

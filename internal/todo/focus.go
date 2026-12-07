package todo

import (
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"time"
)

// 「进行中」会话：点任务上的「开始」即在 todos 行上记一对时间戳——
// started_at（开始时刻）与 focus_sec（本次计划总时长，秒）。
//
// 为什么不做成一个独立的 status：
//   - 进行中的任务本质上仍是「在办」，要留在待办列表、待办计数、完成度分母里；
//   - 会话只是任务上的一个附加状态，开始 / 暂停 / 追加时间都不该改变任务语义；
//   - 用 started_at > 0 判定进行中，所有既有查询（status='todo'）天然仍然成立。
//
// 进度与倒计时全部由这两个值算出（前端只读，不落库），因此改截止日期不会打断
// 已经开始的会话，重启应用后倒计时也能接着走。

// StartFocus 开始（或接着）某任务的计时。已有会话时幂等无副作用。
//
// 计划时长取自「此刻到截止时刻」：截止还在未来就用剩余时间，没设截止或已经
// 过期则退回默认的 25 分钟。完成后返回本次实际使用的计划时长，便于前端提示。
func (s *Service) StartFocus(id int64) (int64, error) {
	var status string
	var dueAt, startedAt, focusSec int64
	err := s.db.QueryRow(
		"SELECT status, due_at, started_at, focus_sec FROM todos WHERE id = ?", id,
	).Scan(&status, &dueAt, &startedAt, &focusSec)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, fmt.Errorf("任务 %d 不存在", id)
		}
		return 0, fmt.Errorf("读取任务状态失败: %w", err)
	}
	if status == StatusDone {
		return 0, errors.New("已完成的任务不能开始计时")
	}
	if IsClosedStatus(status) {
		return 0, errors.New("已封存的任务请先恢复再开始")
	}
	if startedAt > 0 && focusSec > 0 {
		return focusSec, nil
	}

	now := time.Now().Unix()
	span := DefaultFocusSec
	if dueAt > now {
		span = dueAt - now
	}
	if span < MinFocusSec {
		span = MinFocusSec
	}
	if _, err := s.db.Exec(
		"UPDATE todos SET started_at = ?, focus_sec = ? WHERE id = ?", now, span, id,
	); err != nil {
		return 0, fmt.Errorf("开始任务计时失败: %w", err)
	}
	return span, nil
}

// StopFocus 暂停计时：清掉会话，任务本身仍是待办。没在计时时是空操作。
// 结算：仅对 status=todo 且有会话的任务，按 min(now-started_at, focus_sec) 通知 sink 一次。
func (s *Service) StopFocus(id int64) error {
	var task Task
	err := s.db.QueryRow(`
		SELECT id, parent_id, title, status, created_at, done_at, order_no, note, due_at, priority, started_at, focus_sec
		FROM todos WHERE id = ?`, id).Scan(
		&task.ID, &task.ParentID, &task.Title, &task.Status, &task.CreatedAt, &task.DoneAt,
		&task.OrderNo, &task.Note, &task.DueAt, &task.Priority, &task.StartedAt, &task.FocusSec)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// 既有语义：暂停不存在的任务是幂等空操作，不报错。
			return nil
		}
		return fmt.Errorf("读取任务失败: %w", err)
	}

	// 会话实际用时：最多计到计划时长，与游戏化结算口径一致。
	var accrued int64
	if task.StartedAt > 0 && task.FocusSec > 0 {
		accrued = time.Now().Unix() - task.StartedAt
		if accrued > task.FocusSec {
			accrued = task.FocusSec
		}
	}
	query := "UPDATE todos SET started_at = 0, focus_sec = 0"
	args := []any{id}
	if accrued > 0 {
		query = "UPDATE todos SET started_at = 0, focus_sec = 0, focus_total_sec = focus_total_sec + ? WHERE id = ?"
		args = []any{accrued, id}
	} else {
		query += " WHERE id = ?"
	}
	if _, err := s.db.Exec(query, args...); err != nil {
		return fmt.Errorf("暂停任务计时失败: %w", err)
	}

	if s.awardSink != nil && task.Status == StatusTodo && accrued > 0 {
		_ = s.awardSink.OnFocusSettled(task, accrued)
	}
	return nil
}

// ExtendFocus 追加计划时长（秒）。追加量收敛到 1 秒..48 小时，只对进行中的任务生效。
func (s *Service) ExtendFocus(id int64, addSec int64) error {
	if addSec <= 0 {
		return errors.New("追加时长必须大于 0")
	}
	if addSec > MaxFocusExtendSec {
		addSec = MaxFocusExtendSec
	}
	res, err := s.db.Exec(
		"UPDATE todos SET focus_sec = focus_sec + ? WHERE id = ? AND started_at > 0", addSec, id,
	)
	if err != nil {
		return fmt.Errorf("追加倒计时失败: %w", err)
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return fmt.Errorf("任务 %d 不在进行中，无法追加时间", id)
	}
	return nil
}

// FailFocus 到点仍未完成、用户判定失败：状态转为 failed 并清掉会话（级联规则同放弃）。
func (s *Service) FailFocus(id int64) error {
	cur, err := s.statusOf(id)
	if err != nil {
		return err
	}
	return s.setStatusCascade(id, StatusFailed, cur)
}

// Running 返回全部进行中的任务（未完成且已开始计时），按开始时刻升序。
func (s *Service) Running() ([]Task, error) {
	list, err := s.List(ListOptions{RunningOnly: true})
	if err != nil {
		return nil, err
	}
	// List 按 parent_id/order_no 排，这里换成「谁先开始谁在前」，卡片按开始顺序显示
	sort.SliceStable(list, func(i, j int) bool { return list[i].StartedAt < list[j].StartedAt })
	return list, nil
}

// ExpiredFocus 返回到点（started_at + focus_sec <= now）仍在进行中的任务，
// 供后台调度发系统通知；进度确认交给前端弹窗，后端只负责「到点就说一声」。
func (s *Service) ExpiredFocus(now int64) ([]Task, error) {
	list, err := s.Running()
	if err != nil {
		return nil, err
	}
	out := make([]Task, 0, len(list))
	for _, t := range list {
		if t.FocusExpiredAt() > 0 && t.FocusExpiredAt() <= now {
			out = append(out, t)
		}
	}
	return out, nil
}

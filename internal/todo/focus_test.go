package todo

import (
	"testing"
	"time"
)

// startRequest 断言「开始计时」的一些前置条件，测试里反复用到。
func mustTask(t *testing.T, svc *Service, id int64) Task {
	t.Helper()
	list, err := svc.List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	for _, tk := range list {
		if tk.ID == id {
			return tk
		}
	}
	t.Fatalf("任务 %d 不存在", id)
	return Task{}
}

func TestStartFocusUsesDueRemaining(t *testing.T) {
	svc := newTestService(t)

	due := time.Now().Unix() + 2*3600
	task, err := svc.Add("写方案", 0, due)
	if err != nil {
		t.Fatalf("add: %v", err)
	}

	span, err := svc.StartFocus(task.ID)
	if err != nil {
		t.Fatalf("start focus: %v", err)
	}
	// 计划时长 = 到截止的剩余时间（允许 2 秒误差，避免跨秒抖动）
	if span < 2*3600-2 || span > 2*3600 {
		t.Fatalf("计划时长应约等于到截止的剩余时间，实际 %d", span)
	}

	running, err := svc.Running()
	if err != nil {
		t.Fatalf("running: %v", err)
	}
	if len(running) != 1 || running[0].ID != task.ID {
		t.Fatalf("进行中列表不符合预期: %+v", running)
	}
	if !running[0].Running() || running[0].FocusExpiredAt() != running[0].StartedAt+span {
		t.Fatalf("会话字段不符合预期: %+v", running[0])
	}

	// 幂等：重复开始不会重置会话（进度不会被清零）
	again, err := svc.StartFocus(task.ID)
	if err != nil {
		t.Fatalf("start focus again: %v", err)
	}
	if again != span {
		t.Fatalf("重复开始应保持原计划时长，before=%d after=%d", span, again)
	}

	st, err := svc.Stats()
	if err != nil {
		t.Fatalf("stats: %v", err)
	}
	if st.Running != 1 {
		t.Fatalf("统计里的进行中数应为 1，实际 %d", st.Running)
	}
}

func TestStartFocusFallbackAndGuards(t *testing.T) {
	svc := newTestService(t)

	// 没设截止 → 默认 25 分钟
	task, err := svc.Add("无截止任务", 0)
	if err != nil {
		t.Fatalf("add: %v", err)
	}
	span, err := svc.StartFocus(task.ID)
	if err != nil {
		t.Fatalf("start focus: %v", err)
	}
	if span != DefaultFocusSec {
		t.Fatalf("无截止任务应按默认时长 %d，实际 %d", DefaultFocusSec, span)
	}

	// 截止已过 → 同样退回默认时长，而不是负数
	past, err := svc.Add("逾期任务", 0, time.Now().Unix()-3600)
	if err != nil {
		t.Fatalf("add overdue: %v", err)
	}
	if span, err := svc.StartFocus(past.ID); err != nil || span != DefaultFocusSec {
		t.Fatalf("逾期任务应退回默认时长: span=%d err=%v", span, err)
	}

	// 已完成 / 已封存的任务不能开始
	doneTask, err := svc.Add("已完成任务", 0)
	if err != nil {
		t.Fatalf("add done: %v", err)
	}
	if err := svc.ToggleDone(doneTask.ID); err != nil {
		t.Fatalf("toggle done: %v", err)
	}
	if _, err := svc.StartFocus(doneTask.ID); err == nil {
		t.Fatal("已完成任务不应能开始计时")
	}

	frozenTask, err := svc.Add("冻结任务", 0)
	if err != nil {
		t.Fatalf("add frozen: %v", err)
	}
	if err := svc.SetStatus(frozenTask.ID, StatusFrozen); err != nil {
		t.Fatalf("freeze: %v", err)
	}
	if _, err := svc.StartFocus(frozenTask.ID); err == nil {
		t.Fatal("封存任务不应能开始计时")
	}

	if _, err := svc.StartFocus(999999); err == nil {
		t.Fatal("不存在的任务应报错")
	}
}

func TestExtendFocusAcceptsSliderRange(t *testing.T) {
	svc := newTestService(t)

	task, err := svc.Add("长时段追加", 0)
	if err != nil {
		t.Fatalf("add: %v", err)
	}
	span, err := svc.StartFocus(task.ID)
	if err != nil {
		t.Fatalf("start focus: %v", err)
	}

	// 滑块最高档 48 小时必须整段生效，不能被旧上限截断
	if err := svc.ExtendFocus(task.ID, 48*60*60); err != nil {
		t.Fatalf("extend 48h: %v", err)
	}
	if got := mustTask(t, svc, task.ID); got.FocusSec != span+48*60*60 {
		t.Fatalf("48 小时应完整生效，期望 %d，实际 %d", span+48*60*60, got.FocusSec)
	}

	// 超过最高档的调用仍收敛到上限，避免外部调用把倒计时推到任意远
	if err := svc.ExtendFocus(task.ID, 72*60*60); err != nil {
		t.Fatalf("extend 72h: %v", err)
	}
	if got := mustTask(t, svc, task.ID); got.FocusSec != span+96*60*60 {
		t.Fatalf("超上限应截断为 48 小时，期望 %d，实际 %d", span+96*60*60, got.FocusSec)
	}
}

func TestExtendStopAndFailFocus(t *testing.T) {
	svc := newTestService(t)

	task, err := svc.Add("追加时间", 0)
	if err != nil {
		t.Fatalf("add: %v", err)
	}
	span, err := svc.StartFocus(task.ID)
	if err != nil {
		t.Fatalf("start focus: %v", err)
	}

	if err := svc.ExtendFocus(task.ID, 600); err != nil {
		t.Fatalf("extend: %v", err)
	}
	if got := mustTask(t, svc, task.ID); got.FocusSec != span+600 {
		t.Fatalf("追加后计划时长应为 %d，实际 %d", span+600, got.FocusSec)
	}
	if err := svc.ExtendFocus(task.ID, 0); err == nil {
		t.Fatal("追加 0 秒应报错")
	}

	// 暂停：会话清空，任务仍是待办
	if err := svc.StopFocus(task.ID); err != nil {
		t.Fatalf("stop: %v", err)
	}
	paused := mustTask(t, svc, task.ID)
	if paused.StartedAt != 0 || paused.FocusSec != 0 || paused.Status != StatusTodo {
		t.Fatalf("暂停后应清空会话并保持待办: %+v", paused)
	}
	if err := svc.ExtendFocus(task.ID, 600); err == nil {
		t.Fatal("未在计时的任务追加时间应报错")
	}

	// 标记失败：状态转为 failed，会话清空，可恢复
	if _, err := svc.StartFocus(task.ID); err != nil {
		t.Fatalf("restart focus: %v", err)
	}
	if err := svc.FailFocus(task.ID); err != nil {
		t.Fatalf("fail focus: %v", err)
	}
	failed := mustTask(t, svc, task.ID)
	if failed.Status != StatusFailed || failed.FailedAt == 0 || failed.StartedAt != 0 || failed.Done {
		t.Fatalf("失败状态不符合预期: %+v", failed)
	}

	st, err := svc.Stats()
	if err != nil {
		t.Fatalf("stats: %v", err)
	}
	if st.Failed != 1 || st.Total != 0 || st.Unfinished != 0 {
		t.Fatalf("失败任务不应计入在办口径: total=%d unfinished=%d failed=%d", st.Total, st.Unfinished, st.Failed)
	}

	if err := svc.Restore(task.ID); err != nil {
		t.Fatalf("restore: %v", err)
	}
	back := mustTask(t, svc, task.ID)
	if back.Status != StatusTodo || back.FailedAt != 0 {
		t.Fatalf("恢复后应回到待办并清掉失败时刻: %+v", back)
	}
}

func TestFocusSessionClearedByStatusChange(t *testing.T) {
	svc := newTestService(t)

	root, err := svc.Add("父任务", 0)
	if err != nil {
		t.Fatalf("add root: %v", err)
	}
	child, err := svc.Add("子任务", root.ID)
	if err != nil {
		t.Fatalf("add child: %v", err)
	}
	if _, err := svc.StartFocus(child.ID); err != nil {
		t.Fatalf("start focus: %v", err)
	}

	// 完成后会话必须停表，否则倒计时会在完成之后继续走
	if err := svc.ToggleDone(child.ID); err != nil {
		t.Fatalf("toggle done: %v", err)
	}
	got := mustTask(t, svc, child.ID)
	if got.StartedAt != 0 || got.FocusSec != 0 || got.Status != StatusDone {
		t.Fatalf("完成后应清空会话: %+v", got)
	}

	// 封存同样停表
	if err := svc.Restore(child.ID); err != nil {
		t.Fatalf("restore child: %v", err)
	}
	if _, err := svc.StartFocus(child.ID); err != nil {
		t.Fatalf("start focus again: %v", err)
	}
	if err := svc.SetStatus(child.ID, StatusFrozen); err != nil {
		t.Fatalf("freeze: %v", err)
	}
	frozen := mustTask(t, svc, child.ID)
	if frozen.StartedAt != 0 || frozen.FocusSec != 0 {
		t.Fatalf("冻结后应清空会话: %+v", frozen)
	}

	// 恢复为待办是「不改语义」的操作：进行中的会话保留，不会被顺手停表
	if err := svc.Restore(child.ID); err != nil {
		t.Fatalf("restore: %v", err)
	}
	if _, err := svc.StartFocus(child.ID); err != nil {
		t.Fatalf("start focus: %v", err)
	}
	if err := svc.SetStatus(child.ID, StatusTodo); err != nil {
		t.Fatalf("set todo: %v", err)
	}
	kept := mustTask(t, svc, child.ID)
	if kept.StartedAt == 0 || kept.FocusSec == 0 {
		t.Fatalf("置为待办不应清掉进行中会话: %+v", kept)
	}
}

func TestExpiredFocusOnlyReturnsDueSessions(t *testing.T) {
	svc := newTestService(t)

	due, err := svc.Add("到点任务", 0)
	if err != nil {
		t.Fatalf("add due: %v", err)
	}
	notDue, err := svc.Add("未到点任务", 0)
	if err != nil {
		t.Fatalf("add: %v", err)
	}
	if _, err := svc.StartFocus(due.ID); err != nil {
		t.Fatalf("start due: %v", err)
	}
	if _, err := svc.StartFocus(notDue.ID); err != nil {
		t.Fatalf("start not due: %v", err)
	}

	// 直接把会话拨回到 1 小时前开始 + 只给 10 分钟，构造「已到点」
	if _, err := svc.db.Exec(
		"UPDATE todos SET started_at = ?, focus_sec = ? WHERE id = ?",
		time.Now().Unix()-3600, 600, due.ID,
	); err != nil {
		t.Fatalf("backdate session: %v", err)
	}

	expired, err := svc.ExpiredFocus(time.Now().Unix())
	if err != nil {
		t.Fatalf("expired: %v", err)
	}
	if len(expired) != 1 || expired[0].ID != due.ID {
		t.Fatalf("只应返回已到点的会话: %+v", expired)
	}
}

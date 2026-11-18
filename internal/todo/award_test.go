package todo

import (
	"errors"
	"testing"
	"time"
)

// fakeAwardSink 记录 AwardSink 的调用，用于断言挂接时机与载荷。
type fakeAwardSink struct {
	done      []Task
	settled   []settleCall
	closed    []Task
	doneErr   error
	settleErr error
	closedErr error
}

type settleCall struct {
	task       Task
	accruedSec int64
}

func (f *fakeAwardSink) OnTaskDone(tasks []Task, _ int64) error {
	f.done = append(f.done, tasks...)
	return f.doneErr
}

func (f *fakeAwardSink) OnFocusSettled(task Task, accruedSec int64) error {
	f.settled = append(f.settled, settleCall{task, accruedSec})
	return f.settleErr
}

func (f *fakeAwardSink) OnStatusClosed(tasks []Task) error {
	f.closed = append(f.closed, tasks...)
	return f.closedErr
}

func TestAwardSinkInjectionAndNilNoOp(t *testing.T) {
	svc := newTestService(t)
	root, err := svc.Add("任务", 0)
	if err != nil {
		t.Fatalf("add: %v", err)
	}

	// 未注入 / 注入 / 清除 sink 都不影响核心写操作
	if err := svc.ToggleDone(root.ID); err != nil {
		t.Fatalf("toggle with nil sink: %v", err)
	}
	svc.SetAwardSink(&fakeAwardSink{})
	if err := svc.ToggleDone(root.ID); err != nil {
		t.Fatalf("toggle with sink: %v", err)
	}
	svc.SetAwardSink(nil)
	if err := svc.ToggleDone(root.ID); err != nil {
		t.Fatalf("toggle after clearing sink: %v", err)
	}
}

func TestOnTaskDoneFiresForNewlyCompletedSelfAndDescendantsOnly(t *testing.T) {
	svc := newTestService(t)
	root, _ := svc.Add("根", 0)
	child, _ := svc.Add("子", root.ID)
	grand, _ := svc.Add("孙", child.ID)

	// 先把「孙」单独完成，随后勾选根 —— 孙本已 done，不应再上报
	if err := svc.ToggleDone(grand.ID); err != nil {
		t.Fatalf("complete grandchild: %v", err)
	}
	sink := &fakeAwardSink{}
	svc.SetAwardSink(sink)

	if err := svc.ToggleDone(root.ID); err != nil {
		t.Fatalf("toggle root: %v", err)
	}
	if len(sink.done) != 2 {
		t.Fatalf("want 2 newly-done tasks (root+child), got %d: %+v", len(sink.done), sink.done)
	}
	seen := map[int64]bool{}
	for _, task := range sink.done {
		seen[task.ID] = true
		if task.Priority != 1 {
			t.Fatalf("priority should be carried, got %d", task.Priority)
		}
		if task.DoneAt == 0 {
			t.Fatalf("doneAt should be carried")
		}
	}
	if !seen[root.ID] || !seen[child.ID] || seen[grand.ID] {
		t.Fatalf("wrong task set: %+v", sink.done)
	}
}

func TestOnTaskDoneCarriesDueAtAndNotFiredOnReopen(t *testing.T) {
	svc := newTestService(t)
	due := int64(1_800_000_000)
	task, _ := svc.Add("带截止", 0, due)
	sink := &fakeAwardSink{}
	svc.SetAwardSink(sink)

	if err := svc.ToggleDone(task.ID); err != nil {
		t.Fatalf("complete: %v", err)
	}
	if len(sink.done) != 1 || sink.done[0].DueAt != due {
		t.Fatalf("dueAt not carried: %+v", sink.done)
	}
	// 取消完成不应触发 OnTaskDone
	if err := svc.ToggleDone(task.ID); err != nil {
		t.Fatalf("reopen: %v", err)
	}
	if len(sink.done) != 1 {
		t.Fatalf("reopen must not fire OnTaskDone, got %d", len(sink.done))
	}
}

func TestStopFocusSettlesAccruedSecondsCappedByFocusSec(t *testing.T) {
	svc := newTestService(t)
	task, _ := svc.Add("专注", 0)
	// 直接布置一段进行中会话：started 在 100 秒前，计划 60 秒 → 结算应封顶 60
	started := time.Now().Unix() - 100
	if _, err := svc.db.Exec("UPDATE todos SET status='todo', started_at=?, focus_sec=60 WHERE id=?", started, task.ID); err != nil {
		t.Fatalf("setup focus: %v", err)
	}
	sink := &fakeAwardSink{}
	svc.SetAwardSink(sink)

	if err := svc.StopFocus(task.ID); err != nil {
		t.Fatalf("stop focus: %v", err)
	}
	if len(sink.settled) != 1 || sink.settled[0].task.ID != task.ID {
		t.Fatalf("want one settle call, got %+v", sink.settled)
	}
	if sink.settled[0].accruedSec != 60 {
		t.Fatalf("accruedSec=%d, want capped 60", sink.settled[0].accruedSec)
	}
	// 会话已清空
	got, _ := svc.List()
	for _, tk := range got {
		if tk.ID == task.ID && (tk.StartedAt != 0 || tk.FocusSec != 0) {
			t.Fatalf("session not cleared: %+v", tk)
		}
	}
}

func TestStopFocusNoSessionDoesNotSettle(t *testing.T) {
	svc := newTestService(t)
	task, _ := svc.Add("未开始", 0)
	sink := &fakeAwardSink{}
	svc.SetAwardSink(sink)
	if err := svc.StopFocus(task.ID); err != nil {
		t.Fatalf("stop focus: %v", err)
	}
	if len(sink.settled) != 0 {
		t.Fatalf("no session should not settle, got %+v", sink.settled)
	}
	// 重复暂停也不触发
	if _, err := svc.db.Exec("UPDATE todos SET started_at=?, focus_sec=60 WHERE id=?", time.Now().Unix()-10, task.ID); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if err := svc.StopFocus(task.ID); err != nil {
		t.Fatalf("stop focus 2: %v", err)
	}
	if err := svc.StopFocus(task.ID); err != nil {
		t.Fatalf("stop focus again: %v", err)
	}
	if len(sink.settled) != 1 {
		t.Fatalf("repeat pause must not settle twice, got %d", len(sink.settled))
	}
}

func TestCompletingWithActiveSessionSettlesFocusBeforeClearing(t *testing.T) {
	svc := newTestService(t)
	task, _ := svc.Add("专注后完成", 0)
	started := time.Now().Unix() - 100
	if _, err := svc.db.Exec("UPDATE todos SET started_at=?, focus_sec=60 WHERE id=?", started, task.ID); err != nil {
		t.Fatalf("setup: %v", err)
	}
	sink := &fakeAwardSink{}
	svc.SetAwardSink(sink)

	if err := svc.ToggleDone(task.ID); err != nil {
		t.Fatalf("complete: %v", err)
	}
	// 完成应同时触发专注结算与完成事件
	if len(sink.settled) != 1 || sink.settled[0].task.ID != task.ID || sink.settled[0].accruedSec != 60 {
		t.Fatalf("focus not settled on completion: %+v", sink.settled)
	}
	if len(sink.done) != 1 || sink.done[0].ID != task.ID {
		t.Fatalf("completion not reported: %+v", sink.done)
	}
	got, _ := svc.List()
	for _, tk := range got {
		if tk.ID == task.ID && (tk.StartedAt != 0 || tk.FocusSec != 0) {
			t.Fatalf("session not cleared after completion: %+v", tk)
		}
	}
}

func TestFailingWithActiveSessionSettlesFocus(t *testing.T) {
	svc := newTestService(t)
	task, _ := svc.Add("专注后失败", 0)
	started := time.Now().Unix() - 100
	if _, err := svc.db.Exec("UPDATE todos SET started_at=?, focus_sec=60 WHERE id=?", started, task.ID); err != nil {
		t.Fatalf("setup: %v", err)
	}
	sink := &fakeAwardSink{}
	svc.SetAwardSink(sink)

	if err := svc.FailFocus(task.ID); err != nil {
		t.Fatalf("fail focus: %v", err)
	}
	if len(sink.settled) != 1 || sink.settled[0].accruedSec != 60 {
		t.Fatalf("focus not settled on fail: %+v", sink.settled)
	}
}

func TestOnStatusClosedFiresForNegativeStatusesAndCascade(t *testing.T) {
	for _, status := range []string{StatusDropped, StatusFrozen, StatusFailed} {
		t.Run(status, func(t *testing.T) {
			svc := newTestService(t)
			root, _ := svc.Add("根", 0)
			child, _ := svc.Add("子", root.ID)
			sink := &fakeAwardSink{}
			svc.SetAwardSink(sink)

			if err := svc.SetStatus(root.ID, status); err != nil {
				t.Fatalf("set status: %v", err)
			}
			if len(sink.closed) != 2 {
				t.Fatalf("want self+child closed, got %d: %+v", len(sink.closed), sink.closed)
			}
			seen := map[int64]bool{}
			for _, tk := range sink.closed {
				seen[tk.ID] = true
			}
			if !seen[root.ID] || !seen[child.ID] {
				t.Fatalf("wrong closed set: %+v", sink.closed)
			}
		})
	}
}

func TestOnStatusClosedNotFiredOnRestoreOrComplete(t *testing.T) {
	svc := newTestService(t)
	task, _ := svc.Add("任务", 0)
	sink := &fakeAwardSink{}
	svc.SetAwardSink(sink)

	// 完成与恢复都不算负向
	if err := svc.ToggleDone(task.ID); err != nil {
		t.Fatalf("complete: %v", err)
	}
	if err := svc.ToggleDone(task.ID); err != nil {
		t.Fatalf("reopen: %v", err)
	}
	if err := svc.SetStatus(task.ID, StatusDropped); err != nil {
		t.Fatalf("drop: %v", err)
	}
	if err := svc.Restore(task.ID); err != nil {
		t.Fatalf("restore: %v", err)
	}
	if len(sink.closed) != 1 {
		t.Fatalf("only drop should fire OnStatusClosed, got %d", len(sink.closed))
	}
}

func TestAwardSinkErrorsDoNotFailOrRollbackTaskChanges(t *testing.T) {
	svc := newTestService(t)
	root, _ := svc.Add("根", 0)
	child, _ := svc.Add("子", root.ID)
	sink := &fakeAwardSink{
		doneErr:   errors.New("记账失败"),
		closedErr: errors.New("断签失败"),
		settleErr: errors.New("结算失败"),
	}
	svc.SetAwardSink(sink)

	// 完成：即使 sink 报错，状态变更仍成功提交
	if err := svc.ToggleDone(root.ID); err != nil {
		t.Fatalf("completion should not fail due to sink: %v", err)
	}
	got, _ := svc.List()
	for _, tk := range got {
		if tk.ID == root.ID || tk.ID == child.ID {
			if !tk.Done {
				t.Fatalf("task %d should remain done", tk.ID)
			}
		}
	}

	// 封存：同样不因 sink 报错回滚
	if err := svc.SetStatus(root.ID, StatusDropped); err != nil {
		t.Fatalf("drop should not fail due to sink: %v", err)
	}
	got, _ = svc.List()
	for _, tk := range got {
		if tk.ID == root.ID && tk.Status != StatusDropped {
			t.Fatalf("status should remain dropped, got %s", tk.Status)
		}
	}
}

func TestCascadingParentCompletionSettlesChildSessions(t *testing.T) {
	svc := newTestService(t)
	root, _ := svc.Add("根", 0)
	child, _ := svc.Add("子", root.ID)
	started := time.Now().Unix() - 100
	if _, err := svc.db.Exec("UPDATE todos SET started_at=?, focus_sec=60 WHERE id=?", started, child.ID); err != nil {
		t.Fatalf("setup child session: %v", err)
	}
	sink := &fakeAwardSink{}
	svc.SetAwardSink(sink)

	if err := svc.ToggleDone(root.ID); err != nil {
		t.Fatalf("complete root: %v", err)
	}
	if len(sink.settled) != 1 || sink.settled[0].task.ID != child.ID || sink.settled[0].accruedSec != 60 {
		t.Fatalf("child session should be settled on cascade: %+v", sink.settled)
	}
}

func TestRepeatedSameNegativeStatusDoesNotRefireClosed(t *testing.T) {
	svc := newTestService(t)
	task, _ := svc.Add("任务", 0)
	sink := &fakeAwardSink{}
	svc.SetAwardSink(sink)
	if err := svc.SetStatus(task.ID, StatusDropped); err != nil {
		t.Fatalf("drop: %v", err)
	}
	if err := svc.SetStatus(task.ID, StatusDropped); err != nil {
		t.Fatalf("drop again: %v", err)
	}
	if len(sink.closed) != 1 {
		t.Fatalf("same-status repeat must not refire OnStatusClosed, got %d", len(sink.closed))
	}
}

func TestStopFocusMissingTaskRemainsNoOp(t *testing.T) {
	svc := newTestService(t)
	if err := svc.StopFocus(99999); err != nil {
		t.Fatalf("stop focus on missing task should be no-op, got %v", err)
	}
}

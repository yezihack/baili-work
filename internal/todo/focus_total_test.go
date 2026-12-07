package todo

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"
)

// backdateSession 把会话起始时刻往前拨，用来在测试里构造「已经专注了一段时间」。
func backdateSession(t *testing.T, svc *Service, id, startedAgo, span int64) {
	t.Helper()
	if _, err := svc.db.Exec(
		"UPDATE todos SET started_at = ?, focus_sec = ? WHERE id = ?",
		time.Now().Unix()-startedAgo, span, id,
	); err != nil {
		t.Fatalf("backdate session: %v", err)
	}
}

func TestFocusTotalSecAccumulatesOnStop(t *testing.T) {
	svc := newTestService(t)
	task, err := svc.Add("累计专注", 0)
	if err != nil {
		t.Fatalf("add: %v", err)
	}
	if _, err := svc.StartFocus(task.ID); err != nil {
		t.Fatalf("start focus: %v", err)
	}
	// 20 分钟前开始、计划 30 分钟：本次应累计 20 分钟
	backdateSession(t, svc, task.ID, 20*60, 30*60)

	if err := svc.StopFocus(task.ID); err != nil {
		t.Fatalf("stop: %v", err)
	}
	got := mustTask(t, svc, task.ID)
	if got.FocusTotalSec < 20*60-2 || got.FocusTotalSec > 20*60+2 {
		t.Fatalf("暂停应累计约 20 分钟，实际 %d 秒", got.FocusTotalSec)
	}
	if got.StartedAt != 0 || got.FocusSec != 0 {
		t.Fatalf("暂停后会话应清空: %+v", got)
	}

	// 重复暂停（没有会话）不应重复累计
	if err := svc.StopFocus(task.ID); err != nil {
		t.Fatalf("stop again: %v", err)
	}
	if again := mustTask(t, svc, task.ID); again.FocusTotalSec != got.FocusTotalSec {
		t.Fatalf("重复暂停不应重复累计: before=%d after=%d", got.FocusTotalSec, again.FocusTotalSec)
	}
}

func TestFocusTotalSecAccumulatesOnStatusChange(t *testing.T) {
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
	backdateSession(t, svc, child.ID, 10*60, 3600)

	// 勾选父任务会把子任务一起完成，子任务的会话用时也要计入累计
	if err := svc.ToggleDone(root.ID); err != nil {
		t.Fatalf("toggle done: %v", err)
	}
	got := mustTask(t, svc, child.ID)
	if got.Status != StatusDone {
		t.Fatalf("子任务应随父任务完成: %+v", got)
	}
	if got.FocusTotalSec < 10*60-2 || got.FocusTotalSec > 10*60+2 {
		t.Fatalf("级联完成应累计约 10 分钟，实际 %d 秒", got.FocusTotalSec)
	}
	if got.StartedAt != 0 || got.FocusSec != 0 {
		t.Fatalf("完成后会话应清空: %+v", got)
	}

	// 恢复为待办不结算，累计保持不变
	before := got.FocusTotalSec
	if err := svc.Restore(child.ID); err != nil {
		t.Fatalf("restore: %v", err)
	}
	if after := mustTask(t, svc, child.ID).FocusTotalSec; after != before {
		t.Fatalf("恢复不应累加专注时长: before=%d after=%d", before, after)
	}
}

func TestFocusTotalSecAccumulatesOnFail(t *testing.T) {
	svc := newTestService(t)
	task, err := svc.Add("失败任务", 0)
	if err != nil {
		t.Fatalf("add: %v", err)
	}
	if _, err := svc.StartFocus(task.ID); err != nil {
		t.Fatalf("start focus: %v", err)
	}
	// 计划 5 分钟但已过 8 分钟：按计划上限计 5 分钟，与游戏化结算口径一致
	backdateSession(t, svc, task.ID, 8*60, 5*60)

	if err := svc.FailFocus(task.ID); err != nil {
		t.Fatalf("fail focus: %v", err)
	}
	got := mustTask(t, svc, task.ID)
	if got.Status != StatusFailed {
		t.Fatalf("应转为 failed: %+v", got)
	}
	if got.FocusTotalSec < 5*60-2 || got.FocusTotalSec > 5*60+2 {
		t.Fatalf("失败应累计封顶的计划时长 5 分钟，实际 %d 秒", got.FocusTotalSec)
	}
}

func TestFocusTotalSecLegacyMigration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("open legacy db: %v", err)
	}
	legacy := `
CREATE TABLE todos (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	parent_id INTEGER NOT NULL DEFAULT 0,
	title TEXT NOT NULL,
	done INTEGER NOT NULL DEFAULT 0,
	status TEXT NOT NULL DEFAULT 'todo',
	created_at INTEGER NOT NULL,
	done_at INTEGER NOT NULL DEFAULT 0,
	order_no INTEGER NOT NULL DEFAULT 0,
	note TEXT NOT NULL DEFAULT '',
	due_at INTEGER NOT NULL DEFAULT 0,
	priority INTEGER NOT NULL DEFAULT 1,
	dropped_at INTEGER NOT NULL DEFAULT 0,
	frozen_at INTEGER NOT NULL DEFAULT 0,
	failed_at INTEGER NOT NULL DEFAULT 0,
	started_at INTEGER NOT NULL DEFAULT 0,
	focus_sec INTEGER NOT NULL DEFAULT 0
);`
	if _, err := db.Exec(legacy); err != nil {
		t.Fatalf("create legacy schema: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close legacy db: %v", err)
	}

	svc, err := New(path)
	if err != nil {
		t.Fatalf("open migrated service: %v", err)
	}
	defer func() { _ = svc.Close() }()

	task, err := svc.Add("旧库任务", 0)
	if err != nil {
		t.Fatalf("add: %v", err)
	}
	if got := mustTask(t, svc, task.ID); got.FocusTotalSec != 0 {
		t.Fatalf("旧库迁移后累计应为 0，实际 %d", got.FocusTotalSec)
	}
}

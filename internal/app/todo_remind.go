package app

import (
	"fmt"
	"time"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

const (
	// todoRemindLead 提前 10 分钟提醒；仅日期（默认 9:00）也按这个窗口触发。
	todoRemindLead = int64(10 * 60)
	// todoRemindStale 最多回溯 1 小时内的逾期任务，避免很久以前的任务每次启动都重弹。
	todoRemindStale = int64(60 * 60)
	// todoRemindTick 后台检查间隔。
	todoRemindTick = 30 * time.Second
)

// startTodoReminder 启动到点提醒调度。窗口隐藏到托盘后 goroutine 仍在跑，
// 系统通知由 Go 侧直接发（不依赖页面可见），同时广播 todo:remind 供页面显示横幅。
func (a *App) startTodoReminder() {
	if a.todo == nil || a.ctx == nil {
		return
	}
	if err := wailsruntime.InitializeNotifications(a.ctx); err != nil {
		a.log.Warn().Err(err).Msg("初始化系统通知失败，待办提醒将只走应用内横幅")
	}

	a.remindMu.Lock()
	a.reminded = make(map[int64]bool)
	a.remindMu.Unlock()

	stop := make(chan struct{})
	done := make(chan struct{})
	a.todoRemindStop = stop
	a.todoRemindDone = done

	go func() {
		defer close(done)
		ticker := time.NewTicker(todoRemindTick)
		defer ticker.Stop()
		a.checkTodoReminders()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				a.checkTodoReminders()
			}
		}
	}()
}

// stopTodoReminder 停掉后台 goroutine。必须在 store.Close() 之前调用，
// 否则 goroutine 可能在数据库连接关闭后仍去查临期任务。
func (a *App) stopTodoReminder() {
	if a.todoRemindStop != nil {
		close(a.todoRemindStop)
		<-a.todoRemindDone
		a.todoRemindStop = nil
	}
	if a.ctx != nil {
		wailsruntime.CleanupNotifications(a.ctx)
	}
}

// checkTodoReminders 查一次临期任务并去重提醒。
// reminded 只保留当前仍临期的任务，任务改期/完成后标记会被清掉，后续变更可再次提醒。
func (a *App) checkTodoReminders() {
	now := time.Now().Unix()
	tasks, err := a.todo.DueSoon(now, todoRemindLead, todoRemindStale)
	if err != nil {
		a.log.Warn().Err(err).Msg("查询临期 TODO 失败")
		return
	}

	a.remindMu.Lock()
	defer a.remindMu.Unlock()
	if a.reminded == nil {
		a.reminded = make(map[int64]bool)
	}
	current := make(map[int64]bool, len(tasks))
	for _, t := range tasks {
		current[t.ID] = true
	}
	for id := range a.reminded {
		if !current[id] {
			delete(a.reminded, id)
		}
	}

	for _, t := range tasks {
		if a.reminded[t.ID] {
			continue
		}
		a.reminded[t.ID] = true

		overdue := t.DueAt <= now
		when := time.Unix(t.DueAt, 0).Format("01-02 15:04")
		body := fmt.Sprintf("%s · 截止 %s", t.Title, when)
		if overdue {
			body = fmt.Sprintf("%s · 已逾期（截止 %s）", t.Title, when)
		}
		if err := wailsruntime.SendNotification(a.ctx, wailsruntime.NotificationOptions{
			ID:    fmt.Sprintf("todo-%d-%d", t.ID, t.DueAt),
			Title: "待办提醒",
			Body:  body,
		}); err != nil {
			a.log.Warn().Err(err).Int64("id", t.ID).Msg("发送系统通知失败")
		}
		wailsruntime.EventsEmit(a.ctx, "todo:remind", TodoReminder{
			ID:      t.ID,
			Title:   t.Title,
			DueAt:   t.DueAt,
			Overdue: overdue,
		})
	}
}

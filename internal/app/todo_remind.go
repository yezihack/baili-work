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

// ensureNotificationsInit 幂等初始化系统通知，供 TODO 提醒与 AI 额度重置通知共用。
func (a *App) ensureNotificationsInit() {
	if a.ctx == nil {
		return
	}
	a.notifyInitOnce.Do(func() {
		if err := wailsruntime.InitializeNotifications(a.ctx); err != nil {
			a.log.Warn().Err(err).Msg("初始化系统通知失败，提醒将只走应用内横幅")
			return
		}
		a.notifyInited = true
	})
}

// cleanupNotifications 在应用退出且全部提醒 goroutine 停止后统一清理系统通知。
func (a *App) cleanupNotifications() {
	if a.notifyInited && a.ctx != nil {
		wailsruntime.CleanupNotifications(a.ctx)
		a.notifyInited = false
	}
}

// startTodoReminder 启动到点提醒调度。窗口隐藏到托盘后 goroutine 仍在跑，
// 系统通知由 Go 侧直接发（不依赖页面可见），同时广播 todo:remind 供页面显示横幅。
func (a *App) startTodoReminder() {
	if (a.todo == nil && a.countdown == nil) || a.ctx == nil {
		return
	}
	a.ensureNotificationsInit()

	a.remindMu.Lock()
	a.reminded = make(map[int64]bool)
	a.focusNotified = make(map[string]bool)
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
}

// checkTodoReminders 查一次临期任务并去重提醒，顺带检查「进行中」任务是否已到点。
// reminded 只保留当前仍临期的任务，任务改期/完成后标记会被清掉，后续变更可再次提醒。
func (a *App) checkTodoReminders() {
	nowTime := time.Now()
	a.checkCountdownReminders(nowTime)
	if a.todo == nil {
		return
	}
	now := nowTime.Unix()
	a.checkFocusExpired(now)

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
		loc := a.currentLocale()
		notifTitle, body := formatTodoReminderText(loc, t.Title, when, overdue)
		if err := wailsruntime.SendNotification(a.ctx, wailsruntime.NotificationOptions{
			ID:    fmt.Sprintf("todo-%d-%d", t.ID, t.DueAt),
			Title: notifTitle,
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

// checkFocusExpired 给「进行中」任务到点发一条系统通知（页面隐藏到托盘时也能收到）。
//
// 去重 key 用「任务 ID + 开始时刻」：同一次会话只提醒一次；追加时间或重新开始后
// key 变了，下一次到点会再提醒。是否完成的确认由前端弹窗负责，这里只负责喊一声。
func (a *App) checkFocusExpired(now int64) {
	tasks, err := a.todo.ExpiredFocus(now)
	if err != nil {
		a.log.Warn().Err(err).Msg("查询到点的进行中 TODO 失败")
		return
	}

	a.remindMu.Lock()
	defer a.remindMu.Unlock()
	if a.focusNotified == nil {
		a.focusNotified = make(map[string]bool)
	}
	current := make(map[string]bool, len(tasks))
	for _, t := range tasks {
		key := fmt.Sprintf("%d-%d", t.ID, t.StartedAt)
		current[key] = true
		if a.focusNotified[key] {
			continue
		}
		a.focusNotified[key] = true

		loc := a.currentLocale()
		notifTitle, notifBody := formatFocusExpiredText(loc, t.Title, t.FocusSec)
		if err := wailsruntime.SendNotification(a.ctx, wailsruntime.NotificationOptions{
			ID:    "todo-focus-" + key,
			Title: notifTitle,
			Body:  notifBody,
		}); err != nil {
			a.log.Warn().Err(err).Int64("id", t.ID).Msg("发送计时到点通知失败")
		}
	}
	// 已经不在到点集合里的（完成 / 追加 / 暂停）顺手清掉，避免 map 一直长
	for key := range a.focusNotified {
		if !current[key] {
			delete(a.focusNotified, key)
		}
	}
}

// focusSpanText 把计划时长写成易读文案（中/英/日），只用在一句通知文案里。
func focusSpanText(sec int64, locale string) string {
	switch locale {
	case LocaleEn:
		if sec < 60 {
			return fmt.Sprintf("%ds", sec)
		}
		mins := sec / 60
		if mins < 60 {
			return fmt.Sprintf("%d min", mins)
		}
		if mins%60 == 0 {
			return fmt.Sprintf("%dh", mins/60)
		}
		return fmt.Sprintf("%dh %dm", mins/60, mins%60)
	case LocaleJa:
		if sec < 60 {
			return fmt.Sprintf("%d 秒", sec)
		}
		mins := sec / 60
		if mins < 60 {
			return fmt.Sprintf("%d 分", mins)
		}
		if mins%60 == 0 {
			return fmt.Sprintf("%d 時間", mins/60)
		}
		return fmt.Sprintf("%d 時間 %d 分", mins/60, mins%60)
	default:
		if sec < 60 {
			return fmt.Sprintf("%d 秒", sec)
		}
		mins := sec / 60
		if mins < 60 {
			return fmt.Sprintf("%d 分钟", mins)
		}
		if mins%60 == 0 {
			return fmt.Sprintf("%d 小时", mins/60)
		}
		return fmt.Sprintf("%d 小时 %d 分", mins/60, mins%60)
	}
}

func formatTodoReminderText(locale, title, when string, overdue bool) (string, string) {
	switch locale {
	case LocaleEn:
		if overdue {
			return "Task Reminder", fmt.Sprintf("%s · Overdue (due %s)", title, when)
		}
		return "Task Reminder", fmt.Sprintf("%s · Due %s", title, when)
	case LocaleJa:
		if overdue {
			return "タスクのリマインダー", fmt.Sprintf("%s · 期限超過（期限 %s）", title, when)
		}
		return "タスクのリマインダー", fmt.Sprintf("%s · 期限 %s", title, when)
	default:
		if overdue {
			return "待办提醒", fmt.Sprintf("%s · 已逾期（截止 %s）", title, when)
		}
		return "待办提醒", fmt.Sprintf("%s · 截止 %s", title, when)
	}
}

func formatFocusExpiredText(locale, title string, sec int64) (string, string) {
	span := focusSpanText(sec, locale)
	switch locale {
	case LocaleEn:
		return "Focus Time's Up", fmt.Sprintf("%s · Planned %s elapsed. Check if it is complete.", title, span)
	case LocaleJa:
		return "集中タイム終了", fmt.Sprintf("%s · 予定の %s が経過しました。完了を確認してください。", title, span)
	default:
		return "任务时间到", fmt.Sprintf("%s · 计划 %s 已用完，来看看是否已完成", title, span)
	}
}

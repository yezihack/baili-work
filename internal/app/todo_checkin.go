package app

import "workbench/internal/todo"

// 打卡写操作同时影响 TODO 与修行账本，因此成功后广播两个事件：
// todo:updated 刷新任务卡片，game:updated 刷新修行页的灵石/修为与流水。

// TodoSetCheckinPlan 开启或重置任务的打卡周期。periodDays<=0 表示无时间限制。
func (a *App) TodoSetCheckinPlan(taskID int64, periodDays int64) error {
	if a.todo == nil {
		return errTodoUnavailable
	}
	if err := a.todo.SetCheckinPlan(taskID, int(periodDays)); err != nil {
		a.log.Warn().Err(err).Int64("id", taskID).Msg("设置打卡周期失败")
		return err
	}
	a.emitTodoUpdated()
	return nil
}

// TodoClearCheckinPlan 关闭任务的打卡周期，历史与热力图保留。
func (a *App) TodoClearCheckinPlan(taskID int64) error {
	if a.todo == nil {
		return errTodoUnavailable
	}
	if err := a.todo.ClearCheckinPlan(taskID); err != nil {
		a.log.Warn().Err(err).Int64("id", taskID).Msg("关闭打卡周期失败")
		return err
	}
	a.emitTodoUpdated()
	return nil
}

// TodoCheckin 在 day（YYYY-MM-DD，空串为今天）打卡并发放奖励。
func (a *App) TodoCheckin(taskID int64, day string) (todo.CheckinRecord, error) {
	if a.todo == nil {
		return todo.CheckinRecord{}, errTodoUnavailable
	}
	record, err := a.todo.Checkin(taskID, day)
	if err != nil {
		a.log.Warn().Err(err).Int64("id", taskID).Str("day", day).Msg("打卡失败")
		return todo.CheckinRecord{}, err
	}
	a.emitTodoUpdated()
	a.emitGameUpdated()
	return record, nil
}

// TodoUndoCheckin 撤销一次打卡：按原流水冲正灵石与修为，再删除记录。
func (a *App) TodoUndoCheckin(recordID int64) error {
	if a.todo == nil {
		return errTodoUnavailable
	}
	if err := a.todo.UndoCheckin(recordID); err != nil {
		a.log.Warn().Err(err).Int64("recordID", recordID).Msg("撤销打卡失败")
		return err
	}
	a.emitTodoUpdated()
	a.emitGameUpdated()
	return nil
}

// TodoCheckinDetail 返回单个任务的打卡周期、历史、连续天数与下一次奖励预告。
func (a *App) TodoCheckinDetail(taskID int64) (todo.CheckinDetail, error) {
	if a.todo == nil {
		return todo.CheckinDetail{}, errTodoUnavailable
	}
	return a.todo.CheckinDetail(taskID)
}

// TodoCheckinHeatmap 返回全部任务的年度打卡贡献热力图。
func (a *App) TodoCheckinHeatmap() (todo.CheckinHeatmap, error) {
	if a.todo == nil {
		return todo.CheckinHeatmap{}, errTodoUnavailable
	}
	return a.todo.CheckinHeatmap()
}

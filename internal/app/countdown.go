package app

import (
	"errors"
	"time"

	"github.com/yezihack/baili-work/internal/countdown"
)

var errCountdownUnavailable = errors.New("倒计时服务未就绪（本地数据库不可用）")

// emitCountdownUpdated 在任意倒计时写操作成功后广播，让倒计时页、仪表盘卡片与日历页按需刷新。
func (a *App) emitCountdownUpdated() {
	if a.ctx != nil {
		emitEvent(a.ctx, "countdown:updated")
	}
}

// CountdownList 返回全部倒计时及计算后的运行态；includeArchived 为 true 时含已归档条目。
func (a *App) CountdownList(includeArchived bool) ([]countdown.Detail, error) {
	if a.countdown == nil {
		return nil, errCountdownUnavailable
	}
	return a.countdown.List(includeArchived)
}

// CountdownDashboard 返回满足仪表盘智能上墙条件的倒计时（置顶 / 7 天内 / 已进入提醒窗口）。
func (a *App) CountdownDashboard() ([]countdown.Detail, error) {
	if a.countdown == nil {
		return nil, errCountdownUnavailable
	}
	return a.countdown.DashboardList()
}

// CountdownOccurrences 返回指定公历日期区间 [startDate, endDate] 内的倒计时发生点，供 TODO 日历叠加展示。
func (a *App) CountdownOccurrences(startDate, endDate string) ([]countdown.CalendarOccurrence, error) {
	if a.countdown == nil {
		return nil, errCountdownUnavailable
	}
	return a.countdown.Occurrences(startDate, endDate)
}

// CountdownPreview 校验编辑表单入参并返回接下来 3 次触发日期预览（不落库）。
func (a *App) CountdownPreview(in countdown.Input) ([]countdown.PreviewOccurrence, error) {
	return countdown.PreviewInput(in, time.Now(), 3)
}

// CountdownAdd 新建一条倒计时。
func (a *App) CountdownAdd(in countdown.Input) (countdown.Detail, error) {
	if a.countdown == nil {
		return countdown.Detail{}, errCountdownUnavailable
	}
	det, err := a.countdown.Add(in)
	if err != nil {
		a.log.Warn().Err(err).Str("title", in.Title).Msg("新增倒计时失败")
		return countdown.Detail{}, err
	}
	a.emitCountdownUpdated()
	return det, nil
}

// CountdownUpdate 更新指定倒计时。
func (a *App) CountdownUpdate(id int64, in countdown.Input) (countdown.Detail, error) {
	if a.countdown == nil {
		return countdown.Detail{}, errCountdownUnavailable
	}
	det, err := a.countdown.Update(id, in)
	if err != nil {
		a.log.Warn().Err(err).Int64("id", id).Msg("更新倒计时失败")
		return countdown.Detail{}, err
	}
	a.emitCountdownUpdated()
	return det, nil
}

// CountdownDelete 删除指定倒计时及其提醒日志。
func (a *App) CountdownDelete(id int64) error {
	if a.countdown == nil {
		return errCountdownUnavailable
	}
	if err := a.countdown.Delete(id); err != nil {
		a.log.Warn().Err(err).Int64("id", id).Msg("删除倒计时失败")
		return err
	}
	a.emitCountdownUpdated()
	return nil
}

// CountdownSetPinned 切换某条倒计时的仪表盘置顶状态。
func (a *App) CountdownSetPinned(id int64, pinned bool) error {
	if a.countdown == nil {
		return errCountdownUnavailable
	}
	if err := a.countdown.SetPinned(id, pinned); err != nil {
		a.log.Warn().Err(err).Int64("id", id).Bool("pinned", pinned).Msg("更新倒计时置顶状态失败")
		return err
	}
	a.emitCountdownUpdated()
	return nil
}

// CountdownArchive 归档指定倒计时。
func (a *App) CountdownArchive(id int64) error {
	if a.countdown == nil {
		return errCountdownUnavailable
	}
	if err := a.countdown.Archive(id); err != nil {
		a.log.Warn().Err(err).Int64("id", id).Msg("归档倒计时失败")
		return err
	}
	a.emitCountdownUpdated()
	return nil
}

// CountdownUnarchive 恢复已归档的倒计时。
func (a *App) CountdownUnarchive(id int64) error {
	if a.countdown == nil {
		return errCountdownUnavailable
	}
	if err := a.countdown.Unarchive(id); err != nil {
		a.log.Warn().Err(err).Int64("id", id).Msg("恢复倒计时失败")
		return err
	}
	a.emitCountdownUpdated()
	return nil
}

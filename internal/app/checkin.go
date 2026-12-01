package app

import (
	"errors"

	"github.com/yezihack/baili-work/internal/checkin"
)

var errCheckinUnavailable = errors.New("打卡服务未就绪（本地数据库不可用）")

// emitCheckinUpdated 在任何打卡写操作成功后广播，页面据此重拉卡片与热力图。
func (a *App) emitCheckinUpdated() {
	if a.ctx != nil {
		emitEvent(a.ctx, "checkin:updated")
	}
	// 打卡、补签与撤销都会改变徽章进度；判定只读当前数据，失败不影响打卡本体。
	a.evaluateBadges()
}

// CheckinGoalAdd 新建一个独立打卡目标。durationDays 按自然日计。
func (a *App) CheckinGoalAdd(title string, durationDays int64) (checkin.Goal, error) {
	if a.checkin == nil {
		return checkin.Goal{}, errCheckinUnavailable
	}
	goal, err := a.checkin.Add(title, int(durationDays))
	if err != nil {
		a.log.Warn().Err(err).Str("title", title).Msg("新增打卡目标失败")
		return checkin.Goal{}, err
	}
	a.emitCheckinUpdated()
	return goal, nil
}

// CheckinGoalList 返回打卡目标及卡片状态；includeArchived 为 true 时含已归档目标。
func (a *App) CheckinGoalList(includeArchived bool) ([]checkin.GoalDetail, error) {
	if a.checkin == nil {
		return nil, errCheckinUnavailable
	}
	return a.checkin.List(includeArchived)
}

// CheckinGoalRenew 以今天为起点续期，时限长度不变。
func (a *App) CheckinGoalRenew(id int64) error {
	if a.checkin == nil {
		return errCheckinUnavailable
	}
	if err := a.checkin.Renew(id); err != nil {
		a.log.Warn().Err(err).Int64("id", id).Msg("打卡续期失败")
		return err
	}
	a.emitCheckinUpdated()
	return nil
}

// CheckinGoalArchive / CheckinGoalUnarchive 归档或恢复打卡目标。
func (a *App) CheckinGoalArchive(id int64) error {
	if a.checkin == nil {
		return errCheckinUnavailable
	}
	if err := a.checkin.Archive(id); err != nil {
		a.log.Warn().Err(err).Int64("id", id).Msg("归档打卡目标失败")
		return err
	}
	a.emitCheckinUpdated()
	return nil
}

func (a *App) CheckinGoalUnarchive(id int64) error {
	if a.checkin == nil {
		return errCheckinUnavailable
	}
	if err := a.checkin.Unarchive(id); err != nil {
		a.log.Warn().Err(err).Int64("id", id).Msg("恢复打卡目标失败")
		return err
	}
	a.emitCheckinUpdated()
	return nil
}

// CheckinDo 在 day（YYYY-MM-DD，空串为今天）打卡并发奖。
func (a *App) CheckinDo(goalID int64, day string) (checkin.Record, error) {
	if a.checkin == nil {
		return checkin.Record{}, errCheckinUnavailable
	}
	record, err := a.checkin.Checkin(goalID, day)
	if err != nil {
		a.log.Warn().Err(err).Int64("goalID", goalID).Str("day", day).Msg("打卡失败")
		return checkin.Record{}, err
	}
	a.emitCheckinUpdated()
	a.emitGameUpdated()
	return record, nil
}

// CheckinUndo 撤销一次打卡：按原流水冲正灵石与修为，再删除记录。
func (a *App) CheckinUndo(recordID int64) error {
	if a.checkin == nil {
		return errCheckinUnavailable
	}
	if err := a.checkin.Undo(recordID); err != nil {
		a.log.Warn().Err(err).Int64("recordID", recordID).Msg("撤销打卡失败")
		return err
	}
	a.emitCheckinUpdated()
	a.emitGameUpdated()
	return nil
}

// CheckinHeatmap 返回全部打卡目标的年度贡献热力图。
func (a *App) CheckinHeatmap() (checkin.Heatmap, error) {
	if a.checkin == nil {
		return checkin.Heatmap{}, errCheckinUnavailable
	}
	return a.checkin.Heatmap()
}

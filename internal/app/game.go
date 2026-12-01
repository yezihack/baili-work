package app

import (
	"github.com/yezihack/baili-work/internal/game"
)

// ---------------------------------------------------------------------------
// 修行 API（灵石 / 修为 / 奖励兑换）
//
// 本层只做「服务可用性校验 → 调用领域服务 → 记录日志 → 广播事件」，
// 数值规则与流水幂等全部在 internal/game 中，不在绑定层重复实现。
// ---------------------------------------------------------------------------

// GameProfile 返回当前修行档案：灵石、修为、境界与连续完成。
func (a *App) GameProfile() (game.Profile, error) {
	if a.game == nil {
		return game.Profile{}, errGameUnavailable
	}
	p, err := a.game.Profile()
	if err != nil {
		a.log.Warn().Err(err).Msg("读取修行档案失败")
		return game.Profile{}, err
	}
	return p, nil
}

// GameLedger 返回最近的灵石/修为流水；limit<=0 时由领域服务取默认条数。
func (a *App) GameLedger(limit int) ([]game.LedgerEntry, error) {
	if a.game == nil {
		return nil, errGameUnavailable
	}
	entries, err := a.game.Ledger(limit)
	if err != nil {
		a.log.Warn().Err(err).Msg("读取修行流水失败")
		return nil, err
	}
	return entries, nil
}

// GameRewardList 返回奖励列表；includeArchived 为 true 时包含已归档项。
func (a *App) GameRewardList(includeArchived bool) ([]game.Reward, error) {
	if a.game == nil {
		return nil, errGameUnavailable
	}
	list, err := a.game.RewardList(includeArchived)
	if err != nil {
		a.log.Warn().Err(err).Msg("读取奖励列表失败")
		return nil, err
	}
	return list, nil
}

// GameRewardAdd 新增一项自定义奖励。新 ID 不返回给前端，写完由前端重拉列表。
func (a *App) GameRewardAdd(title string, cost int64, icon string) error {
	if a.game == nil {
		return errGameUnavailable
	}
	if _, err := a.game.RewardAdd(title, cost, icon); err != nil {
		a.log.Warn().Err(err).Str("title", title).Msg("新增奖励失败")
		return err
	}
	a.emitGameUpdated()
	return nil
}

// GameRewardUpdate 修改奖励的名称/代价/图标，archived 为 true 时归档（软删除）。
func (a *App) GameRewardUpdate(id int64, title string, cost int64, icon string, archived bool) error {
	if a.game == nil {
		return errGameUnavailable
	}
	if err := a.game.RewardUpdate(id, title, cost, icon, archived); err != nil {
		a.log.Warn().Err(err).Int64("id", id).Msg("更新奖励失败")
		return err
	}
	a.emitGameUpdated()
	return nil
}

// GameRedeem 用灵石兑换奖励，生成「待兑现」记录并同步扣款。
func (a *App) GameRedeem(rewardID int64) (game.Redemption, error) {
	if a.game == nil {
		return game.Redemption{}, errGameUnavailable
	}
	red, err := a.game.Redeem(rewardID)
	if err != nil {
		a.log.Warn().Err(err).Int64("rewardID", rewardID).Msg("兑换奖励失败")
		return game.Redemption{}, err
	}
	a.emitGameUpdated()
	return red, nil
}

// GameRedemptionList 返回全部兑换记录（含待兑现与已兑现）。
func (a *App) GameRedemptionList() ([]game.Redemption, error) {
	if a.game == nil {
		return nil, errGameUnavailable
	}
	list, err := a.game.RedemptionList()
	if err != nil {
		a.log.Warn().Err(err).Msg("读取兑换记录失败")
		return nil, err
	}
	return list, nil
}

// GameRedemptionFulfill 把待兑现记录标记为已兑现；重复调用由领域层保证幂等。
func (a *App) GameRedemptionFulfill(id int64) error {
	if a.game == nil {
		return errGameUnavailable
	}
	if err := a.game.RedemptionFulfill(id); err != nil {
		a.log.Warn().Err(err).Int64("id", id).Msg("标记奖励已兑现失败")
		return err
	}
	a.emitGameUpdated()
	return nil
}

// GameReset 重置修行进度：清空灵石/修为流水与兑换记录，重新发放起步灵石。
// 奖励商店与 TODO 任务保留；写操作完成后广播事件让前端重拉。
func (a *App) GameReset() error {
	if a.game == nil {
		return errGameUnavailable
	}
	if err := a.game.Reset(); err != nil {
		a.log.Warn().Err(err).Msg("重置修行进度失败")
		return err
	}
	a.emitGameUpdated()
	return nil
}

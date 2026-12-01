package app

import (
	"errors"

	"github.com/yezihack/baili-work/internal/badge"
)

var errBadgeUnavailable = errors.New("徽章服务未就绪（本地数据库不可用）")

// emitBadgeUpdated 在本次确实新获得徽章时广播，空列表不打扰前端。
func (a *App) emitBadgeUpdated(ids []string) {
	if a.ctx != nil && len(ids) > 0 {
		emitEvent(a.ctx, "badge:updated", ids)
	}
}

// evaluateBadges 在任务/打卡写入后做增量判定。判定失败只记日志，
// 绝不回滚已经提交的任务或打卡——徽章是旁路荣誉，不参与主链路。
func (a *App) evaluateBadges() {
	if a.badge == nil {
		return
	}
	earned, err := a.badge.Evaluate()
	if err != nil {
		a.log.Warn().Err(err).Msg("判定徽章失败")
		return
	}
	a.emitBadgeUpdated(earned)
}

// GameBadges 返回徽章墙：12 枚目录、当前进度、获得状态与获得时刻。
func (a *App) GameBadges() (badge.Summary, error) {
	if a.badge == nil {
		return badge.Summary{}, errBadgeUnavailable
	}
	return a.badge.List()
}

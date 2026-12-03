package app

import (
	"context"
	"fmt"
	"time"

	"github.com/yezihack/baili-work/internal/investledger"
)

// StockMarketOverview 读取股票市场缓存概览：交易所 / 板块数量与抓取时间。
func (a *App) StockMarketOverview() (investledger.StockMarketOverview, error) {
	ledger, err := a.requireLedger()
	if err != nil {
		return investledger.StockMarketOverview{}, err
	}
	return ledger.StockMarketOverview()
}

// StockMarketList 在本地缓存中分页检索股票，不发网络请求。
func (a *App) StockMarketList(exchange, board, keyword, sortBy string, page, pageSize int) (investledger.StockMarketListResult, error) {
	ledger, err := a.requireLedger()
	if err != nil {
		return investledger.StockMarketListResult{}, err
	}
	return ledger.StockMarketList(exchange, board, keyword, sortBy, page, pageSize)
}

// StockMarketRefresh 手动拉取全市场股票清单并替换缓存。
// 任一板块失败都保留旧缓存，错误信息直接返回给界面展示降级提示。
func (a *App) StockMarketRefresh() (investledger.StockMarketRefreshResult, error) {
	ledger, err := a.requireLedger()
	if err != nil {
		return investledger.StockMarketRefreshResult{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	res, err := ledger.StockMarketRefresh(ctx)
	if err != nil {
		a.log.Warn().Err(err).Msg("股票市场清单刷新失败")
		return res, err
	}
	a.log.Info().Int64("stocks", res.Total).Int64("fetchedAt", res.FetchedAt).Msg("股票市场清单已更新")
	return res, nil
}

// StockMarketHoldingPrefill 从股票市场加入持仓时回传表单预填字段。
func (a *App) StockMarketHoldingPrefill(code string) (investledger.StockHoldingPrefill, error) {
	ledger, err := a.requireLedger()
	if err != nil {
		return investledger.StockHoldingPrefill{}, err
	}
	prefill, err := ledger.StockByCode(code)
	if err != nil {
		return investledger.StockHoldingPrefill{}, fmt.Errorf("加入持仓失败: %w", err)
	}
	return prefill, nil
}

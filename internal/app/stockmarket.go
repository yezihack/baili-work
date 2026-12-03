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

// StockMarketList 在本地缓存中按行业 / 市值档 / 涨跌区间等条件分页检索股票，不发网络请求。
func (a *App) StockMarketList(exchange, board, industry, capTier, moveTier, keyword, sortBy string, onlyWatched bool, page, pageSize int) (investledger.StockMarketListResult, error) {
	ledger, err := a.requireLedger()
	if err != nil {
		return investledger.StockMarketListResult{}, err
	}
	return ledger.StockMarketList(exchange, board, industry, capTier, moveTier, keyword, sortBy, onlyWatched, page, pageSize)
}

// StockMarketIndustries 读取行业图谱首层聚合；交换所、板块与只看关注生效。
func (a *App) StockMarketIndustries(exchange, board string, onlyWatched bool) ([]investledger.StockIndustryGroup, error) {
	ledger, err := a.requireLedger()
	if err != nil {
		return nil, err
	}
	return ledger.StockIndustries(exchange, board, onlyWatched)
}

// StockMarketIndustryStocks 读取某行业个股，供图谱下钻；上限 500 只。
func (a *App) StockMarketIndustryStocks(industry, exchange, board string, onlyWatched bool, limit int) ([]investledger.StockRow, error) {
	ledger, err := a.requireLedger()
	if err != nil {
		return nil, err
	}
	return ledger.StockIndustryStocks(industry, exchange, board, onlyWatched, limit)
}

// StockMarketDetail 实时读取单只股票的缓存快照，供详情展示与手动同步按钮使用。
func (a *App) StockMarketDetail(code string) (investledger.StockRow, error) {
	ledger, err := a.requireLedger()
	if err != nil {
		return investledger.StockRow{}, err
	}
	return ledger.StockMarketDetail(code)
}

// StockMarketWatchlist 读取已关注股票代码。
func (a *App) StockMarketWatchlist() ([]string, error) {
	ledger, err := a.requireLedger()
	if err != nil {
		return nil, err
	}
	return ledger.StockWatchlist()
}

// StockMarketWatchSet 幂等增删关注清单；关注不是持仓，不产生任何奖励。
func (a *App) StockMarketWatchSet(code string, watched bool) error {
	ledger, err := a.requireLedger()
	if err != nil {
		return err
	}
	return ledger.StockWatchSet(code, watched)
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
		return res, fmt.Errorf("股票清单刷新失败，已保留原有缓存，请稍后重试：%w", err)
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

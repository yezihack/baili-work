package app

import (
	"context"
	"fmt"
	"strings"
	"time"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/yezihack/baili-work/internal/investledger"
	"github.com/yezihack/baili-work/internal/stockmarket"
)

const (
	stockAIProgressEvent      = "stock:ai-progress"
	stockBarometerTimeout     = 30 * time.Second
	stockSectorsTimeout       = 30 * time.Second
	stockSectorStocksTimeout  = 20 * time.Second
	stockNewsTimeout          = 25 * time.Second
	stockDeepProfileTimeout   = 35 * time.Second
	stockDebateMinAITimeout   = 3 * time.Minute
)

func (a *App) requireStockMarket() (*stockmarket.Service, error) {
	if a.stockMarket == nil {
		return nil, fmt.Errorf("股票市场情报服务不可用；若刚在基础设置中开启「投资管理」，请重启应用生效，或检查工作台库路径是否可写")
	}
	return a.stockMarket, nil
}

func (a *App) stockAITimeout(mode string) time.Duration {
	base := a.aiTimeout()
	if strings.EqualFold(strings.TrimSpace(mode), "debate") {
		d := base * 3
		if d < stockDebateMinAITimeout {
			return stockDebateMinAITimeout
		}
		return d
	}
	return base
}

func cleanStockProgressCode(code string) string {
	s := strings.TrimSpace(code)
	low := strings.ToLower(s)
	if len(s) == 8 && (strings.HasPrefix(low, "sh") || strings.HasPrefix(low, "sz") || strings.HasPrefix(low, "bj")) {
		return s[2:]
	}
	return s
}

func (a *App) emitStockAIProgress(ev stockmarket.AIProgressEvent) {
	if a.ctx == nil {
		return
	}
	wailsruntime.EventsEmit(a.ctx, stockAIProgressEvent, ev)
}

// ---------------------------------------------------------------------------
// 全市场清单与关注清单（基于 invest_stock_master）
// ---------------------------------------------------------------------------

// StockMarketOverview 读取股票市场缓存概览：交易所 / 板块数量与抓取时间。
func (a *App) StockMarketOverview() (investledger.StockMarketOverview, error) {
	ledger, err := a.requireLedger()
	if err != nil {
		return investledger.StockMarketOverview{}, err
	}
	return ledger.StockMarketOverview()
}

// StockMarketList 在本地缓存中按行业 / 市值档 / 涨跌区间等条件分页检索股票，不发网络请求。
// hideInactive 为 true 时过滤 price<=0 且 market_cap<=0 的无行情退市标的。
func (a *App) StockMarketList(exchange, board, industry, capTier, moveTier, keyword, sortBy string, onlyWatched bool, page, pageSize int, hideInactive bool) (investledger.StockMarketListResult, error) {
	ledger, err := a.requireLedger()
	if err != nil {
		return investledger.StockMarketListResult{}, err
	}
	return ledger.StockMarketList(exchange, board, industry, capTier, moveTier, keyword, sortBy, onlyWatched, page, pageSize, hideInactive)
}

// StockMarketIndustries 读取行业图谱首层聚合；交易所、板块与只看关注生效。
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

// ---------------------------------------------------------------------------
// 股市晴雨表、板块轮动、7x24 快讯与政策解读（基于 internal/stockmarket）
// ---------------------------------------------------------------------------

// StockMarketBarometer 读取股市晴雨表全景快照（核心指数、全球风向标、情绪温度、宽度、连板天梯与近 30 日历史）。
func (a *App) StockMarketBarometer(force bool) (stockmarket.MarketBarometer, error) {
	svc, err := a.requireStockMarket()
	if err != nil {
		return stockmarket.MarketBarometer{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), stockBarometerTimeout)
	defer cancel()
	res, err := svc.Barometer(ctx, force)
	if err != nil {
		a.log.Warn().Bool("force", force).Err(err).Msg("获取股市晴雨表失败")
		return res, err
	}
	return res, nil
}

// StockMarketSectors 读取行业板块与概念题材的涨跌与主力资金流聚合视图。
func (a *App) StockMarketSectors(force bool) (stockmarket.SectorOverview, error) {
	svc, err := a.requireStockMarket()
	if err != nil {
		return stockmarket.SectorOverview{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), stockSectorsTimeout)
	defer cancel()
	res, err := svc.Sectors(ctx, force)
	if err != nil {
		a.log.Warn().Bool("force", force).Err(err).Msg("获取板块轮动数据失败")
		return res, err
	}
	return res, nil
}

// StockMarketSectorStocks 下钻读取指定行业或概念板块的成分股列表。
func (a *App) StockMarketSectorStocks(sectorType, key, name string, limit int) ([]investledger.StockRow, error) {
	svc, err := a.requireStockMarket()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), stockSectorStocksTimeout)
	defer cancel()
	rows, err := svc.SectorStocks(ctx, sectorType, key, name, limit)
	if err != nil {
		a.log.Warn().Str("sectorType", sectorType).Str("key", key).Str("name", name).Err(err).Msg("获取板块成分股失败")
		return nil, err
	}
	return rows, nil
}

// StockMarketNews 读取多源融合去重后的 7x24 财经快讯流，支持按分类与仅看重点筛选。
func (a *App) StockMarketNews(category string, onlyHighlight bool, force bool) (stockmarket.NewsFeedResult, error) {
	svc, err := a.requireStockMarket()
	if err != nil {
		return stockmarket.NewsFeedResult{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), stockNewsTimeout)
	defer cancel()
	res, err := svc.News(ctx, category, onlyHighlight, force)
	if err != nil {
		a.log.Warn().Str("category", category).Bool("onlyHighlight", onlyHighlight).Err(err).Msg("获取 7x24 财经快讯失败")
		return res, err
	}
	return res, nil
}

// StockMarketAnalyzeDailyPolicy 调用已配置的 AI 复盘当日盘面与政策影响，并落库归档。
func (a *App) StockMarketAnalyzeDailyPolicy() (stockmarket.PolicyDigest, error) {
	svc, err := a.requireStockMarket()
	if err != nil {
		return stockmarket.PolicyDigest{}, err
	}
	client, err := a.aiClient()
	if err != nil {
		return stockmarket.PolicyDigest{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), a.aiTimeout())
	defer cancel()
	digest, err := svc.AnalyzeDailyPolicy(ctx, client)
	if err != nil {
		a.log.Warn().Err(err).Msg("AI 今日盘面与政策复盘失败")
		return stockmarket.PolicyDigest{}, err
	}
	a.log.Info().Int64("id", digest.ID).Str("model", digest.ModelName).Msg("已生成今日盘面与政策复盘")
	return digest, nil
}

// StockMarketAnalyzeNewsItem 调用已配置的 AI 拆解单条快讯的产业链传导与受影响板块，并落库归档。
func (a *App) StockMarketAnalyzeNewsItem(newsID string) (stockmarket.PolicyDigest, error) {
	svc, err := a.requireStockMarket()
	if err != nil {
		return stockmarket.PolicyDigest{}, err
	}
	client, err := a.aiClient()
	if err != nil {
		return stockmarket.PolicyDigest{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), a.aiTimeout())
	defer cancel()
	digest, err := svc.AnalyzeNewsItem(ctx, client, newsID)
	if err != nil {
		a.log.Warn().Str("newsId", newsID).Err(err).Msg("AI 单条快讯传导拆解失败")
		return stockmarket.PolicyDigest{}, err
	}
	a.log.Info().Int64("id", digest.ID).Str("newsId", newsID).Str("model", digest.ModelName).Msg("已生成单条快讯影响拆解")
	return digest, nil
}

// StockMarketPolicyDigests 读取历史政策复盘与单条快讯解读归档。
func (a *App) StockMarketPolicyDigests(limit int) ([]stockmarket.PolicyDigest, error) {
	svc, err := a.requireStockMarket()
	if err != nil {
		return nil, err
	}
	return svc.ListPolicyDigests(limit)
}

// StockMarketDeletePolicyDigest 删除单条政策/快讯解读记录。
func (a *App) StockMarketDeletePolicyDigest(id int64) error {
	svc, err := a.requireStockMarket()
	if err != nil {
		return err
	}
	return svc.DeletePolicyDigest(id)
}

// ---------------------------------------------------------------------------
// 全宽个股研究台与股票 AI 投研记录（含多轮追问）
// ---------------------------------------------------------------------------

// StockMarketDeepProfile 读取单只 A 股的实时盘口、K 线、本地技术指标、历史估值分位、F10 财报、资金流与公告资讯。
func (a *App) StockMarketDeepProfile(code, period string, force bool) (stockmarket.StockDeepProfile, error) {
	svc, err := a.requireStockMarket()
	if err != nil {
		return stockmarket.StockDeepProfile{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), stockDeepProfileTimeout)
	defer cancel()
	res, err := svc.DeepProfile(ctx, code, period, force)
	if err != nil {
		a.log.Warn().Str("code", code).Str("period", period).Err(err).Msg("获取个股深度研究画像失败")
		return res, err
	}
	return res, nil
}

// StockMarketRunAIAnalysis 执行个股 AI 深度分析（mode="quick" 快速单次 / "debate" 3 步多空辩论），
// 实时推送 stock:ai-progress 阶段进度并冻结分析时刻行情快照落库。
func (a *App) StockMarketRunAIAnalysis(code, mode, focus string) (stockmarket.StockAIAnalysis, error) {
	svc, err := a.requireStockMarket()
	if err != nil {
		return stockmarket.StockAIAnalysis{}, err
	}
	client, err := a.aiClient()
	if err != nil {
		return stockmarket.StockAIAnalysis{}, err
	}
	cleanMode := strings.ToLower(strings.TrimSpace(mode))
	if cleanMode != "debate" {
		cleanMode = "quick"
	}
	cleanCode := cleanStockProgressCode(code)

	ctx, cancel := context.WithTimeout(context.Background(), a.stockAITimeout(cleanMode))
	defer cancel()

	progress := func(stage, message string, percent int) {
		a.emitStockAIProgress(stockmarket.AIProgressEvent{
			Code:    cleanCode,
			Mode:    cleanMode,
			Stage:   stage,
			Message: message,
			Percent: percent,
		})
	}

	res, err := svc.RunAIAnalysis(ctx, client, code, cleanMode, focus, progress)
	if err != nil {
		a.log.Warn().Str("code", cleanCode).Str("mode", cleanMode).Err(err).Msg("个股 AI 深度分析失败")
		return stockmarket.StockAIAnalysis{}, err
	}
	a.log.Info().
		Int64("id", res.ID).
		Str("code", res.Code).
		Str("mode", res.Mode).
		Str("model", res.ModelName).
		Int("score", res.Decision.Score).
		Msg("已生成个股 AI 深度投研记录")
	return res, nil
}

// StockMarketListAIAnalyses 列出单只股票（code 非空）或全市场（code 为空）的股票 AI 投研记录，附带分析后至今涨跌幅。
func (a *App) StockMarketListAIAnalyses(code string, limit int) ([]stockmarket.StockAIAnalysis, error) {
	svc, err := a.requireStockMarket()
	if err != nil {
		return nil, err
	}
	return svc.ListAIAnalyses(code, limit)
}

// StockMarketGetAIAnalysis 读取单条股票 AI 投研记录及其全部追问对话。
func (a *App) StockMarketGetAIAnalysis(id int64) (stockmarket.StockAIAnalysisDetail, error) {
	svc, err := a.requireStockMarket()
	if err != nil {
		return stockmarket.StockAIAnalysisDetail{}, err
	}
	return svc.GetAIAnalysis(id)
}

// StockMarketFollowupAI 针对指定历史股票 AI 研报发起多轮追问并持久化问答。
func (a *App) StockMarketFollowupAI(analysisID int64, question string) (stockmarket.StockAIFollowup, error) {
	svc, err := a.requireStockMarket()
	if err != nil {
		return stockmarket.StockAIFollowup{}, err
	}
	client, err := a.aiClient()
	if err != nil {
		return stockmarket.StockAIFollowup{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), a.aiTimeout())
	defer cancel()
	res, err := svc.FollowupAI(ctx, client, analysisID, question)
	if err != nil {
		a.log.Warn().Int64("analysisId", analysisID).Err(err).Msg("个股 AI 投研追问失败")
		return stockmarket.StockAIFollowup{}, err
	}
	return res, nil
}

// StockMarketDeleteAIAnalysis 删除单条股票 AI 投研记录及其追问对话。
func (a *App) StockMarketDeleteAIAnalysis(id int64) error {
	svc, err := a.requireStockMarket()
	if err != nil {
		return err
	}
	return svc.DeleteAIAnalysis(id)
}

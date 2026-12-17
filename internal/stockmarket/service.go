package stockmarket

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/yezihack/baili-work/internal/ai"
	"github.com/yezihack/baili-work/internal/investledger"
)

// Option 配置 Service 可选依赖（主要用于单元测试注入 httptest 地址与固定时钟）。
type Option func(*Service)

// WithEndpoints 替换上游行情与资讯接口地址。
func WithEndpoints(ep Endpoints) Option {
	return func(s *Service) {
		s.endpoints = ep.withDefaults()
	}
}

// WithHTTPClient 替换 HTTP 客户端。
func WithHTTPClient(c *http.Client) Option {
	return func(s *Service) {
		if c != nil {
			s.client = c
		}
	}
}

// WithNow 注入时钟函数。
func WithNow(fn func() time.Time) Option {
	return func(s *Service) {
		if fn != nil {
			s.now = fn
		}
	}
}

// Service 是股票模块顶层领域服务，统一编排行情聚合、本地量化计算、缓存与 AI 投研。
type Service struct {
	db        *sql.DB
	store     *Store
	client    *http.Client
	endpoints Endpoints
	now       func() time.Time
	sf        singleflightGroup
}

// NewWithDB 复用工作台库共享 *sql.DB，幂等初始化 5 张 stock_* 表。
func NewWithDB(db *sql.DB, opts ...Option) (*Service, error) {
	if db == nil {
		return nil, errors.New("共享数据库连接不能为空")
	}
	s := &Service{
		db:        db,
		client:    &http.Client{Timeout: 12 * time.Second},
		endpoints: DefaultEndpoints(),
		now:       time.Now,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	st, err := NewStore(db, s.now)
	if err != nil {
		return nil, err
	}
	s.store = st
	return s, nil
}

// ---------------------------------------------------------------------------
// 1. 股市晴雨表
// ---------------------------------------------------------------------------

// Barometer 返回股市晴雨表全景快照（60s 防抖缓存，单源失败自动降级带 warnings）。
func (s *Service) Barometer(ctx context.Context, force bool) (MarketBarometer, error) {
	const cacheKey = "barometer:latest"
	if !force {
		if raw, _, fresh, ok := s.store.GetCache(cacheKey); ok && fresh {
			var cached MarketBarometer
			if json.Unmarshal([]byte(raw), &cached) == nil {
				cached.IsTradingSession = IsCNTradingSession(s.now())
				return cached, nil
			}
		}
	}

	v, err := s.sf.Do(cacheKey, func() (any, error) {
		return s.buildBarometer(ctx, force)
	})
	if err == nil && v != nil {
		res := v.(MarketBarometer)
		if data, mErr := json.Marshal(res); mErr == nil {
			s.store.PutCache(cacheKey, string(data), 60*time.Second)
		}
		return res, nil
	}

	// 全源故障时回退陈旧缓存，绝不整页白屏
	if raw, _, _, ok := s.store.GetCache(cacheKey); ok {
		var stale MarketBarometer
		if json.Unmarshal([]byte(raw), &stale) == nil {
			stale.IsTradingSession = IsCNTradingSession(s.now())
			stale.Warnings = append(stale.Warnings, "实时行情暂不可达，已展示最近一次缓存快照")
			return stale, nil
		}
	}
	return MarketBarometer{}, err
}

func (s *Service) buildBarometer(ctx context.Context, force bool) (MarketBarometer, error) {
	now := s.now()
	tradeDate := CNTradeDate(now)

	out := MarketBarometer{
		TradeDate:        tradeDate,
		Indices:          []IndexQuote{},
		GlobalIndices:    []IndexQuote{},
		Breadth:          MarketBreadth{Distribution: defaultEmptyBuckets(), MarketFlows: []CapitalFlowDay{}},
		LimitUpLadder:    []LimitUpStock{},
		LeadIndustries:   []SectorItem{},
		LagIndustries:    []SectorItem{},
		LeadConcepts:     []SectorItem{},
		TopInflowSectors: []SectorItem{},
		History:          []BarometerHistoryPoint{},
		IsTradingSession: IsCNTradingSession(now),
		FetchedAt:        now.Unix(),
		Sources:          []string{},
		Warnings:         []string{},
	}

	var (
		wg            sync.WaitGroup
		cnIdx         []IndexQuote
		globalIdx     []IndexQuote
		idxSources    []string
		idxWarnings   []string
		poolSnap      limitPoolSnapshot
		poolErr       error
		mktFlows      []CapitalFlowDay
		mktFlowErr    error
		sectorRes     SectorOverview
		sectorErr     error
		localBreadth  investledger.StockMarketBreadthCache
		localBreadErr error
	)

	wg.Add(5)
	go func() {
		defer wg.Done()
		cnIdx, globalIdx, idxSources, idxWarnings = s.fetchIndices(ctx)
	}()
	go func() {
		defer wg.Done()
		poolSnap, poolErr = s.fetchLimitPools(ctx, now)
	}()
	go func() {
		defer wg.Done()
		mktFlows, mktFlowErr = s.fetchMarketCapitalFlow(ctx, 10)
	}()
	go func() {
		defer wg.Done()
		sectorRes, sectorErr = s.Sectors(ctx, force)
	}()
	go func() {
		defer wg.Done()
		localBreadth, localBreadErr = investledger.StockMarketBreadthFromDB(s.db)
	}()
	wg.Wait()

	out.Indices = cnIdx
	out.GlobalIndices = globalIdx
	out.Sources = append(out.Sources, idxSources...)
	out.Warnings = append(out.Warnings, idxWarnings...)

	// 1) 本地全市场宽度（7 档涨跌分布 + 涨跌平家数）
	if localBreadErr == nil && localBreadth.ActiveCount > 0 {
		dist := make([]DistributionBucket, 0, len(localBreadth.Buckets))
		for _, b := range localBreadth.Buckets {
			dist = append(dist, DistributionBucket{Key: b.Key, Label: b.Label, Count: b.Count})
		}
		out.Breadth.ActiveCount = localBreadth.ActiveCount
		out.Breadth.UpCount = localBreadth.UpCount
		out.Breadth.DownCount = localBreadth.DownCount
		out.Breadth.FlatCount = localBreadth.FlatCount
		out.Breadth.LimitUpCount = localBreadth.LimitUpCount
		out.Breadth.LimitDownCount = localBreadth.LimitDownCount
		out.Breadth.Distribution = dist
		out.Breadth.TotalAmount = localBreadth.TotalAmount
		out.Sources = append(out.Sources, "local-stock-master")
	} else {
		out.Warnings = append(out.Warnings, "本地全市场清单尚未同步，可在「全市场选股」执行一次全量刷新以补全 7 档涨跌分布")
	}

	// 2) 实时涨停/炸板/跌停池覆盖精准值与连板天梯 Top 15
	if poolErr == nil {
		out.Breadth.PoolDate = poolSnap.PoolDate
		out.Breadth.LimitUpCount = poolSnap.ZTTotal
		out.Breadth.BrokenBoardCount = poolSnap.ZBTotal
		out.Breadth.LimitDownCount = poolSnap.DTTotal
		if denom := poolSnap.ZTTotal + poolSnap.ZBTotal; denom > 0 {
			out.Breadth.BrokenBoardRate = round1(float64(poolSnap.ZBTotal) / float64(denom) * 100)
		}
		ladder := poolSnap.ZTStocks
		if len(ladder) > 15 {
			ladder = ladder[:15]
		}
		out.LimitUpLadder = ladder
		out.Sources = append(out.Sources, "eastmoney-pool")
		if poolSnap.PoolDate != "" {
			out.TradeDate = poolSnap.PoolDate
		}
	} else {
		out.Warnings = append(out.Warnings, fmt.Sprintf("涨跌停池获取失败: %v", poolErr))
	}

	// 3) 两市总成交额优先取沪指 + 深指实时成交额（更贴近盘中最新值）
	var shAmt, szAmt, shChangePct float64
	for _, idx := range cnIdx {
		if idx.Code == "000001" {
			shAmt = idx.Amount
			shChangePct = idx.ChangePct
		} else if idx.Code == "399001" {
			szAmt = idx.Amount
		}
	}
	if shAmt+szAmt > 0 {
		out.Breadth.TotalAmount = shAmt + szAmt
	}

	// 4) 大盘主力资金流
	if mktFlowErr == nil && len(mktFlows) > 0 {
		out.Breadth.MarketFlows = mktFlows
		out.Breadth.MainNetInflow = mktFlows[len(mktFlows)-1].MainNet
		out.Sources = append(out.Sources, "eastmoney-fflow")
	} else if mktFlowErr != nil {
		out.Warnings = append(out.Warnings, fmt.Sprintf("大盘主力资金流获取失败: %v", mktFlowErr))
	}

	// 5) 板块主线速览（领涨/领跌行业 Top 6、领涨概念 Top 6、主力净流入 Top 6）
	if sectorErr == nil {
		if len(sectorRes.Industries) > 0 {
			out.LeadIndustries = takeTopSectors(sectorRes.Industries, 6)
			out.LagIndustries = takeBottomSectors(sectorRes.Industries, 6)
		}
		if len(sectorRes.Concepts) > 0 {
			out.LeadConcepts = takeTopSectors(sectorRes.Concepts, 6)
		}
		allSectors := append(append([]SectorItem{}, sectorRes.Industries...), sectorRes.Concepts...)
		sort.Slice(allSectors, func(i, j int) bool {
			return allSectors[i].NetInflow > allSectors[j].NetInflow
		})
		out.TopInflowSectors = takeTopSectors(allSectors, 6)
		out.Sources = append(out.Sources, "sina-sectors")
	} else {
		out.Warnings = append(out.Warnings, fmt.Sprintf("板块主线获取失败: %v", sectorErr))
	}

	// 6) 参考历史记录计算较前日放缩量比例
	histBefore, _ := s.store.ListBarometerHistory(30)
	for i := len(histBefore) - 1; i >= 0; i-- {
		if histBefore[i].TradeDate != out.TradeDate && histBefore[i].TotalAmount > 0 {
			out.Breadth.PrevTotalAmount = histBefore[i].TotalAmount
			if out.Breadth.TotalAmount > 0 {
				out.Breadth.AmountDeltaRatio = round1((out.Breadth.TotalAmount - histBefore[i].TotalAmount) / histBefore[i].TotalAmount * 100)
			}
			break
		}
	}

	// 7) 0-100 情绪温度计
	out.Sentiment = ComputeSentiment(out.Breadth, out.Indices)

	// 8) 有有效数据时幂等落库当日历史点，并加载近 30 日曲线
	if len(out.Indices) > 0 || out.Breadth.ActiveCount > 0 || out.Breadth.LimitUpCount > 0 {
		leadNames := make([]string, 0, 3)
		for i, sec := range out.LeadIndustries {
			if i >= 3 {
				break
			}
			leadNames = append(leadNames, sec.Name)
		}
		_ = s.store.UpsertBarometerHistory(BarometerHistoryPoint{
			TradeDate:      out.TradeDate,
			Sentiment:      out.Sentiment.Score,
			SHChangePct:    shChangePct,
			TotalAmount:    out.Breadth.TotalAmount,
			UpCount:        out.Breadth.UpCount,
			DownCount:      out.Breadth.DownCount,
			LimitUpCount:   out.Breadth.LimitUpCount,
			LimitDownCount: out.Breadth.LimitDownCount,
			LeadSectors:    leadNames,
			UpdatedAt:      now.Unix(),
		})
	}
	if hist, err := s.store.ListBarometerHistory(30); err == nil {
		out.History = hist
	}

	if len(out.Indices) == 0 && len(out.GlobalIndices) == 0 && out.Breadth.ActiveCount == 0 && len(out.LeadIndustries) == 0 {
		return out, fmt.Errorf("晴雨表所有数据源均不可用，请检查网络连接")
	}
	return out, nil
}

func defaultEmptyBuckets() []DistributionBucket {
	return []DistributionBucket{
		{Key: "limit-down", Label: "跌停"},
		{Key: "big-down", Label: "大跌(≤-5%)"},
		{Key: "down", Label: "小跌(-5~0%)"},
		{Key: "flat", Label: "平盘"},
		{Key: "up", Label: "小涨(0~5%)"},
		{Key: "big-up", Label: "大涨(≥5%)"},
		{Key: "limit-up", Label: "涨停"},
	}
}

func takeTopSectors(items []SectorItem, n int) []SectorItem {
	if len(items) == 0 {
		return []SectorItem{}
	}
	if len(items) > n {
		items = items[:n]
	}
	out := make([]SectorItem, len(items))
	copy(out, items)
	return out
}

func takeBottomSectors(items []SectorItem, n int) []SectorItem {
	if len(items) == 0 {
		return []SectorItem{}
	}
	cp := make([]SectorItem, len(items))
	copy(cp, items)
	sort.Slice(cp, func(i, j int) bool {
		if cp[i].ChangePct != cp[j].ChangePct {
			return cp[i].ChangePct < cp[j].ChangePct
		}
		return cp[i].NetInflow < cp[j].NetInflow
	})
	if len(cp) > n {
		cp = cp[:n]
	}
	return cp
}

// ---------------------------------------------------------------------------
// 2. 板块轮动与成分股下钻
// ---------------------------------------------------------------------------

// Sectors 返回行业板块与概念题材涨跌及资金流聚合视图（90s 缓存）。
func (s *Service) Sectors(ctx context.Context, force bool) (SectorOverview, error) {
	const cacheKey = "sectors:latest"
	if !force {
		if raw, _, fresh, ok := s.store.GetCache(cacheKey); ok && fresh {
			var cached SectorOverview
			if json.Unmarshal([]byte(raw), &cached) == nil {
				return cached, nil
			}
		}
	}
	v, err := s.sf.Do(cacheKey, func() (any, error) {
		return s.fetchSectors(ctx)
	})
	if err == nil && v != nil {
		res := v.(SectorOverview)
		if data, mErr := json.Marshal(res); mErr == nil {
			s.store.PutCache(cacheKey, string(data), 90*time.Second)
		}
		return res, nil
	}
	if raw, _, _, ok := s.store.GetCache(cacheKey); ok {
		var stale SectorOverview
		if json.Unmarshal([]byte(raw), &stale) == nil {
			stale.Warnings = append(stale.Warnings, "实时板块暂不可达，已展示最近缓存")
			return stale, nil
		}
	}
	return SectorOverview{Industries: []SectorItem{}, Concepts: []SectorItem{}, Sources: []string{}, Warnings: []string{}}, err
}

// SectorStocks 返回指定行业或概念板块的成分股列表（新浪节点直连 + 本地主表行业回退，3 分钟缓存）。
func (s *Service) SectorStocks(ctx context.Context, sectorType, key, name string, limit int) ([]investledger.StockRow, error) {
	if limit <= 0 || limit > 200 {
		limit = 80
	}
	key = strings.TrimSpace(key)
	name = strings.TrimSpace(name)

	// 若带有有效新浪节点键（new_* / gn_*），优先拉取新浪成分股并缓存 3 分钟
	if strings.HasPrefix(key, "new_") || strings.HasPrefix(key, "gn_") {
		cacheKey := fmt.Sprintf("sector_stocks:%s:%d", key, limit)
		if raw, _, fresh, ok := s.store.GetCache(cacheKey); ok && fresh {
			var cached []investledger.StockRow
			if json.Unmarshal([]byte(raw), &cached) == nil && len(cached) > 0 {
				return cached, nil
			}
		}
		if rows, err := s.fetchSinaNodeStocks(ctx, key, limit); err == nil && len(rows) > 0 {
			for i := range rows {
				if rows[i].Industry == "" && sectorType == "industry" {
					rows[i].Industry = name
				}
			}
			if data, mErr := json.Marshal(rows); mErr == nil {
				s.store.PutCache(cacheKey, string(data), 3*time.Minute)
			}
			return rows, nil
		}
	}

	// 回退：查本地 invest_stock_master 同行业成分股
	if name != "" {
		rows := s.queryLocalIndustryStocks(name, limit)
		if len(rows) > 0 {
			return rows, nil
		}
	}
	return []investledger.StockRow{}, nil
}

func (s *Service) queryLocalIndustryStocks(industry string, limit int) []investledger.StockRow {
	const q = `SELECT code, name, exchange, board, secid, price, change_pct, fetched_at,
	  COALESCE(industry, ''), market_cap, pe, pb, amount, turnover, listed_at,
	  CASE WHEN EXISTS(SELECT 1 FROM invest_stock_watchlist w WHERE w.code = invest_stock_master.code) THEN 1 ELSE 0 END,
	  CASE WHEN EXISTS(SELECT 1 FROM invest_holdings h WHERE h.code = invest_stock_master.code AND h.archived_at = 0) THEN 1 ELSE 0 END
	  FROM invest_stock_master
	  WHERE industry = ? AND NOT (price <= 0 AND market_cap <= 0)
	  ORDER BY change_pct DESC, amount DESC
	  LIMIT ?`
	rows, err := s.db.Query(q, industry, limit)
	if err != nil {
		return nil
	}
	defer rows.Close()
	out := make([]investledger.StockRow, 0, limit)
	for rows.Next() {
		var r investledger.StockRow
		var w, p int
		if err := rows.Scan(&r.Code, &r.Name, &r.Exchange, &r.Board, &r.SecID,
			&r.Price, &r.ChangePct, &r.FetchedAt, &r.Industry, &r.MarketCap,
			&r.PE, &r.PB, &r.Amount, &r.Turnover, &r.ListedAt, &w, &p); err != nil {
			continue
		}
		r.Watched = w == 1
		r.InPortfolio = p == 1
		out = append(out, r)
	}
	return out
}

// ---------------------------------------------------------------------------
// 3. 7x24 快讯与 AI 政策影响解读
// ---------------------------------------------------------------------------

// News 返回多源融合去重后的 7x24 快讯，支持按 category 与仅看重点筛选（60s 缓存）。
func (s *Service) News(ctx context.Context, category string, onlyHighlight bool, force bool) (NewsFeedResult, error) {
	full, err := s.loadAllNews(ctx, force)
	if err != nil {
		return NewsFeedResult{Items: []NewsItem{}, Sources: []string{}, Warnings: []string{}}, err
	}
	cat := strings.ToLower(strings.TrimSpace(category))
	if cat == "" || cat == "all" {
		if !onlyHighlight {
			return full, nil
		}
	}
	filtered := make([]NewsItem, 0, len(full.Items))
	for _, it := range full.Items {
		if cat != "" && cat != "all" && it.Category != cat {
			continue
		}
		if onlyHighlight && it.Importance != "highlight" {
			continue
		}
		filtered = append(filtered, it)
	}
	full.Items = filtered
	full.Total = len(filtered)
	return full, nil
}

func (s *Service) loadAllNews(ctx context.Context, force bool) (NewsFeedResult, error) {
	const cacheKey = "news:latest"
	if !force {
		if raw, _, fresh, ok := s.store.GetCache(cacheKey); ok && fresh {
			var cached NewsFeedResult
			if json.Unmarshal([]byte(raw), &cached) == nil {
				return cached, nil
			}
		}
	}
	v, err := s.sf.Do(cacheKey, func() (any, error) {
		return s.fetchMarketNews(ctx)
	})
	if err == nil && v != nil {
		res := v.(NewsFeedResult)
		if data, mErr := json.Marshal(res); mErr == nil {
			s.store.PutCache(cacheKey, string(data), 60*time.Second)
		}
		return res, nil
	}
	if raw, _, _, ok := s.store.GetCache(cacheKey); ok {
		var stale NewsFeedResult
		if json.Unmarshal([]byte(raw), &stale) == nil {
			stale.Warnings = append(stale.Warnings, "实时快讯源暂不可达，已展示最近缓存")
			return stale, nil
		}
	}
	return NewsFeedResult{}, err
}

// AnalyzeDailyPolicy 调用 AI 复盘当日政策与盘面影响，并将结构化影响矩阵落库。
func (s *Service) AnalyzeDailyPolicy(ctx context.Context, client ai.Client) (PolicyDigest, error) {
	newsRes, err := s.loadAllNews(ctx, false)
	if err != nil || len(newsRes.Items) == 0 {
		return PolicyDigest{}, fmt.Errorf("拉取 7x24 快讯素材失败，无法生成政策复盘: %v", err)
	}
	var baroPtr *MarketBarometer
	if baro, bErr := s.Barometer(ctx, false); bErr == nil {
		baroPtr = &baro
	}
	digest, err := AnalyzeDailyPolicy(ctx, client, baroPtr, newsRes.Items, CNTradeDate(s.now()))
	if err != nil {
		return PolicyDigest{}, err
	}
	return s.store.SavePolicyDigest(digest)
}

// AnalyzeNewsItem 调用 AI 对指定 ID 的单条快讯拆解产业链上下游传导影响，并落库。
func (s *Service) AnalyzeNewsItem(ctx context.Context, client ai.Client, newsID string) (PolicyDigest, error) {
	newsID = strings.TrimSpace(newsID)
	if newsID == "" {
		return PolicyDigest{}, errors.New("快讯 ID 不能为空")
	}
	newsRes, err := s.loadAllNews(ctx, false)
	if err != nil {
		return PolicyDigest{}, fmt.Errorf("读取快讯缓存失败: %w", err)
	}
	var target *NewsItem
	for i := range newsRes.Items {
		if newsRes.Items[i].ID == newsID {
			target = &newsRes.Items[i]
			break
		}
	}
	if target == nil {
		return PolicyDigest{}, fmt.Errorf("未在当前快讯流中找到 %s，请刷新后重试", newsID)
	}
	var baroPtr *MarketBarometer
	if baro, bErr := s.Barometer(ctx, false); bErr == nil {
		baroPtr = &baro
	}
	digest, err := AnalyzeSingleNews(ctx, client, *target, baroPtr)
	if err != nil {
		return PolicyDigest{}, err
	}
	return s.store.SavePolicyDigest(digest)
}

// ListPolicyDigests 读取历史政策复盘与单条快讯解读归档。
func (s *Service) ListPolicyDigests(limit int) ([]PolicyDigest, error) {
	return s.store.ListPolicyDigests(limit)
}

// DeletePolicyDigest 删除单条政策解读记录。
func (s *Service) DeletePolicyDigest(id int64) error {
	return s.store.DeletePolicyDigest(id)
}

// ---------------------------------------------------------------------------
// 4. 全宽个股研究台深度画像
// ---------------------------------------------------------------------------

// DeepProfile 并发拉取单只 A 股的实时盘口、K 线、技术指标、历史估值分位、F10 财报、资金流、公告与新闻。
// 单源失败优雅降级为 warnings，保证研究台主体始终可用。
func (s *Service) DeepProfile(ctx context.Context, code, period string, force bool) (StockDeepProfile, error) {
	cleanCode := normalizeStockCode(code)
	if len(cleanCode) != 6 {
		return StockDeepProfile{}, fmt.Errorf("请输入 6 位 A 股代码，当前为 %q", code)
	}
	period = normalizePeriod(period)

	out := StockDeepProfile{
		Code:        cleanCode,
		Period:      period,
		Concepts:    []string{},
		KLine:       []KLineBar{},
		Financials:  []FinancialPeriod{},
		CapitalFlow: []CapitalFlowDay{},
		Notices:     []StockNoticeItem{},
		News:        []StockNewsItem{},
		FetchedAt:   s.now().Unix(),
		Warnings:    []string{},
	}

	master, hasMaster := s.store.lookupStockMaster(cleanCode)
	out.InPortfolio, out.HoldingID = s.store.lookupHoldingStatus(cleanCode)
	out.Watched = s.store.lookupWatched(cleanCode)
	if hasMaster {
		out.Industry = master.Industry
	}

	var (
		wg        sync.WaitGroup
		quote     StockRealtimeQuote
		quoteErr  error
		klines    []KLineBar
		klineErr  error
		benchKL   []KLineBar
		valPts    []ValuationPoint
		valErr    error
		fins      []FinancialPeriod
		finErr    error
		tags      []string
		tagsErr   error
		flows     []CapitalFlowDay
		flowErr   error
		notices   []StockNoticeItem
		noticeErr error
		news      []StockNewsItem
		newsErr   error
	)

	wg.Add(9)
	go func() {
		defer wg.Done()
		quote, quoteErr = s.fetchStockRealtimeQuote(ctx, cleanCode)
	}()
	go func() {
		defer wg.Done()
		klines, _, klineErr = s.fetchKLine(ctx, cleanCode, period, 300)
	}()
	go func() {
		defer wg.Done()
		benchKL = s.fetchCSI300KLine(ctx, period)
	}()
	go func() {
		defer wg.Done()
		valPts, valErr = s.fetchValuationHistory(ctx, cleanCode, force)
	}()
	go func() {
		defer wg.Done()
		fins, finErr = s.fetchFinancials(ctx, cleanCode, force)
	}()
	go func() {
		defer wg.Done()
		tags, tagsErr = s.fetchConceptTags(ctx, cleanCode, force)
	}()
	go func() {
		defer wg.Done()
		flows, flowErr = s.fetchStockCapitalFlow(ctx, cleanCode, 20)
	}()
	go func() {
		defer wg.Done()
		notices, noticeErr = s.fetchStockNotices(ctx, cleanCode, 10)
	}()
	go func() {
		defer wg.Done()
		news, newsErr = s.fetchStockNews(ctx, cleanCode, master.Name, 10)
	}()
	wg.Wait()

	// 1) 实时盘口（失败时用本地主表兜底）
	if quoteErr == nil && quote.Code != "" {
		out.Quote = quote
	} else {
		if hasMaster {
			out.Quote = StockRealtimeQuote{
				Code:           master.Code,
				Name:           master.Name,
				Exchange:       master.Exchange,
				Board:          master.Board,
				SecID:          master.SecID,
				Price:          master.Price,
				ChangePct:      master.ChangePct,
				PE:        master.PE,
				PB:        master.PB,
				MarketCap: master.MarketCap,
				Amount:    master.Amount,
				Turnover:  master.Turnover,
				Industry:  master.Industry,
			}
			out.Warnings = append(out.Warnings, fmt.Sprintf("实时盘口获取失败，已回退本地主表快照: %v", quoteErr))
		} else {
			exch, board := inferExchangeBoard("", cleanCode)
			secID, _ := codeToSecID(cleanCode)
			out.Quote = StockRealtimeQuote{Code: cleanCode, Name: cleanCode, Exchange: exch, Board: board, SecID: secID}
			out.Warnings = append(out.Warnings, fmt.Sprintf("实时盘口获取失败: %v", quoteErr))
		}
	}
	if out.Quote.Name == "" && hasMaster {
		out.Quote.Name = master.Name
	}
	out.Name = out.Quote.Name

	// 2) K 线与本地纯 Go 技术指标
	if klineErr == nil && len(klines) > 0 {
		out.KLine = klines
		out.Technical = ComputeTechnicalSnapshot(klines, benchKL, period)
		// 补全实时报价里缺失的价/52周极值
		lastBar := klines[len(klines)-1]
		if out.Quote.Price <= 0 {
			out.Quote.Price = lastBar.Close
			out.Quote.ChangePct = lastBar.ChangePct
		}
		if out.Quote.High52W <= 0 {
			out.Quote.High52W = out.Technical.High52W
			out.Quote.Low52W = out.Technical.Low52W
		}
	} else {
		out.Technical = ComputeTechnicalSnapshot(nil, nil, period)
		out.Warnings = append(out.Warnings, fmt.Sprintf("K 线数据获取失败: %v", klineErr))
	}

	// 3) 概念标签（先于估值行业名补全）
	if tagsErr == nil && len(tags) > 0 {
		out.Concepts = tags
		if out.Industry == "" {
			out.Industry = tags[0]
		}
	} else if tagsErr != nil {
		out.Warnings = append(out.Warnings, fmt.Sprintf("概念标签获取失败: %v", tagsErr))
	}
	out.Quote.Industry = out.Industry

	// 4) 历史估值分位 + 同行业中位数对比
	peerPE, peerPB, peerCnt := s.store.lookupIndustryValuationPeers(out.Industry)
	if valErr != nil {
		out.Warnings = append(out.Warnings, fmt.Sprintf("历史估值分位获取失败: %v", valErr))
	}
	out.Valuation = ComputeValuationLevel(out.Quote.PE, out.Quote.PB, valPts, out.Industry, peerPE, peerPB, peerCnt)
	if out.Quote.PE == 0 && out.Valuation.PETTM != 0 {
		out.Quote.PE = out.Valuation.PETTM
	}
	if out.Quote.PB == 0 && out.Valuation.PBMRQ != 0 {
		out.Quote.PB = out.Valuation.PBMRQ
	}

	// 5) F10 财报
	if finErr == nil && fins != nil {
		out.Financials = fins
	} else if finErr != nil {
		out.Warnings = append(out.Warnings, fmt.Sprintf("F10 财报获取失败: %v", finErr))
	}

	// 6) 20 日资金流
	if flowErr == nil && flows != nil {
		out.CapitalFlow = flows
	} else if flowErr != nil {
		out.Warnings = append(out.Warnings, fmt.Sprintf("个股资金流获取失败: %v", flowErr))
	}

	// 7) 公告与新闻
	if noticeErr == nil && notices != nil {
		out.Notices = notices
	} else if noticeErr != nil {
		out.Warnings = append(out.Warnings, fmt.Sprintf("个股公告获取失败: %v", noticeErr))
	}
	if newsErr == nil && news != nil {
		out.News = news
	} else if newsErr != nil {
		out.Warnings = append(out.Warnings, fmt.Sprintf("个股新闻获取失败: %v", newsErr))
	}

	if out.Quote.Price <= 0 && len(out.KLine) == 0 && len(out.Financials) == 0 {
		return out, fmt.Errorf("无法获取股票 %s 的任何有效数据，请检查代码或网络", cleanCode)
	}
	return out, nil
}

// ---------------------------------------------------------------------------
// 5. 双模式个股 AI 深度分析、历史回溯与多轮追问
// ---------------------------------------------------------------------------

// RunAIAnalysis 执行个股 AI 深度分析（mode="quick" 或 "debate"），冻结分析时行情快照并落库。
func (s *Service) RunAIAnalysis(
	ctx context.Context,
	client ai.Client,
	code, mode, focus string,
	progress ProgressFunc,
) (StockAIAnalysis, error) {
	if client == nil {
		return StockAIAnalysis{}, errors.New("AI 服务未配置，请先在「系统管理 → 设置」配置至少一个可用模型")
	}
	cleanCode := normalizeStockCode(code)
	if len(cleanCode) != 6 {
		return StockAIAnalysis{}, fmt.Errorf("无效的股票代码: %q", code)
	}
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode != "debate" {
		mode = "quick"
	}

	emitProgress(progress, "prepare", "正在采集个股盘口、K线技术面、历史估值、F10 财报与市场情报...", 10)
	profile, err := s.DeepProfile(ctx, cleanCode, "day", false)
	if err != nil {
		return StockAIAnalysis{}, fmt.Errorf("采集个股投研素材失败: %w", err)
	}

	var baroPtr *MarketBarometer
	var sentimentAtTime float64
	if baro, bErr := s.Barometer(ctx, false); bErr == nil {
		baroPtr = &baro
		sentimentAtTime = baro.Sentiment.Score
	}
	var mktNews []NewsItem
	if newsRes, nErr := s.loadAllNews(ctx, false); nErr == nil {
		mktNews = newsRes.Items
	}

	material := BuildStockAnalysisMaterial(profile, baroPtr, mktNews, focus)

	var (
		card      AIDecisionCard
		markdown  string
		debateLog string
		modelName string
	)
	if mode == "debate" {
		card, markdown, debateLog, modelName, err = runDebateStockAnalysis(ctx, client, profile, material, progress)
	} else {
		card, markdown, modelName, err = runQuickStockAnalysis(ctx, client, profile, material, progress)
	}
	if err != nil {
		return StockAIAnalysis{}, err
	}

	record := StockAIAnalysis{
		Code:             profile.Quote.Code,
		Name:             profile.Quote.Name,
		Mode:             mode,
		ModelName:        modelName,
		Focus:            strings.TrimSpace(focus),
		PriceAtAnalysis:  profile.Quote.Price,
		ChangeAtAnalysis: profile.Quote.ChangePct,
		PEAtAnalysis:     profile.Quote.PE,
		PBAtAnalysis:     profile.Quote.PB,
		SentimentAtTime:  sentimentAtTime,
		Decision:         card,
		Content:          markdown,
		DebateLog:        debateLog,
		CreatedAt:        s.now().Unix(),
	}
	saved, err := s.store.SaveAIAnalysis(record)
	if err != nil {
		return StockAIAnalysis{}, err
	}
	// 若本地主表尚未有该股价格，直接以本次实时价回填展示
	if saved.CurrentPrice <= 0 && profile.Quote.Price > 0 {
		saved.CurrentPrice = profile.Quote.Price
		saved.ReturnSincePct = 0
		saved.HasLiveReturn = true
	}
	emitProgress(progress, "done", "AI 个股深度研报已生成并归档", 100)
	return saved, nil
}

// ListAIAnalyses 列出单只股票（code 非空）或全局（code 为空）的历史 AI 投研记录，附带分析后至今涨跌幅。
func (s *Service) ListAIAnalyses(code string, limit int) ([]StockAIAnalysis, error) {
	return s.store.ListAIAnalyses(code, limit)
}

// GetAIAnalysis 读取单条历史研报及全部追问对话。
func (s *Service) GetAIAnalysis(id int64) (StockAIAnalysisDetail, error) {
	return s.store.GetAIAnalysis(id)
}

// FollowupAI 针对指定历史研报发起多轮追问并持久化问答。
func (s *Service) FollowupAI(ctx context.Context, client ai.Client, analysisID int64, question string) (StockAIFollowup, error) {
	question = strings.TrimSpace(question)
	if question == "" {
		return StockAIFollowup{}, errors.New("追问内容不能为空")
	}
	detail, err := s.store.GetAIAnalysis(analysisID)
	if err != nil {
		return StockAIFollowup{}, err
	}

	a := detail.Analysis
	reportExcerpt := a.Content
	if r := []rune(reportExcerpt); len(r) > 3200 {
		reportExcerpt = string(r[:3200]) + "\n...(后略)"
	}

	anchorCtx := fmt.Sprintf(
		"以下是用户正在复盘的历史个股研报背景（禁止编造超出本背景与已知事实的新数据；仍须保持条件触发式建议与客观立场）：\n"+
			"- 标的：%s（%s）｜分析模式：%s｜分析时股价：%.2f（PE %.2f / PB %.2f / 情绪 %.1f）｜当前参考价：%.2f（分析后至今 %+.2f%%）\n"+
			"- 决策卡：评分 %d｜评级 %s｜风险 %s｜核心结论：%s\n\n"+
			"## 原研报正文\n%s",
		a.Name, a.Code, a.Mode, a.PriceAtAnalysis, a.PEAtAnalysis, a.PBAtAnalysis, a.SentimentAtTime,
		a.CurrentPrice, a.ReturnSincePct, a.Decision.Score, a.Decision.Rating, a.Decision.RiskLevel, a.Decision.OneLineThesis,
		reportExcerpt,
	)

	messages := []ai.Message{
		{Role: "system", Content: "你是严谨的 A 股投研顾问。回答用户对历史研报的追问时，必须基于原研报与已知数据，不得编造未提供的数据；回答简洁分点（400 字以内），涉及策略仅给条件触发式观察建议，并提示不构成投资建议。"},
		{Role: "user", Content: anchorCtx},
		{Role: "assistant", Content: "已了解该份历史研报与冻结快照背景，请提出你的追问。"},
	}

	// 携带最近 10 条历史追问形成连贯多轮对话
	hist := detail.Followups
	if len(hist) > 10 {
		hist = hist[len(hist)-10:]
	}
	for _, f := range hist {
		role := "user"
		if f.Role == "assistant" {
			role = "assistant"
		}
		messages = append(messages, ai.Message{Role: role, Content: f.Content})
	}
	messages = append(messages, ai.Message{Role: "user", Content: question})

	answer, modelName, err := chatWithModel(ctx, client, messages)
	if err != nil {
		return StockAIFollowup{}, err
	}

	if _, err := s.store.SaveAIFollowup(StockAIFollowup{
		AnalysisID: analysisID,
		Role:       "user",
		Content:    question,
	}); err != nil {
		return StockAIFollowup{}, err
	}

	saved, err := s.store.SaveAIFollowup(StockAIFollowup{
		AnalysisID: analysisID,
		Role:       "assistant",
		Content:    strings.TrimSpace(answer),
		ModelName:  modelName,
	})
	if err != nil {
		return StockAIFollowup{}, err
	}
	return saved, nil
}

// DeleteAIAnalysis 删除单条 AI 投研记录及其追问对话。
func (s *Service) DeleteAIAnalysis(id int64) error {
	return s.store.DeleteAIAnalysis(id)
}

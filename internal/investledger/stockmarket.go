package investledger

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
)

// 股票市场按交易所与板块两级分类。fs 为东方财富 clist 的板块筛选参数。
type stockBoardDef struct {
	Key          string
	Name         string
	Exchange     string
	ExchangeName string
	FS           string
}

var stockBoardDefs = []stockBoardDef{
	{Key: "sh-main", Name: "上交所主板", Exchange: "sh", ExchangeName: "上交所", FS: "m:1+t:2"},
	{Key: "star", Name: "科创板", Exchange: "sh", ExchangeName: "上交所", FS: "m:1+t:23"},
	{Key: "sz-main", Name: "深交所主板", Exchange: "sz", ExchangeName: "深交所", FS: "m:0+t:6"},
	{Key: "chinext", Name: "创业板", Exchange: "sz", ExchangeName: "深交所", FS: "m:0+t:80"},
	{Key: "bse", Name: "北交所", Exchange: "bj", ExchangeName: "北交所", FS: "m:0+t:81+s:2048"},
}

const (
	stockMarketPageSize = 100
	maxIndustryStocks   = 500
	// 行业缺失统一落空字符串，展示层映射为「未分类」；筛选键为 unknown。
	industryUnknownKey   = "unknown"
	industryUnknownLabel = "未分类"
	// 市值档阈值，单位人民币元。
	capMicroMax = 20e8
	capSmallMax = 100e8
	capMidMax   = 500e8
)

// StockRow 股票市场清单中的一只在市 A 股。price / changePct 为 0 表示停牌或接口未给值。
type StockRow struct {
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	Exchange    string  `json:"exchange"`
	Board       string  `json:"board"`
	SecID       string  `json:"secId"`
	Price       float64 `json:"price"`
	ChangePct   float64 `json:"changePct"`
	FetchedAt   int64   `json:"fetchedAt"`
	Industry    string  `json:"industry"`
	MarketCap   float64 `json:"marketCap"`
	PE          float64 `json:"pe"`
	PB          float64 `json:"pb"`
	Amount      float64 `json:"amount"`
	Turnover    float64 `json:"turnover"`
	ListedAt    int64   `json:"listedAt"`
	Watched     bool    `json:"watched"`
	InPortfolio bool    `json:"inPortfolio"`
}

// StockBreadthBucket 涨跌分布直方图的单个区间桶，Key 与选股 moveTier 一一对应。
type StockBreadthBucket struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Count int    `json:"count"`
}

// StockMarketBreadthCache 从本地全市场缓存聚合的市场宽度与 7 档涨跌分布。
type StockMarketBreadthCache struct {
	TotalCount     int                  `json:"totalCount"`
	ActiveCount    int                  `json:"activeCount"`
	UpCount        int                  `json:"upCount"`
	DownCount      int                  `json:"downCount"`
	FlatCount      int                  `json:"flatCount"`
	LimitUpCount   int                  `json:"limitUpCount"`
	LimitDownCount int                  `json:"limitDownCount"`
	TotalAmount    float64              `json:"totalAmount"`
	FetchedAt      int64                `json:"fetchedAt"`
	Buckets        []StockBreadthBucket `json:"buckets"`
}

// StockExchangeCount 一个交易所的股票数量。
type StockExchangeCount struct {
	Key   string `json:"key"`
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

// StockBoardCount 一个板块的股票数量。
type StockBoardCount struct {
	Key      string `json:"key"`
	Name     string `json:"name"`
	Exchange string `json:"exchange"`
	Count    int64  `json:"count"`
}

// StockIndustryGroup 行业图谱首层节点：行业名称、股票数、平均涨跌幅与总市值。
type StockIndustryGroup struct {
	Name      string  `json:"name"`
	Count     int64   `json:"count"`
	AvgChange float64 `json:"avgChange"`
	MarketCap float64 `json:"marketCap"`
}

// StockMarketOverview 缓存概览：总量、抓取时间与各分类数量。
type StockMarketOverview struct {
	Total     int64                `json:"total"`
	FetchedAt int64                `json:"fetchedAt"`
	HasCache  bool                 `json:"hasCache"`
	Exchanges []StockExchangeCount `json:"exchanges"`
	Boards    []StockBoardCount    `json:"boards"`
}

// StockMarketListResult 本地缓存的分页检索结果。
type StockMarketListResult struct {
	Rows      []StockRow `json:"rows"`
	Total     int64      `json:"total"`
	Page      int        `json:"page"`
	PageSize  int        `json:"pageSize"`
	FetchedAt int64      `json:"fetchedAt"`
}

// StockMarketRefreshResult 一次全量刷新的结果摘要。
type StockMarketRefreshResult struct {
	Total     int64             `json:"total"`
	FetchedAt int64             `json:"fetchedAt"`
	Boards    []StockBoardCount `json:"boards"`
	Source    string            `json:"source"`
	Message   string            `json:"message"`
}

// StockHoldingPrefill 从股票市场加入持仓时回传给表单的预填字段。
type StockHoldingPrefill struct {
	Code      string  `json:"code"`
	Name      string  `json:"name"`
	AssetType string  `json:"assetType"`
	Nav       float64 `json:"nav"`
}

// StockMarketProvider 全市场股票清单数据源。
type StockMarketProvider interface {
	FetchMarket(ctx context.Context) ([]StockRow, error)
}

// FetchMarket 从东方财富 clist 分页拉取五个板块的全部在市 A 股。
// 全量代码表超过客户端读取上限，因此按板块分页拉取并在调用方事务替换缓存。
func (p *EastmoneyProvider) FetchMarket(ctx context.Context) ([]StockRow, error) {
	seen := make(map[string]struct{})
	rows := make([]StockRow, 0, 6000)
	for _, board := range stockBoardDefs {
		items, err := p.fetchStockBoard(ctx, board)
		if err != nil {
			return nil, fmt.Errorf("抓取%s股票清单失败: %w", board.Name, err)
		}
		for _, item := range items {
			if _, ok := seen[item.Code]; ok {
				continue
			}
			seen[item.Code] = struct{}{}
			rows = append(rows, item)
		}
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("股票清单未返回任何股票")
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Code < rows[j].Code })
	return rows, nil
}

func (p *EastmoneyProvider) fetchStockBoard(ctx context.Context, board stockBoardDef) ([]StockRow, error) {
	rows := make([]StockRow, 0, stockMarketPageSize)
	var total int64
	// 单板块上限 200 页，避免接口异常时无限翻页。
	for page := 1; page <= 200; page++ {
		q := url.Values{}
		q.Set("pn", strconv.Itoa(page))
		q.Set("pz", strconv.Itoa(stockMarketPageSize))
		q.Set("po", "0")
		q.Set("np", "1")
		q.Set("fltt", "2")
		q.Set("invt", "2")
		q.Set("fid", "f12")
		q.Set("fs", board.FS)
		q.Set("fields", "f12,f13,f14,f2,f3,f100,f20,f9,f23,f6,f8,f26")
		data, err := p.get(ctx, p.marketBaseURL+"?"+q.Encode(), map[string]string{
			"Referer": "https://quote.eastmoney.com/",
			"Accept":  "application/json, text/plain, */*",
		})
		if err != nil {
			return nil, err
		}
		var resp struct {
			Data *struct {
				Total int64 `json:"total"`
				Diff  []struct {
					Code      string `json:"f12"`
					Name      string `json:"f14"`
					Price     any    `json:"f2"`
					Change    any    `json:"f3"`
					Industry  any    `json:"f100"`
					MarketCap any    `json:"f20"`
					PE        any    `json:"f9"`
					PB        any    `json:"f23"`
					Amount    any    `json:"f6"`
					Turnover  any    `json:"f8"`
					ListedAt  any    `json:"f26"`
				} `json:"diff"`
			} `json:"data"`
		}
		if err := json.Unmarshal(jsonBody(data), &resp); err != nil {
			return nil, fmt.Errorf("解析%s股票清单失败: %w", board.Name, err)
		}
		if resp.Data == nil {
			return nil, fmt.Errorf("%s股票清单未返回数据", board.Name)
		}
		total = resp.Data.Total
		for _, item := range resp.Data.Diff {
			code := strings.TrimSpace(item.Code)
			name := strings.TrimSpace(item.Name)
			if len(code) != 6 || name == "" {
				continue
			}
			if _, err := strconv.Atoi(code); err != nil {
				continue
			}
			secPrefix := "0."
			if board.Exchange == "sh" {
				secPrefix = "1."
			}
			industry, _ := item.Industry.(string)
			rows = append(rows, StockRow{
				Code: code, Name: name, Exchange: board.Exchange, Board: board.Key,
				SecID:     secPrefix + code,
				Price:     floatFromAny(item.Price),
				ChangePct: floatFromAny(item.Change),
				Industry:  strings.TrimSpace(industry),
				MarketCap: floatFromAny(item.MarketCap),
				PE:        floatFromAny(item.PE),
				PB:        floatFromAny(item.PB),
				Amount:    floatFromAny(item.Amount),
				Turnover:  floatFromAny(item.Turnover),
				ListedAt:  int64(floatFromAny(item.ListedAt)),
			})
		}
		if len(resp.Data.Diff) < stockMarketPageSize || len(rows) >= int(total) {
			break
		}
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("%s股票清单为空", board.Name)
	}
	return rows, nil
}

// StockMarketOverview 读取本地缓存概览，不发网络请求。
func (s *Service) StockMarketOverview() (StockMarketOverview, error) {
	out := StockMarketOverview{Exchanges: []StockExchangeCount{}, Boards: []StockBoardCount{}}
	err := s.db.QueryRow(`SELECT COUNT(*), COALESCE(MAX(fetched_at), 0) FROM invest_stock_master`).Scan(&out.Total, &out.FetchedAt)
	if err != nil {
		return out, fmt.Errorf("读取股票市场缓存失败: %w", err)
	}
	out.HasCache = out.Total > 0
	rows, err := s.db.Query(`SELECT exchange, board, COUNT(*) FROM invest_stock_master GROUP BY exchange, board`)
	if err != nil {
		return out, fmt.Errorf("读取股票市场分类失败: %w", err)
	}
	defer rows.Close()
	boardIndex := make(map[string]int, len(stockBoardDefs))
	exchangeIndex := make(map[string]int, len(stockBoardDefs))
	for _, def := range stockBoardDefs {
		out.Boards = append(out.Boards, StockBoardCount{Key: def.Key, Name: def.Name, Exchange: def.Exchange})
		boardIndex[def.Key] = len(out.Boards) - 1
		if _, ok := exchangeIndex[def.Exchange]; !ok {
			out.Exchanges = append(out.Exchanges, StockExchangeCount{Key: def.Exchange, Name: def.ExchangeName})
			exchangeIndex[def.Exchange] = len(out.Exchanges) - 1
		}
	}
	for rows.Next() {
		var exchange, board string
		var count int64
		if err := rows.Scan(&exchange, &board, &count); err != nil {
			return out, fmt.Errorf("读取股票市场分类失败: %w", err)
		}
		if i, ok := boardIndex[board]; ok {
			out.Boards[i].Count = count
		}
		if i, ok := exchangeIndex[exchange]; ok {
			out.Exchanges[i].Count += count
		}
	}
	return out, rows.Err()
}

// stockRowSelect 统一的行投影；watched / inPortfolio 均实时判定，不冗余到主表。
const stockRowSelect = `SELECT code, name, exchange, board, secid, price, change_pct, fetched_at,
  COALESCE(industry, ''), market_cap, pe, pb, amount, turnover, listed_at,
  CASE WHEN EXISTS(SELECT 1 FROM invest_stock_watchlist w WHERE w.code = invest_stock_master.code) THEN 1 ELSE 0 END,
  CASE WHEN EXISTS(SELECT 1 FROM invest_holdings h WHERE h.code = invest_stock_master.code AND h.archived_at = 0) THEN 1 ELSE 0 END
  FROM invest_stock_master`

func scanStockRow(scanner interface{ Scan(...any) error }) (StockRow, error) {
	var row StockRow
	var watched, inPortfolio int
	err := scanner.Scan(&row.Code, &row.Name, &row.Exchange, &row.Board, &row.SecID,
		&row.Price, &row.ChangePct, &row.FetchedAt, &row.Industry, &row.MarketCap,
		&row.PE, &row.PB, &row.Amount, &row.Turnover, &row.ListedAt, &watched, &inPortfolio)
	row.Watched = watched == 1
	row.InPortfolio = inPortfolio == 1
	return row, err
}

// StockMarketList 在本地缓存中按交易所、板块、行业、市值档、涨跌区间与关键词分页检索，不发网络请求。
// hideInactive 为 true 时过滤 price<=0 且 market_cap<=0 的退市/无行情壳标的。
func (s *Service) StockMarketList(exchange, board, industry, capTier, moveTier, keyword, sortBy string, onlyWatched bool, page, pageSize int, hideInactive bool) (StockMarketListResult, error) {
	out := StockMarketListResult{Rows: []StockRow{}, Page: 1, PageSize: 50}
	if page > 0 {
		out.Page = page
	}
	if pageSize > 0 {
		out.PageSize = pageSize
	}
	if out.PageSize > 200 {
		out.PageSize = 200
	}

	where, args := stockMarketWhere(exchange, board, industry, capTier, moveTier, keyword, onlyWatched, hideInactive)
	countSQL := `SELECT COUNT(*) FROM invest_stock_master` + where
	if err := s.db.QueryRow(countSQL, args...).Scan(&out.Total); err != nil {
		return out, fmt.Errorf("统计股票清单失败: %w", err)
	}
	_ = s.db.QueryRow(`SELECT COALESCE(MAX(fetched_at), 0) FROM invest_stock_master`).Scan(&out.FetchedAt)

	order := "code ASC"
	switch strings.ToLower(strings.TrimSpace(sortBy)) {
	case "change-asc":
		order = "change_pct ASC, code ASC"
	case "change-desc":
		order = "change_pct DESC, code ASC"
	case "name":
		order = "name ASC, code ASC"
	case "price-desc":
		order = "price DESC, code ASC"
	case "market-cap-desc":
		order = "market_cap DESC, code ASC"
	case "amount-desc":
		order = "amount DESC, code ASC"
	case "turnover-desc":
		order = "turnover DESC, code ASC"
	case "listed-desc":
		order = "listed_at DESC, code ASC"
	case "industry":
		order = "industry ASC, code ASC"
	}
	querySQL := stockRowSelect + where + ` ORDER BY ` + order + ` LIMIT ? OFFSET ?`
	queryArgs := append(append([]any{}, args...), out.PageSize, (out.Page-1)*out.PageSize)
	rows, err := s.db.Query(querySQL, queryArgs...)
	if err != nil {
		return out, fmt.Errorf("读取股票清单失败: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		row, err := scanStockRow(rows)
		if err != nil {
			return out, fmt.Errorf("读取股票清单失败: %w", err)
		}
		out.Rows = append(out.Rows, row)
	}
	return out, rows.Err()
}

func stockMarketWhere(exchange, board, industry, capTier, moveTier, keyword string, onlyWatched, hideInactive bool) (string, []any) {
	clauses := make([]string, 0, 9)
	args := make([]any, 0, 9)
	if hideInactive {
		clauses = append(clauses, `NOT (price <= 0 AND market_cap <= 0)`)
	}
	if strings.TrimSpace(exchange) != "" && exchange != "all" {
		clauses = append(clauses, `exchange = ?`)
		args = append(args, strings.TrimSpace(exchange))
	}
	if strings.TrimSpace(board) != "" && board != "all" {
		clauses = append(clauses, `board = ?`)
		args = append(args, strings.TrimSpace(board))
	}
	if strings.TrimSpace(industry) != "" && industry != "all" {
		if strings.TrimSpace(industry) == industryUnknownKey {
			clauses = append(clauses, `(industry = '' OR industry IS NULL)`)
		} else {
			clauses = append(clauses, `industry = ?`)
			args = append(args, strings.TrimSpace(industry))
		}
	}
	switch strings.ToLower(strings.TrimSpace(capTier)) {
	case "micro":
		clauses = append(clauses, `market_cap > 0 AND market_cap < ?`)
		args = append(args, capMicroMax)
	case "small":
		clauses = append(clauses, `market_cap >= ? AND market_cap < ?`)
		args = append(args, capMicroMax, capSmallMax)
	case "mid":
		clauses = append(clauses, `market_cap >= ? AND market_cap < ?`)
		args = append(args, capSmallMax, capMidMax)
	case "large":
		clauses = append(clauses, `market_cap >= ?`)
		args = append(args, capMidMax)
	}
	switch strings.ToLower(strings.TrimSpace(moveTier)) {
	case "limit-up":
		clauses = append(clauses, `((board IN ('sh-main','sz-main') AND change_pct >= 9.8) OR (board IN ('star','chinext') AND change_pct >= 19.8) OR (board = 'bse' AND change_pct >= 29.8))`)
	case "limit-down":
		clauses = append(clauses, `((board IN ('sh-main','sz-main') AND change_pct <= -9.8) OR (board IN ('star','chinext') AND change_pct <= -19.8) OR (board = 'bse' AND change_pct <= -29.8))`)
	case "big-up":
		clauses = append(clauses, `change_pct >= 5`)
	case "up":
		clauses = append(clauses, `change_pct > 0 AND change_pct < 5`)
	case "flat":
		clauses = append(clauses, `change_pct = 0`)
	case "down":
		clauses = append(clauses, `change_pct < 0 AND change_pct > -5`)
	case "big-down":
		clauses = append(clauses, `change_pct <= -5`)
	}
	if strings.TrimSpace(keyword) != "" {
		kw := "%" + escapeLike(strings.TrimSpace(keyword)) + "%"
		clauses = append(clauses, `(code LIKE ? ESCAPE '\' OR name LIKE ? ESCAPE '\' OR industry LIKE ? ESCAPE '\')`)
		args = append(args, kw, kw, kw)
	}
	if onlyWatched {
		clauses = append(clauses, `EXISTS(SELECT 1 FROM invest_stock_watchlist w WHERE w.code = invest_stock_master.code)`)
	}
	if len(clauses) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(clauses, " AND "), args
}

// StockIndustries 聚合行业图谱首层节点；交换所、板块与关注开关生效，行业筛选不生效以便横向切换。
func (s *Service) StockIndustries(exchange, board string, onlyWatched bool) ([]StockIndustryGroup, error) {
	out := []StockIndustryGroup{}
	where, args := stockMarketWhere(exchange, board, "", "", "", "", onlyWatched, true)
	query := `SELECT CASE WHEN industry = '' OR industry IS NULL THEN '` + industryUnknownLabel + `' ELSE industry END,
	  COUNT(*), COALESCE(AVG(change_pct), 0), COALESCE(SUM(market_cap), 0)
	  FROM invest_stock_master` + where + ` GROUP BY 1 ORDER BY COUNT(*) DESC, 1 ASC`
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return out, fmt.Errorf("读取行业分类失败: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var group StockIndustryGroup
		if err := rows.Scan(&group.Name, &group.Count, &group.AvgChange, &group.MarketCap); err != nil {
			return out, fmt.Errorf("读取行业分类失败: %w", err)
		}
		out = append(out, group)
	}
	return out, rows.Err()
}

// StockIndustryStocks 读取某行业的个股，供图谱第二层下钻；按总市值降序，上限 500 只。
func (s *Service) StockIndustryStocks(industry, exchange, board string, onlyWatched bool, limit int) ([]StockRow, error) {
	out := []StockRow{}
	if limit <= 0 || limit > maxIndustryStocks {
		limit = maxIndustryStocks
	}
	where, args := stockMarketWhere(exchange, board, industry, "", "", "", onlyWatched, true)
	queryArgs := append(append([]any{}, args...), limit)
	rows, err := s.db.Query(stockRowSelect+where+` ORDER BY market_cap DESC, code ASC LIMIT ?`, queryArgs...)
	if err != nil {
		return out, fmt.Errorf("读取行业股票失败: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		row, err := scanStockRow(rows)
		if err != nil {
			return out, fmt.Errorf("读取行业股票失败: %w", err)
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

// StockMarketBreadthFromCache 从本地全市场缓存快速聚合在市股数量、涨跌平家数与 7 档涨跌分布桶。
func (s *Service) StockMarketBreadthFromCache() (StockMarketBreadthCache, error) {
	return StockMarketBreadthFromDB(s.db)
}

// StockMarketBreadthFromDB 从共享数据库连接聚合全市场 7 档涨跌分布（供跨包复用）。
func StockMarketBreadthFromDB(db *sql.DB) (StockMarketBreadthCache, error) {
	buckets := []StockBreadthBucket{
		{Key: "limit-down", Label: "跌停"},
		{Key: "big-down", Label: "大跌(≤-5%)"},
		{Key: "down", Label: "小跌(-5~0%)"},
		{Key: "flat", Label: "平盘"},
		{Key: "up", Label: "小涨(0~5%)"},
		{Key: "big-up", Label: "大涨(≥5%)"},
		{Key: "limit-up", Label: "涨停"},
	}
	out := StockMarketBreadthCache{Buckets: buckets}
	if db == nil {
		return out, nil
	}
	const q = `SELECT
		COUNT(*) AS total_cnt,
		COALESCE(MAX(fetched_at), 0) AS fetched_at,
		COALESCE(SUM(CASE WHEN NOT (price <= 0 AND market_cap <= 0) THEN 1 ELSE 0 END), 0) AS active_cnt,
		COALESCE(SUM(CASE WHEN NOT (price <= 0 AND market_cap <= 0) THEN amount ELSE 0 END), 0) AS total_amount,
		COALESCE(SUM(CASE WHEN NOT (price <= 0 AND market_cap <= 0) AND (
			(board IN ('sh-main','sz-main') AND change_pct <= -9.8) OR
			(board IN ('star','chinext') AND change_pct <= -19.8) OR
			(board = 'bse' AND change_pct <= -29.8)
		) THEN 1 ELSE 0 END), 0) AS limit_down,
		COALESCE(SUM(CASE WHEN NOT (price <= 0 AND market_cap <= 0) AND change_pct <= -5 AND NOT (
			(board IN ('sh-main','sz-main') AND change_pct <= -9.8) OR
			(board IN ('star','chinext') AND change_pct <= -19.8) OR
			(board = 'bse' AND change_pct <= -29.8)
		) THEN 1 ELSE 0 END), 0) AS big_down,
		COALESCE(SUM(CASE WHEN NOT (price <= 0 AND market_cap <= 0) AND change_pct < 0 AND change_pct > -5 THEN 1 ELSE 0 END), 0) AS small_down,
		COALESCE(SUM(CASE WHEN NOT (price <= 0 AND market_cap <= 0) AND change_pct = 0 THEN 1 ELSE 0 END), 0) AS flat_cnt,
		COALESCE(SUM(CASE WHEN NOT (price <= 0 AND market_cap <= 0) AND change_pct > 0 AND change_pct < 5 THEN 1 ELSE 0 END), 0) AS small_up,
		COALESCE(SUM(CASE WHEN NOT (price <= 0 AND market_cap <= 0) AND change_pct >= 5 AND NOT (
			(board IN ('sh-main','sz-main') AND change_pct >= 9.8) OR
			(board IN ('star','chinext') AND change_pct >= 19.8) OR
			(board = 'bse' AND change_pct >= 29.8)
		) THEN 1 ELSE 0 END), 0) AS big_up,
		COALESCE(SUM(CASE WHEN NOT (price <= 0 AND market_cap <= 0) AND (
			(board IN ('sh-main','sz-main') AND change_pct >= 9.8) OR
			(board IN ('star','chinext') AND change_pct >= 19.8) OR
			(board = 'bse' AND change_pct >= 29.8)
		) THEN 1 ELSE 0 END), 0) AS limit_up
	FROM invest_stock_master`

	var limitDown, bigDown, smallDown, flatCnt, smallUp, bigUp, limitUp int
	err := db.QueryRow(q).Scan(
		&out.TotalCount,
		&out.FetchedAt,
		&out.ActiveCount,
		&out.TotalAmount,
		&limitDown,
		&bigDown,
		&smallDown,
		&flatCnt,
		&smallUp,
		&bigUp,
		&limitUp,
	)
	if err != nil {
		return out, fmt.Errorf("统计市场涨跌分布失败: %w", err)
	}
	out.Buckets[0].Count = limitDown
	out.Buckets[1].Count = bigDown
	out.Buckets[2].Count = smallDown
	out.Buckets[3].Count = flatCnt
	out.Buckets[4].Count = smallUp
	out.Buckets[5].Count = bigUp
	out.Buckets[6].Count = limitUp
	out.LimitDownCount = limitDown
	out.LimitUpCount = limitUp
	out.DownCount = limitDown + bigDown + smallDown
	out.FlatCount = flatCnt
	out.UpCount = smallUp + bigUp + limitUp
	return out, nil
}

// StockWatchlist 返回已关注股票代码，按关注时间倒序。
func (s *Service) StockWatchlist() ([]string, error) {
	out := []string{}
	rows, err := s.db.Query(`SELECT code FROM invest_stock_watchlist ORDER BY created_at DESC, code ASC`)
	if err != nil {
		return out, fmt.Errorf("读取关注清单失败: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return out, fmt.Errorf("读取关注清单失败: %w", err)
		}
		out = append(out, code)
	}
	return out, rows.Err()
}

// StockWatchSet 幂等增删关注清单；关注只存代码，价格始终读主表。
func (s *Service) StockWatchSet(code string, watched bool) error {
	code = strings.TrimSpace(code)
	if code == "" {
		return fmt.Errorf("股票代码不能为空")
	}
	if watched {
		if _, err := s.db.Exec(`INSERT OR IGNORE INTO invest_stock_watchlist(code, created_at) VALUES(?, ?)`, code, s.now().Unix()); err != nil {
			return fmt.Errorf("加入关注清单失败: %w", err)
		}
		return nil
	}
	if _, err := s.db.Exec(`DELETE FROM invest_stock_watchlist WHERE code = ?`, code); err != nil {
		return fmt.Errorf("移出关注清单失败: %w", err)
	}
	return nil
}

func escapeLike(v string) string {
	v = strings.ReplaceAll(v, `\`, `\\`)
	v = strings.ReplaceAll(v, `%`, `\%`)
	v = strings.ReplaceAll(v, `_`, `\_`)
	return v
}

// StockMarketRefresh 拉取全市场清单并在事务内替换缓存；任一板块失败都保留旧缓存。
func (s *Service) StockMarketRefresh(ctx context.Context) (StockMarketRefreshResult, error) {
	if s.marketProvider == nil {
		return StockMarketRefreshResult{}, fmt.Errorf("股票清单数据源不可用")
	}
	rows, err := s.marketProvider.FetchMarket(ctx)
	source := "eastmoney"
	message := ""
	if err != nil {
		primaryErr := err
		if s.marketFallback == nil {
			return StockMarketRefreshResult{}, primaryErr
		}
		rows, err = s.marketFallback.FetchMarket(ctx)
		if err != nil {
			return StockMarketRefreshResult{}, fmt.Errorf("主行情源失败: %v；备用行情源失败: %w", primaryErr, err)
		}
		source = "sina"
		message = "主行情源暂不可用，已通过备用行情源更新；行业分类以新浪口径为准。"
	}
	now := s.now().Unix()
	if err := s.replaceStockMaster(rows, now); err != nil {
		return StockMarketRefreshResult{}, err
	}
	overview, err := s.StockMarketOverview()
	if err != nil {
		return StockMarketRefreshResult{}, err
	}
	return StockMarketRefreshResult{Total: overview.Total, FetchedAt: now, Boards: overview.Boards, Source: source, Message: message}, nil
}

func (s *Service) replaceStockMaster(rows []StockRow, fetchedAt int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("开始替换股票清单失败: %w", err)
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM invest_stock_master`); err != nil {
		return fmt.Errorf("清空股票清单缓存失败: %w", err)
	}
	stmt, err := tx.Prepare(`INSERT INTO invest_stock_master(code, name, exchange, board, secid, price, change_pct, fetched_at, industry, market_cap, pe, pb, amount, turnover, listed_at) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return fmt.Errorf("准备股票清单写入失败: %w", err)
	}
	defer stmt.Close()
	for _, row := range rows {
		if _, err := stmt.Exec(row.Code, row.Name, row.Exchange, row.Board, row.SecID,
			row.Price, row.ChangePct, fetchedAt, row.Industry, row.MarketCap, row.PE,
			row.PB, row.Amount, row.Turnover, row.ListedAt); err != nil {
			return fmt.Errorf("写入股票 %s 失败: %w", row.Code, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("提交股票清单缓存失败: %w", err)
	}
	return nil
}

// StockByCode 按代码从缓存读取一只股票，供「加入持仓」预填表单。
// StockMarketDetail 按代码实时读取单只股票的缓存快照（含行业/市值等扩展字段）。
// 供详情抽屉打开与手动「同步数据」时调用，避免界面沿用列表里的旧行对象。
func (s *Service) StockMarketDetail(code string) (StockRow, error) {
	code = strings.TrimSpace(code)
	row, err := scanStockRow(s.db.QueryRow(stockRowSelect+` WHERE code = ?`, code))
	if err == sql.ErrNoRows {
		return StockRow{}, fmt.Errorf("股票清单中没有 %s，请先刷新股票清单", code)
	}
	if err != nil {
		return StockRow{}, fmt.Errorf("读取股票详情失败: %w", err)
	}
	return row, nil
}

func (s *Service) StockByCode(code string) (StockHoldingPrefill, error) {
	var out StockHoldingPrefill
	var price float64
	err := s.db.QueryRow(`SELECT code, name, price FROM invest_stock_master WHERE code = ?`, strings.TrimSpace(code)).
		Scan(&out.Code, &out.Name, &price)
	if err == sql.ErrNoRows {
		return out, fmt.Errorf("股票清单中没有 %s，请先刷新股票市场", strings.TrimSpace(code))
	}
	if err != nil {
		return out, fmt.Errorf("读取股票失败: %w", err)
	}
	out.AssetType = AssetTypeStock
	out.Nav = price
	return out, nil
}

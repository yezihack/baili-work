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

const stockMarketPageSize = 100

// StockRow 股票市场清单中的一只在市 A 股。price / changePct 为 0 表示停牌或接口未给值。
type StockRow struct {
	Code      string  `json:"code"`
	Name      string  `json:"name"`
	Exchange  string  `json:"exchange"`
	Board     string  `json:"board"`
	SecID     string  `json:"secId"`
	Price     float64 `json:"price"`
	ChangePct float64 `json:"changePct"`
	FetchedAt int64   `json:"fetchedAt"`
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
		q.Set("fields", "f12,f13,f14,f2,f3")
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
					Code   string `json:"f12"`
					Name   string `json:"f14"`
					Price  any    `json:"f2"`
					Change any    `json:"f3"`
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
			rows = append(rows, StockRow{
				Code: code, Name: name, Exchange: board.Exchange, Board: board.Key,
				SecID: secPrefix + code,
				Price: floatFromAny(item.Price), ChangePct: floatFromAny(item.Change),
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

// StockMarketList 在本地缓存中按交易所、板块与关键词分页检索，不发网络请求。
func (s *Service) StockMarketList(exchange, board, keyword, sortBy string, page, pageSize int) (StockMarketListResult, error) {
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

	where, args := stockMarketWhere(exchange, board, keyword)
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
	}
	querySQL := `SELECT code, name, exchange, board, secid, price, change_pct, fetched_at FROM invest_stock_master` +
		where + ` ORDER BY ` + order + ` LIMIT ? OFFSET ?`
	queryArgs := append(append([]any{}, args...), out.PageSize, (out.Page-1)*out.PageSize)
	rows, err := s.db.Query(querySQL, queryArgs...)
	if err != nil {
		return out, fmt.Errorf("读取股票清单失败: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var row StockRow
		if err := rows.Scan(&row.Code, &row.Name, &row.Exchange, &row.Board, &row.SecID,
			&row.Price, &row.ChangePct, &row.FetchedAt); err != nil {
			return out, fmt.Errorf("读取股票清单失败: %w", err)
		}
		out.Rows = append(out.Rows, row)
	}
	return out, rows.Err()
}

func stockMarketWhere(exchange, board, keyword string) (string, []any) {
	clauses := make([]string, 0, 3)
	args := make([]any, 0, 3)
	if strings.TrimSpace(exchange) != "" && exchange != "all" {
		clauses = append(clauses, `exchange = ?`)
		args = append(args, strings.TrimSpace(exchange))
	}
	if strings.TrimSpace(board) != "" && board != "all" {
		clauses = append(clauses, `board = ?`)
		args = append(args, strings.TrimSpace(board))
	}
	if strings.TrimSpace(keyword) != "" {
		kw := "%" + escapeLike(strings.TrimSpace(keyword)) + "%"
		clauses = append(clauses, `(code LIKE ? ESCAPE '\' OR name LIKE ? ESCAPE '\')`)
		args = append(args, kw, kw)
	}
	if len(clauses) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(clauses, " AND "), args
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
	if err != nil {
		return StockMarketRefreshResult{}, err
	}
	now := s.now().Unix()
	if err := s.replaceStockMaster(rows, now); err != nil {
		return StockMarketRefreshResult{}, err
	}
	overview, err := s.StockMarketOverview()
	if err != nil {
		return StockMarketRefreshResult{}, err
	}
	return StockMarketRefreshResult{Total: overview.Total, FetchedAt: now, Boards: overview.Boards}, nil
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
	stmt, err := tx.Prepare(`INSERT INTO invest_stock_master(code, name, exchange, board, secid, price, change_pct, fetched_at) VALUES(?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return fmt.Errorf("准备股票清单写入失败: %w", err)
	}
	defer stmt.Close()
	for _, row := range rows {
		if _, err := stmt.Exec(row.Code, row.Name, row.Exchange, row.Board, row.SecID,
			row.Price, row.ChangePct, fetchedAt); err != nil {
			return fmt.Errorf("写入股票 %s 失败: %w", row.Code, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("提交股票清单缓存失败: %w", err)
	}
	return nil
}

// StockByCode 按代码从缓存读取一只股票，供「加入持仓」预填表单。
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

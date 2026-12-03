package investledger

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// PricePoint 一个交易日的价格 / 净值数据。
// DailyYield 仅货币基金使用，单位为「万份收益」。
type PricePoint struct {
	Date       string
	Nav        float64
	DailyYield float64
}

// PriceProvider 行情数据源接口。替换实现即可接入其他数据商。
type PriceProvider interface {
	FetchHistory(ctx context.Context, h Holding) ([]PricePoint, error)
}

// ProviderOptions 配置东方财富数据源地址，便于测试注入本地服务。
type ProviderOptions struct {
	FundBaseURL       string
	StockBaseURL      string
	FundQuoteBaseURL  string
	StockQuoteBaseURL string
	FundPageBaseURL   string
	MarketBaseURL     string
	Client            *http.Client
	Limit             int
}

const (
	defaultFundBaseURL       = "https://api.fund.eastmoney.com/f10/lsjz"
	defaultStockBaseURL      = "https://push2his.eastmoney.com/api/qt/stock/kline/get"
	defaultFundQuoteBaseURL  = "https://fundgz.1234567.com.cn/js"
	defaultStockQuoteBaseURL = "https://push2.eastmoney.com/api/qt/stock/get"
	defaultFundPageBaseURL   = "https://fund.eastmoney.com"
	defaultMarketBaseURL     = "https://push2.eastmoney.com/api/qt/clist/get"
)

var (
	fundPageTitleRE = regexp.MustCompile(`(?s)<title>(.*?)</title>`)
	fundPageTypeRE  = regexp.MustCompile(`类型：\s*<a[^>]*>([^<]+)</a>`)
)

// EastmoneyProvider 使用东方财富公开历史数据接口。
type EastmoneyProvider struct {
	fundBaseURL       string
	stockBaseURL      string
	fundQuoteBaseURL  string
	stockQuoteBaseURL string
	fundPageBaseURL   string
	marketBaseURL     string
	client            *http.Client
	limit             int
}

// NewEastmoneyProvider 创建默认数据源。
func NewEastmoneyProvider(opt ProviderOptions) *EastmoneyProvider {
	if opt.FundBaseURL == "" {
		opt.FundBaseURL = defaultFundBaseURL
	}
	if opt.StockBaseURL == "" {
		opt.StockBaseURL = defaultStockBaseURL
	}
	if opt.FundQuoteBaseURL == "" {
		opt.FundQuoteBaseURL = defaultFundQuoteBaseURL
	}
	if opt.StockQuoteBaseURL == "" {
		opt.StockQuoteBaseURL = defaultStockQuoteBaseURL
	}
	if opt.FundPageBaseURL == "" {
		opt.FundPageBaseURL = defaultFundPageBaseURL
	}
	if opt.MarketBaseURL == "" {
		opt.MarketBaseURL = defaultMarketBaseURL
	}
	if opt.Client == nil {
		opt.Client = &http.Client{Timeout: 12 * time.Second}
	}
	if opt.Limit <= 0 {
		// 默认抓取约三年交易日，足以覆盖「买入日至今」的净值回填。
		opt.Limit = 800
	}
	return &EastmoneyProvider{
		fundBaseURL:       opt.FundBaseURL,
		stockBaseURL:      opt.StockBaseURL,
		fundQuoteBaseURL:  strings.TrimRight(opt.FundQuoteBaseURL, "/"),
		stockQuoteBaseURL: opt.StockQuoteBaseURL,
		fundPageBaseURL:   strings.TrimRight(opt.FundPageBaseURL, "/"),
		marketBaseURL:     opt.MarketBaseURL,
		client:            opt.Client,
		limit:             opt.Limit,
	}
}

func (p *EastmoneyProvider) FetchHistory(ctx context.Context, h Holding) ([]PricePoint, error) {
	if strings.TrimSpace(h.Code) == "" {
		return nil, fmt.Errorf("标的代码为空")
	}
	if h.AssetType == AssetTypeStock {
		return p.fetchStock(ctx, h.Code)
	}
	return p.fetchFund(ctx, h.Code)
}

type fundHistoryRow struct {
	FSRQ  string `json:"FSRQ"`
	DWJZ  string `json:"DWJZ"`
	JZZZL string `json:"JZZZL"`
}

func (p *EastmoneyProvider) fetchFundRows(ctx context.Context, code string, size int) ([]fundHistoryRow, error) {
	// 东方财富接口单页最多返回 20 条，按页补齐到 size 条以覆盖长区间回填。
	const pageSize = 20
	if size <= 0 {
		size = p.limit
	}
	// 小于等于单页容量时一次取回，避免 Lookup 只取 1 条也发起分页请求。
	firstPageSize := pageSize
	if size < firstPageSize {
		firstPageSize = size
	}
	all := make([]fundHistoryRow, 0, size)
	for page := 1; len(all) < size; page++ {
		q := url.Values{}
		q.Set("fundCode", code)
		q.Set("pageIndex", strconv.Itoa(page))
		q.Set("pageSize", strconv.Itoa(firstPageSize))
		q.Set("startDate", "")
		q.Set("endDate", "")
		data, err := p.get(ctx, p.fundBaseURL+"?"+q.Encode(), map[string]string{
			"Referer": "https://fundf10.eastmoney.com/",
			"Accept":  "application/json, text/plain, */*",
		})
		if err != nil {
			return nil, err
		}
		var resp struct {
			Data *struct {
				LSJZList []fundHistoryRow `json:"LSJZList"`
			} `json:"Data"`
		}
		if err := json.Unmarshal(jsonBody(data), &resp); err != nil {
			return nil, fmt.Errorf("解析基金历史数据失败: %w", err)
		}
		if resp.Data == nil || len(resp.Data.LSJZList) == 0 {
			if page == 1 {
				return nil, fmt.Errorf("基金 %s 未返回历史净值（请确认代码是否正确）", code)
			}
			break
		}
		all = append(all, resp.Data.LSJZList...)
		// 返回不足一页说明已到历史尽头，无需继续翻页。
		if len(resp.Data.LSJZList) < firstPageSize {
			break
		}
	}
	if len(all) > size {
		all = all[:size]
	}
	return all, nil
}

func (p *EastmoneyProvider) fetchFund(ctx context.Context, code string) ([]PricePoint, error) {
	rows, err := p.fetchFundRows(ctx, code, p.limit)
	if err != nil {
		return nil, err
	}
	points := make([]PricePoint, 0, len(rows))
	for _, row := range rows {
		date := strings.TrimSpace(row.FSRQ)
		if _, err := parseDay(date); err != nil {
			continue
		}
		nav, _ := parseFloat(row.DWJZ)
		yield, _ := parseFloat(row.JZZZL)
		points = append(points, PricePoint{Date: date, Nav: nav, DailyYield: yield})
	}
	return sortPoints(points), nil
}

func (p *EastmoneyProvider) fetchStock(ctx context.Context, code string) ([]PricePoint, error) {
	secid, err := stockSecID(code)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	q.Set("secid", secid)
	q.Set("fields1", "f1,f2,f3,f4,f5,f6")
	q.Set("fields2", "f51,f53")
	q.Set("klt", "101")
	q.Set("fqt", "1")
	q.Set("end", "20500101")
	q.Set("lmt", strconv.Itoa(p.limit))
	data, err := p.get(ctx, p.stockBaseURL+"?"+q.Encode(), map[string]string{
		"Referer": "https://quote.eastmoney.com/",
		"Accept":  "application/json, text/plain, */*",
	})
	if err != nil {
		return nil, err
	}
	var resp struct {
		Data *struct {
			KLines []string `json:"klines"`
		} `json:"data"`
	}
	if err := json.Unmarshal(jsonBody(data), &resp); err != nil {
		return nil, fmt.Errorf("解析股票历史数据失败: %w", err)
	}
	if resp.Data == nil || len(resp.Data.KLines) == 0 {
		return nil, fmt.Errorf("股票 %s 未返回历史行情（目前支持沪深北 A 股）", code)
	}
	points := make([]PricePoint, 0, len(resp.Data.KLines))
	for _, line := range resp.Data.KLines {
		parts := strings.Split(line, ",")
		if len(parts) < 2 {
			continue
		}
		date := strings.TrimSpace(parts[0])
		if _, err := parseDay(date); err != nil {
			continue
		}
		// 正常请求 fields2=f51,f53 时只有日期与收盘价两列；
		// 若接口额外返回开盘价，则第三列才是收盘价。
		closeField := parts[1]
		if len(parts) >= 3 {
			closeField = parts[2]
		}
		closePrice, err := parseFloat(closeField)
		if err != nil || closePrice <= 0 {
			continue
		}
		points = append(points, PricePoint{Date: date, Nav: closePrice})
	}
	return sortPoints(points), nil
}

// AssetLookupProvider 是根据代码查询名称 / 最新净值的能力。
// 与 PriceProvider 分开，避免只需要历史数据的实现被迫实现查询。
type AssetLookupProvider interface {
	Lookup(ctx context.Context, code, assetType string) (AssetLookup, error)
}

// Lookup 根据代码查询标的基本信息。基金走天天基金详情页，股票走 push2 实时行情。
func (p *EastmoneyProvider) Lookup(ctx context.Context, code, assetType string) (AssetLookup, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return AssetLookup{}, fmt.Errorf("请输入标的代码")
	}
	if normalizeAssetType(assetType) == AssetTypeStock {
		secid, err := stockSecID(code)
		if err != nil {
			return AssetLookup{}, err
		}
		q := url.Values{}
		q.Set("secid", secid)
		q.Set("fields", "f43,f57,f58")
		q.Set("invt", "2")
		q.Set("fltt", "2")
		data, err := p.get(ctx, p.stockQuoteBaseURL+"?"+q.Encode(), map[string]string{
			"Referer": "https://quote.eastmoney.com/",
		})
		if err != nil {
			return AssetLookup{}, err
		}
		var resp struct {
			Data *struct {
				Code  string `json:"f57"`
				Name  string `json:"f58"`
				Price any    `json:"f43"`
			} `json:"data"`
		}
		if err := json.Unmarshal(data, &resp); err != nil {
			return AssetLookup{}, fmt.Errorf("解析股票名称失败: %w", err)
		}
		if resp.Data == nil || strings.TrimSpace(resp.Data.Name) == "" {
			return AssetLookup{}, fmt.Errorf("未查到股票 %s，请确认代码是否正确（目前支持沪深北 A 股）", code)
		}
		return AssetLookup{
			Code: resp.Data.Code, Name: strings.TrimSpace(resp.Data.Name),
			AssetType: AssetTypeStock, Nav: floatFromAny(resp.Data.Price),
			Source: "eastmoney-quote",
		}, nil
	}

	fundCode := strings.ToLower(code)
	if len(fundCode) != 6 {
		return AssetLookup{}, fmt.Errorf("基金代码应为 6 位数字，当前为 %q", code)
	}
	if _, err := strconv.Atoi(fundCode); err != nil {
		return AssetLookup{}, fmt.Errorf("基金代码格式不正确: %q", code)
	}
	// 全量代码表已超过 3 MB，客户端读取上限会把它截断成非法 JSON；
	// 改为按代码抓单只基金详情页，名称与官方分类都能拿到。
	name, fundType, err := p.lookupFundFromPage(ctx, fundCode)
	if err != nil {
		return AssetLookup{}, err
	}
	nav, navDate := p.latestFundNav(ctx, fundCode)
	return AssetLookup{
		Code: fundCode, Name: name, AssetType: fundTypeToAssetType(fundType),
		Nav: nav, NavDate: navDate, Source: "eastmoney-fundpage",
	}, nil
}

// lookupFundFromPage 从天天基金详情页提取基金名称和类型。
func (p *EastmoneyProvider) lookupFundFromPage(ctx context.Context, code string) (string, string, error) {
	data, err := p.get(ctx, p.fundPageBaseURL+"/"+code+".html", map[string]string{
		"Referer": "https://fund.eastmoney.com/",
	})
	if err != nil {
		return "", "", err
	}
	page := string(data)
	name := ""
	if m := fundPageTitleRE.FindStringSubmatch(page); len(m) == 2 {
		suffix := "(" + code + ")"
		if i := strings.LastIndex(m[1], suffix); i > 0 {
			name = strings.TrimSpace(m[1][:i])
		}
	}
	if name == "" {
		return "", "", fmt.Errorf("未查到基金 %s，请确认代码是否正确", code)
	}
	fundType := ""
	if m := fundPageTypeRE.FindStringSubmatch(page); len(m) == 2 {
		fundType = strings.TrimSpace(m[1])
	}
	return html.UnescapeString(name), html.UnescapeString(fundType), nil
}

// latestFundNav 尽力取最新净值；失败时只影响自动填充的净值，不阻断名称识别。
func (p *EastmoneyProvider) latestFundNav(ctx context.Context, code string) (float64, string) {
	rows, err := p.fetchFundRows(ctx, code, 1)
	if err != nil || len(rows) == 0 {
		return 0, ""
	}
	nav, _ := parseFloat(rows[0].DWJZ)
	return nav, strings.TrimSpace(rows[0].FSRQ)
}

func fundTypeToAssetType(fundType string) string {
	lower := strings.ToLower(fundType)
	switch {
	case strings.Contains(lower, "指数"):
		return AssetTypeIndex
	case strings.Contains(lower, "债券"):
		return AssetTypeBond
	case strings.Contains(lower, "货币"):
		return AssetTypeMoney
	case strings.Contains(lower, "fof"):
		return AssetTypeFOF
	case strings.Contains(lower, "qdii"):
		return AssetTypeQDII
	case strings.Contains(lower, "混合"):
		return AssetTypeMixed
	default:
		return ""
	}
}

func floatFromAny(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case json.Number:
		f, _ := n.Float64()
		return f
	case string:
		f, _ := parseFloat(n)
		return f
	default:
		return 0
	}
}

const (
	// 东方财富 push2 偶发直接断连（EOF）；有限重试可覆盖大多数瞬时失败。
	marketRequestAttempts = 3
	marketRetryBaseDelay  = 150 * time.Millisecond
)

func (p *EastmoneyProvider) get(ctx context.Context, rawURL string, headers map[string]string) ([]byte, error) {
	return getWithRetry(ctx, p.client, rawURL, headers)
}

// getWithRetry 对所有行情数据源统一做有限重试，避免上游瞬时断连直接失败。
func getWithRetry(ctx context.Context, client *http.Client, rawURL string, headers map[string]string) ([]byte, error) {
	var lastErr error
	for attempt := 1; attempt <= marketRequestAttempts; attempt++ {
		body, retry, err := getOnce(ctx, client, rawURL, headers)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry || attempt == marketRequestAttempts {
			break
		}
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("请求行情数据失败: %w", ctx.Err())
		case <-time.After(time.Duration(attempt) * marketRetryBaseDelay):
		}
	}
	return nil, fmt.Errorf("请求行情数据失败: %w", lastErr)
}

// getOnce 返回是否需要重试。仅传输层错误、429 与 5xx 可重试；4xx 是明确拒绝。
func getOnce(ctx context.Context, client *http.Client, rawURL string, headers map[string]string) ([]byte, bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, false, fmt.Errorf("构造行情请求失败: %w", err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) baili-work-invest-ledger/1.0")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500,
			fmt.Errorf("行情接口返回 HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, true, fmt.Errorf("读取行情数据失败: %w", err)
	}
	return body, false, nil
}

func jsonBody(data []byte) []byte {
	trimmed := bytes.TrimSpace(data)
	start := bytes.IndexByte(trimmed, '{')
	end := bytes.LastIndexByte(trimmed, '}')
	if start >= 0 && end > start {
		return trimmed[start : end+1]
	}
	return trimmed
}

func parseFloat(v string) (float64, error) {
	v = strings.TrimSpace(strings.ReplaceAll(v, ",", ""))
	if v == "" || v == "--" {
		return 0, fmt.Errorf("空数值")
	}
	return strconv.ParseFloat(v, 64)
}

func stockSecID(code string) (string, error) {
	code = strings.ToLower(strings.TrimSpace(code))
	for _, prefix := range []string{"sh", "sz", "bj"} {
		code = strings.TrimPrefix(code, prefix)
	}
	if len(code) != 6 {
		return "", fmt.Errorf("股票代码应为 6 位数字或 sh/sz/bj 前缀，当前为 %q", code)
	}
	if _, err := strconv.Atoi(code); err != nil {
		return "", fmt.Errorf("股票代码格式不正确: %q", code)
	}
	// 沪市 6/9 开头（不含北交所 920 段）走 market 1，深市与北交所均为 market 0。
	if (strings.HasPrefix(code, "6") || strings.HasPrefix(code, "9")) && !strings.HasPrefix(code, "920") {
		return "1." + code, nil
	}
	return "0." + code, nil
}

func sortPoints(points []PricePoint) []PricePoint {
	sort.Slice(points, func(i, j int) bool { return points[i].Date < points[j].Date })
	return points
}

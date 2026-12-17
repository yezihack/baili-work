package stockmarket

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
)

// Endpoints 配置所有上游行情/资讯接口地址，便于测试注入 httptest 本地服务。
type Endpoints struct {
	TencentQuoteURL        string
	SinaGlobalURL          string
	EastmoneyUListURL      string
	EastmoneyKLineURL      string
	TencentKLineURL        string
	EastmoneyZTPoolURL     string
	EastmoneyZBPoolURL     string
	EastmoneyDTPoolURL     string
	EastmoneyFFlowURL      string
	SinaIndustryURL        string
	SinaConceptURL         string
	SinaSectorFlowURL      string
	SinaNodeStocksURL      string
	SinaStockFlowURL       string
	EastmoneyDatacenterURL string
	SinaLiveNewsURL        string
	EastmoneyFastNewsURL   string
	EastmoneyNoticeURL     string
	EastmoneySearchNewsURL string
}

// DefaultEndpoints 返回经过实测验证的默认公开数据源地址。
func DefaultEndpoints() Endpoints {
	return Endpoints{
		TencentQuoteURL:        "https://qt.gtimg.cn/q=",
		SinaGlobalURL:          "https://hq.sinajs.cn/list=",
		EastmoneyUListURL:      "https://push2.eastmoney.com/api/qt/ulist.np/get",
		EastmoneyKLineURL:      "https://push2his.eastmoney.com/api/qt/stock/kline/get",
		TencentKLineURL:        "https://web.ifzq.gtimg.cn/appstock/app/fqkline/get",
		EastmoneyZTPoolURL:     "https://push2ex.eastmoney.com/getTopicZTPool",
		EastmoneyZBPoolURL:     "https://push2ex.eastmoney.com/getTopicZBPool",
		EastmoneyDTPoolURL:     "https://push2ex.eastmoney.com/getTopicDTPool",
		EastmoneyFFlowURL:      "https://push2his.eastmoney.com/api/qt/stock/fflow/daykline/get",
		SinaIndustryURL:        "https://vip.stock.finance.sina.com.cn/q/view/newSinaHy.php",
		SinaConceptURL:         "https://vip.stock.finance.sina.com.cn/q/view/newFLJK.php?param=class",
		SinaSectorFlowURL:      "https://vip.stock.finance.sina.com.cn/quotes_service/api/json_v2.php/MoneyFlow.ssl_bkzj_bk",
		SinaNodeStocksURL:      "https://vip.stock.finance.sina.com.cn/quotes_service/api/json_v2.php/Market_Center.getHQNodeData",
		SinaStockFlowURL:       "https://vip.stock.finance.sina.com.cn/quotes_service/api/json_v2.php/MoneyFlow.ssl_qsfx_zjlrqs",
		EastmoneyDatacenterURL: "https://datacenter.eastmoney.com/securities/api/data/v1/get",
		SinaLiveNewsURL:        "https://zhibo.sina.com.cn/api/zhibo/feed",
		EastmoneyFastNewsURL:   "https://np-listapi.eastmoney.com/comm/web/getFastNewsList",
		EastmoneyNoticeURL:     "https://np-anotice-stock.eastmoney.com/api/security/ann",
		EastmoneySearchNewsURL: "https://search-api-web.eastmoney.com/search/jsonp",
	}
}

func (e Endpoints) withDefaults() Endpoints {
	def := DefaultEndpoints()
	if e.TencentQuoteURL == "" {
		e.TencentQuoteURL = def.TencentQuoteURL
	}
	if e.SinaGlobalURL == "" {
		e.SinaGlobalURL = def.SinaGlobalURL
	}
	if e.EastmoneyUListURL == "" {
		e.EastmoneyUListURL = def.EastmoneyUListURL
	}
	if e.EastmoneyKLineURL == "" {
		e.EastmoneyKLineURL = def.EastmoneyKLineURL
	}
	if e.TencentKLineURL == "" {
		e.TencentKLineURL = def.TencentKLineURL
	}
	if e.EastmoneyZTPoolURL == "" {
		e.EastmoneyZTPoolURL = def.EastmoneyZTPoolURL
	}
	if e.EastmoneyZBPoolURL == "" {
		e.EastmoneyZBPoolURL = def.EastmoneyZBPoolURL
	}
	if e.EastmoneyDTPoolURL == "" {
		e.EastmoneyDTPoolURL = def.EastmoneyDTPoolURL
	}
	if e.EastmoneyFFlowURL == "" {
		e.EastmoneyFFlowURL = def.EastmoneyFFlowURL
	}
	if e.SinaIndustryURL == "" {
		e.SinaIndustryURL = def.SinaIndustryURL
	}
	if e.SinaConceptURL == "" {
		e.SinaConceptURL = def.SinaConceptURL
	}
	if e.SinaSectorFlowURL == "" {
		e.SinaSectorFlowURL = def.SinaSectorFlowURL
	}
	if e.SinaNodeStocksURL == "" {
		e.SinaNodeStocksURL = def.SinaNodeStocksURL
	}
	if e.SinaStockFlowURL == "" {
		e.SinaStockFlowURL = def.SinaStockFlowURL
	}
	if e.EastmoneyDatacenterURL == "" {
		e.EastmoneyDatacenterURL = def.EastmoneyDatacenterURL
	}
	if e.SinaLiveNewsURL == "" {
		e.SinaLiveNewsURL = def.SinaLiveNewsURL
	}
	if e.EastmoneyFastNewsURL == "" {
		e.EastmoneyFastNewsURL = def.EastmoneyFastNewsURL
	}
	if e.EastmoneyNoticeURL == "" {
		e.EastmoneyNoticeURL = def.EastmoneyNoticeURL
	}
	if e.EastmoneySearchNewsURL == "" {
		e.EastmoneySearchNewsURL = def.EastmoneySearchNewsURL
	}
	return e
}

// ---------------------------------------------------------------------------
// 轻量级标准库 singleflight 与 HTTP 重试辅助
// ---------------------------------------------------------------------------

type flightCall struct {
	wg  sync.WaitGroup
	val any
	err error
}

type singleflightGroup struct {
	mu    sync.Mutex
	calls map[string]*flightCall
}

func (g *singleflightGroup) Do(key string, fn func() (any, error)) (any, error) {
	g.mu.Lock()
	if g.calls == nil {
		g.calls = make(map[string]*flightCall)
	}
	if c, ok := g.calls[key]; ok {
		g.mu.Unlock()
		c.wg.Wait()
		return c.val, c.err
	}
	c := &flightCall{}
	c.wg.Add(1)
	g.calls[key] = c
	g.mu.Unlock()

	defer func() {
		g.mu.Lock()
		delete(g.calls, key)
		g.mu.Unlock()
		c.wg.Done()
	}()

	c.val, c.err = fn()
	return c.val, c.err
}

const (
	httpRetryAttempts = 3
	httpRetryBaseWait = 120 * time.Millisecond
)

func (s *Service) httpGet(ctx context.Context, rawURL string, headers map[string]string) ([]byte, error) {
	var lastErr error
	for attempt := 1; attempt <= httpRetryAttempts; attempt++ {
		body, retry, err := s.httpGetOnce(ctx, rawURL, headers)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry || attempt == httpRetryAttempts {
			break
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Duration(attempt) * httpRetryBaseWait):
		}
	}
	return nil, lastErr
}

func (s *Service) httpGetOnce(ctx context.Context, rawURL string, headers map[string]string) ([]byte, bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, false, fmt.Errorf("构造请求失败: %w", err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		retry := resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500
		return nil, retry, fmt.Errorf("上游接口返回 HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, true, fmt.Errorf("读取响应体失败: %w", err)
	}
	return body, false, nil
}

func decodeGBK(data []byte) string {
	if len(data) == 0 {
		return ""
	}
	if isCleanUTF8Text(data) {
		return string(data)
	}
	if decoded, err := simplifiedchinese.GB18030.NewDecoder().Bytes(data); err == nil {
		return string(decoded)
	}
	if decoded, err := simplifiedchinese.GBK.NewDecoder().Bytes(data); err == nil {
		return string(decoded)
	}
	return string(data)
}

// isCleanUTF8Text 区分真正的 UTF-8 中文文本与偶发通过 utf8.Valid 的 GBK 字节序列。
func isCleanUTF8Text(data []byte) bool {
	if !utf8.Valid(data) {
		return false
	}
	for _, r := range string(data) {
		if r < 128 {
			continue
		}
		if !(r >= 0x2000 && r <= 0x2BFF || // 标点、罗马数字等
			r >= 0x3000 && r <= 0x303F || // CJK 标点
			r >= 0x4E00 && r <= 0x9FFF || // CJK 统一表意文字
			r >= 0xFF00 && r <= 0xFFEF) { // 全角符号
			return false
		}
	}
	return true
}

func extractJSONObject(data []byte) []byte {
	trimmed := bytes.TrimSpace(data)
	start := bytes.IndexByte(trimmed, '{')
	end := bytes.LastIndexByte(trimmed, '}')
	if start >= 0 && end > start {
		return trimmed[start : end+1]
	}
	return trimmed
}

func parseFloat(s string) float64 {
	s = strings.TrimSpace(strings.ReplaceAll(s, ",", ""))
	if s == "" || s == "--" || s == "-" || s == "null" {
		return 0
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return v
}

func floatFromAny(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case int:
		return float64(n)
	case int64:
		return float64(n)
	case json.Number:
		f, _ := n.Float64()
		return f
	case string:
		return parseFloat(n)
	default:
		return 0
	}
}

// codeToSecID 将 6 位代码转为东财 secid（沪市 1.xxxxxx，深北 0.xxxxxx）。
func codeToSecID(code string) (string, error) {
	raw := strings.ToLower(strings.TrimSpace(code))
	if strings.HasPrefix(raw, "1.") || strings.HasPrefix(raw, "0.") {
		return raw, nil
	}
	c := normalizeStockCode(raw)
	if len(c) != 6 {
		return "", fmt.Errorf("股票代码应为 6 位数字，当前为 %q", code)
	}
	if _, err := strconv.Atoi(c); err != nil {
		return "", fmt.Errorf("股票代码格式不正确: %q", code)
	}
	if strings.HasPrefix(raw, "sh") {
		return "1." + c, nil
	}
	if strings.HasPrefix(raw, "sz") || strings.HasPrefix(raw, "bj") {
		return "0." + c, nil
	}
	if (strings.HasPrefix(c, "6") || strings.HasPrefix(c, "9")) && !strings.HasPrefix(c, "920") {
		return "1." + c, nil
	}
	return "0." + c, nil
}

// codeToTencentSymbol 将 6 位 A 股代码转为腾讯/新浪带交易所前缀符号（sh/sz/bj）。
func codeToTencentSymbol(code string) (string, error) {
	raw := strings.ToLower(strings.TrimSpace(code))
	if strings.HasPrefix(raw, "sh") || strings.HasPrefix(raw, "sz") || strings.HasPrefix(raw, "bj") {
		if len(raw) == 8 {
			return raw, nil
		}
	}
	c := normalizeStockCode(raw)
	if len(c) != 6 {
		return "", fmt.Errorf("股票代码应为 6 位数字，当前为 %q", code)
	}
	if _, err := strconv.Atoi(c); err != nil {
		return "", fmt.Errorf("股票代码格式不正确: %q", code)
	}
	switch {
	case strings.HasPrefix(c, "8"), strings.HasPrefix(c, "4"), strings.HasPrefix(c, "920"):
		return "bj" + c, nil
	case strings.HasPrefix(c, "6"), strings.HasPrefix(c, "9"):
		return "sh" + c, nil
	default:
		return "sz" + c, nil
	}
}

func inferExchangeBoard(symbol, code string) (exchange, board string) {
	sym := strings.ToLower(strings.TrimSpace(symbol))
	c := normalizeStockCode(code)
	switch {
	case strings.HasPrefix(sym, "bj"), strings.HasPrefix(c, "8"), strings.HasPrefix(c, "4"), strings.HasPrefix(c, "920"):
		return "bj", "bse"
	case strings.HasPrefix(sym, "sh"), strings.HasPrefix(c, "6"), strings.HasPrefix(c, "9"):
		if strings.HasPrefix(c, "688") || strings.HasPrefix(c, "689") {
			return "sh", "star"
		}
		return "sh", "sh-main"
	default:
		if strings.HasPrefix(c, "300") || strings.HasPrefix(c, "301") {
			return "sz", "chinext"
		}
		return "sz", "sz-main"
	}
}

// ---------------------------------------------------------------------------
// 1. A 股六大指数 + 全球风向标
// ---------------------------------------------------------------------------

type indexDef struct {
	Symbol string
	Code   string
	Name   string
	Region string
}

var cnIndexDefs = []indexDef{
	{Symbol: "sh000001", Code: "000001", Name: "上证指数", Region: "cn"},
	{Symbol: "sz399001", Code: "399001", Name: "深证成指", Region: "cn"},
	{Symbol: "sz399006", Code: "399006", Name: "创业板指", Region: "cn"},
	{Symbol: "sh000688", Code: "000688", Name: "科创50", Region: "cn"},
	{Symbol: "bj899050", Code: "899050", Name: "北证50", Region: "cn"},
	{Symbol: "sh000300", Code: "000300", Name: "沪深300", Region: "cn"},
}

var globalTencentIndexDefs = []indexDef{
	{Symbol: "r_hkHSI", Code: "HSI", Name: "恒生指数", Region: "global"},
	{Symbol: "r_hkHSTECH", Code: "HSTECH", Name: "恒生科技", Region: "global"},
	{Symbol: "usIXIC", Code: "IXIC", Name: "纳斯达克", Region: "global"},
	{Symbol: "usINX", Code: "INX", Name: "标普500", Region: "global"},
}

var globalSinaIndexDefs = []indexDef{
	{Symbol: "hf_CHA50CFD", Code: "CHA50CFD", Name: "富时A50", Region: "global"},
	{Symbol: "hf_GC", Code: "GC", Name: "纽约黄金", Region: "global"},
	{Symbol: "fx_susdcnh", Code: "USDCNH", Name: "离岸人民币", Region: "global"},
}

func (s *Service) fetchIndices(ctx context.Context) (cn []IndexQuote, global []IndexQuote, sources []string, warnings []string) {
	cn = []IndexQuote{}
	global = []IndexQuote{}
	sources = []string{}
	warnings = []string{}

	qqSyms := make([]string, 0, len(cnIndexDefs)+len(globalTencentIndexDefs))
	for _, d := range cnIndexDefs {
		qqSyms = append(qqSyms, d.Symbol)
	}
	for _, d := range globalTencentIndexDefs {
		qqSyms = append(qqSyms, d.Symbol)
	}

	sinaSyms := make([]string, 0, len(globalSinaIndexDefs))
	for _, d := range globalSinaIndexDefs {
		sinaSyms = append(sinaSyms, d.Symbol)
	}

	var (
		wg      sync.WaitGroup
		qqMap   map[string]IndexQuote
		qqErr   error
		sinaMap map[string]IndexQuote
		sinaErr error
	)

	wg.Add(2)
	go func() {
		defer wg.Done()
		raw, err := s.httpGet(ctx, s.endpoints.TencentQuoteURL+strings.Join(qqSyms, ","), nil)
		if err != nil {
			qqErr = err
			return
		}
		qqMap = parseTencentIndices(decodeGBK(raw))
	}()
	go func() {
		defer wg.Done()
		raw, err := s.httpGet(ctx, s.endpoints.SinaGlobalURL+strings.Join(sinaSyms, ","), map[string]string{
			"Referer": "https://finance.sina.com.cn/",
		})
		if err != nil {
			sinaErr = err
			return
		}
		sinaMap = parseSinaGlobalQuotes(decodeGBK(raw))
	}()
	wg.Wait()

	// 组装 A 股核心 6 指数；腾讯失败或不全时降级东财 ulist
	if qqErr == nil && len(qqMap) > 0 {
		for _, d := range cnIndexDefs {
			if q, ok := qqMap[d.Symbol]; ok && q.Price > 0 {
				q.Code = d.Code
				q.Symbol = d.Symbol
				q.Region = "cn"
				if q.Name == "" {
					q.Name = d.Name
				}
				cn = append(cn, q)
			}
		}
	}
	if len(cn) < 4 {
		if qqErr != nil {
			warnings = append(warnings, fmt.Sprintf("腾讯指数源异常，已尝试东财备源: %v", qqErr))
		}
		emCN, emErr := s.fetchEastmoneyCNIndices(ctx)
		if emErr == nil && len(emCN) > 0 {
			cn = emCN
			sources = append(sources, "eastmoney-ulist")
		} else if emErr != nil {
			warnings = append(warnings, fmt.Sprintf("A股指数备源获取失败: %v", emErr))
		}
	} else {
		sources = append(sources, "tencent-qt")
	}

	// 组装全球风向标（腾讯港美 + 新浪期货汇率）
	if qqErr == nil && len(qqMap) > 0 {
		for _, d := range globalTencentIndexDefs {
			if q, ok := qqMap[d.Symbol]; ok && q.Price > 0 {
				q.Code = d.Code
				q.Symbol = d.Symbol
				q.Name = d.Name
				q.Region = "global"
				global = append(global, q)
			}
		}
	}
	if sinaErr == nil && len(sinaMap) > 0 {
		sources = append(sources, "sina-global")
		for _, d := range globalSinaIndexDefs {
			if q, ok := sinaMap[d.Symbol]; ok && q.Price > 0 {
				q.Code = d.Code
				q.Symbol = d.Symbol
				q.Name = d.Name
				q.Region = "global"
				global = append(global, q)
			}
		}
	} else if sinaErr != nil {
		warnings = append(warnings, fmt.Sprintf("新浪全球风向标获取失败: %v", sinaErr))
	}

	return cn, global, sources, warnings
}

func parseTencentIndices(body string) map[string]IndexQuote {
	out := make(map[string]IndexQuote)
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "v_") {
			continue
		}
		eq := strings.IndexByte(line, '=')
		if eq <= 2 {
			continue
		}
		sym := strings.TrimPrefix(line[:eq], "v_")
		val := strings.Trim(strings.TrimSuffix(line[eq+1:], ";"), `"`)
		parts := strings.Split(val, "~")
		if len(parts) < 35 {
			continue
		}
		price := parseFloat(parts[3])
		prevClose := parseFloat(parts[4])
		change := parseFloat(parts[31])
		changePct := parseFloat(parts[32])
		if change == 0 && price > 0 && prevClose > 0 {
			change = round2(price - prevClose)
		}
		if changePct == 0 && price > 0 && prevClose > 0 {
			changePct = round2((price - prevClose) / prevClose * 100)
		}
		amount := 0.0
		if len(parts) > 35 && strings.Contains(parts[35], "/") {
			slashParts := strings.Split(parts[35], "/")
			if len(slashParts) >= 3 {
				amount = parseFloat(slashParts[2])
			}
		}
		if amount == 0 && len(parts) > 37 && !strings.HasPrefix(sym, "us") && !strings.HasPrefix(sym, "r_hk") {
			amount = parseFloat(parts[37]) * 1e4
		}
		amp := 0.0
		if len(parts) > 43 {
			amp = parseFloat(parts[43])
		}
		out[sym] = IndexQuote{
			Code:      strings.TrimSpace(parts[2]),
			Symbol:    sym,
			Name:      strings.TrimSpace(parts[1]),
			Price:     round4(price),
			PrevClose: round4(prevClose),
			Change:    round4(change),
			ChangePct: round2(changePct),
			Amount:    amount,
			Amplitude: round2(amp),
			UpdatedAt: normalizeTencentTime(parts[30]),
		}
	}
	return out
}

func parseSinaGlobalQuotes(body string) map[string]IndexQuote {
	out := make(map[string]IndexQuote)
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "var hq_str_") {
			continue
		}
		eq := strings.IndexByte(line, '=')
		if eq <= len("var hq_str_") {
			continue
		}
		sym := strings.TrimPrefix(line[:eq], "var hq_str_")
		val := strings.Trim(strings.TrimSuffix(line[eq+1:], ";"), `"`)
		if val == "" {
			continue
		}
		parts := strings.Split(val, ",")
		switch {
		case strings.HasPrefix(sym, "hf_") && len(parts) >= 14:
			// hf_*: [0]=price,[4]=high,[5]=low,[6]=time,[7]=prevSettle,[12]=date,[13]=name
			price := parseFloat(parts[0])
			prev := parseFloat(parts[7])
			high := parseFloat(parts[4])
			low := parseFloat(parts[5])
			change := 0.0
			changePct := 0.0
			amp := 0.0
			if prev > 0 {
				change = price - prev
				changePct = change / prev * 100
				if high > 0 && low > 0 {
					amp = (high - low) / prev * 100
				}
			}
			out[sym] = IndexQuote{
				Symbol:    sym,
				Name:      strings.TrimSpace(parts[13]),
				Region:    "global",
				Price:     round4(price),
				PrevClose: round4(prev),
				Change:    round4(change),
				ChangePct: round2(changePct),
				Amplitude: round2(amp),
				UpdatedAt: strings.TrimSpace(parts[12] + " " + parts[6]),
			}
		case strings.HasPrefix(sym, "fx_") && len(parts) >= 18:
			// fx_*: [0]=time,[1]=price,[3]=prevClose,[6]=high,[7]=low,[9]=name,[10]=changePct,[11]=change,[17]=date
			price := parseFloat(parts[1])
			prev := parseFloat(parts[3])
			changePct := parseFloat(parts[10])
			change := parseFloat(parts[11])
			if change == 0 && price > 0 && prev > 0 {
				change = price - prev
			}
			if changePct == 0 && price > 0 && prev > 0 {
				changePct = change / prev * 100
			}
			high := parseFloat(parts[6])
			low := parseFloat(parts[7])
			amp := 0.0
			if prev > 0 && high > 0 && low > 0 {
				amp = (high - low) / prev * 100
			}
			out[sym] = IndexQuote{
				Symbol:    sym,
				Name:      strings.TrimSpace(parts[9]),
				Region:    "global",
				Price:     round4(price),
				PrevClose: round4(prev),
				Change:    round4(change),
				ChangePct: round2(changePct),
				Amplitude: round2(amp),
				UpdatedAt: strings.TrimSpace(parts[17] + " " + parts[0]),
			}
		}
	}
	return out
}

func (s *Service) fetchEastmoneyCNIndices(ctx context.Context) ([]IndexQuote, error) {
	q := url.Values{}
	q.Set("fltt", "2")
	q.Set("fields", "f2,f3,f4,f6,f12,f14,f15,f16,f18")
	q.Set("secids", "1.000001,0.399001,0.399006,1.000688,0.899050,1.000300")
	raw, err := s.httpGet(ctx, s.endpoints.EastmoneyUListURL+"?"+q.Encode(), map[string]string{
		"Referer": "https://quote.eastmoney.com/",
	})
	if err != nil {
		return nil, err
	}
	var resp struct {
		Data *struct {
			Diff []struct {
				Price     any    `json:"f2"`
				ChangePct any    `json:"f3"`
				Change    any    `json:"f4"`
				Amount    any    `json:"f6"`
				Code      string `json:"f12"`
				Name      string `json:"f14"`
				High      any    `json:"f15"`
				Low       any    `json:"f16"`
				PrevClose any    `json:"f18"`
			} `json:"diff"`
		} `json:"data"`
	}
	if err := json.Unmarshal(extractJSONObject(raw), &resp); err != nil {
		return nil, fmt.Errorf("解析东财指数失败: %w", err)
	}
	if resp.Data == nil || len(resp.Data.Diff) == 0 {
		return nil, fmt.Errorf("东财指数未返回数据")
	}
	byCode := make(map[string]IndexQuote, len(resp.Data.Diff))
	for _, it := range resp.Data.Diff {
		prev := floatFromAny(it.PrevClose)
		high := floatFromAny(it.High)
		low := floatFromAny(it.Low)
		amp := 0.0
		if prev > 0 && high > 0 && low > 0 {
			amp = round2((high - low) / prev * 100)
		}
		byCode[it.Code] = IndexQuote{
			Code:      it.Code,
			Name:      strings.TrimSpace(it.Name),
			Region:    "cn",
			Price:     round4(floatFromAny(it.Price)),
			PrevClose: round4(prev),
			Change:    round4(floatFromAny(it.Change)),
			ChangePct: round2(floatFromAny(it.ChangePct)),
			Amount:    floatFromAny(it.Amount),
			Amplitude: amp,
		}
	}
	out := make([]IndexQuote, 0, len(cnIndexDefs))
	for _, d := range cnIndexDefs {
		if item, ok := byCode[d.Code]; ok && item.Price > 0 {
			item.Symbol = d.Symbol
			if item.Name == "" {
				item.Name = d.Name
			}
			out = append(out, item)
		}
	}
	return out, nil
}

func normalizeTencentTime(raw string) string {
	s := strings.TrimSpace(raw)
	if len(s) == 14 {
		if _, err := strconv.ParseInt(s, 10, 64); err == nil {
			return fmt.Sprintf("%s-%s-%s %s:%s:%s", s[0:4], s[4:6], s[6:8], s[8:10], s[10:12], s[12:14])
		}
	}
	return strings.ReplaceAll(s, "/", "-")
}

// ---------------------------------------------------------------------------
// 2. 单股实时盘口
// ---------------------------------------------------------------------------

func (s *Service) fetchStockRealtimeQuote(ctx context.Context, code string) (StockRealtimeQuote, error) {
	sym, err := codeToTencentSymbol(code)
	if err != nil {
		return StockRealtimeQuote{}, err
	}
	secID, _ := codeToSecID(code)
	cleanCode := normalizeStockCode(code)

	raw, err := s.httpGet(ctx, s.endpoints.TencentQuoteURL+sym, nil)
	if err == nil {
		if q, ok := parseTencentStockQuote(decodeGBK(raw), sym, cleanCode, secID); ok {
			return q, nil
		}
	}
	// 备源：东财 ulist
	emQ, emErr := s.fetchEastmoneyStockQuote(ctx, cleanCode, secID)
	if emErr == nil {
		return emQ, nil
	}
	if err != nil {
		return StockRealtimeQuote{}, fmt.Errorf("实时盘口获取失败（主: %v; 备: %v）", err, emErr)
	}
	return StockRealtimeQuote{}, emErr
}

func parseTencentStockQuote(body, sym, code, secID string) (StockRealtimeQuote, bool) {
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "v_") {
			continue
		}
		eq := strings.IndexByte(line, '=')
		if eq <= 2 {
			continue
		}
		val := strings.Trim(strings.TrimSuffix(line[eq+1:], ";"), `"`)
		parts := strings.Split(val, "~")
		if len(parts) < 47 {
			continue
		}
		exch, board := inferExchangeBoard(sym, code)
		amount := 0.0
		if strings.Contains(parts[35], "/") {
			sp := strings.Split(parts[35], "/")
			if len(sp) >= 3 {
				amount = parseFloat(sp[2])
			}
		}
		if amount == 0 {
			amount = parseFloat(parts[37]) * 1e4
		}
		var limitUp, limitDown, volRatio, high52w, low52w float64
		if len(parts) > 47 {
			limitUp = parseFloat(parts[47])
		}
		if len(parts) > 48 {
			limitDown = parseFloat(parts[48])
		}
		if len(parts) > 49 {
			volRatio = parseFloat(parts[49])
		}
		if len(parts) > 68 {
			high52w = parseFloat(parts[67])
			low52w = parseFloat(parts[68])
		}
		pe := parseFloat(parts[39])
		if pe == 0 && len(parts) > 53 {
			pe = parseFloat(parts[53])
		}
		return StockRealtimeQuote{
			Code:           code,
			Name:           strings.TrimSpace(parts[1]),
			Exchange:       exch,
			Board:          board,
			SecID:          secID,
			Price:          round2(parseFloat(parts[3])),
			PrevClose:      round2(parseFloat(parts[4])),
			Open:           round2(parseFloat(parts[5])),
			High:           round2(parseFloat(parts[33])),
			Low:            round2(parseFloat(parts[34])),
			Change:         round2(parseFloat(parts[31])),
			ChangePct:      round2(parseFloat(parts[32])),
			Volume:         parseFloat(parts[6]),
			Amount:         amount,
			Turnover:       round2(parseFloat(parts[38])),
			VolumeRatio:    round2(volRatio),
			Amplitude:      round2(parseFloat(parts[43])),
			PE:             round2(pe),
			PB:             round2(parseFloat(parts[46])),
			FloatCap:       parseFloat(parts[44]) * 1e8,
			MarketCap:      parseFloat(parts[45]) * 1e8,
			LimitUp:        round2(limitUp),
			LimitDown:      round2(limitDown),
			High52W:        round2(high52w),
			Low52W:         round2(low52w),
			UpdatedAt:      normalizeTencentTime(parts[30]),
		}, true
	}
	return StockRealtimeQuote{}, false
}

func (s *Service) fetchEastmoneyStockQuote(ctx context.Context, code, secID string) (StockRealtimeQuote, error) {
	q := url.Values{}
	q.Set("fltt", "2")
	q.Set("fields", "f2,f3,f4,f5,f6,f7,f8,f9,f10,f12,f14,f15,f16,f17,f18,f20,f21,f23")
	q.Set("secids", secID)
	raw, err := s.httpGet(ctx, s.endpoints.EastmoneyUListURL+"?"+q.Encode(), map[string]string{
		"Referer": "https://quote.eastmoney.com/",
	})
	if err != nil {
		return StockRealtimeQuote{}, err
	}
	var resp struct {
		Data *struct {
			Diff []struct {
				Price      any    `json:"f2"`
				ChangePct  any    `json:"f3"`
				Change     any    `json:"f4"`
				Volume     any    `json:"f5"`
				Amount     any    `json:"f6"`
				Amplitude  any    `json:"f7"`
				Turnover   any    `json:"f8"`
				PE         any    `json:"f9"`
				VolRatio   any    `json:"f10"`
				Code       string `json:"f12"`
				Name       string `json:"f14"`
				High       any    `json:"f15"`
				Low        any    `json:"f16"`
				Open       any    `json:"f17"`
				PrevClose  any    `json:"f18"`
				TotalCap   any    `json:"f20"`
				FloatCap   any    `json:"f21"`
				PB         any    `json:"f23"`
			} `json:"diff"`
		} `json:"data"`
	}
	if err := json.Unmarshal(extractJSONObject(raw), &resp); err != nil {
		return StockRealtimeQuote{}, err
	}
	if resp.Data == nil || len(resp.Data.Diff) == 0 {
		return StockRealtimeQuote{}, fmt.Errorf("未查到股票 %s 实时行情", code)
	}
	it := resp.Data.Diff[0]
	exch, board := inferExchangeBoard("", code)
	return StockRealtimeQuote{
		Code:           code,
		Name:           strings.TrimSpace(it.Name),
		Exchange:       exch,
		Board:          board,
		SecID:          secID,
		Price:          round2(floatFromAny(it.Price)),
		PrevClose:      round2(floatFromAny(it.PrevClose)),
		Open:           round2(floatFromAny(it.Open)),
		High:           round2(floatFromAny(it.High)),
		Low:            round2(floatFromAny(it.Low)),
		Change:         round2(floatFromAny(it.Change)),
		ChangePct:      round2(floatFromAny(it.ChangePct)),
		Volume:         floatFromAny(it.Volume),
		Amount:         floatFromAny(it.Amount),
		Turnover:       round2(floatFromAny(it.Turnover)),
		VolumeRatio:    round2(floatFromAny(it.VolRatio)),
		Amplitude:      round2(floatFromAny(it.Amplitude)),
		PE:             round2(floatFromAny(it.PE)),
		PB:             round2(floatFromAny(it.PB)),
		MarketCap:      floatFromAny(it.TotalCap),
		FloatCap:       floatFromAny(it.FloatCap),
	}, nil
}

// ---------------------------------------------------------------------------
// 3. K 线（前复权日/周/月）主源东财 + 备源腾讯
// ---------------------------------------------------------------------------

func normalizePeriod(period string) string {
	switch strings.ToLower(strings.TrimSpace(period)) {
	case "week", "weekly", "102":
		return "week"
	case "month", "monthly", "103":
		return "month"
	default:
		return "day"
	}
}

func (s *Service) fetchKLine(ctx context.Context, code, period string, limit int) ([]KLineBar, string, error) {
	period = normalizePeriod(period)
	if limit <= 0 {
		limit = 300
	}
	secID, err := codeToSecID(code)
	if err != nil {
		return nil, "", err
	}
	bars, emErr := s.fetchEastmoneyKLine(ctx, secID, period, limit)
	if emErr == nil && len(bars) > 0 {
		return bars, "eastmoney", nil
	}
	sym, symErr := codeToTencentSymbol(code)
	if symErr != nil {
		return nil, "", emErr
	}
	qqBars, qqErr := s.fetchTencentKLine(ctx, sym, period, limit)
	if qqErr == nil && len(qqBars) > 0 {
		return qqBars, "tencent", nil
	}
	return nil, "", fmt.Errorf("K线获取失败（主: %v; 备: %v）", emErr, qqErr)
}

func (s *Service) fetchEastmoneyKLine(ctx context.Context, secID, period string, limit int) ([]KLineBar, error) {
	klt := "101"
	switch period {
	case "week":
		klt = "102"
	case "month":
		klt = "103"
	}
	q := url.Values{}
	q.Set("secid", secID)
	q.Set("fields1", "f1,f2,f3,f4,f5,f6")
	q.Set("fields2", "f51,f52,f53,f54,f55,f56,f57,f58,f59,f60,f61")
	q.Set("klt", klt)
	q.Set("fqt", "1")
	q.Set("end", "20500101")
	q.Set("lmt", strconv.Itoa(limit))
	raw, err := s.httpGet(ctx, s.endpoints.EastmoneyKLineURL+"?"+q.Encode(), map[string]string{
		"Referer": "https://quote.eastmoney.com/",
	})
	if err != nil {
		return nil, err
	}
	var resp struct {
		Data *struct {
			KLines []string `json:"klines"`
		} `json:"data"`
	}
	if err := json.Unmarshal(extractJSONObject(raw), &resp); err != nil {
		return nil, fmt.Errorf("解析东财 K 线失败: %w", err)
	}
	if resp.Data == nil || len(resp.Data.KLines) == 0 {
		return nil, fmt.Errorf("东财 K 线为空")
	}
	bars := make([]KLineBar, 0, len(resp.Data.KLines))
	for _, line := range resp.Data.KLines {
		p := strings.Split(line, ",")
		if len(p) < 6 {
			continue
		}
		bar := KLineBar{
			Date:   strings.TrimSpace(p[0]),
			Open:   parseFloat(p[1]),
			Close:  parseFloat(p[2]),
			High:   parseFloat(p[3]),
			Low:    parseFloat(p[4]),
			Volume: parseFloat(p[5]),
		}
		if len(p) > 6 {
			bar.Amount = parseFloat(p[6])
		}
		if len(p) > 7 {
			bar.Amplitude = parseFloat(p[7])
		}
		if len(p) > 8 {
			bar.ChangePct = parseFloat(p[8])
		}
		if len(p) > 10 {
			bar.Turnover = parseFloat(p[10])
		}
		if bar.Date != "" && bar.Close > 0 {
			bars = append(bars, bar)
		}
	}
	return bars, nil
}

func (s *Service) fetchTencentKLine(ctx context.Context, sym, period string, limit int) ([]KLineBar, error) {
	q := url.Values{}
	q.Set("param", fmt.Sprintf("%s,%s,,,%d,qfq", sym, period, limit))
	raw, err := s.httpGet(ctx, s.endpoints.TencentKLineURL+"?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Data map[string]map[string]json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(extractJSONObject(raw), &resp); err != nil {
		return nil, fmt.Errorf("解析腾讯 K 线失败: %w", err)
	}
	symData, ok := resp.Data[sym]
	if !ok {
		return nil, fmt.Errorf("腾讯 K 线缺少 %s", sym)
	}
	var rawBars [][]json.RawMessage
	for _, key := range []string{"qfq" + period, period} {
		if b, exists := symData[key]; exists && len(b) > 2 {
			if err := json.Unmarshal(b, &rawBars); err == nil && len(rawBars) > 0 {
				break
			}
		}
	}
	if len(rawBars) == 0 {
		return nil, fmt.Errorf("腾讯 K 线为空")
	}
	bars := make([]KLineBar, 0, len(rawBars))
	var prevClose float64
	for _, row := range rawBars {
		if len(row) < 6 {
			continue
		}
		strAt := func(i int) string {
			var sv string
			if err := json.Unmarshal(row[i], &sv); err == nil {
				return strings.TrimSpace(sv)
			}
			return strings.Trim(string(row[i]), `" `)
		}
		bar := KLineBar{
			Date:   strAt(0),
			Open:   parseFloat(strAt(1)),
			Close:  parseFloat(strAt(2)),
			High:   parseFloat(strAt(3)),
			Low:    parseFloat(strAt(4)),
			Volume: parseFloat(strAt(5)),
		}
		if prevClose > 0 && bar.Close > 0 {
			bar.ChangePct = round2((bar.Close - prevClose) / prevClose * 100)
			bar.Amplitude = round2((bar.High - bar.Low) / prevClose * 100)
		}
		if bar.Date != "" && bar.Close > 0 {
			bars = append(bars, bar)
			prevClose = bar.Close
		}
	}
	return bars, nil
}

// fetchCSI300KLine 读取沪深 300 同周期 K 线（10 分钟缓存），用于计算个股超额收益与 Beta。
func (s *Service) fetchCSI300KLine(ctx context.Context, period string) []KLineBar {
	period = normalizePeriod(period)
	cacheKey := "kline:csi300:" + period
	if raw, _, fresh, ok := s.store.GetCache(cacheKey); ok && fresh {
		var cached []KLineBar
		if json.Unmarshal([]byte(raw), &cached) == nil && len(cached) > 0 {
			return cached
		}
	}
	v, err := s.sf.Do(cacheKey, func() (any, error) {
		bars, emErr := s.fetchEastmoneyKLine(ctx, "1.000300", period, 300)
		if emErr == nil && len(bars) > 0 {
			if data, err := json.Marshal(bars); err == nil {
				s.store.PutCache(cacheKey, string(data), 10*time.Minute)
			}
			return bars, nil
		}
		qqBars, qqErr := s.fetchTencentKLine(ctx, "sh000300", period, 300)
		if qqErr == nil && len(qqBars) > 0 {
			if data, err := json.Marshal(qqBars); err == nil {
				s.store.PutCache(cacheKey, string(data), 10*time.Minute)
			}
			return qqBars, nil
		}
		return nil, emErr
	})
	if err == nil && v != nil {
		if bars, ok := v.([]KLineBar); ok {
			return bars
		}
	}
	// 陈旧缓存兜底
	if raw, _, _, ok := s.store.GetCache(cacheKey); ok {
		var cached []KLineBar
		if json.Unmarshal([]byte(raw), &cached) == nil {
			return cached
		}
	}
	return nil
}

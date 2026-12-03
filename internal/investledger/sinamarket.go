package investledger

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"golang.org/x/text/encoding/simplifiedchinese"
)

const (
	defaultSinaMarketURL    = "http://vip.stock.finance.sina.com.cn/quotes_service/api/json_v2.php/Market_Center.getHQNodeData"
	defaultSinaIndustryURL  = "http://vip.stock.finance.sina.com.cn/q/view/newSinaHy.php"
	sinaPageSize            = 100
	sinaMaxQuotePages       = 100
	sinaMaxIndustryPages    = 100
	sinaIndustryListPattern = `var\s+S_Finance_bankuai_sinaindustry\s*=\s*(\{.*\})`
)

var sinaIndustryListRE = regexp.MustCompile(sinaIndustryListPattern)

// SinaMarketProvider 是东方财富 clist 不可用时的降级行情源。
// 新浪 hs_a 列表提供代码/名称/现价/涨跌幅/PE/PB/总市值/成交额/换手率；
// 行业通过新浪行业成分股接口补齐，失败时归「未分类」，不影响主清单。
type SinaMarketProvider struct {
	marketURL   string
	industryURL string
	client      *http.Client
}

// NewSinaMarketProvider 创建新浪降级数据源。
func NewSinaMarketProvider(client *http.Client) *SinaMarketProvider {
	if client == nil {
		client = &http.Client{Timeout: 12 * time.Second}
	}
	return &SinaMarketProvider{
		marketURL:   defaultSinaMarketURL,
		industryURL: defaultSinaIndustryURL,
		client:      client,
	}
}

// FetchMarket 拉取全市场 A 股，并尽力补齐行业。
func (p *SinaMarketProvider) FetchMarket(ctx context.Context) ([]StockRow, error) {
	rows, err := p.fetchQuotes(ctx)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("新浪股票清单为空")
	}
	if industries, err := p.fetchIndustryMap(ctx); err == nil {
		for i := range rows {
			if name, ok := industries[rows[i].Code]; ok {
				rows[i].Industry = name
			}
		}
	}
	return rows, nil
}

func (p *SinaMarketProvider) fetchQuotes(ctx context.Context) ([]StockRow, error) {
	rows := make([]StockRow, 0, 6000)
	seen := make(map[string]struct{})
	for page := 1; page <= sinaMaxQuotePages; page++ {
		q := url.Values{}
		q.Set("page", strconv.Itoa(page))
		q.Set("num", strconv.Itoa(sinaPageSize))
		q.Set("sort", "symbol")
		q.Set("asc", "1")
		q.Set("node", "hs_a")
		data, err := getWithRetry(ctx, p.client, p.marketURL+"?"+q.Encode(), nil)
		if err != nil {
			return nil, fmt.Errorf("抓取新浪 A 股清单失败: %w", err)
		}
		var items []struct {
			Symbol        string `json:"symbol"`
			Code          string `json:"code"`
			Name          string `json:"name"`
			Trade         any    `json:"trade"`
			ChangePercent any    `json:"changepercent"`
			PE            any    `json:"per"`
			PB            any    `json:"pb"`
			MarketCap     any    `json:"mktcap"`
			Amount        any    `json:"amount"`
			Turnover      any    `json:"turnoverratio"`
		}
		if err := json.Unmarshal(data, &items); err != nil {
			return nil, fmt.Errorf("解析新浪 A 股清单失败: %w", err)
		}
		for _, item := range items {
			code := strings.TrimSpace(item.Code)
			name := strings.TrimSpace(item.Name)
			if len(code) != 6 || name == "" {
				continue
			}
			if _, err := strconv.Atoi(code); err != nil {
				continue
			}
			if _, ok := seen[code]; ok {
				continue
			}
			exchange, board := sinaBoard(item.Symbol, code)
			secPrefix := "0."
			if exchange == "sh" {
				secPrefix = "1."
			}
			seen[code] = struct{}{}
			rows = append(rows, StockRow{
				Code:      code,
				Name:      name,
				Exchange:  exchange,
				Board:     board,
				SecID:     secPrefix + code,
				Price:     floatFromAny(item.Trade),
				ChangePct: floatFromAny(item.ChangePercent),
				MarketCap: floatFromAny(item.MarketCap) * 1e4, // 新浪 mktcap 单位为万元
				PE:        floatFromAny(item.PE),
				PB:        floatFromAny(item.PB),
				Amount:    floatFromAny(item.Amount),
				Turnover:  floatFromAny(item.Turnover),
			})
		}
		if len(items) < sinaPageSize {
			break
		}
	}
	return rows, nil
}

// sinaBoard 按新浪 symbol 前缀与代码段还原交易所 / 市场板块。
func sinaBoard(symbol, code string) (string, string) {
	prefix := strings.ToLower(strings.TrimSpace(symbol))
	switch {
	case strings.HasPrefix(prefix, "bj"):
		return "bj", "bse"
	case strings.HasPrefix(prefix, "sh"):
		if strings.HasPrefix(code, "688") || strings.HasPrefix(code, "689") {
			return "sh", "star"
		}
		return "sh", "sh-main"
	case strings.HasPrefix(prefix, "sz"):
		if strings.HasPrefix(code, "300") || strings.HasPrefix(code, "301") {
			return "sz", "chinext"
		}
		return "sz", "sz-main"
	default:
		// 兜底按代码段判断，避免个别记录缺少 symbol 前缀。
		switch {
		case strings.HasPrefix(code, "688"), strings.HasPrefix(code, "689"):
			return "sh", "star"
		case strings.HasPrefix(code, "300"), strings.HasPrefix(code, "301"):
			return "sz", "chinext"
		case strings.HasPrefix(code, "8"), strings.HasPrefix(code, "4"), strings.HasPrefix(code, "920"):
			return "bj", "bse"
		case strings.HasPrefix(code, "6"), strings.HasPrefix(code, "9"):
			return "sh", "sh-main"
		default:
			return "sz", "sz-main"
		}
	}
}

// fetchIndustryMap 尽力构建 股票代码 → 行业名称 映射，失败时返回 error 由调用方忽略。
func (p *SinaMarketProvider) fetchIndustryMap(ctx context.Context) (map[string]string, error) {
	data, err := getWithRetry(ctx, p.client, p.industryURL, nil)
	if err != nil {
		return nil, fmt.Errorf("抓取新浪行业列表失败: %w", err)
	}
	decoded, err := simplifiedchinese.GBK.NewDecoder().Bytes(data)
	if err != nil {
		return nil, fmt.Errorf("解码新浪行业列表失败: %w", err)
	}
	match := sinaIndustryListRE.FindSubmatch(decoded)
	if len(match) != 2 {
		return nil, fmt.Errorf("新浪行业列表格式不正确")
	}
	var groups map[string]string
	if err := json.Unmarshal(match[1], &groups); err != nil {
		return nil, fmt.Errorf("解析新浪行业列表失败: %w", err)
	}
	result := make(map[string]string)
	for key, raw := range groups {
		parts := strings.Split(raw, ",")
		if len(parts) < 2 {
			continue
		}
		name := strings.TrimSpace(parts[1])
		if name == "" {
			continue
		}
		codes, err := p.fetchIndustryCodes(ctx, key)
		if err != nil {
			continue // 单个行业失败不影响整体
		}
		for _, code := range codes {
			result[code] = name
		}
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("新浪行业成分股为空")
	}
	return result, nil
}

func (p *SinaMarketProvider) fetchIndustryCodes(ctx context.Context, node string) ([]string, error) {
	codes := make([]string, 0, sinaPageSize)
	for page := 1; page <= sinaMaxIndustryPages; page++ {
		q := url.Values{}
		q.Set("page", strconv.Itoa(page))
		q.Set("num", strconv.Itoa(sinaPageSize))
		q.Set("sort", "symbol")
		q.Set("asc", "1")
		q.Set("node", node)
		data, err := getWithRetry(ctx, p.client, p.marketURL+"?"+q.Encode(), nil)
		if err != nil {
			return nil, err
		}
		var items []struct {
			Code string `json:"code"`
		}
		if err := json.Unmarshal(data, &items); err != nil {
			return nil, err
		}
		for _, item := range items {
			if code := strings.TrimSpace(item.Code); len(code) == 6 {
				codes = append(codes, code)
			}
		}
		if len(items) < sinaPageSize {
			break
		}
	}
	return codes, nil
}

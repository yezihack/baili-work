package stockmarket

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/yezihack/baili-work/internal/investledger"
)

const eastmoneyPoolUT = "7eea3edcaed734bea9cbfc24409ed989"

var sinaBankuaiJSONRE = regexp.MustCompile(`=\s*(\{.*\})`)

// ---------------------------------------------------------------------------
// 1. 涨停 / 炸板 / 跌停池（周末或盘前自动回溯最多 7 个自然日）
// ---------------------------------------------------------------------------

type limitPoolSnapshot struct {
	PoolDate   string
	ZTTotal    int
	ZBTotal    int
	DTTotal    int
	ZTStocks   []LimitUpStock
}

func (s *Service) fetchLimitPools(ctx context.Context, refTime time.Time) (limitPoolSnapshot, error) {
	cnNow := refTime.In(shanghaiLoc)
	var (
		matchedDate string
		ztTotal     int
		ztStocks    []LimitUpStock
		lastErr     error
	)
	for offset := 0; offset < 7; offset++ {
		day := cnNow.AddDate(0, 0, -offset)
		// 周末直接跳过，减少无效请求
		if offset > 0 && (day.Weekday() == time.Saturday || day.Weekday() == time.Sunday) {
			continue
		}
		dateCompact := day.Format("20060102")
		stocks, total, qdate, err := s.fetchZTPoolForDate(ctx, dateCompact)
		if err != nil {
			lastErr = err
			continue
		}
		if total > 0 || len(stocks) > 0 {
			matchedDate = formatCompactDate(qdate, day.Format("2006-01-02"))
			ztTotal = total
			if ztTotal < len(stocks) {
				ztTotal = len(stocks)
			}
			ztStocks = stocks
			// 并发抓同日炸板池与跌停池计数
			var (
				wg      sync.WaitGroup
				zbTotal int
				dtTotal int
			)
			wg.Add(2)
			go func(d string) {
				defer wg.Done()
				if n, e := s.fetchPoolTotal(ctx, s.endpoints.EastmoneyZBPoolURL, "fbt:asc", d); e == nil {
					zbTotal = n
				}
			}(dateCompact)
			go func(d string) {
				defer wg.Done()
				if n, e := s.fetchPoolTotal(ctx, s.endpoints.EastmoneyDTPoolURL, "fund:asc", d); e == nil {
					dtTotal = n
				}
			}(dateCompact)
			wg.Wait()

			sort.Slice(ztStocks, func(i, j int) bool {
				if ztStocks[i].ContinuousDays != ztStocks[j].ContinuousDays {
					return ztStocks[i].ContinuousDays > ztStocks[j].ContinuousDays
				}
				if ztStocks[i].FirstSealTime != ztStocks[j].FirstSealTime {
					return ztStocks[i].FirstSealTime < ztStocks[j].FirstSealTime
				}
				return ztStocks[i].SealAmount > ztStocks[j].SealAmount
			})
			return limitPoolSnapshot{
				PoolDate: matchedDate,
				ZTTotal:  ztTotal,
				ZBTotal:  zbTotal,
				DTTotal:  dtTotal,
				ZTStocks: ztStocks,
			}, nil
		}
	}
	if lastErr != nil {
		return limitPoolSnapshot{}, lastErr
	}
	return limitPoolSnapshot{}, fmt.Errorf("近 7 日未查询到涨跌停池数据")
}

func (s *Service) fetchZTPoolForDate(ctx context.Context, dateCompact string) ([]LimitUpStock, int, int, error) {
	q := url.Values{}
	q.Set("ut", eastmoneyPoolUT)
	q.Set("dpt", "wz.ztzt")
	q.Set("Pageindex", "0")
	q.Set("pagesize", "80")
	q.Set("sort", "fbt:asc")
	q.Set("date", dateCompact)
	raw, err := s.httpGet(ctx, s.endpoints.EastmoneyZTPoolURL+"?"+q.Encode(), map[string]string{
		"Referer": "https://quote.eastmoney.com/ztb/detail",
	})
	if err != nil {
		return nil, 0, 0, err
	}
	var resp struct {
		Data *struct {
			TC    int `json:"tc"`
			QDate int `json:"qdate"`
			Pool  []struct {
				Code     string  `json:"c"`
				Name     string  `json:"n"`
				PriceMil float64 `json:"p"`
				ZDP      float64 `json:"zdp"`
				Amount   float64 `json:"amount"`
				Turnover float64 `json:"hs"`
				LBC      int     `json:"lbc"`
				FBT      int     `json:"fbt"`
				Fund     float64 `json:"fund"`
				ZBC      int     `json:"zbc"`
				Industry string  `json:"hybk"`
			} `json:"pool"`
		} `json:"data"`
	}
	if err := json.Unmarshal(extractJSONObject(raw), &resp); err != nil {
		return nil, 0, 0, fmt.Errorf("解析涨停池失败: %w", err)
	}
	if resp.Data == nil {
		return nil, 0, 0, nil
	}
	out := make([]LimitUpStock, 0, len(resp.Data.Pool))
	for _, it := range resp.Data.Pool {
		if strings.TrimSpace(it.Code) == "" {
			continue
		}
		lbc := it.LBC
		if lbc <= 0 {
			lbc = 1
		}
		out = append(out, LimitUpStock{
			Code:           strings.TrimSpace(it.Code),
			Name:           strings.TrimSpace(it.Name),
			Industry:       strings.TrimSpace(it.Industry),
			Price:          round2(it.PriceMil / 1000.0),
			ChangePct:      round2(it.ZDP),
			ContinuousDays: lbc,
			OpenCount:      it.ZBC,
			FirstSealTime:  formatHHMMSS(it.FBT),
			SealAmount:     it.Fund,
			Turnover:       round2(it.Turnover),
			Amount:         it.Amount,
		})
	}
	return out, resp.Data.TC, resp.Data.QDate, nil
}

func (s *Service) fetchPoolTotal(ctx context.Context, endpoint, sortParam, dateCompact string) (int, error) {
	q := url.Values{}
	q.Set("ut", eastmoneyPoolUT)
	q.Set("dpt", "wz.ztzt")
	q.Set("Pageindex", "0")
	q.Set("pagesize", "1")
	q.Set("sort", sortParam)
	q.Set("date", dateCompact)
	raw, err := s.httpGet(ctx, endpoint+"?"+q.Encode(), map[string]string{
		"Referer": "https://quote.eastmoney.com/ztb/detail",
	})
	if err != nil {
		return 0, err
	}
	var resp struct {
		Data *struct {
			TC int `json:"tc"`
		} `json:"data"`
	}
	if err := json.Unmarshal(extractJSONObject(raw), &resp); err != nil {
		return 0, err
	}
	if resp.Data == nil {
		return 0, nil
	}
	return resp.Data.TC, nil
}

func formatHHMMSS(v int) string {
	if v <= 0 {
		return ""
	}
	s := fmt.Sprintf("%06d", v)
	if len(s) != 6 {
		return s
	}
	return s[0:2] + ":" + s[2:4] + ":" + s[4:6]
}

func formatCompactDate(qdate int, fallback string) string {
	if qdate >= 19900101 && qdate <= 29991231 {
		s := strconv.Itoa(qdate)
		if len(s) == 8 {
			return s[0:4] + "-" + s[4:6] + "-" + s[6:8]
		}
	}
	return fallback
}

// ---------------------------------------------------------------------------
// 2. 两市大盘主力资金流 & 单股 20 日资金流
// ---------------------------------------------------------------------------

func (s *Service) fetchMarketCapitalFlow(ctx context.Context, limit int) ([]CapitalFlowDay, error) {
	if limit <= 0 {
		limit = 10
	}
	q := url.Values{}
	q.Set("lmt", strconv.Itoa(limit))
	q.Set("klt", "101")
	q.Set("fields1", "f1,f2,f3,f7")
	q.Set("fields2", "f51,f52,f53,f54,f55,f56")
	q.Set("secid", "1.000001")
	q.Set("secid2", "0.399001")
	return s.fetchEastmoneyFFlow(ctx, q)
}

func (s *Service) fetchStockCapitalFlow(ctx context.Context, code string, limit int) ([]CapitalFlowDay, error) {
	if limit <= 0 {
		limit = 20
	}
	secID, err := codeToSecID(code)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	q.Set("lmt", strconv.Itoa(limit))
	q.Set("klt", "101")
	q.Set("fields1", "f1,f2,f3,f7")
	q.Set("fields2", "f51,f52,f53,f54,f55,f56,f57,f58,f59,f60,f61,f62,f63")
	q.Set("secid", secID)
	flows, emErr := s.fetchEastmoneyFFlow(ctx, q)
	if emErr == nil && len(flows) > 0 {
		return flows, nil
	}
	sym, symErr := codeToTencentSymbol(code)
	if symErr != nil {
		return nil, emErr
	}
	sinaFlows, sinaErr := s.fetchSinaStockFlow(ctx, sym, limit)
	if sinaErr == nil && len(sinaFlows) > 0 {
		return sinaFlows, nil
	}
	return nil, fmt.Errorf("个股资金流获取失败（主: %v; 备: %v）", emErr, sinaErr)
}

func (s *Service) fetchEastmoneyFFlow(ctx context.Context, q url.Values) ([]CapitalFlowDay, error) {
	raw, err := s.httpGet(ctx, s.endpoints.EastmoneyFFlowURL+"?"+q.Encode(), map[string]string{
		"Referer": "https://data.eastmoney.com/",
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
		return nil, fmt.Errorf("解析资金流失败: %w", err)
	}
	if resp.Data == nil || len(resp.Data.KLines) == 0 {
		return nil, fmt.Errorf("资金流接口未返回数据")
	}
	out := make([]CapitalFlowDay, 0, len(resp.Data.KLines))
	for _, line := range resp.Data.KLines {
		p := strings.Split(line, ",")
		if len(p) < 6 {
			continue
		}
		item := CapitalFlowDay{
			Date:          strings.TrimSpace(p[0]),
			MainNet:       parseFloat(p[1]),
			SmallNet:      parseFloat(p[2]),
			MediumNet:     parseFloat(p[3]),
			LargeNet:      parseFloat(p[4]),
			SuperLargeNet: parseFloat(p[5]),
		}
		if len(p) > 6 {
			item.MainRatio = round2(parseFloat(p[6]))
		}
		if item.Date != "" {
			out = append(out, item)
		}
	}
	return out, nil
}

func (s *Service) fetchSinaStockFlow(ctx context.Context, sym string, limit int) ([]CapitalFlowDay, error) {
	q := url.Values{}
	q.Set("daima", sym)
	q.Set("num", strconv.Itoa(limit))
	raw, err := s.httpGet(ctx, s.endpoints.SinaStockFlowURL+"?"+q.Encode(), map[string]string{
		"Referer": "https://finance.sina.com.cn/",
	})
	if err != nil {
		return nil, err
	}
	var rows []struct {
		OpenDate    string `json:"opendate"`
		NetAmount   any    `json:"netamount"`
		RatioAmount any    `json:"ratioamount"`
		R0Net       any    `json:"r0_net"`
		R0Ratio     any    `json:"r0_ratio"`
	}
	if err := json.Unmarshal(raw, &rows); err != nil {
		return nil, fmt.Errorf("解析新浪个股资金流失败: %w", err)
	}
	out := make([]CapitalFlowDay, 0, len(rows))
	for _, r := range rows {
		date := strings.TrimSpace(r.OpenDate)
		if date == "" {
			continue
		}
		mainNet := floatFromAny(r.R0Net)
		if mainNet == 0 {
			mainNet = floatFromAny(r.NetAmount)
		}
		ratio := floatFromAny(r.R0Ratio)
		if ratio == 0 {
			ratio = floatFromAny(r.RatioAmount)
		}
		out = append(out, CapitalFlowDay{
			Date:      date,
			MainNet:   mainNet,
			MainRatio: round2(ratio * 100),
		})
	}
	// 新浪按日期倒序，统一转为升序便于时间轴绘图
	sort.Slice(out, func(i, j int) bool { return out[i].Date < out[j].Date })
	return out, nil
}

// ---------------------------------------------------------------------------
// 3. 行业 & 概念板块涨跌与资金流（新浪主源 + 本地主表行业降级）
// ---------------------------------------------------------------------------

type sinaSectorFlowRow struct {
	Category       string `json:"category"`
	Name           string `json:"name"`
	AvgChangeRatio any    `json:"avg_changeratio"`
	Turnover       any    `json:"turnover"`
	NetAmount      any    `json:"netamount"`
	RatioAmount    any    `json:"ratioamount"`
	TSSymbol       string `json:"ts_symbol"`
	TSName         string `json:"ts_name"`
	TSChangeRatio  any    `json:"ts_changeratio"`
}

func (s *Service) fetchSectors(ctx context.Context) (SectorOverview, error) {
	out := SectorOverview{
		Industries: []SectorItem{},
		Concepts:   []SectorItem{},
		FetchedAt:  s.now().Unix(),
		Sources:    []string{"sina"},
		Warnings:   []string{},
	}

	var (
		wg         sync.WaitGroup
		hyBase     map[string]SectorItem
		gnBase     map[string]SectorItem
		hyFlows    []sinaSectorFlowRow
		gnFlows    []sinaSectorFlowRow
		hyBaseErr  error
		gnBaseErr  error
		hyFlowErr  error
		gnFlowErr  error
	)

	wg.Add(4)
	go func() {
		defer wg.Done()
		hyBase, hyBaseErr = s.fetchSinaBankuaiMap(ctx, s.endpoints.SinaIndustryURL, "industry")
	}()
	go func() {
		defer wg.Done()
		gnBase, gnBaseErr = s.fetchSinaBankuaiMap(ctx, s.endpoints.SinaConceptURL, "concept")
	}()
	go func() {
		defer wg.Done()
		hyFlows, hyFlowErr = s.fetchSinaSectorFlow(ctx, 0, 100)
	}()
	go func() {
		defer wg.Done()
		gnFlows, gnFlowErr = s.fetchSinaSectorFlow(ctx, 1, 100)
	}()
	wg.Wait()

	out.Industries = mergeSinaSectors(hyBase, hyFlows, "industry")
	out.Concepts = mergeSinaSectors(gnBase, gnFlows, "concept")

	if hyBaseErr != nil {
		out.Warnings = append(out.Warnings, fmt.Sprintf("新浪行业涨跌接口异常: %v", hyBaseErr))
	}
	if hyFlowErr != nil {
		out.Warnings = append(out.Warnings, fmt.Sprintf("新浪行业资金流接口异常: %v", hyFlowErr))
	}
	if gnBaseErr != nil {
		out.Warnings = append(out.Warnings, fmt.Sprintf("新浪概念涨跌接口异常: %v", gnBaseErr))
	}
	if gnFlowErr != nil {
		out.Warnings = append(out.Warnings, fmt.Sprintf("新浪概念资金流接口异常: %v", gnFlowErr))
	}

	if len(out.Industries) == 0 {
		if local := s.store.lookupLocalIndustrySectors(); len(local) > 0 {
			out.Industries = local
			out.Sources = []string{"local-fallback"}
			out.Warnings = append(out.Warnings, "外网行业板块暂不可用，已使用本地股票主表聚合行业")
		}
	}

	if len(out.Industries) == 0 && len(out.Concepts) == 0 {
		return out, fmt.Errorf("板块数据全部获取失败")
	}
	return out, nil
}

func (s *Service) fetchSinaBankuaiMap(ctx context.Context, rawURL, sectorType string) (map[string]SectorItem, error) {
	raw, err := s.httpGet(ctx, rawURL, map[string]string{
		"Referer": "https://finance.sina.com.cn/",
	})
	if err != nil {
		return nil, err
	}
	text := decodeGBK(raw)
	match := sinaBankuaiJSONRE.FindStringSubmatch(text)
	if len(match) != 2 {
		return nil, fmt.Errorf("新浪板块响应格式不匹配")
	}
	var kv map[string]string
	if err := json.Unmarshal([]byte(match[1]), &kv); err != nil {
		return nil, fmt.Errorf("解析新浪板块 JSON 失败: %w", err)
	}
	out := make(map[string]SectorItem, len(kv))
	for key, val := range kv {
		p := strings.Split(val, ",")
		if len(p) < 13 {
			continue
		}
		cnt, _ := strconv.Atoi(strings.TrimSpace(p[2]))
		out[key] = SectorItem{
			Code:          strings.TrimSpace(p[0]),
			Name:          strings.TrimSpace(p[1]),
			Type:          sectorType,
			StockCount:    cnt,
			ChangePct:     round2(parseFloat(p[5])),
			Amount:        parseFloat(p[7]),
			LeadCode:      normalizeStockCode(p[8]),
			LeadChangePct: round2(parseFloat(p[9])),
			LeadName:      strings.TrimSpace(p[12]),
		}
	}
	return out, nil
}

func (s *Service) fetchSinaSectorFlow(ctx context.Context, fenlei, num int) ([]sinaSectorFlowRow, error) {
	q := url.Values{}
	q.Set("page", "1")
	q.Set("num", strconv.Itoa(num))
	q.Set("sort", "netamount")
	q.Set("asc", "0")
	q.Set("fenlei", strconv.Itoa(fenlei))
	raw, err := s.httpGet(ctx, s.endpoints.SinaSectorFlowURL+"?"+q.Encode(), map[string]string{
		"Referer": "https://finance.sina.com.cn/",
	})
	if err != nil {
		return nil, err
	}
	var rows []sinaSectorFlowRow
	if err := json.Unmarshal(raw, &rows); err != nil {
		return nil, fmt.Errorf("解析新浪板块资金流失败: %w", err)
	}
	return rows, nil
}

func mergeSinaSectors(base map[string]SectorItem, flows []sinaSectorFlowRow, sectorType string) []SectorItem {
	merged := make(map[string]SectorItem, len(base)+len(flows))
	nameToKey := make(map[string]string, len(base))
	for k, v := range base {
		merged[k] = v
		if v.Name != "" {
			nameToKey[v.Name] = k
		}
	}
	for _, f := range flows {
		key := strings.TrimSpace(f.Category)
		name := strings.TrimSpace(f.Name)
		if key == "" && name == "" {
			continue
		}
		targetKey := key
		if _, exists := merged[targetKey]; !exists {
			if mapped, ok := nameToKey[name]; ok {
				targetKey = mapped
			}
		}
		it, exists := merged[targetKey]
		if !exists {
			it = SectorItem{
				Code:          key,
				Name:          name,
				Type:          sectorType,
				ChangePct:     round2(floatFromAny(f.AvgChangeRatio) * 100),
				LeadCode:      normalizeStockCode(f.TSSymbol),
				LeadName:      strings.TrimSpace(f.TSName),
				LeadChangePct: round2(floatFromAny(f.TSChangeRatio) * 100),
			}
		}
		it.NetInflow = floatFromAny(f.NetAmount)
		it.NetInflowRatio = round2(floatFromAny(f.RatioAmount) * 100)
		// 新浪板块资金流 turnover 口径为万分之一（bps），换算为 %
		if tv := floatFromAny(f.Turnover); tv > 0 {
			it.Turnover = round2(tv / 100.0)
		}
		if it.LeadCode == "" && f.TSSymbol != "" {
			it.LeadCode = normalizeStockCode(f.TSSymbol)
			it.LeadName = strings.TrimSpace(f.TSName)
			it.LeadChangePct = round2(floatFromAny(f.TSChangeRatio) * 100)
		}
		merged[targetKey] = it
	}

	out := make([]SectorItem, 0, len(merged))
	for _, it := range merged {
		if it.Name == "" {
			continue
		}
		out = append(out, it)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].ChangePct != out[j].ChangePct {
			return out[i].ChangePct > out[j].ChangePct
		}
		return out[i].NetInflow > out[j].NetInflow
	})
	return out
}

// fetchSinaNodeStocks 拉取新浪行业或概念节点成分股。
func (s *Service) fetchSinaNodeStocks(ctx context.Context, node string, limit int) ([]investledger.StockRow, error) {
	node = strings.TrimSpace(node)
	if node == "" {
		return nil, fmt.Errorf("板块节点键不能为空")
	}
	if limit <= 0 || limit > 200 {
		limit = 80
	}
	q := url.Values{}
	q.Set("page", "1")
	q.Set("num", strconv.Itoa(limit))
	q.Set("sort", "changepercent")
	q.Set("asc", "0")
	q.Set("node", node)
	raw, err := s.httpGet(ctx, s.endpoints.SinaNodeStocksURL+"?"+q.Encode(), map[string]string{
		"Referer": "https://finance.sina.com.cn/",
	})
	if err != nil {
		return nil, err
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
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, fmt.Errorf("解析板块成分股失败: %w", err)
	}
	watched := s.store.lookupWatchlistCodes()
	holdings := s.store.lookupHoldingCodes()
	nowUnix := s.now().Unix()
	out := make([]investledger.StockRow, 0, len(items))
	for _, it := range items {
		code := normalizeStockCode(it.Code)
		if len(code) != 6 {
			continue
		}
		exch, board := inferExchangeBoard(it.Symbol, code)
		secID, _ := codeToSecID(code)
		_, inPort := holdings[code]
		out = append(out, investledger.StockRow{
			Code:        code,
			Name:        strings.TrimSpace(it.Name),
			Exchange:    exch,
			Board:       board,
			SecID:       secID,
			Price:       round2(floatFromAny(it.Trade)),
			ChangePct:   round2(floatFromAny(it.ChangePercent)),
			FetchedAt:   nowUnix,
			MarketCap:   floatFromAny(it.MarketCap) * 1e4, // 新浪 mktcap 单位万元
			PE:          round2(floatFromAny(it.PE)),
			PB:          round2(floatFromAny(it.PB)),
			Amount:      floatFromAny(it.Amount),
			Turnover:    round2(floatFromAny(it.Turnover)),
			Watched:     watched[code],
			InPortfolio: inPort,
		})
	}
	return out, nil
}

// ---------------------------------------------------------------------------
// 4. 个股 5 年历史估值 / F10 财报 / 核心概念标签（东财 datacenter）
// ---------------------------------------------------------------------------

func (s *Service) fetchValuationHistory(ctx context.Context, code string, force bool) ([]ValuationPoint, error) {
	code = normalizeStockCode(code)
	cacheKey := "val:" + code
	if !force {
		if raw, _, fresh, ok := s.store.GetCache(cacheKey); ok && fresh {
			var pts []ValuationPoint
			if json.Unmarshal([]byte(raw), &pts) == nil && len(pts) > 0 {
				return pts, nil
			}
		}
	}

	all := make([]ValuationPoint, 0, 1500)
	for page := 1; page <= 3; page++ {
		q := url.Values{}
		q.Set("reportName", "RPT_VALUEANALYSIS_DET")
		q.Set("columns", "SECURITY_CODE,TRADE_DATE,PE_TTM,PB_MRQ,TOTAL_MARKET_CAP")
		q.Set("filter", fmt.Sprintf(`(SECURITY_CODE="%s")`, code))
		q.Set("pageNumber", strconv.Itoa(page))
		q.Set("pageSize", "500")
		q.Set("sortTypes", "-1")
		q.Set("sortColumns", "TRADE_DATE")
		raw, err := s.httpGet(ctx, s.endpoints.EastmoneyDatacenterURL+"?"+q.Encode(), map[string]string{
			"Referer": "https://data.eastmoney.com/",
		})
		if err != nil {
			if page == 1 {
				// 回退陈旧缓存
				if cached, _, _, ok := s.store.GetCache(cacheKey); ok {
					var pts []ValuationPoint
					if json.Unmarshal([]byte(cached), &pts) == nil && len(pts) > 0 {
						return pts, nil
					}
				}
				return nil, err
			}
			break
		}
		var resp struct {
			Result *struct {
				Pages int `json:"pages"`
				Data  []struct {
					TradeDate string `json:"TRADE_DATE"`
					PETTM     any    `json:"PE_TTM"`
					PBMRQ     any    `json:"PB_MRQ"`
				} `json:"data"`
			} `json:"result"`
		}
		if err := json.Unmarshal(extractJSONObject(raw), &resp); err != nil {
			if page == 1 {
				return nil, fmt.Errorf("解析历史估值失败: %w", err)
			}
			break
		}
		if resp.Result == nil || len(resp.Result.Data) == 0 {
			break
		}
		for _, row := range resp.Result.Data {
			d := strings.TrimSpace(row.TradeDate)
			if len(d) >= 10 {
				d = d[:10]
			}
			if d == "" {
				continue
			}
			all = append(all, ValuationPoint{
				Date: d,
				PE:   round2(floatFromAny(row.PETTM)),
				PB:   round2(floatFromAny(row.PBMRQ)),
			})
		}
		if len(resp.Result.Data) < 500 || page >= resp.Result.Pages {
			break
		}
	}
	if len(all) == 0 {
		return nil, fmt.Errorf("未查到 %s 历史估值数据", code)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].Date < all[j].Date })
	if data, err := json.Marshal(all); err == nil {
		s.store.PutCache(cacheKey, string(data), 24*time.Hour)
	}
	return all, nil
}

func (s *Service) fetchFinancials(ctx context.Context, code string, force bool) ([]FinancialPeriod, error) {
	code = normalizeStockCode(code)
	cacheKey := "f10:" + code
	if !force {
		if raw, _, fresh, ok := s.store.GetCache(cacheKey); ok && fresh {
			var list []FinancialPeriod
			if json.Unmarshal([]byte(raw), &list) == nil && len(list) > 0 {
				return list, nil
			}
		}
	}

	q := url.Values{}
	q.Set("reportName", "RPT_F10_FINANCE_MAINFINADATA")
	q.Set("columns", "REPORT_DATE,REPORT_DATE_NAME,REPORT_TYPE,TOTALOPERATEREVE,TOTALOPERATEREVETZ,PARENTNETPROFIT,PARENTNETPROFITTZ,KCFJCXSYJLR,KCFJCXSYJLRTZ,ROEJQ,ROIC,XSMLL,XSJLL,ZCFZL,LD,EPSJB,BPS,MGJYXJJE,NCO_NETPROFIT")
	q.Set("filter", fmt.Sprintf(`(SECURITY_CODE="%s")`, code))
	q.Set("pageNumber", "1")
	q.Set("pageSize", "8")
	q.Set("sortTypes", "-1")
	q.Set("sortColumns", "REPORT_DATE")
	raw, err := s.httpGet(ctx, s.endpoints.EastmoneyDatacenterURL+"?"+q.Encode(), map[string]string{
		"Referer": "https://emweb.securities.eastmoney.com/",
	})
	if err != nil {
		if cached, _, _, ok := s.store.GetCache(cacheKey); ok {
			var list []FinancialPeriod
			if json.Unmarshal([]byte(cached), &list) == nil && len(list) > 0 {
				return list, nil
			}
		}
		return nil, err
	}
	var resp struct {
		Result *struct {
			Data []struct {
				ReportDate     string `json:"REPORT_DATE"`
				ReportDateName string `json:"REPORT_DATE_NAME"`
				ReportType     string `json:"REPORT_TYPE"`
				Revenue        any    `json:"TOTALOPERATEREVE"`
				RevenueYoY     any    `json:"TOTALOPERATEREVETZ"`
				NetProfit      any    `json:"PARENTNETPROFIT"`
				NetProfitYoY   any    `json:"PARENTNETPROFITTZ"`
				DeductProfit   any    `json:"KCFJCXSYJLR"`
				DeductYoY      any    `json:"KCFJCXSYJLRTZ"`
				ROE            any    `json:"ROEJQ"`
				ROIC           any    `json:"ROIC"`
				GrossMargin    any    `json:"XSMLL"`
				NetMargin      any    `json:"XSJLL"`
				DebtRatio      any    `json:"ZCFZL"`
				CurrentRatio   any    `json:"LD"`
				EPS            any    `json:"EPSJB"`
				BPS            any    `json:"BPS"`
				OCFPS          any    `json:"MGJYXJJE"`
				CashToProfit   any    `json:"NCO_NETPROFIT"`
			} `json:"data"`
		} `json:"result"`
	}
	if err := json.Unmarshal(extractJSONObject(raw), &resp); err != nil {
		return nil, fmt.Errorf("解析 F10 财报失败: %w", err)
	}
	if resp.Result == nil || len(resp.Result.Data) == 0 {
		return []FinancialPeriod{}, nil
	}
	out := make([]FinancialPeriod, 0, len(resp.Result.Data))
	for _, row := range resp.Result.Data {
		d := strings.TrimSpace(row.ReportDate)
		if len(d) >= 10 {
			d = d[:10]
		}
		out = append(out, FinancialPeriod{
			ReportDate:         d,
			ReportName:         strings.TrimSpace(row.ReportDateName),
			ReportType:         strings.TrimSpace(row.ReportType),
			Revenue:            floatFromAny(row.Revenue),
			RevenueYoY:         round2(floatFromAny(row.RevenueYoY)),
			NetProfit:          floatFromAny(row.NetProfit),
			NetProfitYoY:       round2(floatFromAny(row.NetProfitYoY)),
			DeductNetProfit:    floatFromAny(row.DeductProfit),
			DeductNetProfitYoY: round2(floatFromAny(row.DeductYoY)),
			ROE:                round2(floatFromAny(row.ROE)),
			ROIC:               round2(floatFromAny(row.ROIC)),
			GrossMargin:        round2(floatFromAny(row.GrossMargin)),
			NetMargin:          round2(floatFromAny(row.NetMargin)),
			DebtRatio:          round2(floatFromAny(row.DebtRatio)),
			CurrentRatio:       round2(floatFromAny(row.CurrentRatio)),
			EPS:                round2(floatFromAny(row.EPS)),
			BPS:                round2(floatFromAny(row.BPS)),
			OCFPerShare:        round2(floatFromAny(row.OCFPS)),
			CashProfitRatio:    round2(floatFromAny(row.CashToProfit)),
		})
	}
	if data, err := json.Marshal(out); err == nil {
		s.store.PutCache(cacheKey, string(data), 12*time.Hour)
	}
	return out, nil
}

func (s *Service) fetchConceptTags(ctx context.Context, code string, force bool) ([]string, error) {
	code = normalizeStockCode(code)
	cacheKey := "theme:" + code
	if !force {
		if raw, _, fresh, ok := s.store.GetCache(cacheKey); ok && fresh {
			var tags []string
			if json.Unmarshal([]byte(raw), &tags) == nil {
				return tags, nil
			}
		}
	}

	q := url.Values{}
	q.Set("reportName", "RPT_F10_CORETHEME_BOARDTYPE")
	q.Set("columns", "BOARD_NAME,IS_PRECISE,BOARD_RANK")
	q.Set("filter", fmt.Sprintf(`(SECURITY_CODE="%s")`, code))
	q.Set("pageNumber", "1")
	q.Set("pageSize", "12")
	q.Set("sortTypes", "1")
	q.Set("sortColumns", "BOARD_RANK")
	raw, err := s.httpGet(ctx, s.endpoints.EastmoneyDatacenterURL+"?"+q.Encode(), map[string]string{
		"Referer": "https://emweb.securities.eastmoney.com/",
	})
	if err != nil {
		if cached, _, _, ok := s.store.GetCache(cacheKey); ok {
			var tags []string
			if json.Unmarshal([]byte(cached), &tags) == nil {
				return tags, nil
			}
		}
		return nil, err
	}
	var resp struct {
		Result *struct {
			Data []struct {
				BoardName string `json:"BOARD_NAME"`
			} `json:"data"`
		} `json:"result"`
	}
	if err := json.Unmarshal(extractJSONObject(raw), &resp); err != nil {
		return nil, fmt.Errorf("解析概念标签失败: %w", err)
	}
	tags := []string{}
	seen := map[string]bool{}
	if resp.Result != nil {
		for _, row := range resp.Result.Data {
			name := strings.TrimSpace(row.BoardName)
			if name == "" || seen[name] {
				continue
			}
			seen[name] = true
			tags = append(tags, name)
		}
	}
	if data, err := json.Marshal(tags); err == nil {
		s.store.PutCache(cacheKey, string(data), 24*time.Hour)
	}
	return tags, nil
}

package stockmarket

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

var (
	htmlTagRE    = regexp.MustCompile(`<[^>]+>`)
	bracketTitle = regexp.MustCompile(`^【([^】]{2,80})】(.*)$`)
	stockCodeRE  = regexp.MustCompile(`\b((?:60|68|00|30|83|87|43|92)\d{4})\b`)
)

// ---------------------------------------------------------------------------
// 1. 7x24 全市场财经快讯（新浪 + 东财双源融合去重）
// ---------------------------------------------------------------------------

func (s *Service) fetchMarketNews(ctx context.Context) (NewsFeedResult, error) {
	out := NewsFeedResult{
		Items:     []NewsItem{},
		FetchedAt: s.now().Unix(),
		Sources:   []string{},
		Warnings:  []string{},
	}

	var (
		wg      sync.WaitGroup
		sinaRes []NewsItem
		em102   []NewsItem
		em103   []NewsItem
		sinaErr error
		em102E  error
		em103E  error
	)

	wg.Add(3)
	go func() {
		defer wg.Done()
		sinaRes, sinaErr = s.fetchSinaLiveNews(ctx, 40)
	}()
	go func() {
		defer wg.Done()
		em102, em102E = s.fetchEastmoneyFastNews(ctx, "102", 30)
	}()
	go func() {
		defer wg.Done()
		em103, em103E = s.fetchEastmoneyFastNews(ctx, "103", 30)
	}()
	wg.Wait()

	all := make([]NewsItem, 0, len(sinaRes)+len(em102)+len(em103))
	if sinaErr == nil && len(sinaRes) > 0 {
		out.Sources = append(out.Sources, "sina-7x24")
		all = append(all, sinaRes...)
	} else if sinaErr != nil {
		out.Warnings = append(out.Warnings, fmt.Sprintf("新浪 7x24 快讯获取失败: %v", sinaErr))
	}

	emCount := 0
	if em102E == nil && len(em102) > 0 {
		all = append(all, em102...)
		emCount += len(em102)
	}
	if em103E == nil && len(em103) > 0 {
		all = append(all, em103...)
		emCount += len(em103)
	}
	if emCount > 0 {
		out.Sources = append(out.Sources, "eastmoney-7x24")
	} else if em102E != nil || em103E != nil {
		errMsg := em102E
		if errMsg == nil {
			errMsg = em103E
		}
		out.Warnings = append(out.Warnings, fmt.Sprintf("东财 7x24 快讯获取失败: %v", errMsg))
	}

	if len(all) == 0 {
		return out, fmt.Errorf("所有快讯源均不可用")
	}

	nameToCode, codeToName := s.store.loadStockNameDict()
	merged := MergeAndTagNews(all, nameToCode, codeToName)
	out.Items = merged
	out.Total = len(merged)
	return out, nil
}

func (s *Service) fetchSinaLiveNews(ctx context.Context, pageSize int) ([]NewsItem, error) {
	q := url.Values{}
	q.Set("page", "1")
	q.Set("page_size", strconv.Itoa(pageSize))
	q.Set("zhibo_id", "152")
	q.Set("tag_id", "0")
	q.Set("dire", "f")
	q.Set("dpc", "1")
	raw, err := s.httpGet(ctx, s.endpoints.SinaLiveNewsURL+"?"+q.Encode(), map[string]string{
		"Referer": "https://finance.sina.com.cn/7x24/",
	})
	if err != nil {
		return nil, err
	}
	var resp struct {
		Result struct {
			Data struct {
				Feed struct {
					List []struct {
						ID         int64  `json:"id"`
						RichText   string `json:"rich_text"`
						CreateTime string `json:"create_time"`
						TopValue   int    `json:"top_value"`
						IsFocus    int    `json:"is_focus"`
						Ext        string `json:"ext"`
					} `json:"list"`
				} `json:"feed"`
			} `json:"data"`
		} `json:"result"`
	}
	if err := json.Unmarshal(extractJSONObject(raw), &resp); err != nil {
		return nil, fmt.Errorf("解析新浪快讯失败: %w", err)
	}

	out := make([]NewsItem, 0, len(resp.Result.Data.Feed.List))
	for _, it := range resp.Result.Data.Feed.List {
		text := cleanPlainText(it.RichText)
		if text == "" {
			continue
		}
		title, summary := splitNewsTitleSummary(text)
		level := "normal"
		if it.TopValue > 0 || it.IsFocus > 0 {
			level = "highlight"
		}
		item := NewsItem{
			ID:             fmt.Sprintf("sina:%d", it.ID),
			Source:         "sina",
			PublishedAt:    parseCNDateTime(it.CreateTime),
			TimeText:       strings.TrimSpace(it.CreateTime),
			Title:          title,
			Summary:        summary,
			Importance:     level,
			RelatedSectors: []string{},
			RelatedStocks:  []NewsStockRef{},
		}
		if strings.TrimSpace(it.Ext) != "" {
			var ext struct {
				DocURL string `json:"docurl"`
				Stocks []struct {
					Market string `json:"market"`
					Symbol string `json:"symbol"`
					Key    string `json:"key"`
				} `json:"stocks"`
			}
			if json.Unmarshal([]byte(it.Ext), &ext) == nil {
				item.URL = strings.TrimSpace(ext.DocURL)
				for _, st := range ext.Stocks {
					if strings.EqualFold(st.Market, "cn") || strings.EqualFold(st.Market, "sh") || strings.EqualFold(st.Market, "sz") {
						c := normalizeStockCode(st.Symbol)
						if len(c) == 6 {
							item.RelatedStocks = append(item.RelatedStocks, NewsStockRef{Code: c, Name: strings.TrimSpace(st.Key)})
						}
					}
				}
			}
		}
		out = append(out, item)
	}
	return out, nil
}

func (s *Service) fetchEastmoneyFastNews(ctx context.Context, fastColumn string, pageSize int) ([]NewsItem, error) {
	q := url.Values{}
	q.Set("client", "web")
	q.Set("biz", "web_724")
	q.Set("fastColumn", fastColumn)
	q.Set("sortEnd", "")
	q.Set("pageSize", strconv.Itoa(pageSize))
	q.Set("req_trace", "1")
	raw, err := s.httpGet(ctx, s.endpoints.EastmoneyFastNewsURL+"?"+q.Encode(), map[string]string{
		"Referer": "https://kuaixun.eastmoney.com/",
	})
	if err != nil {
		return nil, err
	}
	var resp struct {
		Data *struct {
			FastNewsList []struct {
				Code       string   `json:"code"`
				Title      string   `json:"title"`
				Summary    string   `json:"summary"`
				ShowTime   string   `json:"showTime"`
				TitleColor int      `json:"titleColor"`
				StockList  []string `json:"stockList"`
			} `json:"fastNewsList"`
		} `json:"data"`
	}
	if err := json.Unmarshal(extractJSONObject(raw), &resp); err != nil {
		return nil, fmt.Errorf("解析东财快讯失败: %w", err)
	}
	if resp.Data == nil {
		return nil, fmt.Errorf("东财快讯未返回列表")
	}

	out := make([]NewsItem, 0, len(resp.Data.FastNewsList))
	for _, it := range resp.Data.FastNewsList {
		title := cleanPlainText(it.Title)
		summary := cleanPlainText(it.Summary)
		if title == "" && summary == "" {
			continue
		}
		if title == "" {
			title, summary = splitNewsTitleSummary(summary)
		}
		if summary == "" {
			summary = title
		}
		level := "normal"
		if it.TitleColor > 0 {
			level = "highlight"
		}
		stocks := []NewsStockRef{}
		for _, rawCode := range it.StockList {
			c := parseEastmoneyStockListItem(rawCode)
			if c != "" {
				stocks = append(stocks, NewsStockRef{Code: c})
			}
		}
		link := ""
		if strings.TrimSpace(it.Code) != "" {
			link = "https://finance.eastmoney.com/a/" + strings.TrimSpace(it.Code) + ".html"
		}
		out = append(out, NewsItem{
			ID:             "em:" + strings.TrimSpace(it.Code),
			Source:         "eastmoney",
			PublishedAt:    parseCNDateTime(it.ShowTime),
			TimeText:       strings.TrimSpace(it.ShowTime),
			Title:          title,
			Summary:        summary,
			Importance:     level,
			RelatedSectors: []string{},
			RelatedStocks:  stocks,
			URL:            link,
		})
	}
	return out, nil
}

func parseEastmoneyStockListItem(raw string) string {
	raw = strings.TrimSpace(raw)
	// 格式如 "1.600519" / "0.300750"（排除美股 "105.AMZN" 或港股 "116.00700"）
	parts := strings.SplitN(raw, ".", 2)
	if len(parts) != 2 {
		return ""
	}
	if parts[0] != "0" && parts[0] != "1" {
		return ""
	}
	code := strings.TrimSpace(parts[1])
	if len(code) != 6 {
		return ""
	}
	if _, err := strconv.Atoi(code); err != nil {
		return ""
	}
	return code
}

// ---------------------------------------------------------------------------
// 2. 本地零消耗去重、规则分类与板块/个股实体匹配引擎
// ---------------------------------------------------------------------------

var policyKeywords = []string{
	"央行", "人民银行", "证监会", "国务院", "发改委", "财政部", "工信部", "商务部", "住建部",
	"国资委", "金融监管", "银保监", "降息", "降准", "LPR", "MLF", "逆回购", "关税", "补贴",
	"政策", "政治局", "国常会", "十四五", "十五五", "美联储", "鲍威尔", "CPI", "PPI", "GDP",
	"PMI", "非农", "通胀", "国债", "特别国债", "专项债", "货币政策", "财政政策", "印花税", "IPO",
}

var companyKeywords = []string{
	"业绩", "年报", "季报", "中报", "业绩预告", "业绩快报", "公告", "增持", "减持", "回购",
	"分红", "派息", "涨停", "跌停", "中标", "定增", "并购", "重组", "停牌", "复牌", "签署",
	"战略合作", "立案", "问询函", "净利", "营收同比", "扣非",
}

var globalKeywords = []string{
	"美股", "纳斯达克", "纳指", "标普", "道指", "道琼斯", "欧股", "日经", "韩股", "港股",
	"恒生", "英伟达", "特斯拉", "苹果", "微软", "谷歌", "亚马逊", "Meta", "OpenAI",
	"原油", "布伦特", "WTI", "黄金", "白银", "美元指数", "日元", "欧元", "离岸人民币", "美债",
}

type sectorRule struct {
	Sector   string
	Keywords []string
}

var sectorKeywordRules = []sectorRule{
	{Sector: "AI算力", Keywords: []string{"算力", "大模型", "人工智能", "AI", "智算", "光模块", "CPO", "服务器", "GPU", "英伟达", "OpenAI", "DeepSeek"}},
	{Sector: "半导体", Keywords: []string{"半导体", "芯片", "晶圆", "光刻", "存储芯片", "封测", "EDA", "中芯", "华为海思"}},
	{Sector: "新能源光伏", Keywords: []string{"光伏", "硅料", "组件", "逆变器", "风电", "绿电", "新能源"}},
	{Sector: "锂电储能", Keywords: []string{"锂电", "固态电池", "碳酸锂", "储能", "动力电池", "宁德"}},
	{Sector: "新能源汽车", Keywords: []string{"新能源车", "电动车", "智能驾驶", "自动驾驶", "无人驾驶", "车企", "整车", "华为汽车", "比亚迪", "特斯拉"}},
	{Sector: "人形机器人", Keywords: []string{"机器人", "具身智能", "灵巧手", "减速器", "丝杠"}},
	{Sector: "低空经济", Keywords: []string{"低空经济", "eVTOL", "无人机", "通航", "飞行汽车"}},
	{Sector: "医药生物", Keywords: []string{"医药", "创新药", "CXO", "医疗器械", "生物制药", "集采", "疫苗", "中药"}},
	{Sector: "白酒消费", Keywords: []string{"白酒", "茅台", "五粮液", "消费", "零售", "免税", "餐饮", "旅游", "家电"}},
	{Sector: "房地产", Keywords: []string{"房地产", "楼市", "商品房", "房贷", "二手房", "土拍", "城中村", "保交楼"}},
	{Sector: "银行金融", Keywords: []string{"银行", "存量房贷", "净息差", "保险", "险资", "社保持仓"}},
	{Sector: "证券", Keywords: []string{"券商", "证券", "两融", "融资融券", "北交所", "科创板", "并购重组"}},
	{Sector: "国防军工", Keywords: []string{"军工", "商业航天", "卫星互联网", "大飞机", "航母", "导弹"}},
	{Sector: "有色黄金", Keywords: []string{"黄金", "贵金属", "铜", "稀土", "有色金属", "紫金", "白银"}},
	{Sector: "石油煤炭", Keywords: []string{"原油", "石油", "天然气", "煤炭", "化工", "OPEC"}},
	{Sector: "电力电网", Keywords: []string{"电力", "电网", "特高压", "核电", "水电", "火电", "虚拟电厂"}},
	{Sector: "通信消费电子", Keywords: []string{"5G", "6G", "消费电子", "折叠屏", "鸿蒙", "苹果链", "果链", "AR", "VR", "AI手机"}},
	{Sector: "传媒游戏", Keywords: []string{"游戏", "版号", "影视", "票房", "短剧", "传媒"}},
	{Sector: "交通运输", Keywords: []string{"航运", "集运", "港口", "航空", "快递", "物流", "高铁"}},
}

// MergeAndTagNews 对多源快讯去重、按时间倒序排列，并执行本地零 Token 规则分类与板块/个股关联。
func MergeAndTagNews(items []NewsItem, nameToCode, codeToName map[string]string) []NewsItem {
	// 优先按时间倒序，同时间优先重点快讯
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].PublishedAt != items[j].PublishedAt {
			return items[i].PublishedAt > items[j].PublishedAt
		}
		if items[i].Importance != items[j].Importance {
			return items[i].Importance == "highlight"
		}
		return items[i].ID < items[j].ID
	})

	deduped := make([]NewsItem, 0, len(items))
	fingerprints := make([]string, 0, len(items))
	extraTexts := make([]string, 0, len(items))

	for _, item := range items {
		fp := newsFingerprint(item.Title + item.Summary)
		if fp == "" {
			continue
		}
		dupIdx := -1
		for idx, existing := range fingerprints {
			if isSimilarNews(fp, existing) {
				dupIdx = idx
				break
			}
		}
		if dupIdx >= 0 {
			// 合并更丰富的信息（重点标记、更完整摘要、原文链接、关联股票及辅助标签文本）
			if item.Importance == "highlight" {
				deduped[dupIdx].Importance = "highlight"
			}
			if effectiveBodyLen(item.Title, item.Summary) > effectiveBodyLen(deduped[dupIdx].Title, deduped[dupIdx].Summary) {
				deduped[dupIdx].Summary = item.Summary
			}
			if deduped[dupIdx].URL == "" && item.URL != "" {
				deduped[dupIdx].URL = item.URL
			}
			if len(item.RelatedStocks) > 0 {
				deduped[dupIdx].RelatedStocks = append(deduped[dupIdx].RelatedStocks, item.RelatedStocks...)
			}
			extraTexts[dupIdx] += " " + item.Title + " " + item.Summary
			continue
		}
		fingerprints = append(fingerprints, fp)
		deduped = append(deduped, item)
		extraTexts = append(extraTexts, "")
	}

	for i := range deduped {
		tagSingleNews(&deduped[i], extraTexts[i], nameToCode, codeToName)
	}
	return deduped
}

func effectiveBodyLen(title, summary string) int {
	body := strings.TrimSpace(strings.TrimPrefix(summary, title))
	body = strings.TrimLeft(body, "：:，,。.！!？? ")
	return len([]rune(body))
}

func tagSingleNews(item *NewsItem, extraText string, nameToCode, codeToName map[string]string) {
	fullText := item.Title + " " + item.Summary + " " + extraText
	sectors := []string{}
	seenSec := map[string]bool{}
	for _, rule := range sectorKeywordRules {
		for _, kw := range rule.Keywords {
			if strings.Contains(fullText, kw) {
				if !seenSec[rule.Sector] {
					seenSec[rule.Sector] = true
					sectors = append(sectors, rule.Sector)
				}
				break
			}
		}
		if len(sectors) >= 4 {
			break
		}
	}
	item.RelatedSectors = sectors

	// 关联个股：保留上游已给股票 + 正文 6 位代码 + 本地字典简称匹配
	stockSeen := map[string]bool{}
	stocks := make([]NewsStockRef, 0, 5)
	addStock := func(code, name string) {
		code = normalizeStockCode(code)
		if len(code) != 6 || stockSeen[code] || len(stocks) >= 5 {
			return
		}
		if name == "" && codeToName != nil {
			name = codeToName[code]
		}
		if name == "" {
			name = code
		}
		stockSeen[code] = true
		stocks = append(stocks, NewsStockRef{Code: code, Name: name})
	}

	for _, ref := range item.RelatedStocks {
		addStock(ref.Code, ref.Name)
	}
	for _, m := range stockCodeRE.FindAllStringSubmatch(fullText, 5) {
		if len(m) == 2 {
			if name, ok := codeToName[m[1]]; ok {
				addStock(m[1], name)
			}
		}
	}
	if len(stocks) < 5 && len(nameToCode) > 0 {
		for name, code := range nameToCode {
			if strings.Contains(fullText, name) {
				addStock(code, name)
				if len(stocks) >= 5 {
					break
				}
			}
		}
	}
	item.RelatedStocks = stocks

	// 分类优先级：policy > company > global > industry > market
	switch {
	case containsAnyKeyword(fullText, policyKeywords):
		item.Category = "policy"
	case containsAnyKeyword(fullText, companyKeywords) || len(item.RelatedStocks) > 0 && strings.Contains(fullText, "："):
		item.Category = "company"
	case containsAnyKeyword(fullText, globalKeywords):
		item.Category = "global"
	case len(item.RelatedSectors) > 0:
		item.Category = "industry"
	default:
		item.Category = "market"
	}
}

func containsAnyKeyword(text string, kws []string) bool {
	for _, kw := range kws {
		if strings.Contains(text, kw) {
			return true
		}
	}
	return false
}

func newsFingerprint(text string) string {
	var b strings.Builder
	count := 0
	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(unicode.ToLower(r))
			count++
			if count >= 48 {
				break
			}
		}
	}
	return b.String()
}

func isSimilarNews(a, b string) bool {
	if a == b {
		return true
	}
	ra, rb := []rune(a), []rune(b)
	if len(ra) < 10 || len(rb) < 10 {
		return false
	}
	prefixLen := 14
	if len(ra) < prefixLen {
		prefixLen = len(ra)
	}
	if len(rb) < prefixLen {
		prefixLen = len(rb)
	}
	if string(ra[:prefixLen]) == string(rb[:prefixLen]) {
		return true
	}
	// 2-gram Jaccard 相似度 >= 0.65 视为重复快讯
	ga := runeBigrams(ra)
	gb := runeBigrams(rb)
	if len(ga) == 0 || len(gb) == 0 {
		return false
	}
	inter := 0
	for k := range ga {
		if gb[k] {
			inter++
		}
	}
	union := len(ga) + len(gb) - inter
	return union > 0 && float64(inter)/float64(union) >= 0.65
}

func runeBigrams(r []rune) map[string]bool {
	out := make(map[string]bool, len(r))
	for i := 0; i+1 < len(r); i++ {
		out[string(r[i:i+2])] = true
	}
	return out
}

func cleanPlainText(s string) string {
	s = html.UnescapeString(htmlTagRE.ReplaceAllString(s, ""))
	s = strings.Join(strings.Fields(s), " ")
	return strings.TrimSpace(s)
}

func splitNewsTitleSummary(text string) (title, summary string) {
	if m := bracketTitle.FindStringSubmatch(text); len(m) == 3 {
		t := strings.TrimSpace(m[1])
		body := strings.TrimSpace(m[2])
		if body == "" {
			body = text
		}
		return t, body
	}
	runes := []rune(text)
	for i, r := range runes {
		if (r == '。' || r == '；' || r == '！' || r == '？') && i >= 10 && i <= 48 {
			return string(runes[:i+1]), text
		}
	}
	if len(runes) > 46 {
		return string(runes[:46]) + "…", text
	}
	return text, text
}

func parseCNDateTime(raw string) int64 {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0
	}
	for _, layout := range []string{"2006-01-02 15:04:05", "2006-01-02 15:04", "2006-01-02"} {
		if t, err := time.ParseInLocation(layout, s, shanghaiLoc); err == nil {
			return t.Unix()
		}
	}
	return 0
}

// ---------------------------------------------------------------------------
// 3. 个股公告与个股新闻（东财公告 + 搜索资讯）
// ---------------------------------------------------------------------------

func (s *Service) fetchStockNotices(ctx context.Context, code string, limit int) ([]StockNoticeItem, error) {
	code = normalizeStockCode(code)
	if limit <= 0 {
		limit = 10
	}
	q := url.Values{}
	q.Set("sr", "-1")
	q.Set("page_size", strconv.Itoa(limit))
	q.Set("page_index", "1")
	q.Set("ann_type", "A")
	q.Set("stock_list", code)
	raw, err := s.httpGet(ctx, s.endpoints.EastmoneyNoticeURL+"?"+q.Encode(), map[string]string{
		"Referer": "https://data.eastmoney.com/notices/",
	})
	if err != nil {
		return nil, err
	}
	var resp struct {
		Data *struct {
			List []struct {
				ArtCode    string `json:"art_code"`
				Title      string `json:"title"`
				TitleCH    string `json:"title_ch"`
				NoticeDate string `json:"notice_date"`
				Display    string `json:"display_time"`
				Columns    []struct {
					ColumnName string `json:"column_name"`
				} `json:"columns"`
			} `json:"list"`
		} `json:"data"`
	}
	if err := json.Unmarshal(extractJSONObject(raw), &resp); err != nil {
		return nil, fmt.Errorf("解析个股公告失败: %w", err)
	}
	out := []StockNoticeItem{}
	if resp.Data == nil {
		return out, nil
	}
	for _, it := range resp.Data.List {
		title := strings.TrimSpace(it.TitleCH)
		if title == "" {
			title = strings.TrimSpace(it.Title)
		}
		if title == "" {
			continue
		}
		date := strings.TrimSpace(it.NoticeDate)
		if len(date) >= 10 {
			date = date[:10]
		} else if len(it.Display) >= 10 {
			date = it.Display[:10]
		}
		cat := "公司公告"
		if len(it.Columns) > 0 && strings.TrimSpace(it.Columns[0].ColumnName) != "" {
			cat = strings.TrimSpace(it.Columns[0].ColumnName)
		}
		link := ""
		if it.ArtCode != "" {
			link = fmt.Sprintf("https://data.eastmoney.com/notices/detail/%s/%s.html", code, it.ArtCode)
		}
		out = append(out, StockNoticeItem{
			ID:       it.ArtCode,
			Title:    title,
			Date:     date,
			Category: cat,
			URL:      link,
		})
	}
	return out, nil
}

func (s *Service) fetchStockNews(ctx context.Context, code, name string, limit int) ([]StockNewsItem, error) {
	keyword := normalizeStockCode(code)
	if keyword == "" {
		keyword = strings.TrimSpace(name)
	}
	if limit <= 0 {
		limit = 10
	}
	paramObj := map[string]any{
		"uid":           "",
		"keyword":       keyword,
		"type":          []string{"cmsArticleWebOld"},
		"client":        "web",
		"clientType":    "web",
		"clientVersion": "curr",
		"param": map[string]any{
			"cmsArticleWebOld": map[string]any{
				"searchScope": "default",
				"sort":        "default",
				"pageIndex":   1,
				"pageSize":    limit,
				"preTag":      "",
				"postTag":     "",
			},
		},
	}
	paramBytes, err := json.Marshal(paramObj)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	q.Set("cb", "j")
	q.Set("param", string(paramBytes))
	raw, err := s.httpGet(ctx, s.endpoints.EastmoneySearchNewsURL+"?"+q.Encode(), map[string]string{
		"Referer": "https://so.eastmoney.com/",
	})
	if err != nil {
		return nil, err
	}
	var resp struct {
		Result *struct {
			Articles []struct {
				Code      string `json:"code"`
				Title     string `json:"title"`
				Content   string `json:"content"`
				Date      string `json:"date"`
				MediaName string `json:"mediaName"`
				URL       string `json:"url"`
			} `json:"cmsArticleWebOld"`
		} `json:"result"`
	}
	if err := json.Unmarshal(extractJSONObject(raw), &resp); err != nil {
		return nil, fmt.Errorf("解析个股新闻失败: %w", err)
	}
	out := []StockNewsItem{}
	if resp.Result == nil {
		return out, nil
	}
	for _, it := range resp.Result.Articles {
		title := cleanPlainText(it.Title)
		if title == "" {
			continue
		}
		summary := cleanPlainText(it.Content)
		if r := []rune(summary); len(r) > 160 {
			summary = string(r[:160]) + "…"
		}
		out = append(out, StockNewsItem{
			ID:      strings.TrimSpace(it.Code),
			Title:   title,
			Summary: summary,
			Date:    strings.TrimSpace(it.Date),
			Source:  strings.TrimSpace(it.MediaName),
			URL:     strings.TrimSpace(it.URL),
		})
	}
	return out, nil
}

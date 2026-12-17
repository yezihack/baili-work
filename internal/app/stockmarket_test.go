package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rs/zerolog"

	"github.com/yezihack/baili-work/internal/config"
	"github.com/yezihack/baili-work/internal/investledger"
	"github.com/yezihack/baili-work/internal/modules"
	"github.com/yezihack/baili-work/internal/stockmarket"
	"github.com/yezihack/baili-work/internal/store"
)

func TestStockMarketNilModuleDegradation(t *testing.T) {
	a := &App{cfg: config.Default(), log: zerolog.Nop()}

	if _, err := a.StockMarketList("", "", "", "", "", "", "code", false, 1, 20, true); err == nil {
		t.Fatal("ledger 为 nil 时 StockMarketList 应返回明确错误")
	}
	if _, err := a.StockMarketBarometer(false); err == nil {
		t.Fatal("stockMarket 为 nil 时 StockMarketBarometer 应返回明确错误")
	}
	if _, err := a.StockMarketSectors(false); err == nil {
		t.Fatal("stockMarket 为 nil 时 StockMarketSectors 应返回明确错误")
	}
	if _, err := a.StockMarketSectorStocks("industry", "new_bdth", "半导体", 20); err == nil {
		t.Fatal("stockMarket 为 nil 时 StockMarketSectorStocks 应返回明确错误")
	}
	if _, err := a.StockMarketNews("all", false, false); err == nil {
		t.Fatal("stockMarket 为 nil 时 StockMarketNews 应返回明确错误")
	}
	if _, err := a.StockMarketAnalyzeDailyPolicy(); err == nil {
		t.Fatal("stockMarket 为 nil 时 StockMarketAnalyzeDailyPolicy 应返回明确错误")
	}
	if _, err := a.StockMarketAnalyzeNewsItem("em_1"); err == nil {
		t.Fatal("stockMarket 为 nil 时 StockMarketAnalyzeNewsItem 应返回明确错误")
	}
	if _, err := a.StockMarketPolicyDigests(10); err == nil {
		t.Fatal("stockMarket 为 nil 时 StockMarketPolicyDigests 应返回明确错误")
	}
	if err := a.StockMarketDeletePolicyDigest(1); err == nil {
		t.Fatal("stockMarket 为 nil 时 StockMarketDeletePolicyDigest 应返回明确错误")
	}
	if _, err := a.StockMarketDeepProfile("600519", "day", false); err == nil {
		t.Fatal("stockMarket 为 nil 时 StockMarketDeepProfile 应返回明确错误")
	}
	if _, err := a.StockMarketRunAIAnalysis("600519", "quick", ""); err == nil {
		t.Fatal("stockMarket 为 nil 时 StockMarketRunAIAnalysis 应返回明确错误")
	}
	if _, err := a.StockMarketListAIAnalyses("600519", 10); err == nil {
		t.Fatal("stockMarket 为 nil 时 StockMarketListAIAnalyses 应返回明确错误")
	}
	if _, err := a.StockMarketGetAIAnalysis(1); err == nil {
		t.Fatal("stockMarket 为 nil 时 StockMarketGetAIAnalysis 应返回明确错误")
	}
	if _, err := a.StockMarketFollowupAI(1, "若跌破均线怎么办"); err == nil {
		t.Fatal("stockMarket 为 nil 时 StockMarketFollowupAI 应返回明确错误")
	}
	if err := a.StockMarketDeleteAIAnalysis(1); err == nil {
		t.Fatal("stockMarket 为 nil 时 StockMarketDeleteAIAnalysis 应返回明确错误")
	}
}

func TestStockAITimeoutAndCleanProgressCode(t *testing.T) {
	cfg := config.Default()
	cfg.AI.TimeoutSec = 30
	a := &App{cfg: cfg, log: zerolog.Nop()}

	if got := a.stockAITimeout("quick"); got != 30*time.Second {
		t.Fatalf("quick 模式应使用 aiTimeout(30s)，实际 %v", got)
	}
	if got := a.stockAITimeout("debate"); got != 3*time.Minute {
		t.Fatalf("debate 模式 30s*3 < 3m 时应保底 3m，实际 %v", got)
	}

	cfg.AI.TimeoutSec = 90
	if got := a.stockAITimeout(" DEBATE "); got != 270*time.Second {
		t.Fatalf("debate 模式 90s*3 应返回 270s，实际 %v", got)
	}

	cases := map[string]string{
		"600519":   "600519",
		" 600519 ": "600519",
		"sh600519": "600519",
		"SZ300750": "300750",
		"bj830001": "830001",
	}
	for in, want := range cases {
		if got := cleanStockProgressCode(in); got != want {
			t.Errorf("cleanStockProgressCode(%q) = %q, want %q", in, got, want)
		}
	}
}

func newMockStockUpstream(t *testing.T) (*httptest.Server, stockmarket.Endpoints) {
	t.Helper()
	mux := http.NewServeMux()

	mux.HandleFunc("/qt", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.RawQuery
		if strings.Contains(q, "sh600519") {
			// 腾讯个股行情 ~ 分隔字段
			fields := make([]string, 50)
			fields[0] = "1"
			fields[1] = "贵州茅台"
			fields[2] = "600519"
			fields[3] = "1586.40"
			fields[4] = "1560.00"
			fields[5] = "1565.00"
			fields[6] = "40650"
			fields[30] = "20261216150000"
			fields[31] = "26.40"
			fields[32] = "1.69"
			fields[33] = "1592.00"
			fields[34] = "1562.00"
			fields[37] = "645000"
			fields[38] = "0.32"
			fields[39] = "22.8"
			fields[43] = "1.92"
			fields[44] = "19928.0"
			fields[45] = "19928.0"
			fields[46] = "8.6"
			fields[47] = "1716.00"
			fields[48] = "1404.00"
			fields[49] = "1.15"
			fmt.Fprintf(w, `v_sh600519="%s";`, strings.Join(fields, "~"))
			return
		}
		fmt.Fprint(w,
			`v_sh000001="1~上证指数~000001~3384.62~3352.44~3360.00~100~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~20261216150000~32.18~0.96~3390.00~3350.00~0~0~61240000~0~0~0~0~0~1.18~0~0~0~0~0~0";`+"\n"+
				`v_sz399001="51~深证成指~399001~10726.45~10569.63~10600.00~100~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~20261216150000~156.82~1.48~10750.00~10580.00~0~0~86880000~0~0~0~0~0~1.62~0~0~0~0~0~0";`+"\n"+
				`v_r_hkHSI="100~恒生指数~HSI~22845.30~22532.70~22600.00~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~2026/12/16 15:00:00~312.60~1.39~22900.00~22550.00";`,
		)
	})

	mux.HandleFunc("/sina-global", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `var hq_str_hf_CHA50CFD="13562.0,0,13500.0,13560.0,13600.0,13480.0,15:00:00,13433.5,13500.0,0,0,0,2026-12-16,富时中国A50";`)
	})

	mux.HandleFunc("/zt", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"data":{"tc":42,"qdate":20261216,"pool":[{"c":"002050","n":"三花智控","p":31880,"zdp":9.99,"amount":6210000000,"hs":5.42,"fund":482000000,"fbt":93418,"zbc":0,"lbc":3,"hybk":"通用设备"}]}}`)
	})
	mux.HandleFunc("/zb", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"data":{"tc":10,"pool":[]}}`)
	})
	mux.HandleFunc("/dt", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"data":{"tc":3,"pool":[]}}`)
	})
	mux.HandleFunc("/fflow", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"data":{"klines":["2026-12-16,2850000000,-1200000000,-1650000000,1150000000,1700000000,4.5"]}}`)
	})
	mux.HandleFunc("/sina-hy", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `var S_Finance_bankuai_sinaindustry = {"new_njhy":"new_njhy,酿酒行业,38,120.5,1.2,1.68,1000000,29400000000,sh600519,1.68,1586.4,26.4,贵州茅台"};`)
	})
	mux.HandleFunc("/sina-gn", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `var S_Finance_bankuai_class = {"gn_aisl":"gn_aisl,AI算力,148,45.2,1.8,4.52,2000000,132000000000,sz300308,6.18,146.2,8.5,中际旭创"};`)
	})
	mux.HandleFunc("/sina-secflow", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `[{"category":"new_njhy","name":"酿酒行业","turnover":"114","netamount":"560000000","ratioamount":"0.019","ts_symbol":"sh600519","ts_name":"贵州茅台","ts_changeratio":"0.0168"}]`)
	})
	mux.HandleFunc("/sina-node", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `[{"symbol":"sh600519","code":"600519","name":"贵州茅台","trade":"1586.40","changepercent":1.68,"amount":6450000000,"turnoverratio":0.32,"per":22.8,"pb":8.6,"mktcap":199280000}]`)
	})
	mux.HandleFunc("/sina-news", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"result":{"status":{"code":0},"data":{"feed":{"list":[{"id":1001,"create_time":"2026-12-16 14:30:00","rich_text":"【央行发布货币政策支持科技创新】央行表示继续实施适度宽松的货币政策，重点支持半导体与算力产业。","docurl":"https://finance.sina.com.cn/1001","tag":[{"name":"焦点"}]}]}}}}`)
	})
	mux.HandleFunc("/em-news", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"code":"1","data":{"fastNewsList":[{"code":"20261216001","title":"贵州茅台发布年度经营数据公告","summary":"公司预计全年营收稳健增长。","showTime":"2026-12-16 14:25:00","titleColor":3,"stockList":["1.600519"]}]}}`)
	})
	mux.HandleFunc("/kline", func(w http.ResponseWriter, r *http.Request) {
		var lines []string
		base := 1500.0
		for i := 0; i < 40; i++ {
			day := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, i).Format("2006-01-02")
			c := base + float64(i)*2.0
			lines = append(lines, fmt.Sprintf("%s,%.2f,%.2f,%.2f,%.2f,35000,5500000000,1.5,0.5,7.5,0.35", day, c-5, c, c+8, c-8))
		}
		payload, _ := json.Marshal(map[string]any{
			"data": map[string]any{"klines": lines},
		})
		_, _ = w.Write(payload)
	})
	mux.HandleFunc("/datacenter", func(w http.ResponseWriter, r *http.Request) {
		rep := r.URL.Query().Get("reportName")
		switch rep {
		case "RPT_VALUEANALYSIS_DET":
			if r.URL.Query().Get("pageNumber") != "1" {
				fmt.Fprint(w, `{"result":{"pages":1,"data":[]}}`)
				return
			}
			fmt.Fprint(w, `{"result":{"pages":1,"data":[{"SECURITY_CODE":"600519","TRADE_DATE":"2026-12-16 00:00:00","PE_TTM":22.8,"PB_MRQ":8.6,"TOTAL_MARKET_CAP":1992800000000},{"SECURITY_CODE":"600519","TRADE_DATE":"2026-12-15 00:00:00","PE_TTM":25.0,"PB_MRQ":9.2,"TOTAL_MARKET_CAP":2050000000000},{"SECURITY_CODE":"600519","TRADE_DATE":"2026-12-14 00:00:00","PE_TTM":20.0,"PB_MRQ":7.8,"TOTAL_MARKET_CAP":1900000000000}]}}`)
		case "RPT_F10_FINANCE_MAINFINADATA":
			fmt.Fprint(w, `{"result":{"data":[{"REPORT_DATE":"2026-09-30 00:00:00","REPORT_DATE_NAME":"2026三季报","REPORT_TYPE":"三季报","TOTALOPERATEREVE":120000000000,"TOTALOPERATEREVETZ":12.5,"PARENTNETPROFIT":60000000000,"PARENTNETPROFITTZ":13.2,"KCFJCXSYJLR":59500000000,"KCFJCXSYJLRTZ":13.0,"ROEJQ":26.4,"ROIC":24.1,"XSMLL":91.5,"XSJLL":50.0,"ZCFZL":18.2,"LD":4.5,"EPSJB":47.8,"BPS":184.2,"MGJYXJJE":49.2,"NCO_NETPROFIT":1.03}]}}`)
		case "RPT_F10_CORETHEME_BOARDTYPE":
			fmt.Fprint(w, `{"result":{"data":[{"BOARD_NAME":"白酒概念","IS_PRECISE":"1","BOARD_RANK":1},{"BOARD_NAME":"MSCI中国","IS_PRECISE":"1","BOARD_RANK":2}]}}`)
		default:
			fmt.Fprint(w, `{"result":{"data":[]}}`)
		}
	})
	mux.HandleFunc("/notice", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"data":{"list":[{"art_code":"AN001","title":"贵州茅台关于中期分红实施公告","notice_date":"2026-12-15 00:00:00","columns":[{"column_name":"分红公告"}]}]}}`)
	})
	mux.HandleFunc("/search-news", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `cb({"result":{"cmsArticleWebOld":[{"code":"N001","title":"茅台渠道库存保持健康","content":"渠道调研显示终端动销平稳。","date":"2026-12-16 10:00:00","mediaName":"财经媒体","url":"https://finance.eastmoney.com/n001"}]}})`)
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	ep := stockmarket.Endpoints{
		TencentQuoteURL:        srv.URL + "/qt?q=",
		SinaGlobalURL:          srv.URL + "/sina-global?list=",
		EastmoneyUListURL:      srv.URL + "/ulist",
		EastmoneyKLineURL:      srv.URL + "/kline",
		TencentKLineURL:        srv.URL + "/tkline",
		EastmoneyZTPoolURL:     srv.URL + "/zt",
		EastmoneyZBPoolURL:     srv.URL + "/zb",
		EastmoneyDTPoolURL:     srv.URL + "/dt",
		EastmoneyFFlowURL:      srv.URL + "/fflow",
		SinaIndustryURL:        srv.URL + "/sina-hy",
		SinaConceptURL:         srv.URL + "/sina-gn",
		SinaSectorFlowURL:      srv.URL + "/sina-secflow",
		SinaNodeStocksURL:      srv.URL + "/sina-node",
		SinaStockFlowURL:       srv.URL + "/sina-sflow",
		EastmoneyDatacenterURL: srv.URL + "/datacenter",
		SinaLiveNewsURL:        srv.URL + "/sina-news",
		EastmoneyFastNewsURL:   srv.URL + "/em-news",
		EastmoneyNoticeURL:     srv.URL + "/notice",
		EastmoneySearchNewsURL: srv.URL + "/search-news",
	}
	return srv, ep
}

func TestStockMarketWiringAndDelegation(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "stock-test.db"), nil)
	if err != nil {
		t.Fatalf("打开测试工作台库失败: %v", err)
	}
	defer func() { _ = st.Close() }()

	ledgerSvc, err := investledger.NewWithDB(st.DB())
	if err != nil {
		t.Fatalf("初始化投资管理服务失败: %v", err)
	}
	_, ep := newMockStockUpstream(t)
	smSvc, err := stockmarket.NewWithDB(
		st.DB(),
		stockmarket.WithEndpoints(ep),
		stockmarket.WithNow(func() time.Time {
			return time.Date(2026, 12, 16, 14, 30, 0, 0, time.FixedZone("CST", 8*3600))
		}),
	)
	if err != nil {
		t.Fatalf("初始化股票情报服务失败: %v", err)
	}

	// 验证通过 app.New + WithStockMarket 装配，nil Option 不崩溃
	cfg := config.Default()
	a := New(
		cfg, zerolog.Nop(), nil, nil, nil, nil, nil, nil,
		st, nil, nil, nil, nil, nil, nil, ledgerSvc, nil, nil, nil,
		modules.Default(),
		nil,
		WithStockMarket(smSvc),
	)
	if a.stockMarket != smSvc {
		t.Fatal("WithStockMarket 应正确将 stockmarket.Service 注入 App")
	}

	// 写入 1 只活跃股 + 1 只退市空壳 + 1 笔持仓，验证 StockMarketList hideInactive 与 InPortfolio
	_, err = st.DB().Exec(`INSERT INTO invest_stock_master
		(code, name, exchange, board, secid, price, change_pct, fetched_at, industry, market_cap, pe, pb, amount, turnover, listed_at)
		VALUES
		('600519', '贵州茅台', 'sh', 'sh-main', '1.600519', 1586.4, 1.68, 1765866600, '酿酒行业', 1992800000000, 22.8, 8.6, 6450000000, 0.32, 20010827),
		('600001', '邯郸钢铁', 'sh', 'sh-main', '1.600001', 0, 0, 1765866600, '', 0, 0, 0, 0, 0, 19980122)`)
	if err != nil {
		t.Fatalf("预置 invest_stock_master 失败: %v", err)
	}
	if _, err := ledgerSvc.Create(investledger.HoldingInput{
		Name: "贵州茅台", Code: "600519", AssetType: "stock", Platform: "券商",
		BuyDate: "2026-12-01", Principal: 158640, Shares: 100, CurrentBalance: 158640, Nav: 1586.4,
	}); err != nil {
		t.Fatalf("预置持仓失败: %v", err)
	}

	activeOnly, err := a.StockMarketList("", "", "", "", "", "", "amount-desc", false, 1, 20, true)
	if err != nil {
		t.Fatalf("StockMarketList(hideInactive=true) 失败: %v", err)
	}
	if activeOnly.Total != 1 || len(activeOnly.Rows) != 1 || activeOnly.Rows[0].Code != "600519" {
		t.Fatalf("hideInactive=true 应过滤退市股，实际: total=%d rows=%+v", activeOnly.Total, activeOnly.Rows)
	}
	if !activeOnly.Rows[0].InPortfolio {
		t.Fatal("已持仓股票 InPortfolio 应为 true")
	}

	withInactive, err := a.StockMarketList("", "", "", "", "", "", "code", false, 1, 20, false)
	if err != nil {
		t.Fatalf("StockMarketList(hideInactive=false) 失败: %v", err)
	}
	if withInactive.Total != 2 {
		t.Fatalf("hideInactive=false 应返回全部 2 只，实际 %d", withInactive.Total)
	}

	// 验证晴雨表、板块、板块成分股、快讯、深度画像代理调用
	baro, err := a.StockMarketBarometer(true)
	if err != nil {
		t.Fatalf("StockMarketBarometer 失败: %v", err)
	}
	if len(baro.Indices) == 0 || baro.Breadth.LimitUpCount != 42 {
		t.Fatalf("晴雨表聚合异常: indices=%d zt=%d", len(baro.Indices), baro.Breadth.LimitUpCount)
	}

	sectors, err := a.StockMarketSectors(true)
	if err != nil {
		t.Fatalf("StockMarketSectors 失败: %v", err)
	}
	if len(sectors.Industries) == 0 || len(sectors.Concepts) == 0 {
		t.Fatalf("板块数据为空: industries=%d concepts=%d", len(sectors.Industries), len(sectors.Concepts))
	}

	secStocks, err := a.StockMarketSectorStocks("industry", "new_njhy", "酿酒行业", 10)
	if err != nil || len(secStocks) == 0 {
		t.Fatalf("StockMarketSectorStocks 失败: err=%v len=%d", err, len(secStocks))
	}

	news, err := a.StockMarketNews("all", false, true)
	if err != nil || len(news.Items) < 2 {
		t.Fatalf("StockMarketNews 失败: err=%v len=%d", err, len(news.Items))
	}

	profile, err := a.StockMarketDeepProfile("600519", "day", true)
	if err != nil {
		t.Fatalf("StockMarketDeepProfile 失败: %v", err)
	}
	if profile.Code != "600519" || !profile.InPortfolio || len(profile.KLine) == 0 || len(profile.Financials) == 0 {
		t.Fatalf("个股研究台数据不完整: %+v", profile.Quote)
	}

	// AI 未启用时，4 个 AI 入口均应明确报错
	if _, err := a.StockMarketAnalyzeDailyPolicy(); err == nil {
		t.Fatal("AI 未启用时 StockMarketAnalyzeDailyPolicy 应报错")
	}
	if _, err := a.StockMarketAnalyzeNewsItem(news.Items[0].ID); err == nil {
		t.Fatal("AI 未启用时 StockMarketAnalyzeNewsItem 应报错")
	}
	if _, err := a.StockMarketRunAIAnalysis("600519", "quick", ""); err == nil {
		t.Fatal("AI 未启用时 StockMarketRunAIAnalysis 应报错")
	}
	if _, err := a.StockMarketFollowupAI(1, "追问"); err == nil {
		t.Fatal("AI 未启用时 StockMarketFollowupAI 应报错")
	}

	// 接入本地 OpenAI 兼容 Mock 服务，完整验证政策复盘 + 单条快讯拆解 + 多空辩论 AI 研报 + 追问 + 删除
	var aiCalls atomic.Int32
	aiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := aiCalls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		var reply string
		switch {
		case n <= 2:
			reply = "```policy-json\n[{\"event\":\"货币政策支持科技\",\"direction\":\"bullish\",\"sector\":\"半导体\",\"logic\":\"流动性改善\",\"stocks\":[{\"code\":\"600519\",\"name\":\"贵州茅台\"}],\"sustainability\":\"中期催化\"}]\n```\n\n## 今日复盘\n[事实] 盘面偏暖，关注主线延续。\n\n> 免责声明：仅作投研参考，不构成投资建议。"
		default:
			reply = "```decision-json\n{\"score\":78,\"rating\":\"偏多观察\",\"trend\":\"多头排列\",\"valuationLevel\":\"适中\",\"riskLevel\":\"中\",\"supportLevels\":[1520],\"resistanceLevels\":[1650],\"oneLineThesis\":\"基本面稳健，估值合理。\",\"catalysts\":[\"分红稳定\"],\"risks\":[\"需求波动\"]}\n```\n\n### 【1 核心事实与数据校验】\n- [事实] 现价 1586.40 元。\n\n> 免责声明：仅作投研参考，不构成投资建议。"
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"model": "mock-gpt",
			"choices": []map[string]any{
				{"message": map[string]any{"role": "assistant", "content": reply}},
			},
		})
	}))
	defer aiSrv.Close()

	aiSettingsJSON, _ := json.Marshal(aiSettingsStored{
		Enabled:    true,
		TimeoutSec: 30,
		Candidates: []aiCandidateStored{{
			Name:     "mock",
			Protocol: "openai",
			BaseURL:  aiSrv.URL + "/v1",
			Model:    "mock-gpt",
		}},
	})
	if err := st.PutSetting(store.SettingAI, string(aiSettingsJSON)); err != nil {
		t.Fatalf("写入 AI 设置失败: %v", err)
	}
	if err := st.PutSecret(store.SecretAIKeys, `["mock-key"]`); err != nil {
		t.Fatalf("写入 AI 密钥失败: %v", err)
	}

	dailyDigest, err := a.StockMarketAnalyzeDailyPolicy()
	if err != nil {
		t.Fatalf("StockMarketAnalyzeDailyPolicy 失败: %v", err)
	}
	if dailyDigest.ID <= 0 || len(dailyDigest.Impacts) == 0 {
		t.Fatalf("今日政策复盘结果异常: %+v", dailyDigest)
	}

	itemDigest, err := a.StockMarketAnalyzeNewsItem(news.Items[0].ID)
	if err != nil {
		t.Fatalf("StockMarketAnalyzeNewsItem 失败: %v", err)
	}
	if itemDigest.ID <= 0 || itemDigest.Kind != "single_news" {
		t.Fatalf("单条快讯解读结果异常: %+v", itemDigest)
	}

	digests, err := a.StockMarketPolicyDigests(10)
	if err != nil || len(digests) != 2 {
		t.Fatalf("StockMarketPolicyDigests 应返回 2 条，实际 len=%d err=%v", len(digests), err)
	}
	if err := a.StockMarketDeletePolicyDigest(itemDigest.ID); err != nil {
		t.Fatalf("StockMarketDeletePolicyDigest 失败: %v", err)
	}

	// debate 模式测试（a.ctx == nil 时进度回调应安全跳过不 panic）
	analysis, err := a.StockMarketRunAIAnalysis("sh600519", "debate", "重点评估历史估值分位")
	if err != nil {
		t.Fatalf("StockMarketRunAIAnalysis(debate) 失败: %v", err)
	}
	if analysis.ID <= 0 || analysis.Mode != "debate" || analysis.Decision.Score != 78 || analysis.DebateLog == "" {
		t.Fatalf("多空辩论分析结果异常: id=%d mode=%s score=%d debateLogLen=%d",
			analysis.ID, analysis.Mode, analysis.Decision.Score, len(analysis.DebateLog))
	}

	listByCode, err := a.StockMarketListAIAnalyses("600519", 10)
	if err != nil || len(listByCode) != 1 {
		t.Fatalf("StockMarketListAIAnalyses(600519) 应返回 1 条，实际 len=%d err=%v", len(listByCode), err)
	}
	listAll, err := a.StockMarketListAIAnalyses("", 10)
	if err != nil || len(listAll) != 1 {
		t.Fatalf("StockMarketListAIAnalyses('') 应返回 1 条，实际 len=%d err=%v", len(listAll), err)
	}

	followup, err := a.StockMarketFollowupAI(analysis.ID, "若跌破 1520 支撑位如何应对？")
	if err != nil {
		t.Fatalf("StockMarketFollowupAI 失败: %v", err)
	}
	if followup.ID <= 0 || followup.Role != "assistant" {
		t.Fatalf("追问返回异常: %+v", followup)
	}

	detail, err := a.StockMarketGetAIAnalysis(analysis.ID)
	if err != nil {
		t.Fatalf("StockMarketGetAIAnalysis 失败: %v", err)
	}
	if len(detail.Followups) != 2 {
		t.Fatalf("追问历史应包含 user + assistant 共 2 条，实际 %d", len(detail.Followups))
	}

	if err := a.StockMarketDeleteAIAnalysis(analysis.ID); err != nil {
		t.Fatalf("StockMarketDeleteAIAnalysis 失败: %v", err)
	}
	afterDel, err := a.StockMarketListAIAnalyses("", 10)
	if err != nil || len(afterDel) != 0 {
		t.Fatalf("删除后应剩 0 条记录，实际 len=%d err=%v", len(afterDel), err)
	}
}

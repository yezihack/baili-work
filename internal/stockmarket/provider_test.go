package stockmarket

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/text/encoding/simplifiedchinese"
	_ "modernc.org/sqlite"

	"github.com/yezihack/baili-work/internal/investledger"
)

func toGBK(t *testing.T, s string) []byte {
	t.Helper()
	b, err := simplifiedchinese.GBK.NewEncoder().Bytes([]byte(s))
	if err != nil {
		t.Fatalf("GBK 编码失败: %v", err)
	}
	return b
}

func openTestDBWithLedger(t *testing.T) (*sql.DB, *investledger.Service) {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "stockmarket.db"))
	if err != nil {
		t.Fatalf("打开测试库失败: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ledger, err := investledger.NewWithDB(db)
	if err != nil {
		t.Fatalf("初始化 investledger 失败: %v", err)
	}
	return db, ledger
}

func seedMasterRow(t *testing.T, db *sql.DB, code, name, industry string, price, changePct, capVal, pe, pb, amount float64) {
	t.Helper()
	_, err := db.Exec(
		`INSERT OR REPLACE INTO invest_stock_master(code, name, exchange, board, secid, price, change_pct, fetched_at, industry, market_cap, pe, pb, amount, turnover, listed_at)
		 VALUES(?, ?, 'sh', 'sh-main', ?, ?, ?, ?, ?, ?, ?, ?, ?, 1.2, 20010827)`,
		code, name, "1."+code, price, changePct, time.Now().Unix(), industry, capVal, pe, pb, amount,
	)
	if err != nil {
		t.Fatalf("写入测试主表失败: %v", err)
	}
}

func TestIndicesPrimaryGBKAndEastmoneyFallback(t *testing.T) {
	db, _ := openTestDBWithLedger(t)
	failTencent := false

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/qq"):
			if failTencent {
				w.WriteHeader(http.StatusBadGateway)
				return
			}
			txt := strings.Join([]string{
				`v_sh000001="1~上证指数~000001~3622.14~3627.56~3608.43~413067795~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~20261216150000~-5.42~-0.15~3638.81~3606.47~3622.14/413067795/662028251960~413067795~66202825~0.85~16.47~~0~0~0.89";`,
				`v_sz399001="51~深证成指~399001~10806.19~10771.87~10694.15~100~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~20261216150000~34.32~0.32~10909.47~10680.82~10806.19/100/739711415474~100~73971141~1.2~22~~0~0~2.12";`,
				`v_sz399006="51~创业板指~399006~2250.50~2230.00~2240.00~100~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~20261216150000~20.50~0.92~2260.00~2220.00~2250.5/100/310000000000~100~31000000~2.1~30~~0~0~1.80";`,
				`v_sh000688="1~科创50~000688~990.10~985.00~986.00~100~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~20261216150000~5.10~0.52~995.00~980.00~990.1/100/80000000000~100~8000000~1.5~45~~0~0~1.52";`,
				`v_r_hkHSI="100~恒生指数~HSI~21956.81~22126.36~21807.98~100~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~2026/12/16 16:08:00~-169.55~-0.77~22004.60~21714.37~21956.81~100~100~0~0~~0~0~1.31";`,
				`v_usIXIC="200~纳斯达克~.IXIC~23185.03~23106.43~23349.53~100~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~2026-12-16 10:42:19~78.60~0.34~23365.80~23183.49~USD~100~100~~~~~~0.79";`,
			}, "\n")
			_, _ = w.Write(toGBK(t, txt))
		case strings.HasPrefix(r.URL.Path, "/sina"):
			if r.Header.Get("Referer") == "" {
				t.Errorf("新浪全球风向标请求应携带 Referer")
			}
			txt := strings.Join([]string{
				`var hq_str_hf_CHA50CFD="12640.000,,12640.000,12641.000,12677.000,12640.000,23:42:14,12662.000,12660.000,929313,46,30,2026-12-16,富时中国A50期货,28451";`,
				`var hq_str_fx_susdcnh="23:42:07,6.715600,6.715900,6.705500,201,6.705100,6.722400,6.702300,6.715600,离岸人民币,0.150000,0.010100,0.002998,,6.995700,6.642700,,2026-12-16";`,
			}, "\n")
			_, _ = w.Write(toGBK(t, txt))
		case strings.HasPrefix(r.URL.Path, "/ulist"):
			_, _ = w.Write([]byte(`{"data":{"diff":[{"f2":3622.14,"f3":-0.15,"f4":-5.42,"f6":662028251960,"f12":"000001","f14":"上证指数","f15":3638.81,"f16":3606.47,"f18":3627.56},{"f2":10806.19,"f3":0.32,"f4":34.32,"f6":739711415474,"f12":"399001","f14":"深证成指","f15":10909.47,"f16":10680.82,"f18":10771.87}]}}`))
		}
	}))
	defer srv.Close()

	svc, err := NewWithDB(db, WithEndpoints(Endpoints{
		TencentQuoteURL:   srv.URL + "/qq?q=",
		SinaGlobalURL:     srv.URL + "/sina?list=",
		EastmoneyUListURL: srv.URL + "/ulist",
	}))
	if err != nil {
		t.Fatalf("NewWithDB 失败: %v", err)
	}

	// 1. 主源 GBK 正常解析
	cn, global, sources, warnings := svc.fetchIndices(context.Background())
	if len(cn) != 4 || cn[0].Name != "上证指数" || cn[0].Amount != 662028251960 {
		t.Fatalf("A 股指数主源解析失败: %+v warnings=%v", cn, warnings)
	}
	if len(global) != 4 {
		t.Fatalf("全球风向标应包含港美+新浪共 4 项，实际 %+v", global)
	}
	if len(sources) < 2 {
		t.Fatalf("期望记录双源来源: %v", sources)
	}

	// 2. 腾讯主源故障 -> 自动降级东财 ulist
	failTencent = true
	cnFB, _, sourcesFB, warnFB := svc.fetchIndices(context.Background())
	if len(cnFB) != 2 || cnFB[0].Code != "000001" {
		t.Fatalf("东财备源降级失败: %+v", cnFB)
	}
	if len(warnFB) == 0 || !strings.Contains(strings.Join(sourcesFB, ","), "eastmoney-ulist") {
		t.Fatalf("降级后应记录 warning 与备源: sources=%v warnings=%v", sourcesFB, warnFB)
	}
}

func TestLimitPoolWalkBackAndKLineAndFlowFallbacks(t *testing.T) {
	db, _ := openTestDBWithLedger(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/zt":
			// 20261219（周六）返回空，回溯到 20261218 返回数据
			if r.URL.Query().Get("date") == "20261218" {
				_, _ = w.Write([]byte(`{"rc":0,"data":{"tc":35,"qdate":20261218,"pool":[{"c":"600376","n":"首开股份","p":3170,"zdp":10.07,"amount":154825168,"hs":1.89,"lbc":3,"fbt":92501,"fund":92959628,"zbc":0,"hybk":"房地产"},{"c":"002045","n":"国光电器","p":11130,"zdp":9.98,"amount":306612896,"hs":4.90,"lbc":1,"fbt":93000,"fund":235337305,"zbc":1,"hybk":"消费电子"}]}}`))
				return
			}
			_, _ = w.Write([]byte(`{"rc":102,"data":null}`))
		case "/zb":
			_, _ = w.Write([]byte(`{"rc":0,"data":{"tc":15,"qdate":20261218,"pool":[]}}`))
		case "/dt":
			_, _ = w.Write([]byte(`{"rc":0,"data":{"tc":4,"qdate":20261218,"pool":[]}}`))
		case "/em_kline":
			w.WriteHeader(http.StatusInternalServerError)
		case "/qq_kline":
			_, _ = w.Write([]byte(`{"code":0,"data":{"sh600519":{"qfqday":[["2026-12-15","1500","1520","1530","1490","30000"],["2026-12-16","1520","1535.2","1540","1510","28000"]]}}}`))
		case "/em_fflow":
			w.WriteHeader(http.StatusInternalServerError)
		case "/sina_flow":
			_, _ = w.Write([]byte(`[{"opendate":"2026-12-16","r0_net":"-256000000","r0_ratio":"-0.062"},{"opendate":"2026-12-15","r0_net":"180000000","r0_ratio":"0.033"}]`))
		}
	}))
	defer srv.Close()

	sat := time.Date(2026, 12, 19, 10, 0, 0, 0, shanghaiLoc)
	svc, err := NewWithDB(db,
		WithNow(func() time.Time { return sat }),
		WithEndpoints(Endpoints{
			EastmoneyZTPoolURL: srv.URL + "/zt",
			EastmoneyZBPoolURL: srv.URL + "/zb",
			EastmoneyDTPoolURL: srv.URL + "/dt",
			EastmoneyKLineURL:  srv.URL + "/em_kline",
			TencentKLineURL:    srv.URL + "/qq_kline",
			EastmoneyFFlowURL:  srv.URL + "/em_fflow",
			SinaStockFlowURL:   srv.URL + "/sina_flow",
		}),
	)
	if err != nil {
		t.Fatalf("NewWithDB 失败: %v", err)
	}

	// 1. 涨跌停池周末自动回溯
	pool, err := svc.fetchLimitPools(context.Background(), sat)
	if err != nil {
		t.Fatalf("涨停池回溯失败: %v", err)
	}
	if pool.PoolDate != "2026-12-18" || pool.ZTTotal != 35 || pool.ZBTotal != 15 || pool.DTTotal != 4 {
		t.Fatalf("涨跌停池统计不符: %+v", pool)
	}
	if len(pool.ZTStocks) != 2 || pool.ZTStocks[0].Code != "600376" || pool.ZTStocks[0].Price != 3.17 || pool.ZTStocks[0].FirstSealTime != "09:25:01" {
		t.Fatalf("涨停天梯解析/排序错误: %+v", pool.ZTStocks)
	}

	// 2. K 线主源 500 自动降级腾讯 qfqday
	bars, src, err := svc.fetchKLine(context.Background(), "600519", "day", 30)
	if err != nil || src != "tencent" || len(bars) != 2 {
		t.Fatalf("K 线降级腾讯失败: src=%s len=%d err=%v", src, len(bars), err)
	}
	if !almostEqual(bars[1].ChangePct, 1.0, 0.05) {
		t.Fatalf("腾讯 K 线自动计算的涨跌幅不符: %+v", bars[1])
	}

	// 3. 个股资金流主源 500 自动降级新浪并按日期升序
	flows, err := svc.fetchStockCapitalFlow(context.Background(), "600519", 20)
	if err != nil || len(flows) != 2 {
		t.Fatalf("资金流降级新浪失败: %+v err=%v", flows, err)
	}
	if flows[0].Date != "2026-12-15" || flows[1].Date != "2026-12-16" || !almostEqual(flows[1].MainRatio, -6.2, 0.05) {
		t.Fatalf("新浪资金流排序或比率解析错误: %+v", flows)
	}
}

func TestSectorsMergeAndNewsDedupeAndTagging(t *testing.T) {
	db, _ := openTestDBWithLedger(t)
	seedMasterRow(t, db, "600519", "贵州茅台", "白酒", 1514, -0.72, 19000e8, 23, 7, 42e8)
	seedMasterRow(t, db, "300750", "宁德时代", "电池", 201, 2.31, 8900e8, 24.6, 4.8, 78e8)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/sina_hy":
			js := `var S_Finance_bankuai_sinaindustry = {"new_dzqj":"new_dzqj,电子器件,80,15.4,0.12,1.85,1000,40000000000,sz000068,10.02,2.92,0.27,华控赛格","new_blhy":"new_blhy,玻璃行业,19,12.8,-0.10,-0.78,500,4120454982,sz300395,1.83,65.60,1.18,菲利华"}`
			_, _ = w.Write(toGBK(t, js))
		case "/sina_gn":
			js := `var S_Finance_bankuai_class = {"gn_hwqc":"gn_hwqc,华为汽车,97,20.8,0.17,2.40,1641621003,30077532324,sz003021,10.00,109.87,9.99,兆威机电"}`
			_, _ = w.Write(toGBK(t, js))
		case "/sina_bkzj":
			if r.URL.Query().Get("fenlei") == "0" {
				_, _ = w.Write([]byte(`[{"category":"new_dzqj","name":"电子器件","turnover":"244.63","netamount":"5744798100","ratioamount":"0.0658","ts_symbol":"sz000068","ts_name":"华控赛格","ts_changeratio":"0.1002"}]`))
				return
			}
			_, _ = w.Write([]byte(`[{"category":"gn_hwqc","name":"华为汽车","turnover":"310.00","netamount":"4423384699","ratioamount":"0.0470"}]`))
		case "/sina_news":
			_, _ = w.Write([]byte(`{"result":{"data":{"feed":{"list":[
				{"id":101,"rich_text":"【央行宣布下调存款准备金率0.25个百分点】释放长期流动性约5000亿元，支持半导体与算力科技企业融资。","create_time":"2026-12-16 14:30:00","top_value":1,"is_focus":1,"ext":"{\"docurl\":\"https://finance.sina.com.cn/101.shtml\",\"stocks\":[]}"},
				{"id":102,"rich_text":"宁德时代发布新一代固态电池产品，能量密度大幅提升。","create_time":"2026-12-16 14:25:00","top_value":0,"is_focus":0,"ext":""}
			]}}}}`))
		case "/em_news":
			if r.URL.Query().Get("fastColumn") == "102" {
				_, _ = w.Write([]byte(`{"data":{"fastNewsList":[
					{"code":"20261216001","title":"央行宣布下调存款准备金率0.25个百分点","summary":"央行宣布下调存款准备金率0.25个百分点，释放长期流动性约5000亿元。","showTime":"2026-12-16 14:30:05","titleColor":3,"stockList":[]},
					{"code":"20261216002","title":"贵州茅台实施中期分红320亿元","summary":"贵州茅台发布公告称每股派发现金红利25.6元。","showTime":"2026-12-16 14:20:00","titleColor":0,"stockList":["1.600519"]}
				]}}`))
				return
			}
			_, _ = w.Write([]byte(`{"data":{"fastNewsList":[]}}`))
		}
	}))
	defer srv.Close()

	svc, err := NewWithDB(db, WithEndpoints(Endpoints{
		SinaIndustryURL:      srv.URL + "/sina_hy",
		SinaConceptURL:       srv.URL + "/sina_gn",
		SinaSectorFlowURL:    srv.URL + "/sina_bkzj",
		SinaLiveNewsURL:      srv.URL + "/sina_news",
		EastmoneyFastNewsURL: srv.URL + "/em_news",
	}))
	if err != nil {
		t.Fatalf("NewWithDB 失败: %v", err)
	}

	// 1. 板块涨跌 + 资金流融合
	sec, err := svc.Sectors(context.Background(), true)
	if err != nil {
		t.Fatalf("Sectors 失败: %v", err)
	}
	if len(sec.Industries) != 2 || sec.Industries[0].Code != "new_dzqj" {
		t.Fatalf("行业板块应按涨幅降序: %+v", sec.Industries)
	}
	if sec.Industries[0].NetInflow != 5744798100 || !almostEqual(sec.Industries[0].Turnover, 2.45, 0.02) || !almostEqual(sec.Industries[0].NetInflowRatio, 6.58, 0.02) {
		t.Fatalf("资金流字段换算错误: %+v", sec.Industries[0])
	}
	if len(sec.Concepts) != 1 || sec.Concepts[0].LeadCode != "003021" {
		t.Fatalf("概念板块解析错误: %+v", sec.Concepts)
	}

	// 2. 7x24 快讯双源去重 + 规则分类 + 个股/板块匹配
	feed, err := svc.News(context.Background(), "", false, true)
	if err != nil {
		t.Fatalf("News 失败: %v", err)
	}
	if feed.Total != 3 {
		t.Fatalf("重复的央行降准快讯应去重为 3 条，实际 %d: %+v", feed.Total, feed.Items)
	}
	byCat := map[string]NewsItem{}
	for _, it := range feed.Items {
		byCat[it.Category] = it
	}
	policyItem, ok := byCat["policy"]
	if !ok || policyItem.Importance != "highlight" || len(policyItem.RelatedSectors) < 2 {
		t.Fatalf("政策快讯分类或板块匹配不符: %+v", policyItem)
	}

	// 筛选仅 policy
	onlyPolicy, err := svc.News(context.Background(), "policy", true, false)
	if err != nil || onlyPolicy.Total != 1 {
		t.Fatalf("按 policy + highlight 筛选失败: %+v err=%v", onlyPolicy, err)
	}

	// 验证股票匹配（字典命中 300750 + stockList 命中 600519）
	matchedCodes := map[string]bool{}
	for _, it := range feed.Items {
		for _, st := range it.RelatedStocks {
			matchedCodes[st.Code] = true
		}
	}
	if !matchedCodes["300750"] || !matchedCodes["600519"] {
		t.Fatalf("应匹配 300750 和 600519，实际匹配: %v", matchedCodes)
	}
}

func TestDeepProfileGracefulPartialDegradation(t *testing.T) {
	db, ledger := openTestDBWithLedger(t)
	seedMasterRow(t, db, "600519", "贵州茅台", "白酒", 1514, -0.72, 19000e8, 23, 7, 42e8)
	seedMasterRow(t, db, "000858", "五粮液", "白酒", 130, 0.5, 5000e8, 17, 4.2, 25e8)
	if _, err := ledger.Create(investledger.HoldingInput{
		Platform: "东方财富", Code: "600519", Name: "贵州茅台", AssetType: investledger.AssetTypeStock,
		BuyDate: "2026-12-01", Principal: 150000, CurrentBalance: 150000, Nav: 1500,
	}); err != nil {
		t.Fatalf("创建持仓失败: %v", err)
	}
	_ = ledger.StockWatchSet("600519", true)

	// 模拟部分源失败（datacenter 500、公告 500），但实时报价和 K 线成功 -> 研究台必须优雅降级不报错
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/qq":
			txt := `v_sh600519="1~贵州茅台~600519~1514.02~1525.00~1521.11~28209~12418~15790~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~20261216150000~-10.98~-0.72~1528.85~1503.88~1514.02/28209/4272482854~28209~427248~0.23~23.04~~1528.85~1503.88~1.64~18926.49~18926.49~6.98~1677.50~1372.50~0.81";`
			_, _ = w.Write(toGBK(t, txt))
		case "/em_kline":
			lines := make([]string, 0, 30)
			for i := 0; i < 30; i++ {
				p := 1480 + float64(i)*1.2
				lines = append(lines, fmt.Sprintf(`"2026-11-%02d,%.2f,%.2f,%.2f,%.2f,28000,4200000000,1.2,0.1,1.2,0.23"`, (i%28)+1, p-1, p, p+5, p-5))
			}
			_, _ = w.Write([]byte(`{"data":{"klines":[` + strings.Join(lines, ",") + `]}}`))
		default:
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer srv.Close()

	svc, err := NewWithDB(db, WithEndpoints(Endpoints{
		TencentQuoteURL:        srv.URL + "/qq?q=",
		EastmoneyKLineURL:      srv.URL + "/em_kline",
		TencentKLineURL:        srv.URL + "/fail",
		EastmoneyDatacenterURL: srv.URL + "/fail",
		EastmoneyFFlowURL:      srv.URL + "/fail",
		SinaStockFlowURL:       srv.URL + "/fail",
		EastmoneyNoticeURL:     srv.URL + "/fail",
		EastmoneySearchNewsURL: srv.URL + "/fail",
	}))
	if err != nil {
		t.Fatalf("NewWithDB 失败: %v", err)
	}

	prof, err := svc.DeepProfile(context.Background(), "600519", "day", true)
	if err != nil {
		t.Fatalf("单源失败应降级而非整体报错: %v", err)
	}
	if prof.Quote.Price != 1514.02 || !prof.InPortfolio || !prof.Watched || prof.HoldingID <= 0 {
		t.Fatalf("主盘口或持仓/关注联动信息缺失: %+v", prof)
	}
	if len(prof.KLine) != 30 || prof.Technical.MA20 <= 0 {
		t.Fatalf("K 线与技术指标应完整计算: klines=%d tech=%+v", len(prof.KLine), prof.Technical)
	}
	if prof.Valuation.IndustryPeerCount != 2 || prof.Valuation.IndustryPEMedian != 20 {
		t.Fatalf("同行业中位数应从本地主表算出 (23 和 17 的中位数为 20): %+v", prof.Valuation)
	}
	if len(prof.Warnings) == 0 {
		t.Fatalf("部分数据源 500 时应返回降级 warnings")
	}
}

// TestLiveSmoke 仅在显式设置 LIVE_STOCK_SMOKE=1 时执行，用于验证真实公网接口解析。
func TestLiveSmoke(t *testing.T) {
	if os.Getenv("LIVE_STOCK_SMOKE") != "1" {
		t.Skip("设置 LIVE_STOCK_SMOKE=1 后执行真实公网冒烟测试")
	}
	db, _ := openTestDBWithLedger(t)
	svc, err := NewWithDB(db)
	if err != nil {
		t.Fatalf("NewWithDB 失败: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()

	baro, err := svc.Barometer(ctx, true)
	if err != nil {
		t.Fatalf("Barometer 失败: %v", err)
	}
	t.Logf("Barometer: date=%s cn=%d global=%d zt=%d zb=%d dt=%d ladder=%d sent=%.1f(%s) amt=%.2fT flow=%.2f亿 ind=%d con=%d warn=%v",
		baro.TradeDate, len(baro.Indices), len(baro.GlobalIndices),
		baro.Breadth.LimitUpCount, baro.Breadth.BrokenBoardCount, baro.Breadth.LimitDownCount,
		len(baro.LimitUpLadder), baro.Sentiment.Score, baro.Sentiment.Level,
		baro.Breadth.TotalAmount/1e12, baro.Breadth.MainNetInflow/1e8,
		len(baro.LeadIndustries), len(baro.LeadConcepts), baro.Warnings)
	if len(baro.Indices) < 4 || len(baro.GlobalIndices) < 4 {
		t.Fatalf("指数数量不足: cn=%d global=%d", len(baro.Indices), len(baro.GlobalIndices))
	}

	sec, err := svc.Sectors(ctx, false)
	if err != nil || len(sec.Industries) == 0 || len(sec.Concepts) == 0 {
		t.Fatalf("Sectors 失败: ind=%d con=%d err=%v", len(sec.Industries), len(sec.Concepts), err)
	}
	stocks, err := svc.SectorStocks(ctx, "industry", sec.Industries[0].Code, sec.Industries[0].Name, 10)
	if err != nil || len(stocks) == 0 {
		t.Fatalf("SectorStocks(%s) 失败: len=%d err=%v", sec.Industries[0].Code, len(stocks), err)
	}
	t.Logf("Sectors: ind=%d con=%d, sample=%s(%+.2f%% flow=%.2f亿) stocks=%d",
		len(sec.Industries), len(sec.Concepts), sec.Industries[0].Name, sec.Industries[0].ChangePct, sec.Industries[0].NetInflow/1e8, len(stocks))

	news, err := svc.News(ctx, "", false, true)
	if err != nil || news.Total == 0 {
		t.Fatalf("News 失败: total=%d err=%v", news.Total, err)
	}
	t.Logf("News: total=%d sources=%v sample=[%s]%s", news.Total, news.Sources, news.Items[0].Category, news.Items[0].Title)

	prof, err := svc.DeepProfile(ctx, "600519", "day", true)
	if err != nil {
		t.Fatalf("DeepProfile(600519) 失败: %v", err)
	}
	t.Logf("DeepProfile(600519): name=%s price=%.2f pe=%.2f pb=%.2f tags=%d klines=%d ma20=%.2f rsi=%.1f beta=%.2f val5yPE=%.1f%%(%s) fins=%d flows=%d notices=%d news=%d warn=%v",
		prof.Quote.Name, prof.Quote.Price, prof.Quote.PE, prof.Quote.PB,
		len(prof.Concepts), len(prof.KLine), prof.Technical.MA20, prof.Technical.RSI14, prof.Technical.Beta,
		prof.Valuation.PEPct5Y, prof.Valuation.Level, len(prof.Financials), len(prof.CapitalFlow),
		len(prof.Notices), len(prof.News), prof.Warnings)
	if prof.Quote.Price <= 0 || len(prof.KLine) < 60 || len(prof.Financials) == 0 || len(prof.CapitalFlow) == 0 || prof.Valuation.PEPct5Y < 0 {
		t.Fatalf("600519 深度研究台关键字段缺失: price=%.2f klines=%d fins=%d flows=%d pePct5y=%.1f",
			prof.Quote.Price, len(prof.KLine), len(prof.Financials), len(prof.CapitalFlow), prof.Valuation.PEPct5Y)
	}
}

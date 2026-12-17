package investledger

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type fakeMarketProvider struct {
	rows []StockRow
	err  error
}

func (f fakeMarketProvider) FetchMarket(_ context.Context) ([]StockRow, error) {
	return f.rows, f.err
}

func marketRows() []StockRow {
	return []StockRow{
		{Code: "600000", Name: "浦发银行", Exchange: "sh", Board: "sh-main", SecID: "1.600000", Price: 10.5, ChangePct: 1.2, Industry: "银行", MarketCap: 300e8, PE: 5, PB: 0.6, Amount: 1e8, Turnover: 0.5, ListedAt: 19991110},
		{Code: "688001", Name: "华兴源创", Exchange: "sh", Board: "star", SecID: "1.688001", Price: 30, ChangePct: -0.8, Industry: "半导体", MarketCap: 80e8, PE: 40, PB: 4, Amount: 2e8, Turnover: 1.2, ListedAt: 20190722},
		{Code: "000001", Name: "平安银行", Exchange: "sz", Board: "sz-main", SecID: "0.000001", Price: 12, ChangePct: 0.5, Industry: "银行", MarketCap: 2500e8, PE: 6, PB: 0.7, Amount: 3e8, Turnover: 0.8, ListedAt: 19910403},
		{Code: "300750", Name: "宁德时代", Exchange: "sz", Board: "chinext", SecID: "0.300750", Price: 200, ChangePct: 2.3, Industry: "电池", MarketCap: 9000e8, PE: 25, PB: 5, Amount: 8e8, Turnover: 1.1, ListedAt: 20180611},
		{Code: "920319", Name: "天广实", Exchange: "bj", Board: "bse", SecID: "0.920319", Price: 80, ChangePct: 44, Industry: "医药生物", MarketCap: 100e8, PE: 30, PB: 3, Amount: 0.5e8, Turnover: 2.4, ListedAt: 20230321},
	}
}

func TestStockMarketRefreshListAndPrefill(t *testing.T) {
	s := newTestService(t, time.Date(2026, 12, 3, 9, 0, 0, 0, time.Local))
	s.SetMarketProvider(fakeMarketProvider{rows: marketRows()})

	res, err := s.StockMarketRefresh(context.Background())
	if err != nil {
		t.Fatalf("刷新股票市场失败: %v", err)
	}
	if res.Total != 5 {
		t.Fatalf("期望 5 只股票，实际 %d", res.Total)
	}
	if res.FetchedAt != s.now().Unix() {
		t.Fatalf("抓取时间不符: %d", res.FetchedAt)
	}

	overview, err := s.StockMarketOverview()
	if err != nil {
		t.Fatalf("读取概览失败: %v", err)
	}
	if !overview.HasCache || overview.Total != 5 {
		t.Fatalf("缓存状态不符: %+v", overview)
	}
	if len(overview.Exchanges) != 3 || len(overview.Boards) != 5 {
		t.Fatalf("分类数量不符: exchanges=%d boards=%d", len(overview.Exchanges), len(overview.Boards))
	}
	for _, ex := range overview.Exchanges {
		switch ex.Key {
		case "sh":
			if ex.Count != 2 {
				t.Fatalf("上交所数量应为 2，实际 %d", ex.Count)
			}
		case "sz":
			if ex.Count != 2 {
				t.Fatalf("深交所数量应为 2，实际 %d", ex.Count)
			}
		case "bj":
			if ex.Count != 1 {
				t.Fatalf("北交所数量应为 1，实际 %d", ex.Count)
			}
		}
	}

	bj, err := s.StockMarketList("bj", "", "", "", "", "", "code", false, 1, 10, true)
	if err != nil || bj.Total != 1 || len(bj.Rows) != 1 || bj.Rows[0].Code != "920319" {
		t.Fatalf("北交所筛选失败: total=%d rows=%+v err=%v", bj.Total, bj.Rows, err)
	}
	star, err := s.StockMarketList("sh", "star", "", "", "", "", "code", false, 1, 10, true)
	if err != nil || star.Total != 1 || star.Rows[0].Board != "star" {
		t.Fatalf("板块筛选失败: %+v err=%v", star, err)
	}
	kw, err := s.StockMarketList("", "", "", "", "", "宁德", "code", false, 1, 10, true)
	if err != nil || kw.Total != 1 || kw.Rows[0].Code != "300750" {
		t.Fatalf("名称搜索失败: %+v err=%v", kw, err)
	}
	page, err := s.StockMarketList("", "", "", "", "", "", "change-desc", false, 1, 2, true)
	if err != nil || page.Total != 5 || len(page.Rows) != 2 || page.Rows[0].Code != "920319" {
		t.Fatalf("排序分页失败: %+v err=%v", page, err)
	}
	escape, err := s.StockMarketList("", "", "", "", "", "%", "code", false, 1, 10, true)
	if err != nil || escape.Total != 0 {
		t.Fatalf("LIKE 转义失败: %+v err=%v", escape, err)
	}
	if page.Rows[0].Industry != "医药生物" || page.Rows[0].MarketCap != 100e8 || page.Rows[0].ListedAt != 20230321 {
		t.Fatalf("分类字段未写入缓存: %+v", page.Rows[0])
	}

	prefill, err := s.StockByCode("920319")
	if err != nil || prefill.Name != "天广实" || prefill.AssetType != AssetTypeStock || prefill.Nav != 80 {
		t.Fatalf("加入持仓预填失败: %+v err=%v", prefill, err)
	}
	if _, err := s.StockByCode("999999"); err == nil {
		t.Fatal("不存在的代码应当报错")
	}
}

func TestStockMarketDetailReadsFreshFullRow(t *testing.T) {
	s := newTestService(t, time.Date(2026, 12, 3, 9, 0, 0, 0, time.Local))
	s.SetMarketProvider(fakeMarketProvider{rows: marketRows()})
	if _, err := s.StockMarketRefresh(context.Background()); err != nil {
		t.Fatalf("刷新股票市场失败: %v", err)
	}
	row, err := s.StockMarketDetail(" 600000 ")
	if err != nil {
		t.Fatalf("读取单只股票详情失败: %v", err)
	}
	if row.Code != "600000" || row.Industry != "银行" || row.MarketCap != 300e8 ||
		row.PE != 5 || row.PB != 0.6 || row.Amount != 1e8 || row.Turnover != 0.5 ||
		row.ListedAt != 19991110 {
		t.Fatalf("详情未返回完整扩展字段: %+v", row)
	}
	if _, err := s.StockMarketDetail("999999"); err == nil {
		t.Fatal("不存在的代码应当报错")
	}
}

func TestStockMarketClassificationAndWatchlist(t *testing.T) {
	s := newTestService(t, time.Date(2026, 12, 3, 9, 0, 0, 0, time.Local))
	rows := []StockRow{
		{Code: "600000", Name: "甲银行", Exchange: "sh", Board: "sh-main", SecID: "1.600000", Industry: "银行", MarketCap: 300e8, ChangePct: 6},
		{Code: "000001", Name: "乙银行", Exchange: "sz", Board: "sz-main", SecID: "0.000001", Industry: "银行", MarketCap: 400e8, ChangePct: 1},
		{Code: "300750", Name: "电池股", Exchange: "sz", Board: "chinext", SecID: "0.300750", Industry: "电池", MarketCap: 9000e8, ChangePct: -6},
		{Code: "920319", Name: "未分类股", Exchange: "bj", Board: "bse", SecID: "0.920319", Industry: "", MarketCap: 10e8, ChangePct: 30},
		{Code: "688001", Name: "半导体股", Exchange: "sh", Board: "star", SecID: "1.688001", Industry: "半导体", MarketCap: 15e8, ChangePct: 19.9},
	}
	s.SetMarketProvider(fakeMarketProvider{rows: rows})
	if _, err := s.StockMarketRefresh(context.Background()); err != nil {
		t.Fatalf("刷新失败: %v", err)
	}

	cases := []struct {
		name, industry, capTier, moveTier string
		want                              int64
	}{
		{"行业筛选", "银行", "", "", 2},
		{"未分类筛选", industryUnknownKey, "", "", 1},
		{"微盘", "", "micro", "", 2},
		{"大盘", "", "large", "", 1},
		{"涨停按板块阈值", "", "", "limit-up", 2},
		{"大跌", "", "", "big-down", 1},
	}
	for _, tc := range cases {
		got, err := s.StockMarketList("", "", tc.industry, tc.capTier, tc.moveTier, "", "code", false, 1, 20, true)
		if err != nil || got.Total != tc.want {
			t.Errorf("%s: total=%d want=%d err=%v", tc.name, got.Total, tc.want, err)
		}
	}

	industries, err := s.StockIndustries("", "", false)
	if err != nil || len(industries) != 4 {
		t.Fatalf("行业聚合失败: %+v err=%v", industries, err)
	}
	if industries[0].Name != "银行" || industries[0].Count != 2 {
		t.Fatalf("行业应按数量降序: %+v", industries[0])
	}
	var unknownCount int64
	for _, group := range industries {
		if group.Name == industryUnknownLabel {
			unknownCount = group.Count
		}
	}
	if unknownCount != 1 {
		t.Fatalf("未分类数量应为 1，实际 %d", unknownCount)
	}
	bankStocks, err := s.StockIndustryStocks("银行", "", "", false, 500)
	if err != nil || len(bankStocks) != 2 || bankStocks[0].Code != "000001" {
		t.Fatalf("行业下钻应按市值降序: %+v err=%v", bankStocks, err)
	}

	if err := s.StockWatchSet("600000", true); err != nil {
		t.Fatalf("加入关注失败: %v", err)
	}
	if err := s.StockWatchSet("600000", true); err != nil {
		t.Fatalf("重复加入关注应幂等: %v", err)
	}
	codes, err := s.StockWatchlist()
	if err != nil || len(codes) != 1 || codes[0] != "600000" {
		t.Fatalf("关注清单不符: %v err=%v", codes, err)
	}
	watched, err := s.StockMarketList("", "", "", "", "", "", "code", true, 1, 20, true)
	if err != nil || watched.Total != 1 || len(watched.Rows) != 1 || !watched.Rows[0].Watched {
		t.Fatalf("只看关注失败: %+v err=%v", watched, err)
	}
	if err := s.StockWatchSet("600000", false); err != nil {
		t.Fatalf("移出关注失败: %v", err)
	}
	codes, err = s.StockWatchlist()
	if err != nil || len(codes) != 0 {
		t.Fatalf("移出关注后应为空: %v err=%v", codes, err)
	}
	if err := s.StockWatchSet("HACK", true); err != nil {
		t.Fatalf("关注代码校验不应依赖缓存: %v", err)
	}
	if err := s.StockWatchSet("", true); err == nil {
		t.Fatal("空代码应当报错")
	}
}

func TestStockMarketRefreshFailureKeepsOldCache(t *testing.T) {
	s := newTestService(t, time.Date(2026, 12, 3, 9, 0, 0, 0, time.Local))
	s.SetMarketProvider(fakeMarketProvider{rows: marketRows()})
	if _, err := s.StockMarketRefresh(context.Background()); err != nil {
		t.Fatalf("首次刷新失败: %v", err)
	}
	if err := s.StockWatchSet("600000", true); err != nil {
		t.Fatalf("加入关注失败: %v", err)
	}

	s.SetMarketProvider(fakeMarketProvider{err: errors.New("接口不可用")})
	s.marketFallback = staticMarketProvider{err: errors.New("备用源不可用")}
	if _, err := s.StockMarketRefresh(context.Background()); err == nil {
		t.Fatal("刷新失败应当返回错误")
	}
	list, err := s.StockMarketList("", "", "", "", "", "", "code", false, 1, 10, true)
	if err != nil || list.Total != 5 {
		t.Fatalf("失败后旧缓存应保留: total=%d err=%v", list.Total, err)
	}
	watched, err := s.StockMarketList("", "", "", "", "", "", "code", true, 1, 10, true)
	if err != nil || watched.Total != 1 {
		t.Fatalf("刷新失败不应丢失关注: total=%d err=%v", watched.Total, err)
	}
}

func TestEastmoneyFetchMarketPagination(t *testing.T) {
	seen := map[string]bool{}
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		fs := r.URL.Query().Get("fs")
		if seen[fs] {
			t.Errorf("板块 %s 不应重复请求", fs)
		}
		seen[fs] = true
		if r.URL.Query().Get("pz") != "100" {
			t.Errorf("分页大小应为 100，实际 %s", r.URL.Query().Get("pz"))
		}
		fields := r.URL.Query().Get("fields")
		for _, field := range []string{"f12", "f14", "f2", "f3", "f100", "f20", "f9", "f23", "f6", "f8", "f26"} {
			if !strings.Contains(fields, field) {
				t.Errorf("缺少字段 %s: %s", field, fields)
			}
		}
		code := "600000"
		switch fs {
		case "m:1+t:23":
			code = "688001"
		case "m:0+t:6":
			code = "000001"
		case "m:0+t:80":
			code = "300750"
		case "m:0+t:81+s:2048":
			code = "920319"
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"total":1,"diff":[{"f12":"` + code + `","f14":"测试股票","f2":12.34,"f3":"-","f100":"测试行业","f20":1234567890,"f9":12.5,"f23":2.1,"f6":987654321,"f8":1.5,"f26":20210909}]}}`))
	}))
	defer server.Close()

	p := NewEastmoneyProvider(ProviderOptions{MarketBaseURL: server.URL})
	rows, err := p.FetchMarket(context.Background())
	if err != nil {
		t.Fatalf("分页抓取失败: %v", err)
	}
	if calls != len(stockBoardDefs) {
		t.Fatalf("期望 %d 个板块各一次请求，实际 %d 次", len(stockBoardDefs), calls)
	}
	if len(rows) != len(stockBoardDefs) {
		t.Fatalf("期望 %d 只股票，实际 %d", len(stockBoardDefs), len(rows))
	}
	for _, row := range rows {
		if row.Price != 12.34 || row.ChangePct != 0 {
			t.Fatalf("行情数值解析错误: %+v", row)
		}
		if row.Industry != "测试行业" || row.MarketCap != 1234567890 || row.PE != 12.5 || row.PB != 2.1 || row.Amount != 987654321 || row.Turnover != 1.5 || row.ListedAt != 20210909 {
			t.Fatalf("分类字段解析错误: %+v", row)
		}
		if row.Code == "920319" && (row.Exchange != "bj" || row.SecID != "0.920319") {
			t.Fatalf("北交所映射错误: %+v", row)
		}
		if row.Code == "600000" && row.SecID != "1.600000" {
			t.Fatalf("沪市映射错误: %+v", row)
		}
	}
}

func TestStockSecIDSupportsBeijing(t *testing.T) {
	cases := map[string]string{
		"sh600000": "1.600000", "sz000001": "0.000001",
		"bj920319": "0.920319", "920319": "0.920319",
		"830001": "0.830001", "430047": "0.430047",
	}
	for code, want := range cases {
		got, err := stockSecID(code)
		if err != nil || got != want {
			t.Errorf("stockSecID(%q) = %q, %v; want %q", code, got, err, want)
		}
	}
	if _, err := stockSecID(strings.Repeat("9", 7)); err == nil {
		t.Fatal("非法代码应当报错")
	}
}

func TestStockMarketHideInactiveInPortfolioAndBreadth(t *testing.T) {
	s := newTestService(t, time.Date(2026, 12, 3, 9, 0, 0, 0, time.Local))
	rows := []StockRow{
		{Code: "600001", Name: "邯郸钢铁", Exchange: "sh", Board: "sh-main", SecID: "1.600001", Price: 0, ChangePct: 0, MarketCap: 0, Amount: 0},
		{Code: "600519", Name: "贵州茅台", Exchange: "sh", Board: "sh-main", SecID: "1.600519", Price: 1500, ChangePct: 10.0, Industry: "白酒", MarketCap: 19000e8, Amount: 50e8},
		{Code: "300750", Name: "宁德时代", Exchange: "sz", Board: "chinext", SecID: "0.300750", Price: 200, ChangePct: 6.5, Industry: "电池", MarketCap: 9000e8, Amount: 40e8},
		{Code: "600000", Name: "浦发银行", Exchange: "sh", Board: "sh-main", SecID: "1.600000", Price: 10, ChangePct: 1.5, Industry: "银行", MarketCap: 3000e8, Amount: 10e8},
		{Code: "000001", Name: "平安银行", Exchange: "sz", Board: "sz-main", SecID: "0.000001", Price: 12, ChangePct: 0, Industry: "银行", MarketCap: 2000e8, Amount: 5e8},
		{Code: "000002", Name: "万科A", Exchange: "sz", Board: "sz-main", SecID: "0.000002", Price: 8, ChangePct: -2.0, Industry: "地产", MarketCap: 900e8, Amount: 8e8},
		{Code: "688001", Name: "华兴源创", Exchange: "sh", Board: "star", SecID: "1.688001", Price: 30, ChangePct: -6.2, Industry: "半导体", MarketCap: 100e8, Amount: 3e8},
		{Code: "002001", Name: "新和成", Exchange: "sz", Board: "sz-main", SecID: "0.002001", Price: 20, ChangePct: -10.0, Industry: "医药", MarketCap: 600e8, Amount: 4e8},
	}
	s.SetMarketProvider(fakeMarketProvider{rows: rows})
	if _, err := s.StockMarketRefresh(context.Background()); err != nil {
		t.Fatalf("刷新失败: %v", err)
	}

	// 新增一只在持股票和一只已归档股票，校验 InPortfolio 仅标记未归档持仓。
	if _, err := s.Create(HoldingInput{
		Platform: "东方财富", Code: "600519", Name: "贵州茅台", AssetType: AssetTypeStock,
		BuyDate: "2026-12-01", Principal: 150000, CurrentBalance: 150000, Nav: 1500,
	}); err != nil {
		t.Fatalf("创建持仓失败: %v", err)
	}
	archivedID, err := s.Create(HoldingInput{
		Platform: "东方财富", Code: "300750", Name: "宁德时代", AssetType: AssetTypeStock,
		BuyDate: "2026-12-01", Principal: 20000, CurrentBalance: 20000, Nav: 200,
	})
	if err != nil {
		t.Fatalf("创建待归档持仓失败: %v", err)
	}
	if err := s.Archive(archivedID); err != nil {
		t.Fatalf("归档持仓失败: %v", err)
	}

	activeList, err := s.StockMarketList("", "", "", "", "", "", "code", false, 1, 20, true)
	if err != nil {
		t.Fatalf("隐藏无行情股查询失败: %v", err)
	}
	if activeList.Total != 7 {
		t.Fatalf("隐藏无行情股后应为 7 只，实际 %d", activeList.Total)
	}
	for _, r := range activeList.Rows {
		if r.Code == "600001" {
			t.Fatalf("退市壳股 600001 应被 hideInactive 过滤")
		}
		if r.Code == "600519" && !r.InPortfolio {
			t.Fatalf("600519 应标记 InPortfolio=true")
		}
		if r.Code == "300750" && r.InPortfolio {
			t.Fatalf("已归档持仓 300750 不应标记 InPortfolio=true")
		}
	}

	allList, err := s.StockMarketList("", "", "", "", "", "", "code", false, 1, 20, false)
	if err != nil || allList.Total != 8 {
		t.Fatalf("hideInactive=false 应返回全部 8 只，实际 total=%d err=%v", allList.Total, err)
	}

	detail, err := s.StockMarketDetail("600519")
	if err != nil || !detail.InPortfolio {
		t.Fatalf("详情应包含 InPortfolio=true: %+v err=%v", detail, err)
	}

	breadth, err := s.StockMarketBreadthFromCache()
	if err != nil {
		t.Fatalf("聚合市场宽度失败: %v", err)
	}
	if breadth.TotalCount != 8 || breadth.ActiveCount != 7 {
		t.Fatalf("总数/活跃数不符: %+v", breadth)
	}
	if breadth.UpCount != 3 || breadth.DownCount != 3 || breadth.FlatCount != 1 {
		t.Fatalf("涨跌平家数不符: %+v", breadth)
	}
	if breadth.LimitUpCount != 1 || breadth.LimitDownCount != 1 {
		t.Fatalf("涨跌停家数不符: %+v", breadth)
	}
	if len(breadth.Buckets) != 7 {
		t.Fatalf("期望 7 个分布桶，实际 %d", len(breadth.Buckets))
	}
	for _, b := range breadth.Buckets {
		if b.Count != 1 {
			t.Fatalf("每个桶应恰好为 1，实际 %+v", b)
		}
	}
	if !closeEnough(breadth.TotalAmount, 120e8) {
		t.Fatalf("两市成交额不符: %.2f", breadth.TotalAmount)
	}
}

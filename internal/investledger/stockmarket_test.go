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
		{Code: "600000", Name: "浦发银行", Exchange: "sh", Board: "sh-main", SecID: "1.600000", Price: 10.5, ChangePct: 1.2},
		{Code: "688001", Name: "华兴源创", Exchange: "sh", Board: "star", SecID: "1.688001", Price: 30, ChangePct: -0.8},
		{Code: "000001", Name: "平安银行", Exchange: "sz", Board: "sz-main", SecID: "0.000001", Price: 12, ChangePct: 0.5},
		{Code: "300750", Name: "宁德时代", Exchange: "sz", Board: "chinext", SecID: "0.300750", Price: 200, ChangePct: 2.3},
		{Code: "920319", Name: "天广实", Exchange: "bj", Board: "bse", SecID: "0.920319", Price: 80, ChangePct: 44},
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

	bj, err := s.StockMarketList("bj", "", "", "code", 1, 10)
	if err != nil || bj.Total != 1 || len(bj.Rows) != 1 || bj.Rows[0].Code != "920319" {
		t.Fatalf("北交所筛选失败: total=%d rows=%+v err=%v", bj.Total, bj.Rows, err)
	}
	star, err := s.StockMarketList("sh", "star", "", "code", 1, 10)
	if err != nil || star.Total != 1 || star.Rows[0].Board != "star" {
		t.Fatalf("板块筛选失败: %+v err=%v", star, err)
	}
	kw, err := s.StockMarketList("", "", "宁德", "code", 1, 10)
	if err != nil || kw.Total != 1 || kw.Rows[0].Code != "300750" {
		t.Fatalf("名称搜索失败: %+v err=%v", kw, err)
	}
	page, err := s.StockMarketList("", "", "", "change-desc", 1, 2)
	if err != nil || page.Total != 5 || len(page.Rows) != 2 || page.Rows[0].Code != "920319" {
		t.Fatalf("排序分页失败: %+v err=%v", page, err)
	}
	escape, err := s.StockMarketList("", "", "%", "code", 1, 10)
	if err != nil || escape.Total != 0 {
		t.Fatalf("LIKE 转义失败: %+v err=%v", escape, err)
	}

	prefill, err := s.StockByCode("920319")
	if err != nil || prefill.Name != "天广实" || prefill.AssetType != AssetTypeStock || prefill.Nav != 80 {
		t.Fatalf("加入持仓预填失败: %+v err=%v", prefill, err)
	}
	if _, err := s.StockByCode("999999"); err == nil {
		t.Fatal("不存在的代码应当报错")
	}
}

func TestStockMarketRefreshFailureKeepsOldCache(t *testing.T) {
	s := newTestService(t, time.Date(2026, 12, 3, 9, 0, 0, 0, time.Local))
	s.SetMarketProvider(fakeMarketProvider{rows: marketRows()})
	if _, err := s.StockMarketRefresh(context.Background()); err != nil {
		t.Fatalf("首次刷新失败: %v", err)
	}

	s.SetMarketProvider(fakeMarketProvider{err: errors.New("接口不可用")})
	if _, err := s.StockMarketRefresh(context.Background()); err == nil {
		t.Fatal("刷新失败应当返回错误")
	}
	list, err := s.StockMarketList("", "", "", "code", 1, 10)
	if err != nil || list.Total != 5 {
		t.Fatalf("失败后旧缓存应保留: total=%d err=%v", list.Total, err)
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
		_, _ = w.Write([]byte(`{"data":{"total":1,"diff":[{"f12":"` + code + `","f14":"测试股票","f2":12.34,"f3":"-"}]}}`))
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

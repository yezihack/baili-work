package investledger

import (
	"context"
	"database/sql"
	"math"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func newTestService(t *testing.T, now time.Time) *Service {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "ledger.db"))
	if err != nil {
		t.Fatalf("打开测试库失败: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	s, err := NewWithDB(db)
	if err != nil {
		t.Fatalf("初始化投资管理失败: %v", err)
	}
	s.now = func() time.Time { return now }
	return s
}

func closeEnough(got, want float64) bool {
	return math.Abs(got-want) < 0.01
}

type fakeProvider struct {
	points []PricePoint
	err    error
}

func (f fakeProvider) FetchHistory(_ context.Context, _ Holding) ([]PricePoint, error) {
	return f.points, f.err
}

func TestCreateOverviewManualSnapshotAndReport(t *testing.T) {
	now := time.Date(2026, 11, 19, 10, 0, 0, 0, time.Local)
	s := newTestService(t, now)

	id, err := s.Create(HoldingInput{
		Platform: "天天基金", Code: "000001", Name: "测试指数基金", AssetType: "index",
		BuyDate: "2026-11-16", Principal: 10000, CurrentBalance: 10000, Nav: 1,
	})
	if err != nil {
		t.Fatalf("新增持仓失败: %v", err)
	}

	if err := s.UpsertSnapshot(id, SnapshotInput{Date: "2026-11-17", Balance: 10100, Nav: 1.01}); err != nil {
		t.Fatalf("补录快照失败: %v", err)
	}
	if err := s.UpsertSnapshot(id, SnapshotInput{Date: "2026-11-18", Balance: 10200, Nav: 1.02}); err != nil {
		t.Fatalf("补录快照失败: %v", err)
	}

	overview, err := s.Overview()
	if err != nil {
		t.Fatalf("读取汇总失败: %v", err)
	}
	if len(overview.Holdings) != 1 {
		t.Fatalf("期望 1 笔持仓，实际 %d", len(overview.Holdings))
	}
	h := overview.Holdings[0]
	if !closeEnough(h.CurrentBalance, 10200) || !closeEnough(h.TotalProfit, 200) {
		t.Fatalf("收益计算错误: balance=%.2f profit=%.2f", h.CurrentBalance, h.TotalProfit)
	}
	if !closeEnough(h.DailyProfit, 100) {
		t.Fatalf("昨日收益错误: %.2f", h.DailyProfit)
	}
	if h.HoldingDays != 3 {
		t.Fatalf("持有天数应为 3，实际 %d", h.HoldingDays)
	}
	if !closeEnough(overview.Totals.ProfitRate, 0.02) {
		t.Fatalf("总收益率错误: %.4f", overview.Totals.ProfitRate)
	}

	history, err := s.History(id, 0)
	if err != nil {
		t.Fatalf("读取历史失败: %v", err)
	}
	if len(history.Snapshots) != 3 {
		t.Fatalf("期望 3 条快照，实际 %d", len(history.Snapshots))
	}
	if history.Analysis.SampleDays != 3 || !closeEnough(history.Analysis.CumulativeReturn, 0.02) {
		t.Fatalf("分析结果错误: %+v", history.Analysis)
	}

	md := MarkdownReport(history.Holding, history.Snapshots, history.Analysis)
	if !strings.Contains(md, "收益概览") || !strings.Contains(md, "最大回撤") {
		t.Fatal("报告缺少关键章节")
	}
	report, err := s.SaveReport(id, ReportKindData, "测试报告", md)
	if err != nil {
		t.Fatalf("保存报告失败: %v", err)
	}
	reports, err := s.Reports(id)
	if err != nil || len(reports) != 1 || reports[0].ID != report.ID {
		t.Fatalf("报告列表错误: %+v %v", reports, err)
	}
}

func TestRefreshDailyUsesProviderAndUpdatesBalance(t *testing.T) {
	now := time.Date(2026, 11, 19, 10, 0, 0, 0, time.Local)
	s := newTestService(t, now)
	id, err := s.Create(HoldingInput{
		Platform: "支付宝", Code: "110022", Name: "测试QDII", AssetType: "qdii",
		BuyDate: "2026-11-16", Principal: 10000, CurrentBalance: 10000, Nav: 1,
	})
	if err != nil {
		t.Fatalf("新增持仓失败: %v", err)
	}
	s.SetProvider(fakeProvider{points: []PricePoint{
		{Date: "2026-11-18", Nav: 1.02},
		{Date: "2026-11-17", Nav: 1.01},
		// 未来日期与买入日前日期都应被忽略
		{Date: "2026-11-19", Nav: 1.03},
		{Date: "2026-11-15", Nav: 0.99},
	}})

	res, err := s.RefreshDaily(context.Background())
	if err != nil {
		t.Fatalf("刷新失败: %v", err)
	}
	if res.Updated != 2 || res.LatestDate != "2026-11-18" {
		t.Fatalf("刷新结果错误: %+v", res)
	}
	h, err := s.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	if !closeEnough(h.CurrentBalance, 10200) || !closeEnough(h.Nav, 1.02) {
		t.Fatalf("余额 / 净值同步错误: balance=%.2f nav=%.2f", h.CurrentBalance, h.Nav)
	}
	snapshots, err := s.Snapshots(id, 0)
	if err != nil || len(snapshots) != 3 {
		t.Fatalf("快照数量错误: %d %v", len(snapshots), err)
	}
	if !closeEnough(snapshots[2].DailyProfit, 100) {
		t.Fatalf("最近一日收益错误: %.2f", snapshots[2].DailyProfit)
	}
}

func TestEastmoneyProviderParsesFundAndStock(t *testing.T) {
	fund := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`jQuery({"Data":{"LSJZList":[{"FSRQ":"2026-11-18","DWJZ":"1.2500","JZZZL":"0.50"}]}});`))
	}))
	defer fund.Close()
	stock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Query().Get("secid"), "1.600000") {
			t.Fatalf("secid 错误: %s", r.URL.RawQuery)
		}
		_, _ = w.Write([]byte(`{"data":{"klines":["2026-11-18,10.5,11.2"]}}`))
	}))
	defer stock.Close()

	p := NewEastmoneyProvider(ProviderOptions{FundBaseURL: fund.URL, StockBaseURL: stock.URL})
	fundPoints, err := p.FetchHistory(context.Background(), Holding{Code: "000001", AssetType: AssetTypeIndex})
	if err != nil || len(fundPoints) != 1 || !closeEnough(fundPoints[0].Nav, 1.25) {
		t.Fatalf("基金解析错误: %+v %v", fundPoints, err)
	}
	stockPoints, err := p.FetchHistory(context.Background(), Holding{Code: "sh600000", AssetType: AssetTypeStock})
	if err != nil || len(stockPoints) != 1 || !closeEnough(stockPoints[0].Nav, 11.2) {
		t.Fatalf("股票解析错误: %+v %v", stockPoints, err)
	}
}

func TestEastmoneyProviderLookupFundAndStock(t *testing.T) {
	fundPage := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/014978.html" {
			t.Fatalf("基金详情页路径错误: %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`<html><head><title>华安纳斯达克100ETF联接(QDII)C(014978)基金净值_估值_行情走势—天天基金网</title></head><body>类型：<a href="http://fund.eastmoney.com/ZS_jzzzl.html">指数型-海外股票</a></body></html>`))
	}))
	defer fundPage.Close()
	fundNav := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("fundCode") != "014978" || r.URL.Query().Get("pageSize") != "1" {
			t.Fatalf("最新净值查询参数错误: %s", r.URL.RawQuery)
		}
		_, _ = w.Write([]byte(`{"Data":{"LSJZList":[{"FSRQ":"2026-11-18","DWJZ":"1.2345","JZZZL":"0.12"}]}}`))
	}))
	defer fundNav.Close()
	stock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("secid") != "1.600000" {
			t.Fatalf("股票查询 secid 错误: %s", r.URL.RawQuery)
		}
		_, _ = w.Write([]byte(`{"data":{"f57":"600000","f58":"浦发银行","f43":10.5}}`))
	}))
	defer stock.Close()

	p := NewEastmoneyProvider(ProviderOptions{
		FundPageBaseURL:   fundPage.URL,
		FundBaseURL:       fundNav.URL,
		StockQuoteBaseURL: stock.URL,
	})
	fundInfo, err := p.Lookup(context.Background(), "014978", AssetTypeIndex)
	if err != nil || fundInfo.Name != "华安纳斯达克100ETF联接(QDII)C" || fundInfo.AssetType != AssetTypeIndex || !closeEnough(fundInfo.Nav, 1.2345) || fundInfo.Source != "eastmoney-fundpage" {
		t.Fatalf("基金查询错误: %+v %v", fundInfo, err)
	}
	stockInfo, err := p.Lookup(context.Background(), "sh600000", AssetTypeStock)
	if err != nil || stockInfo.Name != "浦发银行" || !closeEnough(stockInfo.Nav, 10.5) {
		t.Fatalf("股票查询错误: %+v %v", stockInfo, err)
	}
}

// TestLongGapRefreshSpreadsReturnByDailyNav 回归：买入与首次刷新相隔数月时，
// 收益必须按每日净值涨幅分摊，不能把整段累计涨幅一次性算成「昨日收益」。
func TestLongGapRefreshSpreadsReturnByDailyNav(t *testing.T) {
	now := time.Date(2026, 11, 20, 10, 0, 0, 0, time.Local)
	s := newTestService(t, now)
	id, err := s.Create(HoldingInput{
		Platform: "天天基金", Code: "017091", Name: "测试长间隔", AssetType: "index",
		BuyDate: "2026-03-17", Principal: 150, CurrentBalance: 150, Nav: 2.4833,
	})
	if err != nil {
		t.Fatalf("新增持仓失败: %v", err)
	}
	// 用户把「当前净值」误填成买入日净值，份额会被错误的 2.4833 推导；
	// 刷新拿到真实买入日净值 2.2295 后应纠正份额为 150/2.2295。
	s.SetProvider(fakeProvider{points: []PricePoint{
		{Date: "2026-03-17", Nav: 2.2295},
		{Date: "2026-03-18", Nav: 2.2030},
		{Date: "2026-11-17", Nav: 2.4600},
		{Date: "2026-11-18", Nav: 2.4833},
	}})
	if _, err := s.RefreshDaily(context.Background()); err != nil {
		t.Fatalf("刷新失败: %v", err)
	}
	h, err := s.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	wantShares := 150.0 / 2.2295
	if !closeEnough(h.Shares, wantShares) || h.Shares <= 0 {
		t.Fatalf("份额未按买入日净值纠正: got %.6f want %.6f", h.Shares, wantShares)
	}
	snapshots, err := s.Snapshots(id, 0)
	if err != nil || len(snapshots) != 4 {
		t.Fatalf("快照数量错误: %d %v", len(snapshots), err)
	}
	// 买入日收益为 0；后续每日收益 = 份额 × 当日净值差。
	if !closeEnough(snapshots[0].DailyProfit, 0) {
		t.Fatalf("买入日收益应为 0，实际 %.4f", snapshots[0].DailyProfit)
	}
	wantDay2 := h.Shares * (2.2030 - 2.2295)
	if !closeEnough(snapshots[1].DailyProfit, wantDay2) {
		t.Fatalf("第二日收益错误: got %.4f want %.4f", snapshots[1].DailyProfit, wantDay2)
	}
	wantLast := h.Shares * (2.4833 - 2.4600)
	if !closeEnough(snapshots[3].DailyProfit, wantLast) {
		t.Fatalf("最近一日收益错误: got %.4f want %.4f", snapshots[3].DailyProfit, wantLast)
	}
	if wantLast > 5 {
		t.Fatalf("单日收益不应等同于数月累计涨幅: %.4f", wantLast)
	}
	// 累计收益 = 份额 × (最新净值 − 买入日净值)，不是某一天余额减本金。
	wantTotal := h.Shares*(2.4833-2.2295)
	if !closeEnough(snapshots[3].CumulativeProfit, wantTotal) {
		t.Fatalf("累计收益错误: got %.4f want %.4f", snapshots[3].CumulativeProfit, wantTotal)
	}
}

// TestCostBasisSharesLockedOnRefresh 回归：定投 / 成本反推录入的份额锚定平均成本，
// 刷新行情时不得被「本金 / 买入日净值」改写，否则累计收益会整体错乱。
func TestCostBasisSharesLockedOnRefresh(t *testing.T) {
	now := time.Date(2026, 11, 20, 10, 0, 0, 0, time.Local)
	s := newTestService(t, now)
	// 成本单价 1.2 → 份额 = 10000 / 1.2；当前净值 1.5，市值 = 份额 × 1.5 = 12500。
	shares := 10000.0 / 1.2
	id, err := s.Create(HoldingInput{
		Platform: "天天基金", Code: "000001", Name: "定投基金", AssetType: "index",
		BuyDate: "2026-11-16", Principal: 10000, Shares: shares, ShareBasis: ShareBasisCost,
		CurrentBalance: 12500, Nav: 1.5,
	})
	if err != nil {
		t.Fatalf("新增定投持仓失败: %v", err)
	}
	// 买入日真实净值是 1.0，与平均成本 1.2 差很多。
	s.SetProvider(fakeProvider{points: []PricePoint{
		{Date: "2026-11-16", Nav: 1.0},
		{Date: "2026-11-17", Nav: 1.3},
		{Date: "2026-11-18", Nav: 1.5},
	}})
	if _, err := s.RefreshDaily(context.Background()); err != nil {
		t.Fatalf("刷新失败: %v", err)
	}
	h, err := s.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	if h.ShareBasis != ShareBasisCost {
		t.Fatalf("份额口径丢失: %s", h.ShareBasis)
	}
	if !closeEnough(h.Shares, shares) {
		t.Fatalf("定投份额被覆盖: got %.6f want %.6f", h.Shares, shares)
	}
	if !closeEnough(h.CurrentBalance, shares*1.5) {
		t.Fatalf("余额未按锁定份额同步: got %.2f want %.2f", h.CurrentBalance, shares*1.5)
	}
}

// TestUpsertSnapshotKeepsManualBalance 回归：人工补录某日余额后，
// 该日余额必须保留用户输入，不能被份额×净值口径覆盖成另一个数。
func TestUpsertSnapshotKeepsManualBalance(t *testing.T) {
	now := time.Date(2026, 11, 20, 10, 0, 0, 0, time.Local)
	s := newTestService(t, now)
	id, err := s.Create(HoldingInput{
		Platform: "天天基金", Code: "017091", Name: "测试补录", AssetType: "index",
		BuyDate: "2026-03-17", Principal: 150, CurrentBalance: 150, Nav: 2.2295,
	})
	if err != nil {
		t.Fatalf("新增持仓失败: %v", err)
	}
	// 份额按买入日净值确定，与补录净值不同——这正是真实场景。
	wantShares := 150.0 / 2.2295
	if _, err := s.db.Exec(`UPDATE invest_holdings SET shares=? WHERE id=?`, wantShares, id); err != nil {
		t.Fatal(err)
	}
	if err := s.UpsertSnapshot(id, SnapshotInput{Date: "2026-11-20", Balance: 169.61, Nav: 2.4833}); err != nil {
		t.Fatalf("补录失败: %v", err)
	}
	h, err := s.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	if !closeEnough(h.CurrentBalance, 169.61) {
		t.Fatalf("补录余额被覆盖: got %.2f want 169.61 (份额 %.4f × 净值 2.4833)", h.CurrentBalance, h.Shares)
	}
	snapshots, err := s.Snapshots(id, 0)
	if err != nil {
		t.Fatal(err)
	}
	last := snapshots[len(snapshots)-1]
	if !closeEnough(last.Balance, 169.61) {
		t.Fatalf("补录快照余额被覆盖: got %.2f want 169.61", last.Balance)
	}

	// 刷新行情也不得覆盖人工补录的余额。
	s.SetProvider(fakeProvider{points: []PricePoint{{Date: "2026-11-20", Nav: 2.4833}}})
	if _, err := s.RefreshDaily(context.Background()); err != nil {
		t.Fatalf("刷新失败: %v", err)
	}
	h, err = s.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	if !closeEnough(h.CurrentBalance, 169.61) {
		t.Fatalf("刷新后补录余额被覆盖: got %.2f want 169.61", h.CurrentBalance)
	}
}

func TestAnalyzeMaxDrawdownAndStreak(t *testing.T) {
	snapshots := []Snapshot{
		{Date: "2026-11-10", Balance: 100},
		{Date: "2026-11-11", Balance: 110},
		{Date: "2026-11-12", Balance: 99},
		{Date: "2026-11-13", Balance: 105},
		{Date: "2026-11-14", Balance: 108},
	}
	a := Analyze(100, snapshots)
	if !closeEnough(a.MaxDrawdown, -0.1) {
		t.Fatalf("最大回撤错误: %.4f", a.MaxDrawdown)
	}
	if a.CurrentStreak != 2 || a.StreakKind != "up" {
		t.Fatalf("连涨统计错误: %+v", a)
	}
	if !closeEnough(a.CumulativeReturn, 0.08) {
		t.Fatalf("累计收益错误: %.4f", a.CumulativeReturn)
	}
}

package investledger

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/text/encoding/simplifiedchinese"
)

func TestSinaFetchMarketParsesQuotesAndIndustry(t *testing.T) {
	industryPage, err := simplifiedchinese.GBK.NewEncoder().Bytes(
		[]byte(`var S_Finance_bankuai_sinaindustry = {"new_test":"new_test,测试行业,1"}`),
	)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/industry" {
			_, _ = w.Write(industryPage)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Query().Get("node") {
		case "hs_a":
			_, _ = w.Write([]byte(`[{"symbol":"sh600001","code":"600001","name":"测试股份","trade":"10.50","changepercent":2.5,"per":12.3,"pb":1.8,"mktcap":10000,"amount":5000000,"turnoverratio":1.2}]`))
		case "new_test":
			_, _ = w.Write([]byte(`[{"symbol":"sh600001","code":"600001","name":"测试股份"}]`))
		default:
			_, _ = w.Write([]byte(`[]`))
		}
	}))
	defer server.Close()

	p := NewSinaMarketProvider(&http.Client{Timeout: 3 * time.Second})
	p.marketURL = server.URL
	p.industryURL = server.URL + "/industry"
	rows, err := p.FetchMarket(context.Background())
	if err != nil {
		t.Fatalf("新浪清单抓取失败: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("期望 1 行，实际 %d", len(rows))
	}
	row := rows[0]
	if row.Code != "600001" || row.Exchange != "sh" || row.Board != "sh-main" || row.SecID != "1.600001" {
		t.Fatalf("交易所/板块映射错误: %+v", row)
	}
	if !closeEnough(row.Price, 10.5) || !closeEnough(row.ChangePct, 2.5) ||
		!closeEnough(row.MarketCap, 1e8) || !closeEnough(row.PE, 12.3) ||
		!closeEnough(row.PB, 1.8) || !closeEnough(row.Turnover, 1.2) {
		t.Fatalf("数值字段解析错误: %+v", row)
	}
	if row.Industry != "测试行业" {
		t.Fatalf("行业未补齐: %q", row.Industry)
	}
}

type staticMarketProvider struct {
	rows []StockRow
	err  error
}

func (s staticMarketProvider) FetchMarket(context.Context) ([]StockRow, error) {
	return s.rows, s.err
}

func TestStockMarketRefreshFallsBackToSina(t *testing.T) {
	s := newTestService(t, time.Unix(1700000000, 0))
	s.marketProvider = staticMarketProvider{err: fmt.Errorf("主源断开")}
	s.marketFallback = staticMarketProvider{rows: []StockRow{{
		Code: "000001", Name: "平安银行", Exchange: "sz", Board: "sz-main",
		SecID: "0.000001", Price: 12.03, MarketCap: 2e11, Industry: "银行",
	}}}
	res, err := s.StockMarketRefresh(context.Background())
	if err != nil {
		t.Fatalf("备用源应成功，实际失败: %v", err)
	}
	if res.Source != "sina" || res.Total != 1 || res.Message == "" {
		t.Fatalf("刷新结果不正确: %+v", res)
	}
	row, err := s.StockByCode("000001")
	if err != nil || !closeEnough(row.Nav, 12.03) {
		t.Fatalf("备用源数据未写入缓存: %+v %v", row, err)
	}
}

func TestStockMarketRefreshReportsBothFailures(t *testing.T) {
	s := newTestService(t, time.Unix(1700000000, 0))
	s.marketProvider = staticMarketProvider{err: fmt.Errorf("主源断开")}
	s.marketFallback = staticMarketProvider{err: fmt.Errorf("备用源断开")}
	_, err := s.StockMarketRefresh(context.Background())
	if err == nil {
		t.Fatal("双源均失败时应返回错误")
	}
	msg := err.Error()
	if !strings.Contains(msg, "主行情源失败") || !strings.Contains(msg, "备用行情源失败") {
		t.Fatalf("错误信息未同时包含两个数据源: %s", msg)
	}
}

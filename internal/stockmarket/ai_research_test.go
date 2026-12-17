package stockmarket

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yezihack/baili-work/internal/ai"
)

type fakeMetaAIClient struct {
	replies []string
	model   string
	calls   [][]ai.Message
}

func (f *fakeMetaAIClient) Chat(ctx context.Context, messages []ai.Message) (string, error) {
	txt, _, err := f.ChatWithMeta(ctx, messages)
	return txt, err
}

func (f *fakeMetaAIClient) ChatWithMeta(_ context.Context, messages []ai.Message) (string, string, error) {
	idx := len(f.calls)
	f.calls = append(f.calls, messages)
	if idx >= len(f.replies) {
		return f.replies[len(f.replies)-1], f.model, nil
	}
	return f.replies[idx], f.model, nil
}

func TestParseAIDecisionCardCleanTolerantAndFallback(t *testing.T) {
	// 1. 标准 decision-json + 完整 6 段正文
	rawGood := "```decision-json\n{\"score\":76,\"rating\":\"偏多观察\",\"trend\":\"多头排列\",\"valuationLevel\":\"适中\",\"riskLevel\":\"低\",\"supportLevels\":[1480,1420],\"resistanceLevels\":[1560],\"oneLineThesis\":\"现金流稳健，估值处近5年低位\",\"catalysts\":[\"中期分红落地\"],\"risks\":[\"终端动销偏弱\"]}\n```\n\n【1 核心事实与数据校验】\n现价 1514.02。\n\n" + StockAIDisclaimer
	card, md := ParseAIDecisionCard(rawGood, nil)
	if card.Score != 76 || card.Rating != "偏多观察" || len(card.SupportLevels) != 2 || card.OneLineThesis == "" {
		t.Fatalf("标准决策卡解析失败: %+v", card)
	}
	if strings.Contains(md, "decision-json") || !strings.Contains(md, "【1 核心事实与数据校验】") {
		t.Fatalf("正文应剥离 JSON 围栏并保留 6 段研报: %q", md)
	}

	// 2. 尾逗号容错修复 + 自动补全免责声明
	rawTrailing := "```json\n{\"score\":62,\"rating\":\"中性震荡\",\"riskLevel\":\"中\",\"catalysts\":[\"景气回升\",],}\n```\n研报正文内容。"
	card2, md2 := ParseAIDecisionCard(rawTrailing, nil)
	if card2.Score != 62 || card2.Rating != "中性震荡" || len(card2.Catalysts) != 1 {
		t.Fatalf("尾逗号 JSON 容错解析失败: %+v", card2)
	}
	if !strings.Contains(md2, "不构成投资建议") {
		t.Fatalf("缺失免责声明时应自动补全: %q", md2)
	}

	// 3. 完全无 JSON 代码块时降级保留全文
	rawNoJSON := "【1 核心事实】模型未输出 JSON，但给出了完整分析文本。"
	prof := &StockDeepProfile{
		Technical: TechnicalSnapshot{MAAlignment: "多头排列"},
		Valuation: ValuationLevel{Level: "低估"},
	}
	card3, md3 := ParseAIDecisionCard(rawNoJSON, prof)
	if card3.Trend != "多头排列" || card3.ValuationLevel != "低估" {
		t.Fatalf("降级决策卡应复用本地技术/估值标签: %+v", card3)
	}
	if !strings.Contains(md3, "模型未输出 JSON") || !strings.Contains(md3, "不构成投资建议") {
		t.Fatalf("无 JSON 时应保留全文并附免责声明: %q", md3)
	}
}

func TestRunAIAnalysisQuickDebateFollowupAndPolicyDigest(t *testing.T) {
	db, _ := openTestDBWithLedger(t)
	seedMasterRow(t, db, "600519", "贵州茅台", "白酒", 1600.0, 1.5, 20000e8, 24.0, 7.2, 50e8)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/qq":
			txt := `v_sh600519="1~贵州茅台~600519~1500.00~1510.00~1505.00~28209~12418~15790~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~20261216150000~-10.00~-0.66~1520.00~1495.00~1500/28209/4200000000~28209~420000~0.23~23.00~~1520~1495~1.66~18800~18800~6.90~1661~1359~0.85";`
			_, _ = w.Write(toGBK(t, txt))
		case "/em_kline":
			lines := make([]string, 0, 25)
			for i := 0; i < 25; i++ {
				p := 1480 + float64(i)
				lines = append(lines, fmt.Sprintf(`"2026-11-%02d,%.2f,%.2f,%.2f,%.2f,28000,4200000000,1.2,0.1,1.0,0.22"`, (i%28)+1, p-1, p, p+4, p-4))
			}
			_, _ = w.Write([]byte(`{"data":{"klines":[` + strings.Join(lines, ",") + `]}}`))
		case "/sina_news":
			_, _ = w.Write([]byte(`{"result":{"data":{"feed":{"list":[{"id":888,"rich_text":"【国务院印发提振消费专项行动方案】支持食品饮料与服务消费扩容升级。","create_time":"2026-12-16 14:00:00","top_value":1,"is_focus":1,"ext":""}]}}}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	svc, err := NewWithDB(db,
		WithNow(func() time.Time { return time.Date(2026, 12, 16, 15, 0, 0, 0, shanghaiLoc) }),
		WithEndpoints(Endpoints{
			TencentQuoteURL:        srv.URL + "/qq?q=",
			SinaGlobalURL:          srv.URL + "/none",
			EastmoneyUListURL:      srv.URL + "/none",
			EastmoneyKLineURL:      srv.URL + "/em_kline",
			TencentKLineURL:        srv.URL + "/none",
			EastmoneyZTPoolURL:     srv.URL + "/none",
			EastmoneyZBPoolURL:     srv.URL + "/none",
			EastmoneyDTPoolURL:     srv.URL + "/none",
			EastmoneyFFlowURL:      srv.URL + "/none",
			SinaIndustryURL:        srv.URL + "/none",
			SinaConceptURL:         srv.URL + "/none",
			SinaSectorFlowURL:      srv.URL + "/none",
			SinaStockFlowURL:       srv.URL + "/none",
			EastmoneyDatacenterURL: srv.URL + "/none",
			SinaLiveNewsURL:        srv.URL + "/sina_news",
			EastmoneyFastNewsURL:   srv.URL + "/none",
			EastmoneyNoticeURL:     srv.URL + "/none",
			EastmoneySearchNewsURL: srv.URL + "/none",
		}),
	)
	if err != nil {
		t.Fatalf("NewWithDB 失败: %v", err)
	}

	// 1. Quick 模式（1 次调用）
	quickClient := &fakeMetaAIClient{
		model: "deepseek-chat",
		replies: []string{
			"```decision-json\n{\"score\":70,\"rating\":\"偏多观察\",\"trend\":\"震荡偏强\",\"valuationLevel\":\"适中\",\"riskLevel\":\"低\",\"supportLevels\":[1480],\"resistanceLevels\":[1560],\"oneLineThesis\":\"现金牛稳健，分红托底\",\"catalysts\":[\"提振消费政策\"],\"risks\":[\"批价波动\"]}\n```\n\n【1 核心事实与数据校验】\n现价 1500.00 [事实]。",
		},
	}
	quickRes, err := svc.RunAIAnalysis(context.Background(), quickClient, "600519", "quick", "重点看分红与估值", nil)
	if err != nil {
		t.Fatalf("Quick 模式失败: %v", err)
	}
	if len(quickClient.calls) != 1 || quickRes.Mode != "quick" || quickRes.ModelName != "deepseek-chat" {
		t.Fatalf("Quick 模式调用或元数据异常: calls=%d res=%+v", len(quickClient.calls), quickRes)
	}
	if quickRes.PriceAtAnalysis != 1500.0 || !almostEqual(quickRes.ReturnSincePct, 6.67, 0.05) {
		t.Fatalf("冻结价 1500 对照主表 1600 应回算 +6.67%%: price=%.2f cur=%.2f ret=%.2f",
			quickRes.PriceAtAnalysis, quickRes.CurrentPrice, quickRes.ReturnSincePct)
	}

	// 2. Debate 多空辩论模式（3 步调用 + 实时进度回调）
	debateClient := &fakeMetaAIClient{
		model: "claude-sonnet",
		replies: []string{
			"多头观点：估值处于合理区间，毛利率高 [事实]。",
			"空头反证：消费需求复苏节奏存在不确定性 [推断]。",
			"```decision-json\n{\"score\":66,\"rating\":\"中性震荡\",\"trend\":\"均线缠绕\",\"valuationLevel\":\"适中\",\"riskLevel\":\"中\",\"supportLevels\":[1460],\"resistanceLevels\":[1550],\"oneLineThesis\":\"多空博弈均衡，等待放量突破\",\"catalysts\":[\"消费政策\"],\"risks\":[\"库存去化\"]}\n```\n\n【1 核心事实与数据校验】\n综合多空意见。",
		},
	}
	var stages []string
	var lastPct int
	debateRes, err := svc.RunAIAnalysis(context.Background(), debateClient, "600519", "debate", "", func(stage, _ string, pct int) {
		stages = append(stages, stage)
		if pct < lastPct {
			t.Errorf("进度百分比不应回退: %d -> %d", lastPct, pct)
		}
		lastPct = pct
	})
	if err != nil {
		t.Fatalf("Debate 模式失败: %v", err)
	}
	if len(debateClient.calls) != 3 {
		t.Fatalf("Debate 模式应调用 3 次模型，实际 %d 次", len(debateClient.calls))
	}
	if !strings.Contains(debateRes.DebateLog, "多头观点") || !strings.Contains(debateRes.DebateLog, "空头反证") {
		t.Fatalf("DebateLog 应保留完整多空辩论要点: %q", debateRes.DebateLog)
	}
	if len(stages) < 5 || stages[len(stages)-1] != "done" || lastPct != 100 {
		t.Fatalf("进度阶段回调不完整: stages=%v lastPct=%d", stages, lastPct)
	}

	// 3. 多轮追问持久化
	followClient := &fakeMetaAIClient{
		model:   "deepseek-chat",
		replies: []string{"若跌破 1480 支撑位且放量，可复核消费数据变化，不构成投资建议。", "与同行业对比，其 ROE 领先，不构成投资建议。"},
	}
	f1, err := svc.FollowupAI(context.Background(), followClient, debateRes.ID, "跌破 1480 怎么办？")
	if err != nil || f1.Role != "assistant" || !strings.Contains(f1.Content, "1480") {
		t.Fatalf("第 1 轮追问失败: %+v err=%v", f1, err)
	}
	if _, err := svc.FollowupAI(context.Background(), followClient, debateRes.ID, "对比同行业如何？"); err != nil {
		t.Fatalf("第 2 轮追问失败: %v", err)
	}
	if len(followClient.calls[1]) <= len(followClient.calls[0]) {
		t.Fatalf("第 2 轮追问应携带第 1 轮上下文")
	}
	det, err := svc.GetAIAnalysis(debateRes.ID)
	if err != nil || len(det.Followups) != 4 || det.Analysis.FollowupCount != 2 {
		t.Fatalf("两轮追问应持久化 4 条消息、2 次用户提问: len=%d count=%d err=%v",
			len(det.Followups), det.Analysis.FollowupCount, err)
	}

	// 4. AI 每日政策复盘与单条快讯拆解
	policyClient := &fakeMetaAIClient{
		model: "qwen-max",
		replies: []string{
			"```policy-json\n[{\"event\":\"提振消费专项行动方案\",\"direction\":\"利好\",\"sector\":\"白酒消费\",\"logic\":\"消费政策加码带动估值修复\",\"stocks\":[{\"code\":\"600519\",\"name\":\"贵州茅台\"}],\"persistence\":\"中期催化\"}]\n```\n\n【核心脉络】消费主线获政策支撑。",
		},
	}
	daily, err := svc.AnalyzeDailyPolicy(context.Background(), policyClient)
	if err != nil {
		t.Fatalf("AnalyzeDailyPolicy 失败: %v", err)
	}
	if daily.ID <= 0 || daily.Kind != "daily_policy" || len(daily.Impacts) != 1 || daily.Impacts[0].Direction != "bullish" {
		t.Fatalf("每日政策复盘解析或落库异常: %+v", daily)
	}

	single, err := svc.AnalyzeNewsItem(context.Background(), policyClient, "sina:888")
	if err != nil {
		t.Fatalf("AnalyzeNewsItem 失败: %v", err)
	}
	if single.Kind != "single_news" || single.SourceRef != "sina:888" {
		t.Fatalf("单条快讯拆解记录异常: %+v", single)
	}
	digests, err := svc.ListPolicyDigests(10)
	if err != nil || len(digests) != 2 {
		t.Fatalf("政策解读归档应为 2 条: len=%d err=%v", len(digests), err)
	}
	if err := svc.DeletePolicyDigest(single.ID); err != nil {
		t.Fatalf("删除政策解读失败: %v", err)
	}
}

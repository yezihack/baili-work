package stockmarket

import (
	"testing"
	"time"
)

func TestStoreMigrationsCacheAndPersistence(t *testing.T) {
	db, _ := openTestDBWithLedger(t)
	now := time.Date(2026, 12, 16, 15, 0, 0, 0, shanghaiLoc)
	curNow := now

	st, err := NewStore(db, func() time.Time { return curNow })
	if err != nil {
		t.Fatalf("NewStore 失败: %v", err)
	}
	// 幂等二次迁移必须成功
	if err := st.Migrate(); err != nil {
		t.Fatalf("二次 Migrate 失败: %v", err)
	}

	// 1. KV 缓存：新鲜命中 -> 过期后仍返回陈旧副本
	st.PutCache("k1", `{"ok":true}`, 60*time.Second)
	p, _, fresh, ok := st.GetCache("k1")
	if !ok || !fresh || p != `{"ok":true}` {
		t.Fatalf("新鲜缓存读取失败: ok=%v fresh=%v p=%q", ok, fresh, p)
	}
	curNow = curNow.Add(120 * time.Second)
	p2, _, fresh2, ok2 := st.GetCache("k1")
	if !ok2 || fresh2 || p2 != `{"ok":true}` {
		t.Fatalf("过期缓存应返回 fresh=false, ok=true: ok=%v fresh=%v", ok2, fresh2)
	}
	// 新建 Store 实例验证落盘持久化
	st2, err := NewStore(db, func() time.Time { return curNow })
	if err != nil {
		t.Fatalf("重建 Store 失败: %v", err)
	}
	if p3, _, _, ok3 := st2.GetCache("k1"); !ok3 || p3 != `{"ok":true}` {
		t.Fatalf("SQLite 持久化缓存读取失败: ok=%v p=%q", ok3, p3)
	}

	// 2. 晴雨表历史幂等 upsert 与日期升序读取
	if err := st.UpsertBarometerHistory(BarometerHistoryPoint{
		TradeDate: "2026-12-15", Sentiment: 52.0, SHChangePct: -0.3, TotalAmount: 1.1e12,
		UpCount: 2200, DownCount: 2800, LimitUpCount: 35, LimitDownCount: 12, LeadSectors: []string{"银行"},
	}); err != nil {
		t.Fatalf("写入晴雨表历史 1 失败: %v", err)
	}
	if err := st.UpsertBarometerHistory(BarometerHistoryPoint{
		TradeDate: "2026-12-16", Sentiment: 64.5, SHChangePct: 0.8, TotalAmount: 1.4e12,
		UpCount: 3600, DownCount: 1400, LimitUpCount: 68, LimitDownCount: 5, LeadSectors: []string{"半导体", "算力"},
	}); err != nil {
		t.Fatalf("写入晴雨表历史 2 失败: %v", err)
	}
	// 同日覆盖更新
	if err := st.UpsertBarometerHistory(BarometerHistoryPoint{
		TradeDate: "2026-12-16", Sentiment: 66.2, SHChangePct: 0.9, TotalAmount: 1.45e12,
		UpCount: 3700, DownCount: 1300, LimitUpCount: 72, LimitDownCount: 4, LeadSectors: []string{"半导体"},
	}); err != nil {
		t.Fatalf("覆盖晴雨表历史失败: %v", err)
	}
	hist, err := st.ListBarometerHistory(30)
	if err != nil || len(hist) != 2 {
		t.Fatalf("历史记录条数应为 2: len=%d err=%v", len(hist), err)
	}
	if hist[0].TradeDate != "2026-12-15" || hist[1].TradeDate != "2026-12-16" || hist[1].Sentiment != 66.2 {
		t.Fatalf("历史顺序或覆盖值不符: %+v", hist)
	}

	// 3. AI 投研分析冻结价与动态收益回溯
	seedMasterRow(t, db, "600519", "贵州茅台", "白酒", 115.0, 2.0, 19000e8, 22, 6.8, 40e8)
	saved, err := st.SaveAIAnalysis(StockAIAnalysis{
		Code:            "600519",
		Name:            "贵州茅台",
		Mode:            "quick",
		ModelName:       "test-model",
		PriceAtAnalysis: 100.0,
		PEAtAnalysis:    20.0,
		PBAtAnalysis:    6.0,
		SentimentAtTime: 60.0,
		Decision:        AIDecisionCard{Score: 72, Rating: "偏多观察", RiskLevel: "低"},
		Content:         "研报内容",
	})
	if err != nil || saved.ID <= 0 {
		t.Fatalf("保存 AI 研报失败: %+v err=%v", saved, err)
	}
	if !saved.HasLiveReturn || !almostEqual(saved.ReturnSincePct, 15.0, 0.01) {
		t.Fatalf("期望分析后至今涨跌幅 +15.00%%，实际 has=%v pct=%.2f cur=%.2f",
			saved.HasLiveReturn, saved.ReturnSincePct, saved.CurrentPrice)
	}

	// 4. 追问持久化与级联删除
	if _, err := st.SaveAIFollowup(StockAIFollowup{AnalysisID: saved.ID, Role: "user", Content: "如果跌破 20 日线呢？"}); err != nil {
		t.Fatalf("保存用户追问失败: %v", err)
	}
	if _, err := st.SaveAIFollowup(StockAIFollowup{AnalysisID: saved.ID, Role: "assistant", Content: "观察 60 日线支撑。", ModelName: "test-model"}); err != nil {
		t.Fatalf("保存助手追问失败: %v", err)
	}
	detail, err := st.GetAIAnalysis(saved.ID)
	if err != nil || len(detail.Followups) != 2 || detail.Analysis.FollowupCount != 1 {
		t.Fatalf("读取分析详情及追问失败: %+v err=%v", detail, err)
	}
	if err := st.DeleteAIAnalysis(saved.ID); err != nil {
		t.Fatalf("删除分析失败: %v", err)
	}
	if list, err := st.ListAIAnalyses("", 10); err != nil || len(list) != 0 {
		t.Fatalf("删除后列表应为空: %+v err=%v", list, err)
	}
	if fups, err := st.ListAIFollowups(saved.ID); err != nil || len(fups) != 0 {
		t.Fatalf("删除分析后应级联清理追问: %+v err=%v", fups, err)
	}
}

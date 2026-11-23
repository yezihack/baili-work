package investledger

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestAuditSnapshotsDetectsAnomalies(t *testing.T) {
	snapshots := []Snapshot{
		{Date: "2026-01-01", Balance: 10000, Nav: 1.0, DailyProfit: 0, Source: SourceManual},
		// 净值单日 +20% 且 provider 快照余额与份额×净值不符。
		{Date: "2026-01-02", Balance: 10100, Nav: 1.2, DailyProfit: 100, Source: SourceProvider},
		// 与上一快照相隔 18 天，且当日收益与余额差不符。
		{Date: "2026-01-20", Balance: 10200, Nav: 1.21, DailyProfit: 500, Source: SourceProvider},
	}
	audit := auditSnapshots(snapshots, 10000)

	wantKinds := []string{"净值跳变", "余额口径不符", "日期跳空", "收益与余额差不符"}
	for _, kind := range wantKinds {
		found := false
		for _, an := range audit.Anomalies {
			if an.Kind == kind {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("未检测到异常类型 %q，实际异常: %+v", kind, audit.Anomalies)
		}
	}
	if audit.MissingDays < 17 {
		t.Errorf("疑似缺失天数应至少 17，实际 %d", audit.MissingDays)
	}
	if audit.Confidence != "低" {
		t.Errorf("样本不足 30 天应评级为低，实际 %q", audit.Confidence)
	}
	if audit.SourceCount[SourceManual] != 1 || audit.SourceCount[SourceProvider] != 2 {
		t.Errorf("来源分布统计错误: %+v", audit.SourceCount)
	}
}

func TestAuditSnapshotsCleanDataNoAnomalies(t *testing.T) {
	snapshots := []Snapshot{
		{Date: "2026-01-01", Balance: 10000, Nav: 1.0, DailyProfit: 0, Source: SourceProvider},
		{Date: "2026-01-02", Balance: 10100, Nav: 1.01, DailyProfit: 100, Source: SourceProvider},
		{Date: "2026-01-05", Balance: 10200, Nav: 1.02, DailyProfit: 100, Source: SourceProvider},
	}
	audit := auditSnapshots(snapshots, 10000)
	if len(audit.Anomalies) != 0 {
		t.Fatalf("干净数据不应产生异常: %+v", audit.Anomalies)
	}
}

func TestCompactSnapshotsKeepsMonthsRecentAndAnomalies(t *testing.T) {
	base := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	snapshots := make([]Snapshot, 0, 150)
	for i := 0; i < 150; i++ {
		day := base.AddDate(0, 0, i)
		nav := 1 + float64(i)*0.001
		snapshots = append(snapshots, Snapshot{
			Date: day.Format(dateLayout), Balance: 10000 * nav, Nav: nav,
			DailyProfit: 10, CumulativeProfit: float64(i) * 10, Source: SourceProvider,
		})
	}
	// 第 40 天注入净值跳变，确保异常日即使落在早期窗口也保留明细。
	snapshots[40].Nav = snapshots[40].Nav * 1.5
	audit := auditSnapshots(snapshots, 10000)
	compact := compactSnapshots(snapshots, audit)

	if compact.Total != 150 {
		t.Errorf("总数应为 150，实际 %d", compact.Total)
	}
	if len(compact.Recent) != 90 {
		t.Errorf("近 90 日应为 90 条，实际 %d", len(compact.Recent))
	}
	if len(compact.Monthly) == 0 {
		t.Fatal("应保留早期月度端点")
	}
	if len(compact.Anomalous) == 0 {
		t.Fatal("异常日明细不应为空")
	}
	recentStart := snapshots[len(snapshots)-90].Date
	for _, line := range compact.Monthly {
		date := strings.Split(line, " | ")[0]
		if date >= recentStart {
			t.Errorf("月度端点不应重复近 90 日窗口内的日期: %s", date)
		}
	}
}

func TestAnalysisPromptCarriesDeepRequirementsAndRawMaterial(t *testing.T) {
	material := AnalysisMaterial{
		Holding: Summary{
			Name: "测试指数基金", Code: "000001", Platform: "天天基金",
			AssetType: AssetTypeIndex, AssetTypeLabel: "指数", BuyDate: "2026-01-01",
			Shares: 10000, ShareBasis: ShareBasisNav, Principal: 10000,
			CurrentBalance: 12000, Nav: 1.2, NavDate: "2026-03-01",
			Note: "长期持有，跌破年线复核",
		},
		Analysis: Analysis{SampleDays: 40, StartDate: "2026-01-01", EndDate: "2026-03-01"},
		Snapshots: []Snapshot{
			{Date: "2026-01-01", Balance: 10000, Nav: 1.0, Source: SourceManual},
			{Date: "2026-01-02", Balance: 10100, Nav: 1.01, DailyProfit: 100, Source: SourceProvider},
		},
		Focus:     "回撤原因",
		Portfolio: []Summary{{Name: "债券基金", Code: "110022", AssetType: AssetTypeBond, CurrentBalance: 5000}},
		Totals:    Totals{Principal: 15000, CurrentBalance: 17000, TotalProfit: 2000, ProfitRate: 0.1333},
		Allocation: []Allocation{
			{AssetType: AssetTypeIndex, Label: "指数", Balance: 12000, Ratio: 0.7059},
			{AssetType: AssetTypeBond, Label: "债券", Balance: 5000, Ratio: 0.2941},
		},
	}
	prompt := AnalysisPrompt(material)

	wants := []string{
		"【0 数据审计", "【1 事实层", "【2 归因层", "【3 风险层",
		"【4 论点与反证", "【5 触发式观察清单", "【6 缺口与自检", "【7 免责声明",
		"逐笔流水", "分红拆分公告", "基准序列",
		"缺少基准，无法判断相对表现",
		"跨持仓摘要", "持仓明细（用于集中度与重复暴露判断）",
		"跌破年线复核", "净值日期：2026-03-01", "来源 provider",
		"回撤原因", "压缩快照（原始序列，按日期升序）",
		"固定免责声明文案", "以上内容基于公开数据和量化分析，仅供参考",
	}
	for _, want := range wants {
		if !strings.Contains(prompt, want) {
			t.Errorf("提示词缺少必要内容 %q", want)
		}
	}
	if strings.Contains(prompt, "最近历史快照（日期, 余额, 净值, 当日收益）") {
		t.Error("仍在使用旧版简化快照标题")
	}

	for _, want := range []string{"不得编造", "证据（日期+数值）", "[事实]", "条件触发式", "固定免责声明"} {
		if !strings.Contains(AnalysisSystemPrompt, want) {
			t.Errorf("系统提示词缺少硬约束 %q", want)
		}
	}
}

func TestAnalysisPromptHandlesEmptySnapshots(t *testing.T) {
	prompt := AnalysisPrompt(AnalysisMaterial{
		Holding: Summary{Name: "空账本", Code: "000000"},
	})
	if !strings.Contains(prompt, "【0 数据审计") || !strings.Contains(prompt, "固定免责声明文案") {
		t.Fatal("空快照时仍应输出完整契约")
	}
	if !strings.Contains(prompt, "原始快照共 0 条") {
		t.Error("应明确告知模型没有可用快照")
	}
}

func TestCompactSnapshotsLineFormat(t *testing.T) {
	line := formatSnapshotLine(Snapshot{
		Date: "2026-01-01", Balance: 100.5, Nav: 1.23456,
		DailyProfit: 1.25, CumulativeProfit: 2.5, Source: SourceProvider,
	})
	want := fmt.Sprintf("2026-01-01 | 余额 %.2f | 净值 %.4f | 当日收益 %.2f | 累计收益 %.2f | 来源 provider",
		100.5, 1.23456, 1.25, 2.5)
	if line != want {
		t.Errorf("快照行格式错误\ngot:  %s\nwant: %s", line, want)
	}
}

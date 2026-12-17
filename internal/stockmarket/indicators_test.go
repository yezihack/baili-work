package stockmarket

import (
	"encoding/json"
	"fmt"
	"math"
	"testing"
	"time"
)

func almostEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func makeSyntheticBars(closes []float64, start time.Time) []KLineBar {
	bars := make([]KLineBar, len(closes))
	for i, c := range closes {
		d := start.AddDate(0, 0, i).Format("2006-01-02")
		bars[i] = KLineBar{
			Date:   d,
			Open:   c * 0.995,
			Close:  c,
			High:   c * 1.015,
			Low:    c * 0.985,
			Volume: 10000 + float64(i%5)*500,
			Amount: c * 1000000,
		}
	}
	return bars
}

func TestComputeTechnicalSnapshotEmptyAndJSONSafe(t *testing.T) {
	snap := ComputeTechnicalSnapshot(nil, nil, "day")
	if snap.MAAlignment != "数据不足" {
		t.Fatalf("空序列均线排列应为数据不足，实际 %q", snap.MAAlignment)
	}
	if _, err := json.Marshal(snap); err != nil {
		t.Fatalf("空快照序列化 JSON 失败: %v", err)
	}
}

func TestComputeTechnicalSnapshotUptrendAndBenchmark(t *testing.T) {
	start := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	n := 90
	stockCloses := make([]float64, n)
	benchCloses := make([]float64, n)
	stockCloses[0] = 100
	benchCloses[0] = 4000
	for i := 1; i < n; i++ {
		// 基准周期振荡上行，个股严格 2x Beta 叠加稳定超额
		bRet := 0.002 + 0.01*math.Sin(float64(i)*0.45)
		sRet := 2.0*bRet + 0.001
		benchCloses[i] = benchCloses[i-1] * (1 + bRet)
		stockCloses[i] = stockCloses[i-1] * (1 + sRet)
	}
	bars := makeSyntheticBars(stockCloses, start)
	bench := makeSyntheticBars(benchCloses, start)

	snap := ComputeTechnicalSnapshot(bars, bench, "day")
	if _, err := json.Marshal(snap); err != nil {
		t.Fatalf("技术快照序列化失败: %v", err)
	}
	if snap.MAAlignment != "多头排列" {
		t.Fatalf("持续上涨序列应判定为多头排列，实际 %q (MA5=%.2f MA10=%.2f MA20=%.2f MA60=%.2f)",
			snap.MAAlignment, snap.MA5, snap.MA10, snap.MA20, snap.MA60)
	}
	if snap.Series.MA5[0] != nil || snap.Series.MA5[3] != nil || snap.Series.MA5[4] == nil {
		t.Fatalf("MA5 预热段应为 nil，第 5 根非空")
	}
	if snap.Series.MA60[58] != nil || snap.Series.MA60[59] == nil {
		t.Fatalf("MA60 预热段应为 nil，第 60 根非空")
	}
	if snap.BollUpper <= snap.BollMid || snap.BollMid <= snap.BollLower {
		t.Fatalf("布林带应满足 Upper > Mid > Lower: %.2f / %.2f / %.2f", snap.BollUpper, snap.BollMid, snap.BollLower)
	}
	if snap.RSI14 <= 50 || snap.RSI14 > 100 {
		t.Fatalf("上行趋势 RSI14 应大于 50，实际 %.2f", snap.RSI14)
	}
	if snap.Volatility20D <= 0 || snap.Volatility60D <= 0 {
		t.Fatalf("年化波动率应为正: 20D=%.2f 60D=%.2f", snap.Volatility20D, snap.Volatility60D)
	}
	if !almostEqual(snap.Beta, 2.0, 0.08) {
		t.Fatalf("预期近似 Beta≈2.0，实际 %.2f", snap.Beta)
	}
	if snap.Excess1M <= 0 || snap.Excess3M <= 0 {
		t.Fatalf("预期正超额收益，实际 1M=%.2f 3M=%.2f", snap.Excess1M, snap.Excess3M)
	}
	if snap.Price52WPct < 80 || snap.Price52WPct > 100 {
		t.Fatalf("持续创新高 52 周分位应接近高位，实际 %.1f", snap.Price52WPct)
	}
}

func TestComputeTechnicalSnapshotDowntrendAndDrawdown(t *testing.T) {
	start := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	closes := make([]float64, 70)
	// 先涨到 200（第 10 天），再跌到 100（第 40 天），后续弱势震荡至 90
	for i := 0; i < 70; i++ {
		switch {
		case i <= 10:
			closes[i] = 150 + float64(i)*5 // day 10 = 200
		case i <= 40:
			closes[i] = 200 - float64(i-10)*(100.0/30.0) // day 40 = 100
		default:
			closes[i] = 100 - float64(i-40)*0.4
		}
	}
	bars := makeSyntheticBars(closes, start)
	snap := ComputeTechnicalSnapshot(bars, nil, "day")
	if snap.MAAlignment != "空头排列" {
		t.Fatalf("持续下行应判定为空头排列，实际 %q", snap.MAAlignment)
	}
	// 从 200 跌至 88.4 => 最大回撤约 -55.8%
	if snap.MaxDrawdown1Y > -50 || snap.MaxDrawdownStart != "2025-01-11" {
		t.Fatalf("最大回撤或峰值日不符: dd=%.2f%% start=%s end=%s",
			snap.MaxDrawdown1Y, snap.MaxDrawdownStart, snap.MaxDrawdownEnd)
	}
	if snap.RSI14 >= 45 {
		t.Fatalf("持续下行 RSI14 应偏弱(<45)，实际 %.2f", snap.RSI14)
	}
}

func TestComputeValuationLevelPercentilesAndEdgeCases(t *testing.T) {
	// 1. 空序列
	empty := ComputeValuationLevel(20, 3, nil, "白酒", 18, 2.5, 10)
	if empty.Level != "数据不足" || empty.PEPct5Y != -1 || empty.PBPct5Y != -1 {
		t.Fatalf("空估值序列应返回数据不足与 -1 分位: %+v", empty)
	}

	// 2. 1250 天均匀递增 PE(10..134.9) 与 PB(1..13.49)
	start := time.Date(2021, 1, 1, 0, 0, 0, 0, time.UTC)
	pts := make([]ValuationPoint, 1250)
	for i := 0; i < 1250; i++ {
		pts[i] = ValuationPoint{
			Date: start.AddDate(0, 0, i).Format("2006-01-02"),
			PE:   10 + float64(i)*0.1,
			PB:   1 + float64(i)*0.01,
		}
	}
	// 当前 PE=22.4 位于 1250 天低位（约 10% 分位），但在近 1 年（最小 110）低于全部样本（0% 分位）
	low := ComputeValuationLevel(22.4, 2.24, pts, "白酒", 25, 3.0, 20)
	if low.Level != "低估" || low.PELevel != "低估" || low.IndustryName != "白酒" || low.SampleDays != 1250 {
		t.Fatalf("期望低估，实际 %+v", low)
	}
	if !almostEqual(low.PEPct5Y, 10.0, 0.5) {
		t.Fatalf("5Y PE 分位应约 10%%，实际 %.1f", low.PEPct5Y)
	}
	if low.PEPct1Y != 0 {
		t.Fatalf("1Y PE 分位应为 0%%，实际 %.1f", low.PEPct1Y)
	}
	if len(low.History) > 180 {
		t.Fatalf("采样估值曲线不应超过 180 点，实际 %d", len(low.History))
	}
	if low.History[0].Date != pts[0].Date || low.History[len(low.History)-1].Date != pts[len(pts)-1].Date {
		t.Fatalf("采样估值曲线应保留首尾日期")
	}

	// 3. 亏损股（负 PE）应排除 PE 并回退按 PB 判定水位
	lossPts := make([]ValuationPoint, 100)
	for i := 0; i < 100; i++ {
		lossPts[i] = ValuationPoint{
			Date: fmt.Sprintf("2026-01-%02d", (i%28)+1),
			PE:   -15.0,
			PB:   1.0 + float64(i)*0.05, // 1.0 .. 5.95
		}
	}
	lossVal := ComputeValuationLevel(-12.0, 5.5, lossPts, "科技", 20, 2.0, 5)
	if lossVal.PEPct1Y != -1 || lossVal.PEPct5Y != -1 || lossVal.PELevel != "数据不足" {
		t.Fatalf("亏损股 PE 分位应为 -1，实际 %+v", lossVal)
	}
	if lossVal.Level != "极高" || lossVal.PBLevel != "极高" {
		t.Fatalf("按 PB 高分位应判定为极高，实际 %s (pbPct5y=%.1f)", lossVal.Level, lossVal.PBPct5Y)
	}
}

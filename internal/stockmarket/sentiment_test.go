package stockmarket

import (
	"math"
	"testing"
	"time"
)

func TestComputeSentimentRegimes(t *testing.T) {
	// 1. 极端冰点场景
	freezing := ComputeSentiment(
		MarketBreadth{
			UpCount:          400,
			DownCount:        4600,
			LimitUpCount:     8,
			LimitDownCount:   95,
			BrokenBoardCount: 25,
			BrokenBoardRate:  75.8,
			TotalAmount:      5200e8,
			PrevTotalAmount:  7000e8,
			AmountDeltaRatio: -25.7,
		},
		[]IndexQuote{
			{Code: "000001", Region: "cn", Price: 2800, ChangePct: -2.4},
			{Code: "399001", Region: "cn", Price: 8500, ChangePct: -3.1},
			{Code: "399006", Region: "cn", Price: 1650, ChangePct: -3.8},
			{Code: "000688", Region: "cn", Price: 700, ChangePct: -3.2},
		},
	)
	if freezing.Score >= 25 || freezing.Level != "冰点" || freezing.LevelKey != "freezing" {
		t.Fatalf("冰点场景评分不符: %+v", freezing)
	}
	if len(freezing.Factors) != 5 {
		t.Fatalf("应返回 5 项透明因子，实际 %d", len(freezing.Factors))
	}
	weightSum := 0.0
	for _, f := range freezing.Factors {
		weightSum += f.Weight
	}
	if math.Abs(weightSum-1.0) > 1e-6 {
		t.Fatalf("因子权重之和应为 1.0，实际 %.4f", weightSum)
	}

	// 2. 震荡中性场景
	neutral := ComputeSentiment(
		MarketBreadth{
			UpCount:          2450,
			DownCount:        2550,
			LimitUpCount:     42,
			LimitDownCount:   18,
			BrokenBoardCount: 20,
			BrokenBoardRate:  32.3,
			TotalAmount:      10500e8,
			PrevTotalAmount:  10200e8,
			AmountDeltaRatio: 2.9,
		},
		[]IndexQuote{
			{Code: "000001", Region: "cn", Price: 3600, ChangePct: 0.1},
			{Code: "399001", Region: "cn", Price: 10800, ChangePct: -0.2},
			{Code: "399006", Region: "cn", Price: 2200, ChangePct: 0.3},
			{Code: "000688", Region: "cn", Price: 980, ChangePct: -0.1},
		},
	)
	if neutral.Score < 42 || neutral.Score >= 58 || neutral.Level != "震荡" {
		t.Fatalf("震荡场景评分不符: %+v", neutral)
	}

	// 3. 全面过热场景
	hot := ComputeSentiment(
		MarketBreadth{
			UpCount:          4700,
			DownCount:        350,
			LimitUpCount:     130,
			LimitDownCount:   1,
			BrokenBoardCount: 12,
			BrokenBoardRate:  8.5,
			TotalAmount:      22000e8,
			PrevTotalAmount:  16500e8,
			AmountDeltaRatio: 33.3,
		},
		[]IndexQuote{
			{Code: "000001", Region: "cn", Price: 3900, ChangePct: 2.6},
			{Code: "399001", Region: "cn", Price: 12000, ChangePct: 3.4},
			{Code: "399006", Region: "cn", Price: 2500, ChangePct: 4.2},
			{Code: "000688", Region: "cn", Price: 1120, ChangePct: 3.9},
		},
	)
	if hot.Score < 75 || hot.Level != "过热" || hot.LevelKey != "overheated" {
		t.Fatalf("过热场景评分不符: %+v", hot)
	}
}

func TestIsCNTradingSession(t *testing.T) {
	cases := []struct {
		name string
		t    time.Time
		want bool
	}{
		{"周一开盘前 09:14", time.Date(2026, 12, 14, 9, 14, 0, 0, shanghaiLoc), false},
		{"周一集合竞价 09:15", time.Date(2026, 12, 14, 9, 15, 0, 0, shanghaiLoc), true},
		{"周三盘中 14:30", time.Date(2026, 12, 16, 14, 30, 0, 0, shanghaiLoc), true},
		{"周五收盘缓冲 15:05", time.Date(2026, 12, 18, 15, 5, 0, 0, shanghaiLoc), true},
		{"周五休市 15:06", time.Date(2026, 12, 18, 15, 6, 0, 0, shanghaiLoc), false},
		{"周六休市", time.Date(2026, 12, 19, 10, 30, 0, 0, shanghaiLoc), false},
		{"周日休市", time.Date(2026, 12, 20, 10, 30, 0, 0, shanghaiLoc), false},
		{"UTC 02:00 对应北京 10:00", time.Date(2026, 12, 16, 2, 0, 0, 0, time.UTC), true},
	}
	for _, tc := range cases {
		if got := IsCNTradingSession(tc.t); got != tc.want {
			t.Errorf("%s: IsCNTradingSession(%v) = %v, want %v", tc.name, tc.t, got, tc.want)
		}
	}
}

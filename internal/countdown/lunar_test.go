package countdown

import (
	"sync"
	"testing"
)

func TestLunarKnownDatesAndLeapMonths(t *testing.T) {
	// 2023 闰二月，2025 闰六月，2026 无闰月，2028 闰五月，2033 闰十一月
	cases := []struct {
		year int
		want int
	}{
		{2023, 2},
		{2024, 0},
		{2025, 6},
		{2026, 0},
		{2028, 5},
		{2033, 11},
	}
	for _, tc := range cases {
		if got := LunarLeapMonth(tc.year); got != tc.want {
			t.Errorf("LunarLeapMonth(%d) = %d, want %d", tc.year, got, tc.want)
		}
	}

	// 2026-02-17 为丙午年正月初一（春节）
	d, err := LunarToSolarStrict(2026, 1, 1, false)
	if err != nil {
		t.Fatalf("LunarToSolarStrict(2026,1,1,false) unexpected err: %v", err)
	}
	if d.String() != "2026-02-17" {
		t.Fatalf("2026 正月初一 = %s, want 2026-02-17", d.String())
	}

	// 2025 闰六月初一 = 2025-07-25
	dLeap, err := LunarToSolarStrict(2025, 6, 1, true)
	if err != nil {
		t.Fatalf("LunarToSolarStrict(2025,6,1,true) unexpected err: %v", err)
	}
	if dLeap.String() != "2025-07-25" {
		t.Fatalf("2025 闰六月初一 = %s, want 2025-07-25", dLeap.String())
	}

	// 反向验证 SolarToLunarInfo
	info := SolarToLunarInfo(dLeap)
	if info.Year != 2025 || info.Month != 6 || info.Day != 1 || !info.IsLeap {
		t.Fatalf("SolarToLunarInfo(2025-07-25) = %+v, want 2025 leap 6/1", info)
	}
	if info.ShortText != "闰六月初一" {
		t.Fatalf("ShortText = %q, want 闰六月初一", info.ShortText)
	}
}

func TestLunarStrictValidationRejectsInvalidDates(t *testing.T) {
	// 2026 年无闰月
	if _, err := LunarToSolarStrict(2026, 6, 1, true); err == nil {
		t.Fatal("expected error for non-existent leap month in 2026")
	}
	// 寻找一个小月（29天），验证传入 30 日报错
	foundSmall := false
	for m := 1; m <= 12; m++ {
		if LunarMonthDays(2026, m, false) == 29 {
			foundSmall = true
			if _, err := LunarToSolarStrict(2026, m, 30, false); err == nil {
				t.Fatalf("expected error for day 30 in 29-day lunar month 2026/%d", m)
			}
			break
		}
	}
	if !foundSmall {
		t.Fatal("expected at least one 29-day lunar month in 2026")
	}
}

func TestLunarClampedFallbackRules(t *testing.T) {
	// 1. 出生在 2025 闰六月十五：2025 落闰六月，2026 无闰六月自动回退平六月十五
	d2025, label2025, ok := lunarToSolarClamped(2025, 6, 15, true)
	if !ok || label2025 != "闰六月十五" {
		t.Fatalf("2025 leap fallback got (%s, %q, %v), want 闰六月十五", d2025, label2025, ok)
	}
	d2026, label2026, ok := lunarToSolarClamped(2026, 6, 15, true)
	if !ok || label2026 != "六月十五" {
		t.Fatalf("2026 leap fallback got (%s, %q, %v), want 六月十五", d2026, label2026, ok)
	}

	// 2. 平月六月十五在 2025（有闰六月）仍只落平六月，不落闰六月
	dReg2025, labelReg2025, ok := lunarToSolarClamped(2025, 6, 15, false)
	if !ok || labelReg2025 != "六月十五" || dReg2025.equal(d2025) {
		t.Fatalf("2025 regular month got (%s, %q), expected regular 六月十五 distinct from leap %s", dReg2025, labelReg2025, d2025)
	}

	// 3. 农历三十在小月（29天）回退到廿九，在大月（30天）保持三十
	var smallM, bigM int
	for m := 1; m <= 12; m++ {
		days := LunarMonthDays(2026, m, false)
		if days == 29 && smallM == 0 {
			smallM = m
		}
		if days == 30 && bigM == 0 {
			bigM = m
		}
	}
	if smallM == 0 || bigM == 0 {
		t.Fatal("failed to locate both 29-day and 30-day lunar months in 2026")
	}
	_, smallLabel, ok := lunarToSolarClamped(2026, smallM, 30, false)
	if !ok || smallLabel[len(smallLabel)-len("廿九"):] != "廿九" {
		t.Fatalf("small month 30th clamp got %q, want suffix 廿九", smallLabel)
	}
	_, bigLabel, ok := lunarToSolarClamped(2026, bigM, 30, false)
	if !ok || bigLabel[len(bigLabel)-len("三十"):] != "三十" {
		t.Fatalf("big month 30th got %q, want suffix 三十", bigLabel)
	}
}

func TestLunarConcurrentSafety(t *testing.T) {
	var wg sync.WaitGroup
	for g := 0; g < 16; g++ {
		wg.Add(1)
		go func(offset int) {
			defer wg.Done()
			for y := 2020; y <= 2035; y++ {
				_ = LunarLeapMonth(y)
				d, _, ok := lunarToSolarClamped(y, (offset%12)+1, 15, offset%2 == 0)
				if ok {
					_ = SolarToLunarInfo(d)
				}
			}
		}(g)
	}
	wg.Wait()
}

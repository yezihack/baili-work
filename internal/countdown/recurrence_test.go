package countdown

import (
	"testing"
	"time"
)

func mustValidate(t *testing.T, in Input) Countdown {
	t.Helper()
	c, err := ValidateAndNormalize(in)
	if err != nil {
		t.Fatalf("ValidateAndNormalize failed: %v", err)
	}
	return c
}

func datesOf(occs []Occurrence) []string {
	out := make([]string, len(occs))
	for i, o := range occs {
		out[i] = o.Date.String()
	}
	return out
}

func assertDates(t *testing.T, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("dates len = %d (%v), want %d (%v)", len(got), got, len(want), want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("date[%d] = %s, want %s (full got=%v)", i, got[i], want[i], got)
		}
	}
}

func TestRecurrencePresetsAndClamping(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)

	// 1. 周一至周五：若起始锚点落在周六 (2026-12-19)，首次发生顺延至周一 (2026-12-21)，次数 5 = 周一~周五
	cWeekdays := mustValidate(t, Input{
		Title:        "晨会",
		Category:     CategorySchedule,
		CalendarType: CalendarSolar,
		AllDay:       false,
		TargetYear:   2026, TargetMonth: 12, TargetDay: 19,
		TimeOfDay:  "09:30",
		Recurrence: RecurrenceRule{Mode: RepeatWeekdays, EndType: EndCount, EndCount: 5},
	})
	occs := OccurrencesInRange(cWeekdays, civilDate{2026, 12, 1}, civilDate{2026, 12, 31}, loc)
	assertDates(t, datesOf(occs), []string{
		"2026-12-21", "2026-12-22", "2026-12-23", "2026-12-24", "2026-12-25",
	})
	if occs[0].Index != 1 || occs[4].Index != 5 {
		t.Fatalf("expected 1..5 occurrence indices, got %d..%d", occs[0].Index, occs[4].Index)
	}

	// 2. 公历每月 31 日：2月回退28、4月回退30、5月恢复31（不漂移）
	cMonthly31 := mustValidate(t, Input{
		Title:        "月结",
		Category:     CategorySchedule,
		CalendarType: CalendarSolar,
		AllDay:       true,
		TargetYear:   2026, TargetMonth: 1, TargetDay: 31,
		Recurrence: RecurrenceRule{Mode: RepeatMonthly, EndType: EndCount, EndCount: 5},
	})
	occs = OccurrencesInRange(cMonthly31, civilDate{2026, 1, 1}, civilDate{2026, 12, 31}, loc)
	assertDates(t, datesOf(occs), []string{
		"2026-01-31", "2026-02-28", "2026-03-31", "2026-04-30", "2026-05-31",
	})

	// 3. 公历每年 2 月 29 日：平年回退 2/28，闰年恢复 2/29
	cLeapDay := mustValidate(t, Input{
		Title:        "闰日生日",
		Category:     CategoryBirthday,
		CalendarType: CalendarSolar,
		AllDay:       true,
		TargetYear:   2024, TargetMonth: 2, TargetDay: 29,
		Recurrence: RecurrenceRule{Mode: RepeatYearly, EndType: EndNever},
	})
	occs = OccurrencesInRange(cLeapDay, civilDate{2024, 1, 1}, civilDate{2028, 12, 31}, loc)
	assertDates(t, datesOf(occs), []string{
		"2024-02-29", "2025-02-28", "2026-02-28", "2027-02-28", "2028-02-29",
	})
	if occs[0].CycleNumber != 0 || occs[4].CycleNumber != 4 {
		t.Fatalf("expected cycle numbers 0 and 4, got %d and %d", occs[0].CycleNumber, occs[4].CycleNumber)
	}
}

func TestRecurrenceCustomMatrix(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)

	// 1. 每 3 天，截止到 2026-12-10（含当天）
	cDay := mustValidate(t, Input{
		Title:        "浇花",
		Category:     CategorySchedule,
		CalendarType: CalendarSolar,
		AllDay:       true,
		TargetYear:   2026, TargetMonth: 12, TargetDay: 1,
		Recurrence: RecurrenceRule{
			Mode:     RepeatCustom,
			Freq:     FreqDay,
			Interval: 3,
			EndType:  EndUntil,
			EndUntil: "2026-12-10",
		},
	})
	assertDates(t, datesOf(OccurrencesInRange(cDay, civilDate{2026, 12, 1}, civilDate{2026, 12, 31}, loc)), []string{
		"2026-12-01", "2026-12-04", "2026-12-07", "2026-12-10",
	})

	// 2. 每 2 周的周一、三、五，共 5 次（从 2026-12-02 周三起）
	cWeek := mustValidate(t, Input{
		Title:        "健身",
		Category:     CategorySchedule,
		CalendarType: CalendarSolar,
		AllDay:       true,
		TargetYear:   2026, TargetMonth: 12, TargetDay: 2, // 周三
		Recurrence: RecurrenceRule{
			Mode:     RepeatCustom,
			Freq:     FreqWeek,
			Interval: 2,
			Weekdays: []int{1, 3, 5},
			EndType:  EndCount,
			EndCount: 5,
		},
	})
	// 第 1 周(11-30起): 跳过 11-30(早于锚点)，取 12-02(三), 12-04(五)
	// 第 3 周(12-14起): 12-14(一), 12-16(三), 12-18(五)
	assertDates(t, datesOf(OccurrencesInRange(cWeek, civilDate{2026, 12, 1}, civilDate{2027, 1, 31}, loc)), []string{
		"2026-12-02", "2026-12-04", "2026-12-14", "2026-12-16", "2026-12-18",
	})

	// 3. 每月最后一个周五 (nthWeek=-1, nthWeekday=5)
	cLastFri := mustValidate(t, Input{
		Title:        "月度复盘",
		Category:     CategorySchedule,
		CalendarType: CalendarSolar,
		AllDay:       true,
		TargetYear:   2026, TargetMonth: 1, TargetDay: 1,
		Recurrence: RecurrenceRule{
			Mode:       RepeatCustom,
			Freq:       FreqMonth,
			Interval:   1,
			MonthMode:  MonthByNthWeekday,
			NthWeek:    -1,
			NthWeekday: 5,
			EndType:    EndCount,
			EndCount:   3,
		},
	})
	assertDates(t, datesOf(OccurrencesInRange(cLastFri, civilDate{2026, 1, 1}, civilDate{2026, 4, 30}, loc)), []string{
		"2026-01-30", "2026-02-27", "2026-03-27",
	})

	// 4. 每年 5 月第 2 个周日（母亲节）
	cMothersDay := mustValidate(t, Input{
		Title:        "母亲节",
		Category:     CategoryAnniversary,
		CalendarType: CalendarSolar,
		AllDay:       true,
		TargetYear:   2025, TargetMonth: 5, TargetDay: 1,
		Recurrence: RecurrenceRule{
			Mode:       RepeatCustom,
			Freq:       FreqYear,
			Interval:   1,
			YearMode:   YearByNthWeekday,
			YearMonths: []int{5},
			NthWeek:    2,
			NthWeekday: 7, // 周日
			EndType:    EndNever,
		},
	})
	assertDates(t, datesOf(OccurrencesInRange(cMothersDay, civilDate{2025, 1, 1}, civilDate{2027, 12, 31}, loc)), []string{
		"2025-05-11", "2026-05-10", "2027-05-09",
	})

	// 5. 农历自定义按月：每月农历初一与十五
	cLunarMonth := mustValidate(t, Input{
		Title:        "初一十五",
		Category:     CategoryCountdown,
		CalendarType: CalendarLunar,
		AllDay:       true,
		TargetYear:   2026, TargetMonth: 1, TargetDay: 1,
		Recurrence: RecurrenceRule{
			Mode:      RepeatCustom,
			Freq:      FreqMonth,
			Interval:  1,
			MonthMode: MonthByDay,
			MonthDays: []int{1, 15},
			EndType:   EndCount,
			EndCount:  4,
		},
	})
	lunarOccs := OccurrencesInRange(cLunarMonth, civilDate{2026, 1, 1}, civilDate{2026, 6, 30}, loc)
	if len(lunarOccs) != 4 {
		t.Fatalf("expected 4 lunar monthly occurrences, got %d (%v)", len(lunarOccs), datesOf(lunarOccs))
	}
	if lunarOccs[0].LunarLabel != "正月初一" || lunarOccs[1].LunarLabel != "正月十五" ||
		lunarOccs[2].LunarLabel != "二月初一" || lunarOccs[3].LunarLabel != "二月十五" {
		t.Fatalf("unexpected lunar labels: %+v", lunarOccs)
	}
}

func TestValidationGuardrails(t *testing.T) {
	// 农历禁用按第几个周几
	if _, err := ValidateAndNormalize(Input{
		Title:        "非法农历周几",
		Category:     CategorySchedule,
		CalendarType: CalendarLunar,
		AllDay:       true,
		TargetYear:   2026, TargetMonth: 1, TargetDay: 1,
		Recurrence: RecurrenceRule{
			Mode: RepeatCustom, Freq: FreqMonth, Interval: 1,
			MonthMode: MonthByNthWeekday, NthWeek: 2, NthWeekday: 7,
		},
	}); err == nil {
		t.Fatal("expected error for lunar MonthByNthWeekday")
	}

	// 次数越界（0 与 100）
	for _, badCount := range []int{0, 100} {
		if _, err := ValidateAndNormalize(Input{
			Title:        "次数越界",
			Category:     CategorySchedule,
			CalendarType: CalendarSolar,
			AllDay:       true,
			TargetYear:   2026, TargetMonth: 12, TargetDay: 1,
			Recurrence: RecurrenceRule{Mode: RepeatDaily, EndType: EndCount, EndCount: badCount},
		}); err == nil {
			t.Fatalf("expected error for EndCount=%d", badCount)
		}
	}

	// 提醒超过 5 条报错；60m 与 1h 同秒数自动去重
	cDedup := mustValidate(t, Input{
		Title:        "去重测试",
		Category:     CategorySchedule,
		CalendarType: CalendarSolar,
		AllDay:       false,
		TargetYear:   2026, TargetMonth: 12, TargetDay: 20,
		TimeOfDay: "10:00",
		Reminders: []Reminder{
			{Preset: "1h"},
			{Preset: "custom", Value: 60, Unit: UnitMinute},
			{Preset: "at_start"},
			{Preset: "1d"},
		},
	})
	if len(cDedup.Reminders) != 3 {
		t.Fatalf("expected 3 deduplicated reminders, got %d: %+v", len(cDedup.Reminders), cDedup.Reminders)
	}
	if cDedup.Reminders[0].OffsetSec() != 0 || cDedup.Reminders[1].OffsetSec() != 3600 || cDedup.Reminders[2].OffsetSec() != 86400 {
		t.Fatalf("reminders not sorted ascending by offset: %+v", cDedup.Reminders)
	}

	if _, err := ValidateAndNormalize(Input{
		Title:        "超限提醒",
		Category:     CategorySchedule,
		CalendarType: CalendarSolar,
		AllDay:       true,
		TargetYear:   2026, TargetMonth: 12, TargetDay: 20,
		Reminders: []Reminder{
			{Preset: "at_start"}, {Preset: "5m"}, {Preset: "10m"}, {Preset: "15m"}, {Preset: "30m"}, {Preset: "1h"},
		},
	}); err == nil {
		t.Fatal("expected error when more than 5 distinct reminders")
	}
}

func TestEvaluateStatesAgesAndDashboardEligibility(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	now := time.Date(2026, 12, 17, 15, 0, 0, 0, loc)

	// 1. 历史年份农历生日：1995 年农历十一月初十（2026 年十一月初十 = 2026-12-18，距 12-17 还有 1 天，满 31 岁）
	info1218 := SolarToLunarInfo(civilDate{2026, 12, 18})
	cLunarBday := mustValidate(t, Input{
		Title:        "妈妈生日",
		Category:     CategoryBirthday,
		CalendarType: CalendarLunar,
		AllDay:       true,
		TargetYear:   1995, TargetMonth: info1218.Month, TargetDay: info1218.Day, TargetLeap: info1218.IsLeap,
		Recurrence: RecurrenceRule{Mode: RepeatYearly, EndType: EndNever},
		Reminders:  []Reminder{{Preset: "1d"}, {Preset: "at_start"}},
	})
	det := Evaluate(cLunarBday, now)
	if det.State != StateUpcoming || det.DaysRemaining != 1 || det.CycleNumber != 31 {
		t.Fatalf("lunar birthday evaluate = %+v, want upcoming, days=1, cycle=31", det)
	}
	if !det.DashboardEligible || det.DashboardReason != DashboardReasonSoon {
		t.Fatalf("expected dashboard eligible (soon), got eligible=%v reason=%q", det.DashboardEligible, det.DashboardReason)
	}

	// 2. 全天事件在当天 15:00 仍保持 today
	cTodayAllDay := mustValidate(t, Input{
		Title:        "发版日",
		Category:     CategoryCountdown,
		CalendarType: CalendarSolar,
		AllDay:       true,
		TargetYear:   2026, TargetMonth: 12, TargetDay: 17,
	})
	detToday := Evaluate(cTodayAllDay, now)
	if detToday.State != StateToday || detToday.DaysRemaining != 0 || detToday.DashboardReason != DashboardReasonToday {
		t.Fatalf("all-day today at 15:00 got state=%s days=%d reason=%s", detToday.State, detToday.DaysRemaining, detToday.DashboardReason)
	}

	// 3. 具体时刻非重复日程：14:00 在 15:00 时标 finished，不上仪表盘
	cPastSchedule := mustValidate(t, Input{
		Title:        "评审会",
		Category:     CategorySchedule,
		CalendarType: CalendarSolar,
		AllDay:       false,
		TargetYear:   2026, TargetMonth: 12, TargetDay: 17,
		TimeOfDay: "14:00",
	})
	detPast := Evaluate(cPastSchedule, now)
	if detPast.State != StateFinished || detPast.DashboardEligible {
		t.Fatalf("past schedule got state=%s eligible=%v, want finished/false", detPast.State, detPast.DashboardEligible)
	}

	// 4. 非重复纪念日过期自动转正数日
	cCountup := mustValidate(t, Input{
		Title:        "入职纪念",
		Category:     CategoryAnniversary,
		CalendarType: CalendarSolar,
		AllDay:       true,
		TargetYear:   2026, TargetMonth: 12, TargetDay: 7,
	})
	detCountup := Evaluate(cCountup, now)
	if detCountup.State != StateCountup || detCountup.ElapsedDays != 10 || detCountup.DaysRemaining != -10 || detCountup.DashboardEligible {
		t.Fatalf("countup got state=%s elapsed=%d days=%d eligible=%v", detCountup.State, detCountup.ElapsedDays, detCountup.DaysRemaining, detCountup.DashboardEligible)
	}

	// 5. 12 天后但设了「提前 14 天」自定义提醒 -> 通过 reminder 理由进入仪表盘
	cEarlyReminder := mustValidate(t, Input{
		Title:        "年终汇报",
		Category:     CategoryCountdown,
		CalendarType: CalendarSolar,
		AllDay:       true,
		TargetYear:   2026, TargetMonth: 12, TargetDay: 29,
		Reminders: []Reminder{{Preset: "custom", Value: 14, Unit: UnitDay}},
	})
	detEarly := Evaluate(cEarlyReminder, now)
	if !detEarly.DashboardEligible || detEarly.DashboardReason != DashboardReasonReminder {
		t.Fatalf("expected reminder-window dashboard entry, got eligible=%v reason=%q", detEarly.DashboardEligible, detEarly.DashboardReason)
	}

	// 6. 30 天后且未置顶无超长提醒 -> 不上仪表盘；置顶后 -> pinned 上仪表盘
	cFar := mustValidate(t, Input{
		Title:        "春节出行",
		Category:     CategoryCountdown,
		CalendarType: CalendarSolar,
		AllDay:       true,
		TargetYear:   2027, TargetMonth: 1, TargetDay: 20,
		Reminders: []Reminder{{Preset: "1w"}},
	})
	if Evaluate(cFar, now).DashboardEligible {
		t.Fatal("far unpinned item should not be dashboard eligible")
	}
	cFar.Pinned = true
	detPinned := Evaluate(cFar, now)
	if !detPinned.DashboardEligible || detPinned.DashboardReason != DashboardReasonPinned {
		t.Fatalf("pinned item should enter dashboard with reason=pinned, got %v/%s", detPinned.DashboardEligible, detPinned.DashboardReason)
	}

	// 7. 1990 年起的每天重复（fast-forward O(1) 校验）
	cOldDaily := mustValidate(t, Input{
		Title:        "每日坚持",
		Category:     CategorySchedule,
		CalendarType: CalendarSolar,
		AllDay:       true,
		TargetYear:   1990, TargetMonth: 1, TargetDay: 1,
		Recurrence: RecurrenceRule{Mode: RepeatDaily, EndType: EndNever},
	})
	detOld := Evaluate(cOldDaily, now)
	if detOld.State != StateToday || detOld.NextSolarDate != "2026-12-17" {
		t.Fatalf("fast-forward daily got %+v", detOld)
	}
}

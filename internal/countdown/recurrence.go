package countdown

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// ValidateAndNormalize 校验并归一化创建/更新入参，返回可直接落库的 Countdown 骨架。
func ValidateAndNormalize(in Input) (Countdown, error) {
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return Countdown{}, fmt.Errorf("标题不能为空")
	}
	if utf8.RuneCountInString(title) > MaxTitleRunes {
		return Countdown{}, fmt.Errorf("标题不能超过 %d 个字符", MaxTitleRunes)
	}
	note := strings.TrimSpace(in.Note)
	if utf8.RuneCountInString(note) > MaxNoteRunes {
		return Countdown{}, fmt.Errorf("备注不能超过 %d 个字符", MaxNoteRunes)
	}
	if !IsValidCategory(in.Category) {
		return Countdown{}, fmt.Errorf("不支持的倒计时类别 %q", in.Category)
	}
	if !IsValidCalendarType(in.CalendarType) {
		return Countdown{}, fmt.Errorf("不支持的历法类型 %q", in.CalendarType)
	}

	var anchorSolar civilDate
	var targetLeap bool
	if in.CalendarType == CalendarSolar {
		if in.TargetYear < MinSolarYear || in.TargetYear > MaxSolarYear {
			return Countdown{}, fmt.Errorf("公历年份须在 %d~%d 之间", MinSolarYear, MaxSolarYear)
		}
		if in.TargetMonth < 1 || in.TargetMonth > 12 {
			return Countdown{}, fmt.Errorf("公历月份须在 1~12 之间")
		}
		maxDay := daysInSolarMonth(in.TargetYear, in.TargetMonth)
		if in.TargetDay < 1 || in.TargetDay > maxDay {
			return Countdown{}, fmt.Errorf("公历 %d 年 %d 月只有 %d 天", in.TargetYear, in.TargetMonth, maxDay)
		}
		anchorSolar = civilDate{y: in.TargetYear, m: in.TargetMonth, d: in.TargetDay}
		targetLeap = false
	} else {
		var err error
		anchorSolar, err = LunarToSolarStrict(in.TargetYear, in.TargetMonth, in.TargetDay, in.TargetLeap)
		if err != nil {
			return Countdown{}, err
		}
		targetLeap = in.TargetLeap
	}

	timeOfDay := ""
	if !in.AllDay {
		hh, mm, err := parseTimeOfDay(in.TimeOfDay)
		if err != nil {
			return Countdown{}, err
		}
		timeOfDay = fmt.Sprintf("%02d:%02d", hh, mm)
	}

	rule, err := normalizeRecurrence(in.Recurrence, in.CalendarType, in.TargetMonth, in.TargetDay, anchorSolar)
	if err != nil {
		return Countdown{}, err
	}

	reminders, err := normalizeReminders(in.Reminders)
	if err != nil {
		return Countdown{}, err
	}

	return Countdown{
		Title:          title,
		Category:       in.Category,
		CalendarType:   in.CalendarType,
		AllDay:         in.AllDay,
		TargetYear:     in.TargetYear,
		TargetMonth:    in.TargetMonth,
		TargetDay:      in.TargetDay,
		TargetLeap:     targetLeap,
		TimeOfDay:      timeOfDay,
		StartSolarDate: anchorSolar.String(),
		Recurrence:     rule,
		Reminders:      reminders,
		Pinned:         in.Pinned,
		Note:           note,
	}, nil
}

func parseTimeOfDay(raw string) (int, int, error) {
	s := strings.TrimSpace(raw)
	parts := strings.Split(s, ":")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("具体时刻格式须为 HH:MM")
	}
	hh, err1 := strconv.Atoi(parts[0])
	mm, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || hh < 0 || hh > 23 || mm < 0 || mm > 59 {
		return 0, 0, fmt.Errorf("具体时刻 %q 无效", raw)
	}
	return hh, mm, nil
}

func parseCivilDate(raw string) (civilDate, error) {
	s := strings.TrimSpace(raw)
	t, err := time.Parse(dateLayout, s)
	if err != nil || t.Format(dateLayout) != s {
		return civilDate{}, fmt.Errorf("日期格式须为 YYYY-MM-DD（收到 %q）", raw)
	}
	return civilDate{y: t.Year(), m: int(t.Month()), d: t.Day()}, nil
}

func normalizeRecurrence(
	in RecurrenceRule,
	cal CalendarType,
	anchorMonth, anchorDay int,
	anchorSolar civilDate,
) (RecurrenceRule, error) {
	mode := in.Mode
	if mode == "" {
		mode = RepeatNone
	}
	switch mode {
	case RepeatNone:
		return RecurrenceRule{Mode: RepeatNone, EndType: EndNever}, nil
	case RepeatDaily, RepeatWeekdays, RepeatMonthly, RepeatYearly, RepeatCustom:
	default:
		return RecurrenceRule{}, fmt.Errorf("不支持的重复模式 %q", mode)
	}

	out := RecurrenceRule{Mode: mode}

	// 校验结束条件
	endType := in.EndType
	if endType == "" {
		endType = EndNever
	}
	switch endType {
	case EndNever:
		out.EndType = EndNever
	case EndUntil:
		untilDate, err := parseCivilDate(in.EndUntil)
		if err != nil {
			return RecurrenceRule{}, fmt.Errorf("结束重复日期无效: %w", err)
		}
		if untilDate.before(anchorSolar) {
			return RecurrenceRule{}, fmt.Errorf("结束重复日期不能早于开始日期 %s", anchorSolar.String())
		}
		out.EndType = EndUntil
		out.EndUntil = untilDate.String()
	case EndCount:
		if in.EndCount < MinRepeatCount || in.EndCount > MaxRepeatCount {
			return RecurrenceRule{}, fmt.Errorf("重复次数须在 %d~%d 之间", MinRepeatCount, MaxRepeatCount)
		}
		out.EndType = EndCount
		out.EndCount = in.EndCount
	default:
		return RecurrenceRule{}, fmt.Errorf("不支持的结束重复类型 %q", endType)
	}

	if mode != RepeatCustom {
		return out, nil
	}

	// 自定义规则校验
	interval := in.Interval
	if interval == 0 {
		interval = 1
	}
	if interval < MinRepeatInterval || interval > MaxRepeatInterval {
		return RecurrenceRule{}, fmt.Errorf("自定义重复间隔须在 %d~%d 之间", MinRepeatInterval, MaxRepeatInterval)
	}
	out.Freq = in.Freq
	out.Interval = interval

	switch in.Freq {
	case FreqDay:
		// 仅需 interval
	case FreqWeek:
		wd, err := normalizeIntSet(in.Weekdays, 1, 7)
		if err != nil {
			return RecurrenceRule{}, fmt.Errorf("星期取值须在 1~7 之间")
		}
		if len(wd) == 0 {
			wd = []int{anchorSolar.weekdayISO()}
		}
		out.Weekdays = wd
	case FreqMonth:
		mm := in.MonthMode
		if mm == "" {
			mm = MonthByDay
		}
		switch mm {
		case MonthByDay:
			maxD := 31
			if cal == CalendarLunar {
				maxD = 30
			}
			days, err := normalizeIntSet(in.MonthDays, 1, maxD)
			if err != nil {
				return RecurrenceRule{}, fmt.Errorf("每月日期须在 1~%d 之间", maxD)
			}
			if len(days) == 0 {
				days = []int{anchorDay}
			}
			out.MonthMode = MonthByDay
			out.MonthDays = days
		case MonthByNthWeekday:
			if cal == CalendarLunar {
				return RecurrenceRule{}, fmt.Errorf("农历模式不支持按「第几个周几」重复")
			}
			if !isValidNthWeek(in.NthWeek) {
				return RecurrenceRule{}, fmt.Errorf("第几周须为 1~4 或 -1（最后一周）")
			}
			if in.NthWeekday < 1 || in.NthWeekday > 7 {
				return RecurrenceRule{}, fmt.Errorf("星期须在 1~7 之间")
			}
			out.MonthMode = MonthByNthWeekday
			out.NthWeek = in.NthWeek
			out.NthWeekday = in.NthWeekday
		default:
			return RecurrenceRule{}, fmt.Errorf("不支持的按月模式 %q", mm)
		}
	case FreqYear:
		ym := in.YearMode
		if ym == "" {
			ym = YearByDate
		}
		months, err := normalizeIntSet(in.YearMonths, 1, 12)
		if err != nil {
			return RecurrenceRule{}, fmt.Errorf("年份月份须在 1~12 之间")
		}
		if len(months) == 0 {
			months = []int{anchorMonth}
		}
		switch ym {
		case YearByDate:
			out.YearMode = YearByDate
			if cal == CalendarLunar {
				// 农历按年固定沿用起始月日（保留闰月回退语义）
				out.YearMonths = []int{anchorMonth}
			} else {
				out.YearMonths = months
			}
		case YearByNthWeekday:
			if cal == CalendarLunar {
				return RecurrenceRule{}, fmt.Errorf("农历模式不支持按「第几个周几」重复")
			}
			if !isValidNthWeek(in.NthWeek) {
				return RecurrenceRule{}, fmt.Errorf("第几周须为 1~4 或 -1（最后一周）")
			}
			if in.NthWeekday < 1 || in.NthWeekday > 7 {
				return RecurrenceRule{}, fmt.Errorf("星期须在 1~7 之间")
			}
			out.YearMode = YearByNthWeekday
			out.YearMonths = months
			out.NthWeek = in.NthWeek
			out.NthWeekday = in.NthWeekday
		default:
			return RecurrenceRule{}, fmt.Errorf("不支持的按年模式 %q", ym)
		}
	default:
		return RecurrenceRule{}, fmt.Errorf("自定义重复必须指定频率（day/week/month/year）")
	}

	return out, nil
}

func isValidNthWeek(n int) bool {
	return (n >= 1 && n <= 4) || n == -1
}

func normalizeIntSet(vals []int, minV, maxV int) ([]int, error) {
	if len(vals) == 0 {
		return nil, nil
	}
	seen := make(map[int]bool, len(vals))
	out := make([]int, 0, len(vals))
	for _, v := range vals {
		if v < minV || v > maxV {
			return nil, fmt.Errorf("value %d out of [%d,%d]", v, minV, maxV)
		}
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	sort.Ints(out)
	return out, nil
}

func normalizeReminders(in []Reminder) ([]Reminder, error) {
	if len(in) == 0 {
		return []Reminder{}, nil
	}
	byOffset := make(map[int64]Reminder, len(in))
	offsets := make([]int64, 0, len(in))

	for _, r := range in {
		nr, err := normalizeSingleReminder(r)
		if err != nil {
			return nil, err
		}
		off := nr.OffsetSec()
		if off > int64(MaxReminderDays)*86400 {
			return nil, fmt.Errorf("提醒提前时间不能超过 %d 天", MaxReminderDays)
		}
		if _, exists := byOffset[off]; !exists {
			byOffset[off] = nr
			offsets = append(offsets, off)
		}
	}
	if len(offsets) > MaxReminders {
		return nil, fmt.Errorf("每条倒计时最多设置 %d 条提醒", MaxReminders)
	}
	// 按提前量从小到大排序（开始时在前，最早的在末尾）
	sort.Slice(offsets, func(i, j int) bool { return offsets[i] < offsets[j] })
	out := make([]Reminder, 0, len(offsets))
	for _, off := range offsets {
		out = append(out, byOffset[off])
	}
	return out, nil
}

func normalizeSingleReminder(r Reminder) (Reminder, error) {
	switch r.Preset {
	case "at_start":
		return Reminder{Preset: "at_start", Value: 0, Unit: UnitMinute}, nil
	case "5m":
		return Reminder{Preset: "5m", Value: 5, Unit: UnitMinute}, nil
	case "10m":
		return Reminder{Preset: "10m", Value: 10, Unit: UnitMinute}, nil
	case "15m":
		return Reminder{Preset: "15m", Value: 15, Unit: UnitMinute}, nil
	case "30m":
		return Reminder{Preset: "30m", Value: 30, Unit: UnitMinute}, nil
	case "1h":
		return Reminder{Preset: "1h", Value: 1, Unit: UnitHour}, nil
	case "1d":
		return Reminder{Preset: "1d", Value: 1, Unit: UnitDay}, nil
	case "2d":
		return Reminder{Preset: "2d", Value: 2, Unit: UnitDay}, nil
	case "1w":
		return Reminder{Preset: "1w", Value: 1, Unit: UnitWeek}, nil
	case "", "custom":
		if r.Value == 0 && (r.Unit == "" || r.Unit == UnitMinute) {
			return Reminder{Preset: "at_start", Value: 0, Unit: UnitMinute}, nil
		}
		if r.Value < 1 {
			return Reminder{}, fmt.Errorf("自定义提醒提前量必须大于 0")
		}
		switch r.Unit {
		case UnitMinute, UnitHour, UnitDay, UnitWeek:
		default:
			return Reminder{}, fmt.Errorf("不支持的提醒单位 %q", r.Unit)
		}
		preset := canonicalPreset(r.Value, r.Unit)
		return Reminder{Preset: preset, Value: r.Value, Unit: r.Unit}, nil
	default:
		return Reminder{}, fmt.Errorf("不支持的提醒预设 %q", r.Preset)
	}
}

func canonicalPreset(val int, unit ReminderUnit) string {
	switch {
	case val == 0:
		return "at_start"
	case unit == UnitMinute && val == 5:
		return "5m"
	case unit == UnitMinute && val == 10:
		return "10m"
	case unit == UnitMinute && val == 15:
		return "15m"
	case unit == UnitMinute && val == 30:
		return "30m"
	case (unit == UnitHour && val == 1) || (unit == UnitMinute && val == 60):
		return "1h"
	case (unit == UnitDay && val == 1) || (unit == UnitHour && val == 24):
		return "1d"
	case (unit == UnitDay && val == 2) || (unit == UnitHour && val == 48):
		return "2d"
	case (unit == UnitWeek && val == 1) || (unit == UnitDay && val == 7):
		return "1w"
	default:
		return "custom"
	}
}

// anchorDateOf 解析倒计时的公历起始锚点。
func anchorDateOf(c Countdown) (civilDate, bool) {
	if c.StartSolarDate != "" {
		if d, err := parseCivilDate(c.StartSolarDate); err == nil {
			return d, true
		}
	}
	if c.CalendarType == CalendarSolar {
		return civilDate{y: c.TargetYear, m: c.TargetMonth, d: c.TargetDay}, true
	}
	d, _, ok := lunarToSolarClamped(c.TargetYear, c.TargetMonth, c.TargetDay, c.TargetLeap)
	return d, ok
}

func occurrenceTimestamp(c Countdown, d civilDate, loc *time.Location) int64 {
	if loc == nil {
		loc = time.Local
	}
	if c.AllDay || c.TimeOfDay == "" {
		return time.Date(d.y, time.Month(d.m), d.d, AllDayAnchorHour, 0, 0, 0, loc).Unix()
	}
	hh, mm, err := parseTimeOfDay(c.TimeOfDay)
	if err != nil {
		return time.Date(d.y, time.Month(d.m), d.d, AllDayAnchorHour, 0, 0, 0, loc).Unix()
	}
	return time.Date(d.y, time.Month(d.m), d.d, hh, mm, 0, 0, loc).Unix()
}

func nthWeekdayInSolarMonth(year, month, nth, weekday int) (civilDate, bool) {
	if month < 1 || month > 12 || weekday < 1 || weekday > 7 || !isValidNthWeek(nth) {
		return civilDate{}, false
	}
	maxD := daysInSolarMonth(year, month)
	if nth > 0 {
		first := civilDate{y: year, m: month, d: 1}
		firstW := first.weekdayISO()
		day := 1 + (weekday-firstW+7)%7 + (nth-1)*7
		if day > maxD {
			return civilDate{}, false
		}
		return civilDate{y: year, m: month, d: day}, true
	}
	last := civilDate{y: year, m: month, d: maxD}
	lastW := last.weekdayISO()
	day := maxD - (lastW-weekday+7)%7
	if day < 1 {
		return civilDate{}, false
	}
	return civilDate{y: year, m: month, d: day}, true
}

// effectiveRule 把预设模式（daily/weekdays/monthly/yearly）折叠成统一的内部展开描述。
type effectiveRule struct {
	freq       CustomFreq
	interval   int
	weekdays   []int
	monthMode  MonthRuleMode
	monthDays  []int
	yearMode   YearRuleMode
	yearMonths []int
	nthWeek    int
	nthWeekday int
}

func resolveEffectiveRule(c Countdown) (effectiveRule, bool) {
	r := c.Recurrence
	switch r.Mode {
	case "", RepeatNone:
		return effectiveRule{}, false
	case RepeatDaily:
		return effectiveRule{freq: FreqDay, interval: 1}, true
	case RepeatWeekdays:
		return effectiveRule{freq: FreqWeek, interval: 1, weekdays: []int{1, 2, 3, 4, 5}}, true
	case RepeatMonthly:
		return effectiveRule{
			freq:      FreqMonth,
			interval:  1,
			monthMode: MonthByDay,
			monthDays: []int{c.TargetDay},
		}, true
	case RepeatYearly:
		return effectiveRule{
			freq:       FreqYear,
			interval:   1,
			yearMode:   YearByDate,
			yearMonths: []int{c.TargetMonth},
		}, true
	case RepeatCustom:
		interval := r.Interval
		if interval < 1 {
			interval = 1
		}
		return effectiveRule{
			freq:       r.Freq,
			interval:   interval,
			weekdays:   r.Weekdays,
			monthMode:  r.MonthMode,
			monthDays:  r.MonthDays,
			yearMode:   r.YearMode,
			yearMonths: r.YearMonths,
			nthWeek:    r.NthWeek,
			nthWeekday: r.NthWeekday,
		}, true
	default:
		return effectiveRule{}, false
	}
}

// OccurrencesInRange 返回一条倒计时落在 [startDay, endDay] 闭区间内的所有发生点（升序）。
func OccurrencesInRange(c Countdown, startDay, endDay civilDate, loc *time.Location) []Occurrence {
	if endDay.before(startDay) {
		return nil
	}
	return generateOccurrences(c, startDay, &endDay, 0, 0, loc)
}

// NextOccurrences 返回一条倒计时在 after 时刻之后的接下来 limit 次发生点。
// 对全天事件：若发生日等于 after 所在自然日，仍视为「今天尚未结束」被包含在结果首位。
// 对具体时刻事件：要求 occurrence.At >= after.Unix()。
func NextOccurrences(c Countdown, after time.Time, limit int, loc *time.Location) []Occurrence {
	if limit <= 0 {
		return nil
	}
	if loc == nil {
		loc = after.Location()
	}
	localAfter := after.In(loc)
	today := civilDateOf(localAfter)
	var minAt int64
	if !c.AllDay {
		minAt = localAfter.Unix()
	}
	return generateOccurrences(c, today, nil, minAt, limit, loc)
}

// generateOccurrences 是所有发生点计算的唯一实现（同时服务于卡片、月历、预览与后台提醒）。
//
// 不变量：
//   - 当 EndType == EndCount 时，始终从锚点起算（最多 99 次），确保 Occurrence.Index 与次数截断 100% 精确；
//   - 当 EndType != EndCount 时，按频率公式快进到 windowStart 之前 1~2 个周期，保证 O(1) 复杂度；
//   - 任何情况下不会超过硬上限年份（农历 2100 / 公历 2199），绝不出现死循环。
func generateOccurrences(
	c Countdown,
	windowStart civilDate,
	windowEnd *civilDate,
	minAt int64,
	limit int,
	loc *time.Location,
) []Occurrence {
	if loc == nil {
		loc = time.Local
	}
	anchor, ok := anchorDateOf(c)
	if !ok {
		return nil
	}

	makeOcc := func(d civilDate, lunarYear int, lunarShort string, idx int) Occurrence {
		if lunarShort == "" {
			info := SolarToLunarInfo(d)
			lunarShort = info.ShortText
			if lunarYear == 0 {
				lunarYear = info.Year
			}
		}
		cycle := 0
		if c.Category == CategoryBirthday || c.Category == CategoryAnniversary {
			if c.CalendarType == CalendarLunar && lunarYear > c.TargetYear {
				cycle = lunarYear - c.TargetYear
			} else if c.CalendarType == CalendarSolar && d.y > c.TargetYear {
				cycle = d.y - c.TargetYear
			}
		}
		return Occurrence{
			Date:        d,
			At:          occurrenceTimestamp(c, d, loc),
			CycleNumber: cycle,
			Index:       idx,
			LunarLabel:  lunarShort,
		}
	}

	// 单次非重复
	er, repeating := resolveEffectiveRule(c)
	if !repeating {
		if anchor.before(windowStart) {
			return nil
		}
		if windowEnd != nil && anchor.after(*windowEnd) {
			return nil
		}
		occ := makeOcc(anchor, c.TargetYear, "", 1)
		if minAt > 0 && occ.At < minAt {
			return nil
		}
		return []Occurrence{occ}
	}

	// 计算有效截止日期硬顶
	maxYear := MaxSolarYear
	if c.CalendarType == CalendarLunar {
		maxYear = MaxLunarYear
	}
	hardEnd := civilDate{y: maxYear, m: 12, d: 31}
	if c.Recurrence.EndType == EndUntil && c.Recurrence.EndUntil != "" {
		if u, err := parseCivilDate(c.Recurrence.EndUntil); err == nil && u.before(hardEnd) {
			hardEnd = u
		}
	}
	if windowEnd != nil && windowEnd.before(hardEnd) {
		hardEnd = *windowEnd
	}
	if hardEnd.before(anchor) || hardEnd.before(windowStart) {
		return nil
	}

	trackCount := c.Recurrence.EndType == EndCount
	maxCount := c.Recurrence.EndCount
	if trackCount && maxCount <= 0 {
		return nil
	}

	var out []Occurrence
	emittedCount := 0

	// accept 接收一条按时间升序产生的候选发生日；返回 true 表示应停止迭代。
	accept := func(d civilDate, lunarYear int, lunarShort string) bool {
		if d.before(anchor) {
			return false
		}
		if d.after(hardEnd) {
			return true
		}
		if trackCount {
			emittedCount++
			if emittedCount > maxCount {
				return true
			}
		}
		if d.before(windowStart) {
			if trackCount && emittedCount >= maxCount {
				return true
			}
			return false
		}
		idx := 0
		if trackCount {
			idx = emittedCount
		}
		occ := makeOcc(d, lunarYear, lunarShort, idx)
		if minAt > 0 && occ.At < minAt {
			if trackCount && emittedCount >= maxCount {
				return true
			}
			return false
		}
		out = append(out, occ)
		if limit > 0 && len(out) >= limit {
			return true
		}
		if trackCount && emittedCount >= maxCount {
			return true
		}
		return false
	}

	switch er.freq {
	case FreqDay:
		k := 0
		if !trackCount && windowStart.after(anchor) {
			diff := daysBetween(anchor, windowStart)
			if kJump := diff/er.interval - 1; kJump > 0 {
				k = kJump
			}
		}
		for ; ; k++ {
			d := anchor.addDays(k * er.interval)
			if accept(d, 0, "") {
				break
			}
		}

	case FreqWeek:
		weekdays := er.weekdays
		if len(weekdays) == 0 {
			weekdays = []int{anchor.weekdayISO()}
		}
		anchorMon := anchor.addDays(-(anchor.weekdayISO() - 1))
		w := 0
		if !trackCount && windowStart.after(anchor) {
			winMon := windowStart.addDays(-(windowStart.weekdayISO() - 1))
			wDiff := daysBetween(anchorMon, winMon) / 7
			if wJump := wDiff/er.interval - 1; wJump > 0 {
				w = wJump
			}
		}
		for ; ; w++ {
			weekMon := anchorMon.addDays(w * er.interval * 7)
			if weekMon.after(hardEnd) {
				break
			}
			stop := false
			for _, wd := range weekdays {
				d := weekMon.addDays(wd - 1)
				if accept(d, 0, "") {
					stop = true
					break
				}
			}
			if stop {
				break
			}
		}

	case FreqMonth:
		if c.CalendarType == CalendarLunar {
			monthDays := er.monthDays
			if len(monthDays) == 0 {
				monthDays = []int{c.TargetDay}
			}
			baseMonthIdx := (c.TargetYear-MinLunarYear)*12 + (c.TargetMonth - 1)
			k := 0
			if !trackCount && windowStart.after(anchor) {
				winLunar := SolarToLunarInfo(windowStart)
				if winLunar.Year >= MinLunarYear {
					winIdx := (winLunar.Year-MinLunarYear)*12 + (winLunar.Month - 1)
					if kJump := (winIdx-baseMonthIdx)/er.interval - 2; kJump > 0 {
						k = kJump
					}
				}
			}
			for ; ; k++ {
				mIdx := baseMonthIdx + k*er.interval
				ly := MinLunarYear + mIdx/12
				lm := mIdx%12 + 1
				if ly > MaxLunarYear {
					break
				}
				// 检查本月第一天是否已超过 hardEnd
				firstDay, _, okFirst := lunarToSolarClamped(ly, lm, 1, false)
				if !okFirst || firstDay.after(hardEnd) {
					break
				}
				seenDates := make(map[civilDate]bool, len(monthDays))
				stop := false
				for _, day := range monthDays {
					// 按月农历重复遵循 ADR-0010：平月不因闰月多触发一次；
					// 若锚点自身在闰月，仅当命中起始闰月所在年/月时保留闰月，其余月走平月。
					preferLeap := c.TargetLeap && ly == c.TargetYear && lm == c.TargetMonth
					d, label, okDay := lunarToSolarClamped(ly, lm, day, preferLeap)
					if !okDay || seenDates[d] {
						continue
					}
					seenDates[d] = true
					if accept(d, ly, label) {
						stop = true
						break
					}
				}
				if stop {
					break
				}
			}
		} else {
			baseMonthIdx := anchor.y*12 + (anchor.m - 1)
			k := 0
			if !trackCount && windowStart.after(anchor) {
				winIdx := windowStart.y*12 + (windowStart.m - 1)
				if kJump := (winIdx-baseMonthIdx)/er.interval - 1; kJump > 0 {
					k = kJump
				}
			}
			for ; ; k++ {
				mIdx := baseMonthIdx + k*er.interval
				y := mIdx / 12
				m := mIdx%12 + 1
				if y > MaxSolarYear {
					break
				}
				if (civilDate{y: y, m: m, d: 1}).after(hardEnd) {
					break
				}
				stop := false
				if er.monthMode == MonthByNthWeekday {
					if d, okNth := nthWeekdayInSolarMonth(y, m, er.nthWeek, er.nthWeekday); okNth {
						if accept(d, 0, "") {
							stop = true
						}
					}
				} else {
					monthDays := er.monthDays
					if len(monthDays) == 0 {
						monthDays = []int{c.TargetDay}
					}
					maxD := daysInSolarMonth(y, m)
					seen := make(map[int]bool, len(monthDays))
					for _, rawDay := range monthDays {
						clamped := rawDay
						if clamped > maxD {
							clamped = maxD
						}
						if seen[clamped] {
							continue
						}
						seen[clamped] = true
						if accept(civilDate{y: y, m: m, d: clamped}, 0, "") {
							stop = true
							break
						}
					}
				}
				if stop {
					break
				}
			}
		}

	case FreqYear:
		if c.CalendarType == CalendarLunar {
			k := 0
			if !trackCount && windowStart.after(anchor) {
				winLunar := SolarToLunarInfo(windowStart)
				if winLunar.Year >= c.TargetYear {
					if kJump := (winLunar.Year-c.TargetYear)/er.interval - 2; kJump > 0 {
						k = kJump
					}
				}
			}
			for ; ; k++ {
				ly := c.TargetYear + k*er.interval
				if ly > MaxLunarYear {
					break
				}
				d, label, okDay := lunarToSolarClamped(ly, c.TargetMonth, c.TargetDay, c.TargetLeap)
				if !okDay {
					break
				}
				if accept(d, ly, label) {
					break
				}
			}
		} else {
			months := er.yearMonths
			if len(months) == 0 {
				months = []int{c.TargetMonth}
			}
			k := 0
			if !trackCount && windowStart.after(anchor) {
				if kJump := (windowStart.y-c.TargetYear)/er.interval - 1; kJump > 0 {
					k = kJump
				}
			}
			for ; ; k++ {
				y := c.TargetYear + k*er.interval
				if y > MaxSolarYear {
					break
				}
				if (civilDate{y: y, m: 1, d: 1}).after(hardEnd) {
					break
				}
				stop := false
				for _, m := range months {
					var d civilDate
					var okD bool
					if er.yearMode == YearByNthWeekday {
						d, okD = nthWeekdayInSolarMonth(y, m, er.nthWeek, er.nthWeekday)
					} else {
						clamped := c.TargetDay
						if maxD := daysInSolarMonth(y, m); clamped > maxD {
							clamped = maxD
						}
						d = civilDate{y: y, m: m, d: clamped}
						okD = true
					}
					if !okD {
						continue
					}
					if accept(d, 0, "") {
						stop = true
						break
					}
				}
				if stop {
					break
				}
			}
		}
	}

	return out
}

// Evaluate 根据当前时刻 now 计算倒计时的完整展示态、年数、正数日与仪表盘准入资格。
func Evaluate(c Countdown, now time.Time) Detail {
	loc := now.Location()
	today := civilDateOf(now)
	anchor, _ := anchorDateOf(c)
	startLunar := SolarToLunarInfo(anchor)

	det := Detail{
		Countdown:       c,
		StartLunarLabel: startLunar.FullText,
		NextSolarDate:   c.StartSolarDate,
		NextLunarLabel:  startLunar.ShortText,
	}

	if c.ArchivedAt > 0 {
		det.State = StateArchived
		if nexts := NextOccurrences(c, now, 1, loc); len(nexts) > 0 {
			n := nexts[0]
			det.NextOccurrenceAt = n.At
			det.NextSolarDate = n.Date.String()
			det.NextLunarLabel = n.LunarLabel
			det.DaysRemaining = daysBetween(today, n.Date)
			det.CycleNumber = n.CycleNumber
			det.OccurrenceIndex = n.Index
		} else if c.Recurrence.Mode == RepeatNone &&
			(c.Category == CategoryAnniversary || c.Category == CategoryCountdown) &&
			anchor.before(today) {
			elapsed := daysBetween(anchor, today)
			det.ElapsedDays = elapsed
			det.DaysRemaining = -elapsed
		}
		return det
	}

	nexts := NextOccurrences(c, now, 1, loc)
	if len(nexts) > 0 {
		n := nexts[0]
		diff := daysBetween(today, n.Date)
		det.NextOccurrenceAt = n.At
		det.NextSolarDate = n.Date.String()
		det.NextLunarLabel = n.LunarLabel
		det.DaysRemaining = diff
		det.CycleNumber = n.CycleNumber
		det.OccurrenceIndex = n.Index
		if diff == 0 {
			det.State = StateToday
		} else {
			det.State = StateUpcoming
		}

		// 计算最早提醒时刻
		var maxOff int64
		hasReminder := false
		for _, r := range c.Reminders {
			hasReminder = true
			if off := r.OffsetSec(); off > maxOff {
				maxOff = off
			}
		}
		if hasReminder {
			det.EarliestReminderAt = n.At - maxOff
		}

		// 仪表盘智能上墙规则（优先级：today > soon(<=7d) > reminder > pinned）
		switch {
		case diff == 0:
			det.DashboardEligible = true
			det.DashboardReason = DashboardReasonToday
		case diff <= DashboardSoonDays:
			det.DashboardEligible = true
			det.DashboardReason = DashboardReasonSoon
		case hasReminder && now.Unix() >= det.EarliestReminderAt:
			det.DashboardEligible = true
			det.DashboardReason = DashboardReasonReminder
		case c.Pinned:
			det.DashboardEligible = true
			det.DashboardReason = DashboardReasonPinned
		}
		return det
	}

	// 没有未来发生点：非重复纪念日 / 倒数日自动转正数日，日程 / 非重复生日 / 已耗尽重复规则标已结束
	if c.Recurrence.Mode == RepeatNone &&
		(c.Category == CategoryAnniversary || c.Category == CategoryCountdown) &&
		anchor.before(today) {
		elapsed := daysBetween(anchor, today)
		det.State = StateCountup
		det.ElapsedDays = elapsed
		det.DaysRemaining = -elapsed
		if c.Pinned {
			det.DashboardEligible = true
			det.DashboardReason = DashboardReasonPinned
		}
		return det
	}

	det.State = StateFinished
	return det
}

// PreviewInput 校验入参并返回未来 limit 次触发预览（不落库）。
func PreviewInput(in Input, now time.Time, limit int) ([]PreviewOccurrence, error) {
	c, err := ValidateAndNormalize(in)
	if err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 3
	}
	if limit > 10 {
		limit = 10
	}
	// 预览从锚点与今天的较早者或今天起算：若是未来/当天按 today 起，若是过去单次也展示锚点本身
	occs := NextOccurrences(c, now, limit, now.Location())
	if len(occs) == 0 && c.Recurrence.Mode == RepeatNone {
		anchor, ok := anchorDateOf(c)
		if ok {
			info := SolarToLunarInfo(anchor)
			return []PreviewOccurrence{{
				SolarDate:  anchor.String(),
				TimeOfDay:  c.TimeOfDay,
				LunarLabel: info.ShortText,
				Index:      1,
				At:         occurrenceTimestamp(c, anchor, now.Location()),
			}}, nil
		}
	}
	out := make([]PreviewOccurrence, 0, len(occs))
	for _, o := range occs {
		out = append(out, PreviewOccurrence{
			SolarDate:   o.Date.String(),
			TimeOfDay:   c.TimeOfDay,
			LunarLabel:  o.LunarLabel,
			CycleNumber: o.CycleNumber,
			Index:       o.Index,
			At:          o.At,
		})
	}
	return out, nil
}

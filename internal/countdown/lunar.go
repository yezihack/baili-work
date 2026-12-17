package countdown

import (
	"fmt"
	"sync"

	"github.com/6tail/lunar-go/calendar"
)

// lunarMu 保护 github.com/6tail/lunar-go 内部的包级缓存（calendar.CACHE_YEAR），
// 避免并发调用（如页面查询与后台提醒协程同时跑）触发数据竞争。
var lunarMu sync.Mutex

// LunarInfo 某一自然日对应的农历元数据。
type LunarInfo struct {
	Year      int
	Month     int  // 1..12（正数）
	Day       int  // 1..30
	IsLeap    bool // 是否闰月
	ShortText string
	FullText  string
}

// LunarLeapMonth 返回指定农历年的闰月编号（1..12），无闰月返回 0。
func LunarLeapMonth(year int) int {
	if year < MinLunarYear || year > MaxLunarYear {
		return 0
	}
	lunarMu.Lock()
	defer lunarMu.Unlock()
	ly := calendar.NewLunarYear(year)
	if ly == nil {
		return 0
	}
	return ly.GetLeapMonth()
}

// LunarMonthDays 返回指定农历年、月（含是否闰月）的实际天数（29 或 30）；无效月份返回 0。
func LunarMonthDays(year, month int, isLeap bool) int {
	if year < MinLunarYear || year > MaxLunarYear || month < 1 || month > 12 {
		return 0
	}
	lunarMu.Lock()
	defer lunarMu.Unlock()
	ly := calendar.NewLunarYear(year)
	if ly == nil {
		return 0
	}
	m := month
	if isLeap {
		if ly.GetLeapMonth() != month {
			return 0
		}
		m = -month
	}
	lm := ly.GetMonth(m)
	if lm == nil {
		return 0
	}
	return lm.GetDayCount()
}

// LunarToSolarStrict 严格校验农历年月日（含闰月与当月天数），并转换为公历日期。
func LunarToSolarStrict(year, month, day int, isLeap bool) (civilDate, error) {
	if year < MinLunarYear || year > MaxLunarYear {
		return civilDate{}, fmt.Errorf("农历年份须在 %d~%d 之间", MinLunarYear, MaxLunarYear)
	}
	if month < 1 || month > 12 {
		return civilDate{}, fmt.Errorf("农历月份须在 1~12 之间")
	}
	lunarMu.Lock()
	defer lunarMu.Unlock()

	ly := calendar.NewLunarYear(year)
	if ly == nil {
		return civilDate{}, fmt.Errorf("不支持的农历年份 %d", year)
	}
	signedMonth := month
	if isLeap {
		if ly.GetLeapMonth() != month {
			return civilDate{}, fmt.Errorf("农历 %d 年没有闰 %d 月", year, month)
		}
		signedMonth = -month
	}
	lm := ly.GetMonth(signedMonth)
	if lm == nil {
		return civilDate{}, fmt.Errorf("农历 %d 年不存在该月份", year)
	}
	maxDay := lm.GetDayCount()
	if day < 1 || day > maxDay {
		return civilDate{}, fmt.Errorf("该农历月只有 %d 天，日期 %d 无效", maxDay, day)
	}
	l := calendar.NewLunarFromYmd(year, signedMonth, day)
	s := l.GetSolar()
	return civilDate{y: s.GetYear(), m: s.GetMonth(), d: s.GetDay()}, nil
}

// lunarToSolarClamped 按 ADR-0010 约定的主流回退口径把目标农历日落到指定农历年：
//   - 若 preferLeap=true 且该年恰好存在该闰月，落在该闰月；否则回退到平月；
//   - 若 preferLeap=false，永远只落平月（不因该年有闰月多触发一次）；
//   - 若目标日为三十而该月只有 29 天，自动回退到廿九（当月最后一天）。
func lunarToSolarClamped(year, month, day int, preferLeap bool) (civilDate, string, bool) {
	if year < MinLunarYear || year > MaxLunarYear || month < 1 || month > 12 || day < 1 {
		return civilDate{}, "", false
	}
	lunarMu.Lock()
	defer lunarMu.Unlock()

	ly := calendar.NewLunarYear(year)
	if ly == nil {
		return civilDate{}, "", false
	}
	signedMonth := month
	if preferLeap && ly.GetLeapMonth() == month {
		signedMonth = -month
	}
	lm := ly.GetMonth(signedMonth)
	if lm == nil {
		return civilDate{}, "", false
	}
	clampedDay := day
	if maxDay := lm.GetDayCount(); clampedDay > maxDay {
		clampedDay = maxDay
	}
	l := calendar.NewLunarFromYmd(year, signedMonth, clampedDay)
	s := l.GetSolar()
	shortText := fmt.Sprintf("%s月%s", l.GetMonthInChinese(), l.GetDayInChinese())
	return civilDate{y: s.GetYear(), m: s.GetMonth(), d: s.GetDay()}, shortText, true
}

// SolarToLunarInfo 把公历自然日转换为农历展示信息。
func SolarToLunarInfo(d civilDate) LunarInfo {
	if d.y < MinLunarYear || d.y > MaxLunarYear {
		return LunarInfo{}
	}
	lunarMu.Lock()
	defer lunarMu.Unlock()

	s := calendar.NewSolarFromYmd(d.y, d.m, d.d)
	l := s.GetLunar()
	m := l.GetMonth()
	isLeap := m < 0
	if isLeap {
		m = -m
	}
	shortText := fmt.Sprintf("%s月%s", l.GetMonthInChinese(), l.GetDayInChinese())
	fullText := fmt.Sprintf("%s年%s", l.GetYearInChinese(), shortText)
	return LunarInfo{
		Year:      l.GetYear(),
		Month:     m,
		Day:       l.GetDay(),
		IsLeap:    isLeap,
		ShortText: shortText,
		FullText:  fullText,
	}
}

package app

import (
	"fmt"
	"time"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/yezihack/baili-work/internal/countdown"
)

// CountdownReminderEvent 是倒计时到点时推送给前端应用内弹窗的事件载荷（countdown:remind）。
type CountdownReminderEvent struct {
	ID           int64              `json:"id"`
	Title        string             `json:"title"`
	Category     countdown.Category `json:"category"`
	AllDay       bool               `json:"allDay"`
	OccurrenceAt int64              `json:"occurrenceAt"`
	SolarDate    string             `json:"solarDate"`
	TimeOfDay    string             `json:"timeOfDay"`
	LunarLabel   string             `json:"lunarLabel"`
	CycleNumber  int                `json:"cycleNumber"`
	OffsetSec    int64              `json:"offsetSec"`
	NotifTitle   string             `json:"notifTitle"`
	NotifBody    string             `json:"notifBody"`
}

// checkCountdownReminders 认领当前到点的倒计时提醒并发送系统桌面通知与应用内事件。
func (a *App) checkCountdownReminders(now time.Time) {
	if a.countdown == nil || a.ctx == nil {
		return
	}
	due, err := a.countdown.ClaimDueReminders(now)
	if err != nil {
		a.log.Warn().Err(err).Msg("查询到点倒计时提醒失败")
		return
	}
	loc := a.currentLocale()
	for _, r := range due {
		notifTitle, notifBody := formatCountdownReminderText(loc, r)
		if err := sendDesktopNotification(a.ctx, wailsruntime.NotificationOptions{
			ID:    fmt.Sprintf("countdown-%d-%d-%d", r.CountdownID, r.OccurrenceAt, r.OffsetSec),
			Title: notifTitle,
			Body:  notifBody,
		}); err != nil {
			a.log.Warn().Err(err).Int64("id", r.CountdownID).Msg("发送倒计时系统通知失败")
		}
		emitEvent(a.ctx, "countdown:remind", CountdownReminderEvent{
			ID:           r.CountdownID,
			Title:        r.Title,
			Category:     r.Category,
			AllDay:       r.AllDay,
			OccurrenceAt: r.OccurrenceAt,
			SolarDate:    r.SolarDate,
			TimeOfDay:    r.TimeOfDay,
			LunarLabel:   r.LunarLabel,
			CycleNumber:  r.CycleNumber,
			OffsetSec:    r.OffsetSec,
			NotifTitle:   notifTitle,
			NotifBody:    notifBody,
		})
	}
}

func formatCountdownReminderText(locale string, r countdown.DueReminder) (string, string) {
	cat := countdownCategoryLabel(locale, r.Category)
	lead := countdownLeadLabel(locale, r.OffsetSec)
	when := r.SolarDate
	if !r.AllDay && r.TimeOfDay != "" {
		when = r.SolarDate + " " + r.TimeOfDay
	}

	cycleSuffix := ""
	if r.CycleNumber > 0 {
		switch {
		case r.Category == countdown.CategoryBirthday:
			switch locale {
			case LocaleEn:
				cycleSuffix = fmt.Sprintf(" (turns %d)", r.CycleNumber)
			case LocaleJa:
				cycleSuffix = fmt.Sprintf("（%d 歳）", r.CycleNumber)
			default:
				cycleSuffix = fmt.Sprintf("（满 %d 岁）", r.CycleNumber)
			}
		case r.Category == countdown.CategoryAnniversary:
			switch locale {
			case LocaleEn:
				cycleSuffix = fmt.Sprintf(" (Year %d)", r.CycleNumber)
			case LocaleJa:
				cycleSuffix = fmt.Sprintf("（%d 周年）", r.CycleNumber)
			default:
				cycleSuffix = fmt.Sprintf("（第 %d 周年）", r.CycleNumber)
			}
		}
	}

	switch locale {
	case LocaleEn:
		return fmt.Sprintf("%s Reminder", cat), fmt.Sprintf("%s%s · %s · %s", r.Title, cycleSuffix, lead, when)
	case LocaleJa:
		return fmt.Sprintf("%sリマインダー", cat), fmt.Sprintf("%s%s · %s · %s", r.Title, cycleSuffix, lead, when)
	default:
		return fmt.Sprintf("%s提醒", cat), fmt.Sprintf("%s%s · %s · %s", r.Title, cycleSuffix, lead, when)
	}
}

func countdownCategoryLabel(locale string, c countdown.Category) string {
	switch locale {
	case LocaleEn:
		switch c {
		case countdown.CategorySchedule:
			return "Schedule"
		case countdown.CategoryAnniversary:
			return "Anniversary"
		case countdown.CategoryBirthday:
			return "Birthday"
		default:
			return "Countdown"
		}
	case LocaleJa:
		switch c {
		case countdown.CategorySchedule:
			return "予定"
		case countdown.CategoryAnniversary:
			return "記念日"
		case countdown.CategoryBirthday:
			return "誕生日"
		default:
			return "カウントダウン"
		}
	default:
		switch c {
		case countdown.CategorySchedule:
			return "日程"
		case countdown.CategoryAnniversary:
			return "纪念日"
		case countdown.CategoryBirthday:
			return "生日"
		default:
			return "倒数日"
		}
	}
}

func countdownLeadLabel(locale string, offsetSec int64) string {
	if offsetSec <= 0 {
		switch locale {
		case LocaleEn:
			return "Starting now"
		case LocaleJa:
			return "開始時刻です"
		default:
			return "已到时间"
		}
	}
	if offsetSec%(7*86400) == 0 {
		w := offsetSec / (7 * 86400)
		switch locale {
		case LocaleEn:
			if w == 1 {
				return "In 1 week"
			}
			return fmt.Sprintf("In %d weeks", w)
		case LocaleJa:
			return fmt.Sprintf("あと %d 週間", w)
		default:
			return fmt.Sprintf("还有 %d 周", w)
		}
	}
	if offsetSec%86400 == 0 {
		d := offsetSec / 86400
		switch locale {
		case LocaleEn:
			if d == 1 {
				return "In 1 day"
			}
			return fmt.Sprintf("In %d days", d)
		case LocaleJa:
			return fmt.Sprintf("あと %d 日", d)
		default:
			return fmt.Sprintf("还有 %d 天", d)
		}
	}
	if offsetSec%3600 == 0 {
		h := offsetSec / 3600
		switch locale {
		case LocaleEn:
			if h == 1 {
				return "In 1 hour"
			}
			return fmt.Sprintf("In %d hours", h)
		case LocaleJa:
			return fmt.Sprintf("あと %d 時間", h)
		default:
			return fmt.Sprintf("还有 %d 小时", h)
		}
	}
	m := offsetSec / 60
	switch locale {
	case LocaleEn:
		return fmt.Sprintf("In %d min", m)
	case LocaleJa:
		return fmt.Sprintf("あと %d 分", m)
	default:
		return fmt.Sprintf("还有 %d 分钟", m)
	}
}

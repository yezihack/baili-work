/**
 * 倒计时展示格式化辅助（依赖 i18n t()，供主页面、弹窗、仪表盘卡片与日历复用）。
 */
import { t } from '@/i18n'
import type {
  CountdownCategory,
  CountdownDetail,
  CountdownRecurrenceRule,
  CountdownReminder,
} from '@/types/countdown'
import { LUNAR_DAY_NAMES, LUNAR_MONTH_NAMES } from '@/utils/countdown-rules'

export interface CategoryStyle {
  label: string
  barClass: string
  badgeClass: string
  dotStyle: string
  accentVar: string
}

export function categoryStyle(category: CountdownCategory): CategoryStyle {
  switch (category) {
    case 'birthday':
      return {
        label: t('countdown.category.birthday'),
        barClass: 'cat-bar--birthday',
        badgeClass: 'cat-badge--birthday',
        dotStyle: 'background: rgb(var(--ac-rose-400))',
        accentVar: '--ac-rose-400',
      }
    case 'anniversary':
      return {
        label: t('countdown.category.anniversary'),
        barClass: 'cat-bar--anniversary',
        badgeClass: 'cat-badge--anniversary',
        dotStyle: 'background: rgb(var(--ac-amber-400))',
        accentVar: '--ac-amber-400',
      }
    case 'schedule':
      return {
        label: t('countdown.category.schedule'),
        barClass: 'cat-bar--schedule',
        badgeClass: 'cat-badge--schedule',
        dotStyle: 'background: rgb(var(--ac-emerald-400))',
        accentVar: '--ac-emerald-400',
      }
    default:
      return {
        label: t('countdown.category.countdown'),
        barClass: 'cat-bar--countdown',
        badgeClass: 'cat-badge--countdown',
        dotStyle: 'background: rgb(var(--ac-sky-300))',
        accentVar: '--ac-sky-300',
      }
  }
}

export function formatReminderText(rem: CountdownReminder): string {
  switch (rem.preset) {
    case 'at_start':
      return t('countdown.rem.at_start')
    case '5m':
      return t('countdown.rem.5m')
    case '10m':
      return t('countdown.rem.10m')
    case '15m':
      return t('countdown.rem.15m')
    case '30m':
      return t('countdown.rem.30m')
    case '1h':
      return t('countdown.rem.1h')
    case '1d':
      return t('countdown.rem.1d')
    case '2d':
      return t('countdown.rem.2d')
    case '1w':
      return t('countdown.rem.1w')
    default: {
      if (!rem.value || rem.value <= 0) return t('countdown.rem.at_start')
      switch (rem.unit) {
        case 'minute':
          return t('countdown.rem.custom.minute', { n: rem.value })
        case 'hour':
          return t('countdown.rem.custom.hour', { n: rem.value })
        case 'day':
          return t('countdown.rem.custom.day', { n: rem.value })
        case 'week':
          return t('countdown.rem.custom.week', { n: rem.value })
        default:
          return t('countdown.rem.at_start')
      }
    }
  }
}

export function weekdayShortLabel(wd: number): string {
  switch (wd) {
    case 1:
      return t('countdown.wd.1')
    case 2:
      return t('countdown.wd.2')
    case 3:
      return t('countdown.wd.3')
    case 4:
      return t('countdown.wd.4')
    case 5:
      return t('countdown.wd.5')
    case 6:
      return t('countdown.wd.6')
    default:
      return t('countdown.wd.7')
  }
}

export function nthWeekLabel(nth: number): string {
  switch (nth) {
    case 1:
      return t('countdown.nth.1')
    case 2:
      return t('countdown.nth.2')
    case 3:
      return t('countdown.nth.3')
    case 4:
      return t('countdown.nth.4')
    default:
      return t('countdown.nth.-1')
  }
}

export function formatRecurrenceSummary(
  rule: CountdownRecurrenceRule,
  calendarType: 'solar' | 'lunar',
): string {
  if (!rule || rule.mode === 'none') return t('countdown.repeat.none')
  const n = Math.max(1, rule.interval || 1)
  let base = ''

  switch (rule.mode) {
    case 'daily':
      base = t('countdown.repeat.daily')
      break
    case 'weekdays':
      base = t('countdown.repeat.weekdays')
      break
    case 'monthly':
      base = t('countdown.repeat.monthly')
      break
    case 'yearly':
      base = t('countdown.repeat.yearly')
      break
    case 'custom':
      if (rule.freq === 'day') {
        base = n === 1 ? t('countdown.repeat.daily') : t('countdown.repeat.everyNDay', { n })
      } else if (rule.freq === 'week') {
        const days = (rule.weekdays || []).map(weekdayShortLabel).join('/')
        base = t('countdown.repeat.everyNWeek', { n, days })
      } else if (rule.freq === 'month') {
        if (rule.monthMode === 'by_nth_weekday') {
          base = t('countdown.repeat.everyNMonthNth', {
            n,
            nth: nthWeekLabel(rule.nthWeek || 1),
            wd: weekdayShortLabel(rule.nthWeekday || 1),
          })
        } else {
          const days = (rule.monthDays || [])
            .map((d) => (calendarType === 'lunar' ? (LUNAR_DAY_NAMES[d - 1] ?? String(d)) : t('countdown.form.dayUnit', { d })))
            .join('/')
          base = t('countdown.repeat.everyNMonthDays', { n, days })
        }
      } else if (rule.freq === 'year') {
        const months = (rule.yearMonths || [])
          .map((m) => (calendarType === 'lunar' ? (LUNAR_MONTH_NAMES[m - 1] ?? String(m)) : t('countdown.form.monthUnit', { m })))
          .join('/')
        if (rule.yearMode === 'by_nth_weekday') {
          base = t('countdown.repeat.everyNYearNth', {
            n,
            months,
            nth: nthWeekLabel(rule.nthWeek || 1),
            wd: weekdayShortLabel(rule.nthWeekday || 1),
          })
        } else {
          base = n === 1 && (rule.yearMonths?.length ?? 0) <= 1
            ? t('countdown.repeat.yearly')
            : t('countdown.repeat.everyNYearMonths', { n, months })
        }
      }
      break
  }

  const parts = [base]
  if (calendarType === 'lunar') {
    parts.push(t('countdown.calendar.lunar'))
  }
  if (rule.endType === 'until' && rule.endUntil) {
    parts.push(t('countdown.repeat.endUntil', { date: rule.endUntil }))
  } else if (rule.endType === 'count' && rule.endCount) {
    parts.push(t('countdown.repeat.endCount', { count: rule.endCount }))
  }
  return parts.join(' · ')
}

export function formatCycleBadge(item: Pick<CountdownDetail, 'category' | 'cycleNumber'>): string {
  if (!item.cycleNumber || item.cycleNumber <= 0) return ''
  if (item.category === 'birthday') {
    return t('countdown.ageBadge', { n: item.cycleNumber })
  }
  if (item.category === 'anniversary') {
    return t('countdown.anniversaryBadge', { n: item.cycleNumber })
  }
  return ''
}

/** 格式化今天具体时刻倒计时的实时剩余 HH:MM / 多少分钟（仅用于 state === 'today' 且 !allDay） */
export function formatTodayTimeRemaining(nextOccurrenceAt: number, nowMs: number): string {
  const diffSec = Math.max(0, nextOccurrenceAt - Math.floor(nowMs / 1000))
  if (diffSec < 60) return t('time.dueSoon')
  const mins = Math.ceil(diffSec / 60)
  if (mins < 60) return t('time.spanMin', { m: mins })
  const h = Math.floor(mins / 60)
  const m = mins % 60
  return m > 0 ? t('time.spanHourMin', { h, m }) : t('time.spanHour', { h })
}

export function formatCompactCountdown(item: CountdownDetail, nowMs: number): string {
  if (item.state === 'archived') return t('countdown.state.archived')
  if (item.state === 'finished') return t('countdown.state.finished')
  if (item.state === 'countup') return t('countdown.countup.days', { days: item.elapsedDays })
  if (item.state === 'today') {
    if (!item.allDay && item.nextOccurrenceAt > 0) {
      return formatTodayTimeRemaining(item.nextOccurrenceAt, nowMs)
    }
    return t('countdown.daysLeft.today')
  }
  if (item.daysRemaining === 1) return t('countdown.daysLeft.tomorrow')
  return t('countdown.daysLeft.inDays', { days: item.daysRemaining })
}

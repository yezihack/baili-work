/**
 * 人性化相对时间与截止倒计时（随当前界面语言响应式输出中 / 英 / 日文案）。
 */
import { t } from '@/i18n'

export function relativeTime(ts: number): string {
  if (!ts || ts <= 0) return ''
  const diff = Math.floor(Date.now() / 1000) - ts
  if (diff < 60) return t('time.justNow')
  if (diff < 3600) return t('time.minutesAgo', { n: Math.floor(diff / 60) })
  if (diff < 86400) return t('time.hoursAgo', { n: Math.floor(diff / 3600) })
  const days = Math.floor(diff / 86400)
  if (days === 1) return t('time.yesterday')
  if (days === 2) return t('time.twoDaysAgo')
  if (days < 30) return t('time.daysAgo', { n: days })
  if (days < 365) return t('time.monthsAgo', { n: Math.floor(days / 30) })
  return t('time.yearsAgo', { n: Math.floor(days / 365) })
}

/** 倒计时语气：已逾期 / 一小时内 / 一天内 / 更远 */
export type DueTone = 'overdue' | 'urgent' | 'soon' | 'later'

export interface DueCountdown {
  text: string
  diffMs: number
  tone: DueTone
}

const MINUTE = 60_000
const HOUR = 3_600_000
const DAY = 86_400_000

function humanSpan(ms: number): string {
  if (ms < MINUTE) return t('time.lessThanMin')
  if (ms < HOUR) return t('time.spanMin', { m: Math.floor(ms / MINUTE) })
  if (ms < DAY) {
    const h = Math.floor(ms / HOUR)
    const m = Math.floor((ms % HOUR) / MINUTE)
    return h < 3 && m > 0 ? t('time.spanHourMin', { h, m }) : t('time.spanHour', { h })
  }
  if (ms < 60 * DAY) {
    const d = Math.floor(ms / DAY)
    const h = Math.floor((ms % DAY) / HOUR)
    return d < 3 && h > 0 ? t('time.spanDayHour', { d, h }) : t('time.spanDay', { d })
  }
  if (ms < 365 * DAY) return t('time.spanMonth', { n: Math.floor(ms / (30 * DAY)) })
  return t('time.spanYear', { n: Math.floor(ms / (365 * DAY)) })
}

export function dueCountdown(dueAt: number, now: number = Date.now()): DueCountdown | null {
  if (!dueAt || dueAt <= 0) return null
  const diffMs = dueAt * 1000 - now
  const abs = Math.abs(diffMs)
  let tone: DueTone
  if (diffMs < 0) tone = 'overdue'
  else if (diffMs <= HOUR) tone = 'urgent'
  else if (diffMs <= DAY) tone = 'soon'
  else tone = 'later'

  let text: string
  if (abs < MINUTE) {
    text = diffMs < 0 ? t('time.justOverdue') : t('time.dueSoon')
  } else {
    text = diffMs < 0 ? t('time.overdueBy', { span: humanSpan(abs) }) : t('time.remainBy', { span: humanSpan(abs) })
  }
  return { text, diffMs, tone }
}

export function formatDueAt(ts: number): string {
  if (!ts || ts <= 0) return ''
  const d = new Date(ts * 1000)
  const now = new Date()
  const hm = `${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`
  const tomorrow = new Date(now)
  tomorrow.setDate(now.getDate() + 1)
  if (d.toDateString() === now.toDateString()) return t('time.todayAt', { hm })
  if (d.toDateString() === tomorrow.toDateString()) return t('time.tomorrowAt', { hm })
  if (d.getFullYear() === now.getFullYear()) {
    return t('time.mdAt', { m: d.getMonth() + 1, d: d.getDate(), hm })
  }
  return t('time.ymdAt', { y: d.getFullYear(), m: d.getMonth() + 1, d: d.getDate(), hm })
}

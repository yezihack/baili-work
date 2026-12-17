/**
 * 修行模块的自然日工具。
 *
 * 预览服务用它生成完成记账的幂等键（任务ID + 完成自然日），修行页用它把流水
 * 按「今天 / 昨天 / 日期」切组并显示时分。放在 utils 里避免两处各写一份。
 * 全部按本地时区计算：与后端 time.Unix(...).Format("2006-01-02") 的口径一致。
 */

import { t } from '@/i18n'

/** 本地自然日 00:00（unix 秒） */
export function dayStartOf(ts: number): number {
  const d = new Date(ts * 1000)
  d.setHours(0, 0, 0, 0)
  return Math.floor(d.getTime() / 1000)
}

/** 自然日键 YYYY-MM-DD，用于完成记账的幂等键 */
export function dayKeyOf(ts: number): string {
  const d = new Date(ts * 1000)
  const mm = String(d.getMonth() + 1).padStart(2, '0')
  const dd = String(d.getDate()).padStart(2, '0')
  return `${d.getFullYear()}-${mm}-${dd}`
}

function pad(n: number): string {
  return String(n).padStart(2, '0')
}

function isSameDay(a: Date, b: Date): boolean {
  return (
    a.getFullYear() === b.getFullYear() && a.getMonth() === b.getMonth() && a.getDate() === b.getDate()
  )
}

/** 面向用户的日期标签：今天 / 昨天 / YYYY-MM-DD */
export function dayLabel(ts: number): string {
  const d = new Date(ts * 1000)
  const now = new Date()
  if (isSameDay(d, now)) return t('todo.date.today')
  const yesterday = new Date(now)
  yesterday.setDate(yesterday.getDate() - 1)
  if (isSameDay(d, yesterday)) return t('time.yesterday')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
}

/** 时分 HH:mm */
export function timeLabel(ts: number): string {
  const d = new Date(ts * 1000)
  return `${pad(d.getHours())}:${pad(d.getMinutes())}`
}

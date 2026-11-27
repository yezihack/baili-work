/**
 * 状态带日期副标题：农历 + 节日/节气（有则显示）。
 *
 * 只取农历传统节日与二十四节气，不展示公历节日（如劳动节、感恩节），
 * 与用户侧「节日（传统节日或二十四节气）」的口径一致。
 */
import { Lunar } from 'lunar-javascript'

/**
 * 2026-11-27 → 「十月十九」；节日/节气当日追加后缀：
 * 2026-02-17 → 「正月初一 · 春节」；2026-12-07 → 「十月廿九 · 大雪」。
 * 日期无效时返回空串，由调用方决定占位。
 */
export function describeLunarDay(date) {
  if (!(date instanceof Date) || Number.isNaN(date.getTime())) return ''
  const lunar = Lunar.fromDate(date)
  const text = `${lunar.getMonthInChinese()}月${lunar.getDayInChinese()}`
  const marks = [...lunar.getFestivals()]
  const jieQi = lunar.getJieQi()
  if (jieQi) marks.push(jieQi)
  const unique = [...new Set(marks)]
  return unique.length ? `${text} · ${unique.join(' · ')}` : text
}

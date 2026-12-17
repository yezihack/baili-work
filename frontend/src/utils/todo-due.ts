/**
 * 截止日期的「快捷档位」与日期换算。
 *
 * 日常使用里 90% 的截止就是「今天 / 明天 / 后天」这几档，所以给一排可直接点的
 * 胶囊按钮，点一下即写入，不弹日历、不二次确认；确实要挑具体某天才展开日历。
 *
 * 语义：档位按**自然日边界**算，取当天 23:59:59。
 * 「今天」= 今晚 23:59 到期，而不是「现在 + 24 小时」——否则「今天」会比
 * 「明天」晚同一时刻，两个按钮的差别说不清，也和列表的今日分桶口径对不上。
 */

import { t } from '@/i18n'

export interface DuePreset {
  /** 稳定标识，用于高亮当前档位 */
  key: string
  /** 按钮文案 */
  label: string
  /** 相对今天的天数偏移 */
  days: number
}

const DUE_PRESET_SPECS: ReadonlyArray<{ key: string; days: number }> = [
  { key: 'today', days: 0 },
  { key: 'tomorrow', days: 1 },
  { key: 'dayAfter', days: 2 },
]

/** 三档快捷截止，顺序即展示顺序（通过 getter 实时反映当前语言） */
export const DUE_PRESETS: DuePreset[] = DUE_PRESET_SPECS.map((spec) => ({
  key: spec.key,
  days: spec.days,
  get label() {
    return t(`todo.due.preset.${spec.key}`)
  },
}))

/** 响应式返回当前语言的快捷截止档位 */
export function getDuePresets(): DuePreset[] {
  return DUE_PRESET_SPECS.map((spec) => ({
    key: spec.key,
    days: spec.days,
    label: t(`todo.due.preset.${spec.key}`),
  }))
}

/** 把某个日期压到当天 23:59:59，返回 unix 秒 */
function endOfDay(d: Date): number {
  const end = new Date(d.getFullYear(), d.getMonth(), d.getDate(), 23, 59, 59, 0)
  return Math.floor(end.getTime() / 1000)
}

/**
 * 由「相对今天的天数」算出 dueAt（unix 秒），落在目标日 23:59:59。
 * 用 setDate 而不是加减 86400 秒，跨月 / 跨年由 Date 自己处理。
 */
export function dueAtFromDayOffset(days: number, nowMs: number = Date.now()): number {
  const d = new Date(nowMs)
  d.setDate(d.getDate() + days)
  return endOfDay(d)
}

/** 由具体年月日算出 dueAt（unix 秒），落在该日 23:59:59 */
export function dueAtFromDate(year: number, month: number, day: number): number {
  return endOfDay(new Date(year, month - 1, day))
}

/** 同一天的判定键（年月日压成一个整数），避开时区与字符串格式差异 */
export function dayKeyOfDate(d: Date): number {
  return d.getFullYear() * 10000 + (d.getMonth() + 1) * 100 + d.getDate()
}

/**
 * 判断某个 dueAt 落在哪一档（按自然日比较，不看时分）。
 * 不是今天 / 明天 / 后天（含已过期、更远的日子、未设置）返回 null，
 * 表示三个快捷按钮都不点亮。
 */
export function presetOfDueAt(dueAt: number, nowMs: number = Date.now()): string | null {
  if (!dueAt || dueAt <= 0) return null
  const target = dayKeyOfDate(new Date(dueAt * 1000))
  for (const p of DUE_PRESETS) {
    const d = new Date(nowMs)
    d.setDate(d.getDate() + p.days)
    if (dayKeyOfDate(d) === target) return p.key
  }
  return null
}

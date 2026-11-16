/**
 * 截止时间的「档位」定义。
 *
 * 原实现用日期选择器弹日历、精确到分钟；日常使用里绝大多数场景只是「几天内做完」，
 * 所以改为一排可直接点击的档位：点一下即写入 dueAt = 当前时刻 + N 天，
 * 不再需要打开日历、也不再弹二次确认。
 *
 * 语义注意：档位是「从点击时刻起算的滚动时长」，不是自然日边界。
 * 因此「1天内」= 现在 + 24 小时，而不是今天 23:59。
 */

/** 一天对应的秒数 */
export const DAY_SECONDS = 86400

export interface DuePreset {
  /** 稳定标识，用于高亮当前档位 */
  key: string
  /** 按钮文案 */
  label: string
  /** 起算天数 */
  days: number
}

/** 五档截止时间，顺序即展示顺序 */
export const DUE_PRESETS: DuePreset[] = [
  { key: 'd1', label: '1天内', days: 1 },
  { key: 'd2', label: '2天内', days: 2 },
  { key: 'd3', label: '3天内', days: 3 },
  { key: 'w1', label: '1周内', days: 7 },
  { key: 'm1', label: '1个月内', days: 30 },
]

/** 由档位天数算出 dueAt（unix 秒），以 nowMs 为起算基准 */
export function dueAtFromPreset(days: number, nowMs: number = Date.now()): number {
  return Math.floor(nowMs / 1000) + days * DAY_SECONDS
}

/**
 * 判断某个 dueAt 当前落在哪一档：取「剩余天数 ≤ 档位天数」的第一个档位。
 * 已过期或未设置返回 null，表示不点亮任何档位。
 */
export function presetOfRemaining(dueAt: number, nowMs: number = Date.now()): string | null {
  if (!dueAt) return null
  const remainDays = (dueAt - Math.floor(nowMs / 1000)) / DAY_SECONDS
  if (remainDays <= 0) return null
  for (const p of DUE_PRESETS) {
    if (remainDays <= p.days) return p.key
  }
  return null
}

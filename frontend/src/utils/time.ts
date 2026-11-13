/**
 * 人性化相对时间：把 unix 秒转成「刚刚 / x 分钟前 / x 小时前 / 昨天 / 前天 / x 天前 …」。
 * 纯函数，不依赖 Vue，便于单测与复用。
 */

export function relativeTime(ts: number): string {
  if (!ts || ts <= 0) return ''
  const diff = Math.floor(Date.now() / 1000) - ts
  if (diff < 60) return '刚刚'
  if (diff < 3600) return `${Math.floor(diff / 60)} 分钟前`
  if (diff < 86400) return `${Math.floor(diff / 3600)} 小时前`
  const days = Math.floor(diff / 86400)
  if (days === 1) return '昨天'
  if (days === 2) return '前天'
  if (days < 30) return `${days} 天前`
  if (days < 365) return `${Math.floor(days / 30)} 个月前`
  return `${Math.floor(days / 365)} 年前`
}

/** 倒计时语气：已逾期 / 一小时内 / 一天内 / 更远 */
export type DueTone = 'overdue' | 'urgent' | 'soon' | 'later'

export interface DueCountdown {
  /** 面向用户的一句话，如「还剩 3 小时」「已逾期 2 天」 */
  text: string
  /** 距截止的毫秒数，负数表示已超过 */
  diffMs: number
  /** 语气档位，供 UI 上色 */
  tone: DueTone
}

const MINUTE = 60_000
const HOUR = 3_600_000
const DAY = 86_400_000

/** 把毫秒差转成「3 天 2 小时」这类不带方向的中文时长 */
function humanSpan(ms: number): string {
  if (ms < MINUTE) return '不到 1 分钟'
  if (ms < HOUR) return `${Math.floor(ms / MINUTE)} 分钟`
  if (ms < DAY) {
    const h = Math.floor(ms / HOUR)
    const m = Math.floor((ms % HOUR) / MINUTE)
    // 只剩几小时时带上分钟更实用（「还剩 2 小时 15 分」）
    return h < 3 && m > 0 ? `${h} 小时 ${m} 分` : `${h} 小时`
  }
  if (ms < 60 * DAY) {
    const d = Math.floor(ms / DAY)
    const h = Math.floor((ms % DAY) / HOUR)
    return d < 3 && h > 0 ? `${d} 天 ${h} 小时` : `${d} 天`
  }
  if (ms < 365 * DAY) return `${Math.floor(ms / (30 * DAY))} 个月`
  return `${Math.floor(ms / (365 * DAY))} 年`
}

/**
 * 截止时间的人性化倒计时：未到期给「还剩 X」，已过期给「已逾期 X」。
 * dueAt<=0（未设截止）返回 null，由调用方决定是否占位。
 */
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
    text = diffMs < 0 ? '刚刚逾期' : '马上到期'
  } else {
    text = diffMs < 0 ? `已逾期 ${humanSpan(abs)}` : `还剩 ${humanSpan(abs)}`
  }
  return { text, diffMs, tone }
}

/** 截止时刻的绝对展示：今天 / 明天 / 11月20日 + 时分，供 tooltip 与编辑区使用 */
export function formatDueAt(ts: number): string {
  if (!ts || ts <= 0) return ''
  const d = new Date(ts * 1000)
  const now = new Date()
  const hm = `${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`
  const tomorrow = new Date(now)
  tomorrow.setDate(now.getDate() + 1)
  if (d.toDateString() === now.toDateString()) return `今天 ${hm}`
  if (d.toDateString() === tomorrow.toDateString()) return `明天 ${hm}`
  if (d.getFullYear() === now.getFullYear()) return `${d.getMonth() + 1}月${d.getDate()}日 ${hm}`
  return `${d.getFullYear()}年${d.getMonth() + 1}月${d.getDate()}日 ${hm}`
}

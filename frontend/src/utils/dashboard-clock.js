/**
 * 仪表盘状态带的时钟、运行时长与快照新鲜度规则。
 *
 * 用 .js + .d.ts 而不是 .ts，是为了让 node:test 能直接引用同一份规则做断言
 * （与 game-rules.js 同样的约定）。纯函数，不依赖 Vue。
 */

/** Go 侧 time.Now().Format("2006-01-02 15:04:05") 的解析；失败返回 null */
export function parseServerTime(text) {
  if (typeof text !== 'string') return null
  const m = /^(\d{4})-(\d{2})-(\d{2}) (\d{2}):(\d{2}):(\d{2})/.exec(text)
  if (!m) return null
  const ms = new Date(
    Number(m[1]), Number(m[2]) - 1, Number(m[3]),
    Number(m[4]), Number(m[5]), Number(m[6]),
  ).getTime()
  return Number.isNaN(ms) ? null : ms
}

/** 毫秒时间戳 → 本地时区的 2026-11-27 09:09:18（与后端同机时区） */
export function formatClockTime(ms) {
  if (typeof ms !== 'number' || !Number.isFinite(ms)) return '——'
  const d = new Date(ms)
  const p = (n) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}:${p(d.getSeconds())}`
}

/** 运行时长：支持 zh-CN（默认）/ en / ja 口语化档位 */
export function fmtUptime(sec, locale = 'zh-CN') {
  if (!sec || sec < 0) return '—'
  const d = Math.floor(sec / 86400)
  const h = Math.floor((sec % 86400) / 3600)
  const m = Math.floor((sec % 3600) / 60)
  const s = Math.floor(sec % 60)
  if (locale === 'en') {
    if (d > 0) return `${d}d ${h}h`
    if (h > 0) return `${h}h ${m}m`
    if (m > 0) return `${m}m ${s}s`
    return `${s}s`
  }
  if (locale === 'ja') {
    if (d > 0) return `${d}日${h}時間`
    if (h > 0) return `${h}時間${m}分`
    if (m > 0) return `${m}分${s}秒`
    return `${s}秒`
  }
  if (d > 0) return `${d}天${h}时`
  if (h > 0) return `${h}时${m}分`
  if (m > 0) return `${m}分${s}秒`
  return `${s}秒`
}

/** YYYY-MM-DD → UTC 天数序号，避免本地时区与夏令时干扰自然日比较 */
function dayNumber(dateStr) {
  const m = /^(\d{4})-(\d{2})-(\d{2})/.exec(dateStr || '')
  if (!m) return null
  const ms = Date.UTC(Number(m[1]), Number(m[2]) - 1, Number(m[3]))
  return Number.isNaN(ms) ? null : ms / 86_400_000
}

/**
 * 快照新鲜度：按自然日对比，而不是「经过小时数 / 24」取整。
 * 最新快照是昨天时必须显示「昨天」，不能沿用「今日已更新」。
 */
export function snapshotFreshness(latestDate, todayDate, locale = 'zh-CN') {
  const latest = dayNumber(latestDate)
  const today = dayNumber(todayDate)
  if (latest === null || today === null) {
    const label = locale === 'en' ? 'Date unverified' : locale === 'ja' ? '日付未確認' : '日期待核对'
    return { label, stale: true }
  }
  const diff = today - latest
  if (diff === 0) {
    const label = locale === 'en' ? 'Updated today' : locale === 'ja' ? '本日更新済み' : '今日已更新'
    return { label, stale: false }
  }
  if (diff === 1) {
    const label = locale === 'en' ? 'Yesterday' : locale === 'ja' ? '昨日' : '昨天'
    return { label, stale: true }
  }
  if (diff > 1) {
    const label =
      locale === 'en'
        ? `${diff}d behind`
        : locale === 'ja'
          ? `${diff}日未更新`
          : `已 ${diff} 天未更新`
    return { label, stale: true }
  }
  const label = locale === 'en' ? 'Date unverified' : locale === 'ja' ? '日付未確認' : '日期待核对'
  return { label, stale: true }
}

/**
 * Notion 风格笔记工作台的纯函数层：
 *   - 侧栏按最近更新时间时间分层（今天 / 近 7 天 / 近 30 天 / 更早）
 *   - 正文字数与阅读时长估算（兼顾中文汉字与英文单词）
 *   - 标签确定性配色档位（温和克制的 Notion 胶囊色）
 *   - 斜杠命令过滤与入门模板构建
 */

// @ts-check

const DAY_SEC = 86400

/** @type {readonly ['today', 'week', 'month', 'earlier']} */
export const NOTE_TIME_GROUP_ORDER = Object.freeze(['today', 'week', 'month', 'earlier'])

/** @type {readonly ['amber', 'sky', 'emerald', 'violet', 'rose', 'slate']} */
export const NOTE_TAG_TONES = Object.freeze(['amber', 'sky', 'emerald', 'violet', 'rose', 'slate'])

/**
 * 计算一条笔记的侧栏时间分组（基于 updatedAt 相对今天 00:00 的天数）。
 * @param {number} updatedAt unix 秒
 * @param {number} [nowMs]
 * @returns {'today' | 'week' | 'month' | 'earlier'}
 */
export function classifyNoteTimeGroup(updatedAt, nowMs = Date.now()) {
  if (!updatedAt || updatedAt <= 0) return 'earlier'
  const nowDate = new Date(nowMs)
  const todayStartSec = Math.floor(
    new Date(nowDate.getFullYear(), nowDate.getMonth(), nowDate.getDate()).getTime() / 1000,
  )
  if (updatedAt >= todayStartSec) return 'today'
  const daysAgo = (todayStartSec - updatedAt) / DAY_SEC
  if (daysAgo < 7) return 'week'
  if (daysAgo < 30) return 'month'
  return 'earlier'
}

/**
 * 将笔记列表按更新时间分层，仅返回非空分组，保持组内原有倒序。
 * @template {{ updatedAt: number }} T
 * @param {T[]} items
 * @param {number} [nowMs]
 * @returns {Array<{ key: 'today' | 'week' | 'month' | 'earlier', items: T[] }>}
 */
export function groupNotesByTime(items, nowMs = Date.now()) {
  /** @type {Record<'today' | 'week' | 'month' | 'earlier', T[]>} */
  const buckets = { today: [], week: [], month: [], earlier: [] }
  for (const item of Array.isArray(items) ? items : []) {
    if (!item) continue
    buckets[classifyNoteTimeGroup(item.updatedAt, nowMs)].push(item)
  }
  return NOTE_TIME_GROUP_ORDER.map((key) => ({ key, items: buckets[key] })).filter(
    (g) => g.items.length > 0,
  )
}

/**
 * 统计 Markdown 正文的有效字数（中文汉字逐字计 + 拉丁/数字词按词计）与预计阅读分钟数。
 * 忽略图片链接与常见 Markdown 语法符号，贴近真实阅读体验。
 * @param {string} body
 * @returns {{ words: number, lines: number, readMinutes: number }}
 */
export function noteReadingMetrics(body) {
  if (typeof body !== 'string' || body.trim() === '') {
    return { words: 0, lines: 0, readMinutes: 0 }
  }
  const lines = body.replace(/\r/g, '').split('\n').length
  const cleaned = body
    .replace(/!\[[^\]]*\]\([^)]*\)/g, ' ')
    .replace(/\[([^\]]+)\]\([^)]*\)/g, '$1')
    .replace(/```[^\n]*/g, ' ')
    .replace(/[#>*`~_\-|]/g, ' ')
  const cjk = (cleaned.match(/[\u4e00-\u9fff\u3040-\u30ff\uac00-\ud7af]/g) || []).length
  const latin = (cleaned.replace(/[\u4e00-\u9fff\u3040-\u30ff\uac00-\ud7af]/g, ' ').match(/[A-Za-z0-9]+/g) || [])
    .length
  const words = cjk + latin
  const readMinutes = words > 0 ? Math.max(1, Math.ceil(words / 320)) : 0
  return { words, lines, readMinutes }
}

/**
 * 为标签名映射稳定的 Notion 柔和色系（相同标签永远保持同一颜色）。
 * @param {string} tag
 * @returns {'amber' | 'sky' | 'emerald' | 'violet' | 'rose' | 'slate'}
 */
export function noteTagTone(tag) {
  const s = String(tag || '').trim().toLowerCase()
  if (!s) return 'slate'
  let hash = 0
  for (let i = 0; i < s.length; i++) {
    hash = (hash * 31 + s.charCodeAt(i)) >>> 0
  }
  return NOTE_TAG_TONES[hash % NOTE_TAG_TONES.length]
}

/**
 * 过滤斜杠命令清单（支持按标题、别名、中文关键词模糊匹配）。
 * @template {{ id: string, label: string, description: string, keywords: string[] }} T
 * @param {T[]} commands
 * @param {string} query
 * @returns {T[]}
 */
export function filterSlashCommands(commands, query) {
  const q = String(query || '').trim().toLowerCase()
  if (!q) return commands
  return commands.filter((cmd) => {
    if (cmd.id.toLowerCase().includes(q)) return true
    if (cmd.label.toLowerCase().includes(q)) return true
    if (cmd.description.toLowerCase().includes(q)) return true
    return cmd.keywords.some((kw) => kw.toLowerCase().includes(q))
  })
}

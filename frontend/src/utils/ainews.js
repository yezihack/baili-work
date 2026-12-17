/**
 * AI 新闻模块纯工具函数（不依赖 Vue / Wails，供视图与 Node 单测共用）。
 */

function normLocale(locale) {
  return locale === 'en' || locale === 'ja' ? locale : 'zh-CN'
}

function pickLabel(entry, locale) {
  const loc = normLocale(locale)
  return entry[loc] ?? entry['zh-CN']
}

const CATEGORY_MAP = {
  'ai-models': { labels: { 'zh-CN': '模型', en: 'Models', ja: 'モデル' }, tone: 'brand' },
  'ai-products': { labels: { 'zh-CN': '产品', en: 'Products', ja: '製品' }, tone: 'sky' },
  industry: { labels: { 'zh-CN': '行业', en: 'Industry', ja: '業界' }, tone: 'amber' },
  paper: { labels: { 'zh-CN': '论文', en: 'Papers', ja: '論文' }, tone: 'violet' },
  tip: { labels: { 'zh-CN': '教程', en: 'Guides', ja: 'ガイド' }, tone: 'emerald' },
  opinion: { labels: { 'zh-CN': '观点', en: 'Opinions', ja: 'オピニオン' }, tone: 'rose' },
}

const UNCATEGORIZED_LABELS = { 'zh-CN': '未分类', en: 'Uncategorized', ja: '未分類' }

/**
 * 将 AIHOT 分类键转为对应语言的展示名与视觉色系（默认简体中文，兼容单测）。
 * 按 OpenAPI 约定宽容未知字符串，未来服务端新增分类时不崩溃。
 */
export function categoryMeta(category, locale = 'zh-CN') {
  const key = typeof category === 'string' ? category.trim() : ''
  if (!key) return { label: pickLabel(UNCATEGORIZED_LABELS, locale), tone: 'neutral' }
  const found = CATEGORY_MAP[key]
  if (!found) return { label: key, tone: 'neutral' }
  return { label: pickLabel(found.labels, locale), tone: found.tone }
}

const SEARCH_ERROR_TOO_SHORT = {
  'zh-CN': '搜索关键词至少需要 2 个字符',
  en: 'Search keyword must be at least 2 characters',
  ja: '検索キーワードは2文字以上で入力してください',
}

const SEARCH_ERROR_TOO_LONG = {
  'zh-CN': '搜索关键词不能超过 200 个字符',
  en: 'Search keyword cannot exceed 200 characters',
  ja: '検索キーワードは200文字以内で入力してください',
}

/**
 * 校验并清洗 AIHOT 搜索词（接口要求 2~200 字符）。
 * 返回 { ok, query, error }。
 */
export function validateSearchQuery(raw, locale = 'zh-CN') {
  const query = typeof raw === 'string' ? raw.trim() : ''
  if (!query) return { ok: true, query: '', error: '' }
  const len = Array.from(query).length
  if (len < 2) return { ok: false, query, error: pickLabel(SEARCH_ERROR_TOO_SHORT, locale) }
  if (len > 200) return { ok: false, query, error: pickLabel(SEARCH_ERROR_TOO_LONG, locale) }
  return { ok: true, query, error: '' }
}

/**
 * 过滤外部链接协议，仅允许 http/https，防止第三方信源字段注入危险协议。
 */
export function safeNewsUrl(raw) {
  if (typeof raw !== 'string') return ''
  const trimmed = raw.trim()
  if (!trimmed) return ''
  try {
    const u = new URL(trimmed)
    if (u.protocol === 'https:' || u.protocol === 'http:') return u.toString()
  } catch {
    return ''
  }
  return ''
}

/**
 * 把 ISO-8601 时间格式化为简洁相对时间（默认简体中文，支持 zh-CN / en / ja）；超出 7 天显示月日。
 */
export function formatNewsRelativeTime(iso, nowMs = Date.now(), locale = 'zh-CN') {
  if (!iso) return ''
  const ms = Date.parse(iso)
  if (Number.isNaN(ms)) return iso
  const loc = normLocale(locale)
  const diffSec = Math.floor((nowMs - ms) / 1000)
  if (diffSec < 60) {
    return loc === 'en' ? 'just now' : loc === 'ja' ? 'たった今' : '刚刚'
  }
  if (diffSec < 3600) {
    const m = Math.floor(diffSec / 60)
    return loc === 'en' ? `${m}m ago` : loc === 'ja' ? `${m}分前` : `${m} 分钟前`
  }
  if (diffSec < 86400) {
    const h = Math.floor(diffSec / 3600)
    return loc === 'en' ? `${h}h ago` : loc === 'ja' ? `${h}時間前` : `${h} 小时前`
  }
  const days = Math.floor(diffSec / 86400)
  if (days === 1) {
    return loc === 'en' ? 'Yesterday' : loc === 'ja' ? '昨日' : '昨天'
  }
  if (days < 7) {
    return loc === 'en' ? `${days}d ago` : loc === 'ja' ? `${days}日前` : `${days} 天前`
  }
  const d = new Date(ms)
  const mm = String(d.getMonth() + 1).padStart(2, '0')
  const dd = String(d.getDate()).padStart(2, '0')
  return `${mm}-${dd}`
}

/**
 * 把 ISO-8601 时间格式化为本地详细时间字符串（YYYY-MM-DD HH:mm）。
 */
export function formatNewsDateTime(iso) {
  if (!iso) return ''
  const ms = Date.parse(iso)
  if (Number.isNaN(ms)) return iso
  const d = new Date(ms)
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  const hh = String(d.getHours()).padStart(2, '0')
  const mm = String(d.getMinutes()).padStart(2, '0')
  return `${y}-${m}-${day} ${hh}:${mm}`
}

const RESET_STATUS_MAP = {
  confirmed: { labels: { 'zh-CN': '已确认', en: 'Confirmed', ja: '確認済み' }, tone: 'success' },
  in_progress: { labels: { 'zh-CN': '发放中', en: 'In Progress', ja: '配布中' }, tone: 'brand' },
  announced: { labels: { 'zh-CN': '已公告', en: 'Announced', ja: '告知済み' }, tone: 'sky' },
  expired_unconfirmed: {
    labels: { 'zh-CN': '窗口已过·未确认', en: 'Window Passed · Unconfirmed', ja: '期間終了・未確認' },
    tone: 'warning',
  },
  likely_completed: {
    labels: { 'zh-CN': '大概率已完成', en: 'Likely Completed', ja: '完了見込み' },
    tone: 'info',
  },
}

const UNKNOWN_STATUS_LABELS = { 'zh-CN': '未知', en: 'Unknown', ja: '不明' }

/**
 * 将额度重置事件的展示状态（优先 presentation.status，回退 status）转为对应语言标签与语义色。
 */
export function formatResetStatus(presentationStatus, fallbackStatus = '', locale = 'zh-CN') {
  const s = (presentationStatus || fallbackStatus || '').trim()
  const found = RESET_STATUS_MAP[s]
  if (found) return { label: pickLabel(found.labels, locale), tone: found.tone }
  return { label: s || pickLabel(UNKNOWN_STATUS_LABELS, locale), tone: 'info' }
}

const MONITOR_STATUS_MAP = {
  healthy: { labels: { 'zh-CN': '监控正常', en: 'Monitor Healthy', ja: '監視正常' }, tone: 'success' },
  delayed: { labels: { 'zh-CN': '采集略有延迟', en: 'Slightly Delayed', ja: '収集やや遅延' }, tone: 'warning' },
  attention: { labels: { 'zh-CN': '需要关注', en: 'Needs Attention', ja: '要注意' }, tone: 'danger' },
}

const MONITOR_UNKNOWN_LABELS = { 'zh-CN': '状态未知', en: 'Status Unknown', ja: '状態不明' }

/**
 * 将 AIHOT 监控状态枚举转为对应语言标签与语义色。
 */
export function formatMonitorStatus(status, locale = 'zh-CN') {
  const found = MONITOR_STATUS_MAP[(status || '').trim()]
  if (found) return { label: pickLabel(found.labels, locale), tone: found.tone }
  return { label: pickLabel(MONITOR_UNKNOWN_LABELS, locale), tone: 'info' }
}

/**
 * 格式化简报覆盖日期范围（如 2026-12-07 ~ 2026-12-13）。
 */
export function formatPeriodRange(start, end) {
  if (start && end) return start === end ? start : `${start} ~ ${end}`
  return start || end || ''
}

/**
 * 拆分 AI 综述正文为非空自然段数组，保持纯文本渲染，避免执行 HTML。
 */
export function splitDigestParagraphs(text) {
  if (typeof text !== 'string') return []
  return text
    .split(/\r?\n\s*\r?\n|\r?\n/)
    .map((p) => p.trim())
    .filter(Boolean)
}

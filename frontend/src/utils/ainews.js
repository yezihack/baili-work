/**
 * AI 新闻模块纯工具函数（不依赖 Vue / Wails，供视图与 Node 单测共用）。
 */

const CATEGORY_MAP = {
  'ai-models': { label: '模型', tone: 'brand' },
  'ai-products': { label: '产品', tone: 'sky' },
  industry: { label: '行业', tone: 'amber' },
  paper: { label: '论文', tone: 'violet' },
  tip: { label: '教程', tone: 'emerald' },
  opinion: { label: '观点', tone: 'rose' },
}

/**
 * 将 AIHOT 分类键转为中文展示名与视觉色系。
 * 按 OpenAPI 约定宽容未知字符串，未来服务端新增分类时不崩溃。
 */
export function categoryMeta(category) {
  const key = typeof category === 'string' ? category.trim() : ''
  if (!key) return { label: '未分类', tone: 'neutral' }
  return CATEGORY_MAP[key] ?? { label: key, tone: 'neutral' }
}

/**
 * 校验并清洗 AIHOT 搜索词（接口要求 2~200 字符）。
 * 返回 { ok, query, error }。
 */
export function validateSearchQuery(raw) {
  const query = typeof raw === 'string' ? raw.trim() : ''
  if (!query) return { ok: true, query: '', error: '' }
  const len = Array.from(query).length
  if (len < 2) return { ok: false, query, error: '搜索关键词至少需要 2 个字符' }
  if (len > 200) return { ok: false, query, error: '搜索关键词不能超过 200 个字符' }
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
 * 把 ISO-8601 时间格式化为简洁中文相对时间；超出 7 天显示月日。
 */
export function formatNewsRelativeTime(iso, nowMs = Date.now()) {
  if (!iso) return ''
  const ms = Date.parse(iso)
  if (Number.isNaN(ms)) return iso
  const diffSec = Math.floor((nowMs - ms) / 1000)
  if (diffSec < 60) return '刚刚'
  if (diffSec < 3600) return `${Math.floor(diffSec / 60)} 分钟前`
  if (diffSec < 86400) return `${Math.floor(diffSec / 3600)} 小时前`
  const days = Math.floor(diffSec / 86400)
  if (days === 1) return '昨天'
  if (days < 7) return `${days} 天前`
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

/**
 * 将额度重置事件的展示状态（优先 presentation.status，回退 status）转为中文标签与语义色。
 */
export function formatResetStatus(presentationStatus, fallbackStatus = '') {
  const s = (presentationStatus || fallbackStatus || '').trim()
  switch (s) {
    case 'confirmed':
      return { label: '已确认', tone: 'success' }
    case 'in_progress':
      return { label: '发放中', tone: 'brand' }
    case 'announced':
      return { label: '已公告', tone: 'sky' }
    case 'expired_unconfirmed':
      return { label: '窗口已过·未确认', tone: 'warning' }
    case 'likely_completed':
      return { label: '大概率已完成', tone: 'info' }
    default:
      return { label: s || '未知', tone: 'info' }
  }
}

/**
 * 将 AIHOT 监控状态枚举转为中文标签与语义色。
 */
export function formatMonitorStatus(status) {
  switch ((status || '').trim()) {
    case 'healthy':
      return { label: '监控正常', tone: 'success' }
    case 'delayed':
      return { label: '采集略有延迟', tone: 'warning' }
    case 'attention':
      return { label: '需要关注', tone: 'danger' }
    default:
      return { label: '状态未知', tone: 'info' }
  }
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

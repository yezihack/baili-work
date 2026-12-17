/**
 * 界面多语言（中 / 英 / 日）纯函数工具：语言标签匹配、系统语言检测、模式规范化与占位符插值。
 *
 * 采用 .js + .d.ts，供 node:test 直接执行单元测试，不依赖 Vue / 浏览器运行时。
 */

export const SUPPORTED_LOCALES = ['zh-CN', 'en', 'ja']
export const LOCALE_MODES = ['auto', 'zh-CN', 'en', 'ja']

/**
 * 将单个 BCP-47 / POSIX 语言标签映射到受支持的三种语言；未匹配返回 null。
 */
export function matchSupportedLocale(tag) {
  if (typeof tag !== 'string') return null
  let s = tag.trim()
  if (!s) return null
  const sep = s.search(/[.@]/)
  if (sep >= 0) s = s.slice(0, sep)
  s = s.trim().replace(/_/g, '-').toLowerCase()
  if (!s || s === 'c' || s === 'posix') return null
  if (s === 'zh' || s.startsWith('zh-')) return 'zh-CN'
  if (s === 'ja' || s.startsWith('ja-') || s === 'jp') return 'ja'
  if (s === 'en' || s.startsWith('en-')) return 'en'
  return null
}

/**
 * 规范化用户持久化的语言偏好："auto" | "zh-CN" | "en" | "ja"。
 */
export function normalizeLocaleMode(value) {
  if (typeof value !== 'string') return 'auto'
  const s = value.trim().toLowerCase()
  if (!s || s === 'auto' || s === 'system') return 'auto'
  return matchSupportedLocale(s) ?? 'auto'
}

/**
 * 从候选语言列表（按优先级排序）中解析系统语言。
 * 优先返回首个匹配中/英/日的候选；若均不匹配（例如 fr-FR / de-DE）则回退到 fallback（默认 en）。
 */
export function detectSystemLocale(candidates, fallback = 'en') {
  const list = Array.isArray(candidates) ? candidates : [candidates]
  for (const raw of list) {
    const matched = matchSupportedLocale(raw)
    if (matched) return matched
  }
  return matchSupportedLocale(fallback) ?? 'en'
}

/**
 * 按模式与系统语言解析最终生效语言。
 */
export function resolveLocale(mode, systemLocale) {
  const norm = normalizeLocaleMode(mode)
  if (norm !== 'auto') return norm
  return matchSupportedLocale(systemLocale) ?? 'en'
}

/**
 * 返回适合 Intl / toLocaleString / localeCompare 的标准区域标识。
 */
export function dateLocaleFor(locale) {
  switch (locale) {
    case 'en':
      return 'en-US'
    case 'ja':
      return 'ja-JP'
    default:
      return 'zh-CN'
  }
}

/**
 * 读取浏览器 / WebView 暴露的语言列表（按优先级）。
 */
export function browserLanguageCandidates(nav = typeof navigator !== 'undefined' ? navigator : null) {
  if (!nav) return []
  const out = []
  if (Array.isArray(nav.languages)) {
    for (const lang of nav.languages) {
      if (typeof lang === 'string' && lang.trim() && !out.includes(lang)) out.push(lang)
    }
  }
  if (typeof nav.language === 'string' && nav.language.trim() && !out.includes(nav.language)) {
    out.push(nav.language)
  }
  return out
}

/**
 * 将模板中的 `{name}` 占位符替换为 params 中对应值。
 */
export function formatMessage(template, params) {
  if (!params || typeof template !== 'string') return String(template ?? '')
  return template.replace(/\{([a-zA-Z0-9_]+)\}/g, (full, key) => {
    const val = params[key]
    return val === undefined || val === null ? full : String(val)
  })
}

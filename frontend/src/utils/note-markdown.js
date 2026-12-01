/**
 * 笔记 Markdown 的目录解析与图片引用改写规则。
 *
 * 用 .js + .d.ts 而不是 .ts，是为了让 node:test 能直接引用同一份规则做断言
 * （与 dashboard-clock.js / game-rules.js 同样的约定）。纯函数，不依赖 Vue。
 */

/** 目录项：level 为 1-3 级标题。 */
// @ts-check

/**
 * 从 Markdown 源码提取 h1-h3 标题生成目录。
 * 围栏代码块（``` 或 ~~~）内的 # 行会被跳过，避免把代码注释当标题。
 * @param {string} body
 * @returns {Array<{level: number, text: string, line: number}>}
 */
export function parseToc(body) {
  if (typeof body !== 'string' || body === '') return []
  const lines = body.replace(/\r/g, '').split('\n')
  const out = []
  let fence = ''
  for (let i = 0; i < lines.length; i++) {
    const line = lines[i]
    const trimmed = line.trim()
    const fenceMatch = /^(```|~~~)/.exec(trimmed)
    if (fenceMatch) {
      const mark = fenceMatch[1]
      if (!fence) fence = mark
      else if (fence === mark) fence = ''
      continue
    }
    if (fence) continue
    const m = /^(#{1,3})\s+(.+?)\s*#*\s*$/.exec(line)
    if (!m) continue
    out.push({
      level: m[1].length,
      text: stripInline(m[2]),
      line: i,
    })
  }
  return out
}

/**
 * 去掉标题里的行内 Markdown 标记，供目录文字展示。
 * @param {string} raw
 */
function stripInline(raw) {
  return raw
    .replace(/!\[([^\]]*)\]\([^)]*\)/g, '$1')
    .replace(/\[([^\]]*)\]\([^)]*\)/g, '$1')
    .replace(/[*_`~]/g, '')
    .trim()
}

/**
 * 把正文里的 assets/ 相对引用改写为 WebView 本地路由前缀。
 * @param {string} html markdown-it 渲染结果
 * @param {string} prefix 形如 /__notes_assets/
 */
export function rewriteAssetUrls(html, prefix) {
  if (typeof html !== 'string' || html === '') return ''
  const p = String(prefix || '').replace(/\/$/, '') + '/'
  return html
    .replace(/src="assets\//g, `src="${p}`)
    .replace(/src='assets\//g, `src='${p}`)
}

/**
 * 判断预览中的链接是否应交由系统浏览器打开。
 * 仅放行 http/https，避免 javascript: / data: 等危险协议。
 * @param {string} href
 */
export function isSafeExternalUrl(href) {
  if (typeof href !== 'string') return false
  return /^https?:\/\//i.test(href)
}

/**
 * 从 Markdown 源码提取所有 assets/ 图片引用文件名。
 * @param {string} body
 */
export function extractAssetRefs(body) {
  if (typeof body !== 'string' || body === '') return []
  const out = []
  const re = /!\[[^\]]*\]\(assets\/([^)\s]+)\)/g
  let m
  while ((m = re.exec(body)) !== null) {
    if (!out.includes(m[1])) out.push(m[1])
  }
  return out
}

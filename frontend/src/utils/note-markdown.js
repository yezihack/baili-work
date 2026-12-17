/**
 * 笔记 Markdown 的目录解析、图片改写、Notion 风格交互编辑与渲染增强纯函数层。
 *
 * 用 .js + .d.ts 而不是 .ts，是为了让 node:test 能直接引用同一份规则做断言。
 * 纯函数，不依赖 Vue 或 DOM。
 */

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

/**
 * 源码编辑器按 Enter 时，计算列表与待办清单标记的自动延续结果。
 *
 * 规则：
 *   - 待办清单（- [ ] / - [x]）：下一行自动续 `- [ ] `，空待办项回车退出；
 *   - 有序列表：序号 +1（保留 . 或 ) 与缩进），空项退出；
 *   - 无序列表：沿用原符号，空项退出；
 *   - 光标在行中时拆分文本并让新行继承标记；
 *   - 有选区、非列表行、光标落在标记内部时返回 null，走浏览器默认换行。
 *
 * @param {string} value 编辑器全文
 * @param {number} caret 光标位置
 * @param {number} selectionEnd 选区结束位置
 * @returns {{value: string, selectionStart: number, selectionEnd: number} | null}
 */
export function continueMarkdownList(value, caret, selectionEnd) {
  if (typeof value !== 'string' || value === '') return null
  if (!Number.isInteger(caret) || !Number.isInteger(selectionEnd)) return null
  if (caret !== selectionEnd) return null
  const lineStart = value.lastIndexOf('\n', caret - 1) + 1
  const nextBreak = value.indexOf('\n', caret)
  const lineEnd = nextBreak === -1 ? value.length : nextBreak
  const line = value.slice(lineStart, lineEnd)

  // 先匹配待办清单（- [ ] / * [x] 等），再退回普通无序/有序列表
  const taskMatch = /^([ \t]*)([-+*])[ \t]+\[([ xX])\]([ \t]|$)/.exec(line)
  if (taskMatch) {
    const markerEnd = taskMatch[0].length
    if (caret - lineStart < markerEnd) return null
    const indent = taskMatch[1]
    const content = line.slice(markerEnd)
    if (content.trim() === '') {
      const pos = lineStart + indent.length
      return {
        value: value.slice(0, lineStart) + indent + value.slice(lineEnd),
        selectionStart: pos,
        selectionEnd: pos,
      }
    }
    const bullet = taskMatch[2]
    const inserted = `\n${indent}${bullet} [ ] `
    const pos = caret + inserted.length
    return {
      value: value.slice(0, caret) + inserted + value.slice(caret),
      selectionStart: pos,
      selectionEnd: pos,
    }
  }

  const match = /^([ \t]*)(?:(\d+)([.)])|([-+*]))([ \t]|$)/.exec(line)
  if (!match) return null
  const markerEnd = match[0].length
  if (caret - lineStart < markerEnd) return null

  const indent = match[1]
  const content = line.slice(markerEnd)
  if (content.trim() === '') {
    // 空项：移除标记，回到缩进后的普通行，不插入下一项。
    const pos = lineStart + indent.length
    return {
      value: value.slice(0, lineStart) + indent + value.slice(lineEnd),
      selectionStart: pos,
      selectionEnd: pos,
    }
  }

  const ordered = match[2] !== undefined
  const marker = ordered
    ? `${Number.parseInt(match[2], 10) + 1}${match[3]}`
    : match[4]
  const gap = match[5] || ' '
  const prefix = `${indent}${marker}${gap}`
  const inserted = `\n${prefix}`
  const pos = caret + inserted.length
  return {
    value: value.slice(0, caret) + inserted + value.slice(caret),
    selectionStart: pos,
    selectionEnd: pos,
  }
}

/**
 * 切换 Markdown 源码中指定行（0-based）的待办复选框（[ ] ↔ [x]）。
 * 非待办行或越界时原样返回。
 * @param {string} body
 * @param {number} lineIndex
 * @returns {string}
 */
export function toggleMarkdownTaskLine(body, lineIndex) {
  if (typeof body !== 'string' || !Number.isInteger(lineIndex) || lineIndex < 0) return body
  const hasCrlf = body.includes('\r\n')
  const sep = hasCrlf ? '\r\n' : '\n'
  const lines = body.split(/\r?\n/)
  if (lineIndex >= lines.length) return body
  const line = lines[lineIndex]
  const next = line.replace(/^([ \t]*[-+*][ \t]+\[)([ xX])(\])/, (_, head, mark, tail) => {
    return `${head}${mark === ' ' ? 'x' : ' '}${tail}`
  })
  if (next === line) return body
  lines[lineIndex] = next
  return lines.join(sep)
}

/**
 * 用前后标记包裹（或剥离已有包裹）选区文本，供浮出格式条与快捷键使用。
 * @param {string} value
 * @param {number} start
 * @param {number} end
 * @param {string} before
 * @param {string} after
 * @param {string} [placeholder]
 */
export function wrapSelection(value, start, end, before, after = before, placeholder = '') {
  const s = Math.max(0, Math.min(start, value.length))
  const e = Math.max(s, Math.min(end, value.length))
  const selected = value.slice(s, e)

  // 若选区外侧已被相同标记包裹，直接取消包裹
  const prev = value.slice(Math.max(0, s - before.length), s)
  const next = value.slice(e, e + after.length)
  if (selected.length > 0 && prev === before && next === after) {
    const out = value.slice(0, s - before.length) + selected + value.slice(e + after.length)
    return {
      value: out,
      selectionStart: s - before.length,
      selectionEnd: e - before.length,
    }
  }

  // 若选区自身包含首尾标记，也剥离之
  if (
    selected.length >= before.length + after.length &&
    selected.startsWith(before) &&
    selected.endsWith(after)
  ) {
    const inner = selected.slice(before.length, selected.length - after.length)
    return {
      value: value.slice(0, s) + inner + value.slice(e),
      selectionStart: s,
      selectionEnd: s + inner.length,
    }
  }

  const inner = selected || placeholder
  const replaced = `${before}${inner}${after}`
  return {
    value: value.slice(0, s) + replaced + value.slice(e),
    selectionStart: s + before.length,
    selectionEnd: s + before.length + inner.length,
  }
}

/**
 * 在当前选区覆盖的每一行行首切换块级前缀（如 `## `、`> `、`- [ ] `）。
 * 标题前缀会互斥替换，避免叠成 `# ## `。
 * @param {string} value
 * @param {number} start
 * @param {number} end
 * @param {string} prefix
 */
export function toggleLinePrefix(value, start, end, prefix) {
  const s = Math.max(0, Math.min(start, value.length))
  const e = Math.max(s, Math.min(end, value.length))
  const blockStart = value.lastIndexOf('\n', s - 1) + 1
  const nextNl = value.indexOf('\n', e)
  const blockEnd = nextNl === -1 ? value.length : nextNl

  const segment = value.slice(blockStart, blockEnd)
  const lines = segment.split('\n')
  const isHeading = /^#{1,3}\s$/.test(prefix)
  const allHave = lines.every((line) => line.startsWith(prefix))

  const transformed = lines.map((line) => {
    if (allHave) return line.slice(prefix.length)
    if (isHeading) {
      return prefix + line.replace(/^#{1,6}\s+/, '')
    }
    return prefix + line
  })

  const joined = transformed.join('\n')
  const delta = joined.length - segment.length
  return {
    value: value.slice(0, blockStart) + joined + value.slice(blockEnd),
    selectionStart: blockStart,
    selectionEnd: Math.max(blockStart, blockEnd + delta),
  }
}

/**
 * Tab / Shift+Tab 缩进与反缩进（使用 2 个空格，符合 Markdown 嵌套习惯）。
 * @param {string} value
 * @param {number} start
 * @param {number} end
 * @param {boolean} [outdent]
 */
export function indentLines(value, start, end, outdent = false) {
  const s = Math.max(0, Math.min(start, value.length))
  const e = Math.max(s, Math.min(end, value.length))
  if (!outdent && s === e) {
    return {
      value: value.slice(0, s) + '  ' + value.slice(e),
      selectionStart: s + 2,
      selectionEnd: s + 2,
    }
  }
  const blockStart = value.lastIndexOf('\n', s - 1) + 1
  const nextNl = value.indexOf('\n', e)
  const blockEnd = nextNl === -1 ? value.length : nextNl
  const lines = value.slice(blockStart, blockEnd).split('\n')
  let firstDelta = 0
  let totalDelta = 0

  const nextLines = lines.map((line, idx) => {
    if (outdent) {
      const removed = line.startsWith('  ') ? 2 : line.startsWith('\t') || line.startsWith(' ') ? 1 : 0
      if (idx === 0) firstDelta = -removed
      totalDelta -= removed
      return line.slice(removed)
    }
    if (idx === 0) firstDelta = 2
    totalDelta += 2
    return '  ' + line
  })

  const joined = nextLines.join('\n')
  return {
    value: value.slice(0, blockStart) + joined + value.slice(blockEnd),
    selectionStart: Math.max(blockStart, s + firstDelta),
    selectionEnd: Math.max(blockStart, e + totalDelta),
  }
}

/**
 * 检测光标前是否正在输入 Notion 风格 `/` 斜杠命令。
 * 仅在行首或空白之后触发，避免在 URL（https://...）或路径（a/b）中误弹。
 * @param {string} value
 * @param {number} caret
 * @returns {{start: number, end: number, query: string} | null}
 */
export function detectSlashCommand(value, caret) {
  if (typeof value !== 'string' || !Number.isInteger(caret) || caret <= 0 || caret > value.length) {
    return null
  }
  const lineStart = value.lastIndexOf('\n', caret - 1) + 1
  const before = value.slice(lineStart, caret)
  const match = /(?:^|[\s])\/([^\s/]*)$/.exec(before)
  if (!match) return null
  const query = match[1]
  const slashOffset = before.length - query.length - 1
  return {
    start: lineStart + slashOffset,
    end: caret,
    query,
  }
}

/**
 * 为 markdown-it 渲染出的 HTML 做 Notion 风格轻量增强：
 *   1. 将带 data-source-line 的 `- [ ]` / `- [x]` 列表项升级为可点击复选框；
 *   2. 将 `> [!NOTE]` / `[!TIP]` / `[!IMPORTANT]` / `[!WARNING]` 引用块升级为 Notion Callout 卡片。
 *
 * 注意：仅在 markdown-it（html: false）生成的受控 HTML 上运行，不注入任意脚本。
 * @param {string} html
 * @param {{note?: string, tip?: string, important?: string, warning?: string}} [calloutLabels]
 * @returns {string}
 */
export function enhanceRenderedMarkdown(html, calloutLabels = {}) {
  if (typeof html !== 'string' || html === '') return ''

  // 1. 待办复选框：markdown-it 对 li 注入 data-source-line="<n>"
  let out = html.replace(
    /<li([^>]*)data-source-line="(\d+)"([^>]*)>(\s*(?:<p>)?)\s*\[([ xX])\]\s+/g,
    (_, pre, line, post, pOpen, mark) => {
      const checked = mark.toLowerCase() === 'x'
      const checkedAttr = checked ? ' checked' : ''
      const doneClass = checked ? ' is-task-done' : ''
      return `<li${pre}data-source-line="${line}"${post} class="notion-task-item${doneClass}">${pOpen}<button type="button" class="notion-task-check${checked ? ' is-checked' : ''}" data-task-line="${line}" role="checkbox" aria-checked="${checked ? 'true' : 'false'}"${checkedAttr}></button><span class="notion-task-text">`
    },
  )

  // 补齐 notion-task-text 结束标签（匹配到 </p> 或紧跟的嵌套列表 / </li>）
  out = out.replace(
    /(<span class="notion-task-text">)([\s\S]*?)(<\/p>|<ul|<ol|<\/li>)/g,
    '$1$2</span>$3',
  )

  // 2. Notion 风格 Callout 引用块（> [!NOTE] / [!TIP] / [!IMPORTANT] / [!WARNING]）
  const labels = {
    NOTE: calloutLabels.note || '提示',
    TIP: calloutLabels.tip || '建议',
    IMPORTANT: calloutLabels.important || '重点',
    WARNING: calloutLabels.warning || '注意',
  }
  const icons = {
    NOTE: '💡',
    TIP: '✨',
    IMPORTANT: '📌',
    WARNING: '⚠️',
  }

  out = out.replace(
    /<blockquote>\s*<p>\[!(NOTE|TIP|IMPORTANT|WARNING)\](?:(?:<br\s*\/?>|\s+)([\s\S]*?)|(<\/p>[\s\S]*?))<\/blockquote>/gi,
    (_, rawType, restWithText, restEmpty) => {
      const type = String(rawType).toUpperCase()
      const tone = type.toLowerCase()
      const label = labels[/** @type {keyof typeof labels} */ (type)] || type
      const icon = icons[/** @type {keyof typeof icons} */ (type)] || '💡'
      const bodyHtml = restWithText !== undefined ? `<p>${restWithText}` : (restEmpty || '').replace(/^<\/p>/, '')
      return `<div class="notion-callout is-${tone}"><div class="notion-callout__icon" aria-hidden="true">${icon}</div><div class="notion-callout__body"><div class="notion-callout__title">${label}</div>${bodyHtml}</div></div>`
    },
  )

  return out
}

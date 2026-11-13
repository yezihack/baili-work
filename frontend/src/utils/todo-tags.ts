/**
 * 轻量标签：不新增数据库字段，标签直接写在标题里（「修复登录白屏 #前端 #bug」）。
 *
 * 这里统一提供「解析 / 剥离 / 重组」几个纯函数：
 *   - 列表渲染时用 splitTags 把 #tag 拆成 chip，标题只显示干净部分；
 *   - 新增时用 composeTitle 把标签原样拼回标题，保证落库不丢信息；
 *   - 编辑标题时仍是完整原文，用户可以随手增删标签。
 *
 * 之所以不做独立字段，是为了不动 todos 表结构与 Go 侧接口——
 * 标签只承担「视觉分组 + 点选筛选」，不参与查询与统计。
 */

/** 标签字符：字母 / 数字 / 下划线 / 短横线 / 斜杠（含中文，\p{L} 覆盖） */
const TAG_CHAR = /[\p{L}\p{N}_\-/]/u
const TAG_TOKEN = /#[\p{L}\p{N}_\-/]{1,24}/gu

/** 取出一条文本里的全部标签（去重、保持首次出现顺序） */
export function extractTags(text: string): string[] {
  if (!text) return []
  const out: string[] = []
  const seen = new Set<string>()
  for (const token of text.match(TAG_TOKEN) ?? []) {
    const tag = token.slice(1)
    if (!tag) continue
    const key = tag.toLowerCase()
    if (seen.has(key)) continue
    seen.add(key)
    out.push(tag)
  }
  return out
}

/** 去掉文本里的全部标签，并压掉多余空白 */
export function stripTags(text: string): string {
  if (!text) return ''
  return text.replace(TAG_TOKEN, ' ').replace(/\s+/g, ' ').trim()
}

/** 拆成「干净标题 + 标签列表」 */
export function splitTags(title: string): { clean: string; tags: string[] } {
  return { clean: stripTags(title), tags: extractTags(title) }
}

/** 把标签拼回标题末尾（去重，标签本身不带 #） */
export function composeTitle(title: string, tags: string[]): string {
  const clean = stripTags(title)
  if (!tags.length) return clean
  const seen = new Set<string>()
  const tail: string[] = []
  for (const raw of tags) {
    const tag = raw.trim().replace(/^#+/, '')
    if (!tag) continue
    const key = tag.toLowerCase()
    if (seen.has(key)) continue
    seen.add(key)
    tail.push(`#${tag}`)
  }
  return tail.length ? `${clean} ${tail.join(' ')}`.trim() : clean
}

/** 移除指定标签（用于「点掉 chip」这类操作，目前未在 UI 暴露但保留能力） */
export function removeTag(title: string, tag: string): string {
  const target = stripTags(tag).replace(/^#+/, '').toLowerCase()
  const kept = (title.match(TAG_TOKEN) ?? []).filter((t) => t.slice(1).toLowerCase() !== target)
  const clean = stripTags(title)
  return kept.length ? `${clean} ${kept.join(' ')}`.trim() : clean
}

/** 判断一段文本是否包含某个标签（大小写不敏感） */
export function hasTag(title: string, tag: string): boolean {
  const target = tag.replace(/^#+/, '').toLowerCase()
  return (title.match(TAG_TOKEN) ?? []).some((t) => t.slice(1).toLowerCase() === target)
}

/** 单个标签字符是否合法（供未来做标签输入校验） */
export function isValidTagChar(ch: string): boolean {
  return TAG_CHAR.test(ch)
}

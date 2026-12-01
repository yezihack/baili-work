/** 目录项：level 为 1-3 级标题，line 为源码行号（从 0 计）。 */
export interface NoteTocItem {
  level: number
  text: string
  line: number
}

/** 从 Markdown 源码提取 h1-h3 标题，跳过围栏代码块。 */
export function parseToc(body: string): NoteTocItem[]

/** 把 markdown-it 渲染结果中的 assets/ 引用改写为 WebView 本地路由前缀。 */
export function rewriteAssetUrls(html: string, prefix: string): string

/** 从 Markdown 源码提取所有 assets/ 图片引用文件名（去重）。 */
export function extractAssetRefs(body: string): string[]

/** 预览里的链接是否允许交给系统浏览器打开（仅 http/https）。 */
export function isSafeExternalUrl(href: string): boolean

/** Enter 续写列表后的全文与新光标位置；不适用时返回 null。 */
export interface MarkdownListContinuation {
  value: string
  selectionStart: number
  selectionEnd: number
}

/** 源码编辑器按 Enter 时延续有序/无序列表，空项则退出列表。 */
export function continueMarkdownList(
  value: string,
  caret: number,
  selectionEnd: number,
): MarkdownListContinuation | null

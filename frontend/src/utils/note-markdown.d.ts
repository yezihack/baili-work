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

/** 编辑器文本变换结果（含新选区位置）。 */
export interface MarkdownEditResult {
  value: string
  selectionStart: number
  selectionEnd: number
}

/** 兼容既有类型别名 */
export type MarkdownListContinuation = MarkdownEditResult

/** 源码编辑器按 Enter 时延续待办清单/有序/无序列表，空项则退出列表。 */
export function continueMarkdownList(
  value: string,
  caret: number,
  selectionEnd: number,
): MarkdownListContinuation | null

/** 切换 Markdown 源码中指定行（0-based）的待办复选框状态（[ ] ↔ [x]）。 */
export function toggleMarkdownTaskLine(body: string, lineIndex: number): string

/** 包裹或剥离选区行内格式标记（粗体/斜体/删除线/代码等）。 */
export function wrapSelection(
  value: string,
  start: number,
  end: number,
  before: string,
  after?: string,
  placeholder?: string,
): MarkdownEditResult

/** 切换当前行（或多行选区）的块级前缀（标题 / 引用 / 列表 / 待办）。 */
export function toggleLinePrefix(
  value: string,
  start: number,
  end: number,
  prefix: string,
): MarkdownEditResult

/** Tab / Shift+Tab 缩进与反缩进。 */
export function indentLines(
  value: string,
  start: number,
  end: number,
  outdent?: boolean,
): MarkdownEditResult

/** 光标前 `/` 斜杠命令匹配信息。 */
export interface SlashCommandMatch {
  start: number
  end: number
  query: string
}

/** 检测光标前是否处于 Notion 风格 `/` 斜杠命令输入态。 */
export function detectSlashCommand(value: string, caret: number): SlashCommandMatch | null

export interface CalloutLabels {
  note?: string
  tip?: string
  important?: string
  warning?: string
}

/** 增强 markdown-it 渲染 HTML：交互式复选框 + Notion Callout 提示框。 */
export function enhanceRenderedMarkdown(html: string, calloutLabels?: CalloutLabels): string

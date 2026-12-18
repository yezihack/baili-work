<script setup lang="ts">
/**
 * 笔记工作台（Notion 风格三区沉浸式文档空间，严格遵循 ADR-0007）：
 *   - 正文保持纯文本 Markdown 落盘、图片独立落盘为 assets/<uuid>.<ext>、与修行体系零耦合；
 *   - 左：NotesSidebar（按今天 / 近 7 天 / 近 30 天 / 更早自动分层 + 柔和标签筛选 + 回收站入口）；
 *   - 中：Notion 风格极简顶栏（面包屑 + 编辑/分屏/阅读模式切换 + 宽屏 + 目录开关）+
 *         无边框大标题 + 内联分色标签属性条 + 支持 `/` 斜杠命令与选中文字浮出格式条的写作纸面 +
 *         支持交互勾选待办、Callout 提示框与一键复制代码块的 Notion 阅读渲染；
 *   - 右：NoteOutlineRail（可折叠文档大纲轨，宽屏充分利用右侧留白，窄屏通过容器查询自动让位）。
 */
import { computed, nextTick, onActivated, onBeforeUnmount, onDeactivated, onMounted, ref, watch } from 'vue'
import MarkdownIt from 'markdown-it'
import {
  Delete,
  Document,
  DocumentAdd,
  Download,
  Expand,
  List,
  Picture,
  Reading,
  Tickets,
} from '@element-plus/icons-vue'
import { ElIcon, ElMessage } from 'element-plus'

import NoteBubbleToolbar, { type NoteBubbleAction } from '@/components/notes/NoteBubbleToolbar.vue'
import NoteOutlineRail from '@/components/notes/NoteOutlineRail.vue'
import NoteSlashMenu, { type NoteSlashCommand } from '@/components/notes/NoteSlashMenu.vue'
import NotesSidebar from '@/components/notes/NotesSidebar.vue'
import NoteTagBar from '@/components/notes/NoteTagBar.vue'
import {
  isWailsRuntime,
  noteAssetURLPrefix,
  noteCreate,
  noteDelete,
  noteGet,
  noteList,
  noteSaveAsset,
  noteUpdate,
  openExternal,
} from '@/api/backend'
import { previewNotesService } from '@/api/preview-notes'
import { useI18n } from '@/i18n'
import { useDraftsStore } from '@/stores/drafts'
import { useNavigationStore } from '@/stores/navigation'
import { useTabsStore } from '@/stores/tabs'
import { useWorkbenchHandoffStore } from '@/stores/workbenchHandoff'
import type { Note, NoteSummary } from '@/types/notes'
import { copyText } from '@/utils/clipboard'
import { isImeComposing } from '@/utils/ime'
import { filterSlashCommands, noteReadingMetrics } from '@/utils/note-helpers'
import {
  continueMarkdownList,
  detectSlashCommand,
  enhanceRenderedMarkdown,
  extractAssetRefs,
  indentLines,
  isSafeExternalUrl,
  parseToc,
  rewriteAssetUrls,
  toggleLinePrefix,
  toggleMarkdownTaskLine,
  wrapSelection,
  type SlashCommandMatch,
} from '@/utils/note-markdown'
import { relativeTime } from '@/utils/time'

type NoteViewMode = 'edit' | 'split' | 'read'

const SAVE_DEBOUNCE_MS = 700
const MAX_ASSET_MB = 20
const SIDEBAR_OPEN_KEY = 'bailiwork.notes.sidebar-open'
const VIEW_MODE_KEY = 'bailiwork.notes.view-mode'
const FULL_WIDTH_KEY = 'bailiwork.notes.full-width'
const OUTLINE_OPEN_KEY = 'bailiwork.notes.outline-open'

function readStorage(key: string): string | null {
  try {
    return localStorage.getItem(key)
  } catch {
    return null
  }
}

function writeStorage(key: string, val: string): void {
  try {
    localStorage.setItem(key, val)
  } catch {
    /* ignore */
  }
}

function readInitialMode(): NoteViewMode {
  const saved = readStorage(VIEW_MODE_KEY)
  if (saved === 'edit' || saved === 'split' || saved === 'read') return saved
  return 'split'
}

const { t } = useI18n()
const drafts = useDraftsStore()
const handoff = useWorkbenchHandoffStore()
const navStore = useNavigationStore()
const tabsStore = useTabsStore()

const list = ref<NoteSummary[]>([])
const selectedId = ref<number>(drafts.noteDraft?.selectedId ?? 0)
const note = ref<Note | null>(null)
const title = ref(drafts.noteDraft?.title ?? '')
const body = ref(drafts.noteDraft?.body ?? '')
const tags = ref<string[]>(parseTags(drafts.noteDraft?.tagsText ?? ''))
const keyword = ref(drafts.noteDraft?.keyword ?? '')
const activeTag = ref(drafts.noteDraft?.activeTag ?? '')
const assetPrefix = ref('/__notes_assets/')
const saveState = ref<'idle' | 'saving' | 'saved' | 'error'>('idle')
const loading = ref(false)

const viewMode = ref<NoteViewMode>(readInitialMode())
const sidebarOpen = ref<boolean>(readStorage(SIDEBAR_OPEN_KEY) !== '0')
const fullWidth = ref<boolean>(readStorage(FULL_WIDTH_KEY) === '1')
const outlineOpen = ref<boolean>(readStorage(OUTLINE_OPEN_KEY) !== '0')

const titleEl = ref<HTMLTextAreaElement | null>(null)
const editorArea = ref<HTMLTextAreaElement | null>(null)
const previewScrollEl = ref<HTMLElement | null>(null)
const canvasScrollEl = ref<HTMLElement | null>(null)
const fileInput = ref<HTMLInputElement | null>(null)

let saveTimer: ReturnType<typeof setTimeout> | null = null
let loadingNote = false

// ---------------------------------------------------------------------------
// Markdown 渲染引擎（html: false 防注入 + 标题锚点 + 列表源行号 + 可复制代码块）
// ---------------------------------------------------------------------------
const md = new MarkdownIt({ html: false, linkify: true, breaks: true })

md.renderer.rules.heading_open = (tokens, idx, options, _env, self) => {
  const token = tokens[idx]
  const line = token.map?.[0] ?? 0
  token.attrSet('id', `note-h-${line}`)
  return self.renderToken(tokens, idx, options)
}

md.renderer.rules.list_item_open = (tokens, idx, options, _env, self) => {
  const token = tokens[idx]
  if (token.map && token.map.length > 0) {
    token.attrSet('data-source-line', String(token.map[0]))
  }
  return self.renderToken(tokens, idx, options)
}

md.renderer.rules.fence = (tokens, idx) => {
  const token = tokens[idx]
  const lang = (token.info || '').trim().split(/\s+/)[0] || ''
  const escapedCode = md.utils.escapeHtml(token.content)
  const escapedLang = md.utils.escapeHtml(lang || 'text')
  const copyLabel = md.utils.escapeHtml(t('notes.code.copy'))
  return (
    `<div class="notion-code">` +
    `<div class="notion-code__head">` +
    `<span class="notion-code__lang">${escapedLang}</span>` +
    `<button type="button" class="notion-code__copy" data-code-copy="1">${copyLabel}</button>` +
    `</div>` +
    `<pre><code>${escapedCode}</code></pre>` +
    `</div>`
  )
}

const previewHtml = computed(() => {
  if (!note.value) return ''
  const raw = md.render(body.value)
  const withAssets = isWailsRuntime()
    ? rewriteAssetUrls(raw, assetPrefix.value)
    : previewNotesService.resolvePreviewAssets(rewriteAssetUrls(raw, assetPrefix.value))
  return enhanceRenderedMarkdown(withAssets, {
    note: t('notes.callout.note'),
    tip: t('notes.callout.tip'),
    important: t('notes.callout.important'),
    warning: t('notes.callout.warning'),
  })
})

const toc = computed(() => parseToc(body.value))
const assetCount = computed(() => extractAssetRefs(body.value).length)
const metrics = computed(() => noteReadingMetrics(body.value))

const allTagsSnapshot = ref<string[]>([])
const allTags = computed(() => {
  const set = new Set<string>(allTagsSnapshot.value)
  for (const item of list.value) for (const tag of item.tags) set.add(tag)
  for (const tag of tags.value) set.add(tag)
  return Array.from(set).sort()
})

const showOutline = computed(() => outlineOpen.value && note.value !== null)

// ---------------------------------------------------------------------------
// 工具：标签文本解析 & 标题自适应高度
// ---------------------------------------------------------------------------
function parseTags(input: string): string[] {
  return Array.from(new Set(input.split(/[,，]/).map((s) => s.trim()).filter(Boolean)))
}

function autoResizeTitle(): void {
  const el = titleEl.value
  if (!el) return
  el.style.height = 'auto'
  el.style.height = `${Math.max(40, el.scrollHeight)}px`
}

// ---------------------------------------------------------------------------
// 持久化与列表管理
// ---------------------------------------------------------------------------
async function loadList(): Promise<void> {
  try {
    list.value = await noteList({ query: keyword.value, tag: activeTag.value })
    if (!keyword.value.trim() && !activeTag.value) {
      const set = new Set<string>()
      for (const item of list.value) for (const tag of item.tags) set.add(tag)
      allTagsSnapshot.value = Array.from(set).sort()
    }
  } catch (err) {
    ElMessage.error(
      t('notes.err.loadList', { error: err instanceof Error ? err.message : String(err) }),
    )
  }
}

async function selectNote(id: number): Promise<void> {
  if (id === selectedId.value && note.value) return
  flushSave()
  selectedId.value = id
  loading.value = true
  loadingNote = true
  closeFloatingMenus()
  try {
    const n = await noteGet(id)
    note.value = n
    title.value = n.title === '无标题笔记' && !n.body ? '' : n.title
    body.value = n.body
    tags.value = [...n.tags]
    saveState.value = 'idle'
    await nextTick()
    autoResizeTitle()
  } catch (err) {
    ElMessage.error(
      t('notes.err.loadNote', { error: err instanceof Error ? err.message : String(err) }),
    )
    note.value = null
  } finally {
    loading.value = false
    await nextTick()
    loadingNote = false
  }
}

type StarterTemplateKey = 'blank' | 'meeting' | 'tech' | 'reading'

function templatePayload(kind: StarterTemplateKey): { title: string; body: string; tags: string[] } {
  switch (kind) {
    case 'meeting':
      return {
        title: t('notes.tpl.meeting'),
        tags: [t('notes.tpl.meeting')],
        body: `## 会议主题\n\n> [!NOTE]\n> 记录本次会议的核心目标与参与人。\n\n## 关键结论\n\n1. \n\n## 行动清单\n\n- [ ] \n`,
      }
    case 'tech':
      return {
        title: t('notes.tpl.tech'),
        tags: [t('notes.tpl.tech')],
        body: `## 背景与目标\n\n\n## 方案对比\n\n| 方案 | 优点 | 权衡 |\n| --- | --- | --- |\n| 方案 A |  |  |\n| 方案 B |  |  |\n\n## 核心实现\n\n\`\`\`ts\n// 关键代码片段\n\`\`\`\n`,
      }
    case 'reading':
      return {
        title: t('notes.tpl.reading'),
        tags: [t('notes.tpl.reading')],
        body: `## 核心观点\n\n> 摘录印象最深的一段原文。\n\n## 我的思考\n\n- \n`,
      }
    default:
      return { title: '', body: '', tags: [] }
  }
}

async function createNote(template: StarterTemplateKey = 'blank'): Promise<void> {
  flushSave()
  try {
    const tpl = templatePayload(template)
    const created = await noteCreate(tpl.title)
    if (tpl.body || tpl.tags.length) {
      await noteUpdate(created.id, tpl.title || created.title, tpl.body, tpl.tags)
    }
    await loadList()
    selectedId.value = 0
    await selectNote(created.id)
    if (viewMode.value === 'read') viewMode.value = 'split'
    await nextTick()
    if (template === 'blank') titleEl.value?.focus()
    else editorArea.value?.focus()
  } catch (err) {
    ElMessage.error(
      t('notes.err.create', { error: err instanceof Error ? err.message : String(err) }),
    )
  }
}

function scheduleSave(): void {
  if (loadingNote) return
  saveState.value = 'saving'
  if (saveTimer !== null) clearTimeout(saveTimer)
  saveTimer = setTimeout(() => void saveNow(), SAVE_DEBOUNCE_MS)
}

async function saveNow(): Promise<void> {
  if (saveTimer !== null) {
    clearTimeout(saveTimer)
    saveTimer = null
  }
  if (!note.value || selectedId.value === 0) return
  try {
    await noteUpdate(selectedId.value, title.value, body.value, tags.value)
    note.value = {
      ...note.value,
      title: title.value.trim() || t('notes.untitled'),
      body: body.value,
      tags: [...tags.value],
      updatedAt: Math.floor(Date.now() / 1000),
    }
    saveState.value = 'saved'
    await loadList()
  } catch (err) {
    saveState.value = 'error'
    ElMessage.error(
      t('notes.err.save', { error: err instanceof Error ? err.message : String(err) }),
    )
  }
}

function flushSave(): void {
  if (saveTimer !== null) {
    clearTimeout(saveTimer)
    saveTimer = null
    void saveNow()
  }
}

async function removeNoteById(id: number): Promise<void> {
  if (id === selectedId.value && saveTimer !== null) {
    clearTimeout(saveTimer)
    saveTimer = null
  }
  try {
    await noteDelete(id)
    await loadList()
    if (id === selectedId.value) {
      saveState.value = 'idle'
      selectedId.value = 0
      note.value = null
      if (list.value.length > 0) {
        await selectNote(list.value[0].id)
      }
    }
    ElMessage.success(t('notes.toast.movedToTrash'))
  } catch (err) {
    saveState.value = 'error'
    ElMessage.error(
      t('notes.err.delete', { error: err instanceof Error ? err.message : String(err) }),
    )
  }
}

function openTrashTab(): void {
  const node = navStore.findByViewKey('notes-trash')
  if (!node) return
  tabsStore.openFromNode(node, navStore.parentOf(node.id)?.label)
}

// ---------------------------------------------------------------------------
// 大纲跳转（同时支持阅读/分屏锚点滚动与纯编辑态光标定位）
// ---------------------------------------------------------------------------
function jumpToHeading(line: number): void {
  const previewContainer = previewScrollEl.value ?? canvasScrollEl.value
  const headingEl = previewContainer?.querySelector(`#note-h-${line}`)
  if (headingEl) {
    headingEl.scrollIntoView({ behavior: 'smooth', block: 'start' })
  }
  const area = editorArea.value
  if (area && viewMode.value !== 'read') {
    const lines = body.value.split('\n')
    let offset = 0
    for (let i = 0; i < Math.min(line, lines.length); i++) offset += lines[i].length + 1
    area.focus()
    area.setSelectionRange(offset, offset)
    const ratio = lines.length > 1 ? line / lines.length : 0
    area.scrollTo({ top: Math.max(0, ratio * area.scrollHeight - 40), behavior: 'smooth' })
  }
}

function scrollDocumentTop(): void {
  previewScrollEl.value?.scrollTo({ top: 0, behavior: 'smooth' })
  canvasScrollEl.value?.scrollTo({ top: 0, behavior: 'smooth' })
  editorArea.value?.scrollTo({ top: 0, behavior: 'smooth' })
}

// ---------------------------------------------------------------------------
// 预览区交互：外链打开 / 待办勾选直接写回 Markdown / 代码块一键复制
// ---------------------------------------------------------------------------
function onPreviewClick(event: MouseEvent): void {
  if (!event.target || !(event.target instanceof Element)) return

  // 1. 待办复选框交互：直接翻转源码行并触发自动保存
  const checkBtn = event.target.closest<HTMLElement>('[data-task-line]')
  if (checkBtn) {
    const lineIdx = Number.parseInt(checkBtn.dataset.taskLine ?? '', 10)
    if (Number.isInteger(lineIdx) && lineIdx >= 0) {
      event.preventDefault()
      body.value = toggleMarkdownTaskLine(body.value, lineIdx)
    }
    return
  }

  // 2. 代码块一键复制
  const copyBtn = event.target.closest<HTMLButtonElement>('[data-code-copy]')
  if (copyBtn) {
    const codeText = copyBtn.closest('.notion-code')?.querySelector('pre code')?.textContent ?? ''
    event.preventDefault()
    void copyText(codeText)
      .then(() => {
        copyBtn.textContent = t('notes.code.copied')
        copyBtn.classList.add('is-copied')
        window.setTimeout(() => {
          copyBtn.textContent = t('notes.code.copy')
          copyBtn.classList.remove('is-copied')
        }, 1500)
      })
      .catch(() => ElMessage.error(t('common.copyFailed')))
    return
  }

  // 3. 安全外链交给系统浏览器
  const anchor = event.target.closest('a[href]')
  if (!anchor) return
  const href = anchor.getAttribute('href') || ''
  if (!isSafeExternalUrl(href)) return
  event.preventDefault()
  void openExternal(href).catch((err) => {
    ElMessage.error(
      t('notes.err.openLink', { error: err instanceof Error ? err.message : String(err) }),
    )
  })
}

function onReadDoubleClick(event: MouseEvent): void {
  if (viewMode.value !== 'read') return
  const target = event.target as Element | null
  if (target?.closest('button, a, pre')) return
  viewMode.value = 'edit'
  void nextTick(() => editorArea.value?.focus())
}

// ---------------------------------------------------------------------------
// Notion `/` 斜杠命令面板 + 选中文字浮出格式条
// ---------------------------------------------------------------------------
const slashMatch = ref<SlashCommandMatch | null>(null)
const slashActiveIdx = ref(0)
const slashPos = ref({ top: 0, left: 0 })

const bubbleVisible = ref(false)
const bubblePos = ref({ top: 0, left: 0 })

const allSlashCommands = computed<NoteSlashCommand[]>(() => [
  {
    id: 'h1',
    glyph: 'H1',
    label: t('notes.slash.h1.label'),
    description: t('notes.slash.h1.desc'),
    syntax: '#',
    keywords: ['h1', 'heading1', 'title', '标题', '一级'],
  },
  {
    id: 'h2',
    glyph: 'H2',
    label: t('notes.slash.h2.label'),
    description: t('notes.slash.h2.desc'),
    syntax: '##',
    keywords: ['h2', 'heading2', 'subtitle', '标题', '二级'],
  },
  {
    id: 'h3',
    glyph: 'H3',
    label: t('notes.slash.h3.label'),
    description: t('notes.slash.h3.desc'),
    syntax: '###',
    keywords: ['h3', 'heading3', '标题', '三级'],
  },
  {
    id: 'todo',
    glyph: '☑',
    label: t('notes.slash.todo.label'),
    description: t('notes.slash.todo.desc'),
    syntax: '- [ ]',
    keywords: ['todo', 'task', 'check', 'checkbox', '待办', '清单', '复选框'],
  },
  {
    id: 'bullet',
    glyph: '•',
    label: t('notes.slash.bullet.label'),
    description: t('notes.slash.bullet.desc'),
    syntax: '-',
    keywords: ['bullet', 'list', 'ul', '列表', '无序'],
  },
  {
    id: 'ordered',
    glyph: '1.',
    label: t('notes.slash.ordered.label'),
    description: t('notes.slash.ordered.desc'),
    syntax: '1.',
    keywords: ['number', 'ordered', 'ol', '编号', '有序'],
  },
  {
    id: 'callout',
    glyph: '💡',
    label: t('notes.slash.callout.label'),
    description: t('notes.slash.callout.desc'),
    syntax: '[!NOTE]',
    keywords: ['callout', 'note', 'tip', 'alert', '提示', '卡片'],
  },
  {
    id: 'quote',
    glyph: '❝',
    label: t('notes.slash.quote.label'),
    description: t('notes.slash.quote.desc'),
    syntax: '>',
    keywords: ['quote', 'blockquote', '引用', '摘录'],
  },
  {
    id: 'code',
    glyph: '</>',
    label: t('notes.slash.code.label'),
    description: t('notes.slash.code.desc'),
    syntax: '```',
    keywords: ['code', 'snippet', 'fence', '代码'],
  },
  {
    id: 'table',
    glyph: '⊞',
    label: t('notes.slash.table.label'),
    description: t('notes.slash.table.desc'),
    syntax: '| |',
    keywords: ['table', 'grid', '表格'],
  },
  {
    id: 'divider',
    glyph: '—',
    label: t('notes.slash.divider.label'),
    description: t('notes.slash.divider.desc'),
    syntax: '---',
    keywords: ['divider', 'hr', 'line', '分割线'],
  },
  {
    id: 'image',
    glyph: '🖼',
    label: t('notes.slash.image.label'),
    description: t('notes.slash.image.desc'),
    syntax: '![]()',
    keywords: ['image', 'img', 'pic', 'photo', '图片'],
  },
])

const filteredSlashCommands = computed(() =>
  slashMatch.value ? filterSlashCommands(allSlashCommands.value, slashMatch.value.query) : [],
)

function closeFloatingMenus(): void {
  slashMatch.value = null
  bubbleVisible.value = false
}

/** 轻量镜像测量 textarea 光标在视口中的像素坐标（无第三方依赖，自动夹紧视口边界）。 */
function measureTextareaCaret(area: HTMLTextAreaElement, index: number): { top: number; left: number } {
  const style = window.getComputedStyle(area)
  const mirror = document.createElement('div')
  const props = [
    'boxSizing',
    'width',
    'paddingTop',
    'paddingRight',
    'paddingBottom',
    'paddingLeft',
    'borderTopWidth',
    'borderRightWidth',
    'borderBottomWidth',
    'borderLeftWidth',
    'fontFamily',
    'fontSize',
    'fontWeight',
    'lineHeight',
    'letterSpacing',
    'tabSize',
  ] as const
  mirror.style.position = 'fixed'
  mirror.style.visibility = 'hidden'
  mirror.style.whiteSpace = 'pre-wrap'
  mirror.style.wordWrap = 'break-word'
  mirror.style.top = '-9999px'
  mirror.style.left = '-9999px'
  for (const prop of props) {
    mirror.style[prop] = style[prop]
  }
  mirror.textContent = area.value.slice(0, index)
  const marker = document.createElement('span')
  marker.textContent = '\u200b'
  mirror.appendChild(marker)
  document.body.appendChild(mirror)

  const rect = area.getBoundingClientRect()
  const rawTop = rect.top + marker.offsetTop - area.scrollTop
  const rawLeft = rect.left + marker.offsetLeft - area.scrollLeft
  document.body.removeChild(mirror)
  return { top: rawTop, left: rawLeft }
}

function updateSlashMenu(): void {
  const area = editorArea.value
  if (!area || document.activeElement !== area) {
    slashMatch.value = null
    return
  }
  const start = area.selectionStart ?? 0
  const end = area.selectionEnd ?? start
  if (start !== end) {
    slashMatch.value = null
    return
  }
  const match = detectSlashCommand(body.value, start)
  slashMatch.value = match
  if (!match) return

  bubbleVisible.value = false
  slashActiveIdx.value = 0
  const pt = measureTextareaCaret(area, match.start)
  const menuW = 292
  const menuH = 318
  const clampedLeft = Math.max(12, Math.min(pt.left, window.innerWidth - menuW - 12))
  const preferBelow = pt.top + 28
  const clampedTop =
    preferBelow + menuH > window.innerHeight - 16
      ? Math.max(12, pt.top - menuH - 6)
      : preferBelow
  slashPos.value = { top: clampedTop, left: clampedLeft }
}

function updateBubbleToolbar(): void {
  const area = editorArea.value
  if (!area || document.activeElement !== area || slashMatch.value) {
    bubbleVisible.value = false
    return
  }
  const start = area.selectionStart ?? 0
  const end = area.selectionEnd ?? start
  if (end - start <= 0) {
    bubbleVisible.value = false
    return
  }
  const mid = Math.floor((start + end) / 2)
  const pt = measureTextareaCaret(area, mid)
  const left = Math.max(120, Math.min(pt.left, window.innerWidth - 120))
  const top = Math.max(52, pt.top - 40)
  bubblePos.value = { top, left }
  bubbleVisible.value = true
}

function applyEditResult(result: { value: string; selectionStart: number; selectionEnd: number }): void {
  body.value = result.value
  void nextTick(() => {
    const area = editorArea.value
    if (!area) return
    area.focus()
    area.setSelectionRange(result.selectionStart, result.selectionEnd)
  })
}

function applySlashCommand(cmd: NoteSlashCommand): void {
  const match = slashMatch.value
  const area = editorArea.value
  slashMatch.value = null
  if (!match || !area) return

  const before = body.value.slice(0, match.start)
  const after = body.value.slice(match.end)

  if (cmd.id === 'image') {
    body.value = before + after
    void nextTick(() => {
      area.setSelectionRange(match.start, match.start)
      fileInput.value?.click()
    })
    return
  }

  let snippet = ''
  let caretOffset = 0
  switch (cmd.id) {
    case 'h1':
      snippet = '# '
      caretOffset = snippet.length
      break
    case 'h2':
      snippet = '## '
      caretOffset = snippet.length
      break
    case 'h3':
      snippet = '### '
      caretOffset = snippet.length
      break
    case 'todo':
      snippet = '- [ ] '
      caretOffset = snippet.length
      break
    case 'bullet':
      snippet = '- '
      caretOffset = snippet.length
      break
    case 'ordered':
      snippet = '1. '
      caretOffset = snippet.length
      break
    case 'callout':
      snippet = '> [!NOTE]\n> '
      caretOffset = snippet.length
      break
    case 'quote':
      snippet = '> '
      caretOffset = snippet.length
      break
    case 'code':
      snippet = '```ts\n\n```'
      caretOffset = 6
      break
    case 'table':
      snippet = '| 列 1 | 列 2 |\n| --- | --- |\n|  |  |'
      caretOffset = 2
      break
    case 'divider':
      snippet = '---\n'
      caretOffset = snippet.length
      break
  }

  const nextPos = match.start + caretOffset
  applyEditResult({
    value: before + snippet + after,
    selectionStart: nextPos,
    selectionEnd: nextPos,
  })
}

function applyBubbleAction(action: NoteBubbleAction): void {
  const area = editorArea.value
  if (!area) return
  const start = area.selectionStart ?? 0
  const end = area.selectionEnd ?? start
  bubbleVisible.value = false

  switch (action) {
    case 'bold':
      applyEditResult(wrapSelection(body.value, start, end, '**', '**', '粗体'))
      break
    case 'italic':
      applyEditResult(wrapSelection(body.value, start, end, '*', '*', '斜体'))
      break
    case 'strike':
      applyEditResult(wrapSelection(body.value, start, end, '~~', '~~', '删除线'))
      break
    case 'code':
      applyEditResult(wrapSelection(body.value, start, end, '`', '`', 'code'))
      break
    case 'link':
      applyEditResult(wrapSelection(body.value, start, end, '[', '](https://)', '链接文字'))
      break
    case 'heading':
      applyEditResult(toggleLinePrefix(body.value, start, end, '## '))
      break
    case 'quote':
      applyEditResult(toggleLinePrefix(body.value, start, end, '> '))
      break
  }
}

function onTitleKeydown(event: KeyboardEvent): void {
  if (isImeComposing(event)) return
  if (event.key === 'Enter') {
    event.preventDefault()
    if (viewMode.value === 'read') viewMode.value = 'edit'
    void nextTick(() => editorArea.value?.focus())
  }
}

function onEditorInput(): void {
  updateSlashMenu()
  bubbleVisible.value = false
}

function onEditorKeydown(event: KeyboardEvent): void {
  if (isImeComposing(event)) return
  const area = editorArea.value
  if (!area) return

  // 1. 斜杠命令菜单键盘接管
  if (slashMatch.value) {
    const cmds = filteredSlashCommands.value
    if (event.key === 'ArrowDown' && cmds.length) {
      event.preventDefault()
      slashActiveIdx.value = (slashActiveIdx.value + 1) % cmds.length
      return
    }
    if (event.key === 'ArrowUp' && cmds.length) {
      event.preventDefault()
      slashActiveIdx.value = (slashActiveIdx.value - 1 + cmds.length) % cmds.length
      return
    }
    if (event.key === 'Enter' && cmds.length) {
      event.preventDefault()
      applySlashCommand(cmds[slashActiveIdx.value] ?? cmds[0])
      return
    }
    if (event.key === 'Escape') {
      event.preventDefault()
      slashMatch.value = null
      return
    }
  }

  // 2. 常用编辑器快捷键（Ctrl/Cmd + B / I / E / K / S）
  const mod = event.ctrlKey || event.metaKey
  if (mod && !event.altKey) {
    const k = event.key.toLowerCase()
    if (k === 'b') {
      event.preventDefault()
      applyBubbleAction('bold')
      return
    }
    if (k === 'i') {
      event.preventDefault()
      applyBubbleAction('italic')
      return
    }
    if (k === 'e') {
      event.preventDefault()
      applyBubbleAction('code')
      return
    }
    if (k === 'k') {
      event.preventDefault()
      applyBubbleAction('link')
      return
    }
    if (k === 's') {
      event.preventDefault()
      void saveNow()
      return
    }
  }

  // 3. Tab / Shift+Tab 缩进与反缩进
  if (event.key === 'Tab') {
    event.preventDefault()
    const start = area.selectionStart ?? 0
    const end = area.selectionEnd ?? start
    applyEditResult(indentLines(body.value, start, end, event.shiftKey))
    return
  }

  // 4. Enter 自动续写待办清单 / 有序 / 无序列表
  if (
    event.key === 'Enter' &&
    !event.shiftKey &&
    !event.ctrlKey &&
    !event.altKey &&
    !event.metaKey
  ) {
    const start = area.selectionStart ?? body.value.length
    const end = area.selectionEnd ?? start
    const continuation = continueMarkdownList(body.value, start, end)
    if (!continuation) return
    event.preventDefault()
    applyEditResult(continuation)
  }
}

function onEditorKeyup(event: KeyboardEvent): void {
  if (event.key === 'Escape') {
    closeFloatingMenus()
    return
  }
  if (event.shiftKey && event.key.startsWith('Arrow')) {
    updateBubbleToolbar()
  }
}

function onEditorBlur(): void {
  flushSave()
  window.setTimeout(() => closeFloatingMenus(), 150)
}

// ---------------------------------------------------------------------------
// 图片粘贴 / 拖拽 / 选取与 .md 导出
// ---------------------------------------------------------------------------
function insertAtCursor(text: string): void {
  const area = editorArea.value
  if (!area) {
    body.value += text
    scheduleSave()
    return
  }
  const start = area.selectionStart ?? body.value.length
  const end = area.selectionEnd ?? start
  const pos = start + text.length
  applyEditResult({
    value: body.value.slice(0, start) + text + body.value.slice(end),
    selectionStart: pos,
    selectionEnd: pos,
  })
}

async function importImage(blob: Blob, extHint: string): Promise<void> {
  if (!blob.size) return
  if (blob.size > MAX_ASSET_MB * 1024 * 1024) {
    ElMessage.error(t('notes.err.imageTooLarge', { mb: MAX_ASSET_MB }))
    return
  }
  const ext = extHint || blob.type.split('/')[1] || 'png'
  const buffer = await blob.arrayBuffer()
  let binary = ''
  const bytes = new Uint8Array(buffer)
  for (let i = 0; i < bytes.length; i++) binary += String.fromCharCode(bytes[i])
  try {
    const refPath = await noteSaveAsset(btoa(binary), ext)
    insertAtCursor(`![${t('notes.editor.imageAlt')}](${refPath})`)
    ElMessage.success(t('notes.toast.imageInserted'))
  } catch (err) {
    ElMessage.error(
      t('notes.err.saveImage', { error: err instanceof Error ? err.message : String(err) }),
    )
  }
}

function onPaste(event: ClipboardEvent): void {
  const items = event.clipboardData?.items
  if (!items) return
  for (const item of items) {
    if (item.type.startsWith('image/')) {
      event.preventDefault()
      const file = item.getAsFile()
      if (file) void importImage(file, item.type.split('/')[1] || 'png')
      return
    }
  }
}

function onDrop(event: DragEvent): void {
  const files = event.dataTransfer?.files
  if (!files || files.length === 0) return
  event.preventDefault()
  const file = files[0]
  void importImage(file, file.name.split('.').pop() || file.type.split('/')[1] || 'png')
}

function onFilePick(event: Event): void {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (file) void importImage(file, file.name.split('.').pop() || 'png')
  input.value = ''
}

function exportMarkdown(): void {
  if (!note.value) return
  const blob = new Blob([body.value], { type: 'text/markdown;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `${(title.value || t('notes.untitled')).replace(/[\\/:*?"<>|]/g, '_')}.md`
  a.click()
  URL.revokeObjectURL(url)
}

// ---------------------------------------------------------------------------
// 草稿与偏好同步
// ---------------------------------------------------------------------------
function syncDraftStore(): void {
  drafts.saveNoteDraft({
    selectedId: selectedId.value,
    title: title.value,
    body: body.value,
    tagsText: tags.value.join(', '),
    keyword: keyword.value,
    activeTag: activeTag.value,
    dirty: saveState.value === 'saving' || saveState.value === 'error',
  })
}

watch(body, () => {
  scheduleSave()
  syncDraftStore()
})
watch(title, () => {
  void nextTick(autoResizeTitle)
  scheduleSave()
  syncDraftStore()
})
watch(
  tags,
  () => {
    scheduleSave()
    syncDraftStore()
  },
  { deep: true },
)
watch([keyword, activeTag], () => {
  syncDraftStore()
  void loadList()
})
watch(sidebarOpen, (v) => writeStorage(SIDEBAR_OPEN_KEY, v ? '1' : '0'))
watch(viewMode, (v) => {
  writeStorage(VIEW_MODE_KEY, v)
  closeFloatingMenus()
})
watch(fullWidth, (v) => writeStorage(FULL_WIDTH_KEY, v ? '1' : '0'))
watch(outlineOpen, (v) => writeStorage(OUTLINE_OPEN_KEY, v ? '1' : '0'))

async function applyPendingNoteJump(): Promise<void> {
  const id = handoff.takePendingNoteId()
  if (id <= 0) return
  flushSave()
  keyword.value = ''
  activeTag.value = ''
  await loadList()
  selectedId.value = 0
  await selectNote(id)
}

watch(
  () => handoff.pendingNoteId,
  (id) => {
    if (id > 0) void applyPendingNoteJump()
  },
)

onMounted(async () => {
  // 图片前缀只影响正文图片 URL，取不到时用默认值；不能让它阻断笔记列表加载。
  try {
    assetPrefix.value = await noteAssetURLPrefix()
  } catch {
    assetPrefix.value = '/__notes_assets/'
  }
  if (handoff.pendingNoteId > 0) {
    await applyPendingNoteJump()
    return
  }
  await loadList()
  const saved = drafts.noteDraft
  if (saved && saved.selectedId > 0 && list.value.some((n) => n.id === saved.selectedId)) {
    const restoreId = saved.selectedId
    const restoreDirty = saved.dirty
    const restoreTitle = saved.title
    const restoreBody = saved.body
    const restoreTags = parseTags(saved.tagsText)
    selectedId.value = 0
    await selectNote(restoreId)
    if (restoreDirty && note.value) {
      loadingNote = true
      title.value = restoreTitle
      body.value = restoreBody
      tags.value = restoreTags
      await nextTick()
      autoResizeTitle()
      loadingNote = false
      scheduleSave()
    }
  } else if (list.value.length > 0) {
    // 像 Notion 一样自动打开最近一篇，避免每次进入看到冰冷空白屏
    selectedId.value = 0
    await selectNote(list.value[0].id)
  }
})

onActivated(() => {
  void loadList()
})

onDeactivated(() => {
  closeFloatingMenus()
  syncDraftStore()
  flushSave()
})

onBeforeUnmount(() => {
  closeFloatingMenus()
  syncDraftStore()
  flushSave()
})
</script>

<template>
  <div class="n-workspace">
    <!-- 左：Notion 风格页面侧栏 -->
    <NotesSidebar
      v-if="sidebarOpen"
      class="n-workspace__sidebar"
      :items="list"
      :selected-id="selectedId"
      :keyword="keyword"
      :active-tag="activeTag"
      :all-tags="allTags"
      @update:keyword="(v) => (keyword = v)"
      @update:active-tag="(v) => (activeTag = v)"
      @select="selectNote"
      @create="createNote('blank')"
      @delete="removeNoteById"
      @collapse="sidebarOpen = false"
      @open-trash="openTrashTab"
    />

    <!-- 中：无边框文档主工作台 -->
    <main class="n-main">
      <!-- 顶部极简 Notion 面包屑与控制栏 -->
      <header class="n-topbar">
        <div class="flex min-w-0 items-center gap-2">
          <button
            v-if="!sidebarOpen"
            type="button"
            class="n-top-btn"
            :title="t('notes.sidebar.expandTip')"
            :aria-label="t('notes.sidebar.expandTip')"
            @click="sidebarOpen = true"
          >
            <el-icon :size="13"><Expand /></el-icon>
          </button>

          <nav class="n-breadcrumb" aria-label="Breadcrumb">
            <span class="n-breadcrumb__root">{{ t('notes.nav.root') }}</span>
            <template v-if="note">
              <span class="n-breadcrumb__sep">/</span>
              <span class="n-breadcrumb__cur">{{ title || t('notes.untitled') }}</span>
            </template>
          </nav>

          <span v-if="note" class="n-save-pill" :class="`is-${saveState}`">
            <span class="n-save-pill__dot" aria-hidden="true" />
            <span>
              {{
                saveState === 'saving'
                  ? t('notes.save.saving')
                  : saveState === 'saved'
                    ? t('notes.save.saved')
                    : saveState === 'error'
                      ? t('notes.save.error')
                      : t('notes.save.ready')
              }}
            </span>
          </span>
        </div>

        <div v-if="note" class="flex shrink-0 items-center gap-1.5">
          <!-- 三态模式切换：编辑 / 分屏 / 阅读 -->
          <div class="n-mode-switch" role="tablist">
            <button
              type="button"
              role="tab"
              :aria-selected="viewMode === 'edit'"
              :class="viewMode === 'edit' ? 'is-on' : ''"
              :title="t('notes.mode.editTip')"
              @click="viewMode = 'edit'"
            >
              {{ t('notes.mode.edit') }}
            </button>
            <button
              type="button"
              role="tab"
              :aria-selected="viewMode === 'split'"
              :class="viewMode === 'split' ? 'is-on' : ''"
              :title="t('notes.mode.splitTip')"
              @click="viewMode = 'split'"
            >
              {{ t('notes.mode.split') }}
            </button>
            <button
              type="button"
              role="tab"
              :aria-selected="viewMode === 'read'"
              :class="viewMode === 'read' ? 'is-on' : ''"
              :title="t('notes.mode.readTip')"
              @click="viewMode = 'read'"
            >
              {{ t('notes.mode.read') }}
            </button>
          </div>

          <button
            v-if="viewMode !== 'split'"
            type="button"
            class="n-top-chip"
            :class="fullWidth ? 'is-on' : ''"
            :title="t('notes.topbar.fullWidthTip')"
            @click="fullWidth = !fullWidth"
          >
            {{ t('notes.topbar.fullWidth') }}
          </button>

          <button
            type="button"
            class="n-top-chip n-outline-toggle"
            :class="outlineOpen ? 'is-on' : ''"
            :title="t('notes.topbar.outlineTip')"
            @click="outlineOpen = !outlineOpen"
          >
            <el-icon :size="11"><List /></el-icon>
            <span>{{ t('notes.topbar.outline') }}</span>
          </button>

          <span class="mx-0.5 h-3.5 w-px bg-c-border-soft" aria-hidden="true" />

          <button
            v-if="viewMode !== 'read'"
            type="button"
            class="n-top-btn"
            :title="t('notes.editor.insertImage')"
            @click="fileInput?.click()"
          >
            <el-icon :size="13"><Picture /></el-icon>
          </button>
          <input ref="fileInput" type="file" accept="image/*" hidden @change="onFilePick" />

          <button
            type="button"
            class="n-top-btn"
            :title="t('notes.editor.exportMd')"
            @click="exportMarkdown"
          >
            <el-icon :size="13"><Download /></el-icon>
          </button>

          <button
            type="button"
            class="n-top-btn is-danger"
            :title="t('notes.topbar.moveToTrash')"
            @click="removeNoteById(note.id)"
          >
            <el-icon :size="13"><Delete /></el-icon>
          </button>
        </div>
      </header>

      <!-- 文档工作区（加载完或新建后展示 Notion 纸面） -->
      <div v-if="note" class="n-doc-shell">
        <!-- 文档头：无边框大标题 + Notion 属性条（三种模式共用，零表单割裂感） -->
        <section
          class="n-doc-header"
          :class="{ 'is-full': fullWidth || viewMode === 'split' }"
        >
          <textarea
            ref="titleEl"
            v-model="title"
            rows="1"
            maxlength="200"
            spellcheck="false"
            class="n-doc-title"
            :placeholder="t('notes.editor.titlePlaceholder')"
            @keydown="onTitleKeydown"
            @blur="flushSave"
          />

          <div class="n-doc-props">
            <NoteTagBar
              :tags="tags"
              :suggestions="allTags"
              @update:tags="(next) => (tags = next)"
            />

            <div class="n-doc-metrics">
              <span>{{ t('notes.prop.updatedAt', { time: relativeTime(note.updatedAt) }) }}</span>
              <span class="opacity-45">·</span>
              <span class="font-mono tabular-nums">{{ t('notes.prop.words', { count: metrics.words }) }}</span>
              <template v-if="metrics.readMinutes > 0">
                <span class="opacity-45">·</span>
                <span>{{ t('notes.prop.readMin', { min: metrics.readMinutes }) }}</span>
              </template>
              <template v-if="assetCount > 0">
                <span class="opacity-45">·</span>
                <span>{{ t('notes.prop.images', { count: assetCount }) }}</span>
              </template>
            </div>
          </div>
        </section>

        <!-- 正文区：编辑 / 分屏 / 阅读 -->
        <div
          class="n-doc-stage"
          :class="[`is-${viewMode}`, { 'is-full': fullWidth }]"
        >
          <!-- 写作面（编辑 / 分屏） -->
          <div v-if="viewMode !== 'read'" class="n-pane n-pane--edit">
            <textarea
              ref="editorArea"
              v-model="body"
              class="n-editor-textarea"
              spellcheck="false"
              :placeholder="t('notes.editor.bodyPrompt')"
              @input="onEditorInput"
              @keydown="onEditorKeydown"
              @keyup="onEditorKeyup"
              @mouseup="updateBubbleToolbar"
              @click="updateSlashMenu"
              @paste="onPaste"
              @drop="onDrop"
              @dragover.prevent
              @blur="onEditorBlur"
            />
            <div class="n-editor-whisper">
              <span class="truncate" :title="t('notes.editor.slashHint', { mb: MAX_ASSET_MB })">
                {{ t('notes.editor.slashHint', { mb: MAX_ASSET_MB }) }}
              </span>
              <button
                type="button"
                class="n-whisper-btn"
                @click="fileInput?.click()"
              >
                <el-icon :size="11"><Picture /></el-icon>
                <span>{{ t('notes.editor.insertImage') }}</span>
              </button>
            </div>
          </div>

          <!-- 实时渲染阅读面（分屏 / 阅读） -->
          <div
            v-if="viewMode !== 'edit'"
            ref="previewScrollEl"
            class="n-pane n-pane--read"
            @dblclick="onReadDoubleClick"
          >
            <article
              class="n-prose"
              :class="{ 'is-centered': viewMode === 'read' && !fullWidth }"
              v-html="previewHtml"
              @click="onPreviewClick"
            />
            <div v-if="viewMode === 'read'" class="n-read-whisper">
              {{ t('notes.editor.readClickHint') }}
            </div>
          </div>
        </div>
      </div>

      <!-- 空态欢迎页：Notion 风格模板卡片一键起稿 -->
      <div v-else ref="canvasScrollEl" class="n-welcome">
        <div class="n-welcome__inner">
          <span class="n-welcome__mark">
            <el-icon :size="24"><DocumentAdd /></el-icon>
          </span>
          <h2 class="n-welcome__title">{{ t('notes.empty.welcome') }}</h2>
          <p class="n-welcome__desc">{{ t('notes.empty.desc') }}</p>

          <div class="n-tpl-grid">
            <button type="button" class="n-tpl-card" @click="createNote('blank')">
              <el-icon :size="16" class="text-brand-400"><Document /></el-icon>
              <span class="n-tpl-card__name">{{ t('notes.tpl.blank') }}</span>
              <span class="n-tpl-card__desc">{{ t('notes.tpl.blankDesc') }}</span>
            </button>
            <button type="button" class="n-tpl-card" @click="createNote('meeting')">
              <el-icon :size="16" class="text-sky-300"><Tickets /></el-icon>
              <span class="n-tpl-card__name">{{ t('notes.tpl.meeting') }}</span>
              <span class="n-tpl-card__desc">{{ t('notes.tpl.meetingDesc') }}</span>
            </button>
            <button type="button" class="n-tpl-card" @click="createNote('tech')">
              <el-icon :size="16" class="text-emerald-400"><List /></el-icon>
              <span class="n-tpl-card__name">{{ t('notes.tpl.tech') }}</span>
              <span class="n-tpl-card__desc">{{ t('notes.tpl.techDesc') }}</span>
            </button>
            <button type="button" class="n-tpl-card" @click="createNote('reading')">
              <el-icon :size="16" class="text-violet-300"><Reading /></el-icon>
              <span class="n-tpl-card__name">{{ t('notes.tpl.reading') }}</span>
              <span class="n-tpl-card__desc">{{ t('notes.tpl.readingDesc') }}</span>
            </button>
          </div>
        </div>
      </div>
    </main>

    <!-- 右：Notion 风格文档大纲轨 -->
    <NoteOutlineRail
      v-if="showOutline"
      class="n-workspace__outline"
      :items="toc"
      :asset-count="assetCount"
      @jump="jumpToHeading"
      @scroll-top="scrollDocumentTop"
    />

    <!-- `/` 斜杠命令面板 -->
    <NoteSlashMenu
      v-if="slashMatch"
      :commands="filteredSlashCommands"
      :active-index="slashActiveIdx"
      :top="slashPos.top"
      :left="slashPos.left"
      @hover="(idx) => (slashActiveIdx = idx)"
      @select="applySlashCommand"
    />

    <!-- 选中文字浮出格式条 -->
    <NoteBubbleToolbar
      v-if="bubbleVisible"
      :top="bubblePos.top"
      :left="bubblePos.left"
      @action="applyBubbleAction"
    />
  </div>
</template>

<style scoped>
/* ---------------------------------------------------------------------------
 * Notion 风格全宽贴边三区文档工作台（容器查询自适应，无外框堆叠与毛玻璃）
 * ------------------------------------------------------------------------- */
.n-workspace {
  container-type: inline-size;
  container-name: notes-workspace;
  display: flex;
  height: 100%;
  min-height: 0;
  width: 100%;
  overflow: hidden;
  background: var(--c-surface-2);
}

.n-main {
  container-type: inline-size;
  container-name: notes-main;
  display: flex;
  min-width: 0;
  min-height: 0;
  flex: 1;
  flex-direction: column;
  overflow: hidden;
  background: var(--c-surface-2);
}

/* 窄容器自动收起右侧大纲，确保正文拥有舒适写作宽度 */
@container notes-workspace (max-width: 1060px) {
  .n-workspace__outline {
    display: none;
  }
  .n-outline-toggle {
    display: none;
  }
}

@container notes-workspace (max-width: 720px) {
  .n-workspace__sidebar {
    width: 210px;
  }
}

/* ----- 顶部极简 Notion 导航栏 ----- */
.n-topbar {
  display: flex;
  height: 42px;
  flex-shrink: 0;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  border-bottom: 1px solid var(--c-border-soft);
  background: var(--c-surface);
  padding: 0 14px;
}

.n-breadcrumb {
  display: flex;
  min-width: 0;
  align-items: center;
  gap: 6px;
  font-size: 12px;
}
.n-breadcrumb__root {
  flex-shrink: 0;
  color: var(--c-muted);
}
.n-breadcrumb__sep {
  flex-shrink: 0;
  color: var(--c-placeholder);
}
.n-breadcrumb__cur {
  min-width: 0;
  max-width: 320px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-weight: 500;
  color: var(--c-strong);
}

.n-save-pill {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  gap: 4px;
  border-radius: 999px;
  padding: 1px 7px;
  font-size: 10.5px;
  color: var(--c-placeholder);
}
.n-save-pill__dot {
  height: 5px;
  width: 5px;
  border-radius: 999px;
  background: var(--c-placeholder);
}
.n-save-pill.is-saving { color: rgb(var(--ac-amber-300)); }
.n-save-pill.is-saving .n-save-pill__dot { background: rgb(var(--ac-amber-400)); }
.n-save-pill.is-saved { color: rgb(var(--ac-emerald-300)); }
.n-save-pill.is-saved .n-save-pill__dot { background: rgb(var(--ac-emerald-400)); }
.n-save-pill.is-error { color: rgb(var(--ac-rose-300)); }
.n-save-pill.is-error .n-save-pill__dot { background: rgb(var(--ac-rose-400)); }

.n-mode-switch {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  border-radius: 7px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-fill-faint);
  padding: 2px;
}
.n-mode-switch button {
  border: 0;
  border-radius: 5px;
  background: transparent;
  padding: 2px 9px;
  font-size: 11px;
  color: var(--c-muted);
  cursor: pointer;
  transition: background-color 140ms ease, color 140ms ease;
}
.n-mode-switch button:hover {
  color: var(--c-strong);
}
.n-mode-switch button.is-on {
  background: var(--c-surface-2);
  color: var(--c-strong);
  font-weight: 500;
  box-shadow: var(--c-shadow-card);
}

.n-top-chip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: 24px;
  border-radius: 6px;
  border: 1px solid var(--c-border-soft);
  background: transparent;
  padding: 0 8px;
  font-size: 11px;
  color: var(--c-muted);
  cursor: pointer;
  transition: background-color 140ms ease, border-color 140ms ease, color 140ms ease;
}
.n-top-chip:hover {
  border-color: var(--c-border-strong);
  background: var(--c-hover);
  color: var(--c-strong);
}
.n-top-chip.is-on {
  border-color: rgb(var(--ac-brand-400) / 0.42);
  background: rgb(var(--ac-brand-400) / 0.11);
  color: rgb(var(--ac-brand-300));
}

.n-top-btn {
  display: inline-flex;
  height: 26px;
  width: 26px;
  align-items: center;
  justify-content: center;
  border: 1px solid transparent;
  border-radius: 6px;
  background: transparent;
  color: var(--c-muted);
  cursor: pointer;
  transition: background-color 140ms ease, color 140ms ease, border-color 140ms ease;
}
.n-top-btn:hover {
  border-color: var(--c-border-soft);
  background: var(--c-hover);
  color: var(--c-strong);
}
.n-top-btn.is-danger:hover {
  border-color: rgb(var(--ac-rose-400) / 0.35);
  background: rgb(var(--ac-rose-400) / 0.12);
  color: rgb(var(--ac-rose-300));
}

/* ----- 文档纸面壳：无边框大标题 + 属性区 + 正文 ----- */
.n-doc-shell {
  display: flex;
  min-height: 0;
  flex: 1;
  flex-direction: column;
  overflow: hidden;
}

.n-doc-header {
  flex-shrink: 0;
  width: 100%;
  max-width: 780px;
  margin-inline: auto;
  padding: 24px 36px 14px;
  border-bottom: 1px solid var(--c-border-soft);
  transition: max-width 200ms cubic-bezier(0.16, 1, 0.3, 1);
}
.n-doc-header.is-full {
  max-width: 100%;
  padding: 18px 28px 12px;
}

.n-doc-title {
  display: block;
  width: 100%;
  resize: none;
  overflow: hidden;
  border: 0;
  background: transparent;
  padding: 0;
  font-family: var(--wb-display, inherit);
  font-size: 29px;
  font-weight: 700;
  line-height: 1.28;
  letter-spacing: -0.025em;
  color: var(--c-strong);
  outline: none;
}
.n-doc-title::placeholder {
  color: var(--c-placeholder);
  opacity: 0.65;
}

.n-doc-props {
  margin-top: 10px;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px 16px;
}

.n-doc-metrics {
  display: inline-flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 5px;
  font-size: 11px;
  color: var(--c-placeholder);
}

/* ----- 正文舞台（编辑 / 分屏 / 阅读） ----- */
.n-doc-stage {
  display: flex;
  min-height: 0;
  flex: 1;
  overflow: hidden;
}

.n-doc-stage.is-split {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
}

/* 主区较窄时分屏优雅回落为上下结构，避免单列过窄挤压 */
@container notes-main (max-width: 680px) {
  .n-doc-stage.is-split {
    grid-template-columns: minmax(0, 1fr);
    grid-template-rows: minmax(220px, 1fr) minmax(220px, 1fr);
  }
  .n-doc-stage.is-split .n-pane--read {
    border-left: 0;
    border-top: 1px solid var(--c-border-soft);
  }
}

.n-pane {
  display: flex;
  min-width: 0;
  min-height: 0;
  flex: 1;
  flex-direction: column;
  overflow: hidden;
}

.n-doc-stage.is-split .n-pane--read {
  border-left: 1px solid var(--c-border-soft);
  background: var(--c-surface);
}

.n-editor-textarea {
  flex: 1;
  min-height: 0;
  width: 100%;
  max-width: 780px;
  margin-inline: auto;
  resize: none;
  border: 0;
  background: transparent;
  padding: 20px 36px 40px;
  box-sizing: border-box;
  font-family: inherit;
  font-size: 14.5px;
  line-height: 1.82;
  color: var(--c-text);
  outline: none;
}
.n-doc-stage.is-full .n-editor-textarea,
.n-doc-stage.is-split .n-editor-textarea {
  max-width: 100%;
  padding: 18px 28px 36px;
}
.n-editor-textarea::placeholder {
  color: var(--c-placeholder);
}

.n-editor-whisper {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  border-top: 1px solid var(--c-border-soft);
  background: var(--c-surface);
  padding: 5px 16px;
  font-size: 11px;
  color: var(--c-placeholder);
}

.n-whisper-btn {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  gap: 4px;
  border: 0;
  border-radius: 5px;
  background: transparent;
  padding: 2px 6px;
  font-size: 11px;
  color: var(--c-muted);
  cursor: pointer;
  transition: background-color 130ms ease, color 130ms ease;
}
.n-whisper-btn:hover {
  background: var(--c-hover);
  color: var(--c-strong);
}

.n-pane--read {
  overflow-y: auto;
}

.n-prose {
  width: 100%;
  padding: 20px 28px 56px;
  box-sizing: border-box;
  font-size: 14.5px;
  line-height: 1.8;
  color: var(--c-text);
}
.n-prose.is-centered {
  max-width: 780px;
  margin-inline: auto;
  padding: 24px 36px 64px;
}

.n-read-whisper {
  margin-top: auto;
  padding: 8px 16px 14px;
  text-align: center;
  font-size: 11px;
  color: var(--c-placeholder);
}

/* ----- Notion 风格 Markdown 阅读排版 ----- */
:deep(.n-prose > :first-child) { margin-top: 0; }
:deep(.n-prose h1),
:deep(.n-prose h2),
:deep(.n-prose h3) {
  color: var(--c-strong);
  font-weight: 650;
  letter-spacing: -0.015em;
  scroll-margin-top: 16px;
}
:deep(.n-prose h1) {
  margin: 24px 0 10px;
  padding-bottom: 6px;
  border-bottom: 1px solid var(--c-border-soft);
  font-size: 22px;
  line-height: 1.35;
}
:deep(.n-prose h2) {
  margin: 22px 0 8px;
  font-size: 18px;
  line-height: 1.4;
}
:deep(.n-prose h3) {
  margin: 16px 0 6px;
  font-size: 15.5px;
  line-height: 1.45;
}
:deep(.n-prose p) { margin: 8px 0; }
:deep(.n-prose ul) { list-style-type: disc; padding-left: 1.55em; margin: 8px 0; }
:deep(.n-prose ol) { list-style-type: decimal; padding-left: 1.55em; margin: 8px 0; }
:deep(.n-prose li) { margin: 3px 0; }
:deep(.n-prose hr) {
  margin: 20px 0;
  border: 0;
  border-top: 1px solid var(--c-border-soft);
}
:deep(.n-prose a) {
  color: rgb(var(--ac-brand-400));
  text-decoration: underline;
  text-underline-offset: 3px;
  text-decoration-color: rgb(var(--ac-brand-400) / 0.45);
  cursor: pointer;
}
:deep(.n-prose a:hover) {
  text-decoration-color: rgb(var(--ac-brand-400));
}
:deep(.n-prose code) {
  border-radius: 4px;
  background: var(--c-fill);
  padding: 1.5px 5px;
  font-family: var(--wb-mono, 'Cascadia Mono', Consolas, ui-monospace, monospace);
  font-size: 0.88em;
  color: rgb(var(--ac-rose-300));
}
:deep(.n-prose blockquote) {
  margin: 12px 0;
  border-left: 3px solid rgb(var(--ac-brand-400) / 0.7);
  padding: 2px 14px;
  color: var(--c-secondary);
}
:deep(.n-prose img) {
  max-width: 100%;
  margin: 12px 0;
  border-radius: 8px;
  border: 1px solid var(--c-border-soft);
  box-shadow: var(--c-shadow-card);
}
:deep(.n-prose table) {
  width: 100%;
  margin: 14px 0;
  border-collapse: collapse;
  font-size: 13px;
  overflow: hidden;
  border-radius: 8px;
  border: 1px solid var(--c-border);
}
:deep(.n-prose th) {
  background: var(--c-fill-faint);
  font-weight: 600;
  color: var(--c-strong);
  text-align: left;
}
:deep(.n-prose th),
:deep(.n-prose td) {
  border: 1px solid var(--c-border-soft);
  padding: 7px 10px;
}

/* 交互式待办复选框（Notion Checklist） */
:deep(.n-prose li.notion-task-item) {
  list-style: none;
  margin-left: -1.45em;
  display: flex;
  align-items: flex-start;
  gap: 8px;
}
:deep(.n-prose li.notion-task-item > p) {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  margin: 2px 0;
  width: 100%;
}
:deep(.n-prose .notion-task-check) {
  position: relative;
  margin-top: 4px;
  height: 15px;
  width: 15px;
  flex-shrink: 0;
  border-radius: 4px;
  border: 1.5px solid var(--c-border-strong);
  background: var(--c-surface-2);
  cursor: pointer;
  transition: background-color 140ms ease, border-color 140ms ease;
}
:deep(.n-prose .notion-task-check:hover) {
  border-color: rgb(var(--ac-brand-400));
}
:deep(.n-prose .notion-task-check.is-checked) {
  border-color: rgb(var(--ac-emerald-400));
  background: rgb(var(--ac-emerald-400));
}
:deep(.n-prose .notion-task-check.is-checked::after) {
  content: '';
  position: absolute;
  left: 4px;
  top: 1px;
  width: 4px;
  height: 8px;
  border: solid #ffffff;
  border-width: 0 1.8px 1.8px 0;
  transform: rotate(45deg);
}
:deep(.n-prose li.is-task-done > .notion-task-text),
:deep(.n-prose li.is-task-done > p > .notion-task-text) {
  color: var(--c-muted);
  text-decoration: line-through;
  text-decoration-color: var(--c-border-strong);
}

/* Notion 风格 Callout 提示框 */
:deep(.n-prose .notion-callout) {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  margin: 14px 0;
  border-radius: 9px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-fill-faint);
  padding: 11px 14px;
}
:deep(.n-prose .notion-callout.is-note) {
  border-color: rgb(var(--ac-sky-300) / 0.25);
  background: rgb(var(--ac-sky-300) / 0.07);
}
:deep(.n-prose .notion-callout.is-tip) {
  border-color: rgb(var(--ac-emerald-400) / 0.25);
  background: rgb(var(--ac-emerald-400) / 0.07);
}
:deep(.n-prose .notion-callout.is-important) {
  border-color: rgb(var(--ac-violet-300) / 0.28);
  background: rgb(var(--ac-violet-300) / 0.08);
}
:deep(.n-prose .notion-callout.is-warning) {
  border-color: rgb(var(--ac-amber-400) / 0.3);
  background: rgb(var(--ac-amber-400) / 0.09);
}
:deep(.n-prose .notion-callout__icon) {
  flex-shrink: 0;
  font-size: 15px;
  line-height: 1.5;
}
:deep(.n-prose .notion-callout__body) {
  min-width: 0;
  flex: 1;
}
:deep(.n-prose .notion-callout__title) {
  margin-bottom: 2px;
  font-size: 12px;
  font-weight: 600;
  color: var(--c-strong);
}
:deep(.n-prose .notion-callout__body p) {
  margin: 2px 0 0;
  font-size: 13.5px;
  color: var(--c-secondary);
}

/* Notion 风格代码块卡片（语言标签 + 一键复制） */
:deep(.n-prose .notion-code) {
  margin: 14px 0;
  overflow: hidden;
  border-radius: 9px;
  border: 1px solid var(--c-border);
  background: var(--c-surface-3);
}
:deep(.n-prose .notion-code__head) {
  display: flex;
  align-items: center;
  justify-content: space-between;
  border-bottom: 1px solid var(--c-border-soft);
  padding: 5px 10px 5px 12px;
}
:deep(.n-prose .notion-code__lang) {
  font-family: var(--wb-mono, ui-monospace, monospace);
  font-size: 10.5px;
  text-transform: lowercase;
  color: var(--c-muted);
}
:deep(.n-prose .notion-code__copy) {
  border: 1px solid var(--c-border-soft);
  border-radius: 5px;
  background: var(--c-surface-2);
  padding: 1px 7px;
  font-size: 10.5px;
  color: var(--c-secondary);
  cursor: pointer;
  transition: border-color 120ms ease, color 120ms ease;
}
:deep(.n-prose .notion-code__copy:hover) {
  border-color: var(--c-border-strong);
  color: var(--c-strong);
}
:deep(.n-prose .notion-code__copy.is-copied) {
  border-color: rgb(var(--ac-emerald-400) / 0.45);
  color: rgb(var(--ac-emerald-300));
}
:deep(.n-prose .notion-code pre) {
  margin: 0;
  overflow-x: auto;
  padding: 12px 14px;
  background: transparent;
}
:deep(.n-prose .notion-code pre code) {
  background: transparent;
  padding: 0;
  font-size: 12.5px;
  line-height: 1.65;
  color: var(--c-text);
}

/* ----- 空态欢迎与模板卡片 ----- */
.n-welcome {
  display: flex;
  flex: 1;
  min-height: 0;
  align-items: center;
  justify-content: center;
  overflow-y: auto;
  padding: 32px;
}
.n-welcome__inner {
  width: 100%;
  max-width: 580px;
  text-align: center;
}
.n-welcome__mark {
  display: inline-flex;
  height: 46px;
  width: 46px;
  align-items: center;
  justify-content: center;
  border-radius: 12px;
  border: 1px solid var(--c-border);
  background: var(--c-surface);
  color: rgb(var(--ac-brand-400));
  box-shadow: var(--c-shadow-card);
}
.n-welcome__title {
  margin: 14px 0 6px;
  font-size: 20px;
  font-weight: 650;
  letter-spacing: -0.015em;
  color: var(--c-strong);
}
.n-welcome__desc {
  margin: 0;
  font-size: 13px;
  color: var(--c-muted);
}

.n-tpl-grid {
  margin-top: 22px;
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}
.n-tpl-card {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 4px;
  border-radius: 10px;
  border: 1px solid var(--c-border);
  background: var(--c-surface);
  padding: 13px 14px;
  text-align: left;
  cursor: pointer;
  transition: border-color 150ms ease, background-color 150ms ease, transform 150ms ease;
}
.n-tpl-card:hover {
  border-color: rgb(var(--ac-brand-400) / 0.45);
  background: var(--c-surface-2);
  transform: translateY(-1px);
  box-shadow: var(--c-shadow-card);
}
.n-tpl-card__name {
  margin-top: 4px;
  font-size: 13px;
  font-weight: 600;
  color: var(--c-strong);
}
.n-tpl-card__desc {
  font-size: 11.5px;
  color: var(--c-muted);
}
</style>

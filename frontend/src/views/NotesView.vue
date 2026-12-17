<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onDeactivated, onMounted, ref, watch } from 'vue'
import MarkdownIt from 'markdown-it'
import {
  ArrowLeft,
  ArrowRight,
  ArrowUp,
  Delete,
  DocumentAdd,
  Download,
  Picture,
  Search,
  View,
} from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'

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
import { getDateLocale, useI18n } from '@/i18n'
import { useDraftsStore } from '@/stores/drafts'
import { useWorkbenchHandoffStore } from '@/stores/workbenchHandoff'
import type { Note, NoteSummary } from '@/types/notes'
import { isImeComposing } from '@/utils/ime'
import {
  continueMarkdownList,
  extractAssetRefs,
  isSafeExternalUrl,
  parseToc,
  rewriteAssetUrls,
} from '@/utils/note-markdown'

const SAVE_DEBOUNCE_MS = 800
const MAX_ASSET_MB = 20
const SIDEBAR_OPEN_KEY = 'bailiwork.notes.sidebar-open'

function readSidebarOpen(): boolean {
  try {
    return localStorage.getItem(SIDEBAR_OPEN_KEY) !== '0'
  } catch {
    return true
  }
}

const { t } = useI18n()
const drafts = useDraftsStore()
const handoff = useWorkbenchHandoffStore()
const list = ref<NoteSummary[]>([])
const selectedId = ref<number>(drafts.noteDraft?.selectedId ?? 0)
const note = ref<Note | null>(null)
const title = ref(drafts.noteDraft?.title ?? '')
const body = ref(drafts.noteDraft?.body ?? '')
const tagsText = ref(drafts.noteDraft?.tagsText ?? '')
const keyword = ref(drafts.noteDraft?.keyword ?? '')
const activeTag = ref(drafts.noteDraft?.activeTag ?? '')
const assetPrefix = ref('/__notes_assets/')
const saveState = ref<'idle' | 'saving' | 'saved' | 'error'>('idle')
const loading = ref(false)
const previewVisible = ref(false)
const sidebarOpen = ref(readSidebarOpen())
// 收起态下悬停左边缘临时展开；离开侧栏即恢复，不写入本地状态。
const sidebarHoverOpen = ref(false)
const editorArea = ref<HTMLTextAreaElement | null>(null)
const previewPane = ref<HTMLElement | null>(null)
const fileInput = ref<HTMLInputElement | null>(null)
let saveTimer: ReturnType<typeof setTimeout> | null = null
// 加载笔记时给标题/正文/标签赋值会触发 watch，用该标志抑制一次多余的自动保存。
let loadingNote = false

// markdown-it：html:false 防脚本文本注入；给标题注入 id 供目录跳转。
const md = new MarkdownIt({ html: false, linkify: true, breaks: true })
md.renderer.rules.heading_open = (tokens, idx, options, _env, self) => {
  const token = tokens[idx]
  const line = token.map?.[0] ?? 0
  token.attrSet('id', `note-h-${line}`)
  return self.renderToken(tokens, idx, options)
}

const showPreview = computed(() => previewVisible.value && note.value !== null)
const sidebarVisible = computed(() => sidebarOpen.value || sidebarHoverOpen.value)
const previewHtml = computed(() =>
  rewriteAssetUrls(note.value ? md.render(body.value) : '', assetPrefix.value),
)
const toc = computed(() => parseToc(body.value))
const allTags = computed(() => {
  const set = new Set<string>()
  for (const item of list.value) for (const tag of item.tags) set.add(tag)
  return Array.from(set).sort()
})

async function loadList(): Promise<void> {
  try {
    list.value = await noteList({ query: keyword.value, tag: activeTag.value })
  } catch (err) {
    ElMessage.error(
      t('notes.err.loadList', { error: err instanceof Error ? err.message : String(err) }),
    )
  }
}

async function selectNote(id: number): Promise<void> {
  if (id === selectedId.value) return
  flushSave()
  selectedId.value = id
  loading.value = true
  loadingNote = true
  try {
    const n = await noteGet(id)
    note.value = n
    title.value = n.title
    body.value = n.body
    tagsText.value = n.tags.join(', ')
    saveState.value = 'idle'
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

async function createNote(): Promise<void> {
  flushSave()
  try {
    const n = await noteCreate('')
    await loadList()
    selectedId.value = 0
    await selectNote(n.id)
    await nextTick()
    editorArea.value?.focus()
  } catch (err) {
    ElMessage.error(
      t('notes.err.create', { error: err instanceof Error ? err.message : String(err) }),
    )
  }
}

function parseTags(input: string): string[] {
  return Array.from(new Set(input.split(/[,，]/).map((t) => t.trim()).filter(Boolean)))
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
    await noteUpdate(selectedId.value, title.value, body.value, parseTags(tagsText.value))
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

/** 显式开关：固定展开态才收起；悬停临时展开时点击则固定为展开。 */
function toggleSidebar(): void {
  if (sidebarOpen.value) {
    sidebarOpen.value = false
  } else {
    sidebarOpen.value = true
  }
  sidebarHoverOpen.value = false
}

function onSidebarEnter(): void {
  if (!sidebarOpen.value) sidebarHoverOpen.value = true
}

function onSidebarLeave(): void {
  sidebarHoverOpen.value = false
}

async function removeNote(): Promise<void> {
  if (!note.value) return
  // 普通删除只进回收站，可恢复，无需确认。
  if (saveTimer !== null) {
    clearTimeout(saveTimer)
    saveTimer = null
  }
  try {
    await noteDelete(note.value.id)
    saveState.value = 'idle'
    selectedId.value = 0
    note.value = null
    await loadList()
    ElMessage.success(t('notes.toast.movedToTrash'))
  } catch (err) {
    saveState.value = 'error'
    ElMessage.error(
      t('notes.err.delete', { error: err instanceof Error ? err.message : String(err) }),
    )
  }
}

function scrollToLine(line: number): void {
  const el = previewPane.value?.querySelector(`#note-h-${line}`)
  el?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

function scrollPreviewTop(): void {
  previewPane.value?.querySelector('.notes-preview-body')?.scrollTo({ top: 0, behavior: 'smooth' })
}

/** 预览里的链接交给系统浏览器打开，避免在 WebView 内跳转丢失当前页面。 */
function onPreviewClick(event: MouseEvent): void {
  if (!event.target || !(event.target instanceof Element)) return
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

function insertAtCursor(text: string): void {
  const area = editorArea.value
  if (!area) {
    body.value += text
    scheduleSave()
    return
  }
  const start = area.selectionStart ?? body.value.length
  const end = area.selectionEnd ?? start
  body.value = body.value.slice(0, start) + text + body.value.slice(end)
  scheduleSave()
  void nextTick(() => {
    area.focus()
    const pos = start + text.length
    area.setSelectionRange(pos, pos)
  })
}

/** 源码编辑器里按 Enter 自动续写列表；Shift/组合键与输入法组合期保持原生换行。 */
function onEditorKeydown(event: KeyboardEvent): void {
  if (
    event.key !== 'Enter' ||
    event.shiftKey ||
    event.ctrlKey ||
    event.altKey ||
    event.metaKey ||
    isImeComposing(event)
  ) {
    return
  }
  const area = editorArea.value
  if (!area) return
  const start = area.selectionStart ?? body.value.length
  const end = area.selectionEnd ?? start
  const continuation = continueMarkdownList(body.value, start, end)
  if (!continuation) return
  event.preventDefault()
  body.value = continuation.value
  void nextTick(() => {
    area.focus()
    area.setSelectionRange(continuation.selectionStart, continuation.selectionEnd)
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
    const ref = await noteSaveAsset(btoa(binary), ext)
    insertAtCursor(`![${t('notes.editor.imageAlt')}](${ref})`)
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

function syncDraftStore(): void {
  drafts.saveNoteDraft({
    selectedId: selectedId.value,
    title: title.value,
    body: body.value,
    tagsText: tagsText.value,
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
  scheduleSave()
  syncDraftStore()
})
watch(tagsText, () => {
  scheduleSave()
  syncDraftStore()
})
watch([keyword, activeTag], () => {
  syncDraftStore()
  void loadList()
})
watch(sidebarOpen, (v) => {
  try {
    localStorage.setItem(SIDEBAR_OPEN_KEY, v ? '1' : '0')
  } catch {
    /* localStorage 不可用时仅影响记忆，不影响本次会话 */
  }
})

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
  assetPrefix.value = await noteAssetURLPrefix()
  if (handoff.pendingNoteId > 0) {
    await applyPendingNoteJump()
    return
  }
  await loadList()
  const saved = drafts.noteDraft
  if (saved && saved.selectedId > 0) {
    const restoreId = saved.selectedId
    const restoreDirty = saved.dirty
    const restoreTitle = saved.title
    const restoreBody = saved.body
    const restoreTags = saved.tagsText
    selectedId.value = 0
    await selectNote(restoreId)
    if (restoreDirty && note.value) {
      loadingNote = true
      title.value = restoreTitle
      body.value = restoreBody
      tagsText.value = restoreTags
      await nextTick()
      loadingNote = false
      scheduleSave()
    }
  }
})

onDeactivated(() => {
  syncDraftStore()
  flushSave()
})

onBeforeUnmount(() => {
  syncDraftStore()
  flushSave()
})
</script>

<template>
  <div
    class="notes-page"
    :class="{ 'preview-hidden': !showPreview, 'sidebar-collapsed': !sidebarVisible }"
  >
    <!-- 左：笔记列表 -->
    <aside
      class="notes-sidebar"
      @mouseenter="onSidebarEnter"
      @mouseleave="onSidebarLeave"
    >
      <template v-if="sidebarVisible">
        <div class="notes-sidebar-head">
          <el-input
            v-model="keyword"
            class="notes-sidebar-search"
            :placeholder="t('notes.sidebar.searchPlaceholder')"
            clearable
            :prefix-icon="Search"
            size="small"
          />
          <el-button type="primary" :icon="DocumentAdd" size="small" @click="createNote">{{ t('notes.sidebar.new') }}</el-button>
          <el-button
            link
            class="notes-sidebar-toggle"
            :icon="sidebarOpen ? ArrowLeft : ArrowRight"
            size="small"
            :title="sidebarOpen ? t('notes.sidebar.collapseTip') : t('notes.sidebar.pinTip')"
            :aria-label="sidebarOpen ? t('notes.sidebar.collapseTip') : t('notes.sidebar.pinTip')"
            @click="toggleSidebar"
          />
        </div>
        <div v-if="allTags.length" class="notes-tags">
          <el-button
            v-for="tag in allTags"
            :key="tag"
            size="small"
            :type="activeTag === tag ? 'primary' : 'info'"
            plain
            @click="activeTag = activeTag === tag ? '' : tag"
          >{{ tag }}</el-button>
        </div>
        <div class="notes-list">
          <button
            v-for="item in list"
            :key="item.id"
            class="notes-list-item"
            :class="{ active: item.id === selectedId }"
            type="button"
            @click="selectNote(item.id)"
          >
            <span class="notes-list-title">{{ item.title || t('notes.untitled') }}</span>
            <span class="notes-list-excerpt">{{ item.excerpt || t('notes.emptyExcerpt') }}</span>
            <span class="notes-list-meta">
              <span v-for="tag in item.tags" :key="tag" class="notes-list-tag">{{ tag }}</span>
              <span class="notes-list-time">{{ new Date(item.updatedAt * 1000).toLocaleString(getDateLocale()) }}</span>
            </span>
          </button>
          <div v-if="!list.length" class="notes-empty">{{ t('notes.sidebar.empty') }}</div>
        </div>
      </template>
      <button
        v-else
        class="notes-sidebar-rail"
        type="button"
        :title="t('notes.sidebar.expandTip')"
        :aria-label="t('notes.sidebar.expandTip')"
        @click="toggleSidebar"
      >
        <el-icon><ArrowRight /></el-icon>
      </button>
    </aside>

    <!-- 中：源码编辑 -->
    <section class="notes-editor">
      <template v-if="note">
        <div class="notes-editor-head">
          <el-input v-model="title" class="notes-title-input" :placeholder="t('notes.untitled')" />
          <div class="notes-editor-actions">
            <span class="notes-save-state" :class="`is-${saveState}`">
              {{ saveState === 'saving' ? t('notes.save.saving') : saveState === 'saved' ? t('notes.save.saved') : saveState === 'error' ? t('notes.save.error') : t('notes.save.ready') }}
            </span>
            <el-button size="small" :icon="Download" @click="exportMarkdown">{{ t('notes.editor.exportMd') }}</el-button>
            <el-button size="small" :icon="Delete" @click="removeNote">{{ t('common.delete') }}</el-button>
            <el-button size="small" :icon="View" @click="previewVisible = !previewVisible">
              {{ previewVisible ? t('notes.editor.hidePreview') : t('notes.editor.showPreview') }}
            </el-button>
          </div>
        </div>
        <div class="notes-tags-edit">
          <span class="notes-field-label">{{ t('notes.editor.tagsLabel') }}</span>
          <el-input v-model="tagsText" :placeholder="t('notes.editor.tagsPlaceholder')" size="small" />
        </div>
        <textarea
          ref="editorArea"
          v-model="body"
          class="notes-source"
          spellcheck="false"
          :placeholder="t('notes.editor.bodyPlaceholder')"
          @keydown="onEditorKeydown"
          @paste="onPaste"
          @drop="onDrop"
          @dragover.prevent
          @blur="flushSave"
        />
        <div class="notes-editor-foot">
          <el-button size="small" :icon="Picture" @click="fileInput?.click()">{{ t('notes.editor.insertImage') }}</el-button>
          <input ref="fileInput" type="file" accept="image/*" hidden @change="onFilePick" />
          <span class="notes-hint">{{ t('notes.editor.pasteHint', { mb: MAX_ASSET_MB }) }}</span>
        </div>
      </template>
      <div v-else class="notes-placeholder">
        <el-icon :size="48"><DocumentAdd /></el-icon>
        <p>{{ t('notes.editor.selectOrCreate') }}</p>
        <p v-if="!isWailsRuntime()" class="notes-hint">{{ t('notes.editor.previewModeHint') }}</p>
      </div>
    </section>

    <!-- 右：预览 + 目录 -->
    <aside v-show="showPreview" ref="previewPane" class="notes-preview">
      <div class="notes-preview-head">
        <span>{{ t('notes.preview.outline') }}</span>
        <el-button link :icon="ArrowUp" size="small" @click="scrollPreviewTop">{{ t('notes.preview.backTop') }}</el-button>
      </div>
      <div class="notes-toc">
        <button
          v-for="(item, index) in toc"
          :key="`${item.line}-${index}`"
          class="notes-toc-item"
          :class="`level-${item.level}`"
          type="button"
          @click="scrollToLine(item.line)"
        >{{ item.text }}</button>
        <div v-if="!toc.length" class="notes-hint">{{ t('notes.preview.tocEmpty') }}</div>
      </div>
      <div class="notes-preview-body markdown-body" v-html="previewHtml" @click="onPreviewClick" />
      <div class="notes-asset-hint">{{ t('notes.preview.assetCount', { count: extractAssetRefs(body).length }) }}</div>
    </aside>
  </div>
</template>

<style scoped>
.notes-page {
  --notes-sidebar-width: 260px;
  display: grid;
  grid-template-columns: var(--notes-sidebar-width) minmax(360px, 1fr) minmax(300px, 0.9fr);
  gap: 12px;
  height: 100%;
  min-height: 0;
  padding: 16px;
  box-sizing: border-box;
  transition: grid-template-columns 220ms ease;
}
.notes-page.sidebar-collapsed { --notes-sidebar-width: 18px; }
.notes-page.preview-hidden { grid-template-columns: var(--notes-sidebar-width) minmax(360px, 1fr); }
.notes-sidebar,
.notes-editor,
.notes-preview {
  display: flex;
  flex-direction: column;
  min-height: 0;
  border: 1px solid var(--c-border);
  border-radius: 10px;
  background: var(--c-surface-2);
  box-shadow: var(--c-shadow-card);
  overflow: hidden;
}
.notes-sidebar-head {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px;
}
.notes-sidebar-search { flex: 1; min-width: 0; }
.notes-sidebar-toggle { flex: 0 0 auto; width: 22px; margin-left: -4px; }
.notes-sidebar-rail {
  display: flex;
  flex: 1;
  align-items: center;
  justify-content: center;
  width: 100%;
  padding: 0;
  border: 0;
  background: transparent;
  color: var(--c-muted);
  cursor: pointer;
}
.notes-sidebar-rail:hover { color: var(--el-color-primary); background: var(--el-fill-color-light); }
.notes-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  padding: 0 12px 10px;
}
.notes-list {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  border-top: 1px solid var(--el-border-color-lighter);
}
.notes-list-item {
  display: block;
  width: 100%;
  padding: 10px 12px;
  border: 0;
  border-bottom: 1px solid var(--c-border-soft);
  background: transparent;
  color: var(--c-text);
  text-align: left;
  cursor: pointer;
  content-visibility: auto;
  contain-intrinsic-size: auto none auto 74px;
}
.notes-list-item:hover { background: var(--el-fill-color-light); }
.notes-list-item.active { background: var(--el-fill-color); border-left: 3px solid var(--el-color-primary); }
.notes-list-title { display: block; font-weight: 500; margin-bottom: 4px; }
.notes-list-excerpt {
  display: block;
  font-size: 12px;
  color: var(--c-muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.notes-list-meta { display: flex; gap: 4px; align-items: center; margin-top: 6px; flex-wrap: wrap; }
.notes-list-tag { font-size: 11px; color: var(--el-color-primary); }
.notes-list-time { font-size: 11px; color: var(--c-muted); margin-left: auto; }
.notes-empty, .notes-placeholder {
  padding: 24px 12px;
  color: var(--c-muted);
  text-align: center;
  font-size: 13px;
}
.notes-placeholder { flex: 1; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 8px; }
.notes-editor-head { display: flex; align-items: center; gap: 12px; padding: 12px; }
.notes-title-input { flex: 1; }
.notes-title-input :deep(.el-input__inner) { font-size: 16px; font-weight: 600; }
.notes-editor-actions { display: flex; gap: 6px; align-items: center; }
.notes-save-state { font-size: 12px; color: var(--c-muted); white-space: nowrap; }
.notes-save-state.is-saved { color: var(--el-color-success); }
.notes-save-state.is-error { color: var(--el-color-danger); }
.notes-tags-edit { display: flex; align-items: center; gap: 8px; padding: 0 12px 10px; }
.notes-field-label { font-size: 12px; color: var(--c-muted); white-space: nowrap; }
.notes-source {
  flex: 1;
  min-height: 0;
  width: 100%;
  resize: none;
  border: 0;
  border-top: 1px solid var(--el-border-color-lighter);
  border-bottom: 1px solid var(--el-border-color-lighter);
  padding: 16px;
  box-sizing: border-box;
  background: var(--el-bg-color);
  color: var(--c-text);
  font-family: var(--font-mono, ui-monospace, monospace);
  font-size: 13px;
  line-height: 1.7;
  outline: none;
}
.notes-editor-foot { display: flex; align-items: center; gap: 10px; padding: 10px 12px; }
.notes-hint { font-size: 11px; color: var(--c-muted); }
.notes-preview-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 12px;
  font-size: 12px;
  color: var(--c-muted);
  border-bottom: 1px solid var(--el-border-color-lighter);
}
.notes-toc { padding: 8px 12px; border-bottom: 1px solid var(--el-border-color-lighter); max-height: 180px; overflow-y: auto; }
.notes-toc-item {
  display: block;
  width: 100%;
  border: 0;
  background: transparent;
  color: var(--c-text);
  text-align: left;
  padding: 3px 0;
  font-size: 12px;
  cursor: pointer;
}
.notes-toc-item:hover { color: var(--el-color-primary); }
.notes-toc-item.level-2 { padding-left: 14px; }
.notes-toc-item.level-3 { padding-left: 28px; }
.notes-preview-body { flex: 1; min-height: 0; overflow-y: auto; padding: 16px; }
.notes-asset-hint { padding: 8px 12px; font-size: 11px; color: var(--c-muted); border-top: 1px solid var(--el-border-color-lighter); }

:deep(.notes-preview-body > :first-child) { margin-top: 0; }
:deep(.notes-preview-body h1), :deep(.notes-preview-body h2), :deep(.notes-preview-body h3) {
  color: var(--c-strong);
  margin: 16px 0 8px;
}
:deep(.notes-preview-body h1) { font-size: 20px; border-bottom: 1px solid var(--el-border-color-lighter); padding-bottom: 6px; }
:deep(.notes-preview-body h2) { font-size: 17px; }
:deep(.notes-preview-body h3) { font-size: 15px; }
:deep(.notes-preview-body p), :deep(.notes-preview-body ul), :deep(.notes-preview-body ol) { line-height: 1.7; }
/* Tailwind preflight 会清空列表标记，这里显式恢复编号/项目符号与缩进。 */
:deep(.notes-preview-body ol) { list-style-type: decimal; padding-left: 1.6em; }
:deep(.notes-preview-body ul) { list-style-type: disc; padding-left: 1.6em; }
:deep(.notes-preview-body li) { margin: 2px 0; }
:deep(.notes-preview-body a) { color: var(--el-color-primary); text-decoration: underline; cursor: pointer; }
:deep(.notes-preview-body code) {
  background: var(--el-fill-color);
  border-radius: 4px;
  padding: 2px 5px;
  font-family: var(--font-mono, ui-monospace, monospace);
}
:deep(.notes-preview-body pre) {
  background: var(--el-fill-color-light);
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 8px;
  padding: 12px;
  overflow-x: auto;
}
:deep(.notes-preview-body pre code) { background: transparent; padding: 0; }
:deep(.notes-preview-body img) { max-width: 100%; border-radius: 8px; }
:deep(.notes-preview-body blockquote) {
  border-left: 3px solid var(--el-color-primary);
  margin: 8px 0;
  padding: 4px 12px;
  color: var(--c-muted);
}
:deep(.notes-preview-body table) { border-collapse: collapse; width: 100%; }
:deep(.notes-preview-body th), :deep(.notes-preview-body td) { border: 1px solid var(--el-border-color-lighter); padding: 6px 8px; }

@media (max-width: 1100px) {
  .notes-page,
  .notes-page.preview-hidden {
    --notes-sidebar-width: 220px;
    grid-template-columns: var(--notes-sidebar-width) minmax(320px, 1fr);
  }
  .notes-page.sidebar-collapsed { --notes-sidebar-width: 18px; }
  .notes-preview { display: none !important; }
}
</style>

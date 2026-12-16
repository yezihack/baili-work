<script setup lang="ts">
/**
 * 全局命令面板（Ctrl/Cmd + K）。
 *
 * 采用原生 <dialog> + showModal()：
 *   - 浏览器原生提供顶层渲染、焦点回退、背景惰性与 Esc 关闭；
 *   - 配合 closedby="any" 与外部点击回退（兼容不支持 closedby 的内核）；
 *   - 支持页面跳转、高频快捷动作、跨模块本地检索与 AI 新闻直达搜索。
 */
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { Search } from '@element-plus/icons-vue'

import {
  exportWorkbenchBackup,
  notifyActionError,
  openWorkbenchView,
  saveDraftAsTodo,
  searchWorkbench,
} from '@/api/workbench'
import { noteCreate, openExternal } from '@/api/backend'
import { useMusicPlayerStore } from '@/stores/musicPlayer'
import { useNavigationStore } from '@/stores/navigation'
import { useThemeStore } from '@/stores/theme'
import { useWorkbenchHandoffStore } from '@/stores/workbenchHandoff'
import type { WorkbenchSearchHit } from '@/types/workbench'
import { parseQuickTodoCommand } from '@/utils/workbench-handoff'

interface PaletteItem {
  id: string
  group: string
  title: string
  subtitle?: string
  badge?: string
  icon?: string
  run: () => void | Promise<void>
}

const navStore = useNavigationStore()
const themeStore = useThemeStore()
const player = useMusicPlayerStore()
const handoff = useWorkbenchHandoffStore()

const dialogRef = ref<HTMLDialogElement | null>(null)
const inputRef = ref<HTMLInputElement | null>(null)
const query = ref('')
const activeIdx = ref(0)
const searching = ref(false)
const remoteHits = ref<WorkbenchSearchHit[]>([])
const isOpen = ref(false)

let searchTimer: ReturnType<typeof setTimeout> | null = null
let searchSeq = 0
let pressedOutside = false

const hasNotes = computed(() => !!navStore.findByViewKey('notes'))
const hasTodo = computed(() => !!navStore.findByViewKey('todo'))
const hasAINews = computed(() => !!navStore.findByViewKey('ainews-feed'))
const hasMusic = computed(() => !!navStore.findByViewKey('music-player'))

function hitKindLabel(kind: string): string {
  switch (kind) {
    case 'note':
      return '笔记'
    case 'todo':
      return '待办'
    case 'favorite':
      return '收藏'
    case 'holding':
      return '持仓'
    default:
      return '结果'
  }
}

function hitIcon(kind: string): string {
  switch (kind) {
    case 'note':
      return 'Document'
    case 'todo':
      return 'Tickets'
    case 'favorite':
      return 'Collection'
    case 'holding':
      return 'Wallet'
    default:
      return 'Search'
  }
}

const items = computed<PaletteItem[]>(() => {
  const q = query.value.trim()
  const ql = q.toLowerCase()
  const out: PaletteItem[] = []

  // 1. 快速录入待办指令（如 "todo 买咖啡" / "待办 整理周报"）
  const quickTodoTitle = hasTodo.value ? parseQuickTodoCommand(q) : ''
  if (quickTodoTitle) {
    out.push({
      id: 'cmd-quick-todo',
      group: '快速录入',
      title: `新增待办：${quickTodoTitle}`,
      subtitle: '直接写入 TODO 任务列表并刷新仪表盘',
      badge: '回车创建',
      icon: 'Plus',
      run: async () => {
        try {
          await saveDraftAsTodo({ title: quickTodoTitle, note: '' })
        } catch (err) {
          notifyActionError('创建待办失败', err)
        }
      },
    })
  }

  // 2. 页面导航（仅包含当前已启用模块）
  const pageMatches = navStore.flatNodes
    .filter((n) => n.kind === 'page' && n.viewKey)
    .filter((n) => {
      if (!ql) return true
      const group = navStore.parentOf(n.id)?.label ?? ''
      return (
        n.label.toLowerCase().includes(ql) ||
        group.toLowerCase().includes(ql) ||
        (n.description ?? '').toLowerCase().includes(ql) ||
        (n.viewKey ?? '').toLowerCase().includes(ql)
      )
    })
    .slice(0, ql ? 8 : 6)

  for (const node of pageMatches) {
    const groupLabel = navStore.parentOf(node.id)?.label
    out.push({
      id: `page-${node.viewKey}`,
      group: '页面跳转',
      title: node.label,
      subtitle: groupLabel ? `${groupLabel} · ${node.description || ''}` : node.description,
      badge: groupLabel || '首页',
      icon: node.icon || 'Document',
      run: () => {
        if (node.viewKey) openWorkbenchView(node.viewKey)
      },
    })
  }

  // 3. 跨模块本地内容检索命中（来自 Go WorkbenchSearch）
  for (const hit of remoteHits.value) {
    out.push({
      id: `hit-${hit.id}`,
      group: '工作台内容',
      title: hit.title,
      subtitle: hit.subtitle,
      badge: hitKindLabel(hit.kind),
      icon: hitIcon(hit.kind),
      run: () => {
        if (hit.kind === 'note' && hit.extra) {
          const id = Number(hit.extra)
          if (Number.isFinite(id) && id > 0) handoff.setPendingNoteId(id)
        }
        if (hit.kind === 'favorite' && hit.extra && !openWorkbenchView(hit.viewKey)) {
          void openExternal(hit.extra)
          return
        }
        openWorkbenchView(hit.viewKey)
      },
    })
  }

  // 4. 在 AI 新闻中直接搜索（关键词 ≥ 2 字且模块启用）
  if (hasAINews.value && Array.from(q).length >= 2) {
    out.push({
      id: 'cmd-search-ainews',
      group: 'AI 新闻',
      title: `在 AI 新闻中搜索「${q}」`,
      subtitle: '跳转到最新资讯并按关键词查询 AIHOT',
      badge: 'AIHOT',
      icon: 'Reading',
      run: () => {
        handoff.setPendingNewsQuery(q)
        openWorkbenchView('ainews-feed')
      },
    })
  }

  // 5. 高频快捷动作
  const actions: PaletteItem[] = []
  if (hasNotes.value) {
    actions.push({
      id: 'act-new-note',
      group: '快捷动作',
      title: '新建空白笔记',
      subtitle: '创建一篇新 Markdown 笔记并立即打开编辑',
      badge: '笔记',
      icon: 'DocumentAdd',
      run: async () => {
        try {
          const created = await noteCreate('')
          handoff.setPendingNoteId(created.id)
          openWorkbenchView('notes')
        } catch (err) {
          notifyActionError('新建笔记失败', err)
        }
      },
    })
  }
  if (hasMusic.value && player.hasTrack) {
    actions.push({
      id: 'act-music-toggle',
      group: '快捷动作',
      title: player.isPlaying ? '暂停当前音乐' : '继续播放音乐',
      subtitle: player.currentTrack
        ? `${player.currentTrack.title} · ${player.currentTrack.artist}`
        : undefined,
      badge: '音乐',
      icon: 'Headset',
      run: () => {
        void player.togglePlay()
      },
    })
  }
  actions.push(
    {
      id: 'act-theme-dark',
      group: '快捷动作',
      title: '切换为暗色主题',
      subtitle: '深色工作台界面',
      badge: '主题',
      icon: 'Moon',
      run: () => {
        void themeStore.setMode('dark')
      },
    },
    {
      id: 'act-theme-light',
      group: '快捷动作',
      title: '切换为浅色主题',
      subtitle: '浅色工作台界面',
      badge: '主题',
      icon: 'Sunny',
      run: () => {
        void themeStore.setMode('light')
      },
    },
    {
      id: 'act-theme-auto',
      group: '快捷动作',
      title: '切换为自动主题（跟随日出日落）',
      subtitle: '按当地日出日落自动切换明暗',
      badge: '主题',
      icon: 'Clock',
      run: () => {
        void themeStore.setMode('auto')
      },
    },
    {
      id: 'act-backup-export',
      group: '快捷动作',
      title: '立即导出工作台备份（不含密钥）',
      subtitle: '通过热快照打包工作台库、配置与笔记图片为 ZIP',
      badge: '备份',
      icon: 'Download',
      run: async () => {
        try {
          const res = await exportWorkbenchBackup(false)
          if (res) ElMessage.success(`备份已导出：${res.zipPath}`)
        } catch (err) {
          notifyActionError('导出备份失败', err)
        }
      },
    },
    {
      id: 'act-open-settings',
      group: '快捷动作',
      title: '打开基础设置',
      subtitle: 'AI 模型、模块插拔、额度重置通知与备份恢复',
      badge: '系统',
      icon: 'Setting',
      run: () => {
        openWorkbenchView('settings')
      },
    },
  )

  const filteredActions = actions.filter((a) => {
    if (!ql) return true
    return (
      a.title.toLowerCase().includes(ql) ||
      (a.subtitle ?? '').toLowerCase().includes(ql) ||
      (a.badge ?? '').toLowerCase().includes(ql)
    )
  })
  out.push(...filteredActions)

  return out
})

const groupedItems = computed(() => {
  const groups: Array<{ name: string; entries: Array<{ item: PaletteItem; flatIndex: number }> }> = []
  const byName = new Map<string, Array<{ item: PaletteItem; flatIndex: number }>>()
  items.value.forEach((item, flatIndex) => {
    let arr = byName.get(item.group)
    if (!arr) {
      arr = []
      byName.set(item.group, arr)
      groups.push({ name: item.group, entries: arr })
    }
    arr.push({ item, flatIndex })
  })
  return groups
})

function open(): void {
  const dlg = dialogRef.value
  if (!dlg || dlg.open) return
  query.value = ''
  activeIdx.value = 0
  remoteHits.value = []
  isOpen.value = true
  dlg.showModal()
  void nextTick(() => {
    inputRef.value?.focus()
  })
}

function close(): void {
  const dlg = dialogRef.value
  if (dlg?.open) dlg.close()
}

function onDialogClose(): void {
  const dlg = dialogRef.value
  if (dlg) dlg.returnValue = ''
  isOpen.value = false
  if (searchTimer) {
    clearTimeout(searchTimer)
    searchTimer = null
  }
}

function isPointerOutside(e: PointerEvent, dlg: HTMLDialogElement): boolean {
  const r = dlg.getBoundingClientRect()
  return e.clientX < r.left || e.clientX > r.right || e.clientY < r.top || e.clientY > r.bottom
}

function onPointerDown(e: PointerEvent): void {
  const dlg = dialogRef.value
  if (!dlg || 'closedBy' in HTMLDialogElement.prototype) return
  pressedOutside = isPointerOutside(e, dlg)
}

function onPointerUp(e: PointerEvent): void {
  const dlg = dialogRef.value
  if (!dlg || 'closedBy' in HTMLDialogElement.prototype) return
  if (pressedOutside && isPointerOutside(e, dlg)) {
    close()
  }
  pressedOutside = false
}

async function executeItem(item: PaletteItem): Promise<void> {
  close()
  await item.run()
}

function onInputKeydown(e: KeyboardEvent): void {
  const total = items.value.length
  if (e.key === 'ArrowDown') {
    e.preventDefault()
    if (total > 0) activeIdx.value = (activeIdx.value + 1) % total
  } else if (e.key === 'ArrowUp') {
    e.preventDefault()
    if (total > 0) activeIdx.value = (activeIdx.value - 1 + total) % total
  } else if (e.key === 'Enter') {
    e.preventDefault()
    const target = items.value[activeIdx.value]
    if (target) void executeItem(target)
  }
}

watch(query, (val) => {
  activeIdx.value = 0
  if (searchTimer) clearTimeout(searchTimer)
  const trimmed = val.trim()
  if (!trimmed) {
    remoteHits.value = []
    searching.value = false
    return
  }
  const seq = ++searchSeq
  searching.value = true
  searchTimer = setTimeout(async () => {
    try {
      const res = await searchWorkbench(trimmed, 5)
      if (seq === searchSeq) {
        remoteHits.value = res.hits ?? []
      }
    } catch {
      if (seq === searchSeq) remoteHits.value = []
    } finally {
      if (seq === searchSeq) searching.value = false
    }
  }, 150)
})

watch(
  () => handoff.paletteRequestSeq,
  (seq) => {
    if (seq > 0) open()
  },
)

onMounted(() => {
  const dlg = dialogRef.value
  if (dlg) {
    dlg.setAttribute('closedby', 'any')
  }
})

onBeforeUnmount(() => {
  if (searchTimer) clearTimeout(searchTimer)
})

defineExpose({ open, close })
</script>

<template>
  <dialog
    ref="dialogRef"
    aria-label="全局命令与检索面板"
    class="wb-palette"
    @close="onDialogClose"
    @pointerdown="onPointerDown"
    @pointerup="onPointerUp"
  >
    <div class="flex max-h-[min(560px,76vh)] flex-col overflow-hidden">
      <!-- 顶部输入区 -->
      <div class="flex items-center gap-2.5 border-b border-c-border px-4 py-3">
        <el-icon :size="16" class="shrink-0 text-c-muted" aria-hidden="true">
          <Search />
        </el-icon>
        <input
          ref="inputRef"
          v-model="query"
          type="search"
          autofocus
          autocomplete="off"
          spellcheck="false"
          placeholder="搜索页面、笔记、待办、收藏、持仓，或输入 todo 新任务…"
          aria-label="搜索命令或工作台内容"
          class="min-w-0 flex-1 bg-transparent text-sm text-c-strong placeholder:text-c-placeholder focus:outline-none"
          @keydown="onInputKeydown"
        />
        <span v-if="searching" class="shrink-0 text-[11px] text-c-placeholder">检索中…</span>
        <kbd class="hidden shrink-0 rounded border border-c-border bg-c-bg px-1.5 py-0.5 font-mono text-[10px] text-c-placeholder sm:inline">
          ESC
        </kbd>
      </div>

      <!-- 结果列表 -->
      <div class="wb-palette-list min-h-0 flex-1 overflow-y-auto p-2">
        <div
          v-if="groupedItems.length === 0"
          class="py-10 text-center text-xs text-c-placeholder"
        >
          未找到匹配的页面、命令或本地内容
        </div>

        <div
          v-for="grp in groupedItems"
          :key="grp.name"
          class="mb-2 last:mb-0"
        >
          <div class="px-2.5 py-1 text-[10.5px] font-semibold uppercase tracking-wider text-c-placeholder">
            {{ grp.name }}
          </div>
          <ul class="space-y-0.5">
            <li v-for="{ item, flatIndex } in grp.entries" :key="item.id">
              <button
                type="button"
                class="flex w-full items-center gap-2.5 rounded-lg px-2.5 py-2 text-left transition-colors"
                :class="
                  flatIndex === activeIdx
                    ? 'bg-brand-500/15 text-c-strong'
                    : 'text-c-secondary hover:bg-c-fill-faint'
                "
                @mouseenter="activeIdx = flatIndex"
                @click="executeItem(item)"
              >
                <el-icon :size="15" class="shrink-0 text-c-muted" aria-hidden="true">
                  <component :is="item.icon || 'Document'" />
                </el-icon>
                <div class="min-w-0 flex-1">
                  <div class="truncate text-[13px] font-medium">{{ item.title }}</div>
                  <div v-if="item.subtitle" class="truncate text-[11px] text-c-placeholder">
                    {{ item.subtitle }}
                  </div>
                </div>
                <span
                  v-if="item.badge"
                  class="shrink-0 rounded border border-c-border-soft bg-c-bg px-1.5 py-0.5 text-[10px] text-c-muted"
                >
                  {{ item.badge }}
                </span>
              </button>
            </li>
          </ul>
        </div>
      </div>

      <!-- 底部快捷键提示 -->
      <footer class="flex flex-wrap items-center justify-between gap-2 border-t border-c-border-soft bg-c-surface-2/80 px-4 py-2 text-[11px] text-c-placeholder">
        <div class="flex items-center gap-3">
          <span><kbd class="wb-kbd">↑↓</kbd> 选择</span>
          <span><kbd class="wb-kbd">↵</kbd> 执行</span>
          <span><kbd class="wb-kbd">ESC</kbd> 关闭</span>
        </div>
        <span>输入 <code class="text-c-muted">todo 任务名</code> 可秒建待办</span>
      </footer>
    </div>
  </dialog>
</template>

<style scoped>
.wb-palette {
  width: min(640px, 92vw);
  margin: min(12vh, 96px) auto auto;
  padding: 0;
  border: 1px solid var(--c-border-strong);
  border-radius: 14px;
  background: var(--c-elevated);
  color: var(--c-text);
  box-shadow: 0 24px 64px -16px rgb(0 0 0 / 0.55);
}

.wb-palette:modal {
  overscroll-behavior: contain;
}

.wb-palette::backdrop {
  background: rgb(5 8 15 / 0.56);
  backdrop-filter: blur(4px);
  overflow: hidden;
  overscroll-behavior: contain;
}

.wb-palette-list {
  scrollbar-gutter: stable;
  overscroll-behavior: contain;
}

.wb-kbd {
  display: inline-block;
  border: 1px solid var(--c-border);
  border-radius: 4px;
  background: var(--c-bg);
  padding: 0 4px;
  font-family: ui-monospace, monospace;
  font-size: 10px;
}
</style>

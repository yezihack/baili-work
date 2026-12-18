<script setup lang="ts">
/**
 * 全局命令与跨模块检索面板（Ctrl/Cmd + K）。
 *
 * 采用原生 <dialog closedby="any"> + showModal()（附 <=16 行外部点击回退）：
 *   - 支持拼音/中英文别名秒搜已启用页面（遵守 ADR-0009 模块插拔）与已开标签标注；
 *   - 支持跨模块本地内容检索（笔记/待办/收藏/持仓，via Go WorkbenchSearch）；
 *   - 支持 `todo <任务名>` 秒建待办、AI 新闻直达搜索、新建空白笔记、备份导出、音乐控制与主题切换；
 *   - 全程 IME 组合态守卫，中文输入确认选词不会误触执行。
 */
import { Search } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'

import { noteCreate, openExternal } from '@/api/backend'
import {
  exportWorkbenchBackup,
  notifyActionError,
  openWorkbenchView,
  saveDraftAsTodo,
  searchWorkbench,
} from '@/api/workbench'
import { useI18n } from '@/i18n'
import { useAppStore } from '@/stores/app'
import { useLocaleStore } from '@/stores/locale'
import { useMusicPlayerStore } from '@/stores/musicPlayer'
import { useNavigationStore } from '@/stores/navigation'
import { useTabsStore } from '@/stores/tabs'
import { useThemeStore } from '@/stores/theme'
import { useWorkbenchHandoffStore } from '@/stores/workbenchHandoff'
import type { WorkbenchSearchHit } from '@/types/workbench'
import { aliasesForView, rankCommandItems, type CommandPaletteItem } from '@/utils/command-palette'
import { isImeComposing } from '@/utils/ime'
import { getManualUrl } from '@/utils/links'
import { parseQuickTodoCommand } from '@/utils/workbench-handoff'

const appStore = useAppStore()
const localeStore = useLocaleStore()
const navStore = useNavigationStore()
const tabsStore = useTabsStore()
const themeStore = useThemeStore()
const player = useMusicPlayerStore()
const handoff = useWorkbenchHandoffStore()
const { t, locale, translateNavLabel, translateNavDescription } = useI18n()

const dialogRef = ref<HTMLDialogElement | null>(null)
const inputRef = ref<HTMLInputElement | null>(null)
const listRef = ref<HTMLElement | null>(null)
const query = ref('')
const selectedIndex = ref(0)
const searching = ref(false)
const remoteHits = ref<WorkbenchSearchHit[]>([])

let searchTimer: ReturnType<typeof setTimeout> | null = null
let searchSeq = 0

const hasNotes = computed(() => !!navStore.findByViewKey('notes'))
const hasTodo = computed(() => !!navStore.findByViewKey('todo'))
const hasAINews = computed(() => !!navStore.findByViewKey('ainews-feed'))
const hasMusic = computed(() => !!navStore.findByViewKey('music-player'))

function hitKindLabel(kind: string): string {
  switch (kind) {
    case 'note':
      return t('cmd.hit.note')
    case 'todo':
      return t('cmd.hit.todo')
    case 'countdown':
      return t('cmd.hit.countdown')
    case 'favorite':
      return t('cmd.hit.favorite')
    case 'holding':
      return t('cmd.hit.holding')
    default:
      return t('cmd.hit.result')
  }
}

function hitIcon(kind: string): string {
  switch (kind) {
    case 'note':
      return 'Document'
    case 'todo':
      return 'Tickets'
    case 'countdown':
      return 'AlarmClock'
    case 'favorite':
      return 'Collection'
    case 'holding':
      return 'Wallet'
    default:
      return 'Search'
  }
}

const staticItems = computed<CommandPaletteItem[]>(() => {
  const openKeys = new Set(tabsStore.tabs.map((t) => t.key))
  const list: CommandPaletteItem[] = []

  // 1) 所有当前已启用模块的页面（遵守 ADR-0009 模块插拔过滤）
  for (const node of navStore.flatNodes) {
    if (node.kind !== 'page' || !node.viewKey) continue
    const parent = navStore.parentOf(node.id)
    const label = translateNavLabel(node)
    const desc = translateNavDescription(node)
    list.push({
      id: `page:${node.viewKey}`,
      title: label,
      subtitle: parent ? translateNavLabel(parent) : t('cmd.homeSubtitle'),
      group: t('cmd.group.pages'),
      icon: node.icon || 'Document',
      keywords: `${node.viewKey} ${node.label} ${desc} ${aliasesForView(node.viewKey)}`,
      isOpen: openKeys.has(node.viewKey),
      priority: 10,
      run: () => tabsStore.openFromNode(node, parent?.label),
    })
  }

  // 2) 高频快捷动作
  if (hasNotes.value) {
    list.push({
      id: 'act-new-note',
      title: t('cmd.act.newNote'),
      subtitle: t('cmd.act.newNoteSub'),
      group: t('cmd.group.actions'),
      badge: t('cmd.hit.note'),
      icon: 'DocumentAdd',
      keywords: 'new note markdown xinjian 新建 笔记 空白 新規 ノート',
      run: async () => {
        try {
          const created = await noteCreate('')
          handoff.setPendingNoteId(created.id)
          openWorkbenchView('notes')
        } catch (err) {
          notifyActionError(t('cmd.act.newNoteFail'), err)
        }
      },
    })
  }
  if (hasTodo.value) {
    list.push({
      id: 'act-new-todo',
      title: t('cmd.act.newTodo'),
      subtitle: t('cmd.act.newTodoSub'),
      group: t('cmd.group.actions'),
      badge: t('cmd.hit.todo'),
      icon: 'Plus',
      keywords: 'new todo task xinjian 新建 任务 待办 新規 タスク',
      run: () => {
        openWorkbenchView('todo')
      },
    })
  }

  // 3) 音乐播放快捷控制
  if (hasMusic.value || player.hasTrack) {
    list.push(
      {
        id: 'music:toggle-play',
        title: player.isPlaying ? t('cmd.music.pause') : t('cmd.music.play'),
        subtitle: player.currentTrack
          ? `${player.currentTrack.title} · ${player.currentTrack.artist}`
          : t('cmd.music.barSub'),
        group: t('cmd.group.music'),
        badge: t('cmd.music.badge'),
        icon: player.isPlaying ? 'VideoPause' : 'VideoPlay',
        keywords: 'music play pause bofang zanting 播放 暂停 音乐 再生 一時停止 音楽',
        run: () => {
          void player.togglePlay()
        },
      },
      {
        id: 'music:next',
        title: t('cmd.music.next'),
        group: t('cmd.group.music'),
        badge: t('cmd.music.badge'),
        icon: 'DArrowRight',
        keywords: 'music next xiayishou 下一首 切歌 次の曲',
        run: () => {
          void player.next()
        },
      },
      {
        id: 'music:toggle-bar',
        title: player.barVisible ? t('cmd.music.hideBar') : t('cmd.music.showBar'),
        group: t('cmd.group.music'),
        badge: t('cmd.music.badge'),
        icon: 'Headset',
        keywords: 'player bar toggle 播放器条 隐藏 显示 プレーヤーバー',
        run: () => player.toggleBarVisibility(),
      },
    )
  }

  // 4) 语言、外观、工作区与备份操作
  const sysLangName = t(`locale.${localeStore.systemLocale}`)
  list.push(
    {
      id: 'locale:auto',
      title: t('cmd.lang.auto'),
      subtitle:
        localeStore.mode === 'auto'
          ? t('cmd.theme.active')
          : t('cmd.lang.autoSub', { lang: sysLangName }),
      group: t('cmd.group.workspace'),
      badge: t('cmd.lang.badge'),
      icon: 'Compass',
      keywords: 'language locale auto system yuyan 语言 自动 跟随系统 言語 システム',
      run: () => localeStore.setMode('auto'),
    },
    {
      id: 'locale:zh-CN',
      title: t('cmd.lang.zh'),
      subtitle: localeStore.mode === 'zh-CN' ? t('cmd.theme.active') : '简体中文 (zh-CN)',
      group: t('cmd.group.workspace'),
      badge: t('cmd.lang.badge'),
      icon: 'Compass',
      keywords: 'language chinese zh zhongwen 中文 简体中文 语言 中国語 言語',
      run: () => localeStore.setMode('zh-CN'),
    },
    {
      id: 'locale:en',
      title: t('cmd.lang.en'),
      subtitle: localeStore.mode === 'en' ? t('cmd.theme.active') : 'English (en)',
      group: t('cmd.group.workspace'),
      badge: t('cmd.lang.badge'),
      icon: 'Compass',
      keywords: 'language english en yingwen 英文 英语 语言 英語 言語',
      run: () => localeStore.setMode('en'),
    },
    {
      id: 'locale:ja',
      title: t('cmd.lang.ja'),
      subtitle: localeStore.mode === 'ja' ? t('cmd.theme.active') : '日本語 (ja)',
      group: t('cmd.group.workspace'),
      badge: t('cmd.lang.badge'),
      icon: 'Compass',
      keywords: 'language japanese ja jp riwen 日文 日语 日本語 语言 言語',
      run: () => localeStore.setMode('ja'),
    },
    {
      id: 'theme:dark',
      title: t('cmd.theme.dark'),
      subtitle: themeStore.mode === 'dark' ? t('cmd.theme.active') : t('cmd.theme.darkSub'),
      group: t('cmd.group.workspace'),
      badge: t('cmd.theme.badge'),
      icon: 'Moon',
      keywords: 'dark theme anse 暗色 深色 主题 ダーク テーマ',
      run: () => {
        void themeStore.setMode('dark')
      },
    },
    {
      id: 'theme:light',
      title: t('cmd.theme.light'),
      subtitle: themeStore.mode === 'light' ? t('cmd.theme.active') : t('cmd.theme.lightSub'),
      group: t('cmd.group.workspace'),
      badge: t('cmd.theme.badge'),
      icon: 'Sunny',
      keywords: 'light theme liangse 亮色 浅色 白色 主题 ライト テーマ',
      run: () => {
        void themeStore.setMode('light')
      },
    },
    {
      id: 'theme:auto',
      title: t('cmd.theme.auto'),
      subtitle: themeStore.mode === 'auto' ? t('cmd.theme.active') : t('cmd.theme.autoSub'),
      group: t('cmd.group.workspace'),
      badge: t('cmd.theme.badge'),
      icon: 'Clock',
      keywords: 'auto theme zidong 自动 日出 日落 主题 自動 テーマ',
      run: () => {
        void themeStore.setMode('auto')
      },
    },
    {
      id: 'shell:toggle-sidebar',
      title: appStore.sidebarCollapsed ? t('cmd.sidebar.expand') : t('cmd.sidebar.collapse'),
      group: t('cmd.group.workspace'),
      icon: appStore.sidebarCollapsed ? 'Expand' : 'Fold',
      shortcut: 'Ctrl+B',
      keywords: 'sidebar collapse expand celan 侧栏 折叠 サイドバー',
      run: () => appStore.toggleSidebar(),
    },
    {
      id: 'tabs:close-current',
      title: t('cmd.tabs.closeCurrent'),
      group: t('cmd.group.workspace'),
      icon: 'Close',
      shortcut: 'Ctrl+W',
      keywords: 'close tab guanbi 关闭 标签 タブを閉じる',
      run: () => tabsStore.closeActive(),
    },
    {
      id: 'tabs:close-others',
      title: t('cmd.tabs.closeOthers'),
      group: t('cmd.group.workspace'),
      icon: 'CircleClose',
      keywords: 'close others tab 关闭 其他 标签 他のタブ',
      run: () => {
        if (tabsStore.activeKey) tabsStore.closeOthers(tabsStore.activeKey)
      },
    },
    {
      id: 'act-backup-export',
      title: t('cmd.backup.title'),
      subtitle: t('cmd.backup.sub'),
      group: t('cmd.group.actions'),
      badge: t('cmd.backup.badge'),
      icon: 'Download',
      keywords: 'backup export zip beifen 备份 导出 快照 バックアップ',
      run: async () => {
        try {
          const res = await exportWorkbenchBackup(false)
          if (res) ElMessage.success(t('cmd.backup.success', { path: res.zipPath }))
        } catch (err) {
          notifyActionError(t('cmd.backup.fail'), err)
        }
      },
    },
    {
      id: 'act-open-settings',
      title: t('cmd.settings.title'),
      subtitle: t('cmd.settings.sub'),
      group: t('cmd.group.workspace'),
      shortcut: 'Ctrl+,',
      icon: 'Setting',
      keywords: 'settings config preferences shezhi 设置 密钥 模块 备份 基本設定',
      run: () => {
        openWorkbenchView('settings')
      },
    },
    {
      id: 'act-open-manual',
      title: t('cmd.manual.title'),
      subtitle: t('cmd.manual.sub'),
      group: t('cmd.group.workspace'),
      badge: t('cmd.manual.badge'),
      icon: 'Reading',
      keywords: 'manual docs guide help shouce wendang bangzhu 使用手册 手册 文档 帮助 教程 指南 マニュアル',
      run: () => {
        void openExternal(getManualUrl(locale.value))
      },
    },
  )

  return list
})

const results = computed<CommandPaletteItem[]>(() => {
  const q = query.value.trim()
  const out: CommandPaletteItem[] = []

  // A) 快速录入待办指令（如 "todo 买咖啡" / "待办 整理周报"）
  const quickTodoTitle = hasTodo.value ? parseQuickTodoCommand(q) : ''
  if (quickTodoTitle) {
    out.push({
      id: 'cmd-quick-todo',
      group: t('cmd.group.quickAdd'),
      title: t('cmd.act.quickTodo', { title: quickTodoTitle }),
      subtitle: t('cmd.act.quickTodoSub'),
      badge: t('cmd.act.quickTodoBadge'),
      icon: 'Plus',
      run: async () => {
        try {
          await saveDraftAsTodo({ title: quickTodoTitle, note: '' })
        } catch (err) {
          notifyActionError(t('cmd.act.quickTodoFail'), err)
        }
      },
    })
  }

  // B) 本地页面导航 + 动作排序命中
  const rankedLocal = rankCommandItems(staticItems.value, q).slice(0, q ? 12 : 18)
  out.push(...rankedLocal)

  // C) 跨模块本地内容检索命中（来自 Go WorkbenchSearch）
  for (const hit of remoteHits.value) {
    out.push({
      id: `hit:${hit.id}`,
      group: t('cmd.group.content'),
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

  // D) AI 新闻直达搜索（关键词 >= 2 字且模块启用）
  if (hasAINews.value && Array.from(q).length >= 2) {
    out.push({
      id: 'cmd-search-ainews',
      group: t('cmd.group.ainews'),
      title: t('cmd.ainews.search', { q }),
      subtitle: t('cmd.ainews.searchSub'),
      badge: 'AIHOT',
      icon: 'Reading',
      run: () => {
        handoff.setPendingNewsQuery(q)
        openWorkbenchView('ainews-feed')
      },
    })
  }

  return out
})

const groupedResults = computed(() => {
  const groups: Array<{ name: string; entries: Array<{ item: CommandPaletteItem; flatIndex: number }> }> = []
  const byName = new Map<string, Array<{ item: CommandPaletteItem; flatIndex: number }>>()
  results.value.forEach((item, flatIndex) => {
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

watch(results, () => {
  selectedIndex.value = 0
})

watch(selectedIndex, (idx) => {
  void nextTick(() => {
    const el = listRef.value?.querySelector<HTMLElement>(`[data-cmd-idx="${idx}"]`)
    el?.scrollIntoView({ block: 'nearest' })
  })
})

watch(query, (val) => {
  selectedIndex.value = 0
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

function open(): void {
  appStore.openCommandPalette()
}

function close(): void {
  appStore.closeCommandPalette()
}

watch(
  () => appStore.commandPaletteOpen,
  async (shouldOpen) => {
    const dialog = dialogRef.value
    if (!dialog) return
    if (shouldOpen) {
      query.value = ''
      selectedIndex.value = 0
      remoteHits.value = []
      searching.value = false
      if (!dialog.open) dialog.showModal()
      await nextTick()
      inputRef.value?.focus()
    } else if (dialog.open) {
      dialog.close()
    }
  },
)

async function execute(item: CommandPaletteItem): Promise<void> {
  close()
  await item.run()
}

function onInputKeydown(event: KeyboardEvent): void {
  if (isImeComposing(event)) return
  const total = results.value.length
  if (event.key === 'ArrowDown') {
    event.preventDefault()
    if (total > 0) selectedIndex.value = (selectedIndex.value + 1) % total
    return
  }
  if (event.key === 'ArrowUp') {
    event.preventDefault()
    if (total > 0) selectedIndex.value = (selectedIndex.value - 1 + total) % total
    return
  }
  if (event.key === 'Enter') {
    event.preventDefault()
    const item = results.value[selectedIndex.value]
    if (item) void execute(item)
  }
}

function onDialogClose(): void {
  const dlg = dialogRef.value
  if (dlg) dlg.returnValue = ''
  if (searchTimer) {
    clearTimeout(searchTimer)
    searchTimer = null
  }
  if (appStore.commandPaletteOpen) {
    appStore.closeCommandPalette()
  }
}

// 轻量原生降级：不支持 <dialog closedby="any"> 的环境通过坐标判断点击遮罩关闭（<= 16 行）
let pressedOutside = false
function isOutsideDialog(e: PointerEvent, dialog: HTMLDialogElement): boolean {
  const r = dialog.getBoundingClientRect()
  return e.clientX < r.left || e.clientX > r.right || e.clientY < r.top || e.clientY > r.bottom
}
function onPointerDown(e: PointerEvent): void {
  if ('closedBy' in HTMLDialogElement.prototype || !dialogRef.value) return
  pressedOutside = isOutsideDialog(e, dialogRef.value)
}
function onPointerUp(e: PointerEvent): void {
  if ('closedBy' in HTMLDialogElement.prototype || !dialogRef.value) return
  if (pressedOutside && isOutsideDialog(e, dialogRef.value)) close()
  pressedOutside = false
}

onMounted(() => {
  dialogRef.value?.addEventListener('close', onDialogClose)
})
onBeforeUnmount(() => {
  dialogRef.value?.removeEventListener('close', onDialogClose)
  if (searchTimer) clearTimeout(searchTimer)
})

defineExpose({ open, close })
</script>

<template>
  <dialog
    ref="dialogRef"
    class="wb-native-dialog wb-cmd-dialog"
    v-bind="{ closedby: 'any' }"
    :aria-label="t('cmd.dialogAria')"
    @pointerdown="onPointerDown"
    @pointerup="onPointerUp"
  >
    <div class="wb-cmd-head">
      <el-icon :size="15" class="shrink-0 text-c-muted" aria-hidden="true"><Search /></el-icon>
      <input
        ref="inputRef"
        v-model="query"
        type="search"
        autocomplete="off"
        spellcheck="false"
        class="wb-cmd-input"
        :placeholder="t('cmd.placeholder')"
        :aria-label="t('cmd.inputAria')"
        @keydown="onInputKeydown"
      />
      <span v-if="searching" class="shrink-0 text-[11px] text-c-placeholder">{{ t('cmd.searching') }}</span>
      <span class="wb-kbd">Esc</span>
    </div>

    <div ref="listRef" class="wb-cmd-body" role="listbox" :aria-label="t('cmd.listAria')">
      <div v-if="groupedResults.length === 0" class="py-8 text-center text-xs text-c-placeholder">
        {{ t('cmd.empty') }}
      </div>

      <div v-for="grp in groupedResults" :key="grp.name" class="mb-1.5 last:mb-0">
        <div class="px-2.5 py-1 text-[10px] font-semibold uppercase tracking-wider text-c-placeholder">
          {{ grp.name }}
        </div>
        <button
          v-for="{ item, flatIndex } in grp.entries"
          :key="item.id"
          type="button"
          role="option"
          :data-cmd-idx="flatIndex"
          :aria-selected="flatIndex === selectedIndex"
          class="wb-cmd-item"
          :class="{ 'is-selected': flatIndex === selectedIndex }"
          @mouseenter="selectedIndex = flatIndex"
          @click="execute(item)"
        >
          <el-icon :size="14" class="shrink-0 text-c-muted" aria-hidden="true">
            <component :is="item.icon || 'Document'" />
          </el-icon>
          <div class="min-w-0 flex-1">
            <div class="truncate font-medium text-c-strong">{{ item.title }}</div>
            <div v-if="item.subtitle" class="truncate text-[11px] text-c-muted">{{ item.subtitle }}</div>
          </div>
          <span v-if="item.isOpen" class="wb-cmd-open-pill">{{ t('cmd.isOpen') }}</span>
          <span v-if="item.shortcut" class="wb-kbd">{{ item.shortcut }}</span>
          <span v-else-if="item.badge" class="wb-cmd-badge">{{ item.badge }}</span>
        </button>
      </div>
    </div>

    <div class="wb-cmd-foot">
      <div class="flex flex-wrap items-center gap-3">
        <span><kbd class="wb-kbd">↑↓</kbd> {{ t('cmd.foot.select') }}</span>
        <span><kbd class="wb-kbd">Enter</kbd> {{ t('cmd.foot.run') }}</span>
        <span><kbd class="wb-kbd">Ctrl+B</kbd> {{ t('cmd.foot.sidebar') }}</span>
        <span><kbd class="wb-kbd">Ctrl+1~9</kbd> {{ t('cmd.foot.switchTab') }}</span>
      </div>
      <span class="hidden text-c-placeholder sm:inline">
        {{ t('cmd.foot.quickTodoPrefix') }}
        <code class="font-mono text-c-muted">{{ t('cmd.foot.quickTodoExample') }}</code>
        {{ t('cmd.foot.quickTodoSuffix') }}
      </span>
    </div>
  </dialog>
</template>

<style scoped>
.wb-cmd-dialog {
  width: min(620px, calc(100vw - 32px));
  margin: min(11vh, 96px) auto auto;
  padding: 0;
  overflow: hidden;
  border-radius: 12px;
  border: 1px solid var(--c-border-strong);
  background: var(--c-elevated);
  color: var(--c-text);
  box-shadow: var(--c-shadow-panel);
}

.wb-cmd-dialog:modal {
  overscroll-behavior: contain;
}

.wb-cmd-head {
  display: flex;
  align-items: center;
  gap: 10px;
  border-bottom: 1px solid var(--c-border-soft);
  padding: 11px 14px;
}

.wb-cmd-input {
  min-width: 0;
  flex: 1;
  border: 0;
  background: transparent;
  color: var(--c-strong);
  font-size: 13.5px;
  outline: none;
}

.wb-cmd-input::placeholder {
  color: var(--c-placeholder);
}

.wb-cmd-body {
  max-height: min(400px, 60vh);
  overflow-y: auto;
  overscroll-behavior: contain;
  scrollbar-gutter: stable;
  padding: 6px;
}

.wb-cmd-item {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 9px;
  border-radius: 7px;
  padding: 7px 10px;
  font-size: 12.5px;
  text-align: left;
  transition: background-color 100ms ease;
}

.wb-cmd-item.is-selected {
  background: rgb(var(--ac-brand-500) / 0.14);
}

.wb-cmd-open-pill {
  flex-shrink: 0;
  border-radius: 9999px;
  background: rgb(var(--ac-emerald-500) / 0.14);
  padding: 1px 6px;
  color: var(--c-success);
  font-size: 10px;
  font-weight: 500;
}

.wb-cmd-badge {
  flex-shrink: 0;
  border: 1px solid var(--c-border-soft);
  border-radius: 5px;
  background: var(--c-bg);
  padding: 1px 5px;
  color: var(--c-muted);
  font-size: 10px;
}

.wb-cmd-foot {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  border-top: 1px solid var(--c-border-soft);
  background: var(--c-surface);
  padding: 7px 14px;
  color: var(--c-muted);
  font-size: 11px;
}
</style>

<script setup lang="ts">
import { Search } from '@element-plus/icons-vue'
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'

import { useAppStore } from '@/stores/app'
import { useMusicPlayerStore } from '@/stores/musicPlayer'
import { useNavigationStore } from '@/stores/navigation'
import { useTabsStore } from '@/stores/tabs'
import { useThemeStore } from '@/stores/theme'
import { aliasesForView, rankCommandItems, type CommandPaletteItem } from '@/utils/command-palette'
import { isImeComposing } from '@/utils/ime'

const appStore = useAppStore()
const navStore = useNavigationStore()
const tabsStore = useTabsStore()
const themeStore = useThemeStore()
const player = useMusicPlayerStore()

const dialogRef = ref<HTMLDialogElement | null>(null)
const inputRef = ref<HTMLInputElement | null>(null)
const query = ref('')
const selectedIndex = ref(0)

function openView(viewKey: string): void {
  const node = navStore.findByViewKey(viewKey)
  if (!node) return
  tabsStore.openFromNode(node, navStore.parentOf(node.id)?.label)
}

const allItems = computed<CommandPaletteItem[]>(() => {
  const openKeys = new Set(tabsStore.tabs.map((t) => t.key))
  const list: CommandPaletteItem[] = []

  // 1) 所有当前已启用模块的页面（严格遵守 ADR-0009 模块插拔过滤）
  for (const node of navStore.flatNodes) {
    if (node.kind !== 'page' || !node.viewKey) continue
    const parent = navStore.parentOf(node.id)
    list.push({
      id: `page:${node.viewKey}`,
      title: node.label,
      subtitle: parent ? parent.label : '首页',
      group: '页面导航',
      icon: node.icon || 'Document',
      keywords: `${node.viewKey} ${node.description || ''} ${aliasesForView(node.viewKey)}`,
      isOpen: openKeys.has(node.viewKey),
      priority: 10,
      run: () => tabsStore.openFromNode(node, parent?.label),
    })
  }

  // 2) 高频个人工作区动作
  list.push(
    {
      id: 'theme:dark',
      title: '切换为暗色主题',
      subtitle: themeStore.mode === 'dark' ? '当前生效' : '中性炭灰暗色',
      group: '外观与工作区',
      icon: 'Moon',
      keywords: 'dark theme anse 暗色 深色 主题',
      run: () => themeStore.setMode('dark'),
    },
    {
      id: 'theme:light',
      title: '切换为亮色主题',
      subtitle: themeStore.mode === 'light' ? '当前生效' : '纯白纸感亮色',
      group: '外观与工作区',
      icon: 'Sunny',
      keywords: 'light theme liangse 亮色 浅色 白色 主题',
      run: () => themeStore.setMode('light'),
    },
    {
      id: 'theme:auto',
      title: '切换为自动主题（日出日落）',
      subtitle: themeStore.mode === 'auto' ? '当前生效' : '按日出日落自动切换',
      group: '外观与工作区',
      icon: 'Clock',
      keywords: 'auto theme zidong 自动 日出 日落 主题',
      run: () => themeStore.setMode('auto'),
    },
    {
      id: 'shell:toggle-sidebar',
      title: appStore.sidebarCollapsed ? '展开左侧导航栏' : '收起左侧导航栏',
      group: '外观与工作区',
      icon: appStore.sidebarCollapsed ? 'Expand' : 'Fold',
      shortcut: 'Ctrl+B',
      keywords: 'sidebar collapse expand celan 侧栏 折叠',
      run: () => appStore.toggleSidebar(),
    },
    {
      id: 'tabs:close-current',
      title: '关闭当前选项卡',
      group: '外观与工作区',
      icon: 'Close',
      shortcut: 'Ctrl+W',
      keywords: 'close tab guanbi 关闭 标签',
      run: () => tabsStore.closeActive(),
    },
    {
      id: 'tabs:close-others',
      title: '关闭其他选项卡',
      group: '外观与工作区',
      icon: 'CircleClose',
      keywords: 'close others tab 关闭 其他 标签',
      run: () => {
        if (tabsStore.activeKey) tabsStore.closeOthers(tabsStore.activeKey)
      },
    },
  )

  // 3) 音乐播放快捷控制（仅当音乐模块已启用或有播放队列时提供）
  if (navStore.findByViewKey('music-player') || player.hasTrack) {
    list.push(
      {
        id: 'music:toggle-play',
        title: player.isPlaying ? '暂停音乐播放' : '继续音乐播放',
        subtitle: player.currentTrack?.title || '全局播放器条',
        group: '音乐控制',
        icon: player.isPlaying ? 'VideoPause' : 'VideoPlay',
        keywords: 'music play pause bofang zanting 播放 暂停 音乐',
        run: () => player.togglePlay(),
      },
      {
        id: 'music:next',
        title: '下一首曲目',
        group: '音乐控制',
        icon: 'DArrowRight',
        keywords: 'music next xiayishou 下一首 切歌',
        run: () => player.next(),
      },
      {
        id: 'music:toggle-bar',
        title: player.barVisible ? '隐藏底部播放器条（播放不中断）' : '显示底部播放器条',
        group: '音乐控制',
        icon: 'Headset',
        keywords: 'player bar toggle 播放器条 隐藏 显示',
        run: () => player.toggleBarVisibility(),
      },
    )
  }

  // 4) 快速发起动作（依赖对应模块已启用）
  if (navStore.findByViewKey('todo')) {
    list.push({
      id: 'quick:new-todo',
      title: '新建待办任务',
      subtitle: '前往 TODO 任务页录入',
      group: '快捷操作',
      icon: 'Plus',
      keywords: 'new todo task xinjian 新建 任务 待办',
      run: () => openView('todo'),
    })
  }
  if (navStore.findByViewKey('notes')) {
    list.push({
      id: 'quick:new-note',
      title: '撰写新笔记',
      subtitle: '前往笔记工作台',
      group: '快捷操作',
      icon: 'DocumentAdd',
      keywords: 'new note markdown xinjian 新建 笔记',
      run: () => openView('notes'),
    })
  }

  return list
})

const results = computed(() => rankCommandItems(allItems.value, query.value).slice(0, 24))

watch(results, () => {
  selectedIndex.value = 0
})

watch(
  () => appStore.commandPaletteOpen,
  async (open) => {
    const dialog = dialogRef.value
    if (!dialog) return
    if (open) {
      query.value = ''
      selectedIndex.value = 0
      if (!dialog.open) dialog.showModal()
      await nextTick()
      inputRef.value?.focus()
    } else if (dialog.open) {
      dialog.close()
    }
  },
)

function close(): void {
  appStore.closeCommandPalette()
}

function execute(item: CommandPaletteItem): void {
  close()
  item.run()
}

function onInputKeydown(event: KeyboardEvent): void {
  if (isImeComposing(event)) return
  if (event.key === 'ArrowDown') {
    event.preventDefault()
    if (results.value.length > 0) {
      selectedIndex.value = (selectedIndex.value + 1) % results.value.length
    }
    return
  }
  if (event.key === 'ArrowUp') {
    event.preventDefault()
    if (results.value.length > 0) {
      selectedIndex.value = (selectedIndex.value - 1 + results.value.length) % results.value.length
    }
    return
  }
  if (event.key === 'Enter') {
    event.preventDefault()
    const item = results.value[selectedIndex.value]
    if (item) execute(item)
  }
}

function onDialogClose(): void {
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
})
</script>

<template>
  <dialog
    ref="dialogRef"
    class="wb-native-dialog wb-cmd-dialog"
    v-bind="{ closedby: 'any' }"
    aria-label="全局命令面板"
    @pointerdown="onPointerDown"
    @pointerup="onPointerUp"
  >
    <div class="wb-cmd-head">
      <el-icon :size="15" class="shrink-0 text-c-muted"><Search /></el-icon>
      <input
        ref="inputRef"
        v-model="query"
        type="search"
        class="wb-cmd-input"
        placeholder="搜索页面、已开标签、主题或快捷操作…"
        aria-label="搜索命令或页面"
        @keydown="onInputKeydown"
      />
      <span class="wb-kbd">Esc</span>
    </div>

    <div class="wb-cmd-body" role="listbox" aria-label="命令结果">
      <button
        v-for="(item, idx) in results"
        :key="item.id"
        type="button"
        role="option"
        :aria-selected="idx === selectedIndex"
        class="wb-cmd-item"
        :class="{ 'is-selected': idx === selectedIndex }"
        @mouseenter="selectedIndex = idx"
        @click="execute(item)"
      >
        <el-icon :size="14" class="shrink-0 text-c-muted">
          <component :is="item.icon || 'Document'" />
        </el-icon>
        <span class="min-w-0 flex-1 truncate font-medium text-c-strong">{{ item.title }}</span>
        <span v-if="item.subtitle" class="shrink-0 text-[11px] text-c-muted">{{ item.subtitle }}</span>
        <span v-if="item.isOpen" class="wb-cmd-open-pill">已打开</span>
        <span v-if="item.shortcut" class="wb-kbd">{{ item.shortcut }}</span>
        <span v-else class="wb-cmd-group">{{ item.group }}</span>
      </button>

      <div v-if="results.length === 0" class="py-8 text-center text-xs text-c-placeholder">
        没有匹配的页面或命令
      </div>
    </div>

    <div class="wb-cmd-foot">
      <span><kbd class="wb-kbd">↑↓</kbd> 选择</span>
      <span><kbd class="wb-kbd">Enter</kbd> 执行</span>
      <span><kbd class="wb-kbd">Ctrl+B</kbd> 侧栏</span>
      <span><kbd class="wb-kbd">Ctrl+1~9</kbd> 切标签</span>
    </div>
  </dialog>
</template>

<style scoped>
.wb-cmd-dialog {
  width: min(560px, calc(100vw - 32px));
  margin: 11vh auto auto;
  padding: 0;
  overflow: hidden;
  border-radius: 12px;
  border: 1px solid var(--c-border-strong);
  background: var(--c-elevated);
  color: var(--c-text);
  box-shadow: var(--c-shadow-panel);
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
  max-height: 340px;
  overflow-y: auto;
  padding: 6px;
}

.wb-cmd-item {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 9px;
  border-radius: 7px;
  padding: 8px 10px;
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

.wb-cmd-group {
  flex-shrink: 0;
  color: var(--c-placeholder);
  font-size: 10.5px;
}

.wb-cmd-foot {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 12px;
  border-top: 1px solid var(--c-border-soft);
  background: var(--c-surface);
  padding: 7px 14px;
  color: var(--c-muted);
  font-size: 11px;
}
</style>

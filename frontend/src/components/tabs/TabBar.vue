<script setup lang="ts">
import { Delete } from '@element-plus/icons-vue'
import { computed, nextTick, ref, watch } from 'vue'

import TabContextMenu from '@/components/tabs/TabContextMenu.vue'
import TabStripItem from '@/components/tabs/TabItem.vue'
import { useTabsStore } from '@/stores/tabs'
import type { ContextMenuItem } from '@/types/contextMenu'

/**
 * 多选项卡栏，行为对齐浏览器：
 *   - 单击切换、中键/关闭按钮关闭；
 *   - 右键弹出菜单：关闭当前 / 关闭其他 / 关闭所有 / 关闭左侧 / 关闭右侧；
 *   - 拖拽调整顺序。
 */
const tabsStore = useTabsStore()

const listRef = ref<HTMLElement | null>(null)
const draggingKey = ref('')
const dragOverKey = ref('')

const menu = ref({
  visible: false,
  x: 0,
  y: 0,
  targetKey: '',
})

const menuItems = computed<ContextMenuItem[]>(() => {
  const key = menu.value.targetKey
  const tab = tabsStore.tabs.find((t) => t.key === key)
  return [
    {
      key: 'close-current',
      label: '关闭当前',
      icon: 'Close',
      shortcut: 'Ctrl+W',
      disabled: !tab?.closable,
    },
    {
      key: 'close-others',
      label: '关闭其他',
      icon: 'CircleClose',
      disabled: !key || !tabsStore.canCloseOthers(key),
    },
    {
      key: 'close-all',
      label: '关闭所有',
      icon: 'Delete',
      disabled: !tabsStore.canCloseAll(),
    },
    {
      key: 'close-left',
      label: '关闭左侧',
      icon: 'DArrowLeft',
      disabled: !key || !tabsStore.canCloseLeft(key),
      divided: true,
    },
    {
      key: 'close-right',
      label: '关闭右侧',
      icon: 'DArrowRight',
      disabled: !key || !tabsStore.canCloseRight(key),
    },
  ]
})

// 激活的选项卡始终可见
watch(
  () => [tabsStore.activeKey, tabsStore.tabs.length],
  async () => {
    await nextTick()
    const index = tabsStore.activeIndex
    if (index < 0) return
    const el = listRef.value?.children[index] as HTMLElement | undefined
    el?.scrollIntoView({ block: 'nearest', inline: 'nearest' })
  },
)

function openMenu(event: MouseEvent, key: string): void {
  menu.value = { visible: true, x: event.clientX, y: event.clientY, targetKey: key }
}

/** 子组件右键事件：坐标为视口坐标 */
function onItemMenu(payload: { key: string; x: number; y: number }): void {
  menu.value = { visible: true, x: payload.x, y: payload.y, targetKey: payload.key }
}

/** 在选项卡栏空白区域右键：以当前激活选项卡为操作目标 */
function onBarContextMenu(event: MouseEvent): void {
  event.preventDefault()
  const fallback = tabsStore.activeKey || tabsStore.tabs[0]?.key || ''
  openMenu(event, fallback)
}

function closeMenu(): void {
  menu.value.visible = false
}

function onMenuSelect(action: string): void {
  const key = menu.value.targetKey
  closeMenu()
  switch (action) {
    case 'close-current':
      tabsStore.close(key)
      break
    case 'close-others':
      tabsStore.closeOthers(key)
      break
    case 'close-all':
      tabsStore.closeAll()
      break
    case 'close-left':
      tabsStore.closeLeft(key)
      break
    case 'close-right':
      tabsStore.closeRight(key)
      break
  }
}

function onDragStart(key: string): void {
  draggingKey.value = key
}

function onDrop(key: string): void {
  if (draggingKey.value && draggingKey.value !== key) {
    tabsStore.moveTab(draggingKey.value, key)
  }
}

function onDragEnd(): void {
  draggingKey.value = ''
  dragOverKey.value = ''
}

// 拖拽经过时高亮落点
function onDragOver(key: string): void {
  dragOverKey.value = key
}
</script>

<template>
  <div class="wb-tabbar no-select" @contextmenu="onBarContextMenu">
    <div ref="listRef" class="wb-tabbar__list" @dragover.prevent>
      <TabStripItem
        v-for="tab in tabsStore.tabs"
        :key="tab.key"
        :tab="tab"
        :active="tab.key === tabsStore.activeKey"
        :dragging="tab.key === draggingKey"
        :drag-over="tab.key === dragOverKey && tab.key !== draggingKey"
        @activate="tabsStore.activate"
        @close="tabsStore.close"
        @menu="onItemMenu"
        @dragstart="onDragStart"
        @dragover="onDragOver"
        @drop="onDrop"
        @dragend="onDragEnd"
      />
    </div>

    <div class="wb-tabbar__actions">
      <el-tooltip content="关闭所有选项卡" placement="bottom" :show-after="300">
        <button
          type="button"
          class="wb-tabbar__action"
          :disabled="!tabsStore.canCloseAll()"
          @click="tabsStore.closeAll()"
        >
          <el-icon :size="15"><Delete /></el-icon>
        </button>
      </el-tooltip>
    </div>

    <TabContextMenu
      :visible="menu.visible"
      :x="menu.x"
      :y="menu.y"
      :items="menuItems"
      @select="onMenuSelect"
      @close="closeMenu"
    />
  </div>
</template>

<style scoped>
.wb-tabbar {
  display: flex;
  height: 36px;
  flex: 0 0 auto;
  align-items: stretch;
  border-bottom: 1px solid var(--c-border-soft);
  background: var(--c-surface);
}

.wb-tabbar__list {
  display: flex;
  min-width: 0;
  flex: 1 1 auto;
  align-items: stretch;
  overflow-x: auto;
  overflow-y: hidden;
  scrollbar-width: none;
}

.wb-tabbar__list::-webkit-scrollbar {
  height: 0;
}

.wb-tabbar__actions {
  display: flex;
  flex: 0 0 auto;
  align-items: center;
  padding: 0 8px;
  border-left: 1px solid var(--c-border-soft);
}

.wb-tabbar__action {
  display: grid;
  height: 24px;
  width: 24px;
  place-items: center;
  border-radius: 5px;
  color: var(--c-muted);
  transition:
    background-color 0.15s ease,
    color 0.15s ease;
}

.wb-tabbar__action:hover:not(:disabled) {
  background: var(--c-hover);
  color: var(--c-danger);
}

.wb-tabbar__action:disabled {
  color: var(--c-placeholder);
  cursor: not-allowed;
}
</style>

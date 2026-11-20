<script setup lang="ts">
import { ArrowDown, ArrowLeft, ArrowRight, Delete } from '@element-plus/icons-vue'
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'

import TabContextMenu from '@/components/tabs/TabContextMenu.vue'
import TabStripItem from '@/components/tabs/TabItem.vue'
import { useTabsStore } from '@/stores/tabs'
import type { ContextMenuItem } from '@/types/contextMenu'

/**
 * 多选项卡栏，行为对齐浏览器：
 *   - 单击切换、中键/关闭按钮关闭；
 *   - 右键弹出菜单：关闭当前 / 关闭其他 / 关闭所有 / 关闭左侧 / 关闭右侧；
 *   - 拖拽调整顺序；
 *   - 标签过多时两端出现滚动箭头，右侧下拉按钮可列出全部标签。
 */
const tabsStore = useTabsStore()

const listRef = ref<HTMLElement | null>(null)
const draggingKey = ref('')
const dragOverKey = ref('')
const canScrollLeft = ref(false)
const canScrollRight = ref(false)
let resizeObserver: ResizeObserver | null = null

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

function updateScrollState(): void {
  const el = listRef.value
  if (!el) return
  canScrollLeft.value = el.scrollLeft > 1
  canScrollRight.value = el.scrollLeft + el.clientWidth < el.scrollWidth - 1
}

function scrollTabs(direction: -1 | 1): void {
  const el = listRef.value
  if (!el) return
  const step = Math.max(180, Math.round(el.clientWidth * 0.7))
  el.scrollBy({ left: direction * step, behavior: 'smooth' })
}

// 激活的选项卡始终可见，并在标签数量/容器尺寸变化后刷新箭头状态
watch(
  () => [tabsStore.activeKey, tabsStore.tabs.length],
  async () => {
    await nextTick()
    const index = tabsStore.activeIndex
    if (index >= 0) {
      const el = listRef.value?.children[index] as HTMLElement | undefined
      el?.scrollIntoView({ block: 'nearest', inline: 'nearest' })
    }
    updateScrollState()
  },
)

onMounted(() => {
  updateScrollState()
  window.addEventListener('resize', updateScrollState)
  if (typeof ResizeObserver !== 'undefined' && listRef.value) {
    resizeObserver = new ResizeObserver(updateScrollState)
    resizeObserver.observe(listRef.value)
  }
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', updateScrollState)
  resizeObserver?.disconnect()
})

function onDropdownCommand(key: string): void {
  tabsStore.activate(key)
}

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
    <button
      v-if="canScrollLeft"
      type="button"
      class="wb-tabbar__scroll"
      title="向左滚动标签"
      @click="scrollTabs(-1)"
    >
      <el-icon :size="14"><ArrowLeft /></el-icon>
    </button>

    <div
      ref="listRef"
      class="wb-tabbar__list"
      @dragover.prevent
      @scroll.passive="updateScrollState"
    >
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

    <button
      v-if="canScrollRight"
      type="button"
      class="wb-tabbar__scroll"
      title="向右滚动标签"
      @click="scrollTabs(1)"
    >
      <el-icon :size="14"><ArrowRight /></el-icon>
    </button>

    <div class="wb-tabbar__actions">
      <el-dropdown trigger="click" placement="bottom-end" @command="onDropdownCommand">
        <button type="button" class="wb-tabbar__action" title="全部标签">
          <el-icon :size="15"><ArrowDown /></el-icon>
        </button>
        <template #dropdown>
          <el-dropdown-menu class="wb-tabbar__menu">
            <el-dropdown-item
              v-for="tab in tabsStore.tabs"
              :key="tab.key"
              :command="tab.key"
            >
              <span
                class="wb-tabbar__menu-item"
                :class="{ 'is-active': tab.key === tabsStore.activeKey }"
              >
                <el-icon v-if="tab.icon" :size="13"><component :is="tab.icon" /></el-icon>
                <span class="wb-tabbar__menu-title">{{ tab.title }}</span>
              </span>
            </el-dropdown-item>
          </el-dropdown-menu>
        </template>
      </el-dropdown>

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

.wb-tabbar__scroll {
  display: grid;
  width: 26px;
  flex: 0 0 26px;
  place-items: center;
  border-right: 1px solid var(--c-border-soft);
  color: var(--c-muted);
  transition:
    background-color 0.15s ease,
    color 0.15s ease;
}

.wb-tabbar__scroll:hover {
  background: var(--c-hover);
  color: var(--c-strong);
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
  gap: 2px;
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

.wb-tabbar__menu-item {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 8px;
  color: var(--c-text);
}

.wb-tabbar__menu-item.is-active {
  color: rgb(var(--ac-brand-500));
  font-weight: 600;
}

.wb-tabbar__menu-title {
  min-width: 0;
  flex: 1 1 auto;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>

<style>
/* 下拉菜单被 Teleport 到 body，需用非 scoped 样式限制高度 */
.wb-tabbar__menu.el-dropdown-menu {
  max-height: 320px;
  overflow-y: auto;
}
</style>

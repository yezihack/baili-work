<script setup lang="ts">
import { ArrowDown, ArrowLeft, ArrowRight, Delete } from '@element-plus/icons-vue'
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'

import TabContextMenu from '@/components/tabs/TabContextMenu.vue'
import TabStripItem from '@/components/tabs/TabItem.vue'
import { useI18n } from '@/i18n'
import { useTabsStore } from '@/stores/tabs'
import type { ContextMenuItem } from '@/types/contextMenu'

const tabsStore = useTabsStore()
const { t, translateViewTitle } = useI18n()

const listRef = ref<HTMLElement | null>(null)
const allTabsPopoverRef = ref<HTMLElement | null>(null)
const draggingKey = ref('')
const dragOverKey = ref('')
const canScrollLeft = ref(false)
const canScrollRight = ref(false)
let resizeObserver: ResizeObserver | null = null
let resizeRaf: number | null = null

function scheduleScrollState(): void {
  if (resizeRaf !== null) return
  resizeRaf = window.requestAnimationFrame(() => {
    resizeRaf = null
    updateScrollState()
  })
}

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
      label: t('tabs.closeCurrent'),
      icon: 'Close',
      shortcut: 'Ctrl+W',
      disabled: !tab?.closable,
    },
    {
      key: 'close-others',
      label: t('tabs.closeOthers'),
      icon: 'CircleClose',
      disabled: !key || !tabsStore.canCloseOthers(key),
    },
    {
      key: 'close-all',
      label: t('tabs.closeAll'),
      icon: 'Delete',
      disabled: !tabsStore.canCloseAll(),
      danger: true,
    },
    {
      key: 'close-left',
      label: t('tabs.closeLeft'),
      icon: 'DArrowLeft',
      disabled: !key || !tabsStore.canCloseLeft(key),
      divided: true,
    },
    {
      key: 'close-right',
      label: t('tabs.closeRight'),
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
  window.addEventListener('resize', scheduleScrollState)
  if (typeof ResizeObserver !== 'undefined' && listRef.value) {
    resizeObserver = new ResizeObserver(scheduleScrollState)
    resizeObserver.observe(listRef.value)
  }
})

onBeforeUnmount(() => {
  if (resizeRaf !== null) window.cancelAnimationFrame(resizeRaf)
  resizeRaf = null
  window.removeEventListener('resize', scheduleScrollState)
  resizeObserver?.disconnect()
})

function pickFromAllTabs(key: string): void {
  tabsStore.activate(key)
  try {
    allTabsPopoverRef.value?.hidePopover()
  } catch {
    /* ignore */
  }
}

function positionAllTabsFallback(event: MouseEvent): void {
  const pop = allTabsPopoverRef.value
  if (!pop || (typeof CSS !== 'undefined' && CSS.supports('position-area: block-end'))) return
  const btn = event.currentTarget as HTMLElement | null
  if (!btn) return
  const r = btn.getBoundingClientRect()
  pop.style.top = `${Math.round(r.bottom + 6)}px`
  pop.style.right = `${Math.max(8, Math.round(window.innerWidth - r.right))}px`
}

function openMenu(event: MouseEvent, key: string): void {
  menu.value = { visible: true, x: event.clientX, y: event.clientY, targetKey: key }
}

function onItemMenu(payload: { key: string; x: number; y: number }): void {
  menu.value = { visible: true, x: payload.x, y: payload.y, targetKey: payload.key }
}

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
      :title="t('tabs.scrollLeft')"
      :aria-label="t('tabs.scrollLeft')"
      @click="scrollTabs(-1)"
    >
      <el-icon :size="13"><ArrowLeft /></el-icon>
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
      :title="t('tabs.scrollRight')"
      :aria-label="t('tabs.scrollRight')"
      @click="scrollTabs(1)"
    >
      <el-icon :size="13"><ArrowRight /></el-icon>
    </button>

    <div class="wb-tabbar__actions">
      <button
        type="button"
        class="wb-tabbar__action"
        popovertarget="wb-all-tabs-popover"
        :title="t('tabs.allTabs')"
        :aria-label="t('tabs.allTabs')"
        @click="positionAllTabsFallback"
      >
        <el-icon :size="14"><ArrowDown /></el-icon>
      </button>

      <div
        id="wb-all-tabs-popover"
        ref="allTabsPopoverRef"
        popover="auto"
        class="wb-native-popover wb-all-tabs-pop"
      >
        <button
          v-for="tab in tabsStore.tabs"
          :key="tab.key"
          type="button"
          class="wb-all-tabs-item"
          :class="{ 'is-active': tab.key === tabsStore.activeKey }"
          @click="pickFromAllTabs(tab.key)"
        >
          <el-icon v-if="tab.icon" :size="13"><component :is="tab.icon" /></el-icon>
          <span class="min-w-0 flex-1 truncate">{{ translateViewTitle(tab.viewKey, tab.title) }}</span>
        </button>
      </div>

      <el-tooltip :content="t('tabs.closeAllTip')" placement="bottom" :show-after="280">
        <button
          type="button"
          class="wb-tabbar__action wb-tabbar__action--danger"
          :aria-label="t('tabs.closeAllTip')"
          :disabled="!tabsStore.canCloseAll()"
          @click="tabsStore.closeAll()"
        >
          <el-icon :size="14"><Delete /></el-icon>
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
  transition: background-color 120ms ease, color 120ms ease;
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

.wb-tabbar__actions {
  display: flex;
  flex: 0 0 auto;
  align-items: center;
  gap: 2px;
  padding: 0 6px;
  border-left: 1px solid var(--c-border-soft);
}

.wb-tabbar__action {
  display: grid;
  height: 24px;
  width: 24px;
  place-items: center;
  border-radius: 5px;
  color: var(--c-muted);
  transition: background-color 120ms ease, color 120ms ease;
}

.wb-tabbar__action:hover:not(:disabled) {
  background: var(--c-hover);
  color: var(--c-strong);
}

.wb-tabbar__action--danger:hover:not(:disabled) {
  color: var(--c-danger);
}

.wb-tabbar__action:disabled {
  color: var(--c-placeholder);
  cursor: not-allowed;
}

.wb-all-tabs-pop {
  min-width: 200px;
  max-height: 320px;
  overflow-y: auto;
}

@supports (position-area: block-end) {
  .wb-all-tabs-pop {
    inset: auto;
    position-area: block-end span-inline-start;
    margin-block-start: 6px;
    position-try-fallbacks: flip-block, flip-inline;
  }
}

.wb-all-tabs-item {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 8px;
  border-radius: 6px;
  padding: 6px 8px;
  color: var(--c-text);
  font-size: 12.5px;
  text-align: left;
  transition: background-color 110ms ease;
}

.wb-all-tabs-item:hover {
  background: var(--c-hover);
  color: var(--c-strong);
}

.wb-all-tabs-item.is-active {
  background: rgb(var(--ac-brand-500) / 0.14);
  color: var(--c-strong);
  font-weight: 500;
}
</style>

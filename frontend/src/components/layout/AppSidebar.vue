<script setup lang="ts">
import { Clock, Expand, Fold, Moon, Search, Sunny } from '@element-plus/icons-vue'
import { computed, onBeforeUnmount, ref, watch } from 'vue'

import logoUrl from '@/assets/images/bl-work-mark.svg'
import LanguageSwitcher from '@/components/layout/LanguageSwitcher.vue'
import NavTree from '@/components/nav/NavTree.vue'
import TodoFocusCard from '@/components/todo/TodoFocusCard.vue'
import { useI18n } from '@/i18n'
import { useAppStore } from '@/stores/app'
import { useNavigationStore } from '@/stores/navigation'
import { useTabsStore } from '@/stores/tabs'
import { useThemeStore, type ThemeMode } from '@/stores/theme'
import type { MenuNode } from '@/types/baili-work'

const appStore = useAppStore()
const navStore = useNavigationStore()
const tabsStore = useTabsStore()
const themeStore = useThemeStore()
const { t, translateNavLabel } = useI18n()
const navTreeRef = ref<InstanceType<typeof NavTree>>()
const resizing = ref(false)

const widthStyle = computed(() => ({
  width: appStore.sidebarCollapsed ? '56px' : `${appStore.preferences.sidebarWidth}px`,
}))

const collapseIcon = computed(() => (appStore.sidebarCollapsed ? Expand : Fold))

const themeOptions = computed<{ value: ThemeMode; label: string; icon: string }[]>(() => [
  { value: 'dark', label: t('theme.dark'), icon: 'Moon' },
  { value: 'light', label: t('theme.light'), icon: 'Sunny' },
  { value: 'auto', label: t('theme.auto'), icon: 'Clock' },
])

function onSelect(node: MenuNode): void {
  const parent = navStore.parentOf(node.id)
  tabsStore.openFromNode(node, parent?.label)
  closeRailPopovers()
}

function isGroupActive(node: MenuNode): boolean {
  if (node.kind === 'page') return navStore.currentId === node.id
  return (node.children ?? []).some((c) => c.id === navStore.currentId)
}

function popoverIdFor(node: MenuNode): string {
  return `wb-rail-pop-${node.id.replace(/[^a-zA-Z0-9_-]/g, '-')}`
}

function closeRailPopovers(): void {
  document.querySelectorAll<HTMLElement>('.wb-rail-popover').forEach((el) => {
    try {
      if (el.matches(':popover-open')) el.hidePopover()
    } catch {
      /* ignore */
    }
  })
}

/**
 * 折叠态原生 Popover 子菜单定位兜底（<= 20 行轻量原生降级）：
 * 支持 CSS Anchor Positioning 时交由浏览器自动定位；不支持时贴齐触发按钮右侧。
 */
function positionFallbackPopover(event: MouseEvent, node: MenuNode): void {
  const target = document.getElementById(popoverIdFor(node))
  if (!target) return
  if (typeof CSS !== 'undefined' && CSS.supports('position-area: inline-end')) return
  const btn = event.currentTarget as HTMLElement | null
  if (!btn) return
  const rect = btn.getBoundingClientRect()
  const maxTop = Math.max(8, window.innerHeight - 280)
  target.style.left = `${Math.round(rect.right + 14)}px`
  target.style.top = `${Math.round(Math.min(rect.top, maxTop))}px`
}

// 拖拽右边缘实时调宽（持久化到 appStore + localStorage）
function onResizeStart(event: PointerEvent): void {
  if (appStore.sidebarCollapsed) return
  event.preventDefault()
  resizing.value = true
  document.body.style.cursor = 'col-resize'

  const onMove = (e: PointerEvent): void => {
    appStore.setSidebarWidth(e.clientX)
  }
  const onUp = (): void => {
    resizing.value = false
    document.body.style.cursor = ''
    window.removeEventListener('pointermove', onMove)
    window.removeEventListener('pointerup', onUp)
  }
  window.addEventListener('pointermove', onMove)
  window.addEventListener('pointerup', onUp)
}

onBeforeUnmount(() => {
  document.body.style.cursor = ''
})

watch(
  () => tabsStore.activeKey,
  (viewKey) => {
    if (viewKey) navStore.setCurrentByViewKey(viewKey)
  },
)
</script>

<template>
  <aside
    class="wb-sidebar-shell no-select relative flex shrink-0 flex-col border-r border-c-border-soft bg-c-surface"
    :class="{ 'is-resizing': resizing }"
    :style="widthStyle"
  >
    <!-- 顶部品牌行（36px，与右侧 TabBar 等高对齐，取代旧版 48px AppHeader） -->
    <div class="flex h-9 shrink-0 items-center justify-between border-b border-c-border-soft px-2.5">
      <div v-if="!appStore.sidebarCollapsed" class="flex min-w-0 items-center gap-2">
        <img
          :src="logoUrl"
          alt="BL-Work"
          class="h-5 w-5 shrink-0 rounded ring-1 ring-c-border"
        />
        <span class="truncate text-[12.5px] font-semibold tracking-tight text-c-strong">
          {{ appStore.appTitle }}
        </span>
      </div>

      <el-tooltip
        :content="appStore.sidebarCollapsed ? t('sidebar.expandTip') : t('sidebar.collapseTip')"
        placement="right"
        :show-after="260"
      >
        <button
          type="button"
          :aria-label="appStore.sidebarCollapsed ? t('sidebar.expand') : t('sidebar.collapse')"
          class="grid h-7 w-7 shrink-0 place-items-center rounded-md text-c-muted transition-colors hover:bg-c-hover hover:text-c-strong"
          :class="appStore.sidebarCollapsed ? 'mx-auto' : ''"
          @click="appStore.toggleSidebar()"
        >
          <el-icon :size="15"><component :is="collapseIcon" /></el-icon>
        </button>
      </el-tooltip>
    </div>

    <!-- 全局命令面板入口 (Ctrl+K) + 导航过滤 -->
    <div v-if="!appStore.sidebarCollapsed" class="flex shrink-0 flex-col gap-1.5 px-2.5 pb-1.5 pt-2.5">
      <button
        type="button"
        class="wb-cmd-btn"
        :aria-label="t('sidebar.cmdAria')"
        @click="appStore.openCommandPalette()"
      >
        <span class="flex min-w-0 items-center gap-2">
          <el-icon :size="13" class="shrink-0 text-c-placeholder"><Search /></el-icon>
          <span class="truncate">{{ t('sidebar.cmdButton') }}</span>
        </span>
        <span class="wb-kbd shrink-0">Ctrl K</span>
      </button>

      <div class="flex items-center gap-1">
        <input
          v-model="navStore.keyword"
          type="search"
          :placeholder="t('sidebar.filterPlaceholder')"
          :aria-label="t('sidebar.filterAria')"
          class="wb-filter-input"
        />
        <el-tooltip :content="t('sidebar.collapseAllTip')" placement="bottom" :show-after="240">
          <button
            type="button"
            :aria-label="t('sidebar.collapseAllAria')"
            class="grid h-6 w-6 shrink-0 place-items-center rounded text-c-muted transition-colors hover:bg-c-hover hover:text-c-strong"
            @click="navTreeRef?.collapseAll()"
          >
            <svg viewBox="0 0 24 24" class="h-3.5 w-3.5" fill="none" aria-hidden="true">
              <rect x="6.5" y="3.5" width="13" height="13" rx="3" stroke="currentColor" stroke-width="1.8" />
              <rect x="4.5" y="7.5" width="13" height="13" rx="3" stroke="currentColor" stroke-width="1.8" />
              <line x1="8" y1="14" x2="14" y2="14" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" />
            </svg>
          </button>
        </el-tooltip>
      </div>
    </div>

    <div v-else class="flex shrink-0 flex-col items-center pt-2">
      <el-tooltip :content="t('sidebar.cmdTip')" placement="right" :show-after="220">
        <button
          type="button"
          :aria-label="t('sidebar.cmdAria')"
          class="grid h-8 w-8 place-items-center rounded-md border border-c-border-soft bg-c-surface-2 text-c-muted transition-colors hover:border-c-border-strong hover:text-c-strong"
          @click="appStore.openCommandPalette()"
        >
          <el-icon :size="14"><Search /></el-icon>
        </button>
      </el-tooltip>
    </div>

    <!-- 导航树 / 折叠图标轨（含原生 Popover 子菜单） -->
    <div class="min-h-0 flex-1 overflow-y-auto overflow-x-hidden py-1">
      <NavTree
        v-if="!appStore.sidebarCollapsed"
        ref="navTreeRef"
        :nodes="navStore.tree"
        :keyword="navStore.keyword"
        :current-id="navStore.currentId"
        :expanded-keys="navStore.expandedKeys"
        @select="onSelect"
        @expand="(id) => navStore.setExpanded(id, true)"
        @collapse="(id) => navStore.setExpanded(id, false)"
      />

      <div v-else class="flex flex-col items-center gap-1 px-1.5 pt-1">
        <template v-for="node in navStore.tree" :key="node.id">
          <!-- 根级直达页 -->
          <el-tooltip
            v-if="node.kind === 'page'"
            :content="translateNavLabel(node)"
            placement="right"
            :show-after="200"
          >
            <button
              type="button"
              class="wb-rail-btn"
              :class="{ 'is-active': isGroupActive(node) }"
              :aria-label="translateNavLabel(node)"
              @click="onSelect(node)"
            >
              <el-icon :size="16"><component :is="node.icon || 'Grid'" /></el-icon>
            </button>
          </el-tooltip>

          <!-- 分组：原生 Popover 展开完整子菜单（修复此前只能进入首项的缺陷） -->
          <template v-else>
            <button
              type="button"
              class="wb-rail-btn"
              :class="{ 'is-active': isGroupActive(node) }"
              :popovertarget="popoverIdFor(node)"
              :title="translateNavLabel(node)"
              :aria-label="t('sidebar.submenuAria', { label: translateNavLabel(node) })"
              @click="positionFallbackPopover($event, node)"
            >
              <el-icon :size="16"><component :is="node.icon || 'Folder'" /></el-icon>
            </button>

            <div
              :id="popoverIdFor(node)"
              popover="auto"
              class="wb-native-popover wb-rail-popover"
            >
              <div class="wb-rail-popover__title">{{ translateNavLabel(node) }}</div>
              <div class="flex flex-col gap-0.5">
                <button
                  v-for="child in node.children ?? []"
                  :key="child.id"
                  type="button"
                  class="wb-rail-popover__item"
                  :class="{ 'is-active': navStore.currentId === child.id }"
                  :disabled="child.disabled"
                  @click="onSelect(child)"
                >
                  <el-icon :size="13.5" class="shrink-0 opacity-85">
                    <component :is="child.icon || 'Document'" />
                  </el-icon>
                  <span class="min-w-0 flex-1 truncate">{{ translateNavLabel(child) }}</span>
                </button>
              </div>
            </div>
          </template>
        </template>
      </div>
    </div>

    <!-- TODO 进行中卡片：通过 hidden prop 隐藏卡片主体，保留到点弹窗宿主常驻 -->
    <TodoFocusCard :hidden="appStore.sidebarCollapsed" />

    <!-- 底部语言与主题切换（自动/中/EN/日 + 暗/亮/自动） -->
    <div class="shrink-0 space-y-1.5 border-t border-c-border-soft p-2">
      <LanguageSwitcher variant="sidebar" :collapsed="appStore.sidebarCollapsed" />

      <div
        class="flex rounded-lg border border-c-border-soft bg-c-surface-2 p-0.5"
        :class="appStore.sidebarCollapsed ? 'flex-col gap-0.5' : 'items-center gap-0.5'"
        role="group"
        :aria-label="t('theme.groupLabel')"
      >
        <button
          v-for="opt in themeOptions"
          :key="opt.value"
          type="button"
          :title="opt.label"
          :aria-pressed="themeStore.mode === opt.value"
          class="flex h-6 flex-1 items-center justify-center gap-1 rounded-md text-[11px] transition-colors"
          :class="
            themeStore.mode === opt.value
              ? 'bg-c-fill font-medium text-c-strong'
              : 'text-c-muted hover:text-c-strong'
          "
          @click="themeStore.setMode(opt.value, $event)"
        >
          <el-icon :size="12.5"><component :is="opt.icon" /></el-icon>
          <span v-if="!appStore.sidebarCollapsed">{{ opt.label }}</span>
        </button>
      </div>
    </div>

    <!-- 右侧拖拽调宽把手 -->
    <div
      v-if="!appStore.sidebarCollapsed"
      class="wb-resize-handle"
      role="separator"
      aria-orientation="vertical"
      :aria-label="t('sidebar.resizeAria')"
      :title="t('sidebar.resizeAria')"
      @pointerdown="onResizeStart"
    />
  </aside>
</template>

<style scoped>
.wb-sidebar-shell {
  transition: width 160ms cubic-bezier(0.16, 1, 0.3, 1);
}

.wb-sidebar-shell.is-resizing {
  transition: none;
}

.wb-cmd-btn {
  display: flex;
  width: 100%;
  height: 30px;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  border-radius: 7px;
  border: 1px solid var(--c-border);
  background: var(--c-surface-2);
  padding: 0 8px;
  color: var(--c-muted);
  font-size: 12px;
  transition: border-color 140ms ease, color 140ms ease, background-color 140ms ease;
}

.wb-cmd-btn:hover {
  border-color: var(--c-border-strong);
  color: var(--c-text);
}

.wb-filter-input {
  min-width: 0;
  flex: 1;
  height: 26px;
  border-radius: 6px;
  border: 1px solid transparent;
  background: var(--c-fill-faint);
  padding: 0 8px;
  color: var(--c-text);
  font-size: 11.5px;
  outline: none;
  transition: border-color 140ms ease, background-color 140ms ease;
}

.wb-filter-input::placeholder {
  color: var(--c-placeholder);
}

.wb-filter-input:focus {
  border-color: rgb(var(--ac-brand-500) / 0.5);
  background: var(--c-surface-2);
}

.wb-rail-btn {
  display: grid;
  width: 36px;
  height: 34px;
  place-items: center;
  border-radius: 8px;
  color: var(--c-secondary);
  transition: background-color 120ms ease, color 120ms ease;
}

.wb-rail-btn:hover {
  background: var(--c-hover);
  color: var(--c-strong);
}

.wb-rail-btn.is-active {
  background: rgb(var(--ac-brand-500) / 0.14);
  color: rgb(var(--ac-brand-400));
}

.wb-rail-popover {
  min-width: 176px;
}

@supports (position-area: inline-end) {
  [popover].wb-rail-popover {
    inset: auto;
    position-area: inline-end span-block-end;
    margin: 0 0 0 14px;
    position-try-fallbacks: flip-block;
  }
}

.wb-rail-popover__title {
  margin-bottom: 4px;
  border-bottom: 1px solid var(--c-border-soft);
  padding: 4px 8px 6px;
  color: var(--c-muted);
  font-size: 11px;
  font-weight: 600;
}

.wb-rail-popover__item {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 8px;
  border-radius: 6px;
  padding: 6px 8px;
  color: var(--c-text);
  font-size: 12.5px;
  text-align: left;
  transition: background-color 120ms ease, color 120ms ease;
}

.wb-rail-popover__item:hover:not(:disabled) {
  background: var(--c-hover);
  color: var(--c-strong);
}

.wb-rail-popover__item.is-active {
  background: rgb(var(--ac-brand-500) / 0.14);
  color: var(--c-strong);
  font-weight: 500;
}

.wb-resize-handle {
  position: absolute;
  top: 0;
  right: -2px;
  bottom: 0;
  width: 5px;
  cursor: col-resize;
  z-index: 10;
  transition: background-color 140ms ease;
}

.wb-resize-handle:hover {
  background: rgb(var(--ac-brand-500) / 0.38);
}
</style>

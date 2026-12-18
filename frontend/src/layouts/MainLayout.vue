<script setup lang="ts">
import { h, onBeforeUnmount, onMounted } from 'vue'
import { ElNotification } from 'element-plus'

import { subscribeAppUpdateStatus } from '@/api/backend'
import { subscribeCountdownEvents } from '@/api/countdown'
import { subscribeBadgeEarned } from '@/api/game'
import {
  openWorkbenchView,
  subscribeAINewsResetAlert,
  subscribeTrayNavigate,
  subscribeTrayTheme,
} from '@/api/workbench'
import { t } from '@/i18n'
import AppSidebar from '@/components/layout/AppSidebar.vue'
import AppStatusBar from '@/components/layout/AppStatusBar.vue'
import CommandPalette from '@/components/layout/CommandPalette.vue'
import HealthLockOverlay from '@/components/health/HealthLockOverlay.vue'
import PlayerBar from '@/components/PlayerBar.vue'
import TabBar from '@/components/tabs/TabBar.vue'
import ViewContainer from '@/components/baili-work/ViewContainer.vue'
import { useAppStore } from '@/stores/app'
import { useHealthStore } from '@/stores/health'
import { useMusicPlayerStore } from '@/stores/musicPlayer'
import { useNavigationStore } from '@/stores/navigation'
import { useTabsStore } from '@/stores/tabs'
import { useThemeStore, type ThemeMode } from '@/stores/theme'
import { BADGE_CATALOG } from '@/utils/badge-rules'
import { resolveGlobalShortcut } from '@/utils/shortcuts'

/**
 * 精密现代工坊主布局（取消独立 48px 顶部栏）：
 *
 *   ┌───────────┬────────────────────────────────┐
 *   │           │ TabBar（36px 精炼多标签栏）     │
 *   │ Sidebar   ├────────────────────────────────┤
 *   │ 品牌/搜索  │ ViewContainer（LRU KeepAlive） │
 *   │ 分组导航   │                                │
 *   │ 专注/主题  │                                │
 *   ├───────────┴────────────────────────────────┤
 *   │ PlayerBar（48px 稳定紧凑播放器条，v-show）  │
 *   ├────────────────────────────────────────────┤
 *   │ AppStatusBar（26px 精密状态栏）             │
 *   └────────────────────────────────────────────┘
 */
const appStore = useAppStore()
const navStore = useNavigationStore()
const tabsStore = useTabsStore()
const player = useMusicPlayerStore()
const themeStore = useThemeStore()
const healthStore = useHealthStore()

let offResetAlert: (() => void) | null = null
let offCountdownRemind: (() => void) | null = null
let offTrayNavigate: (() => void) | null = null
let offTrayTheme: (() => void) | null = null
let offBadgeEarned: (() => void) | null = null
let offUpdateStatus: (() => void) | null = null

function onKeydown(event: KeyboardEvent): void {
  // 健康休息锁屏期间禁止工作台全局快捷键（Ctrl+K / Ctrl+W / Ctrl+Tab 等）穿透触发
  if (healthStore.activeLock) return
  const action = resolveGlobalShortcut(event)
  if (!action) return
  event.preventDefault()

  switch (action.type) {
    case 'command-palette':
      if (appStore.commandPaletteOpen) appStore.closeCommandPalette()
      else appStore.openCommandPalette()
      break
    case 'close-tab':
      tabsStore.closeActive()
      break
    case 'toggle-sidebar':
      appStore.toggleSidebar()
      break
    case 'open-settings': {
      const node = navStore.findByViewKey('settings')
      if (node) tabsStore.openFromNode(node, navStore.parentOf(node.id)?.label)
      break
    }
    case 'next-tab':
    case 'prev-tab': {
      const list = tabsStore.tabs
      if (list.length <= 1) break
      const cur = Math.max(0, tabsStore.activeIndex)
      const delta = action.type === 'next-tab' ? 1 : -1
      const next = list[(cur + delta + list.length) % list.length]
      if (next) tabsStore.activate(next.key)
      break
    }
    case 'goto-tab': {
      const target = tabsStore.tabs[action.index]
      if (target) tabsStore.activate(target.key)
      break
    }
  }
}

onMounted(() => {
  window.addEventListener('keydown', onKeydown)
  if (navStore.findByViewKey('health-overview')) {
    void healthStore.ensureStarted()
  }
  offResetAlert = subscribeAINewsResetAlert((alert) => {
    ElNotification({
      title: `${alert.providerName} ${alert.displayLabel}`,
      type: 'info',
      duration: 8000,
      message: h('div', { class: 'space-y-1 text-xs' }, [
        h('div', alert.title),
        h(
          'button',
          {
            type: 'button',
            class: 'font-medium text-brand-400 hover:underline',
            onClick: () => openWorkbenchView('ainews-resets'),
          },
          t('layout.openResetsAction'),
        ),
      ]),
    })
  })
  offCountdownRemind = subscribeCountdownEvents({
    onRemind: (ev) => {
      ElNotification({
        title: ev.notifTitle,
        type: 'warning',
        duration: 8000,
        message: h('div', { class: 'space-y-1 text-xs' }, [
          h('div', ev.notifBody),
          h(
            'button',
            {
              type: 'button',
              class: 'font-medium text-brand-400 hover:underline',
              onClick: () => openWorkbenchView('todo-countdown'),
            },
            t('layout.openCountdownAction'),
          ),
        ]),
      })
    },
  })
  offTrayNavigate = subscribeTrayNavigate((viewKey) => {
    openWorkbenchView(viewKey)
  })
  offTrayTheme = subscribeTrayTheme((theme) => {
    if (theme === 'auto' || theme === 'light' || theme === 'dark') {
      themeStore.setMode(theme as ThemeMode)
    }
  })
  offUpdateStatus = subscribeAppUpdateStatus((ev) => {
    if (ev.state !== 'available' || !ev.notify) return
    ElNotification({
      title: t('layout.updateAvailableTitle'),
      type: 'info',
      duration: 8000,
      message: h('div', { class: 'space-y-1 text-xs' }, [
        h('div', ev.message),
        h(
          'button',
          {
            type: 'button',
            class: 'font-medium text-brand-400 hover:underline',
            onClick: () => openWorkbenchView('about'),
          },
          t('layout.openAboutAction'),
        ),
      ]),
    })
  })
  offBadgeEarned = subscribeBadgeEarned((ids) => {
    // 正在修行页浏览时由 TodoGameView 内部提示，避免重复弹窗
    if (tabsStore.activeTab?.viewKey === 'todo-game') return
    const items = ids
      .map((id) => BADGE_CATALOG.find((b) => b.id === id))
      .filter((item): item is (typeof BADGE_CATALOG)[number] => !!item)
    if (items.length === 0) return
    const names = items.map((b) => `「${b.name}」`).join('、')
    const desc =
      items.length === 1
        ? items[0]!.description
        : t('layout.badgeEarnedMulti', { count: items.length })
    ElNotification({
      title: t('layout.badgeEarnedTitle', { names }),
      type: 'success',
      duration: 7000,
      message: h('div', { class: 'space-y-1 text-xs' }, [
        h('div', desc),
        h(
          'button',
          {
            type: 'button',
            class: 'font-medium text-brand-400 hover:underline',
            onClick: () => openWorkbenchView('todo-game'),
          },
          t('layout.openBadgeWall'),
        ),
      ]),
    })
  })
})
onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKeydown)
  offResetAlert?.()
  offResetAlert = null
  offCountdownRemind?.()
  offCountdownRemind = null
  offTrayNavigate?.()
  offTrayNavigate = null
  offTrayTheme?.()
  offTrayTheme = null
  offBadgeEarned?.()
  offBadgeEarned = null
  offUpdateStatus?.()
  offUpdateStatus = null
  healthStore.dispose()
})
</script>

<template>
  <div class="flex h-full w-full flex-col overflow-hidden bg-c-bg">
    <div class="flex min-h-0 flex-1">
      <AppSidebar />

      <section class="flex min-w-0 flex-1 flex-col overflow-hidden">
        <TabBar />
        <ViewContainer />
      </section>
    </div>

    <!-- 全局播放器条只挂载一次：状态栏开关用 v-show 隐藏界面，audio 元素保持挂载不中断播放 -->
    <PlayerBar v-show="player.barVisible" />

    <AppStatusBar />
    <CommandPalette />
    <HealthLockOverlay />
  </div>
</template>

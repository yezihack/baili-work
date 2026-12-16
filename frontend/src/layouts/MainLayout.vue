<script setup lang="ts">
import { h, onBeforeUnmount, onMounted } from 'vue'
import { ElNotification } from 'element-plus'

import { openWorkbenchView, subscribeAINewsResetAlert } from '@/api/workbench'
import AppHeader from '@/components/layout/AppHeader.vue'
import AppSidebar from '@/components/layout/AppSidebar.vue'
import AppStatusBar from '@/components/layout/AppStatusBar.vue'
import CommandPalette from '@/components/layout/CommandPalette.vue'
import PlayerBar from '@/components/PlayerBar.vue'
import TabBar from '@/components/tabs/TabBar.vue'
import ViewContainer from '@/components/baili-work/ViewContainer.vue'
import { useMusicPlayerStore } from '@/stores/musicPlayer'
import { useTabsStore } from '@/stores/tabs'
import { useWorkbenchHandoffStore } from '@/stores/workbenchHandoff'

/**
 * 工作台整体布局：
 *
 *   ┌──────────────────────────────────────────┐
 *   │ AppHeader（顶部栏）                       │
 *   ├──────────┬───────────────────────────────┤
 *   │          │ TabBar（多选项卡）             │
 *   │ Sidebar  ├───────────────────────────────┤
 *   │ 树形导航  │ ViewContainer（内容区）        │
 *   ├──────────┴───────────────────────────────┤
 *   │ PlayerBar（全局播放器条，跨 tab 常驻）     │
 *   ├──────────────────────────────────────────┤
 *   │ AppStatusBar（状态栏，含播放器条显示开关）  │
 *   └──────────────────────────────────────────┘
 */
const tabsStore = useTabsStore()
const player = useMusicPlayerStore()
const handoff = useWorkbenchHandoffStore()

let offResetAlert: (() => void) | null = null

/** 浏览器风格全局快捷键：Ctrl/Cmd + K 命令面板、Ctrl/Cmd + W 关标签、Ctrl/Cmd + 1~9 切标签 */
function onKeydown(event: KeyboardEvent): void {
  const mod = event.ctrlKey || event.metaKey
  if (!mod || event.altKey) return
  const key = event.key.toLowerCase()
  if (key === 'k') {
    event.preventDefault()
    handoff.requestOpenPalette()
    return
  }
  if (key === 'w') {
    event.preventDefault()
    tabsStore.closeActive()
    return
  }
  if (/^[1-9]$/.test(key)) {
    const idx = Number(key) - 1
    const target = tabsStore.tabs[idx]
    if (target) {
      event.preventDefault()
      tabsStore.activate(target.key)
    }
  }
}

onMounted(() => {
  window.addEventListener('keydown', onKeydown)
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
          '前往额度重置页查看',
        ),
      ]),
    })
  })
})
onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKeydown)
  offResetAlert?.()
  offResetAlert = null
})
</script>

<template>
  <div class="flex h-full w-full flex-col overflow-hidden bg-c-bg">
    <AppHeader />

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
  </div>
</template>

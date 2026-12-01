<script setup lang="ts">
import { onBeforeUnmount, onMounted } from 'vue'

import AppHeader from '@/components/layout/AppHeader.vue'
import AppSidebar from '@/components/layout/AppSidebar.vue'
import AppStatusBar from '@/components/layout/AppStatusBar.vue'
import PlayerBar from '@/components/PlayerBar.vue'
import TabBar from '@/components/tabs/TabBar.vue'
import ViewContainer from '@/components/baili-work/ViewContainer.vue'
import { useMusicPlayerStore } from '@/stores/musicPlayer'
import { useTabsStore } from '@/stores/tabs'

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

/** 浏览器风格快捷键：Ctrl/Cmd + W 关闭当前选项卡 */
function onKeydown(event: KeyboardEvent): void {
  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'w') {
    event.preventDefault()
    tabsStore.closeActive()
  }
}

onMounted(() => window.addEventListener('keydown', onKeydown))
onBeforeUnmount(() => window.removeEventListener('keydown', onKeydown))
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
  </div>
</template>

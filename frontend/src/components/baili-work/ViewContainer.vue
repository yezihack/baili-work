<script setup lang="ts">
import { computed } from 'vue'

import { useTabsStore } from '@/stores/tabs'
import { resolveView } from '@/views/registry'
import EmptyWorkspace from '@/views/EmptyWorkspace.vue'

/**
 * 内容区容器。
 *
 * 所有已打开的选项卡对应的视图都会挂载并保留状态（用 v-show 切换可见性），
 * 这与浏览器的选项卡语义一致：切换不丢失页面状态，关闭即销毁。
 * 若后续需要「切换即重新加载」，把 v-show 换成 v-if 即可。
 */
const tabsStore = useTabsStore()
const showEmpty = computed(() => tabsStore.tabs.length === 0)
</script>

<template>
  <div class="wb-app-bg relative min-h-0 flex-1 overflow-hidden">
    <div
      v-for="tab in tabsStore.tabs"
      v-show="tab.key === tabsStore.activeKey"
      :key="tab.key"
      class="h-full w-full overflow-auto"
    >
      <component :is="resolveView(tab.viewKey)" :tab="tab" />
    </div>

    <EmptyWorkspace v-if="showEmpty" />
  </div>
</template>

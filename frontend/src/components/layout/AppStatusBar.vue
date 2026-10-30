<script setup lang="ts">
import { computed } from 'vue'

import { useAppStore } from '@/stores/app'
import { useNavigationStore } from '@/stores/navigation'
import { useTabsStore } from '@/stores/tabs'

const appStore = useAppStore()
const navStore = useNavigationStore()
const tabsStore = useTabsStore()

const activeTitle = computed(() => tabsStore.activeTab?.title ?? '未打开任何页面')
</script>

<template>
  <footer
    class="no-select flex h-6 shrink-0 items-center justify-between border-t border-white/[0.07] bg-shell-900 px-3 text-[11px] text-slate-400"
  >
    <div class="flex items-center gap-3">
      <span class="flex items-center gap-1.5">
        <span
          class="h-1.5 w-1.5 rounded-full"
          :class="appStore.previewMode ? 'bg-brand-400' : 'bg-emerald-500'"
        />
        {{ appStore.previewMode ? '浏览器预览模式' : 'Go 后端已连接' }}
      </span>
      <span class="text-white/10">|</span>
      <span class="truncate">当前视图：{{ activeTitle }}</span>
      <span class="text-white/10">|</span>
      <span>已打开 {{ tabsStore.tabs.length }} 个选项卡</span>
    </div>

    <div class="flex items-center gap-3">
      <span>导航：{{ navStore.groupCount }} 组 / {{ navStore.pageCount }} 页</span>
      <span class="text-white/10">|</span>
      <span>Go {{ appStore.runtime.go }}</span>
      <span class="text-white/10">|</span>
      <span>{{ appStore.runtime.platform }}</span>
      <span class="text-white/10">|</span>
      <span class="font-mono text-slate-300">v{{ appStore.runtime.version }}</span>
    </div>
  </footer>
</template>

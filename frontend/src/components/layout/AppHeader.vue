<script setup lang="ts">
import { Expand, Fold, Monitor } from '@element-plus/icons-vue'
import { computed } from 'vue'

import logoUrl from '@/assets/images/bl-work-mark.svg'
import { useAppStore } from '@/stores/app'
import { useNavigationStore } from '@/stores/navigation'

const appStore = useAppStore()
const navStore = useNavigationStore()

const collapseIcon = computed(() => (appStore.sidebarCollapsed ? Expand : Fold))
</script>

<template>
  <header
    class="no-select flex h-12 shrink-0 items-center justify-between border-b border-white/[0.07] bg-shell-900 px-3"
  >
    <div class="flex min-w-0 items-center gap-2">
      <el-tooltip
        :content="appStore.sidebarCollapsed ? '展开导航' : '收起导航'"
        placement="bottom"
        :show-after="300"
      >
        <button
          type="button"
          class="grid h-8 w-8 place-items-center rounded-md text-slate-300 transition hover:bg-white/10 hover:text-white"
          @click="appStore.toggleSidebar()"
        >
          <el-icon :size="17"><component :is="collapseIcon" /></el-icon>
        </button>
      </el-tooltip>

      <div class="flex items-center gap-2.5 pl-1">
        <div class="relative h-8 w-8 shrink-0">
          <img
            :src="logoUrl"
            alt="BL-Work"
            class="h-8 w-8 rounded-lg ring-1 ring-white/10"
          />
          <span
            class="absolute -bottom-0.5 -right-0.5 h-2 w-2 rounded-full bg-brand-400 ring-2 ring-shell-900"
          />
        </div>
        <div class="flex min-w-0 flex-col leading-tight">
          <span class="truncate text-[13px] font-semibold tracking-wide text-slate-100">
            {{ appStore.appTitle }}
          </span>
          <span class="truncate text-[10px] text-slate-400">Go · Wails v2 · Vue3 工作台</span>
        </div>
      </div>
    </div>

    <div class="flex items-center gap-2.5">
      <span class="hidden items-center gap-1.5 text-[11px] text-slate-400 sm:flex">
        <el-icon><Monitor /></el-icon>
        {{ navStore.groupCount }} 分组 / {{ navStore.pageCount }} 页面
      </span>

      <el-tag v-if="appStore.previewMode" size="small" type="warning" effect="dark" round>
        浏览器预览
      </el-tag>
      <el-tag
        v-else
        size="small"
        effect="dark"
        round
        class="!border-emerald-400/30 !bg-emerald-500/15 !text-emerald-300"
      >
        后端已连接
      </el-tag>

      <span
        class="rounded-md border border-white/10 bg-white/5 px-2 py-1 font-mono text-[11px] text-slate-300"
      >
        v{{ appStore.runtime.version }}
      </span>
    </div>
  </header>
</template>

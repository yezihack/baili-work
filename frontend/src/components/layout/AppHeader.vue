<script setup lang="ts">
import { Expand, Fold, Monitor, Moon, Sunny } from '@element-plus/icons-vue'
import { computed } from 'vue'

import logoUrl from '@/assets/images/bl-work-mark.svg'
import { useAppStore } from '@/stores/app'
import { useNavigationStore } from '@/stores/navigation'
import { useThemeStore, type ThemeMode } from '@/stores/theme'

const appStore = useAppStore()
const navStore = useNavigationStore()
const themeStore = useThemeStore()

const collapseIcon = computed(() => (appStore.sidebarCollapsed ? Expand : Fold))

/** 主题切换三态：暗 / 白 / 随系统 */
const themeOptions: { value: ThemeMode; label: string; icon: string }[] = [
  { value: 'dark', label: '暗色', icon: 'Moon' },
  { value: 'light', label: '白色', icon: 'Sunny' },
  { value: 'system', label: '随系统', icon: 'Monitor' },
]
</script>

<template>
  <header
    class="no-select flex h-12 shrink-0 items-center justify-between border-b border-c-border-soft bg-c-surface px-3"
  >
    <div class="flex min-w-0 items-center gap-2">
      <el-tooltip
        :content="appStore.sidebarCollapsed ? '展开导航' : '收起导航'"
        placement="bottom"
        :show-after="300"
      >
        <button
          type="button"
          class="grid h-8 w-8 place-items-center rounded-md text-c-secondary transition hover:bg-c-fill hover:text-c-strong"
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
            class="h-8 w-8 rounded-lg ring-1 ring-c-border"
          />
          <span
            class="absolute -bottom-0.5 -right-0.5 h-2 w-2 rounded-full bg-brand-400 ring-2 ring-c-border-strong"
          />
        </div>
        <div class="flex min-w-0 flex-col leading-tight">
          <span class="truncate text-[13px] font-semibold tracking-wide text-c-strong">
            {{ appStore.appTitle }}
          </span>
          <span class="truncate text-[10px] text-c-muted">Go · Wails v2 · Vue3 工作台</span>
        </div>
      </div>
    </div>

    <div class="flex items-center gap-2.5">
      <span class="hidden items-center gap-1.5 text-[11px] text-c-muted sm:flex">
        <el-icon><Monitor /></el-icon>
        {{ navStore.groupCount }} 分组 / {{ navStore.pageCount }} 页面
      </span>

      <!-- 主题切换：暗 / 白 / 随系统 -->
      <div
        class="no-select flex items-center rounded-lg border border-c-border-soft bg-c-surface-2 p-0.5"
        role="group"
        aria-label="主题切换"
      >
        <button
          v-for="opt in themeOptions"
          :key="opt.value"
          type="button"
          :title="opt.label"
          :aria-pressed="themeStore.mode === opt.value"
          class="grid h-7 w-7 place-items-center rounded-md transition-colors"
          :class="
            themeStore.mode === opt.value
              ? 'bg-c-fill text-c-strong'
              : 'text-c-muted hover:text-c-strong'
          "
          @click="themeStore.setMode(opt.value, $event)"
        >
          <el-icon :size="15"><component :is="opt.icon" /></el-icon>
        </button>
      </div>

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
        class="rounded-md border border-c-border bg-c-fill-faint px-2 py-1 font-mono text-[11px] text-c-secondary"
      >
        v{{ appStore.runtime.version }}
      </span>
    </div>
  </header>
</template>

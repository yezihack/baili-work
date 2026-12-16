<script setup lang="ts">
import { useAppStore } from '@/stores/app'
import { useNavigationStore } from '@/stores/navigation'
import { useTabsStore } from '@/stores/tabs'

const appStore = useAppStore()
const navStore = useNavigationStore()
const tabsStore = useTabsStore()

function openHome(): void {
  const node = navStore.firstPage
  if (node) tabsStore.openFromNode(node)
}
</script>

<template>
  <div class="grid h-full w-full place-items-center px-8">
    <div class="flex max-w-md flex-col items-center text-center">
      <div
        class="grid h-14 w-14 place-items-center rounded-xl border border-c-border bg-c-surface-2 text-c-placeholder shadow-card"
      >
        <el-icon :size="26"><Files /></el-icon>
      </div>
      <h2 class="mt-4 text-sm font-semibold text-c-strong">暂无打开的页面</h2>
      <p class="mt-2 text-xs leading-relaxed text-c-muted">
        从左侧导航选择页面，或按 <span class="wb-kbd">Ctrl K</span> 呼出全局命令面板快速跳转。
      </p>
      <div class="mt-5 flex items-center gap-2">
        <el-button v-if="navStore.firstPage" type="primary" size="small" @click="openHome">
          打开 {{ navStore.firstPage.label }}
        </el-button>
        <el-button size="small" @click="appStore.openCommandPalette()">
          命令面板
        </el-button>
      </div>
    </div>
  </div>
</template>

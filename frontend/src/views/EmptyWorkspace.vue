<script setup lang="ts">
import { useNavigationStore } from '@/stores/navigation'
import { useTabsStore } from '@/stores/tabs'

/**
 * 内容区空状态：所有选项卡都被关闭时展示。
 */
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
        class="grid h-16 w-16 place-items-center rounded-2xl bg-c-fill-faint text-c-placeholder ring-1 ring-inset ring-c-border"
      >
        <el-icon :size="30"><Files /></el-icon>
      </div>
      <h2 class="mt-4 text-base font-medium text-c-text">暂无打开的页面</h2>
      <p class="mt-2 text-xs leading-relaxed text-c-muted">
        从左侧导航树中选择一个页面即可在右侧打开新的选项卡；<br />
        在选项卡上点击鼠标右键可批量关闭。
      </p>
      <el-button v-if="navStore.firstPage" class="mt-5" type="primary" @click="openHome">
        打开 {{ navStore.firstPage.label }}
      </el-button>
    </div>
  </div>
</template>

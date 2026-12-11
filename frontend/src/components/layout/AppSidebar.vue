<script setup lang="ts">
import { Search } from '@element-plus/icons-vue'
import { computed, ref, watch } from 'vue'

import NavTree from '@/components/nav/NavTree.vue'
import TodoFocusCard from '@/components/todo/TodoFocusCard.vue'
import { useAppStore } from '@/stores/app'
import { useNavigationStore } from '@/stores/navigation'
import { useTabsStore } from '@/stores/tabs'
import type { MenuNode } from '@/types/baili-work'

const appStore = useAppStore()
const navStore = useNavigationStore()
const tabsStore = useTabsStore()
const navTreeRef = ref<InstanceType<typeof NavTree>>()

const widthStyle = computed(() => ({
  width: appStore.sidebarCollapsed ? '56px' : `${appStore.preferences.sidebarWidth}px`,
}))

function onSelect(node: MenuNode): void {
  const parent = navStore.parentOf(node.id)
  tabsStore.openFromNode(node, parent?.label)
}

/** 侧栏折叠时只显示图标：分组跳到其首个页面，根级页面则直接打开自身 */
function selectCollapsed(node: MenuNode): void {
  if (node.kind === 'page') {
    onSelect(node)
    return
  }
  if (node.children?.[0]) onSelect(node.children[0])
}

// 选项卡切换时，同步左侧导航的高亮节点
watch(
  () => tabsStore.activeKey,
  (viewKey) => {
    if (viewKey) navStore.setCurrentByViewKey(viewKey)
  },
)
</script>

<template>
  <aside
    class="no-select flex shrink-0 flex-col border-r border-c-border-soft bg-c-surface transition-[width] duration-200"
    :style="widthStyle"
  >
    <!-- 搜索 + 一键收起 -->
    <div v-if="!appStore.sidebarCollapsed" class="flex shrink-0 items-center gap-1.5 px-3 pb-2 pt-3">
      <el-input
        v-model="navStore.keyword"
        size="small"
        placeholder="搜索功能"
        clearable
        class="wb-nav-search min-w-0 flex-1"
      >
        <template #prefix>
          <el-icon><Search /></el-icon>
        </template>
      </el-input>
      <el-tooltip content="收起全部菜单" placement="bottom" :show-after="200">
        <button
          type="button"
          aria-label="收起全部菜单"
          class="grid h-8 w-8 shrink-0 place-items-center rounded-md text-c-secondary transition hover:bg-c-fill hover:text-c-strong"
          @click="navTreeRef?.collapseAll()"
        >
          <!-- 圆角方框 + 中间减号 + 右下层叠描边（对齐设计稿） -->
          <svg viewBox="0 0 24 24" class="h-[17px] w-[17px]" fill="none" aria-hidden="true">
            <rect x="6.5" y="3.5" width="13" height="13" rx="3" stroke="currentColor" stroke-width="1.8" />
            <rect x="4.5" y="7.5" width="13" height="13" rx="3" stroke="currentColor" stroke-width="1.8" />
            <line x1="8" y1="14" x2="14" y2="14" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" />
          </svg>
        </button>
      </el-tooltip>
    </div>
    <div v-else class="shrink-0 pt-3" />

    <!-- 导航树 -->
    <div class="wb-sidebar min-h-0 flex-1 overflow-y-auto overflow-x-hidden pb-3">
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
      <div v-else class="flex flex-col items-center gap-1 pt-1">
        <el-tooltip
          v-for="node in navStore.tree"
          :key="node.id"
          :content="node.label"
          placement="right"
          :show-after="200"
        >
          <button
            type="button"
            class="grid h-9 w-9 place-items-center rounded-md text-c-secondary transition hover:bg-c-fill hover:text-c-strong"
            @click="selectCollapsed(node)"
          >
            <el-icon :size="17"><component :is="node.icon || 'Grid'" /></el-icon>
          </button>
        </el-tooltip>
      </div>
    </div>

    <!-- TODO 进行中卡片：常驻在导航树下方，切页也能看见倒计时（同时也是到点弹窗的宿主） -->
    <TodoFocusCard v-show="!appStore.sidebarCollapsed" />

    <div
      v-if="!appStore.sidebarCollapsed"
      class="shrink-0 border-t border-c-border-soft px-3 py-2 text-[10px] leading-relaxed text-c-placeholder"
    >
      右键选项卡可批量关闭 · Ctrl+W 关闭当前
    </div>
  </aside>
</template>

<style scoped>
/* Element Plus 组件内部样式：Tailwind 无法直接作用到子元素，此处用 :deep 覆盖 */

:deep(.wb-nav-search .el-input__wrapper) {
  background-color: rgba(255, 255, 255, 0.04);
  box-shadow: none;
  border: 1px solid var(--c-border-soft);
}

:deep(.wb-nav-search .el-input__wrapper:hover),
:deep(.wb-nav-search .el-input__wrapper.is-focus) {
  border-color: rgb(var(--ac-brand-500) / 0.5);
}

:deep(.wb-nav-search .el-input__inner) {
  color: var(--c-text-secondary);
}

:deep(.wb-nav-search .el-input__prefix),
:deep(.wb-nav-search .el-input__suffix) {
  color: var(--c-placeholder);
}

:deep(.el-tree) {
  background: transparent;
  color: var(--c-text-secondary);
  --el-tree-node-hover-bg-color: var(--c-hover);
}

:deep(.el-tree-node__content) {
  height: 34px;
  margin: 1px 6px;
  border-radius: 6px;
  padding-right: 8px;
}

:deep(.el-tree-node__expand-icon) {
  color: var(--c-placeholder);
}

:deep(.el-tree-node__expand-icon.is-leaf) {
  color: transparent;
}

:deep(.el-tree-node.is-current > .el-tree-node__content) {
  background: rgb(var(--ac-brand-500) / 0.14);
  color: var(--c-strong);
  box-shadow: inset 2px 0 0 0 rgb(var(--ac-brand-500));
}

:deep(.el-tree-node:focus > .el-tree-node__content) {
  background: rgba(255, 255, 255, 0.05);
}

:deep(.el-tree-node.is-current:focus > .el-tree-node__content) {
  background: rgba(245, 165, 36, 0.18);
}
</style>

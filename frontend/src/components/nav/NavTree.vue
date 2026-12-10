<script setup lang="ts">
import { ElTree } from 'element-plus'
import { computed, ref, watch } from 'vue'

import type { MenuNode } from '@/types/baili-work'

/**
 * 左侧树形导航。
 * 最多两级：一级为分组（仅展开/收起），二级为页面（点击打开选项卡）。
 */
const props = defineProps<{
  nodes: MenuNode[]
  keyword: string
  currentId: string
  expandedKeys: string[]
}>()

const emit = defineEmits<{
  (e: 'select', node: MenuNode): void
  (e: 'expand', id: string): void
  (e: 'collapse', id: string): void
}>()

type TreeInstance = InstanceType<typeof ElTree>
const treeRef = ref<TreeInstance>()

const treeProps = { label: 'label', children: 'children' } as const

/** 初始展开的分组（组件重新挂载时由 store 恢复） */
const defaultExpandedKeys = computed(() => props.expandedKeys)

watch(
  () => props.keyword,
  (value) => {
    treeRef.value?.filter(value)
  },
)

watch(
  () => props.currentId,
  (id) => {
    if (!treeRef.value) return
    treeRef.value.setCurrentKey(id || null)
    if (id) {
      // 当前节点若在折叠的分组内，自动展开其父级
      const node = treeRef.value.getNode(id)
      if (node?.parent && !node.parent.expanded) {
        node.parent.expand()
      }
    }
  },
  { immediate: true },
)

/** 搜索过滤：命中自身或任意子节点即保留 */
function filterNode(value: string, data: unknown): boolean {
  if (!value) return true
  const kw = value.trim().toLowerCase()
  if (!kw) return true
  const node = data as MenuNode
  if (node.label?.toLowerCase().includes(kw)) return true
  return (node.children ?? []).some((child) => child.label.toLowerCase().includes(kw))
}

interface TreeNodeCtx {
  expanded: boolean
  expand: (cb?: () => void) => void
  collapse: () => void
}

function handleNodeClick(data: MenuNode, node: TreeNodeCtx): void {
  if (data.disabled) return
  if (data.kind === 'group') {
    if (node.expanded) {
      node.collapse()
    } else {
      node.expand()
    }
    return
  }
  emit('select', data)
}

/**
 * 全部展开 / 全部收起。
 * 必须操作已挂载的树实例：default-expanded-keys 只在挂载时生效，
 * 直接改 store 的 expandedKeys 不会实时影响当前树。
 * expand()/collapse() 会触发 node-expand/node-collapse，由父组件同步回 store。
 */
function setAllExpanded(expanded: boolean): void {
  const tree = treeRef.value
  if (!tree) return
  const walk = (nodes: MenuNode[]): void => {
    nodes.forEach((node) => {
      if (!node.children?.length) return
      const ctx = tree.getNode(node.id)
      if (ctx) {
        if (expanded) ctx.expand()
        else ctx.collapse()
      }
      walk(node.children)
    })
  }
  walk(props.nodes)
}

function expandAll(): void {
  setAllExpanded(true)
}

function collapseAll(): void {
  setAllExpanded(false)
}

defineExpose({ expandAll, collapseAll })
</script>

<template>
  <el-tree
    ref="treeRef"
    class="wb-nav-tree"
    :data="nodes"
    node-key="id"
    :props="treeProps"
    :default-expanded-keys="defaultExpandedKeys"
    :expand-on-click-node="false"
    :filter-node-method="filterNode"
    highlight-current
    empty-text="暂无导航项"
    @node-click="handleNodeClick"
    @node-expand="(data: MenuNode) => emit('expand', data.id)"
    @node-collapse="(data: MenuNode) => emit('collapse', data.id)"
  >
    <template #default="{ data }">
      <div class="flex min-w-0 flex-1 items-center gap-2 pr-1">
        <el-icon :size="15" class="shrink-0 opacity-90">
          <component :is="data.icon || (data.kind === 'group' ? 'Folder' : 'Document')" />
        </el-icon>
        <span class="min-w-0 flex-1 truncate text-[13px]">{{ data.label }}</span>
        <span
          v-if="data.badge"
          class="shrink-0 rounded bg-brand-500/20 px-1.5 py-0.5 text-[10px] leading-none text-brand-200"
        >
          {{ data.badge }}
        </span>
        <span
          v-if="data.kind === 'page'"
          class="h-1.5 w-1.5 shrink-0 rounded-full bg-c-fill"
        />
      </div>
    </template>
  </el-tree>
</template>

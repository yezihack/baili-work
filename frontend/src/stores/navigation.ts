import { defineStore } from 'pinia'
import { computed, ref } from 'vue'

import type { MenuNode } from '@/types/baili-work'

/**
 * 导航树状态：树数据、展开项、当前高亮项、搜索关键字。
 */
export const useNavigationStore = defineStore('navigation', () => {
  const tree = ref<MenuNode[]>([])
  const keyword = ref('')
  const currentId = ref('')
  const expandedKeys = ref<string[]>([])

  /** 扁平索引，便于按 id / viewKey 快速查找 */
  const flatNodes = computed<MenuNode[]>(() => {
    const out: MenuNode[] = []
    const walk = (nodes: MenuNode[]): void => {
      nodes.forEach((node) => {
        out.push(node)
        if (node.children?.length) walk(node.children)
      })
    }
    walk(tree.value)
    return out
  })

  const groupCount = computed(() => tree.value.filter((n) => n.kind === 'group').length)
  const pageCount = computed(() => flatNodes.value.filter((n) => n.kind === 'page').length)

  /** 首个页面（含根级页面），作为默认首页兜底 */
  const firstPage = computed<MenuNode | undefined>(() => flatNodes.value.find((n) => n.kind === 'page'))

  function setTree(nodes: MenuNode[]): void {
    tree.value = nodes
    // 默认展开全部分组
    expandedKeys.value = nodes.filter((n) => n.kind === 'group').map((n) => n.id)
  }

  function findById(id: string): MenuNode | undefined {
    return flatNodes.value.find((n) => n.id === id)
  }

  function findByViewKey(viewKey: string): MenuNode | undefined {
    return flatNodes.value.find((n) => n.viewKey === viewKey)
  }

  /** 返回节点的父分组 */
  function parentOf(id: string): MenuNode | undefined {
    return tree.value.find((group) => group.children?.some((child) => child.id === id))
  }

  /** 设置当前高亮节点，并确保其父分组展开 */
  function setCurrentByViewKey(viewKey: string): void {
    const node = findByViewKey(viewKey)
    if (!node) {
      currentId.value = ''
      return
    }
    currentId.value = node.id
    const parent = parentOf(node.id)
    if (parent && !expandedKeys.value.includes(parent.id)) {
      expandedKeys.value = [...expandedKeys.value, parent.id]
    }
  }

  function toggleExpanded(id: string): void {
    expandedKeys.value = expandedKeys.value.includes(id)
      ? expandedKeys.value.filter((k) => k !== id)
      : [...expandedKeys.value, id]
  }

  /** 由树组件同步展开态（侧边栏收起后重新挂载时用于恢复状态） */
  function setExpanded(id: string, expanded: boolean): void {
    const has = expandedKeys.value.includes(id)
    if (expanded && !has) {
      expandedKeys.value = [...expandedKeys.value, id]
    } else if (!expanded && has) {
      expandedKeys.value = expandedKeys.value.filter((k) => k !== id)
    }
  }

  return {
    tree,
    keyword,
    currentId,
    expandedKeys,
    flatNodes,
    groupCount,
    pageCount,
    firstPage,
    setTree,
    findById,
    findByViewKey,
    parentOf,
    setCurrentByViewKey,
    toggleExpanded,
    setExpanded,
  }
})

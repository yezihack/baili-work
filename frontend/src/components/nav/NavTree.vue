<script setup lang="ts">
import { ArrowDown } from '@element-plus/icons-vue'
import { computed, ref } from 'vue'

import { useI18n } from '@/i18n'
import type { MenuNode } from '@/types/baili-work'
import { aliasesForView } from '@/utils/command-palette'

/**
 * 轻量自研语义化导航（替代 Element Plus el-tree）：
 * 零多余 DOM 嵌套，支持键盘上下导航、分组折叠/展开、2px 琥珀左指示条与搜索过滤。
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

const { t, translateNavLabel, translateNavDescription } = useI18n()
const listRef = ref<HTMLElement | null>(null)

const normalizedKeyword = computed(() => props.keyword.trim().toLowerCase())

function matchesNode(node: MenuNode, kw: string): boolean {
  const translated = translateNavLabel(node).toLowerCase()
  const raw = node.label.toLowerCase()
  const vk = (node.viewKey ?? '').toLowerCase()
  const aliases = node.viewKey ? aliasesForView(node.viewKey).toLowerCase() : ''
  return translated.includes(kw) || raw.includes(kw) || vk.includes(kw) || aliases.includes(kw)
}

const visibleNodes = computed<MenuNode[]>(() => {
  const kw = normalizedKeyword.value
  if (!kw) return props.nodes
  const out: MenuNode[] = []
  for (const node of props.nodes) {
    if (node.kind === 'page') {
      if (matchesNode(node, kw)) {
        out.push(node)
      }
      continue
    }
    const groupHit = matchesNode(node, kw)
    const matchedChildren = (node.children ?? []).filter((c) => groupHit || matchesNode(c, kw))
    if (matchedChildren.length > 0) {
      out.push({ ...node, children: matchedChildren })
    }
  }
  return out
})

function isExpanded(id: string): boolean {
  if (normalizedKeyword.value) return true
  return props.expandedKeys.includes(id)
}

function toggleGroup(node: MenuNode): void {
  if (isExpanded(node.id)) {
    emit('collapse', node.id)
  } else {
    emit('expand', node.id)
  }
}

function onSelect(node: MenuNode): void {
  if (node.disabled) return
  emit('select', node)
}

function collapseAll(): void {
  for (const node of props.nodes) {
    if (node.kind === 'group') {
      emit('collapse', node.id)
    }
  }
}

function onListKeydown(event: KeyboardEvent): void {
  if (event.key !== 'ArrowDown' && event.key !== 'ArrowUp') return
  const root = listRef.value
  if (!root) return
  const buttons = Array.from(root.querySelectorAll<HTMLButtonElement>('button[data-nav-btn="true"]:not(:disabled)'))
  if (buttons.length === 0) return
  const idx = buttons.indexOf(document.activeElement as HTMLButtonElement)
  if (idx < 0) return
  event.preventDefault()
  const nextIdx =
    event.key === 'ArrowDown'
      ? (idx + 1) % buttons.length
      : (idx - 1 + buttons.length) % buttons.length
  buttons[nextIdx]?.focus()
}

defineExpose({ collapseAll })
</script>

<template>
  <nav
    ref="listRef"
    :aria-label="t('nav.aria')"
    class="flex flex-col gap-0.5 px-2 py-1"
    @keydown="onListKeydown"
  >
    <template v-for="node in visibleNodes" :key="node.id">
      <!-- 根级直达页面（如仪表盘） -->
      <button
        v-if="node.kind === 'page'"
        type="button"
        data-nav-btn="true"
        class="wb-nav-item"
        :class="{ 'is-active': currentId === node.id }"
        :aria-current="currentId === node.id ? 'page' : undefined"
        :title="translateNavDescription(node) || translateNavLabel(node)"
        @click="onSelect(node)"
      >
        <el-icon :size="14" class="wb-nav-icon">
          <component :is="node.icon || 'Document'" />
        </el-icon>
        <span class="min-w-0 flex-1 truncate">{{ translateNavLabel(node) }}</span>
        <span v-if="node.badge" class="wb-nav-badge">{{ node.badge }}</span>
      </button>

      <!-- 二级分组 -->
      <div v-else class="wb-nav-group">
        <button
          type="button"
          data-nav-btn="true"
          class="wb-nav-group-head"
          :aria-expanded="isExpanded(node.id)"
          :title="node.description || node.label"
          @click="toggleGroup(node)"
        >
          <el-icon :size="13" class="shrink-0 opacity-75">
            <component :is="node.icon || 'Folder'" />
          </el-icon>
          <span class="min-w-0 flex-1 truncate text-left">{{ translateNavLabel(node) }}</span>
          <span class="wb-fold-chev" :class="{ 'is-folded': !isExpanded(node.id) }">
            <el-icon :size="11"><ArrowDown /></el-icon>
          </span>
        </button>

        <div v-show="isExpanded(node.id)" class="wb-nav-children">
          <button
            v-for="child in node.children ?? []"
            :key="child.id"
            type="button"
            data-nav-btn="true"
            class="wb-nav-item wb-nav-item--child"
            :class="{ 'is-active': currentId === child.id }"
            :aria-current="currentId === child.id ? 'page' : undefined"
            :disabled="child.disabled"
            :title="translateNavDescription(child) || translateNavLabel(child)"
            @click="onSelect(child)"
          >
            <el-icon :size="13.5" class="wb-nav-icon">
              <component :is="child.icon || 'Document'" />
            </el-icon>
            <span class="min-w-0 flex-1 truncate">{{ translateNavLabel(child) }}</span>
            <span v-if="child.badge" class="wb-nav-badge">{{ child.badge }}</span>
          </button>
        </div>
      </div>
    </template>

    <div
      v-if="visibleNodes.length === 0"
      class="px-3 py-6 text-center text-[11.5px] text-c-placeholder"
    >
      {{ t('nav.noMatch') }}
    </div>
  </nav>
</template>

<style scoped>
.wb-nav-group {
  margin-top: 4px;
}

.wb-nav-group-head {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 7px;
  border-radius: 6px;
  padding: 5px 8px;
  color: var(--c-muted);
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.02em;
  transition: background-color 120ms ease, color 120ms ease;
}

.wb-nav-group-head:hover {
  background: var(--c-hover);
  color: var(--c-secondary);
}

.wb-nav-group-head:focus-visible,
.wb-nav-item:focus-visible {
  outline: 2px solid rgb(var(--ac-brand-500));
  outline-offset: -2px;
}

.wb-nav-children {
  display: flex;
  flex-direction: column;
  gap: 1px;
  margin-top: 2px;
}

.wb-nav-item {
  position: relative;
  display: flex;
  width: 100%;
  align-items: center;
  gap: 8px;
  height: 30px;
  border-radius: 6px;
  padding: 0 9px;
  color: var(--c-secondary);
  font-size: 12.5px;
  text-align: left;
  transition: background-color 120ms ease, color 120ms ease;
}

.wb-nav-item--child {
  padding-left: 20px;
}

.wb-nav-item:hover:not(:disabled) {
  background: var(--c-hover);
  color: var(--c-strong);
}

.wb-nav-item:disabled {
  opacity: 0.42;
  cursor: not-allowed;
}

.wb-nav-item.is-active {
  background: rgb(var(--ac-brand-500) / 0.12);
  color: var(--c-strong);
  font-weight: 500;
}

.wb-nav-item.is-active::before {
  content: '';
  position: absolute;
  left: 0;
  top: 6px;
  bottom: 6px;
  width: 2px;
  border-radius: 9999px;
  background: rgb(var(--ac-brand-500));
}

.wb-nav-icon {
  flex-shrink: 0;
  color: var(--c-muted);
}

.wb-nav-item.is-active .wb-nav-icon {
  color: rgb(var(--ac-brand-400));
}

.wb-nav-badge {
  flex-shrink: 0;
  border-radius: 4px;
  background: rgb(var(--ac-brand-500) / 0.16);
  padding: 1px 5px;
  color: rgb(var(--ac-brand-300));
  font-size: 10px;
  font-weight: 600;
  line-height: 1.2;
}
</style>

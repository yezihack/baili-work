<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'

import type { ContextMenuItem } from '@/types/contextMenu'

/**
 * 通用右键菜单。
 * 通过 Teleport 挂载到 body 并使用 fixed 定位，避免被父级 overflow 裁剪。
 */
const props = defineProps<{
  visible: boolean
  x: number
  y: number
  items: ContextMenuItem[]
}>()

const emit = defineEmits<{
  (e: 'select', key: string): void
  (e: 'close'): void
}>()

const menuRef = ref<HTMLElement | null>(null)
const position = ref({ left: 0, top: 0 })

const style = computed(() => ({
  left: `${position.value.left}px`,
  top: `${position.value.top}px`,
}))

watch(
  () => props.visible,
  async (visible) => {
    if (!visible) return
    // 先以原始坐标渲染，再根据菜单实际尺寸做边界收敛
    position.value = { left: props.x, top: props.y }
    await nextTick()
    position.value = clampToViewport(props.x, props.y)
  },
)

function clampToViewport(x: number, y: number): { left: number; top: number } {
  const el = menuRef.value
  const margin = 8
  if (!el) return { left: x, top: y }

  const { width, height } = el.getBoundingClientRect()
  const maxLeft = window.innerWidth - width - margin
  const maxTop = window.innerHeight - height - margin
  return {
    left: Math.max(margin, Math.min(x, maxLeft)),
    top: Math.max(margin, Math.min(y, maxTop)),
  }
}

function onItemClick(item: ContextMenuItem): void {
  if (item.disabled) return
  emit('select', item.key)
}

function onItemContextMenu(event: MouseEvent): void {
  // 阻止在菜单内部再次触发右键导致菜单错位
  event.preventDefault()
  event.stopPropagation()
}

function onKeydown(event: KeyboardEvent): void {
  if (event.key === 'Escape') {
    event.preventDefault()
    emit('close')
  }
}

// 菜单打开期间监听 Esc 关闭；同时阻止页面滚动
watch(
  () => props.visible,
  (visible) => {
    if (visible) {
      window.addEventListener('keydown', onKeydown, true)
      window.addEventListener('wheel', emitClose, { passive: true })
      window.addEventListener('resize', emitClose)
    } else {
      window.removeEventListener('keydown', onKeydown, true)
      window.removeEventListener('wheel', emitClose)
      window.removeEventListener('resize', emitClose)
    }
  },
)

function emitClose(): void {
  emit('close')
}

onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKeydown, true)
  window.removeEventListener('wheel', emitClose)
  window.removeEventListener('resize', emitClose)
})
</script>

<template>
  <Teleport to="body">
    <div v-if="visible" class="wb-context-menu-layer" @mousedown.self="emit('close')">
      <div
        ref="menuRef"
        class="wb-context-menu"
        :style="style"
        @contextmenu="onItemContextMenu"
      >
        <template v-for="item in items" :key="item.key">
          <div v-if="item.divided" class="wb-context-menu__divider" />
          <button
            type="button"
            class="wb-context-menu__item"
            :class="{
              'is-disabled': item.disabled,
              'is-danger': item.danger,
            }"
            :disabled="item.disabled"
            @click="onItemClick(item)"
          >
            <el-icon v-if="item.icon" :size="14" class="wb-context-menu__icon">
              <component :is="item.icon" />
            </el-icon>
            <span v-else class="wb-context-menu__icon" />
            <span class="wb-context-menu__label">{{ item.label }}</span>
            <span v-if="item.shortcut" class="wb-context-menu__shortcut">{{ item.shortcut }}</span>
          </button>
        </template>
      </div>
    </div>
  </Teleport>
</template>

<style scoped>
.wb-context-menu-layer {
  position: fixed;
  inset: 0;
  z-index: 3000;
}

.wb-context-menu {
  position: fixed;
  min-width: 176px;
  padding: 5px;
  border-radius: 10px;
  border: 1px solid rgba(255, 255, 255, 0.1);
  background: rgba(22, 30, 43, 0.97);
  backdrop-filter: blur(12px);
  box-shadow:
    0 18px 44px -12px rgba(0, 0, 0, 0.7),
    0 2px 10px -2px rgba(0, 0, 0, 0.5);
}

.wb-context-menu__item {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 8px;
  padding: 6px 8px;
  border-radius: 6px;
  font-size: 13px;
  line-height: 1.4;
  color: var(--c-text);
  text-align: left;
  transition: background-color 0.12s ease;
}

.wb-context-menu__item:hover:not(.is-disabled) {
  background: var(--c-hover);
}

.wb-context-menu__item.is-disabled {
  color: var(--c-placeholder);
  cursor: not-allowed;
}

.wb-context-menu__item.is-danger:not(.is-disabled) {
  color: var(--c-danger);
}

.wb-context-menu__item.is-danger:hover:not(.is-disabled) {
  background: rgb(var(--ac-rose-500) / 0.12);
}

.wb-context-menu__icon {
  display: inline-flex;
  width: 14px;
  flex: 0 0 14px;
  color: var(--c-muted);
}

.wb-context-menu__item.is-danger .wb-context-menu__icon {
  color: inherit;
}

.wb-context-menu__label {
  flex: 1 1 auto;
}

.wb-context-menu__shortcut {
  flex: 0 0 auto;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 11px;
  color: var(--c-muted);
}

.wb-context-menu__divider {
  height: 1px;
  margin: 4px 6px;
  background: var(--c-border-soft);
}
</style>

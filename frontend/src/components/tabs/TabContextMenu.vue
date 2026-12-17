<script setup lang="ts">
import { nextTick, ref, watch } from 'vue'

import { useI18n } from '@/i18n'
import type { ContextMenuItem } from '@/types/contextMenu'

const { t } = useI18n()

/**
 * 原生 Popover API 右键菜单（遵循 Modern Web Guidance `context-menu`）：
 * 利用 Top Layer 自动获得点击外部关闭（light-dismiss）与 Esc 退出能力，免去手动遮罩层。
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
const pos = ref({ left: 0, top: 0 })

function clampToViewport(x: number, y: number): { left: number; top: number } {
  const el = menuRef.value
  const margin = 8
  if (!el) return { left: x, top: y }
  const { width, height } = el.getBoundingClientRect()
  return {
    left: Math.max(margin, Math.min(x, window.innerWidth - width - margin)),
    top: Math.max(margin, Math.min(y, window.innerHeight - height - margin)),
  }
}

watch(
  () => [props.visible, props.x, props.y] as const,
  async ([visible, x, y]) => {
    const el = menuRef.value
    if (!el) return
    if (!visible) {
      try {
        if (el.matches(':popover-open')) el.hidePopover()
      } catch {
        /* ignore */
      }
      return
    }
    pos.value = { left: x, top: y }
    try {
      if (!el.matches(':popover-open')) el.showPopover()
    } catch {
      /* ignore */
    }
    await nextTick()
    pos.value = clampToViewport(x, y)
  },
)

function onToggle(event: Event): void {
  const e = event as ToggleEvent
  if (e.newState === 'closed' && props.visible) {
    emit('close')
  }
}

function onItemClick(item: ContextMenuItem): void {
  if (item.disabled) return
  emit('select', item.key)
}
</script>

<template>
  <div
    ref="menuRef"
    popover="auto"
    class="wb-native-popover wb-ctx-menu"
    role="menu"
    :aria-label="t('tabs.contextAria')"
    :style="{ left: `${pos.left}px`, top: `${pos.top}px` }"
    @toggle="onToggle"
    @contextmenu.prevent.stop
  >
    <template v-for="item in items" :key="item.key">
      <div v-if="item.divided" class="wb-ctx-divider" />
      <button
        type="button"
        role="menuitem"
        class="wb-ctx-item"
        :class="{ 'is-disabled': item.disabled, 'is-danger': item.danger }"
        :disabled="item.disabled"
        @click="onItemClick(item)"
      >
        <el-icon v-if="item.icon" :size="13.5" class="wb-ctx-icon">
          <component :is="item.icon" />
        </el-icon>
        <span v-else class="wb-ctx-icon" />
        <span class="flex-1 truncate">{{ item.label }}</span>
        <span v-if="item.shortcut" class="wb-kbd">{{ item.shortcut }}</span>
      </button>
    </template>
  </div>
</template>

<style scoped>
.wb-ctx-menu {
  position: fixed;
  inset: auto;
  min-width: 184px;
}

.wb-ctx-item {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 8px;
  border-radius: 6px;
  padding: 6px 8px;
  color: var(--c-text);
  font-size: 12.5px;
  text-align: left;
  transition: background-color 110ms ease;
}

.wb-ctx-item:hover:not(.is-disabled) {
  background: var(--c-hover);
  color: var(--c-strong);
}

.wb-ctx-item.is-disabled {
  color: var(--c-placeholder);
  cursor: not-allowed;
}

.wb-ctx-item.is-danger:not(.is-disabled) {
  color: var(--c-danger);
}

.wb-ctx-icon {
  display: inline-flex;
  width: 14px;
  flex: 0 0 14px;
  color: var(--c-muted);
}

.wb-ctx-divider {
  height: 1px;
  margin: 4px 6px;
  background: var(--c-border-soft);
}
</style>

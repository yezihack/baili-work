<script setup lang="ts">
import { Close, Lock } from '@element-plus/icons-vue'

import { useI18n } from '@/i18n'
import type { TabItem } from '@/types/tab'

const { t, translateViewTitle, translateViewDescription } = useI18n()

const props = defineProps<{
  tab: TabItem
  active: boolean
  dragging: boolean
  dragOver: boolean
}>()

const emit = defineEmits<{
  (e: 'activate', key: string): void
  (e: 'close', key: string): void
  (e: 'menu', payload: { key: string; x: number; y: number }): void
  (e: 'dragstart', key: string): void
  (e: 'dragover', key: string): void
  (e: 'drop', key: string): void
  (e: 'dragend'): void
}>()

function onContextMenu(event: MouseEvent): void {
  event.preventDefault()
  event.stopPropagation()
  emit('menu', { key: props.tab.key, x: event.clientX, y: event.clientY })
}

function onMouseDown(event: MouseEvent): void {
  if (event.button === 1) {
    event.preventDefault()
    emit('close', props.tab.key)
  }
}

function onClose(event: MouseEvent): void {
  event.stopPropagation()
  emit('close', props.tab.key)
}
</script>

<template>
  <div
    class="wb-tab"
    :class="{
      'is-active': active,
      'is-pinned': tab.pinned,
      'is-dragging': dragging,
      'is-drag-over': dragOver,
    }"
    :title="translateViewDescription(tab.viewKey, tab.description) || translateViewTitle(tab.viewKey, tab.title)"
    :draggable="!tab.pinned"
    @click="emit('activate', tab.key)"
    @contextmenu="onContextMenu"
    @mousedown="onMouseDown"
    @dragstart="emit('dragstart', tab.key)"
    @dragover.prevent="emit('dragover', tab.key)"
    @drop.prevent="emit('drop', tab.key)"
    @dragend="emit('dragend')"
  >
    <el-icon v-if="tab.icon" :size="13" class="wb-tab__icon">
      <component :is="tab.icon" />
    </el-icon>

    <span class="wb-tab__title">{{ translateViewTitle(tab.viewKey, tab.title) }}</span>

    <el-icon v-if="tab.pinned" :size="11" class="wb-tab__pin">
      <Lock />
    </el-icon>

    <button
      v-else
      type="button"
      class="wb-tab__close"
      :class="{ 'is-visible': active }"
      :title="t('tabs.closeTip')"
      :aria-label="t('tabs.closeAria')"
      @click="onClose"
      @mousedown.stop
    >
      <el-icon :size="11"><Close /></el-icon>
    </button>
  </div>
</template>

<style scoped>
.wb-tab {
  position: relative;
  display: inline-flex;
  height: 100%;
  max-width: 210px;
  min-width: 92px;
  flex: 0 0 auto;
  align-items: center;
  gap: 6px;
  padding: 0 8px 0 11px;
  border-right: 1px solid var(--c-border-soft);
  background: transparent;
  color: var(--c-muted);
  font-size: 12px;
  cursor: default;
  transition: background-color 120ms ease, color 120ms ease;
}

.wb-tab:hover {
  background: var(--c-hover);
  color: var(--c-text);
}

.wb-tab.is-active {
  background: var(--c-bg);
  color: var(--c-strong);
  font-weight: 500;
}

.wb-tab.is-active::after {
  content: '';
  position: absolute;
  left: 0;
  right: 0;
  top: 0;
  height: 2px;
  background: rgb(var(--ac-brand-500));
}

.wb-tab.is-dragging {
  opacity: 0.4;
}

.wb-tab.is-drag-over {
  box-shadow: inset 2px 0 0 0 rgb(var(--ac-brand-500));
}

.wb-tab__icon {
  flex: 0 0 auto;
  color: var(--c-placeholder);
}

.wb-tab.is-active .wb-tab__icon {
  color: rgb(var(--ac-brand-400));
}

.wb-tab__title {
  min-width: 0;
  flex: 1 1 auto;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.wb-tab__pin {
  flex: 0 0 auto;
  color: var(--c-placeholder);
  opacity: 0.7;
}

.wb-tab__close {
  display: grid;
  height: 16px;
  width: 16px;
  flex: 0 0 16px;
  place-items: center;
  border-radius: 4px;
  color: var(--c-placeholder);
  opacity: 0;
  transition: opacity 120ms ease, background-color 120ms ease, color 120ms ease;
}

.wb-tab:hover .wb-tab__close,
.wb-tab__close.is-visible {
  opacity: 1;
}

.wb-tab__close:hover {
  background: var(--c-fill);
  color: var(--c-danger);
}
</style>

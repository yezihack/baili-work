<script setup lang="ts">
import { Close, Lock } from '@element-plus/icons-vue'

import type { TabItem } from '@/types/tab'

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

/** 鼠标中键关闭，与浏览器一致 */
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
    :title="tab.description || tab.title"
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

    <span class="wb-tab__title">{{ tab.title }}</span>

    <el-icon v-if="tab.pinned" :size="12" class="wb-tab__pin">
      <Lock />
    </el-icon>

    <button
      v-else
      type="button"
      class="wb-tab__close"
      :class="{ 'is-visible': active }"
      title="关闭"
      @click="onClose"
      @mousedown.stop
    >
      <el-icon :size="12"><Close /></el-icon>
    </button>
  </div>
</template>

<style scoped>
.wb-tab {
  position: relative;
  display: inline-flex;
  height: 32px;
  max-width: 220px;
  min-width: 96px;
  flex: 0 0 auto;
  align-items: center;
  gap: 6px;
  padding: 0 8px 0 12px;
  border-right: 1px solid rgba(255, 255, 255, 0.07);
  border-top: 2px solid transparent;
  background: #0c1018;
  color: #9aa6b8;
  font-size: 12.5px;
  cursor: default;
  transition:
    background-color 0.15s ease,
    color 0.15s ease;
}

.wb-tab:hover {
  background: rgba(255, 255, 255, 0.04);
}

.wb-tab.is-active {
  background: #111722;
  border-top-color: #f5a524;
  color: #f1f5f9;
  font-weight: 600;
}

.wb-tab.is-dragging {
  opacity: 0.4;
}

.wb-tab.is-drag-over {
  box-shadow: inset 2px 0 0 0 rgba(245, 165, 36, 0.7);
}

.wb-tab__icon {
  flex: 0 0 auto;
  color: #5f6b7e;
}

.wb-tab.is-active .wb-tab__icon {
  color: #f7a83a;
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
  color: #5f6b7e;
}

.wb-tab__close {
  display: grid;
  height: 16px;
  width: 16px;
  flex: 0 0 16px;
  place-items: center;
  border-radius: 4px;
  color: #5f6b7e;
  opacity: 0;
  transition:
    opacity 0.15s ease,
    background-color 0.15s ease;
}

.wb-tab:hover .wb-tab__close,
.wb-tab__close.is-visible {
  opacity: 1;
}

.wb-tab__close:hover {
  background: rgba(255, 255, 255, 0.1);
  color: #f0556b;
}
</style>

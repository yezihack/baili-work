<script setup lang="ts">
/**
 * 播放队列面板：查看本地会话队列、拖拽排序、点击任一曲目切换播放。
 *
 * 队列是本地会话状态（见 GLOSSARY.md）：这里的拖拽只调用 store 的
 * reorderQueue，不触碰账号云端歌单。当前曲目用竖条 + 图标 + 文案标识，
 * 不只靠颜色表达。
 */
import { ref } from 'vue'
import { Delete, Headset, Rank, VideoPlay } from '@element-plus/icons-vue'

import { useMusicPlayerStore } from '@/stores/musicPlayer'

const player = useMusicPlayerStore()

const dragIndex = ref<number | null>(null)
const dropTarget = ref<number | null>(null)

function onDragStart(index: number, event: DragEvent): void {
  dragIndex.value = index
  if (event.dataTransfer) {
    event.dataTransfer.effectAllowed = 'move'
    event.dataTransfer.setData('text/plain', String(index))
  }
}

function onDragOver(index: number, event: DragEvent): void {
  event.preventDefault()
  if (event.dataTransfer) event.dataTransfer.dropEffect = 'move'
  dropTarget.value = index
}

function onDrop(index: number, event: DragEvent): void {
  event.preventDefault()
  const raw = dragIndex.value ?? Number(event.dataTransfer?.getData('text/plain'))
  if (raw !== null && !Number.isNaN(raw)) player.reorderQueue(raw, index)
  dragIndex.value = null
  dropTarget.value = null
}

function onDragEnd(): void {
  dragIndex.value = null
  dropTarget.value = null
}

function formatDuration(ms: number): string {
  if (!Number.isFinite(ms) || ms <= 0) return '--:--'
  const total = Math.floor(ms / 1000)
  return `${Math.floor(total / 60)}:${String(total % 60).padStart(2, '0')}`
}
</script>

<template>
  <div class="queue-panel" aria-label="播放队列">
    <div class="queue-toolbar">
      <span class="text-xs text-c-muted">{{ player.queue.length }} 首曲目 · 本机会话</span>
      <el-button v-if="player.queue.length" size="small" text :icon="Delete" @click="player.clearQueue()">清空</el-button>
    </div>
    <p class="queue-hint">拖动左侧手柄可改变播放顺序；调整只影响本机队列，不会修改云端歌单。</p>

    <div v-if="!player.queue.length" class="queue-empty">
      <el-icon :size="28" class="text-c-muted"><Rank /></el-icon>
      <p class="mt-3 text-sm text-c-strong">队列还是空的</p>
      <p class="mt-1 text-xs text-c-muted">在歌单里点「播放全部」，或在搜索结果里点一首曲目。</p>
    </div>

    <div v-else class="queue-list" aria-live="polite">
      <div
        v-for="(track, index) in player.queue"
        :key="`${track.id}-${index}`"
        class="queue-row"
        :class="{
          'queue-row-current': player.currentQueueIndex === index,
          'queue-row-dragging': dragIndex === index,
          'queue-row-drop': dropTarget === index && dragIndex !== index,
        }"
        draggable="true"
        role="button"
        tabindex="0"
        :aria-label="`${player.currentQueueIndex === index ? '正在播放' : '播放'} ${track.title}，第 ${index + 1} 首，可拖拽排序`"
        @dragstart="onDragStart(index, $event)"
        @dragover="onDragOver(index, $event)"
        @drop="onDrop(index, $event)"
        @dragend="onDragEnd"
        @click="player.playQueueIndex(index)"
        @keydown.enter="player.playQueueIndex(index)"
        @keydown.space.prevent="player.playQueueIndex(index)"
      >
        <span class="drag-handle" aria-hidden="true"><el-icon :size="16"><Rank /></el-icon></span>
        <span class="queue-index">{{ String(index + 1).padStart(2, '0') }}</span>
        <div class="queue-cover">
          <img v-if="track.cover_url" :src="track.cover_url" :alt="`${track.title} 专辑封面`" loading="lazy" />
          <el-icon v-else :size="16" class="text-c-muted"><Headset /></el-icon>
        </div>
        <div class="min-w-0 flex-1">
          <p class="truncate text-sm font-semibold text-c-strong">{{ track.title }}</p>
          <p class="truncate text-xs text-c-muted">{{ track.artist }}</p>
        </div>
        <span v-if="player.currentQueueIndex === index" class="queue-now">
          <el-icon :size="13"><VideoPlay /></el-icon>
          <span>正在播放</span>
        </span>
        <span class="duration">{{ formatDuration(track.duration_ms) }}</span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.queue-panel {
  display: flex;
  min-height: 240px;
  flex-direction: column;
}
.queue-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}
.queue-hint {
  margin-top: 4px;
  color: var(--c-muted);
  font-size: 11px;
  line-height: 1.5;
}
.queue-empty {
  display: flex;
  flex: 1;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 200px;
  text-align: center;
}
.queue-list {
  margin-top: 12px;
  border: 1px solid var(--c-border-soft);
  border-radius: 10px;
  overflow: hidden;
}
.queue-row {
  position: relative;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 10px;
  border-bottom: 1px solid var(--c-border-soft);
  background: var(--c-surface);
  cursor: pointer;
  transition: background 150ms ease-out, opacity 150ms ease-out;
}
.queue-row:last-child {
  border-bottom: 0;
}
.queue-row:hover {
  background: var(--c-fill-faint);
}
.queue-row:focus-visible {
  outline: 2px solid var(--music-accent, rgb(var(--ac-brand-500)));
  outline-offset: -2px;
}
.queue-row-current::before {
  position: absolute;
  left: 0;
  top: 6px;
  bottom: 6px;
  width: 3px;
  border-radius: 0 3px 3px 0;
  background: var(--music-accent, rgb(var(--ac-brand-500)));
  content: '';
}
.queue-row-dragging {
  opacity: 0.45;
}
.queue-row-drop {
  box-shadow: inset 0 2px 0 var(--music-accent, rgb(var(--ac-brand-500)));
}
.drag-handle {
  display: inline-flex;
  color: var(--c-muted);
  cursor: grab;
}
.drag-handle:active {
  cursor: grabbing;
}
.queue-index {
  width: 20px;
  flex-shrink: 0;
  color: var(--c-muted);
  font-family: 'JetBrains Mono', Consolas, monospace;
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}
.queue-cover {
  display: flex;
  width: 36px;
  height: 36px;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  border-radius: 6px;
  overflow: hidden;
  background: var(--c-surface-3);
}
.queue-cover img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.queue-now {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  color: var(--music-accent, rgb(var(--ac-brand-500)));
  font-size: 11px;
  white-space: nowrap;
}
.duration {
  color: var(--c-muted);
  font-family: 'JetBrains Mono', Consolas, monospace;
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}
@media (prefers-reduced-motion: reduce) {
  .queue-row {
    transition: none;
  }
}
</style>

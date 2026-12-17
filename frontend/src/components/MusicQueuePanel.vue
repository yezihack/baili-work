<script setup lang="ts">
/**
 * 播放队列面板：查看本地队列、拖拽排序、点击任一曲目切换播放。
 *
 * 队列是本地状态并在本地落盘（见 GLOSSARY.md），重启后仍在：这里的拖拽
 * 只调用 store 的 reorderQueue，不触碰账号云端歌单。当前曲目用竖条 + 图标
 * + 文案标识，不只靠颜色表达。
 */
import { computed, ref } from 'vue'
import { Delete, Headset, Rank, VideoPlay } from '@element-plus/icons-vue'

import { useI18n } from '@/i18n'
import { useMusicPlayerStore } from '@/stores/musicPlayer'
import { formatDuration } from '@/utils/musicFormat'
import { playModeMeta } from '@/utils/musicPlayMode'
import MusicLikeButton from './MusicLikeButton.vue'

const { t } = useI18n()
const player = useMusicPlayerStore()
/** 与状态栏、播放器条、播放页共用同一模式映射，队列内也能直接切换 */
const modeMeta = computed(() => playModeMeta(player.playMode))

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

</script>

<template>
  <div class="queue-panel" :aria-label="t('music.common.playQueue')">
    <div class="queue-toolbar">
      <span class="text-xs text-c-muted">{{ t('music.queue.summary', { count: player.queue.length }) }}</span>
      <div class="queue-toolbar-actions">
        <!-- 播放模式：放在「清空」左侧，点击循环切换顺序 / 循环 / 随机 / 单曲循环 -->
        <button
          class="queue-mode-btn"
          :class="{ 'is-active': player.playMode !== 'sequence' }"
          type="button"
          :aria-label="t('music.mode.ariaSwitch', { label: modeMeta.label })"
          :title="t('music.mode.tooltipDetail', { label: modeMeta.label, hint: modeMeta.hint })"
          @click="player.cyclePlayMode()"
        >
          <el-icon :size="14"><component :is="modeMeta.icon" /></el-icon>
          <span>{{ modeMeta.label }}</span>
          <span v-if="player.playMode === 'repeat-one'" class="queue-mode-one" aria-hidden="true">1</span>
        </button>
        <el-button v-if="player.queue.length" size="small" text :icon="Delete" @click="player.clearQueue()">{{ t('common.clear') }}</el-button>
      </div>
    </div>
    <p class="queue-hint">{{ t('music.queue.dragHint') }}</p>

    <div v-if="!player.queue.length" class="queue-empty">
      <el-icon :size="28" class="text-c-muted"><Rank /></el-icon>
      <p class="mt-3 text-sm text-c-strong">{{ t('music.queue.emptyTitle') }}</p>
      <p class="mt-1 text-xs text-c-muted">{{ t('music.queue.emptyDesc') }}</p>
    </div>

    <div v-else class="music-track-list queue-list" aria-live="polite">
      <div
        v-for="(track, index) in player.queue"
        :key="`${track.id}-${index}`"
        class="music-track-row queue-row"
        :class="{
          'is-current': player.currentQueueIndex === index,
          'queue-row-current': player.currentQueueIndex === index,
          'queue-row-dragging': dragIndex === index,
          'queue-row-drop': dropTarget === index && dragIndex !== index,
        }"
        draggable="true"
        role="button"
        tabindex="0"
        :aria-label="
          player.currentQueueIndex === index
            ? t('music.queue.rowAriaPlaying', { title: track.title, index: index + 1 })
            : t('music.queue.rowAriaPlay', { title: track.title, index: index + 1 })
        "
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
          <img v-if="track.cover_url" :src="track.cover_url" :alt="t('music.common.albumCoverAlt', { title: track.title })" loading="lazy" />
          <el-icon v-else :size="16" class="text-c-muted"><Headset /></el-icon>
        </div>
        <div class="min-w-0 flex-1">
          <p class="truncate text-sm font-semibold text-c-strong">{{ track.title }}</p>
          <p class="truncate text-xs text-c-muted">{{ track.artist }}</p>
        </div>
        <span v-if="player.currentQueueIndex === index" class="queue-now">
          <el-icon :size="13"><VideoPlay /></el-icon>
          <span>{{ t('music.common.nowPlaying') }}</span>
        </span>
        <MusicLikeButton :track="track" compact />
        <span class="duration">{{ formatDuration(track.duration_ms) }}</span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.queue-panel {
  display: flex;
  flex: 1;
  min-height: 0;
  flex-direction: column;
  padding: 0 20px 20px;
}
.queue-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding-bottom: 10px;
  border-bottom: 1px solid var(--c-border-soft);
}
.queue-toolbar-actions {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  gap: 6px;
}
.queue-mode-btn {
  position: relative;
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: 24px;
  padding: 0 8px;
  border: 1px solid var(--c-border-soft);
  border-radius: var(--music-radius-control);
  background: var(--c-surface-2);
  color: var(--c-secondary);
  font-size: 11px;
  line-height: 1;
  cursor: pointer;
  transition: color 150ms var(--music-ease), border-color 150ms var(--music-ease), background 150ms var(--music-ease);
}
.queue-mode-btn:hover {
  border-color: var(--music-accent);
  color: var(--c-strong);
}
.queue-mode-btn.is-active {
  border-color: var(--music-accent);
  background: var(--music-accent-tint);
  color: var(--music-accent);
}
.queue-mode-one {
  position: absolute;
  top: 1px;
  right: 2px;
  color: var(--music-accent);
  font-size: 8px;
  font-weight: 700;
  line-height: 1;
}
.queue-hint {
  margin-top: 8px;
  color: var(--c-muted);
  font-size: 11px;
  line-height: 1.6;
}
.queue-empty {
  display: flex;
  flex: 1;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 220px;
  text-align: center;
}
.queue-list {
  flex: 1;
  min-height: 0;
  margin-top: 14px;
  /* 覆盖全局 .music-track-list 的 overflow:hidden，让长列表在抽屉内滚动 */
  overflow-x: hidden;
  overflow-y: auto;
  overscroll-behavior: contain;
}
.queue-row {
  gap: 8px;
  padding: 7px 8px;
}
.queue-row-current::before {
  position: absolute;
  left: 0;
  top: 7px;
  bottom: 7px;
  width: 3px;
  border-radius: 0 3px 3px 0;
  background: var(--music-accent);
  content: '';
}
.queue-row-dragging {
  opacity: 0.45;
}
.queue-row-drop {
  box-shadow: inset 0 2px 0 var(--music-accent);
}
.drag-handle {
  display: inline-flex;
  color: var(--c-placeholder);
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
  width: 38px;
  height: 38px;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  border-radius: 8px;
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
  color: var(--music-accent);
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

<style>
/* el-drawer 通过 append-to-body 挂载后不带 scoped 属性，这里用专属类名做全局覆盖。
   Element Plus 的 .el-drawer__body 是 flex:1 但没有 min-height:0，在 flex-column
   容器里会被 700+ 行队列撑开而不是内部滚动；把溢出交给 .queue-list 处理。 */
.music-queue-drawer .el-drawer__body {
  display: flex;
  flex-direction: column;
  min-height: 0;
  padding: 0;
  overflow: hidden;
}
</style>

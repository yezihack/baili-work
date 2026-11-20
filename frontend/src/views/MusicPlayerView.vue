<script setup lang="ts">
/**
 * 音乐播放页（音乐分组的落地页）。
 *
 * 左侧是当前曲目的封面、曲名/歌手与播放控制，右侧是逐字歌词；两者共享
 * 全局 Pinia 播放器 store，不另建播放器，也不持有独立播放状态。
 * 底部全局播放器条由外壳常驻，本页只做「所见即当前」的完整展示。
 */
import { computed } from 'vue'
import { ArrowLeft, ArrowRight, Headset, Search, VideoPause, VideoPlay } from '@element-plus/icons-vue'

import WordLyrics from '@/components/WordLyrics.vue'
import { useMusicPlayerStore } from '@/stores/musicPlayer'
import { useNavigationStore } from '@/stores/navigation'
import { useTabsStore } from '@/stores/tabs'
import { formatTime } from '@/utils/musicFormat'

const player = useMusicPlayerStore()
const navStore = useNavigationStore()
const tabsStore = useTabsStore()

const track = computed(() => player.currentTrack)
const subtitle = computed(() => {
  const t = track.value
  if (!t) return ''
  return t.album ? `${t.artist} · ${t.album}` : t.artist
})

/** 未播放时引导去搜索页；点击曲目后回到本页即可看到封面与逐字歌词。 */
function openSearch(): void {
  const node = navStore.findByViewKey('music-search')
  if (!node) return
  tabsStore.openFromNode(node, navStore.parentOf(node.id)?.label)
}
</script>

<template>
  <div class="music-player" aria-label="音乐播放页">
    <section class="player-stage wb-panel" aria-label="当前曲目">
      <header class="stage-head">
        <h1 class="font-display text-xl font-semibold text-c-strong">正在播放</h1>
        <p class="mt-1 text-xs text-c-muted">封面、曲目信息与逐字歌词随播放同步更新。</p>
      </header>

      <div v-if="track" class="stage-body">
        <div class="stage-cover">
          <img
            v-if="player.coverURL"
            :src="player.coverURL"
            :alt="`${track.title} 专辑封面`"
          />
          <el-icon v-else :size="56" class="text-c-muted"><Headset /></el-icon>
        </div>

        <div class="stage-meta">
          <h2 class="stage-title" :title="track.title">{{ track.title }}</h2>
          <p class="stage-artist" :title="subtitle">{{ subtitle || '未知歌手' }}</p>
        </div>

        <div class="stage-controls" role="group" aria-label="播放控制">
          <button
            type="button"
            class="control-btn"
            aria-label="上一首"
            title="上一首"
            :disabled="!player.hasPrev"
            @click="player.prev()"
          >
            <el-icon :size="22"><ArrowLeft /></el-icon>
          </button>
          <button
            type="button"
            class="control-btn control-btn-main"
            :aria-label="player.isPlaying ? '暂停' : '播放'"
            :title="player.isPlaying ? '暂停' : '播放'"
            @click="player.togglePlay()"
          >
            <el-icon :size="26"><VideoPause v-if="player.isPlaying" /><VideoPlay v-else /></el-icon>
          </button>
          <button
            type="button"
            class="control-btn"
            aria-label="下一首"
            title="下一首"
            :disabled="!player.hasNext"
            @click="player.next()"
          >
            <el-icon :size="22"><ArrowRight /></el-icon>
          </button>
        </div>

        <div class="stage-progress">
          <span class="time-label">{{ formatTime(player.currentTime) }}</span>
          <el-slider
            class="progress-slider"
            :model-value="player.currentTime"
            :min="0"
            :max="player.duration || 1"
            :step="0.1"
            :show-tooltip="false"
            aria-label="播放进度"
            @change="player.seek"
          />
          <span class="time-label">{{ formatTime(player.duration) }}</span>
        </div>
      </div>

      <div v-else class="stage-empty" role="status" aria-live="polite">
        <el-icon :size="30" class="text-c-muted"><Headset /></el-icon>
        <p class="mt-3 text-sm text-c-strong">还没有播放的曲目</p>
        <p class="mt-1 text-xs text-c-muted">先去搜索页找一首，点击后即可在这里看封面与逐字歌词。</p>
        <button type="button" class="search-btn" @click="openSearch">
          <el-icon :size="14"><Search /></el-icon>
          <span>去搜索</span>
        </button>
      </div>
    </section>

    <aside class="lyrics-pane" aria-label="逐字歌词面板">
      <WordLyrics />
    </aside>
  </div>
</template>

<style scoped>
.music-player {
  display: grid;
  grid-template-columns: minmax(320px, 420px) minmax(340px, 1fr);
  align-items: start;
  gap: 20px;
}
.player-stage {
  min-width: 0;
  padding: 20px;
}
.stage-head {
  margin-bottom: 18px;
}
.stage-body {
  display: flex;
  flex-direction: column;
  align-items: center;
}
.stage-cover {
  display: flex;
  width: 100%;
  max-width: 320px;
  aspect-ratio: 1;
  align-items: center;
  justify-content: center;
  border-radius: 16px;
  overflow: hidden;
  background: linear-gradient(135deg, var(--c-surface-3), var(--c-surface-2));
  box-shadow: 0 0 0 1px var(--music-accent, rgb(var(--ac-brand-500))),
    0 20px 48px -28px var(--music-accent, rgb(var(--ac-brand-500)));
  transition: box-shadow 260ms ease-out;
}
.stage-cover img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.stage-meta {
  width: 100%;
  margin-top: 18px;
  text-align: center;
}
.stage-title {
  overflow: hidden;
  color: var(--c-strong);
  font-family: Sora, Manrope, sans-serif;
  font-size: 18px;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.stage-artist {
  overflow: hidden;
  margin-top: 4px;
  color: var(--c-muted);
  font-family: Manrope, sans-serif;
  font-size: 12.5px;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.stage-controls {
  display: flex;
  align-items: center;
  gap: 14px;
  margin-top: 20px;
}
.control-btn {
  display: inline-flex;
  width: 42px;
  height: 42px;
  align-items: center;
  justify-content: center;
  border: 1px solid var(--c-border-soft);
  border-radius: 50%;
  background: var(--c-surface-2);
  color: var(--c-secondary);
  cursor: pointer;
  transition: color 160ms ease-out, border-color 160ms ease-out, transform 160ms ease-out;
}
.control-btn:hover:not(:disabled) {
  color: var(--c-strong);
  border-color: var(--c-border);
}
.control-btn:active:not(:disabled) {
  transform: scale(0.94);
}
.control-btn-main {
  width: 54px;
  height: 54px;
  border-color: transparent;
  background: var(--music-accent, rgb(var(--ac-brand-500)));
  color: #fff;
}
.control-btn-main:hover:not(:disabled) {
  color: #fff;
  filter: brightness(1.08);
}
.control-btn:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}
.stage-progress {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 10px;
  margin-top: 20px;
}
.progress-slider {
  flex: 1;
  min-width: 0;
  --el-slider-main-bg-color: var(--music-accent, rgb(var(--ac-brand-500)));
}
.time-label {
  min-width: 40px;
  color: var(--c-muted);
  font-family: 'JetBrains Mono', Consolas, monospace;
  font-size: 11px;
  font-variant-numeric: tabular-nums;
  text-align: center;
}
.stage-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 320px;
  text-align: center;
}
.search-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  margin-top: 16px;
  padding: 7px 14px;
  border: 1px solid rgb(var(--ac-brand-500) / 0.4);
  border-radius: 8px;
  background: rgb(var(--ac-brand-500) / 0.1);
  color: rgb(var(--ac-brand-300));
  font-size: 12px;
  cursor: pointer;
  transition: background 160ms ease-out, border-color 160ms ease-out;
}
.search-btn:hover {
  background: rgb(var(--ac-brand-500) / 0.2);
  border-color: rgb(var(--ac-brand-500) / 0.7);
}
.lyrics-pane {
  position: sticky;
  top: 12px;
  min-width: 0;
  height: calc(100vh - 160px);
}
.control-btn:focus-visible,
.search-btn:focus-visible {
  outline: 2px solid var(--music-accent, rgb(var(--ac-brand-500)));
  outline-offset: 2px;
}
:deep(.el-slider__button-wrapper:focus-visible) {
  outline: 2px solid var(--music-accent, rgb(var(--ac-brand-500)));
  outline-offset: 2px;
}
@media (max-width: 980px) {
  .music-player {
    grid-template-columns: 1fr;
  }
  .lyrics-pane {
    position: static;
    height: 440px;
  }
}
@media (prefers-reduced-motion: reduce) {
  .stage-cover,
  .control-btn,
  .search-btn {
    transition: none;
  }
}
</style>

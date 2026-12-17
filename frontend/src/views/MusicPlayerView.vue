<script setup lang="ts">
/**
 * 音乐播放页（音乐分组的落地页）。
 *
 * 左侧是当前曲目的封面、曲名/歌手与播放控制，右侧是逐字歌词；两者共享
 * 全局 Pinia 播放器 store，不另建播放器，也不持有独立播放状态。
 * 底部全局播放器条由外壳常驻，本页只做「所见即当前」的完整展示。
 * 视觉采用 iOS「正在播放」式沉浸封面与取色氛围光，不改变任何播放逻辑。
 */
import { computed, ref } from 'vue'
import { DArrowLeft, DArrowRight, Headset, List, Search, VideoPause, VideoPlay } from '@element-plus/icons-vue'

import MusicQueuePanel from '@/components/MusicQueuePanel.vue'
import WordLyrics from '@/components/WordLyrics.vue'
import { useI18n } from '@/i18n'
import { useMusicPlayerStore } from '@/stores/musicPlayer'
import { useNavigationStore } from '@/stores/navigation'
import { useTabsStore } from '@/stores/tabs'
import { formatTime } from '@/utils/musicFormat'
import { playModeMeta } from '@/utils/musicPlayMode'

const { t } = useI18n()
const player = useMusicPlayerStore()
const navStore = useNavigationStore()
const tabsStore = useTabsStore()
/** 队列抽屉开关，与状态栏共用同一份本地队列状态 */
const queueOpen = ref(false)
/** 播放模式按钮的图标与文案，随 store 的模式切换更新 */
const modeMeta = computed(() => playModeMeta(player.playMode))

const track = computed(() => player.currentTrack)
const subtitle = computed(() => {
  const tr = track.value
  if (!tr) return ''
  return tr.album ? `${tr.artist} · ${tr.album}` : tr.artist
})

/** 未播放时引导去搜索页；点击曲目后回到本页即可看到封面与逐字歌词。 */
function openSearch(): void {
  const node = navStore.findByViewKey('music-search')
  if (!node) return
  tabsStore.openFromNode(node, navStore.parentOf(node.id)?.label)
}
</script>

<template>
  <div class="music-player" :aria-label="t('music.playerView.pageAria')">
    <section class="player-stage music-glass" :aria-label="t('music.playerView.stageAria')">
      <div class="stage-aura" aria-hidden="true" />

      <header class="stage-head">
        <h1 class="music-section-title">{{ t('music.common.nowPlaying') }}</h1>
        <p class="music-section-sub">{{ t('music.playerView.subtitle') }}</p>
      </header>

      <div v-if="track" class="stage-body">
        <div class="stage-cover">
          <img
            v-if="player.coverURL"
            :src="player.coverURL"
            :alt="t('music.common.albumCoverAlt', { title: track.title })"
          />
          <el-icon v-else :size="56" class="text-c-muted"><Headset /></el-icon>
        </div>

        <div class="stage-meta">
          <h2 class="stage-title" :title="track.title">{{ track.title }}</h2>
          <p class="stage-artist" :title="subtitle">{{ subtitle || t('music.common.unknownArtist') }}</p>
        </div>

        <div class="stage-controls" role="group" :aria-label="t('music.common.controls')">
          <!-- 播放模式：点击在顺序 / 循环 / 随机 / 单曲循环之间循环，设置会被本地记忆 -->
          <button
            type="button"
            class="stage-btn mode-btn"
            :class="{ 'is-active': player.playMode !== 'sequence' }"
            :aria-label="t('music.mode.ariaSwitch', { label: modeMeta.label })"
            :title="t('music.mode.tooltipDetail', { label: modeMeta.label, hint: modeMeta.hint })"
            @click="player.cyclePlayMode()"
          >
            <el-icon :size="20"><component :is="modeMeta.icon" /></el-icon>
            <span v-if="player.playMode === 'repeat-one'" class="mode-one" aria-hidden="true">1</span>
          </button>
          <button
            type="button"
            class="stage-btn"
            :aria-label="t('music.common.prev')"
            :title="t('music.common.prev')"
            :disabled="!player.hasPrev"
            @click="player.prev()"
          >
            <el-icon :size="22"><DArrowLeft /></el-icon>
          </button>
          <button
            type="button"
            class="stage-btn stage-btn-main"
            :aria-label="player.isPlaying ? t('music.common.pause') : t('music.common.play')"
            :title="player.isPlaying ? t('music.common.pause') : t('music.common.play')"
            @click="player.togglePlay()"
          >
            <el-icon :size="26"><VideoPause v-if="player.isPlaying" /><VideoPlay v-else /></el-icon>
          </button>
          <button
            type="button"
            class="stage-btn"
            :aria-label="t('music.common.next')"
            :title="t('music.common.next')"
            :disabled="!player.hasNext"
            @click="player.next()"
          >
            <el-icon :size="22"><DArrowRight /></el-icon>
          </button>
          <button
            type="button"
            class="stage-btn"
            :aria-label="t('music.common.viewQueue')"
            :title="t('music.common.playQueue')"
            @click="queueOpen = true"
          >
            <el-icon :size="20"><List /></el-icon>
          </button>
        </div>

        <div class="stage-progress">
          <span class="time-label">{{ formatTime(player.currentTime) }}</span>
          <el-slider
            class="music-slider progress-slider"
            :model-value="player.currentTime"
            :min="0"
            :max="player.duration || 1"
            :step="0.1"
            :show-tooltip="false"
            :aria-label="t('music.common.progress')"
            @change="player.seek"
          />
          <span class="time-label">{{ formatTime(player.duration) }}</span>
        </div>
      </div>

      <div v-else class="stage-empty" role="status" aria-live="polite">
        <div class="empty-art" aria-hidden="true">
          <el-icon :size="30"><Headset /></el-icon>
        </div>
        <p class="empty-title">{{ t('music.playerView.emptyTitle') }}</p>
        <p class="empty-desc">{{ t('music.playerView.emptyDesc') }}</p>
        <button type="button" class="music-primary-btn" @click="openSearch">
          <el-icon :size="14"><Search /></el-icon>
          <span>{{ t('music.playerView.goSearch') }}</span>
        </button>
      </div>
    </section>

    <aside class="lyrics-pane" :aria-label="t('music.playerView.lyricsPaneAria')">
      <WordLyrics />
    </aside>

    <!-- 播放页的队列入口，与状态栏抽屉共用同一份本地队列状态 -->
    <el-drawer v-model="queueOpen" :title="t('music.common.playQueue')" size="420px" append-to-body class="music-queue-drawer">
      <MusicQueuePanel />
    </el-drawer>
  </div>
</template>

<style scoped>
.music-player {
  box-sizing: border-box;
  display: grid;
  height: 100%;
  grid-template-columns: minmax(340px, 420px) minmax(360px, 1fr);
  align-items: stretch;
  gap: 20px;
  padding: 24px 30px 28px;
}
.player-stage {
  position: relative;
  display: flex;
  min-width: 0;
  flex-direction: column;
  overflow: hidden;
  padding: 28px 28px 32px;
  border-radius: var(--music-radius-panel);
}
.stage-aura {
  position: absolute;
  inset: 0;
  background: radial-gradient(460px 260px at 50% 0%, var(--music-accent-wash), transparent 72%);
  pointer-events: none;
}
.stage-head {
  position: relative;
  margin-bottom: 20px;
}
.stage-body {
  position: relative;
  display: flex;
  flex: 1;
  flex-direction: column;
  align-items: center;
  justify-content: center;
}
.stage-cover {
  display: flex;
  width: 100%;
  max-width: 280px;
  aspect-ratio: 1;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  border-radius: var(--music-radius-card);
  background: var(--c-surface-3);
  border: 1px solid var(--music-glass-border);
  box-shadow: var(--c-shadow-panel);
}
.stage-cover img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.stage-meta {
  width: 100%;
  margin-top: 22px;
  text-align: center;
}
.stage-title {
  overflow: hidden;
  color: var(--c-strong);
  font-size: 20px;
  font-weight: 600;
  letter-spacing: -0.02em;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.stage-artist {
  overflow: hidden;
  margin-top: 5px;
  color: var(--c-muted);
  font-size: 13px;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.stage-controls {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-top: 22px;
}
.stage-btn {
  display: inline-flex;
  width: 40px;
  height: 40px;
  align-items: center;
  justify-content: center;
  border: 1px solid var(--c-border-soft);
  border-radius: var(--music-radius-control);
  background: var(--c-surface-2);
  color: var(--c-secondary);
  cursor: pointer;
  transition: color 160ms var(--music-ease), border-color 160ms var(--music-ease), transform 160ms var(--music-ease);
}
.stage-btn:hover:not(:disabled) {
  color: var(--c-strong);
  border-color: var(--c-border);
}
.stage-btn:active:not(:disabled) {
  transform: scale(0.94);
}
.stage-btn-main {
  width: 58px;
  height: 58px;
  border-color: transparent;
  background: var(--c-strong);
  color: var(--c-bg);
}
.stage-btn-main:hover:not(:disabled) {
  color: var(--c-bg);
  filter: brightness(1.12);
}
.stage-btn:disabled {
  opacity: 0.36;
  cursor: not-allowed;
}
.stage-progress {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 10px;
  margin-top: 26px;
}
.progress-slider {
  flex: 1;
  min-width: 0;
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
  position: relative;
  display: flex;
  flex: 1;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 420px;
  text-align: center;
}
.empty-art {
  display: inline-flex;
  width: 76px;
  height: 76px;
  align-items: center;
  justify-content: center;
  border: 1px solid var(--music-glass-border);
  border-radius: 22px;
  background: var(--music-accent-tint);
  color: var(--music-accent);
}
.empty-title {
  margin-top: 16px;
  color: var(--c-strong);
  font-size: 15px;
  font-weight: 600;
}
.empty-desc {
  max-width: 280px;
  margin-top: 6px;
  color: var(--c-muted);
  font-size: 12px;
  line-height: 1.7;
}
.stage-empty .music-primary-btn {
  margin-top: 18px;
}
.lyrics-pane {
  min-width: 0;
  min-height: 520px;
}
.mode-btn {
  position: relative;
}
.mode-btn.is-active {
  color: var(--music-accent);
  border-color: var(--music-accent);
}
.mode-one {
  position: absolute;
  right: 1px;
  bottom: 0;
  color: var(--music-accent);
  font-size: 9px;
  font-weight: 700;
  line-height: 1;
}
.stage-btn:focus-visible {
  outline: 2px solid var(--music-accent);
  outline-offset: 3px;
}
@media (max-width: 980px) {
  .music-player {
    height: auto;
    min-height: 100%;
    grid-template-columns: 1fr;
  }
  .lyrics-pane {
    height: 480px;
    min-height: 0;
  }
}
@media (prefers-reduced-motion: reduce) {
  .stage-cover,
  .stage-btn {
    transition: none;
  }
}
</style>

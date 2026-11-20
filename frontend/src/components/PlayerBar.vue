<script setup lang="ts">
/**
 * 全局播放器条：挂载在外壳布局中，切换选项卡不销毁，播放不中断。
 *
 * 封面 / 曲名 / 歌手 + 播放控制 + 进度拖拽 + 音量调节。状态全部来自
 * Pinia 播放器 store；失败文案由 Go 绑定边界给出，这里只负责呈现与恢复动作。
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { ArrowLeft, ArrowRight, Headset, Mute, VideoPause, VideoPlay, Volume, WarningFilled } from '@element-plus/icons-vue'

import { useMusicPlayerStore } from '@/stores/musicPlayer'
import { useThemeStore } from '@/stores/theme'
import { extractCoverAccent } from '@/utils/musicAccent'

const player = useMusicPlayerStore()
const theme = useThemeStore()

const audioRef = ref<HTMLAudioElement | null>(null)
const seeking = ref(false)
const previewTime = ref(0)
const FALLBACK_ACCENT = 'rgb(var(--ac-brand-500))'

const displayTime = computed(() => (seeking.value ? previewTime.value : player.currentTime))
const sliderMax = computed(() => player.duration || 1)

function formatTime(sec: number): string {
  if (!Number.isFinite(sec) || sec < 0) return '0:00'
  const m = Math.floor(sec / 60)
  const s = Math.floor(sec % 60)
  return `${m}:${String(s).padStart(2, '0')}`
}

function onSeekInput(value: number): void {
  seeking.value = true
  previewTime.value = value
}

function onSeekCommit(value: number): void {
  seeking.value = false
  player.seek(value)
}

function onTime(): void {
  if (audioRef.value) player.onTimeUpdate(audioRef.value.currentTime)
}

function onMeta(): void {
  if (audioRef.value) player.onLoadedMetadata(audioRef.value.duration)
}

function applyAccent(value: string): void {
  document.documentElement.style.setProperty('--music-accent', value)
}

// 封面取色随曲目与主题切换更新；图片跨域或加载失败时回退品牌色。
watch(
  [() => player.coverURL, () => theme.resolved],
  async ([url, mode]) => {
    if (!url) {
      applyAccent(FALLBACK_ACCENT)
      return
    }
    const accent = await extractCoverAccent(url, mode === 'dark')
    applyAccent(accent || FALLBACK_ACCENT)
  },
  { immediate: true },
)

onMounted(() => {
  player.attachAudio(audioRef.value)
})

onBeforeUnmount(() => {
  player.detachAudio()
  applyAccent(FALLBACK_ACCENT)
})
</script>

<template>
  <div class="player-bar" :aria-busy="player.loading" aria-label="全局音乐播放器">
    <audio
      ref="audioRef"
      preload="metadata"
      @timeupdate="onTime"
      @loadedmetadata="onMeta"
      @ended="player.onEnded()"
      @play="player.setPlaying(true)"
      @pause="player.setPlaying(false)"
    />

    <!-- 错误提示：图标 + 文案，role=alert 让读屏软件播报，不靠颜色单独表达 -->
    <div v-if="player.message" class="player-message" role="alert" aria-live="polite">
      <el-icon><WarningFilled /></el-icon>
      <span>{{ player.message }}</span>
    </div>

    <div class="player-cover-info">
      <div class="cover">
        <img
          v-if="player.coverURL"
          :src="player.coverURL"
          :alt="`${player.currentTrack?.title || '当前曲目'} 专辑封面`"
        />
        <div v-else class="cover-placeholder" aria-hidden="true">
          <el-icon :size="20"><Headset /></el-icon>
        </div>
      </div>
      <div class="min-w-0">
        <p class="track-title">{{ player.currentTrack?.title || '未在播放' }}</p>
        <p class="track-artist">{{ player.currentTrack?.artist || '搜索一首曲目开始播放' }}</p>
      </div>
    </div>

    <div class="player-center">
      <div class="transport">
        <button
          class="player-btn"
          type="button"
          aria-label="上一首"
          :disabled="!player.hasPrev"
          @click="player.prev()"
        >
          <el-icon :size="18"><ArrowLeft /></el-icon>
        </button>
        <button
          class="player-btn player-btn-main"
          type="button"
          :aria-label="player.isPlaying ? '暂停' : '播放'"
          :disabled="!player.hasTrack"
          @click="player.togglePlay()"
        >
          <el-icon :size="20"><VideoPause v-if="player.isPlaying" /><VideoPlay v-else /></el-icon>
        </button>
        <button
          class="player-btn"
          type="button"
          aria-label="下一首"
          :disabled="!player.hasNext"
          @click="player.next()"
        >
          <el-icon :size="18"><ArrowRight /></el-icon>
        </button>
      </div>
      <div class="progress-row">
        <span class="time-label">{{ formatTime(player.currentTime) }}</span>
        <el-slider
          class="progress-slider"
          :model-value="displayTime"
          :min="0"
          :max="sliderMax"
          :step="0.1"
          :show-tooltip="false"
          :disabled="!player.hasTrack"
          aria-label="播放进度"
          @input="onSeekInput"
          @change="onSeekCommit"
        />
        <span class="time-label">{{ formatTime(player.duration) }}</span>
      </div>
    </div>

    <div class="volume-row">
      <el-icon :size="16" aria-hidden="true">
        <Mute v-if="player.volume === 0" /><Volume v-else />
      </el-icon>
      <el-slider
        class="volume-slider"
        :model-value="player.volume"
        :min="0"
        :max="1"
        :step="0.01"
        :show-tooltip="false"
        aria-label="音量"
        @input="player.setVolume"
      />
    </div>
  </div>
</template>

<style scoped>
.player-bar {
  position: relative;
  display: flex;
  align-items: center;
  gap: 24px;
  height: 72px;
  flex-shrink: 0;
  padding: 0 20px;
  border-top: 1px solid var(--c-border);
  background: var(--c-surface);
  transition: background 200ms ease-out, border-color 200ms ease-out;
}
.player-bar audio {
  display: none;
}
.player-message {
  position: absolute;
  left: 50%;
  bottom: calc(100% + 8px);
  transform: translateX(-50%);
  display: flex;
  align-items: center;
  gap: 6px;
  max-width: 90%;
  padding: 6px 12px;
  border: 1px solid var(--c-border);
  border-radius: 8px;
  background: var(--c-elevated);
  color: var(--c-text);
  font-size: 12px;
  box-shadow: var(--shadow-panel, 0 12px 32px -18px rgba(0, 0, 0, 0.6));
}
.player-cover-info {
  display: flex;
  align-items: center;
  gap: 12px;
  width: 280px;
  min-width: 0;
}
.cover {
  width: 46px;
  height: 46px;
  flex-shrink: 0;
  border-radius: 8px;
  overflow: hidden;
  background: linear-gradient(135deg, var(--c-surface-3), var(--c-surface-2));
  box-shadow: 0 0 0 1px var(--music-accent, rgb(var(--ac-brand-500)));
}
.cover img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.cover-placeholder {
  display: flex;
  width: 100%;
  height: 100%;
  align-items: center;
  justify-content: center;
  color: var(--c-muted);
}
.track-title {
  overflow: hidden;
  color: var(--c-strong);
  font-family: Sora, Manrope, sans-serif;
  font-size: 14px;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.track-artist {
  overflow: hidden;
  margin-top: 2px;
  color: var(--c-muted);
  font-size: 12px;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.player-center {
  display: flex;
  flex: 1;
  min-width: 0;
  flex-direction: column;
  align-items: center;
  gap: 4px;
}
.transport {
  display: flex;
  align-items: center;
  gap: 10px;
}
.player-btn {
  display: inline-flex;
  width: 32px;
  height: 32px;
  align-items: center;
  justify-content: center;
  border: 0;
  border-radius: 50%;
  background: transparent;
  color: var(--c-secondary);
  cursor: pointer;
  transition: color 150ms ease-out, background 150ms ease-out, transform 150ms ease-out;
}
.player-btn:hover:not(:disabled) {
  background: var(--c-fill);
  color: var(--c-strong);
}
.player-btn:active:not(:disabled) {
  transform: scale(0.94);
}
.player-btn-main {
  background: var(--music-accent, rgb(var(--ac-brand-500)));
  color: #fff;
}
.player-btn-main:hover:not(:disabled) {
  background: var(--music-accent, rgb(var(--ac-brand-500)));
  color: #fff;
  filter: brightness(1.08);
}
.player-btn:focus-visible,
:deep(.el-slider__button-wrapper:focus-visible) {
  outline: 2px solid var(--music-accent, rgb(var(--ac-brand-500)));
  outline-offset: 2px;
}
.player-btn:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}
.progress-row {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 10px;
}
.progress-slider {
  flex: 1;
  min-width: 0;
  --el-slider-main-bg-color: var(--music-accent, rgb(var(--ac-brand-500)));
}
.time-label {
  min-width: 36px;
  color: var(--c-muted);
  font-family: 'JetBrains Mono', Consolas, monospace;
  font-size: 11px;
  font-variant-numeric: tabular-nums;
  text-align: center;
}
.volume-row {
  display: flex;
  width: 150px;
  align-items: center;
  gap: 8px;
  color: var(--c-muted);
}
.volume-slider {
  flex: 1;
  min-width: 0;
  --el-slider-main-bg-color: var(--music-accent, rgb(var(--ac-brand-500)));
}
@media (prefers-reduced-motion: reduce) {
  .player-bar,
  .player-btn {
    transition: none;
  }
}
</style>

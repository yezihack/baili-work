<script setup lang="ts">
/**
 * 全局播放器条：挂载在外壳布局中，切换选项卡不销毁，播放不中断。
 *
 * 封面 / 曲名 / 歌手 + 播放控制 + 进度拖拽 + 音量调节。状态全部来自
 * Pinia 播放器 store；失败文案由 Go 绑定边界给出，这里只负责呈现与恢复动作。
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { ArrowLeft, ArrowRight, Headset, Rank, VideoPause, VideoPlay, WarningFilled } from '@element-plus/icons-vue'

import { useMusicPlayerStore } from '@/stores/musicPlayer'
import { useThemeStore } from '@/stores/theme'
import { extractCoverAccent } from '@/utils/musicAccent'
import { formatTime } from '@/utils/musicFormat'
import MusicQueuePanel from './MusicQueuePanel.vue'

const player = useMusicPlayerStore()
const theme = useThemeStore()

const audioRef = ref<HTMLAudioElement | null>(null)
const seeking = ref(false)
const previewTime = ref(0)
/** ticket 03：队列抽屉开关，队列状态由播放器 store 持有 */
const queueOpen = ref(false)
/** DLNA 投屏设备选择弹窗 */
const castOpen = ref(false)
let dlnaTimer: ReturnType<typeof setInterval> | null = null
const FALLBACK_ACCENT = 'rgb(var(--ac-brand-500))'

const displayTime = computed(() => (seeking.value ? previewTime.value : player.currentTime))
const sliderMax = computed(() => player.duration || 1)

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

function openCastDialog(): void {
  castOpen.value = true
  if (!player.dlnaDevices.length) void player.scanDLNADevices()
}

async function onCast(): Promise<void> {
  if (!player.dlnaDeviceID) return
  await player.startCast(player.dlnaDeviceID)
  if (player.dlnaCasting) castOpen.value = false
}

onMounted(() => {
  player.attachAudio(audioRef.value)
  // 投屏期间定时同步音箱上报的进度；未投屏时 store 内部直接返回，无网络开销。
  dlnaTimer = setInterval(() => {
    void player.syncDLNAStatus()
  }, 4000)
})

onBeforeUnmount(() => {
  player.detachAudio()
  if (dlnaTimer) clearInterval(dlnaTimer)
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
        <p class="track-artist">
          {{ player.currentTrack?.artist || '搜索一首曲目开始播放' }}
          <span v-if="player.dlnaCasting" class="cast-inline">· 投屏中</span>
        </p>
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
      <!-- 图标包没有音量图标，用内联 SVG 表达静音 / 音量档位（不用 emoji） -->
      <svg class="volume-icon" viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
        <path d="M11 5 6 9H3v6h3l5 4V5Z" />
        <path v-if="player.volume === 0" d="M17 9l4 6M21 9l-4 6" />
        <template v-else>
          <path d="M15.5 8.5a5 5 0 0 1 0 7" />
          <path v-if="player.volume > 0.5" d="M18.5 6a8.5 8.5 0 0 1 0 12" />
        </template>
      </svg>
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

    <!-- ticket 03：队列入口，抽屉里可查看与拖拽排序本地播放队列 -->
    <button class="player-btn queue-toggle" type="button" aria-label="查看播放队列" @click="queueOpen = true">
      <el-icon :size="18"><Rank /></el-icon>
    </button>
    <button
      class="player-btn cast-toggle"
      :class="{ 'is-active': player.dlnaCasting }"
      type="button"
      :aria-label="player.dlnaCasting ? '投屏设置（当前正在投屏）' : '投屏到小爱音箱'"
      @click="openCastDialog"
    >
      <svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
        <path d="M3 19h.01M3 15a6 6 0 0 1 6 6M3 11a10 10 0 0 1 10 10" />
        <path d="M5 5h14a2 2 0 0 1 2 2v10" />
      </svg>
    </button>
    <el-drawer v-model="queueOpen" title="播放队列" size="420px" append-to-body>
      <MusicQueuePanel />
    </el-drawer>

    <el-dialog v-model="castOpen" title="投屏到小爱音箱" width="460px" append-to-body>
      <div class="cast-hint">
        请确保音箱已开启「DLNA 音乐播放」，并与电脑连接同一个 Wi-Fi。投屏后本地播放会自动暂停。
        若搜索不到设备，请检查 Windows 防火墙是否已放行工作台的局域网连接。
      </div>

      <div v-if="player.dlnaCasting" class="cast-active">
        <span>正在投屏到 <strong>{{ player.dlnaDeviceName }}</strong></span>
        <el-button size="small" @click="player.stopCast()">断开投屏</el-button>
      </div>

      <div class="cast-toolbar">
        <el-button size="small" :loading="player.dlnaScanning" @click="player.scanDLNADevices()">
          搜索设备
        </el-button>
        <span v-if="player.dlnaDevices.length" class="cast-count">{{ player.dlnaDevices.length }} 台设备</span>
      </div>

      <div v-if="player.dlnaDevices.length" class="cast-list">
        <button
          v-for="dev in player.dlnaDevices"
          :key="dev.id"
          class="cast-device"
          :class="{ active: dev.id === player.dlnaDeviceID }"
          type="button"
          @click="player.dlnaDeviceID = dev.id"
        >
          <span class="cast-dot" aria-hidden="true" />
          <span class="cast-device-name">{{ dev.name }}</span>
          <span class="cast-device-host">{{ dev.host }}</span>
        </button>
      </div>
      <p v-else-if="!player.dlnaScanning" class="cast-empty">还没有发现设备，点击「搜索设备」重试。</p>

      <p v-if="player.dlnaMessage" class="cast-message" role="alert">{{ player.dlnaMessage }}</p>

      <template #footer>
        <el-button @click="castOpen = false">关闭</el-button>
        <el-button
          type="primary"
          :disabled="!player.dlnaDeviceID || !player.hasTrack || player.dlnaScanning"
          :loading="player.dlnaScanning"
          @click="onCast"
        >
          投屏播放
        </el-button>
      </template>
    </el-dialog>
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
.volume-icon {
  flex-shrink: 0;
}
.volume-slider {
  flex: 1;
  min-width: 0;
  --el-slider-main-bg-color: var(--music-accent, rgb(var(--ac-brand-500)));
}
.queue-toggle {
  flex-shrink: 0;
}
.cast-toggle {
  flex-shrink: 0;
}
.cast-toggle.is-active {
  background: var(--music-accent, rgb(var(--ac-brand-500)));
  color: #fff;
}
.cast-inline {
  margin-left: 4px;
  color: var(--music-accent, rgb(var(--ac-brand-500)));
  font-weight: 600;
}
.cast-hint {
  margin-bottom: 14px;
  color: var(--c-muted);
  font-size: 12px;
  line-height: 1.7;
}
.cast-active {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 14px;
  padding: 10px 12px;
  border: 1px solid var(--c-border);
  border-radius: 8px;
  background: var(--c-surface-2);
  color: var(--c-text);
  font-size: 13px;
}
.cast-active strong {
  color: var(--c-strong);
}
.cast-toolbar {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 10px;
}
.cast-count {
  color: var(--c-muted);
  font-size: 12px;
}
.cast-list {
  display: flex;
  max-height: 260px;
  flex-direction: column;
  gap: 6px;
  overflow-y: auto;
}
.cast-device {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  border: 1px solid var(--c-border);
  border-radius: 8px;
  background: var(--c-surface-2);
  color: var(--c-text);
  cursor: pointer;
  text-align: left;
  transition: border-color 150ms ease-out, background 150ms ease-out;
}
.cast-device:hover {
  border-color: var(--music-accent, rgb(var(--ac-brand-500)));
}
.cast-device.active {
  border-color: var(--music-accent, rgb(var(--ac-brand-500)));
  background: var(--c-fill);
}
.cast-dot {
  width: 8px;
  height: 8px;
  flex-shrink: 0;
  border-radius: 50%;
  background: var(--c-muted);
}
.cast-device.active .cast-dot {
  background: var(--music-accent, rgb(var(--ac-brand-500)));
}
.cast-device-name {
  overflow: hidden;
  flex: 1;
  color: var(--c-strong);
  font-size: 13px;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.cast-device-host {
  color: var(--c-muted);
  font-family: 'JetBrains Mono', Consolas, monospace;
  font-size: 11px;
}
.cast-empty,
.cast-message {
  margin: 10px 0 0;
  color: var(--c-muted);
  font-size: 12px;
}
.cast-message {
  color: var(--c-warn, #e6a23c);
}
@media (prefers-reduced-motion: reduce) {
  .player-bar,
  .player-btn {
    transition: none;
  }
}
</style>

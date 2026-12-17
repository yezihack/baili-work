<script setup lang="ts">
/**
 * 全局播放器条（去抖轻量化精密工坊版）：
 * - 固定稳定 50px 高度，移除旧版 3 秒自动收缩导致的布局高度跳动与 blur(26px) 重度毛玻璃；
 * - 仍通过外壳 v-show 控制显隐，隐藏界面时 <audio> 保持挂载，音频播放与本地续播不中断。
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import {
  DArrowLeft,
  DArrowRight,
  Headset,
  List,
  Mute,
  Star,
  StarFilled,
  VideoPause,
  VideoPlay,
  WarningFilled,
} from '@element-plus/icons-vue'

import { useI18n } from '@/i18n'
import { useMusicPlayerStore } from '@/stores/musicPlayer'
import { useThemeStore } from '@/stores/theme'
import { extractCoverAccent } from '@/utils/musicAccent'
import { formatTime } from '@/utils/musicFormat'
import { playModeMeta } from '@/utils/musicPlayMode'
import CastIcon from './CastIcon.vue'
import MusicQueuePanel from './MusicQueuePanel.vue'

const { t } = useI18n()
const player = useMusicPlayerStore()
const theme = useThemeStore()

const audioRef = ref<HTMLAudioElement | null>(null)
const seeking = ref(false)
const previewTime = ref(0)
const queueOpen = ref(false)
const castOpen = ref(false)
let dlnaTimer: ReturnType<typeof setInterval> | null = null
const FALLBACK_ACCENT = 'rgb(var(--ac-brand-500))'

const displayTime = computed(() => (seeking.value ? previewTime.value : player.currentTime))
const sliderMax = computed(() => player.duration || 1)
const modeMeta = computed(() => playModeMeta(player.playMode))
const visibleLikeMessage = computed(() => (player.message ? '' : player.likeMessage))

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

function flushOnExit(): void {
  player.flushPlayback()
}

onMounted(() => {
  player.attachAudio(audioRef.value)
  void player.restorePlayback()
  void player.loadLikedState()
  dlnaTimer = setInterval(() => {
    void player.syncDLNAStatus()
  }, 4000)
  window.addEventListener('pagehide', flushOnExit)
  window.addEventListener('beforeunload', flushOnExit)
})

onBeforeUnmount(() => {
  flushOnExit()
  window.removeEventListener('pagehide', flushOnExit)
  window.removeEventListener('beforeunload', flushOnExit)
  player.detachAudio()
  if (dlnaTimer) clearInterval(dlnaTimer)
  applyAccent(FALLBACK_ACCENT)
})
</script>

<template>
  <div
    class="player-bar"
    :aria-busy="player.loading"
    :aria-label="t('music.bar.aria')"
  >
    <audio
      ref="audioRef"
      preload="metadata"
      @timeupdate="onTime"
      @loadedmetadata="onMeta"
      @ended="player.onEnded()"
      @play="player.setPlaying(true)"
      @pause="player.setPlaying(false)"
    />

    <div v-if="player.message" class="player-message" role="alert" aria-live="polite">
      <el-icon><WarningFilled /></el-icon>
      <span>{{ player.message }}</span>
    </div>
    <div
      v-else-if="visibleLikeMessage"
      class="player-message like-message"
      role="status"
      aria-live="polite"
      @click="player.clearLikeMessage()"
    >
      <el-icon><StarFilled /></el-icon>
      <span>{{ visibleLikeMessage }}</span>
    </div>

    <div class="bar-body">
      <div class="player-cover-info">
        <div class="cover music-cover">
          <img
            v-if="player.coverURL"
            :src="player.coverURL"
            :alt="t('music.common.albumCoverAlt', { title: player.currentTrack?.title || t('music.common.currentTrack') })"
          />
          <div v-else class="cover-placeholder" aria-hidden="true">
            <el-icon :size="16"><Headset /></el-icon>
          </div>
        </div>
        <div class="min-w-0">
          <p class="track-title">{{ player.currentTrack?.title || t('music.bar.idleTitle') }}</p>
          <p class="track-artist">
            {{ player.currentTrack?.artist || t('music.bar.idleHint') }}
            <span v-if="player.dlnaCasting" class="cast-inline">{{ t('music.bar.castingBadge') }}</span>
          </p>
        </div>
      </div>

      <div class="player-center">
        <div class="transport" role="group" :aria-label="t('music.common.controls')">
          <button
            class="music-icon-btn"
            type="button"
            :aria-label="t('music.common.prev')"
            :disabled="!player.hasPrev"
            @click="player.prev()"
          >
            <el-icon :size="15"><DArrowLeft /></el-icon>
          </button>
          <button
            class="play-btn"
            type="button"
            :aria-label="player.isPlaying ? t('music.common.pause') : t('music.common.play')"
            :disabled="!player.hasTrack"
            @click="player.togglePlay()"
          >
            <el-icon :size="16"><VideoPause v-if="player.isPlaying" /><VideoPlay v-else /></el-icon>
          </button>
          <button
            class="music-icon-btn"
            type="button"
            :aria-label="t('music.common.next')"
            :disabled="!player.hasNext"
            @click="player.next()"
          >
            <el-icon :size="15"><DArrowRight /></el-icon>
          </button>
        </div>

        <div class="progress-row">
          <span class="time-label">{{ formatTime(player.currentTime) }}</span>
          <el-slider
            class="music-slider progress-slider"
            :model-value="displayTime"
            :min="0"
            :max="sliderMax"
            :step="0.1"
            :show-tooltip="false"
            :disabled="!player.hasTrack"
            :aria-label="t('music.common.progress')"
            @input="onSeekInput"
            @change="onSeekCommit"
          />
          <span class="time-label">{{ formatTime(player.duration) }}</span>
        </div>
      </div>

      <div class="player-right">
        <div class="volume-row" :class="{ 'is-casting': player.dlnaCasting }">
          <el-icon class="volume-icon" :size="14"><Mute /></el-icon>
          <el-slider
            class="music-slider volume-slider"
            :model-value="player.volume"
            :min="0"
            :max="1"
            :step="0.01"
            :show-tooltip="false"
            :aria-label="t('music.common.volume')"
            @input="player.setVolume"
          />
        </div>

        <el-tooltip
          :content="player.currentTrack && player.isLiked(player.currentTrack.id) ? t('music.like.unlike') : t('music.like.likeCurrent')"
          placement="top"
          :show-after="260"
        >
          <button
            class="music-icon-btn like-btn"
            :class="{ 'is-liked': player.currentTrack && player.isLiked(player.currentTrack.id) }"
            type="button"
            :disabled="!player.hasTrack"
            :aria-label="player.currentTrack && player.isLiked(player.currentTrack.id) ? t('music.like.unlike') : t('music.like.likeThis')"
            :aria-pressed="!!(player.currentTrack && player.isLiked(player.currentTrack.id))"
            @click="player.currentTrack && player.toggleLike(player.currentTrack)"
          >
            <el-icon :size="15">
              <StarFilled v-if="player.currentTrack && player.isLiked(player.currentTrack.id)" />
              <Star v-else />
            </el-icon>
          </button>
        </el-tooltip>

        <el-tooltip :content="t('music.mode.tooltipClick', { label: modeMeta.label })" placement="top" :show-after="260">
          <button
            class="music-icon-btn mode-btn"
            :class="{ 'is-active': player.playMode !== 'sequence' }"
            type="button"
            :aria-label="t('music.mode.ariaCurrent', { label: modeMeta.label })"
            @click="player.cyclePlayMode()"
          >
            <el-icon :size="15"><component :is="modeMeta.icon" /></el-icon>
            <span v-if="player.playMode === 'repeat-one'" class="mode-one" aria-hidden="true">1</span>
          </button>
        </el-tooltip>

        <el-tooltip :content="t('music.common.viewQueue')" placement="top" :show-after="260">
          <button class="music-icon-btn" type="button" :aria-label="t('music.common.viewQueue')" @click="queueOpen = true">
            <el-icon :size="15"><List /></el-icon>
          </button>
        </el-tooltip>

        <el-tooltip :content="player.dlnaCasting ? t('music.bar.castTipActive') : t('music.bar.castTip')" placement="top" :show-after="260">
          <button
            class="music-icon-btn"
            :class="{ 'is-active': player.dlnaCasting }"
            type="button"
            :aria-label="t('music.bar.castTip')"
            @click="openCastDialog"
          >
            <CastIcon :size="15" />
          </button>
        </el-tooltip>
      </div>
    </div>

    <el-drawer v-model="queueOpen" :title="t('music.common.playQueue')" size="400px" append-to-body class="music-queue-drawer">
      <MusicQueuePanel />
    </el-drawer>

    <el-dialog v-model="castOpen" :title="t('music.bar.castDialogTitle')" width="460px" append-to-body>
      <div class="cast-hint">
        {{ t('music.bar.castHint') }}
      </div>

      <div v-if="player.dlnaCasting" class="cast-active">
        <span>{{ t('music.bar.castingTo') }} <strong>{{ player.dlnaDeviceName }}</strong></span>
        <el-button size="small" @click="player.stopCast()">{{ t('music.bar.disconnectCast') }}</el-button>
      </div>

      <div class="cast-toolbar">
        <el-button size="small" :loading="player.dlnaScanning" @click="player.scanDLNADevices()">
          {{ t('music.bar.scanDevices') }}
        </el-button>
        <span v-if="player.dlnaDevices.length" class="cast-count">{{ t('music.bar.deviceCount', { count: player.dlnaDevices.length }) }}</span>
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
      <p v-else-if="!player.dlnaScanning" class="cast-empty">{{ t('music.bar.noDevicesYet') }}</p>

      <p v-if="player.dlnaMessage" class="cast-message" role="alert">{{ player.dlnaMessage }}</p>

      <template #footer>
        <el-button @click="castOpen = false">{{ t('common.close') }}</el-button>
        <el-button
          type="primary"
          :disabled="!player.dlnaDeviceID || !player.hasTrack || player.dlnaScanning"
          :loading="player.dlnaScanning"
          @click="onCast"
        >
          {{ t('music.bar.castPlayBtn') }}
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.player-bar {
  position: relative;
  display: flex;
  height: 50px;
  flex-shrink: 0;
  align-items: center;
  border-top: 1px solid var(--c-border-soft);
  background: var(--c-surface);
}

.bar-body {
  display: flex;
  width: 100%;
  height: 100%;
  min-width: 0;
  align-items: center;
  gap: 16px;
  padding: 0 14px;
}

.player-bar audio {
  display: none;
}

.player-message {
  position: absolute;
  left: 50%;
  bottom: calc(100% + 8px);
  display: flex;
  align-items: center;
  gap: 6px;
  max-width: 90%;
  padding: 6px 12px;
  border-radius: 8px;
  border: 1px solid var(--c-border-strong);
  background: var(--c-elevated);
  box-shadow: var(--c-shadow-panel);
  color: var(--c-text);
  font-size: 12px;
  transform: translateX(-50%);
}

.player-cover-info {
  display: flex;
  width: 230px;
  min-width: 0;
  align-items: center;
  gap: 10px;
}

.cover {
  width: 34px;
  height: 34px;
  flex-shrink: 0;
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
  font-size: 12.5px;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.track-artist {
  overflow: hidden;
  margin-top: 1px;
  color: var(--c-muted);
  font-size: 11px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.player-center {
  display: flex;
  flex: 1;
  min-width: 0;
  align-items: center;
  gap: 12px;
}

.transport {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  gap: 4px;
}

.play-btn {
  display: inline-flex;
  width: 28px;
  height: 28px;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  border: 0;
  border-radius: 9999px;
  background: var(--c-strong);
  color: var(--c-bg);
  cursor: pointer;
  transition: opacity 140ms ease;
}

.play-btn:hover:not(:disabled) {
  opacity: 0.88;
}

.play-btn:disabled {
  opacity: 0.36;
  cursor: not-allowed;
}

.progress-row {
  display: flex;
  flex: 1;
  min-width: 0;
  align-items: center;
  gap: 8px;
}

.progress-slider {
  flex: 1;
  min-width: 0;
}

.time-label {
  min-width: 32px;
  color: var(--c-muted);
  font-family: 'Cascadia Mono', 'JetBrains Mono', Consolas, ui-monospace, monospace;
  font-size: 10.5px;
  font-variant-numeric: tabular-nums;
  text-align: center;
}

.player-right {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  gap: 4px;
}

.volume-row {
  display: flex;
  width: 108px;
  align-items: center;
  gap: 6px;
  margin-right: 4px;
  color: var(--c-muted);
}

.volume-icon {
  flex-shrink: 0;
}

.volume-slider {
  flex: 1;
  min-width: 0;
}

.volume-row.is-casting {
  opacity: 0.6;
}

.mode-btn {
  position: relative;
}

.mode-btn.is-active,
.like-btn.is-liked {
  color: var(--music-accent);
}

.mode-one {
  position: absolute;
  right: 2px;
  bottom: 1px;
  color: var(--music-accent);
  font-size: 8px;
  font-weight: 700;
  line-height: 1;
}

.like-message {
  cursor: pointer;
}

.like-message .el-icon {
  color: var(--music-accent);
}

.cast-inline {
  margin-left: 4px;
  color: var(--music-accent);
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
  padding: 9px 12px;
  border: 1px solid var(--c-border);
  border-radius: 8px;
  background: var(--c-surface-2);
  color: var(--c-text);
  cursor: pointer;
  text-align: left;
  transition: border-color 140ms ease, background 140ms ease;
}

.cast-device:hover,
.cast-device.active {
  border-color: var(--music-accent);
}

.cast-device.active {
  background: var(--music-accent-tint);
}

.cast-dot {
  width: 7px;
  height: 7px;
  flex-shrink: 0;
  border-radius: 50%;
  background: var(--c-muted);
}

.cast-device.active .cast-dot {
  background: var(--music-accent);
}

.cast-device-name {
  overflow: hidden;
  flex: 1;
  color: var(--c-strong);
  font-size: 12.5px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.cast-device-host {
  color: var(--c-muted);
  font-family: 'Cascadia Mono', 'JetBrains Mono', Consolas, ui-monospace, monospace;
  font-size: 11px;
}

.cast-empty,
.cast-message {
  margin: 10px 0 0;
  color: var(--c-muted);
  font-size: 12px;
}

.cast-message {
  color: var(--c-warning);
}

@media (max-width: 1024px) {
  .volume-row {
    display: none;
  }
  .player-cover-info {
    width: 190px;
  }
}
</style>

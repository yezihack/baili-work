<script setup lang="ts">
/**
 * 全局播放器条：挂载在外壳布局中，切换选项卡不销毁，播放不中断。
 *
 * 封面 / 曲名 / 歌手 + 播放控制 + 进度拖拽 + 音量调节。状态全部来自
 * Pinia 播放器 store；失败文案由 Go 绑定边界给出，这里只负责呈现与恢复动作。
 * 视觉采用 macOS Music 底部播放条的通透材质与克制控件。
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import {
  DArrowLeft,
  DArrowRight,
  Headset,
  List,
  Lock,
  Mute,
  Star,
  StarFilled,
  Unlock,
  VideoPause,
  VideoPlay,
  WarningFilled,
} from '@element-plus/icons-vue'

import { useMusicPlayerStore } from '@/stores/musicPlayer'
import { useThemeStore } from '@/stores/theme'
import { extractCoverAccent } from '@/utils/musicAccent'
import { formatTime } from '@/utils/musicFormat'
import { playModeMeta } from '@/utils/musicPlayMode'
import CastIcon from './CastIcon.vue'
import MusicQueuePanel from './MusicQueuePanel.vue'

const player = useMusicPlayerStore()
const theme = useThemeStore()

const audioRef = ref<HTMLAudioElement | null>(null)
const seeking = ref(false)
const previewTime = ref(0)
/** 队列抽屉开关，队列状态由播放器 store 持有 */
const queueOpen = ref(false)
/** DLNA 投屏设备选择弹窗 */
const castOpen = ref(false)
let dlnaTimer: ReturnType<typeof setInterval> | null = null
const FALLBACK_ACCENT = 'rgb(var(--ac-brand-500))'

const displayTime = computed(() => (seeking.value ? previewTime.value : player.currentTime))
const sliderMax = computed(() => player.duration || 1)
/** 播放模式按钮的图标与文案，随 store 的模式切换更新 */
const modeMeta = computed(() => playModeMeta(player.playMode))
/** 红心提示（含云端同步降级说明），与播放错误提示互斥展示。 */
const visibleLikeMessage = computed(() => (player.message ? '' : player.likeMessage))

// 自动收缩：未锁定时鼠标离开播放条 3 秒后收起为细条，移回细条即浮现；锁定则常驻展开。
const AUTO_COLLAPSE_MS = 3000
const idleCollapsed = ref(false)
let idleTimer: ReturnType<typeof setTimeout> | null = null
/** 是否展开完整播放条：锁定常驻，或未处于自动收起状态。 */
const barExpanded = computed(() => player.barLocked || !idleCollapsed.value)

function clearIdleTimer(): void {
  if (idleTimer) {
    clearTimeout(idleTimer)
    idleTimer = null
  }
}

/** 鼠标进入播放条（含收起态细条）：取消倒计时并展开。 */
function onBarEnter(): void {
  clearIdleTimer()
  idleCollapsed.value = false
}

/** 鼠标离开播放条：未锁定时 3 秒后自动收起。 */
function onBarLeave(): void {
  clearIdleTimer()
  if (player.barLocked) return
  idleTimer = setTimeout(() => {
    idleTimer = null
    idleCollapsed.value = true
  }, AUTO_COLLAPSE_MS)
}

// 锁定后始终展开；解锁后不自行倒计时，等下一次鼠标离开再重新计时。
watch(
  () => player.barLocked,
  (locked) => {
    clearIdleTimer()
    if (locked) idleCollapsed.value = false
  },
)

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

/** 应用退出 / 页面隐藏时把最新进度立即落盘，减少重启后的进度回退。 */
function flushOnExit(): void {
  player.flushPlayback()
}

onMounted(() => {
  player.attachAudio(audioRef.value)
  // 音频元素就绪后恢复上次的队列、曲目与进度；失败时保留队列让用户点播放重试。
  void player.restorePlayback()
  // 加载本地红心状态，供播放器条与各页面的红心按钮共用。
  void player.loadLikedState()
  // 投屏期间定时同步音箱上报的进度；未投屏时 store 内部直接返回，无网络开销。
  dlnaTimer = setInterval(() => {
    void player.syncDLNAStatus()
  }, 4000)
  window.addEventListener('pagehide', flushOnExit)
  window.addEventListener('beforeunload', flushOnExit)
  // 启动后若鼠标不在播放条上，3 秒后自动收起。
  onBarLeave()
})

onBeforeUnmount(() => {
  flushOnExit()
  window.removeEventListener('pagehide', flushOnExit)
  window.removeEventListener('beforeunload', flushOnExit)
  player.detachAudio()
  clearIdleTimer()
  if (dlnaTimer) clearInterval(dlnaTimer)
  applyAccent(FALLBACK_ACCENT)
})
</script>

<template>
  <div
    class="player-bar"
    :class="{ 'is-collapsed': !barExpanded, 'is-locked': player.barLocked }"
    :aria-busy="player.loading"
    aria-label="全局音乐播放器"
    @mouseenter="onBarEnter"
    @mouseleave="onBarLeave"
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

    <!-- 错误提示：图标 + 文案，role=alert 让读屏软件播报，不靠颜色单独表达 -->
    <div v-if="player.message" class="player-message music-glass" role="alert" aria-live="polite">
      <el-icon><WarningFilled /></el-icon>
      <span>{{ player.message }}</span>
    </div>
    <div v-else-if="visibleLikeMessage" class="player-message like-message music-glass" role="status" aria-live="polite" @click="player.clearLikeMessage()">
      <el-icon><StarFilled /></el-icon>
      <span>{{ visibleLikeMessage }}</span>
    </div>

    <!-- 展开态：完整播放控制。收缩态只保留锁把手，audio 元素始终挂载不中断 -->
    <div v-if="barExpanded" class="bar-body">
      <div class="player-cover-info">
        <div class="cover music-cover">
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
        <div class="transport" role="group" aria-label="播放控制">
          <button
            class="music-icon-btn"
            type="button"
            aria-label="上一首"
            :disabled="!player.hasPrev"
            @click="player.prev()"
          >
            <el-icon :size="18"><DArrowLeft /></el-icon>
          </button>
          <button
            class="play-btn"
            type="button"
            :aria-label="player.isPlaying ? '暂停' : '播放'"
            :disabled="!player.hasTrack"
            @click="player.togglePlay()"
          >
            <el-icon :size="20"><VideoPause v-if="player.isPlaying" /><VideoPlay v-else /></el-icon>
          </button>
          <button
            class="music-icon-btn"
            type="button"
            aria-label="下一首"
            :disabled="!player.hasNext"
            @click="player.next()"
          >
            <el-icon :size="18"><DArrowRight /></el-icon>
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
            aria-label="播放进度"
            @input="onSeekInput"
            @change="onSeekCommit"
          />
          <span class="time-label">{{ formatTime(player.duration) }}</span>
        </div>
      </div>

      <div class="volume-row" :class="{ 'is-casting': player.dlnaCasting }">
        <el-icon class="volume-icon" :size="16"><Mute /></el-icon>
        <el-slider
          class="music-slider volume-slider"
          :model-value="player.volume"
          :min="0"
          :max="1"
          :step="0.01"
          :show-tooltip="false"
          aria-label="音量"
          @input="player.setVolume"
        />
      </div>

      <!-- 红心：喜欢 / 取消喜欢当前曲目，本地为准、尽力同步云端 -->
      <el-tooltip
        :content="player.currentTrack && player.isLiked(player.currentTrack.id) ? '取消喜欢当前曲目' : '喜欢当前曲目'"
        placement="top"
        :show-after="300"
      >
        <button
          class="music-icon-btn utility-btn like-btn"
          :class="{ 'is-liked': player.currentTrack && player.isLiked(player.currentTrack.id) }"
          type="button"
          :disabled="!player.hasTrack"
          :aria-label="player.currentTrack && player.isLiked(player.currentTrack.id) ? '取消喜欢' : '喜欢这首曲目'"
          :aria-pressed="!!(player.currentTrack && player.isLiked(player.currentTrack.id))"
          @click="player.currentTrack && player.toggleLike(player.currentTrack)"
        >
          <el-icon :size="18"><StarFilled v-if="player.currentTrack && player.isLiked(player.currentTrack.id)" /><Star v-else /></el-icon>
        </button>
      </el-tooltip>

      <!-- 播放模式：紧邻红心，点击在顺序 / 循环 / 随机 / 单曲循环之间循环，设置会被本地记忆 -->
      <el-tooltip :content="`播放模式：${modeMeta.label}（点击切换）`" placement="top" :show-after="300">
        <button
          class="music-icon-btn utility-btn mode-btn"
          :class="{ 'is-active': player.playMode !== 'sequence' }"
          type="button"
          :aria-label="`播放模式：${modeMeta.label}，点击切换到下一种`"
          @click="player.cyclePlayMode()"
        >
          <el-icon :size="18"><component :is="modeMeta.icon" /></el-icon>
          <span v-if="player.playMode === 'repeat-one'" class="mode-one" aria-hidden="true">1</span>
        </button>
      </el-tooltip>

      <!-- 队列入口：抽屉里可查看与拖拽排序本地播放队列；图标与播放页队列按钮统一为 List -->
      <el-tooltip content="查看播放队列" placement="top" :show-after="300">
        <button class="music-icon-btn utility-btn" type="button" aria-label="查看播放队列" @click="queueOpen = true">
          <el-icon :size="18"><List /></el-icon>
        </button>
      </el-tooltip>
      <el-tooltip :content="player.dlnaCasting ? '投屏设置（正在投屏）' : '投屏到音箱'" placement="top" :show-after="300">
        <button
          class="music-icon-btn utility-btn"
          :class="{ 'is-active': player.dlnaCasting }"
          type="button"
          :aria-label="player.dlnaCasting ? '投屏设置（当前正在投屏）' : '投屏到小爱音箱'"
          @click="openCastDialog"
        >
          <CastIcon :size="18" />
        </button>
      </el-tooltip>

      <!-- 锁定播放条：锁定后无曲目也常驻展开，未锁定时按有无曲目自动收缩 -->
      <el-tooltip
        :content="player.barLocked ? '解除锁定（无音乐时自动收起）' : '锁定播放条（始终显示）'"
        placement="top"
        :show-after="300"
      >
        <button
          class="music-icon-btn utility-btn lock-btn"
          :class="{ 'is-locked': player.barLocked }"
          type="button"
          :aria-label="player.barLocked ? '解除播放条锁定' : '锁定播放条常驻显示'"
          :aria-pressed="player.barLocked"
          @click="player.toggleBarLock()"
        >
          <el-icon :size="18"><Lock v-if="player.barLocked" /><Unlock v-else /></el-icon>
        </button>
      </el-tooltip>

      <el-drawer v-model="queueOpen" title="播放队列" size="420px" append-to-body class="music-queue-drawer">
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

    <div v-else class="bar-handle">
      <button
        class="bar-handle-btn"
        type="button"
        aria-label="锁定播放条，使其始终显示"
        @click="player.toggleBarLock()"
      >
        <el-icon :size="13"><Unlock /></el-icon>
        <span>锁定播放条</span>
      </button>
    </div>
  </div>
</template>

<style scoped>
.player-bar {
  position: relative;
  display: flex;
  height: 76px;
  flex-shrink: 0;
  align-items: center;
  border-top: 1px solid var(--music-glass-border);
  background: var(--music-glass-strong);
  box-shadow: 0 -18px 50px -36px rgb(15 23 42 / 0.5), inset 0 1px 0 rgb(255 255 255 / 0.06);
  backdrop-filter: blur(26px) saturate(160%);
  -webkit-backdrop-filter: blur(26px) saturate(160%);
  transition: height var(--music-motion) var(--music-ease-soft), background 200ms var(--music-ease),
    border-color 200ms var(--music-ease);
}
/* 无曲目且未锁定时收缩为细条，只留居中的锁把手 */
.player-bar.is-collapsed {
  height: 26px;
  justify-content: center;
}
/* 展开内容：把原播放器条的 flex 布局下沉一层；overflow 收住过渡期的内容溢出 */
.bar-body {
  display: flex;
  width: 100%;
  height: 100%;
  min-width: 0;
  align-items: center;
  gap: 20px;
  overflow: hidden;
  padding: 0 22px;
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
  padding: 7px 13px;
  border-radius: 10px;
  color: var(--c-text);
  font-size: 12px;
  transform: translateX(-50%);
}
/* 收缩态：居中的胶囊锁把手，点一下即锁定常驻展开 */
.bar-handle {
  display: flex;
  width: 100%;
  height: 100%;
  align-items: center;
  justify-content: center;
}
.bar-handle-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 3px 12px;
  border: 1px solid var(--music-glass-border);
  border-radius: var(--music-radius-control);
  background: var(--music-accent-wash);
  color: var(--c-muted);
  font-size: 11px;
  line-height: 1;
  cursor: pointer;
  transition: color 160ms var(--music-ease), border-color 160ms var(--music-ease),
    background 160ms var(--music-ease);
}
.bar-handle-btn:hover {
  border-color: var(--music-accent);
  background: var(--music-accent-tint);
  color: var(--music-accent);
}
.bar-handle-btn:focus-visible {
  outline: 2px solid var(--music-accent);
  outline-offset: 2px;
}
.player-cover-info {
  display: flex;
  width: 268px;
  min-width: 0;
  align-items: center;
  gap: 12px;
}
.cover {
  width: 48px;
  height: 48px;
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
  font-family: Sora, Manrope, sans-serif;
  font-size: 13.5px;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.track-artist {
  overflow: hidden;
  margin-top: 2px;
  color: var(--c-muted);
  font-size: 11.5px;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.player-center {
  display: flex;
  flex: 1;
  min-width: 0;
  flex-direction: column;
  align-items: center;
  gap: 2px;
}
.transport {
  display: flex;
  align-items: center;
  gap: 8px;
}
.play-btn {
  display: inline-flex;
  width: 34px;
  height: 34px;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  border: 0;
  border-radius: 50%;
  background: var(--c-strong);
  color: var(--c-bg);
  cursor: pointer;
  transition: transform 160ms var(--music-ease), filter 160ms ease;
}
.play-btn:hover:not(:disabled) {
  filter: brightness(1.12);
}
.play-btn:active:not(:disabled) {
  transform: scale(0.94);
}
.play-btn:disabled {
  opacity: 0.36;
  cursor: not-allowed;
}
.play-btn:focus-visible {
  outline: 2px solid var(--music-accent);
  outline-offset: 3px;
}
.progress-row {
  display: flex;
  width: min(100%, 560px);
  align-items: center;
  gap: 10px;
}
.progress-slider {
  flex: 1;
  min-width: 0;
}
.time-label {
  min-width: 34px;
  color: var(--c-muted);
  font-family: 'JetBrains Mono', Consolas, monospace;
  font-size: 10.5px;
  font-variant-numeric: tabular-nums;
  text-align: center;
}
.volume-row {
  display: flex;
  width: 142px;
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
}
.volume-row.is-casting {
  opacity: 0.62;
}
.mode-btn {
  position: relative;
}
.mode-btn.is-active {
  color: var(--music-accent);
}
.mode-one {
  position: absolute;
  right: 2px;
  bottom: 0;
  color: var(--music-accent);
  font-size: 9px;
  font-weight: 700;
  line-height: 1;
}
.utility-btn {
  width: 32px;
  height: 32px;
}
.like-btn.is-liked {
  color: var(--music-accent);
}
.lock-btn.is-locked {
  color: var(--music-accent);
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
  border-radius: 10px;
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
  border-radius: 10px;
  background: var(--c-surface-2);
  color: var(--c-text);
  cursor: pointer;
  text-align: left;
  transition: border-color 150ms var(--music-ease), background 150ms var(--music-ease);
}
.cast-device:hover {
  border-color: var(--music-accent);
}
.cast-device.active {
  border-color: var(--music-accent);
  background: var(--music-accent-tint);
}
.cast-dot {
  width: 8px;
  height: 8px;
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
  color: var(--c-warning);
}
@media (max-width: 1080px) {
  .volume-row {
    display: none;
  }
  .player-cover-info {
    width: 220px;
  }
}
@media (prefers-reduced-transparency: reduce) {
  .player-bar {
    background: var(--c-surface);
    backdrop-filter: none;
    -webkit-backdrop-filter: none;
  }
}
@media (prefers-reduced-motion: reduce) {
  .player-bar,
  .play-btn,
  .bar-handle-btn {
    transition: none;
  }
}
</style>

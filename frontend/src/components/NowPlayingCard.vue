<script setup lang="ts">
/**
 * 仪表盘「正在播放卡」：音乐模块播放状态的只读快照与快捷入口。
 *
 * 曲目、播放中、进度与控制方法全部取自 Pinia 播放器 store，本组件不持有
 * 独立播放状态；本地只保留登录态视图数据，用于决定展示「播放快照 /
 * 登录引导 / 凭证失效」三种视图之一（口径见 GLOSSARY「正在播放卡」）。
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import {
  ArrowRight,
  DArrowRight,
  Headset,
  Loading,
  Search,
  Setting,
  VideoPause,
  VideoPlay,
  WarningFilled,
} from '@element-plus/icons-vue'

import { musicLoginState } from '@/api/backend'
import { useI18n } from '@/i18n'
import { useMusicPlayerStore } from '@/stores/musicPlayer'
import { useNavigationStore } from '@/stores/navigation'
import { useTabsStore } from '@/stores/tabs'
import { MUSIC_REASON, type MusicCredentialState } from '@/types/music'
import { formatTime } from '@/utils/musicFormat'

const { t } = useI18n()
const player = useMusicPlayerStore()
const navStore = useNavigationStore()
const tabsStore = useTabsStore()

const credential = ref<MusicCredentialState>({
  logged_in: false,
  reason: MUSIC_REASON.LOGGED_OUT,
  message: '',
  nickname: '',
  user_id: '',
})
const checking = ref(true)

type ViewState = 'checking' | 'invalid' | 'unavailable' | 'logged-out' | 'no-track' | 'track'

/** 凭证失效优先呈现：播放解析阶段与登录状态查询任一判定失效即视为失效 */
const viewState = computed<ViewState>(() => {
  if (checking.value) return 'checking'
  if (player.reason === MUSIC_REASON.CREDENTIAL_INVALID) return 'invalid'
  if (credential.value.reason === MUSIC_REASON.CREDENTIAL_INVALID) return 'invalid'
  if (credential.value.reason === MUSIC_REASON.UNAVAILABLE) return 'unavailable'
  if (!credential.value.logged_in) return 'logged-out'
  if (!player.hasTrack) return 'no-track'
  return 'track'
})

const playing = computed(() => player.isPlaying)
const progressPercent = computed(() => {
  const d = player.duration
  if (!d || d <= 0) return 0
  return Math.min(100, Math.max(0, (player.currentTime / d) * 100))
})

/** 空态的短标题与说明：图标 + 文案，状态不只靠颜色表达 */
const emptyTitle = computed(() => {
  switch (viewState.value) {
    case 'checking': return t('music.np.checkingTitle')
    case 'invalid': return t('music.np.invalidTitle')
    case 'unavailable': return t('music.np.unavailableTitle')
    case 'logged-out': return t('music.np.loggedOutTitle')
    case 'no-track': return t('music.np.noTrackTitle')
    default: return ''
  }
})

const emptyDesc = computed(() => {
  switch (viewState.value) {
    case 'checking': return t('music.np.checkingDesc')
    case 'invalid': return credential.value.message || t('music.np.invalidDesc')
    case 'unavailable': return credential.value.message || t('music.np.unavailableDesc')
    case 'logged-out': return t('music.np.loggedOutDesc')
    case 'no-track': return t('music.np.noTrackDesc')
    default: return ''
  }
})

async function refreshCredential(): Promise<void> {
  checking.value = true
  try {
    credential.value = await musicLoginState()
  } catch {
    credential.value = {
      logged_in: false,
      reason: MUSIC_REASON.UNAVAILABLE,
      message: '',
      nickname: '',
      user_id: '',
    }
  } finally {
    checking.value = false
  }
}

/** 一键打开音乐模块：直达播放页，封面与逐字歌词在那里完整呈现。 */
function openMusicModule(): void {
  const node = navStore.findByViewKey('music-player')
  if (!node) return
  tabsStore.openFromNode(node, navStore.parentOf(node.id)?.label)
}

/** 去登录 / 重新扫码：设置页内的「音乐凭证」面板是扫码入口 */
function openLogin(): void {
  const node = navStore.findByViewKey('settings')
  if (!node) return
  tabsStore.openFromNode(node, navStore.parentOf(node.id)?.label)
}

/** 页面重新可见时刷新登录态，避免他处登录后仪表盘仍停留在旧态 */
function onVisibility(): void {
  if (document.visibilityState === 'visible') void refreshCredential()
}

onMounted(() => {
  void refreshCredential()
  document.addEventListener('visibilitychange', onVisibility)
})
onBeforeUnmount(() => {
  document.removeEventListener('visibilitychange', onVisibility)
})
</script>

<template>
  <section class="np-card wb-panel" :aria-label="t('music.common.nowPlaying')">
    <!-- 封面取色辉光：与全局 --music-accent 同源，无封面/取色失败时回退品牌琥珀色 -->
    <div class="np-card__glow" aria-hidden="true" />

    <header class="np-card__head">
      <div class="np-card__heading">
        <el-icon :size="15" class="np-card__heading-icon"><Headset /></el-icon>
        <h2 class="wb-section-title">{{ t('music.common.nowPlaying') }}</h2>
        <span
          v-if="viewState === 'track'"
          class="np-chip"
          :class="playing ? 'is-playing' : 'is-paused'"
        >
          <el-icon :size="11"><VideoPlay v-if="playing" /><VideoPause v-else /></el-icon>
          {{ playing ? t('music.common.playing') : t('music.common.paused') }}
        </span>
      </div>
      <button type="button" class="np-open" :title="t('music.np.openMusicTip')" @click="openMusicModule">
        <span>{{ t('music.np.openMusic') }}</span>
        <el-icon :size="13"><ArrowRight /></el-icon>
      </button>
    </header>

    <!-- 有曲目：播放状态的只读快照 -->
    <div v-if="viewState === 'track'" class="np-body">
      <div class="np-cover">
        <img
          :src="player.coverURL"
          :alt="t('music.common.albumCoverAlt', { title: player.currentTrack?.title || t('music.common.currentTrack') })"
        />
      </div>
      <div class="np-meta">
        <p class="np-title" :title="player.currentTrack?.title">
          {{ player.currentTrack?.title || t('music.common.untitledTrack') }}
        </p>
        <p class="np-artist" :title="player.currentTrack?.artist">
          {{ player.currentTrack?.artist || t('music.common.unknownArtist') }}
        </p>
        <div
          class="np-progress"
          role="progressbar"
          :aria-valuenow="Math.round(progressPercent)"
          aria-valuemin="0"
          aria-valuemax="100"
          :aria-label="t('music.common.progress')"
        >
          <div class="np-progress__bar">
            <div class="np-progress__fill" :style="{ width: `${progressPercent}%` }" />
          </div>
          <div class="np-progress__time">
            <span>{{ formatTime(player.currentTime) }}</span>
            <span>{{ formatTime(player.duration) }}</span>
          </div>
        </div>
      </div>
      <div class="np-controls">
        <button
          type="button"
          class="np-btn np-btn--main"
          :aria-label="playing ? t('music.common.pause') : t('music.common.play')"
          :title="playing ? t('music.common.pause') : t('music.common.play')"
          @click="player.togglePlay()"
        >
          <el-icon :size="18"><VideoPause v-if="playing" /><VideoPlay v-else /></el-icon>
        </button>
        <button
          type="button"
          class="np-btn"
          :aria-label="t('music.common.next')"
          :title="t('music.common.next')"
          :disabled="!player.hasNext"
          @click="player.next()"
        >
          <el-icon :size="17"><DArrowRight /></el-icon>
        </button>
      </div>
    </div>

    <!-- 未登录 / 凭证失效 / 暂不可用 / 无曲目：非空白引导态 -->
    <div
      v-else
      class="np-empty"
      :role="viewState === 'invalid' ? 'alert' : 'status'"
      aria-live="polite"
    >
      <div class="np-empty__icon" :class="`is-${viewState}`">
        <el-icon :size="18">
          <Loading v-if="viewState === 'checking'" class="is-spinning" />
          <WarningFilled v-else-if="viewState === 'invalid' || viewState === 'unavailable'" />
          <Headset v-else-if="viewState === 'logged-out'" />
          <Search v-else />
        </el-icon>
      </div>
      <div class="np-empty__text">
        <p class="np-empty__title">{{ emptyTitle }}</p>
        <p class="np-empty__desc">{{ emptyDesc }}</p>
      </div>
      <div class="np-empty__actions">
        <button
          v-if="viewState === 'logged-out'"
          type="button"
          class="np-action"
          @click="openLogin"
        >
          <el-icon :size="13"><Setting /></el-icon>{{ t('music.np.goLogin') }}
        </button>
        <button
          v-else-if="viewState === 'no-track'"
          type="button"
          class="np-action"
          @click="openMusicModule"
        >
          <el-icon :size="13"><ArrowRight /></el-icon>{{ t('music.np.goPlayer') }}
        </button>
        <button
          v-else-if="viewState === 'invalid'"
          type="button"
          class="np-action"
          @click="openLogin"
        >
          <el-icon :size="13"><Setting /></el-icon>{{ t('music.common.rescan') }}
        </button>
      </div>
    </div>
  </section>
</template>

<style scoped>
.np-card {
  position: relative;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  padding: 12px 14px;
  border-radius: 10px;
  border: 1px solid var(--c-border);
  background: var(--c-surface-2);
  box-shadow: var(--c-shadow-card);
  transition: border-color 160ms var(--music-ease);
}
.np-card:hover {
  border-color: var(--c-border-strong);
}

/* 克制的封面点缀线：取代旧版 blur(48px) 径向大辉光，兼顾氛围与零重绘开销 */
.np-card__glow {
  position: absolute;
  inset: 0 auto 0 0;
  width: 2px;
  background: var(--music-accent);
  opacity: 0.72;
  pointer-events: none;
  transition: background 240ms ease;
}

.np-card__head {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}
.np-card__heading {
  display: flex;
  align-items: center;
  gap: 7px;
  min-width: 0;
}
.np-card__heading-icon {
  color: var(--music-accent, rgb(var(--ac-brand-500)));
}
.np-chip {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  padding: 1px 7px;
  border-radius: 999px;
  font-size: 10.5px;
  line-height: 16px;
  white-space: nowrap;
}
.np-chip.is-playing {
  background: var(--c-fill);
  color: var(--c-strong);
}
.np-chip.is-paused {
  background: var(--c-fill-faint);
  color: var(--c-muted);
}

.np-open {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  flex-shrink: 0;
  padding: 5px 10px;
  border: 1px solid var(--c-border-soft);
  border-radius: var(--music-radius-control);
  background: var(--c-surface-2);
  color: var(--c-secondary);
  font-size: 11px;
  cursor: pointer;
  transition: border-color 150ms var(--music-ease), color 150ms var(--music-ease), background 150ms var(--music-ease);
}
.np-open:hover {
  border-color: var(--music-accent, rgb(var(--ac-brand-500)));
  color: var(--c-strong);
}

/* 有曲目：快照主体 */
.np-body {
  position: relative;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 14px;
  margin-block: auto;
}
.np-cover {
  position: relative;
  width: 52px;
  height: 52px;
  flex-shrink: 0;
  border-radius: 8px;
  overflow: hidden;
  background: var(--c-surface-3);
  border: 1px solid var(--c-border-soft);
}
.np-cover img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.np-meta {
  flex: 1;
  min-width: 0;
}
.np-title {
  overflow: hidden;
  color: var(--c-strong);
  font-size: 13.5px;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.np-artist {
  overflow: hidden;
  margin-top: 2px;
  color: var(--c-muted);
  font-size: 11.5px;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.np-progress {
  margin-top: 8px;
}
.np-progress__bar {
  height: 4px;
  border-radius: var(--music-radius-control);
  background: var(--c-fill);
  overflow: hidden;
}
.np-progress__fill {
  height: 100%;
  border-radius: 999px;
  background: var(--music-accent, rgb(var(--ac-brand-500)));
  transition: width 220ms linear;
}
.np-progress__time {
  display: flex;
  justify-content: space-between;
  margin-top: 4px;
  color: var(--c-placeholder);
  font-family: 'JetBrains Mono', Consolas, monospace;
  font-size: 10px;
  font-variant-numeric: tabular-nums;
}
.np-controls {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}
.np-btn {
  display: inline-flex;
  width: 34px;
  height: 34px;
  align-items: center;
  justify-content: center;
  border: 1px solid transparent;
  border-radius: 50%;
  background: transparent;
  color: var(--c-secondary);
  cursor: pointer;
  transition: background 150ms var(--music-ease), color 150ms var(--music-ease), transform 150ms var(--music-ease), border-color 150ms var(--music-ease);
}
.np-btn:hover:not(:disabled) {
  color: var(--c-strong);
  background: var(--c-fill);
}
.np-btn:active:not(:disabled) {
  transform: scale(0.94);
}
.np-btn--main {
  background: var(--c-strong);
  color: var(--c-bg);
}
.np-btn--main:hover:not(:disabled) {
  color: var(--c-bg);
  filter: brightness(1.12);
}
.np-btn:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}

/* 焦点环：键盘可见，取色异常时仍用品牌色兜底 */
.np-open:focus-visible,
.np-btn:focus-visible,
.np-action:focus-visible {
  outline: 2px solid var(--music-accent, rgb(var(--ac-brand-500)));
  outline-offset: 2px;
}

/* 空态 / 引导态 */
.np-empty {
  position: relative;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 12px;
  min-height: 56px;
  margin-block: auto;
}
.np-empty__icon {
  display: inline-flex;
  width: 36px;
  height: 36px;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  border-radius: 9px;
  background: var(--c-fill-faint);
  color: var(--c-muted);
}
.np-empty__icon.is-invalid,
.np-empty__icon.is-unavailable {
  background: rgb(var(--ac-amber-400) / 0.12);
  color: rgb(var(--ac-amber-400));
}
.np-empty__text {
  flex: 1;
  min-width: 0;
}
.np-empty__title {
  color: var(--c-strong);
  font-size: 12.5px;
  font-weight: 600;
}
.np-empty__desc {
  margin-top: 2px;
  color: var(--c-muted);
  font-size: 11px;
  line-height: 1.5;
}
.np-empty__actions {
  flex-shrink: 0;
}
.np-action {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 5px 10px;
  border: 1px solid rgb(var(--ac-brand-500) / 0.4);
  border-radius: 7px;
  background: rgb(var(--ac-brand-500) / 0.1);
  color: rgb(var(--ac-brand-300));
  font-size: 11px;
  cursor: pointer;
  transition: background 150ms ease, border-color 150ms ease;
}
.np-action:hover {
  background: rgb(var(--ac-brand-500) / 0.2);
  border-color: rgb(var(--ac-brand-500) / 0.7);
}

.is-spinning {
  animation: np-spin 1s linear infinite;
}
@keyframes np-spin {
  to {
    transform: rotate(360deg);
  }
}

/* 窄屏：控制区与动作区换行，配合上面的 flex-wrap 避免横向滚动 */
@media (max-width: 560px) {
  .np-body {
    gap: 12px;
  }
  .np-controls {
    width: 100%;
    justify-content: flex-end;
  }
  .np-empty {
    gap: 10px;
  }
  .np-empty__actions {
    width: 100%;
  }
}

/* 尊重减少动态效果设置：关闭装饰动画与过渡，保留状态本身 */
@media (prefers-reduced-motion: reduce) {
  .np-card,
  .np-card__glow,
  .np-open,
  .np-btn,
  .np-progress__fill,
  .np-action,
  .np-empty__icon {
    transition: none;
  }
  .is-spinning {
    animation: none;
  }
}
</style>

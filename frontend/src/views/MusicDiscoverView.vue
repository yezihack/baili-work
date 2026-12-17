<script setup lang="ts">
/**
 * 发现音乐页：热门推荐、个性化推荐（每日推荐 + 私人雷达）与榜单。
 *
 * 数据由曲库服务一次性返回，不落入工作台库（见 ADR-0003）。歌单与榜单卡片
 * 复用歌单详情入口播放；每日推荐曲目直接填入本地播放队列。失败只展示可理解
 * 文案与恢复动作，不白屏、不上抛原始错误。
 */
import { computed, ref } from 'vue'
import { ArrowLeft, Box, Headset, Refresh, VideoPlay, WarningFilled } from '@element-plus/icons-vue'

import { musicDiscover, musicPlayAll, musicPlaylistDetail } from '@/api/backend'
import { useI18n } from '@/i18n'
import { useMusicPlayerStore } from '@/stores/musicPlayer'
import { useTabsStore } from '@/stores/tabs'
import MusicLikeButton from '@/components/MusicLikeButton.vue'
import {
  MUSIC_REASON,
  isMusicErrorReason,
  needsMusicLogin,
  type MusicDiscoveryResult,
  type MusicPlaylistDetailResult,
} from '@/types/music'
import { formatDuration } from '@/utils/musicFormat'

const { t, locale } = useI18n()
const player = useMusicPlayerStore()
const tabs = useTabsStore()

const loading = ref(false)
const result = ref<MusicDiscoveryResult>({
  hot_playlists: [],
  personal_playlists: [],
  daily_tracks: [],
  charts: [],
  reason: '',
  message: '',
})
const errorText = ref('')
const notice = ref('')

const detail = ref<MusicPlaylistDetailResult | null>(null)
const detailLoading = ref(false)
const detailError = ref('')
const playAllLoading = ref(false)

const hasError = computed(() => isMusicErrorReason(result.value.reason))
const needLogin = computed(() => needsMusicLogin(result.value.reason))
const dailyDate = computed(() => {
  const now = new Date()
  const week = t(`music.weekday.${now.getDay()}`)
  return { week, day: now.getDate() }
})

function formatCount(count: number): string {
  const loc = locale.value
  if (loc === 'en') {
    if (count >= 1_000_000_000) return `${(count / 1_000_000_000).toFixed(1)}B`
    if (count >= 1_000_000) return `${(count / 1_000_000).toFixed(1)}M`
    if (count >= 1_000) return `${(count / 1_000).toFixed(1)}K`
    return String(count)
  }
  const yi = loc === 'ja' ? '億' : '亿'
  if (count >= 100_000_000) return `${(count / 100_000_000).toFixed(1)}${yi}`
  if (count >= 10_000) return `${(count / 10_000).toFixed(1)}万`
  return String(count)
}

async function load(): Promise<void> {
  loading.value = true
  errorText.value = ''
  notice.value = ''
  try {
    const res = await musicDiscover()
    result.value = res
    if (hasError.value) errorText.value = res.message || t('music.discover.loadFailed')
  } catch {
    errorText.value = t('music.discover.networkFailed')
    result.value = {
      hot_playlists: [], personal_playlists: [], daily_tracks: [], charts: [],
      reason: MUSIC_REASON.UNAVAILABLE, message: '',
    }
  } finally {
    loading.value = false
  }
}

function backToSections(): void {
  detail.value = null
  detailError.value = ''
}

async function openPlaylist(card: { id: string }): Promise<void> {
  detailLoading.value = true
  detailError.value = ''
  detail.value = null
  try {
    const res = await musicPlaylistDetail(card.id)
    detail.value = res
    if (res.reason !== MUSIC_REASON.OK) detailError.value = res.message || t('music.discover.detailLoadFailed')
  } catch {
    detailError.value = t('music.discover.detailNetworkFailed')
  } finally {
    detailLoading.value = false
  }
}

async function playPlaylist(card: { id: string }): Promise<void> {
  if (playAllLoading.value) return
  playAllLoading.value = true
  notice.value = ''
  try {
    const res = await musicPlayAll(card.id)
    if (res.reason !== MUSIC_REASON.OK) {
      notice.value = res.message || t('music.player.playFailed')
      return
    }
    await player.playAll(res.tracks)
    if (res.first.reason !== MUSIC_REASON.OK) notice.value = res.message
  } catch {
    notice.value = t('music.player.playFailed')
  } finally {
    playAllLoading.value = false
  }
}

async function playDaily(): Promise<void> {
  notice.value = ''
  if (!result.value.daily_tracks.length) return
  await player.playAll(result.value.daily_tracks)
}

function isCurrent(id: string): boolean {
  return player.currentTrack?.id === id
}

function openSettings(): void {
  tabs.open({ key: 'settings', viewKey: 'settings', title: t('nav.view.settings'), icon: 'Tools' })
}

void load()
</script>

<template>
  <div class="music-discover" :aria-label="t('music.discover.title')">
    <header class="page-head">
      <div>
        <h1 class="page-title">{{ t('music.discover.title') }}</h1>
        <p class="page-sub">{{ t('music.discover.subtitle') }}</p>
      </div>
      <button class="music-icon-btn refresh-btn" type="button" :aria-label="t('music.discover.refreshAria')" :title="t('common.refresh')" :disabled="loading" @click="load">
        <el-icon :size="17"><Refresh /></el-icon>
      </button>
    </header>

    <div v-if="hasError" class="notice-card" role="alert" aria-live="polite">
      <el-icon :size="19" class="text-c-warning"><WarningFilled /></el-icon>
      <span>{{ errorText || result.message }}</span>
      <div class="notice-actions">
        <el-button size="small" :icon="Refresh" @click="load">{{ t('common.retry') }}</el-button>
        <el-button v-if="needLogin" size="small" type="primary" @click="openSettings">{{ t('music.common.goLogin') }}</el-button>
      </div>
    </div>
    <div v-else-if="notice" class="notice-card" role="alert" aria-live="polite">
      <el-icon :size="19" class="text-c-warning"><WarningFilled /></el-icon>
      <span>{{ notice }}</span>
    </div>

    <!-- 歌单 / 榜单详情 -->
    <section v-if="detail" class="detail-view">
      <button class="back-btn" type="button" :aria-label="t('music.discover.back')" @click="backToSections">
        <el-icon :size="16"><ArrowLeft /></el-icon>
        <span>{{ t('music.discover.back') }}</span>
      </button>

      <div v-if="detailLoading" class="state-card" aria-busy="true">
        <p class="text-sm text-c-muted">{{ t('music.common.loadingPlaylist') }}</p>
      </div>

      <template v-else>
        <div class="detail-hero music-glass">
          <div class="detail-cover music-cover">
            <img v-if="detail.playlist.cover_url" :src="detail.playlist.cover_url" :alt="t('music.common.coverAlt', { name: detail.playlist.name })" />
            <el-icon v-else :size="42" class="text-c-muted"><Headset /></el-icon>
          </div>
          <div class="min-w-0 detail-meta">
            <p class="detail-kind">{{ t('music.discover.catalogPlaylist') }}</p>
            <h2 class="detail-title">{{ detail.playlist.name }}</h2>
            <p class="detail-count">{{ t('music.common.totalTracks', { count: detail.tracks.length }) }}</p>
            <div class="detail-actions">
              <button class="music-primary-btn" type="button" :disabled="!detail.tracks.length || playAllLoading" @click="playPlaylist(detail.playlist)">
                <el-icon :size="15"><VideoPlay /></el-icon>
                <span>{{ playAllLoading ? t('music.common.playingAll') : t('music.common.playAll') }}</span>
              </button>
              <span class="hint">{{ t('music.common.localQueueHint') }}</span>
            </div>
          </div>
        </div>

        <div v-if="detailError" class="notice-card" role="alert" aria-live="polite">
          <el-icon :size="19" class="text-c-warning"><WarningFilled /></el-icon>
          <span>{{ detailError }}</span>
          <el-button size="small" :icon="Refresh" @click="openPlaylist(detail.playlist)">{{ t('common.retry') }}</el-button>
        </div>

        <div v-if="detail.tracks.length" class="music-track-list detail-tracks" aria-live="polite">
          <div
            v-for="(track, index) in detail.tracks"
            :key="`${track.id}-${index}`"
            class="music-track-row"
            :class="{ 'is-current': isCurrent(track.id) }"
            role="button"
            tabindex="0"
            :aria-label="
              isCurrent(track.id)
                ? t('music.common.nowPlayingTrackAria', { title: track.title, artist: track.artist })
                : t('music.common.playTrackAria', { title: track.title, artist: track.artist })
            "
            @click="player.play(track)"
            @keydown.enter="player.play(track)"
            @keydown.space.prevent="player.play(track)"
          >
            <span class="music-track-index">{{ String(index + 1).padStart(2, '0') }}</span>
            <div class="track-cover music-cover">
              <img v-if="track.cover_url" :src="track.cover_url" :alt="t('music.common.albumCoverAlt', { title: track.title })" loading="lazy" />
              <el-icon v-else :size="18" class="text-c-muted"><Headset /></el-icon>
            </div>
            <div class="min-w-0 flex-1">
              <p class="truncate text-sm font-semibold text-c-strong">{{ track.title }}</p>
              <p class="truncate text-xs text-c-muted">{{ track.artist }} · {{ track.album || t('music.common.unknownAlbum') }}</p>
            </div>
            <span v-if="isCurrent(track.id)" class="now-playing">
              <el-icon :size="14"><VideoPlay /></el-icon>
              <span>{{ t('music.common.nowPlaying') }}</span>
            </span>
            <MusicLikeButton :track="track" compact />
            <span class="music-duration">{{ formatDuration(track.duration_ms) }}</span>
          </div>
        </div>
        <div v-else-if="!detailError" class="state-card">
          <el-icon :size="28" class="text-c-muted"><Box /></el-icon>
          <p class="mt-3 text-sm text-c-strong">{{ t('music.common.emptyPlaylist') }}</p>
        </div>
      </template>
    </section>

    <div v-else aria-live="polite">
      <div v-if="loading" class="grid-section">
        <div v-for="i in 8" :key="i" class="skeleton-card">
          <div class="skeleton-cover" />
          <div class="skeleton-line w-3/4" />
          <div class="skeleton-line w-1/3" />
        </div>
      </div>

      <template v-else>
        <!-- 热门推荐 -->
        <section class="discover-section">
          <div class="section-head">
            <h2 class="music-section-title">{{ t('music.discover.hotTitle') }}</h2>
            <span class="music-section-sub">{{ t('music.discover.hotSub') }}</span>
          </div>
          <div v-if="result.hot_playlists.length" class="card-grid">
            <div
              v-for="card in result.hot_playlists"
              :key="card.id"
              class="discover-card music-card"
              role="button"
              tabindex="0"
              :aria-label="t('music.discover.openPlaylistAria', { name: card.name })"
              @click="openPlaylist(card)"
              @keydown.enter="openPlaylist(card)"
              @keydown.space.prevent="openPlaylist(card)"
            >
              <div class="card-cover music-cover">
                <img v-if="card.cover_url" :src="card.cover_url" :alt="t('music.common.coverAlt', { name: card.name })" loading="lazy" />
                <el-icon v-else :size="32" class="text-c-muted"><Headset /></el-icon>
                <button
                  class="music-play-fab"
                  type="button"
                  :aria-label="t('music.discover.playPlaylistAria', { name: card.name })"
                  @click.stop="playPlaylist(card)"
                ><el-icon :size="16"><VideoPlay /></el-icon></button>
              </div>
              <p class="card-name">{{ card.name }}</p>
              <p class="card-meta">{{ t('music.discover.cardMeta', { plays: formatCount(card.play_count), count: card.track_count }) }}</p>
            </div>
          </div>
          <div v-else class="state-card small">{{ t('music.discover.hotUnavailable') }}</div>
        </section>

        <!-- 个性化推荐 -->
        <section class="discover-section">
          <div class="section-head">
            <h2 class="music-section-title">{{ t('music.discover.personalTitle') }}</h2>
            <span class="music-section-sub">{{ t('music.discover.personalSub') }}</span>
          </div>
          <div class="personal-layout">
            <div class="daily-column">
              <div class="daily-card music-glass">
                <div class="daily-date" aria-hidden="true">
                  <span class="daily-week">{{ dailyDate.week }}</span>
                  <strong>{{ dailyDate.day }}</strong>
                </div>
                <div class="min-w-0">
                  <p class="daily-title">{{ t('music.discover.dailyTitle') }}</p>
                  <p class="daily-desc">{{ t('music.discover.dailyDesc') }}</p>
                  <button class="music-primary-btn daily-play" type="button" :disabled="!result.daily_tracks.length" @click="playDaily">
                    <el-icon :size="14"><VideoPlay /></el-icon>
                    <span>{{ t('music.common.playAll') }}</span>
                  </button>
                </div>
              </div>

              <!-- 曲目紧跟卡片展示，避免被右侧雷达歌单的高度拉到页面底部而看起来空白 -->
              <div v-if="result.daily_tracks.length" class="daily-tracks" aria-live="polite">
                <div
                  v-for="(track, index) in result.daily_tracks.slice(0, 8)"
                  :key="`${track.id}-${index}`"
                  class="daily-track"
                  :class="{ 'is-current': isCurrent(track.id) }"
                  role="button"
                  tabindex="0"
                  :aria-label="t('music.common.playTitleAria', { title: track.title })"
                  @click="player.play(track)"
                  @keydown.enter="player.play(track)"
                  @keydown.space.prevent="player.play(track)"
                >
                  <span class="music-track-index">{{ String(index + 1).padStart(2, '0') }}</span>
                  <img v-if="track.cover_url" :src="track.cover_url" :alt="t('music.common.albumCoverAlt', { title: track.title })" loading="lazy" />
                  <div class="min-w-0 flex-1">
                    <p class="truncate text-xs font-semibold text-c-strong">{{ track.title }}</p>
                    <p class="truncate text-xs text-c-muted">{{ track.artist }}</p>
                  </div>
                  <MusicLikeButton :track="track" compact />
                  <span class="music-duration">{{ formatDuration(track.duration_ms) }}</span>
                </div>
              </div>
              <div v-else class="state-card small">
                <span>{{ t('music.discover.dailyUnavailable') }}</span>
                <el-button size="small" :icon="Refresh" :loading="loading" @click="load">{{ t('common.retry') }}</el-button>
              </div>
            </div>

            <div v-if="result.personal_playlists.length" class="radar-grid">
              <div
                v-for="card in result.personal_playlists"
                :key="card.id"
                class="discover-card music-card"
                role="button"
                tabindex="0"
                :aria-label="t('music.discover.openPlaylistAria', { name: card.name })"
                @click="openPlaylist(card)"
                @keydown.enter="openPlaylist(card)"
                @keydown.space.prevent="openPlaylist(card)"
              >
                <div class="card-cover music-cover">
                  <img v-if="card.cover_url" :src="card.cover_url" :alt="t('music.common.coverAlt', { name: card.name })" loading="lazy" />
                  <el-icon v-else :size="32" class="text-c-muted"><Headset /></el-icon>
                  <button
                    class="music-play-fab"
                    type="button"
                    :aria-label="t('music.discover.playPlaylistAria', { name: card.name })"
                    @click.stop="playPlaylist(card)"
                  ><el-icon :size="16"><VideoPlay /></el-icon></button>
                </div>
                <p class="card-name">{{ card.name }}</p>
                <p class="card-meta">{{ card.description || t('music.common.trackCount', { count: card.track_count }) }}</p>
              </div>
            </div>
            <div v-else class="state-card small">{{ t('music.discover.personalUnavailable') }}</div>
          </div>
        </section>

        <!-- 榜单 -->
        <section class="discover-section">
          <div class="section-head">
            <h2 class="music-section-title">{{ t('music.discover.chartsTitle') }}</h2>
            <span class="music-section-sub">{{ t('music.discover.chartsSub') }}</span>
          </div>
          <div v-if="result.charts.length" class="chart-grid">
            <div
              v-for="(card, index) in result.charts"
              :key="card.id"
              class="chart-card"
              role="button"
              tabindex="0"
              :aria-label="t('music.discover.openChartAria', { name: card.name })"
              @click="openPlaylist(card)"
              @keydown.enter="openPlaylist(card)"
              @keydown.space.prevent="openPlaylist(card)"
            >
              <span class="chart-rank">{{ String(index + 1).padStart(2, '0') }}</span>
              <div class="chart-cover music-cover">
                <img v-if="card.cover_url" :src="card.cover_url" :alt="t('music.common.coverAlt', { name: card.name })" loading="lazy" />
                <el-icon v-else :size="30" class="text-c-muted"><Headset /></el-icon>
              </div>
              <div class="min-w-0">
                <p class="chart-name">{{ card.name }}</p>
                <p class="chart-meta">{{ card.update_frequency || t('music.common.trackCount', { count: card.track_count }) }}</p>
              </div>
              <button
                class="music-play-fab chart-play"
                type="button"
                :aria-label="t('music.discover.playChartAria', { name: card.name })"
                @click.stop="playPlaylist(card)"
              ><el-icon :size="14"><VideoPlay /></el-icon></button>
            </div>
          </div>
          <div v-else class="state-card small">{{ t('music.discover.chartsUnavailable') }}</div>
        </section>
      </template>
    </div>
  </div>
</template>

<style scoped>
.music-discover {
  padding: 24px 30px 40px;
}
.page-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 28px;
}
.page-title {
  color: var(--c-strong);
  font-size: 22px;
  font-weight: 600;
  letter-spacing: -0.02em;
  line-height: 1.2;
}
.page-sub {
  max-width: 680px;
  margin-top: 7px;
  color: var(--c-muted);
  font-size: 12px;
  line-height: 1.6;
}
.refresh-btn {
  margin-top: 2px;
}
.notice-card {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  margin-bottom: 16px;
  padding: 12px 14px;
  border: 1px solid var(--c-border);
  border-radius: 12px;
  background: var(--c-surface-2);
  color: var(--c-text);
  font-size: 13px;
}
.notice-actions {
  display: flex;
  gap: 8px;
}
.discover-section {
  margin-bottom: 34px;
}
.section-head {
  display: flex;
  align-items: baseline;
  gap: 12px;
  margin-bottom: 16px;
}
.card-grid,
.grid-section {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(168px, 1fr));
  gap: 22px 18px;
}
.discover-card {
  width: 100%;
  min-width: 0;
}
.card-cover {
  aspect-ratio: 1;
}
.card-name {
  overflow: hidden;
  margin-top: 11px;
  color: var(--c-strong);
  font-size: 13px;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.card-meta {
  overflow: hidden;
  margin-top: 3px;
  color: var(--c-muted);
  font-size: 11.5px;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.personal-layout {
  display: grid;
  grid-template-columns: minmax(300px, 340px) 1fr;
  gap: 18px;
  align-items: start;
}
.daily-column {
  display: flex;
  min-width: 0;
  flex-direction: column;
  gap: 12px;
}
.daily-card {
  display: flex;
  min-height: 186px;
  gap: 15px;
  padding: 18px;
  border-radius: var(--music-radius-card);
  transition: border-color var(--music-motion) var(--music-ease), box-shadow var(--music-motion) var(--music-ease);
}
.daily-card:hover {
  box-shadow: var(--music-shadow);
}
.daily-date {
  display: flex;
  width: 82px;
  height: 104px;
  flex-shrink: 0;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  border: 1px solid var(--music-glass-border);
  border-radius: 14px;
  background: var(--music-accent-tint);
  color: var(--music-accent);
}
.daily-week {
  font-size: 11px;
  font-weight: 600;
}
.daily-date strong {
  font-size: 34px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  line-height: 1.1;
}
.daily-title {
  color: var(--c-strong);
  font-size: 14.5px;
  font-weight: 600;
}
.daily-desc {
  margin-top: 5px;
  color: var(--c-muted);
  font-size: 11.5px;
  line-height: 1.5;
}
.daily-play {
  margin-top: 14px;
  padding: 7px 14px;
  font-size: 12px;
}
.radar-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(148px, 1fr));
  gap: 18px 14px;
}
.daily-tracks {
  display: flex;
  flex-direction: column;
  gap: 3px;
}
.daily-track {
  position: relative;
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
  padding: 7px 8px;
  border-radius: 9px;
  cursor: pointer;
}
.daily-track:hover {
  background: var(--c-fill-faint);
}
.daily-track.is-current {
  background: var(--music-accent-tint);
}
.daily-track img {
  width: 34px;
  height: 34px;
  flex-shrink: 0;
  border-radius: 7px;
  object-fit: cover;
}
.daily-track:focus-visible,
.chart-card:focus-visible,
.discover-card:focus-visible,
.back-btn:focus-visible {
  outline: 2px solid var(--music-accent);
  outline-offset: 3px;
}
.chart-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
  gap: 8px;
}
.chart-card {
  position: relative;
  display: flex;
  align-items: center;
  gap: 12px;
  min-width: 0;
  padding: 11px 12px;
  border: 1px solid transparent;
  border-radius: var(--music-radius-inner);
  background: var(--music-glass);
  cursor: pointer;
  transition:
    transform var(--music-motion) var(--music-ease-soft),
    border-color var(--music-motion) var(--music-ease),
    box-shadow var(--music-motion) var(--music-ease-soft),
    background var(--music-motion) var(--music-ease);
}
.chart-card:hover {
  transform: translateY(-2px);
  border-color: var(--music-glass-border);
  box-shadow: 0 14px 30px -22px rgb(15 23 42 / 0.55);
}
.chart-rank {
  width: 22px;
  flex-shrink: 0;
  color: var(--c-muted);
  font-family: 'JetBrains Mono', Consolas, monospace;
  font-size: 12px;
  text-align: center;
}
.chart-cover {
  width: 46px;
  height: 46px;
  flex-shrink: 0;
  border-radius: 9px;
}
.chart-name {
  overflow: hidden;
  color: var(--c-strong);
  font-size: 13px;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.chart-meta {
  overflow: hidden;
  margin-top: 2px;
  color: var(--c-muted);
  font-size: 11px;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.chart-play {
  position: static;
  width: 28px;
  height: 28px;
  flex-shrink: 0;
  opacity: 0;
  transform: none;
}
.chart-card:hover .chart-play,
.chart-card:focus-within .chart-play,
.chart-play:focus-visible {
  opacity: 1;
  transform: none;
}
@media (hover: none) {
  .chart-play {
    opacity: 1;
    transform: none;
  }
}
.track-cover {
  width: 40px;
  height: 40px;
  flex-shrink: 0;
  border-radius: 8px;
}
.now-playing {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: var(--music-accent);
  font-size: 11px;
  white-space: nowrap;
}
.back-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 16px;
  padding: 6px 11px;
  border: 1px solid var(--c-border-soft);
  border-radius: var(--music-radius-control);
  background: var(--c-surface-2);
  color: var(--c-secondary);
  font-size: 12px;
  cursor: pointer;
}
.detail-hero {
  position: relative;
  display: flex;
  align-items: flex-start;
  gap: 24px;
  padding: 26px;
  border-radius: var(--music-radius-panel);
  overflow: hidden;
}
.detail-hero::before {
  position: absolute;
  inset: 0;
  background: radial-gradient(420px 220px at 0% 0%, var(--music-accent-wash), transparent 70%);
  content: '';
  pointer-events: none;
}
.detail-cover {
  position: relative;
  width: 172px;
  height: 172px;
  flex-shrink: 0;
}
.detail-meta {
  position: relative;
  padding-top: 12px;
}
.detail-kind {
  color: var(--c-muted);
  font-size: 11px;
}
.detail-title {
  margin-top: 6px;
  color: var(--c-strong);
  font-size: 22px;
  font-weight: 600;
  letter-spacing: -0.02em;
  line-height: 1.25;
}
.detail-count {
  margin-top: 8px;
  color: var(--c-muted);
  font-size: 12px;
}
.detail-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 14px;
  margin-top: 18px;
}
.hint {
  color: var(--c-muted);
  font-size: 11px;
}
.detail-tracks {
  margin-top: 18px;
}
.state-card {
  display: flex;
  min-height: 130px;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  border: 1px dashed var(--c-border);
  border-radius: 14px;
  background: var(--c-surface-2);
  color: var(--c-muted);
  font-size: 12px;
}
.state-card.small {
  min-height: 92px;
}
.skeleton-card {
  padding: 12px 12px 15px;
  border: 1px solid var(--music-glass-border);
  border-radius: var(--music-radius-card);
  background: var(--music-glass);
}
.skeleton-cover {
  aspect-ratio: 1;
  border-radius: var(--music-radius-cover);
}
.skeleton-line,
.skeleton-cover {
  background: linear-gradient(90deg, var(--c-surface-3), var(--c-fill), var(--c-surface-3));
  background-size: 200% 100%;
  animation: shimmer 1.4s ease-in-out infinite;
}
.skeleton-line {
  height: 10px;
  margin-top: 11px;
  border-radius: 5px;
}
@keyframes shimmer {
  0% { background-position: 200% 0; }
  100% { background-position: -200% 0; }
}
@media (max-width: 900px) {
  .personal-layout { grid-template-columns: 1fr; }
}
@media (max-width: 720px) {
  .detail-hero { flex-direction: column; }
  .detail-cover { width: 120px; height: 120px; }
  .page-title { font-size: 25px; }
}
@media (prefers-reduced-motion: reduce) {
  .discover-card,
  .chart-card,
  .music-play-fab { transition: none; }
  .skeleton-line,
  .skeleton-cover { animation: none; }
}
</style>

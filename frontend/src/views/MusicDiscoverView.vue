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
import { useMusicPlayerStore } from '@/stores/musicPlayer'
import { useTabsStore } from '@/stores/tabs'
import {
  MUSIC_REASON,
  isMusicErrorReason,
  needsMusicLogin,
  type MusicDiscoveryResult,
  type MusicPlaylistDetailResult,
} from '@/types/music'
import { formatDuration } from '@/utils/musicFormat'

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
  const week = ['星期日', '星期一', '星期二', '星期三', '星期四', '星期五', '星期六'][now.getDay()]
  return { week, day: now.getDate() }
})

function formatCount(count: number): string {
  if (count >= 100_000_000) return `${(count / 100_000_000).toFixed(1)}亿`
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
    if (hasError.value) errorText.value = res.message || '发现音乐加载失败，请稍后重试'
  } catch {
    errorText.value = '发现音乐加载失败，请检查网络后重试'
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
    if (res.reason !== MUSIC_REASON.OK) detailError.value = res.message || '歌单详情读取失败'
  } catch {
    detailError.value = '歌单详情读取失败，请检查网络后重试'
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
      notice.value = res.message || '播放失败，请稍后重试'
      return
    }
    await player.playAll(res.tracks)
    if (res.first.reason !== MUSIC_REASON.OK) notice.value = res.message
  } catch {
    notice.value = '播放失败，请稍后重试'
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
  tabs.open({ key: 'settings', viewKey: 'settings', title: '基础设置', icon: 'Tools' })
}

void load()
</script>

<template>
  <div class="music-discover" aria-label="发现音乐">
    <header class="page-head">
      <div>
        <h1 class="font-display text-xl font-semibold text-c-strong">发现音乐</h1>
        <p class="mt-1 text-xs text-c-muted">热门推荐、个性化推荐与榜单一次看完；点击卡片查看曲目，点击播放直接加入本地队列。</p>
      </div>
      <el-button size="small" :icon="Refresh" :loading="loading" @click="load">刷新</el-button>
    </header>

    <div v-if="hasError" class="error-card top-error" role="alert" aria-live="polite">
      <el-icon :size="20" class="text-c-warning"><WarningFilled /></el-icon>
      <span>{{ errorText || result.message }}</span>
      <div class="flex gap-2">
        <el-button size="small" :icon="Refresh" @click="load">重试</el-button>
        <el-button v-if="needLogin" size="small" type="primary" @click="openSettings">前往登录</el-button>
      </div>
    </div>
    <div v-else-if="notice" class="error-card top-error" role="alert" aria-live="polite">
      <el-icon :size="20" class="text-c-warning"><WarningFilled /></el-icon>
      <span>{{ notice }}</span>
    </div>

    <!-- 歌单 / 榜单详情 -->
    <section v-if="detail" class="detail-view">
      <button class="back-btn" type="button" aria-label="返回发现音乐" @click="backToSections">
        <el-icon :size="16"><ArrowLeft /></el-icon>
        <span>返回发现音乐</span>
      </button>

      <div v-if="detailLoading" class="state-card" aria-busy="true">
        <p class="text-sm text-c-muted">正在加载歌单…</p>
      </div>

      <template v-else>
        <div class="detail-head">
          <div class="detail-cover">
            <img v-if="detail.playlist.cover_url" :src="detail.playlist.cover_url" :alt="`${detail.playlist.name} 封面`" />
            <el-icon v-else :size="42" class="text-c-muted"><Headset /></el-icon>
          </div>
          <div class="min-w-0 detail-meta">
            <p class="text-xs text-c-muted">曲库歌单</p>
            <h2 class="mt-1 font-display text-lg font-semibold text-c-strong">{{ detail.playlist.name }}</h2>
            <p class="mt-2 text-xs text-c-muted">共 {{ detail.tracks.length }} 首曲目</p>
            <div class="mt-4 flex flex-wrap items-center gap-2">
              <el-button
                type="primary"
                :icon="VideoPlay"
                :loading="playAllLoading"
                :disabled="!detail.tracks.length"
                @click="playPlaylist(detail.playlist)"
              >播放全部</el-button>
              <span class="hint">队列仅在本机会话生效，不影响云端歌单</span>
            </div>
          </div>
        </div>

        <div v-if="detailError" class="error-card" role="alert" aria-live="polite">
          <el-icon :size="20" class="text-c-warning"><WarningFilled /></el-icon>
          <span>{{ detailError }}</span>
          <el-button size="small" :icon="Refresh" @click="openPlaylist(detail.playlist)">重试</el-button>
        </div>

        <div v-if="detail.tracks.length" class="track-list mt-4" aria-live="polite">
          <div
            v-for="(track, index) in detail.tracks"
            :key="`${track.id}-${index}`"
            class="track-row"
            :class="{ 'track-row-current': isCurrent(track.id) }"
            role="button"
            tabindex="0"
            :aria-label="`${isCurrent(track.id) ? '正在播放' : '播放'} ${track.title}，歌手 ${track.artist}`"
            @click="player.play(track)"
            @keydown.enter="player.play(track)"
            @keydown.space.prevent="player.play(track)"
          >
            <span class="track-index">{{ String(index + 1).padStart(2, '0') }}</span>
            <div class="track-cover">
              <img v-if="track.cover_url" :src="track.cover_url" :alt="`${track.title} 专辑封面`" loading="lazy" />
              <el-icon v-else :size="18" class="text-c-muted"><Headset /></el-icon>
            </div>
            <div class="min-w-0 flex-1">
              <p class="truncate text-sm font-semibold text-c-strong">{{ track.title }}</p>
              <p class="truncate text-xs text-c-muted">{{ track.artist }} · {{ track.album || '未知专辑' }}</p>
            </div>
            <span v-if="isCurrent(track.id)" class="now-playing">
              <el-icon :size="14"><VideoPlay /></el-icon>
              <span>正在播放</span>
            </span>
            <span class="duration">{{ formatDuration(track.duration_ms) }}</span>
          </div>
        </div>
        <div v-else-if="!detailError" class="state-card mt-4">
          <el-icon :size="28" class="text-c-muted"><Box /></el-icon>
          <p class="mt-3 text-sm text-c-strong">这张歌单还没有曲目</p>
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
            <h2 class="font-display text-base font-semibold text-c-strong">热门推荐</h2>
            <span class="section-sub">曲库服务当前热门歌单</span>
          </div>
          <div v-if="result.hot_playlists.length" class="card-grid">
            <div
              v-for="(card, index) in result.hot_playlists"
              :key="card.id"
              class="discover-card"
              role="button"
              tabindex="0"
              :aria-label="`打开歌单 ${card.name}`"
              @click="openPlaylist(card)"
              @keydown.enter="openPlaylist(card)"
              @keydown.space.prevent="openPlaylist(card)"
            >
              <div class="card-cover">
                <img v-if="card.cover_url" :src="card.cover_url" :alt="`${card.name} 封面`" loading="lazy" />
                <el-icon v-else :size="32" class="text-c-muted"><Headset /></el-icon>
                <span class="card-rank">{{ String(index + 1).padStart(2, '0') }}</span>
                <button
                  class="card-play"
                  type="button"
                  :aria-label="`播放歌单 ${card.name}`"
                  @click.stop="playPlaylist(card)"
                ><el-icon :size="16"><VideoPlay /></el-icon></button>
              </div>
              <p class="mt-3 truncate text-sm font-semibold text-c-strong">{{ card.name }}</p>
              <p class="mt-1 text-xs text-c-muted">{{ formatCount(card.play_count) }} 次播放 · {{ card.track_count }} 首</p>
            </div>
          </div>
          <div v-else class="state-card small">热门推荐暂不可用</div>
        </section>

        <!-- 个性化推荐 -->
        <section class="discover-section">
          <div class="section-head">
            <h2 class="font-display text-base font-semibold text-c-strong">个性化推荐</h2>
            <span class="section-sub">根据账号收听口味生成</span>
          </div>
          <div class="personal-layout">
            <div class="daily-card">
              <div class="daily-date">
                <span class="daily-week">{{ dailyDate.week }}</span>
                <strong>{{ dailyDate.day }}</strong>
              </div>
              <div class="min-w-0">
                <p class="text-sm font-semibold text-c-strong">每日歌曲推荐</p>
                <p class="mt-1 text-xs text-c-muted">根据你的口味生成，每天更新</p>
                <el-button
                  class="mt-3"
                  size="small"
                  type="primary"
                  :icon="VideoPlay"
                  :disabled="!result.daily_tracks.length"
                  @click="playDaily"
                >播放全部</el-button>
              </div>
            </div>

            <div v-if="result.personal_playlists.length" class="radar-grid">
              <div
                v-for="card in result.personal_playlists"
                :key="card.id"
                class="discover-card"
                role="button"
                tabindex="0"
                :aria-label="`打开歌单 ${card.name}`"
                @click="openPlaylist(card)"
                @keydown.enter="openPlaylist(card)"
                @keydown.space.prevent="openPlaylist(card)"
              >
                <div class="card-cover">
                  <img v-if="card.cover_url" :src="card.cover_url" :alt="`${card.name} 封面`" loading="lazy" />
                  <el-icon v-else :size="32" class="text-c-muted"><Headset /></el-icon>
                  <button
                    class="card-play"
                    type="button"
                    :aria-label="`播放歌单 ${card.name}`"
                    @click.stop="playPlaylist(card)"
                  ><el-icon :size="16"><VideoPlay /></el-icon></button>
                </div>
                <p class="mt-3 truncate text-sm font-semibold text-c-strong">{{ card.name }}</p>
                <p class="mt-1 text-xs text-c-muted">{{ card.description || `${card.track_count} 首曲目` }}</p>
              </div>
            </div>
            <div v-else class="state-card small">个性化歌单暂不可用</div>
          </div>

          <div v-if="result.daily_tracks.length" class="daily-tracks mt-4">
            <div
              v-for="(track, index) in result.daily_tracks.slice(0, 8)"
              :key="`${track.id}-${index}`"
              class="daily-track"
              :class="{ 'track-row-current': isCurrent(track.id) }"
              role="button"
              tabindex="0"
              :aria-label="`播放 ${track.title}`"
              @click="player.play(track)"
              @keydown.enter="player.play(track)"
              @keydown.space.prevent="player.play(track)"
            >
              <span class="track-index">{{ String(index + 1).padStart(2, '0') }}</span>
              <img v-if="track.cover_url" :src="track.cover_url" :alt="`${track.title} 专辑封面`" loading="lazy" />
              <div class="min-w-0 flex-1">
                <p class="truncate text-xs font-semibold text-c-strong">{{ track.title }}</p>
                <p class="truncate text-xs text-c-muted">{{ track.artist }}</p>
              </div>
              <span class="duration">{{ formatDuration(track.duration_ms) }}</span>
            </div>
          </div>
        </section>

        <!-- 榜单 -->
        <section class="discover-section">
          <div class="section-head">
            <h2 class="font-display text-base font-semibold text-c-strong">榜单</h2>
            <span class="section-sub">热门榜单随时查看与播放</span>
          </div>
          <div v-if="result.charts.length" class="chart-grid">
            <div
              v-for="(card, index) in result.charts"
              :key="card.id"
              class="chart-card"
              role="button"
              tabindex="0"
              :aria-label="`打开榜单 ${card.name}`"
              @click="openPlaylist(card)"
              @keydown.enter="openPlaylist(card)"
              @keydown.space.prevent="openPlaylist(card)"
            >
              <span class="chart-rank">{{ index + 1 }}</span>
              <div class="chart-cover">
                <img v-if="card.cover_url" :src="card.cover_url" :alt="`${card.name} 封面`" loading="lazy" />
                <el-icon v-else :size="30" class="text-c-muted"><Headset /></el-icon>
              </div>
              <div class="min-w-0">
                <p class="truncate text-sm font-semibold text-c-strong">{{ card.name }}</p>
                <p class="mt-1 truncate text-xs text-c-muted">{{ card.update_frequency || `${card.track_count} 首曲目` }}</p>
              </div>
              <button
                class="chart-play"
                type="button"
                :aria-label="`播放榜单 ${card.name}`"
                @click.stop="playPlaylist(card)"
              ><el-icon :size="14"><VideoPlay /></el-icon></button>
            </div>
          </div>
          <div v-else class="state-card small">榜单暂不可用</div>
        </section>
      </template>
    </div>
  </div>
</template>

<style scoped>
.page-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 18px;
}
.top-error {
  margin-bottom: 16px;
}
.discover-section {
  margin-bottom: 30px;
}
.section-head {
  display: flex;
  align-items: baseline;
  gap: 10px;
  margin-bottom: 12px;
  padding-bottom: 8px;
  border-bottom: 1px solid var(--c-border-soft);
}
.section-sub {
  color: var(--c-muted);
  font-size: 11px;
}
.card-grid,
.grid-section {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(170px, 1fr));
  gap: 16px;
}
.discover-card {
  padding: 9px;
  border: 1px solid var(--c-border-soft);
  border-radius: 12px;
  background: var(--c-surface);
  cursor: pointer;
  transition: transform 180ms ease-out, border-color 180ms ease-out;
}
.discover-card:hover {
  transform: translateY(-2px);
  border-color: var(--music-accent, rgb(var(--ac-brand-500)));
}
.discover-card:focus-visible,
.chart-card:focus-visible,
.daily-track:focus-visible,
.back-btn:focus-visible {
  outline: 2px solid var(--music-accent, rgb(var(--ac-brand-500)));
  outline-offset: 2px;
}
.card-cover {
  position: relative;
  display: flex;
  aspect-ratio: 1;
  align-items: center;
  justify-content: center;
  border-radius: 9px;
  overflow: hidden;
  background: linear-gradient(135deg, var(--c-surface-3), var(--c-surface-2));
}
.card-cover img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.card-rank {
  position: absolute;
  top: 6px;
  left: 8px;
  padding: 2px 6px;
  border-radius: 6px;
  background: rgb(0 0 0 / 45%);
  color: #fff;
  font-family: 'JetBrains Mono', Consolas, monospace;
  font-size: 10px;
}
.card-play,
.chart-play {
  display: flex;
  align-items: center;
  justify-content: center;
  border: 0;
  border-radius: 50%;
  background: rgb(var(--ac-brand-500));
  color: #fff;
  cursor: pointer;
  opacity: 0;
  transition: opacity 160ms ease-out;
}
.card-play {
  position: absolute;
  right: 8px;
  bottom: 8px;
  width: 32px;
  height: 32px;
}
.discover-card:hover .card-play,
.discover-card:focus-within .card-play,
.chart-card:hover .chart-play,
.chart-card:focus-within .chart-play {
  opacity: 1;
}
.personal-layout {
  display: grid;
  grid-template-columns: 260px 1fr;
  gap: 16px;
  align-items: start;
}
.daily-card {
  display: flex;
  gap: 14px;
  padding: 16px;
  border: 1px solid var(--c-border-soft);
  border-radius: 12px;
  background: var(--c-surface);
}
.daily-date {
  display: flex;
  width: 76px;
  height: 92px;
  flex-shrink: 0;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  border-radius: 8px;
  background: linear-gradient(160deg, rgb(var(--ac-brand-500)), var(--c-surface-3));
  color: #fff;
}
.daily-week {
  font-size: 11px;
}
.daily-date strong {
  font-family: 'JetBrains Mono', Consolas, monospace;
  font-size: 38px;
  line-height: 1.1;
}
.radar-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
  gap: 14px;
}
.daily-tracks {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
  gap: 6px 12px;
}
.daily-track {
  position: relative;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 6px 8px;
  border-radius: 8px;
  cursor: pointer;
}
.daily-track:hover {
  background: var(--c-fill-faint);
}
.daily-track.track-row-current::before,
.track-row.track-row-current::before {
  position: absolute;
  top: 7px;
  bottom: 7px;
  left: 0;
  width: 3px;
  border-radius: 0 3px 3px 0;
  background: var(--music-accent, rgb(var(--ac-brand-500)));
  content: '';
}
.daily-track img {
  width: 34px;
  height: 34px;
  border-radius: 6px;
  object-fit: cover;
}
.chart-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  gap: 10px;
}
.chart-card {
  position: relative;
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 8px 10px;
  border: 1px solid var(--c-border-soft);
  border-radius: 10px;
  background: var(--c-surface);
  cursor: pointer;
  transition: border-color 160ms ease-out;
}
.chart-card:hover {
  border-color: var(--music-accent, rgb(var(--ac-brand-500)));
}
.chart-rank {
  width: 18px;
  flex-shrink: 0;
  color: var(--c-muted);
  font-family: 'JetBrains Mono', Consolas, monospace;
  font-size: 13px;
  text-align: center;
}
.chart-cover {
  display: flex;
  width: 48px;
  height: 48px;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  border-radius: 7px;
  overflow: hidden;
  background: var(--c-surface-3);
}
.chart-cover img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.chart-play {
  position: absolute;
  right: 8px;
  width: 28px;
  height: 28px;
}
.back-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 16px;
  padding: 5px 10px;
  border: 1px solid var(--c-border-soft);
  border-radius: 8px;
  background: var(--c-surface);
  color: var(--c-secondary);
  font-size: 12px;
  cursor: pointer;
}
.detail-head {
  display: flex;
  align-items: flex-start;
  gap: 20px;
  padding: 18px;
  border: 1px solid var(--c-border-soft);
  border-radius: 14px;
  background: var(--c-surface);
}
.detail-cover {
  display: flex;
  width: 140px;
  height: 140px;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  border-radius: 12px;
  overflow: hidden;
  background: linear-gradient(135deg, var(--c-surface-3), var(--c-surface-2));
}
.detail-cover img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.hint {
  color: var(--c-muted);
  font-size: 11px;
}
.error-card {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  margin-top: 14px;
  padding: 12px 14px;
  border: 1px solid var(--c-border);
  border-radius: 10px;
  background: var(--c-surface-2);
  color: var(--c-text);
  font-size: 13px;
}
.state-card {
  display: flex;
  min-height: 120px;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  border: 1px dashed var(--c-border);
  border-radius: 12px;
  background: var(--c-surface-2);
  color: var(--c-muted);
  font-size: 12px;
}
.state-card.small {
  min-height: 90px;
}
.track-list {
  border: 1px solid var(--c-border-soft);
  border-radius: 12px;
  overflow: hidden;
  background: var(--c-surface);
}
.track-row {
  position: relative;
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 8px 14px;
  border-bottom: 1px solid var(--c-border-soft);
  cursor: pointer;
}
.track-row:last-child {
  border-bottom: 0;
}
.track-row:hover {
  background: var(--c-fill-faint);
}
.track-row:focus-visible {
  outline: 2px solid var(--music-accent, rgb(var(--ac-brand-500)));
  outline-offset: -2px;
}
.track-index {
  width: 24px;
  flex-shrink: 0;
  color: var(--c-muted);
  font-family: 'JetBrains Mono', Consolas, monospace;
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}
.track-cover {
  display: flex;
  width: 40px;
  height: 40px;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  border-radius: 6px;
  overflow: hidden;
  background: var(--c-surface-3);
}
.track-cover img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.now-playing {
  display: inline-flex;
  align-items: center;
  gap: 4px;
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
.skeleton-card {
  padding: 9px;
  border: 1px solid var(--c-border-soft);
  border-radius: 12px;
  background: var(--c-surface);
}
.skeleton-cover {
  aspect-ratio: 1;
  border-radius: 9px;
}
.skeleton-line,
.skeleton-cover {
  background: linear-gradient(90deg, var(--c-surface-3), var(--c-fill), var(--c-surface-3));
  background-size: 200% 100%;
  animation: shimmer 1.4s ease-in-out infinite;
}
.skeleton-line {
  height: 10px;
  margin-top: 10px;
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
  .detail-head { flex-direction: column; }
  .detail-cover { width: 110px; height: 110px; }
}
@media (prefers-reduced-motion: reduce) {
  .discover-card,
  .chart-card,
  .card-play,
  .chart-play { transition: none; }
  .skeleton-line,
  .skeleton-cover { animation: none; }
}
</style>

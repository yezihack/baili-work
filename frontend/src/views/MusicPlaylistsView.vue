<script setup lang="ts">
/**
 * 音乐歌单页：切换「我创建的 / 我收藏的」→ 卡片网格 → 歌单详情 →「播放全部」。
 *
 * 曲目按云端顺序交给播放器 store 填入本地播放队列；队列的排序只发生在前端，
 * 不影响账号云端歌单（见 GLOSSARY.md）。失败文案来自 Go 绑定边界，
 * 前端不上抛原始错误、不白屏，且状态不只靠颜色表达。
 */
import { computed, ref, watch } from 'vue'
import { ArrowLeft, Box, Headset, Refresh, VideoPlay, WarningFilled } from '@element-plus/icons-vue'

import { musicPlayAll, musicPlaylistDetail, musicPlaylists } from '@/api/backend'
import { useMusicPlayerStore } from '@/stores/musicPlayer'
import { useTabsStore } from '@/stores/tabs'
import { useThemeStore } from '@/stores/theme'
import {
  MUSIC_PLAYLIST_KIND,
  MUSIC_REASON,
  type MusicPlaylist,
  type MusicPlaylistDetailResult,
  type MusicPlaylistsResult,
} from '@/types/music'
import { extractCoverAccent } from '@/utils/musicAccent'

const player = useMusicPlayerStore()
const tabs = useTabsStore()
const theme = useThemeStore()

const kinds = [
  { value: MUSIC_PLAYLIST_KIND.CREATED, label: '我创建的' },
  { value: MUSIC_PLAYLIST_KIND.COLLECTED, label: '我收藏的' },
]

const kind = ref<string>(MUSIC_PLAYLIST_KIND.CREATED)
const loading = ref(false)
const errorText = ref('')
const listResult = ref<MusicPlaylistsResult>({ playlists: [], reason: '', message: '' })
const detail = ref<MusicPlaylistDetailResult | null>(null)
const detailLoading = ref(false)
const detailError = ref('')
const playAllLoading = ref(false)
const cardAccent = ref('')

const showListError = computed(
  () =>
    listResult.value.reason === MUSIC_REASON.UNAVAILABLE ||
    listResult.value.reason === MUSIC_REASON.CREDENTIAL_INVALID ||
    listResult.value.reason === MUSIC_REASON.LOGGED_OUT ||
    listResult.value.reason === MUSIC_REASON.PLAYLIST_UNAVAILABLE,
)
const showDetailError = computed(
  () =>
    detail.value?.reason === MUSIC_REASON.UNAVAILABLE ||
    detail.value?.reason === MUSIC_REASON.CREDENTIAL_INVALID ||
    detail.value?.reason === MUSIC_REASON.LOGGED_OUT ||
    detail.value?.reason === MUSIC_REASON.PLAYLIST_UNAVAILABLE,
)
const needLogin = computed(
  () =>
    (showListError.value || showDetailError.value) &&
    (listResult.value.reason === MUSIC_REASON.CREDENTIAL_INVALID ||
      listResult.value.reason === MUSIC_REASON.LOGGED_OUT ||
      detail.value?.reason === MUSIC_REASON.CREDENTIAL_INVALID ||
      detail.value?.reason === MUSIC_REASON.LOGGED_OUT),
)

/** 封面取色：详情页大封面给局部辉光；跨域或失败时回退品牌色。 */
watch(
  [() => detail.value?.playlist.cover_url || '', () => theme.resolved],
  async ([url]) => {
    if (!url) {
      cardAccent.value = ''
      return
    }
    cardAccent.value = (await extractCoverAccent(url, theme.resolved === 'dark')) || ''
  },
)

async function loadPlaylists(): Promise<void> {
  detail.value = null
  detailError.value = ''
  loading.value = true
  errorText.value = ''
  try {
    const res = await musicPlaylists(kind.value)
    listResult.value = res
    if (showListError.value) errorText.value = res.message || '歌单读取失败，请稍后重试'
  } catch {
    errorText.value = '歌单读取失败，请检查网络后重试'
    listResult.value = { playlists: [], reason: MUSIC_REASON.UNAVAILABLE, message: '' }
  } finally {
    loading.value = false
  }
}

function switchKind(value: string): void {
  if (kind.value === value) return
  kind.value = value
  void loadPlaylists()
}

async function openPlaylist(playlist: MusicPlaylist): Promise<void> {
  detailLoading.value = true
  detailError.value = ''
  try {
    const res = await musicPlaylistDetail(playlist.id)
    detail.value = res
    if (showDetailError.value) detailError.value = res.message || '歌单详情读取失败'
  } catch {
    detail.value = {
      playlist,
      tracks: [],
      reason: MUSIC_REASON.UNAVAILABLE,
      message: '歌单详情读取失败，请检查网络后重试',
    }
    detailError.value = '歌单详情读取失败，请检查网络后重试'
  } finally {
    detailLoading.value = false
  }
}

function backToList(): void {
  detail.value = null
  detailError.value = ''
}

/** 播放全部：曲目按云端顺序填入播放队列并播放首曲；队列是本地状态。 */
async function playAllTracks(): Promise<void> {
  const id = detail.value?.playlist.id
  if (!id || playAllLoading.value) return
  playAllLoading.value = true
  detailError.value = ''
  try {
    const res = await musicPlayAll(id)
    if (res.reason !== MUSIC_REASON.OK) {
      detailError.value = res.message || '播放失败，请稍后重试'
      return
    }
    await player.playAll(res.tracks)
    if (res.first.reason !== MUSIC_REASON.OK) detailError.value = res.message
  } catch {
    detailError.value = '播放失败，请稍后重试'
  } finally {
    playAllLoading.value = false
  }
}

function isCurrent(id: string): boolean {
  return player.currentTrack?.id === id
}

function formatDuration(ms: number): string {
  if (!Number.isFinite(ms) || ms <= 0) return '--:--'
  const total = Math.floor(ms / 1000)
  return `${Math.floor(total / 60)}:${String(total % 60).padStart(2, '0')}`
}

function openSettings(): void {
  tabs.open({ key: 'settings', viewKey: 'settings', title: '基础设置', icon: 'Tools' })
}

void loadPlaylists()
</script>

<template>
  <div class="music-playlists" aria-label="音乐歌单">
    <header class="mb-5 flex flex-wrap items-start justify-between gap-3">
      <div>
        <h1 class="font-display text-xl font-semibold text-c-strong">歌单</h1>
        <p class="mt-1 text-xs text-c-muted">浏览账号歌单，按云端顺序播放全部曲目；队列调整只在本机生效。</p>
      </div>
      <div v-if="!detail" class="segment" role="group" aria-label="歌单归属">
        <button
          v-for="opt in kinds"
          :key="opt.value"
          class="segment-btn"
          type="button"
          :class="{ active: kind === opt.value }"
          :aria-pressed="kind === opt.value"
          @click="switchKind(opt.value)"
        >{{ opt.label }}</button>
      </div>
    </header>

    <!-- 详情视图 -->
    <section v-if="detail" class="detail-view" :style="{ '--card-accent': cardAccent || undefined }">
      <button class="back-btn" type="button" aria-label="返回歌单列表" @click="backToList">
        <el-icon :size="16"><ArrowLeft /></el-icon>
        <span>返回歌单列表</span>
      </button>

      <div v-if="detailLoading" class="state-card" aria-busy="true">
        <p class="text-sm text-c-muted">正在加载歌单…</p>
      </div>

      <template v-else>
        <div class="detail-head">
          <div class="detail-cover">
            <img
              v-if="detail.playlist.cover_url"
              :src="detail.playlist.cover_url"
              :alt="`${detail.playlist.name} 歌单封面`"
            />
            <el-icon v-else :size="44" class="text-c-muted"><Headset /></el-icon>
          </div>
          <div class="min-w-0 detail-meta">
            <p class="text-xs text-c-muted">{{ detail.playlist.ownership === 'collected' ? '我收藏的歌单' : '我创建的歌单' }}</p>
            <h2 class="mt-1 font-display text-lg font-semibold text-c-strong">{{ detail.playlist.name }}</h2>
            <p class="mt-2 text-xs text-c-muted">共 {{ detail.tracks.length }} 首曲目</p>
            <div class="mt-4 flex flex-wrap items-center gap-2">
              <el-button type="primary" :icon="VideoPlay" :loading="playAllLoading" :disabled="!detail.tracks.length" @click="playAllTracks">
                播放全部
              </el-button>
              <span class="hint">队列仅在本机会话生效，不影响云端歌单</span>
            </div>
          </div>
        </div>

        <div v-if="detailError" class="error-card" role="alert" aria-live="polite">
          <el-icon :size="20" class="text-c-warning"><WarningFilled /></el-icon>
          <span>{{ detailError }}</span>
          <div class="flex gap-2">
            <el-button size="small" :icon="Refresh" @click="openPlaylist(detail.playlist)">重试</el-button>
            <el-button v-if="needLogin" size="small" type="primary" @click="openSettings">前往登录</el-button>
          </div>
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

    <!-- 列表视图 -->
    <section v-else aria-live="polite">
      <div v-if="loading" class="playlist-grid" aria-busy="true">
        <div v-for="i in 8" :key="i" class="skeleton-card">
          <div class="skeleton-cover" />
          <div class="skeleton-line w-3/4" />
          <div class="skeleton-line w-1/3" />
        </div>
      </div>

      <div v-else-if="showListError" class="state-card" role="alert">
        <el-icon :size="28" class="text-c-warning"><WarningFilled /></el-icon>
        <p class="mt-3 text-sm text-c-strong">{{ errorText }}</p>
        <div class="mt-4 flex gap-2">
          <el-button size="small" :icon="Refresh" @click="loadPlaylists">重试</el-button>
          <el-button v-if="needLogin" size="small" type="primary" @click="openSettings">前往登录</el-button>
        </div>
      </div>

      <div v-else-if="listResult.playlists.length" class="playlist-grid">
        <button
          v-for="playlist in listResult.playlists"
          :key="playlist.id"
          class="playlist-card"
          type="button"
          :aria-label="`打开歌单 ${playlist.name}，共 ${playlist.track_count} 首`"
          @click="openPlaylist(playlist)"
        >
          <div class="card-cover">
            <img v-if="playlist.cover_url" :src="playlist.cover_url" :alt="`${playlist.name} 歌单封面`" loading="lazy" />
            <el-icon v-else :size="32" class="text-c-muted"><Headset /></el-icon>
            <span class="card-play" aria-hidden="true"><el-icon :size="18"><VideoPlay /></el-icon></span>
          </div>
          <p class="mt-3 truncate text-sm font-semibold text-c-strong">{{ playlist.name }}</p>
          <p class="mt-1 text-xs text-c-muted">{{ playlist.track_count }} 首 · {{ playlist.ownership === 'collected' ? '我收藏的' : '我创建的' }}</p>
        </button>
      </div>

      <div v-else class="state-card">
        <el-icon :size="28" class="text-c-muted"><Box /></el-icon>
        <p class="mt-3 text-sm text-c-strong">这里还没有歌单</p>
        <p class="mt-1 text-xs text-c-muted">去曲库服务里创建或收藏一张，再回来看看。</p>
      </div>
    </section>
  </div>
</template>

<style scoped>
.segment {
  display: inline-flex;
  gap: 2px;
  padding: 3px;
  border: 1px solid var(--c-border);
  border-radius: 10px;
  background: var(--c-surface-2);
}
.segment-btn {
  padding: 6px 14px;
  border: 0;
  border-radius: 7px;
  background: transparent;
  color: var(--c-muted);
  font-family: Manrope, sans-serif;
  font-size: 12px;
  cursor: pointer;
  transition: background 150ms ease-out, color 150ms ease-out;
}
.segment-btn:hover {
  color: var(--c-strong);
}
.segment-btn.active {
  background: var(--c-elevated);
  color: var(--c-strong);
  box-shadow: inset 0 0 0 1px var(--music-accent, rgb(var(--ac-brand-500)));
}
.segment-btn:focus-visible {
  outline: 2px solid var(--music-accent, rgb(var(--ac-brand-500)));
  outline-offset: 1px;
}
.playlist-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(180px, 1fr));
  gap: 18px;
}
.playlist-card {
  padding: 10px;
  border: 1px solid var(--c-border-soft);
  border-radius: 12px;
  background: var(--c-surface);
  text-align: left;
  cursor: pointer;
  transition: transform 180ms ease-out, border-color 180ms ease-out, box-shadow 180ms ease-out;
}
.playlist-card:hover {
  transform: translateY(-1px);
  border-color: var(--music-accent, rgb(var(--ac-brand-500)));
  box-shadow: 0 10px 24px -18px var(--music-accent, rgb(var(--ac-brand-500)));
}
.playlist-card:focus-visible {
  outline: 2px solid var(--music-accent, rgb(var(--ac-brand-500)));
  outline-offset: 2px;
}
.card-cover {
  position: relative;
  aspect-ratio: 1;
  display: flex;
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
.card-play {
  position: absolute;
  right: 10px;
  bottom: 10px;
  display: flex;
  width: 34px;
  height: 34px;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  background: rgb(var(--ac-brand-500));
  color: #fff;
  opacity: 0;
  transform: translateY(4px);
  transition: opacity 180ms ease-out, transform 180ms ease-out;
}
.playlist-card:hover .card-play,
.playlist-card:focus-visible .card-play {
  opacity: 1;
  transform: translateY(0);
}
.back-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 18px;
  padding: 5px 10px;
  border: 1px solid var(--c-border-soft);
  border-radius: 8px;
  background: var(--c-surface);
  color: var(--c-secondary);
  font-size: 12px;
  cursor: pointer;
  transition: border-color 150ms ease-out, color 150ms ease-out;
}
.back-btn:hover {
  border-color: var(--music-accent, rgb(var(--ac-brand-500)));
  color: var(--c-strong);
}
.back-btn:focus-visible {
  outline: 2px solid var(--music-accent, rgb(var(--ac-brand-500)));
  outline-offset: 2px;
}
.detail-head {
  display: flex;
  align-items: flex-start;
  gap: 22px;
  padding: 18px;
  border: 1px solid var(--c-border-soft);
  border-radius: 14px;
  background: var(--c-surface);
  box-shadow: 0 18px 40px -30px var(--card-accent, var(--music-accent, rgb(var(--ac-brand-500))));
}
.detail-cover {
  display: flex;
  width: 150px;
  height: 150px;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  border-radius: 12px;
  overflow: hidden;
  background: linear-gradient(135deg, var(--c-surface-3), var(--c-surface-2));
  box-shadow: 0 0 0 1px var(--card-accent, transparent);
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
  margin-top: 16px;
  padding: 12px 14px;
  border: 1px solid var(--c-border);
  border-radius: 10px;
  background: var(--c-surface-2);
  color: var(--c-text);
  font-size: 13px;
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
  transition: background 150ms ease-out;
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
.track-row-current::before {
  position: absolute;
  left: 0;
  top: 8px;
  bottom: 8px;
  width: 3px;
  border-radius: 0 3px 3px 0;
  background: var(--music-accent, rgb(var(--ac-brand-500)));
  content: '';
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
.state-card {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 220px;
  border: 1px dashed var(--c-border);
  border-radius: 12px;
  background: var(--c-surface-2);
  text-align: center;
}
.skeleton-card {
  padding: 10px;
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
@media (max-width: 720px) {
  .detail-head { flex-direction: column; }
  .detail-cover { width: 120px; height: 120px; }
}
@media (prefers-reduced-motion: reduce) {
  .playlist-card,
  .segment-btn,
  .back-btn,
  .card-play,
  .track-row {
    transition: none;
  }
  .skeleton-line,
  .skeleton-cover {
    animation: none;
  }
}
</style>

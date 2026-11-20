<script setup lang="ts">
/**
 * 音乐歌单页：切换「我创建的 / 我收藏的」→ 封面网格 → 歌单详情 →「播放全部」。
 *
 * 曲目按云端顺序交给播放器 store 填入本地播放队列；队列的排序只发生在前端，
 * 不影响账号云端歌单（见 GLOSSARY.md）。失败文案来自 Go 绑定边界，
 * 前端不上抛原始错误、不白屏，且状态不只靠颜色表达。
 */
import { computed, ref, watch } from 'vue'
import { ArrowLeft, Box, Headset, Refresh, VideoPlay, WarningFilled } from '@element-plus/icons-vue'

import { musicPlayAll, musicPlaylistDetail, musicPlaylists } from '@/api/backend'
import { useMusicPlayerStore } from '@/stores/musicPlayer'
import MusicLikeButton from '@/components/MusicLikeButton.vue'
import { useTabsStore } from '@/stores/tabs'
import { useThemeStore } from '@/stores/theme'
import {
  MUSIC_PLAYLIST_KIND,
  MUSIC_REASON,
  isMusicErrorReason,
  needsMusicLogin,
  type MusicPlaylist,
  type MusicPlaylistDetailResult,
  type MusicPlaylistsResult,
} from '@/types/music'
import { extractCoverAccent } from '@/utils/musicAccent'
import { formatDuration } from '@/utils/musicFormat'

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

const showListError = computed(() => isMusicErrorReason(listResult.value.reason))
const showDetailError = computed(() => isMusicErrorReason(detail.value?.reason ?? ''))
const needLogin = computed(
  () => needsMusicLogin(listResult.value.reason) || needsMusicLogin(detail.value?.reason ?? ''),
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

function openSettings(): void {
  tabs.open({ key: 'settings', viewKey: 'settings', title: '基础设置', icon: 'Tools' })
}

void loadPlaylists()
</script>

<template>
  <div class="music-playlists" aria-label="音乐歌单">
    <header class="page-head">
      <div>
        <h1 class="page-title">歌单</h1>
        <p class="page-sub">浏览账号歌单，按云端顺序播放全部曲目；队列调整只在本机生效。</p>
      </div>
      <div v-if="!detail" class="music-segment" role="group" aria-label="歌单归属">
        <button
          v-for="opt in kinds"
          :key="opt.value"
          class="music-segment-btn"
          type="button"
          :class="{ 'is-active': kind === opt.value }"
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
        <div class="detail-hero music-glass">
          <div class="detail-cover music-cover">
            <img
              v-if="detail.playlist.cover_url"
              :src="detail.playlist.cover_url"
              :alt="`${detail.playlist.name} 歌单封面`"
            />
            <el-icon v-else :size="44" class="text-c-muted"><Headset /></el-icon>
          </div>
          <div class="min-w-0 detail-meta">
            <p class="detail-kind">{{ detail.playlist.ownership === 'collected' ? '我收藏的歌单' : '我创建的歌单' }}</p>
            <h2 class="detail-title">{{ detail.playlist.name }}</h2>
            <p class="detail-count">共 {{ detail.tracks.length }} 首曲目</p>
            <div class="detail-actions">
              <button class="music-primary-btn" type="button" :disabled="!detail.tracks.length || playAllLoading" @click="playAllTracks">
                <el-icon :size="15"><VideoPlay /></el-icon>
                <span>{{ playAllLoading ? '播放中…' : '播放全部' }}</span>
              </button>
              <span class="hint">队列仅在本机会话生效，不影响云端歌单</span>
            </div>
          </div>
        </div>

        <div v-if="detailError" class="notice-card" role="alert" aria-live="polite">
          <el-icon :size="19" class="text-c-warning"><WarningFilled /></el-icon>
          <span>{{ detailError }}</span>
          <div class="notice-actions">
            <el-button size="small" :icon="Refresh" @click="openPlaylist(detail.playlist)">重试</el-button>
            <el-button v-if="needLogin" size="small" type="primary" @click="openSettings">前往登录</el-button>
          </div>
        </div>

        <div v-if="detail.tracks.length" class="music-track-list detail-tracks" aria-live="polite">
          <div
            v-for="(track, index) in detail.tracks"
            :key="`${track.id}-${index}`"
            class="music-track-row"
            :class="{ 'is-current': isCurrent(track.id) }"
            role="button"
            tabindex="0"
            :aria-label="`${isCurrent(track.id) ? '正在播放' : '播放'} ${track.title}，歌手 ${track.artist}`"
            @click="player.play(track)"
            @keydown.enter="player.play(track)"
            @keydown.space.prevent="player.play(track)"
          >
            <span class="music-track-index">{{ String(index + 1).padStart(2, '0') }}</span>
            <div class="track-cover music-cover">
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
            <MusicLikeButton :track="track" compact />
            <span class="music-duration">{{ formatDuration(track.duration_ms) }}</span>
          </div>
        </div>
        <div v-else-if="!detailError" class="state-card">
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
        <div class="notice-actions centered">
          <el-button size="small" :icon="Refresh" @click="loadPlaylists">重试</el-button>
          <el-button v-if="needLogin" size="small" type="primary" @click="openSettings">前往登录</el-button>
        </div>
      </div>

      <div v-else-if="listResult.playlists.length" class="playlist-grid">
        <button
          v-for="playlist in listResult.playlists"
          :key="playlist.id"
          class="playlist-card music-card"
          type="button"
          :aria-label="`打开歌单 ${playlist.name}，共 ${playlist.track_count} 首`"
          @click="openPlaylist(playlist)"
        >
          <div class="card-cover music-cover">
            <img v-if="playlist.cover_url" :src="playlist.cover_url" :alt="`${playlist.name} 歌单封面`" loading="lazy" />
            <el-icon v-else :size="32" class="text-c-muted"><Headset /></el-icon>
            <span class="card-play" aria-hidden="true"><el-icon :size="18"><VideoPlay /></el-icon></span>
          </div>
          <p class="card-name">{{ playlist.name }}</p>
          <p class="card-meta">{{ playlist.track_count }} 首 · {{ playlist.ownership === 'collected' ? '我收藏的' : '我创建的' }}</p>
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
.music-playlists {
  padding: 24px 30px 40px;
}
.page-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 28px;
}
.page-title {
  color: var(--c-strong);
  font-family: Sora, Manrope, sans-serif;
  font-size: 29px;
  font-weight: 600;
  letter-spacing: -0.03em;
  line-height: 1.1;
}
.page-sub {
  max-width: 620px;
  margin-top: 7px;
  color: var(--c-muted);
  font-size: 12px;
  line-height: 1.6;
}
.playlist-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(180px, 1fr));
  gap: 22px 18px;
}
.playlist-card {
  width: 100%;
  min-width: 0;
}
.card-cover {
  aspect-ratio: 1;
}
.card-play {
  position: absolute;
  right: 10px;
  bottom: 10px;
  display: flex;
  width: 40px;
  height: 40px;
  align-items: center;
  justify-content: center;
  border-radius: var(--music-radius-control);
  background: var(--c-strong);
  color: var(--c-bg);
  opacity: 0;
  transform: translateY(4px);
  transition: opacity 180ms var(--music-ease), transform 180ms var(--music-ease);
}
.playlist-card:hover .card-play,
.playlist-card:focus-visible .card-play {
  opacity: 1;
  transform: translateY(0);
}
@media (hover: none) {
  .card-play {
    opacity: 1;
    transform: translateY(0);
  }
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
  top: -140px;
  left: -70px;
  width: 420px;
  height: 420px;
  border-radius: 50%;
  background: var(--card-accent, var(--music-accent));
  opacity: 0.14;
  filter: blur(56px);
  content: '';
  pointer-events: none;
}
.detail-cover {
  position: relative;
  width: 178px;
  height: 178px;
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
  font-family: Sora, Manrope, sans-serif;
  font-size: 28px;
  font-weight: 600;
  letter-spacing: -0.03em;
  line-height: 1.2;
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
.notice-card {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  margin-top: 16px;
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
.notice-actions.centered {
  margin-top: 16px;
}
.state-card {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 260px;
  border: 1px dashed var(--c-border);
  border-radius: var(--music-radius-card);
  background: var(--c-surface-2);
  text-align: center;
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
@media (max-width: 720px) {
  .page-head { flex-direction: column; }
  .detail-hero { flex-direction: column; }
  .detail-cover { width: 124px; height: 124px; }
  .page-title { font-size: 25px; }
}
@media (prefers-reduced-motion: reduce) {
  .playlist-card,
  .card-play { transition: none; }
  .skeleton-line,
  .skeleton-cover { animation: none; }
}
</style>

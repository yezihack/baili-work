<script setup lang="ts">
/**
 * 音乐搜索页：关键词回车搜索 → 分曲目/歌单/歌手三类展示 → 点击曲目即播放。
 *
 * 搜索页只负责「发现」：点击曲目把当前曲目写入全局播放器 store，封面与
 * 逐字歌词在播放页呈现。骨架屏 / 空状态 / 错误状态分开呈现，失败文案来自
 * Go 绑定边界，前端不上抛原始错误、不白屏。
 */
import { computed, ref } from 'vue'
import { Box, Headset, List, Refresh, Search, VideoPlay, WarningFilled } from '@element-plus/icons-vue'

import { musicSearch } from '@/api/backend'
import { useI18n } from '@/i18n'
import { useMusicPlayerStore } from '@/stores/musicPlayer'
import MusicLikeButton from '@/components/MusicLikeButton.vue'
import { useTabsStore } from '@/stores/tabs'
import {
  MUSIC_REASON,
  isMusicErrorReason,
  needsMusicLogin,
  type MusicSearchResult,
  type MusicTrack,
} from '@/types/music'
import { formatDuration } from '@/utils/musicFormat'

const { t } = useI18n()
const player = useMusicPlayerStore()
const tabs = useTabsStore()

const keyword = ref('')
const loading = ref(false)
const searched = ref(false)
const errorText = ref('')
const result = ref<MusicSearchResult>({
  tracks: [],
  playlists: [],
  artists: [],
  reason: '',
  message: '',
})
const hotKeywords = computed(() => [
  t('music.search.hot1'),
  t('music.search.hot2'),
  t('music.search.hot3'),
  t('music.search.hot4'),
  t('music.search.hot5'),
])

const hasResults = computed(
  () => result.value.tracks.length + result.value.playlists.length + result.value.artists.length > 0,
)
const showError = () => isMusicErrorReason(result.value.reason)
const needLogin = () => needsMusicLogin(result.value.reason)

async function doSearch(value: string = keyword.value): Promise<void> {
  const q = value.trim()
  if (!q) return
  keyword.value = q
  loading.value = true
  searched.value = true
  errorText.value = ''
  try {
    const res = await musicSearch(q)
    result.value = res
    if (showError()) errorText.value = res.message || t('music.search.failed')
  } catch {
    errorText.value = t('music.search.networkFailed')
    result.value = {
      tracks: [],
      playlists: [],
      artists: [],
      reason: MUSIC_REASON.UNAVAILABLE,
      message: '',
    }
  } finally {
    loading.value = false
  }
}

function onHot(value: string): void {
  void doSearch(value)
}

function isCurrent(id: string): boolean {
  return player.currentTrack?.id === id
}

function playTrack(track: MusicTrack): void {
  void player.play(track)
}

function openSettings(): void {
  tabs.open({ key: 'settings', viewKey: 'settings', title: t('nav.view.settings'), icon: 'Tools' })
}
</script>

<template>
  <div class="music-search" :aria-label="t('music.search.aria')">
    <header class="page-head">
      <h1 class="page-title">{{ t('music.search.title') }}</h1>
      <p class="page-sub">{{ t('music.search.subtitle') }}</p>
    </header>

    <div class="search-shell music-glass">
      <el-input
        v-model="keyword"
        size="large"
        clearable
        class="search-input"
        :placeholder="t('music.search.placeholder')"
        :aria-label="t('music.search.inputAria')"
        @keyup.enter="doSearch()"
      >
        <template #prefix><el-icon :size="17"><Search /></el-icon></template>
        <template #append>
          <button
            class="search-submit"
            type="button"
            :aria-label="t('music.search.submitAria', { query: keyword || t('music.search.defaultKeyword') })"
            :disabled="loading"
            @click="doSearch()"
          >
            <el-icon :size="16"><Search /></el-icon>
            <span>{{ t('common.search') }}</span>
          </button>
        </template>
      </el-input>
    </div>

    <div class="hot-row">
      <span class="hot-label">{{ t('music.search.hotLabel') }}</span>
      <button
        v-for="word in hotKeywords"
        :key="word"
        class="hot-tag"
        type="button"
        @click="onHot(word)"
      >{{ word }}</button>
    </div>

    <div class="results" aria-live="polite">
      <!-- 骨架屏 -->
      <div v-if="loading" class="skeleton-list" aria-busy="true">
        <div v-for="i in 6" :key="i" class="skeleton-row">
          <div class="skeleton-cover" />
          <div class="skeleton-meta">
            <div class="skeleton-line w-2/5" />
            <div class="skeleton-line w-1/4" />
          </div>
          <div class="skeleton-line w-10" />
        </div>
      </div>

      <!-- 错误状态：图标 + 文案 + 恢复动作，不只靠颜色表达 -->
      <div v-else-if="showError()" class="state-card" role="alert">
        <el-icon :size="28" class="text-c-warning"><WarningFilled /></el-icon>
        <p class="mt-3 text-sm text-c-strong">{{ errorText }}</p>
        <div class="state-actions">
          <el-button size="small" :icon="Refresh" @click="doSearch()">{{ t('common.retry') }}</el-button>
          <el-button v-if="needLogin()" size="small" type="primary" @click="openSettings">
            {{ t('music.common.goLogin') }}
          </el-button>
        </div>
      </div>

      <!-- 空状态：不是错误 -->
      <div v-else-if="searched && result.reason === MUSIC_REASON.EMPTY" class="state-card">
        <el-icon :size="28" class="text-c-muted"><Box /></el-icon>
        <p class="mt-3 text-sm text-c-strong">{{ t('music.search.emptyTitle') }}</p>
        <p class="mt-1 text-xs text-c-muted">{{ t('music.search.emptyDesc') }}</p>
      </div>

      <!-- 三类结果分组：曲目可点击播放，歌单与歌手仅作发现展示 -->
      <div v-else-if="hasResults" class="result-groups">
        <section v-if="result.tracks.length" class="result-group">
          <div class="group-head">
            <h2 class="music-section-title">{{ t('music.search.groupTracks') }}</h2>
            <span class="group-count">{{ result.tracks.length }}</span>
          </div>
          <div class="music-track-list">
            <div
              v-for="track in result.tracks"
              :key="track.id"
              class="music-track-row"
              :class="{ 'is-current': isCurrent(track.id) }"
              role="button"
              tabindex="0"
              :aria-label="t('music.common.playTrackAria', { title: track.title, artist: track.artist })"
              @click="playTrack(track)"
              @keydown.enter="playTrack(track)"
              @keydown.space.prevent="playTrack(track)"
            >
              <div class="track-cover music-cover">
                <img
                  v-if="track.cover_url"
                  :src="track.cover_url"
                  :alt="t('music.common.albumCoverAlt', { title: track.title })"
                  loading="lazy"
                />
                <el-icon v-else :size="18" class="text-c-muted"><VideoPlay /></el-icon>
              </div>
              <div class="min-w-0 flex-1">
                <p class="truncate text-sm font-semibold text-c-strong">{{ track.title }}</p>
                <p class="truncate text-xs text-c-muted">{{ track.artist }} · {{ track.album || t('music.common.unknownAlbum') }}</p>
              </div>
              <MusicLikeButton :track="track" compact />
              <span class="music-duration">{{ formatDuration(track.duration_ms) }}</span>
              <el-icon class="row-play" :size="16"><VideoPlay /></el-icon>
            </div>
          </div>
        </section>

        <section v-if="result.playlists.length" class="result-group">
          <div class="group-head">
            <h2 class="music-section-title">{{ t('music.search.groupPlaylists') }}</h2>
            <span class="group-count">{{ result.playlists.length }}</span>
          </div>
          <div class="music-track-list">
            <div v-for="pl in result.playlists" :key="pl.id" class="music-track-row result-row">
              <div class="track-cover music-cover">
                <img v-if="pl.cover_url" :src="pl.cover_url" :alt="t('music.common.playlistCoverAlt', { name: pl.name })" loading="lazy" />
                <el-icon v-else :size="18" class="text-c-muted"><List /></el-icon>
              </div>
              <div class="min-w-0 flex-1">
                <p class="truncate text-sm font-semibold text-c-strong">{{ pl.name || t('music.common.untitledPlaylist') }}</p>
                <p class="truncate text-xs text-c-muted">{{ t('music.common.trackCount', { count: pl.track_count }) }}</p>
              </div>
            </div>
          </div>
        </section>

        <section v-if="result.artists.length" class="result-group">
          <div class="group-head">
            <h2 class="music-section-title">{{ t('music.search.groupArtists') }}</h2>
            <span class="group-count">{{ result.artists.length }}</span>
          </div>
          <div class="music-track-list">
            <div v-for="artist in result.artists" :key="artist.id" class="music-track-row result-row">
              <div class="track-cover is-round music-cover">
                <img v-if="artist.cover_url" :src="artist.cover_url" :alt="t('music.common.artistAvatarAlt', { name: artist.name })" loading="lazy" />
                <el-icon v-else :size="18" class="text-c-muted"><Headset /></el-icon>
              </div>
              <div class="min-w-0 flex-1">
                <p class="truncate text-sm font-semibold text-c-strong">{{ artist.name || t('music.common.unknownArtist') }}</p>
              </div>
            </div>
          </div>
        </section>
      </div>

      <!-- 首次进入的引导 -->
      <div v-else class="state-card">
        <div class="empty-art" aria-hidden="true">
          <el-icon :size="26"><Search /></el-icon>
        </div>
        <p class="mt-3 text-sm text-c-strong">{{ t('music.search.promptTitle') }}</p>
        <p class="mt-1 text-xs text-c-muted">{{ t('music.search.promptDesc') }}</p>
      </div>
    </div>
  </div>
</template>

<style scoped>
.music-search {
  padding: 24px 30px 40px;
}
.page-head {
  margin-bottom: 20px;
}
.page-title {
  color: var(--c-strong);
  font-size: 22px;
  font-weight: 600;
  letter-spacing: -0.02em;
  line-height: 1.2;
}
.page-sub {
  margin-top: 7px;
  color: var(--c-muted);
  font-size: 12px;
}
.search-shell {
  padding: 7px;
  border-radius: var(--music-radius-card);
}
.search-shell :deep(.el-input__wrapper) {
  border: 0;
  border-radius: var(--music-radius-cover);
  background: transparent;
  box-shadow: none;
}
.search-shell :deep(.el-input__inner) {
  height: 42px;
  color: var(--c-strong);
  font-size: 14px;
}
.search-shell :deep(.el-input__inner::placeholder) {
  color: var(--c-placeholder);
}
.search-shell :deep(.el-input-group__append) {
  border: 0;
  background: transparent;
  box-shadow: none;
  padding: 0 4px 0 0;
}
.search-submit {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 34px;
  padding: 0 15px;
  border: 0;
  border-radius: var(--music-radius-control);
  background: var(--c-strong);
  color: var(--c-bg);
  cursor: pointer;
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
}
.search-submit:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}
.search-submit:focus-visible,
.hot-tag:focus-visible {
  outline: 2px solid var(--music-accent);
  outline-offset: 2px;
}
.hot-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-top: 18px;
}
.hot-label {
  margin-right: 2px;
  color: var(--c-muted);
  font-size: 11.5px;
}
.hot-tag {
  padding: 5px 12px;
  border: 1px solid var(--c-border-soft);
  border-radius: var(--music-radius-control);
  background: var(--c-surface-2);
  color: var(--c-secondary);
  cursor: pointer;
  font-size: 11.5px;
  transition: border-color 160ms var(--music-ease), color 160ms var(--music-ease), background 160ms var(--music-ease);
}
.hot-tag:hover {
  border-color: var(--music-accent);
  background: var(--music-accent-tint);
  color: var(--c-strong);
}
.results {
  margin-top: 26px;
}
.result-groups {
  display: flex;
  flex-direction: column;
  gap: 26px;
}
.group-head {
  display: flex;
  align-items: center;
  gap: 9px;
  margin-bottom: 10px;
}
.group-count {
  display: inline-flex;
  min-width: 22px;
  height: 19px;
  align-items: center;
  justify-content: center;
  padding: 0 6px;
  border-radius: var(--music-radius-control);
  background: var(--c-fill);
  color: var(--c-muted);
  font-size: 10px;
  font-weight: 600;
}
.track-cover {
  width: 42px;
  height: 42px;
  flex-shrink: 0;
  border-radius: 8px;
}
.track-cover.is-round {
  border-radius: 50%;
}
.result-row {
  cursor: default;
}
.result-row:hover {
  background: transparent;
}
.row-play {
  color: var(--music-accent);
  opacity: 0;
  transition: opacity 150ms var(--music-ease);
}
.music-track-row:hover .row-play,
.music-track-row:focus-visible .row-play,
.music-track-row.is-current .row-play {
  opacity: 1;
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
.empty-art {
  display: inline-flex;
  width: 62px;
  height: 62px;
  align-items: center;
  justify-content: center;
  border: 1px solid var(--music-glass-border);
  border-radius: 19px;
  background: var(--music-accent-tint);
  color: var(--music-accent);
}
.state-actions {
  display: flex;
  gap: 8px;
  margin-top: 16px;
}
.skeleton-list {
  border-radius: 14px;
}
.skeleton-row {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 9px 12px;
  border-bottom: 1px solid var(--c-border-soft);
}
.skeleton-row:last-child {
  border-bottom: 0;
}
.skeleton-cover,
.skeleton-line {
  border-radius: 7px;
  background: linear-gradient(90deg, var(--c-surface-3), var(--c-fill), var(--c-surface-3));
  background-size: 200% 100%;
  animation: shimmer 1.4s ease-in-out infinite;
}
.skeleton-cover {
  width: 42px;
  height: 42px;
  flex-shrink: 0;
}
.skeleton-line {
  height: 10px;
}
.skeleton-meta {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 8px;
}
@keyframes shimmer {
  0% { background-position: 200% 0; }
  100% { background-position: -200% 0; }
}
@media (max-width: 560px) {
  .page-title { font-size: 25px; }
  .search-submit span { display: none; }
  .search-submit { padding: 0 11px; }
}
@media (prefers-reduced-motion: reduce) {
  .hot-tag,
  .row-play { transition: none; }
  .skeleton-cover,
  .skeleton-line { animation: none; }
}
</style>

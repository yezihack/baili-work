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
import { useMusicPlayerStore } from '@/stores/musicPlayer'
import { useTabsStore } from '@/stores/tabs'
import {
  MUSIC_REASON,
  isMusicErrorReason,
  needsMusicLogin,
  type MusicSearchResult,
  type MusicTrack,
} from '@/types/music'
import { formatDuration } from '@/utils/musicFormat'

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
const hotKeywords = ['周杰伦', '林俊杰', '陈奕迅', '五月天', '毛不易']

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
    if (showError()) errorText.value = res.message || '搜索失败，请稍后重试'
  } catch {
    errorText.value = '搜索失败，请检查网络后重试'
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
  tabs.open({ key: 'settings', viewKey: 'settings', title: '基础设置', icon: 'Tools' })
}
</script>

<template>
  <div class="music-search" aria-label="音乐搜索">
    <header class="mb-5">
      <h1 class="font-display text-xl font-semibold text-c-strong">搜索音乐</h1>
      <p class="mt-1 text-xs text-c-muted">按关键词查找曲目、歌单与歌手；点击曲目即开始播放。</p>
    </header>

    <el-input
      v-model="keyword"
      size="large"
      clearable
      placeholder="搜索曲名、歌手、专辑或歌单"
      aria-label="搜索关键词"
      @keyup.enter="doSearch()"
    >
      <template #prefix><el-icon><Search /></el-icon></template>
      <template #append>
        <el-button :icon="Search" aria-label="搜索" :loading="loading" @click="doSearch()" />
      </template>
    </el-input>

    <div class="mt-3 flex flex-wrap items-center gap-2">
      <span class="text-xs text-c-muted">热门搜索</span>
      <button
        v-for="word in hotKeywords"
        :key="word"
        class="hot-tag"
        type="button"
        @click="onHot(word)"
      >{{ word }}</button>
    </div>

    <div class="mt-6" aria-live="polite">
      <!-- 骨架屏 -->
      <div v-if="loading" class="space-y-2" aria-busy="true">
        <div v-for="i in 6" :key="i" class="skeleton-row">
          <div class="skeleton-cover" />
          <div class="flex-1 space-y-2">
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
        <div class="mt-4 flex gap-2">
          <el-button size="small" :icon="Refresh" @click="doSearch()">重试</el-button>
          <el-button v-if="needLogin()" size="small" type="primary" @click="openSettings">
            前往登录
          </el-button>
        </div>
      </div>

      <!-- 空状态：不是错误 -->
      <div v-else-if="searched && result.reason === MUSIC_REASON.EMPTY" class="state-card">
        <el-icon :size="28" class="text-c-muted"><Box /></el-icon>
        <p class="mt-3 text-sm text-c-strong">未找到相关结果</p>
        <p class="mt-1 text-xs text-c-muted">换个关键词，或从热门搜索里挑一个试试。</p>
      </div>

      <!-- 三类结果分组：曲目可点击播放，歌单与歌手仅作发现展示 -->
      <div v-else-if="hasResults" class="result-groups">
        <section v-if="result.tracks.length" class="result-group">
          <h2 class="group-title">曲目 <span class="group-count">{{ result.tracks.length }}</span></h2>
          <div class="track-list">
            <div
              v-for="track in result.tracks"
              :key="track.id"
              class="track-row"
              :class="{ 'track-row-current': isCurrent(track.id) }"
              role="button"
              tabindex="0"
              :aria-label="`播放 ${track.title}，歌手 ${track.artist}`"
              @click="playTrack(track)"
              @keydown.enter="playTrack(track)"
              @keydown.space.prevent="playTrack(track)"
            >
              <div class="track-cover">
                <img
                  v-if="track.cover_url"
                  :src="track.cover_url"
                  :alt="`${track.title} 专辑封面`"
                  loading="lazy"
                />
                <el-icon v-else :size="18" class="text-c-muted"><VideoPlay /></el-icon>
              </div>
              <div class="min-w-0 flex-1">
                <p class="truncate text-sm font-semibold text-c-strong">{{ track.title }}</p>
                <p class="truncate text-xs text-c-muted">{{ track.artist }} · {{ track.album || '未知专辑' }}</p>
              </div>
              <span class="duration">{{ formatDuration(track.duration_ms) }}</span>
              <el-icon class="row-play" :size="16"><VideoPlay /></el-icon>
            </div>
          </div>
        </section>

        <section v-if="result.playlists.length" class="result-group">
          <h2 class="group-title">歌单 <span class="group-count">{{ result.playlists.length }}</span></h2>
          <div class="track-list">
            <div v-for="pl in result.playlists" :key="pl.id" class="result-row">
              <div class="track-cover">
                <img v-if="pl.cover_url" :src="pl.cover_url" :alt="`${pl.name} 歌单封面`" loading="lazy" />
                <el-icon v-else :size="18" class="text-c-muted"><List /></el-icon>
              </div>
              <div class="min-w-0 flex-1">
                <p class="truncate text-sm font-semibold text-c-strong">{{ pl.name || '未命名歌单' }}</p>
                <p class="truncate text-xs text-c-muted">{{ pl.track_count }} 首曲目</p>
              </div>
            </div>
          </div>
        </section>

        <section v-if="result.artists.length" class="result-group">
          <h2 class="group-title">歌手 <span class="group-count">{{ result.artists.length }}</span></h2>
          <div class="track-list">
            <div v-for="artist in result.artists" :key="artist.id" class="result-row">
              <div class="track-cover is-round">
                <img v-if="artist.cover_url" :src="artist.cover_url" :alt="`${artist.name} 头像`" loading="lazy" />
                <el-icon v-else :size="18" class="text-c-muted"><Headset /></el-icon>
              </div>
              <div class="min-w-0 flex-1">
                <p class="truncate text-sm font-semibold text-c-strong">{{ artist.name || '未知歌手' }}</p>
              </div>
            </div>
          </div>
        </section>
      </div>

      <!-- 首次进入的引导 -->
      <div v-else class="state-card">
        <el-icon :size="28" class="text-c-muted"><Search /></el-icon>
        <p class="mt-3 text-sm text-c-strong">输入关键词开始找歌</p>
        <p class="mt-1 text-xs text-c-muted">找到后点击曲目即可立即播放，切换页面也不会中断。</p>
      </div>
    </div>
  </div>
</template>

<style scoped>
.result-groups {
  display: flex;
  flex-direction: column;
  gap: 20px;
}
.group-title {
  display: flex;
  align-items: center;
  gap: 7px;
  margin-bottom: 8px;
  color: var(--c-strong);
  font-family: Sora, Manrope, sans-serif;
  font-size: 13px;
  font-weight: 600;
}
.group-count {
  display: inline-flex;
  min-width: 20px;
  height: 18px;
  align-items: center;
  justify-content: center;
  padding: 0 5px;
  border-radius: 999px;
  background: var(--c-fill);
  color: var(--c-muted);
  font-family: Manrope, sans-serif;
  font-size: 10px;
  font-weight: 500;
}
.hot-tag {
  padding: 3px 10px;
  border: 1px solid var(--c-border);
  border-radius: 999px;
  background: var(--c-surface-2);
  color: var(--c-secondary);
  font-size: 12px;
  cursor: pointer;
  transition: border-color 150ms ease-out, color 150ms ease-out, background 150ms ease-out;
}
.hot-tag:hover {
  border-color: var(--music-accent, rgb(var(--ac-brand-500)));
  color: var(--c-strong);
}
.hot-tag:focus-visible {
  outline: 2px solid var(--music-accent, rgb(var(--ac-brand-500)));
  outline-offset: 2px;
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
.track-cover.is-round {
  border-radius: 50%;
}
.result-row {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 8px 14px;
  border-bottom: 1px solid var(--c-border-soft);
}
.result-row:last-child {
  border-bottom: 0;
}
.duration {
  color: var(--c-muted);
  font-family: 'JetBrains Mono', Consolas, monospace;
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}
.row-play {
  color: var(--music-accent, rgb(var(--ac-brand-500)));
  opacity: 0;
  transition: opacity 150ms ease-out;
}
.track-row:hover .row-play,
.track-row:focus-visible .row-play,
.track-row-current .row-play {
  opacity: 1;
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
.skeleton-row {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 8px 14px;
}
.skeleton-cover,
.skeleton-line {
  background: linear-gradient(90deg, var(--c-surface-3), var(--c-fill), var(--c-surface-3));
  background-size: 200% 100%;
  animation: shimmer 1.4s ease-in-out infinite;
  border-radius: 6px;
}
.skeleton-cover {
  width: 40px;
  height: 40px;
  flex-shrink: 0;
}
.skeleton-line {
  height: 10px;
}
@keyframes shimmer {
  0% { background-position: 200% 0; }
  100% { background-position: -200% 0; }
}
@media (prefers-reduced-motion: reduce) {
  .skeleton-cover,
  .skeleton-line {
    animation: none;
  }
  .hot-tag,
  .track-row,
  .row-play {
    transition: none;
  }
}
</style>

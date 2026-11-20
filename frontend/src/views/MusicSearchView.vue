<script setup lang="ts">
/**
 * 音乐搜索页：关键词回车搜索 → 展示曲目结果 → 点击曲目即播放。
 *
 * 骨架屏 / 空状态 / 错误状态分开呈现，失败文案来自 Go 绑定边界，
 * 前端不上抛原始错误、不白屏。播放状态交给全局播放器 store。
 */
import { ref } from 'vue'
import { Search, VideoPlay, WarningFilled, Box, Refresh } from '@element-plus/icons-vue'

import { musicSearch } from '@/api/backend'
import WordLyrics from '@/components/WordLyrics.vue'
import { useMusicPlayerStore } from '@/stores/musicPlayer'
import { useTabsStore } from '@/stores/tabs'
import { MUSIC_REASON, type MusicSearchResult, type MusicTrack } from '@/types/music'

const player = useMusicPlayerStore()
const tabs = useTabsStore()

const keyword = ref('')
const loading = ref(false)
const searched = ref(false)
const errorText = ref('')
const result = ref<MusicSearchResult>({ tracks: [], reason: '', message: '' })
const hotKeywords = ['周杰伦', '林俊杰', '陈奕迅', '五月天', '毛不易']

const showError = () =>
  result.value.reason === MUSIC_REASON.UNAVAILABLE ||
  result.value.reason === MUSIC_REASON.CREDENTIAL_INVALID ||
  result.value.reason === MUSIC_REASON.LOGGED_OUT
const needLogin = () =>
  result.value.reason === MUSIC_REASON.CREDENTIAL_INVALID ||
  result.value.reason === MUSIC_REASON.LOGGED_OUT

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
    result.value = { tracks: [], reason: MUSIC_REASON.UNAVAILABLE, message: '' }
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

function formatDuration(ms: number): string {
  if (!Number.isFinite(ms) || ms <= 0) return '--:--'
  const total = Math.floor(ms / 1000)
  return `${Math.floor(total / 60)}:${String(total % 60).padStart(2, '0')}`
}

function openSettings(): void {
  tabs.open({ key: 'settings', viewKey: 'settings', title: '基础设置', icon: 'Tools' })
}
</script>

<template>
  <div class="music-search" aria-label="音乐搜索">
   <div class="music-main">
    <header class="mb-5">
      <h1 class="font-display text-xl font-semibold text-c-strong">搜索曲目</h1>
      <p class="mt-1 text-xs text-c-muted">输入关键词并按回车，找到曲目后点击即可播放。</p>
    </header>

    <el-input
      v-model="keyword"
      size="large"
      clearable
      placeholder="搜索曲名、歌手或专辑"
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
        <p class="mt-3 text-sm text-c-strong">未找到相关曲目</p>
        <p class="mt-1 text-xs text-c-muted">换个关键词，或从热门搜索里挑一个试试。</p>
      </div>

      <!-- 曲目结果 -->
      <div v-else-if="result.tracks.length" class="track-list">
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

      <!-- 首次进入的引导 -->
      <div v-else class="state-card">
        <el-icon :size="28" class="text-c-muted"><Search /></el-icon>
        <p class="mt-3 text-sm text-c-strong">输入关键词开始找歌</p>
        <p class="mt-1 text-xs text-c-muted">找到后点击曲目即可立即播放，切换页面也不会中断。</p>
      </div>
    </div>
   </div>

    <!-- 歌词区：复用同一播放器状态，不新增页面或导航节点 -->
    <aside v-if="player.hasTrack" class="lyrics-pane" aria-label="逐字歌词面板">
      <WordLyrics />
    </aside>
  </div>
</template>

<style scoped>
.music-search {
  display: flex;
  align-items: flex-start;
  gap: 20px;
}
.music-main {
  flex: 1;
  min-width: 0;
}
.lyrics-pane {
  position: sticky;
  top: 12px;
  width: 360px;
  max-height: calc(100vh - 160px);
  flex-shrink: 0;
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
@media (max-width: 900px) {
  .music-search {
    flex-direction: column;
  }
  .lyrics-pane {
    position: static;
    width: 100%;
    max-height: 440px;
  }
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

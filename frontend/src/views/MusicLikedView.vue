<script setup lang="ts">
/**
 * 我喜欢的音乐：本地红心曲目的集中展示页。
 *
 * 红心曲目以快照形式落在工作台库（红心当时的标题 / 歌手 / 封面 / 时长），
 * 因此本页不依赖登录态与网络，离线也能完整渲染。点击曲目即播放，「播放全部」
 * 把红心曲目填入本地播放队列；取消红心后即时从列表移除。
 *
 * 云端同步是尽力而为：红心时若未登录或接口失效，本地仍保留，播放器条会给出提示。
 */
import { computed, onMounted, ref } from 'vue'
import { Box, Headset, Refresh, StarFilled, VideoPlay } from '@element-plus/icons-vue'

import { musicLikedList } from '@/api/backend'
import { useI18n } from '@/i18n'
import { useMusicPlayerStore } from '@/stores/musicPlayer'
import { MUSIC_REASON, type MusicLikedTrack, type MusicTrack } from '@/types/music'
import { formatDuration } from '@/utils/musicFormat'
import MusicLikeButton from '@/components/MusicLikeButton.vue'

const { t } = useI18n()
const player = useMusicPlayerStore()

const loading = ref(false)
const errorText = ref('')
const allTracks = ref<MusicLikedTrack[]>([])

/** 只展示仍被红心的曲目：取消红心后即时从列表移除，失败回滚后自动恢复。 */
const tracks = computed(() => allTracks.value.filter((t) => player.likedIDs.has(t.track_id)))
const hasTracks = computed(() => tracks.value.length > 0)

/** 本地红心曲目转成播放器可播放的曲目视图（id 即 track_id）。 */
function toTrack(item: MusicLikedTrack): MusicTrack {
  return {
    id: item.track_id,
    title: item.title,
    artist: item.artist,
    album: item.album,
    cover_url: item.cover_url,
    duration_ms: item.duration_ms,
  }
}

async function loadLiked(): Promise<void> {
  loading.value = true
  errorText.value = ''
  try {
    // 先同步红心标识，再落列表：tracks 依据 likedIDs 过滤，避免首帧空白。
    await player.loadLikedState()
    const res = await musicLikedList()
    if (res.reason === MUSIC_REASON.OK) {
      allTracks.value = res.tracks || []
    } else {
      allTracks.value = []
      errorText.value = res.message || t('music.liked.loadFailed')
    }
  } catch {
    allTracks.value = []
    errorText.value = t('music.liked.loadFailed')
  } finally {
    loading.value = false
  }
}

/** 播放全部：把红心曲目按列表顺序填入本地播放队列并播放首曲。 */
async function playAll(): Promise<void> {
  if (!hasTracks.value) return
  await player.playAll(tracks.value.map(toTrack))
}

function isCurrent(id: string): boolean {
  return player.currentTrack?.id === id
}

onMounted(loadLiked)
</script>

<template>
  <div class="music-liked" :aria-label="t('music.liked.title')">
    <header class="page-head">
      <div>
        <h1 class="page-title">{{ t('music.liked.title') }}</h1>
        <p class="page-sub">{{ t('music.liked.subtitle') }}</p>
      </div>
      <button class="music-primary-btn" type="button" :disabled="!hasTracks" @click="playAll">
        <el-icon :size="15"><VideoPlay /></el-icon>
        <span>{{ t('music.common.playAll') }}</span>
      </button>
    </header>

    <div class="liked-hero music-glass">
      <div class="hero-icon"><el-icon :size="38"><StarFilled /></el-icon></div>
      <div class="min-w-0">
        <p class="hero-label">{{ t('music.liked.heroLabel') }}</p>
        <h2 class="hero-title">{{ t('music.liked.title') }}</h2>
        <p class="hero-count">{{ hasTracks ? t('music.liked.countSaved', { count: tracks.length }) : t('music.liked.emptyCount') }}</p>
      </div>
    </div>

    <section v-if="loading" class="state-card" aria-busy="true">
      <p class="text-sm text-c-muted">{{ t('music.liked.loading') }}</p>
    </section>

    <section v-else-if="errorText" class="notice-card" role="alert">
      <el-icon :size="19" class="text-c-warning"><Box /></el-icon>
      <span>{{ errorText }}</span>
      <el-button size="small" :icon="Refresh" @click="loadLiked">{{ t('common.retry') }}</el-button>
    </section>

    <section v-else-if="hasTracks" class="music-track-list liked-list" aria-live="polite">
      <div
        v-for="(item, index) in tracks"
        :key="item.track_id"
        class="music-track-row liked-row"
        :class="{ 'is-current': isCurrent(item.track_id) }"
        role="button"
        tabindex="0"
        :aria-label="
          isCurrent(item.track_id)
            ? t('music.common.nowPlayingTrackAria', { title: item.title, artist: item.artist })
            : t('music.common.playTrackAria', { title: item.title, artist: item.artist })
        "
        @click="player.play(toTrack(item))"
        @keydown.enter="player.play(toTrack(item))"
        @keydown.space.prevent="player.play(toTrack(item))"
      >
        <span class="music-track-index">{{ String(index + 1).padStart(2, '0') }}</span>
        <div class="track-cover music-cover">
          <img v-if="item.cover_url" :src="item.cover_url" :alt="t('music.common.albumCoverAlt', { title: item.title })" loading="lazy" />
          <el-icon v-else :size="18" class="text-c-muted"><Headset /></el-icon>
        </div>
        <div class="min-w-0 flex-1">
          <p class="truncate text-sm font-semibold text-c-strong">{{ item.title || t('music.common.unknownTrack') }}</p>
          <p class="truncate text-xs text-c-muted">{{ item.artist || t('music.common.unknownArtist') }} · {{ item.album || t('music.common.unknownAlbum') }}</p>
        </div>
        <span v-if="isCurrent(item.track_id)" class="now-playing">
          <el-icon :size="14"><VideoPlay /></el-icon>
          <span>{{ t('music.common.nowPlaying') }}</span>
        </span>
        <MusicLikeButton :track="toTrack(item)" compact />
        <span class="music-duration">{{ formatDuration(item.duration_ms) }}</span>
      </div>
    </section>

    <section v-else class="state-card">
      <el-icon :size="30" class="text-c-muted"><StarFilled /></el-icon>
      <p class="mt-3 text-sm text-c-strong">{{ t('music.liked.emptyCount') }}</p>
      <p class="mt-1 text-xs text-c-muted">{{ t('music.liked.emptyDesc') }}</p>
    </section>
  </div>
</template>

<style scoped>
.music-liked {
  padding: 24px 30px 40px;
}
.page-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 24px;
}
.page-title {
  color: var(--c-strong);
  font-size: 22px;
  font-weight: 600;
  letter-spacing: -0.02em;
  line-height: 1.2;
}
.page-sub {
  max-width: 640px;
  margin-top: 7px;
  color: var(--c-muted);
  font-size: 12px;
  line-height: 1.6;
}
.liked-hero {
  position: relative;
  display: flex;
  align-items: center;
  gap: 22px;
  margin-bottom: 20px;
  padding: 22px 26px;
  border-radius: var(--music-radius-panel);
  overflow: hidden;
}
.liked-hero::before {
  position: absolute;
  inset: 0;
  background: radial-gradient(420px 200px at 0% 0%, var(--music-accent-wash), transparent 70%);
  content: '';
  pointer-events: none;
}
.hero-icon {
  position: relative;
  display: flex;
  width: 84px;
  height: 84px;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  border-radius: var(--music-radius-card);
  background: var(--music-accent-tint);
  color: var(--music-accent);
}
.hero-label {
  position: relative;
  color: var(--c-muted);
  font-size: 11px;
}
.hero-title {
  position: relative;
  margin-top: 4px;
  color: var(--c-strong);
  font-size: 20px;
  font-weight: 600;
  letter-spacing: -0.02em;
}
.hero-count {
  position: relative;
  margin-top: 6px;
  color: var(--c-muted);
  font-size: 12px;
}
.liked-list {
  margin-top: 4px;
}
.liked-row {
  gap: 12px;
  padding: 9px 10px;
}
.track-cover {
  width: 42px;
  height: 42px;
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
.notice-card {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px 14px;
  border: 1px solid var(--c-border);
  border-radius: 12px;
  background: var(--c-surface-2);
  color: var(--c-text);
  font-size: 13px;
}
@media (max-width: 720px) {
  .page-head { flex-direction: column; }
  .hero-icon { width: 64px; height: 64px; }
}
</style>

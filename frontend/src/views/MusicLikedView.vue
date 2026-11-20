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
import { useMusicPlayerStore } from '@/stores/musicPlayer'
import { MUSIC_REASON, type MusicLikedTrack, type MusicTrack } from '@/types/music'
import { formatDuration } from '@/utils/musicFormat'
import MusicLikeButton from '@/components/MusicLikeButton.vue'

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
      errorText.value = res.message || '读取我喜欢的音乐失败，请稍后重试'
    }
  } catch {
    allTracks.value = []
    errorText.value = '读取我喜欢的音乐失败，请稍后重试'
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
  <div class="music-liked" aria-label="我喜欢的音乐">
    <header class="page-head">
      <div>
        <h1 class="page-title">我喜欢的音乐</h1>
        <p class="page-sub">红心曲目保存在本机，离线也能查看；登录曲库服务账号后会尽力同步到云端「我喜欢的音乐」。</p>
      </div>
      <button class="music-primary-btn" type="button" :disabled="!hasTracks" @click="playAll">
        <el-icon :size="15"><VideoPlay /></el-icon>
        <span>播放全部</span>
      </button>
    </header>

    <div class="liked-hero music-glass">
      <div class="hero-icon"><el-icon :size="38"><StarFilled /></el-icon></div>
      <div class="min-w-0">
        <p class="hero-label">红心收藏</p>
        <h2 class="hero-title">我喜欢的音乐</h2>
        <p class="hero-count">{{ hasTracks ? `共 ${tracks.length} 首曲目 · 本地保存` : '还没有红心曲目' }}</p>
      </div>
    </div>

    <section v-if="loading" class="state-card" aria-busy="true">
      <p class="text-sm text-c-muted">正在加载我喜欢的音乐…</p>
    </section>

    <section v-else-if="errorText" class="notice-card" role="alert">
      <el-icon :size="19" class="text-c-warning"><Box /></el-icon>
      <span>{{ errorText }}</span>
      <el-button size="small" :icon="Refresh" @click="loadLiked">重试</el-button>
    </section>

    <section v-else-if="hasTracks" class="music-track-list liked-list" aria-live="polite">
      <div
        v-for="(item, index) in tracks"
        :key="item.track_id"
        class="music-track-row liked-row"
        :class="{ 'is-current': isCurrent(item.track_id) }"
        role="button"
        tabindex="0"
        :aria-label="`${isCurrent(item.track_id) ? '正在播放' : '播放'} ${item.title}，歌手 ${item.artist}`"
        @click="player.play(toTrack(item))"
        @keydown.enter="player.play(toTrack(item))"
        @keydown.space.prevent="player.play(toTrack(item))"
      >
        <span class="music-track-index">{{ String(index + 1).padStart(2, '0') }}</span>
        <div class="track-cover music-cover">
          <img v-if="item.cover_url" :src="item.cover_url" :alt="`${item.title} 专辑封面`" loading="lazy" />
          <el-icon v-else :size="18" class="text-c-muted"><Headset /></el-icon>
        </div>
        <div class="min-w-0 flex-1">
          <p class="truncate text-sm font-semibold text-c-strong">{{ item.title || '未知曲目' }}</p>
          <p class="truncate text-xs text-c-muted">{{ item.artist || '未知歌手' }} · {{ item.album || '未知专辑' }}</p>
        </div>
        <span v-if="isCurrent(item.track_id)" class="now-playing">
          <el-icon :size="14"><VideoPlay /></el-icon>
          <span>正在播放</span>
        </span>
        <MusicLikeButton :track="toTrack(item)" compact />
        <span class="music-duration">{{ formatDuration(item.duration_ms) }}</span>
      </div>
    </section>

    <section v-else class="state-card">
      <el-icon :size="30" class="text-c-muted"><StarFilled /></el-icon>
      <p class="mt-3 text-sm text-c-strong">还没有红心曲目</p>
      <p class="mt-1 text-xs text-c-muted">在搜索、歌单或发现页点曲目旁的星标，喜欢的音乐会集中到这里。</p>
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
  font-family: Sora, Manrope, sans-serif;
  font-size: 29px;
  font-weight: 600;
  letter-spacing: -0.03em;
  line-height: 1.1;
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
  top: -120px;
  left: -60px;
  width: 380px;
  height: 380px;
  border-radius: 50%;
  background: var(--music-accent);
  opacity: 0.16;
  filter: blur(52px);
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
  font-family: Sora, Manrope, sans-serif;
  font-size: 24px;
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

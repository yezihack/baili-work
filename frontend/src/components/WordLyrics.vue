<script setup lang="ts">
/**
 * 逐字歌词面板。
 *
 * 数据来自 Go 绑定边界的同一份领域结构：Words 非空时按字级高亮当前字，
 * 普通歌词视图只读每行的 Text 降级展示。播放进度与 seek 复用播放器 store，
 * 不另建播放器；无歌词、加载失败都给空状态，不阻断播放。
 */
import { computed, nextTick, ref, watch } from 'vue'
import { Document, EditPen, Headset, WarningFilled } from '@element-plus/icons-vue'

import { musicLyrics } from '@/api/backend'
import { useI18n } from '@/i18n'
import { useMusicPlayerStore } from '@/stores/musicPlayer'
import { MUSIC_REASON, type MusicLyricLine, type MusicLyricWord, type MusicLyrics } from '@/types/music'

type LyricMode = 'word' | 'plain'

const { t } = useI18n()
const player = useMusicPlayerStore()

const lyrics = ref<MusicLyrics | null>(null)
const loading = ref(false)
const emptyBackendMessage = ref('')
const loadFailed = ref(false)
const emptyMessage = computed(() => {
  if (emptyBackendMessage.value) return emptyBackendMessage.value
  if (loadFailed.value) return t('music.lyrics.loadFailed')
  if (track.value && !loading.value && !hasLines.value) return t('music.lyrics.emptyRelax')
  return ''
})
const mode = ref<LyricMode>('word')
const scrollRef = ref<HTMLElement | null>(null)
const lineRefs = ref<HTMLElement[]>([])

const track = computed(() => player.currentTrack)
const lines = computed<MusicLyricLine[]>(() => lyrics.value?.lines ?? [])
const hasLines = computed(() => lines.value.length > 0)
const showEmpty = computed(() => !loading.value && !hasLines.value)

/** 当前毫秒位置，播放器进度以秒计。 */
const positionMs = computed(() => player.currentTime * 1000)

/** 当前行：优先落在时间区间内，空档时保持上一行高亮。 */
const activeLineIndex = computed(() => {
  if (!hasLines.value || positionMs.value < lines.value[0].start_ms) return -1
  let found = -1
  for (let i = 0; i < lines.value.length; i++) {
    if (lines.value[i].start_ms <= positionMs.value) found = i
    else break
  }
  return found
})

/** 当前字：只计算当前行内的字级区间。 */
const activeWordIndex = computed(() => {
  const index = activeLineIndex.value
  if (index < 0) return -1
  const words = displayWords(lines.value[index])
  if (!words.length || positionMs.value < words[0].start_ms) return -1
  let found = -1
  for (let i = 0; i < words.length; i++) {
    if (words[i].start_ms <= positionMs.value) found = i
    else break
  }
  return found
})

function displayWords(line: MusicLyricLine): MusicLyricWord[] {
  if (line.words?.length) return line.words
  return [{ text: line.text, start_ms: line.start_ms, end_ms: line.end_ms }]
}

function lineText(line: MusicLyricLine): string {
  return line.text || displayWords(line).map((w) => w.text).join('')
}

function wordState(lineIndex: number, wordIndex: number): string {
  if (lineIndex < activeLineIndex.value) return 'is-sung'
  if (lineIndex > activeLineIndex.value) return ''
  if (wordIndex < activeWordIndex.value) return 'is-sung'
  if (wordIndex === activeWordIndex.value) return 'is-current'
  return ''
}

/** 点击歌词行跳转播放位置（复用播放器的 seek 能力）。 */
function jumpTo(line: MusicLyricLine): void {
  if (!player.hasTrack) return
  player.seek(line.start_ms / 1000)
}

function prefersReducedMotion(): boolean {
  return typeof window !== 'undefined' && window.matchMedia?.('(prefers-reduced-motion: reduce)').matches
}

/** 当前行居中滚动；用容器 scrollTo 避免带动整页滚动。 */
async function scrollToActive(): Promise<void> {
  await nextTick()
  const container = scrollRef.value
  const target = lineRefs.value[activeLineIndex.value]
  if (!container || !target) return
  const top = target.offsetTop - container.clientHeight / 2 + target.clientHeight / 2
  const behavior: ScrollBehavior = prefersReducedMotion() ? 'auto' : 'smooth'
  container.scrollTo({ top: Math.max(0, top), behavior })
}

function setLineRef(el: unknown, index: number): void {
  if (el && typeof el === 'object' && 'offsetTop' in el) {
    lineRefs.value[index] = el as HTMLElement
  }
}

async function loadLyrics(trackID: string): Promise<void> {
  loading.value = true
  emptyBackendMessage.value = ''
  loadFailed.value = false
  lyrics.value = null
  try {
    const res = await musicLyrics(trackID)
    // 切歌竞态：只接受最近一次请求的结果。
    if (player.currentTrack?.id !== trackID) return
    if (res.reason !== MUSIC_REASON.OK || !res.lines?.length) {
      emptyBackendMessage.value = res.message || ''
      loadFailed.value = res.reason !== MUSIC_REASON.OK && res.reason !== MUSIC_REASON.EMPTY
      return
    }
    lyrics.value = res
  } catch {
    if (player.currentTrack?.id !== trackID) return
    loadFailed.value = true
  } finally {
    if (player.currentTrack?.id === trackID) loading.value = false
  }
}

watch(
  () => player.currentTrack?.id,
  (id) => {
    lineRefs.value = []
    if (!id) {
      lyrics.value = null
      emptyBackendMessage.value = ''
      loadFailed.value = false
      return
    }
    void loadLyrics(id)
  },
  { immediate: true },
)

watch(activeLineIndex, () => {
  if (activeLineIndex.value >= 0) void scrollToActive()
})
</script>

<template>
  <section class="word-lyrics music-glass" :aria-label="t('music.lyrics.aria')">
    <header class="lyrics-head">
      <div class="min-w-0">
        <h2 class="music-section-title">{{ t('music.lyrics.title') }}</h2>
        <p v-if="track" class="lyrics-subtitle">
          {{ track.title }} · {{ track.artist }}
        </p>
      </div>
      <div class="music-segment" role="group" :aria-label="t('music.lyrics.modeGroupAria')">
        <button
          type="button"
          class="music-segment-btn"
          :class="{ 'is-active': mode === 'word' }"
          :aria-pressed="mode === 'word'"
          @click="mode = 'word'"
        >
          <el-icon :size="13"><EditPen /></el-icon>
          <span>{{ t('music.lyrics.modeWord') }}</span>
        </button>
        <button
          type="button"
          class="music-segment-btn"
          :class="{ 'is-active': mode === 'plain' }"
          :aria-pressed="mode === 'plain'"
          @click="mode = 'plain'"
        >
          <el-icon :size="13"><Document /></el-icon>
          <span>{{ t('music.lyrics.modePlain') }}</span>
        </button>
      </div>
    </header>

    <!-- 加载骨架：只在此处标记 aria-busy，不阻断播放器 -->
    <div v-if="loading" class="lyrics-skeleton" aria-busy="true">
      <div v-for="i in 6" :key="i" class="skeleton-line" :class="`sk-${i % 3}`" />
    </div>

    <!-- 无曲目 / 无歌词 / 加载失败：统一空状态，不阻断播放 -->
    <div v-else-if="!track || showEmpty" class="lyrics-empty" role="status" aria-live="polite">
      <div class="empty-art" aria-hidden="true">
        <el-icon :size="26">
          <WarningFilled v-if="loadFailed" />
          <Headset v-else />
        </el-icon>
      </div>
      <p class="empty-title">{{ !track ? t('music.lyrics.noTrack') : emptyMessage || t('music.lyrics.empty') }}</p>
      <p v-if="track && emptyMessage" class="empty-hint">{{ t('music.lyrics.unavailableHint') }}</p>
    </div>

    <div v-else ref="scrollRef" class="lyrics-scroll" tabindex="0" :aria-label="t('music.lyrics.listAria')">
      <div
        v-for="(line, index) in lines"
        :key="`${line.start_ms}-${index}`"
        :ref="(el) => setLineRef(el, index)"
        class="lyric-line"
        :class="{ 'is-active': index === activeLineIndex, 'is-passed': index < activeLineIndex }"
        role="button"
        tabindex="0"
        :aria-label="t('music.lyrics.jumpAria', { sec: (line.start_ms / 1000).toFixed(0), text: lineText(line) })"
        @click="jumpTo(line)"
        @keydown.enter="jumpTo(line)"
        @keydown.space.prevent="jumpTo(line)"
      >
        <template v-if="mode === 'word'">
          <span
            v-for="(word, wi) in displayWords(line)"
            :key="wi"
            class="lyric-word"
            :class="wordState(index, wi)"
          >{{ word.text }}</span>
        </template>
        <span v-else class="lyric-plain">{{ lineText(line) }}</span>
      </div>
    </div>

    <p class="lyrics-tip">{{ t('music.lyrics.footerTip') }}</p>
  </section>
</template>

<style scoped>
.word-lyrics {
  display: flex;
  height: 100%;
  min-height: 320px;
  flex-direction: column;
  overflow: hidden;
  border-radius: var(--music-radius-panel);
}
.lyrics-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 20px 22px 16px;
  border-bottom: 1px solid var(--c-border-soft);
}
.lyrics-subtitle {
  overflow: hidden;
  max-width: 340px;
  margin-top: 4px;
  color: var(--c-muted);
  font-size: 12px;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.lyrics-scroll {
  flex: 1;
  min-height: 0;
  padding: 34px 26px;
  overflow-y: auto;
  scrollbar-width: thin;
  scroll-behavior: auto;
  -webkit-mask-image: linear-gradient(to bottom, transparent, #000 12%, #000 86%, transparent);
  mask-image: linear-gradient(to bottom, transparent, #000 12%, #000 86%, transparent);
}
.lyric-line {
  display: flex;
  flex-wrap: wrap;
  align-content: center;
  gap: 1px;
  min-height: 44px;
  margin-bottom: 7px;
  padding: 5px 10px;
  border-radius: var(--music-radius-inner);
  color: var(--c-muted);
  color: color-mix(in srgb, var(--c-muted) 74%, transparent);
  cursor: pointer;
  font-size: 15px;
  line-height: 1.65;
  transition: color 240ms var(--music-ease), font-size 240ms var(--music-ease), transform 240ms var(--music-ease);
}
.lyric-line:hover {
  color: var(--c-secondary);
  background: var(--c-fill-faint);
}
.lyric-line.is-passed {
  color: var(--c-placeholder);
}
.lyric-line.is-active {
  color: var(--c-strong);
  font-size: 21px;
  font-weight: 600;
  letter-spacing: -0.02em;
  transform: translateX(2px);
}
.lyric-line:focus-visible,
.lyrics-scroll:focus-visible {
  outline: 2px solid var(--music-accent);
  outline-offset: 2px;
}
.lyric-word {
  white-space: pre;
  transition: color 300ms var(--music-ease-soft);
}
.lyric-word.is-sung {
  color: var(--music-accent);
}
.lyric-word.is-current {
  color: var(--c-strong);
}
.lyric-plain {
  white-space: pre-wrap;
}
.lyrics-skeleton {
  display: flex;
  flex: 1;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 16px;
  padding: 24px;
}
.skeleton-line {
  height: 12px;
  border-radius: 6px;
  background: linear-gradient(90deg, var(--c-surface-3), var(--c-fill), var(--c-surface-3));
  background-size: 200% 100%;
  animation: lyric-shimmer 1.4s ease-in-out infinite;
}
.sk-0 { width: 40%; }
.sk-1 { width: 70%; }
.sk-2 { width: 55%; }
@keyframes lyric-shimmer {
  0% { background-position: 200% 0; }
  100% { background-position: -200% 0; }
}
.lyrics-empty {
  display: flex;
  flex: 1;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 9px;
  padding: 24px;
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
.empty-title {
  color: var(--c-strong);
  font-size: 13px;
}
.empty-hint {
  color: var(--c-muted);
  font-size: 11px;
}
.lyrics-tip {
  padding: 10px 16px 13px;
  border-top: 1px solid var(--c-border-soft);
  color: var(--c-muted);
  font-size: 11px;
  text-align: center;
}
@media (max-width: 560px) {
  .lyrics-head {
    align-items: flex-start;
    flex-direction: column;
  }
}
@media (prefers-reduced-motion: reduce) {
  .lyric-line,
  .lyric-word {
    transition: none;
  }
  .lyric-line.is-active {
    transform: none;
  }
  .skeleton-line {
    animation: none;
  }
}
</style>

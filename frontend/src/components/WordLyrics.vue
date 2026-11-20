<script setup lang="ts">
/**
 * 逐字歌词面板（ticket 04）。
 *
 * 数据来自 Go 绑定边界的同一份领域结构：Words 非空时按字级高亮当前字，
 * 普通歌词视图只读每行的 Text 降级展示。播放进度与 seek 复用播放器 store，
 * 不另建播放器；无歌词、加载失败都给空状态，不阻断播放。
 */
import { computed, nextTick, ref, watch } from 'vue'
import { Document, EditPen, Headset, WarningFilled } from '@element-plus/icons-vue'

import { musicLyrics } from '@/api/backend'
import { useMusicPlayerStore } from '@/stores/musicPlayer'
import { MUSIC_REASON, type MusicLyricLine, type MusicLyricWord, type MusicLyrics } from '@/types/music'

type LyricMode = 'word' | 'plain'

const player = useMusicPlayerStore()

const lyrics = ref<MusicLyrics | null>(null)
const loading = ref(false)
const emptyMessage = ref('')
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

/** 点击歌词行跳转播放位置（复用 02 的播放器 seek 能力）。 */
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
  emptyMessage.value = ''
  lyrics.value = null
  try {
    const res = await musicLyrics(trackID)
    // 切歌竞态：只接受最近一次请求的结果。
    if (player.currentTrack?.id !== trackID) return
    if (res.reason !== MUSIC_REASON.OK || !res.lines?.length) {
      emptyMessage.value = res.message || '该曲目暂无歌词，先安心听歌吧'
      return
    }
    lyrics.value = res
  } catch {
    if (player.currentTrack?.id !== trackID) return
    emptyMessage.value = '逐字歌词加载失败，播放不受影响'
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
      emptyMessage.value = ''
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
  <section class="word-lyrics" aria-label="逐字歌词">
    <header class="lyrics-head">
      <div class="min-w-0">
        <h2 class="font-display text-base font-semibold text-c-strong">逐字歌词</h2>
        <p v-if="track" class="lyrics-subtitle">
          {{ track.title }} · {{ track.artist }}
        </p>
      </div>
      <div class="mode-switch" role="group" aria-label="歌词显示方式">
        <button
          type="button"
          class="mode-btn"
          :class="{ 'is-active': mode === 'word' }"
          :aria-pressed="mode === 'word'"
          @click="mode = 'word'"
        >
          <el-icon :size="14"><EditPen /></el-icon>
          <span>逐字</span>
        </button>
        <button
          type="button"
          class="mode-btn"
          :class="{ 'is-active': mode === 'plain' }"
          :aria-pressed="mode === 'plain'"
          @click="mode = 'plain'"
        >
          <el-icon :size="14"><Document /></el-icon>
          <span>普通</span>
        </button>
      </div>
    </header>

    <!-- 加载骨架：只在此处标记 aria-busy，不阻断播放器 -->
    <div v-if="loading" class="lyrics-skeleton" aria-busy="true">
      <div v-for="i in 6" :key="i" class="skeleton-line" :class="`sk-${i % 3}`" />
    </div>

    <!-- 无曲目 / 无歌词 / 加载失败：统一空状态，不阻断播放 -->
    <div v-else-if="!track || showEmpty" class="lyrics-empty" role="status" aria-live="polite">
      <el-icon :size="26" class="text-c-muted">
        <WarningFilled v-if="emptyMessage && emptyMessage.includes('失败')" />
        <Headset v-else />
      </el-icon>
      <p class="empty-title">{{ !track ? '播放一首曲目即可查看歌词' : emptyMessage || '该曲目暂无歌词' }}</p>
      <p v-if="track && emptyMessage" class="empty-hint">歌词不可用不影响当前播放</p>
    </div>

    <div v-else ref="scrollRef" class="lyrics-scroll" tabindex="0" aria-label="歌词列表，点击行可跳转播放位置">
      <div
        v-for="(line, index) in lines"
        :key="`${line.start_ms}-${index}`"
        :ref="(el) => setLineRef(el, index)"
        class="lyric-line"
        :class="{ 'is-active': index === activeLineIndex, 'is-passed': index < activeLineIndex }"
        role="button"
        tabindex="0"
        :aria-label="`跳转到 ${(line.start_ms / 1000).toFixed(0)} 秒：${lineText(line)}`"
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

    <p class="lyrics-tip">点击歌词行可跳转到对应播放位置</p>
  </section>
</template>

<style scoped>
.word-lyrics {
  display: flex;
  height: 100%;
  min-height: 320px;
  flex-direction: column;
  border: 1px solid var(--c-border-soft);
  border-radius: 12px;
  background: var(--c-surface);
  overflow: hidden;
}
.lyrics-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  padding: 14px 16px 10px;
  border-bottom: 1px solid var(--c-border-soft);
}
.lyrics-subtitle {
  overflow: hidden;
  margin-top: 3px;
  color: var(--c-muted);
  font-size: 12px;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.mode-switch {
  display: flex;
  flex-shrink: 0;
  gap: 2px;
  padding: 2px;
  border: 1px solid var(--c-border-soft);
  border-radius: 8px;
  background: var(--c-surface-2);
}
.mode-btn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 4px 8px;
  border: 0;
  border-radius: 6px;
  background: transparent;
  color: var(--c-muted);
  font-size: 12px;
  cursor: pointer;
  transition: color 180ms ease-out, background 180ms ease-out;
}
.mode-btn:hover {
  color: var(--c-strong);
}
.mode-btn.is-active {
  background: var(--c-fill);
  color: var(--c-strong);
}
.mode-btn:focus-visible,
.lyrics-scroll:focus-visible,
.lyric-line:focus-visible {
  outline: 2px solid var(--music-accent, rgb(var(--ac-brand-500)));
  outline-offset: 2px;
}
.lyrics-scroll {
  flex: 1;
  min-height: 0;
  padding: 24px 16px;
  overflow-y: auto;
  scrollbar-width: thin;
  scroll-behavior: auto;
}
.lyric-line {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 2px;
  min-height: 36px;
  padding: 6px 8px;
  border-radius: 8px;
  color: var(--c-muted);
  cursor: pointer;
  font-family: Manrope, Sora, sans-serif;
  font-size: 14px;
  line-height: 1.7;
  text-align: center;
  transition: color 200ms ease-out, transform 200ms ease-out, background 200ms ease-out;
}
.lyric-line:hover {
  background: var(--c-fill-faint);
  color: var(--c-secondary);
}
.lyric-line.is-passed {
  color: var(--c-faint);
}
.lyric-line.is-active {
  color: var(--c-strong);
  font-family: Sora, Manrope, sans-serif;
  font-size: 20px;
  font-weight: 500;
  transform: scale(1.02);
}
.lyric-word {
  white-space: pre;
  transition: color 180ms ease-out, text-shadow 180ms ease-out;
}
.lyric-word.is-sung {
  color: var(--music-accent, rgb(var(--ac-brand-500)));
}
.lyric-word.is-current {
  color: var(--c-strong);
  text-shadow: 0 0 12px var(--music-accent, rgb(var(--ac-brand-500)));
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
  gap: 14px;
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
  gap: 8px;
  padding: 24px;
  text-align: center;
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
  padding: 8px 16px 12px;
  border-top: 1px solid var(--c-border-soft);
  color: var(--c-muted);
  font-size: 11px;
  text-align: center;
}
@media (prefers-reduced-motion: reduce) {
  .lyric-line,
  .lyric-word,
  .mode-btn {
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

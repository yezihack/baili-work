<script setup lang="ts">
/**
 * AI 新闻 → 热点事件（对接 /api/v1/hot-topics 与 /api/v1/stories/{publicId}）。
 *
 * 展示当前多信源交叉验证的 Top 10 AI 热点事件；
 * 点击任意热点可展开事件脉络抽屉，浏览 AI 综述、一手/多方报道时间线以及前情/相关事件跳转。
 */
import { computed, onMounted, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { ArrowLeft, Connection, DocumentAdd, Link, Refresh, Tickets, TopRight } from '@element-plus/icons-vue'

import AINewsCacheBar from '@/components/ainews/AINewsCacheBar.vue'
import { fetchAINewsHotTopics, fetchAINewsStory, openNewsLink } from '@/api/ainews'
import { notifyActionError, saveDraftAsNote, saveDraftAsTodo } from '@/api/workbench'
import { useI18n } from '@/i18n'
import { useAINewsStore } from '@/stores/ainews'
import { useNavigationStore } from '@/stores/navigation'
import type {
  AINewsCacheMeta,
  AINewsHotTopic,
  AINewsNotice,
  AINewsStory,
} from '@/types/ainews'
import {
  formatNewsDateTime,
  formatNewsRelativeTime,
  splitDigestParagraphs,
} from '@/utils/ainews'
import { buildNoteFromAIStory, buildTodoFromLink } from '@/utils/workbench-handoff'

const { t, locale } = useI18n()
const newsStore = useAINewsStore()
const navStore = useNavigationStore()
const canSaveNote = computed(() => !!navStore.findByViewKey('notes'))
const canAddTodo = computed(() => !!navStore.findByViewKey('todo'))

const loading = ref(false)
const error = ref('')
const topics = ref<AINewsHotTopic[]>([])
const cache = ref<AINewsCacheMeta | null>(null)
const notice = ref<AINewsNotice | null>(null)

// 事件脉络抽屉状态
const drawerOpen = ref(false)
const storyLoading = ref(false)
const storyError = ref('')
const story = ref<AINewsStory | null>(null)
const storyCache = ref<AINewsCacheMeta | null>(null)
const storyHistory = ref<string[]>([])
let storySeq = 0

const digestParagraphs = computed(() => splitDigestParagraphs(story.value?.digest))

function rankBadgeClass(rank: number): string {
  if (rank === 1) return 'border-rose-500/45 bg-rose-500/18 text-rose-300'
  if (rank === 2) return 'border-brand-500/45 bg-brand-500/18 text-brand-300'
  if (rank === 3) return 'border-amber-400/45 bg-amber-500/15 text-amber-300'
  return 'border-c-border bg-c-bg text-c-muted'
}

async function loadTopics(forceRefresh = false): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    const res = await fetchAINewsHotTopics(newsStore.lang, forceRefresh)
    topics.value = res.items ?? []
    cache.value = res.cache ?? null
    notice.value = res.notice ?? null
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
  } finally {
    loading.value = false
  }
}

async function openStory(publicId: string, pushHistory = false, forceRefresh = false): Promise<void> {
  if (!publicId) {
    ElMessage.info(t('ainews.hot.noStory'))
    return
  }
  if (pushHistory && story.value?.publicId && story.value.publicId !== publicId) {
    storyHistory.value.push(story.value.publicId)
  } else if (!pushHistory) {
    storyHistory.value = []
  }

  drawerOpen.value = true
  const seq = ++storySeq
  storyLoading.value = true
  storyError.value = ''
  try {
    const res = await fetchAINewsStory(publicId, newsStore.lang, forceRefresh)
    if (seq !== storySeq) return
    story.value = res.story
    storyCache.value = res.cache ?? null
  } catch (err) {
    if (seq !== storySeq) return
    storyError.value = err instanceof Error ? err.message : String(err)
  } finally {
    if (seq === storySeq) storyLoading.value = false
  }
}

function goBackStory(): void {
  const prev = storyHistory.value.pop()
  if (prev) {
    void openStory(prev, false, false)
  }
}

function openExternalSafe(url?: string): void {
  void openNewsLink(url)
}

async function onStoryToNote(): Promise<void> {
  if (!story.value) return
  try {
    await saveDraftAsNote(buildNoteFromAIStory(story.value))
  } catch (err) {
    notifyActionError(t('ainews.msg.toNoteFailed'), err)
  }
}

async function onStoryToTodo(): Promise<void> {
  if (!story.value) return
  try {
    await saveDraftAsTodo(
      buildTodoFromLink(
        t('ainews.handoff.hotTodoPrefix'),
        story.value.title,
        story.value.digest || story.value.latest,
        story.value.links.aihot,
      ),
    )
  } catch (err) {
    notifyActionError(t('ainews.msg.toTodoFailed'), err)
  }
}

watch(
  () => newsStore.lang,
  () => {
    void loadTopics(false)
    if (drawerOpen.value && story.value?.publicId) {
      void openStory(story.value.publicId, false, false)
    }
  },
)

onMounted(() => {
  void loadTopics(false)
})
</script>

<template>
  <main class="ainews-scroll h-full min-h-0 overflow-y-auto">
    <div class="mx-auto max-w-6xl space-y-4 px-6 py-5">
      <header class="flex flex-wrap items-start justify-between gap-3">
        <div class="min-w-0">
          <p class="wb-eyebrow">{{ t('ainews.hot.eyebrow') }}</p>
          <h1 class="mt-0.5 text-lg font-semibold text-c-strong">{{ t('ainews.hot.title') }}</h1>
          <p class="mt-0.5 text-xs text-c-muted">
            {{ t('ainews.hot.subtitle') }}
          </p>
        </div>

        <div class="flex shrink-0 items-center gap-2">
          <div
            class="inline-flex rounded-lg border border-c-border bg-c-surface p-0.5 text-xs"
            role="group"
            :aria-label="t('ainews.lang.switchAria')"
          >
            <button
              type="button"
              :aria-pressed="newsStore.lang === 'zh'"
              class="rounded-md px-2.5 py-1 transition-colors"
              :class="
                newsStore.lang === 'zh'
                  ? 'bg-brand-500/20 font-medium text-brand-300'
                  : 'text-c-muted hover:text-c-text'
              "
              @click="newsStore.setLang('zh')"
            >
              {{ t('ainews.lang.zh') }}
            </button>
            <button
              type="button"
              :aria-pressed="newsStore.lang === 'en'"
              class="rounded-md px-2.5 py-1 transition-colors"
              :class="
                newsStore.lang === 'en'
                  ? 'bg-brand-500/20 font-medium text-brand-300'
                  : 'text-c-muted hover:text-c-text'
              "
              @click="newsStore.setLang('en')"
            >
              {{ t('ainews.lang.en') }}
            </button>
          </div>
          <el-button size="small" :loading="loading" @click="loadTopics(true)">
            <el-icon class="mr-1" aria-hidden="true"><Refresh /></el-icon>
            {{ t('common.refresh') }}
          </el-button>
        </div>
      </header>

      <AINewsCacheBar :cache="cache" :notice="notice" source-url="https://aihot.news/hot">
        <span class="text-[11.5px] text-c-placeholder">{{ t('ainews.hot.totalCount', { count: topics.length }) }}</span>
      </AINewsCacheBar>

      <div
        v-if="error && !loading"
        role="alert"
        class="wb-card flex items-center justify-between gap-3 border-rose-500/35 p-4 text-xs text-rose-400"
      >
        <span>{{ error }}</span>
        <el-button size="small" type="primary" plain @click="loadTopics(true)">{{ t('common.retry') }}</el-button>
      </div>

      <div v-if="loading && topics.length === 0" class="ainews-hot-grid">
        <div v-for="n in 6" :key="n" class="wb-card p-4">
          <el-skeleton :rows="3" animated />
        </div>
      </div>

      <div v-else-if="!loading && !error && topics.length === 0" class="wb-card py-12 text-center text-xs text-c-muted">
        {{ t('ainews.hot.empty') }}
      </div>

      <section v-else class="ainews-hot-grid" :aria-label="t('ainews.hot.listAria')">
        <article
          v-for="item in topics"
          :key="item.id"
          class="ainews-hot-card wb-card flex flex-col p-4 transition-colors hover:border-c-border-strong"
        >
          <header class="flex items-start gap-3">
            <span
              class="inline-flex h-7 w-8 shrink-0 items-center justify-center rounded-lg border font-mono text-xs font-semibold"
              :class="rankBadgeClass(item.rank)"
            >
              #{{ item.rank }}
            </span>
            <div class="min-w-0 flex-1">
              <h2 class="text-[14.5px] font-semibold leading-snug text-c-strong">
                <button
                  type="button"
                  class="text-left transition-colors hover:text-brand-400 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-500"
                  @click="item.storyPublicId ? openStory(item.storyPublicId) : openExternalSafe(item.links.original || item.links.aihot)"
                >
                  {{ item.title }}
                </button>
              </h2>
              <div class="mt-1 flex flex-wrap items-center gap-x-2 gap-y-0.5 text-[11.5px] text-c-placeholder">
                <span>{{ t('ainews.hot.firstSource', { name: item.source?.name || '—' }) }}</span>
                <span aria-hidden="true">·</span>
                <time :datetime="item.latestAt" :title="formatNewsDateTime(item.latestAt)">
                  {{ t('ainews.hot.updatedAt', { rel: formatNewsRelativeTime(item.latestAt, undefined, locale) }) }}
                </time>
              </div>
            </div>
          </header>

          <!-- 热度指标条 -->
          <div class="mt-3 grid grid-cols-3 gap-2 rounded-lg border border-c-border-soft bg-c-bg/70 px-3 py-2 text-center">
            <div>
              <div class="font-mono text-sm font-semibold text-c-strong">{{ item.sourceCount }}</div>
              <div class="text-[10.5px] text-c-placeholder">{{ t('ainews.hot.metricSources') }}</div>
            </div>
            <div>
              <div class="font-mono text-sm font-semibold text-brand-300">{{ item.signalCount }}</div>
              <div class="text-[10.5px] text-c-placeholder">{{ t('ainews.hot.metricSignals') }}</div>
            </div>
            <div>
              <div class="font-mono text-sm font-semibold text-sky-300">{{ item.participantCount }}</div>
              <div class="text-[10.5px] text-c-placeholder">{{ t('ainews.hot.metricParticipants') }}</div>
            </div>
          </div>

          <!-- 参与报道的信源标签 -->
          <div v-if="item.sourceNames?.length" class="mt-3 flex flex-wrap gap-1.5">
            <span
              v-for="name in item.sourceNames.slice(0, 4)"
              :key="name"
              class="max-w-[180px] truncate rounded border border-c-border-soft bg-c-surface px-2 py-0.5 text-[11px] text-c-muted"
              :title="name"
            >
              {{ name }}
            </span>
            <span
              v-if="item.sourceNames.length > 4"
              class="rounded border border-c-border-soft bg-c-fill-faint px-2 py-0.5 text-[11px] text-c-placeholder"
            >
              +{{ item.sourceNames.length - 4 }}
            </span>
          </div>

          <footer class="mt-auto flex flex-wrap items-center justify-between gap-2 border-t border-c-border-soft pt-3">
            <button
              v-if="item.storyPublicId"
              type="button"
              :aria-label="t('ainews.hot.openStoryAria', { title: item.title })"
              class="inline-flex min-h-[28px] items-center gap-1 rounded-md border border-brand-500/35 bg-brand-500/12 px-2.5 py-1 text-xs font-medium text-brand-300 transition-colors hover:bg-brand-500/20"
              @click="openStory(item.storyPublicId)"
            >
              <el-icon :size="13" aria-hidden="true"><Connection /></el-icon>
              <span>{{ t('ainews.hot.viewStory') }}</span>
            </button>
            <span v-else class="text-[11px] text-c-placeholder">{{ t('ainews.hot.noStoryShort') }}</span>

            <div class="flex items-center gap-1">
              <button
                type="button"
                :aria-label="t('ainews.action.openOriginalAria', { title: item.title })"
                class="inline-flex min-h-[28px] items-center gap-1 rounded-md px-2 py-1 text-xs text-c-muted transition-colors hover:bg-c-fill hover:text-c-text"
                @click="openExternalSafe(item.links.original)"
              >
                <el-icon :size="13" aria-hidden="true"><TopRight /></el-icon>
                <span>{{ t('ainews.action.originalShort') }}</span>
              </button>
              <button
                type="button"
                :aria-label="t('ainews.action.viewAihotAria', { title: item.title })"
                class="inline-flex min-h-[28px] items-center gap-1 rounded-md px-2 py-1 text-xs text-c-muted transition-colors hover:bg-c-fill hover:text-c-text"
                @click="openExternalSafe(item.links.story || item.links.aihot)"
              >
                <el-icon :size="13" aria-hidden="true"><Link /></el-icon>
                <span>AIHOT</span>
              </button>
            </div>
          </footer>
        </article>
      </section>
    </div>

    <!-- 事件脉络详情抽屉 -->
    <el-drawer
      v-model="drawerOpen"
      direction="rtl"
      size="min(680px, 92vw)"
      :destroy-on-close="false"
    >
      <template #header>
        <div class="flex min-w-0 flex-1 items-center gap-2 pr-2">
          <button
            v-if="storyHistory.length > 0"
            type="button"
            :aria-label="t('ainews.hot.drawer.backAria')"
            class="inline-flex h-7 w-7 shrink-0 items-center justify-center rounded-md border border-c-border text-c-secondary hover:bg-c-fill"
            @click="goBackStory"
          >
            <el-icon :size="14" aria-hidden="true"><ArrowLeft /></el-icon>
          </button>
          <span class="truncate text-sm font-semibold text-c-strong">
            {{ story?.title || t('ainews.hot.drawer.defaultTitle') }}
          </span>
        </div>
      </template>

      <div class="space-y-4">
        <div v-if="storyLoading && !story" class="space-y-3">
          <el-skeleton :rows="8" animated />
        </div>

        <div
          v-else-if="storyError"
          role="alert"
          class="rounded-lg border border-rose-500/35 bg-rose-500/10 p-3 text-xs text-rose-400"
        >
          {{ storyError }}
        </div>

        <template v-else-if="story">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="flex flex-wrap items-center gap-2 text-xs">
              <span
                class="rounded-md border px-2 py-0.5 text-[11px] font-medium"
                :class="
                  story.status === 'active'
                    ? 'border-brand-500/40 bg-brand-500/15 text-brand-300'
                    : 'border-c-border bg-c-fill-faint text-c-muted'
                "
              >
                {{
                  story.status === 'active'
                    ? t('ainews.hot.drawer.statusActive')
                    : t('ainews.hot.drawer.statusSettled')
                }}
              </span>
              <span class="text-c-muted">
                {{ t('ainews.hot.drawer.coverage', { sources: story.sourceCount, reports: story.reportCount }) }}
              </span>
              <span class="text-c-placeholder">
                {{ t('ainews.hot.drawer.firstReport', { time: formatNewsDateTime(story.firstReportAt) }) }}
              </span>
            </div>

            <div class="flex flex-wrap items-center gap-1.5">
              <el-button v-if="canSaveNote" size="small" plain @click="onStoryToNote">
                <el-icon class="mr-1" aria-hidden="true"><DocumentAdd /></el-icon>
                {{ t('ainews.action.toNote') }}
              </el-button>
              <el-button v-if="canAddTodo" size="small" plain @click="onStoryToTodo">
                <el-icon class="mr-1" aria-hidden="true"><Tickets /></el-icon>
                {{ t('ainews.action.toTodo') }}
              </el-button>
              <el-button
                size="small"
                :loading="storyLoading"
                @click="openStory(story.publicId, false, true)"
              >
                {{ t('common.refresh') }}
              </el-button>
              <el-button size="small" plain @click="openExternalSafe(story.links.aihot)">
                {{ t('ainews.hot.drawer.aihotTopic') }}
              </el-button>
            </div>
          </div>

          <AINewsCacheBar v-if="storyCache" :cache="storyCache" :source-url="story.links.aihot" />

          <!-- AI 事件综述 -->
          <section v-if="digestParagraphs.length" class="rounded-xl border border-brand-500/25 bg-c-surface-2 p-4">
            <div class="flex items-center justify-between gap-2">
              <h3 class="text-xs font-semibold tracking-wide text-brand-300">{{ t('ainews.hot.drawer.digestTitle') }}</h3>
              <span v-if="story.digestUpdatedAt" class="text-[11px] text-c-placeholder">
                {{ t('ainews.hot.drawer.digestUpdated', { time: formatNewsDateTime(story.digestUpdatedAt) }) }}
              </span>
            </div>
            <div class="mt-2.5 space-y-2.5 text-[13px] leading-relaxed text-c-text">
              <p v-for="(para, idx) in digestParagraphs" :key="idx">{{ para }}</p>
            </div>
          </section>

          <!-- 前情与关联脉络 -->
          <section
            v-if="story.storyline?.length || story.related?.length"
            class="space-y-2.5 rounded-xl border border-c-border bg-c-bg p-3.5"
          >
            <h3 class="text-xs font-semibold text-c-secondary">{{ t('ainews.hot.drawer.relatedTitle') }}</h3>
            <div class="flex flex-wrap gap-2">
              <button
                v-for="nb in [...(story.storyline ?? []), ...(story.related ?? [])]"
                :key="nb.publicId"
                type="button"
                class="inline-flex max-w-full items-center gap-1.5 rounded-lg border border-c-border bg-c-surface px-2.5 py-1.5 text-left text-xs text-c-text transition-colors hover:border-brand-500/50 hover:text-brand-300"
                @click="openStory(nb.publicId, true, false)"
              >
                <span class="shrink-0 rounded bg-c-fill px-1.5 py-0.5 text-[10px] text-c-muted">
                  {{ nb.relation }}
                </span>
                <span class="truncate">{{ nb.title }}</span>
              </button>
            </div>
          </section>

          <!-- 报道时间线 -->
          <section class="space-y-3">
            <h3 class="text-xs font-semibold text-c-secondary">
              {{ t('ainews.hot.drawer.timelineTitle', { count: story.reports?.length ?? 0 }) }}
            </h3>
            <ol class="relative space-y-3 border-l border-c-border pl-4">
              <li v-for="rep in story.reports" :key="rep.id" class="relative">
                <span
                  class="absolute -left-[21px] top-1.5 h-2.5 w-2.5 rounded-full border-2 border-c-surface"
                  :class="rep.source?.firstParty ? 'bg-emerald-400' : 'bg-brand-400/80'"
                  aria-hidden="true"
                />
                <article class="rounded-lg border border-c-border-soft bg-c-surface-2 p-3">
                  <div class="flex flex-wrap items-center justify-between gap-2 text-[11px]">
                    <div class="flex items-center gap-1.5">
                      <span
                        v-if="rep.source?.firstParty"
                        class="rounded border border-emerald-500/35 bg-emerald-500/12 px-1.5 py-0.5 text-[10px] font-medium text-emerald-300"
                      >
                        {{ t('ainews.hot.drawer.firstParty') }}
                      </span>
                      <span class="font-medium text-c-secondary">{{ rep.source?.name }}</span>
                    </div>
                    <time class="font-mono text-c-placeholder" :datetime="rep.publishedAt">
                      {{ formatNewsDateTime(rep.publishedAt) }}
                    </time>
                  </div>
                  <h4 class="mt-1.5 text-[13.5px] font-medium leading-snug text-c-strong">
                    {{ rep.title }}
                  </h4>
                  <p v-if="rep.summary" class="mt-1 text-xs leading-relaxed text-c-muted">
                    {{ rep.summary }}
                  </p>
                  <div class="mt-2 flex items-center justify-end gap-2 text-[11.5px]">
                    <button
                      v-if="rep.links.original"
                      type="button"
                      class="text-brand-400 hover:underline"
                      @click="openExternalSafe(rep.links.original)"
                    >
                      {{ t('ainews.action.readOriginal') }}
                    </button>
                    <button
                      v-if="rep.links.aihot"
                      type="button"
                      class="text-c-muted hover:text-c-text"
                      @click="openExternalSafe(rep.links.aihot)"
                    >
                      AIHOT
                    </button>
                  </div>
                </article>
              </li>
            </ol>
          </section>
        </template>
      </div>
    </el-drawer>
  </main>
</template>

<style scoped>
.ainews-scroll {
  scrollbar-gutter: stable;
  overscroll-behavior: contain;
}

.ainews-hot-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(100%, 340px), 1fr));
  gap: 0.875rem;
}

.ainews-hot-card {
  container-type: inline-size;
}
</style>

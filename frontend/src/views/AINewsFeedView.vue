<script setup lang="ts">
/**
 * AI 新闻 → 最新资讯（对接 /api/v1/items）。
 *
 * 支持编辑精选 / 全部动态、近 24 小时 / 近 7 天、入库 / 发布排序、
 * 分类筛选、中英切换、关键词检索（2-200 字符）及游标分页加载更多。
 */
import { computed, onMounted, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { CopyDocument, DocumentAdd, Link, Refresh, Search, Tickets, TopRight } from '@element-plus/icons-vue'

import AINewsCacheBar from '@/components/ainews/AINewsCacheBar.vue'
import { copyNewsLink, listAINewsItems, openNewsLink } from '@/api/ainews'
import { notifyActionError, saveDraftAsNote, saveDraftAsTodo } from '@/api/workbench'
import { useI18n } from '@/i18n'
import { useAINewsStore } from '@/stores/ainews'
import { useNavigationStore } from '@/stores/navigation'
import { useWorkbenchHandoffStore } from '@/stores/workbenchHandoff'
import {
  AINEWS_CATEGORIES,
  type AINewsCacheMeta,
  type AINewsItem,
  type AINewsMode,
  type AINewsNotice,
  type AINewsSortBy,
  type AINewsWindow,
} from '@/types/ainews'
import {
  categoryMeta,
  formatNewsDateTime,
  formatNewsRelativeTime,
  validateSearchQuery,
} from '@/utils/ainews'
import { buildNoteFromAINews, buildTodoFromLink } from '@/utils/workbench-handoff'

const { t, locale } = useI18n()
const newsStore = useAINewsStore()
const navStore = useNavigationStore()
const handoff = useWorkbenchHandoffStore()

const canSaveNote = computed(() => !!navStore.findByViewKey('notes'))
const canAddTodo = computed(() => !!navStore.findByViewKey('todo'))

const mode = ref<AINewsMode>('selected')
const windowRange = ref<AINewsWindow>('7d')
const sortBy = ref<AINewsSortBy>('timeline')
const category = ref('')
const keywordInput = ref('')
const activeQuery = ref('')
const queryHint = ref('')

const loading = ref(false)
const loadingMore = ref(false)
const error = ref('')
const items = ref<AINewsItem[]>([])
const hasMore = ref(false)
const nextCursor = ref('')
const cache = ref<AINewsCacheMeta | null>(null)
const notice = ref<AINewsNotice | null>(null)

let loadSeq = 0

const categories = computed(() =>
  AINEWS_CATEGORIES.map((c) => ({
    key: c.key,
    label: c.key ? categoryMeta(c.key, locale.value).label : t('common.all'),
  })),
)

const activeCategoryLabel = computed(
  () => categories.value.find((c) => c.key === category.value)?.label ?? t('common.all'),
)

function toneClass(tone: string): string {
  switch (tone) {
    case 'brand':
      return 'border-brand-500/35 bg-brand-500/12 text-brand-300'
    case 'sky':
      return 'border-sky-400/35 bg-sky-500/12 text-sky-300'
    case 'amber':
      return 'border-amber-400/35 bg-amber-500/12 text-amber-300'
    case 'violet':
      return 'border-violet-400/35 bg-violet-500/12 text-violet-300'
    case 'emerald':
      return 'border-emerald-400/35 bg-emerald-500/12 text-emerald-300'
    case 'rose':
      return 'border-rose-400/35 bg-rose-500/12 text-rose-300'
    default:
      return 'border-c-border bg-c-fill-faint text-c-muted'
  }
}

function scoreClass(score: number): string {
  if (score >= 85) return 'border-brand-500/40 bg-brand-500/15 text-brand-300'
  if (score >= 70) return 'border-emerald-500/35 bg-emerald-500/12 text-emerald-300'
  return 'border-c-border bg-c-fill-faint text-c-muted'
}

async function load(forceRefresh = false): Promise<void> {
  const seq = ++loadSeq
  loading.value = true
  error.value = ''
  try {
    const res = await listAINewsItems({
      mode: mode.value,
      category: category.value,
      window: windowRange.value,
      by: sortBy.value,
      query: activeQuery.value,
      limit: 30,
      lang: newsStore.lang,
      forceRefresh,
    })
    if (seq !== loadSeq) return
    items.value = res.items ?? []
    hasMore.value = !!res.page?.hasMore
    nextCursor.value = res.page?.nextCursor ?? ''
    cache.value = res.cache ?? null
    notice.value = res.notice ?? null
  } catch (err) {
    if (seq !== loadSeq) return
    error.value = err instanceof Error ? err.message : String(err)
  } finally {
    if (seq === loadSeq) loading.value = false
  }
}

async function loadMore(): Promise<void> {
  if (!hasMore.value || !nextCursor.value || loadingMore.value) return
  const seq = loadSeq
  loadingMore.value = true
  try {
    const res = await listAINewsItems({
      mode: mode.value,
      category: category.value,
      window: windowRange.value,
      by: sortBy.value,
      query: activeQuery.value,
      limit: 30,
      cursor: nextCursor.value,
      lang: newsStore.lang,
      forceRefresh: false,
    })
    if (seq !== loadSeq) return
    const existing = new Set(items.value.map((i) => i.id))
    const appended = (res.items ?? []).filter((i) => !existing.has(i.id))
    items.value = [...items.value, ...appended]
    hasMore.value = !!res.page?.hasMore
    nextCursor.value = res.page?.nextCursor ?? ''
    cache.value = res.cache ?? cache.value
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : t('ainews.feed.loadMoreFailed'))
  } finally {
    loadingMore.value = false
  }
}

function submitSearch(): void {
  const check = validateSearchQuery(keywordInput.value, locale.value)
  if (!check.ok) {
    queryHint.value = check.error
    return
  }
  queryHint.value = ''
  activeQuery.value = check.query
  void load(false)
}

function clearSearch(): void {
  keywordInput.value = ''
  queryHint.value = ''
  if (activeQuery.value) {
    activeQuery.value = ''
    void load(false)
  }
}

async function onOpenOriginal(item: AINewsItem): Promise<void> {
  const ok = await openNewsLink(item.links.original || item.links.aihot)
  if (!ok) ElMessage.warning(t('ainews.feed.noOriginalLink'))
}

async function onOpenAIHOT(item: AINewsItem): Promise<void> {
  const ok = await openNewsLink(item.links.aihot)
  if (!ok) ElMessage.warning(t('ainews.feed.noAihotLink'))
}

async function onCopyLink(item: AINewsItem): Promise<void> {
  const ok = await copyNewsLink(item.links.original || item.links.aihot)
  if (ok) ElMessage.success(t('ainews.feed.linkCopied'))
  else ElMessage.warning(t('ainews.feed.noCopyLink'))
}

async function onToNote(item: AINewsItem): Promise<void> {
  try {
    await saveDraftAsNote(buildNoteFromAINews(item))
  } catch (err) {
    notifyActionError(t('ainews.msg.toNoteFailed'), err)
  }
}

async function onToTodo(item: AINewsItem): Promise<void> {
  try {
    await saveDraftAsTodo(
      buildTodoFromLink(
        t('ainews.handoff.feedTodoPrefix'),
        item.title,
        item.summary || item.reason,
        item.links.original || item.links.aihot,
      ),
    )
  } catch (err) {
    notifyActionError(t('ainews.msg.toTodoFailed'), err)
  }
}

function consumePendingSearch(): boolean {
  const pending = handoff.takePendingNewsQuery()
  if (!pending) return false
  const check = validateSearchQuery(pending, locale.value)
  if (!check.ok) return false
  keywordInput.value = check.query
  activeQuery.value = check.query
  queryHint.value = ''
  void load(false)
  return true
}

watch(locale, () => {
  if (queryHint.value) {
    queryHint.value = validateSearchQuery(keywordInput.value, locale.value).error
  }
})

watch([mode, windowRange, sortBy, category, () => newsStore.lang], () => {
  void load(false)
})

watch(
  () => handoff.pendingNewsQuery,
  (q) => {
    if (q) consumePendingSearch()
  },
)

onMounted(() => {
  if (!consumePendingSearch()) {
    void load(false)
  }
})
</script>

<template>
  <main class="ainews-scroll h-full min-h-0 overflow-y-auto">
    <div class="mx-auto max-w-5xl space-y-4 px-6 py-5">
      <!-- 顶部标题栏 -->
      <header class="flex flex-wrap items-start justify-between gap-3">
        <div class="min-w-0">
          <p class="wb-eyebrow">{{ t('ainews.feed.eyebrow') }}</p>
          <h1 class="mt-0.5 text-lg font-semibold text-c-strong">{{ t('ainews.feed.title') }}</h1>
          <p class="mt-0.5 text-xs text-c-muted">
            {{ t('ainews.feed.subtitle') }}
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

          <el-button size="small" :loading="loading" @click="load(true)">
            <el-icon class="mr-1" aria-hidden="true"><Refresh /></el-icon>
            {{ t('common.refresh') }}
          </el-button>
        </div>
      </header>

      <!-- 筛选与检索工具条 -->
      <section class="wb-card space-y-3 p-4" :aria-label="t('ainews.feed.filterAria')">
        <div class="flex flex-wrap items-center gap-2.5">
          <!-- 精选 / 全部 -->
          <div
            class="inline-flex rounded-lg border border-c-border bg-c-bg p-0.5 text-xs"
            role="group"
            :aria-label="t('ainews.feed.scopeAria')"
          >
            <button
              type="button"
              :aria-pressed="mode === 'selected'"
              class="rounded-md px-2.5 py-1 transition-colors"
              :class="
                mode === 'selected'
                  ? 'bg-brand-500/20 font-medium text-brand-300'
                  : 'text-c-muted hover:text-c-text'
              "
              @click="mode = 'selected'"
            >
              {{ t('ainews.feed.modeSelected') }}
            </button>
            <button
              type="button"
              :aria-pressed="mode === 'all'"
              class="rounded-md px-2.5 py-1 transition-colors"
              :class="
                mode === 'all'
                  ? 'bg-brand-500/20 font-medium text-brand-300'
                  : 'text-c-muted hover:text-c-text'
              "
              @click="mode = 'all'"
            >
              {{ t('ainews.feed.modeAll') }}
            </button>
          </div>

          <!-- 时间窗 -->
          <div
            class="inline-flex rounded-lg border border-c-border bg-c-bg p-0.5 text-xs"
            role="group"
            :aria-label="t('ainews.feed.windowAria')"
          >
            <button
              type="button"
              :aria-pressed="windowRange === '24h'"
              class="rounded-md px-2.5 py-1 transition-colors"
              :class="
                windowRange === '24h'
                  ? 'bg-c-surface font-medium text-c-strong shadow-sm'
                  : 'text-c-muted hover:text-c-text'
              "
              @click="windowRange = '24h'"
            >
              {{ t('ainews.feed.window24h') }}
            </button>
            <button
              type="button"
              :aria-pressed="windowRange === '7d'"
              class="rounded-md px-2.5 py-1 transition-colors"
              :class="
                windowRange === '7d'
                  ? 'bg-c-surface font-medium text-c-strong shadow-sm'
                  : 'text-c-muted hover:text-c-text'
              "
              @click="windowRange = '7d'"
            >
              {{ t('ainews.feed.window7d') }}
            </button>
          </div>

          <!-- 排序方式 -->
          <el-select v-model="sortBy" size="small" class="!w-36" :aria-label="t('ainews.feed.sortAria')">
            <el-option :label="t('ainews.feed.sortTimeline')" value="timeline" />
            <el-option :label="t('ainews.feed.sortPublished')" value="published" />
          </el-select>

          <!-- 搜索框 -->
          <form
            class="flex min-w-[220px] flex-1 items-center gap-1.5"
            @submit.prevent="submitSearch"
          >
            <el-input
              v-model="keywordInput"
              size="small"
              clearable
              :placeholder="t('ainews.feed.searchPlaceholder')"
              :aria-label="t('ainews.feed.searchAria')"
              @clear="clearSearch"
            >
              <template #prefix>
                <el-icon aria-hidden="true"><Search /></el-icon>
              </template>
            </el-input>
            <el-button size="small" type="primary" plain native-type="submit">
              {{ t('common.search') }}
            </el-button>
          </form>
        </div>

        <p v-if="queryHint" role="alert" class="text-xs text-rose-400">
          {{ queryHint }}
        </p>

        <!-- 分类胶囊 -->
        <div class="ainews-pill-row flex flex-wrap items-center gap-1.5" role="group" :aria-label="t('ainews.feed.categoryAria')">
          <button
            v-for="cat in categories"
            :key="cat.key"
            type="button"
            :aria-pressed="category === cat.key"
            class="min-h-[28px] rounded-full border px-3 py-0.5 text-xs transition-colors"
            :class="
              category === cat.key
                ? 'border-brand-500/50 bg-brand-500/18 font-medium text-brand-300'
                : 'border-c-border bg-c-bg text-c-muted hover:border-c-border-strong hover:text-c-text'
            "
            @click="category = cat.key"
          >
            {{ cat.label }}
          </button>
        </div>
      </section>

      <!-- 来源与缓存状态条 -->
      <AINewsCacheBar :cache="cache" :notice="notice" source-url="https://aihot.news">
        <div class="flex items-center gap-2 text-[11.5px] text-c-placeholder">
          <span v-if="activeQuery" class="inline-flex items-center gap-1 rounded bg-brand-500/15 px-2 py-0.5 text-brand-300">
            {{ t('ainews.feed.activeQuery', { q: activeQuery }) }}
            <button
              type="button"
              class="ml-0.5 text-brand-200 hover:text-c-strong"
              :aria-label="t('ainews.feed.clearQueryAria')"
              @click="clearSearch"
            >
              ×
            </button>
          </span>
          <span>{{ t('ainews.feed.loadedSummary', { category: activeCategoryLabel, count: items.length }) }}</span>
        </div>
      </AINewsCacheBar>

      <!-- 错误态 -->
      <div
        v-if="error && !loading"
        role="alert"
        class="wb-card flex flex-wrap items-center justify-between gap-3 border-rose-500/35 p-4 text-xs text-rose-400"
      >
        <span>{{ error }}</span>
        <el-button size="small" type="primary" plain @click="load(true)">{{ t('common.retry') }}</el-button>
      </div>

      <!-- 骨架屏 -->
      <div v-if="loading && items.length === 0" class="space-y-3">
        <div v-for="n in 5" :key="n" class="wb-card p-4">
          <el-skeleton :rows="3" animated />
        </div>
      </div>

      <!-- 空态 -->
      <div v-else-if="!loading && !error && items.length === 0" class="wb-card py-12 text-center">
        <p class="text-sm font-medium text-c-secondary">{{ t('ainews.feed.emptyTitle') }}</p>
        <p class="mt-1 text-xs text-c-placeholder">
          {{ t('ainews.feed.emptyHint') }}
        </p>
      </div>

      <!-- 资讯流卡片列表 -->
      <section v-else class="space-y-3" :aria-label="t('ainews.feed.listAria')">
        <article
          v-for="item in items"
          :key="item.id"
          class="ainews-card wb-card p-4 transition-colors hover:border-c-border-strong"
        >
          <header class="flex flex-wrap items-center justify-between gap-2 text-[11.5px]">
            <div class="flex flex-wrap items-center gap-1.5">
              <span
                class="inline-flex items-center rounded-md border px-2 py-0.5 text-[11px] font-medium"
                :class="toneClass(categoryMeta(item.category, locale).tone)"
              >
                {{ categoryMeta(item.category, locale).label }}
              </span>
              <span
                v-if="item.score !== null && item.score !== undefined"
                class="inline-flex items-center rounded-md border px-1.5 py-0.5 font-mono text-[11px]"
                :class="scoreClass(item.score)"
                :title="t('ainews.feed.scoreTip')"
              >
                {{ t('ainews.feed.scoreValue', { score: Math.round(item.score) }) }}
              </span>
              <span
                v-if="item.selected && mode === 'all'"
                class="inline-flex items-center rounded-md border border-brand-500/35 bg-brand-500/10 px-1.5 py-0.5 text-[10.5px] font-medium text-brand-300"
              >
                {{ t('ainews.feed.selectedBadge') }}
              </span>
              <span class="text-c-muted">{{ item.source?.name }}</span>
            </div>

            <time
              class="shrink-0 font-mono text-[11px] text-c-placeholder"
              :datetime="item.publishedAt || item.discoveredAt"
              :title="formatNewsDateTime(item.publishedAt || item.discoveredAt)"
            >
              {{ formatNewsRelativeTime(item.publishedAt || item.discoveredAt, undefined, locale) }}
            </time>
          </header>

          <h2 class="mt-2 text-[15px] font-semibold leading-snug text-c-strong">
            <button
              type="button"
              class="text-left transition-colors hover:text-brand-400 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-500"
              @click="onOpenOriginal(item)"
            >
              {{ item.title }}
            </button>
          </h2>

          <p
            v-if="item.originalTitle && item.originalTitle !== item.title"
            class="mt-1 truncate text-[11.5px] text-c-placeholder"
            :title="item.originalTitle"
          >
            {{ item.originalTitle }}
          </p>

          <p v-if="item.summary" class="mt-2 text-[13px] leading-relaxed text-c-secondary">
            {{ item.summary }}
          </p>

          <div
            v-if="item.reason"
            class="mt-2.5 rounded-lg border-l-2 border-brand-500/70 bg-c-bg/80 px-3 py-2 text-xs leading-relaxed text-c-muted"
          >
            <span class="font-medium text-brand-300">{{ t('ainews.feed.reasonLabel') }}</span>{{ item.reason }}
          </div>

          <footer class="mt-3 flex flex-wrap items-center justify-end gap-1.5 border-t border-c-border-soft pt-2.5">
            <button
              v-if="canSaveNote"
              type="button"
              :aria-label="t('ainews.action.toNoteAria', { title: item.title })"
              class="inline-flex min-h-[28px] items-center gap-1 rounded-md px-2.5 py-1 text-xs text-c-muted transition-colors hover:bg-c-fill hover:text-brand-300"
              @click="onToNote(item)"
            >
              <el-icon :size="13" aria-hidden="true"><DocumentAdd /></el-icon>
              <span>{{ t('ainews.action.toNote') }}</span>
            </button>
            <button
              v-if="canAddTodo"
              type="button"
              :aria-label="t('ainews.action.toTodoAria', { title: item.title })"
              class="inline-flex min-h-[28px] items-center gap-1 rounded-md px-2.5 py-1 text-xs text-c-muted transition-colors hover:bg-c-fill hover:text-brand-300"
              @click="onToTodo(item)"
            >
              <el-icon :size="13" aria-hidden="true"><Tickets /></el-icon>
              <span>{{ t('ainews.action.toTodo') }}</span>
            </button>
            <button
              type="button"
              :aria-label="t('ainews.action.readOriginalAria', { title: item.title })"
              class="inline-flex min-h-[28px] items-center gap-1 rounded-md px-2.5 py-1 text-xs text-c-secondary transition-colors hover:bg-c-fill hover:text-brand-300"
              @click="onOpenOriginal(item)"
            >
              <el-icon :size="13" aria-hidden="true"><TopRight /></el-icon>
              <span>{{ t('ainews.action.readOriginal') }}</span>
            </button>
            <button
              type="button"
              :aria-label="t('ainews.action.viewAihotAria', { title: item.title })"
              class="inline-flex min-h-[28px] items-center gap-1 rounded-md px-2.5 py-1 text-xs text-c-muted transition-colors hover:bg-c-fill hover:text-c-text"
              @click="onOpenAIHOT(item)"
            >
              <el-icon :size="13" aria-hidden="true"><Link /></el-icon>
              <span>AIHOT</span>
            </button>
            <button
              type="button"
              :aria-label="t('ainews.action.copyLinkAria', { title: item.title })"
              class="inline-flex min-h-[28px] items-center gap-1 rounded-md px-2.5 py-1 text-xs text-c-muted transition-colors hover:bg-c-fill hover:text-c-text"
              @click="onCopyLink(item)"
            >
              <el-icon :size="13" aria-hidden="true"><CopyDocument /></el-icon>
              <span>{{ t('ainews.action.copyLink') }}</span>
            </button>
          </footer>
        </article>
      </section>

      <!-- 加载更多 -->
      <div v-if="hasMore && items.length > 0" class="flex justify-center pt-1 pb-4">
        <el-button :loading="loadingMore" @click="loadMore">
          {{ loadingMore ? t('common.loading') : t('ainews.feed.loadMore') }}
        </el-button>
      </div>
    </div>
  </main>
</template>

<style scoped>
.ainews-scroll {
  scrollbar-gutter: stable;
  overscroll-behavior: contain;
}

.ainews-pill-row {
  flex-wrap: wrap;
  flex-wrap: balance;
}

.ainews-card {
  container-type: inline-size;
}
</style>

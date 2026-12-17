<script setup lang="ts">
/**
 * AI 新闻 → 周期简报（对接 /api/v1/dailies、/api/v1/weeklies、/api/v1/monthlies）。
 *
 * 左侧为期次归档清单，右侧为报刊式阅读区；支持日报 / 周报 / 月报与中英切换。
 */
import { computed, onMounted, ref, watch } from 'vue'
import { Link, Refresh, TopRight } from '@element-plus/icons-vue'

import AINewsCacheBar from '@/components/ainews/AINewsCacheBar.vue'
import {
  fetchAINewsDaily,
  fetchAINewsPeriod,
  listAINewsDailies,
  listAINewsPeriods,
  openNewsLink,
} from '@/api/ainews'
import { useI18n } from '@/i18n'
import { useAINewsStore } from '@/stores/ainews'
import type {
  AINewsCacheMeta,
  AINewsDailyEntry,
  AINewsDailyReport,
  AINewsNotice,
  AINewsPeriodEntry,
  AINewsPeriodReport,
  AINewsReportKind,
} from '@/types/ainews'
import {
  formatNewsDateTime,
  formatPeriodRange,
  splitDigestParagraphs,
} from '@/utils/ainews'

interface ArchiveListItem {
  id: string
  subtitle: string
  headline: string
}

const { t } = useI18n()
const newsStore = useAINewsStore()

const reportKindTabs = computed(
  () =>
    [
      { key: 'daily', label: t('ainews.reports.kind.daily') },
      { key: 'weekly', label: t('ainews.reports.kind.weekly') },
      { key: 'monthly', label: t('ainews.reports.kind.monthly') },
    ] as const,
)

const kind = ref<AINewsReportKind>('daily')
const listLoading = ref(false)
const reportLoading = ref(false)
const listError = ref('')
const reportError = ref('')

const dailyEntries = ref<AINewsDailyEntry[]>([])
const periodEntries = ref<AINewsPeriodEntry[]>([])
const selectedId = ref('')

const dailyReport = ref<AINewsDailyReport | null>(null)
const periodReport = ref<AINewsPeriodReport | null>(null)
const cache = ref<AINewsCacheMeta | null>(null)
const notice = ref<AINewsNotice | null>(null)

let listSeq = 0
let reportSeq = 0

const archiveList = computed<ArchiveListItem[]>(() => {
  if (kind.value === 'daily') {
    return dailyEntries.value.map((d) => ({
      id: d.date,
      subtitle: d.date,
      headline: d.leadTitle || t('ainews.reports.noHeadline'),
    }))
  }
  return periodEntries.value.map((p) => ({
    id: p.id,
    subtitle: formatPeriodRange(p.periodStart, p.periodEnd) || p.id,
    headline: p.headline || t('ainews.reports.noHeadline'),
  }))
})

const overviewParagraphs = computed(() =>
  splitDigestParagraphs(periodReport.value?.overview),
)

const currentSourceUrl = computed(() => {
  if (kind.value === 'daily') return dailyReport.value?.links?.aihot || 'https://aihot.news/daily'
  return periodReport.value?.links?.aihot || 'https://aihot.news'
})

async function loadArchiveAndReport(forceRefresh = false): Promise<void> {
  const seq = ++listSeq
  listLoading.value = true
  listError.value = ''
  reportError.value = ''

  try {
    if (kind.value === 'daily') {
      const res = await listAINewsDailies(30, newsStore.lang, forceRefresh)
      if (seq !== listSeq) return
      dailyEntries.value = res.items ?? []
      const targetId =
        dailyEntries.value.some((e) => e.date === selectedId.value)
          ? selectedId.value
          : (dailyEntries.value[0]?.date ?? '')
      selectedId.value = targetId
      await loadReport(targetId, forceRefresh)
    } else {
      const res = await listAINewsPeriods(kind.value, 12, newsStore.lang, forceRefresh)
      if (seq !== listSeq) return
      periodEntries.value = res.items ?? []
      const targetId =
        periodEntries.value.some((e) => e.id === selectedId.value)
          ? selectedId.value
          : (periodEntries.value[0]?.id ?? '')
      selectedId.value = targetId
      await loadReport(targetId, forceRefresh)
    }
  } catch (err) {
    if (seq !== listSeq) return
    listError.value = err instanceof Error ? err.message : String(err)
  } finally {
    if (seq === listSeq) listLoading.value = false
  }
}

async function loadReport(id: string, forceRefresh = false): Promise<void> {
  const seq = ++reportSeq
  reportLoading.value = true
  reportError.value = ''
  try {
    if (kind.value === 'daily') {
      const res = await fetchAINewsDaily(id, newsStore.lang, forceRefresh)
      if (seq !== reportSeq) return
      dailyReport.value = res.report
      periodReport.value = null
      cache.value = res.cache ?? null
      notice.value = res.notice ?? null
      if (!selectedId.value && res.report?.date) {
        selectedId.value = res.report.date
      }
    } else {
      const res = await fetchAINewsPeriod(kind.value, id, newsStore.lang, forceRefresh)
      if (seq !== reportSeq) return
      periodReport.value = res.report
      dailyReport.value = null
      cache.value = res.cache ?? null
      notice.value = res.notice ?? null
      if (!selectedId.value && res.report?.id) {
        selectedId.value = res.report.id
      }
    }
  } catch (err) {
    if (seq !== reportSeq) return
    reportError.value = err instanceof Error ? err.message : String(err)
  } finally {
    if (seq === reportSeq) reportLoading.value = false
  }
}

function selectIssue(id: string): void {
  if (id === selectedId.value && !reportError.value) return
  selectedId.value = id
  void loadReport(id, false)
}

function switchKind(next: AINewsReportKind): void {
  if (kind.value === next) return
  kind.value = next
  selectedId.value = ''
  dailyReport.value = null
  periodReport.value = null
  void loadArchiveAndReport(false)
}

function openExternalSafe(url?: string): void {
  void openNewsLink(url)
}

watch(
  () => newsStore.lang,
  () => {
    void loadArchiveAndReport(false)
  },
)

onMounted(() => {
  void loadArchiveAndReport(false)
})
</script>

<template>
  <main class="flex h-full min-h-0 flex-col overflow-hidden">
    <!-- 顶部栏 -->
    <header class="shrink-0 border-b border-c-border-soft bg-c-surface/60 px-6 py-4">
      <div class="mx-auto flex max-w-7xl flex-wrap items-center justify-between gap-3">
        <div class="min-w-0">
          <p class="wb-eyebrow">{{ t('ainews.reports.eyebrow') }}</p>
          <h1 class="mt-0.5 text-lg font-semibold text-c-strong">{{ t('ainews.reports.title') }}</h1>
        </div>

        <div class="flex flex-wrap items-center gap-2">
          <!-- 日报 / 周报 / 月报 切换 -->
          <div
            class="inline-flex rounded-lg border border-c-border bg-c-bg p-0.5 text-xs"
            role="group"
            :aria-label="t('ainews.reports.kindAria')"
          >
            <button
              v-for="tab in reportKindTabs"
              :key="tab.key"
              type="button"
              :aria-pressed="kind === tab.key"
              class="rounded-md px-3 py-1 transition-colors"
              :class="
                kind === tab.key
                  ? 'bg-brand-500/20 font-medium text-brand-300'
                  : 'text-c-muted hover:text-c-text'
              "
              @click="switchKind(tab.key)"
            >
              {{ tab.label }}
            </button>
          </div>

          <!-- 语言切换 -->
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

          <el-button
            size="small"
            :loading="listLoading || reportLoading"
            @click="loadArchiveAndReport(true)"
          >
            <el-icon class="mr-1" aria-hidden="true"><Refresh /></el-icon>
            {{ t('common.refresh') }}
          </el-button>
        </div>
      </div>
    </header>

    <!-- 主体双栏：左侧期次归档 + 右侧简报阅读区 -->
    <div class="ainews-reports-shell mx-auto min-h-0 w-full max-w-7xl flex-1">
      <!-- 归档侧栏 -->
      <aside
        :aria-label="t('ainews.reports.archiveAria')"
        class="ainews-pane border-b border-c-border-soft bg-c-surface/40 p-3 lg:border-b-0 lg:border-r"
      >
        <div class="mb-2 flex items-center justify-between px-1.5 text-[11px] font-medium text-c-muted">
          <span>{{ t('ainews.reports.archiveTitle') }}</span>
          <span>{{ t('ainews.reports.issueCount', { count: archiveList.length }) }}</span>
        </div>

        <div v-if="listLoading && archiveList.length === 0" class="space-y-2 p-1">
          <el-skeleton :rows="6" animated />
        </div>

        <div v-else-if="listError" role="alert" class="rounded-lg border border-rose-500/35 p-3 text-xs text-rose-400">
          {{ listError }}
        </div>

        <ul v-else class="space-y-1">
          <li v-for="entry in archiveList" :key="entry.id">
            <button
              type="button"
              :aria-current="selectedId === entry.id ? 'true' : undefined"
              class="w-full rounded-lg border px-3 py-2.5 text-left transition-colors"
              :class="
                selectedId === entry.id
                  ? 'border-brand-500/45 bg-brand-500/12 text-c-strong'
                  : 'border-transparent bg-transparent text-c-secondary hover:bg-c-fill-faint'
              "
              @click="selectIssue(entry.id)"
            >
              <div class="flex items-center justify-between gap-2">
                <span class="font-mono text-xs font-semibold text-brand-300">{{ entry.id }}</span>
                <span
                  v-if="entry.subtitle && entry.subtitle !== entry.id"
                  class="truncate text-[10.5px] text-c-placeholder"
                >
                  {{ entry.subtitle }}
                </span>
              </div>
              <p class="ainews-clamp-2 mt-1 text-xs leading-snug text-c-muted">
                {{ entry.headline }}
              </p>
            </button>
          </li>
        </ul>
      </aside>

      <!-- 正文阅读区 -->
      <section :aria-label="t('ainews.reports.bodyAria')" class="ainews-pane p-5 lg:px-7">
        <div class="mx-auto max-w-3xl space-y-5">
          <AINewsCacheBar :cache="cache" :notice="notice" :source-url="currentSourceUrl">
            <button
              type="button"
              class="inline-flex items-center gap-1 text-xs text-brand-400 hover:underline"
              @click="openExternalSafe(currentSourceUrl)"
            >
              <span>{{ t('ainews.reports.openFull') }}</span>
              <el-icon :size="12" aria-hidden="true"><TopRight /></el-icon>
            </button>
          </AINewsCacheBar>

          <div v-if="reportLoading && !dailyReport && !periodReport" class="wb-card p-6">
            <el-skeleton :rows="10" animated />
          </div>

          <div
            v-else-if="reportError"
            role="alert"
            class="wb-card flex items-center justify-between gap-3 border-rose-500/35 p-4 text-xs text-rose-400"
          >
            <span>{{ reportError }}</span>
            <el-button size="small" type="primary" plain @click="loadReport(selectedId, true)">
              {{ t('common.retry') }}
            </el-button>
          </div>

          <!-- 日报视图 -->
          <template v-else-if="kind === 'daily' && dailyReport">
            <article class="space-y-5">
              <!-- 期次头与头条导读 -->
              <section class="wb-card border-brand-500/25 p-5">
                <div class="flex flex-wrap items-center justify-between gap-2 text-xs text-c-placeholder">
                  <span class="font-mono font-semibold text-brand-300">
                    {{ t('ainews.reports.dailyHeading', { date: dailyReport.date }) }}
                  </span>
                  <span>
                    {{
                      t('ainews.reports.windowRange', {
                        start: formatNewsDateTime(dailyReport.windowStart),
                        end: formatNewsDateTime(dailyReport.windowEnd),
                      })
                    }}
                  </span>
                </div>

                <template v-if="dailyReport.lead">
                  <h2 class="mt-3 text-base font-semibold leading-snug text-c-strong">
                    {{ dailyReport.lead.title }}
                  </h2>
                  <p class="mt-2 text-[13.5px] leading-relaxed text-c-secondary">
                    {{ dailyReport.lead.leadParagraph }}
                  </p>
                </template>
                <p v-else class="mt-3 text-xs text-c-muted">{{ t('ainews.reports.noDailyLead') }}</p>
              </section>

              <!-- 今日看点 -->
              <section v-if="dailyReport.highlights?.length" class="space-y-2.5">
                <h3 class="wb-section-title">{{ t('ainews.reports.highlights') }}</h3>
                <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                  <article
                    v-for="(hl, idx) in dailyReport.highlights"
                    :key="hl.id || idx"
                    class="wb-panel flex flex-col p-3.5"
                  >
                    <h4 class="text-[13px] font-semibold leading-snug text-c-strong">
                      {{ hl.title }}
                    </h4>
                    <p class="mt-1.5 flex-1 text-xs leading-relaxed text-c-muted">
                      {{ hl.summary }}
                    </p>
                    <div class="mt-2.5 flex items-center justify-between gap-2 border-t border-c-border-soft pt-2 text-[11px]">
                      <span class="truncate text-c-placeholder">{{ hl.source?.name }}</span>
                      <button
                        type="button"
                        class="shrink-0 text-brand-400 hover:underline"
                        @click="openExternalSafe(hl.links.original || hl.links.aihot)"
                      >
                        {{ t('ainews.action.originalShort') }}
                      </button>
                    </div>
                  </article>
                </div>
              </section>

              <!-- 分类要闻 -->
              <section
                v-for="sec in dailyReport.sections"
                :key="sec.label"
                class="space-y-2.5"
              >
                <h3 class="wb-section-title flex items-center gap-2">
                  <span class="h-3.5 w-1 rounded-full bg-brand-500" aria-hidden="true" />
                  <span>{{ sec.label }}</span>
                  <span class="text-[11px] font-normal text-c-placeholder">({{ sec.items.length }})</span>
                </h3>
                <div class="space-y-2.5">
                  <article
                    v-for="(it, idx) in sec.items"
                    :key="it.id || idx"
                    class="wb-card p-4"
                  >
                    <h4 class="text-[14px] font-semibold leading-snug text-c-strong">
                      <button
                        type="button"
                        class="text-left transition-colors hover:text-brand-400"
                        @click="openExternalSafe(it.links.original || it.links.aihot)"
                      >
                        {{ it.title }}
                      </button>
                    </h4>
                    <p v-if="it.summary" class="mt-1.5 text-[13px] leading-relaxed text-c-secondary">
                      {{ it.summary }}
                    </p>
                    <footer class="mt-2.5 flex flex-wrap items-center justify-between gap-2 text-[11.5px] text-c-placeholder">
                      <span>{{ it.source?.name }}</span>
                      <div class="flex items-center gap-2">
                        <button
                          v-if="it.links.original"
                          type="button"
                          class="inline-flex items-center gap-0.5 text-brand-400 hover:underline"
                          @click="openExternalSafe(it.links.original)"
                        >
                          <el-icon :size="12" aria-hidden="true"><TopRight /></el-icon>
                          <span>{{ t('ainews.action.originalShort') }}</span>
                        </button>
                        <button
                          v-if="it.links.aihot"
                          type="button"
                          class="inline-flex items-center gap-0.5 text-c-muted hover:text-c-text"
                          @click="openExternalSafe(it.links.aihot)"
                        >
                          <el-icon :size="12" aria-hidden="true"><Link /></el-icon>
                          <span>AIHOT</span>
                        </button>
                      </div>
                    </footer>
                  </article>
                </div>
              </section>

              <!-- 快讯 -->
              <section v-if="dailyReport.flashes?.length" class="wb-card p-4">
                <h3 class="wb-section-title mb-3">
                  {{ t('ainews.reports.flashesTitle', { count: dailyReport.flashes.length }) }}
                </h3>
                <ul class="divide-y divide-c-border-soft">
                  <li
                    v-for="(fl, idx) in dailyReport.flashes"
                    :key="fl.id || idx"
                    class="flex flex-wrap items-baseline justify-between gap-2 py-2 first:pt-0 last:pb-0"
                  >
                    <button
                      type="button"
                      class="min-w-0 flex-1 text-left text-[13px] text-c-text transition-colors hover:text-brand-400"
                      @click="openExternalSafe(fl.links.original || fl.links.aihot)"
                    >
                      {{ fl.title }}
                    </button>
                    <span class="shrink-0 text-[11px] text-c-placeholder">
                      {{ fl.source?.name }}
                    </span>
                  </li>
                </ul>
              </section>
            </article>
          </template>

          <!-- 周报 / 月报视图 -->
          <template v-else-if="periodReport">
            <article class="space-y-5">
              <section class="wb-card border-brand-500/25 p-5">
                <div class="flex flex-wrap items-center justify-between gap-2 text-xs text-c-placeholder">
                  <span class="font-mono font-semibold text-brand-300">
                    {{
                      kind === 'weekly'
                        ? t('ainews.reports.weeklyHeading', { id: periodReport.id })
                        : t('ainews.reports.monthlyHeading', { id: periodReport.id })
                    }}
                  </span>
                  <span>
                    {{ formatPeriodRange(periodReport.periodStart, periodReport.periodEnd) }}
                  </span>
                </div>

                <h2 v-if="periodReport.headline" class="mt-3 text-base font-semibold leading-snug text-c-strong">
                  {{ periodReport.headline }}
                </h2>

                <div v-if="overviewParagraphs.length" class="mt-2.5 space-y-2 text-[13.5px] leading-relaxed text-c-secondary">
                  <p v-for="(para, idx) in overviewParagraphs" :key="idx">{{ para }}</p>
                </div>
              </section>

              <section
                v-for="sec in periodReport.sections"
                :key="sec.label"
                class="space-y-2.5"
              >
                <div>
                  <h3 class="wb-section-title flex items-center gap-2">
                    <span class="h-3.5 w-1 rounded-full bg-brand-500" aria-hidden="true" />
                    <span>{{ sec.label }}</span>
                    <span class="text-[11px] font-normal text-c-placeholder">({{ sec.items.length }})</span>
                  </h3>
                  <p v-if="sec.summary" class="mt-1 text-xs leading-relaxed text-c-muted">
                    {{ sec.summary }}
                  </p>
                </div>

                <div class="space-y-2.5">
                  <article
                    v-for="(it, idx) in sec.items"
                    :key="it.id || idx"
                    class="wb-card p-4"
                  >
                    <h4 class="text-[14px] font-semibold leading-snug text-c-strong">
                      <button
                        type="button"
                        class="text-left transition-colors hover:text-brand-400"
                        @click="openExternalSafe(it.links.original || it.links.aihot)"
                      >
                        {{ it.title }}
                      </button>
                    </h4>
                    <p v-if="it.summary" class="mt-1.5 text-[13px] leading-relaxed text-c-secondary">
                      {{ it.summary }}
                    </p>
                    <footer class="mt-2.5 flex flex-wrap items-center justify-between gap-2 text-[11.5px] text-c-placeholder">
                      <div class="flex items-center gap-2">
                        <span>{{ it.source?.name }}</span>
                        <span v-if="it.publishedAt" aria-hidden="true">·</span>
                        <time v-if="it.publishedAt" :datetime="it.publishedAt" class="font-mono">
                          {{ formatNewsDateTime(it.publishedAt) }}
                        </time>
                      </div>
                      <div class="flex items-center gap-2">
                        <button
                          v-if="it.links.original"
                          type="button"
                          class="inline-flex items-center gap-0.5 text-brand-400 hover:underline"
                          @click="openExternalSafe(it.links.original)"
                        >
                          <el-icon :size="12" aria-hidden="true"><TopRight /></el-icon>
                          <span>{{ t('ainews.action.originalShort') }}</span>
                        </button>
                        <button
                          v-if="it.links.aihot"
                          type="button"
                          class="inline-flex items-center gap-0.5 text-c-muted hover:text-c-text"
                          @click="openExternalSafe(it.links.aihot)"
                        >
                          <el-icon :size="12" aria-hidden="true"><Link /></el-icon>
                          <span>AIHOT</span>
                        </button>
                      </div>
                    </footer>
                  </article>
                </div>
              </section>
            </article>
          </template>
        </div>
      </section>
    </div>
  </main>
</template>

<style scoped>
.ainews-reports-shell {
  display: grid;
  grid-template-columns: 1fr;
  grid-template-rows: auto minmax(0, 1fr);
}

@media (min-width: 1024px) {
  .ainews-reports-shell {
    grid-template-columns: 270px minmax(0, 1fr);
    grid-template-rows: minmax(0, 1fr);
  }
}

.ainews-pane {
  min-height: 0;
  overflow-y: auto;
  scrollbar-gutter: stable;
  overscroll-behavior: contain;
}

.ainews-clamp-2 {
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  line-clamp: 2;
  overflow: clip;
}
</style>

<script setup lang="ts">
/**
 * 7×24 财经快讯与政策影响解读子视图：
 * - 左主栏（62%）：分类筛选（全部/宏观政策/行业催化/公司公告/海外市场/盘面异动）+ 仅看重点 + 关键词搜索；
 *   实时 7×24 时间轴（来源徽章、分类徽章、可点击关联板块与个股 Chip、单条「AI 拆解影响」）
 * - 右辅栏（38%）：一键「AI 今日盘面与政策复盘」+ 历史解读归档切换 + 结构化利好/利空影响卡片 + 可折叠 Markdown 完整报告
 */
import { computed, ref, watch } from 'vue'
import MarkdownIt from 'markdown-it'
import { ElMessage } from 'element-plus'
import {
  ArrowDown,
  ArrowUp,
  Delete,
  Lightning,
  MagicStick,
  Refresh,
  Search,
  TopRight,
  WarningFilled,
} from '@element-plus/icons-vue'

import { isWailsRuntime, openExternal } from '@/api/backend'
import {
  analyzeDailyPolicy,
  analyzeNewsItem,
  deletePolicyDigest,
} from '@/api/stockMarket'
import {
  NEWS_CATEGORIES,
  type NewsCategory,
  type NewsFeedResult,
  type NewsItem,
  type PolicyDigest,
} from '@/types/stockMarket'

const props = defineProps<{
  newsResult: NewsFeedResult | null
  newsLoading: boolean
  newsError: string
  digests: PolicyDigest[]
  digestsLoading: boolean
}>()

const emit = defineEmits<{
  openStock: [code: string]
  jumpSectorName: [sectorName: string]
  refreshNews: [category: NewsCategory, onlyHighlight: boolean, force: boolean]
  digestsChanged: [digests: PolicyDigest[]]
}>()

const category = ref<NewsCategory>('all')
const onlyHighlight = ref(false)
const keyword = ref('')

const analyzingDaily = ref(false)
const analyzingNewsId = ref('')
const deletingDigest = ref(false)
const activeDigestId = ref<number>(0)
const showFullReport = ref(false)

const md = new MarkdownIt({ html: false, linkify: true, breaks: true })

const filteredNews = computed<NewsItem[]>(() => {
  const list = props.newsResult?.items ?? []
  const kw = keyword.value.trim().toLowerCase()
  return list.filter((item) => {
    if (category.value !== 'all' && item.category !== category.value) return false
    if (onlyHighlight.value && item.importance !== 'highlight') return false
    if (!kw) return true
    return (
      item.title.toLowerCase().includes(kw) ||
      item.summary.toLowerCase().includes(kw) ||
      (item.relatedSectors ?? []).some((s) => s.toLowerCase().includes(kw)) ||
      (item.relatedStocks ?? []).some(
        (s) => s.name.toLowerCase().includes(kw) || s.code.toLowerCase().includes(kw),
      )
    )
  })
})

const activeDigest = computed<PolicyDigest | null>(() => {
  if (!props.digests.length) return null
  return props.digests.find((d) => d.id === activeDigestId.value) ?? props.digests[0] ?? null
})

const activeReportHtml = computed(() =>
  activeDigest.value?.content ? md.render(activeDigest.value.content) : '',
)

watch(
  () => props.digests,
  (list) => {
    if (!list.length) {
      activeDigestId.value = 0
      return
    }
    if (!list.some((d) => d.id === activeDigestId.value)) {
      activeDigestId.value = list[0].id
    }
  },
  { immediate: true },
)

watch(activeDigest, (digest) => {
  showFullReport.value = Boolean(digest && (!digest.impacts || digest.impacts.length === 0))
})

function onCategorySelect(next: NewsCategory): void {
  category.value = next
  emit('refreshNews', next, onlyHighlight.value, false)
}

function toggleHighlight(): void {
  onlyHighlight.value = !onlyHighlight.value
  emit('refreshNews', category.value, onlyHighlight.value, false)
}

function sourceLabel(src: string): string {
  const low = (src || '').toLowerCase()
  if (low.includes('eastmoney') || low.includes('东财')) return '东财 7×24'
  if (low.includes('sina') || low.includes('新浪')) return '新浪 7×24'
  return src || '财经快讯'
}

function categoryMeta(cat: string): { label: string; cls: string } {
  switch (cat) {
    case 'policy':
      return { label: '宏观政策', cls: 'cat-policy' }
    case 'industry':
      return { label: '行业催化', cls: 'cat-industry' }
    case 'company':
      return { label: '公司公告', cls: 'cat-company' }
    case 'global':
      return { label: '海外市场', cls: 'cat-global' }
    default:
      return { label: '盘面异动', cls: 'cat-market' }
  }
}

function directionMeta(dir: string): { label: string; cls: string } {
  const low = (dir || '').toLowerCase()
  if (low === 'bullish' || low.includes('利好') || low.includes('正')) {
    return { label: '利好', cls: 'dir-bullish' }
  }
  if (low === 'bearish' || low.includes('利空') || low.includes('负')) {
    return { label: '利空', cls: 'dir-bearish' }
  }
  return { label: '中性', cls: 'dir-neutral' }
}

function formatDigestTime(ts: number): string {
  if (!ts) return '—'
  const d = new Date(ts * 1000)
  const mm = String(d.getMonth() + 1).padStart(2, '0')
  const dd = String(d.getDate()).padStart(2, '0')
  const hh = String(d.getHours()).padStart(2, '0')
  const mi = String(d.getMinutes()).padStart(2, '0')
  return `${mm}-${dd} ${hh}:${mi}`
}

function openNewsUrl(url: string): void {
  const safe = (url || '').trim()
  if (!/^https?:\/\//i.test(safe)) return
  if (isWailsRuntime()) {
    void openExternal(safe)
  } else {
    window.open(safe, '_blank', 'noopener,noreferrer')
  }
}

async function runDailyPolicy(): Promise<void> {
  if (analyzingDaily.value) return
  analyzingDaily.value = true
  try {
    const created = await analyzeDailyPolicy()
    const next = [created, ...props.digests.filter((d) => d.id !== created.id)]
    emit('digestsChanged', next)
    activeDigestId.value = created.id
    ElMessage.success('AI 今日盘面与政策复盘已生成并入库')
  } catch (err) {
    ElMessage.error(`政策复盘失败：${err instanceof Error ? err.message : String(err)}`)
  } finally {
    analyzingDaily.value = false
  }
}

async function runSingleNews(item: NewsItem): Promise<void> {
  if (analyzingNewsId.value) return
  analyzingNewsId.value = item.id
  try {
    const created = await analyzeNewsItem(item.id)
    const next = [created, ...props.digests.filter((d) => d.id !== created.id)]
    emit('digestsChanged', next)
    activeDigestId.value = created.id
    ElMessage.success('单条快讯传导链已拆解')
  } catch (err) {
    ElMessage.error(`快讯拆解失败：${err instanceof Error ? err.message : String(err)}`)
  } finally {
    analyzingNewsId.value = ''
  }
}

async function removeActiveDigest(): Promise<void> {
  const cur = activeDigest.value
  if (!cur || deletingDigest.value) return
  deletingDigest.value = true
  try {
    await deletePolicyDigest(cur.id)
    const next = props.digests.filter((d) => d.id !== cur.id)
    emit('digestsChanged', next)
    activeDigestId.value = next[0]?.id ?? 0
    ElMessage.success('已删除该条政策解读记录')
  } catch (err) {
    ElMessage.error(`删除失败：${err instanceof Error ? err.message : String(err)}`)
  } finally {
    deletingDigest.value = false
  }
}
</script>

<template>
  <div class="news-tab">
    <div v-if="newsResult?.warnings?.length" class="warning-strip">
      <el-icon class="warning-icon"><WarningFilled /></el-icon>
      <span>{{ newsResult.warnings.join('；') }}</span>
    </div>

    <div class="news-layout">
      <!-- 左主栏 62%：7×24 快讯时间轴 -->
      <section class="wb-card news-feed-col">
        <header class="feed-toolbar">
          <div class="cat-pills">
            <button
              v-for="cat in NEWS_CATEGORIES"
              :key="cat.key"
              type="button"
              class="cat-pill"
              :class="{ active: category === cat.key }"
              @click="onCategorySelect(cat.key)"
            >
              {{ cat.label }}
            </button>
          </div>
          <div class="feed-controls">
            <button
              type="button"
              class="highlight-toggle"
              :class="{ active: onlyHighlight }"
              @click="toggleHighlight"
            >
              <el-icon :size="12"><Lightning /></el-icon>
              <span>仅看重点</span>
            </button>
            <el-input
              v-model="keyword"
              size="small"
              class="news-search"
              :prefix-icon="Search"
              placeholder="搜快讯 / 板块 / 股票"
              clearable
            />
            <el-button
              size="small"
              :icon="Refresh"
              :loading="newsLoading"
              @click="emit('refreshNews', category, onlyHighlight, true)"
            >
              刷新
            </el-button>
          </div>
        </header>

        <el-alert v-if="newsError && !filteredNews.length" type="error" :closable="false" show-icon class="mb-3">
          {{ newsError }}
        </el-alert>

        <div v-if="newsLoading && !filteredNews.length" class="py-4">
          <el-skeleton :rows="7" animated />
        </div>

        <div v-else-if="filteredNews.length" class="timeline-list">
          <article
            v-for="item in filteredNews"
            :key="item.id"
            class="news-item wb-cv-auto"
            :class="{ 'is-highlight': item.importance === 'highlight' }"
          >
            <div class="time-col">
              <span class="time-text">{{ item.timeText || formatDigestTime(item.publishedAt) }}</span>
              <span class="time-dot" :class="item.importance === 'highlight' ? 'dot-hot' : 'dot-normal'" />
            </div>

            <div class="news-body">
              <div class="news-meta-row">
                <div class="meta-badges">
                  <span class="source-badge">{{ sourceLabel(item.source) }}</span>
                  <span class="cat-badge" :class="categoryMeta(item.category).cls">
                    {{ categoryMeta(item.category).label }}
                  </span>
                  <span v-if="item.importance === 'highlight'" class="hot-badge">重点</span>
                </div>
                <div class="item-actions">
                  <button
                    type="button"
                    class="ai-chip-btn"
                    :disabled="Boolean(analyzingNewsId)"
                    @click="runSingleNews(item)"
                  >
                    <el-icon :size="11"><MagicStick /></el-icon>
                    <span>{{ analyzingNewsId === item.id ? '拆解中…' : 'AI 拆解影响' }}</span>
                  </button>
                  <button
                    v-if="item.url"
                    type="button"
                    class="ext-link-btn"
                    title="打开原文链接"
                    aria-label="打开原文链接"
                    @click="openNewsUrl(item.url)"
                  >
                    <el-icon :size="12"><TopRight /></el-icon>
                  </button>
                </div>
              </div>

              <h4 class="news-title">{{ item.title }}</h4>
              <p v-if="item.summary && item.summary !== item.title" class="news-summary">
                {{ item.summary }}
              </p>

              <div v-if="item.relatedSectors?.length || item.relatedStocks?.length" class="entity-row">
                <button
                  v-for="sec in item.relatedSectors"
                  :key="`sec-${sec}`"
                  type="button"
                  class="entity-chip sector-chip"
                  @click="emit('jumpSectorName', sec)"
                >
                  # {{ sec }}
                </button>
                <button
                  v-for="st in item.relatedStocks"
                  :key="`st-${st.code}`"
                  type="button"
                  class="entity-chip stock-chip"
                  @click="emit('openStock', st.code)"
                >
                  <span>{{ st.name }}</span>
                  <em class="stock-code">{{ st.code }}</em>
                </button>
              </div>
            </div>
          </article>
        </div>

        <el-empty v-else description="当前筛选条件下暂无快讯" :image-size="60" />
      </section>

      <!-- 右辅栏 38%：AI 盘面与政策影响解读 -->
      <aside class="wb-card policy-desk-col">
        <header class="desk-head">
          <div class="desk-title-row">
            <div>
              <span class="wb-section-title">AI 政策与传导链解读</span>
              <p class="desk-sub">按需调用大模型拆解利好/利空板块与代表个股，自动落库归档</p>
            </div>
          </div>

          <div class="desk-cta-row">
            <el-button
              type="primary"
              size="small"
              :icon="MagicStick"
              :loading="analyzingDaily"
              class="daily-btn"
              @click="runDailyPolicy"
            >
              AI 今日盘面与政策复盘
            </el-button>
          </div>

          <div v-if="digests.length" class="digest-switcher">
            <el-select
              v-model="activeDigestId"
              size="small"
              class="digest-select"
              placeholder="选择已保存解读"
              aria-label="选择已保存政策解读"
            >
              <el-option
                v-for="d in digests"
                :key="d.id"
                :value="d.id"
                :label="`${formatDigestTime(d.createdAt)} · ${d.title}`"
              />
            </el-select>

            <el-popconfirm
              title="确定删除这条政策解读记录？"
              confirm-button-text="删除"
              cancel-button-text="取消"
              @confirm="removeActiveDigest"
            >
              <template #reference>
                <el-button
                  size="small"
                  :icon="Delete"
                  :loading="deletingDigest"
                  title="删除当前解读"
                />
              </template>
            </el-popconfirm>
          </div>
        </header>

        <div v-if="digestsLoading && !activeDigest" class="py-4">
          <el-skeleton :rows="6" animated />
        </div>

        <div v-else-if="activeDigest" class="digest-content">
          <div class="digest-header-card">
            <div class="digest-meta">
              <span class="kind-pill" :class="activeDigest.kind === 'daily_policy' ? 'kind-daily' : 'kind-single'">
                {{ activeDigest.kind === 'daily_policy' ? '每日复盘' : '单条拆解' }}
              </span>
              <span v-if="activeDigest.modelName" class="model-pill">{{ activeDigest.modelName }}</span>
              <span class="time-muted">{{ formatDigestTime(activeDigest.createdAt) }}</span>
            </div>
            <h3 class="digest-title">{{ activeDigest.title }}</h3>
          </div>

          <!-- 结构化影响矩阵卡片 -->
          <div v-if="activeDigest.impacts?.length" class="impacts-list">
            <div
              v-for="(imp, idx) in activeDigest.impacts"
              :key="`${imp.sector}-${idx}`"
              class="impact-card"
            >
              <div class="impact-top">
                <span class="dir-pill" :class="directionMeta(imp.direction).cls">
                  {{ directionMeta(imp.direction).label }}
                </span>
                <button
                  type="button"
                  class="impact-sector"
                  @click="emit('jumpSectorName', imp.sector)"
                >
                  {{ imp.sector }}
                </button>
                <span v-if="imp.sustainability" class="sustain-pill">{{ imp.sustainability }}</span>
              </div>
              <div v-if="imp.event" class="impact-event">{{ imp.event }}</div>
              <p class="impact-logic">{{ imp.logic }}</p>
              <div v-if="imp.stocks?.length" class="impact-stocks">
                <button
                  v-for="st in imp.stocks"
                  :key="st.code"
                  type="button"
                  class="entity-chip stock-chip"
                  @click="emit('openStock', st.code)"
                >
                  <span>{{ st.name }}</span>
                  <em class="stock-code">{{ st.code }}</em>
                </button>
              </div>
            </div>
          </div>

          <!-- 可折叠完整 Markdown 报告 -->
          <div v-if="activeDigest.content" class="full-report-wrap">
            <button
              type="button"
              class="report-toggle"
              @click="showFullReport = !showFullReport"
            >
              <span>{{ showFullReport ? '收起完整 Markdown 复盘全文' : '展开完整 Markdown 复盘全文' }}</span>
              <el-icon :size="12">
                <ArrowUp v-if="showFullReport" />
                <ArrowDown v-else />
              </el-icon>
            </button>
            <div v-if="showFullReport" class="md-prose" v-html="activeReportHtml" />
          </div>
        </div>

        <el-empty v-else description="暂无政策解读归档，点击上方按钮一键生成今日盘面与政策复盘。" :image-size="60" />
      </aside>
    </div>
  </div>
</template>

<style scoped>
.news-tab {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.warning-strip {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 7px 12px;
  border-radius: 9px;
  border: 1px solid rgba(240, 163, 42, 0.28);
  background: rgba(240, 163, 42, 0.08);
  font-size: 12px;
  color: var(--c-secondary);
}
.warning-icon {
  color: var(--c-warning);
  flex-shrink: 0;
}

.news-layout {
  display: grid;
  grid-template-columns: minmax(0, 1.62fr) minmax(0, 1fr);
  gap: 14px;
  align-items: start;
}

.news-feed-col,
.policy-desk-col {
  padding: 14px 16px;
}

/* 左侧筛选条 */
.feed-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding-bottom: 12px;
  margin-bottom: 12px;
  border-bottom: 1px solid var(--c-border-soft);
}
.cat-pills {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
}
.cat-pill {
  padding: 4px 10px;
  border-radius: 999px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface);
  color: var(--c-secondary);
  font-size: 12px;
  cursor: pointer;
  transition: border-color 140ms ease, background-color 140ms ease, color 140ms ease;
}
.cat-pill:hover {
  border-color: var(--c-border-strong);
  color: var(--c-strong);
}
.cat-pill.active {
  border-color: rgb(var(--ac-brand-400));
  background: rgba(240, 163, 42, 0.13);
  color: rgb(var(--ac-brand-400));
  font-weight: 600;
}

.feed-controls {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 7px;
}
.highlight-toggle {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 4px 10px;
  border-radius: 7px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface);
  color: var(--c-secondary);
  font-size: 12px;
  cursor: pointer;
  transition: border-color 140ms ease, color 140ms ease;
}
.highlight-toggle.active {
  border-color: var(--c-danger);
  background: rgba(240, 85, 107, 0.12);
  color: var(--c-danger);
  font-weight: 600;
}
.news-search {
  width: 175px;
}

/* 时间轴 */
.timeline-list {
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.news-item {
  display: grid;
  grid-template-columns: 58px minmax(0, 1fr);
  gap: 12px;
  padding: 11px 10px;
  border-radius: 9px;
  border-left: 2px solid transparent;
  border-bottom: 1px solid var(--c-border-soft);
  transition: background-color 140ms ease;
}
.news-item:last-child {
  border-bottom: 0;
}
.news-item:hover {
  background: var(--c-fill-faint);
}
.news-item.is-highlight {
  border-left-color: var(--c-danger);
  background: rgba(240, 85, 107, 0.04);
}
.time-col {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 6px;
  padding-top: 2px;
}
.time-text {
  font-family: 'Cascadia Mono', Consolas, ui-monospace, monospace;
  font-size: 11.5px;
  color: var(--c-muted);
  font-variant-numeric: tabular-nums;
}
.time-dot {
  width: 7px;
  height: 7px;
  border-radius: 999px;
}
.dot-hot {
  background: var(--c-danger);
}
.dot-normal {
  background: var(--c-border-strong);
}

.news-body {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.news-meta-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}
.meta-badges {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 5px;
}
.source-badge {
  padding: 1px 6px;
  border-radius: 4px;
  background: var(--c-fill);
  color: var(--c-muted);
  font-size: 10.5px;
}
.cat-badge {
  padding: 1px 6px;
  border-radius: 4px;
  font-size: 10.5px;
  font-weight: 550;
}
.cat-policy {
  background: rgba(240, 163, 42, 0.16);
  color: rgb(var(--ac-brand-400));
}
.cat-industry {
  background: rgba(56, 189, 248, 0.14);
  color: rgb(var(--ac-sky-300));
}
.cat-company {
  background: rgba(167, 139, 250, 0.15);
  color: rgb(var(--ac-violet-300));
}
.cat-global {
  background: rgba(52, 211, 153, 0.14);
  color: rgb(var(--ac-emerald-400));
}
.cat-market {
  background: var(--c-fill);
  color: var(--c-secondary);
}
.hot-badge {
  padding: 1px 6px;
  border-radius: 4px;
  background: rgba(240, 85, 107, 0.16);
  color: var(--c-danger);
  font-size: 10.5px;
  font-weight: 650;
}

.item-actions {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  flex-shrink: 0;
}
.ai-chip-btn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 2px 8px;
  border-radius: 6px;
  border: 1px solid var(--c-border);
  background: var(--c-surface);
  color: var(--c-secondary);
  font-size: 11px;
  cursor: pointer;
  transition: border-color 140ms ease, color 140ms ease;
}
.ai-chip-btn:hover:not(:disabled) {
  border-color: rgb(var(--ac-brand-400));
  color: rgb(var(--ac-brand-400));
}
.ai-chip-btn:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}
.ext-link-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  border-radius: 5px;
  border: 1px solid transparent;
  background: transparent;
  color: var(--c-muted);
  cursor: pointer;
}
.ext-link-btn:hover {
  background: var(--c-hover);
  color: var(--c-strong);
}

.news-title {
  margin: 0;
  font-size: 13.5px;
  font-weight: 600;
  line-height: 1.45;
  color: var(--c-strong);
}
.news-summary {
  margin: 0;
  font-size: 12px;
  line-height: 1.6;
  color: var(--c-secondary);
}

.entity-row,
.impact-stocks {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 2px;
}
.entity-chip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 2px 8px;
  border-radius: 999px;
  font-size: 11px;
  cursor: pointer;
  transition: border-color 140ms ease, background-color 140ms ease, color 140ms ease;
}
.sector-chip {
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface-3);
  color: var(--c-secondary);
}
.sector-chip:hover {
  border-color: rgb(var(--ac-brand-400));
  color: rgb(var(--ac-brand-400));
}
.stock-chip {
  border: 1px solid var(--c-border);
  background: var(--c-surface);
  color: var(--c-strong);
}
.stock-chip:hover {
  border-color: rgb(var(--ac-brand-400));
  background: rgba(240, 163, 42, 0.1);
}
.stock-code {
  font-style: normal;
  font-family: ui-monospace, monospace;
  font-size: 10px;
  color: var(--c-muted);
}

/* 右侧政策解读台 */
.desk-head {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding-bottom: 12px;
  margin-bottom: 12px;
  border-bottom: 1px solid var(--c-border-soft);
}
.desk-sub {
  margin: 4px 0 0;
  font-size: 11.5px;
  color: var(--c-muted);
}
.desk-cta-row {
  display: flex;
}
.daily-btn {
  width: 100%;
}
.digest-switcher {
  display: flex;
  align-items: center;
  gap: 6px;
}
.digest-select {
  flex: 1;
  min-width: 0;
}

.digest-content {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.digest-header-card {
  padding: 10px 12px;
  border-radius: 9px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface);
}
.digest-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin-bottom: 6px;
}
.kind-pill {
  padding: 1px 7px;
  border-radius: 4px;
  font-size: 10.5px;
  font-weight: 600;
}
.kind-daily {
  background: rgba(240, 163, 42, 0.16);
  color: rgb(var(--ac-brand-400));
}
.kind-single {
  background: rgba(56, 189, 248, 0.14);
  color: rgb(var(--ac-sky-300));
}
.model-pill {
  padding: 1px 6px;
  border-radius: 4px;
  background: var(--c-fill);
  color: var(--c-muted);
  font-family: ui-monospace, monospace;
  font-size: 10px;
}
.time-muted {
  margin-left: auto;
  font-size: 10.5px;
  color: var(--c-placeholder);
  font-family: ui-monospace, monospace;
}
.digest-title {
  margin: 0;
  font-size: 13.5px;
  font-weight: 650;
  color: var(--c-strong);
  line-height: 1.4;
}

.impacts-list {
  display: flex;
  flex-direction: column;
  gap: 9px;
}
.impact-card {
  padding: 10px 12px;
  border-radius: 9px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface);
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.impact-top {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}
.dir-pill {
  padding: 1px 7px;
  border-radius: 5px;
  font-size: 11px;
  font-weight: 700;
}
.dir-bullish {
  background: rgba(240, 85, 107, 0.16);
  color: var(--c-danger);
}
.dir-bearish {
  background: rgba(34, 197, 94, 0.16);
  color: var(--c-success);
}
.dir-neutral {
  background: var(--c-fill);
  color: var(--c-secondary);
}
.impact-sector {
  border: 0;
  background: transparent;
  padding: 0;
  font-size: 12.5px;
  font-weight: 650;
  color: var(--c-strong);
  cursor: pointer;
}
.impact-sector:hover {
  color: rgb(var(--ac-brand-400));
  text-decoration: underline;
}
.sustain-pill {
  margin-left: auto;
  padding: 1px 7px;
  border-radius: 999px;
  background: var(--c-fill);
  color: var(--c-muted);
  font-size: 10.5px;
}
.impact-event {
  font-size: 12px;
  font-weight: 600;
  color: var(--c-text);
}
.impact-logic {
  margin: 0;
  font-size: 11.5px;
  line-height: 1.55;
  color: var(--c-secondary);
}

.full-report-wrap {
  border-top: 1px solid var(--c-border-soft);
  padding-top: 10px;
}
.report-toggle {
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 6px 10px;
  border-radius: 7px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface);
  color: var(--c-secondary);
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
}
.report-toggle:hover {
  border-color: var(--c-border-strong);
  color: var(--c-strong);
}

.md-prose {
  margin-top: 10px;
  padding: 12px 14px;
  border-radius: 8px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface);
  font-size: 12.5px;
  line-height: 1.65;
  color: var(--c-text);
  word-break: break-word;
}
:deep(.md-prose > :first-child) {
  margin-top: 0;
}
:deep(.md-prose > :last-child) {
  margin-bottom: 0;
}
:deep(.md-prose h1),
:deep(.md-prose h2),
:deep(.md-prose h3),
:deep(.md-prose h4) {
  margin: 14px 0 8px;
  font-weight: 650;
  color: var(--c-strong);
}
:deep(.md-prose h2) {
  font-size: 14px;
  padding-bottom: 5px;
  border-bottom: 1px solid var(--c-border-soft);
}
:deep(.md-prose h3) {
  font-size: 13px;
}
:deep(.md-prose p) {
  margin: 6px 0;
}
:deep(.md-prose ul),
:deep(.md-prose ol) {
  margin: 6px 0;
  padding-left: 18px;
}
:deep(.md-prose li) {
  margin: 3px 0;
}
:deep(.md-prose blockquote) {
  margin: 8px 0;
  padding: 6px 10px;
  border-left: 3px solid rgb(var(--ac-brand-400));
  background: var(--c-fill-faint);
  color: var(--c-muted);
  font-size: 11.5px;
}
:deep(.md-prose strong) {
  color: var(--c-strong);
  font-weight: 650;
}

@media (max-width: 1120px) {
  .news-layout {
    grid-template-columns: 1fr;
  }
}
</style>

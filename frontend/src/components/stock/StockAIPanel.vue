<script setup lang="ts">
/**
 * 个股研究台右栏：
 * - 分段切换：「AI 深度分析」|「公告与新闻」
 * - AI 深度分析：快速/多空辩论双模式生成、实时阶段进度条、历史研报版本切换与上期对比、
 *   结构化决策仪卡片（含分析时价 → 现价回溯涨跌幅校验）、安全 Markdown 正文渲染、
 *   可折叠多空辩论实录、以及持久化多轮追问对话。
 * - 公告与新闻：全部 / 公司公告 / 个股资讯筛选与安全外链打开。
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import {
  ArrowDown,
  ArrowUp,
  CopyDocument,
  Delete,
  Download,
  MagicStick,
  TopRight,
} from '@element-plus/icons-vue'
import MarkdownIt from 'markdown-it'

import { isWailsRuntime, openExternal } from '@/api/backend'
import {
  deleteStockAIAnalysis,
  followupStockAI,
  getStockAIAnalysis,
  listStockAIAnalyses,
  runStockAIAnalysis,
  subscribeStockAIProgress,
} from '@/api/stockMarket'
import { copyText } from '@/utils/clipboard'
import { isPlainEnter } from '@/utils/ime'
import { formatMoney, formatSignedPct } from '@/utils/stock-market'
import type {
  StockAIAnalysis,
  StockAIFollowup,
  StockAIMode,
  StockAIProgressEvent,
  StockNewsItem,
  StockNoticeItem,
} from '@/types/stockMarket'

const props = defineProps<{
  code: string
  stockName: string
  currentPrice: number
  notices: StockNoticeItem[]
  news: StockNewsItem[]
  initialAnalysisId?: number
  initialRightTab?: 'ai' | 'news'
}>()

type RightTab = 'ai' | 'news'
type FeedFilter = 'all' | 'notice' | 'news'

const md = new MarkdownIt({ html: false, linkify: true, breaks: true })

const rightTab = ref<RightTab>(props.initialRightTab ?? 'ai')
const mode = ref<StockAIMode>('quick')
const focus = ref('')
const generating = ref(false)
const progress = ref<StockAIProgressEvent | null>(null)

const listLoading = ref(false)
const detailLoading = ref(false)
const analyses = ref<StockAIAnalysis[]>([])
const selectedId = ref<number | null>(null)
const currentDetail = ref<StockAIAnalysis | null>(null)
const followups = ref<StockAIFollowup[]>([])

const comparePrev = ref(false)
const showDebateLog = ref(false)

const followupInput = ref('')
const sendingFollowup = ref(false)
const feedFilter = ref<FeedFilter>('all')

const QUICK_PROMPTS = [
  '跌破支撑位如何应对？',
  '对比同行业龙头优劣？',
  '未来一季最大风险点？',
]

const DEBATE_STAGES = [
  { key: 'collect', label: '编译素材', minPct: 10 },
  { key: 'bull', label: '多头陈述', minPct: 35 },
  { key: 'bear', label: '空头风控', minPct: 65 },
  { key: 'verdict', label: '终审裁决', minPct: 90 },
]

let listSeq = 0
let detailSeq = 0
let offProgress: (() => void) | null = null

const safeNotices = computed(() => (Array.isArray(props.notices) ? props.notices : []))
const safeNews = computed(() => (Array.isArray(props.news) ? props.news : []))
const totalFeedCount = computed(() => safeNotices.value.length + safeNews.value.length)

const selectedAnalysis = computed<StockAIAnalysis | null>(() => {
  if (currentDetail.value && currentDetail.value.id === selectedId.value) {
    return currentDetail.value
  }
  return analyses.value.find((a) => a.id === selectedId.value) ?? null
})

const selectedIndex = computed(() =>
  selectedId.value === null ? -1 : analyses.value.findIndex((a) => a.id === selectedId.value),
)

const prevAnalysis = computed<StockAIAnalysis | null>(() => {
  const idx = selectedIndex.value
  if (idx < 0 || idx + 1 >= analyses.value.length) return null
  return analyses.value[idx + 1] ?? null
})

const reportHtml = computed(() =>
  selectedAnalysis.value?.content ? md.render(selectedAnalysis.value.content) : '',
)

const debateHtml = computed(() =>
  selectedAnalysis.value?.debateLog ? md.render(selectedAnalysis.value.debateLog) : '',
)

function renderMd(content: string): string {
  return content ? md.render(content) : ''
}

function formatDateTime(ts: number): string {
  if (!ts) return '—'
  const d = new Date(ts * 1000)
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

function formatShortDate(ts: number): string {
  if (!ts) return '—'
  const d = new Date(ts * 1000)
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
}

function livePriceFor(item: StockAIAnalysis): number {
  return props.currentPrice > 0 ? props.currentPrice : item.currentPrice
}

function calcReturnPct(item: StockAIAnalysis): number {
  const live = livePriceFor(item)
  if (item.priceAtAnalysis > 0 && live > 0) {
    return ((live - item.priceAtAnalysis) / item.priceAtAnalysis) * 100
  }
  return Number(item.returnSincePct) || 0
}

function toneClass(v: number): string {
  if (!Number.isFinite(v) || v === 0) return 'tone-flat'
  return v > 0 ? 'tone-up' : 'tone-down'
}

function scoreColor(score: number): string {
  if (score >= 75) return 'var(--c-danger)'
  if (score >= 55) return 'rgb(var(--ac-brand-400))'
  return 'var(--c-success)'
}

function scoreRingStyle(score: number): Record<string, string> {
  const clamped = Math.max(0, Math.min(100, Number(score) || 0))
  const col = scoreColor(clamped)
  return {
    background: `conic-gradient(${col} ${clamped * 3.6}deg, var(--c-fill) 0deg)`,
  }
}

function ratingClass(rating: string): string {
  if (rating.includes('偏多') || rating.includes('看好') || rating.includes('买入')) return 'badge-bull'
  if (rating.includes('预警') || rating.includes('回避') || rating.includes('防守') || rating.includes('看空')) return 'badge-bear'
  return 'badge-neutral'
}

function riskClass(risk: string): string {
  if (risk.includes('高')) return 'risk-high'
  if (risk.includes('低')) return 'risk-low'
  return 'risk-mid'
}

function versionLabel(item: StockAIAnalysis): string {
  const ret = calcReturnPct(item)
  const modeLabel = item.mode === 'debate' ? '辩论版' : '快速版'
  const scoreLabel = item.decision?.score ? `${item.decision.score}分` : '—'
  return `${formatShortDate(item.createdAt)} · ${modeLabel} · ${scoreLabel} · ${formatSignedPct(ret)}`
}

async function openExternalSafe(rawUrl: string): Promise<void> {
  const url = (rawUrl || '').trim()
  if (!/^https?:\/\//i.test(url)) return
  try {
    if (isWailsRuntime()) {
      await openExternal(url)
    } else {
      window.open(url, '_blank', 'noopener,noreferrer')
    }
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : String(err))
  }
}

function onMarkdownClick(ev: MouseEvent): void {
  const target = ev.target as HTMLElement | null
  const anchor = target?.closest('a') as HTMLAnchorElement | null
  if (!anchor) return
  const href = anchor.getAttribute('href') || ''
  if (/^https?:\/\//i.test(href)) {
    ev.preventDefault()
    void openExternalSafe(href)
  }
}

// ---------------------------------------------------------------------------
// 历史分析加载、生成、对比、复制、下载、删除与多轮追问
// ---------------------------------------------------------------------------

async function loadAnalysisDetail(id: number): Promise<void> {
  const seq = ++detailSeq
  detailLoading.value = true
  try {
    const res = await getStockAIAnalysis(id)
    if (seq !== detailSeq) return
    currentDetail.value = res.analysis
    followups.value = res.followups ?? []
  } catch (err) {
    if (seq !== detailSeq) return
    ElMessage.error(err instanceof Error ? err.message : String(err))
  } finally {
    if (seq === detailSeq) detailLoading.value = false
  }
}

async function loadAnalyses(preferredId?: number): Promise<void> {
  if (!props.code) return
  const seq = ++listSeq
  listLoading.value = true
  try {
    const list = await listStockAIAnalyses(props.code, 30)
    if (seq !== listSeq) return
    analyses.value = list ?? []
    if (!analyses.value.length) {
      selectedId.value = null
      currentDetail.value = null
      followups.value = []
      comparePrev.value = false
      return
    }
    const targetId =
      preferredId && analyses.value.some((a) => a.id === preferredId)
        ? preferredId
        : selectedId.value && analyses.value.some((a) => a.id === selectedId.value)
          ? selectedId.value
          : analyses.value[0].id
    selectedId.value = targetId
    await loadAnalysisDetail(targetId)
  } catch (err) {
    if (seq !== listSeq) return
    ElMessage.error(err instanceof Error ? err.message : String(err))
  } finally {
    if (seq === listSeq) listLoading.value = false
  }
}

function onSelectVersion(id: number): void {
  selectedId.value = id
  showDebateLog.value = false
  void loadAnalysisDetail(id)
}

async function handleGenerate(): Promise<void> {
  if (generating.value || !props.code) return
  generating.value = true
  const currentMode = mode.value
  progress.value = {
    code: props.code,
    mode: currentMode,
    stage: currentMode === 'debate' ? 'collect' : 'quick',
    message: currentMode === 'debate'
      ? '正在编译 K 线、历史估值分位、F10 财报与政策素材…'
      : 'AI 正在生成快速深度研报，请稍候…',
    percent: 12,
  }
  try {
    const created = await runStockAIAnalysis(props.code, currentMode, focus.value.trim())
    showDebateLog.value = false
    comparePrev.value = false
    await loadAnalyses(created.id)
    ElMessage.success(currentMode === 'debate' ? '多空辩论深度研报已生成并入库' : 'AI 深度研报已生成并入库')
  } catch (err) {
    const message = err instanceof Error ? err.message : String(err)
    ElMessage.error({ message: `AI 分析失败：${message}`, duration: 7000, showClose: true })
  } finally {
    generating.value = false
    progress.value = null
  }
}

async function handleCopyMarkdown(): Promise<void> {
  const item = selectedAnalysis.value
  if (!item) return
  try {
    const parts = [
      `# ${item.name} (${item.code}) AI 投研分析`,
      `- 分析时间：${formatDateTime(item.createdAt)} · 模式：${item.mode === 'debate' ? '多空辩论深度版' : '快速深度研报'}`,
      `- 综合评分：${item.decision?.score ?? '—'}（${item.decision?.rating || '—'}）· 分析时价 ¥${formatMoney(item.priceAtAnalysis)}`,
      '',
      item.content,
    ]
    if (item.debateLog) {
      parts.push('', '---', '## 多空辩论推演实录', '', item.debateLog)
    }
    await copyText(parts.join('\n'))
    ElMessage.success('已复制研报 Markdown')
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : String(err))
  }
}

function handleDownloadMarkdown(): void {
  const item = selectedAnalysis.value
  if (!item) return
  const parts = [
    `# ${item.name} (${item.code}) AI 深度研报`,
    `> 分析时间：${formatDateTime(item.createdAt)} | 模型：${item.modelName || '—'} | 分析时价：¥${formatMoney(item.priceAtAnalysis)}`,
    '',
    item.content,
  ]
  if (item.debateLog) {
    parts.push('', '---', '## 多空辩论推演实录', '', item.debateLog)
  }
  const blob = new Blob([parts.join('\n')], { type: 'text/markdown;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  const safeName = `${item.name}_${item.code}_${formatShortDate(item.createdAt)}`.replace(/[\\/:*?"<>|]/g, '_')
  a.download = `${safeName}.md`
  a.click()
  URL.revokeObjectURL(url)
}

async function handleDeleteCurrent(): Promise<void> {
  const item = selectedAnalysis.value
  if (!item) return
  try {
    await deleteStockAIAnalysis(item.id)
    ElMessage.success('已删除该条 AI 投研记录')
    if (selectedId.value === item.id) selectedId.value = null
    comparePrev.value = false
    await loadAnalyses()
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : String(err))
  }
}

async function submitFollowup(preset?: string): Promise<void> {
  const item = selectedAnalysis.value
  const q = (preset ?? followupInput.value).trim()
  if (!item || !q || sendingFollowup.value) return
  sendingFollowup.value = true
  if (!preset) followupInput.value = ''
  try {
    await followupStockAI(item.id, q)
    await loadAnalysisDetail(item.id)
    // 同步列表中追问数
    const idx = analyses.value.findIndex((a) => a.id === item.id)
    if (idx >= 0) {
      analyses.value[idx] = {
        ...analyses.value[idx],
        followupCount: Math.max(analyses.value[idx].followupCount + 1, Math.floor(followups.value.length / 2)),
      }
    }
  } catch (err) {
    if (!preset) followupInput.value = q
    ElMessage.error(err instanceof Error ? err.message : String(err))
  } finally {
    sendingFollowup.value = false
  }
}

function onFollowupKeydown(ev: Event | KeyboardEvent): void {
  const ke = ev as KeyboardEvent
  if (isPlainEnter(ke)) {
    ke.preventDefault()
    void submitFollowup()
  }
}

// ---------------------------------------------------------------------------
// 对比上期 Diff 数据
// ---------------------------------------------------------------------------

const diffSummary = computed(() => {
  const curr = selectedAnalysis.value
  const prev = prevAnalysis.value
  if (!curr || !prev) return null
  const scoreDelta = (curr.decision?.score ?? 0) - (prev.decision?.score ?? 0)
  const priceDeltaPct =
    prev.priceAtAnalysis > 0
      ? ((curr.priceAtAnalysis - prev.priceAtAnalysis) / prev.priceAtAnalysis) * 100
      : 0
  return {
    curr,
    prev,
    scoreDelta,
    priceDeltaPct,
  }
})

// ---------------------------------------------------------------------------
// 公告与新闻合并流
// ---------------------------------------------------------------------------

interface UnifiedFeedItem {
  id: string
  kind: 'notice' | 'news'
  date: string
  badge: string
  title: string
  url: string
}

const feedItems = computed<UnifiedFeedItem[]>(() => {
  const out: UnifiedFeedItem[] = []
  if (feedFilter.value === 'all' || feedFilter.value === 'notice') {
    for (const n of safeNotices.value) {
      out.push({
        id: `notice-${n.id}`,
        kind: 'notice',
        date: n.date || '—',
        badge: n.category || '公司公告',
        title: n.title,
        url: n.url,
      })
    }
  }
  if (feedFilter.value === 'all' || feedFilter.value === 'news') {
    for (const n of safeNews.value) {
      out.push({
        id: `news-${n.id}`,
        kind: 'news',
        date: n.date || '—',
        badge: n.source || '个股资讯',
        title: n.title,
        url: n.url,
      })
    }
  }
  return out.sort((a, b) => b.date.localeCompare(a.date))
})

watch(
  () => props.initialRightTab,
  (tab) => {
    if (tab === 'ai' || tab === 'news') rightTab.value = tab
  },
)

watch(
  () => props.initialAnalysisId,
  (id) => {
    if (id && analyses.value.some((a) => a.id === id)) {
      selectedId.value = id
      void loadAnalysisDetail(id)
    }
  },
)

watch(
  () => props.code,
  () => {
    selectedId.value = null
    currentDetail.value = null
    followups.value = []
    comparePrev.value = false
    showDebateLog.value = false
    void loadAnalyses(props.initialAnalysisId)
  },
)

onMounted(() => {
  offProgress = subscribeStockAIProgress((ev) => {
    if (ev.code && ev.code !== props.code) return
    progress.value = ev
  })
  void loadAnalyses(props.initialAnalysisId)
})

onBeforeUnmount(() => {
  offProgress?.()
  offProgress = null
})
</script>

<template>
  <aside class="ai-panel wb-card">
    <!-- 顶部主分段切换 -->
    <header class="panel-top">
      <div class="top-tabs" role="tablist" aria-label="右侧研究功能切换">
        <button
          type="button"
          role="tab"
          class="top-tab-btn"
          :class="{ 'is-active': rightTab === 'ai' }"
          :aria-selected="rightTab === 'ai'"
          @click="rightTab = 'ai'"
        >
          <span>AI 深度分析</span>
          <span v-if="analyses.length" class="tab-count">{{ analyses.length }}</span>
        </button>
        <button
          type="button"
          role="tab"
          class="top-tab-btn"
          :class="{ 'is-active': rightTab === 'news' }"
          :aria-selected="rightTab === 'news'"
          @click="rightTab = 'news'"
        >
          <span>公告与新闻</span>
          <span class="tab-count">{{ totalFeedCount }}</span>
        </button>
      </div>
    </header>

    <!-- TAB 1: AI 深度分析 -->
    <div v-if="rightTab === 'ai'" class="ai-body">
      <!-- 生成工具条 -->
      <div class="gen-box">
        <div class="gen-mode-row">
          <div class="mode-seg" role="tablist" aria-label="AI 研报模式">
            <button
              type="button"
              role="tab"
              class="mode-btn"
              :class="{ 'is-active': mode === 'quick' }"
              :disabled="generating"
              @click="mode = 'quick'"
            >
              快速深度研报
            </button>
            <button
              type="button"
              role="tab"
              class="mode-btn"
              :class="{ 'is-active': mode === 'debate' }"
              :disabled="generating"
              @click="mode = 'debate'"
            >
              多空辩论深度版
            </button>
          </div>
          <span class="mode-hint">
            {{ mode === 'debate' ? '3 步推演（多头→风控→终审）' : '单次综合研判，响应更快' }}
          </span>
        </div>

        <div class="gen-input-row">
          <el-input
            v-model="focus"
            size="small"
            clearable
            :disabled="generating"
            placeholder="可选关注点：如估值是否透支、政策利好持续性"
          />
          <el-button
            type="primary"
            size="small"
            :icon="MagicStick"
            :loading="generating"
            :disabled="generating"
            @click="handleGenerate"
          >
            {{ generating ? '推演中…' : '生成 AI 深度分析' }}
          </el-button>
        </div>

        <!-- 实时阶段进度条 -->
        <div v-if="generating && progress" class="progress-banner" role="status">
          <div class="progress-head">
            <span class="progress-msg">{{ progress.message }}</span>
            <strong class="progress-pct">{{ Math.max(0, Math.min(100, progress.percent)) }}%</strong>
          </div>
          <div class="progress-track">
            <div
              class="progress-fill"
              :style="{ width: `${Math.max(6, Math.min(100, progress.percent))}%` }"
            />
          </div>
          <div v-if="mode === 'debate'" class="stage-dots">
            <span
              v-for="st in DEBATE_STAGES"
              :key="st.key"
              class="stage-chip"
              :class="{ 'is-reached': progress.percent >= st.minPct }"
            >
              {{ st.label }}
            </span>
          </div>
        </div>
      </div>

      <!-- 历史版本切换条 -->
      <div v-if="analyses.length" class="history-bar">
        <el-select
          :model-value="selectedId ?? undefined"
          size="small"
          class="version-select"
          placeholder="选择历史研报版本"
          @update:model-value="(val: number) => onSelectVersion(val)"
        >
          <el-option
            v-for="item in analyses"
            :key="item.id"
            :value="item.id"
            :label="versionLabel(item)"
          >
            <div class="version-opt">
              <span>{{ formatShortDate(item.createdAt) }} · {{ item.mode === 'debate' ? '辩论' : '快速' }} · {{ item.decision?.score ?? '—' }}分</span>
              <strong :class="toneClass(calcReturnPct(item))">
                {{ formatSignedPct(calcReturnPct(item)) }}
              </strong>
            </div>
          </el-option>
        </el-select>

        <div class="version-actions">
          <button
            v-if="prevAnalysis"
            type="button"
            class="mini-action"
            :class="{ 'is-active': comparePrev }"
            @click="comparePrev = !comparePrev"
          >
            与上一期对比
          </button>
          <el-tooltip content="复制 Markdown" placement="top" :show-after="200">
            <button type="button" class="icon-action" aria-label="复制 Markdown" @click="handleCopyMarkdown">
              <el-icon :size="14"><CopyDocument /></el-icon>
            </button>
          </el-tooltip>
          <el-tooltip content="导出 .md" placement="top" :show-after="200">
            <button type="button" class="icon-action" aria-label="导出 Markdown" @click="handleDownloadMarkdown">
              <el-icon :size="14"><Download /></el-icon>
            </button>
          </el-tooltip>
          <el-popconfirm
            title="确定删除这条历史 AI 研报及其追问记录？"
            confirm-button-text="删除"
            cancel-button-text="取消"
            confirm-button-type="danger"
            width="240"
            @confirm="handleDeleteCurrent"
          >
            <template #reference>
              <button type="button" class="icon-action is-danger" aria-label="删除研报">
                <el-icon :size="14"><Delete /></el-icon>
              </button>
            </template>
          </el-popconfirm>
        </div>
      </div>

      <!-- 与上一期对比 Diff 卡 -->
      <el-collapse-transition>
        <div v-if="comparePrev && diffSummary" class="diff-card">
          <div class="diff-head">
            <span>对比上一期（{{ formatShortDate(diffSummary.prev.createdAt) }} → {{ formatShortDate(diffSummary.curr.createdAt) }}）</span>
          </div>
          <div class="diff-grid">
            <div class="diff-item">
              <span>综合评分</span>
              <strong>
                {{ diffSummary.prev.decision?.score ?? '—' }} → {{ diffSummary.curr.decision?.score ?? '—' }}
                <em :class="toneClass(diffSummary.scoreDelta)">
                  ({{ diffSummary.scoreDelta > 0 ? `+${diffSummary.scoreDelta}` : diffSummary.scoreDelta }})
                </em>
              </strong>
            </div>
            <div class="diff-item">
              <span>评级变化</span>
              <strong>{{ diffSummary.prev.decision?.rating || '—' }} → {{ diffSummary.curr.decision?.rating || '—' }}</strong>
            </div>
            <div class="diff-item">
              <span>分析时价</span>
              <strong>
                ¥{{ formatMoney(diffSummary.prev.priceAtAnalysis) }} → ¥{{ formatMoney(diffSummary.curr.priceAtAnalysis) }}
                <em :class="toneClass(diffSummary.priceDeltaPct)">
                  ({{ formatSignedPct(diffSummary.priceDeltaPct) }})
                </em>
              </strong>
            </div>
            <div class="diff-item">
              <span>支撑 / 压力位</span>
              <strong>
                {{ (diffSummary.curr.decision?.supportLevels ?? []).map((v) => `¥${formatMoney(v)}`).join('/') || '—' }}
                ·
                {{ (diffSummary.curr.decision?.resistanceLevels ?? []).map((v) => `¥${formatMoney(v)}`).join('/') || '—' }}
              </strong>
            </div>
          </div>
        </div>
      </el-collapse-transition>

      <!-- 主内容区 -->
      <div v-loading="listLoading || detailLoading" class="ai-content-area">
        <template v-if="selectedAnalysis">
          <!-- 结构化决策仪表盘卡片 -->
          <section class="decision-card">
            <div class="decision-hero">
              <div class="score-ring" :style="scoreRingStyle(selectedAnalysis.decision?.score ?? 0)">
                <div class="score-inner">
                  <strong :style="{ color: scoreColor(selectedAnalysis.decision?.score ?? 0) }">
                    {{ selectedAnalysis.decision?.score ?? '—' }}
                  </strong>
                  <span>分</span>
                </div>
              </div>

              <div class="decision-meta">
                <div class="decision-badges">
                  <span
                    class="rating-pill"
                    :class="ratingClass(selectedAnalysis.decision?.rating || '')"
                  >
                    {{ selectedAnalysis.decision?.rating || '综合研判' }}
                  </span>
                  <span class="meta-tag">
                    {{ selectedAnalysis.mode === 'debate' ? '多空辩论版' : '快速研报' }}
                  </span>
                  <span v-if="selectedAnalysis.modelName" class="meta-tag is-mono">
                    {{ selectedAnalysis.modelName }}
                  </span>
                </div>
                <p v-if="selectedAnalysis.decision?.oneLineThesis" class="thesis-text">
                  {{ selectedAnalysis.decision.oneLineThesis }}
                </p>
                <div class="decision-time">
                  生成于 {{ formatDateTime(selectedAnalysis.createdAt) }}
                  <span v-if="selectedAnalysis.focus"> · 关注：{{ selectedAnalysis.focus }}</span>
                </div>
              </div>
            </div>

            <!-- 趋势 / 估值水位 / 风险等级 -->
            <div class="decision-attrs">
              <div class="attr-cell">
                <span>趋势判断</span>
                <strong>{{ selectedAnalysis.decision?.trend || '—' }}</strong>
              </div>
              <div class="attr-cell">
                <span>估值水位</span>
                <strong>{{ selectedAnalysis.decision?.valuationLevel || '—' }}</strong>
              </div>
              <div class="attr-cell">
                <span>风险等级</span>
                <strong :class="riskClass(selectedAnalysis.decision?.riskLevel || '')">
                  {{ selectedAnalysis.decision?.riskLevel || '—' }}
                </strong>
              </div>
            </div>

            <!-- 关键支撑位 / 压力位 -->
            <div
              v-if="(selectedAnalysis.decision?.supportLevels?.length ?? 0) > 0 || (selectedAnalysis.decision?.resistanceLevels?.length ?? 0) > 0"
              class="levels-row"
            >
              <div v-if="selectedAnalysis.decision?.supportLevels?.length" class="level-group">
                <span class="level-label">支撑位</span>
                <span
                  v-for="(lv, i) in selectedAnalysis.decision.supportLevels"
                  :key="`sup-${i}`"
                  class="level-chip is-support"
                >
                  ¥{{ formatMoney(lv) }}
                </span>
              </div>
              <div v-if="selectedAnalysis.decision?.resistanceLevels?.length" class="level-group">
                <span class="level-label">压力位</span>
                <span
                  v-for="(lv, i) in selectedAnalysis.decision.resistanceLevels"
                  :key="`res-${i}`"
                  class="level-chip is-resist"
                >
                  ¥{{ formatMoney(lv) }}
                </span>
              </div>
            </div>

            <!-- 催化 & 风险标签 -->
            <div
              v-if="(selectedAnalysis.decision?.catalysts?.length ?? 0) > 0 || (selectedAnalysis.decision?.risks?.length ?? 0) > 0"
              class="cr-grid"
            >
              <div v-if="selectedAnalysis.decision?.catalysts?.length" class="cr-col">
                <span class="cr-head is-cat">主要催化</span>
                <div class="cr-chips">
                  <span
                    v-for="(c, i) in selectedAnalysis.decision.catalysts"
                    :key="`cat-${i}`"
                    class="cr-chip is-cat"
                  >
                    {{ c }}
                  </span>
                </div>
              </div>
              <div v-if="selectedAnalysis.decision?.risks?.length" class="cr-col">
                <span class="cr-head is-risk">核心风险</span>
                <div class="cr-chips">
                  <span
                    v-for="(r, i) in selectedAnalysis.decision.risks"
                    :key="`rsk-${i}`"
                    class="cr-chip is-risk"
                  >
                    {{ r }}
                  </span>
                </div>
              </div>
            </div>

            <!-- 回溯校验条 -->
            <div class="backtest-strip">
              <div class="bt-left">
                <span class="bt-label">回溯校验</span>
                <span class="bt-val">
                  分析时价 <strong>¥{{ formatMoney(selectedAnalysis.priceAtAnalysis) }}</strong>
                  <em class="bt-sub">
                    (PE {{ selectedAnalysis.peAtAnalysis > 0 ? selectedAnalysis.peAtAnalysis.toFixed(1) : '—' }} / 情绪 {{ selectedAnalysis.sentimentAtTime > 0 ? Math.round(selectedAnalysis.sentimentAtTime) : '—' }})
                  </em>
                </span>
              </div>
              <div class="bt-right">
                <span>现价 <strong>¥{{ formatMoney(livePriceFor(selectedAnalysis)) }}</strong></span>
                <span class="bt-ret" :class="toneClass(calcReturnPct(selectedAnalysis))">
                  分析后 {{ formatSignedPct(calcReturnPct(selectedAnalysis)) }}
                </span>
              </div>
            </div>
          </section>

          <!-- 可折叠多空辩论推演实录 -->
          <div v-if="selectedAnalysis.debateLog" class="debate-box">
            <button
              type="button"
              class="debate-toggle"
              @click="showDebateLog = !showDebateLog"
            >
              <span>查看多空辩论推演实录</span>
              <el-icon :size="13">
                <ArrowUp v-if="showDebateLog" />
                <ArrowDown v-else />
              </el-icon>
            </button>
            <el-collapse-transition>
              <div
                v-if="showDebateLog"
                class="ai-md-body debate-content"
                @click="onMarkdownClick"
                v-html="debateHtml"
              />
            </el-collapse-transition>
          </div>

          <!-- 研报全文（安全 Markdown 渲染） -->
          <article class="report-card">
            <div class="ai-md-body" @click="onMarkdownClick" v-html="reportHtml" />
          </article>

          <!-- 多轮追问 Q&A -->
          <section class="followup-section">
            <header class="followup-head">
              <h4 class="wb-section-title">针对本期研报追问</h4>
              <span class="followup-hint">对话随本条研报持久化保存</span>
            </header>

            <div v-if="followups.length" class="followup-thread">
              <div
                v-for="msg in followups"
                :key="msg.id"
                class="qa-msg"
                :class="msg.role === 'user' ? 'is-user' : 'is-assistant'"
              >
                <div class="qa-meta">
                  <span>{{ msg.role === 'user' ? '我的追问' : (msg.modelName || 'AI 投研助手') }}</span>
                  <span>{{ formatDateTime(msg.createdAt) }}</span>
                </div>
                <div
                  v-if="msg.role !== 'user'"
                  class="ai-md-body qa-md"
                  @click="onMarkdownClick"
                  v-html="renderMd(msg.content)"
                />
                <div v-else class="qa-user-text">{{ msg.content }}</div>
              </div>
            </div>

            <div class="quick-prompts">
              <button
                v-for="prompt in QUICK_PROMPTS"
                :key="prompt"
                type="button"
                class="prompt-chip"
                :disabled="sendingFollowup"
                @click="submitFollowup(prompt)"
              >
                {{ prompt }}
              </button>
            </div>

            <div class="followup-composer">
              <el-input
                v-model="followupInput"
                size="small"
                :disabled="sendingFollowup"
                placeholder="继续追问本条研报（回车发送）…"
                @keydown="onFollowupKeydown"
              />
              <el-button
                type="primary"
                size="small"
                :loading="sendingFollowup"
                :disabled="sendingFollowup || !followupInput.trim()"
                @click="submitFollowup()"
              >
                追问
              </el-button>
            </div>
          </section>
        </template>

        <!-- 无历史研报空状态 -->
        <div v-else-if="!listLoading" class="ai-empty">
          <el-empty :description="`「${stockName || code}」尚未生成 AI 深度分析`" :image-size="64">
            <div class="empty-actions">
              <el-button type="primary" size="small" :icon="MagicStick" :loading="generating" @click="mode = 'quick'; handleGenerate()">
                快速深度研报
              </el-button>
              <el-button size="small" :loading="generating" @click="mode = 'debate'; handleGenerate()">
                多空辩论深度版
              </el-button>
            </div>
          </el-empty>
        </div>
      </div>
    </div>

    <!-- TAB 2: 公告与新闻 -->
    <div v-else class="news-body">
      <div class="news-filter-bar">
        <div class="mode-seg" role="tablist" aria-label="公告与新闻筛选">
          <button
            type="button"
            role="tab"
            class="mode-btn"
            :class="{ 'is-active': feedFilter === 'all' }"
            @click="feedFilter = 'all'"
          >
            全部 ({{ totalFeedCount }})
          </button>
          <button
            type="button"
            role="tab"
            class="mode-btn"
            :class="{ 'is-active': feedFilter === 'notice' }"
            @click="feedFilter = 'notice'"
          >
            公司公告 ({{ safeNotices.length }})
          </button>
          <button
            type="button"
            role="tab"
            class="mode-btn"
            :class="{ 'is-active': feedFilter === 'news' }"
            @click="feedFilter = 'news'"
          >
            个股资讯 ({{ safeNews.length }})
          </button>
        </div>
      </div>

      <div v-if="feedItems.length" class="feed-list">
        <button
          v-for="item in feedItems"
          :key="item.id"
          type="button"
          class="feed-row"
          :disabled="!item.url"
          @click="openExternalSafe(item.url)"
        >
          <div class="feed-row-top">
            <span class="feed-badge" :class="item.kind === 'notice' ? 'is-notice' : 'is-news'">
              {{ item.badge }}
            </span>
            <span class="feed-date">{{ item.date }}</span>
          </div>
          <div class="feed-title-row">
            <span class="feed-title">{{ item.title }}</span>
            <el-icon v-if="item.url" :size="13" class="feed-ext-icon"><TopRight /></el-icon>
          </div>
        </button>
      </div>
      <div v-else class="news-empty">
        <el-empty description="暂无相关公告或个股资讯" :image-size="60" />
      </div>
    </div>
  </aside>
</template>

<style scoped>
.ai-panel {
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.panel-top {
  padding: 10px 12px;
  border-bottom: 1px solid var(--c-border-soft);
  background: var(--c-surface);
}

.top-tabs {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 3px;
  padding: 3px;
  border-radius: 9px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface-3);
}

.top-tab-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  padding: 6px 10px;
  border: 0;
  border-radius: 7px;
  background: transparent;
  color: var(--c-muted);
  font-size: 12.5px;
  font-weight: 500;
  cursor: pointer;
  transition: background-color 140ms ease, color 140ms ease;
}

.top-tab-btn:hover {
  color: var(--c-strong);
}

.top-tab-btn.is-active {
  background: var(--c-elevated);
  color: var(--c-strong);
  font-weight: 600;
  box-shadow: var(--c-shadow-card);
}

.tab-count {
  padding: 1px 6px;
  border-radius: 9999px;
  background: var(--c-fill);
  color: var(--c-secondary);
  font-size: 10.5px;
  font-family: ui-monospace, SFMono-Regular, Consolas, monospace;
}

.ai-body {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 12px;
}

.gen-box {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 10px 11px;
  border-radius: 10px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface);
}

.gen-mode-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
}

.mode-seg {
  display: inline-flex;
  gap: 2px;
  padding: 2px;
  border-radius: 7px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface-3);
}

.mode-btn {
  border: 0;
  border-radius: 5px;
  background: transparent;
  padding: 3px 9px;
  font-size: 11.5px;
  font-weight: 500;
  color: var(--c-muted);
  cursor: pointer;
  transition: background-color 140ms ease, color 140ms ease;
}

.mode-btn:hover:not(:disabled) {
  color: var(--c-strong);
}

.mode-btn.is-active {
  background: var(--c-elevated);
  color: var(--c-strong);
  font-weight: 600;
  box-shadow: var(--c-shadow-card);
}

.mode-hint {
  font-size: 11px;
  color: var(--c-placeholder);
}

.gen-input-row {
  display: flex;
  gap: 8px;
  align-items: center;
}

.gen-input-row :deep(.el-input) {
  flex: 1;
  min-width: 0;
}

/* 进度条 */
.progress-banner {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 8px 10px;
  border-radius: 8px;
  border: 1px solid rgb(var(--ac-brand-500) / 0.35);
  background: rgb(var(--ac-brand-500) / 0.08);
}

.progress-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  font-size: 11.5px;
}

.progress-msg {
  color: var(--c-strong);
}

.progress-pct {
  color: rgb(var(--ac-brand-400));
  font-family: ui-monospace, SFMono-Regular, Consolas, monospace;
}

.progress-track {
  height: 5px;
  border-radius: 9999px;
  background: var(--c-fill);
  overflow: hidden;
}

.progress-fill {
  height: 100%;
  border-radius: 9999px;
  background: rgb(var(--ac-brand-500));
  transition: width 260ms ease;
}

.stage-dots {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.stage-chip {
  padding: 1px 7px;
  border-radius: 9999px;
  background: var(--c-fill-faint);
  color: var(--c-placeholder);
  font-size: 10.5px;
}

.stage-chip.is-reached {
  background: rgb(var(--ac-brand-500) / 0.16);
  color: rgb(var(--ac-brand-300));
  font-weight: 600;
}

/* 历史版本切换条 */
.history-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
}

.version-select {
  flex: 1;
  min-width: 190px;
}

.version-opt {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}

.version-actions {
  display: flex;
  align-items: center;
  gap: 4px;
}

.mini-action {
  padding: 4px 8px;
  border-radius: 6px;
  border: 1px solid var(--c-border);
  background: var(--c-surface);
  color: var(--c-secondary);
  font-size: 11px;
  cursor: pointer;
  white-space: nowrap;
  transition: border-color 140ms ease, color 140ms ease, background-color 140ms ease;
}

.mini-action:hover,
.mini-action.is-active {
  border-color: rgb(var(--ac-brand-500) / 0.45);
  background: rgb(var(--ac-brand-500) / 0.1);
  color: rgb(var(--ac-brand-400));
}

.icon-action {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  border-radius: 6px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface);
  color: var(--c-muted);
  cursor: pointer;
  transition: border-color 140ms ease, color 140ms ease, background-color 140ms ease;
}

.icon-action:hover {
  border-color: var(--c-border-strong);
  color: var(--c-strong);
  background: var(--c-hover);
}

.icon-action.is-danger:hover {
  border-color: rgb(var(--ac-rose-500) / 0.4);
  color: var(--c-danger);
  background: rgb(var(--ac-rose-500) / 0.08);
}

/* 上期对比卡片 */
.diff-card {
  padding: 10px 12px;
  border-radius: 9px;
  border: 1px dashed rgb(var(--ac-brand-500) / 0.45);
  background: rgb(var(--ac-brand-500) / 0.05);
}

.diff-head {
  margin-bottom: 8px;
  font-size: 11.5px;
  font-weight: 600;
  color: rgb(var(--ac-brand-400));
}

.diff-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 8px;
}

.diff-item {
  display: flex;
  flex-direction: column;
  gap: 2px;
  font-size: 11px;
  color: var(--c-muted);
}

.diff-item strong {
  font-size: 12px;
  color: var(--c-strong);
  font-variant-numeric: tabular-nums;
}

.diff-item em {
  font-style: normal;
  font-weight: 600;
  margin-left: 3px;
}

.ai-content-area {
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-height: 180px;
}

/* 决策仪表盘卡片 */
.decision-card {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 12px;
  border-radius: 10px;
  border: 1px solid var(--c-border);
  background: var(--c-surface);
}

.decision-hero {
  display: flex;
  align-items: flex-start;
  gap: 12px;
}

.score-ring {
  flex-shrink: 0;
  width: 56px;
  height: 56px;
  border-radius: 9999px;
  padding: 4px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.score-inner {
  width: 100%;
  height: 100%;
  border-radius: 9999px;
  background: var(--c-surface-2);
  display: flex;
  align-items: baseline;
  justify-content: center;
  padding-top: 13px;
  gap: 1px;
}

.score-inner strong {
  font-size: 18px;
  font-weight: 750;
  line-height: 1;
  font-variant-numeric: tabular-nums;
}

.score-inner span {
  font-size: 9.5px;
  color: var(--c-muted);
}

.decision-meta {
  min-width: 0;
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.decision-badges {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 5px;
}

.rating-pill {
  padding: 2px 8px;
  border-radius: 6px;
  font-size: 11.5px;
  font-weight: 650;
}

.badge-bull {
  background: rgb(var(--ac-rose-500) / 0.14);
  color: var(--c-danger);
}

.badge-bear {
  background: rgb(var(--ac-emerald-500) / 0.14);
  color: var(--c-success);
}

.badge-neutral {
  background: rgb(var(--ac-brand-500) / 0.15);
  color: rgb(var(--ac-brand-400));
}

.meta-tag {
  padding: 2px 6px;
  border-radius: 5px;
  background: var(--c-fill);
  color: var(--c-secondary);
  font-size: 10.5px;
}

.meta-tag.is-mono {
  font-family: ui-monospace, SFMono-Regular, Consolas, monospace;
}

.thesis-text {
  margin: 0;
  font-size: 12.5px;
  line-height: 1.55;
  color: var(--c-strong);
  font-weight: 500;
}

.decision-time {
  font-size: 10.5px;
  color: var(--c-placeholder);
}

.decision-attrs {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 6px;
}

.attr-cell {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 7px 9px;
  border-radius: 8px;
  background: var(--c-surface-2);
  border: 1px solid var(--c-border-soft);
}

.attr-cell span {
  font-size: 10.5px;
  color: var(--c-muted);
}

.attr-cell strong {
  font-size: 12px;
  color: var(--c-strong);
  line-height: 1.35;
}

.risk-high {
  color: var(--c-danger) !important;
}

.risk-mid {
  color: var(--c-warning) !important;
}

.risk-low {
  color: var(--c-success) !important;
}

.levels-row {
  display: flex;
  flex-wrap: wrap;
  gap: 8px 14px;
  padding: 6px 0 2px;
}

.level-group {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 5px;
}

.level-label {
  font-size: 11px;
  color: var(--c-muted);
}

.level-chip {
  padding: 2px 7px;
  border-radius: 5px;
  font-size: 11.5px;
  font-weight: 600;
  font-family: ui-monospace, SFMono-Regular, Consolas, monospace;
  font-variant-numeric: tabular-nums;
}

.level-chip.is-support {
  border: 1px solid rgb(var(--ac-emerald-500) / 0.35);
  background: rgb(var(--ac-emerald-500) / 0.08);
  color: var(--c-success);
}

.level-chip.is-resist {
  border: 1px solid rgb(var(--ac-rose-500) / 0.35);
  background: rgb(var(--ac-rose-500) / 0.08);
  color: var(--c-danger);
}

.cr-grid {
  display: flex;
  flex-direction: column;
  gap: 7px;
}

.cr-col {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.cr-head {
  font-size: 10.5px;
  font-weight: 600;
}

.cr-head.is-cat {
  color: var(--c-danger);
}

.cr-head.is-risk {
  color: var(--c-warning);
}

.cr-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
}

.cr-chip {
  padding: 2px 8px;
  border-radius: 6px;
  font-size: 11px;
  line-height: 1.4;
}

.cr-chip.is-cat {
  border: 1px solid rgb(var(--ac-rose-500) / 0.25);
  background: rgb(var(--ac-rose-500) / 0.06);
  color: var(--c-text);
}

.cr-chip.is-risk {
  border: 1px solid rgb(var(--ac-brand-500) / 0.28);
  background: rgb(var(--ac-brand-500) / 0.07);
  color: var(--c-text);
}

/* 回溯校验条 */
.backtest-strip {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 6px 10px;
  padding: 8px 10px;
  border-radius: 8px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface-2);
  font-size: 11.5px;
  font-variant-numeric: tabular-nums;
}

.bt-left,
.bt-right {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}

.bt-label {
  padding: 1px 6px;
  border-radius: 4px;
  background: var(--c-fill);
  color: var(--c-muted);
  font-size: 10.5px;
  font-weight: 600;
}

.bt-val {
  color: var(--c-secondary);
}

.bt-val strong,
.bt-right strong {
  color: var(--c-strong);
  font-weight: 650;
}

.bt-sub {
  font-style: normal;
  font-size: 10.5px;
  color: var(--c-placeholder);
  margin-left: 3px;
}

.bt-ret {
  padding: 1px 7px;
  border-radius: 5px;
  font-weight: 700;
  background: var(--c-fill-faint);
}

/* 辩论实录折叠 */
.debate-box {
  border-radius: 9px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface);
  overflow: hidden;
}

.debate-toggle {
  display: flex;
  width: 100%;
  align-items: center;
  justify-content: space-between;
  padding: 9px 12px;
  border: 0;
  background: transparent;
  color: rgb(var(--ac-brand-400));
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
}

.debate-toggle:hover {
  background: var(--c-fill-faint);
}

.debate-content {
  padding: 0 12px 12px;
  border-top: 1px solid var(--c-border-soft);
}

/* 研报正文 */
.report-card {
  padding: 12px 14px;
  border-radius: 10px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface);
}

.ai-md-body {
  font-size: 12.5px;
  line-height: 1.72;
  color: var(--c-text);
  word-break: break-word;
}

:deep(.ai-md-body > :first-child) {
  margin-top: 0;
}

:deep(.ai-md-body > :last-child) {
  margin-bottom: 0;
}

:deep(.ai-md-body h1),
:deep(.ai-md-body h2),
:deep(.ai-md-body h3),
:deep(.ai-md-body h4) {
  margin: 14px 0 7px;
  font-weight: 650;
  line-height: 1.38;
  color: var(--c-strong);
}

:deep(.ai-md-body h2) {
  font-size: 14.5px;
  padding-bottom: 4px;
  border-bottom: 1px solid var(--c-border-soft);
}

:deep(.ai-md-body h3) {
  font-size: 13.5px;
}

:deep(.ai-md-body h4) {
  font-size: 12.5px;
}

:deep(.ai-md-body p) {
  margin: 6px 0;
}

:deep(.ai-md-body strong) {
  font-weight: 650;
  color: var(--c-strong);
}

:deep(.ai-md-body ul),
:deep(.ai-md-body ol) {
  margin: 6px 0;
  padding-left: 18px;
}

:deep(.ai-md-body li) {
  margin: 3px 0;
}

:deep(.ai-md-body blockquote) {
  margin: 10px 0;
  padding: 6px 10px;
  border-left: 3px solid rgb(var(--ac-brand-500) / 0.6);
  background: var(--c-fill-faint);
  color: var(--c-muted);
  font-size: 11.5px;
  border-radius: 0 6px 6px 0;
}

:deep(.ai-md-body code) {
  padding: 1px 4px;
  border-radius: 4px;
  background: var(--c-fill);
  font-family: ui-monospace, SFMono-Regular, Consolas, monospace;
  font-size: 11.5px;
}

:deep(.ai-md-body table) {
  width: 100%;
  margin: 8px 0;
  border-collapse: collapse;
  font-size: 11.5px;
  font-variant-numeric: tabular-nums;
}

:deep(.ai-md-body th),
:deep(.ai-md-body td) {
  padding: 5px 8px;
  border: 1px solid var(--c-border-soft);
  text-align: left;
}

:deep(.ai-md-body th) {
  background: var(--c-fill-faint);
  color: var(--c-strong);
  font-weight: 600;
}

:deep(.ai-md-body a) {
  color: rgb(var(--ac-brand-400));
  text-decoration: underline;
}

/* 多轮追问 */
.followup-section {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 11px 12px;
  border-radius: 10px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface);
}

.followup-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.followup-hint {
  font-size: 10.5px;
  color: var(--c-placeholder);
}

.followup-thread {
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-height: 320px;
  overflow-y: auto;
  padding-right: 2px;
}

.qa-msg {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 8px 10px;
  border-radius: 8px;
  border: 1px solid var(--c-border-soft);
}

.qa-msg.is-user {
  background: rgb(var(--ac-brand-500) / 0.08);
  border-color: rgb(var(--ac-brand-500) / 0.25);
}

.qa-msg.is-assistant {
  background: var(--c-surface-2);
}

.qa-meta {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 10.5px;
  color: var(--c-placeholder);
}

.qa-user-text {
  font-size: 12.5px;
  color: var(--c-strong);
  line-height: 1.5;
  white-space: pre-wrap;
}

.qa-md {
  font-size: 12px;
}

.quick-prompts {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
}

.prompt-chip {
  padding: 3px 9px;
  border-radius: 9999px;
  border: 1px solid var(--c-border);
  background: var(--c-surface-2);
  color: var(--c-secondary);
  font-size: 11px;
  cursor: pointer;
  transition: border-color 140ms ease, color 140ms ease;
}

.prompt-chip:hover:not(:disabled) {
  border-color: rgb(var(--ac-brand-500) / 0.45);
  color: rgb(var(--ac-brand-400));
}

.prompt-chip:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.followup-composer {
  display: flex;
  gap: 8px;
  align-items: center;
}

.followup-composer :deep(.el-input) {
  flex: 1;
  min-width: 0;
}

.ai-empty {
  padding: 18px 0;
}

.empty-actions {
  display: flex;
  gap: 8px;
  justify-content: center;
}

/* 公告与新闻 */
.news-body {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 12px;
}

.news-filter-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.feed-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.feed-row {
  display: flex;
  flex-direction: column;
  gap: 5px;
  width: 100%;
  padding: 9px 11px;
  border-radius: 9px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface);
  text-align: left;
  cursor: pointer;
  transition: border-color 140ms ease, background-color 140ms ease;
}

.feed-row:hover:not(:disabled) {
  border-color: var(--c-border-strong);
  background: var(--c-hover);
}

.feed-row:disabled {
  cursor: default;
}

.feed-row-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.feed-badge {
  padding: 1px 6px;
  border-radius: 4px;
  font-size: 10.5px;
  font-weight: 600;
}

.feed-badge.is-notice {
  background: rgb(var(--ac-brand-500) / 0.14);
  color: rgb(var(--ac-brand-400));
}

.feed-badge.is-news {
  background: var(--c-fill);
  color: var(--c-secondary);
}

.feed-date {
  font-size: 10.5px;
  color: var(--c-placeholder);
  font-family: ui-monospace, SFMono-Regular, Consolas, monospace;
}

.feed-title-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 8px;
}

.feed-title {
  font-size: 12.5px;
  line-height: 1.5;
  color: var(--c-strong);
}

.feed-ext-icon {
  flex-shrink: 0;
  margin-top: 3px;
  color: var(--c-placeholder);
}

.news-empty {
  padding: 24px 0;
}

/* A 股涨跌语义色 */
.tone-up {
  color: var(--c-danger);
}

.tone-down {
  color: var(--c-success);
}

.tone-flat {
  color: var(--c-secondary);
}
</style>

<script setup lang="ts">
/**
 * 全局 AI 投研记录中心子视图：
 * - 汇总全部股票的历史 AI 深度分析，按代码/名称、评级、模式（快速/辩论）筛选
 * - 醒目展示：标的与日期、模式与模型、评分与评级、分析时价 → 现价、实时「分析后涨跌幅」回溯验证徽章、一句话结论与追问条数
 * - 点击任意记录直达该股研究台并定位到对应历史 analysisId
 */
import { computed, onMounted, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import {
  ArrowRight,
  Delete,
  MagicStick,
  Refresh,
  Search,
} from '@element-plus/icons-vue'

import { deleteStockAIAnalysis, listStockAIAnalyses } from '@/api/stockMarket'
import type { StockAIAnalysis } from '@/types/stockMarket'
import { changeTone, formatSignedPct } from '@/utils/stock-market'

type ModeFilter = 'all' | 'quick' | 'debate'

const props = defineProps<{
  refreshSeq?: number
}>()

const emit = defineEmits<{
  openAnalysis: [code: string, analysisId: number]
  jumpScreener: []
}>()

const analyses = ref<StockAIAnalysis[]>([])
const loading = ref(false)
const error = ref('')
const deletingId = ref<number>(0)

const keyword = ref('')
const ratingFilter = ref('all')
const modeFilter = ref<ModeFilter>('all')

const DEFAULT_RATINGS = ['偏多观察', '中性震荡', '谨慎防守', '风险预警']

const ratingOptions = computed<string[]>(() => {
  const set = new Set<string>(DEFAULT_RATINGS)
  for (const item of analyses.value) {
    const r = item.decision?.rating?.trim()
    if (r) set.add(r)
  }
  return ['all', ...set]
})

const filtered = computed<StockAIAnalysis[]>(() => {
  const kw = keyword.value.trim().toLowerCase()
  return analyses.value.filter((item) => {
    if (modeFilter.value !== 'all' && item.mode !== modeFilter.value) return false
    if (ratingFilter.value !== 'all' && (item.decision?.rating || '') !== ratingFilter.value) return false
    if (!kw) return true
    return (
      item.code.toLowerCase().includes(kw) ||
      item.name.toLowerCase().includes(kw) ||
      (item.decision?.oneLineThesis || '').toLowerCase().includes(kw) ||
      (item.focus || '').toLowerCase().includes(kw)
    )
  })
})

const stats = computed(() => {
  const list = analyses.value
  const total = list.length
  const debateCount = list.filter((a) => a.mode === 'debate').length
  const quickCount = total - debateCount
  const uniqueStocks = new Set(list.map((a) => a.code)).size
  const validReturns = list.filter((a) => a.priceAtAnalysis > 0 && a.currentPrice > 0)
  const avgReturn = validReturns.length
    ? validReturns.reduce((acc, a) => acc + a.returnSincePct, 0) / validReturns.length
    : 0
  const positiveCount = validReturns.filter((a) => a.returnSincePct > 0).length
  const winRate = validReturns.length ? (positiveCount / validReturns.length) * 100 : 0
  return {
    total,
    quickCount,
    debateCount,
    uniqueStocks,
    validCount: validReturns.length,
    avgReturn,
    winRate,
  }
})

function toneClass(v: number): string {
  const t = changeTone(v)
  if (t === 'up') return 'tone-up'
  if (t === 'down') return 'tone-down'
  return 'tone-flat'
}

function ratingClass(rating: string): string {
  if (!rating) return 'rate-neutral'
  if (rating.includes('偏多') || rating.includes('看好') || rating.includes('强')) return 'rate-bull'
  if (rating.includes('风险') || rating.includes('预警') || rating.includes('回避')) return 'rate-risk'
  if (rating.includes('谨慎') || rating.includes('防守')) return 'rate-caution'
  return 'rate-neutral'
}

function scoreClass(score: number): string {
  if (score >= 75) return 'score-high'
  if (score >= 55) return 'score-mid'
  return 'score-low'
}

function formatDateTime(ts: number): string {
  if (!ts) return '—'
  const d = new Date(ts * 1000)
  const yyyy = d.getFullYear()
  const mm = String(d.getMonth() + 1).padStart(2, '0')
  const dd = String(d.getDate()).padStart(2, '0')
  const hh = String(d.getHours()).padStart(2, '0')
  const mi = String(d.getMinutes()).padStart(2, '0')
  return `${yyyy}-${mm}-${dd} ${hh}:${mi}`
}

function formatPrice(v: number): string {
  return v > 0 ? `¥${v.toFixed(2)}` : '—'
}

async function load(): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    analyses.value = (await listStockAIAnalyses('', 120)) ?? []
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
  } finally {
    loading.value = false
  }
}

async function removeItem(item: StockAIAnalysis): Promise<void> {
  if (deletingId.value) return
  deletingId.value = item.id
  try {
    await deleteStockAIAnalysis(item.id)
    analyses.value = analyses.value.filter((a) => a.id !== item.id)
    ElMessage.success(`已删除「${item.name}」的该条研报记录`)
  } catch (err) {
    ElMessage.error(`删除失败：${err instanceof Error ? err.message : String(err)}`)
  } finally {
    deletingId.value = 0
  }
}

watch(
  () => props.refreshSeq,
  () => {
    if (props.refreshSeq) void load()
  },
)

onMounted(() => {
  void load()
})
</script>

<template>
  <div class="ai-history-tab">
    <!-- 顶部回溯概览 KPI -->
    <section class="kpi-grid">
      <div class="wb-card kpi-card">
        <span class="kpi-label">累计投研记录</span>
        <strong class="kpi-value">{{ stats.total }}</strong>
        <span class="kpi-sub">快速 {{ stats.quickCount }} · 多空辩论 {{ stats.debateCount }}</span>
      </div>
      <div class="wb-card kpi-card">
        <span class="kpi-label">覆盖股票标的</span>
        <strong class="kpi-value">{{ stats.uniqueStocks }}</strong>
        <span class="kpi-sub">跨全市场历史存档</span>
      </div>
      <div class="wb-card kpi-card">
        <span class="kpi-label">分析后平均表现</span>
        <strong class="kpi-value" :class="stats.validCount ? toneClass(stats.avgReturn) : 'tone-flat'">
          {{ stats.validCount ? formatSignedPct(stats.avgReturn) : '—' }}
        </strong>
        <span class="kpi-sub">基于分析时冻结价 → 现价</span>
      </div>
      <div class="wb-card kpi-card">
        <span class="kpi-label">分析后正收益占比</span>
        <strong class="kpi-value">
          {{ stats.validCount ? `${stats.winRate.toFixed(0)}%` : '—' }}
        </strong>
        <span class="kpi-sub">有效回溯样本 {{ stats.validCount }} 条</span>
      </div>
    </section>

    <!-- 筛选栏 -->
    <section class="wb-card filter-bar">
      <div class="filter-left">
        <el-input
          v-model="keyword"
          size="small"
          class="history-search"
          :prefix-icon="Search"
          placeholder="搜索代码 / 股票名称 / 核心结论"
          clearable
        />

        <div class="seg-group" role="tablist" aria-label="分析模式筛选">
          <button type="button" class="seg-btn" :class="{ active: modeFilter === 'all' }" @click="modeFilter = 'all'">
            全部模式
          </button>
          <button type="button" class="seg-btn" :class="{ active: modeFilter === 'quick' }" @click="modeFilter = 'quick'">
            快速研报
          </button>
          <button type="button" class="seg-btn" :class="{ active: modeFilter === 'debate' }" @click="modeFilter = 'debate'">
            多空辩论
          </button>
        </div>

        <div class="rating-pills">
          <button
            v-for="r in ratingOptions"
            :key="r"
            type="button"
            class="rating-pill"
            :class="{ active: ratingFilter === r }"
            @click="ratingFilter = r"
          >
            {{ r === 'all' ? '全部评级' : r }}
          </button>
        </div>
      </div>

      <el-button size="small" :icon="Refresh" :loading="loading" @click="load">
        刷新回溯
      </el-button>
    </section>

    <el-alert v-if="error" type="error" :closable="false" show-icon>{{ error }}</el-alert>

    <!-- 投研历史列表 -->
    <section class="wb-card history-list-panel">
      <div v-if="loading && !analyses.length" class="p-4">
        <el-skeleton :rows="6" animated />
      </div>

      <div v-else-if="filtered.length" class="history-list">
        <article
          v-for="item in filtered"
          :key="item.id"
          class="history-row wb-cv-auto"
          @click="emit('openAnalysis', item.code, item.id)"
        >
          <!-- 左列：标的与时间 -->
          <div class="col-identity">
            <div class="stock-line">
              <span class="stock-name">{{ item.name }}</span>
              <span class="stock-code">{{ item.code }}</span>
            </div>
            <div class="meta-line">
              <span class="mode-badge" :class="item.mode === 'debate' ? 'mode-debate' : 'mode-quick'">
                {{ item.mode === 'debate' ? '多空辩论' : '快速研报' }}
              </span>
              <span v-if="item.modelName" class="model-chip">{{ item.modelName }}</span>
            </div>
            <div class="date-line">{{ formatDateTime(item.createdAt) }}</div>
          </div>

          <!-- 中列：评分、评级、一句话结论、追问计数 -->
          <div class="col-thesis">
            <div class="decision-head">
              <span class="score-badge" :class="scoreClass(item.decision?.score ?? 0)">
                {{ item.decision?.score ?? 0 }} 分
              </span>
              <span class="rating-badge" :class="ratingClass(item.decision?.rating ?? '')">
                {{ item.decision?.rating || '未评级' }}
              </span>
              <span v-if="item.decision?.valuationLevel" class="sub-chip">
                {{ item.decision.valuationLevel }}
              </span>
              <span v-if="item.followupCount > 0" class="followup-chip">
                追问 {{ item.followupCount }} 条
              </span>
            </div>

            <p class="thesis-text">
              {{ item.decision?.oneLineThesis || '点击查看完整 AI 深度研报与多轮追问记录' }}
            </p>
            <div v-if="item.focus" class="focus-line">关注点：{{ item.focus }}</div>
          </div>

          <!-- 右列：分析时价 → 现价 + 实时分析后涨跌幅回溯徽章 -->
          <div class="col-backtest">
            <div class="price-track">
              <span class="price-label">分析时</span>
              <span class="price-num">{{ formatPrice(item.priceAtAnalysis) }}</span>
              <span class="price-arrow">→</span>
              <span class="price-label">现价</span>
              <span class="price-num is-now">{{ formatPrice(item.currentPrice) }}</span>
            </div>

            <div class="return-box">
              <span class="return-label">分析后涨跌</span>
              <span
                class="return-pill"
                :class="
                  item.priceAtAnalysis > 0 && item.currentPrice > 0
                    ? `is-${changeTone(item.returnSincePct)}`
                    : 'is-flat'
                "
              >
                {{
                  item.priceAtAnalysis > 0 && item.currentPrice > 0
                    ? formatSignedPct(item.returnSincePct)
                    : '—'
                }}
              </span>
            </div>

            <div class="row-cta" @click.stop>
              <button
                type="button"
                class="open-btn"
                @click="emit('openAnalysis', item.code, item.id)"
              >
                <span>查看研报</span>
                <el-icon :size="11"><ArrowRight /></el-icon>
              </button>
              <el-popconfirm
                title="删除这条历史 AI 投研记录及其追问？"
                confirm-button-text="删除"
                cancel-button-text="取消"
                @confirm="removeItem(item)"
              >
                <template #reference>
                  <button
                    type="button"
                    class="del-btn"
                    :disabled="deletingId === item.id"
                    title="删除记录"
                    aria-label="删除记录"
                  >
                    <el-icon :size="12"><Delete /></el-icon>
                  </button>
                </template>
              </el-popconfirm>
            </div>
          </div>
        </article>
      </div>

      <div v-else class="py-6">
        <el-empty
          :description="
            analyses.length
              ? '当前筛选条件下没有匹配的 AI 投研记录'
              : '还没有保存的个股 AI 投研记录，去选股清单打开任意个股即可一键生成。'
          "
          :image-size="64"
        >
          <el-button
            v-if="!analyses.length"
            type="primary"
            size="small"
            :icon="MagicStick"
            @click="emit('jumpScreener')"
          >
            前往全市场选股
          </el-button>
        </el-empty>
      </div>
    </section>
  </div>
</template>

<style scoped>
.ai-history-tab {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.kpi-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 10px;
}
.kpi-card {
  padding: 12px 14px;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.kpi-label {
  font-size: 11.5px;
  color: var(--c-muted);
}
.kpi-value {
  font-size: 22px;
  font-weight: 700;
  color: var(--c-strong);
  font-family: 'Cascadia Mono', Consolas, ui-monospace, monospace;
  font-variant-numeric: tabular-nums;
}
.kpi-sub {
  font-size: 11px;
  color: var(--c-placeholder);
}

.filter-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 10px 14px;
}
.filter-left {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
.history-search {
  width: 225px;
}

.seg-group {
  display: inline-flex;
  padding: 2px;
  gap: 2px;
  border-radius: 8px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface-3);
}
.seg-btn {
  padding: 4px 10px;
  border: 0;
  border-radius: 6px;
  background: transparent;
  color: var(--c-muted);
  font-size: 11.5px;
  cursor: pointer;
}
.seg-btn.active {
  background: var(--c-elevated);
  color: var(--c-strong);
  font-weight: 600;
  box-shadow: var(--c-shadow-card);
}

.rating-pills {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
}
.rating-pill {
  padding: 3px 9px;
  border-radius: 999px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface);
  color: var(--c-secondary);
  font-size: 11.5px;
  cursor: pointer;
}
.rating-pill:hover {
  border-color: var(--c-border-strong);
  color: var(--c-strong);
}
.rating-pill.active {
  border-color: rgb(var(--ac-brand-400));
  background: rgba(240, 163, 42, 0.13);
  color: rgb(var(--ac-brand-400));
  font-weight: 600;
}

.history-list-panel {
  padding: 8px 12px;
}
.history-list {
  display: flex;
  flex-direction: column;
}
.history-row {
  display: grid;
  grid-template-columns: 185px minmax(0, 1fr) 235px;
  gap: 16px;
  align-items: center;
  padding: 13px 10px;
  border-bottom: 1px solid var(--c-border-soft);
  border-radius: 9px;
  cursor: pointer;
  transition: background-color 140ms ease;
}
.history-row:last-child {
  border-bottom: 0;
}
.history-row:hover {
  background: var(--c-hover);
}

.col-identity {
  display: flex;
  flex-direction: column;
  gap: 5px;
  min-width: 0;
}
.stock-line {
  display: flex;
  align-items: baseline;
  gap: 6px;
}
.stock-name {
  font-size: 14px;
  font-weight: 650;
  color: var(--c-strong);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.stock-code {
  font-family: ui-monospace, monospace;
  font-size: 11.5px;
  color: var(--c-muted);
}
.meta-line {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 5px;
}
.mode-badge {
  padding: 1px 6px;
  border-radius: 4px;
  font-size: 10.5px;
  font-weight: 600;
}
.mode-debate {
  background: rgba(240, 163, 42, 0.16);
  color: rgb(var(--ac-brand-400));
}
.mode-quick {
  background: var(--c-fill);
  color: var(--c-secondary);
}
.model-chip {
  padding: 1px 6px;
  border-radius: 4px;
  background: var(--c-fill-faint);
  border: 1px solid var(--c-border-soft);
  color: var(--c-muted);
  font-family: ui-monospace, monospace;
  font-size: 10px;
  max-width: 110px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.date-line {
  font-family: ui-monospace, monospace;
  font-size: 11px;
  color: var(--c-placeholder);
  font-variant-numeric: tabular-nums;
}

.col-thesis {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.decision-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}
.score-badge {
  padding: 1px 7px;
  border-radius: 5px;
  font-family: ui-monospace, monospace;
  font-size: 11.5px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}
.score-high {
  background: rgba(240, 85, 107, 0.16);
  color: var(--c-danger);
}
.score-mid {
  background: rgba(240, 163, 42, 0.16);
  color: rgb(var(--ac-brand-400));
}
.score-low {
  background: rgba(34, 197, 94, 0.16);
  color: var(--c-success);
}

.rating-badge {
  padding: 1px 8px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 600;
}
.rate-bull {
  background: rgba(240, 85, 107, 0.14);
  color: var(--c-danger);
}
.rate-neutral {
  background: rgba(240, 163, 42, 0.14);
  color: rgb(var(--ac-brand-400));
}
.rate-caution {
  background: rgba(56, 189, 248, 0.14);
  color: rgb(var(--ac-sky-300));
}
.rate-risk {
  background: rgba(34, 197, 94, 0.16);
  color: var(--c-success);
}
.sub-chip {
  font-size: 11px;
  color: var(--c-muted);
}
.followup-chip {
  padding: 1px 6px;
  border-radius: 4px;
  background: var(--c-fill);
  color: var(--c-secondary);
  font-size: 10.5px;
}
.thesis-text {
  margin: 0;
  font-size: 12.5px;
  line-height: 1.5;
  color: var(--c-text);
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
.focus-line {
  font-size: 11px;
  color: var(--c-muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.col-backtest {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 6px;
}
.price-track {
  display: inline-flex;
  align-items: baseline;
  gap: 4px;
  font-size: 11.5px;
  font-variant-numeric: tabular-nums;
}
.price-label {
  font-size: 10.5px;
  color: var(--c-placeholder);
}
.price-num {
  font-family: 'Cascadia Mono', Consolas, ui-monospace, monospace;
  color: var(--c-secondary);
}
.price-num.is-now {
  color: var(--c-strong);
  font-weight: 650;
}
.price-arrow {
  color: var(--c-placeholder);
}

.return-box {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}
.return-label {
  font-size: 11px;
  color: var(--c-muted);
}
.return-pill {
  padding: 2px 9px;
  border-radius: 6px;
  font-family: 'Cascadia Mono', Consolas, ui-monospace, monospace;
  font-size: 13px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}
.return-pill.is-up {
  background: rgba(240, 85, 107, 0.16);
  color: var(--c-danger);
}
.return-pill.is-down {
  background: rgba(34, 197, 94, 0.16);
  color: var(--c-success);
}
.return-pill.is-flat {
  background: var(--c-fill);
  color: var(--c-muted);
}

.row-cta {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}
.open-btn {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  padding: 2px 7px;
  border-radius: 5px;
  border: 0;
  background: transparent;
  color: rgb(var(--ac-brand-400));
  font-size: 11.5px;
  font-weight: 550;
  cursor: pointer;
}
.open-btn:hover {
  background: rgba(240, 163, 42, 0.12);
}
.del-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border-radius: 5px;
  border: 1px solid transparent;
  background: transparent;
  color: var(--c-placeholder);
  cursor: pointer;
}
.del-btn:hover:not(:disabled) {
  background: rgba(240, 85, 107, 0.12);
  color: var(--c-danger);
}

.tone-up {
  color: var(--c-danger);
}
.tone-down {
  color: var(--c-success);
}
.tone-flat {
  color: var(--c-muted);
}

@media (max-width: 1080px) {
  .kpi-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .history-row {
    grid-template-columns: 1fr;
    gap: 10px;
  }
  .col-backtest {
    align-items: flex-start;
  }
}
</style>

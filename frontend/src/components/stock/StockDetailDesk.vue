<script setup lang="ts">
/**
 * 页内全宽「个股研究台」：
 * - 吸顶行情头：返回、名称/代码/交易所/板块/行业、核心概念（最多显示 6 枚 + 溢出计数）、
 *   「已持仓」跳转徽章、实时大字报价与 8 项核心盘口条、关注星标/加入持仓/刷新数据。
 * - 降级提示条：部分数据源降级时以轻量提示展示，不阻断页面。
 * - 响应式双栏（左 62% K线 + 历史估值/财务/资金流；右 38% AI 深度研报 + 公告新闻），<1180px 自动堆叠。
 */
import { computed, onMounted, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import {
  ArrowLeft,
  Plus,
  Refresh,
  Star,
  StarFilled,
  Wallet,
  WarningFilled,
} from '@element-plus/icons-vue'

import { loadStockDeepProfile, setWatch } from '@/api/stockMarket'
import { openWorkbenchView } from '@/api/workbench'
import StockAIPanel from '@/components/stock/StockAIPanel.vue'
import StockKLinePanel from '@/components/stock/StockKLinePanel.vue'
import StockValuationPanel from '@/components/stock/StockValuationPanel.vue'
import {
  formatAmount,
  formatMoney,
  formatSignedPct,
} from '@/utils/stock-market'
import {
  STOCK_BOARDS,
  STOCK_EXCHANGES,
  type KLinePeriod,
  type StockDeepProfile,
} from '@/types/stockMarket'

const props = defineProps<{
  code: string
  initialAnalysisId?: number
  initialRightTab?: 'ai' | 'news'
}>()

const emit = defineEmits<{
  back: []
  openStock: [code: string]
  addToHolding: [code: string]
  watchChanged: [code: string, watched: boolean]
}>()

const period = ref<KLinePeriod>('day')
const profile = ref<StockDeepProfile | null>(null)
const initialLoading = ref(false)
const klineLoading = ref(false)
const refreshing = ref(false)
const watchBusy = ref(false)
const error = ref('')

let loadSeq = 0

const exchangeLabel = computed(() => {
  const key = profile.value?.quote.exchange
  if (!key) return ''
  return STOCK_EXCHANGES.find((e) => e.key === key)?.name ?? key.toUpperCase()
})

const boardLabel = computed(() => {
  const key = profile.value?.quote.board
  if (!key) return ''
  return STOCK_BOARDS.find((b) => b.key === key)?.name ?? key
})

const visibleConcepts = computed(() => (profile.value?.concepts ?? []).slice(0, 6))
const overflowConcepts = computed(() => (profile.value?.concepts ?? []).slice(6))

const priceToneClass = computed(() => {
  const pct = profile.value?.quote.changePct ?? 0
  if (pct > 0) return 'tone-up'
  if (pct < 0) return 'tone-down'
  return 'tone-flat'
})

function relativeTone(value: number, prevClose: number): string {
  if (!(value > 0) || !(prevClose > 0)) return ''
  if (value > prevClose) return 'tone-up'
  if (value < prevClose) return 'tone-down'
  return ''
}

interface QuoteMetric {
  key: string
  label: string
  value: string
  tone?: string
}

const quoteMetrics = computed<QuoteMetric[]>(() => {
  const q = profile.value?.quote
  if (!q) return []
  const prev = q.prevClose
  return [
    { key: 'open', label: '今开', value: q.open > 0 ? formatMoney(q.open) : '—', tone: relativeTone(q.open, prev) },
    { key: 'high', label: '最高', value: q.high > 0 ? formatMoney(q.high) : '—', tone: relativeTone(q.high, prev) },
    { key: 'low', label: '最低', value: q.low > 0 ? formatMoney(q.low) : '—', tone: relativeTone(q.low, prev) },
    { key: 'amount', label: '成交额', value: q.amount > 0 ? formatAmount(q.amount) : '—' },
    { key: 'turnover', label: '换手率', value: q.turnover > 0 ? `${q.turnover.toFixed(2)}%` : '—' },
    { key: 'volRatio', label: '量比', value: q.volumeRatio > 0 ? q.volumeRatio.toFixed(2) : '—' },
    { key: 'mcap', label: '总市值', value: q.marketCap > 0 ? formatAmount(q.marketCap) : '—' },
    { key: 'fcap', label: '流通市值', value: q.floatCap > 0 ? formatAmount(q.floatCap) : '—' },
  ]
})

function formatChangeSigned(v: number): string {
  if (!Number.isFinite(v)) return '—'
  return `${v > 0 ? '+' : ''}${v.toFixed(2)}`
}

function normalizeProfile(raw: StockDeepProfile): StockDeepProfile {
  return {
    ...raw,
    concepts: Array.isArray(raw.concepts) ? raw.concepts : [],
    kline: Array.isArray(raw.kline) ? raw.kline : [],
    financials: Array.isArray(raw.financials) ? raw.financials : [],
    capitalFlow: Array.isArray(raw.capitalFlow) ? raw.capitalFlow : [],
    notices: Array.isArray(raw.notices) ? raw.notices : [],
    news: Array.isArray(raw.news) ? raw.news : [],
    warnings: Array.isArray(raw.warnings) ? raw.warnings : [],
    valuation: {
      ...raw.valuation,
      history: Array.isArray(raw.valuation?.history) ? raw.valuation.history : [],
    },
  }
}

async function fetchProfile(targetPeriod: KLinePeriod, force: boolean, kind: 'initial' | 'kline' | 'refresh'): Promise<void> {
  const code = props.code.trim()
  if (!code) return
  const seq = ++loadSeq
  error.value = ''
  if (kind === 'initial') initialLoading.value = true
  else if (kind === 'kline') klineLoading.value = true
  else refreshing.value = true

  try {
    const res = await loadStockDeepProfile(code, targetPeriod, force)
    if (seq !== loadSeq) return
    profile.value = normalizeProfile(res)
    period.value = targetPeriod
  } catch (err) {
    if (seq !== loadSeq) return
    error.value = err instanceof Error ? err.message : String(err)
  } finally {
    if (seq === loadSeq) {
      initialLoading.value = false
      klineLoading.value = false
      refreshing.value = false
    }
  }
}

function onPeriodChange(nextPeriod: KLinePeriod): void {
  void fetchProfile(nextPeriod, false, 'kline')
}

function handleRefresh(): void {
  void fetchProfile(period.value, true, 'refresh')
}

async function handleToggleWatch(): Promise<void> {
  const p = profile.value
  if (!p || watchBusy.value) return
  const next = !p.watched
  watchBusy.value = true
  try {
    await setWatch(p.code, next)
    p.watched = next
    emit('watchChanged', p.code, next)
    ElMessage.success(next ? `已关注「${p.name}」` : `已取消关注「${p.name}」`)
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : String(err))
  } finally {
    watchBusy.value = false
  }
}

function jumpToHolding(): void {
  const opened = openWorkbenchView('invest-ledger')
  if (!opened) {
    ElMessage.warning('未找到「投资管理」入口，请确认投资模块已启用')
  }
}

watch(
  () => props.code,
  (nextCode, prevCode) => {
    if (!nextCode || nextCode === prevCode) return
    profile.value = null
    period.value = 'day'
    void fetchProfile('day', false, 'initial')
  },
)

onMounted(() => {
  void fetchProfile(period.value, false, 'initial')
})
</script>

<template>
  <div class="stock-desk">
    <!-- 吸顶外层容器：贴顶铺设实色背景并包住圆角与顶部留白，防止滚动正文从吸顶条上方穿透 -->
    <div class="desk-sticky-wrap">
      <header class="desk-sticky-bar">
      <div class="desk-top-row">
        <div class="identity-cluster">
          <button type="button" class="back-btn" @click="emit('back')">
            <el-icon :size="14"><ArrowLeft /></el-icon>
            <span>返回</span>
          </button>

          <div class="title-block">
            <div class="name-line">
              <h2 class="stock-title">{{ profile?.name || code }}</h2>
              <span class="stock-code">{{ profile?.code || code }}</span>
              <span v-if="exchangeLabel" class="meta-badge">{{ exchangeLabel }}</span>
              <span v-if="boardLabel" class="meta-badge">{{ boardLabel }}</span>
              <span v-if="profile?.quote.industry" class="meta-badge is-industry">
                {{ profile.quote.industry }}
              </span>
              <el-tooltip
                v-if="profile?.inPortfolio"
                content="点击跳转至「投资管理」查看该股持仓"
                placement="bottom"
                :show-after="200"
              >
                <button type="button" class="holding-badge" @click="jumpToHolding">
                  <el-icon :size="12"><Wallet /></el-icon>
                  <span>已持仓</span>
                </button>
              </el-tooltip>
            </div>

            <div v-if="visibleConcepts.length" class="concept-row">
              <span v-for="tag in visibleConcepts" :key="tag" class="concept-chip">
                {{ tag }}
              </span>
              <el-popover
                v-if="overflowConcepts.length"
                placement="bottom-start"
                :width="280"
                trigger="hover"
              >
                <template #reference>
                  <span class="concept-chip is-overflow">+{{ overflowConcepts.length }}</span>
                </template>
                <div class="overflow-concepts">
                  <span v-for="tag in overflowConcepts" :key="tag" class="concept-chip">
                    {{ tag }}
                  </span>
                </div>
              </el-popover>
            </div>
          </div>
        </div>

        <div class="price-and-actions">
          <div v-if="profile" class="price-block">
            <strong class="live-price" :class="priceToneClass">
              {{ profile.quote.price > 0 ? formatMoney(profile.quote.price) : '—' }}
            </strong>
            <div class="price-delta" :class="priceToneClass">
              <span>{{ formatChangeSigned(profile.quote.change) }}</span>
              <span>{{ formatSignedPct(profile.quote.changePct) }}</span>
            </div>
            <span v-if="profile.quote.updatedAt" class="price-time">
              {{ profile.quote.updatedAt }}
            </span>
          </div>

          <div class="desk-actions">
            <el-tooltip :content="profile?.watched ? '取消关注' : '加入关注'" placement="bottom" :show-after="200">
              <el-button
                size="small"
                :type="profile?.watched ? 'warning' : 'default'"
                :plain="!profile?.watched"
                :icon="profile?.watched ? StarFilled : Star"
                :loading="watchBusy"
                :disabled="!profile"
                @click="handleToggleWatch"
              >
                {{ profile?.watched ? '已关注' : '关注' }}
              </el-button>
            </el-tooltip>
            <el-button
              size="small"
              type="primary"
              plain
              :icon="Plus"
              :disabled="!profile"
              @click="emit('addToHolding', profile?.code || code)"
            >
              加入持仓
            </el-button>
            <el-button
              size="small"
              :icon="Refresh"
              :loading="refreshing"
              @click="handleRefresh"
            >
              刷新数据
            </el-button>
          </div>
        </div>
      </div>

      <!-- 盘口关键读数条 -->
      <div v-if="quoteMetrics.length" class="quote-strip">
        <div v-for="m in quoteMetrics" :key="m.key" class="quote-cell">
          <span class="quote-label">{{ m.label }}</span>
          <strong class="quote-val" :class="m.tone">{{ m.value }}</strong>
        </div>
      </div>
      </header>
    </div>

    <!-- 降级数据源轻提示条 -->
    <div v-if="profile?.warnings?.length" class="warn-strip" role="status">
      <el-icon :size="14" class="warn-icon"><WarningFilled /></el-icon>
      <div class="warn-texts">
        <span v-for="(w, i) in profile.warnings" :key="i" class="warn-item">{{ w }}</span>
      </div>
    </div>

    <!-- 错误提示 -->
    <el-alert v-if="error" type="error" :closable="false" show-icon>
      <template #default>
        <div class="err-row">
          <span>加载个股研究数据失败：{{ error }}</span>
          <el-button size="small" link type="primary" @click="handleRefresh">重试</el-button>
        </div>
      </template>
    </el-alert>

    <!-- 首次加载骨架 -->
    <div v-if="initialLoading && !profile" class="desk-skeleton wb-card">
      <el-skeleton :rows="8" animated />
    </div>

    <!-- 响应式 62% / 38% 双栏投研台 -->
    <div v-else-if="profile" class="desk-grid">
      <div class="desk-main">
        <StockKLinePanel
          :period="period"
          :kline="profile.kline"
          :technical="profile.technical"
          :loading="klineLoading"
          @period-change="onPeriodChange"
        />

        <StockValuationPanel
          :quote="profile.quote"
          :technical="profile.technical"
          :valuation="profile.valuation"
          :financials="profile.financials"
          :capital-flow="profile.capitalFlow"
        />
      </div>

      <div class="desk-side">
        <StockAIPanel
          :code="profile.code"
          :stock-name="profile.name"
          :current-price="profile.quote.price"
          :notices="profile.notices"
          :news="profile.news"
          :initial-analysis-id="initialAnalysisId"
          :initial-right-tab="initialRightTab"
        />
      </div>
    </div>
  </div>
</template>

<style scoped>
.stock-desk {
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-width: 0;
  width: 100%;
  max-width: 1640px;
  margin: 0 auto;
}

/* 吸顶遮罩外壳：紧贴滚动区顶部 top:0，用实色 --c-bg 填充顶部留白并遮住圆角背后缝隙 */
.desk-sticky-wrap {
  position: sticky;
  top: 0;
  z-index: 20;
  padding-top: 16px;
  padding-bottom: 2px;
  background: var(--c-bg);
}

.desk-sticky-bar {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 12px 14px;
  border-radius: 12px;
  border: 1px solid var(--c-border);
  background: var(--c-surface-2);
  box-shadow: var(--c-shadow-card);
}

.desk-top-row {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px 16px;
}

.identity-cluster {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  min-width: 0;
  flex: 1 1 360px;
}

.back-btn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  flex-shrink: 0;
  height: 30px;
  padding: 0 10px;
  border-radius: 7px;
  border: 1px solid var(--c-border);
  background: var(--c-surface);
  color: var(--c-secondary);
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
  transition: border-color 140ms ease, color 140ms ease, background-color 140ms ease;
}

.back-btn:hover {
  border-color: var(--c-border-strong);
  background: var(--c-hover);
  color: var(--c-strong);
}

.title-block {
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-width: 0;
}

.name-line {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px 7px;
}

.stock-title {
  margin: 0;
  font-size: 18px;
  font-weight: 700;
  line-height: 1.25;
  color: var(--c-strong);
  letter-spacing: -0.015em;
}

.stock-code {
  font-family: ui-monospace, SFMono-Regular, Consolas, monospace;
  font-size: 13px;
  font-weight: 600;
  color: var(--c-muted);
  font-variant-numeric: tabular-nums;
}

.meta-badge {
  padding: 1px 7px;
  border-radius: 5px;
  background: var(--c-fill);
  color: var(--c-secondary);
  font-size: 11px;
  line-height: 1.5;
}

.meta-badge.is-industry {
  background: rgb(var(--ac-brand-500) / 0.12);
  color: rgb(var(--ac-brand-400));
  font-weight: 500;
}

.holding-badge {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 1px 8px;
  border-radius: 9999px;
  border: 1px solid rgb(var(--ac-emerald-500) / 0.4);
  background: rgb(var(--ac-emerald-500) / 0.12);
  color: var(--c-success);
  font-size: 11px;
  font-weight: 600;
  cursor: pointer;
  transition: background-color 140ms ease, border-color 140ms ease;
}

.holding-badge:hover {
  background: rgb(var(--ac-emerald-500) / 0.2);
  border-color: rgb(var(--ac-emerald-500) / 0.6);
}

.concept-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 5px;
}

.concept-chip {
  padding: 1px 7px;
  border-radius: 9999px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface);
  color: var(--c-muted);
  font-size: 10.5px;
  line-height: 1.5;
}

.concept-chip.is-overflow {
  border-color: var(--c-border);
  background: var(--c-fill);
  color: var(--c-strong);
  font-weight: 600;
  cursor: pointer;
}

.overflow-concepts {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
}

.price-and-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: flex-end;
  gap: 12px 16px;
}

.price-block {
  display: flex;
  align-items: baseline;
  gap: 8px;
  font-variant-numeric: tabular-nums;
}

.live-price {
  font-size: 26px;
  font-weight: 750;
  line-height: 1;
  letter-spacing: -0.025em;
}

.price-delta {
  display: flex;
  align-items: baseline;
  gap: 6px;
  font-size: 13px;
  font-weight: 650;
}

.price-time {
  font-size: 10.5px;
  color: var(--c-placeholder);
  font-family: ui-monospace, SFMono-Regular, Consolas, monospace;
}

.desk-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}

/* 8 项核心盘口条 */
.quote-strip {
  display: grid;
  grid-template-columns: repeat(8, minmax(0, 1fr));
  gap: 6px;
  padding-top: 9px;
  border-top: 1px solid var(--c-border-soft);
}

.quote-cell {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 5px 8px;
  border-radius: 7px;
  background: var(--c-surface);
  border: 1px solid var(--c-border-soft);
}

.quote-label {
  font-size: 10.5px;
  color: var(--c-muted);
}

.quote-val {
  font-size: 12.5px;
  font-weight: 650;
  color: var(--c-strong);
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

/* 降级提示条 */
.warn-strip {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  padding: 7px 12px;
  border-radius: 9px;
  border: 1px solid rgb(var(--ac-brand-500) / 0.32);
  background: rgb(var(--ac-brand-500) / 0.08);
  font-size: 11.5px;
  color: var(--c-secondary);
}

.warn-icon {
  flex-shrink: 0;
  margin-top: 2px;
  color: rgb(var(--ac-brand-400));
}

.warn-texts {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 14px;
  line-height: 1.45;
}

.warn-item {
  color: var(--c-text);
}

.err-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.desk-skeleton {
  padding: 20px;
}

/* 62% / 38% 响应式双栏工作台 */
.desk-grid {
  display: grid;
  grid-template-columns: minmax(0, 62fr) minmax(0, 38fr);
  gap: 14px;
  align-items: start;
}

.desk-main {
  display: flex;
  flex-direction: column;
  gap: 14px;
  min-width: 0;
}

.desk-side {
  min-width: 0;
}

/* A 股语义色 */
.tone-up {
  color: var(--c-danger);
}

.tone-down {
  color: var(--c-success);
}

.tone-flat {
  color: var(--c-strong);
}

@media (max-width: 1180px) {
  .desk-grid {
    grid-template-columns: minmax(0, 1fr);
  }

  .quote-strip {
    grid-template-columns: repeat(4, minmax(0, 1fr));
  }
}

@media (max-width: 680px) {
  .quote-strip {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>

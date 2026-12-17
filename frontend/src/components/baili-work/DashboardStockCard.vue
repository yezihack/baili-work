<script setup lang="ts">
/**
 * 仪表盘「股市晴雨表」紧凑速览卡片。
 *
 * 与 GetDashboard 的 10 秒轮询解耦：进页读取一次（命中后端缓存），
 * 展示三大核心指数、市场情绪温度、涨跌分布条、今日领涨板块 Top 3 与子视图快捷入口。
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { ArrowRight, Refresh } from '@element-plus/icons-vue'

import { loadMarketBarometer } from '@/api/stockMarket'
import { openWorkbenchView } from '@/api/workbench'
import { useInvestHandoffStore } from '@/stores/investHandoff'
import type { IndexQuote, MarketBarometer, SectorItem, StockTabKey } from '@/types/stockMarket'
import {
  changeTone,
  formatAmount,
  formatMoney,
  formatSignedPct,
  pickCoreIndices,
  sentimentMeta,
} from '@/utils/stock-market'

const handoff = useInvestHandoffStore()

const barometer = ref<MarketBarometer | null>(null)
const loading = ref(false)
const error = ref('')

let disposed = false
let inFlight = false

const coreIndices = computed<IndexQuote[]>(() =>
  pickCoreIndices(barometer.value?.indices, 3),
)

const sentiment = computed(() => {
  const s = barometer.value?.sentiment
  if (!s) return null
  const meta = sentimentMeta(s.score)
  return {
    score: Math.round(s.score),
    level: s.level || meta.level,
    color: meta.color,
    bg: meta.bg,
  }
})

const breadthBar = computed(() => {
  const b = barometer.value?.breadth
  if (!b) return null
  const total = Math.max(1, b.upCount + b.flatCount + b.downCount)
  return {
    upCount: b.upCount,
    flatCount: b.flatCount,
    downCount: b.downCount,
    upPct: (b.upCount / total) * 100,
    flatPct: (b.flatCount / total) * 100,
    downPct: (b.downCount / total) * 100,
    totalAmount: b.totalAmount,
    ztCount: b.ztCount,
    dtCount: b.dtCount,
  }
})

const topSectors = computed<SectorItem[]>(() =>
  (barometer.value?.leadIndustries ?? []).slice(0, 3),
)

async function load(forceRefresh = false): Promise<void> {
  if (inFlight || disposed) return
  inFlight = true
  loading.value = true
  try {
    const res = await loadMarketBarometer(forceRefresh)
    if (disposed) return
    barometer.value = res
    error.value = ''
  } catch (err) {
    if (disposed) return
    error.value = err instanceof Error ? err.message : String(err)
  } finally {
    loading.value = false
    inFlight = false
  }
}

function goTab(tab: StockTabKey): void {
  handoff.requestOpenTab(tab)
  openWorkbenchView('invest-market')
}

function goStock(code: string): void {
  if (!code) {
    goTab('sectors')
    return
  }
  handoff.requestOpenStock(code)
  openWorkbenchView('invest-market')
}

onMounted(() => {
  void load(false)
})

onBeforeUnmount(() => {
  disposed = true
})
</script>

<template>
  <section class="dash-card rise" style="--i: 4">
    <header class="dash-head">
      <div class="flex min-w-0 items-center gap-2">
        <span class="dash-mark">股</span>
        <span class="wb-eyebrow">A-Share · 股市晴雨表</span>
        <span
          v-if="sentiment"
          class="sentiment-pill"
          :style="{ color: sentiment.color, backgroundColor: sentiment.bg }"
        >
          {{ sentiment.score }} · {{ sentiment.level }}
        </span>
        <span v-if="barometer" class="session-chip" :class="barometer.isTradingSession ? 'is-live' : ''">
          {{ barometer.isTradingSession ? '交易中' : '已休市' }}
        </span>
      </div>
      <div class="flex shrink-0 items-center gap-2">
        <button
          type="button"
          class="dash-icon-btn"
          title="刷新股市晴雨表"
          aria-label="刷新股市晴雨表"
          :disabled="loading"
          @click="load(true)"
        >
          <el-icon :size="12" :class="loading ? 'is-loading' : ''"><Refresh /></el-icon>
        </button>
        <button type="button" class="dash-link" @click="goTab('barometer')">
          <span>投研工作台</span>
          <el-icon :size="12"><ArrowRight /></el-icon>
        </button>
      </div>
    </header>

    <p v-if="error && !barometer" class="mt-2 text-[11.5px] text-c-warning">{{ error }}</p>

    <div v-if="loading && !barometer" class="mt-2.5 text-xs text-c-placeholder">
      正在加载股市晴雨表…
    </div>
    <div v-else-if="!barometer" class="mt-2.5 text-xs text-c-placeholder">
      暂无行情快照，点击右上角刷新重试
    </div>

    <template v-else>
      <!-- 核心三指数 -->
      <div class="mt-2.5 grid grid-cols-3 gap-2">
        <button
          v-for="idx in coreIndices"
          :key="idx.code"
          type="button"
          class="idx-tile"
          @click="goTab('barometer')"
        >
          <div class="flex items-center justify-between gap-1">
            <span class="truncate text-[11px] text-c-muted">{{ idx.name }}</span>
            <span class="idx-pct" :data-tone="changeTone(idx.changePct)">
              {{ formatSignedPct(idx.changePct) }}
            </span>
          </div>
          <div class="mt-1 font-mono text-[15px] font-semibold leading-tight tabular-nums text-c-strong">
            {{ formatMoney(idx.price, 2) }}
          </div>
        </button>
      </div>

      <!-- 涨跌分布条 -->
      <div v-if="breadthBar" class="mt-2.5">
        <div class="flex flex-wrap items-center justify-between gap-2 text-[11px]">
          <div class="flex items-center gap-2 font-mono tabular-nums">
            <span class="text-up">涨 {{ breadthBar.upCount }}</span>
            <span class="text-c-placeholder">平 {{ breadthBar.flatCount }}</span>
            <span class="text-down">跌 {{ breadthBar.downCount }}</span>
          </div>
          <div class="flex items-center gap-2 text-[10.5px] text-c-muted font-mono tabular-nums">
            <span>涨停 {{ breadthBar.ztCount }} / 跌停 {{ breadthBar.dtCount }}</span>
            <span v-if="breadthBar.totalAmount > 0">两市 {{ formatAmount(breadthBar.totalAmount) }}</span>
          </div>
        </div>
        <div class="breadth-track mt-1.5" role="img" :aria-label="`上涨 ${breadthBar.upCount} 家，下跌 ${breadthBar.downCount} 家`">
          <span class="breadth-up" :style="{ width: `${breadthBar.upPct}%` }" />
          <span class="breadth-flat" :style="{ width: `${breadthBar.flatPct}%` }" />
          <span class="breadth-down" :style="{ width: `${breadthBar.downPct}%` }" />
        </div>
      </div>

      <!-- 今日领涨板块 Top 3 -->
      <div v-if="topSectors.length" class="mt-2.5 flex flex-wrap items-center gap-1.5">
        <span class="text-[10.5px] text-c-placeholder">领涨板块</span>
        <button
          v-for="sec in topSectors"
          :key="sec.code || sec.name"
          type="button"
          class="sector-chip"
          :title="sec.leadName ? `领涨股：${sec.leadName} (${formatSignedPct(sec.leadChangePct)})` : sec.name"
          @click="sec.leadCode ? goStock(sec.leadCode) : goTab('sectors')"
        >
          <span class="font-medium text-c-text">{{ sec.name }}</span>
          <span class="font-mono tabular-nums" :data-tone="changeTone(sec.changePct)">
            {{ formatSignedPct(sec.changePct) }}
          </span>
          <span v-if="sec.leadName" class="text-[10px] text-c-muted">· {{ sec.leadName }}</span>
        </button>
      </div>
    </template>

    <footer class="mt-3 flex flex-wrap items-center justify-between gap-2 border-t border-c-border-soft pt-2.5 text-[11px]">
      <div class="flex flex-wrap items-center gap-1.5">
        <button type="button" class="quick-pill" @click="goTab('barometer')">晴雨表</button>
        <button type="button" class="quick-pill" @click="goTab('sectors')">板块轮动</button>
        <button type="button" class="quick-pill" @click="goTab('news')">7×24 快讯</button>
        <button type="button" class="quick-pill" @click="goTab('ai-history')">AI 投研</button>
      </div>
      <span class="text-[10.5px] text-c-placeholder">
        {{ barometer?.sources?.includes('preview') ? '预览样例数据' : '多源实时行情' }}
      </span>
    </footer>
  </section>
</template>

<style scoped>
.dash-card {
  min-width: 0;
  border: 1px solid var(--c-border-soft);
  border-radius: 12px;
  background: var(--c-surface);
  padding: 12px 14px 13px;
}

.dash-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.dash-mark {
  display: inline-flex;
  width: 20px;
  height: 20px;
  align-items: center;
  justify-content: center;
  border-radius: 6px;
  background: var(--c-fill);
  color: var(--c-strong);
  font-size: 11px;
  line-height: 1;
}

.sentiment-pill {
  border-radius: 9999px;
  padding: 1px 7px;
  font-family: ui-monospace, monospace;
  font-size: 10.5px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}

.session-chip {
  border-radius: 4px;
  background: var(--c-fill);
  padding: 1px 5px;
  font-size: 10px;
  color: var(--c-muted);
}

.session-chip.is-live {
  background: rgba(34, 197, 94, 0.14);
  color: var(--c-success);
}

.dash-icon-btn {
  display: inline-flex;
  height: 22px;
  width: 22px;
  align-items: center;
  justify-content: center;
  border-radius: 6px;
  color: var(--c-muted);
  transition: background-color 140ms ease, color 140ms ease;
}

.dash-icon-btn:hover:not(:disabled) {
  background: var(--c-fill);
  color: var(--c-strong);
}

.dash-link {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  border-radius: 6px;
  padding: 2px 6px;
  color: var(--c-muted);
  font-size: 11px;
  transition: background-color 140ms ease, color 140ms ease;
}

.dash-link:hover {
  background: var(--c-fill);
  color: var(--c-strong);
}

.idx-tile {
  min-width: 0;
  border: 1px solid var(--c-border-soft);
  border-radius: 8px;
  background: var(--c-surface-2);
  padding: 7px 9px;
  text-align: left;
  transition: border-color 140ms ease, background-color 140ms ease;
}

.idx-tile:hover {
  border-color: var(--c-border-strong);
  background: var(--c-fill-faint);
}

.idx-pct {
  flex-shrink: 0;
  font-family: ui-monospace, monospace;
  font-size: 11px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}

[data-tone='up'],
.text-up {
  color: var(--c-danger);
}

[data-tone='down'],
.text-down {
  color: var(--c-success);
}

[data-tone='flat'] {
  color: var(--c-muted);
}

.breadth-track {
  display: flex;
  height: 5px;
  width: 100%;
  overflow: hidden;
  border-radius: 9999px;
  background: var(--c-fill);
  gap: 1px;
}

.breadth-up {
  background: var(--c-danger);
  transition: width 240ms ease;
}

.breadth-flat {
  background: var(--c-placeholder);
  opacity: 0.45;
  transition: width 240ms ease;
}

.breadth-down {
  background: var(--c-success);
  transition: width 240ms ease;
}

.sector-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  border: 1px solid var(--c-border-soft);
  border-radius: 6px;
  background: var(--c-surface-2);
  padding: 2px 7px;
  font-size: 11px;
  transition: border-color 140ms ease, background-color 140ms ease;
}

.sector-chip:hover {
  border-color: var(--c-border-strong);
  background: var(--c-fill-faint);
}

.quick-pill {
  border: 1px solid var(--c-border-soft);
  border-radius: 9999px;
  background: var(--c-surface-2);
  padding: 2px 9px;
  color: var(--c-secondary);
  transition: border-color 140ms ease, color 140ms ease;
}

.quick-pill:hover {
  border-color: var(--c-border-strong);
  color: rgb(var(--ac-brand-300));
}
</style>

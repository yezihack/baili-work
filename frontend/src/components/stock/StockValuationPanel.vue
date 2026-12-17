<script setup lang="ts">
/**
 * 个股历史水平、估值锚、核心财务体检与主力资金流面板：
 * 1. 历史水平标尺组：52 周股价位置 + PE(TTM)/PB(MRQ) 1Y/3Y/5Y 分位与同行业中位数对比 + 可展开历史估值曲线
 * 2. 区间收益对比：近 1M / 3M / 6M / 1Y 涨跌幅 vs 同期沪深 300 超额收益
 * 3. 核心财务体检：最新报告期 8 项 KPI + 近 8 期营收/归母净利与同比增速组合柱线图
 * 4. 近 20 日主力资金流向：红流入绿流出正负柱状图 + 5日/20日累计净流入汇总
 */
import { computed, ref } from 'vue'
import type { EChartsCoreOption } from 'echarts/core'
import { ArrowDown, ArrowUp, DataLine } from '@element-plus/icons-vue'

import EChart from '@/components/baili-work/EChart.vue'
import { useChartColors, withAlpha } from '@/utils/chartColors'
import {
  formatAmount,
  formatMoney,
  formatSignedAmount,
  formatSignedPct,
  valuationZone,
} from '@/utils/stock-market'
import type {
  CapitalFlowDay,
  FinancialPeriod,
  StockRealtimeQuote,
  TechnicalSnapshot,
  ValuationLevel,
  ValuationPoint,
} from '@/types/stockMarket'

const props = defineProps<{
  quote: StockRealtimeQuote
  technical: TechnicalSnapshot
  valuation: ValuationLevel
  financials: FinancialPeriod[]
  capitalFlow: CapitalFlowDay[]
}>()

type ValuationWindow = '1Y' | '3Y' | '5Y'

const colors = useChartColors()
const valWindow = ref<ValuationWindow>('5Y')
const showValChart = ref(false)

const VAL_WINDOWS: ReadonlyArray<{ key: ValuationWindow; label: string }> = [
  { key: '1Y', label: '近1年' },
  { key: '3Y', label: '近3年' },
  { key: '5Y', label: '近5年' },
]

// 双轴图表共用顶栏布局常量：图例居中顶部、grid.top 留足双行高度，防止图例与右侧 yAxis.name 重叠。
const DUAL_AXIS_GRID_TOP = 44
const DUAL_AXIS_Y_NAME_GAP = 10

function formatBetaValue(raw: unknown): string {
  // 股票相对大盘的 Beta 可为负值（如弱相关/逆势防御标的），切勿用 beta > 0 过滤。
  const n = Number(raw)
  return Number.isFinite(n) && n !== 0 ? n.toFixed(2) : '—'
}

const formattedBeta = computed(() => formatBetaValue(props.technical?.beta))

function clampPct(v: number): number {
  if (!Number.isFinite(v)) return 0
  return Math.max(0, Math.min(100, v))
}

function pinLeft(v: number): string {
  const c = Math.max(1.5, Math.min(98.5, clampPct(v)))
  return `${c.toFixed(1)}%`
}

function escapeHtml(text: string): string {
  return String(text ?? '')
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
}

const safeFinancials = computed<FinancialPeriod[]>(() => (Array.isArray(props.financials) ? props.financials : []))
const safeCapitalFlow = computed<CapitalFlowDay[]>(() => (Array.isArray(props.capitalFlow) ? props.capitalFlow : []))
const safeValHistory = computed<ValuationPoint[]>(() => (Array.isArray(props.valuation?.history) ? props.valuation.history : []))

function toneClass(v: number): string {
  if (!Number.isFinite(v) || v === 0) return 'val-flat'
  return v > 0 ? 'val-up' : 'val-down'
}

// ---------------------------------------------------------------------------
// 52 周股价位置标尺
// ---------------------------------------------------------------------------

const high52w = computed(() => props.technical.high52w || props.quote.high52w || 0)
const low52w = computed(() => props.technical.low52w || props.quote.low52w || 0)
const has52w = computed(() => high52w.value > 0 && low52w.value > 0 && high52w.value >= low52w.value)

const pct52w = computed(() => {
  if (Number.isFinite(props.technical.price52wPct) && props.technical.price52wPct >= 0) {
    return clampPct(props.technical.price52wPct)
  }
  if (!has52w.value || high52w.value === low52w.value) return 50
  return clampPct(((props.quote.price - low52w.value) / (high52w.value - low52w.value)) * 100)
})

const distToHigh52w = computed(() => {
  if (!high52w.value || !props.quote.price) return null
  return ((props.quote.price - high52w.value) / high52w.value) * 100
})

const distToLow52w = computed(() => {
  if (!low52w.value || !props.quote.price) return null
  return ((props.quote.price - low52w.value) / low52w.value) * 100
})

// ---------------------------------------------------------------------------
// PE(TTM) / PB(MRQ) 历史分位与行业对比
// ---------------------------------------------------------------------------

const activePePct = computed(() => {
  const v = props.valuation
  if (valWindow.value === '1Y') return v.pePct1Y
  if (valWindow.value === '3Y') return v.pePct3Y
  return v.pePct5Y
})

const activePbPct = computed(() => {
  const v = props.valuation
  if (valWindow.value === '1Y') return v.pbPct1Y
  if (valWindow.value === '3Y') return v.pbPct3Y
  return v.pbPct5Y
})

const peZone = computed(() => valuationZone(activePePct.value))
const pbZone = computed(() => valuationZone(activePbPct.value))

interface IndustryCompare {
  text: string
  tone: 'discount' | 'premium' | 'neutral'
}

function compareIndustry(current: number, median: number): IndustryCompare | null {
  if (!(current > 0) || !(median > 0)) return null
  const diffPct = ((current - median) / median) * 100
  if (Math.abs(diffPct) < 2) {
    return { text: `同行业中位 ${median.toFixed(1)} · 基本持平`, tone: 'neutral' }
  }
  if (diffPct < 0) {
    return { text: `行业中位 ${median.toFixed(1)} · 低于 ${Math.abs(diffPct).toFixed(0)}%`, tone: 'discount' }
  }
  return { text: `行业中位 ${median.toFixed(1)} · 高于 ${diffPct.toFixed(0)}%`, tone: 'premium' }
}

const peIndustryCompare = computed(() =>
  compareIndustry(props.valuation.peTtm, props.valuation.industryPeMedian),
)
const pbIndustryCompare = computed(() =>
  compareIndustry(props.valuation.pbMrq, props.valuation.industryPbMedian),
)

/** 按所选 1Y/3Y/5Y 截取历史估值走势曲线点位。 */
const filteredValHistory = computed<ValuationPoint[]>(() => {
  const list = safeValHistory.value
  if (!list.length) return []
  const years = valWindow.value === '1Y' ? 1 : valWindow.value === '3Y' ? 3 : 5
  const latestDate = list[list.length - 1]?.date
  if (!latestDate) return list
  const endMs = Date.parse(latestDate)
  if (!Number.isFinite(endMs)) return list
  const cutoffMs = endMs - years * 366 * 86400 * 1000
  const sliced = list.filter((p) => {
    const t = Date.parse(p.date)
    return Number.isFinite(t) ? t >= cutoffMs : true
  })
  return sliced.length >= 2 ? sliced : list
})

const valCurveOption = computed<EChartsCoreOption | null>(() => {
  const list = filteredValHistory.value
  if (list.length < 2) return null
  const c = colors.value
  const dates = list.map((p) => p.date)
  const peData = list.map((p) => (p.pe > 0 ? Number(p.pe.toFixed(2)) : null))
  const pbData = list.map((p) => (p.pb > 0 ? Number(p.pb.toFixed(2)) : null))
  const hasPe = peData.some((v) => v !== null)
  const hasPb = pbData.some((v) => v !== null)
  if (!hasPe && !hasPb) return null

  const series: Record<string, unknown>[] = []
  if (hasPe) {
    series.push({
      name: 'PE(TTM)',
      type: 'line',
      yAxisIndex: 0,
      data: peData,
      smooth: true,
      showSymbol: false,
      connectNulls: true,
      lineStyle: { width: 2, color: c.brand },
      areaStyle: { color: withAlpha(c.brand, 0.1) },
      markLine: props.valuation.peMedian > 0
        ? {
            silent: true,
            symbol: 'none',
            label: { show: true, position: 'insideEndTop', fontSize: 10, color: c.amber, formatter: 'PE中位 {c}' },
            lineStyle: { type: 'dashed', color: withAlpha(c.amber, 0.65), width: 1 },
            data: [{ yAxis: Number(props.valuation.peMedian.toFixed(2)) }],
          }
        : undefined,
    })
  }
  if (hasPb) {
    series.push({
      name: 'PB(MRQ)',
      type: 'line',
      yAxisIndex: hasPe ? 1 : 0,
      data: pbData,
      smooth: true,
      showSymbol: false,
      connectNulls: true,
      lineStyle: { width: 1.8, color: c.sky },
    })
  }

  return {
    animationDuration: 260,
    backgroundColor: 'transparent',
    tooltip: {
      trigger: 'axis',
      ...c.tooltip,
    },
    legend: {
      top: 0,
      left: 'center',
      textStyle: { color: c.label, fontSize: 11 },
      itemWidth: 12,
      itemHeight: 8,
      itemGap: 14,
    },
    grid: { left: 48, right: hasPe && hasPb ? 48 : 16, top: DUAL_AXIS_GRID_TOP, bottom: 24 },
    xAxis: {
      type: 'category',
      data: dates,
      axisLine: { lineStyle: { color: c.axis } },
      axisTick: { show: false },
      axisLabel: { color: c.label, fontSize: 10 },
    },
    yAxis: hasPe && hasPb
      ? [
          {
            type: 'value',
            name: 'PE',
            nameGap: DUAL_AXIS_Y_NAME_GAP,
            scale: true,
            nameTextStyle: { color: c.label, fontSize: 10 },
            axisLabel: { color: c.label, fontSize: 10 },
            splitLine: { lineStyle: { color: c.split } },
          },
          {
            type: 'value',
            name: 'PB',
            nameGap: DUAL_AXIS_Y_NAME_GAP,
            scale: true,
            nameTextStyle: { color: c.label, fontSize: 10 },
            axisLabel: { color: c.label, fontSize: 10 },
            splitLine: { show: false },
          },
        ]
      : [
          {
            type: 'value',
            scale: true,
            axisLabel: { color: c.label, fontSize: 10 },
            splitLine: { lineStyle: { color: c.split } },
          },
        ],
    series,
  } as EChartsCoreOption
})

// ---------------------------------------------------------------------------
// 区间收益水平对比（vs 沪深 300）
// ---------------------------------------------------------------------------

interface ReturnCard {
  key: string
  label: string
  ret: number
  excess: number
  benchmark: number
}

const returnCards = computed<ReturnCard[]>(() => {
  const t = props.technical
  const items: Array<{ key: string; label: string; ret: number; excess: number }> = [
    { key: '1m', label: '近 1 月', ret: t.return1M, excess: t.excess1M },
    { key: '3m', label: '近 3 月', ret: t.return3M, excess: t.excess3M },
    { key: '6m', label: '近 6 月', ret: t.return6M, excess: t.excess6M },
    { key: '1y', label: '近 1 年', ret: t.return1Y, excess: t.excess1Y },
  ]
  return items.map((item) => ({
    ...item,
    benchmark: Number((item.ret - item.excess).toFixed(2)),
  }))
})

// ---------------------------------------------------------------------------
// 核心财务体检（8 KPI + 近 8 期营收/净利组合柱线图）
// ---------------------------------------------------------------------------

const latestFin = computed<FinancialPeriod | null>(() => safeFinancials.value[0] ?? null)

interface FinKpi {
  key: string
  label: string
  value: string
  tone: string
  sub?: string
}

const finKpis = computed<FinKpi[]>(() => {
  const f = latestFin.value
  if (!f) return []
  return [
    {
      key: 'roe',
      label: '加权 ROE',
      value: Number.isFinite(f.roe) && f.roe !== 0 ? `${f.roe.toFixed(2)}%` : '—',
      tone: f.roe >= 15 ? 'val-up' : f.roe < 0 ? 'val-down' : 'val-strong',
      sub: f.roe >= 15 ? '高盈利质量' : undefined,
    },
    {
      key: 'roic',
      label: '投入资本回报 ROIC',
      value: Number.isFinite(f.roic) && f.roic !== 0 ? `${f.roic.toFixed(2)}%` : '—',
      tone: f.roic >= 12 ? 'val-up' : f.roic < 0 ? 'val-down' : 'val-strong',
    },
    {
      key: 'grossMargin',
      label: '销售毛利率',
      value: Number.isFinite(f.grossMargin) && f.grossMargin !== 0 ? `${f.grossMargin.toFixed(2)}%` : '—',
      tone: 'val-strong',
    },
    {
      key: 'netMargin',
      label: '销售净利率',
      value: Number.isFinite(f.netMargin) && f.netMargin !== 0 ? `${f.netMargin.toFixed(2)}%` : '—',
      tone: f.netMargin < 0 ? 'val-down' : 'val-strong',
    },
    {
      key: 'revYoY',
      label: '营收同比',
      value: formatSignedPct(f.revenueYoY),
      tone: toneClass(f.revenueYoY),
      sub: f.revenue > 0 ? `营收 ${formatAmount(f.revenue)}` : undefined,
    },
    {
      key: 'npYoY',
      label: '归母净利同比',
      value: formatSignedPct(f.netProfitYoY),
      tone: toneClass(f.netProfitYoY),
      sub: f.netProfit !== 0 ? `净利 ${formatAmount(f.netProfit)}` : undefined,
    },
    {
      key: 'debtRatio',
      label: '资产负债率',
      value: Number.isFinite(f.debtRatio) && f.debtRatio > 0 ? `${f.debtRatio.toFixed(2)}%` : '—',
      tone: f.debtRatio >= 75 ? 'val-warn' : 'val-strong',
      sub: f.currentRatio > 0 ? `流动比 ${f.currentRatio.toFixed(2)}` : undefined,
    },
    {
      key: 'cashProfitRatio',
      label: '净现比',
      value: Number.isFinite(f.cashProfitRatio) && f.cashProfitRatio !== 0 ? f.cashProfitRatio.toFixed(2) : '—',
      tone: f.cashProfitRatio >= 1 ? 'val-up' : f.cashProfitRatio < 0 ? 'val-down' : 'val-strong',
      sub: f.cashProfitRatio >= 1 ? '现金含金量高' : undefined,
    },
  ]
})

const financialChartOption = computed<EChartsCoreOption | null>(() => {
  const raw = safeFinancials.value
  if (!raw.length) return null
  const ordered = [...raw].slice(0, 8).reverse()
  const c = colors.value
  const labels = ordered.map((p) => p.reportName || p.reportDate)

  return {
    animationDuration: 280,
    backgroundColor: 'transparent',
    tooltip: {
      trigger: 'axis',
      ...c.tooltip,
      formatter: (params: unknown) => {
        const list = Array.isArray(params) ? params : []
        const first = list[0] as { dataIndex?: number } | undefined
        const idx = typeof first?.dataIndex === 'number' ? first.dataIndex : -1
        if (idx < 0 || idx >= ordered.length) return ''
        const p = ordered[idx]
        return [
          `<div style="font-weight:600;margin-bottom:5px;color:${c.strong}">${escapeHtml(p.reportName || p.reportDate)}</div>`,
          `<div style="display:grid;grid-template-columns:auto auto;gap:2px 14px;font-variant-numeric:tabular-nums">`,
          `<span style="color:${c.label}">营业收入</span><span style="text-align:right;font-weight:600">${formatAmount(p.revenue)}</span>`,
          `<span style="color:${c.label}">营收同比</span><span style="text-align:right;color:${p.revenueYoY >= 0 ? c.danger : c.emerald}">${formatSignedPct(p.revenueYoY)}</span>`,
          `<span style="color:${c.label}">归母净利</span><span style="text-align:right;font-weight:600">${formatAmount(p.netProfit)}</span>`,
          `<span style="color:${c.label}">净利同比</span><span style="text-align:right;color:${p.netProfitYoY >= 0 ? c.danger : c.emerald}">${formatSignedPct(p.netProfitYoY)}</span>`,
          `<span style="color:${c.label}">加权 ROE</span><span style="text-align:right">${(Number(p.roe) || 0).toFixed(2)}%</span>`,
          `<span style="color:${c.label}">毛利率</span><span style="text-align:right">${(Number(p.grossMargin) || 0).toFixed(2)}%</span>`,
          `</div>`,
        ].join('')
      },
    },
    legend: {
      top: 0,
      left: 'center',
      textStyle: { color: c.label, fontSize: 11 },
      itemWidth: 10,
      itemHeight: 8,
      itemGap: 14,
    },
    grid: { left: 54, right: 50, top: DUAL_AXIS_GRID_TOP, bottom: 26 },
    xAxis: {
      type: 'category',
      data: labels,
      axisLine: { lineStyle: { color: c.axis } },
      axisTick: { show: false },
      axisLabel: { color: c.label, fontSize: 10 },
    },
    yAxis: [
      {
        type: 'value',
        name: '金额',
        nameGap: DUAL_AXIS_Y_NAME_GAP,
        nameTextStyle: { color: c.label, fontSize: 10 },
        axisLabel: {
          color: c.label,
          fontSize: 10,
          formatter: (val: number) => formatAmount(val, 0),
        },
        splitLine: { lineStyle: { color: c.split } },
      },
      {
        type: 'value',
        name: '同比%',
        nameGap: DUAL_AXIS_Y_NAME_GAP,
        nameTextStyle: { color: c.label, fontSize: 10 },
        axisLabel: { color: c.label, fontSize: 10, formatter: '{value}%' },
        splitLine: { show: false },
      },
    ],
    series: [
      {
        name: '营业收入',
        type: 'bar',
        yAxisIndex: 0,
        barMaxWidth: 16,
        data: ordered.map((p) => p.revenue),
        itemStyle: { color: withAlpha(c.blue, 0.78), borderRadius: [3, 3, 0, 0] },
      },
      {
        name: '归母净利',
        type: 'bar',
        yAxisIndex: 0,
        barMaxWidth: 16,
        data: ordered.map((p) => p.netProfit),
        itemStyle: { color: withAlpha(c.brand, 0.85), borderRadius: [3, 3, 0, 0] },
      },
      {
        name: '营收同比',
        type: 'line',
        yAxisIndex: 1,
        smooth: true,
        symbolSize: 5,
        data: ordered.map((p) => Number(p.revenueYoY.toFixed(2))),
        lineStyle: { width: 1.8, color: c.sky },
        itemStyle: { color: c.sky },
      },
      {
        name: '净利同比',
        type: 'line',
        yAxisIndex: 1,
        smooth: true,
        symbolSize: 5,
        data: ordered.map((p) => Number(p.netProfitYoY.toFixed(2))),
        lineStyle: { width: 1.8, color: c.danger },
        itemStyle: { color: c.danger },
      },
    ],
  } as EChartsCoreOption
})

// ---------------------------------------------------------------------------
// 近 20 日主力资金流向
// ---------------------------------------------------------------------------

const recentFlow = computed<CapitalFlowDay[]>(() => safeCapitalFlow.value.slice(-20))

const flowSummary = computed(() => {
  const list = recentFlow.value
  const last5 = list.slice(-5)
  const sum5 = last5.reduce((acc, d) => acc + (Number(d.mainNet) || 0), 0)
  const sum20 = list.reduce((acc, d) => acc + (Number(d.mainNet) || 0), 0)
  const inflowDays = list.filter((d) => d.mainNet > 0).length
  return { sum5, sum20, inflowDays, totalDays: list.length }
})

const flowChartOption = computed<EChartsCoreOption | null>(() => {
  const list = recentFlow.value
  if (!list.length) return null
  const c = colors.value
  const dates = list.map((d) => (d.date.length >= 10 ? d.date.slice(5) : d.date))

  return {
    animationDuration: 260,
    backgroundColor: 'transparent',
    tooltip: {
      trigger: 'axis',
      axisPointer: { type: 'shadow' },
      ...c.tooltip,
      formatter: (params: unknown) => {
        const arr = Array.isArray(params) ? params : []
        const first = arr[0] as { dataIndex?: number } | undefined
        const idx = typeof first?.dataIndex === 'number' ? first.dataIndex : -1
        if (idx < 0 || idx >= list.length) return ''
        const d = list[idx]
        const netColor = d.mainNet >= 0 ? c.danger : c.emerald
        return [
          `<div style="font-weight:600;margin-bottom:5px;color:${c.strong};font-variant-numeric:tabular-nums">${escapeHtml(d.date)}</div>`,
          `<div style="display:grid;grid-template-columns:auto auto;gap:2px 14px;font-variant-numeric:tabular-nums">`,
          `<span style="color:${c.label}">主力净流入</span><span style="text-align:right;font-weight:600;color:${netColor}">${formatSignedAmount(d.mainNet)}</span>`,
          `<span style="color:${c.label}">主力净占比</span><span style="text-align:right;color:${netColor}">${formatSignedPct(d.mainRatio)}</span>`,
          `<span style="color:${c.label}">超大单净额</span><span style="text-align:right">${formatSignedAmount(d.superLargeNet)}</span>`,
          `<span style="color:${c.label}">大单净额</span><span style="text-align:right">${formatSignedAmount(d.largeNet)}</span>`,
          `<span style="color:${c.label}">中单净额</span><span style="text-align:right">${formatSignedAmount(d.mediumNet)}</span>`,
          `<span style="color:${c.label}">小单净额</span><span style="text-align:right">${formatSignedAmount(d.smallNet)}</span>`,
          `</div>`,
        ].join('')
      },
    },
    grid: { left: 54, right: 16, top: 16, bottom: 24 },
    xAxis: {
      type: 'category',
      data: dates,
      axisLine: { lineStyle: { color: c.axis } },
      axisTick: { show: false },
      axisLabel: { color: c.label, fontSize: 10 },
    },
    yAxis: {
      type: 'value',
      axisLabel: {
        color: c.label,
        fontSize: 10,
        formatter: (val: number) => formatAmount(val, 0),
      },
      splitLine: { lineStyle: { color: c.split } },
    },
    series: [
      {
        name: '主力净流入',
        type: 'bar',
        barMaxWidth: 18,
        data: list.map((d) => ({
          value: d.mainNet,
          itemStyle: {
            color: d.mainNet >= 0 ? withAlpha(c.danger, 0.85) : withAlpha(c.emerald, 0.82),
            borderRadius: d.mainNet >= 0 ? [3, 3, 0, 0] : [0, 0, 3, 3],
          },
        })),
      },
    ],
  } as EChartsCoreOption
})
</script>

<template>
  <div class="val-panel">
    <!-- 1. 历史水平标尺组 -->
    <section class="panel-card wb-card">
      <header class="card-head">
        <div class="card-head-left">
          <h3 class="wb-section-title">历史水平与估值锚</h3>
          <span v-if="valuation.sampleDays > 0" class="meta-chip">
            样本 {{ valuation.sampleDays }} 交易日
          </span>
        </div>
        <div class="card-head-right">
          <div class="seg-group" role="tablist" aria-label="估值分位窗口">
            <button
              v-for="w in VAL_WINDOWS"
              :key="w.key"
              type="button"
              role="tab"
              class="seg-btn"
              :class="{ 'is-active': valWindow === w.key }"
              :aria-selected="valWindow === w.key"
              @click="valWindow = w.key"
            >
              {{ w.label }}
            </button>
          </div>
          <button
            v-if="safeValHistory.length >= 2"
            type="button"
            class="curve-toggle"
            :class="{ 'is-open': showValChart }"
            @click="showValChart = !showValChart"
          >
            <el-icon :size="13"><DataLine /></el-icon>
            <span>历史 PE/PB 走势</span>
            <el-icon :size="12">
              <ArrowUp v-if="showValChart" />
              <ArrowDown v-else />
            </el-icon>
          </button>
        </div>
      </header>

      <div class="gauges-body">
        <!-- 52 周股价区间标尺 -->
        <div class="gauge-block">
          <div class="gauge-row-head">
            <div class="gauge-title-wrap">
              <span class="gauge-title">52 周股价位置</span>
              <strong class="gauge-val">¥{{ formatMoney(quote.price) }}</strong>
              <span class="pct-pill is-brand">
                {{ has52w ? `处于 ${pct52w.toFixed(1)}% 分位` : '暂无区间数据' }}
              </span>
            </div>
            <div v-if="has52w" class="gauge-side-note">
              <span v-if="distToLow52w !== null">
                距低点 <em class="val-up">{{ formatSignedPct(distToLow52w, 1) }}</em>
              </span>
              <span v-if="distToHigh52w !== null">
                距高点 <em class="val-down">{{ formatSignedPct(distToHigh52w, 1) }}</em>
              </span>
            </div>
          </div>

          <div class="track-wrap">
            <div class="price-track">
              <div class="price-fill" :style="{ width: `${has52w ? pct52w : 0}%` }" />
              <span class="tick-mark" style="left: 25%" />
              <span class="tick-mark" style="left: 50%" />
              <span class="tick-mark" style="left: 75%" />
              <span
                v-if="has52w"
                class="marker-pin is-brand"
                :style="{ left: pinLeft(pct52w) }"
                :title="`当前 ¥${formatMoney(quote.price)} (${pct52w.toFixed(1)}%)`"
              />
            </div>
            <div class="track-axis">
              <span>52周低 <strong>¥{{ has52w ? formatMoney(low52w) : '—' }}</strong></span>
              <span class="axis-mid">中轴 ¥{{ has52w ? formatMoney((high52w + low52w) / 2) : '—' }}</span>
              <span>52周高 <strong>¥{{ has52w ? formatMoney(high52w) : '—' }}</strong></span>
            </div>
          </div>
        </div>

        <!-- PE(TTM) 历史分位标尺 -->
        <div class="gauge-block">
          <div class="gauge-row-head">
            <div class="gauge-title-wrap">
              <span class="gauge-title">PE (TTM) 历史分位</span>
              <strong class="gauge-val">
                {{ valuation.peTtm > 0 ? `${valuation.peTtm.toFixed(2)}x` : '亏损/不适用' }}
              </strong>
              <span
                class="pct-pill"
                :style="{ color: peZone.color, backgroundColor: peZone.bg }"
              >
                {{ activePePct >= 0 ? `${peZone.label} · ${activePePct.toFixed(1)}%` : peZone.label }}
              </span>
            </div>
            <span
              v-if="peIndustryCompare"
              class="peer-pill"
              :class="`is-${peIndustryCompare.tone}`"
            >
              {{ peIndustryCompare.text }}
            </span>
          </div>

          <div class="track-wrap">
            <div class="zone-track">
              <span class="zone-seg seg-low" style="width: 20%" title="低估区 ≤20%" />
              <span class="zone-seg seg-fair" style="width: 30%" title="适中区 20–50%" />
              <span class="zone-seg seg-high" style="width: 30%" title="偏高区 50–80%" />
              <span class="zone-seg seg-extreme" style="width: 20%" title="极高区 >80%" />
              <span
                v-if="activePePct >= 0"
                class="marker-pin"
                :style="{ left: pinLeft(activePePct), borderColor: peZone.color }"
                :title="`PE ${valuation.peTtm.toFixed(2)}x · ${valWindow}分位 ${activePePct.toFixed(1)}%`"
              />
            </div>
            <div class="zone-legend">
              <span>低估 ≤20%</span>
              <span>适中 20–50%</span>
              <span>偏高 50–80%</span>
              <span>极高 &gt;80%</span>
            </div>
            <div class="track-stats">
              <span>最低 <strong>{{ valuation.peMin > 0 ? valuation.peMin.toFixed(1) : '—' }}</strong></span>
              <span>历史中位 <strong>{{ valuation.peMedian > 0 ? valuation.peMedian.toFixed(1) : '—' }}</strong></span>
              <span>最高 <strong>{{ valuation.peMax > 0 ? valuation.peMax.toFixed(1) : '—' }}</strong></span>
              <span>
                {{ valuation.industryName || '同行业' }}中位
                <strong>{{ valuation.industryPeMedian > 0 ? valuation.industryPeMedian.toFixed(1) : '—' }}</strong>
              </span>
            </div>
          </div>
        </div>

        <!-- PB(MRQ) 历史分位标尺 -->
        <div class="gauge-block">
          <div class="gauge-row-head">
            <div class="gauge-title-wrap">
              <span class="gauge-title">PB (MRQ) 历史分位</span>
              <strong class="gauge-val">
                {{ valuation.pbMrq > 0 ? `${valuation.pbMrq.toFixed(2)}x` : '—' }}
              </strong>
              <span
                class="pct-pill"
                :style="{ color: pbZone.color, backgroundColor: pbZone.bg }"
              >
                {{ activePbPct >= 0 ? `${pbZone.label} · ${activePbPct.toFixed(1)}%` : pbZone.label }}
              </span>
            </div>
            <span
              v-if="pbIndustryCompare"
              class="peer-pill"
              :class="`is-${pbIndustryCompare.tone}`"
            >
              {{ pbIndustryCompare.text }}
            </span>
          </div>

          <div class="track-wrap">
            <div class="zone-track">
              <span class="zone-seg seg-low" style="width: 20%" title="低估区 ≤20%" />
              <span class="zone-seg seg-fair" style="width: 30%" title="适中区 20–50%" />
              <span class="zone-seg seg-high" style="width: 30%" title="偏高区 50–80%" />
              <span class="zone-seg seg-extreme" style="width: 20%" title="极高区 >80%" />
              <span
                v-if="activePbPct >= 0"
                class="marker-pin"
                :style="{ left: pinLeft(activePbPct), borderColor: pbZone.color }"
                :title="`PB ${valuation.pbMrq.toFixed(2)}x · ${valWindow}分位 ${activePbPct.toFixed(1)}%`"
              />
            </div>
            <div class="track-stats">
              <span>最低 <strong>{{ valuation.pbMin > 0 ? valuation.pbMin.toFixed(2) : '—' }}</strong></span>
              <span>历史中位 <strong>{{ valuation.pbMedian > 0 ? valuation.pbMedian.toFixed(2) : '—' }}</strong></span>
              <span>最高 <strong>{{ valuation.pbMax > 0 ? valuation.pbMax.toFixed(2) : '—' }}</strong></span>
              <span>
                {{ valuation.industryName || '同行业' }}中位
                <strong>{{ valuation.industryPbMedian > 0 ? valuation.industryPbMedian.toFixed(2) : '—' }}</strong>
              </span>
            </div>
          </div>
        </div>

        <!-- 可展开历史 PE/PB 走势曲线 -->
        <el-collapse-transition>
          <div v-if="showValChart" class="val-curve-box">
            <div class="val-curve-head">
              <span>{{ valWindow === '1Y' ? '近 1 年' : valWindow === '3Y' ? '近 3 年' : '近 5 年' }} PE(TTM) / PB(MRQ) 走势</span>
              <span class="curve-hint">虚线为历史 PE 中位数</span>
            </div>
            <div class="curve-canvas">
              <EChart v-if="valCurveOption" :option="valCurveOption" />
              <el-empty v-else description="暂无历史估值曲线样本" :image-size="48" />
            </div>
          </div>
        </el-collapse-transition>
      </div>
    </section>

    <!-- 2. 区间收益水平对比 -->
    <section class="panel-card wb-card">
      <header class="card-head">
        <div class="card-head-left">
          <h3 class="wb-section-title">区间收益与沪深 300 超额对比</h3>
        </div>
        <div class="card-head-right risk-inline">
          <span>20日波动 <strong>{{ technical.volatility20d > 0 ? `${technical.volatility20d.toFixed(1)}%` : '—' }}</strong></span>
          <span>1年最大回撤 <strong class="val-down">{{ technical.maxDrawdown1Y !== 0 ? `${technical.maxDrawdown1Y.toFixed(2)}%` : '—' }}</strong></span>
          <span>Beta <strong>{{ formattedBeta }}</strong></span>
        </div>
      </header>

      <div class="return-grid">
        <div v-for="item in returnCards" :key="item.key" class="return-tile">
          <div class="return-top">
            <span class="return-period">{{ item.label }}</span>
            <span class="excess-chip" :class="toneClass(item.excess)">
              超额 {{ formatSignedPct(item.excess) }}
            </span>
          </div>
          <strong class="return-main" :class="toneClass(item.ret)">
            {{ formatSignedPct(item.ret) }}
          </strong>
          <div class="return-sub">
            同期沪深300 {{ formatSignedPct(item.benchmark) }}
          </div>
        </div>
      </div>
    </section>

    <!-- 3. 核心财务体检 -->
    <section class="panel-card wb-card">
      <header class="card-head">
        <div class="card-head-left">
          <h3 class="wb-section-title">核心财务体检</h3>
          <span v-if="latestFin" class="meta-chip">
            {{ latestFin.reportName || latestFin.reportDate }}
          </span>
        </div>
        <div v-if="latestFin" class="card-head-right per-share-row">
          <span>EPS <strong>{{ latestFin.eps ? latestFin.eps.toFixed(2) : '—' }}</strong></span>
          <span>BPS <strong>{{ latestFin.bps ? latestFin.bps.toFixed(2) : '—' }}</strong></span>
          <span>每股现金流 <strong>{{ latestFin.ocfPerShare ? latestFin.ocfPerShare.toFixed(2) : '—' }}</strong></span>
        </div>
      </header>

      <template v-if="latestFin">
        <div class="fin-kpi-grid">
          <div v-for="kpi in finKpis" :key="kpi.key" class="fin-kpi-tile">
            <span class="fin-kpi-label">{{ kpi.label }}</span>
            <strong class="fin-kpi-val" :class="kpi.tone">{{ kpi.value }}</strong>
            <span v-if="kpi.sub" class="fin-kpi-sub">{{ kpi.sub }}</span>
          </div>
        </div>

        <div class="fin-chart-wrap">
          <div class="sub-chart-title">近 {{ Math.min(8, safeFinancials.length) }} 期营业收入 / 归母净利润及同比增速</div>
          <div class="fin-chart-canvas">
            <EChart v-if="financialChartOption" :option="financialChartOption" />
          </div>
        </div>
      </template>
      <div v-else class="empty-pad">
        <el-empty description="暂未获取到 F10 核心财务数据" :image-size="56" />
      </div>
    </section>

    <!-- 4. 近 20 日主力资金流向 -->
    <section class="panel-card wb-card">
      <header class="card-head">
        <div class="card-head-left">
          <h3 class="wb-section-title">近 20 日主力资金流向</h3>
        </div>
        <div v-if="recentFlow.length" class="card-head-right flow-summary">
          <span class="flow-pill">
            5日累计
            <strong :class="toneClass(flowSummary.sum5)">{{ formatSignedAmount(flowSummary.sum5) }}</strong>
          </span>
          <span class="flow-pill">
            20日累计
            <strong :class="toneClass(flowSummary.sum20)">{{ formatSignedAmount(flowSummary.sum20) }}</strong>
          </span>
          <span class="flow-pill">
            净流入天数 <strong>{{ flowSummary.inflowDays }}/{{ flowSummary.totalDays }}</strong>
          </span>
        </div>
      </header>

      <div v-if="flowChartOption" class="flow-chart-canvas">
        <EChart :option="flowChartOption" />
      </div>
      <div v-else class="empty-pad">
        <el-empty description="暂无近 20 日主力资金流向数据" :image-size="56" />
      </div>
    </section>
  </div>
</template>

<style scoped>
.val-panel {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.panel-card {
  overflow: hidden;
}

.card-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px 12px;
  padding: 11px 14px;
  border-bottom: 1px solid var(--c-border-soft);
}

.card-head-left,
.card-head-right {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.meta-chip {
  padding: 2px 7px;
  border-radius: 9999px;
  background: var(--c-fill);
  color: var(--c-muted);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}

.seg-group {
  display: inline-flex;
  gap: 2px;
  padding: 2px;
  border-radius: 7px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface-3);
}

.seg-btn {
  border: 0;
  border-radius: 5px;
  background: transparent;
  padding: 3px 9px;
  font-size: 11px;
  font-weight: 500;
  color: var(--c-muted);
  cursor: pointer;
  transition: background-color 140ms ease, color 140ms ease;
}

.seg-btn:hover {
  color: var(--c-strong);
}

.seg-btn.is-active {
  background: var(--c-elevated);
  color: var(--c-strong);
  font-weight: 600;
  box-shadow: var(--c-shadow-card);
}

.curve-toggle {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 4px 9px;
  border-radius: 7px;
  border: 1px solid var(--c-border);
  background: var(--c-surface);
  color: var(--c-secondary);
  font-size: 11.5px;
  cursor: pointer;
  transition: border-color 140ms ease, color 140ms ease, background-color 140ms ease;
}

.curve-toggle:hover,
.curve-toggle.is-open {
  border-color: rgb(var(--ac-brand-500) / 0.45);
  color: rgb(var(--ac-brand-400));
  background: rgb(var(--ac-brand-500) / 0.08);
}

.gauges-body {
  display: flex;
  flex-direction: column;
  gap: 14px;
  padding: 14px;
}

.gauge-block {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 11px 13px;
  border-radius: 10px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface);
}

.gauge-row-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 6px 10px;
}

.gauge-title-wrap {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 8px;
}

.gauge-title {
  font-size: 12px;
  font-weight: 600;
  color: var(--c-secondary);
}

.gauge-val {
  font-size: 16px;
  font-weight: 700;
  color: var(--c-strong);
  font-variant-numeric: tabular-nums;
  letter-spacing: -0.015em;
}

.pct-pill {
  display: inline-flex;
  align-items: center;
  padding: 2px 8px;
  border-radius: 9999px;
  font-size: 11px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}

.pct-pill.is-brand {
  background: rgb(var(--ac-brand-500) / 0.14);
  color: rgb(var(--ac-brand-400));
}

.gauge-side-note {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 11px;
  color: var(--c-muted);
  font-variant-numeric: tabular-nums;
}

.gauge-side-note em {
  font-style: normal;
  font-weight: 600;
}

.peer-pill {
  padding: 2px 8px;
  border-radius: 6px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface-2);
  font-size: 11px;
  color: var(--c-secondary);
  font-variant-numeric: tabular-nums;
}

.peer-pill.is-discount {
  border-color: rgb(var(--ac-emerald-500) / 0.35);
  background: rgb(var(--ac-emerald-500) / 0.08);
  color: var(--c-success);
}

.peer-pill.is-premium {
  border-color: rgb(var(--ac-brand-500) / 0.35);
  background: rgb(var(--ac-brand-500) / 0.09);
  color: var(--c-warning);
}

.track-wrap {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.price-track {
  position: relative;
  height: 8px;
  border-radius: 9999px;
  background: var(--c-surface-3);
  border: 1px solid var(--c-border-soft);
}

.price-fill {
  height: 100%;
  border-radius: 9999px;
  background: linear-gradient(90deg, rgb(var(--ac-emerald-500) / 0.65), rgb(var(--ac-brand-500) / 0.85));
}

.tick-mark {
  position: absolute;
  top: 0;
  bottom: 0;
  width: 1px;
  background: var(--c-border-strong);
  opacity: 0.45;
}

.zone-track {
  position: relative;
  display: flex;
  height: 9px;
  border-radius: 9999px;
  overflow: visible;
  background: var(--c-surface-3);
}

.zone-seg {
  height: 100%;
  display: block;
}

.zone-seg:first-child {
  border-top-left-radius: 9999px;
  border-bottom-left-radius: 9999px;
}

.zone-seg:nth-child(4) {
  border-top-right-radius: 9999px;
  border-bottom-right-radius: 9999px;
}

.seg-low {
  background: rgba(34, 197, 94, 0.48);
}

.seg-fair {
  background: rgba(14, 165, 233, 0.45);
}

.seg-high {
  background: rgba(245, 158, 11, 0.52);
}

.seg-extreme {
  background: rgba(240, 85, 107, 0.56);
}

.marker-pin {
  position: absolute;
  top: 50%;
  width: 14px;
  height: 14px;
  border-radius: 9999px;
  border: 2.5px solid var(--c-strong);
  background: var(--c-surface-2);
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.35);
  transform: translate(-50%, -50%);
  z-index: 2;
}

.marker-pin.is-brand {
  border-color: rgb(var(--ac-brand-400));
}

.track-axis,
.zone-legend,
.track-stats {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 4px 12px;
  font-size: 11px;
  color: var(--c-muted);
  font-variant-numeric: tabular-nums;
}

.track-axis strong,
.track-stats strong {
  color: var(--c-text);
  font-weight: 600;
}

.zone-legend {
  font-size: 10px;
  color: var(--c-placeholder);
}

.axis-mid {
  color: var(--c-placeholder);
}

.val-curve-box {
  padding-top: 6px;
  border-top: 1px dashed var(--c-divider);
}

.val-curve-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 6px;
  font-size: 11.5px;
  font-weight: 600;
  color: var(--c-secondary);
}

.curve-hint {
  font-size: 10.5px;
  font-weight: 400;
  color: var(--c-placeholder);
}

.curve-canvas {
  height: 230px;
  width: 100%;
}

/* 区间收益对比 */
.risk-inline,
.per-share-row {
  font-size: 11.5px;
  color: var(--c-muted);
  font-variant-numeric: tabular-nums;
}

.risk-inline strong,
.per-share-row strong {
  color: var(--c-strong);
  font-weight: 600;
}

.return-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 10px;
  padding: 12px 14px 14px;
}

.return-tile {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 10px 12px;
  border-radius: 9px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface);
}

.return-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
}

.return-period {
  font-size: 11.5px;
  color: var(--c-muted);
}

.excess-chip {
  padding: 1px 6px;
  border-radius: 5px;
  background: var(--c-fill-faint);
  font-size: 10.5px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}

.return-main {
  font-size: 18px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
  letter-spacing: -0.015em;
}

.return-sub {
  font-size: 10.5px;
  color: var(--c-placeholder);
  font-variant-numeric: tabular-nums;
}

/* 财务体检 */
.fin-kpi-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 8px;
  padding: 12px 14px 10px;
}

.fin-kpi-tile {
  display: flex;
  flex-direction: column;
  gap: 3px;
  padding: 9px 11px;
  border-radius: 8px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface);
}

.fin-kpi-label {
  font-size: 11px;
  color: var(--c-muted);
}

.fin-kpi-val {
  font-size: 16px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}

.fin-kpi-sub {
  font-size: 10.5px;
  color: var(--c-placeholder);
  font-variant-numeric: tabular-nums;
}

.fin-chart-wrap {
  padding: 6px 14px 12px;
}

.sub-chart-title {
  margin-bottom: 4px;
  font-size: 11.5px;
  font-weight: 600;
  color: var(--c-secondary);
}

.fin-chart-canvas {
  height: 245px;
  width: 100%;
}

/* 主力资金流向 */
.flow-summary {
  gap: 6px;
}

.flow-pill {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 2px 8px;
  border-radius: 6px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface);
  font-size: 11px;
  color: var(--c-muted);
  font-variant-numeric: tabular-nums;
}

.flow-pill strong {
  font-weight: 650;
  color: var(--c-strong);
}

.flow-chart-canvas {
  height: 215px;
  width: 100%;
  padding: 8px 10px 10px;
}

.empty-pad {
  padding: 16px 0;
}

/* A 股语义色：涨红跌绿 */
.val-up {
  color: var(--c-danger);
}

.val-down {
  color: var(--c-success);
}

.val-warn {
  color: var(--c-warning);
}

.val-strong {
  color: var(--c-strong);
}

.val-flat {
  color: var(--c-secondary);
}

@media (max-width: 760px) {
  .return-grid,
  .fin-kpi-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>

<script setup lang="ts">
/**
 * 个股 K 线与技术指标面板：
 * - 日 K / 周 K / 月 K 周期切换
 * - 主图蜡烛图 + 可开关 MA5/10/20/60 均线 + 可选 BOLL 布林带轨道
 * - 中图成交量红绿柱 + 下图 MACD / RSI(14) / BOLL(%B) 三联动 ECharts 图表
 * - 底部技术面信号条（均线排列、MACD、RSI、波动率、最大回撤、相对沪深 300 超额与 Beta）
 */
import { computed, ref } from 'vue'
import type { EChartsCoreOption } from 'echarts/core'

import EChart from '@/components/baili-work/EChart.vue'
import { useChartColors, withAlpha } from '@/utils/chartColors'
import {
  computeKLineIndicators,
  formatAmount,
  formatMoney,
  formatSignedPct,
} from '@/utils/stock-market'
import {
  KLINE_PERIODS,
  type KLineBar,
  type KLinePeriod,
  type TechnicalSeries,
  type TechnicalSnapshot,
} from '@/types/stockMarket'

const props = defineProps<{
  period: KLinePeriod
  kline: KLineBar[]
  technical: TechnicalSnapshot
  loading?: boolean
}>()

const emit = defineEmits<{
  periodChange: [period: KLinePeriod]
}>()

type SubIndicator = 'MACD' | 'RSI' | 'BOLL'
type MAKey = 'ma5' | 'ma10' | 'ma20' | 'ma60'

const colors = useChartColors()
const subIndicator = ref<SubIndicator>('MACD')
const activeMAs = ref<Record<MAKey, boolean>>({
  ma5: true,
  ma10: true,
  ma20: true,
  ma60: true,
})

const SUB_INDICATORS: ReadonlyArray<{ key: SubIndicator; label: string }> = [
  { key: 'MACD', label: 'MACD' },
  { key: 'RSI', label: 'RSI' },
  { key: 'BOLL', label: 'BOLL' },
]

const MA_ITEMS: ReadonlyArray<{ key: MAKey; label: string; colorKey: 'amber' | 'sky' | 'violet' | 'pink' }> = [
  { key: 'ma5', label: 'MA5', colorKey: 'amber' },
  { key: 'ma10', label: 'MA10', colorKey: 'sky' },
  { key: 'ma20', label: 'MA20', colorKey: 'violet' },
  { key: 'ma60', label: 'MA60', colorKey: 'pink' },
]

function toggleMA(key: MAKey): void {
  activeMAs.value = {
    ...activeMAs.value,
    [key]: !activeMAs.value[key],
  }
}

function selectPeriod(p: KLinePeriod): void {
  if (p === props.period || props.loading) return
  emit('periodChange', p)
}

const safeKline = computed<KLineBar[]>(() => (Array.isArray(props.kline) ? props.kline : []))

/** 优先使用后端返回的完整序列，缺省时用前端确定性指标算法补齐。 */
const indicatorSeries = computed<TechnicalSeries>(() => {
  const s = props.technical?.series
  const n = safeKline.value.length
  if (s && Array.isArray(s.ma5) && s.ma5.length === n) {
    return s
  }
  return computeKLineIndicators(safeKline.value)
})

const latestBar = computed<KLineBar | null>(() => {
  const n = safeKline.value.length
  return n > 0 ? safeKline.value[n - 1] : null
})

function escapeHtml(text: string): string {
  return String(text)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
}

function formatNum(v: number | null | undefined, digits = 2): string {
  if (v === null || v === undefined || !Number.isFinite(v)) return '—'
  return v.toFixed(digits)
}

const chartOption = computed<EChartsCoreOption | null>(() => {
  const bars = safeKline.value
  if (!bars.length) return null

  const c = colors.value
  const upColor = c.danger
  const downColor = c.emerald
  const s = indicatorSeries.value
  const dates = bars.map((b) => b.date)
  const ohlc = bars.map((b) => [b.open, b.close, b.low, b.high])
  const volumes = bars.map((b) => ({
    value: b.volume,
    itemStyle: {
      color: b.close >= b.open ? withAlpha(upColor, 0.72) : withAlpha(downColor, 0.72),
    },
  }))

  const showBoll = subIndicator.value === 'BOLL'
  const bollPctB = bars.map((b, i) => {
    const up = s.bollUpper[i]
    const low = s.bollLower[i]
    if (up === null || low === null || up <= low) return null
    return Number((((b.close - low) / (up - low)) * 100).toFixed(1))
  })

  const startValue = Math.max(0, bars.length - 90)
  const endValue = bars.length - 1

  const mainSeries: Record<string, unknown>[] = [
    {
      name: 'K线',
      type: 'candlestick',
      xAxisIndex: 0,
      yAxisIndex: 0,
      data: ohlc,
      itemStyle: {
        color: upColor,
        color0: downColor,
        borderColor: upColor,
        borderColor0: downColor,
        borderWidth: 1,
      },
    },
  ]

  for (const ma of MA_ITEMS) {
    if (!activeMAs.value[ma.key]) continue
    mainSeries.push({
      name: ma.label,
      type: 'line',
      xAxisIndex: 0,
      yAxisIndex: 0,
      data: s[ma.key],
      showSymbol: false,
      smooth: false,
      lineStyle: { width: 1.25, color: c[ma.colorKey] },
      emphasis: { lineStyle: { width: 1.8 } },
    })
  }

  if (showBoll) {
    mainSeries.push(
      {
        name: 'BOLL上轨',
        type: 'line',
        xAxisIndex: 0,
        yAxisIndex: 0,
        data: s.bollUpper,
        showSymbol: false,
        lineStyle: { width: 1.2, type: 'dashed', color: c.orange },
      },
      {
        name: 'BOLL中轨',
        type: 'line',
        xAxisIndex: 0,
        yAxisIndex: 0,
        data: s.bollMid,
        showSymbol: false,
        lineStyle: { width: 1.3, color: c.brand },
      },
      {
        name: 'BOLL下轨',
        type: 'line',
        xAxisIndex: 0,
        yAxisIndex: 0,
        data: s.bollLower,
        showSymbol: false,
        lineStyle: { width: 1.2, type: 'dashed', color: c.cyan },
      },
    )
  }

  const volSeries: Record<string, unknown> = {
    name: '成交量',
    type: 'bar',
    xAxisIndex: 1,
    yAxisIndex: 1,
    barMaxWidth: 10,
    data: volumes,
  }

  const subSeries: Record<string, unknown>[] = []
  let subYAxis: Record<string, unknown> = {
    type: 'value',
    gridIndex: 2,
    scale: true,
    splitNumber: 2,
    axisLabel: { color: c.label, fontSize: 10 },
    axisLine: { show: false },
    axisTick: { show: false },
    splitLine: { lineStyle: { color: c.split } },
  }

  if (subIndicator.value === 'MACD') {
    subSeries.push(
      {
        name: 'MACD柱',
        type: 'bar',
        xAxisIndex: 2,
        yAxisIndex: 2,
        barMaxWidth: 8,
        data: s.macdHist.map((v) => ({
          value: v,
          itemStyle: {
            color: (v ?? 0) >= 0 ? withAlpha(upColor, 0.78) : withAlpha(downColor, 0.78),
          },
        })),
      },
      {
        name: 'DIF',
        type: 'line',
        xAxisIndex: 2,
        yAxisIndex: 2,
        data: s.dif,
        showSymbol: false,
        lineStyle: { width: 1.25, color: c.amber },
      },
      {
        name: 'DEA',
        type: 'line',
        xAxisIndex: 2,
        yAxisIndex: 2,
        data: s.dea,
        showSymbol: false,
        lineStyle: { width: 1.25, color: c.sky },
      },
    )
  } else if (subIndicator.value === 'RSI') {
    subYAxis = {
      ...subYAxis,
      min: 0,
      max: 100,
      interval: 50,
    }
    subSeries.push({
      name: 'RSI(14)',
      type: 'line',
      xAxisIndex: 2,
      yAxisIndex: 2,
      data: s.rsi14,
      showSymbol: false,
      lineStyle: { width: 1.5, color: c.violet },
      areaStyle: { color: withAlpha(c.violet, 0.12) },
      markLine: {
        silent: true,
        symbol: 'none',
        label: { show: true, position: 'insideEndTop', fontSize: 9, color: c.label },
        lineStyle: { type: 'dashed', width: 1 },
        data: [
          { yAxis: 70, name: '70', lineStyle: { color: withAlpha(upColor, 0.55) } },
          { yAxis: 30, name: '30', lineStyle: { color: withAlpha(downColor, 0.55) } },
        ],
      },
    })
  } else {
    subYAxis = {
      ...subYAxis,
      min: -10,
      max: 110,
      axisLabel: { color: c.label, fontSize: 10, formatter: '{value}%' },
    }
    subSeries.push({
      name: 'BOLL %B',
      type: 'line',
      xAxisIndex: 2,
      yAxisIndex: 2,
      data: bollPctB,
      showSymbol: false,
      lineStyle: { width: 1.5, color: c.cyan },
      areaStyle: { color: withAlpha(c.cyan, 0.12) },
      markLine: {
        silent: true,
        symbol: 'none',
        label: { show: true, position: 'insideEndTop', fontSize: 9, color: c.label },
        lineStyle: { type: 'dashed', width: 1 },
        data: [
          { yAxis: 100, name: '上轨', lineStyle: { color: withAlpha(c.orange, 0.55) } },
          { yAxis: 50, name: '中轨', lineStyle: { color: withAlpha(c.brand, 0.45) } },
          { yAxis: 0, name: '下轨', lineStyle: { color: withAlpha(c.cyan, 0.55) } },
        ],
      },
    })
  }

  return {
    animation: false,
    backgroundColor: 'transparent',
    axisPointer: {
      link: [{ xAxisIndex: 'all' }],
      label: {
        backgroundColor: c.idleDeep,
        color: c.strong,
        fontSize: 10,
      },
    },
    tooltip: {
      trigger: 'axis',
      axisPointer: {
        type: 'cross',
        lineStyle: { color: c.splitStrong, width: 1, type: 'dashed' },
        crossStyle: { color: c.splitStrong, width: 1, type: 'dashed' },
      },
      ...c.tooltip,
      formatter: (params: unknown) => {
        const list = Array.isArray(params) ? params : []
        const first = list[0] as { dataIndex?: number } | undefined
        const idx = typeof first?.dataIndex === 'number' ? first.dataIndex : -1
        if (idx < 0 || idx >= bars.length) return ''
        const bar = bars[idx]
        const pctColor = bar.changePct > 0 ? upColor : bar.changePct < 0 ? downColor : c.text
        const rows: string[] = [
          `<div style="font-weight:600;margin-bottom:5px;color:${c.strong};font-variant-numeric:tabular-nums">${escapeHtml(bar.date)}</div>`,
          `<div style="display:grid;grid-template-columns:auto auto;gap:2px 14px;font-variant-numeric:tabular-nums">`,
          `<span style="color:${c.label}">开盘</span><span style="text-align:right">${formatMoney(bar.open)}</span>`,
          `<span style="color:${c.label}">最高</span><span style="text-align:right">${formatMoney(bar.high)}</span>`,
          `<span style="color:${c.label}">最低</span><span style="text-align:right">${formatMoney(bar.low)}</span>`,
          `<span style="color:${c.label}">收盘</span><span style="text-align:right;font-weight:600;color:${pctColor}">${formatMoney(bar.close)}</span>`,
          `<span style="color:${c.label}">涨跌幅</span><span style="text-align:right;color:${pctColor}">${formatSignedPct(bar.changePct)}</span>`,
          `<span style="color:${c.label}">成交额</span><span style="text-align:right">${formatAmount(bar.amount)}</span>`,
        ]
        if (bar.turnover > 0) {
          rows.push(`<span style="color:${c.label}">换手率</span><span style="text-align:right">${bar.turnover.toFixed(2)}%</span>`)
        }
        rows.push('</div>')

        const extras: string[] = []
        for (const ma of MA_ITEMS) {
          if (activeMAs.value[ma.key] && s[ma.key][idx] !== null) {
            extras.push(`<span style="color:${c[ma.colorKey]}">${ma.label} ${formatNum(s[ma.key][idx])}</span>`)
          }
        }
        if (subIndicator.value === 'MACD') {
          extras.push(
            `<span style="color:${c.amber}">DIF ${formatNum(s.dif[idx], 3)}</span>`,
            `<span style="color:${c.sky}">DEA ${formatNum(s.dea[idx], 3)}</span>`,
            `<span style="color:${(s.macdHist[idx] ?? 0) >= 0 ? upColor : downColor}">HIST ${formatNum(s.macdHist[idx], 3)}</span>`,
          )
        } else if (subIndicator.value === 'RSI') {
          extras.push(`<span style="color:${c.violet}">RSI14 ${formatNum(s.rsi14[idx], 1)}</span>`)
        } else {
          extras.push(
            `<span style="color:${c.orange}">上 ${formatNum(s.bollUpper[idx])}</span>`,
            `<span style="color:${c.brand}">中 ${formatNum(s.bollMid[idx])}</span>`,
            `<span style="color:${c.cyan}">下 ${formatNum(s.bollLower[idx])}</span>`,
          )
        }
        if (extras.length) {
          rows.push(
            `<div style="margin-top:6px;padding-top:5px;border-top:1px solid ${c.borderSoft};display:flex;flex-wrap:wrap;gap:4px 8px;font-size:10.5px;font-variant-numeric:tabular-nums">${extras.join('')}</div>`,
          )
        }
        return rows.join('')
      },
    },
    grid: [
      { left: 56, right: 16, top: 14, height: '49%' },
      { left: 56, right: 16, top: '60%', height: '13%' },
      { left: 56, right: 16, top: '76%', height: '14%' },
    ],
    xAxis: [
      {
        type: 'category',
        gridIndex: 0,
        data: dates,
        boundaryGap: true,
        axisLine: { lineStyle: { color: c.axis } },
        axisTick: { show: false },
        axisLabel: { show: false },
        splitLine: { show: false },
      },
      {
        type: 'category',
        gridIndex: 1,
        data: dates,
        boundaryGap: true,
        axisLine: { lineStyle: { color: c.axis } },
        axisTick: { show: false },
        axisLabel: { show: false },
        splitLine: { show: false },
      },
      {
        type: 'category',
        gridIndex: 2,
        data: dates,
        boundaryGap: true,
        axisLine: { lineStyle: { color: c.axis } },
        axisTick: { show: false },
        axisLabel: { color: c.label, fontSize: 10 },
        splitLine: { show: false },
      },
    ],
    yAxis: [
      {
        type: 'value',
        gridIndex: 0,
        scale: true,
        splitNumber: 4,
        axisLabel: { color: c.label, fontSize: 10 },
        axisLine: { show: false },
        axisTick: { show: false },
        splitLine: { lineStyle: { color: c.split } },
      },
      {
        type: 'value',
        gridIndex: 1,
        scale: true,
        splitNumber: 2,
        axisLabel: {
          color: c.label,
          fontSize: 9.5,
          formatter: (val: number) => formatAmount(val, 0),
        },
        axisLine: { show: false },
        axisTick: { show: false },
        splitLine: { show: false },
      },
      subYAxis,
    ],
    dataZoom: [
      {
        type: 'inside',
        xAxisIndex: [0, 1, 2],
        startValue,
        endValue,
        minValueSpan: Math.min(15, Math.max(1, bars.length - 1)),
      },
      {
        type: 'slider',
        xAxisIndex: [0, 1, 2],
        startValue,
        endValue,
        bottom: 4,
        height: 18,
        borderColor: c.borderSoft,
        backgroundColor: c.idleSoft,
        fillerColor: withAlpha(c.brand, 0.18),
        handleStyle: { color: c.brand, borderColor: c.brand },
        moveHandleStyle: { color: c.label },
        dataBackground: {
          lineStyle: { color: c.axis },
          areaStyle: { color: c.idle },
        },
        selectedDataBackground: {
          lineStyle: { color: c.brand },
          areaStyle: { color: withAlpha(c.brand, 0.14) },
        },
        textStyle: { color: c.label, fontSize: 9.5 },
      },
    ],
    series: [...mainSeries, volSeries, ...subSeries],
  } as EChartsCoreOption
})

interface SignalPill {
  key: string
  label: string
  value: string
  tone: 'up' | 'down' | 'warn' | 'neutral'
  tip?: string
}

const signalPills = computed<SignalPill[]>(() => {
  const t = props.technical
  if (!t) return []

  const maAlign = t.maAlignment || ''
  const macdSig = t.macdSignal || ''
  const rsiSt = t.rsiState || ''
  const rsi14 = Number(t.rsi14) || 0
  const vol20 = Number(t.volatility20d) || 0
  const vol60 = Number(t.volatility60d) || 0
  const dd1y = Number(t.maxDrawdown1Y) || 0
  const excess1y = Number(t.excess1Y) || 0
  const ret1y = Number(t.return1Y) || 0
  // Beta 可为负值（如弱相关或逆势防御标的），切勿用 beta > 0 误过滤。
  const beta = Number(t.beta)

  const maTone: SignalPill['tone'] = maAlign.includes('多头')
    ? 'up'
    : maAlign.includes('空头')
      ? 'down'
      : 'neutral'

  const macdTone: SignalPill['tone'] =
    macdSig.includes('金叉') || macdSig.includes('红')
      ? 'up'
      : macdSig.includes('死叉')
        ? 'down'
        : 'neutral'

  const rsiTone: SignalPill['tone'] =
    rsiSt.includes('超买') ? 'warn' : rsiSt.includes('超卖') ? 'down' : 'neutral'

  const excessTone: SignalPill['tone'] =
    excess1y > 0 ? 'up' : excess1y < 0 ? 'down' : 'neutral'

  const ddTip =
    t.maxDrawdownStart && t.maxDrawdownEnd
      ? `回撤区间：${t.maxDrawdownStart} 至 ${t.maxDrawdownEnd}`
      : '近 1 年区间最大回撤幅度'

  return [
    {
      key: 'ma',
      label: '均线',
      value: maAlign || '—',
      tone: maTone,
      tip: `MA5 ${formatNum(t.ma5)} · MA10 ${formatNum(t.ma10)} · MA20 ${formatNum(t.ma20)} · MA60 ${formatNum(t.ma60)}`,
    },
    {
      key: 'macd',
      label: 'MACD',
      value: macdSig || '—',
      tone: macdTone,
      tip: `DIF ${formatNum(t.macdDif, 3)} / DEA ${formatNum(t.macdDea, 3)} / 柱 ${formatNum(t.macdHist, 3)}`,
    },
    {
      key: 'rsi',
      label: 'RSI(14)',
      value: rsi14 > 0 ? `${rsi14.toFixed(1)} · ${rsiSt || '中性'}` : '—',
      tone: rsiTone,
      tip: '≥70 超买风险，≤30 超卖观察，30–70 中性',
    },
    {
      key: 'vol',
      label: '20日波动率',
      value: vol20 > 0 ? `${vol20.toFixed(1)}%` : '—',
      tone: vol20 >= 40 ? 'warn' : 'neutral',
      tip: `20日年化波动率 ${vol20.toFixed(1)}% · 60日年化波动率 ${vol60.toFixed(1)}%`,
    },
    {
      key: 'dd',
      label: '近1年最大回撤',
      value: dd1y !== 0 ? `${dd1y.toFixed(2)}%` : '—',
      tone: dd1y <= -25 ? 'down' : 'neutral',
      tip: ddTip,
    },
    {
      key: 'excess',
      label: '相对沪深300(1Y)',
      value: formatSignedPct(excess1y),
      tone: excessTone,
      tip: `近1年个股 ${formatSignedPct(ret1y)} vs 沪深300 超额 ${formatSignedPct(excess1y)}`,
    },
    {
      key: 'beta',
      label: '近似 Beta',
      value: Number.isFinite(beta) && beta !== 0 ? beta.toFixed(2) : '—',
      tone: 'neutral',
      tip: '相对沪深 300 收益率斜率（>1 弹性更高，<1 波动更稳，负值表示逆势）',
    },
  ]
})
</script>

<template>
  <section class="kline-card wb-card" v-loading="loading">
    <header class="kline-head">
      <div class="kline-head-left">
        <div class="seg-group" role="tablist" aria-label="K线周期">
          <button
            v-for="item in KLINE_PERIODS"
            :key="item.key"
            type="button"
            role="tab"
            class="seg-btn"
            :class="{ 'is-active': period === item.key }"
            :aria-selected="period === item.key"
            @click="selectPeriod(item.key)"
          >
            {{ item.label }}
          </button>
        </div>

        <span class="head-sep" aria-hidden="true" />

        <div class="seg-group" role="tablist" aria-label="副图与通道指标">
          <button
            v-for="ind in SUB_INDICATORS"
            :key="ind.key"
            type="button"
            role="tab"
            class="seg-btn"
            :class="{ 'is-active': subIndicator === ind.key }"
            :aria-selected="subIndicator === ind.key"
            @click="subIndicator = ind.key"
          >
            {{ ind.label }}
          </button>
        </div>
      </div>

      <div class="kline-head-right">
        <button
          v-for="ma in MA_ITEMS"
          :key="ma.key"
          type="button"
          class="ma-toggle"
          :class="{ 'is-on': activeMAs[ma.key] }"
          :aria-pressed="activeMAs[ma.key]"
          @click="toggleMA(ma.key)"
        >
          <i class="ma-dot" :style="{ backgroundColor: colors[ma.colorKey] }" />
          <span>{{ ma.label }}</span>
        </button>
      </div>
    </header>

    <div v-if="latestBar" class="kline-readout">
      <span class="readout-item">
        <em>最新</em>
        <strong>{{ latestBar.date }}</strong>
      </span>
      <span v-if="activeMAs.ma5 && technical.ma5 > 0" class="readout-item">
        <i class="ma-dot" :style="{ backgroundColor: colors.amber }" />
        <em>MA5</em>
        <strong>{{ technical.ma5.toFixed(2) }}</strong>
      </span>
      <span v-if="activeMAs.ma10 && technical.ma10 > 0" class="readout-item">
        <i class="ma-dot" :style="{ backgroundColor: colors.sky }" />
        <em>MA10</em>
        <strong>{{ technical.ma10.toFixed(2) }}</strong>
      </span>
      <span v-if="activeMAs.ma20 && technical.ma20 > 0" class="readout-item">
        <i class="ma-dot" :style="{ backgroundColor: colors.violet }" />
        <em>MA20</em>
        <strong>{{ technical.ma20.toFixed(2) }}</strong>
      </span>
      <span v-if="activeMAs.ma60 && technical.ma60 > 0" class="readout-item">
        <i class="ma-dot" :style="{ backgroundColor: colors.pink }" />
        <em>MA60</em>
        <strong>{{ technical.ma60.toFixed(2) }}</strong>
      </span>
      <span v-if="subIndicator === 'BOLL' && technical.bollUpper > 0" class="readout-item">
        <em>BOLL</em>
        <strong>{{ technical.bollUpper.toFixed(2) }} / {{ technical.bollMid.toFixed(2) }} / {{ technical.bollLower.toFixed(2) }}</strong>
      </span>
    </div>

    <div class="kline-canvas">
      <EChart v-if="chartOption" :option="chartOption" />
      <el-empty v-else description="暂无 K 线历史数据" :image-size="64" />
    </div>

    <footer v-if="signalPills.length" class="signal-strip">
      <el-tooltip
        v-for="pill in signalPills"
        :key="pill.key"
        :content="pill.tip || pill.label"
        placement="top"
        :show-after="200"
      >
        <div class="signal-pill" :class="`tone-${pill.tone}`">
          <span class="signal-label">{{ pill.label }}</span>
          <strong class="signal-val">{{ pill.value }}</strong>
        </div>
      </el-tooltip>
    </footer>
  </section>
</template>

<style scoped>
.kline-card {
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.kline-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px 12px;
  padding: 10px 14px;
  border-bottom: 1px solid var(--c-border-soft);
}

.kline-head-left {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.head-sep {
  width: 1px;
  height: 16px;
  background: var(--c-divider);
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
  padding: 3px 10px;
  font-size: 11.5px;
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

.kline-head-right {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 5px;
}

.ma-toggle {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 3px 8px;
  border-radius: 6px;
  border: 1px solid var(--c-border-soft);
  background: transparent;
  color: var(--c-placeholder);
  font-size: 11px;
  font-family: ui-monospace, SFMono-Regular, Consolas, monospace;
  cursor: pointer;
  transition: border-color 140ms ease, color 140ms ease, background-color 140ms ease;
}

.ma-toggle:hover {
  border-color: var(--c-border-strong);
  color: var(--c-secondary);
}

.ma-toggle.is-on {
  border-color: var(--c-border);
  background: var(--c-fill-faint);
  color: var(--c-strong);
}

.ma-dot {
  display: inline-block;
  width: 6px;
  height: 6px;
  border-radius: 9999px;
  flex-shrink: 0;
}

.kline-readout {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px 14px;
  padding: 6px 14px 2px;
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}

.readout-item {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.readout-item em {
  font-style: normal;
  color: var(--c-muted);
}

.readout-item strong {
  font-weight: 600;
  color: var(--c-text);
  font-family: ui-monospace, SFMono-Regular, Consolas, monospace;
}

.kline-canvas {
  height: 430px;
  width: 100%;
  padding: 2px 6px 4px;
}

.signal-strip {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  padding: 10px 14px 12px;
  border-top: 1px solid var(--c-border-soft);
  background: var(--c-surface);
}

.signal-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 9px;
  border-radius: 7px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface-2);
  font-size: 11.5px;
  cursor: default;
}

.signal-label {
  color: var(--c-muted);
}

.signal-val {
  font-weight: 600;
  color: var(--c-strong);
  font-variant-numeric: tabular-nums;
}

.signal-pill.tone-up {
  border-color: rgb(var(--ac-rose-500) / 0.30);
  background: rgb(var(--ac-rose-500) / 0.08);
}

.signal-pill.tone-up .signal-val {
  color: var(--c-danger);
}

.signal-pill.tone-down {
  border-color: rgb(var(--ac-emerald-500) / 0.30);
  background: rgb(var(--ac-emerald-500) / 0.08);
}

.signal-pill.tone-down .signal-val {
  color: var(--c-success);
}

.signal-pill.tone-warn {
  border-color: rgb(var(--ac-brand-500) / 0.35);
  background: rgb(var(--ac-brand-500) / 0.09);
}

.signal-pill.tone-warn .signal-val {
  color: var(--c-warning);
}
</style>

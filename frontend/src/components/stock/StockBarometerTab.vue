<script setup lang="ts">
/**
 * 股市晴雨表子视图：
 * 1) 六大 A 股核心指数 + 可折叠全球风向标（恒生/恒科/纳指/标普/A50/黄金/离岸人民币）
 * 2) 中部双核心面板：0–100 情绪温度仪表盘 + 5 项透明分因子 + 脉冲指标 | 7 档涨跌分布直方图（点击直跳选股）
 * 3) 板块主线速览（领涨行业 / 领涨概念 / 主力净流入 Top 6，附龙头股直点）
 * 4) 涨停连板天梯（按连板高度分组） + 近 30 日情绪温度 × 两市成交额双轴周期曲线
 */
import { computed, ref } from 'vue'
import type { EChartsCoreOption } from 'echarts/core'
import { ArrowDown, ArrowRight, ArrowUp, Refresh, WarningFilled } from '@element-plus/icons-vue'

import EChart from '@/components/baili-work/EChart.vue'
import type {
  DistributionBucket,
  LimitUpStock,
  MarketBarometer,
  SectorItem,
  SectorType,
} from '@/types/stockMarket'
import { useChartColors, withAlpha } from '@/utils/chartColors'
import {
  changeTone,
  formatAmount,
  formatMoney,
  formatSignedAmount,
  formatSignedPct,
  sentimentMeta,
} from '@/utils/stock-market'

interface ChartClickPayload {
  dataIndex?: number
  data?: {
    bucketKey?: string
  }
}

interface AxisTooltipItem {
  axisValueLabel?: string
  dataIndex?: number
}

interface BarTooltipParam {
  name?: string
  value?: number
  dataIndex?: number
}

const props = defineProps<{
  barometer: MarketBarometer | null
  loading: boolean
  error: string
}>()

const emit = defineEmits<{
  openStock: [code: string]
  jumpScreener: [moveTier: string]
  jumpSector: [sectorType: SectorType, sector: SectorItem]
  jumpSectorsTab: [sectorType: SectorType]
  refresh: []
}>()

const colors = useChartColors()
const showGlobal = ref(true)

const sentiment = computed(() => props.barometer?.sentiment ?? null)
const breadth = computed(() => props.barometer?.breadth ?? null)
const sentimentStyle = computed(() => sentimentMeta(sentiment.value?.score ?? 50))

const breadthRatio = computed(() => {
  const b = breadth.value
  if (!b) return { up: 50, flat: 0, down: 50 }
  const sum = Math.max(1, b.upCount + b.downCount + b.flatCount)
  return {
    up: Number(((b.upCount / sum) * 100).toFixed(1)),
    flat: Number(((b.flatCount / sum) * 100).toFixed(1)),
    down: Number(((b.downCount / sum) * 100).toFixed(1)),
  }
})

function toneClass(v: number): string {
  const t = changeTone(v)
  if (t === 'up') return 'tone-up'
  if (t === 'down') return 'tone-down'
  return 'tone-flat'
}

function formatIndexPrice(code: string, price: number): string {
  if (!Number.isFinite(price) || price <= 0) return '—'
  if (code.toLowerCase().includes('usdcnh')) return price.toFixed(4)
  return formatMoney(price, 2)
}

function formatSignedDelta(code: string, delta: number): string {
  if (!Number.isFinite(delta)) return '—'
  const digits = code.toLowerCase().includes('usdcnh') ? 4 : 2
  const sign = delta > 0 ? '+' : ''
  return `${sign}${delta.toFixed(digits)}`
}

function factorBarColor(score: number): string {
  if (score >= 70) return colors.value.danger
  if (score >= 55) return colors.value.brand
  if (score >= 42) return colors.value.amber
  if (score >= 28) return colors.value.sky
  return colors.value.emerald
}

// ---------------------------------------------------------------------------
// 情绪温度计 ECharts Gauge
// ---------------------------------------------------------------------------
const gaugeOption = computed<EChartsCoreOption | null>(() => {
  const s = sentiment.value
  if (!s) return null
  const c = colors.value
  const score = Math.max(0, Math.min(100, Math.round(s.score)))
  const meta = sentimentMeta(score)
  return {
    backgroundColor: 'transparent',
    series: [
      {
        type: 'gauge',
        startAngle: 205,
        endAngle: -25,
        min: 0,
        max: 100,
        radius: '88%',
        center: ['50%', '58%'],
        progress: { show: false },
        axisLine: {
          roundCap: true,
          lineStyle: {
            width: 10,
            color: [
              [0.25, c.emerald],
              [0.42, c.sky],
              [0.58, c.amber],
              [0.75, c.orange],
              [1, c.danger],
            ],
          },
        },
        pointer: {
          length: '52%',
          width: 3.5,
          offsetCenter: [0, '-8%'],
          itemStyle: { color: c.strong },
        },
        anchor: {
          show: true,
          size: 8,
          showAbove: true,
          itemStyle: { color: c.surface2, borderWidth: 2.5, borderColor: meta.color },
        },
        // 隐藏表盘内冗余数字刻度，改由下方独立 HTML 刻度条呈现，杜绝小画布下数字与色环碰撞。
        axisTick: { show: false },
        splitLine: { show: false },
        axisLabel: { show: false },
        title: {
          offsetCenter: [0, '56%'],
          fontSize: 12,
          fontWeight: 600,
          color: meta.color,
        },
        detail: {
          valueAnimation: true,
          offsetCenter: [0, '26%'],
          fontSize: 27,
          fontWeight: 700,
          fontFamily: 'Cascadia Mono, JetBrains Mono, Consolas, ui-monospace, monospace',
          color: c.strong,
          formatter: '{value}',
        },
        data: [{ value: score, name: s.level || meta.level }],
      },
    ],
  } as EChartsCoreOption
})

// ---------------------------------------------------------------------------
// 7 档涨跌分布直方图（点击柱子跳转选股页对应 moveTier）
// ---------------------------------------------------------------------------
const bucketColorMap = computed<Record<string, string>>(() => {
  const c = colors.value
  return {
    'limit-up': c.danger,
    'big-up': withAlpha(c.danger, 0.82),
    up: withAlpha(c.danger, 0.56),
    flat: c.other,
    down: withAlpha(c.emerald, 0.56),
    'big-down': withAlpha(c.emerald, 0.82),
    'limit-down': c.emerald,
  }
})

const distributionOption = computed<EChartsCoreOption | null>(() => {
  const list = breadth.value?.distribution ?? []
  if (!list.length) return null
  const c = colors.value
  const totalActive = Math.max(1, breadth.value?.activeCount || list.reduce((acc, item) => acc + item.count, 0))
  return {
    backgroundColor: 'transparent',
    tooltip: {
      ...c.tooltip,
      trigger: 'axis',
      axisPointer: { type: 'shadow', shadowStyle: { color: c.axisShadow } },
      formatter: (params: unknown) => {
        const arr = Array.isArray(params) ? (params as BarTooltipParam[]) : [params as BarTooltipParam]
        const first = arr[0]
        const idx = first?.dataIndex ?? -1
        const bucket: DistributionBucket | undefined = list[idx]
        if (!bucket) return ''
        const share = ((bucket.count / totalActive) * 100).toFixed(1)
        return `<div style="min-width:130px">
          <div style="font-weight:600;margin-bottom:4px;color:${c.strong}">${bucket.label}</div>
          <div>家数：<b>${bucket.count}</b> 只（${share}%）</div>
          <div style="margin-top:4px;color:${c.label};font-size:10px">点击柱子跳转选股清单筛选</div>
        </div>`
      },
    },
    grid: { left: 10, right: 10, top: 28, bottom: 26, containLabel: true },
    xAxis: {
      type: 'category',
      data: list.map((b) => b.label),
      axisLine: { lineStyle: { color: c.axis } },
      axisTick: { show: false },
      axisLabel: { color: c.label, fontSize: 11, interval: 0 },
    },
    yAxis: {
      type: 'value',
      splitNumber: 4,
      axisLabel: { color: c.label, fontSize: 10 },
      splitLine: { lineStyle: { color: c.split, type: 'dashed' } },
    },
    series: [
      {
        type: 'bar',
        barMaxWidth: 34,
        cursor: 'pointer',
        label: {
          show: true,
          position: 'top',
          color: c.textSecondary,
          fontSize: 11,
          fontFamily: 'Cascadia Mono, Consolas, ui-monospace, monospace',
        },
        data: list.map((b) => ({
          value: b.count,
          bucketKey: b.key,
          itemStyle: {
            color: bucketColorMap.value[b.key] ?? c.brand,
            borderRadius: [5, 5, 0, 0],
          },
        })),
      },
    ],
  } as EChartsCoreOption
})

function onDistributionClick(params: unknown): void {
  const payload = params as ChartClickPayload | null
  const list = breadth.value?.distribution ?? []
  const key = payload?.data?.bucketKey ?? (typeof payload?.dataIndex === 'number' ? list[payload.dataIndex]?.key : '')
  if (key) emit('jumpScreener', key)
}

// ---------------------------------------------------------------------------
// 涨停连板天梯：按 continuousDays 降序分组
// ---------------------------------------------------------------------------
interface LadderGroup {
  days: number
  label: string
  stocks: LimitUpStock[]
}

const ladderGroups = computed<LadderGroup[]>(() => {
  const list = props.barometer?.limitUpLadder ?? []
  if (!list.length) return []
  const map = new Map<number, LimitUpStock[]>()
  for (const item of list) {
    const d = Math.max(1, Math.round(item.continuousDays || 1))
    const arr = map.get(d) ?? []
    arr.push(item)
    map.set(d, arr)
  }
  return [...map.entries()]
    .sort((a, b) => b[0] - a[0])
    .map(([days, stocks]) => ({
      days,
      label: days >= 2 ? `${days}连板` : '首板',
      stocks: [...stocks].sort((a, b) => (a.firstSealTime || '99:99').localeCompare(b.firstSealTime || '99:99')),
    }))
})

// ---------------------------------------------------------------------------
// 近 30 日情绪温度 × 两市成交额双轴曲线
// ---------------------------------------------------------------------------
const historyOption = computed<EChartsCoreOption | null>(() => {
  const list = props.barometer?.history ?? []
  if (!list.length) return null
  const c = colors.value
  return {
    backgroundColor: 'transparent',
    tooltip: {
      ...c.tooltip,
      trigger: 'axis',
      axisPointer: { type: 'cross', lineStyle: { color: c.splitStrong } },
      formatter: (params: unknown) => {
        const arr = Array.isArray(params) ? (params as AxisTooltipItem[]) : [params as AxisTooltipItem]
        const idx = arr[0]?.dataIndex ?? -1
        const p = list[idx]
        if (!p) return ''
        const meta = sentimentMeta(p.sentiment)
        const shColor = p.shChangePct > 0 ? c.danger : p.shChangePct < 0 ? c.emerald : c.label
        const leads = p.leadSectors?.length ? `<div style="margin-top:4px;color:${c.label}">主线：${p.leadSectors.join(' · ')}</div>` : ''
        return `<div style="min-width:170px;line-height:1.6">
          <div style="font-weight:600;color:${c.strong};margin-bottom:4px">${p.tradeDate}</div>
          <div>情绪温度：<b style="color:${meta.color}">${Math.round(p.sentiment)} · ${meta.level}</b></div>
          <div>两市成交：<b>${formatAmount(p.totalAmount)}</b></div>
          <div>上证指数：<b style="color:${shColor}">${formatSignedPct(p.shChangePct)}</b></div>
          <div>涨跌家数：<span style="color:${c.danger}">${p.upCount}</span> / <span style="color:${c.emerald}">${p.downCount}</span> · 涨停 ${p.ztCount}</div>
          ${leads}
        </div>`
      },
    },
    legend: {
      top: 0,
      right: 4,
      itemWidth: 10,
      itemHeight: 8,
      textStyle: { color: c.label, fontSize: 11 },
    },
    grid: { left: 36, right: 44, top: 30, bottom: 22 },
    xAxis: {
      type: 'category',
      data: list.map((p) => p.tradeDate.slice(5)),
      axisLine: { lineStyle: { color: c.axis } },
      axisTick: { show: false },
      axisLabel: { color: c.label, fontSize: 10 },
    },
    yAxis: [
      {
        type: 'value',
        name: '温度',
        min: 0,
        max: 100,
        interval: 25,
        nameTextStyle: { color: c.label, fontSize: 10 },
        axisLabel: { color: c.label, fontSize: 10 },
        splitLine: { lineStyle: { color: c.split, type: 'dashed' } },
      },
      {
        type: 'value',
        name: '万亿',
        min: 0,
        nameTextStyle: { color: c.label, fontSize: 10 },
        axisLabel: {
          color: c.label,
          fontSize: 10,
          formatter: (val: number) => `${val.toFixed(1)}`,
        },
        splitLine: { show: false },
      },
    ],
    series: [
      {
        name: '两市成交额',
        type: 'bar',
        yAxisIndex: 1,
        barMaxWidth: 14,
        itemStyle: {
          color: withAlpha(c.sky, 0.28),
          borderRadius: [3, 3, 0, 0],
        },
        data: list.map((p) => Number((p.totalAmount / 1e12).toFixed(2))),
      },
      {
        name: '情绪温度',
        type: 'line',
        yAxisIndex: 0,
        smooth: 0.3,
        symbol: 'circle',
        symbolSize: 5,
        showSymbol: list.length <= 15,
        lineStyle: { width: 2.2, color: c.brand },
        itemStyle: { color: c.brand },
        areaStyle: {
          color: {
            type: 'linear',
            x: 0,
            y: 0,
            x2: 0,
            y2: 1,
            colorStops: [
              { offset: 0, color: withAlpha(c.brand, 0.24) },
              { offset: 1, color: withAlpha(c.brand, 0.01) },
            ],
          },
        },
        markLine: {
          silent: true,
          symbol: 'none',
          label: { color: c.labelFaint, fontSize: 10, position: 'insideEndTop' },
          lineStyle: { type: 'dashed', width: 1 },
          data: [
            { yAxis: 75, name: '过热', lineStyle: { color: withAlpha(c.danger, 0.45) } },
            { yAxis: 25, name: '冰点', lineStyle: { color: withAlpha(c.emerald, 0.45) } },
          ],
        },
        data: list.map((p) => Math.round(p.sentiment)),
      },
    ],
  } as EChartsCoreOption
})

const updatedLabel = computed(() => {
  const ts = props.barometer?.fetchedAt ?? 0
  if (!ts) return ''
  return new Date(ts * 1000).toLocaleTimeString('zh-CN', { hour12: false })
})
</script>

<template>
  <div class="barometer-tab">
    <div v-if="error && !barometer" class="baro-error wb-card">
      <el-alert type="error" :closable="false" show-icon>{{ error }}</el-alert>
      <el-button size="small" :icon="Refresh" @click="emit('refresh')">重新加载晴雨表</el-button>
    </div>

    <div v-else-if="loading && !barometer" class="wb-card p-5">
      <el-skeleton :rows="6" animated />
    </div>

    <template v-else-if="barometer">
      <!-- 降级/数据源提示条 -->
      <div v-if="barometer.warnings?.length" class="warning-strip">
        <el-icon class="warning-icon"><WarningFilled /></el-icon>
        <span class="warning-text">{{ barometer.warnings.join('；') }}</span>
        <span v-if="updatedLabel" class="warning-meta">更新于 {{ updatedLabel }}</span>
      </div>

      <!-- 1. A 股六大核心指数 + 可折叠全球风向标 -->
      <section class="wb-card index-section">
        <header class="section-head">
          <div class="head-left">
            <span class="wb-section-title">A 股核心指数</span>
            <span class="meta-pill">数据源 {{ barometer.sources?.join(' / ') || '实时' }}</span>
            <span v-if="updatedLabel" class="meta-muted">{{ updatedLabel }}</span>
          </div>
          <button
            v-if="barometer.globalIndices?.length"
            type="button"
            class="toggle-global-btn"
            @click="showGlobal = !showGlobal"
          >
            <span>全球风向标 ({{ barometer.globalIndices.length }})</span>
            <el-icon :size="12">
              <ArrowUp v-if="showGlobal" />
              <ArrowDown v-else />
            </el-icon>
          </button>
        </header>

        <div class="cn-index-grid">
          <div
            v-for="idx in barometer.indices"
            :key="idx.code"
            class="index-card"
            :class="`is-${changeTone(idx.changePct)}`"
          >
            <div class="index-top">
              <span class="index-name">{{ idx.name }}</span>
              <span class="index-pct" :class="toneClass(idx.changePct)">
                {{ formatSignedPct(idx.changePct) }}
              </span>
            </div>
            <div class="index-price" :class="toneClass(idx.changePct)">
              {{ formatIndexPrice(idx.code, idx.price) }}
            </div>
            <div class="index-foot">
              <span :class="toneClass(idx.change)">{{ formatSignedDelta(idx.code, idx.change) }}</span>
              <span v-if="idx.amount > 0" class="foot-amount">额 {{ formatAmount(idx.amount) }}</span>
              <span v-else-if="idx.amplitude > 0" class="foot-amount">振 {{ idx.amplitude.toFixed(2) }}%</span>
            </div>
          </div>
        </div>

        <div v-if="showGlobal && barometer.globalIndices?.length" class="global-strip">
          <div class="global-label">全球风向</div>
          <div class="global-grid">
            <div
              v-for="g in barometer.globalIndices"
              :key="g.code"
              class="global-chip"
            >
              <div class="global-chip-head">
                <span class="global-name">{{ g.name }}</span>
                <span class="global-pct" :class="toneClass(g.changePct)">
                  {{ formatSignedPct(g.changePct) }}
                </span>
              </div>
              <div class="global-price">{{ formatIndexPrice(g.code, g.price) }}</div>
            </div>
          </div>
        </div>
      </section>

      <!-- 2. 中部双核心面板：情绪温度计 & 5 分因子 | 7 档涨跌分布直方图 -->
      <section class="twin-grid">
        <div class="wb-card sentiment-card">
          <header class="section-head">
            <div class="head-left">
              <span class="wb-section-title">市场情绪温度计</span>
              <span
                class="sentiment-pill"
                :style="{ color: sentimentStyle.color, backgroundColor: sentimentStyle.bg }"
              >
                {{ Math.round(barometer.sentiment.score) }} · {{ barometer.sentiment.level || sentimentStyle.level }}
              </span>
            </div>
            <span v-if="barometer.breadth.poolDate" class="meta-muted">
              涨跌停池 {{ barometer.breadth.poolDate }}
            </span>
          </header>

          <div class="sentiment-body">
            <div class="gauge-col">
              <div class="gauge-wrap">
                <EChart v-if="gaugeOption" :option="gaugeOption" />
              </div>
              <div class="gauge-scale" aria-hidden="true">
                <span>0 冰点</span>
                <span>50 震荡</span>
                <span>100 过热</span>
              </div>
            </div>

            <div class="factors-wrap">
              <div
                v-for="factor in barometer.sentiment.factors"
                :key="factor.key"
                class="factor-row"
                :title="factor.detail"
              >
                <div class="factor-top">
                  <span class="factor-name">
                    {{ factor.label }}
                    <em class="factor-weight">{{ factor.weight }}%</em>
                  </span>
                  <span class="factor-score">{{ Math.round(factor.score) }}</span>
                </div>
                <div class="factor-track">
                  <div
                    class="factor-fill"
                    :style="{
                      width: `${Math.max(4, Math.min(100, factor.score))}%`,
                      backgroundColor: factorBarColor(factor.score),
                    }"
                  />
                </div>
                <div v-if="factor.detail" class="factor-detail">{{ factor.detail }}</div>
              </div>
            </div>
          </div>

          <p v-if="barometer.sentiment.summary" class="sentiment-summary">
            {{ barometer.sentiment.summary }}
          </p>

          <div class="pulse-grid">
            <div class="pulse-cell">
              <span class="pulse-label">两市成交额</span>
              <strong class="pulse-val">{{ formatAmount(barometer.breadth.totalAmount) }}</strong>
              <span class="pulse-sub" :class="toneClass(barometer.breadth.amountDeltaRatio)">
                较前日 {{ formatSignedPct(barometer.breadth.amountDeltaRatio, 1) }}
              </span>
            </div>
            <div class="pulse-cell">
              <span class="pulse-label">大盘主力净流入</span>
              <strong class="pulse-val" :class="toneClass(barometer.breadth.mainNetInflow)">
                {{ formatSignedAmount(barometer.breadth.mainNetInflow) }}
              </strong>
              <span class="pulse-sub">沪深两市主力资金</span>
            </div>
            <div class="pulse-cell">
              <span class="pulse-label">涨停 / 跌停</span>
              <strong class="pulse-val">
                <span class="tone-up">{{ barometer.breadth.ztCount }}</span>
                <span class="pulse-slash">/</span>
                <span class="tone-down">{{ barometer.breadth.dtCount }}</span>
              </strong>
              <span class="pulse-sub">
                强弱比 {{ barometer.breadth.dtCount > 0 ? (barometer.breadth.ztCount / barometer.breadth.dtCount).toFixed(1) : barometer.breadth.ztCount }}x
              </span>
            </div>
            <div class="pulse-cell">
              <span class="pulse-label">炸板 / 炸板率</span>
              <strong class="pulse-val">
                {{ barometer.breadth.zbCount }} 家 · {{ barometer.breadth.zbRate.toFixed(1) }}%
              </strong>
              <span class="pulse-sub">
                {{ barometer.breadth.zbRate >= 35 ? '分歧偏大' : barometer.breadth.zbRate >= 22 ? '温和换手' : '封板稳健' }}
              </span>
            </div>
          </div>
        </div>

        <div class="wb-card breadth-card">
          <header class="section-head">
            <div class="head-left">
              <span class="wb-section-title">全市场涨跌分布</span>
              <span class="meta-pill">活跃 {{ barometer.breadth.activeCount }} 只</span>
            </div>
            <span class="meta-muted">点击柱子跳转选股筛选</span>
          </header>

          <div class="breadth-ratio-wrap">
            <div class="breadth-ratio-nums">
              <span class="tone-up">上涨 <b>{{ barometer.breadth.upCount }}</b> ({{ breadthRatio.up }}%)</span>
              <span class="tone-flat">平盘 <b>{{ barometer.breadth.flatCount }}</b></span>
              <span class="tone-down">下跌 <b>{{ barometer.breadth.downCount }}</b> ({{ breadthRatio.down }}%)</span>
            </div>
            <div class="breadth-bar" aria-label="涨跌家数比例">
              <div class="breadth-bar-up" :style="{ width: `${breadthRatio.up}%` }" />
              <div class="breadth-bar-flat" :style="{ width: `${breadthRatio.flat}%` }" />
              <div class="breadth-bar-down" :style="{ width: `${breadthRatio.down}%` }" />
            </div>
          </div>

          <div class="dist-chart-wrap">
            <EChart
              v-if="distributionOption"
              :option="distributionOption"
              @chart-click="onDistributionClick"
            />
            <el-empty v-else description="暂无涨跌分布数据" :image-size="60" />
          </div>
        </div>
      </section>

      <!-- 3. 板块主线速览（领涨行业 / 领涨概念 / 主力净流入 Top 6） -->
      <section class="mainline-grid">
        <div class="wb-card mainline-card">
          <header class="section-head">
            <span class="wb-section-title">领涨行业 Top 6</span>
            <button type="button" class="link-more" @click="emit('jumpSectorsTab', 'industry')">
              <span>全部行业</span>
              <el-icon :size="11"><ArrowRight /></el-icon>
            </button>
          </header>
          <div v-if="barometer.leadIndustries?.length" class="sector-mini-list">
            <div
              v-for="(sec, idx) in barometer.leadIndustries.slice(0, 6)"
              :key="sec.code || sec.name"
              class="sector-mini-row"
              @click="emit('jumpSector', 'industry', sec)"
            >
              <span class="rank-num" :class="idx < 3 ? 'is-top' : ''">{{ idx + 1 }}</span>
              <span class="sec-name">{{ sec.name }}</span>
              <span class="sec-pct" :class="toneClass(sec.changePct)">
                {{ formatSignedPct(sec.changePct) }}
              </span>
              <button
                v-if="sec.leadCode"
                type="button"
                class="leader-chip"
                :title="`打开 ${sec.leadName} (${sec.leadCode}) 个股研究台`"
                @click.stop="emit('openStock', sec.leadCode)"
              >
                <span class="leader-name">{{ sec.leadName }}</span>
                <span :class="toneClass(sec.leadChangePct)">{{ formatSignedPct(sec.leadChangePct, 1) }}</span>
              </button>
            </div>
          </div>
          <el-empty v-else description="暂无行业数据" :image-size="48" />
        </div>

        <div class="wb-card mainline-card">
          <header class="section-head">
            <span class="wb-section-title">领涨概念 Top 6</span>
            <button type="button" class="link-more" @click="emit('jumpSectorsTab', 'concept')">
              <span>全部概念</span>
              <el-icon :size="11"><ArrowRight /></el-icon>
            </button>
          </header>
          <div v-if="barometer.leadConcepts?.length" class="sector-mini-list">
            <div
              v-for="(sec, idx) in barometer.leadConcepts.slice(0, 6)"
              :key="sec.code || sec.name"
              class="sector-mini-row"
              @click="emit('jumpSector', 'concept', sec)"
            >
              <span class="rank-num" :class="idx < 3 ? 'is-top' : ''">{{ idx + 1 }}</span>
              <span class="sec-name">{{ sec.name }}</span>
              <span class="sec-pct" :class="toneClass(sec.changePct)">
                {{ formatSignedPct(sec.changePct) }}
              </span>
              <button
                v-if="sec.leadCode"
                type="button"
                class="leader-chip"
                :title="`打开 ${sec.leadName} (${sec.leadCode}) 个股研究台`"
                @click.stop="emit('openStock', sec.leadCode)"
              >
                <span class="leader-name">{{ sec.leadName }}</span>
                <span :class="toneClass(sec.leadChangePct)">{{ formatSignedPct(sec.leadChangePct, 1) }}</span>
              </button>
            </div>
          </div>
          <el-empty v-else description="暂无概念数据" :image-size="48" />
        </div>

        <div class="wb-card mainline-card">
          <header class="section-head">
            <span class="wb-section-title">主力净流入 Top 6</span>
            <button type="button" class="link-more" @click="emit('jumpSectorsTab', 'industry')">
              <span>资金流谱</span>
              <el-icon :size="11"><ArrowRight /></el-icon>
            </button>
          </header>
          <div v-if="barometer.topInflowSectors?.length" class="sector-mini-list">
            <div
              v-for="(sec, idx) in barometer.topInflowSectors.slice(0, 6)"
              :key="`${sec.type}-${sec.code || sec.name}`"
              class="sector-mini-row"
              @click="emit('jumpSector', sec.type === 'concept' ? 'concept' : 'industry', sec)"
            >
              <span class="rank-num" :class="idx < 3 ? 'is-top' : ''">{{ idx + 1 }}</span>
              <span class="sec-name">
                {{ sec.name }}
                <em class="sec-kind">{{ sec.type === 'concept' ? '概' : '行' }}</em>
              </span>
              <span class="sec-pct" :class="toneClass(sec.netInflow)">
                {{ formatSignedAmount(sec.netInflow) }}
              </span>
              <button
                v-if="sec.leadCode"
                type="button"
                class="leader-chip"
                :title="`打开 ${sec.leadName} (${sec.leadCode}) 个股研究台`"
                @click.stop="emit('openStock', sec.leadCode)"
              >
                <span class="leader-name">{{ sec.leadName }}</span>
              </button>
            </div>
          </div>
          <el-empty v-else description="暂无资金流数据" :image-size="48" />
        </div>
      </section>

      <!-- 4. 底部双面板：涨停连板天梯 | 近 30 日情绪周期 × 两市成交额 -->
      <section class="twin-grid">
        <div class="wb-card ladder-card">
          <header class="section-head">
            <div class="head-left">
              <span class="wb-section-title">涨停连板天梯</span>
              <span class="meta-pill">展示 {{ barometer.limitUpLadder?.length ?? 0 }} 只</span>
            </div>
            <span class="meta-muted">点击标的直达研究台</span>
          </header>

          <div v-if="ladderGroups.length" class="ladder-list">
            <div v-for="group in ladderGroups" :key="group.days" class="ladder-tier">
              <div class="tier-badge-col">
                <span class="tier-badge" :class="group.days >= 3 ? 'is-high' : group.days === 2 ? 'is-mid' : 'is-base'">
                  {{ group.label }}
                </span>
                <span class="tier-count">{{ group.stocks.length }} 只</span>
              </div>
              <div class="tier-stocks">
                <button
                  v-for="stock in group.stocks"
                  :key="stock.code"
                  type="button"
                  class="ladder-stock-chip"
                  @click="emit('openStock', stock.code)"
                >
                  <div class="ls-top">
                    <span class="ls-name">{{ stock.name }}</span>
                    <span class="ls-code">{{ stock.code }}</span>
                  </div>
                  <div class="ls-meta">
                    <span v-if="stock.industry" class="ls-ind">{{ stock.industry }}</span>
                    <span v-if="stock.firstSealTime" class="ls-time">{{ stock.firstSealTime.slice(0, 5) }}封</span>
                    <span v-if="stock.openCount > 0" class="ls-open">炸{{ stock.openCount }}</span>
                  </div>
                </button>
              </div>
            </div>
          </div>
          <el-empty v-else description="当日暂无连板涨停标的" :image-size="56" />
        </div>

        <div class="wb-card history-card">
          <header class="section-head">
            <div class="head-left">
              <span class="wb-section-title">近 30 日情绪周期 × 两市成交额</span>
              <span v-if="barometer.history?.length" class="meta-pill">{{ barometer.history.length }} 交易日</span>
            </div>
            <span class="meta-muted">每日自动落库沉淀</span>
          </header>
          <div class="history-chart-wrap">
            <EChart v-if="historyOption" :option="historyOption" />
            <el-empty v-else description="暂无历史情绪沉淀，连续使用后自动形成周期曲线" :image-size="56" />
          </div>
        </div>
      </section>
    </template>
  </div>
</template>

<style scoped>
.barometer-tab {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.baro-error {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 12px;
  padding: 16px;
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
.warning-text {
  flex: 1;
  min-width: 0;
}
.warning-meta {
  flex-shrink: 0;
  font-family: ui-monospace, monospace;
  font-size: 11px;
  color: var(--c-muted);
}

.section-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 12px;
}
.head-left {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
  flex-wrap: wrap;
}
.meta-pill {
  padding: 1px 7px;
  border-radius: 999px;
  background: var(--c-fill);
  color: var(--c-muted);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}
.meta-muted {
  font-size: 11px;
  color: var(--c-placeholder);
  font-variant-numeric: tabular-nums;
}

/* 指数条 */
.index-section {
  padding: 14px 16px;
}
.toggle-global-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 4px 10px;
  border-radius: 7px;
  border: 1px solid var(--c-border);
  background: var(--c-surface-3);
  color: var(--c-secondary);
  font-size: 11.5px;
  font-weight: 500;
  cursor: pointer;
  transition: border-color 140ms ease, color 140ms ease;
}
.toggle-global-btn:hover {
  border-color: var(--c-border-strong);
  color: var(--c-strong);
}

.cn-index-grid {
  display: grid;
  grid-template-columns: repeat(6, minmax(0, 1fr));
  gap: 10px;
}
.index-card {
  display: flex;
  flex-direction: column;
  gap: 5px;
  padding: 10px 12px;
  border-radius: 9px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface);
  transition: border-color 140ms ease;
}
.index-card.is-up {
  border-top: 2px solid var(--c-danger);
}
.index-card.is-down {
  border-top: 2px solid var(--c-success);
}
.index-card.is-flat {
  border-top: 2px solid var(--c-border-strong);
}
.index-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
}
.index-name {
  font-size: 12px;
  font-weight: 600;
  color: var(--c-strong);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.index-pct {
  font-size: 12px;
  font-weight: 650;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}
.index-price {
  font-size: 19px;
  font-weight: 700;
  line-height: 1.2;
  font-family: 'Cascadia Mono', 'JetBrains Mono', Consolas, ui-monospace, monospace;
  font-variant-numeric: tabular-nums;
}
.index-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}
.foot-amount {
  color: var(--c-muted);
}

.global-strip {
  margin-top: 12px;
  padding-top: 11px;
  border-top: 1px dashed var(--c-divider);
  display: flex;
  align-items: center;
  gap: 10px;
}
.global-label {
  flex-shrink: 0;
  font-size: 11px;
  font-weight: 600;
  color: rgb(var(--ac-brand-400));
  letter-spacing: 0.04em;
  writing-mode: horizontal-tb;
}
.global-grid {
  flex: 1;
  min-width: 0;
  display: grid;
  grid-template-columns: repeat(7, minmax(0, 1fr));
  gap: 8px;
}
.global-chip {
  padding: 6px 8px;
  border-radius: 7px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-fill-faint);
  min-width: 0;
}
.global-chip-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 4px;
}
.global-name {
  font-size: 11px;
  color: var(--c-secondary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.global-pct {
  font-size: 11px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  flex-shrink: 0;
}
.global-price {
  margin-top: 2px;
  font-size: 12px;
  font-weight: 600;
  color: var(--c-strong);
  font-family: 'Cascadia Mono', Consolas, ui-monospace, monospace;
  font-variant-numeric: tabular-nums;
}

/* 双栏容器 */
.twin-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.12fr) minmax(0, 1fr);
  gap: 14px;
}

/* 情绪温度计卡 */
.sentiment-card,
.breadth-card,
.ladder-card,
.history-card {
  padding: 14px 16px;
  display: flex;
  flex-direction: column;
}
.sentiment-pill {
  padding: 2px 9px;
  border-radius: 999px;
  font-size: 11.5px;
  font-weight: 650;
  font-variant-numeric: tabular-nums;
}
.sentiment-body {
  display: grid;
  grid-template-columns: 185px minmax(0, 1fr);
  gap: 14px;
  align-items: center;
}
.gauge-col {
  display: flex;
  flex-direction: column;
  align-items: stretch;
  gap: 2px;
}
.gauge-wrap {
  height: 158px;
  width: 100%;
}
.gauge-scale {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 6px;
  font-size: 10px;
  font-family: 'Cascadia Mono', Consolas, ui-monospace, monospace;
  font-variant-numeric: tabular-nums;
  color: var(--c-placeholder);
}
.factors-wrap {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.factor-row {
  display: flex;
  flex-direction: column;
  gap: 3px;
}
.factor-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 11.5px;
}
.factor-name {
  color: var(--c-text);
  font-weight: 500;
}
.factor-weight {
  margin-left: 4px;
  font-style: normal;
  font-size: 10px;
  color: var(--c-placeholder);
}
.factor-score {
  font-family: 'Cascadia Mono', Consolas, ui-monospace, monospace;
  font-weight: 650;
  color: var(--c-strong);
  font-variant-numeric: tabular-nums;
}
.factor-track {
  height: 5px;
  border-radius: 999px;
  background: var(--c-fill);
  overflow: hidden;
}
.factor-fill {
  height: 100%;
  border-radius: 999px;
  transition: width 260ms ease;
}
.factor-detail {
  font-size: 10.5px;
  color: var(--c-muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.sentiment-summary {
  margin: 10px 0 0;
  padding: 7px 10px;
  border-radius: 7px;
  background: var(--c-fill-faint);
  border: 1px solid var(--c-border-soft);
  font-size: 12px;
  color: var(--c-secondary);
}

.pulse-grid {
  margin-top: 12px;
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 8px;
}
.pulse-cell {
  display: flex;
  flex-direction: column;
  gap: 3px;
  padding: 9px 10px;
  border-radius: 8px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface);
}
.pulse-label {
  font-size: 10.5px;
  color: var(--c-muted);
}
.pulse-val {
  font-size: 14px;
  font-weight: 700;
  color: var(--c-strong);
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}
.pulse-slash {
  margin: 0 3px;
  color: var(--c-placeholder);
  font-weight: 400;
}
.pulse-sub {
  font-size: 10.5px;
  color: var(--c-muted);
  font-variant-numeric: tabular-nums;
}

/* 7档涨跌分布 */
.breadth-ratio-wrap {
  margin-bottom: 8px;
}
.breadth-ratio-nums {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 11.5px;
  margin-bottom: 5px;
  font-variant-numeric: tabular-nums;
}
.breadth-bar {
  display: flex;
  height: 7px;
  border-radius: 999px;
  overflow: hidden;
  background: var(--c-fill);
  gap: 2px;
}
.breadth-bar-up {
  background: var(--c-danger);
}
.breadth-bar-flat {
  background: var(--c-placeholder);
}
.breadth-bar-down {
  background: var(--c-success);
}
.dist-chart-wrap {
  flex: 1;
  min-height: 240px;
}

/* 主线速览三联卡 */
.mainline-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 14px;
}
.mainline-card {
  padding: 14px 15px;
}
.link-more {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  border: 0;
  background: transparent;
  color: var(--c-muted);
  font-size: 11.5px;
  cursor: pointer;
  padding: 2px 5px;
  border-radius: 5px;
  transition: background-color 140ms ease, color 140ms ease;
}
.link-more:hover {
  background: var(--c-hover);
  color: rgb(var(--ac-brand-400));
}

.sector-mini-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.sector-mini-row {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 8px;
  border-radius: 8px;
  cursor: pointer;
  transition: background-color 140ms ease;
}
.sector-mini-row:hover {
  background: var(--c-hover);
}
.rank-num {
  width: 18px;
  height: 18px;
  border-radius: 5px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  font-size: 10.5px;
  font-weight: 700;
  font-family: ui-monospace, monospace;
  background: var(--c-fill);
  color: var(--c-muted);
}
.rank-num.is-top {
  background: rgba(240, 163, 42, 0.16);
  color: rgb(var(--ac-brand-400));
}
.sec-name {
  flex: 1;
  min-width: 0;
  font-size: 12.5px;
  font-weight: 550;
  color: var(--c-strong);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.sec-kind {
  margin-left: 4px;
  padding: 0 4px;
  border-radius: 3px;
  background: var(--c-fill);
  color: var(--c-muted);
  font-style: normal;
  font-size: 9.5px;
  font-weight: 500;
}
.sec-pct {
  flex-shrink: 0;
  font-size: 12px;
  font-weight: 650;
  font-variant-numeric: tabular-nums;
}
.leader-chip {
  flex-shrink: 0;
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 2px 7px;
  border-radius: 6px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface);
  color: var(--c-secondary);
  font-size: 11px;
  cursor: pointer;
  transition: border-color 140ms ease, color 140ms ease;
}
.leader-chip:hover {
  border-color: rgb(var(--ac-brand-400));
  color: var(--c-strong);
}
.leader-name {
  max-width: 56px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

/* 连板天梯 */
.ladder-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.ladder-tier {
  display: grid;
  grid-template-columns: 74px minmax(0, 1fr);
  gap: 10px;
  align-items: start;
  padding-bottom: 10px;
  border-bottom: 1px solid var(--c-border-soft);
}
.ladder-tier:last-child {
  padding-bottom: 0;
  border-bottom: 0;
}
.tier-badge-col {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 3px;
}
.tier-badge {
  padding: 2px 8px;
  border-radius: 6px;
  font-size: 11.5px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}
.tier-badge.is-high {
  background: rgba(240, 85, 107, 0.16);
  color: var(--c-danger);
}
.tier-badge.is-mid {
  background: rgba(240, 163, 42, 0.16);
  color: rgb(var(--ac-brand-400));
}
.tier-badge.is-base {
  background: var(--c-fill);
  color: var(--c-secondary);
}
.tier-count {
  font-size: 10.5px;
  color: var(--c-placeholder);
  padding-left: 2px;
}
.tier-stocks {
  display: flex;
  flex-wrap: wrap;
  gap: 7px;
}
.ladder-stock-chip {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 6px 9px;
  border-radius: 8px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface);
  text-align: left;
  cursor: pointer;
  transition: border-color 140ms ease, background-color 140ms ease;
}
.ladder-stock-chip:hover {
  border-color: rgb(var(--ac-brand-400));
  background: var(--c-surface-3);
}
.ls-top {
  display: flex;
  align-items: baseline;
  gap: 5px;
}
.ls-name {
  font-size: 12px;
  font-weight: 600;
  color: var(--c-strong);
}
.ls-code {
  font-size: 10.5px;
  color: var(--c-placeholder);
  font-family: ui-monospace, monospace;
}
.ls-meta {
  display: flex;
  align-items: center;
  gap: 5px;
  font-size: 10.5px;
  color: var(--c-muted);
}
.ls-ind {
  max-width: 72px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.ls-time {
  font-family: ui-monospace, monospace;
  color: var(--c-secondary);
}
.ls-open {
  padding: 0 4px;
  border-radius: 4px;
  background: rgba(240, 163, 42, 0.15);
  color: var(--c-warning);
}

/* 30 日历史周期 */
.history-chart-wrap {
  flex: 1;
  min-height: 265px;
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

@media (max-width: 1280px) {
  .cn-index-grid {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
  .global-grid {
    grid-template-columns: repeat(4, minmax(0, 1fr));
  }
}

@media (max-width: 1080px) {
  .twin-grid,
  .mainline-grid {
    grid-template-columns: 1fr;
  }
  .pulse-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 720px) {
  .cn-index-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .global-strip {
    flex-direction: column;
    align-items: stretch;
  }
  .global-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .sentiment-body {
    grid-template-columns: 1fr;
  }
}
</style>

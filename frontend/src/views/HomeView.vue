<script setup lang="ts">
/**
 * 系统仪表盘（原「概览 / 工作台首页」）。
 *
 * 数据来自 Go 侧 GetDashboard() 一次聚合：系统运行、榜单、监听端口、GPU 实时指标。
 * 页面按「状态带 → 每日诗（默认 1–2 句经典句，可展开全诗）→ 首屏核心（待办与 AI 新闻并列）
 * → 打卡与正在播放 → 股市晴雨表 → 数据概览 → 榜单图表 → 运行环境 → 页脚摘要」组织，
 * 确保待办与新闻默认落在一屏可视区；任一模块采集失败只让对应区域降级，不让整页白屏。
 *
 * 保留约束：正在播放卡与榜单日历热力图沿用原组件 / 原口径，不做语义改造。
 * 轮询纪律：setTimeout 链 + inFlight 防叠加 + offsetParent 可见性判断，
 * 离开页面即停，避免上一次请求没回来时叠加。任务/打卡卡自带一次性加载与事件刷新，
 * 不进入 10 秒轮询。
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'

import { useTabActive } from '@/composables/useTabActive'

import EChart from '@/components/baili-work/EChart.vue'
import PoemCard from '@/components/baili-work/PoemCard.vue'
import DashboardTodoCard from '@/components/baili-work/DashboardTodoCard.vue'
import DashboardCheckinCard from '@/components/baili-work/DashboardCheckinCard.vue'
import DashboardCountdownCard from '@/components/baili-work/DashboardCountdownCard.vue'
import DashboardAINewsCard from '@/components/baili-work/DashboardAINewsCard.vue'
import DashboardStockCard from '@/components/baili-work/DashboardStockCard.vue'
import DashboardHealthCard from '@/components/baili-work/DashboardHealthCard.vue'
import NowPlayingCard from '@/components/NowPlayingCard.vue'
import { fetchDashboard, isWailsRuntime, logger } from '@/api/backend'
import { getDateLocale, useI18n } from '@/i18n'
import { useNavigationStore } from '@/stores/navigation'
import type { EChartsCoreOption } from 'echarts/core'
import type { Dashboard, DashboardCount } from '@/types/dashboard'
import type { TabItem } from '@/types/tab'
import { useChartColors } from '@/utils/chartColors'
import {
  fmtUptime,
  formatClockTime,
  parseServerTime,
  snapshotFreshness,
} from '@/utils/dashboard-clock'
import { describeLunarDay } from '@/utils/lunar-calendar'

defineProps<{ tab?: TabItem }>()

const navStore = useNavigationStore()
const { t, locale } = useI18n()
const showAINewsCard = computed(() => !!navStore.findByViewKey('ainews-feed'))
const showCountdownCard = computed(() => !!navStore.findByViewKey('todo-countdown'))
const showStockCard = computed(() => !!navStore.findByViewKey('invest-market'))
const showHealthCard = computed(() => !!navStore.findByViewKey('health-overview'))

// ---------------------------------------------------------------------------
// 常量与工具
// ---------------------------------------------------------------------------

const POLL_MS = 10_000

// 图表配色随主题切换（canvas 读不到 CSS 变量，改用 JS 调色板）
const colors = useChartColors()
const PALETTE = computed(() => colors.value.palette)
const LABEL = computed(() => colors.value.label)
const TEXT = computed(() => colors.value.text)
const AXIS = computed(() => colors.value.axis)
const SPLIT = computed(() => colors.value.split)
const TOOLTIP = computed(() => colors.value.tooltip)

/** ECharts 的 series 是字面量联合类型，统一用断言收口 */
type RawOption = Record<string, unknown>
function opt(o: RawOption): EChartsCoreOption {
  return o as unknown as EChartsCoreOption
}

function alpha(hex: string, a: number): string {
  const h = hex.replace('#', '')
  const full = h.length === 3 ? h.replace(/(.)/g, '$1$1') : h
  const n = Number.parseInt(full, 16)
  return `rgba(${(n >> 16) & 255},${(n >> 8) & 255},${n & 255},${a})`
}

function fmtNum(v: number): string {
  return Number(v ?? 0).toLocaleString(getDateLocale())
}

function shortText(s: string, n: number): string {
  return s.length > n ? `${s.slice(0, n - 1)}…` : s
}

function has(arr: unknown): boolean {
  return Array.isArray(arr) && arr.length > 0
}

function shiftDate(dateStr: string, days: number): string {
  const d = new Date(`${dateStr}T00:00:00`)
  d.setDate(d.getDate() - days)
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${d.getFullYear()}-${m}-${day}`
}

// ---------------------------------------------------------------------------
// 图表 option 工厂
// ---------------------------------------------------------------------------

function base(): EChartsCoreOption {
  return opt({
    animationDuration: 360,
    textStyle: {
      fontFamily: "'Segoe UI Variable', 'Segoe UI', 'PingFang SC', 'Microsoft YaHei UI', system-ui, sans-serif",
      color: TEXT.value,
    },
    tooltip: {
      ...TOOLTIP.value,
      trigger: 'axis',
      axisPointer: { type: 'shadow', shadowStyle: { color: colors.value.axisShadow } },
    },
  })
}

function catXAxis(data: string[], rotate = 0, interval: number | 'auto' = 'auto') {
  return {
    type: 'category',
    data,
    axisLine: { lineStyle: { color: AXIS.value } },
    axisTick: { show: false },
    axisLabel: { color: LABEL.value, fontSize: 10, rotate, interval, hideOverlap: true },
    splitLine: { show: false },
  }
}

function catYAxis(data: string[]) {
  return {
    type: 'category',
    data,
    axisLine: { lineStyle: { color: AXIS.value } },
    axisTick: { show: false },
    axisLabel: { color: LABEL.value, fontSize: 10, hideOverlap: true },
    splitLine: { show: false },
  }
}

function valueAxis(name = '', fmt?: (v: number) => string) {
  return {
    type: 'value',
    name,
    nameTextStyle: { color: LABEL.value, fontSize: 10, padding: [0, 0, 0, 4] },
    axisLine: { show: false },
    axisTick: { show: false },
    axisLabel: fmt
      ? { color: LABEL.value, fontSize: 10, formatter: fmt }
      : { color: LABEL.value, fontSize: 10 },
    splitLine: { lineStyle: { color: SPLIT.value, type: 'dashed' } },
  }
}

function barGradient(c: string) {
  return {
    type: 'linear', x: 0, y: 0, x2: 1, y2: 0,
    colorStops: [{ offset: 0, color: alpha(c, 0.32) }, { offset: 1, color: c }],
  }
}

/** 横向条形：数值从大到小自上而下 */
function hBarOption(items: DashboardCount[]): EChartsCoreOption {
  const list = items.toReversed()
  const valueText = (v: number): string => fmtNum(v)
  return opt({
    ...(base() as unknown as RawOption),
    grid: { left: 8, right: 48, top: 10, bottom: 6, containLabel: true },
    xAxis: valueAxis(),
    yAxis: catYAxis(list.map((i) => shortText(i.name, 20))),
    tooltip: {
      ...TOOLTIP.value,
      trigger: 'axis',
      axisPointer: { type: 'shadow' },
      valueFormatter: valueText,
    },
    series: [{
      type: 'bar',
      barMaxWidth: 14,
      animationDelay: (i: number) => 40 + i * 34,
      animationEasing: 'cubicOut',
      data: list.map((i, k) => ({
        value: i.value,
        itemStyle: { color: barGradient(PALETTE.value[k % PALETTE.value.length]), borderRadius: [0, 3, 3, 0] },
      })),
      label: {
        show: true, position: 'right', color: TEXT.value, fontSize: 10,
        formatter: (p: { value: number }) => valueText(p.value),
      },
    }],
  })
}

/** 每日趋势：平滑折线 + 渐变面积，峰值单独标记 */
function trendLineOption(items: DashboardCount[]): EChartsCoreOption {
  let peak = 0
  items.forEach((it, i) => {
    if (it.value > items[peak].value) peak = i
  })
  const peakItem = items[peak]
  return opt({
    ...(base() as unknown as RawOption),
    grid: { left: 8, right: 20, top: 28, bottom: 8, containLabel: true },
    xAxis: catXAxis(items.map((i) => i.name.slice(5)), 0, Math.max(0, Math.floor(items.length / 6))),
    yAxis: valueAxis(t('home.chart.entriesAxis')),
    tooltip: { ...TOOLTIP.value, trigger: 'axis', axisPointer: { type: 'line', lineStyle: { color: AXIS.value } } },
    series: [{
      type: 'line', smooth: true, showSymbol: false, symbolSize: 6,
      data: items.map((i) => i.value),
      lineStyle: { color: colors.value.brand, width: 2 },
      itemStyle: { color: colors.value.brand },
      areaStyle: {
        color: {
          type: 'linear', x: 0, y: 0, x2: 0, y2: 1,
          colorStops: [
            { offset: 0, color: alpha(colors.value.brand, 0.34) },
            { offset: 1, color: alpha(colors.value.brand, 0.01) },
          ],
        },
      },
      markPoint: {
        symbol: 'circle',
        symbolSize: 7,
        data: [{ coord: [peakItem.name.slice(5), peakItem.value], value: peakItem.value }],
        itemStyle: {
          color: colors.value.brand,
          borderColor: colors.value.surface,
          borderWidth: 2,
          shadowBlur: 10,
          shadowColor: alpha(colors.value.brand, 0.55),
        },
        label: {
          show: true,
          position: 'top',
          distance: 8,
          color: colors.value.brand,
          fontSize: 10,
          fontWeight: 600,
          formatter: (p: { value: number }) => fmtNum(p.value),
        },
      },
    }],
  })
}

/**
 * 日历热力图：近一年，每天上榜条目数。
 * 补齐整年日期（无明细的日记 0）才能让 calendar 画出完整的周×日网格。
 * 与「每日上榜条目趋势」同源（DashboardTrend.daily），是同一份数据的两种视图。
 */
function calendarOption(items: DashboardCount[]): EChartsCoreOption {
  const end = items[items.length - 1].name
  const start = shiftDate(end, 364)
  const maxV = Math.max(1, ...items.map((i) => i.value))
  const lookup = new Map(items.map((i) => [i.name, i.value]))
  const cells: [string, number][] = []
  const cur = new Date(`${start}T00:00:00`)
  const last = new Date(`${end}T00:00:00`)
  while (cur.getTime() <= last.getTime()) {
    const key = `${cur.getFullYear()}-${String(cur.getMonth() + 1).padStart(2, '0')}-${String(cur.getDate()).padStart(2, '0')}`
    cells.push([key, lookup.get(key) ?? 0])
    cur.setDate(cur.getDate() + 1)
  }
  return opt({
    ...(base() as unknown as RawOption),
    tooltip: {
      ...TOOLTIP.value, trigger: 'item',
      formatter: (p: { value: [string, number] }) =>
        t('home.chart.calendarTip', { date: p.value[0], count: fmtNum(p.value[1]) }),
    },
    visualMap: {
      min: 0, max: maxV, calculable: false, orient: 'horizontal',
      left: 'center', bottom: 2, itemWidth: 9, itemHeight: 150,
      textStyle: { color: LABEL.value, fontSize: 9 },
      inRange: { color: [colors.value.heat[0], colors.value.heat[1], colors.value.heat[2], colors.value.heat[3], colors.value.brand, colors.value.heat[5]] },
    },
    calendar: {
      range: [start, end], cellSize: ['auto', 20],
      left: 36, right: 18, top: 26, bottom: 42,
      itemStyle: { color: colors.value.surface2, borderColor: colors.value.borderSoft, borderWidth: 1 },
      yearLabel: { show: false },
      monthLabel: {
        color: LABEL.value,
        fontSize: 10,
        nameMap: locale.value === 'en' ? 'en' : locale.value === 'ja' ? ['1月', '2月', '3月', '4月', '5月', '6月', '7月', '8月', '9月', '10月', '11月', '12月'] : 'cn',
      },
      dayLabel: {
        color: LABEL.value,
        fontSize: 9,
        firstDay: 1,
        nameMap: locale.value === 'en' ? 'en' : locale.value === 'ja' ? ['日', '月', '火', '水', '木', '金', '土'] : 'cn',
      },
      splitLine: { show: false },
    },
    series: [{
      type: 'heatmap', coordinateSystem: 'calendar',
      data: cells,
      itemStyle: { borderColor: colors.value.surface, borderWidth: 1, borderRadius: 2 },
      emphasis: { itemStyle: { borderColor: colors.value.brand, borderWidth: 1 } },
    }],
  })
}

// ---------------------------------------------------------------------------
// 数据拉取与可见性轮询
// ---------------------------------------------------------------------------

const rootRef = ref<HTMLElement | null>(null)
const data = ref<Dashboard | null>(null)
const loading = ref(false)
const error = ref('')
const autoRefresh = ref(true)
const previewMode = !isWailsRuntime()

let disposed = false
let inFlight = false
let timer: number | undefined

/**
 * 状态带时钟：以最近一次后端快照为基准，由本地 1 秒计数器推进。
 * 时间与运行时长都不等待 10 秒轮询才跳字；轮询只负责校准基准，避免长时间漂移。
 */
const nowMs = ref(Date.now())
const clockBase = ref<{ ms: number; at: number } | null>(null)
const uptimeBase = ref<{ sec: number; at: number } | null>(null)
let clockTimer: number | undefined

function isVisible(): boolean {
  if (!tabActive.value) return false
  if (document.visibilityState === 'hidden') return false
  return rootRef.value !== null && rootRef.value.offsetParent !== null
}

function startTimers(): void {
  if (!clockTimer) {
    nowMs.value = Date.now()
    clockTimer = window.setInterval(() => {
      nowMs.value = Date.now()
    }, 1000)
  }
  if (!timer) {
    timer = window.setTimeout(loop, POLL_MS)
  }
}

function stopTimers(): void {
  if (timer) {
    window.clearTimeout(timer)
    timer = undefined
  }
  if (clockTimer) {
    window.clearInterval(clockTimer)
    clockTimer = undefined
  }
}

const tabActive = useTabActive((active) => {
  if (disposed) return
  if (active) {
    startTimers()
    if (autoRefresh.value) void tick()
  } else {
    stopTimers()
  }
})

async function tick(): Promise<void> {
  if (inFlight) return
  inFlight = true
  loading.value = true
  try {
    if (!isWailsRuntime()) {
      if (import.meta.env.DEV) {
        const mod = await import('@/api/preview-dashboard')
        data.value = mod.previewDashboard()
      } else {
        throw new Error(t('home.previewError'))
      }
    } else {
      data.value = await fetchDashboard()
    }
    const snapshot = data.value
    if (snapshot) {
      const at = Date.now()
      clockBase.value = { ms: parseServerTime(snapshot.generatedAt) ?? at, at }
      uptimeBase.value = { sec: Math.max(0, snapshot.system.uptimeSec ?? 0), at }
    }
    error.value = ''
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
    logger.error('采集仪表盘数据失败', error.value)
  } finally {
    loading.value = false
    inFlight = false
  }
}

async function loop(): Promise<void> {
  timer = undefined
  if (disposed || !tabActive.value) return
  if (autoRefresh.value && isVisible()) await tick()
  if (disposed || !tabActive.value) return
  timer = window.setTimeout(loop, POLL_MS)
}

onMounted(() => {
  startTimers()
  void tick()
})

onBeforeUnmount(() => {
  disposed = true
  stopTimers()
})

// 页脚只需要自身 PID；CPU / 内存 / 显存读数由底部状态栏独立采集展示。
const selfPid = computed(() => data.value?.self.pid ?? 0)

const warnings = computed<string[]>(() => {
  const list = [...(data.value?.warnings ?? [])]
  if (previewMode && import.meta.env.DEV) {
    list.unshift(t('home.previewNotice'))
  }
  return list
})

const liveState = computed(() => {
  if (error.value) return 'error'
  return autoRefresh.value ? 'live' : 'idle'
})

const liveLabel = computed(() => {
  if (error.value) return t('home.state.error')
  return autoRefresh.value ? t('home.state.live') : t('home.state.paused')
})

const healthLabel = computed(() => {
  if (error.value) return t('home.state.error')
  if (warnings.value.length) return t('home.health.degraded', { count: warnings.value.length })
  return t('home.health.ok')
})

// ---------------------------------------------------------------------------
// 状态带：异常优先，运行时长与数据新鲜度同屏
// ---------------------------------------------------------------------------

/** 时钟每秒推进；农历按日期缓存，避免每秒重复计算 */
const currentClock = computed(() => {
  if (!clockBase.value) return data.value?.generatedAt || '——'
  return formatClockTime(clockBase.value.ms + Math.max(0, nowMs.value - clockBase.value.at))
})

const todayKey = computed(() => currentClock.value.slice(0, 10))

const lunarText = computed(() => {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(todayKey.value)) return ''
  const dateObj = new Date(`${todayKey.value}T00:00:00`)
  if (locale.value === 'zh-CN') return describeLunarDay(dateObj)
  return dateObj.toLocaleDateString(getDateLocale(), {
    weekday: 'short',
    month: 'short',
    day: 'numeric',
  })
})

const currentUptime = computed(() => {
  if (!uptimeBase.value) return '—'
  const elapsed = Math.max(0, Math.floor((nowMs.value - uptimeBase.value.at) / 1000))
  return fmtUptime(uptimeBase.value.sec + elapsed, locale.value)
})

const pulse = computed(() => {
  const d = data.value
  if (!d) return null
  const freshness = snapshotFreshness(d.trend.latestDate, todayKey.value, locale.value)
  return {
    clock: currentClock.value,
    lunar: lunarText.value,
    uptime: currentUptime.value,
    latestDate: d.trend.latestDate ? d.trend.latestDate.slice(5) : '—',
    freshness: freshness.label,
    stale: freshness.stale,
  }
})

// ---------------------------------------------------------------------------
// 指标行：四项口径明确的核心读数，取代原六张装饰性 KPI 卡
// ---------------------------------------------------------------------------

const metrics = computed(() => {
  const d = data.value
  if (!d) return []
  const tData = d.trend
  const coverage =
    tData.totalRepos > 0
      ? t('home.metric.coverage', { pct: ((tData.profiledZh / tData.totalRepos) * 100).toFixed(1) })
      : t('home.metric.coveragePending')
  return [
    { key: 'repos', label: t('home.metric.repos'), value: fmtNum(tData.totalRepos), note: t('home.metric.reposNote') },
    { key: 'new', label: t('home.metric.new'), value: fmtNum(tData.newCount), note: t('home.metric.newNote') },
    { key: 'zh', label: t('home.metric.zh'), value: fmtNum(tData.profiledZh), note: coverage },
    {
      key: 'days',
      label: t('home.metric.days'),
      value: fmtNum(tData.snapshotDays),
      note: t('home.metric.until', { date: tData.latestDate ? tData.latestDate.slice(5) : '—' }),
    },
  ]
})

// ---------------------------------------------------------------------------
// 运行环境：端口与 GPU 的紧凑状态瓦片，不新增后端字段
// ---------------------------------------------------------------------------

const runtimeTiles = computed(() => {
  const d = data.value
  if (!d) return []
  const p = d.ports
  const g = d.gpu
  const tcp = p.protocol.find((i) => i.name === 'TCP')?.value ?? 0
  const udp = p.protocol.find((i) => i.name === 'UDP')?.value ?? 0
  const protocolTotal = tcp + udp
  const tcpRatio = protocolTotal > 0 ? Math.round((tcp / protocolTotal) * 100) : 0
  return [
    {
      key: 'ports',
      label: t('home.ports.label'),
      value: fmtNum(p.uniquePorts),
      note: p.available
        ? t('home.ports.note', { total: p.total, procs: p.processes })
        : p.message || t('home.ports.unavailable'),
      detail: protocolTotal > 0 ? `TCP ${tcpRatio}% · UDP ${100 - tcpRatio}%` : t('home.ports.noProto'),
      ratio: tcpRatio,
      tone: 'strong' as const,
      ok: p.available,
    },
    {
      key: 'gpu',
      label: 'GPU',
      value: g.available ? `${g.gpuPercent.toFixed(1)}%` : 'N/A',
      note: g.available ? shortText(g.deviceName, 22) : shortText(g.message || t('common.unavailable'), 22),
      detail: g.available ? t('home.gpu.ok') : t('home.gpu.noCounter'),
      ratio: g.available ? Math.min(100, Math.max(0, g.gpuPercent)) : 0,
      tone: 'secondary' as const,
      ok: g.available,
    },
  ]
})

// ---------------------------------------------------------------------------
// 榜单图表：日历全宽，趋势与语言并列
// ---------------------------------------------------------------------------

interface ChartCard {
  key: string
  title: string
  hint?: string
  span?: boolean
  height: number
  option?: EChartsCoreOption | null
  empty?: string
}

interface ChartGroup {
  key: string
  title: string
  caption: string
  cards: ChartCard[]
}

function card(
  key: string,
  title: string,
  option: EChartsCoreOption | null,
  height = 230,
  hint = '',
  span = false,
  empty = t('common.noData'),
): ChartCard {
  return { key, title, option, height, hint, span, empty }
}

const chartGroups = computed<ChartGroup[]>(() => {
  const d = data.value
  if (!d) return []
  const tData = d.trend
  const trendEmpty = tData.loadError || t('home.chart.trendEmpty')
  return [
    {
      key: 'trend',
      title: t('home.chart.groupTitle'),
      caption: t('home.chart.groupCaption'),
      cards: [
        card(
          'calendar',
          t('home.chart.calendarTitle'),
          has(tData.daily) ? calendarOption(tData.daily) : null,
          210,
          t('home.chart.calendarHint'),
          true,
          trendEmpty,
        ),
        card(
          'daily',
          t('home.chart.dailyTitle'),
          has(tData.daily) ? trendLineOption(tData.daily) : null,
          220,
          t('home.chart.dailyHint'),
          false,
          trendEmpty,
        ),
        card(
          'lang',
          t('home.chart.langTitle'),
          has(tData.languages) ? hBarOption(tData.languages) : null,
          230,
          '',
          false,
          trendEmpty,
        ),
      ],
    },
  ]
})
</script>

<template>
  <div ref="rootRef" class="flex h-full min-h-0 flex-col">
    <!-- 顶栏：单行紧凑结构，把纵向空间留给首屏的每日诗、待办与新闻 -->
    <header class="shrink-0 border-b border-c-border-soft bg-c-surface px-5 py-2.5">
      <div class="flex flex-wrap items-center justify-between gap-2.5">
        <div class="flex min-w-0 flex-wrap items-center gap-x-2.5 gap-y-1">
          <h1 class="font-display text-[14.5px] font-semibold tracking-tight text-c-strong">{{ t('home.title') }}</h1>
          <span class="h-3 w-px bg-c-divider" />
          <span class="flex items-center gap-1.5 text-[11px] text-c-muted">
            <span class="live-dot" :data-state="liveState" />
            <span class="tracking-wide">{{ liveLabel }}</span>
          </span>
          <span class="hidden h-3 w-px bg-c-divider sm:inline-block" />
          <span class="hidden text-[11px] text-c-muted sm:inline">{{ t('home.subtitle') }}</span>
        </div>

        <div
          class="flex shrink-0 items-center gap-2.5 rounded-lg border border-c-border-soft bg-c-surface-2 py-1 pl-2.5 pr-2"
        >
          <el-switch v-model="autoRefresh" size="small" />
          <span class="text-[11px] leading-none" :class="autoRefresh ? 'text-c-secondary' : 'text-c-placeholder'">
            {{ t('home.autoRefresh') }}
          </span>
          <span class="h-3.5 w-px bg-c-divider" />
          <button
            type="button"
            class="flex items-center gap-1 rounded-md px-1.5 py-1 text-[11px] leading-none text-c-muted transition-colors duration-150 hover:bg-c-fill-faint hover:text-c-strong disabled:cursor-progress"
            :disabled="loading"
            :title="t('home.refreshTip')"
            @click="tick()"
          >
            <el-icon class="text-[12px]" :class="loading ? 'is-loading' : ''"><Refresh /></el-icon>
            <span>{{ t('common.refresh') }}</span>
          </button>
        </div>
      </div>
    </header>

    <!-- 主体 -->
    <div class="min-h-0 flex-1 overflow-y-auto px-5 py-3">
      <el-alert v-if="error" class="mb-3" type="error" :closable="false" :title="error" show-icon />
      <div v-if="warnings.length" class="mb-3 space-y-2">
        <el-alert
          v-for="(w, i) in warnings"
          :key="i"
          type="warning"
          :closable="false"
          :title="w"
          show-icon
        />
      </div>

      <div
        v-if="!data"
        class="wb-panel flex h-64 items-center justify-center text-sm text-c-placeholder"
      >
        {{ loading ? t('home.loadingData') : t('home.noDataRetry') }}
      </div>

      <template v-else>
        <!-- 一、状态带：异常优先 -->
        <section v-if="pulse" class="status-strip rise" :style="'--i: 0'">
          <div class="flex min-w-0 flex-wrap items-center gap-x-3 gap-y-1">
            <span class="flex items-center gap-1.5">
              <span class="live-dot" :data-state="liveState" />
              <span class="text-[12px] font-medium" :class="error || warnings.length ? 'text-c-warning' : 'text-c-strong'">
                {{ healthLabel }}
              </span>
            </span>
            <span class="h-3 w-px bg-c-divider" />
            <span class="font-mono text-[11px] tabular-nums text-c-secondary">{{ pulse.clock }}</span>
            <span class="h-3 w-px bg-c-divider" />
            <span class="text-[11px] text-c-secondary">{{ pulse.lunar }}</span>
          </div>
          <div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-[11px] text-c-muted">
            <span>{{ t('home.uptime') }} <span class="font-mono tabular-nums text-c-secondary">{{ pulse.uptime }}</span></span>
            <span class="h-3 w-px bg-c-divider" />
            <span>{{ t('home.latestSnapshot') }} <span class="font-mono tabular-nums text-c-secondary">{{ pulse.latestDate }}</span></span>
            <span class="h-3 w-px bg-c-divider" />
            <span :class="pulse.stale ? 'text-c-warning' : ''">{{ pulse.freshness }}</span>
          </div>
        </section>

        <!-- 二、每日诗：默认紧凑展示 1–2 句经典句，点击可展开全诗，不跟随 10 秒轮询 -->
        <div class="mt-2.5">
          <PoemCard />
        </div>

        <!-- 二·续、临期倒计时：有 7 天内 / 进入提醒窗口 / 置顶项时自动呈现，无则完全隐藏不占位 -->
        <DashboardCountdownCard v-if="showCountdownCard" />

        <!-- 三、首屏核心：未完成任务与 AI 新闻并列置于一屏黄金位置（新闻模块关闭时自动回退为任务 + 打卡） -->
        <section
          v-if="showAINewsCard"
          class="mt-2.5 grid grid-cols-1 items-stretch gap-3 lg:grid-cols-2"
        >
          <DashboardTodoCard />
          <DashboardAINewsCard />
        </section>
        <section
          v-else
          class="mt-2.5 grid grid-cols-1 items-stretch gap-3 md:grid-cols-2"
        >
          <DashboardTodoCard />
          <DashboardCheckinCard />
        </section>

        <!-- 四、日常打卡与正在播放卡：紧随核心区，保留正在播放卡原组件与原语义 -->
        <section
          v-if="showAINewsCard"
          class="mt-2.5 grid grid-cols-1 items-stretch gap-3 lg:grid-cols-2"
        >
          <DashboardCheckinCard />
          <NowPlayingCard class="h-full" />
        </section>
        <div v-else class="mt-2.5">
          <NowPlayingCard />
        </div>

        <!-- 四·续、股市晴雨表速览与健康守护：按模块开关按需展示，不跟随 10 秒轮询 -->
        <div v-if="showStockCard" class="mt-3">
          <DashboardStockCard />
        </div>
        <div v-if="showHealthCard" class="mt-3">
          <DashboardHealthCard />
        </div>

        <!-- 五、指标行：四项核心读数 -->
        <section class="mt-3 grid grid-cols-2 gap-3 md:grid-cols-4">
          <div
            v-for="(m, i) in metrics"
            :key="m.key"
            class="metric-tile rise"
            :style="`--i: ${i + 1}`"
          >
            <p class="text-[11px] text-c-muted">{{ m.label }}</p>
            <p class="mt-1 font-mono text-[22px] font-medium leading-none tabular-nums text-c-strong">{{ m.value }}</p>
            <p class="mt-1.5 text-[10px] text-c-placeholder">{{ m.note }}</p>
          </div>
        </section>

        <!-- 六、榜单图表：日历全宽，趋势与语言并列（低于首屏启用 content-visibility: auto） -->
        <div v-for="group in chartGroups" :key="group.key" class="wb-cv-auto mt-4">
          <div class="mb-2 flex items-baseline justify-between gap-2 border-b border-c-border-soft pb-1.5">
            <h2 class="wb-section-title">{{ group.title }}</h2>
            <span class="text-[10px] text-c-placeholder">{{ group.caption }}</span>
          </div>

          <div class="grid grid-cols-1 gap-3 xl:grid-cols-2">
            <section
              v-for="(c, i) in group.cards"
              :key="c.key"
              class="chart-card group flex min-w-0 flex-col rounded-xl border border-c-border-soft bg-c-surface px-3 pb-2 pt-3"
              :class="c.span ? 'xl:col-span-2' : ''"
              :style="`--i: ${i}`"
            >
              <div class="flex shrink-0 items-baseline justify-between gap-2 px-1">
                <h3 class="wb-section-title">{{ c.title }}</h3>
                <span v-if="c.hint" class="truncate text-[10.5px] text-c-placeholder">{{ c.hint }}</span>
              </div>
              <div class="mt-1" :style="{ height: `${c.height}px` }">
                <EChart v-if="c.option" :option="c.option" />
                <div v-else class="flex h-full items-center justify-center text-xs text-c-placeholder">
                  {{ c.empty }}
                </div>
              </div>
            </section>
          </div>
        </div>

        <!-- 七、运行环境：端口与 GPU 紧凑状态 -->
        <section class="mt-4 grid grid-cols-1 gap-3 md:grid-cols-2">
          <div
            v-for="(tile, i) in runtimeTiles"
            :key="tile.key"
            class="runtime-tile rise"
            :style="`--i: ${i + 5}`"
          >
            <div class="flex items-baseline justify-between gap-2">
              <span class="text-[12px] font-medium text-c-secondary">{{ tile.label }}</span>
              <span class="font-mono text-[17px] font-medium tabular-nums text-c-strong">{{ tile.value }}</span>
            </div>
            <p class="mt-1 truncate text-[10px]" :class="tile.ok ? 'text-c-muted' : 'text-c-warning'">{{ tile.note }}</p>
            <div class="bar-track mt-2">
              <div
                class="bar-fill"
                :class="tile.tone === 'strong' ? 'bar-strong' : 'bar-secondary'"
                :style="{ width: `${tile.ratio}%` }"
              />
            </div>
            <p class="mt-1.5 font-mono text-[10px] text-c-placeholder">{{ tile.detail }}</p>
          </div>
        </section>

        <!-- 八、页脚摘要 -->
        <footer
          class="rise mt-4 flex flex-wrap items-center gap-x-3 gap-y-1 border-t border-c-border-soft pt-3 text-[10.5px] text-c-placeholder"
          :style="'--i: 8'"
        >
          <span class="font-mono">{{ data.system.version || '—' }}</span>
          <span class="h-2.5 w-px bg-c-divider" />
          <span>{{ data.system.platform }}</span>
          <span class="h-2.5 w-px bg-c-divider" />
          <span>PID {{ selfPid }}</span>
          <span class="h-2.5 w-px bg-c-divider" />
          <span>{{ t('home.footer.dataFiles', { count: data.system.files.filter((f) => f.exists).length }) }}</span>
          <span class="h-2.5 w-px bg-c-divider" />
          <span>{{ t('home.footer.db') }}</span>
        </footer>
      </template>
    </div>
  </div>
</template>

<style scoped>
/* ---------------------------------------------------------------------------
 * 入场有次序、悬停有回应、状态有指示灯。
 * 所有动画都用 fill-mode: backwards，播完立刻交还样式控制权给 hover。
 * ------------------------------------------------------------------------- */

.live-dot {
  width: 6px;
  height: 6px;
  border-radius: 9999px;
  background: var(--c-success);
  box-shadow: 0 0 0 3px rgba(34, 197, 94, 0.13);
  transition: background-color 220ms ease, box-shadow 220ms ease;
}

.live-dot[data-state='live'] {
  animation: live-breathe 2.8s ease-in-out infinite;
}

.live-dot[data-state='idle'] {
  background: var(--c-placeholder);
  box-shadow: 0 0 0 3px rgba(148, 163, 184, 0.1);
}

.live-dot[data-state='error'] {
  background: var(--c-danger);
  box-shadow: 0 0 0 3px rgba(240, 85, 107, 0.16);
  animation: live-breathe 1.1s ease-in-out infinite;
}

@keyframes live-breathe {
  0%,
  100% {
    opacity: 1;
  }

  50% {
    opacity: 0.42;
  }
}

.status-strip,
.metric-tile,
.runtime-tile {
  border: 1px solid var(--c-border);
  border-radius: 10px;
  background: var(--c-surface-2);
  box-shadow: var(--c-shadow-card);
  padding: 12px 14px;
}

.status-strip {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 6px 16px;
  padding: 8px 14px;
}

.metric-tile,
.runtime-tile {
  animation: rise-in 480ms cubic-bezier(0.16, 1, 0.3, 1) backwards;
  animation-delay: calc(var(--i, 0) * 42ms);
}

.rise {
  animation: rise-in 480ms cubic-bezier(0.16, 1, 0.3, 1) backwards;
  animation-delay: calc(var(--i, 0) * 42ms);
}

@keyframes rise-in {
  from {
    opacity: 0;
    transform: translateY(7px);
  }

  to {
    opacity: 1;
    transform: none;
  }
}

.bar-track {
  height: 4px;
  overflow: hidden;
  border-radius: 9999px;
  background: var(--c-fill);
}

.bar-fill {
  height: 100%;
  border-radius: inherit;
  transition: width 320ms ease;
}

.bar-strong {
  background: var(--c-strong);
}

.bar-secondary {
  background: var(--c-secondary);
}

/* 图表卡：统一精密工坊卡片阴影与轻量悬停反馈 */
.chart-card {
  animation: rise-in 360ms cubic-bezier(0.16, 1, 0.3, 1) backwards;
  animation-delay: calc(var(--i, 0) * 40ms);
  background: var(--c-surface-2);
  border-color: var(--c-border);
  box-shadow: var(--c-shadow-card);
  transition: border-color 160ms ease, box-shadow 200ms ease;
}

.chart-card:hover {
  border-color: var(--c-border-strong);
}

.wb-panel {
  box-shadow: var(--c-shadow-card);
}
</style>

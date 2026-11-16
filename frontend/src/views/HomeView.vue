<script setup lang="ts">
/**
 * 系统仪表盘（原「概览 / 工作台首页」）。
 *
 * 数据来自 Go 侧 GetDashboard() 一次聚合：系统运行、榜单、监听端口、GPU、整机资源。
 * 五个模块各自降级（available / message / warnings），任一模块采集失败
 * 只让对应卡片显示占位，不会让整页白屏。
 *
 * 轮询纪律与 GPU 监控页一致：内容区用 v-show 切换选项卡，组件不销毁，
 * 因此用 offsetParent + document.visibilityState 判断可见性，离开页面即停。
 * 另外用 setTimeout 链代替 setInterval，避免上一次请求没回来时叠加。
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'

import DashTabs from '@/components/workbench/DashTabs.vue'
import EChart from '@/components/workbench/EChart.vue'
import KpiCard from '@/components/workbench/KpiCard.vue'
import MeterBar from '@/components/workbench/MeterBar.vue'
import StageGauge from '@/components/workbench/StageGauge.vue'
import { fetchDashboard, isWailsRuntime, logger } from '@/api/backend'
import { useCountUp } from '@/utils/animate'
import type { EChartsCoreOption } from 'echarts/core'
import type {
  Dashboard,
  DashboardCount,
  DashboardGPU,
  DashboardResources,
  DashboardSelf,
  DashboardSystem,
} from '@/types/dashboard'
import type { TabItem } from '@/types/tab'
import { useChartColors } from '@/utils/chartColors'

defineProps<{ tab?: TabItem }>()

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

/** ECharts 的 series 是字面量联合类型，统一用断言收口，避免按需注册时的类型噪音 */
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
  return Number(v ?? 0).toLocaleString('zh-CN')
}

/** 补间出来的值带两位小数，整数读数在这里统一收口 */
function fmtInt(n: number): string {
  return fmtNum(Math.round(n))
}

function fmtSize(bytes: number): string {
  if (bytes >= 1024 ** 3) return `${(bytes / 1024 ** 3).toFixed(2)} GB`
  if (bytes >= 1024 ** 2) return `${(bytes / 1024 ** 2).toFixed(1)} MB`
  return `${(bytes / 1024).toFixed(0)} KB`
}

/** 显存读数：按量级自动切 GB / MB，不出现「3021.6 MB」这种读不动的数 */
function fmtMB(mb: number): string {
  if (!Number.isFinite(mb)) return '—'
  if (mb >= 1024) return `${(mb / 1024).toFixed(2)} GB`
  return `${mb.toFixed(0)} MB`
}

/**
 * 工作台自身读数的「数值 + 单位」拆开版。
 *
 * 卡片的数字要单独走补间、单位要用小字排版，不能像 fmtMB 那样拼成一串，
 * 所以这里返回可分开渲染的两段：过 1 GB 用 GB（两位小数），否则用 MB。
 */
function memPair(mb: number): { value: string; unit: string } {
  if (!Number.isFinite(mb) || mb <= 0) return { value: '0', unit: 'MB' }
  if (mb >= 1024) return { value: (mb / 1024).toFixed(2), unit: 'GB' }
  return { value: Math.round(mb).toString(), unit: 'MB' }
}

/** 仪表盘刻度用短写（8192 → 8G / 512 → 512M），给弧形外侧那圈小字用 */
function memTick(mb: number): string {
  if (!Number.isFinite(mb) || mb <= 0) return '0'
  if (mb >= 1024) return `${Number((mb / 1024).toFixed(1))}G`
  return `${Math.round(mb)}M`
}

/**
 * 坐标轴刻度用短写。
 *
 * 比 memTick 更宽容：过 512 MB 就按 G 计，否则 ECharts 自动分档时会出现
 * 「1000M / 1.95G / 2.9G / 3.9G」这种同一根轴上两种单位混着走的情况。
 */
function memAxisTick(mb: number): string {
  if (!Number.isFinite(mb) || mb <= 0) return '0'
  if (mb >= 512) return `${Number((mb / 1024).toFixed(1))}G`
  return `${Math.round(mb)}M`
}

/**
 * 把显存量程抬到「整 GB / 整百 MB」，同时给出该用几段。
 *
 * 两者必须一起算：只抬量程不定段数，ECharts 会自己挑 768 这种步长，
 * 仍然读不出「1G 一格」的感觉。
 */
function niceMBSplit(maxMB: number): { max: number; splitNumber: number } {
  if (!Number.isFinite(maxMB) || maxMB <= 0) return { max: 0, splitNumber: 4 }
  if (maxMB >= 1024) {
    const gb = maxMB / 1024
    for (const step of [0.5, 1, 2, 2.5, 5, 10, 20, 50]) {
      const n = Math.ceil(gb / step)
      if (n <= 5) return { max: n * step * 1024, splitNumber: n }
    }
    return { max: Math.ceil(gb / 100) * 100 * 1024, splitNumber: 5 }
  }
  for (const step of [10, 20, 25, 50, 100, 200, 250, 500]) {
    const n = Math.ceil(maxMB / step)
    if (n <= 5) return { max: n * step, splitNumber: n }
  }
  return { max: Math.ceil(maxMB / 1000) * 1000, splitNumber: 5 }
}

/**
 * 显存弧的刻度段数：优先挑「每格正好落在整 GB / 整百 MB 上」的段数，
 * 否则 8192 MB 十等分会出现 819.2 这种没人想读的刻度。
 */
function memTickCount(totalMB: number): number {
  if (!Number.isFinite(totalMB) || totalMB <= 0) return 5
  const inGB = totalMB >= 1024
  const raw = inGB ? totalMB / 1024 : totalMB
  const minStep = inGB ? 0.5 : 50
  for (const n of [8, 6, 5, 4, 10]) {
    const step = raw / n
    // 一步的小数位不超过一位 → 刻度短写不会出现 0.75G / 1.33G
    if (step >= minStep && Number(step.toFixed(1)) === Number(step.toFixed(3))) return n
  }
  return 5
}

/** 运行时长：中文口语化（2天3时 / 5时12分） */
function fmtUptime(sec: number): string {
  if (!sec || sec < 0) return '—'
  const d = Math.floor(sec / 86400)
  const h = Math.floor((sec % 86400) / 3600)
  const m = Math.floor((sec % 3600) / 60)
  const s = Math.floor(sec % 60)
  if (d > 0) return `${d}天${h}时`
  if (h > 0) return `${h}时${m}分`
  if (m > 0) return `${m}分${s}秒`
  return `${s}秒`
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
// 图表 option 工厂（统一暗色外观）
// ---------------------------------------------------------------------------

function base(): EChartsCoreOption {
  return opt({
    animationDuration: 480,
    textStyle: { fontFamily: 'Manrope, system-ui, sans-serif', color: TEXT.value },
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

/**
 * 横向条形：数值从大到小自上而下。
 *
 * fmt 用于单位需要「科学显示」的场合（显存按量级切 MB / GB），
 * 传了就同时接管轴刻度、条尾标签与 tooltip，避免三处各写一套。
 */
function hBarOption(
  items: DashboardCount[],
  unit = '',
  fmt?: (v: number) => string,
): EChartsCoreOption {
  const list = [...items].reverse()
  const valueText = (v: number) => (fmt ? fmt(v) : `${fmtNum(v)}${unit}`)
  // 量程抬到整数上：轴刻度用短写、条尾标签用完整读数，两者各司其职
  const peak = items.reduce((m, i) => Math.max(m, i.value), 0)
  const scale = niceMBSplit(peak)
  const xAxis = fmt
    ? {
        ...valueAxis('', memAxisTick),
        max: scale.max,
        // 必须直接给 interval：只给 max 时 ECharts 仍会挑 1000 这种整步长，
        // 刻度就会变成 1G / 2.9G / 4.9G
        interval: scale.max / scale.splitNumber,
      }
    : valueAxis(unit)
  return opt({
    ...(base() as unknown as RawOption),
    grid: { left: 8, right: 48, top: 10, bottom: 6, containLabel: true },
    xAxis,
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
      // 逐条右进：让人看清「谁是第一名」，而不是齐刷刷一次性亮起来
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

/** 纵向柱状 */
function vBarOption(items: DashboardCount[], rotate = 0): EChartsCoreOption {
  return opt({
    ...(base() as unknown as RawOption),
    grid: { left: 8, right: 12, top: 24, bottom: 8, containLabel: true },
    xAxis: catXAxis(items.map((i) => i.name), rotate),
    yAxis: valueAxis(),
    tooltip: { ...TOOLTIP.value, trigger: 'axis', axisPointer: { type: 'shadow' } },
    series: [{
      type: 'bar',
      barMaxWidth: 36,
      animationDelay: (i: number) => 40 + i * 34,
      animationEasing: 'cubicOut',
      data: items.map((i, k) => {
        const c = PALETTE.value[k % PALETTE.value.length]
        return {
          value: i.value,
          itemStyle: {
            color: {
              type: 'linear', x: 0, y: 0, x2: 0, y2: 1,
              colorStops: [{ offset: 0, color: c }, { offset: 1, color: alpha(c, 0.2) }],
            },
            borderRadius: [4, 4, 0, 0],
          },
        }
      }),
      label: {
        show: true, position: 'top', color: TEXT.value, fontSize: 10,
        formatter: (p: { value: number }) => fmtNum(p.value),
      },
    }],
  })
}

/** 环形图，中心显示汇总数字 */
function donutOption(items: DashboardCount[], centerText: string, centerSub: string): EChartsCoreOption {
  return opt({
    ...(base() as unknown as RawOption),
    color: PALETTE.value,
    tooltip: { ...TOOLTIP.value, trigger: 'item', formatter: '{b}: {c} ({d}%)' },
    legend: {
      type: 'scroll', bottom: 0, left: 'center',
      textStyle: { color: LABEL.value, fontSize: 10 }, itemWidth: 10, itemHeight: 8, icon: 'circle',
    },
    title: {
      text: centerText, subtext: centerSub, left: 'center', top: '36%',
      textStyle: { color: TEXT.value, fontSize: 20, fontWeight: 700 },
      subtextStyle: { color: LABEL.value, fontSize: 10 },
    },
    series: [{
      type: 'pie', radius: ['50%', '72%'], center: ['50%', '46%'],
      avoidLabelOverlap: true,
      itemStyle: { borderColor: colors.value.surface, borderWidth: 2, borderRadius: 4 },
      label: { show: false },
      emphasis: { label: { show: true, color: TEXT.value, fontSize: 11, formatter: '{b}\n{c} ({d}%)' } },
      data: items.map((i) => ({ name: i.name, value: i.value })),
    }],
  })
}

/** 南丁格尔玫瑰图 */
function roseOption(items: DashboardCount[]): EChartsCoreOption {
  return opt({
    ...(base() as unknown as RawOption),
    color: PALETTE.value,
    tooltip: { ...TOOLTIP.value, trigger: 'item', formatter: '{b}: {c} ({d}%)' },
    legend: {
      type: 'scroll', bottom: 0, left: 'center',
      textStyle: { color: LABEL.value, fontSize: 10 }, itemWidth: 10, itemHeight: 8, icon: 'circle',
    },
    series: [{
      // area 模式让各扇区角度均分、半径按数值，避免小值被大值挤到看不见
      type: 'pie', radius: ['20%', '72%'], center: ['50%', '45%'], roseType: 'area',
      itemStyle: { borderColor: colors.value.surface, borderWidth: 2, borderRadius: 4 },
      label: { show: false },
      emphasis: { label: { show: true, color: TEXT.value, fontSize: 11 } },
      data: items.map((i) => ({ name: i.name, value: i.value })),
    }],
  })
}

/** 每日趋势：平滑折线 + 渐变面积，峰值单独标记（一眼知道高点在哪天） */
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
    yAxis: valueAxis('条目'),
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
 *
 * 补齐整年日期（无明细的日记 0）才能让 calendar 画出完整的周×日网格；
 * 否则只有 30 个数据点，'auto' 列宽会把 6 周拉成一排横向长条。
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
      formatter: (p: { value: [string, number] }) => `${p.value[0]}<br/>上榜条目 <b>${fmtNum(p.value[1])}</b>`,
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
      monthLabel: { color: LABEL.value, fontSize: 10, nameMap: 'cn' },
      dayLabel: { color: LABEL.value, fontSize: 9, firstDay: 1, nameMap: 'cn' },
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

/** GPU 历史：使用率 + 专用显存双轴 */
function gpuHistoryOption(g: DashboardGPU): EChartsCoreOption {
  const h = g.history
  const times = h.map((p) => new Date(p.time).toLocaleTimeString('zh-CN', { hour12: false }))
  const vScale = niceMBSplit(h.reduce((m, p) => Math.max(m, p.dedicatedMB), 0))
  return opt({
    ...(base() as unknown as RawOption),
    legend: {
      top: 0, right: 0, data: ['GPU 使用率', '专用显存'],
      textStyle: { color: LABEL.value, fontSize: 10 }, itemWidth: 12, itemHeight: 8,
    },
    grid: { left: 8, right: 8, top: 30, bottom: 6, containLabel: true },
    xAxis: catXAxis(times, 0, Math.max(0, Math.floor(h.length / 6))),
    yAxis: [
      { ...valueAxis('%'), min: 0, max: 100, position: 'left' },
      {
        ...valueAxis('显存'), position: 'right', splitLine: { show: false }, min: 0,
        max: vScale.max, interval: vScale.max / vScale.splitNumber,
        // 右轴刻度也走科学显示：过 512 MB 就换成 G，不留 8192 MB 这种大数
        axisLabel: { color: LABEL.value, fontSize: 10, formatter: memAxisTick },
      },
    ],
    tooltip: {
      ...TOOLTIP.value,
      trigger: 'axis',
      axisPointer: { type: 'line', lineStyle: { color: AXIS.value } },
      // 两条线单位不同，统一 formatter 才不会把 3072 MB 写成「3072 %」
      formatter: (ps: { marker: string; seriesName: string; value: number; axisValue?: string }[]) => {
        const head = ps[0]?.axisValue ?? ''
        const rows = ps.map((p) => {
          const text = p.seriesName === '专用显存' ? fmtMB(p.value) : `${Number(p.value).toFixed(1)}%`
          return `${p.marker}${p.seriesName} <b>${text}</b>`
        })
        return [head, ...rows].join('<br/>')
      },
    },
    series: [
      {
        name: 'GPU 使用率', type: 'line', smooth: true, showSymbol: false, yAxisIndex: 0,
        data: h.map((p) => p.gpuPercent),
        lineStyle: { color: colors.value.brand, width: 2 }, itemStyle: { color: colors.value.brand },
        areaStyle: {
          color: {
            type: 'linear', x: 0, y: 0, x2: 0, y2: 1,
            colorStops: [
              { offset: 0, color: alpha(colors.value.brand, 0.3) },
              { offset: 1, color: alpha(colors.value.brand, 0.01) },
            ],
          },
        },
      },
      {
        name: '专用显存', type: 'line', smooth: true, showSymbol: false, yAxisIndex: 1,
        data: h.map((p) => Number(p.dedicatedMB.toFixed(0))),
        lineStyle: { color: colors.value.sky, width: 1.6 }, itemStyle: { color: colors.value.sky },
      },
    ],
  })
}

/** 数据文件体积（MB） */
function filesOption(s: DashboardSystem): EChartsCoreOption {
  const items = s.files
    .filter((f) => f.exists)
    .map((f) => ({ name: f.name, value: Number((f.bytes / 1024 / 1024).toFixed(2)) }))
    .reverse()
  return opt({
    ...(base() as unknown as RawOption),
    grid: { left: 8, right: 66, top: 10, bottom: 6, containLabel: true },
    xAxis: valueAxis('MB'),
    yAxis: catYAxis(items.map((i) => i.name)),
    tooltip: {
      ...TOOLTIP.value, trigger: 'axis', axisPointer: { type: 'shadow' },
      valueFormatter: (v: number) => fmtMB(v),
    },
    series: [{
      type: 'bar', barMaxWidth: 14,
      data: items.map((i, k) => ({
        value: i.value,
        itemStyle: { color: barGradient(PALETTE.value[k % PALETTE.value.length]), borderRadius: [0, 4, 4, 0] },
      })),
      label: {
        show: true, position: 'right', color: TEXT.value, fontSize: 10,
        formatter: (p: { value: number }) => fmtMB(p.value),
      },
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

function isVisible(): boolean {
  if (document.visibilityState === 'hidden') return false
  return rootRef.value !== null && rootRef.value.offsetParent !== null
}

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
        throw new Error('浏览器预览模式下无法读取仪表盘数据，请运行桌面应用。')
      }
    } else {
      data.value = await fetchDashboard()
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
  if (disposed) return
  if (autoRefresh.value && isVisible()) await tick()
  if (disposed) return
  timer = window.setTimeout(loop, POLL_MS)
}

onMounted(() => {
  void tick()
  void loop()
})

onBeforeUnmount(() => {
  disposed = true
  if (timer) window.clearTimeout(timer)
})

// ---------------------------------------------------------------------------
// 整机资源概览（与「进程资源」页顶部汇总卡同口径）
// ---------------------------------------------------------------------------

const EMPTY_RESOURCES: DashboardResources = {
  available: false,
  message: '',
  warming: false,
  generatedAt: '',
  cpuPercent: 0,
  logicalCpus: 0,
  appCount: 0,
  processCount: 0,
  memoryBytes: 0,
  totalMemoryBytes: 0,
  memoryPercent: 0,
  gpuAvailable: false,
  dedicatedUsedBytes: 0,
  dedicatedTotalBytes: 0,
  vramPercent: 0,
}

/** 兼容旧后端 / 预览数据缺字段：给一份全不可用的默认值，卡片显示「—」 */
const res = computed<DashboardResources>(() => data.value?.resources ?? EMPTY_RESOURCES)
const resReady = computed(() => res.value.available)
/** 显存必须同时有 GPU 计数器和总量上限，否则显示「—」，不拿 0 冒充读数 */
const vramReady = computed(
  () => resReady.value && res.value.gpuAvailable && res.value.dedicatedTotalBytes > 0,
)

// ---------------------------------------------------------------------------
// 工作台自身占用（口径：自身进程 + WebView2 子进程树）
// ---------------------------------------------------------------------------

/** 兼容旧后端：缺 self 字段时给一份全不可用的默认值，四张卡统一显示「—」 */
const EMPTY_SELF: DashboardSelf = {
  available: false,
  message: '',
  name: 'Baili-work',
  pid: 0,
  processCount: 0,
  threadCount: 0,
  cpuPercent: 0,
  memoryBytes: 0,
  privateBytes: 0,
  memoryPercent: 0,
  totalMemoryBytes: 0,
  gpuAvailable: false,
  gpuPercent: 0,
  dedicatedUsedBytes: 0,
  dedicatedTotalBytes: 0,
  vramPercent: 0,
  goroutines: 0,
  gomaxprocs: 0,
  heapAllocMB: 0,
  uptimeSec: 0,
  warming: false,
}

const self = computed<DashboardSelf>(() => data.value?.self ?? EMPTY_SELF)
const selfReady = computed(() => self.value.available)
/** CPU 建立基线那几秒读数不可信，与整机资源卡用同一套提示 */
const selfCpuReady = computed(() => selfReady.value && !self.value.warming)
/** 显存同样要求「GPU 计数器可用 + 有总量上限」，缺一个就显示「—」 */
const selfVramReady = computed(
  () => selfReady.value && self.value.gpuAvailable && self.value.dedicatedTotalBytes > 0,
)

const selfCpuShown = useCountUp(computed(() => self.value.cpuPercent), 680, 1)
const selfMemShown = useCountUp(computed(() => self.value.memoryBytes / 1024 ** 2), 680, 0)
const selfVramShown = useCountUp(computed(() => self.value.dedicatedUsedBytes / 1024 ** 2), 680, 0)
const selfGoShown = useCountUp(computed(() => self.value.goroutines), 680, 0)

const selfMem = computed(() => memPair(selfMemShown.value))
const selfVram = computed(() => memPair(selfVramShown.value))
/** 堆内存占工作集的比例：Go 堆只是工作集的一部分，这条细条说明堆吃掉了多少 */
const selfHeapShare = computed(() => {
  const wsMB = self.value.memoryBytes / 1024 ** 2
  if (!selfReady.value || wsMB <= 0) return 0
  return Math.min(100, (self.value.heapAllocMB / wsMB) * 100)
})

// ---------------------------------------------------------------------------
// 顶部 KPI
// ---------------------------------------------------------------------------

/** 顶部 KPI。读数一律走补间（roll），让每 10 秒的刷新是「指针走一格」而不是「换一张贴纸」 */
const kpis = computed(() => {
  const d = data.value
  if (!d) return []
  // 只有真正带时间序列的指标给迷你走势，不为了「每个卡都有线条」而硬凑
  const daily = d.trend.daily
  const spark = daily.length >= 4 ? daily.slice(-14).map((p) => p.value) : undefined
  return [
    {
      label: '运行时长',
      value: fmtUptime(d.system.uptimeSec),
      roll: { to: d.system.uptimeSec, format: fmtUptime },
      sub: d.system.startedAt ? `始于 ${d.system.startedAt.slice(5)}` : '—',
      color: colors.value.brand,
    },
    {
      label: '榜单仓库',
      value: fmtNum(d.trend.totalRepos),
      roll: { to: d.trend.totalRepos, format: fmtInt },
      sub: `${d.trend.snapshotDays} 天快照 · SQLite`,
      color: colors.value.sky,
    },
    {
      label: '监听端口',
      value: fmtNum(d.ports.uniquePorts),
      roll: { to: d.ports.uniquePorts, format: fmtInt },
      sub: `${d.ports.total} 条记录 · ${d.ports.processes} 个进程`,
      color: colors.value.cyan,
    },
    {
      label: 'GPU 使用率',
      value: d.gpu.available ? `${d.gpu.gpuPercent.toFixed(1)}%` : 'N/A',
      roll: d.gpu.available
        ? { to: d.gpu.gpuPercent, format: (n: number) => `${n.toFixed(1)}%` }
        : undefined,
      sub: d.gpu.available ? shortText(d.gpu.deviceName, 18) : shortText(d.gpu.message || '不可用', 18),
      color: colors.value.violet,
    },
    {
      label: '今日新增',
      value: fmtNum(d.trend.newCount),
      roll: { to: d.trend.newCount, format: fmtInt },
      sub: `中文解读 ${fmtNum(d.trend.profiledZh)} / ${fmtNum(d.trend.totalRepos)}`,
      color: colors.value.emerald,
      spark,
    },
    {
      label: '最新快照',
      // 快照日期是日历读数，没有可补间的数值，直接给静态文本
      value: d.trend.latestDate ? d.trend.latestDate.slice(5) : '—',
      sub: d.trend.isStale
        ? `已 ${d.trend.staleDays} 天未更新`
        : `${d.trend.snapshotDays} 天快照 · 今日已更新`,
      color: colors.value.rose,
    },
  ]
})

// ---------------------------------------------------------------------------
// 整机资源读数（补间到目标值，条体与数字同步推进）
// ---------------------------------------------------------------------------

const cpuShown = useCountUp(computed(() => res.value.cpuPercent), 680, 1)
const memShown = useCountUp(computed(() => res.value.memoryBytes / 1024 ** 3), 680, 2)
const vramShown = useCountUp(computed(() => res.value.dedicatedUsedBytes / 1024 ** 3), 680, 2)

/** 轮询状态：正常 / 暂停 / 出错。用于标题下那盏小灯 */
const liveState = computed(() => {
  if (error.value) return 'error'
  return autoRefresh.value ? 'live' : 'idle'
})

const liveLabel = computed(() => {
  if (error.value) return '采集中断'
  return autoRefresh.value ? '实时' : '已暂停'
})

const systemRows = computed(() => {
  const d = data.value
  if (!d) return []
  const s = d.system
  return [
    { label: '版本', value: s.version || '—' },
    { label: 'Commit', value: s.commit || '—' },
    { label: '构建时间', value: s.buildTime || '—' },
    { label: 'Go / 平台', value: `${s.goVersion} · ${s.platform}` },
    { label: '启动时间', value: s.startedAt || '—' },
    { label: '运行时长', value: fmtUptime(s.uptimeSec) },
    { label: '调试模式', value: s.debug ? '开启' : '关闭' },
    { label: 'Goroutines', value: fmtNum(s.goroutines) },
    { label: '堆内存', value: `${s.heapAllocMB.toFixed(1)} MB` },
    { label: '自动采集', value: s.autoRefreshOn ? `每 ${s.autoRefreshMinutes} 分钟` : '关闭' },
    { label: '导航规模', value: `${s.groups} 组 / ${s.pages} 页` },
    { label: '数据模式', value: '工作台库（SQLite）' },
  ]
})

// ---------------------------------------------------------------------------
// 四个分区的图表卡片
// ---------------------------------------------------------------------------

/** 速度表读数：卡片既能放 ECharts，也能放一块手绘仪表 */
interface GaugeSpec {
  value: number
  max: number
  format: (v: number) => string
  sub?: string
  tickFormat?: (v: number) => string
  tickCount?: number
  zones?: { upTo: number; color: string }[]
  accent?: string
}

interface ChartCard {
  key: string
  title: string
  hint?: string
  span?: boolean
  height: number
  option?: EChartsCoreOption | null
  gauge?: GaugeSpec | null
  empty?: string
}

function card(
  key: string,
  title: string,
  option: EChartsCoreOption | null,
  height = 230,
  hint = '',
  span = false,
  empty = '暂无数据',
): ChartCard {
  return { key, title, option, height, hint, span, empty }
}

/** 仪表卡：与图表卡共用网格，只是内容换成 StageGauge */
function gaugeCard(
  key: string,
  title: string,
  gauge: GaugeSpec | null,
  height = 250,
  hint = '',
  span = false,
  empty = 'GPU 不可用',
): ChartCard {
  return { key, title, gauge, height, hint, span, empty }
}

const overviewCards = computed<ChartCard[]>(() => {
  const d = data.value
  if (!d) return []
  const t = d.trend
  const g = d.gpu
  const p = d.ports
  return [
    card('ov-daily', '每日上榜条目趋势', has(t.daily) ? trendLineOption(t.daily) : null,
      220, '近 30 天 · 六榜合计', true, '暂无历史趋势数据'),
    card('ov-gpu-history', 'GPU 使用率 / 显存历史',
      g.available && has(g.history) ? gpuHistoryOption(g) : null,
      220, `最近 ${g.windowSec || 60} 秒`, false, g.message || 'GPU 不可用'),
    card('ov-port-proto', '端口协议构成',
      p.available && has(p.protocol) ? donutOption(p.protocol, String(p.uniquePorts), '唯一端口') : null,
      220, `${p.total} 条记录`, false, p.message || '端口采集不可用'),
    card('ov-boards', '六榜条目规模',
      has(t.boards) ? vBarOption(t.boards.map((b) => ({ name: b.label, value: b.count })), 16) : null,
      220, '当前最新一天'),
    card('ov-files', '本地数据文件体积',
      d.system.files.some((f) => f.exists) ? filesOption(d.system) : null,
      220, '按 MB'),
    card('ov-lang', '编程语言 Top10',
      has(t.languages) ? hBarOption(t.languages) : null,
      230, '六榜最新一天条目'),
  ]
})

const trendCards = computed<ChartCard[]>(() => {
  const d = data.value
  if (!d) return []
  const t = d.trend
  const empty = t.loadError || '榜单数据不可用'
  const boards = t.boards.map((b) => ({ name: b.label, value: b.count }))
  return [
    card('tr-daily', '每日上榜条目趋势', has(t.daily) ? trendLineOption(t.daily) : null,
      220, '近 30 天 · 六榜合计', true, empty),
    card('tr-calendar', '榜单日历热力图', has(t.daily) ? calendarOption(t.daily) : null,
      210, '近一年 · 仅最近 30 天有明细', true, empty),
    card('tr-lang', '编程语言 Top10', has(t.languages) ? hBarOption(t.languages) : null, 240, '', false, empty),
    card('tr-stars', '星标区间分布', has(t.starBuckets) ? vBarOption(t.starBuckets, 14) : null, 240, '', false, empty),
    card('tr-license', '许可证分布',
      has(t.licenses) ? donutOption(t.licenses, String(t.totalRepos), '去重仓库') : null,
      240, '', false, empty),
    card('tr-tags', '热门标签 Top10', has(t.tags) ? hBarOption(t.tags) : null, 240, '', false, empty),
    card('tr-toprepos', '星标 Top10 仓库',
      has(t.topRepos) ? hBarOption(t.topRepos.map((r) => ({ name: r.repo, value: r.stars }))) : null,
      260, '跨榜去重后取星标最大值', true, empty),
    card('tr-boards', '六榜条目规模', has(boards) ? vBarOption(boards, 16) : null, 230, '', true, empty),
  ]
})

const portCards = computed<ChartCard[]>(() => {
  const d = data.value
  if (!d) return []
  const p = d.ports
  const empty = p.message || '端口采集不可用'
  const scopeBars = [
    { name: '公网暴露', value: p.exposed },
    { name: '仅本机', value: p.loopbackOnly },
    { name: '受限 / 取不到', value: p.restricted },
  ]
  return [
    card('pt-proto', '协议构成',
      p.available && has(p.protocol) ? donutOption(p.protocol, String(p.uniquePorts), '唯一端口') : null,
      230, `共 ${p.total} 条记录`, false, empty),
    card('pt-range', '端口范围分布',
      p.available && has(p.ranges) ? vBarOption(p.ranges, 16) : null, 230, '', false, empty),
    card('pt-scope', '监听作用域（玫瑰图）',
      p.available && has(p.scopes) ? roseOption(p.scopes) : null, 240, '', false, empty),
    card('pt-family', '地址族构成',
      p.available && has(p.families) ? donutOption(p.families, String(p.total), '记录数') : null,
      240, '', false, empty),
    card('pt-proc', '占用端口最多的进程',
      p.available && has(p.topProcesses) ? hBarOption(p.topProcesses) : null, 240, '按记录数', false, empty),
    card('pt-exposure', '暴露面构成',
      p.available ? hBarOption(scopeBars) : null, 230, '', false, empty),
  ]
})

/**
 * 仪表盘色带：低负载青、中段蓝、高位红。
 *
 * 三段全部取图表调色板里的具名色，跟随主题切换——弧外侧的刻度小字也用这三色，
 * 亮色主题下自动换成深一档，不会在白底上糊成一片。
 */
const gaugeZones = computed(() => [
  { upTo: 35, color: colors.value.cyan },
  { upTo: 75, color: colors.value.blue },
  { upTo: 100, color: colors.value.danger },
])

/** 使用率速度表：0–100%，刻度十等分，与参考图同一套读数节奏 */
const usageGauge = computed<GaugeSpec>(() => ({
  value: data.value?.gpu.gpuPercent ?? 0,
  max: 100,
  format: (v: number) => `${v.toFixed(1)}%`,
  sub: '实时占用',
  tickFormat: (v: number) => String(Math.round(v)),
  tickCount: 10,
  zones: gaugeZones.value,
  accent: colors.value.blue,
}))

/** 显存速度表：量程取专用显存总量，中心大字按量级自动切 GB / MB */
const vramGauge = computed<GaugeSpec>(() => {
  const g = data.value?.gpu
  const total = g?.dedicatedTotalMB ?? 0
  return {
    value: g?.dedicatedUsedMB ?? 0,
    max: total,
    format: fmtMB,
    sub: total > 0 ? `/ ${fmtMB(total)} 专用` : '',
    tickFormat: memTick,
    tickCount: memTickCount(total),
    zones: gaugeZones.value,
    accent: colors.value.blue,
  }
})

const gpuCards = computed<ChartCard[]>(() => {
  const d = data.value
  if (!d) return []
  const g = d.gpu
  const empty = g.message || 'GPU 不可用'
  const vramReady = g.available && g.dedicatedTotalMB > 0
  return [
    gaugeCard('gp-gauge', 'GPU 实时使用率',
      g.available ? usageGauge.value : null, 250,
      g.available ? shortText(g.deviceName, 24) : '', false, empty),
    gaugeCard('gp-vram', '显存占用',
      vramReady ? vramGauge.value : null, 250,
      vramReady ? '专用显存 · 已用 / 总量' : '', false,
      g.available ? 'GPU 计数器不可用' : empty),
    card('gp-history', '使用率 / 专用显存历史',
      g.available && has(g.history) ? gpuHistoryOption(g) : null, 240,
      `最近 ${g.windowSec || 60} 秒`, true, empty),
    card('gp-proc', '进程显存 TopN',
      g.available && has(g.processes) ? hBarOption(g.processes, '', fmtMB) : null,
      250, '按专用显存排序 · 全宽', true, empty),
  ]
})

const tabs = [
  { key: 'overview', label: '总览', icon: 'Odometer' },
  { key: 'trend', label: '榜单', icon: 'TrendCharts' },
  { key: 'ports', label: '端口', icon: 'Connection' },
  { key: 'gpu', label: 'GPU', icon: 'Cpu' },
] as const
type TabKey = (typeof tabs)[number]['key']

/** 允许用 ?tab=trend 直达某个分区，便于浏览器预览时逐屏验证图表 */
function initialTab(): TabKey {
  try {
    const q = new URLSearchParams(window.location.search).get('tab')
    if (q && tabs.some((t) => t.key === q)) return q as TabKey
  } catch {
    // 忽略无 window / 非法 query 的场景
  }
  return 'overview'
}
const activeTab = ref<TabKey>(initialTab())

const activeCards = computed<ChartCard[]>(() => {
  switch (activeTab.value) {
    case 'trend': return trendCards.value
    case 'ports': return portCards.value
    case 'gpu': return gpuCards.value
    default: return overviewCards.value
  }
})

const warnings = computed<string[]>(() => {
  const list = [...(data.value?.warnings ?? [])]
  if (previewMode && import.meta.env.DEV) {
    list.unshift('当前展示的是浏览器预览样例数据，非真实采集结果')
  }
  return list
})
</script>

<template>
  <div ref="rootRef" class="flex h-full min-h-0 flex-col">
    <!-- 顶栏 -->
    <header class="shrink-0 border-b border-c-border-soft bg-c-surface px-6 py-3.5">
      <div class="flex flex-wrap items-end justify-between gap-3">
        <div class="min-w-0">
          <p class="wb-eyebrow mb-1">System Dashboard</p>
          <h1 class="font-display text-[15px] font-semibold tracking-tight text-c-strong">系统运行仪表盘</h1>
          <p class="mt-1.5 flex flex-wrap items-center gap-x-2.5 gap-y-1 text-[11px] text-c-muted">
            <!-- 一只小灯说明当前是否还在轮询：呼吸=实时，静止=暂停，红=中断 -->
            <span class="flex items-center gap-1.5">
              <span class="live-dot" :data-state="liveState" />
              <span class="tracking-wide">{{ liveLabel }}</span>
            </span>
            <span class="h-3 w-px bg-c-divider" />
            <span class="font-mono tabular-nums text-c-secondary">{{ data?.generatedAt || '——' }}</span>
            <span class="h-3 w-px bg-c-divider" />
            <span>榜单 · 端口 · GPU · 整机资源 · 运行状态</span>
          </p>
        </div>

        <div
          class="flex shrink-0 items-center gap-2.5 rounded-lg border border-c-border-soft bg-c-surface-2 py-1.5 pl-2.5 pr-2"
        >
          <el-switch v-model="autoRefresh" size="small" />
          <span class="text-[11px] leading-none" :class="autoRefresh ? 'text-c-secondary' : 'text-c-placeholder'">
            自动刷新
          </span>
          <span class="h-3.5 w-px bg-c-divider" />
          <button
            type="button"
            class="flex items-center gap-1 rounded-md px-1.5 py-1 text-[11px] leading-none text-c-muted transition-colors duration-150 hover:bg-c-fill-faint hover:text-c-strong disabled:cursor-progress"
            :disabled="loading"
            title="立即刷新一次（不影响自动刷新）"
            @click="tick()"
          >
            <el-icon class="text-[12px]" :class="loading ? 'is-loading' : ''"><Refresh /></el-icon>
            <span>刷新</span>
          </button>
        </div>
      </div>
    </header>

    <!-- 主体 -->
    <div class="min-h-0 flex-1 overflow-y-auto px-6 py-4">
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
        {{ loading ? '正在加载仪表盘数据…' : '暂无数据，点击右上角「刷新」重试' }}
      </div>

      <template v-else>
        <!-- KPI -->
        <section class="grid grid-cols-2 gap-3 md:grid-cols-3 xl:grid-cols-6">
          <KpiCard
            v-for="(k, i) in kpis"
            :key="k.label"
            v-bind="k"
            class="kpi-in"
            :style="`--i: ${i}`"
          />
        </section>

        <!-- 整机资源概览：与「进程资源」页顶部三张汇总卡同口径 -->
        <section class="rise mt-3 grid grid-cols-1 gap-3 md:grid-cols-3" :style="'--i: 6'">
          <!-- CPU -->
          <div class="wb-panel px-4 pb-3 pt-3">
            <div class="flex items-baseline justify-between gap-2">
              <span class="wb-label">CPU 占用</span>
              <span class="shrink-0 text-[10px] text-c-placeholder" :title="res.message">
                <template v-if="!resReady">采集不可用</template>
                <template v-else-if="res.warming">建立基线中…</template>
                <template v-else>{{ res.logicalCpus }} 核 · {{ res.processCount }} 进程</template>
              </span>
            </div>
            <div class="mt-2 flex items-baseline justify-between gap-2">
              <div
                class="font-mono text-[22px] font-semibold leading-none tabular-nums"
                :class="resReady && !res.warming ? 'text-c-strong' : 'text-c-placeholder'"
              >
                <template v-if="resReady && !res.warming">
                  {{ cpuShown.toFixed(1) }}<span class="ml-0.5 text-[12px] font-normal text-c-muted">%</span>
                </template>
                <template v-else>—</template>
              </div>
              <span class="font-mono text-[10px] tabular-nums text-c-placeholder">/ 100</span>
            </div>
            <MeterBar
              class="mt-2.5"
              :percent="res.cpuPercent"
              :color="colors.amber"
              :ready="resReady && !res.warming"
            />
          </div>

          <!-- 内存 -->
          <div class="wb-panel px-4 pb-3 pt-3">
            <div class="flex items-baseline justify-between gap-2">
              <span class="wb-label">物理内存</span>
              <span class="shrink-0 text-[10px] text-c-placeholder" :title="res.message">
                <template v-if="!resReady">采集不可用</template>
                <template v-else>工作集</template>
              </span>
            </div>
            <div class="mt-2 flex items-baseline justify-between gap-2">
              <div
                class="font-mono text-[22px] font-semibold leading-none tabular-nums"
                :class="resReady ? 'text-c-strong' : 'text-c-placeholder'"
              >
                <template v-if="resReady">
                  {{ memShown.toFixed(2) }}<span class="ml-1 text-[12px] font-normal text-c-muted">GB</span>
                </template>
                <template v-else>—</template>
              </div>
              <span class="font-mono text-[10px] tabular-nums text-c-placeholder">
                / {{ res.totalMemoryBytes > 0 ? fmtSize(res.totalMemoryBytes) : '—' }}
              </span>
            </div>
            <MeterBar class="mt-2.5" :percent="res.memoryPercent" :color="colors.sky" :ready="resReady" />
          </div>

          <!-- 显存 -->
          <div class="wb-panel px-4 pb-3 pt-3">
            <div class="flex items-baseline justify-between gap-2">
              <span class="wb-label">专用显存</span>
              <span class="shrink-0 text-[10px] text-c-placeholder" :title="res.message">
                <template v-if="!resReady">采集不可用</template>
                <template v-else-if="!vramReady">GPU 计数器不可用</template>
                <template v-else>独占分配</template>
              </span>
            </div>
            <div class="mt-2 flex items-baseline justify-between gap-2">
              <div
                class="font-mono text-[22px] font-semibold leading-none tabular-nums"
                :class="vramReady ? 'text-c-strong' : 'text-c-placeholder'"
              >
                <template v-if="vramReady">
                  {{ vramShown.toFixed(2) }}<span class="ml-1 text-[12px] font-normal text-c-muted">GB</span>
                </template>
                <template v-else>—</template>
              </div>
              <span class="font-mono text-[10px] tabular-nums text-c-placeholder">
                / {{ res.dedicatedTotalBytes > 0 ? fmtSize(res.dedicatedTotalBytes) : '—' }}
              </span>
            </div>
            <MeterBar class="mt-2.5" :percent="res.vramPercent" :color="colors.violet" :ready="vramReady" />
          </div>
        </section>

        <!-- 工作台自身占用：口径是整棵进程树（主进程 + WebView2 子进程），
             只算主进程会得到「显存 0」这类假读数 -->
        <section class="rise mt-3" :style="'--i: 7'">
          <div class="mb-2 flex flex-wrap items-baseline justify-between gap-x-3 gap-y-1 px-1">
            <h3 class="wb-section-title">
              工作台自身占用
              <span class="ml-1.5 font-mono text-[10px] font-normal text-c-placeholder">{{ self.name }}</span>
            </h3>
            <span class="text-[10px] text-c-placeholder" :title="self.message">
              <template v-if="!selfReady">采集不可用</template>
              <template v-else-if="self.warming">建立基线中…</template>
              <template v-else>
                PID {{ self.pid }} · {{ self.processCount }} 个进程（含 WebView2）· {{ self.threadCount }} 线程
              </template>
            </span>
          </div>

          <div class="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-4">
            <!-- CPU -->
            <div class="wb-panel px-4 pb-3 pt-3">
              <div class="flex items-baseline justify-between gap-2">
                <span class="wb-label">工作台 CPU</span>
                <span class="shrink-0 text-[10px] text-c-placeholder">
                  {{ selfReady ? `${self.threadCount} 线程` : '—' }}
                </span>
              </div>
              <div class="mt-2 flex items-baseline justify-between gap-2">
                <div
                  class="font-mono text-[22px] font-semibold leading-none tabular-nums"
                  :class="selfCpuReady ? 'text-c-strong' : 'text-c-placeholder'"
                >
                  <template v-if="selfCpuReady">
                    {{ selfCpuShown.toFixed(1) }}<span class="ml-0.5 text-[12px] font-normal text-c-muted">%</span>
                  </template>
                  <template v-else>—</template>
                </div>
                <span class="font-mono text-[10px] tabular-nums text-c-placeholder">/ 100</span>
              </div>
              <MeterBar class="mt-2.5" :percent="self.cpuPercent" :color="colors.amber" :ready="selfCpuReady" />
            </div>

            <!-- 内存 -->
            <div class="wb-panel px-4 pb-3 pt-3">
              <div class="flex items-baseline justify-between gap-2">
                <span class="wb-label">工作台内存</span>
                <span class="shrink-0 text-[10px] text-c-placeholder">
                  {{ selfReady ? `私有 ${fmtSize(self.privateBytes)}` : '—' }}
                </span>
              </div>
              <div class="mt-2 flex items-baseline justify-between gap-2">
                <div
                  class="font-mono text-[22px] font-semibold leading-none tabular-nums"
                  :class="selfReady ? 'text-c-strong' : 'text-c-placeholder'"
                >
                  <template v-if="selfReady">
                    {{ selfMem.value }}<span class="ml-1 text-[12px] font-normal text-c-muted">{{ selfMem.unit }}</span>
                  </template>
                  <template v-else>—</template>
                </div>
                <span class="font-mono text-[10px] tabular-nums text-c-placeholder">
                  / {{ self.totalMemoryBytes > 0 ? fmtSize(self.totalMemoryBytes) : '—' }}
                </span>
              </div>
              <MeterBar class="mt-2.5" :percent="self.memoryPercent" :color="colors.sky" :ready="selfReady" />
            </div>

            <!-- 显存 -->
            <div class="wb-panel px-4 pb-3 pt-3">
              <div class="flex items-baseline justify-between gap-2">
                <span class="wb-label">工作台显存</span>
                <span class="shrink-0 text-[10px] text-c-placeholder">
                  <template v-if="selfVramReady">GPU {{ self.gpuPercent.toFixed(1) }}%</template>
                  <template v-else-if="selfReady">GPU 计数器不可用</template>
                  <template v-else>—</template>
                </span>
              </div>
              <div class="mt-2 flex items-baseline justify-between gap-2">
                <div
                  class="font-mono text-[22px] font-semibold leading-none tabular-nums"
                  :class="selfVramReady ? 'text-c-strong' : 'text-c-placeholder'"
                >
                  <template v-if="selfVramReady">
                    {{ selfVram.value }}<span class="ml-1 text-[12px] font-normal text-c-muted">{{ selfVram.unit }}</span>
                  </template>
                  <template v-else>—</template>
                </div>
                <span class="font-mono text-[10px] tabular-nums text-c-placeholder">
                  / {{ self.dedicatedTotalBytes > 0 ? fmtSize(self.dedicatedTotalBytes) : '—' }}
                </span>
              </div>
              <MeterBar class="mt-2.5" :percent="self.vramPercent" :color="colors.violet" :ready="selfVramReady" />
            </div>

            <!-- 协程：细条画的是「Go 堆占工作集的比例」，说明堆吃掉了多少 -->
            <div class="wb-panel px-4 pb-3 pt-3">
              <div class="flex items-baseline justify-between gap-2">
                <span class="wb-label">协程 / 堆内存</span>
                <span class="shrink-0 text-[10px] text-c-placeholder">
                  {{ selfReady ? `GOMAXPROCS ${self.gomaxprocs}` : '—' }}
                </span>
              </div>
              <div class="mt-2 flex items-baseline justify-between gap-2">
                <div
                  class="font-mono text-[22px] font-semibold leading-none tabular-nums"
                  :class="selfReady ? 'text-c-strong' : 'text-c-placeholder'"
                >
                  <template v-if="selfReady">
                    {{ fmtInt(selfGoShown) }}<span class="ml-1 text-[12px] font-normal text-c-muted">个</span>
                  </template>
                  <template v-else>—</template>
                </div>
                <span class="font-mono text-[10px] tabular-nums text-c-placeholder">
                  堆 {{ self.heapAllocMB.toFixed(1) }} MB
                </span>
              </div>
              <MeterBar
                class="mt-2.5"
                :percent="selfHeapShare"
                :color="colors.emerald"
                :ready="selfReady"
              />
            </div>
          </div>
        </section>

        <!-- 分区切换 -->
        <DashTabs v-model="activeTab" :tabs="tabs" class="rise mt-4" :style="'--i: 8'">
          <template #trailing>
            <span class="font-mono text-[9.5px] uppercase tracking-[0.14em] text-c-placeholder">
              {{ activeCards.length }} charts
            </span>
          </template>
        </DashTabs>

        <!-- 图表网格：切换分区时重建实例，避免 v-show 下 0×0 画布残留；
             重建同时触发错峰入场，让「换了一屏数据」有明确的视觉交代 -->
        <div :key="activeTab" class="mt-3 grid grid-cols-1 gap-3 xl:grid-cols-2">
          <section
            v-for="(c, i) in activeCards"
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
              <StageGauge v-if="c.gauge" v-bind="c.gauge" />
              <EChart v-else-if="c.option" :option="c.option" />
              <div v-else class="flex h-full items-center justify-center text-xs text-c-placeholder">
                {{ c.empty }}
              </div>
            </div>
          </section>
        </div>

        <!-- 运行信息明细（总览分区） -->
        <section v-if="activeTab === 'overview'" class="rise mt-3 rounded-xl border border-c-border-soft bg-c-surface p-4" :style="'--i: 9'">
          <div class="mb-2 flex items-baseline justify-between gap-2">
            <h3 class="wb-section-title">应用运行信息</h3>
            <span class="font-mono text-[9.5px] uppercase tracking-[0.14em] text-c-placeholder">
              runtime
            </span>
          </div>
          <dl class="grid grid-cols-2 gap-x-8 md:grid-cols-3">
            <div
              v-for="row in systemRows"
              :key="row.label"
              class="row-line flex items-baseline justify-between gap-3 border-b border-c-border-soft/70 py-[7px] transition-colors duration-150 hover:border-c-border-strong"
            >
              <dt class="shrink-0 text-[11px] text-c-muted">{{ row.label }}</dt>
              <dd class="truncate text-right font-mono text-[11px] tabular-nums text-c-text" :title="row.value">
                {{ row.value }}
              </dd>
            </div>
          </dl>

          <div class="mt-4">
            <div class="mb-2 flex items-baseline justify-between gap-2">
              <span class="wb-label">数据文件</span>
              <span class="font-mono text-[9.5px] uppercase tracking-[0.14em] text-c-placeholder">
                {{ data.system.files.filter((f) => f.exists).length }} / {{ data.system.files.length }}
              </span>
            </div>
            <div class="grid gap-1.5 md:grid-cols-2">
              <div
                v-for="f in data.system.files"
                :key="f.path"
                class="group flex items-center justify-between gap-3 rounded-lg border border-transparent bg-c-fill-faint px-2.5 py-1.5 transition-colors duration-150 hover:border-c-border-soft hover:bg-c-fill"
              >
                <div class="min-w-0">
                  <div class="text-[11.5px] text-c-text">{{ f.name }}</div>
                  <div class="truncate font-mono text-[10px] text-c-placeholder" :title="f.path">
                    {{ f.path }}
                  </div>
                </div>
                <div class="shrink-0 text-right">
                  <div
                    class="font-mono text-[11px] tabular-nums"
                    :class="f.exists ? 'text-c-secondary' : 'text-c-danger'"
                  >
                    {{ f.exists ? fmtSize(f.bytes) : '缺失' }}
                  </div>
                  <div v-if="f.exists" class="font-mono text-[10px] tabular-nums text-c-placeholder">
                    {{ f.modifiedAt.slice(5) }}
                  </div>
                </div>
              </div>
            </div>
          </div>
        </section>
      </template>
    </div>
  </div>
</template>

<style scoped>
/* ---------------------------------------------------------------------------
 * 仪表盘的「仪器感」落在三件事上：入场有次序、悬停有回应、状态有指示灯。
 * 所有动画都用 fill-mode: backwards——延迟期间先把元素藏起来，播完立刻交还
 * 样式控制权，否则动画的终态会盖住 hover 的 transform，卡片就再也浮不起来。
 * ------------------------------------------------------------------------- */

/* 轮询指示灯：呼吸=实时，静止=暂停，快闪=中断 */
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

/* 入场：一屏内容按 42ms 的间隔依次落位，像仪表自检再过一遍读数 */
.kpi-in,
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

/* 图表卡：悬停只抬 1px、边框亮一档——刚好能被察觉，又不至于晃眼 */
.chart-card {
  animation: rise-in 420ms cubic-bezier(0.16, 1, 0.3, 1) backwards;
  animation-delay: calc(var(--i, 0) * 48ms);
  /* 顶沿 1px 内高光：让纸面看起来有厚度，而不是一层平涂的色块 */
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.035);
  transition:
    border-color 200ms ease,
    box-shadow 280ms ease,
    transform 280ms cubic-bezier(0.16, 1, 0.3, 1);
}

.chart-card:hover {
  border-color: var(--c-border);
  box-shadow:
    inset 0 1px 0 rgba(255, 255, 255, 0.05),
    0 20px 44px -34px rgba(0, 0, 0, 0.85);
  transform: translateY(-1px);
}

/* 资源卡沿用同一道内高光 */
.wb-panel {
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.035);
}

</style>

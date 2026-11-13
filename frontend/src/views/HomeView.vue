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

import EChart from '@/components/workbench/EChart.vue'
import { fetchDashboard, isWailsRuntime, logger } from '@/api/backend'
import type { EChartsCoreOption } from 'echarts/core'
import type {
  Dashboard,
  DashboardCount,
  DashboardGPU,
  DashboardResources,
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

function fmtSize(bytes: number): string {
  if (bytes >= 1024 ** 3) return `${(bytes / 1024 ** 3).toFixed(2)} GB`
  if (bytes >= 1024 ** 2) return `${(bytes / 1024 ** 2).toFixed(1)} MB`
  return `${(bytes / 1024).toFixed(0)} KB`
}

function fmtMB(mb: number): string {
  if (!Number.isFinite(mb)) return '—'
  if (mb >= 1024) return `${(mb / 1024).toFixed(2)} GB`
  return `${mb.toFixed(1)} MB`
}

/** 资源卡的百分比与条宽：与「进程资源」页同口径，条宽按 100% 绝对比例 */
function fmtPct(v: number): string {
  return `${Number(v ?? 0).toFixed(1)}%`
}

function barWidth(v: number): string {
  return `${Math.max(0, Math.min(100, Number(v ?? 0))).toFixed(1)}%`
}

/** 拆成数值 + 单位，让资源卡的大数字与单位有字号层次 */
function sizeParts(bytes: number): { num: string; unit: string } {
  if (!Number.isFinite(bytes) || bytes <= 0) return { num: '—', unit: '' }
  if (bytes >= 1024 ** 3) return { num: (bytes / 1024 ** 3).toFixed(2), unit: 'GB' }
  if (bytes >= 1024 ** 2) return { num: (bytes / 1024 ** 2).toFixed(0), unit: 'MB' }
  return { num: (bytes / 1024).toFixed(0), unit: 'KB' }
}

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

function valueAxis(name = '') {
  return {
    type: 'value',
    name,
    nameTextStyle: { color: LABEL.value, fontSize: 10, padding: [0, 0, 0, 4] },
    axisLine: { show: false },
    axisTick: { show: false },
    axisLabel: { color: LABEL.value, fontSize: 10 },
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
function hBarOption(items: DashboardCount[], unit = ''): EChartsCoreOption {
  const list = [...items].reverse()
  return opt({
    ...(base() as unknown as RawOption),
    grid: { left: 8, right: 48, top: 10, bottom: 6, containLabel: true },
    xAxis: valueAxis(unit),
    yAxis: catYAxis(list.map((i) => shortText(i.name, 20))),
    tooltip: {
      ...TOOLTIP.value,
      trigger: 'axis',
      axisPointer: { type: 'shadow' },
      valueFormatter: (v: number) => `${fmtNum(v)}${unit}`,
    },
    series: [{
      type: 'bar',
      barMaxWidth: 14,
      data: list.map((i, k) => ({
        value: i.value,
        itemStyle: { color: barGradient(PALETTE.value[k % PALETTE.value.length]), borderRadius: [0, 4, 4, 0] },
      })),
      label: {
        show: true, position: 'right', color: TEXT.value, fontSize: 10,
        formatter: (p: { value: number }) => `${fmtNum(p.value)}${unit}`,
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

/** 每日趋势：平滑折线 + 渐变面积 */
function trendLineOption(items: DashboardCount[]): EChartsCoreOption {
  return opt({
    ...(base() as unknown as RawOption),
    grid: { left: 8, right: 16, top: 22, bottom: 8, containLabel: true },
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

/** GPU 使用率仪表盘 */
function gaugeOption(v: number): EChartsCoreOption {
  return opt({
    ...(base() as unknown as RawOption),
    tooltip: { ...TOOLTIP.value, trigger: 'item', formatter: 'GPU 使用率 {c}%' },
    series: [{
      type: 'gauge', min: 0, max: 100, startAngle: 210, endAngle: -30,
      radius: '92%', center: ['50%', '56%'],
      progress: { show: true, width: 12, roundCap: true, itemStyle: { color: colors.value.brand } },
      axisLine: {
        roundCap: true,
        lineStyle: { width: 12, color: [[0.35, colors.value.emerald], [0.75, colors.value.brand], [1, colors.value.rose]] },
      },
      pointer: { show: true, length: '58%', width: 4, itemStyle: { color: colors.value.text } },
      anchor: { show: true, size: 8, itemStyle: { color: colors.value.text } },
      axisTick: { show: false },
      splitLine: { distance: -18, length: 8, lineStyle: { color: colors.value.splitStrong, width: 1 } },
      axisLabel: { distance: 16, color: LABEL.value, fontSize: 9 },
      title: { show: false },
      detail: {
        valueAnimation: true, offsetCenter: [0, '42%'], fontSize: 24, fontWeight: 700,
        color: colors.value.brand, formatter: '{value}%',
      },
      data: [{ value: Number(v.toFixed(1)) }],
    }],
  })
}

/** GPU 历史：使用率 + 专用显存双轴 */
function gpuHistoryOption(g: DashboardGPU): EChartsCoreOption {
  const h = g.history
  const times = h.map((p) => new Date(p.time).toLocaleTimeString('zh-CN', { hour12: false }))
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
      { ...valueAxis('MB'), position: 'right', splitLine: { show: false } },
    ],
    tooltip: { ...TOOLTIP.value, trigger: 'axis', axisPointer: { type: 'line', lineStyle: { color: AXIS.value } } },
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

/** 专用 / 共享显存嵌套环 */
function memoryOption(g: DashboardGPU): EChartsCoreOption {
  const free = Math.max(0, g.dedicatedTotalMB - g.dedicatedUsedMB)
  const sharedFree = Math.max(0, g.sharedTotalMB - g.sharedUsedMB)
  return opt({
    ...(base() as unknown as RawOption),
    tooltip: {
      ...TOOLTIP.value, trigger: 'item',
      formatter: (p: { seriesName: string; name: string; value: number }) =>
        `${p.seriesName} · ${p.name}<br/>${fmtMB(p.value)}`,
    },
    legend: {
      bottom: 0, left: 'center', data: ['专用已用', '专用空闲', '共享已用'],
      textStyle: { color: LABEL.value, fontSize: 10 }, itemWidth: 10, itemHeight: 8, icon: 'circle',
    },
    series: [
      {
        name: '专用显存', type: 'pie', radius: ['46%', '66%'], center: ['50%', '44%'],
        label: { show: false },
        itemStyle: { borderColor: colors.value.surface, borderWidth: 2 },
        data: [
          { name: '专用已用', value: Number(g.dedicatedUsedMB.toFixed(0)), itemStyle: { color: colors.value.sky } },
          { name: '专用空闲', value: Number(free.toFixed(0)), itemStyle: { color: colors.value.idleDeep } },
        ],
      },
      {
        name: '共享显存', type: 'pie', radius: ['22%', '38%'], center: ['50%', '44%'],
        label: { show: false },
        itemStyle: { borderColor: colors.value.surface, borderWidth: 2 },
        data: [
          { name: '共享已用', value: Number(g.sharedUsedMB.toFixed(0)), itemStyle: { color: colors.value.cyan } },
          { name: '共享未用', value: Number(sharedFree.toFixed(0)), itemStyle: { color: colors.value.idleSoft } },
        ],
      },
    ],
  })
}

/** 温度 / 功耗 / 风扇三联表；无传感器的指标整块隐藏 */
function sensorOption(g: DashboardGPU): EChartsCoreOption | null {
  const defs: { name: string; value: number; max: number; color: string; unit: string }[] = []
  if (g.hasTemp) defs.push({ name: '温度', value: g.tempC, max: 100, color: colors.value.rose, unit: '°C' })
  if (g.hasPower) {
    defs.push({ name: '功耗', value: g.powerW, max: Math.max(1, g.powerLimitW || 150), color: colors.value.violet, unit: 'W' })
  }
  if (g.hasFan) defs.push({ name: '风扇', value: g.fanPercent, max: 100, color: colors.value.emerald, unit: '%' })
  if (defs.length === 0) return null
  const n = defs.length
  return opt({
    ...(base() as unknown as RawOption),
    tooltip: { ...TOOLTIP.value, trigger: 'item', formatter: '{b}: {c}' },
    series: defs.map((d, i) => ({
      type: 'gauge', min: 0, max: d.max,
      center: [`${((i + 0.5) * 100) / n}%`, '52%'], radius: n === 3 ? '56%' : '68%',
      startAngle: 210, endAngle: -30,
      progress: { show: true, width: 8, roundCap: true, itemStyle: { color: d.color } },
      axisLine: { roundCap: true, lineStyle: { width: 8, color: [[1, 'rgba(255,255,255,0.09)']] } },
      pointer: { show: false }, axisTick: { show: false }, splitLine: { show: false }, axisLabel: { show: false },
      title: { show: true, offsetCenter: [0, '76%'], color: LABEL.value, fontSize: 10 },
      detail: {
        valueAnimation: true, offsetCenter: [0, '32%'], fontSize: 15, fontWeight: 700, color: d.color,
        formatter: (v: number) => `${v.toFixed(0)}${d.unit}`,
      },
      data: [{ value: Number(d.value.toFixed(1)), name: d.name }],
    })),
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
const memParts = computed(() => sizeParts(res.value.memoryBytes))
const vramParts = computed(() => sizeParts(res.value.dedicatedUsedBytes))

// ---------------------------------------------------------------------------
// 顶部 KPI
// ---------------------------------------------------------------------------

const kpis = computed(() => {
  const d = data.value
  if (!d) return []
  return [
    {
      label: '运行时长', value: fmtUptime(d.system.uptimeSec),
      sub: d.system.startedAt ? `始于 ${d.system.startedAt.slice(5)}` : '—', color: colors.value.brand,
    },
    {
      label: '榜单仓库', value: fmtNum(d.trend.totalRepos),
      sub: `${d.trend.snapshotDays} 天快照 · DuckDB`,
      color: colors.value.sky,
    },
    {
      label: '监听端口', value: fmtNum(d.ports.uniquePorts),
      sub: `${d.ports.total} 条记录 · ${d.ports.processes} 个进程`, color: colors.value.cyan,
    },
    {
      label: 'GPU 使用率',
      value: d.gpu.available ? `${d.gpu.gpuPercent.toFixed(1)}%` : 'N/A',
      sub: d.gpu.available ? shortText(d.gpu.deviceName, 18) : shortText(d.gpu.message || '不可用', 18),
      color: colors.value.violet,
    },
    {
      label: '今日新增', value: fmtNum(d.trend.newCount),
      sub: `中文解读 ${fmtNum(d.trend.profiledZh)} / ${fmtNum(d.trend.totalRepos)}`, color: colors.value.emerald,
    },
    {
      label: '协程 / 堆内存', value: fmtNum(d.system.goroutines),
      sub: `堆 ${d.system.heapAllocMB.toFixed(1)} MB · ${d.system.pages} 页`, color: colors.value.rose,
    },
  ]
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
    { label: '数据模式', value: 'DuckDB 榜单库' },
  ]
})

// ---------------------------------------------------------------------------
// 四个分区的图表卡片
// ---------------------------------------------------------------------------

interface ChartCard {
  key: string
  title: string
  hint?: string
  span?: boolean
  height: number
  option: EChartsCoreOption | null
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

const gpuCards = computed<ChartCard[]>(() => {
  const d = data.value
  if (!d) return []
  const g = d.gpu
  const empty = g.message || 'GPU 不可用'
  return [
    card('gp-gauge', 'GPU 实时使用率',
      g.available ? gaugeOption(g.gpuPercent) : null, 230,
      g.available ? shortText(g.deviceName, 22) : '', false, empty),
    card('gp-history', '使用率 / 专用显存历史',
      g.available && has(g.history) ? gpuHistoryOption(g) : null, 240,
      `最近 ${g.windowSec || 60} 秒`, true, empty),
    card('gp-memory', '显存占用（内环共享 / 外环专用）',
      g.available && g.dedicatedTotalMB > 0 ? memoryOption(g) : null,
      240, g.available ? `专用 ${fmtMB(g.dedicatedTotalMB)}` : '', false, empty),
    card('gp-proc', '进程显存 TopN',
      g.available && has(g.processes) ? hBarOption(g.processes, ' MB') : null,
      240, '按专用显存 MB', false, empty),
    card('gp-sensor', '温度 / 功耗 / 风扇',
      g.available ? sensorOption(g) : null, 210,
      '读不到的传感器不显示', true, '当前设备未提供温度 / 功耗 / 风扇传感器'),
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
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="min-w-0">
          <p class="wb-eyebrow mb-1">System Dashboard</p>
          <h1 class="text-base font-semibold text-c-strong">系统运行仪表盘</h1>
          <p class="mt-1 text-xs text-c-muted">
            聚合榜单 · 监听端口 · GPU · 整机资源 · 应用运行状态
            <span class="mx-1.5 text-c-placeholder">|</span>
            更新于 <span class="font-mono text-c-secondary">{{ data?.generatedAt || '—' }}</span>
          </p>
        </div>
        <div class="flex shrink-0 items-center gap-3">
          <el-switch v-model="autoRefresh" size="small" active-text="自动刷新" />
          <el-button size="small" :loading="loading" @click="tick()">
            <el-icon class="mr-1"><Refresh /></el-icon>刷新
          </el-button>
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
          <div
            v-for="k in kpis"
            :key="k.label"
            class="wb-card relative overflow-hidden px-3.5 py-3"
          >
            <div
              class="absolute inset-x-0 top-0 h-px"
              :style="{ background: `linear-gradient(90deg, transparent, ${k.color}, transparent)` }"
            />
            <div class="wb-label">{{ k.label }}</div>
            <div class="mt-1.5 font-mono text-xl font-semibold" :style="{ color: k.color }">
              {{ k.value }}
            </div>
            <div class="mt-1 truncate text-[10.5px] text-c-placeholder" :title="k.sub">{{ k.sub }}</div>
          </div>
        </section>

        <!-- 整机资源概览：与「进程资源」页顶部三张汇总卡同口径 -->
        <section class="mt-3 grid grid-cols-1 gap-3 md:grid-cols-3">
          <div class="wb-panel px-4 py-3">
            <div class="flex items-baseline justify-between gap-2">
              <span class="text-[11px] tracking-wide text-c-muted">CPU 占用（全部核心）</span>
              <span v-if="!resReady" class="shrink-0 text-[10px] text-c-placeholder" :title="res.message">
                采集不可用
              </span>
              <span v-else-if="res.warming" class="shrink-0 text-[10px] text-c-placeholder">
                正在建立 CPU 基线
              </span>
            </div>
            <div class="mt-1 font-mono text-xl font-semibold text-amber-400">
              {{ resReady && !res.warming ? fmtPct(res.cpuPercent) : '—' }}
            </div>
            <div class="mt-1 h-1 overflow-hidden rounded-full bg-c-fill">
              <div
                class="h-full rounded-full bg-amber-400 transition-[width] duration-500"
                :style="{ width: resReady && !res.warming ? barWidth(res.cpuPercent) : '0%' }"
              />
            </div>
          </div>

          <div class="wb-panel px-4 py-3">
            <div class="flex items-baseline justify-between gap-2">
              <span class="text-[11px] tracking-wide text-c-muted">物理内存</span>
              <span v-if="!resReady" class="shrink-0 text-[10px] text-c-placeholder" :title="res.message">
                采集不可用
              </span>
            </div>
            <div class="mt-1 font-mono text-xl font-semibold text-sky-300">
              <template v-if="resReady">
                {{ memParts.num }}<span class="ml-1 text-xs font-normal">{{ memParts.unit }}</span>
                <span class="ml-1 text-xs font-normal text-c-placeholder">
                  / {{ res.totalMemoryBytes > 0 ? fmtSize(res.totalMemoryBytes) : '—' }}
                </span>
              </template>
              <template v-else>—</template>
            </div>
            <div class="mt-1 h-1 overflow-hidden rounded-full bg-c-fill">
              <div
                class="h-full rounded-full bg-sky-300 transition-[width] duration-500"
                :style="{ width: resReady ? barWidth(res.memoryPercent) : '0%' }"
              />
            </div>
          </div>

          <div class="wb-panel px-4 py-3">
            <div class="flex items-baseline justify-between gap-2">
              <span class="text-[11px] tracking-wide text-c-muted">专用显存</span>
              <span v-if="!resReady" class="shrink-0 text-[10px] text-c-placeholder" :title="res.message">
                采集不可用
              </span>
              <span v-else-if="!vramReady" class="shrink-0 text-[10px] text-c-placeholder" :title="res.message">
                GPU 计数器不可用
              </span>
            </div>
            <div class="mt-1 font-mono text-xl font-semibold text-violet-300">
              <template v-if="vramReady">
                {{ vramParts.num }}<span class="ml-1 text-xs font-normal">{{ vramParts.unit }}</span>
                <span class="ml-1 text-xs font-normal text-c-placeholder">
                  / {{ fmtSize(res.dedicatedTotalBytes) }}
                </span>
              </template>
              <template v-else>—</template>
            </div>
            <div class="mt-1 h-1 overflow-hidden rounded-full bg-c-fill">
              <div
                class="h-full rounded-full bg-violet-300 transition-[width] duration-500"
                :style="{ width: vramReady ? barWidth(res.vramPercent) : '0%' }"
              />
            </div>
          </div>
        </section>

        <!-- 分区切换 -->
        <div class="mt-4 flex flex-wrap items-center gap-1 rounded-lg border border-c-border-soft bg-c-surface p-1">
          <button
            v-for="t in tabs"
            :key="t.key"
            class="flex items-center rounded-md px-3 py-1.5 text-xs transition"
            :class="
              activeTab === t.key
                ? 'bg-brand-500/15 text-brand-300 ring-1 ring-inset ring-brand-500/25'
                : 'text-c-muted hover:bg-c-fill-faint hover:text-c-text'
            "
            @click="activeTab = t.key"
          >
            <el-icon class="mr-1.5"><component :is="t.icon" /></el-icon>
            {{ t.label }}
          </button>
          <span class="ml-auto pr-2 text-[10.5px] text-c-placeholder">
            {{ activeCards.length }} 张图表
          </span>
        </div>

        <!-- 图表网格：切换分区时重建实例，避免 v-show 下 0×0 画布残留 -->
        <div :key="activeTab" class="mt-3 grid grid-cols-1 gap-3 xl:grid-cols-2">
          <section
            v-for="c in activeCards"
            :key="c.key"
            class="wb-panel flex min-w-0 flex-col px-3 pb-2 pt-3"
            :class="c.span ? 'xl:col-span-2' : ''"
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

        <!-- 运行信息明细（总览分区） -->
        <section v-if="activeTab === 'overview'" class="wb-panel mt-3 p-4">
          <h3 class="wb-section-title mb-3">应用运行信息</h3>
          <dl class="grid grid-cols-2 gap-x-8 gap-y-2.5 text-xs md:grid-cols-3">
            <div
              v-for="row in systemRows"
              :key="row.label"
              class="flex items-baseline justify-between gap-3 border-b border-c-border-soft pb-1.5"
            >
              <dt class="shrink-0 text-c-muted">{{ row.label }}</dt>
              <dd class="truncate text-right font-mono text-[11.5px] text-c-text" :title="row.value">
                {{ row.value }}
              </dd>
            </div>
          </dl>

          <div class="mt-4">
            <div class="wb-label mb-1.5">数据文件</div>
            <div class="grid gap-1.5 md:grid-cols-2">
              <div
                v-for="f in data.system.files"
                :key="f.path"
                class="flex items-center justify-between gap-3 rounded-md bg-c-fill-faint px-2.5 py-1.5"
              >
                <div class="min-w-0">
                  <div class="text-[11.5px] text-c-text">{{ f.name }}</div>
                  <div class="truncate font-mono text-[10px] text-c-placeholder" :title="f.path">
                    {{ f.path }}
                  </div>
                </div>
                <div class="shrink-0 text-right">
                  <div class="font-mono text-[11px] text-sky-300/90">
                    {{ f.exists ? fmtSize(f.bytes) : '缺失' }}
                  </div>
                  <div v-if="f.exists" class="text-[10px] text-c-placeholder">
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

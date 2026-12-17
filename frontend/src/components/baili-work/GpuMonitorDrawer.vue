<script setup lang="ts">
/**
 * GPU 进程监控抽屉：指标进度条 + 多指标折线，针对「占用 GPU 的程序」里选中的那一个进程。
 *
 * 数据链路与进程资源页的「监听」同构：Go 侧后台 goroutine 按 intervalMs 采样并
 * 保留 windowSec 的历史，前端每秒用 since 增量拉取，因此切走选项卡 / 隐藏窗口
 * 时曲线不断档。历史按 PID 保存在应用进程内：关闭抽屉只暂停采样、不清零，
 * 重新打开用 since=0 拉回整段曲线；只有「重新采样」或退出应用才清空。
 *
 * 两种监控对象：
 *   - 本进程：该 PID 的 GPU 使用率 / 专用显存 / 共享显存 / CPU / 内存；
 *   - 整卡：显卡全局的使用率 / 显存 / 功耗 / 温度 / 风扇。
 * 功耗、温度、风扇只有整卡口径，进程视角下也一并展示（标注「整卡」），
 * 读不到的指标整张卡片不出现，而不是画一条贴底的直线。
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'

import EChart from '@/components/baili-work/EChart.vue'
import {
  fetchGpuMonitor,
  isWailsRuntime,
  logger,
  resetGpuMonitor,
  setGpuMonitor,
  stopGpuMonitor,
} from '@/api/backend'
import { useI18n } from '@/i18n'
import type { EChartsCoreOption } from 'echarts/core'
import type { GpuCapabilities, GpuDevice, GpuMonitorPoint, GpuMonitorState } from '@/types/gpu'
import { useChartColors } from '@/utils/chartColors'
import { downsampleSeries } from '@/utils/series-downsample'

const { t, locale } = useI18n()

/** 图表绘制点上限：原始点全留在前端供峰值/悬停使用，仅绘制时抽稀 */
const CHART_MAX_POINTS = 600

const props = defineProps<{
  open: boolean
  pid: number
  /** 列表里的进程名，作为快照尚未到位时的标题兜底 */
  name: string
  /** 页面已采到的显卡信息，用于首屏分母与标题 */
  device: GpuDevice | null
  /** 页面已采到的能力集，用于首屏决定哪些指标卡出现 */
  capabilities: GpuCapabilities | null
  /** GPU 计数器是否可用；不可用时整卡相关卡片显示占位说明 */
  gpuReady: boolean
}>()
const emit = defineEmits<{ (e: 'close'): void }>()

const POLL_UI_MS = 1000

const intervalOptions = computed(() => [
  { label: t('tools.interval.sec', { n: 1 }), value: 1000 },
  { label: t('tools.interval.sec', { n: 2 }), value: 2000 },
  { label: t('tools.interval.sec', { n: 5 }), value: 5000 },
  { label: t('tools.interval.sec', { n: 10 }), value: 10000 },
  { label: t('tools.interval.sec', { n: 30 }), value: 30000 },
  { label: t('tools.interval.sec', { n: 60 }), value: 60000 },
])
const windowOptions = computed(() => [
  { label: t('tools.window.min', { n: 5 }), value: 300 },
  { label: t('tools.window.min', { n: 15 }), value: 900 },
  { label: t('tools.window.min', { n: 30 }), value: 1800 },
  { label: t('tools.window.hour', { n: 1 }), value: 3600 },
  { label: t('tools.window.hour', { n: 2 }), value: 7200 },
  { label: t('tools.window.hour', { n: 6 }), value: 21600 },
])

const colors = useChartColors()
const LABEL = computed(() => colors.value.label)
const TEXT = computed(() => colors.value.text)
const SHELL = computed(() => colors.value.surface)
const TOOLTIP = computed(() => colors.value.tooltip)

/** ECharts 按需注册后 option 是严格字面量联合类型，统一用断言收口 */
type RawOption = Record<string, unknown>
function opt(o: RawOption): EChartsCoreOption {
  return o as unknown as EChartsCoreOption
}

type Unit = 'pct' | 'bytes' | 'w' | 'c'

function fmtSize(bytes: number): string {
  if (!bytes || bytes <= 0) return '0 B'
  if (bytes >= 1024 ** 3) return `${(bytes / 1024 ** 3).toFixed(2)} GB`
  if (bytes >= 1024 ** 2) return `${(bytes / 1024 ** 2).toFixed(0)} MB`
  return `${(bytes / 1024).toFixed(0)} KB`
}

function fmtPct(v: number): string {
  return `${Number(v ?? 0).toFixed(1)}%`
}

function fmtValue(v: number, unit: Unit): string {
  if (unit === 'pct') return fmtPct(v)
  if (unit === 'bytes') return fmtSize(v)
  if (unit === 'w') return `${v.toFixed(1)} W`
  return `${v.toFixed(0)} °C`
}

function fmtAxisValue(v: number, unit: Unit): string {
  if (unit === 'pct') return `${v.toFixed(0)}%`
  if (unit === 'w') return `${v.toFixed(0)}W`
  if (unit === 'c') return `${v.toFixed(0)}°`
  if (v >= 1024 ** 3) return `${(v / 1024 ** 3).toFixed(1)}G`
  if (v >= 1024 ** 2) return `${(v / 1024 ** 2).toFixed(0)}M`
  return `${v.toFixed(0)}`
}

const pad = (n: number): string => String(n).padStart(2, '0')

/** 悬停提示的第二行：15:22:14 2026/11/11 */
function fmtDateTime(ts: number): string {
  const d = new Date(ts)
  if (Number.isNaN(d.getTime())) return '—'
  return `${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())} ${d.getFullYear()}/${pad(d.getMonth() + 1)}/${pad(d.getDate())}`
}

function fmtClock(ts: number, withSeconds: boolean): string {
  const d = new Date(ts)
  if (Number.isNaN(d.getTime())) return ''
  return withSeconds
    ? `${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
    : `${pad(d.getHours())}:${pad(d.getMinutes())}`
}

function withAlpha(hex: string, alpha: number): string {
  const h = hex.replace('#', '')
  const r = parseInt(h.slice(0, 2), 16)
  const g = parseInt(h.slice(2, 4), 16)
  const b = parseInt(h.slice(4, 6), 16)
  return `rgba(${r},${g},${b},${alpha})`
}

function clampPct(v: number): number {
  if (!Number.isFinite(v)) return 0
  return Math.max(0, Math.min(100, v))
}

// ---------------------------------------------------------------------------
// 状态
// ---------------------------------------------------------------------------

const intervalMs = ref(1000)
/** 默认 15 分钟：打开抽屉先看一小段近期走势，需要更长可自行切换 */
const windowSec = ref(900)
const scope = ref<'proc' | 'device'>('proc')
const points = ref<GpuMonitorPoint[]>([])
const state = ref<GpuMonitorState | null>(null)
const error = ref('')
const pageVisible = ref(true)

const drawerOpen = computed({
  get: () => props.open,
  set: (v: boolean) => {
    if (!v) emit('close')
  },
})
const chartVisible = computed(() => props.open && pageVisible.value)

const windowLabel = computed(
  () => windowOptions.value.find((o) => o.value === windowSec.value)?.label ?? t('tools.interval.sec', { n: windowSec.value }),
)
const intervalLabel = computed(
  () => intervalOptions.value.find((o) => o.value === intervalMs.value)?.label ?? t('tools.interval.sec', { n: intervalMs.value / 1000 }),
)

const monName = computed(() => state.value?.name || props.name || `PID ${props.pid}`)
const deviceName = computed(() => state.value?.deviceName || props.device?.name || '')
const caps = computed<GpuCapabilities>(
  () => state.value?.capabilities ?? props.capabilities ?? { temperature: false, power: false, fan: false },
)

const lastSampleText = computed(() => {
  const ts = state.value?.lastSampleAt || (points.value.length ? points.value[points.value.length - 1].ts : 0)
  return ts ? fmtClock(ts, true) : '—'
})

/** 最新点：当前值取它；进程已退出时进程级读数应归零 */
const latest = computed<GpuMonitorPoint | null>(() => (points.value.length ? points.value[points.value.length - 1] : null))
const procStopped = computed(() => (scope.value === 'proc' ? !!latest.value && !latest.value.present : false))

/** 某个指标在已采到的点里是否出现过非零值；读不到的指标不单独出卡片 */
function hasSignal(pick: (p: GpuMonitorPoint) => number): boolean {
  const list = points.value
  if (list.length === 0) {
    const c = latest.value
    return c ? pick(c) > 0 : false
  }
  return list.some((p) => pick(p) > 0)
}

/** 进度条分母：优先用监控状态里的实时值，其次退回页面的设备信息 */
const dedicatedTotal = computed(() => state.value?.dedicatedTotalBytes || props.device?.dedicatedTotalBytes || 0)
const sharedTotal = computed(() => state.value?.sharedTotalBytes || props.device?.sharedTotalBytes || 0)
const memoryTotal = computed(() => state.value?.totalMemoryBytes || 0)
const logicalCpus = computed(() => state.value?.logicalCpus || 0)

// ---------------------------------------------------------------------------
// 指标进度条：细轨道 + 彩色填充 + 右端占比读数，原始读数在卡片右上角
// ---------------------------------------------------------------------------

interface MetricBar {
  key: string
  title: string
  /** 进度条占比，统一 0-100 */
  value: number
  color: string
  /** 卡片右上角的原始读数，如「3.03 / 15.73 GB」 */
  caption: string
}

/** 进度条宽度：保留 0.5% 可见下限，避免极小占比完全看不见 */
function barWidth(value: number): string {
  return `${Math.max(0.5, clampPct(value)).toFixed(1)}%`
}

const bars = computed<MetricBar[]>(() => {
  const c = latest.value
  const list: MetricBar[] = []

  const push = (g: MetricBar): void => {
    list.push({ ...g, value: clampPct(g.value) })
  }

  if (scope.value === 'proc') {
    const vramPct = dedicatedTotal.value > 0 && c ? (c.procDedicatedBytes / dedicatedTotal.value) * 100 : 0
    const memPct = memoryTotal.value > 0 && c ? (c.procMemoryBytes / memoryTotal.value) * 100 : 0
    push({
      key: 'gpu',
      title: t('tools.gpu.metricUtil'),
      value: c ? c.procGpuPercent : 0,
      color: colors.value.brand,
      caption: c ? t('tools.gpu.drawer.deviceCaption', { pct: fmtPct(c.gpuPercent) }) : t('tools.gpu.drawer.waitingSample'),
    })
    push({
      key: 'vram',
      title: t('tools.gpu.metricDedicated'),
      value: vramPct,
      color: colors.value.violet,
      caption: c && dedicatedTotal.value > 0
        ? `${fmtSize(c.procDedicatedBytes)} / ${fmtSize(dedicatedTotal.value)}`
        : t('tools.common.totalUnknown'),
    })
    push({
      key: 'cpu',
      title: t('tools.gpu.drawer.cpuUsage'),
      value: c ? c.procCpuPercent : 0,
      color: colors.value.amber,
      caption: logicalCpus.value > 0
        ? t('tools.gpu.drawer.logicalCoresCount', { count: logicalCpus.value })
        : t('tools.gpu.drawer.allLogicalCores'),
    })
    push({
      key: 'mem',
      title: t('tools.gpu.drawer.memWorkingSet'),
      value: memPct,
      color: colors.value.sky,
      caption: c && memoryTotal.value > 0
        ? `${fmtSize(c.procMemoryBytes)} / ${fmtSize(memoryTotal.value)}`
        : t('tools.common.totalUnknown'),
    })
    return list
  }

  // 整卡：显卡全局读数；功耗/温度/风扇按「有传感器且有信号」再追加
  const candidates: { key: string; title: string; value: number; color: string; caption: string; show: boolean }[] = [
    {
      key: 'gpu',
      title: t('tools.gpu.metricUtil'),
      value: c ? c.gpuPercent : 0,
      color: colors.value.brand,
      caption: t('tools.gpu.drawer.gpuGlobal'),
      show: true,
    },
    {
      key: 'vram',
      title: t('tools.gpu.metricDedicated'),
      value: c && dedicatedTotal.value > 0 ? (c.dedicatedUsedBytes / dedicatedTotal.value) * 100 : 0,
      color: colors.value.violet,
      caption: c && dedicatedTotal.value > 0
        ? `${fmtSize(c.dedicatedUsedBytes)} / ${fmtSize(dedicatedTotal.value)}`
        : t('tools.common.totalUnknown'),
      show: props.gpuReady,
    },
    {
      key: 'shared',
      title: t('tools.gpu.metricShared'),
      value: c && sharedTotal.value > 0 ? (c.sharedUsedBytes / sharedTotal.value) * 100 : 0,
      color: colors.value.cyan,
      caption: c && sharedTotal.value > 0
        ? `${fmtSize(c.sharedUsedBytes)} / ${fmtSize(sharedTotal.value)}`
        : t('tools.common.totalUnknown'),
      show: props.gpuReady,
    },
    {
      key: 'power',
      title: t('tools.gpu.metricPower'),
      value: c && c.powerLimitW > 0 ? (c.powerW / c.powerLimitW) * 100 : 0,
      color: colors.value.purple,
      caption: c && c.powerLimitW > 0 ? `${c.powerW.toFixed(1)} / ${c.powerLimitW.toFixed(0)} W` : t('tools.common.unreadable'),
      show: caps.value.power && hasSignal((p) => p.powerW),
    },
    {
      key: 'temp',
      title: t('tools.gpu.metricTemp'),
      value: c ? c.tempC : 0,
      color: colors.value.rose,
      caption: c ? `${c.tempC.toFixed(0)} °C` : t('tools.common.unreadable'),
      show: caps.value.temperature && hasSignal((p) => p.tempC),
    },
    {
      key: 'fan',
      title: t('tools.gpu.metricFan'),
      value: c ? c.fanPercent : 0,
      color: colors.value.emerald,
      caption: c ? `${c.fanPercent.toFixed(0)} %` : t('tools.common.unreadable'),
      show: caps.value.fan && hasSignal((p) => p.fanPercent),
    },
  ]
  for (const g of candidates.filter((x) => x.show).slice(0, 4)) {
    push({ key: g.key, title: g.title, value: g.value, color: g.color, caption: g.caption })
  }
  return list
})

// ---------------------------------------------------------------------------
// 折线：每项指标一张 strip（口径同任务管理器 GPU 页，单位不同不混轴）
// ---------------------------------------------------------------------------

interface StripSpec {
  key: string
  title: string
  /** 副标题：说明是整卡还是本进程 */
  note: string
  color: string
  unit: Unit
  pick: (p: GpuMonitorPoint) => number
  /** 该指标是否有可信读数；false 时整条不出现 */
  show: boolean
}

const stripSpecs = computed<StripSpec[]>(() => {
  const proc = scope.value === 'proc'
  const list: StripSpec[] = []

  if (proc) {
    list.push(
      {
        key: 'proc-gpu',
        title: t('tools.gpu.metricUtil'),
        note: t('tools.gpu.drawer.noteProc'),
        color: colors.value.brand,
        unit: 'pct',
        pick: (p) => p.procGpuPercent,
        show: true,
      },
      {
        key: 'proc-vram',
        title: t('tools.gpu.metricDedicated'),
        note: t('tools.gpu.drawer.noteProc'),
        color: colors.value.violet,
        unit: 'bytes',
        pick: (p) => p.procDedicatedBytes,
        show: props.gpuReady,
      },
      {
        key: 'proc-shared',
        title: t('tools.gpu.metricShared'),
        note: t('tools.gpu.drawer.noteProc'),
        color: colors.value.cyan,
        unit: 'bytes',
        pick: (p) => p.procSharedBytes,
        show: props.gpuReady,
      },
      {
        key: 'proc-cpu',
        title: t('tools.gpu.drawer.cpuUsage'),
        note: t('tools.gpu.drawer.noteProc'),
        color: colors.value.amber,
        unit: 'pct',
        pick: (p) => p.procCpuPercent,
        show: true,
      },
      {
        key: 'proc-mem',
        title: t('tools.gpu.drawer.memWorkingSet'),
        note: t('tools.gpu.drawer.noteProc'),
        color: colors.value.sky,
        unit: 'bytes',
        pick: (p) => p.procMemoryBytes,
        show: true,
      },
    )
  } else {
    list.push(
      {
        key: 'dev-gpu',
        title: t('tools.gpu.metricUtil'),
        note: t('tools.gpu.drawer.noteDevice'),
        color: colors.value.brand,
        unit: 'pct',
        pick: (p) => p.gpuPercent,
        show: true,
      },
      {
        key: 'dev-vram',
        title: t('tools.gpu.metricDedicated'),
        note: t('tools.gpu.drawer.noteDevice'),
        color: colors.value.violet,
        unit: 'bytes',
        pick: (p) => p.dedicatedUsedBytes,
        show: props.gpuReady,
      },
      {
        key: 'dev-shared',
        title: t('tools.gpu.metricShared'),
        note: t('tools.gpu.drawer.noteDevice'),
        color: colors.value.cyan,
        unit: 'bytes',
        pick: (p) => p.sharedUsedBytes,
        show: props.gpuReady,
      },
    )
  }

  // 功耗 / 温度 / 风扇只有整卡口径：两种视角都展示，避免「看进程时看不到温度」
  list.push(
    {
      key: 'dev-power',
      title: t('tools.gpu.metricPower'),
      note: t('tools.gpu.drawer.noteDevice'),
      color: colors.value.purple,
      unit: 'w',
      pick: (p) => p.powerW,
      show: caps.value.power && hasSignal((p) => p.powerW),
    },
    {
      key: 'dev-temp',
      title: t('tools.gpu.metricTemp'),
      note: t('tools.gpu.drawer.noteDevice'),
      color: colors.value.rose,
      unit: 'c',
      pick: (p) => p.tempC,
      show: caps.value.temperature && hasSignal((p) => p.tempC),
    },
    {
      key: 'dev-fan',
      title: t('tools.gpu.metricFan'),
      note: t('tools.gpu.drawer.noteDevice'),
      color: colors.value.emerald,
      unit: 'pct',
      pick: (p) => p.fanPercent,
      show: caps.value.fan && hasSignal((p) => p.fanPercent),
    },
  )
  return list.filter((s) => s.show)
})

/** 折线 option：时间轴 + 面积渐变 + 悬停读数 + 峰值标注 */
function lineOption(spec: StripSpec, maxVal: number, maxTs: number): EChartsCoreOption | null {
  if (!chartVisible.value) return null
  const list = points.value
  if (list.length === 0) return null
  void locale.value
  const exitedTooltip = t('tools.gpu.drawer.exitedTooltip')
  const peakLabel = t('tools.common.peak')

  const end = list[list.length - 1].ts
  const start = end - windowSec.value * 1000
  const procSeries = spec.key.startsWith('proc-')
  // 同 ProcessMonitorDrawer：每秒最多 8 条 strip × 20000 点重建会撑高 GPU 进程
  // 常驻内存。抽稀到 600 点，保留峰值与「进程已退出」断点，卡片仍取全量点。
  const drawn = downsampleSeries(
    list,
    (p) => (procSeries && !p.present ? null : spec.pick(p)),
    CHART_MAX_POINTS,
  )
  const data: [number, number | null][] = drawn.map((p) => [
    p.ts,
    procSeries && !p.present ? null : spec.pick(p),
  ])

  return opt({
    animation: false,
    textStyle: { fontFamily: 'inherit' },
    grid: { left: 58, right: 14, top: 16, bottom: 22 },
    tooltip: {
      ...TOOLTIP.value,
      trigger: 'axis',
      confine: true,
      axisPointer: {
        type: 'line',
        lineStyle: { color: colors.value.splitStrong, width: 1, type: 'dashed' },
      },
      formatter: (raw: unknown) => {
        const arr = Array.isArray(raw) ? raw : [raw]
        const first = arr[0] as { axisValue?: number; value?: [number, number | null] } | undefined
        const ts = Number(first?.axisValue ?? first?.value?.[0] ?? end)
        const v = first?.value?.[1]
        const text = v === null || v === undefined ? exitedTooltip : fmtValue(Number(v), spec.unit)
        return `<div style="line-height:1.7"><b style="color:${spec.color};font-size:12px">${text}</b><br/><span style="color:${LABEL.value};font-size:11px">${fmtDateTime(ts)}</span></div>`
      },
    },
    xAxis: {
      type: 'time',
      min: start,
      max: end,
      axisLine: { lineStyle: { color: colors.value.axis } },
      axisTick: { show: false },
      axisLabel: {
        color: LABEL.value,
        fontSize: 10,
        hideOverlap: true,
        formatter: (v: number) => fmtClock(v, windowSec.value <= 900),
      },
      splitLine: { show: true, lineStyle: { color: colors.value.split } },
      splitNumber: 8,
    },
    yAxis: {
      type: 'value',
      // 百分比类指标从 0 起算，否则 3%~15% 的波动会被放大成满屏锯齿；
      // 字节类保留 scale，避免长曲线被 0 基线压平。
      scale: spec.unit !== 'pct',
      min: spec.unit === 'pct' ? 0 : undefined,
      splitNumber: 3,
      axisLine: { show: false },
      axisTick: { show: false },
      axisLabel: {
        color: LABEL.value,
        fontSize: 10,
        formatter: (v: number) => fmtAxisValue(v, spec.unit),
      },
      splitLine: { show: true, lineStyle: { color: colors.value.split } },
    },
    series: [
      {
        type: 'line',
        name: spec.title,
        showSymbol: false,
        smooth: 0.15,
        connectNulls: false,
        lineStyle: { width: 1.6, color: spec.color },
        itemStyle: { color: spec.color },
        areaStyle: {
          color: {
            type: 'linear', x: 0, y: 0, x2: 0, y2: 1,
            colorStops: [
              { offset: 0, color: withAlpha(spec.color, 0.34) },
              { offset: 1, color: withAlpha(spec.color, 0.02) },
            ],
          },
        },
        data,
        // 峰值用显式坐标打点，保证图上标注与卡片「区间峰值」是同一个数
        markPoint: {
          symbol: 'circle',
          symbolSize: 6,
          itemStyle: { color: spec.color, borderColor: SHELL.value, borderWidth: 1 },
          label: {
            show: true,
            position: 'top',
            distance: 6,
            color: TEXT.value,
            fontSize: 10,
            formatter: () => fmtValue(maxVal, spec.unit),
          },
          data: maxTs > 0 ? [{ coord: [maxTs, maxVal], value: maxVal, name: peakLabel }] : [],
        },
      },
    ],
  })
}

/** 每条 strip 的当前值 / 区间峰值 / option */
const strips = computed(() => {
  const list = points.value
  const last = list.length ? list[list.length - 1] : null
  return stripSpecs.value.map((spec) => {
    // 峰值只统计进程仍在运行的点，退出后补的 0 点不参与，也不拉低历史峰值
    const usable = spec.key.startsWith('proc-') ? list.filter((p) => p.present) : list
    let max = 0
    let maxTs = 0
    for (const p of usable) {
      const v = spec.pick(p)
      if (Number.isFinite(v) && v > max) {
        max = v
        maxTs = p.ts
      }
    }
    const latestValue = last && (!spec.key.startsWith('proc-') || last.present) ? spec.pick(last) : 0
    return {
      ...spec,
      option: lineOption(spec, max, maxTs),
      latest: latestValue,
      max,
    }
  })
})

// ---------------------------------------------------------------------------
// 采样驱动
// ---------------------------------------------------------------------------

let disposed = false
let generation = 0
let timer: number | undefined
let lastTs = 0
let stopChain: Promise<unknown> = Promise.resolve()

function clearTimer(): void {
  if (timer) window.clearTimeout(timer)
  timer = undefined
}

function trim(): void {
  const cutoff = Date.now() - windowSec.value * 1000
  const kept = points.value.filter((p) => p.ts >= cutoff)
  if (kept.length !== points.value.length) points.value = kept
  if (points.value.length > 20000) points.value = points.value.slice(-20000)
}

async function pull(): Promise<void> {
  if (isWailsRuntime()) {
    const data = await fetchGpuMonitor(lastTs)
    state.value = data.state
    const fresh = data.points.filter((p) => p.ts > lastTs)
    if (fresh.length) {
      points.value = [...points.value, ...fresh]
      lastTs = fresh[fresh.length - 1].ts
      trim()
    }
    if (data.state.message && data.state.message !== '监控未启动') {
      logger.warn('GPU 监控提示', data.state.message)
    }
    return
  }
  if (!import.meta.env.DEV) return

  const { previewGpuMonitorPoint, previewGpuMonitorState } = await import('@/api/preview-gpu')
  const now = Date.now()
  const step = intervalMs.value
  const added: GpuMonitorPoint[] = []
  // 页面隐藏很久时不要一次补齐两万个点，最多从 60 秒前开始
  let t = lastTs > 0
    ? Math.max(lastTs + step, now - 60_000)
    : now - Math.min(windowSec.value, 60) * 1000
  while (t <= now && added.length < 20000) {
    added.push(previewGpuMonitorPoint(props.pid, t))
    t += step
  }
  if (added.length) {
    points.value = [...points.value, ...added]
    lastTs = added[added.length - 1].ts
    trim()
  }
  state.value = previewGpuMonitorState(
    props.pid, props.name, intervalMs.value, windowSec.value, points.value.length, now,
  )
}

async function loop(gen: number): Promise<void> {
  if (disposed || gen !== generation || !props.open) return
  try {
    await pull()
  } catch (err) {
    const msg = err instanceof Error ? err.message : String(err)
    error.value = t('tools.gpu.drawer.pollFailed', { error: msg })
    logger.error('GPU 监控采样失败', msg)
  }
  if (disposed || gen !== generation || !props.open) return
  timer = window.setTimeout(() => void loop(gen), POLL_UI_MS)
}

async function start(): Promise<void> {
  clearTimer()
  const gen = ++generation
  // 串行等待上一次停止：关闭抽屉是异步暂停，必须等它完成再重启，
  // 否则后到的 stop 会把刚启动的新会话也停掉。
  await stopChain
  if (disposed || gen !== generation || !props.open) return

  // 前端缓存先清掉，随后 loop 用 lastTs=0 从后端拉回该 PID 保留的整段历史
  points.value = []
  state.value = null
  error.value = ''
  lastTs = 0
  try {
    if (isWailsRuntime()) {
      state.value = await setGpuMonitor(props.pid, intervalMs.value, windowSec.value)
    } else if (import.meta.env.DEV) {
      const { previewGpuMonitorHistory, previewGpuMonitorState } = await import('@/api/preview-gpu')
      points.value = previewGpuMonitorHistory(props.pid, intervalMs.value, windowSec.value)
      lastTs = points.value.length ? points.value[points.value.length - 1].ts : 0
      state.value = previewGpuMonitorState(
        props.pid, props.name, intervalMs.value, windowSec.value, points.value.length,
      )
    } else {
      error.value = t('tools.gpu.drawer.previewError')
    }
  } catch (err) {
    const msg = err instanceof Error ? err.message : String(err)
    error.value = t('tools.gpu.drawer.startFailed', { error: msg })
    logger.error('启动 GPU 监控失败', msg)
  }
  if (!disposed && gen === generation && props.open) void loop(gen)
}

/** 关闭抽屉：只暂停后端采样，前端缓存与后端历史都不清，下次打开接着看 */
function requestStop(): void {
  generation++
  clearTimer()
  if (isWailsRuntime()) {
    stopChain = stopChain
      .then(() => stopGpuMonitor())
      .catch((err) => logger.warn('暂停 GPU 监控失败', String(err)))
  }
}

/** 「重新采样」按 PID 清空前后端历史；采样循环不停，下一帧即新曲线起点 */
async function restart(): Promise<void> {
  clearTimer()
  const gen = ++generation
  points.value = []
  state.value = null
  lastTs = 0
  error.value = ''
  if (isWailsRuntime()) {
    try {
      await resetGpuMonitor(props.pid)
    } catch (err) {
      const msg = err instanceof Error ? err.message : String(err)
      logger.warn('重置 GPU 监控历史失败', msg)
      error.value = t('tools.gpu.drawer.resetFailed', { error: msg })
    }
  }
  if (!disposed && gen === generation && props.open) void loop(gen)
}

async function applySettings(): Promise<void> {
  if (!props.open) return
  trim()
  try {
    if (isWailsRuntime()) {
      state.value = await setGpuMonitor(props.pid, intervalMs.value, windowSec.value)
    } else if (import.meta.env.DEV) {
      const { previewGpuMonitorHistory, previewGpuMonitorState } = await import('@/api/preview-gpu')
      points.value = previewGpuMonitorHistory(props.pid, intervalMs.value, windowSec.value)
      lastTs = points.value.length ? points.value[points.value.length - 1].ts : 0
      state.value = previewGpuMonitorState(
        props.pid, props.name, intervalMs.value, windowSec.value, points.value.length,
      )
    }
  } catch (err) {
    const msg = err instanceof Error ? err.message : String(err)
    error.value = t('tools.common.applySettingsFailed', { error: msg })
    logger.error('更新 GPU 监控设置失败', msg)
  }
}

watch(() => props.open, (open) => {
  if (open) void start()
  else requestStop()
})
watch(() => props.pid, () => {
  if (props.open) void start()
})
watch([intervalMs, windowSec], () => { void applySettings() })

function onVisibility(): void {
  pageVisible.value = document.visibilityState !== 'hidden'
}

onMounted(() => {
  document.addEventListener('visibilitychange', onVisibility)
  if (props.open) void start()
})

onBeforeUnmount(() => {
  disposed = true
  generation++
  clearTimer()
  document.removeEventListener('visibilitychange', onVisibility)
  if (isWailsRuntime() && props.open) {
    void stopGpuMonitor().catch((err) => logger.warn('卸载时暂停 GPU 监控失败', String(err)))
  }
})
</script>

<template>
  <el-drawer
    v-model="drawerOpen"
    direction="rtl"
    size="84%"
    :with-header="false"
    append-to-body
    class="wb-gpu-monitor-drawer"
  >
    <div class="flex h-full min-h-0 flex-col">
      <header class="shrink-0 border-b border-c-border-soft px-6 py-4">
        <div class="flex items-start justify-between gap-4">
          <div class="min-w-0">
            <div class="flex flex-wrap items-center gap-2">
              <h2 class="truncate text-lg font-semibold text-c-strong">
                {{ t('tools.gpu.drawer.title', { name: monName }) }}
              </h2>
              <el-tag size="small" effect="plain" type="info">PID {{ pid }}</el-tag>
              <el-tag size="small" effect="light" :type="state?.active ? 'success' : 'info'">
                {{ state?.active ? t('tools.gpu.monitoringTag') : t('tools.common.paused') }}
              </el-tag>
              <el-tag v-if="procStopped" size="small" effect="light" type="warning">{{ t('tools.gpu.drawer.procExited') }}</el-tag>
            </div>
            <p class="mt-1 text-xs text-c-placeholder">
              {{ t('tools.gpu.drawer.metaSummary', { interval: intervalLabel, window: windowLabel, count: points.length, last: lastSampleText }) }}
              <span v-if="deviceName"> · {{ deviceName }}</span>
              <span v-if="state?.message"> · {{ state.message }}</span>
            </p>
          </div>
          <el-button size="small" @click="drawerOpen = false">{{ t('common.close') }}</el-button>
        </div>
      </header>

      <!-- 采样设置 -->
      <div class="flex shrink-0 flex-wrap items-center gap-x-3 gap-y-2 border-b border-c-border-soft px-6 py-3">
        <span class="text-[11px] text-c-muted">{{ t('tools.common.sampleInterval') }}</span>
        <el-select v-model="intervalMs" size="small" class="!w-28">
          <el-option v-for="o in intervalOptions" :key="o.value" :label="o.label" :value="o.value" />
        </el-select>
        <span class="text-[11px] text-c-muted">{{ t('tools.common.timeWindow') }}</span>
        <el-select v-model="windowSec" size="small" class="!w-32">
          <el-option v-for="o in windowOptions" :key="o.value" :label="o.label" :value="o.value" />
        </el-select>
        <span class="text-[11px] text-c-muted">{{ t('tools.common.monitorTarget') }}</span>
        <el-radio-group v-model="scope" size="small">
          <el-radio-button value="proc">{{ t('tools.gpu.drawer.scopeProc') }}</el-radio-button>
          <el-radio-button value="device">{{ t('tools.gpu.drawer.scopeDevice') }}</el-radio-button>
        </el-radio-group>
        <el-button size="small" class="ml-auto" @click="restart">
          <el-icon class="mr-1"><Refresh /></el-icon>{{ t('tools.common.resample') }}
        </el-button>
      </div>

      <div class="min-h-0 flex-1 overflow-y-auto px-6 py-4">
        <el-alert v-if="error" type="error" :closable="false" :title="error" class="mb-3" />

        <!-- 进度条：占比 0-100，原始读数在卡片右上角 -->
        <div v-if="bars.length && latest" class="grid grid-cols-2 gap-3 lg:grid-cols-4">
          <section
            v-for="bar in bars"
            :key="bar.key"
            class="wb-panel flex min-h-[92px] flex-col justify-center gap-3 px-3.5 py-3"
          >
            <div class="flex shrink-0 items-baseline justify-between gap-2">
              <span class="truncate text-[11px] font-medium tracking-wide text-c-muted">{{ bar.title }}</span>
              <span class="truncate font-mono text-[10.5px]" :style="{ color: bar.color }">{{ bar.caption }}</span>
            </div>
            <div class="flex items-center gap-3">
              <div class="h-2 min-w-0 flex-1 overflow-hidden rounded-full bg-c-fill">
                <div
                  class="h-full rounded-full transition-[width] duration-500"
                  :style="{ width: barWidth(bar.value), background: bar.color }"
                />
              </div>
              <span
                class="w-14 shrink-0 text-right font-mono text-[12px] font-semibold"
                :style="{ color: bar.color }"
              >{{ bar.value.toFixed(1) }}%</span>
            </div>
          </section>
        </div>
        <div v-else class="wb-panel flex h-24 items-center justify-center text-sm text-c-placeholder">
          {{ t('tools.common.waitingFirstGpu') }}
        </div>

        <div class="mb-2 mt-5 flex items-baseline justify-between">
          <h3 class="wb-section-title">{{ t('tools.common.trendHeading') }}</h3>
          <span class="text-[10.5px] text-c-placeholder">
            {{ t('tools.common.trendHint') }}
          </span>
        </div>

        <div class="flex flex-col gap-3">
          <section
            v-for="s in strips"
            :key="`chart-${s.key}`"
            class="wb-panel flex min-h-0 flex-col px-3 pb-2 pt-2.5"
            style="height: 168px"
          >
            <div class="flex shrink-0 items-baseline justify-between gap-2">
              <span class="flex items-baseline gap-2">
                <span class="text-[11px] font-medium text-c-muted">{{ s.title }}</span>
                <span class="text-[10px] text-c-placeholder">{{ s.note }}</span>
              </span>
              <span class="flex items-baseline gap-3 text-[10.5px] text-c-placeholder">
                <span>
                  {{ t('tools.common.current') }}
                  <span class="font-mono" :style="{ color: s.color }">{{ fmtValue(s.latest, s.unit) }}</span>
                </span>
                <span>
                  {{ t('tools.common.peak') }}
                  <span class="font-mono">{{ fmtValue(s.max, s.unit) }}</span>
                </span>
              </span>
            </div>
            <div class="min-h-0 flex-1">
              <EChart v-if="s.option" :option="s.option" merge />
              <div v-else class="flex h-full items-center justify-center text-xs text-c-placeholder">
                {{ t('tools.common.waitingSamples') }}
              </div>
            </div>
          </section>
        </div>

        <p class="mt-4 pb-1 text-[10.5px] leading-relaxed text-c-placeholder">
          {{ t('tools.gpu.drawer.footerNote') }}
        </p>
      </div>
    </div>
  </el-drawer>
</template>

<style>
/* el-drawer 挂到 body 后不带 scoped 属性，用独特类名做全局覆盖 */
.wb-gpu-monitor-drawer.el-drawer {
  background: var(--c-surface);
}
.wb-gpu-monitor-drawer .el-drawer__body {
  padding: 0;
  overflow: hidden;
}
</style>

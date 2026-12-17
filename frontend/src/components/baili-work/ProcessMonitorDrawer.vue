<script setup lang="ts">
/**
 * 资源监听抽屉：折线图展示某软件（或整机）CPU / 内存 / 专用显存随时间的变化。
 *
 * 数据链路：Go 侧后台 goroutine 按 intervalMs 采样并保留 windowSec 的历史，
 * 前端每秒用 since 增量拉取新点，因此切走选项卡 / 隐藏窗口时曲线不断档。
 * 历史按软件 key 保存在应用进程内：关闭抽屉只暂停采样、不清零，重新打开时
 * 用 since=0 拉回整段曲线；只有点「重新采样」或退出应用才清空。
 * 浏览器预览（非 Wails 运行时）用确定性假数据流补满整个窗口，方便调版式
 * （?exited=1 可模拟软件退出，验证卡片归零与折线断开）。
 *
 * 软件退出后 Go 侧仍持续出点（present=false、软件级读数全 0），卡片当前值必须
 * 按最新点归零，不能停在退出前最后一个 present 点上；区间峰值仍取存活期间最大值。
 * 卡片同时展示「当前 / 系统总量 + 占比 + 进度条」，总量由页面传入的 host 提供。
 *
 * 图表交互按参考图实现：鼠标停在折线上显示「数值 + 完整日期时间」，
 * 折线最高点用圆点 + 数值标注；三项指标各一张图，单位不同不混轴。
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'

import EChart from '@/components/baili-work/EChart.vue'
import {
  fetchProcessMonitor,
  isWailsRuntime,
  logger,
  resetProcessMonitor,
  setProcessMonitor,
  stopProcessMonitor,
} from '@/api/backend'
import { useI18n } from '@/i18n'
import type { EChartsCoreOption } from 'echarts/core'
import type {
  ProcessHost,
  ProcessMonitorPoint,
  ProcessMonitorState,
} from '@/types/processes'
import { useChartColors } from '@/utils/chartColors'
import { downsampleSeries } from '@/utils/series-downsample'

const { t, locale } = useI18n()

/** 图表绘制点上限：原始点全留在前端供峰值/悬停使用，仅绘制时抽稀 */
const CHART_MAX_POINTS = 600

const props = defineProps<{
  open: boolean
  appKey: string
  appName: string
  /** GPU 计数器不可用时显存图显示占位说明，不画一条 0 直线 */
  gpuReady: boolean
  /** 本机资源总量，作为卡片「当前 / 总量」与占比的分母 */
  host: ProcessHost | null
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

type MetricKey = 'cpu' | 'mem' | 'vram'
interface MetricSpec {
  key: MetricKey
  title: string
  color: string
  unit: 'pct' | 'bytes'
  pick: (p: ProcessMonitorPoint) => number
  fmt: (v: number) => string
  /** 占比分母：CPU 固定 100（全部逻辑核），内存/显存取本机总量；0 表示拿不到 */
  total: number
  /** 大数值后面追加的总量文案，如 "/ 16.00 GB" */
  capacityText: string
}
interface MetricCard extends MetricSpec {
  option: EChartsCoreOption | null
  /** 当前值：软件已退出时归零，不再停留在退出前的读数 */
  latest: number
  /** 区间峰值：只统计软件仍在运行的采样点 */
  max: number
  /** 当前值占系统总量的百分比，用于进度条 */
  percent: number
  /** 右下角说明：CPU 显示逻辑核数，内存/显存显示占比 */
  usageText: string
  /** 监控对象为本软件且最新采样点显示软件已退出 */
  stopped: boolean
}

function fmtSize(bytes: number): string {
  if (!bytes || bytes <= 0) return '0 B'
  if (bytes >= 1024 ** 3) return `${(bytes / 1024 ** 3).toFixed(2)} GB`
  if (bytes >= 1024 ** 2) return `${(bytes / 1024 ** 2).toFixed(0)} MB`
  return `${(bytes / 1024).toFixed(0)} KB`
}

function fmtPct(v: number): string {
  return `${Number(v ?? 0).toFixed(1)}%`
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

function fmtAxisValue(v: number, unit: 'pct' | 'bytes'): string {
  if (unit === 'pct') return `${v.toFixed(0)}%`
  if (v >= 1024 ** 3) return `${(v / 1024 ** 3).toFixed(1)}G`
  if (v >= 1024 ** 2) return `${(v / 1024 ** 2).toFixed(0)}M`
  return `${v.toFixed(0)}`
}

function withAlpha(hex: string, alpha: number): string {
  const h = hex.replace('#', '')
  const r = parseInt(h.slice(0, 2), 16)
  const g = parseInt(h.slice(2, 4), 16)
  const b = parseInt(h.slice(4, 6), 16)
  return `rgba(${r},${g},${b},${alpha})`
}

// ---------------------------------------------------------------------------
// 状态
// ---------------------------------------------------------------------------

const intervalMs = ref(1000)
const windowSec = ref(3600)
const scope = ref<'app' | 'host'>('app')
const points = ref<ProcessMonitorPoint[]>([])
const state = ref<ProcessMonitorState | null>(null)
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
const lastSampleText = computed(() => {
  const ts = state.value?.lastSampleAt || (points.value.length ? points.value[points.value.length - 1].ts : 0)
  return ts ? fmtClock(ts, true) : '—'
})

const metricSpecs = computed<MetricSpec[]>(() => {
  const app = scope.value === 'app'
  const memTotal = props.host?.totalMemoryBytes ?? 0
  // GPU 计数器不可用或拿不到上限时不要显示分母，也不要画进度条
  const vramTotal = props.gpuReady ? (props.host?.dedicatedTotalBytes ?? 0) : 0
  return [
    {
      key: 'cpu',
      title: t('tools.gpu.drawer.cpuUsage'),
      color: colors.value.brand,
      unit: 'pct',
      pick: (p) => (app ? p.cpuPercent : p.totalCpuPercent),
      fmt: fmtPct,
      total: 100,
      capacityText: '',
    },
    {
      key: 'mem',
      title: t('tools.proc.drawer.memWorkingSet'),
      color: colors.value.sky,
      unit: 'bytes',
      pick: (p) => (app ? p.memoryBytes : p.totalMemoryBytes),
      fmt: fmtSize,
      total: memTotal,
      capacityText: memTotal > 0 ? `/ ${fmtSize(memTotal)}` : '',
    },
    {
      key: 'vram',
      title: t('tools.gpu.metricDedicated'),
      color: colors.value.violet,
      unit: 'bytes',
      pick: (p) => (app ? p.dedicatedUsedBytes : p.totalDedicatedBytes),
      fmt: fmtSize,
      total: vramTotal,
      capacityText: vramTotal > 0 ? `/ ${fmtSize(vramTotal)}` : '',
    },
  ]
})

/** 折线 option：时间轴 + 网格 + 面积填充 + 悬停读数 + 峰值标注 */
function lineOption(spec: MetricSpec, maxVal: number, maxTs: number): EChartsCoreOption | null {
  if (!chartVisible.value) return null
  const list = points.value
  if (list.length === 0) return null
  void locale.value
  const exitedTooltip = t('tools.proc.drawer.exitedTooltip')
  const peakLabel = t('tools.common.peak')

  const end = list[list.length - 1].ts
  const start = end - windowSec.value * 1000
  // 每秒对最多 20000 点建完整 series 再 setOption 是 GPU 进程常驻内存的主要来源。
  // 先抽稀到 600 点：峰值/断点/首末点都保留，卡片数值与峰值仍取全量点计算。
  const drawn = downsampleSeries(
    list,
    (p) => (scope.value === 'app' && !p.present ? null : spec.pick(p)),
    CHART_MAX_POINTS,
  )
  const data: [number, number | null][] = drawn.map((p) => [
    p.ts,
    scope.value === 'app' && !p.present ? null : spec.pick(p),
  ])

  return opt({
    animation: false,
    textStyle: { fontFamily: 'inherit' },
    grid: { left: 60, right: 14, top: 18, bottom: 24 },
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
        const text = v === null || v === undefined ? exitedTooltip : spec.fmt(Number(v))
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
      scale: true,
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
        // 参考图里的最高值：在真实峰值坐标打点并在上方标数值。
        // 用显式 coord 而不是 type:'max'，保证图上标注与卡片「区间峰值」是同一个数。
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
            formatter: () => spec.fmt(maxVal),
          },
          data: maxTs > 0
            ? [{ coord: [maxTs, maxVal], value: maxVal, name: peakLabel }]
            : [],
        },
      },
    ],
  })
}

/**
 * 最新采样点里 present=false 表示软件已退出：此后 Go 侧仍会持续出点，
 * 但软件级读数全为 0。卡片必须跟着这个状态走，不能停在退出前的最后一个
 * present 点上（否则软件关了还显示占着 4 GB 内存 / 5 GB 显存）。
 * 整机汇总口径不受 present 影响。
 */
const appStopped = computed(() => {
  if (scope.value !== 'app' || points.value.length === 0) return false
  return !points.value[points.value.length - 1].present
})

/** 当前值 / 区间峰值同时给卡片与图表复用 */
const cards = computed<MetricCard[]>(() => {
  const list = points.value
  const last = list.length ? list[list.length - 1] : null
  const stopped = appStopped.value
  const cpus = props.host?.logicalCpus ?? 0
  return metricSpecs.value.map((spec) => {
    // 峰值只统计软件仍在运行的点，退出后补的 0 点不参与，也不拉低历史峰值
    const usable = list.filter((p) => scope.value === 'host' || p.present)
    let max = 0
    let maxTs = 0
    for (const p of usable) {
      const v = spec.pick(p)
      if (Number.isFinite(v) && v > max) {
        max = v
        maxTs = p.ts
      }
    }
    const latest = !stopped && last ? spec.pick(last) : 0
    const percent = spec.total > 0
      ? Math.max(0, Math.min(100, (latest / spec.total) * 100))
      : 0
    let usageText: string
    if (spec.key === 'cpu') {
      usageText = cpus > 0
        ? t('tools.gpu.drawer.logicalCoresCount', { count: cpus })
        : t('tools.gpu.drawer.allLogicalCores')
    } else if (spec.total > 0) {
      usageText = spec.key === 'mem'
        ? t('tools.proc.drawer.shareOfHost', { pct: percent.toFixed(1) })
        : t('tools.proc.drawer.shareOfVram', { pct: percent.toFixed(1) })
    } else {
      usageText = t('tools.common.totalUnknown')
    }
    return {
      ...spec,
      option: lineOption(spec, max, maxTs),
      latest,
      max,
      percent,
      usageText,
      stopped,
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
    const data = await fetchProcessMonitor(lastTs)
    state.value = data.state
    const fresh = data.points.filter((p) => p.ts > lastTs)
    if (fresh.length) {
      points.value = [...points.value, ...fresh]
      lastTs = fresh[fresh.length - 1].ts
      trim()
    }
    if (data.state.message && data.state.message !== '监听未启动') {
      logger.warn('进程监听提示', data.state.message)
    }
    return
  }
  if (!import.meta.env.DEV) return

  const { previewMonitorPoint, previewMonitorState } = await import('@/api/preview-processes')
  const now = Date.now()
  const step = intervalMs.value
  const added: ProcessMonitorPoint[] = []
  // 页面隐藏很久时不要一次补齐两万个点，最多补 60 秒后的起点开始
  let t = lastTs > 0
    ? Math.max(lastTs + step, now - 60_000)
    : now - Math.min(windowSec.value, 60) * 1000
  while (t <= now && added.length < 20000) {
    added.push(previewMonitorPoint(props.appKey, t))
    t += step
  }
  if (added.length) {
    points.value = [...points.value, ...added]
    lastTs = added[added.length - 1].ts
    trim()
  }
  state.value = previewMonitorState(
    props.appKey, props.appName, intervalMs.value, windowSec.value, points.value.length, now,
  )
}

async function loop(gen: number): Promise<void> {
  if (disposed || gen !== generation || !props.open) return
  try {
    await pull()
  } catch (err) {
    const msg = err instanceof Error ? err.message : String(err)
    error.value = t('tools.proc.drawer.pollFailed', { error: msg })
    logger.error('进程监听失败', msg)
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

  // 前端缓存先清掉，随后 loop 用 lastTs=0 从后端拉回该软件保留的整段历史，
  // 因此关闭抽屉 / 切换软件后再打开，曲线仍然接得上。
  points.value = []
  state.value = null
  error.value = ''
  lastTs = 0
  try {
    if (isWailsRuntime()) {
      state.value = await setProcessMonitor(props.appKey, intervalMs.value, windowSec.value)
    } else if (import.meta.env.DEV) {
      const { previewMonitorHistory, previewMonitorState } = await import('@/api/preview-processes')
      points.value = previewMonitorHistory(props.appKey, intervalMs.value, windowSec.value)
      lastTs = points.value.length ? points.value[points.value.length - 1].ts : 0
      state.value = previewMonitorState(
        props.appKey, props.appName, intervalMs.value, windowSec.value, points.value.length,
      )
    } else {
      error.value = t('tools.proc.drawer.previewError')
    }
  } catch (err) {
    const msg = err instanceof Error ? err.message : String(err)
    error.value = t('tools.proc.drawer.startFailed', { error: msg })
    logger.error('启动进程监听失败', msg)
  }
  if (!disposed && gen === generation && props.open) void loop(gen)
}

/** 关闭抽屉：只暂停后端采样，前端缓存与后端历史都不清，下次打开接着看 */
function requestStop(): void {
  generation++
  clearTimer()
  if (isWailsRuntime()) {
    stopChain = stopChain
      .then(() => stopProcessMonitor())
      .catch((err) => logger.warn('停止进程监听失败', String(err)))
  }
}

/** 「重新采样」按软件 key 清空前后端历史；采样循环不停，下一帧即新曲线起点 */
async function restart(): Promise<void> {
  clearTimer()
  const gen = ++generation
  points.value = []
  state.value = null
  lastTs = 0
  error.value = ''
  if (isWailsRuntime()) {
    try {
      await resetProcessMonitor(props.appKey)
    } catch (err) {
      const msg = err instanceof Error ? err.message : String(err)
      logger.warn('重置监听失败', msg)
      error.value = t('tools.proc.drawer.resetFailed', { error: msg })
    }
  }
  if (!disposed && gen === generation && props.open) void loop(gen)
}

async function applySettings(): Promise<void> {
  if (!props.open) return
  trim()
  try {
    if (isWailsRuntime()) {
      state.value = await setProcessMonitor(props.appKey, intervalMs.value, windowSec.value)
    } else if (import.meta.env.DEV) {
      const { previewMonitorHistory, previewMonitorState } = await import('@/api/preview-processes')
      points.value = previewMonitorHistory(props.appKey, intervalMs.value, windowSec.value)
      lastTs = points.value.length ? points.value[points.value.length - 1].ts : 0
      state.value = previewMonitorState(
        props.appKey, props.appName, intervalMs.value, windowSec.value, points.value.length,
      )
    }
  } catch (err) {
    const msg = err instanceof Error ? err.message : String(err)
    error.value = t('tools.common.applySettingsFailed', { error: msg })
    logger.error('更新监听设置失败', msg)
  }
}

watch(() => props.open, (open) => {
  if (open) void start()
  else requestStop()
})
watch(() => props.appKey, () => {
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
  // 组件卸载只暂停采样；应用退出时由后端 Service.Close 统一清空历史
  if (isWailsRuntime() && props.open) {
    void stopProcessMonitor().catch((err) => logger.warn('卸载时停止监听失败', String(err)))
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
    class="wb-monitor-drawer"
  >
    <div class="flex h-full min-h-0 flex-col">
      <header class="shrink-0 border-b border-c-border-soft px-6 py-4">
        <div class="flex items-start justify-between gap-4">
          <div class="min-w-0">
            <div class="flex items-center gap-2">
              <h2 class="truncate text-lg font-semibold text-c-strong">
                {{ t('tools.proc.drawer.title', { name: appName || appKey }) }}
              </h2>
              <el-tag size="small" effect="light" :type="state?.active ? 'success' : 'info'">
                {{ state?.active ? t('tools.proc.monitoringTag') : t('tools.common.paused') }}
              </el-tag>
              <el-tag v-if="appStopped" size="small" effect="light" type="warning">{{ t('tools.proc.drawer.appExited') }}</el-tag>
            </div>
            <p class="mt-1 text-xs text-c-placeholder">
              {{ t('tools.gpu.drawer.metaSummary', { interval: intervalLabel, window: windowLabel, count: points.length, last: lastSampleText }) }}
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
          <el-radio-button value="app">{{ t('tools.proc.drawer.scopeApp') }}</el-radio-button>
          <el-radio-button value="host">{{ t('tools.proc.drawer.scopeHost') }}</el-radio-button>
        </el-radio-group>
        <el-button size="small" class="ml-auto" @click="restart">
          <el-icon class="mr-1"><Refresh /></el-icon>{{ t('tools.common.resample') }}
        </el-button>
      </div>

      <div class="min-h-0 flex-1 overflow-y-auto px-6 py-4">
        <el-alert v-if="error" type="error" :closable="false" :title="error" class="mb-3" />

        <!-- 当前值 / 系统总量 / 占比 / 区间峰值 -->
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
          <section v-for="c in cards" :key="c.key" class="wb-panel px-4 py-3">
            <div class="flex items-center justify-between gap-2">
              <div class="text-[11px] tracking-wide text-c-muted">{{ c.title }}</div>
              <el-tag v-if="c.stopped" size="small" effect="plain" type="info">{{ t('tools.proc.drawer.appExited') }}</el-tag>
            </div>
            <div
              class="mt-1 font-mono text-lg font-semibold"
              :style="{ color: c.stopped ? colors.other : c.color }"
            >
              {{ c.fmt(c.latest) }}
              <span v-if="c.capacityText" class="ml-1 text-xs font-normal text-c-placeholder">
                {{ c.capacityText }}
              </span>
            </div>
            <div class="mt-1.5 h-1 overflow-hidden rounded-full bg-c-fill">
              <div
                class="h-full rounded-full transition-[width] duration-500"
                :style="{
                  width: `${c.percent}%`,
                  backgroundColor: c.color,
                  opacity: c.stopped ? 0.35 : 1,
                }"
              />
            </div>
            <div class="mt-1.5 flex items-baseline justify-between gap-2 text-[10.5px] text-c-placeholder">
              <span>{{ t('tools.common.rangePeak') }} <span class="font-mono text-c-secondary">{{ c.fmt(c.max) }}</span></span>
              <span class="shrink-0 font-mono text-c-muted">{{ c.usageText }}</span>
            </div>
          </section>
        </div>

        <div class="mb-2 mt-5 flex items-baseline justify-between">
          <h3 class="wb-section-title">{{ t('tools.common.trendHeading') }}</h3>
          <span class="text-[10.5px] text-c-placeholder">
            {{ t('tools.common.trendHint') }}
          </span>
        </div>

        <div class="flex flex-col gap-3">
          <section
            v-for="c in cards"
            :key="`chart-${c.key}`"
            class="wb-panel flex min-h-0 flex-col px-3 pb-2 pt-2.5"
            style="height: 196px"
          >
            <div class="flex shrink-0 items-baseline justify-between">
              <span class="text-[11px] font-medium text-c-muted">{{ c.title }}</span>
              <span class="text-[10.5px] text-c-placeholder">
                {{ scope === 'app' ? t('tools.proc.drawer.scopeApp') : t('tools.proc.drawer.scopeHostShort') }} · {{ t('tools.common.peak') }}
                <span class="font-mono" :style="{ color: c.color }">{{ c.fmt(c.max) }}</span>
              </span>
            </div>
            <div class="min-h-0 flex-1">
              <EChart
                v-if="c.option && !(c.key === 'vram' && !gpuReady)"
                :option="c.option"
                merge
              />
              <div v-else class="flex h-full items-center justify-center text-xs text-c-placeholder">
                {{ c.key === 'vram' && !gpuReady ? t('tools.proc.drawer.vramUnavailable') : t('tools.common.waitingSamples') }}
              </div>
            </div>
          </section>
        </div>

        <p class="mt-4 pb-1 text-[10.5px] leading-relaxed text-c-placeholder">
          {{ t('tools.proc.drawer.footerNote') }}
        </p>
      </div>
    </div>
  </el-drawer>
</template>

<style>
/* el-drawer 挂到 body 后不带 scoped 属性，用独特类名做全局覆盖 */
.wb-monitor-drawer.el-drawer {
  background: var(--c-surface);
}
.wb-monitor-drawer .el-drawer__body {
  padding: 0;
  overflow: hidden;
}
</style>

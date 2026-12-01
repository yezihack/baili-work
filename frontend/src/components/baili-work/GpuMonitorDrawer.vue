<script setup lang="ts">
/**
 * GPU 进程监控抽屉：仪表盘 + 多指标折线，针对「占用 GPU 的程序」里选中的那一个进程。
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
import type { EChartsCoreOption } from 'echarts/core'
import type { GpuCapabilities, GpuDevice, GpuMonitorPoint, GpuMonitorState } from '@/types/gpu'
import { useChartColors } from '@/utils/chartColors'
import { downsampleSeries } from '@/utils/series-downsample'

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

const INTERVAL_OPTIONS = [
  { label: '1 秒', value: 1000 },
  { label: '2 秒', value: 2000 },
  { label: '5 秒', value: 5000 },
  { label: '10 秒', value: 10000 },
  { label: '30 秒', value: 30000 },
  { label: '60 秒', value: 60000 },
]
const WINDOW_OPTIONS = [
  { label: '5 分钟', value: 300 },
  { label: '15 分钟', value: 900 },
  { label: '30 分钟', value: 1800 },
  { label: '1 小时', value: 3600 },
  { label: '2 小时', value: 7200 },
  { label: '6 小时', value: 21600 },
]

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
  () => WINDOW_OPTIONS.find((o) => o.value === windowSec.value)?.label ?? `${windowSec.value} 秒`,
)
const intervalLabel = computed(
  () => INTERVAL_OPTIONS.find((o) => o.value === intervalMs.value)?.label ?? `${intervalMs.value / 1000} 秒`,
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

/** 仪表盘分母：优先用监控状态里的实时值，其次退回页面的设备信息 */
const dedicatedTotal = computed(() => state.value?.dedicatedTotalBytes || props.device?.dedicatedTotalBytes || 0)
const sharedTotal = computed(() => state.value?.sharedTotalBytes || props.device?.sharedTotalBytes || 0)
const memoryTotal = computed(() => state.value?.totalMemoryBytes || 0)
const logicalCpus = computed(() => state.value?.logicalCpus || 0)

// ---------------------------------------------------------------------------
// 仪表盘（Simple Gauge）：细轨道 + 刻度 + 指针 + 中心大数字
// ---------------------------------------------------------------------------

interface GaugeCard {
  key: string
  title: string
  /** 仪表盘读数，统一 0-100（占比） */
  value: number
  color: string
  /** 卡片右上角的原始读数，如「3.03 / 15.73 GB」 */
  caption: string
  option: EChartsCoreOption
}

/**
 * 单个仪表盘 option。
 *
 * 参考图是「细灰轨道 + 彩色进度 + 稀疏刻度 + 细指针 + 中心数值」的简约表盘，
 * 这里按同一结构实现；轨道底色随主题走，避免深色下出现一块浅灰。
 */
function gaugeOption(g: { value: number; color: string; caption: string; title: string }): EChartsCoreOption {
  const v = clampPct(g.value)
  return opt({
    animationDuration: 420,
    animationDurationUpdate: 420,
    textStyle: { fontFamily: 'inherit' },
    tooltip: {
      ...TOOLTIP.value,
      trigger: 'item',
      formatter: () => `${g.title}<br/><b style="color:${g.color}">${g.caption || fmtPct(v)}</b>`,
    },
    series: [
      {
        type: 'gauge',
        min: 0,
        max: 100,
        startAngle: 210,
        endAngle: -30,
        radius: '92%',
        center: ['50%', '54%'],
        axisLine: {
          lineStyle: {
            width: 7,
            color: [
              [v / 100, g.color],
              [1, colors.value.idle],
            ],
          },
        },
        // 刻度：每 10 一小格，每 25 一条长线并带数字
        axisTick: {
          show: true,
          distance: -6,
          length: 3,
          splitNumber: 5,
          lineStyle: { color: colors.value.splitStrong, width: 1 },
        },
        splitLine: {
          show: true,
          distance: -6,
          length: 6,
          lineStyle: { color: colors.value.splitStrong, width: 1 },
        },
        axisLabel: {
          show: true,
          distance: 8,
          color: LABEL.value,
          fontSize: 8,
          formatter: (val: number) => (val % 25 === 0 ? String(Math.round(val)) : ''),
        },
        pointer: {
          show: true,
          length: '58%',
          width: 2.5,
          itemStyle: { color: g.color },
        },
        anchor: { show: true, size: 4, itemStyle: { color: g.color } },
        title: { show: false },
        detail: {
          valueAnimation: true,
          offsetCenter: [0, '48%'],
          fontSize: 17,
          fontWeight: 600,
          color: g.color,
          formatter: '{value}%',
        },
        data: [{ value: Number(v.toFixed(1)) }],
      },
    ],
  })
}

const gauges = computed<GaugeCard[]>(() => {
  const c = latest.value
  const list: GaugeCard[] = []

  const push = (g: { key: string; title: string; value: number; color: string; caption: string }): void => {
    list.push({ ...g, option: gaugeOption(g) })
  }

  if (scope.value === 'proc') {
    const vramPct = dedicatedTotal.value > 0 && c ? (c.procDedicatedBytes / dedicatedTotal.value) * 100 : 0
    const memPct = memoryTotal.value > 0 && c ? (c.procMemoryBytes / memoryTotal.value) * 100 : 0
    push({
      key: 'gpu',
      title: 'GPU 使用率',
      value: c ? c.procGpuPercent : 0,
      color: colors.value.brand,
      caption: c ? `整卡 ${fmtPct(c.gpuPercent)}` : '等待采样',
    })
    push({
      key: 'vram',
      title: '专用显存',
      value: vramPct,
      color: colors.value.violet,
      caption: c && dedicatedTotal.value > 0
        ? `${fmtSize(c.procDedicatedBytes)} / ${fmtSize(dedicatedTotal.value)}`
        : '总量未知',
    })
    push({
      key: 'cpu',
      title: 'CPU 占用',
      value: c ? c.procCpuPercent : 0,
      color: colors.value.amber,
      caption: logicalCpus.value > 0 ? `共 ${logicalCpus.value} 逻辑核` : '占全部逻辑核',
    })
    push({
      key: 'mem',
      title: '内存（工作集）',
      value: memPct,
      color: colors.value.sky,
      caption: c && memoryTotal.value > 0
        ? `${fmtSize(c.procMemoryBytes)} / ${fmtSize(memoryTotal.value)}`
        : '总量未知',
    })
    return list
  }

  // 整卡：显卡全局读数；功耗/温度/风扇按「有传感器且有信号」再追加
  const candidates: { key: string; title: string; value: number; color: string; caption: string; show: boolean }[] = [
    {
      key: 'gpu',
      title: 'GPU 使用率',
      value: c ? c.gpuPercent : 0,
      color: colors.value.brand,
      caption: '显卡全局',
      show: true,
    },
    {
      key: 'vram',
      title: '专用显存',
      value: c && dedicatedTotal.value > 0 ? (c.dedicatedUsedBytes / dedicatedTotal.value) * 100 : 0,
      color: colors.value.violet,
      caption: c && dedicatedTotal.value > 0
        ? `${fmtSize(c.dedicatedUsedBytes)} / ${fmtSize(dedicatedTotal.value)}`
        : '总量未知',
      show: props.gpuReady,
    },
    {
      key: 'shared',
      title: '共享显存',
      value: c && sharedTotal.value > 0 ? (c.sharedUsedBytes / sharedTotal.value) * 100 : 0,
      color: colors.value.cyan,
      caption: c && sharedTotal.value > 0
        ? `${fmtSize(c.sharedUsedBytes)} / ${fmtSize(sharedTotal.value)}`
        : '总量未知',
      show: props.gpuReady,
    },
    {
      key: 'power',
      title: '功耗',
      value: c && c.powerLimitW > 0 ? (c.powerW / c.powerLimitW) * 100 : 0,
      color: colors.value.purple,
      caption: c && c.powerLimitW > 0 ? `${c.powerW.toFixed(1)} / ${c.powerLimitW.toFixed(0)} W` : '不可读',
      show: caps.value.power && hasSignal((p) => p.powerW),
    },
    {
      key: 'temp',
      title: '温度',
      value: c ? c.tempC : 0,
      color: colors.value.rose,
      caption: c ? `${c.tempC.toFixed(0)} °C` : '不可读',
      show: caps.value.temperature && hasSignal((p) => p.tempC),
    },
    {
      key: 'fan',
      title: '风扇转速',
      value: c ? c.fanPercent : 0,
      color: colors.value.emerald,
      caption: c ? `${c.fanPercent.toFixed(0)} %` : '不可读',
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
        title: 'GPU 使用率',
        note: '本进程',
        color: colors.value.brand,
        unit: 'pct',
        pick: (p) => p.procGpuPercent,
        show: true,
      },
      {
        key: 'proc-vram',
        title: '专用显存',
        note: '本进程',
        color: colors.value.violet,
        unit: 'bytes',
        pick: (p) => p.procDedicatedBytes,
        show: props.gpuReady,
      },
      {
        key: 'proc-shared',
        title: '共享显存',
        note: '本进程',
        color: colors.value.cyan,
        unit: 'bytes',
        pick: (p) => p.procSharedBytes,
        show: props.gpuReady,
      },
      {
        key: 'proc-cpu',
        title: 'CPU 占用',
        note: '本进程',
        color: colors.value.amber,
        unit: 'pct',
        pick: (p) => p.procCpuPercent,
        show: true,
      },
      {
        key: 'proc-mem',
        title: '内存（工作集）',
        note: '本进程',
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
        title: 'GPU 使用率',
        note: '整卡',
        color: colors.value.brand,
        unit: 'pct',
        pick: (p) => p.gpuPercent,
        show: true,
      },
      {
        key: 'dev-vram',
        title: '专用显存',
        note: '整卡',
        color: colors.value.violet,
        unit: 'bytes',
        pick: (p) => p.dedicatedUsedBytes,
        show: props.gpuReady,
      },
      {
        key: 'dev-shared',
        title: '共享显存',
        note: '整卡',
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
      title: '功耗',
      note: '整卡',
      color: colors.value.purple,
      unit: 'w',
      pick: (p) => p.powerW,
      show: caps.value.power && hasSignal((p) => p.powerW),
    },
    {
      key: 'dev-temp',
      title: '温度',
      note: '整卡',
      color: colors.value.rose,
      unit: 'c',
      pick: (p) => p.tempC,
      show: caps.value.temperature && hasSignal((p) => p.tempC),
    },
    {
      key: 'dev-fan',
      title: '风扇转速',
      note: '整卡',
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
        const text = v === null || v === undefined ? '—（进程已退出）' : fmtValue(Number(v), spec.unit)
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
          data: maxTs > 0 ? [{ coord: [maxTs, maxVal], value: maxVal, name: '峰值' }] : [],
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
    error.value = `监控采样失败：${msg}`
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
      error.value = '浏览器预览模式下无法监控真实进程，请运行桌面应用。'
    }
  } catch (err) {
    const msg = err instanceof Error ? err.message : String(err)
    error.value = `启动监控失败：${msg}`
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
      error.value = `清空监控历史失败：${msg}`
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
    error.value = `应用设置失败：${msg}`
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
                GPU 监控 · {{ monName }}
              </h2>
              <el-tag size="small" effect="plain" type="info">PID {{ pid }}</el-tag>
              <el-tag size="small" effect="light" :type="state?.active ? 'success' : 'info'">
                {{ state?.active ? '监控中' : '已暂停' }}
              </el-tag>
              <el-tag v-if="procStopped" size="small" effect="light" type="warning">进程已退出</el-tag>
            </div>
            <p class="mt-1 text-xs text-c-placeholder">
              每 {{ intervalLabel }} 采样 · 有效区间 {{ windowLabel }} ·
              {{ points.length }} 个点 · 最近 {{ lastSampleText }}
              <span v-if="deviceName"> · {{ deviceName }}</span>
              <span v-if="state?.message"> · {{ state.message }}</span>
            </p>
          </div>
          <el-button size="small" @click="drawerOpen = false">关闭</el-button>
        </div>
      </header>

      <!-- 采样设置 -->
      <div class="flex shrink-0 flex-wrap items-center gap-x-3 gap-y-2 border-b border-c-border-soft px-6 py-3">
        <span class="text-[11px] text-c-muted">采样间隔</span>
        <el-select v-model="intervalMs" size="small" class="!w-28">
          <el-option v-for="o in INTERVAL_OPTIONS" :key="o.value" :label="o.label" :value="o.value" />
        </el-select>
        <span class="text-[11px] text-c-muted">有效区间</span>
        <el-select v-model="windowSec" size="small" class="!w-32">
          <el-option v-for="o in WINDOW_OPTIONS" :key="o.value" :label="o.label" :value="o.value" />
        </el-select>
        <span class="text-[11px] text-c-muted">监控对象</span>
        <el-radio-group v-model="scope" size="small">
          <el-radio-button value="proc">本进程</el-radio-button>
          <el-radio-button value="device">整卡 GPU</el-radio-button>
        </el-radio-group>
        <el-button size="small" class="ml-auto" @click="restart">
          <el-icon class="mr-1"><Refresh /></el-icon>重新采样
        </el-button>
      </div>

      <div class="min-h-0 flex-1 overflow-y-auto px-6 py-4">
        <el-alert v-if="error" type="error" :closable="false" :title="error" class="mb-3" />

        <!-- 仪表盘：占比 0-100，原始读数在卡片右上角 -->
        <div
          v-if="gauges.length && latest"
          class="grid grid-cols-2 gap-3 lg:grid-cols-4"
          :style="{ height: '186px' }"
        >
          <section
            v-for="g in gauges"
            :key="g.key"
            class="wb-panel flex min-h-0 flex-col px-3 pb-1 pt-2.5"
          >
            <div class="flex shrink-0 items-baseline justify-between gap-2">
              <span class="truncate text-[11px] font-medium tracking-wide text-c-muted">{{ g.title }}</span>
              <span class="truncate font-mono text-[10.5px]" :style="{ color: g.color }">{{ g.caption }}</span>
            </div>
            <div class="min-h-0 flex-1">
              <EChart :option="g.option" merge />
            </div>
          </section>
        </div>
        <div v-else class="wb-panel flex h-40 items-center justify-center text-sm text-c-placeholder">
          正在等待第一帧 GPU 数据…
        </div>

        <div class="mb-2 mt-5 flex items-baseline justify-between">
          <h3 class="wb-section-title">变化趋势</h3>
          <span class="text-[10.5px] text-c-placeholder">
            悬停折线查看「数值 + 时间」 · 峰值已标注 · 单位互不相同故分图展示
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
                  当前
                  <span class="font-mono" :style="{ color: s.color }">{{ fmtValue(s.latest, s.unit) }}</span>
                </span>
                <span>
                  峰值
                  <span class="font-mono">{{ fmtValue(s.max, s.unit) }}</span>
                </span>
              </span>
            </div>
            <div class="min-h-0 flex-1">
              <EChart v-if="s.option" :option="s.option" merge />
              <div v-else class="flex h-full items-center justify-center text-xs text-c-placeholder">
                等待采样数据…
              </div>
            </div>
          </section>
        </div>

        <p class="mt-4 pb-1 text-[10.5px] leading-relaxed text-c-placeholder">
          采样在桌面应用后台进行，切走选项卡或隐藏窗口不会断档；关闭抽屉只暂停采样，
          历史按进程保留到退出应用，重新打开或切回来都能接着看。
          「本进程」的 GPU 使用率与显存来自 WDDM 计数器按 PID 的读数，CPU 为占全部逻辑核的百分比，
          内存为工作集；功耗 / 温度 / 风扇只有整卡口径，两种视角下都标注为「整卡」。
          进程退出后当前值归零、进程级折线断开，区间峰值仍保留退出前的历史最大值。
          更改间隔 / 区间会保留已采到的点，只有点「重新采样」或退出应用才清空。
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

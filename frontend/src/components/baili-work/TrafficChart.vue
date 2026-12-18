<script setup lang="ts">
/**
 * 实时网络流量双折线面积图（自绘 Canvas，无 ECharts 高频重绘开销）。
 *
 * - 下载（下行）使用翠绿色，上传（上行）使用玫瑰红，均跟随明暗主题配色；
 * - X 轴按真实时间戳映射，睡眠或暂停造成的采样断档自然留白，不连假直线；
 * - Y 轴按窗口内峰值动态向上取整到易读刻度，左侧展示参考速率标签；
 * - 悬停显示竖向准线与双指标浮层（下载 / 上传 / 合计 / 时间）。
 */
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'

import { getDateLocale, useI18n } from '@/i18n'
import type { TrafficPoint } from '@/types/traffic'
import { useChartColors, withAlpha } from '@/utils/chartColors'
import { formatSpeed } from '@/utils/traffic-format'

const { t, locale } = useI18n()
const colors = useChartColors()

const props = defineProps<{
  /** 服务端返回的历史采样点 */
  points: TrafficPoint[]
  /** 展示窗口长度（秒） */
  windowSec: number
  /** 是否绘制下载曲线 */
  showRx?: boolean
  /** 是否绘制上传曲线 */
  showTx?: boolean
}>()

const canvasRef = ref<HTMLCanvasElement | null>(null)
const hoverAt = ref<number | null>(null)
const hoverX = ref(0)
const hoverRx = ref('')
const hoverTx = ref('')
const hoverClock = ref('')
const hoverVisible = ref(false)

const PAD_TOP = 10
const PAD_BOTTOM = 18
const PAD_LEFT = 4
const PAD_RIGHT = 4
/** 后台状态栏 2 秒采一次，页面 1 秒采一次；超过 4.5 秒无点才视为断档 */
const GAP_MS = 4500

let observer: ResizeObserver | null = null

/** 把原始峰值向上取整到易读的速率刻度上限（B/s），避免 Y 轴剧烈抖动 */
function niceSpeedCeiling(peakBytesPerSec: number): number {
  const minCeiling = 16 * 1024 // 16 KB/s 下限，空载时曲线贴底而不是放大噪点
  if (!Number.isFinite(peakBytesPerSec) || peakBytesPerSec <= minCeiling) {
    return minCeiling
  }
  const target = peakBytesPerSec * 1.18
  const units = [1024, 1024 ** 2, 1024 ** 3]
  const steps = [1, 2, 5, 10, 20, 50, 100, 200, 500, 1000]
  for (const unit of units) {
    for (const step of steps) {
      const cand = step * unit
      if (cand >= target) return cand
    }
  }
  return target
}

function drawSeries(
  ctx: CanvasRenderingContext2D,
  segments: TrafficPoint[][],
  xOf: (t: number) => number,
  yOf: (v: number) => number,
  pick: (p: TrafficPoint) => number,
  color: string,
  baseY: number,
  fillTopAlpha: number,
): void {
  const grad = ctx.createLinearGradient(0, PAD_TOP, 0, baseY)
  grad.addColorStop(0, withAlpha(color, fillTopAlpha))
  grad.addColorStop(1, withAlpha(color, 0.015))

  for (const seg of segments) {
    if (seg.length === 0) continue
    ctx.beginPath()
    ctx.moveTo(xOf(seg[0].time), yOf(pick(seg[0])))
    for (let i = 1; i < seg.length; i++) {
      ctx.lineTo(xOf(seg[i].time), yOf(pick(seg[i])))
    }
    if (seg.length > 1) {
      ctx.lineTo(xOf(seg[seg.length - 1].time), baseY)
      ctx.lineTo(xOf(seg[0].time), baseY)
      ctx.closePath()
      ctx.fillStyle = grad
      ctx.fill()

      ctx.beginPath()
      ctx.moveTo(xOf(seg[0].time), yOf(pick(seg[0])))
      for (let i = 1; i < seg.length; i++) {
        ctx.lineTo(xOf(seg[i].time), yOf(pick(seg[i])))
      }
    }
    ctx.strokeStyle = color
    ctx.lineWidth = 1.75
    ctx.lineJoin = 'round'
    ctx.lineCap = 'round'
    ctx.stroke()
  }
}

function draw(): void {
  const canvas = canvasRef.value
  if (!canvas) return
  const ctx = canvas.getContext('2d')
  if (!ctx) return

  const rect = canvas.getBoundingClientRect()
  const w = Math.max(1, Math.round(rect.width))
  const h = Math.max(1, Math.round(rect.height))
  const dpr = window.devicePixelRatio || 1
  if (canvas.width !== Math.round(w * dpr) || canvas.height !== Math.round(h * dpr)) {
    canvas.width = Math.round(w * dpr)
    canvas.height = Math.round(h * dpr)
  }
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0)
  ctx.clearRect(0, 0, w, h)

  const showRx = props.showRx !== false
  const showTx = props.showTx !== false
  const now = Date.now()
  const spanMS = Math.max(30, props.windowSec) * 1000
  const from = now - spanMS
  const drawW = Math.max(1, w - PAD_LEFT - PAD_RIGHT)
  const drawH = Math.max(1, h - PAD_TOP - PAD_BOTTOM)
  const baseY = PAD_TOP + drawH

  const visible = props.points.filter((p) => p.time >= from - GAP_MS && p.time <= now + 500)

  let peak = 0
  for (const p of visible) {
    if (showRx && p.rxBytesPerSec > peak) peak = p.rxBytesPerSec
    if (showTx && p.txBytesPerSec > peak) peak = p.txBytesPerSec
  }
  const yMax = niceSpeedCeiling(peak)

  const xOf = (t: number) => PAD_LEFT + ((t - from) / spanMS) * drawW
  const yOf = (v: number) => baseY - Math.min(1, Math.max(0, v / yMax)) * drawH

  // 网格：4 等分横线 + 6 等分竖线
  ctx.lineWidth = 1
  ctx.strokeStyle = colors.value.grid
  ctx.beginPath()
  for (let i = 0; i <= 4; i++) {
    const y = Math.round(PAD_TOP + (drawH * i) / 4) + 0.5
    ctx.moveTo(PAD_LEFT, y)
    ctx.lineTo(PAD_LEFT + drawW, y)
  }
  const vSteps = 6
  for (let i = 0; i <= vSteps; i++) {
    const x = Math.round(PAD_LEFT + (drawW * i) / vSteps) + 0.5
    ctx.moveTo(x, PAD_TOP)
    ctx.lineTo(x, baseY)
  }
  ctx.stroke()

  // Y 轴左上角 / 中位参考刻度
  ctx.fillStyle = colors.value.labelFaint
  ctx.font = '9.5px ui-monospace, SFMono-Regular, Menlo, Consolas, monospace'
  ctx.textAlign = 'left'
  ctx.textBaseline = 'top'
  ctx.fillText(formatSpeed(yMax), PAD_LEFT + 4, PAD_TOP + 2)
  ctx.fillText(formatSpeed(yMax / 2), PAD_LEFT + 4, PAD_TOP + drawH / 2 + 2)

  // X 轴时间刻度
  ctx.font = '9.5px ui-sans-serif, system-ui, sans-serif'
  ctx.textBaseline = 'top'
  const fmtSpan = (sec: number) => (sec >= 60 ? `-${Math.round(sec / 60)}m` : `-${sec}s`)
  const xLabels: { x: number; text: string; align: CanvasTextAlign }[] = [
    { x: PAD_LEFT + 1, text: fmtSpan(props.windowSec), align: 'left' },
    { x: PAD_LEFT + drawW / 2, text: fmtSpan(Math.round(props.windowSec / 2)), align: 'center' },
    { x: PAD_LEFT + drawW - 1, text: t('traffic.chart.now'), align: 'right' },
  ]
  for (const l of xLabels) {
    ctx.textAlign = l.align
    ctx.fillText(l.text, l.x, baseY + 4)
  }

  if (visible.length === 0) return

  // 按断档分段
  const segments: TrafficPoint[][] = []
  let current: TrafficPoint[] = [visible[0]]
  for (let i = 1; i < visible.length; i++) {
    if (visible[i].time - visible[i - 1].time > GAP_MS) {
      segments.push(current)
      current = []
    }
    current.push(visible[i])
  }
  segments.push(current)

  const rxColor = colors.value.emerald
  const txColor = colors.value.rose

  // 先画下载面积折线，再叠上传折线，避免低幅上传被完全遮住
  if (showRx) {
    drawSeries(ctx, segments, xOf, yOf, (p) => p.rxBytesPerSec, rxColor, baseY, 0.26)
  }
  if (showTx) {
    drawSeries(ctx, segments, xOf, yOf, (p) => p.txBytesPerSec, txColor, baseY, 0.18)
  }

  // 末端亮点
  const last = visible[visible.length - 1]
  if (last && now - last.time < GAP_MS) {
    const lx = xOf(last.time)
    if (showRx) {
      const ly = yOf(last.rxBytesPerSec)
      ctx.beginPath()
      ctx.arc(lx, ly, 2.8, 0, Math.PI * 2)
      ctx.fillStyle = rxColor
      ctx.fill()
      ctx.beginPath()
      ctx.arc(lx, ly, 5.5, 0, Math.PI * 2)
      ctx.fillStyle = withAlpha(rxColor, 0.22)
      ctx.fill()
    }
    if (showTx) {
      const ly = yOf(last.txBytesPerSec)
      ctx.beginPath()
      ctx.arc(lx, ly, 2.5, 0, Math.PI * 2)
      ctx.fillStyle = txColor
      ctx.fill()
      ctx.beginPath()
      ctx.arc(lx, ly, 5, 0, Math.PI * 2)
      ctx.fillStyle = withAlpha(txColor, 0.2)
      ctx.fill()
    }
  }

  // 悬停准线
  if (hoverAt.value !== null) {
    const hx = xOf(hoverAt.value)
    if (hx >= PAD_LEFT && hx <= PAD_LEFT + drawW) {
      ctx.beginPath()
      ctx.moveTo(hx + 0.5, PAD_TOP)
      ctx.lineTo(hx + 0.5, baseY)
      ctx.strokeStyle = colors.value.gridStrong
      ctx.lineWidth = 1
      ctx.stroke()
    }
  }
}

function handleMove(e: MouseEvent): void {
  const canvas = canvasRef.value
  if (!canvas || props.points.length === 0) return

  const rect = canvas.getBoundingClientRect()
  const x = e.clientX - rect.left
  const now = Date.now()
  const spanMS = Math.max(30, props.windowSec) * 1000
  const from = now - spanMS
  const targetT = from + Math.max(0, Math.min(1, x / Math.max(1, rect.width))) * spanMS

  let best: TrafficPoint | null = null
  let bestDelta = Number.POSITIVE_INFINITY
  for (const p of props.points) {
    if (p.time < from - GAP_MS || p.time > now + 500) continue
    const d = Math.abs(p.time - targetT)
    if (d < bestDelta) {
      bestDelta = d
      best = p
    }
  }
  if (!best) return

  hoverAt.value = best.time
  const rawX = ((best.time - from) / spanMS) * rect.width
  hoverX.value = Math.min(Math.max(rawX, 96), Math.max(96, rect.width - 96))
  hoverRx.value = formatSpeed(best.rxBytesPerSec)
  hoverTx.value = formatSpeed(best.txBytesPerSec)
  hoverClock.value = new Date(best.time).toLocaleTimeString(getDateLocale(), { hour12: false })
  hoverVisible.value = true
  draw()
}

function handleLeave(): void {
  hoverAt.value = null
  hoverVisible.value = false
  draw()
}

onMounted(() => {
  draw()
  if (typeof ResizeObserver !== 'undefined' && canvasRef.value) {
    observer = new ResizeObserver(draw)
    observer.observe(canvasRef.value)
  }
})

onBeforeUnmount(() => {
  observer?.disconnect()
  observer = null
})

watch(() => props.points, draw, { flush: 'post' })
watch(() => [props.windowSec, props.showRx, props.showTx], draw, { flush: 'post' })
watch(() => colors.value, draw, { flush: 'post' })
watch(locale, draw, { flush: 'post' })
</script>

<template>
  <div class="relative h-full w-full">
    <canvas
      ref="canvasRef"
      class="block h-full w-full"
      @mousemove="handleMove"
      @mouseleave="handleLeave"
    />
    <div
      v-show="hoverVisible"
      class="pointer-events-none absolute top-1 z-10 flex -translate-x-1/2 items-center gap-2 whitespace-nowrap rounded-md border border-c-border bg-c-elevated px-2 py-1 font-mono text-[10.5px] text-c-text shadow-lg"
      :style="{ left: `${hoverX}px` }"
    >
      <span class="text-emerald-400">↓ {{ hoverRx }}</span>
      <span class="text-rose-400">↑ {{ hoverTx }}</span>
      <span class="text-c-placeholder">{{ hoverClock }}</span>
    </div>
  </div>
</template>

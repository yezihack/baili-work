<script setup lang="ts">
/**
 * GPU 指标曲线卡片。
 *
 * 自绘 Canvas，不引入图表库：
 *   - 只需要一条面积折线，引入 ECharts 得不偿失；
 *   - 采样点按时间戳映射到 x 轴（而非按索引），这样切页造成的采样断档
 *     会自然留白，不会被压缩成一段假的连续曲线。
 *
 * 右边界固定为「现在」，曲线从右往左滚动，符合实时监控的直觉。
 */
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'

import { getDateLocale, useI18n } from '@/i18n'
import type { GpuPoint } from '@/types/gpu'
import { useChartColors } from '@/utils/chartColors'

const { t, locale } = useI18n()
const colors = useChartColors()

const props = defineProps<{
  /** 服务端返回的历史采样点（可能包含窗口之外的旧点） */
  points: GpuPoint[]
  /** 展示窗口长度（秒） */
  windowSec: number
  /** 曲线颜色，十六进制 */
  color: string
  /** y 轴上限；<= 0 表示按数据自适应 */
  max: number
  /** 从采样点取值的函数 */
  pick: (p: GpuPoint) => number
  /** 数值格式化，用于悬停提示 */
  format: (v: number) => string
}>()

const canvasRef = ref<HTMLCanvasElement | null>(null)
const hoverAt = ref<number | null>(null) // 悬停位置对应的时间戳
const hoverX = ref(0)
const hoverText = ref('')
const hoverVisible = ref(false)

const PAD_TOP = 8
const PAD_BOTTOM = 15
/** 相邻点时间差超过这个值就断开曲线，表示中间没有采样 */
const GAP_MS = 3000

let observer: ResizeObserver | null = null

/** 把 #rrggbb 转成带透明度的 rgba */
function withAlpha(hex: string, alpha: number): string {
  const h = hex.replace('#', '')
  const n = Number.parseInt(h.length === 3 ? h.replace(/(.)/g, '$1$1') : h, 16)
  const r = (n >> 16) & 0xff
  const g = (n >> 8) & 0xff
  const b = n & 0xff
  return `rgba(${r}, ${g}, ${b}, ${alpha})`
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

  const now = Date.now()
  const spanMS = props.windowSec * 1000
  const from = now - spanMS
  const drawH = h - PAD_TOP - PAD_BOTTOM

  // 只保留窗口内（含一点点余量）的点
  const visible = props.points.filter((p) => p.time >= from - GAP_MS && p.time <= now + 50)

  // y 轴上限：固定值优先，否则按窗口内峰值自适应
  let yMax = props.max
  if (yMax <= 0) {
    let peak = 0
    for (const p of visible) peak = Math.max(peak, props.pick(p))
    yMax = peak > 0 ? peak * 1.2 : 1
  }

  const xOf = (t: number) => ((t - from) / spanMS) * w
  const yOf = (v: number) => PAD_TOP + drawH - Math.min(1, Math.max(0, v / yMax)) * drawH

  // ---- 网格：4 条横线 + 每 10 秒一条竖线 ----
  ctx.lineWidth = 1
  ctx.strokeStyle = colors.value.grid
  ctx.beginPath()
  for (let i = 0; i <= 4; i++) {
    const y = Math.round(PAD_TOP + (drawH * i) / 4) + 0.5
    ctx.moveTo(0, y)
    ctx.lineTo(w, y)
  }
  const steps = Math.max(1, Math.round(props.windowSec / 10))
  for (let i = 0; i <= steps; i++) {
    const x = Math.round((w * i) / steps) + 0.5
    ctx.moveTo(x, PAD_TOP)
    ctx.lineTo(x, PAD_TOP + drawH)
  }
  ctx.stroke()

  // ---- 时间刻度 ----
  ctx.fillStyle = colors.value.labelFaint
  ctx.font = '9px ui-sans-serif, system-ui, sans-serif'
  ctx.textBaseline = 'top'
  const labels: { x: number; text: string; align: CanvasTextAlign }[] = [
    { x: 1, text: `-${props.windowSec}s`, align: 'left' },
    { x: w / 2, text: `-${Math.round(props.windowSec / 2)}s`, align: 'center' },
    { x: w - 1, text: t('tools.gpu.chartNow'), align: 'right' },
  ]
  for (const l of labels) {
    ctx.textAlign = l.align
    ctx.fillText(l.text, l.x, PAD_TOP + drawH + 4)
  }

  if (visible.length === 0) return

  // ---- 曲线：断档处断开，避免把两次采样连成一条假线 ----
  type Seg = GpuPoint[]
  const segments: Seg[] = []
  let current: Seg = [visible[0]]
  for (let i = 1; i < visible.length; i++) {
    if (visible[i].time - visible[i - 1].time > GAP_MS) {
      segments.push(current)
      current = []
    }
    current.push(visible[i])
  }
  segments.push(current)

  const grad = ctx.createLinearGradient(0, PAD_TOP, 0, PAD_TOP + drawH)
  grad.addColorStop(0, withAlpha(props.color, 0.32))
  grad.addColorStop(1, withAlpha(props.color, 0.015))

  for (const seg of segments) {
    if (seg.length === 0) continue
    ctx.beginPath()
    ctx.moveTo(xOf(seg[0].time), yOf(props.pick(seg[0])))
    for (let i = 1; i < seg.length; i++) {
      ctx.lineTo(xOf(seg[i].time), yOf(props.pick(seg[i])))
    }

    // 面积填充（单点线段没有面积，跳过）
    if (seg.length > 1) {
      const lastX = xOf(seg[seg.length - 1].time)
      const firstX = xOf(seg[0].time)
      ctx.lineTo(lastX, PAD_TOP + drawH)
      ctx.lineTo(firstX, PAD_TOP + drawH)
      ctx.closePath()
      ctx.fillStyle = grad
      ctx.fill()

      // 重新描线（fill 会消耗路径）
      ctx.beginPath()
      ctx.moveTo(xOf(seg[0].time), yOf(props.pick(seg[0])))
      for (let i = 1; i < seg.length; i++) {
        ctx.lineTo(xOf(seg[i].time), yOf(props.pick(seg[i])))
      }
    }
    ctx.strokeStyle = props.color
    ctx.lineWidth = 1.6
    ctx.lineJoin = 'round'
    ctx.lineCap = 'round'
    ctx.stroke()
  }

  // ---- 末端亮点：标出最新值 ----
  const last = visible[visible.length - 1]
  if (last && now - last.time < GAP_MS) {
    const lx = xOf(last.time)
    const ly = yOf(props.pick(last))
    ctx.beginPath()
    ctx.arc(lx, ly, 2.6, 0, Math.PI * 2)
    ctx.fillStyle = props.color
    ctx.fill()
    ctx.beginPath()
    ctx.arc(lx, ly, 5, 0, Math.PI * 2)
    ctx.fillStyle = withAlpha(props.color, 0.22)
    ctx.fill()
  }

  // ---- 悬停竖线 ----
  if (hoverAt.value !== null) {
    const x = xOf(hoverAt.value)
    if (x >= 0 && x <= w) {
      ctx.beginPath()
      ctx.moveTo(x + 0.5, PAD_TOP)
      ctx.lineTo(x + 0.5, PAD_TOP + drawH)
      ctx.strokeStyle = colors.value.gridStrong
      ctx.lineWidth = 1
      ctx.stroke()
    }
  }
}

/** 找到离鼠标最近的历史点，并更新悬停提示 */
function handleMove(e: MouseEvent): void {
  const canvas = canvasRef.value
  if (!canvas || props.points.length === 0) return

  const rect = canvas.getBoundingClientRect()
  const x = e.clientX - rect.left
  const now = Date.now()
  const spanMS = props.windowSec * 1000
  const from = now - spanMS
  const targetT = from + Math.max(0, Math.min(1, x / Math.max(1, rect.width))) * spanMS

  let best: GpuPoint | null = null
  let bestDelta = Number.POSITIVE_INFINITY
  for (const p of props.points) {
    if (p.time < from - GAP_MS || p.time > now + 50) continue
    const d = Math.abs(p.time - targetT)
    if (d < bestDelta) {
      bestDelta = d
      best = p
    }
  }
  if (!best) return

  hoverAt.value = best.time
  const rawX = ((best.time - from) / spanMS) * rect.width
  // 水平夹紧，避免提示框在两端溢出卡片
  hoverX.value = Math.min(Math.max(rawX, 64), Math.max(64, rect.width - 64))
  const clock = new Date(best.time).toLocaleTimeString(getDateLocale(), { hour12: false })
  hoverText.value = `${props.format(props.pick(best))}  ${clock}`
  hoverVisible.value = true
  draw()
}

function handleLeave(): void {
  hoverAt.value = null
  hoverVisible.value = false
  draw()
}

function syncSize(): void {
  draw()
}

onMounted(() => {
  draw()
  if (typeof ResizeObserver !== 'undefined' && canvasRef.value) {
    observer = new ResizeObserver(syncSize)
    observer.observe(canvasRef.value)
  }
})

onBeforeUnmount(() => {
  observer?.disconnect()
  observer = null
})

watch(() => props.points, draw, { flush: 'post' })
watch(() => [props.windowSec, props.max, props.color], draw, { flush: 'post' })
// 主题 / 语言切换后网格线 / 刻度文字变了，需要重绘 canvas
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
    <!-- 悬停提示：用 DOM 而不是在 canvas 里画，文字清晰且能自动避让边界 -->
    <div
      v-show="hoverVisible"
      class="pointer-events-none absolute top-0 z-10 -translate-x-1/2 whitespace-nowrap rounded border border-c-border bg-c-bg px-1.5 py-0.5 font-mono text-[10.5px] text-c-text shadow-lg"
      :style="{ left: `${hoverX}px` }"
    >
      {{ hoverText }}
    </div>
  </div>
</template>

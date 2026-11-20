<script setup lang="ts">
/**
 * 舞台车速表（Stage Speed Gauge）
 *
 * 参考仪表盘/车速表的形态：270° 弧形刻度带、按量程分三段配色、一根细长指针
 * 指向当前读数，读数以大字落在弧心下方。
 *
 * 为什么不用 ECharts 的 gauge 系列：这套视觉的核心是「弧带被切成 20 个独立
 * 方块，块与块之间有断口」，而 gauge 的 axisLine 只能画一条连续色带，
 * axisTick / splitLine 画的是径向短线，拼不出周向的方块。所以这里直接画 SVG。
 *
 * 指针与读数都跟随补间值（useCountUp）推进，因此不需要给 SVG 加 CSS 旋转过渡：
 * 每帧重算多边形顶点，指针是「被推着走」的，不会出现 transition 中途再被打断
 * 造成的顿挫。
 */
import { computed } from 'vue'

import { useCountUp } from '@/utils/animate'

interface GaugeZone {
  /** 上界（占总量的百分比 0–100，含） */
  upTo: number
  color: string
}

const props = withDefaults(
  defineProps<{
    value: number
    max: number
    /** 中心大字的格式化（单位也写在里面，如 12.4% / 3.02 GB） */
    format: (v: number) => string
    /** 中心大字下方的小字，如「/ 8.00 GB」 */
    sub?: string
    /** 刻度文本的格式化 */
    tickFormat?: (v: number) => string
    /** 刻度段数：10 表示 0 / 10 / … / 100 共 11 个数字 */
    tickCount?: number
    /** 弧段数量（推荐偶数，分段更匀） */
    segments?: number
    /** 分区色带，按 upTo 升序；最后一段兜底 */
    zones?: GaugeZone[]
    /** 指针 / 轴心配色 */
    accent?: string
    /** 紧凑模式：小卡里放大刻度与读数字号，避免等比缩放后小字读不清 */
    compact?: boolean
    ariaLabel?: string
  }>(),
  {
    sub: '',
    tickCount: 10,
    segments: 20,
    compact: false,
    zones: () => [
      { upTo: 35, color: '#4dd0e1' },
      { upTo: 75, color: '#38bdf8' },
      { upTo: 100, color: '#f2555a' },
    ],
    accent: '#4f8ff7',
    ariaLabel: '',
  },
)

// ---- 几何常量（viewBox 坐标，等比缩放由 preserveAspectRatio 负责） -------
const W = 320
const H = 226
const CX = 160
const CY = 132
const R = 96
/** 弧带粗细 */
const THICK = 13
/** 起始角：135° 在屏幕坐标里正好是左下（y 向下），顺时针扫 270° 收在右下 */
const START = 135
const SWEEP = 270

/** 极坐标 → 屏幕坐标；frac 是 0–1 的弧长比例 */
function pt(r: number, frac: number): { x: number; y: number } {
  const rad = ((START + SWEEP * frac) * Math.PI) / 180
  return { x: CX + r * Math.cos(rad), y: CY + r * Math.sin(rad) }
}

/** 弧段路径（同半径、顺时针，块永远小于 180°，large-arc 恒为 0） */
function arcPath(r: number, from: number, to: number): string {
  const a = pt(r, from)
  const b = pt(r, to)
  return `M ${a.x.toFixed(2)} ${a.y.toFixed(2)} A ${r} ${r} 0 0 1 ${b.x.toFixed(2)} ${b.y.toFixed(2)}`
}

function zoneColor(frac: number): string {
  const pct = frac * 100
  const hit = props.zones.find((z) => pct <= z.upTo)
  return (hit ?? props.zones[props.zones.length - 1]).color
}

/** 补间后的当前值：指针、指针角度、大字读数和颜色都从它派生 */
const shown = useCountUp(
  computed(() => {
    const v = Number(props.value)
    return Number.isFinite(v) ? v : 0
  }),
  720,
  2,
)

const ratio = computed(() => {
  const m = Number(props.max)
  if (!Number.isFinite(m) || m <= 0) return 0
  return Math.max(0, Math.min(1, shown.value / m))
})

/** 弧方块：每个 slot 留 24% 作断口，块与块之间才有清晰的缝 */
const blocks = computed(() => {
  const n = Math.max(4, Math.round(props.segments))
  const slot = 1 / n
  const gap = slot * 0.24
  const out: { d: string; color: string }[] = []
  for (let i = 0; i < n; i += 1) {
    const from = i * slot + gap / 2
    const to = (i + 1) * slot - gap / 2
    out.push({ d: arcPath(R, from, to), color: zoneColor((from + to) / 2) })
  }
  return out
})

/** 刻度数字：压在弧带外侧，颜色随机所在色带（和参考图一致） */
const ticks = computed(() => {
  const n = Math.max(2, Math.round(props.tickCount))
  const fmt = props.tickFormat ?? ((v: number) => String(Math.round(v)))
  const out: { x: number; y: number; text: string; color: string }[] = []
  for (let i = 0; i <= n; i += 1) {
    const frac = i / n
    const p = pt(R + 21, frac)
    out.push({ x: p.x, y: p.y + 3.4, text: fmt(props.max * frac), color: zoneColor(frac) })
  }
  return out
})

/** 指针：一枚细长风筝形（尖端 + 轴心两侧腰身 + 一小段尾），随比例旋转 */
const needle = computed(() => {
  const rad = ((START + SWEEP * ratio.value) * Math.PI) / 180
  const ux = Math.cos(rad)
  const uy = Math.sin(rad)
  // 与指针垂直的单位向量，用来撑开腰身
  const px = -uy
  const py = ux
  const L = 66
  const halfBase = 4.3
  const tail = 9
  const tip = `${(CX + ux * L).toFixed(2)},${(CY + uy * L).toFixed(2)}`
  const l = `${(CX + px * halfBase).toFixed(2)},${(CY + py * halfBase).toFixed(2)}`
  const r = `${(CX - px * halfBase).toFixed(2)},${(CY - py * halfBase).toFixed(2)}`
  const t = `${(CX - ux * tail).toFixed(2)},${(CY - uy * tail).toFixed(2)}`
  return `${tip} ${l} ${t} ${r}`
})

/** 读数配色跟着所在色带走：进入红区，数字自己就变红 */
const readingColor = computed(() => zoneColor(ratio.value))
const readingText = computed(() => props.format(shown.value))
</script>

<template>
  <div class="stage-gauge">
    <svg
      :viewBox="`0 0 ${W} ${H}`"
      preserveAspectRatio="xMidYMid meet"
      role="img"
      :aria-label="ariaLabel || readingText"
    >
      <!-- 刻度数字 -->
      <text
        v-for="(t, i) in ticks"
        :key="`t${i}`"
        :x="t.x"
        :y="t.y"
        :fill="t.color"
        :font-size="compact ? 14 : 10"
        font-weight="600"
        text-anchor="middle"
      >
        {{ t.text }}
      </text>

      <!-- 分段弧带 -->
      <path
        v-for="(b, i) in blocks"
        :key="`b${i}`"
        :d="b.d"
        fill="none"
        :stroke="b.color"
        :stroke-width="THICK"
      />

      <!-- 指针 + 轴心 -->
      <polygon :points="needle" :fill="accent" />
      <circle :cx="CX" :cy="CY" r="5.5" :fill="accent" stroke="var(--c-surface)" stroke-width="2.5" />

      <!-- 读数 -->
      <text
        :x="CX"
        :y="CY + 46"
        :fill="readingColor"
        :font-size="compact ? 30 : 27"
        font-weight="700"
        text-anchor="middle"
      >
        {{ readingText }}
      </text>
      <text
        v-if="sub"
        :x="CX"
        :y="CY + 66"
        fill="var(--c-placeholder)"
        :font-size="compact ? 12 : 11"
        text-anchor="middle"
      >
        {{ sub }}
      </text>
    </svg>
  </div>
</template>

<style scoped>
.stage-gauge {
  width: 100%;
  height: 100%;
}

svg {
  display: block;
  width: 100%;
  height: 100%;
}

.stage-gauge text {
  font-family: Manrope, system-ui, sans-serif;
  font-variant-numeric: tabular-nums;
  /* 数字每 10 秒变一次，过渡只作用在颜色上，位移交给指针自己算 */
  transition: fill 320ms ease;
}
</style>

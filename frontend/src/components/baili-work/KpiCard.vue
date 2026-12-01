<script setup lang="ts">
/**
 * KPI 读数卡
 *
 * 仪表盘的六个顶层读数。数字统一取界面最高对比色（c-strong），色彩语义收进
 * 左侧一条 2px 竖标；数值右侧按指标的数据特性配一枚小图形——有序列的走
 * sparkline，构成比走环图，使用率走迷你速度表，单值走刻度点缀。
 * 不为「每张卡都有图」而硬凑无含义的装饰。
 */
import { computed, ref, watch } from 'vue'

import { useCountUp } from '@/utils/animate'
import type { DashboardKpiRoll } from '@/types/dashboard'

type Glyph = 'spark' | 'donut' | 'gauge' | 'tick'

const props = defineProps<{
  label: string
  /** roll 缺席时的静态展示值（如 N/A、—） */
  value?: string
  sub: string
  color: string
  /** 参与补间的读数；不给就只显示 value */
  roll?: DashboardKpiRoll
  /** 图形种类：按指标的数据特性选，不为了统一而硬凑 */
  glyph?: Glyph
  /** 迷你走势（近 N 日），只在真正有序列的指标上给 */
  spark?: number[]
  /** 构成比环图，端口协议用 */
  donut?: { name: string; value: number; color: string }[]
  /** 0–100 的使用率，迷你速度表 */
  gauge?: number
  /** 0–1 的进度，刻度点缀 */
  tick?: number
}>()

// 补间统一按两位小数推进（整数读数在 format 里取整）
const shown = useCountUp(
  computed(() => props.roll?.to ?? 0),
  560,
  2,
)

const display = computed(() => (props.roll ? props.roll.format(shown.value) : (props.value ?? '—')))

// ---- 变化脉冲：底部细线展开一次 -------------------------------------------

const pulse = ref(0)
let primed = false
watch(
  () => props.roll?.to,
  (to, from) => {
    if (!primed) {
      primed = true
      return
    }
    if (to === undefined || to === from) return
    pulse.value += 1
  },
)

function alpha(hex: string, a: number): string {
  const h = hex.replace('#', '')
  const full = h.length === 3 ? h.replace(/(.)/g, '$1$1') : h
  const n = Number.parseInt(full, 16)
  if (!Number.isFinite(n)) return hex
  return `rgba(${(n >> 16) & 255},${(n >> 8) & 255},${n & 255},${a})`
}

// ---- 图形几何 -------------------------------------------------------------

/** sparkline：62×30 视口，底边铺满，峰值到顶留 4px */
const sparkGeom = computed(() => {
  const d = props.spark
  if (!d || d.length < 2) return null
  const max = Math.max(...d)
  const min = Math.min(...d)
  const span = max - min || 1
  const pts = d.map((v, i) => [
    (i / (d.length - 1)) * 62,
    26 - ((v - min) / span) * 20,
  ] as [number, number])
  const line = pts.map(([x, y]) => `${x.toFixed(2)},${y.toFixed(2)}`).join(' ')
  return { line, area: `0,30 ${line} 62,30` }
})

/** 环图：按占比切 stroke-dasharray，起点旋转到 12 点方向 */
const donutSegs = computed(() => {
  const items = props.donut ?? []
  const total = items.reduce((s, i) => s + Math.max(0, i.value), 0)
  if (total <= 0) return []
  const circ = 2 * Math.PI * 11
  let acc = 0
  return items.map((i, k) => {
    const frac = Math.max(0, i.value) / total
    const seg = {
      key: k,
      dash: `${(frac * circ).toFixed(2)} ${circ.toFixed(2)}`,
      offset: (-acc * circ).toFixed(2),
      color: i.color || props.color,
    }
    acc += frac
    return seg
  })
})

/** 迷你速度表：270° 弧，背景淡、前景按使用率 */
const gaugeGeom = computed(() => {
  const pct = Math.max(0, Math.min(100, props.gauge ?? 0)) / 100
  const circ = 2 * Math.PI * 12
  const arc = circ * 0.75
  return {
    bg: `${arc.toFixed(2)} ${circ.toFixed(2)}`,
    fg: `${(arc * pct).toFixed(2)} ${circ.toFixed(2)}`,
  }
})

/** 刻度点缀：12 格，按进度点亮 */
const tickBars = computed(() => {
  const p = Math.max(0, Math.min(1, props.tick ?? 0))
  return Array.from({ length: 12 }, (_, i) => ({
    x: i * 5,
    on: i / 12 < p,
  }))
})
</script>

<template>
  <article class="kpi group relative overflow-hidden rounded-xl border border-c-border-soft bg-c-surface px-3.5 pb-3 pt-3.5">
    <!-- 悬停时从左上角渗出的极淡语义色，只做氛围不抢读数 -->
    <span
      class="pointer-events-none absolute -inset-px opacity-0 transition-opacity duration-300 group-hover:opacity-100"
      :style="{ background: `radial-gradient(120px 70px at 8% 0%, ${alpha(color, 0.13)}, transparent 72%)` }"
    />

    <!-- 左侧竖标：色彩语义的唯一出口 -->
    <span
      class="absolute left-0 top-3 h-[18px] w-[2px] rounded-r-full transition-all duration-200 group-hover:h-[26px]"
      :style="{ background: color, opacity: 0.85 }"
    />

    <div class="wb-label truncate">{{ label }}</div>

    <div class="mt-1.5 flex items-end justify-between gap-2">
      <div class="min-w-0 font-mono text-[22px] font-semibold leading-none tabular-nums text-c-strong">
        {{ display }}
      </div>

      <!-- 序列走势 -->
      <svg
        v-if="glyph === 'spark' && sparkGeom"
        class="mb-0.5 h-[30px] w-[62px] shrink-0"
        viewBox="0 0 62 30"
        preserveAspectRatio="none"
        aria-hidden="true"
      >
        <polygon :points="sparkGeom.area" :fill="alpha(color, 0.12)" />
        <polyline
          :points="sparkGeom.line"
          fill="none"
          :stroke="alpha(color, 0.8)"
          stroke-width="1.6"
          stroke-linecap="round"
          stroke-linejoin="round"
          vector-effect="non-scaling-stroke"
        />
      </svg>

      <!-- 构成比环图 -->
      <svg
        v-else-if="glyph === 'donut' && donutSegs.length"
        class="mb-0.5 h-[30px] w-[30px] shrink-0"
        style="transform: rotate(-90deg)"
        viewBox="0 0 30 30"
        aria-hidden="true"
      >
        <circle cx="15" cy="15" r="11" fill="none" stroke="var(--c-border-soft)" stroke-width="4" />
        <circle
          v-for="s in donutSegs"
          :key="s.key"
          cx="15"
          cy="15"
          r="11"
          fill="none"
          :stroke="s.color"
          stroke-width="4"
          :stroke-dasharray="s.dash"
          :stroke-dashoffset="s.offset"
        />
      </svg>

      <!-- 迷你速度表 -->
      <svg
        v-else-if="glyph === 'gauge'"
        class="mb-0.5 h-[30px] w-[30px] shrink-0"
        viewBox="0 0 30 30"
        aria-hidden="true"
      >
        <circle
          cx="15" cy="15" r="12" fill="none" stroke="var(--c-border-soft)"
          stroke-width="3.4" stroke-linecap="round"
          :stroke-dasharray="gaugeGeom.bg" transform="rotate(135 15 15)"
        />
        <circle
          cx="15" cy="15" r="12" fill="none" :stroke="color"
          stroke-width="3.4" stroke-linecap="round"
          :stroke-dasharray="gaugeGeom.fg" transform="rotate(135 15 15)"
        />
        <circle cx="15" cy="15" r="2.2" :fill="color" />
      </svg>

      <!-- 刻度点缀 -->
      <svg
        v-else-if="glyph === 'tick'"
        class="mb-0.5 h-[26px] w-[62px] shrink-0"
        viewBox="0 0 62 26"
        aria-hidden="true"
      >
        <rect
          v-for="(t, i) in tickBars"
          :key="i"
          :x="t.x"
          :y="t.on ? 6 : 10"
          width="3"
          :height="t.on ? 14 : 6"
          rx="1.5"
          :fill="t.on ? color : 'var(--c-border-soft)'"
          :opacity="t.on ? 0.9 : 0.7"
        />
      </svg>
    </div>

    <!-- 基线 + 变化脉冲 -->
    <div class="relative mt-3 h-px w-full bg-c-border-soft">
      <span
        v-if="pulse"
        :key="pulse"
        class="kpi-pulse absolute inset-0 origin-center"
        :style="{ background: `linear-gradient(90deg, transparent, ${color}, transparent)` }"
      />
    </div>

    <div class="mt-2 truncate text-[10.5px] leading-4 text-c-placeholder" :title="sub">{{ sub }}</div>
  </article>
</template>

<style scoped>
.kpi {
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.035);
  transition:
    border-color 200ms ease,
    box-shadow 260ms ease;
}

.kpi:hover {
  border-color: var(--c-border-strong);
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.06);
}

.kpi-pulse {
  animation: kpi-pulse 760ms cubic-bezier(0.16, 1, 0.3, 1) forwards;
}

@keyframes kpi-pulse {
  from {
    transform: scaleX(0);
    opacity: 0;
  }

  35% {
    opacity: 1;
  }

  to {
    transform: scaleX(1);
    opacity: 0;
  }
}
</style>

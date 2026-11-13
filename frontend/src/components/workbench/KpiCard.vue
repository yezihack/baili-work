<script setup lang="ts">
/**
 * KPI 读数卡
 *
 * 仪表盘的六个顶层读数。刻意区别于「彩色大数字卡」的常见做法：
 * 数字统一取界面最高对比色（c-strong），色彩语义收进左侧一条 2px 竖标，
 * 让六张卡读起来是一套刻度不同的表盘，而不是六块不同颜色的贴纸。
 *
 * 静默微动：数值滚动 + 变化瞬间底部细线从中间向两侧展开一次，
 * 不做位移、不做缩放，扫一眼不打断阅读。
 */
import { computed, ref, watch } from 'vue'

import { useCountUp } from '@/utils/animate'
import type { DashboardKpiRoll } from '@/types/dashboard'

const props = defineProps<{
  label: string
  /** roll 缺席时的静态展示值（如 N/A、—） */
  value?: string
  sub: string
  color: string
  /** 参与补间的读数；不给就只显示 value */
  roll?: DashboardKpiRoll
  /** 迷你走势（近 N 日），只在真正有序列的指标上给 */
  spark?: number[]
}>()

// 补间统一按两位小数推进（整数读数在 format 里取整），
// 这样即使某个指标从「不可用」变成「有值」，精度也不会被首次的 0 位小数锁死。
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

// ---- 迷你走势 -------------------------------------------------------------

const sparkGeom = computed(() => {
  const d = props.spark
  if (!d || d.length < 2) return null
  const max = Math.max(...d)
  const min = Math.min(...d)
  const span = max - min || 1
  const pt = (v: number, i: number): [number, number] => [
    (i / (d.length - 1)) * 100,
    22 - ((v - min) / span) * 17,
  ]
  const pts = d.map(pt)
  const line = pts.map(([x, y]) => `${x.toFixed(2)},${y.toFixed(2)}`).join(' ')
  return {
    line,
    area: `0,24 ${line} 100,24`,
  }
})

function alpha(hex: string, a: number): string {
  const h = hex.replace('#', '')
  const full = h.length === 3 ? h.replace(/(.)/g, '$1$1') : h
  const n = Number.parseInt(full, 16)
  if (!Number.isFinite(n)) return hex
  return `rgba(${(n >> 16) & 255},${(n >> 8) & 255},${n & 255},${a})`
}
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

    <div class="mt-1.5 font-mono text-[22px] font-semibold leading-none tabular-nums text-c-strong">
      {{ display }}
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

    <div class="mt-2 flex items-end justify-between gap-2">
      <span class="truncate text-[10.5px] leading-4 text-c-placeholder" :title="sub">{{ sub }}</span>

      <svg
        v-if="sparkGeom"
        class="mb-[2px] ml-1 h-[16px] w-[44px] shrink-0"
        viewBox="0 0 100 24"
        preserveAspectRatio="none"
        aria-hidden="true"
      >
        <polygon :points="sparkGeom.area" :fill="alpha(color, 0.12)" />
        <polyline
          :points="sparkGeom.line"
          fill="none"
          :stroke="alpha(color, 0.75)"
          stroke-width="1.5"
          stroke-linecap="round"
          stroke-linejoin="round"
          vector-effect="non-scaling-stroke"
        />
      </svg>
    </div>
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

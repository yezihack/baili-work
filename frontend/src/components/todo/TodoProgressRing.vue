<script setup lang="ts">
/**
 * 完成率环形进度。
 *
 * 用原生 SVG 画环：比 ECharts 轻得多（这里只需要一根弧），而且 stroke-dashoffset
 * 天生可过渡，数值变化时环的收放自带补间，不需要重绘。
 *
 * 首次挂载直接落在最终值（不播动画），避免每次进页面都「刷」一下。
 */
import { computed } from 'vue'

const props = withDefaults(
  defineProps<{
    /** 0–100 的百分比 */
    value: number
    /** 直径（px） */
    size?: number
    /** 环线宽（px） */
    thickness?: number
    /** 中心文字，默认显示百分比 */
    label?: string
  }>(),
  { size: 44, thickness: 3, label: '' },
)

const radius = computed(() => (40 - props.thickness) / 2)
const circumference = computed(() => 2 * Math.PI * radius.value)
const offset = computed(
  () => circumference.value * (1 - Math.max(0, Math.min(100, props.value)) / 100),
)
</script>

<template>
  <div class="relative shrink-0" :style="{ width: `${size}px`, height: `${size}px` }">
    <svg class="h-full w-full -rotate-90" viewBox="0 0 40 40" aria-hidden="true">
      <circle cx="20" cy="20" :r="radius" fill="none" :stroke-width="thickness" class="stroke-c-fill" />
      <circle
        cx="20"
        cy="20"
        :r="radius"
        fill="none"
        :stroke-width="thickness"
        stroke-linecap="round"
        class="ring-arc stroke-brand-400"
        :style="{ strokeDasharray: circumference, strokeDashoffset: offset }"
      />
    </svg>
    <div class="pointer-events-none absolute inset-0 flex flex-col items-center justify-center">
      <span class="font-mono text-[11px] font-semibold leading-none text-c-strong">
        {{ label || `${Math.round(value)}%` }}
      </span>
    </div>
  </div>
</template>

<style scoped>
.ring-arc {
  transition: stroke-dashoffset 460ms cubic-bezier(0.16, 1, 0.3, 1);
}
</style>

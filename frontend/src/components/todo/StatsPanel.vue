<script setup lang="ts">
/**
 * 统计页的图表容器。
 *
 * 只做四件事：标题 + 一句口径说明、右上角主题色点、入场错峰、骨架 / 空态占位。
 * 图表本体由默认插槽传入，避免统计页里八个面板各写一遍相同的结构。
 */
import { useI18n } from '@/i18n'

const { t } = useI18n()

withDefaults(
  defineProps<{
    /** 面板标题 */
    title: string
    /** 口径说明（一句话，讲清这张图在算什么） */
    hint?: string
    /** 右上角圆点颜色，用来和图表主色呼应 */
    dot?: string
    /** 入场错峰序号 */
    index?: number
    /** 数据为空：显示「暂无数据」而不是一张空坐标系 */
    empty?: boolean
    /** 首屏未就绪：显示骨架块 */
    skeleton?: boolean
    /** 面板最小高度 */
    minHeight?: string
  }>(),
  { hint: '', dot: '', index: 0, empty: false, skeleton: false, minHeight: '280px' },
)
</script>

<template>
  <section class="chart-panel wb-panel flex flex-col" :style="{ '--i': index, minHeight }">
    <header class="flex shrink-0 items-start justify-between gap-2 px-4 pb-1 pt-2.5">
      <div class="min-w-0">
        <h2 class="text-[12px] font-semibold text-c-secondary">{{ title }}</h2>
        <p v-if="hint" class="mt-0.5 truncate text-[10.5px] text-c-placeholder">{{ hint }}</p>
      </div>
      <span
        v-if="dot"
        class="mt-1.5 h-1.5 w-1.5 shrink-0 rounded-full"
        :style="{ background: dot }"
      />
    </header>
    <div class="min-h-0 flex-1 pb-1">
      <div v-if="skeleton" class="chart-skeleton h-full" />
      <div v-else-if="empty" class="grid h-full place-items-center text-xs text-c-placeholder">
        {{ t('common.noData') }}
      </div>
      <slot v-else />
    </div>
  </section>
</template>

<style scoped>
/* 入场与 KPI 卡片同一套动效语言：240ms、同一条缓动，播完不占 transform */
.chart-panel {
  animation: panel-in 240ms cubic-bezier(0.16, 1, 0.3, 1) backwards;
  animation-delay: calc(120ms + var(--i, 0) * 40ms);
}

@keyframes panel-in {
  from {
    opacity: 0;
    transform: translateY(5px);
  }
}

.chart-skeleton {
  margin: 12px 16px 16px;
  border-radius: 8px;
  background: var(--c-fill-faint);
  animation: panel-pulse 1400ms ease-in-out infinite;
}

@keyframes panel-pulse {
  50% {
    opacity: 0.45;
  }
}

@media (prefers-reduced-motion: reduce) {
  .chart-panel,
  .chart-skeleton {
    animation: none;
  }
}
</style>

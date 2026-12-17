<script setup lang="ts">
/**
 * ECharts 通用封装（按需注册 + 活跃态感知）：
 * - 在 KeepAlive 后台标签失活期间跳过无效重绘，切回后一次性按最新 option 重绘并 resize。
 * - 容器宽高为 0 时推迟 init，杜绝 0×0 画布。
 */
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'

import { init, use } from 'echarts/core'
import type { EChartsCoreOption } from 'echarts/core'
import {
  BarChart,
  CandlestickChart,
  GaugeChart,
  GraphChart,
  HeatmapChart,
  LineChart,
  PieChart,
  TreemapChart,
} from 'echarts/charts'
import {
  AxisPointerComponent,
  CalendarComponent,
  DataZoomComponent,
  GridComponent,
  LegendComponent,
  LegendScrollComponent,
  MarkLineComponent,
  MarkPointComponent,
  TitleComponent,
  TooltipComponent,
  VisualMapComponent,
} from 'echarts/components'
import { CanvasRenderer } from 'echarts/renderers'

import { useTabActive } from '@/composables/useTabActive'

use([
  BarChart,
  CandlestickChart,
  LineChart,
  PieChart,
  GaugeChart,
  HeatmapChart,
  GraphChart,
  TreemapChart,
  GridComponent,
  TooltipComponent,
  AxisPointerComponent,
  DataZoomComponent,
  MarkPointComponent,
  MarkLineComponent,
  LegendComponent,
  LegendScrollComponent,
  TitleComponent,
  CalendarComponent,
  VisualMapComponent,
  CanvasRenderer,
])

const props = defineProps<{
  option: EChartsCoreOption | null
  merge?: boolean
}>()

const emit = defineEmits<{
  chartClick: [params: unknown]
}>()

const el = ref<HTMLDivElement | null>(null)
let chart: ReturnType<typeof init> | null = null
let observer: ResizeObserver | null = null
let rafId: number | null = null
let dirty = false

const tabActive = useTabActive((active) => {
  if (!active) return
  ensure()
  if (dirty && chart) {
    dirty = false
    render()
  }
})

function onChartClick(params: unknown): void {
  emit('chartClick', params)
}

function render(): void {
  if (!chart || !props.option) return
  if (!tabActive.value) {
    dirty = true
    return
  }
  dirty = false
  chart.setOption(props.option, { notMerge: !props.merge, lazyUpdate: false })
}

function ensure(): void {
  if (!tabActive.value) return
  const node = el.value
  if (!node) return
  if (node.clientWidth === 0 || node.clientHeight === 0) return
  if (!chart) {
    chart = init(node, undefined, { renderer: 'canvas' })
    chart.on('click', onChartClick)
    render()
  } else {
    chart.resize()
  }
}

function scheduleEnsure(): void {
  if (rafId !== null) return
  rafId = window.requestAnimationFrame(() => {
    rafId = null
    ensure()
  })
}

onMounted(() => {
  ensure()
  if (typeof ResizeObserver !== 'undefined' && el.value) {
    observer = new ResizeObserver(scheduleEnsure)
    observer.observe(el.value)
  } else {
    window.addEventListener('resize', scheduleEnsure)
  }
})

watch(
  () => props.option,
  () => {
    if (!tabActive.value) {
      dirty = true
      return
    }
    if (chart) render()
    else ensure()
  },
  { flush: 'post' },
)

onBeforeUnmount(() => {
  if (rafId !== null) window.cancelAnimationFrame(rafId)
  rafId = null
  observer?.disconnect()
  observer = null
  window.removeEventListener('resize', scheduleEnsure)
  chart?.off('click', onChartClick)
  chart?.dispose()
  chart = null
})
</script>

<template>
  <div ref="el" class="h-full w-full" />
</template>

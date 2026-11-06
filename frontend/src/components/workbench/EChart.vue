<script setup lang="ts">
/**
 * ECharts 通用封装（按需注册，避免把整包打进产物）。
 *
 * 只负责三件事：option 变化时重绘、容器尺寸变化时 resize、卸载时 dispose。
 * 颜色不走 ECharts 内置 dark 主题（按需打包时不可用），暗色配置由各 option 自带。
 *
 * 特别处理 v-show：内容区用 v-show 切换选项卡，隐藏时容器宽高为 0。
 * 因此把 init 推迟到容器真正有尺寸之后（由 ResizeObserver 首次回调完成），
 * 从隐藏恢复显示时也会自动 resize，不会留下一张 0×0 的画布。
 */
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'

import { init, use } from 'echarts/core'
import type { EChartsCoreOption } from 'echarts/core'
import { BarChart, GaugeChart, HeatmapChart, LineChart, PieChart } from 'echarts/charts'
import {
  CalendarComponent,
  GridComponent,
  LegendComponent,
  LegendScrollComponent,
  TitleComponent,
  TooltipComponent,
  VisualMapComponent,
} from 'echarts/components'
import { CanvasRenderer } from 'echarts/renderers'

use([
  BarChart,
  LineChart,
  PieChart,
  GaugeChart,
  HeatmapChart,
  GridComponent,
  TooltipComponent,
  LegendComponent,
  // 环图 / 玫瑰图用了 type:'scroll' 的图例，ECharts 6 需单独注册
  LegendScrollComponent,
  TitleComponent,
  CalendarComponent,
  VisualMapComponent,
  CanvasRenderer,
])

const props = defineProps<{
  /** 为 null 时表示暂无数据，由外层渲染占位文案 */
  option: EChartsCoreOption | null
}>()

const el = ref<HTMLDivElement | null>(null)
let chart: ReturnType<typeof init> | null = null
let observer: ResizeObserver | null = null

function render(): void {
  if (!chart || !props.option) return
  // notMerge：数据刷新后不残留上一次的 series / visualMap 区间
  chart.setOption(props.option, { notMerge: true, lazyUpdate: false })
}

function ensure(): void {
  const node = el.value
  if (!node) return
  // v-show 隐藏期间尺寸为 0，此时不 init，等重新显示再建图
  if (node.clientWidth === 0 || node.clientHeight === 0) return
  if (!chart) {
    chart = init(node, undefined, { renderer: 'canvas' })
    render()
  } else {
    chart.resize()
  }
}

onMounted(() => {
  ensure()
  if (typeof ResizeObserver !== 'undefined' && el.value) {
    observer = new ResizeObserver(ensure)
    observer.observe(el.value)
  } else {
    window.addEventListener('resize', ensure)
  }
})

watch(
  () => props.option,
  () => {
    if (chart) render()
  },
  { deep: true, flush: 'post' },
)

onBeforeUnmount(() => {
  observer?.disconnect()
  observer = null
  window.removeEventListener('resize', ensure)
  chart?.dispose()
  chart = null
})
</script>

<template>
  <div ref="el" class="h-full w-full" />
</template>

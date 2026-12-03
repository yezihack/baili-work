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
import { BarChart, GaugeChart, GraphChart, HeatmapChart, LineChart, PieChart, TreemapChart } from 'echarts/charts'
import {
  AxisPointerComponent,
  CalendarComponent,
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

use([
  BarChart,
  LineChart,
  PieChart,
  GaugeChart,
  HeatmapChart,
  GraphChart,
  // 股票市场行业图谱：行业 → 个股两级下钻
  TreemapChart,
  GridComponent,
  TooltipComponent,
  // 折线图悬停十字准线与「峰值」标注需要单独注册；累计积压图用 markLine 画零轴
  AxisPointerComponent,
  MarkPointComponent,
  MarkLineComponent,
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
  /**
   * 合并更新而不是整份替换。每秒刷新的时序图需要它保留 hover 中的
   * tooltip / axisPointer；饼图、日历热力图等结构会变的图保持默认整份替换。
   */
  merge?: boolean
}>()

const emit = defineEmits<{
  /** ECharts 原生点击事件，供关系图点节点等场景复用 */
  chartClick: [params: unknown]
}>()

const el = ref<HTMLDivElement | null>(null)
let chart: ReturnType<typeof init> | null = null
let observer: ResizeObserver | null = null

function onChartClick(params: unknown): void {
  emit('chartClick', params)
}

function render(): void {
  if (!chart || !props.option) return
  // 默认整份替换，避免数据刷新后残留上一次的 series / visualMap 区间；
  // merge 模式下保留图表状态，供每秒重绘的折线图维持悬停提示。
  chart.setOption(props.option, { notMerge: !props.merge, lazyUpdate: false })
}

function ensure(): void {
  const node = el.value
  if (!node) return
  // v-show 隐藏期间尺寸为 0，此时不 init，等重新显示再建图
  if (node.clientWidth === 0 || node.clientHeight === 0) return
  if (!chart) {
    chart = init(node, undefined, { renderer: 'canvas' })
    chart.on('click', onChartClick)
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
  // option 由 computed 每次返回全新对象引用，引用变化即触发重绘，无需 deep：
  // deep 会递归遍历整个 option（含时序图成百上千的数据点）只为建立依赖，纯浪费。
  { flush: 'post' },
)

onBeforeUnmount(() => {
  observer?.disconnect()
  observer = null
  window.removeEventListener('resize', ensure)
  chart?.off('click', onChartClick)
  chart?.dispose()
  chart = null
})
</script>

<template>
  <div ref="el" class="h-full w-full" />
</template>

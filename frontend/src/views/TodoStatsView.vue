<script setup lang="ts">
/**
 * TODO · 统计页。
 *
 * 由原「TODO 清单」页右侧的统计区独立而来，沿用同一套统计口径：
 * 4 张概览卡片 + 4 个 ECharts（昨日完成仪表盘、未完成时间窗玫瑰图、
 * 未完成按挂起天数分桶柱状图、近 14 天每日完成趋势折线）。
 *
 * 数据全部走 api/todo 的 loadStats（Wails 运行时走 Go 后端，浏览器预览走本地 mock）。
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { ElButton, ElIcon } from 'element-plus'
import { Refresh, List, Checked, Loading, DataLine } from '@element-plus/icons-vue'
import EChart from '@/components/workbench/EChart.vue'
import { useChartColors, withAlpha } from '@/utils/chartColors'
import type { EChartsCoreOption } from 'echarts/core'
import { loadStats, subscribeTodoEvents } from '@/api/todo'
import type { TodoStats } from '@/types/todo'

const stats = ref<TodoStats | null>(null)
const loading = ref(false)
const error = ref('')

async function refresh(): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    stats.value = await loadStats()
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
  } finally {
    loading.value = false
  }
}

// ---------------------------------------------------------------------------
// 概览卡片
// ---------------------------------------------------------------------------

const colors = useChartColors()

const summary = computed(() => {
  const s = stats.value
  if (!s) return []
  return [
    { label: '总任务', value: s.total, color: colors.value.textSecondary, icon: List },
    { label: '已完成', value: s.done, color: colors.value.emerald, icon: Checked },
    { label: '未完成', value: s.unfinished, color: colors.value.rose, icon: Loading },
    { label: '昨日完成', value: s.completedYesterday, color: colors.value.brand, icon: DataLine },
  ]
})

// ---------------------------------------------------------------------------
// 图表
// ---------------------------------------------------------------------------

const gaugeOption = computed<EChartsCoreOption | null>(() => {
  if (!stats.value) return null
  const s = stats.value
  const max = Math.max(10, s.completedLast7Days, ...s.dailyCompleted.map((d) => d.count))
  return {
    backgroundColor: 'transparent',
    series: [
      {
        type: 'gauge',
        radius: '92%',
        center: ['50%', '60%'],
        startAngle: 210,
        endAngle: -30,
        min: 0,
        max,
        progress: { show: true, width: 14, itemStyle: { color: colors.value.brand } },
        axisLine: { lineStyle: { width: 14, color: [[1, colors.value.split]] } },
        axisTick: { show: false },
        splitLine: { show: false },
        axisLabel: { show: false },
        pointer: { show: false },
        anchor: { show: false },
        title: { show: true, offsetCenter: [0, '36%'], color: colors.value.label, fontSize: 12 },
        detail: {
          valueAnimation: true,
          offsetCenter: [0, '-4%'],
          fontSize: 38,
          fontWeight: 700,
          color: colors.value.brand,
          formatter: '{value}',
        },
        data: [{ value: s.completedYesterday, name: '昨日完成' }],
      },
    ],
  }
})

const roseOption = computed<EChartsCoreOption | null>(() => {
  if (!stats.value) return null
  const s = stats.value
  const earlier = Math.max(0, s.unfinished - s.unfinishedWithin30d)
  return {
    backgroundColor: 'transparent',
    tooltip: { trigger: 'item', formatter: '{b}: {c} 个 ({d}%)' },
    legend: { bottom: 0, textStyle: { color: colors.value.label, fontSize: 11 }, icon: 'circle' },
    title: { text: '未完成 · 时间窗', left: 0, top: 0, textStyle: { color: colors.value.textSecondary, fontSize: 12, fontWeight: 600 } },
    series: [
      {
        type: 'pie',
        roseType: 'area',
        radius: ['26%', '72%'],
        center: ['50%', '47%'],
        itemStyle: { borderRadius: 6, borderColor: colors.value.surface, borderWidth: 2 },
        label: { color: colors.value.textSecondary, fontSize: 11, formatter: '{b}\n{c}' },
        labelLine: { lineStyle: { color: colors.value.splitStrong } },
        data: [
          { name: '3天内', value: s.unfinishedWithin3d, itemStyle: { color: colors.value.emerald } },
          { name: '一周内', value: s.unfinishedWithin7d, itemStyle: { color: colors.value.sky } },
          { name: '一月内', value: s.unfinishedWithin30d, itemStyle: { color: colors.value.brand } },
          { name: '更早', value: earlier, itemStyle: { color: colors.value.rose } },
        ],
      },
    ],
  }
})

const barOption = computed<EChartsCoreOption | null>(() => {
  if (!stats.value) return null
  const buckets = stats.value.unfinishedByAge
  const palette = [colors.value.emerald, colors.value.sky, colors.value.brand, colors.value.orange, colors.value.rose]
  return {
    backgroundColor: 'transparent',
    grid: { left: 4, right: 16, top: 34, bottom: 4, containLabel: true },
    tooltip: { trigger: 'axis', axisPointer: { type: 'shadow' } },
    title: { text: '未完成 · 按挂起天数', left: 0, top: 0, textStyle: { color: colors.value.textSecondary, fontSize: 12, fontWeight: 600 } },
    xAxis: {
      type: 'category',
      data: buckets.map((b) => b.label),
      axisLine: { lineStyle: { color: colors.value.axis } },
      axisTick: { show: false },
      axisLabel: { color: colors.value.label, fontSize: 11 },
    },
    yAxis: {
      type: 'value',
      splitLine: { lineStyle: { color: colors.value.split } },
      axisLabel: { color: colors.value.label, fontSize: 11 },
    },
    series: [
      {
        type: 'bar',
        barWidth: '46%',
        data: buckets.map((b, i) => ({
          value: b.count,
          itemStyle: { borderRadius: [5, 5, 0, 0], color: palette[i % palette.length] },
        })),
        label: { show: true, position: 'top', color: colors.value.textSecondary, fontSize: 11 },
      },
    ],
  }
})

const lineOption = computed<EChartsCoreOption | null>(() => {
  if (!stats.value) return null
  const d = stats.value.dailyCompleted
  return {
    backgroundColor: 'transparent',
    grid: { left: 4, right: 12, top: 34, bottom: 4, containLabel: true },
    tooltip: { trigger: 'axis' },
    title: { text: '近 14 天 · 每日完成', left: 0, top: 0, textStyle: { color: colors.value.textSecondary, fontSize: 12, fontWeight: 600 } },
    xAxis: {
      type: 'category',
      data: d.map((x) => x.date),
      boundaryGap: false,
      axisLine: { lineStyle: { color: colors.value.axis } },
      axisTick: { show: false },
      axisLabel: { color: colors.value.label, fontSize: 10 },
    },
    yAxis: {
      type: 'value',
      splitLine: { lineStyle: { color: colors.value.split } },
      axisLabel: { color: colors.value.label, fontSize: 11 },
    },
    series: [
      {
        type: 'line',
        smooth: true,
        symbol: 'circle',
        symbolSize: 7,
        data: d.map((x) => x.count),
        lineStyle: { width: 2.5, color: colors.value.brand },
        itemStyle: { color: colors.value.brand },
        areaStyle: {
          color: {
            type: 'linear',
            x: 0,
            y: 0,
            x2: 0,
            y2: 1,
            colorStops: [
              { offset: 0, color: withAlpha(colors.value.brand, 0.35) },
              { offset: 1, color: withAlpha(colors.value.brand, 0.02) },
            ],
          },
        },
      },
    ],
  }
})

// 事件驱动刷新：后端任何 TODO 写操作都会广播 todo:updated，不再 15 秒轮询。
// 窗口从托盘恢复（visibilitychange）时也补拉一次，避免隐藏期间漏掉的事件。
let unsubscribe: (() => void) | undefined
function onVisible(): void {
  if (document.visibilityState !== 'hidden') void refresh()
}

onMounted(() => {
  void refresh()
  unsubscribe = subscribeTodoEvents({ onUpdated: () => void refresh() })
  document.addEventListener('visibilitychange', onVisible)
})
onBeforeUnmount(() => {
  unsubscribe?.()
  document.removeEventListener('visibilitychange', onVisible)
})
</script>

<template>
  <div class="flex h-full min-h-0 flex-col">
    <!-- 顶栏 -->
    <header class="shrink-0 border-b border-c-border-soft bg-c-surface px-6 py-3.5">
      <div class="flex items-center justify-between gap-3">
        <div>
          <p class="wb-eyebrow">TODO</p>
          <h1 class="mt-0.5 font-display text-lg font-semibold text-c-strong">统计</h1>
          <p class="mt-0.5 text-[11px] text-c-placeholder">
            昨日完成、未完成挂起时长分布与近 14 天完成趋势。
          </p>
        </div>
        <el-button size="small" :loading="loading" @click="refresh">
          <el-icon class="mr-1"><Refresh /></el-icon>
          刷新
        </el-button>
      </div>
    </header>

    <el-alert v-if="error" type="error" :closable="false" :title="error" class="m-4 mb-0" />

    <div class="min-h-0 flex-1 overflow-y-auto px-6 py-4">
      <div class="mx-auto flex w-full max-w-[1280px] flex-col gap-4">
        <!-- 概览卡片 -->
        <div class="grid grid-cols-2 gap-3 lg:grid-cols-4">
          <div
            v-for="card in summary"
            :key="card.label"
            class="wb-panel flex items-center gap-3 px-4 py-3.5"
          >
            <div
              class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg"
              :style="{ background: card.color + '1f', color: card.color }"
            >
              <el-icon :size="19"><component :is="card.icon" /></el-icon>
            </div>
            <div class="min-w-0">
              <div class="font-mono text-2xl font-semibold leading-none" :style="{ color: card.color }">
                {{ card.value }}
              </div>
              <div class="mt-1 text-[11px] text-c-muted">{{ card.label }}</div>
            </div>
          </div>
        </div>

        <!-- 图表 -->
        <div class="grid grid-cols-1 gap-4 xl:grid-cols-2">
          <div class="wb-panel flex min-h-[300px] flex-col p-4">
            <EChart v-if="gaugeOption" :option="gaugeOption" class="h-[270px] w-full" />
            <div v-else class="flex h-[270px] items-center justify-center text-sm text-c-placeholder">
              暂无数据
            </div>
          </div>
          <div class="wb-panel flex min-h-[300px] flex-col p-4">
            <EChart v-if="roseOption" :option="roseOption" class="h-[270px] w-full" />
            <div v-else class="flex h-[270px] items-center justify-center text-sm text-c-placeholder">
              暂无数据
            </div>
          </div>
          <div class="wb-panel flex min-h-[280px] flex-col p-4 xl:col-span-2">
            <EChart v-if="barOption" :option="barOption" class="h-[250px] w-full" />
            <div v-else class="flex h-[250px] items-center justify-center text-sm text-c-placeholder">
              暂无数据
            </div>
          </div>
          <div class="wb-panel flex min-h-[280px] flex-col p-4 xl:col-span-2">
            <EChart v-if="lineOption" :option="lineOption" class="h-[250px] w-full" />
            <div v-else class="flex h-[250px] items-center justify-center text-sm text-c-placeholder">
              暂无数据
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

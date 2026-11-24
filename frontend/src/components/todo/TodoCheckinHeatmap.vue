<script setup lang="ts">
/**
 * 打卡贡献热力图：聚合所有任务的打卡记录，形态与任务完成热力图一致
 * （GitHub 风格年度格子），颜色只走图表主题令牌，暗/亮主题自动切换。
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import type { EChartsCoreOption } from 'echarts/core'
import EChart from '@/components/workbench/EChart.vue'
import { loadCheckinHeatmap, subscribeTodoEvents } from '@/api/todo'
import { useChartColors, withAlpha } from '@/utils/chartColors'
import type { TodoCheckinHeatmap } from '@/types/todo'

const data = ref<TodoCheckinHeatmap | null>(null)
const colors = useChartColors()
let unsubscribe: (() => void) | null = null

async function load(): Promise<void> {
  data.value = await loadCheckinHeatmap()
}

onMounted(async () => {
  await load()
  unsubscribe = subscribeTodoEvents({ onUpdated: () => void load() })
})

onBeforeUnmount(() => {
  unsubscribe?.()
  unsubscribe = null
})

const option = computed<EChartsCoreOption | null>(() => {
  const d = data.value
  if (!d || d.heatmap.length === 0) return null
  const c = colors.value
  return {
    backgroundColor: 'transparent',
    tooltip: {
      ...c.tooltip,
      formatter: (p: any) => `${p.value[0]}：打卡 ${p.value[1]} 次`,
    },
    visualMap: {
      type: 'piecewise',
      show: false,
      pieces: [
        { min: 4, label: '4+', color: c.brand },
        { min: 2, max: 3, label: '2–3', color: withAlpha(c.brand, 0.62) },
        { min: 1, max: 1, label: '1', color: withAlpha(c.brand, 0.34) },
        { min: 0, max: 0, label: '0', color: c.idleSoft },
      ],
    },
    calendar: {
      range: [d.heatStart, d.heatEnd],
      left: 34,
      right: 10,
      top: 24,
      bottom: 22,
      cellSize: ['auto', 12],
      orient: 'horizontal',
      dayLabel: {
        firstDay: 1,
        nameMap: ['一', '二', '三', '四', '五', '六', '日'],
        color: c.label,
        fontSize: 9,
      },
      monthLabel: { nameMap: 'ZH', color: c.label, fontSize: 9 },
      yearLabel: { show: false },
      itemStyle: { color: 'transparent', borderColor: c.grid, borderWidth: 1 },
      splitLine: { show: false },
    },
    series: [
      {
        type: 'heatmap',
        coordinateSystem: 'calendar',
        data: d.heatmap.map((cell) => [cell.date, cell.count]),
      },
    ],
  }
})
</script>

<template>
  <section class="checkin-heat wb-panel">
    <header class="checkin-heat-head">
      <div class="min-w-0">
        <h2 class="font-display text-[12px] font-semibold text-c-strong">打卡贡献</h2>
        <p class="mt-0.5 text-[10px] text-c-placeholder">
          近一年 · 共 {{ data?.total ?? 0 }} 次打卡 · 颜色越深次数越多
        </p>
      </div>
      <div class="checkin-heat-legend" aria-hidden="true">
        <span v-for="level in 4" :key="level" class="checkin-heat-cell" :class="`is-${level}`" />
      </div>
    </header>
    <div class="checkin-heat-chart">
      <EChart v-if="option" :option="option" />
      <div v-else class="flex h-full items-center justify-center text-[11px] text-c-placeholder">
        暂无打卡记录
      </div>
    </div>
  </section>
</template>

<style scoped>
.checkin-heat {
  flex: 0 0 auto;
  padding: 8px 12px 6px;
  border-radius: 10px;
}
.checkin-heat-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
}
.checkin-heat-legend {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  padding-top: 2px;
}
.checkin-heat-cell {
  width: 9px;
  height: 9px;
  border-radius: 2px;
  background: var(--c-fill-faint);
}
.checkin-heat-cell.is-2 {
  background: rgb(var(--ac-brand-400) / 0.34);
}
.checkin-heat-cell.is-3 {
  background: rgb(var(--ac-brand-400) / 0.62);
}
.checkin-heat-cell.is-4 {
  background: rgb(var(--ac-brand-400));
}
.checkin-heat-chart {
  height: 118px;
  margin-top: 2px;
}
</style>

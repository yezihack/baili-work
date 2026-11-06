<script setup lang="ts">
/**
 * TODO 清单页（扩展示例模块）。
 *
 * 左侧：新增任务（页面中部醒目输入区）+ 下方树形任务列表（支持子任务、级联勾选、
 *       人性化相对时间）。右侧：统计区，用 ECharts 呈现昨日完成、未完成按挂起天数
 *       分桶、未完成时间窗占比、近 14 天完成趋势等丰富图表。
 *
 * 数据全部走 api/todo（Wails 运行时走 Go 后端，浏览器预览走本地 mock）。
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { ElButton, ElIcon, ElInput, ElMessage, ElMessageBox } from 'element-plus'
import { Plus, Refresh, List, Checked, Loading, DataLine } from '@element-plus/icons-vue'
import EChart from '@/components/workbench/EChart.vue'
import type { EChartsCoreOption } from 'echarts/core'
import TodoNode from '@/components/todo/TodoNode.vue'
import { addTask, buildTree, deleteTask, loadStats, loadTasks, toggleTask } from '@/api/todo'
import type { TodoStats, TodoTaskNode } from '@/types/todo'

const tasks = ref<TodoTaskNode[]>([])
const stats = ref<TodoStats | null>(null)
const newTitle = ref('')
const loading = ref(false)
const error = ref('')

async function refresh(): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    const [list, st] = await Promise.all([loadTasks(), loadStats()])
    tasks.value = buildTree(list)
    stats.value = st
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
  } finally {
    loading.value = false
  }
}

async function addRoot(): Promise<void> {
  const title = newTitle.value.trim()
  if (!title) return
  try {
    await addTask(title, 0)
    newTitle.value = ''
    await refresh()
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : '新增失败')
  }
}

async function onAddSub(payload: { parentId: number; title: string }): Promise<void> {
  try {
    await addTask(payload.title, payload.parentId)
    await refresh()
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : '新增子任务失败')
  }
}

async function onToggle(id: number): Promise<void> {
  try {
    await toggleTask(id)
    await refresh()
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : '操作失败')
  }
}

async function onRemove(id: number): Promise<void> {
  try {
    await ElMessageBox.confirm('确定删除该任务及其全部子任务吗？此操作不可撤销。', '删除任务', {
      type: 'warning',
      confirmButtonText: '删除',
      cancelButtonText: '取消',
      confirmButtonClass: 'el-button--danger',
    })
  } catch {
    return
  }
  try {
    await deleteTask(id)
    await refresh()
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : '删除失败')
  }
}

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
        radius: '94%',
        center: ['50%', '60%'],
        startAngle: 210,
        endAngle: -30,
        min: 0,
        max,
        progress: { show: true, width: 12, itemStyle: { color: '#f5a524' } },
        axisLine: { lineStyle: { width: 12, color: [[1, 'rgba(255,255,255,0.08)']] } },
        axisTick: { show: false },
        splitLine: { show: false },
        axisLabel: { show: false },
        pointer: { show: false },
        anchor: { show: false },
        title: { show: true, offsetCenter: [0, '34%'], color: '#9aa6b8', fontSize: 11 },
        detail: {
          valueAnimation: true,
          offsetCenter: [0, '-4%'],
          fontSize: 30,
          fontWeight: 700,
          color: '#f5a524',
          formatter: '{value}',
        },
        data: [{ value: s.completedYesterday, name: '昨日完成' }],
      },
    ],
  }
})

const barOption = computed<EChartsCoreOption | null>(() => {
  if (!stats.value) return null
  const buckets = stats.value.unfinishedByAge
  const colors = ['#34d399', '#56a0e8', '#f5a524', '#fb923c', '#fb7185']
  return {
    backgroundColor: 'transparent',
    grid: { left: 4, right: 16, top: 30, bottom: 4, containLabel: true },
    tooltip: { trigger: 'axis', axisPointer: { type: 'shadow' } },
    title: { text: '未完成 · 按挂起天数', left: 0, top: 0, textStyle: { color: '#c2ccd9', fontSize: 12, fontWeight: 600 } },
    xAxis: {
      type: 'category',
      data: buckets.map((b) => b.label),
      axisLine: { lineStyle: { color: 'rgba(255,255,255,0.12)' } },
      axisTick: { show: false },
      axisLabel: { color: '#9aa6b8', fontSize: 11 },
    },
    yAxis: {
      type: 'value',
      splitLine: { lineStyle: { color: 'rgba(255,255,255,0.06)' } },
      axisLabel: { color: '#9aa6b8', fontSize: 11 },
    },
    series: [
      {
        type: 'bar',
        barWidth: '54%',
        data: buckets.map((b, i) => ({
          value: b.count,
          itemStyle: { borderRadius: [5, 5, 0, 0], color: colors[i % colors.length] },
        })),
        label: { show: true, position: 'top', color: '#c2ccd9', fontSize: 11 },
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
    legend: { bottom: 0, textStyle: { color: '#9aa6b8', fontSize: 11 }, icon: 'circle' },
    title: { text: '未完成 · 时间窗', left: 0, top: 0, textStyle: { color: '#c2ccd9', fontSize: 12, fontWeight: 600 } },
    series: [
      {
        type: 'pie',
        roseType: 'area',
        radius: ['26%', '72%'],
        center: ['50%', '47%'],
        itemStyle: { borderRadius: 6, borderColor: '#0c1018', borderWidth: 2 },
        label: { color: '#c2ccd9', fontSize: 11, formatter: '{b}\n{c}' },
        labelLine: { lineStyle: { color: 'rgba(255,255,255,0.2)' } },
        data: [
          { name: '3天内', value: s.unfinishedWithin3d, itemStyle: { color: '#34d399' } },
          { name: '一周内', value: s.unfinishedWithin7d, itemStyle: { color: '#56a0e8' } },
          { name: '一月内', value: s.unfinishedWithin30d, itemStyle: { color: '#f5a524' } },
          { name: '更早', value: earlier, itemStyle: { color: '#fb7185' } },
        ],
      },
    ],
  }
})

const lineOption = computed<EChartsCoreOption | null>(() => {
  if (!stats.value) return null
  const d = stats.value.dailyCompleted
  return {
    backgroundColor: 'transparent',
    grid: { left: 4, right: 12, top: 30, bottom: 4, containLabel: true },
    tooltip: { trigger: 'axis' },
    title: { text: '近 14 天 · 每日完成', left: 0, top: 0, textStyle: { color: '#c2ccd9', fontSize: 12, fontWeight: 600 } },
    xAxis: {
      type: 'category',
      data: d.map((x) => x.date),
      boundaryGap: false,
      axisLine: { lineStyle: { color: 'rgba(255,255,255,0.12)' } },
      axisTick: { show: false },
      axisLabel: { color: '#9aa6b8', fontSize: 10, interval: 1 },
    },
    yAxis: {
      type: 'value',
      splitLine: { lineStyle: { color: 'rgba(255,255,255,0.06)' } },
      axisLabel: { color: '#9aa6b8', fontSize: 11 },
    },
    series: [
      {
        type: 'line',
        smooth: true,
        symbol: 'circle',
        symbolSize: 6,
        data: d.map((x) => x.count),
        lineStyle: { width: 2.5, color: '#f5a524' },
        itemStyle: { color: '#f5a524' },
        areaStyle: {
          color: {
            type: 'linear',
            x: 0,
            y: 0,
            x2: 0,
            y2: 1,
            colorStops: [
              { offset: 0, color: 'rgba(245,165,36,0.35)' },
              { offset: 1, color: 'rgba(245,165,36,0.02)' },
            ],
          },
        },
      },
    ],
  }
})

const summary = computed(() => {
  const s = stats.value
  if (!s) return []
  return [
    { label: '总任务', value: s.total, color: '#c2ccd9', icon: List },
    { label: '已完成', value: s.done, color: '#34d399', icon: Checked },
    { label: '未完成', value: s.unfinished, color: '#fb7185', icon: Loading },
    { label: '昨日完成', value: s.completedYesterday, color: '#f5a524', icon: DataLine },
  ]
})

// 切回可见时刷新一次（内容区用 v-show 切换，组件不销毁）
let timer: number | undefined
function isVisible(): boolean {
  return document.visibilityState !== 'hidden'
}
function loop(): void {
  if (isVisible()) void refresh()
  timer = window.setTimeout(loop, 15000)
}

onMounted(() => {
  void refresh()
  timer = window.setTimeout(loop, 15000)
})
onBeforeUnmount(() => {
  if (timer) window.clearTimeout(timer)
})
</script>

<template>
  <div class="flex h-full min-h-0 flex-col">
    <!-- 顶栏 -->
    <header class="shrink-0 border-b border-white/[0.07] bg-shell-900 px-6 py-3.5">
      <div class="flex items-center justify-between gap-3">
        <div>
          <p class="wb-eyebrow">扩展示例</p>
          <h1 class="mt-0.5 font-display text-lg font-semibold text-slate-100">TODO 清单</h1>
        </div>
        <el-button size="small" :loading="loading" @click="refresh">
          <el-icon class="mr-1"><Refresh /></el-icon>
          刷新
        </el-button>
      </div>
    </header>

    <el-alert v-if="error" type="error" :closable="false" :title="error" class="m-4 mb-0" />

    <div class="flex min-h-0 flex-1 flex-col gap-4 overflow-hidden px-6 py-4 2xl:flex-row">
      <!-- 左：新增 + 任务树 -->
      <section class="flex min-h-0 flex-1 flex-col gap-4 2xl:max-w-[680px]">
        <!-- 新增区（页面中部） -->
        <div class="wb-panel relative overflow-hidden px-5 py-5">
          <div
            class="pointer-events-none absolute -right-16 -top-20 h-48 w-48 rounded-full bg-brand-500/20 blur-3xl"
          />
          <p class="wb-label mb-2">新增任务</p>
          <div class="flex items-center gap-2.5">
            <el-input
              v-model="newTitle"
              size="large"
              placeholder="想记下点什么？回车即可添加…"
              class="todo-add-input flex-1"
              @keyup.enter="addRoot"
            >
              <template #prefix>
                <el-icon class="text-slate-500"><Plus /></el-icon>
              </template>
            </el-input>
            <el-button type="primary" size="large" :disabled="!newTitle.trim()" @click="addRoot">
              添加
            </el-button>
          </div>
          <p class="mt-2 text-[11px] text-slate-500">
            回车快速添加 · 在任务上悬停可加子任务 · 勾选会级联完成其全部子任务
          </p>
        </div>

        <!-- 任务树 -->
        <div class="wb-panel flex min-h-0 flex-1 flex-col">
          <div class="flex shrink-0 items-center justify-between border-b border-white/[0.06] px-4 py-2.5">
            <h2 class="wb-section-title">任务列表</h2>
            <span class="text-[11px] text-slate-500">{{ tasks.length }} 个根任务</span>
          </div>
          <div class="min-h-0 flex-1 overflow-y-auto px-2.5 py-2">
            <div v-if="loading && tasks.length === 0" class="py-10 text-center text-sm text-slate-500">
              加载中…
            </div>
            <div v-else-if="tasks.length === 0" class="flex flex-col items-center gap-2 py-14 text-center">
              <el-icon :size="30" class="text-slate-600"><List /></el-icon>
              <p class="text-sm text-slate-400">还没有任务，先在上方添加一条吧</p>
            </div>
            <div v-else class="space-y-0.5">
              <TodoNode
                v-for="node in tasks"
                :key="node.id"
                :node="node"
                :depth="0"
                @toggle="onToggle"
                @add="onAddSub"
                @remove="onRemove"
              />
            </div>
          </div>
        </div>
      </section>

      <!-- 右：统计 -->
      <section class="flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto 2xl:overflow-visible">
        <!-- 概览卡片 -->
        <div class="grid grid-cols-2 gap-3 lg:grid-cols-4">
          <div
            v-for="card in summary"
            :key="card.label"
            class="wb-panel flex items-center gap-3 px-3.5 py-3"
          >
            <div
              class="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg"
              :style="{ background: card.color + '1f', color: card.color }"
            >
              <el-icon :size="18"><component :is="card.icon" /></el-icon>
            </div>
            <div class="min-w-0">
              <div class="font-mono text-xl font-semibold leading-none" :style="{ color: card.color }">
                {{ card.value }}
              </div>
              <div class="mt-1 text-[11px] text-slate-400">{{ card.label }}</div>
            </div>
          </div>
        </div>

        <!-- 图表网格 -->
        <div class="grid grid-cols-1 gap-3 lg:grid-cols-2">
          <div class="wb-panel flex min-h-[220px] flex-col p-3">
            <EChart v-if="gaugeOption" :option="gaugeOption" class="h-[200px] w-full" />
            <div v-else class="flex h-[200px] items-center justify-center text-sm text-slate-500">
              暂无数据
            </div>
          </div>
          <div class="wb-panel flex min-h-[220px] flex-col p-3">
            <EChart v-if="roseOption" :option="roseOption" class="h-[220px] w-full" />
            <div v-else class="flex h-[220px] items-center justify-center text-sm text-slate-500">
              暂无数据
            </div>
          </div>
          <div class="wb-panel flex min-h-[240px] flex-col p-3 lg:col-span-2">
            <EChart v-if="barOption" :option="barOption" class="h-[240px] w-full" />
            <div v-else class="flex h-[240px] items-center justify-center text-sm text-slate-500">
              暂无数据
            </div>
          </div>
          <div class="wb-panel flex min-h-[240px] flex-col p-3 lg:col-span-2">
            <EChart v-if="lineOption" :option="lineOption" class="h-[240px] w-full" />
            <div v-else class="flex h-[240px] items-center justify-center text-sm text-slate-500">
              暂无数据
            </div>
          </div>
        </div>
      </section>
    </div>
  </div>
</template>

<style scoped>
/* 新增输入框聚焦时的品牌辉光 */
.todo-add-input :deep(.el-input__wrapper) {
  background: rgba(255, 255, 255, 0.04);
  box-shadow: inset 0 0 0 1px rgba(255, 255, 255, 0.08);
  transition: box-shadow 0.2s ease;
}
.todo-add-input :deep(.el-input__wrapper.is-focus) {
  box-shadow:
    inset 0 0 0 1px rgba(245, 165, 36, 0.6),
    0 0 0 3px rgba(245, 165, 36, 0.12);
}
</style>

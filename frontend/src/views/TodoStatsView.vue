<script setup lang="ts">
/**
 * TODO · 统计页（全图表版）。
 *
 * 三组视角，全部用图表表达：
 *   1) 基础盘：6 张 KPI 卡，每张带一条进度条，讲清「有多少、完成多少、在哪个状态」；
 *   2) 结构：状态环形饼、优先级堆叠柱、截止健康度柱、挂起时长玫瑰图；
 *   3) 节奏与健康度：完成率 / 守约率 / 积压新鲜度三个仪表盘，近 14 天「新建 vs 完成」
 *      双折线、累计积压折线，以及近 12 周完成热力图。
 *
 * 口径全部由后端 todo.Service.Stats 一次算好（前端只负责画），浏览器预览时
 * 由 api/preview-todo 的同名实现镜像同一套口径。
 */
import { computed, onBeforeUnmount, onMounted, ref, type Component } from 'vue'
import { ElButton, ElIcon } from 'element-plus'
import { Box, Clock, DataLine, List, Refresh, TrendCharts, Trophy } from '@element-plus/icons-vue'
import EChart from '@/components/baili-work/EChart.vue'
import StatsPanel from '@/components/todo/StatsPanel.vue'
import { useI18n } from '@/i18n'
import { useChartColors, withAlpha } from '@/utils/chartColors'
import type { EChartsCoreOption } from 'echarts/core'
import { loadStats, subscribeTodoEvents } from '@/api/todo'
import { useCountUp } from '@/utils/animate'
import { priorityMeta } from '@/utils/todo-priority'
import type { TodoStats } from '@/types/todo'

const { t, locale } = useI18n()

function tOr(key: string, fallback: string): string {
  const res = t(key)
  return res === key ? fallback : res
}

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

const colors = useChartColors()

/** 首屏还没拿到数据时先用骨架占位，避免「暂无数据」闪一下再跳成图表 */
const showSkeleton = computed(() => !stats.value && loading.value)

// ---------------------------------------------------------------------------
// 小工具：比率与时长文案
// ---------------------------------------------------------------------------

/** 夹紧到 0~1，避免「承接率 300%」这种没意义的进度条 */
function ratio(part: number, whole: number): number {
  if (!whole || whole <= 0) return 0
  return Math.max(0, Math.min(1, part / whole))
}

function percent(part: number, whole: number): number {
  return Math.round(ratio(part, whole) * 100)
}

/** 不做夹紧的百分比：承接率可能超过 100%（在还历史账），进度条才需要夹紧 */
function rawPercent(part: number, whole: number): number {
  if (!whole || whole <= 0) return 0
  return Math.round((part / whole) * 100)
}

/** 小时数转人读文案：不足 1 小时给分钟，超过 2 天给天 */
function hoursText(hours: number): string {
  if (!hours || hours <= 0) return '—'
  if (hours < 1) return t('todoStats.unit.min', { v: Math.max(1, Math.round(hours * 60)) })
  if (hours < 48) return t('todoStats.unit.hour', { v: hours.toFixed(1) })
  return t('todoStats.unit.day', { v: (hours / 24).toFixed(1) })
}

/** 竖向渐变填充，让面积图有「从线往底淡出」的层次 */
function verticalFade(color: string, from = 0.3): Record<string, unknown> {
  return {
    type: 'linear',
    x: 0,
    y: 0,
    x2: 0,
    y2: 1,
    colorStops: [
      { offset: 0, color: withAlpha(color, from) },
      { offset: 1, color: withAlpha(color, 0.02) },
    ],
  }
}

/** 统一的坐标轴文字样式，少写几十行重复配置 */
function axisLabelStyle(): Record<string, unknown> {
  return { color: colors.value.label, fontSize: 10.5 }
}

// ---------------------------------------------------------------------------
// 基础盘：6 张带进度条的 KPI
// ---------------------------------------------------------------------------

interface KpiCard {
  key: string
  label: string
  value: number
  /** 0~1，进度条长度 */
  progress: number
  color: string
  icon: Component
  hint: string
}

/**
 * 计数滚动：只在「值真的变了」时翻滚（切页回来 / 勾完任务刷新），
 * 不做常驻自播；缓动与列表、环保持一致，避免页内出现第二套动效语言。
 */
const totalShown = useCountUp(computed(() => stats.value?.total ?? 0))
const unfinishedShown = useCountUp(computed(() => stats.value?.unfinished ?? 0))
const archivedShown = useCountUp(
  computed(() => {
    const s = stats.value
    return s ? s.dropped + s.frozen : 0
  }),
)
const weekShown = useCountUp(computed(() => stats.value?.completedLast7Days ?? 0))
const streakShown = useCountUp(computed(() => stats.value?.currentStreak ?? 0))
const yesterdayShown = useCountUp(computed(() => stats.value?.completedYesterday ?? 0))

const kpis = computed<KpiCard[]>(() => {
  const s = stats.value
  if (!s) return []
  const c = colors.value
  // 封存只含冻结 + 放弃；失败是独立状态，不计入封存 KPI
  const archived = s.dropped + s.frozen
  const allRows = s.total + archived + s.failed
  // 昨日完成对比近 14 天单日峰值，进度条才有参照系
  const peak14 = Math.max(1, ...s.dailyCompleted.map((d) => d.count))
  const takeRate = s.createdLast7Days > 0 ? rawPercent(s.completedLast7Days, s.createdLast7Days) : null
  return [
    {
      key: 'total',
      label: t('todoStats.kpi.total'),
      value: totalShown.value,
      progress: ratio(s.done, s.total),
      color: c.brand,
      icon: List,
      hint: t('todoStats.kpi.totalHint', { done: s.done, rate: percent(s.done, s.total) }),
    },
    {
      key: 'unfinished',
      label: t('todoStats.kpi.unfinished'),
      value: unfinishedShown.value,
      progress: ratio(s.unfinished, s.total),
      color: c.rose,
      icon: Clock,
      hint: t('todoStats.kpi.unfinishedHint', { running: s.running, overdue: s.overdueUnfinished }),
    },
    {
      key: 'archived',
      label: t('todoStats.kpi.archived'),
      value: archivedShown.value,
      progress: ratio(archived, allRows),
      color: c.violet,
      icon: Box,
      hint: t('todoStats.kpi.archivedHint', { dropped: s.dropped, frozen: s.frozen }),
    },
    {
      key: 'week',
      label: t('todoStats.kpi.week'),
      value: weekShown.value,
      progress: ratio(s.completedLast7Days, Math.max(s.createdLast7Days, s.completedLast7Days)),
      color: c.emerald,
      icon: TrendCharts,
      hint:
        takeRate === null
          ? t('todoStats.kpi.weekNoCreated')
          : t('todoStats.kpi.weekTakeRate', { created: s.createdLast7Days, rate: takeRate }),
    },
    {
      key: 'streak',
      label: t('todoStats.kpi.streak'),
      value: streakShown.value,
      progress: ratio(s.currentStreak, Math.max(s.bestStreak, 1)),
      color: c.amber,
      icon: Trophy,
      hint: t('todoStats.kpi.streakHint', { best: s.bestStreak, active: s.activeDays30 }),
    },
    {
      key: 'yesterday',
      label: t('todoStats.kpi.yesterday'),
      value: yesterdayShown.value,
      progress: ratio(s.completedYesterday, peak14),
      color: c.sky,
      icon: DataLine,
      hint: t('todoStats.kpi.yesterdayHint', { created: s.createdYesterday, peak: peak14 }),
    },
  ]
})

// ---------------------------------------------------------------------------
// 仪表盘：三个比率
// ---------------------------------------------------------------------------

function buildGauge(value: number, name: string, color: string): EChartsCoreOption {
  const c = colors.value
  return {
    backgroundColor: 'transparent',
    series: [
      {
        type: 'gauge',
        radius: '94%',
        center: ['50%', '62%'],
        startAngle: 205,
        endAngle: -25,
        min: 0,
        max: 100,
        progress: { show: true, width: 11, roundCap: true, itemStyle: { color } },
        axisLine: { lineStyle: { width: 11, color: [[1, c.split]] } },
        axisTick: { show: false },
        splitLine: { show: false },
        axisLabel: { show: false },
        pointer: { show: false },
        anchor: { show: false },
        title: { offsetCenter: [0, '48%'], color: c.label, fontSize: 11 },
        detail: {
          valueAnimation: true,
          offsetCenter: [0, '4%'],
          fontSize: 24,
          fontWeight: 700,
          color,
          formatter: (v: number) => `${Math.round(v)}%`,
        },
        data: [{ value, name }],
      },
    ],
  }
}

const completionGauge = computed<EChartsCoreOption | null>(() => {
  const s = stats.value
  if (!s) return null
  return buildGauge(percent(s.done, s.total), t('todoStats.gauge.completion'), colors.value.brand)
})

const onTimeGauge = computed<EChartsCoreOption | null>(() => {
  const s = stats.value
  if (!s || s.dueDone === 0) return null
  return buildGauge(Math.round(s.onTimeRate * 100), t('todoStats.gauge.onTime'), colors.value.emerald)
})

const freshGauge = computed<EChartsCoreOption | null>(() => {
  const s = stats.value
  if (!s || s.unfinished === 0) return null
  return buildGauge(percent(s.unfinishedWithin30d, s.unfinished), t('todoStats.gauge.freshLabel'), colors.value.sky)
})

// ---------------------------------------------------------------------------
// 节奏：新建 vs 完成、累计积压
// ---------------------------------------------------------------------------

const trendOption = computed<EChartsCoreOption | null>(() => {
  const s = stats.value
  if (!s) return null
  const c = colors.value
  const dates = s.dailyCompleted.map((d) => d.date)
  const doneData = s.dailyCompleted.map((d) => d.count)
  const createdData = s.dailyCreated.map((d) => d.count)
  const doneName = t('todoStats.trend.done')
  const createdName = t('todoStats.trend.created')

  return {
    backgroundColor: 'transparent',
    grid: { left: 4, right: 14, top: 34, bottom: 2, containLabel: true },
    tooltip: {
      ...c.tooltip,
      trigger: 'axis',
      axisPointer: { type: 'line', lineStyle: { color: c.splitStrong, width: 1 } },
    },
    legend: {
      top: 2,
      right: 4,
      icon: 'circle',
      itemWidth: 8,
      itemHeight: 8,
      itemGap: 12,
      textStyle: { color: c.label, fontSize: 10.5 },
      data: [doneName, createdName],
    },
    xAxis: {
      type: 'category',
      data: dates,
      boundaryGap: false,
      axisLine: { lineStyle: { color: c.axis } },
      axisTick: { show: false },
      axisLabel: axisLabelStyle(),
    },
    yAxis: {
      type: 'value',
      // 计数是整数，别让 ECharts 拉出 1.5 / 2.5 这种刻度
      minInterval: 1,
      splitLine: { lineStyle: { color: c.split } },
      axisLabel: axisLabelStyle(),
    },
    series: [
      {
        name: doneName,
        type: 'line',
        smooth: true,
        symbol: 'circle',
        symbolSize: 6,
        data: doneData,
        lineStyle: { width: 2.4, color: c.brand },
        itemStyle: { color: c.brand },
        areaStyle: { color: verticalFade(c.brand, 0.32) },
      },
      {
        name: createdName,
        type: 'line',
        smooth: true,
        symbol: 'circle',
        symbolSize: 5,
        data: createdData,
        lineStyle: { width: 2, color: c.sky, type: 'dashed' },
        itemStyle: { color: c.sky },
      },
    ],
  }
})

const backlogOption = computed<EChartsCoreOption | null>(() => {
  const s = stats.value
  if (!s) return null
  const c = colors.value
  const dates = s.dailyCompleted.map((d) => d.date)
  let acc = 0
  const data = s.dailyCompleted.map((d, i) => {
    acc += (s.dailyCreated[i]?.count ?? 0) - d.count
    return acc
  })
  const end = data.length ? (data[data.length - 1] as number) : 0
  // 积压在涨用玫红，在还账用翠绿：颜色本身就是结论
  const tone = end > 0 ? c.rose : c.emerald

  return {
    backgroundColor: 'transparent',
    grid: { left: 4, right: 14, top: 16, bottom: 2, containLabel: true },
    tooltip: {
      ...c.tooltip,
      trigger: 'axis',
      axisPointer: { type: 'line', lineStyle: { color: c.splitStrong, width: 1 } },
      formatter: (params: any) => {
        const list = Array.isArray(params) ? params : [params]
        const p = list[0]
        const net = (s.dailyCreated[p.dataIndex]?.count ?? 0) - (s.dailyCompleted[p.dataIndex]?.count ?? 0)
        const netStr = `${net > 0 ? '+' : ''}${net}`
        const accStr = `${p.value > 0 ? '+' : ''}${p.value}`
        return t('todoStats.backlog.tooltip', { date: p.axisValue, net: netStr, acc: accStr })
      },
    },
    xAxis: {
      type: 'category',
      data: dates,
      boundaryGap: false,
      axisLine: { lineStyle: { color: c.axis } },
      axisTick: { show: false },
      axisLabel: axisLabelStyle(),
    },
    yAxis: {
      type: 'value',
      minInterval: 1,
      splitLine: { lineStyle: { color: c.split } },
      axisLabel: axisLabelStyle(),
    },
    series: [
      {
        type: 'line',
        smooth: true,
        symbol: 'circle',
        symbolSize: 6,
        data,
        lineStyle: { width: 2.4, color: tone },
        itemStyle: { color: tone },
        areaStyle: { color: verticalFade(tone, 0.26) },
        markLine: {
          silent: true,
          symbol: 'none',
          label: { show: false },
          lineStyle: { color: c.splitStrong, type: 'dashed', width: 1 },
          data: [{ yAxis: 0 }],
        },
        markPoint: {
          symbol: 'circle',
          symbolSize: 24,
          itemStyle: { color: tone },
          label: {
            show: true,
            formatter: (p: any) => `${p.value > 0 ? '+' : ''}${p.value}`,
            color: c.surface,
            fontSize: 10,
            fontWeight: 600,
          },
          data: data.length ? [{ coord: [dates[data.length - 1], end], value: end }] : [],
        },
      },
    ],
  }
})

// ---------------------------------------------------------------------------
// 结构：状态环形饼、优先级堆叠柱、截止健康度、挂起时长
// ---------------------------------------------------------------------------

const statusPieOption = computed<EChartsCoreOption | null>(() => {
  const s = stats.value
  if (!s) return null
  const c = colors.value
  const rows = [
    { name: t('todoStats.status.done'), value: s.done, color: c.emerald },
    // 「进行中」是未完成的子集，拆出来单列，饼图各块才互斥
    { name: t('todoStats.status.running'), value: s.running, color: c.brand },
    { name: t('todoStats.status.todo'), value: Math.max(0, s.unfinished - s.running), color: c.sky },
    { name: t('todoStats.status.dropped'), value: s.dropped, color: c.rose },
    { name: t('todoStats.status.frozen'), value: s.frozen, color: c.violet },
    { name: t('todoStats.status.failed'), value: s.failed, color: c.orange },
  ].filter((r) => r.value > 0)
  const all = s.total + s.dropped + s.frozen + s.failed

  return {
    backgroundColor: 'transparent',
    tooltip: { ...c.tooltip, trigger: 'item', formatter: t('todoStats.pieTooltip') },
    legend: {
      bottom: 0,
      icon: 'circle',
      itemWidth: 8,
      itemHeight: 8,
      itemGap: 10,
      textStyle: { color: c.label, fontSize: 10.5 },
    },
    title: {
      text: String(all),
      subtext: t('todoStats.status.allTasks'),
      left: '50%',
      top: '30%',
      textAlign: 'center',
      textStyle: { color: c.strong, fontSize: 21, fontWeight: 700 },
      subtextStyle: { color: c.label, fontSize: 10.5 },
    },
    series: [
      {
        type: 'pie',
        radius: ['50%', '72%'],
        center: ['50%', '40%'],
        itemStyle: { borderRadius: 5, borderColor: c.surface, borderWidth: 2 },
        label: { show: false },
        labelLine: { show: false },
        emphasis: { scaleSize: 4 },
        data: rows.map((r) => ({ name: r.name, value: r.value, itemStyle: { color: r.color } })),
      },
    ],
  }
})

const priorityBarOption = computed<EChartsCoreOption | null>(() => {
  const s = stats.value
  if (!s) return null
  const c = colors.value
  // 1 次要 / 2 一般 / 3 重要：y 轴自下而上，重要排最上
  const rows = s.byPriority.toSorted((a, b) => a.priority - b.priority)
  const doneLabel = t('todoStats.status.done')
  const todoLabel = t('todoStats.status.todo')
  return {
    backgroundColor: 'transparent',
    grid: { left: 4, right: 30, top: 30, bottom: 2, containLabel: true },
    tooltip: {
      ...c.tooltip,
      trigger: 'axis',
      axisPointer: { type: 'shadow', shadowStyle: { color: c.axisShadow } },
    },
    legend: {
      top: 2,
      right: 4,
      icon: 'circle',
      itemWidth: 8,
      itemHeight: 8,
      itemGap: 12,
      textStyle: { color: c.label, fontSize: 10.5 },
      data: [doneLabel, todoLabel],
    },
    xAxis: {
      type: 'value',
      minInterval: 1,
      splitLine: { lineStyle: { color: c.split } },
      axisLabel: axisLabelStyle(),
    },
    yAxis: {
      type: 'category',
      data: rows.map((r) =>
        r.priority >= 1 && r.priority <= 3 ? priorityMeta(r.priority).label : `P${r.priority}`,
      ),
      axisLine: { lineStyle: { color: c.axis } },
      axisTick: { show: false },
      axisLabel: { ...axisLabelStyle(), fontSize: 11 },
    },
    series: [
      {
        name: doneLabel,
        type: 'bar',
        stack: 'p',
        barWidth: 16,
        itemStyle: { color: c.emerald, borderRadius: [4, 0, 0, 4] },
        label: {
          show: true,
          position: 'inside',
          color: c.surface,
          fontSize: 10,
          formatter: (p: any) => (p.value ? String(p.value) : ''),
        },
        data: rows.map((r) => r.done),
      },
      {
        name: todoLabel,
        type: 'bar',
        stack: 'p',
        barWidth: 16,
        itemStyle: { color: c.brand, borderRadius: [0, 4, 4, 0] },
        label: {
          show: true,
          position: 'inside',
          color: c.surface,
          fontSize: 10,
          formatter: (p: any) => (p.value ? String(p.value) : ''),
        },
        data: rows.map((r) => r.todo),
      },
    ],
  }
})

const dueBarOption = computed<EChartsCoreOption | null>(() => {
  const s = stats.value
  if (!s) return null
  const c = colors.value
  const palette: Record<string, string> = {
    overdue: c.rose,
    today: c.orange,
    d3: c.amber,
    d7: c.sky,
    later: c.emerald,
    none: c.other,
  }
  return {
    backgroundColor: 'transparent',
    grid: { left: 4, right: 12, top: 22, bottom: 2, containLabel: true },
    tooltip: {
      ...c.tooltip,
      trigger: 'axis',
      axisPointer: { type: 'shadow', shadowStyle: { color: c.axisShadow } },
      formatter: (params: any) => {
        const p = Array.isArray(params) ? params[0] : params
        const whole = s.unfinished || 1
        return t('todoStats.due.tooltip', {
          label: p.axisValue,
          count: p.value,
          pct: Math.round((p.value / whole) * 100),
        })
      },
    },
    xAxis: {
      type: 'category',
      data: s.dueHealth.map((b) => tOr(`todoStats.dueKey.${b.key}`, b.label)),
      axisLine: { lineStyle: { color: c.axis } },
      axisTick: { show: false },
      axisLabel: axisLabelStyle(),
    },
    yAxis: {
      type: 'value',
      minInterval: 1,
      splitLine: { lineStyle: { color: c.split } },
      axisLabel: axisLabelStyle(),
    },
    series: [
      {
        type: 'bar',
        barWidth: '44%',
        data: s.dueHealth.map((b) => ({
          value: b.count,
          itemStyle: { color: palette[b.key] ?? c.other, borderRadius: [5, 5, 0, 0] },
        })),
        label: {
          show: true,
          position: 'top',
          color: c.textSecondary,
          fontSize: 10.5,
          formatter: (p: any) => (p.value ? String(p.value) : ''),
        },
      },
    ],
  }
})

const ageRoseOption = computed<EChartsCoreOption | null>(() => {
  const s = stats.value
  if (!s) return null
  const c = colors.value
  // 四个时间窗做成互斥区间（原口径是累计，饼图会重复计面积）
  const rows = [
    { name: t('todoStats.age.d3'), value: s.unfinishedWithin3d, color: c.emerald },
    { name: t('todoStats.age.d4_7'), value: Math.max(0, s.unfinishedWithin7d - s.unfinishedWithin3d), color: c.sky },
    { name: t('todoStats.age.d8_30'), value: Math.max(0, s.unfinishedWithin30d - s.unfinishedWithin7d), color: c.brand },
    { name: t('todoStats.age.gt30'), value: Math.max(0, s.unfinished - s.unfinishedWithin30d), color: c.rose },
  ].filter((r) => r.value > 0)

  return {
    backgroundColor: 'transparent',
    tooltip: { ...c.tooltip, trigger: 'item', formatter: t('todoStats.pieTooltip') },
    legend: {
      bottom: 0,
      icon: 'circle',
      itemWidth: 8,
      itemHeight: 8,
      itemGap: 10,
      textStyle: { color: c.label, fontSize: 10.5 },
    },
    series: [
      {
        type: 'pie',
        roseType: 'area',
        radius: ['24%', '70%'],
        center: ['50%', '42%'],
        itemStyle: { borderRadius: 6, borderColor: c.surface, borderWidth: 2 },
        label: { color: c.textSecondary, fontSize: 10.5, formatter: '{b}\n{c}' },
        labelLine: { lineStyle: { color: c.splitStrong }, length: 6, length2: 6 },
        data: rows.map((r) => ({ name: r.name, value: r.value, itemStyle: { color: r.color } })),
      },
    ],
  }
})

// ---------------------------------------------------------------------------
// 热力图：近 12 周完成密度
// ---------------------------------------------------------------------------

const heatOption = computed<EChartsCoreOption | null>(() => {
  const s = stats.value
  if (!s || s.heatmap.length === 0) return null
  const c = colors.value
  const loc = locale.value
  return {
    backgroundColor: 'transparent',
    tooltip: {
      ...c.tooltip,
      formatter: (p: any) => t('todoStats.heat.tooltip', { date: p.value[0], count: p.value[1] }),
    },
    visualMap: {
      type: 'piecewise',
      // 不画图例：面板标题已说明颜色含义，图例会把一年的格子挤扁
      show: false,
      pieces: [
        { min: 4, label: '4+', color: c.brand },
        { min: 2, max: 3, label: '2–3', color: withAlpha(c.brand, 0.62) },
        { min: 1, max: 1, label: '1', color: withAlpha(c.brand, 0.34) },
        { min: 0, max: 0, label: '0', color: c.idleSoft },
      ],
    },
    calendar: {
      range: [s.heatStart, s.heatEnd],
      left: 34,
      right: 10,
      top: 26,
      bottom: 26,
      cellSize: ['auto', 14],
      orient: 'horizontal',
      dayLabel: {
        firstDay: 1,
        nameMap: loc === 'en' ? 'en' : loc === 'ja' ? ['日', '月', '火', '水', '木', '金', '土'] : 'cn',
        color: c.label,
        fontSize: 10,
      },
      monthLabel: {
        nameMap:
          loc === 'en'
            ? 'en'
            : loc === 'ja'
              ? ['1月', '2月', '3月', '4月', '5月', '6月', '7月', '8月', '9月', '10月', '11月', '12月']
              : 'cn',
        color: c.label,
        fontSize: 10,
      },
      yearLabel: { show: false },
      itemStyle: { color: 'transparent', borderColor: c.grid, borderWidth: 1 },
      splitLine: { show: false },
    },
    series: [
      {
        type: 'heatmap',
        coordinateSystem: 'calendar',
        data: s.heatmap.map((cell) => [cell.date, cell.count]),
      },
    ],
  }
})

// ---------------------------------------------------------------------------
// 空态判定（比「有没有 stats」更细：有数据但这张图没有样本）
// ---------------------------------------------------------------------------

const trendEmpty = computed(() => {
  const s = stats.value
  return !!s && s.dailyCompleted.every((d) => d.count === 0) && s.dailyCreated.every((d) => d.count === 0)
})
const statusEmpty = computed(() => {
  const s = stats.value
  return !!s && s.total + s.dropped + s.frozen + s.failed === 0
})
const priorityEmpty = computed(() => {
  const s = stats.value
  return !!s && s.byPriority.every((b) => b.total === 0)
})

/** 平均周转与单日峰值放在节奏面板的说明里，不单独占一张图 */
const cycleHint = computed(() => {
  const s = stats.value
  if (!s) return ''
  const avg = hoursText(s.avgCycleHours)
  const median = hoursText(s.medianCycleHours)
  const peak = Math.max(0, ...s.dailyCompleted.map((d) => d.count))
  const peakAt = peak > 0 ? (s.dailyCompleted.find((d) => d.count === peak)?.date ?? '') : ''
  return t('todoStats.trend.cycleHint', {
    avg,
    median,
    peak,
    peakAt: peakAt ? t('todoStats.trend.peakAt', { date: peakAt }) : '',
  })
})

// 事件驱动刷新：后端任何 TODO 写操作都会广播 todo:updated，不再轮询。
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
        <div class="min-w-0">
          <p class="wb-eyebrow">TODO</p>
          <h1 class="mt-0.5 font-display text-lg font-semibold text-c-strong">{{ t('todoStats.title') }}</h1>
          <p class="mt-0.5 truncate text-[11px] text-c-placeholder">
            {{ t('todoStats.subtitle') }}
          </p>
        </div>
        <el-button size="small" :loading="loading" @click="refresh">
          <el-icon class="mr-1"><Refresh /></el-icon>
          {{ t('common.refresh') }}
        </el-button>
      </div>
    </header>

    <el-alert v-if="error" type="error" :closable="false" :title="error" class="m-4 mb-0" />

    <div class="min-h-0 flex-1 overflow-y-auto px-6 py-4">
      <div class="mx-auto flex w-full max-w-[1440px] flex-col gap-4">
        <!-- 一、基础盘：6 张带进度条的 KPI -->
        <div class="grid grid-cols-2 gap-3 md:grid-cols-3 xl:grid-cols-6">
          <template v-if="showSkeleton">
            <div
              v-for="i in 6"
              :key="`sk-${i}`"
              class="wb-panel h-[104px] animate-pulse bg-c-fill-faint"
            />
          </template>
          <template v-else>
            <div
              v-for="(card, i) in kpis"
              :key="card.key"
              class="stat-card wb-panel relative overflow-hidden px-3.5 py-3"
              :style="{ '--i': i }"
            >
              <span class="stat-card__rule" :style="{ background: card.color }" />
              <div class="flex items-center gap-2">
                <span
                  class="flex h-6 w-6 shrink-0 items-center justify-center rounded-md"
                  :style="{ background: card.color + '1f', color: card.color }"
                >
                  <el-icon :size="13"><component :is="card.icon" /></el-icon>
                </span>
                <span class="truncate text-[11px] text-c-muted">{{ card.label }}</span>
              </div>
              <div class="mt-2 flex items-baseline gap-1">
                <span
                  class="font-mono text-[22px] font-semibold leading-none tabular-nums"
                  :style="{ color: card.color }"
                >
                  {{ card.value }}
                </span>
              </div>
              <!-- 进度条：把「占比」这种最基础的关系画出来，而不是只给个数字 -->
              <div class="mt-2 h-1 w-full overflow-hidden rounded-full bg-c-fill-faint">
                <span
                  class="block h-full rounded-full"
                  :style="{ width: `${(card.progress * 100).toFixed(1)}%`, background: card.color }"
                />
              </div>
              <p class="mt-1.5 truncate text-[10px] text-c-placeholder" :title="card.hint">
                {{ card.hint }}
              </p>
            </div>
          </template>
        </div>

        <!-- 二、三个比率仪表盘 -->
        <div class="grid grid-cols-1 gap-4 md:grid-cols-3">
          <StatsPanel
            :title="t('todoStats.gauge.completion')"
            :hint="t('todoStats.gauge.completionHint')"
            :dot="colors.brand"
            :index="0"
            :skeleton="showSkeleton"
            :empty="!stats"
            min-height="196px"
          >
            <EChart v-if="completionGauge" :option="completionGauge" />
          </StatsPanel>

          <StatsPanel
            :title="t('todoStats.gauge.onTime')"
            :hint="t('todoStats.gauge.onTimeHint')"
            :dot="colors.emerald"
            :index="1"
            :skeleton="showSkeleton"
            :empty="!stats || stats.dueDone === 0"
            min-height="196px"
          >
            <EChart v-if="onTimeGauge" :option="onTimeGauge" />
          </StatsPanel>

          <StatsPanel
            :title="t('todoStats.gauge.freshTitle')"
            :hint="t('todoStats.gauge.freshHint')"
            :dot="colors.sky"
            :index="2"
            :skeleton="showSkeleton"
            :empty="!stats || stats.unfinished === 0"
            min-height="196px"
          >
            <EChart v-if="freshGauge" :option="freshGauge" />
          </StatsPanel>
        </div>

        <!-- 三、节奏：新建 vs 完成 + 累计积压 -->
        <div class="grid grid-cols-1 gap-4 xl:grid-cols-2">
          <StatsPanel
            :title="t('todoStats.trend.title')"
            :hint="cycleHint"
            :dot="colors.brand"
            :index="3"
            :skeleton="showSkeleton"
            :empty="trendEmpty"
            min-height="300px"
          >
            <EChart v-if="trendOption" :option="trendOption" />
          </StatsPanel>

          <StatsPanel
            :title="t('todoStats.backlog.title')"
            :hint="t('todoStats.backlog.hint')"
            :dot="colors.rose"
            :index="4"
            :skeleton="showSkeleton"
            :empty="trendEmpty"
            min-height="300px"
          >
            <EChart v-if="backlogOption" :option="backlogOption" />
          </StatsPanel>
        </div>

        <!-- 四、结构：状态构成 + 优先级分布 -->
        <div class="grid grid-cols-1 gap-4 xl:grid-cols-2">
          <StatsPanel
            :title="t('todoStats.status.title')"
            :hint="t('todoStats.status.hint')"
            :dot="colors.emerald"
            :index="5"
            :skeleton="showSkeleton"
            :empty="statusEmpty"
            min-height="320px"
          >
            <EChart v-if="statusPieOption" :option="statusPieOption" />
          </StatsPanel>

          <StatsPanel
            :title="t('todoStats.priority.title')"
            :hint="t('todoStats.priority.hint')"
            :dot="colors.violet"
            :index="6"
            :skeleton="showSkeleton"
            :empty="priorityEmpty"
            min-height="320px"
          >
            <EChart v-if="priorityBarOption" :option="priorityBarOption" />
          </StatsPanel>
        </div>

        <!-- 五、健康度：截止距离 + 挂起时长 -->
        <div class="grid grid-cols-1 gap-4 xl:grid-cols-2">
          <StatsPanel
            :title="t('todoStats.due.title', { count: stats?.overdueUnfinished ?? 0 })"
            :hint="t('todoStats.due.hint')"
            :dot="colors.orange"
            :index="7"
            :skeleton="showSkeleton"
            :empty="!stats || stats.unfinished === 0"
            min-height="290px"
          >
            <EChart v-if="dueBarOption" :option="dueBarOption" />
          </StatsPanel>

          <StatsPanel
            :title="t('todoStats.age.title', { days: stats ? stats.avgAgeDays.toFixed(1) : 0 })"
            :hint="t('todoStats.age.hint')"
            :dot="colors.rose"
            :index="8"
            :skeleton="showSkeleton"
            :empty="!stats || stats.unfinished === 0"
            min-height="290px"
          >
            <EChart v-if="ageRoseOption" :option="ageRoseOption" />
          </StatsPanel>
        </div>

        <!-- 六、热力：近 12 周完成密度。外面套一层 grid：
             直接作为 flex-col 的子项时高度是 auto，内部 flex-1 会塌成 0，图表拿不到尺寸 -->
        <div class="grid grid-cols-1 gap-4">
          <StatsPanel
            :title="t('todoStats.heat.title')"
            :hint="t('todoStats.heat.hint')"
            :dot="colors.brand"
            :index="9"
            :skeleton="showSkeleton"
            :empty="!stats || !stats.heatmap.length"
            min-height="266px"
          >
            <EChart v-if="heatOption" :option="heatOption" />
          </StatsPanel>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
/* 入场：卡片错峰 40ms，只播一次（backwards 填充，播完不占用 transform，
   否则会盖掉悬停的位移） */
.stat-card {
  animation: stat-in 240ms cubic-bezier(0.16, 1, 0.3, 1) backwards;
  animation-delay: calc(var(--i, 0) * 40ms);
  transition:
    transform 180ms cubic-bezier(0.16, 1, 0.3, 1),
    border-color 180ms cubic-bezier(0.16, 1, 0.3, 1);
}
.stat-card:hover {
  transform: translateY(-1px);
  border-color: var(--c-border);
}

/* 顶部 1px 主题线：默认只露 35%，悬停拉满 —— 用 scaleX 不动布局 */
.stat-card__rule {
  position: absolute;
  left: 12px;
  right: 12px;
  top: 0;
  height: 1px;
  opacity: 0.5;
  transform: scaleX(0.35);
  transform-origin: left center;
  transition:
    transform 220ms cubic-bezier(0.16, 1, 0.3, 1),
    opacity 220ms cubic-bezier(0.16, 1, 0.3, 1);
}
.stat-card:hover .stat-card__rule {
  opacity: 1;
  transform: scaleX(1);
}

@keyframes stat-in {
  from {
    opacity: 0;
    transform: translateY(5px);
  }
}

@media (prefers-reduced-motion: reduce) {
  .stat-card {
    animation: none;
  }
  .stat-card:hover {
    transform: none;
  }
}
</style>

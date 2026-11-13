<script setup lang="ts">
/**
 * 榜单历史日历。
 *
 * 没有直接用 Element Plus 的 el-calendar：需求要求「只有有快照的日期可选」，
 * 并且要按当天条目数做颜色深浅区分，自己画 7 列网格更直接，
 * 也与项目里 GpuChart.vue 等手写组件风格一致。
 */
import { computed, ref, watch } from 'vue'
import type { TrendCalendarDay } from '@/types/trendshift'

const props = defineProps<{
  /** 有快照的日期列表（升序） */
  days: TrendCalendarDay[]
  /** 当前正在查看的日期（YYYY-MM-DD），用于高亮选中态 */
  viewingDate: string
  /** 该榜最新一天 */
  latestDate?: string
}>()

const emit = defineEmits<{ select: [date: string] }>()

const weekLabels = ['一', '二', '三', '四', '五', '六', '日']

function pad(n: number): string {
  return n < 10 ? `0${n}` : String(n)
}

function dateKey(y: number, m: number, d: number): string {
  return `${y}-${pad(m)}-${pad(d)}`
}

function todayKey(): string {
  const t = new Date()
  return dateKey(t.getFullYear(), t.getMonth() + 1, t.getDate())
}

function parseMonth(s: string): { y: number; m: number } | null {
  const hit = /^(\d{4})-(\d{2})/.exec(s)
  if (!hit) return null
  const y = Number(hit[1])
  const m = Number(hit[2])
  if (m < 1 || m > 12) return null
  return { y, m }
}

const now = new Date()
const view = ref(
  parseMonth(props.viewingDate || props.latestDate || todayKey()) ?? {
    y: now.getFullYear(),
    m: now.getMonth() + 1,
  },
)

// 切换榜单 / 点选日期后，把月份定位到当前查看日期所在月
watch(
  () => props.viewingDate,
  (v) => {
    if (!v) return
    const p = parseMonth(v)
    if (p) view.value = p
  },
)

const dayMap = computed(() => {
  const m = new Map<string, number>()
  for (const d of props.days) m.set(d.date, d.count)
  return m
})

const maxCount = computed(() => {
  let max = 0
  for (const d of props.days) {
    if (d.count > max) max = d.count
  }
  return max
})

interface Cell {
  key: string
  blank: boolean
  date: string
  day: number
  count: number
  hasData: boolean
  /** 1~3：按当天条数分档，决定颜色深浅 */
  level: number
  isToday: boolean
  isLatest: boolean
  isSelected: boolean
}

function emptyCell(key: string): Cell {
  return {
    key, blank: true, date: '', day: 0, count: 0,
    hasData: false, level: 0,
    isToday: false, isLatest: false, isSelected: false,
  }
}

const cells = computed<Cell[]>(() => {
  const { y, m } = view.value
  const offset = (new Date(y, m - 1, 1).getDay() + 6) % 7 // 周一为第一列
  const daysInMonth = new Date(y, m, 0).getDate()
  const total = Math.ceil((offset + daysInMonth) / 7) * 7
  const today = todayKey()
  const out: Cell[] = []
  for (let i = 0; i < total; i += 1) {
    const dayNum = i - offset + 1
    if (dayNum < 1 || dayNum > daysInMonth) {
      out.push(emptyCell(`blank-${i}`))
      continue
    }
    const date = dateKey(y, m, dayNum)
    const count = dayMap.value.get(date) ?? 0
    const ratio = maxCount.value > 0 ? count / maxCount.value : 0
    const level = count === 0 ? 0 : ratio > 0.75 ? 3 : ratio > 0.4 ? 2 : 1
    out.push({
      key: date, blank: false, date, day: dayNum, count,
      hasData: count > 0, level,
      isToday: date === today,
      isLatest: date === props.latestDate,
      isSelected: date === props.viewingDate,
    })
  }
  return out
})

const monthLabel = computed(() => `${view.value.y} 年 ${view.value.m} 月`)
const monthCount = computed(
  () => props.days.filter((d) => {
    const p = parseMonth(d.date)
    return p?.y === view.value.y && p?.m === view.value.m
  }).length,
)

function shiftMonth(delta: number): void {
  let { y, m } = view.value
  m += delta
  if (m < 1) {
    m = 12
    y -= 1
  }
  if (m > 12) {
    m = 1
    y += 1
  }
  view.value = { y, m }
}

function goLatestMonth(): void {
  const last = props.days.length ? props.days[props.days.length - 1].date : ''
  const p = parseMonth(props.latestDate || last || todayKey())
  if (p) view.value = p
}

/** 有榜单的日期用品牌琥珀色分级，无数据的日期用暗灰且不可点击 */
function cellClass(c: Cell): string {
  if (c.blank) return 'border-transparent'
  if (!c.hasData) return 'border-c-border-soft bg-c-fill-faint text-c-placeholder cursor-not-allowed'
  if (c.level === 3) {
    return 'bg-brand-500/40 border-brand-400/60 text-brand-50 cursor-pointer hover:bg-brand-500/50'
  }
  if (c.level === 2) {
    return 'bg-brand-500/20 border-brand-500/50 text-brand-100 cursor-pointer hover:bg-brand-500/40'
  }
  return 'bg-brand-500/10 border-brand-500/30 text-brand-200 cursor-pointer hover:bg-brand-500/30'
}

function onPick(c: Cell): void {
  if (!c.hasData) return
  emit('select', c.date)
}
</script>

<template>
  <div>
    <!-- 月份导航 -->
    <div class="flex flex-wrap items-center justify-between gap-2">
      <div class="flex items-center gap-1">
        <el-button size="small" text aria-label="上个月" @click="shiftMonth(-1)">
          <el-icon><ArrowLeft /></el-icon>
        </el-button>
        <span class="min-w-[112px] text-center text-sm font-semibold text-c-text">
          {{ monthLabel }}
        </span>
        <el-button size="small" text aria-label="下个月" @click="shiftMonth(1)">
          <el-icon><ArrowRight /></el-icon>
        </el-button>
      </div>
      <div class="flex items-center gap-2">
        <span class="text-[11px] text-c-placeholder">
          共 {{ days.length }} 天有榜单 · 本月 {{ monthCount }} 天
        </span>
        <el-button size="small" text type="primary" @click="goLatestMonth">回到最新月</el-button>
      </div>
    </div>

    <!-- 星期表头 -->
    <div class="mt-3 grid grid-cols-7 gap-1.5">
      <div
        v-for="w in weekLabels"
        :key="w"
        class="py-1 text-center text-[11px] font-medium text-c-placeholder"
      >
        {{ w }}
      </div>
    </div>

    <!-- 日期网格 -->
    <div class="grid grid-cols-7 gap-1.5">
      <button
        v-for="c in cells"
        :key="c.key"
        type="button"
        class="relative flex h-11 items-center justify-center rounded-md border text-[13px] font-medium transition-colors"
        :class="[
          cellClass(c),
          c.isSelected ? 'ring-2 ring-brand-300 border-brand-300' : '',
          c.isToday && !c.isSelected ? 'outline outline-1 outline-dashed outline-c-muted' : '',
        ]"
        :disabled="c.blank || !c.hasData"
        :title="c.blank ? '' : c.hasData ? `${c.date} · ${c.count} 条榜单（点击查看）` : `${c.date} · 无榜单`"
        @click="onPick(c)"
      >
        <template v-if="!c.blank">
          <span>{{ c.day }}</span>
          <span v-if="c.hasData" class="absolute bottom-1 h-1 w-1 rounded-full bg-brand-200/80" />
          <span v-if="c.isLatest" class="absolute right-1 top-1 h-1.5 w-1.5 rounded-full bg-amber-400" />
        </template>
      </button>
    </div>

    <!-- 图例 -->
    <div class="mt-3 flex flex-wrap items-center gap-x-4 gap-y-1.5 text-[11px] text-c-placeholder">
      <span class="flex items-center gap-1.5">
        <i class="h-3 w-3 rounded border border-brand-500/50 bg-brand-500/30" />
        有榜单（颜色越深，当天条目越多）
      </span>
      <span class="flex items-center gap-1.5">
        <i class="h-3 w-3 rounded border border-c-border bg-c-fill-faint" />
        无数据，不可选
      </span>
      <span class="flex items-center gap-1.5">
        <i class="h-2 w-2 rounded-full bg-amber-400" />
        最新一天
      </span>
      <span class="flex items-center gap-1.5">
        <i class="h-3 w-3 rounded ring-2 ring-brand-300" />
        当前查看
      </span>
    </div>

    <p v-if="days.length <= 1" class="mt-3 text-[11px] leading-relaxed text-amber-300/80">
      当前只有 1 天快照。历史榜单需要启用 DuckDB 并连续采集多天，日历上才会出现更多可选日期。
    </p>
  </div>
</template>

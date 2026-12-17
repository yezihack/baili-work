<script setup lang="ts">
/**
 * 榜单历史日历。
 *
 * 没有直接用 Element Plus 的 el-calendar：需求要求「只有有快照的日期可选」，
 * 并且要按当天条目数做颜色深浅区分，自己画 7 列网格更直接，
 * 也与项目里 GpuChart.vue 等手写组件风格一致。
 */
import { computed, ref, watch } from 'vue'
import { useI18n } from '@/i18n'
import type { TrendCalendarDay } from '@/types/trendshift'

const { t, dateLocale } = useI18n()

const props = defineProps<{
  /** 有快照的日期列表（升序） */
  days: TrendCalendarDay[]
  /** 当前正在查看的日期（YYYY-MM-DD），用于高亮选中态 */
  viewingDate: string
  /** 该榜最新一天 */
  latestDate?: string
}>()

const emit = defineEmits<{ select: [date: string] }>()

const weekLabels = computed(() => [
  t('trend.cal.wd.mon'),
  t('trend.cal.wd.tue'),
  t('trend.cal.wd.wed'),
  t('trend.cal.wd.thu'),
  t('trend.cal.wd.fri'),
  t('trend.cal.wd.sat'),
  t('trend.cal.wd.sun'),
])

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

const monthLabel = computed(() =>
  new Intl.DateTimeFormat(dateLocale.value, { year: 'numeric', month: 'long' }).format(
    new Date(view.value.y, view.value.m - 1, 1),
  ),
)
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

/**
 * 有榜单的日期用品牌琥珀分级，无数据日期用暗灰且不可点击。
 *
 * 分级不只靠底色（三档底色在暗色下几乎看不出差别），
 * 每格底部还有一条按当天条目数比例长高的细条——底色给氛围，条高给读数。
 */
function cellClass(c: Cell): string {
  if (c.blank) return 'cal-blank'
  if (!c.hasData) return 'cal-empty'
  const base = 'cal-day'
  if (c.level === 3) return `${base} cal-l3`
  if (c.level === 2) return `${base} cal-l2`
  return `${base} cal-l1`
}

function onPick(c: Cell): void {
  if (!c.hasData) return
  emit('select', c.date)
}
</script>

<template>
  <div class="cal">
    <!-- 月份导航 -->
    <div class="flex items-center justify-between gap-2">
      <div class="flex items-center gap-0.5">
        <button
          type="button"
          class="cal-nav"
          :aria-label="t('trend.cal.prevMonth')"
          :title="t('trend.cal.prevMonth')"
          @click="shiftMonth(-1)"
        >
          <el-icon><ArrowLeft /></el-icon>
        </button>
        <span class="min-w-[120px] px-1 text-center font-display text-[13.5px] font-semibold text-c-strong">
          {{ monthLabel }}
        </span>
        <button
          type="button"
          class="cal-nav"
          :aria-label="t('trend.cal.nextMonth')"
          :title="t('trend.cal.nextMonth')"
          @click="shiftMonth(1)"
        >
          <el-icon><ArrowRight /></el-icon>
        </button>
      </div>
      <div class="flex items-baseline gap-3">
        <span class="font-mono text-[10.5px] tabular-nums text-c-placeholder">
          {{ t('trend.cal.monthSummary', { month: monthCount, total: days.length }) }}
        </span>
        <button type="button" class="cal-link" @click="goLatestMonth">
          {{ t('trend.cal.latestMonth') }}
        </button>
      </div>
    </div>

    <!-- 星期表头 -->
    <div class="mt-2.5 grid grid-cols-7 gap-1">
      <div v-for="(w, idx) in weekLabels" :key="idx" class="pb-1 text-center text-[10px] text-c-placeholder">
        {{ w }}
      </div>
    </div>

    <!-- 日期网格 -->
    <div class="grid grid-cols-7 gap-1">
      <button
        v-for="c in cells"
        :key="c.key"
        type="button"
        class="cal-cell"
        :class="[
          cellClass(c),
          c.isSelected ? 'cal-selected' : '',
          c.isToday && !c.isSelected ? 'cal-today' : '',
        ]"
        :disabled="c.blank || !c.hasData"
        :title="
          c.blank
            ? ''
            : c.hasData
              ? t('trend.cal.cellWithData', { date: c.date, count: c.count })
              : t('trend.cal.cellEmpty', { date: c.date })
        "
        @click="onPick(c)"
      >
        <template v-if="!c.blank">
          <span class="cal-num">{{ c.day }}</span>
          <span v-if="c.isLatest" class="cal-latest" aria-hidden="true" />
        </template>
      </button>
    </div>

    <!-- 图例 -->
    <div class="mt-3 flex flex-wrap items-center gap-x-4 gap-y-1.5 border-t border-c-border-soft pt-2.5 text-[10.5px] text-c-placeholder">
      <span class="flex items-center gap-1.5">
        <i class="cal-swatch cal-l1" />
        <i class="cal-swatch cal-l2" />
        <i class="cal-swatch cal-l3" />
        {{ t('trend.cal.legendDensity') }}
      </span>
      <span class="flex items-center gap-1.5">
        <i class="cal-swatch cal-empty" />{{ t('trend.cal.legendEmpty') }}
      </span>
      <span class="flex items-center gap-1.5">
        <i class="h-1.5 w-1.5 rounded-full bg-amber-400" />{{ t('trend.cal.legendLatest') }}
      </span>
      <span class="flex items-center gap-1.5">
        <i class="cal-swatch cal-selected" />{{ t('trend.cal.legendViewing') }}
      </span>
    </div>

    <p v-if="days.length <= 1" class="mt-2.5 text-[11px] leading-relaxed text-amber-300/80">
      {{ t('trend.cal.singleDayTip') }}
    </p>
  </div>
</template>

<style scoped>
/* 日历：细线格 + 分档底色 + 底部条高，读起来像一页快照台账 */
.cal-cell {
  position: relative;
  display: grid;
  place-items: center;
  height: 34px;
  border: 1px solid transparent;
  border-radius: 6px;
  font-family:
    'JetBrains Mono', 'Cascadia Code', Consolas, ui-monospace, monospace;
  font-size: 12px;
  font-variant-numeric: tabular-nums;
  transition:
    background-color 140ms ease,
    border-color 140ms ease,
    color 140ms ease;
}

.cal-blank {
  visibility: hidden;
}

.cal-empty {
  color: var(--c-placeholder);
  opacity: 0.45;
  cursor: default;
}

.cal-day {
  cursor: pointer;
}

.cal-swatch {
  display: inline-block;
  height: 12px;
  width: 12px;
  border: 1px solid rgb(var(--ac-brand-500) / 0.2);
  border-radius: 3px;
  background: rgb(var(--ac-brand-500) / 0.1);
}

/* 三档密度：一档只留描边，二档铺薄色，三档才明显染色，
   这样「条目少 → 多」在同一屏里是能读出来的变化 */
/* 三档底色都很淡：像纸上一块浅浅的荧光笔痕，不是色块 */
.cal-l1 {
  border-color: rgb(var(--ac-brand-500) / 0.14);
  background: rgb(var(--ac-brand-500) / 0.05);
  color: rgb(var(--ac-brand-200) / 0.9);
}

.cal-l2 {
  border-color: rgb(var(--ac-brand-500) / 0.2);
  background: rgb(var(--ac-brand-500) / 0.09);
  color: rgb(var(--ac-brand-100));
}

.cal-l3 {
  border-color: rgb(var(--ac-brand-500) / 0.3);
  background: rgb(var(--ac-brand-500) / 0.14);
  color: rgb(var(--ac-brand-50));
}

.cal-day:hover {
  border-color: rgb(var(--ac-brand-400) / 0.55);
  background: rgb(var(--ac-brand-500) / 0.16);
  color: var(--c-strong);
}

.cal-num {
  position: relative;
  z-index: 1;
}

/* 最新一天：右上角一枚小点 */
.cal-latest {
  position: absolute;
  top: 3px;
  right: 3px;
  height: 4px;
  width: 4px;
  border-radius: 50%;
  background: rgb(var(--ac-amber-400));
}

/* 选中态反白：琥珀底 + 近黑字，无论明暗主题都一眼可辨 */
.cal-selected,
.cal-selected:hover {
  border-color: rgb(var(--ac-brand-500));
  background: rgb(var(--ac-brand-500) / 0.92);
  color: #1b1305;
  font-weight: 600;
  box-shadow: 0 0 0 2px rgb(var(--ac-brand-500) / 0.22);
}

/* 选中格是琥珀底，最新一天的小点要换深色才看得见 */
.cal-selected .cal-latest {
  background: #1b1305;
}

.cal-today {
  outline: 1px dashed var(--c-border-strong);
  outline-offset: -3px;
}

.cal-nav {
  display: grid;
  place-items: center;
  height: 22px;
  width: 22px;
  border-radius: 5px;
  color: var(--c-muted);
  font-size: 11px;
  transition:
    background-color 140ms ease,
    color 140ms ease;
}

.cal-nav:hover {
  background: var(--c-hover);
  color: var(--c-text);
}

.cal-link {
  font-size: 11px;
  color: rgb(var(--ac-brand-300));
  transition: opacity 140ms ease;
}

.cal-link:hover {
  opacity: 0.78;
}

@media (prefers-reduced-motion: reduce) {
  .cal-cell {
    transition: none;
  }
}
</style>

<script setup lang="ts">
/**
 * TODO · 日历概览。
 *
 * 同一批任务（与「新增」页、看板同源）换第三种看法：铺成月历。
 * **只有设了截止日期的任务才上台**，没日期的一律不出现 —— 这一页回答的是
 * 「哪天有事」，不是「一共有多少事」。
 *
 * 版面：
 *   1. 月份工具条：上一月 / 月份 / 下一月 + 回到今天 + 当月摘要 + 显示已完成；
 *   2. 周头（周一起始，与中文日历习惯一致）与固定 6 行网格；
 *   3. 每格 = 日期数字 + 当天任务块（按优先级上色条，溢出在格内滚动）。
 *
 * 交互：点任务块即切换完成（日历上最常用的动作），点跨月补白格跳去那个月，
 * ←/→ 翻月、t 回到今天。
 *
 * 写操作由 Go 侧广播 todo:updated，本页据此刷新；浏览器预览走本地 mock。
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { ArrowLeft, ArrowRight, Refresh } from '@element-plus/icons-vue'
import { loadCountdownOccurrences, subscribeCountdownEvents } from '@/api/countdown'
import { loadTasks, subscribeTodoEvents, toggleTask } from '@/api/todo'
import { openWorkbenchView } from '@/api/workbench'
import { getDateLocale, useI18n } from '@/i18n'
import { formatDueAt } from '@/utils/time'
import { useNowTick } from '@/utils/now-tick'
import { dayKeyOfDate } from '@/utils/todo-due'
import { priorityMeta } from '@/utils/todo-priority'
import { splitTags } from '@/utils/todo-tags'
import { categoryStyle, formatCycleBadge } from '@/utils/countdown-format'
import { formatYmd } from '@/utils/countdown-rules'
import type { CountdownCalendarOccurrence } from '@/types/countdown'
import type { TodoTask } from '@/types/todo'

/** 日历里的一格任务块（预计算好要显示的文案与配色，模板里不再算） */
interface CalItem {
  task: TodoTask
  /** 去掉 #标签 后的标题，格子窄，标签让位给正文 */
  label: string
  /** 优先级色条 class */
  bar: string
  /** 优先级中文名，用于 tooltip */
  priorityLabel: string
  done: boolean
  /** 未完成且已过期：整块给一层淡红底 */
  overdue: boolean
  tip: string
}

interface CalCountdown {
  occ: CountdownCalendarOccurrence
  dotStyle: string
  badgeText: string
  tip: string
}

interface CalCell {
  key: string
  day: number
  year: number
  month: number
  /** 是否属于当前展示月：跨月补白格不渲染任务，避免同一条任务出现两次 */
  inMonth: boolean
  today: boolean
  items: CalItem[]
  countdowns: CalCountdown[]
  /** 当天未完成任务数，格子右上角的小计数 */
  pending: number
}

const { t } = useI18n()

const calWeek = computed(() => [
  t('todoCal.week.mon'),
  t('todoCal.week.tue'),
  t('todoCal.week.wed'),
  t('todoCal.week.thu'),
  t('todoCal.week.fri'),
  t('todoCal.week.sat'),
  t('todoCal.week.sun'),
])
/** 行数固定 6 行：切月时网格高度不跳 */
const CAL_ROWS = 6

const tasks = ref<TodoTask[]>([])
const countdownOccs = ref<CountdownCalendarOccurrence[]>([])
const loading = ref(false)
const error = ref('')
const showDone = ref(true)
const showCountdowns = ref(true)

const now = useNowTick()

/** 「今天」的自然日键，随共享时钟跨天自动更新 */
const todayKey = computed(() => dayKeyOfDate(new Date(now.value)))
const cursor = ref(new Date(new Date().getFullYear(), new Date().getMonth(), 1))

const monthTitle = computed(() =>
  new Intl.DateTimeFormat(getDateLocale(), { year: 'numeric', month: 'long' }).format(cursor.value),
)
/** 网格 key：换月时重挂一次，触发淡入 */
const monthKey = computed(() => `${cursor.value.getFullYear()}-${cursor.value.getMonth()}`)

/** 全部「有日期」的任务：只有这些才会上日历 */
const dated = computed(() =>
  tasks.value.filter(
    (t) => t.dueAt > 0 && (t.status === 'todo' || t.status === 'done'),
  ),
)

function toItem(task: TodoTask): CalItem {
  const meta = priorityMeta(task.priority)
  const done = task.status === 'done'
  return {
    task,
    label: splitTags(task.title).clean || task.title,
    bar: meta.bar,
    priorityLabel: meta.label,
    done,
    overdue: !done && task.dueAt * 1000 < now.value,
    tip: t(done ? 'todoCal.itemTipDone' : 'todoCal.itemTipTodo', {
      priority: meta.label,
      due: formatDueAt(task.dueAt),
    }),
  }
}

/** 按自然日分组；未完成在前，同日按截止时刻，再按手动顺序 */
const dayMap = computed(() => {
  const map = new Map<number, CalItem[]>()
  for (const task of dated.value) {
    if (task.status === 'done' && !showDone.value) continue
    const key = dayKeyOfDate(new Date(task.dueAt * 1000))
    const list = map.get(key)
    if (list) list.push(toItem(task))
    else map.set(key, [toItem(task)])
  }
  map.forEach((list) =>
    list.sort((a, b) => {
      if (a.done !== b.done) return a.done ? 1 : -1
      if (a.task.dueAt !== b.task.dueAt) return a.task.dueAt - b.task.dueAt
      return b.task.orderNo - a.task.orderNo
    }),
  )
  return map
})

const countdownDayMap = computed(() => {
  const map = new Map<string, CalCountdown[]>()
  if (!showCountdowns.value) return map
  for (const occ of countdownOccs.value) {
    const st = categoryStyle(occ.category)
    const cycle = formatCycleBadge({ category: occ.category, cycleNumber: occ.cycleNumber })
    const dateDesc = occ.lunarLabel ? `${occ.date} · ${occ.lunarLabel}` : occ.date
    const entry: CalCountdown = {
      occ,
      dotStyle: st.dotStyle,
      badgeText: cycle || (occ.timeOfDay || ''),
      tip: t('todoCal.countdownTip', {
        category: st.label,
        title: occ.title,
        date: dateDesc,
      }),
    }
    const list = map.get(occ.date)
    if (list) list.push(entry)
    else map.set(occ.date, [entry])
  }
  return map
})

const cells = computed<CalCell[]>(() => {
  const cur = cursor.value
  const year = cur.getFullYear()
  const month = cur.getMonth()
  // 周一为一周之首：getDay() 的周日=0 换算成 6
  const offset = (new Date(year, month, 1).getDay() + 6) % 7
  const total = CAL_ROWS * 7

  return Array.from({ length: total }, (_, i) => {
    const date = new Date(year, month, 1 - offset + i)
    const inMonth = date.getMonth() === month && date.getFullYear() === year
    const items = inMonth ? (dayMap.value.get(dayKeyOfDate(date)) ?? []) : []
    const ymdStr = formatYmd(date.getFullYear(), date.getMonth() + 1, date.getDate())
    const countdowns = inMonth ? (countdownDayMap.value.get(ymdStr) ?? []) : []
    return {
      key: `${date.getFullYear()}-${date.getMonth() + 1}-${date.getDate()}`,
      day: date.getDate(),
      year: date.getFullYear(),
      month: date.getMonth() + 1,
      inMonth,
      today: dayKeyOfDate(date) === todayKey.value,
      items,
      countdowns,
      pending: items.filter((it) => !it.done).length,
    }
  })
})

/** 工具条摘要：当月有日期的未完成数 / 今天 / 逾期（逾期不限于当月） */
const summary = computed(() => {
  const cur = cursor.value
  const monthKeyOf = (d: Date): number => d.getFullYear() * 100 + d.getMonth()
  const pending = dated.value.filter((t) => t.status === 'todo')
  return {
    month: pending.filter((t) => monthKeyOf(new Date(t.dueAt * 1000)) === monthKeyOf(cur)).length,
    today: pending.filter((t) => dayKeyOfDate(new Date(t.dueAt * 1000)) === todayKey.value).length,
    overdue: pending.filter((t) => t.dueAt * 1000 < now.value).length,
    noDue: tasks.value.filter((t) => !t.dueAt && t.status === 'todo').length,
  }
})

// ---------------------------------------------------------------------------
// 月份导航
// ---------------------------------------------------------------------------
function shiftMonth(delta: number): void {
  cursor.value = new Date(cursor.value.getFullYear(), cursor.value.getMonth() + delta, 1)
}

function goToday(): void {
  const t = new Date(now.value)
  cursor.value = new Date(t.getFullYear(), t.getMonth(), 1)
}

/** 点跨月补白格：跳到它所属的月份 */
function jumpTo(cell: CalCell): void {
  if (cell.inMonth) return
  cursor.value = new Date(cell.year, cell.month - 1, 1)
}

// ---------------------------------------------------------------------------
// 数据
// ---------------------------------------------------------------------------
async function refreshCountdowns(): Promise<void> {
  const y = cursor.value.getFullYear()
  const m = cursor.value.getMonth() + 1
  const lastDay = new Date(y, m, 0).getDate()
  try {
    countdownOccs.value = await loadCountdownOccurrences(formatYmd(y, m, 1), formatYmd(y, m, lastDay))
  } catch {
    countdownOccs.value = []
  }
}

async function refresh(): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    const [taskList] = await Promise.all([loadTasks(), refreshCountdowns()])
    tasks.value = taskList
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
  } finally {
    loading.value = false
  }
}

watch(monthKey, () => {
  void refreshCountdowns()
})

/** 点任务块即切换完成 —— 日历上最轻的一步操作，不跳页 */
async function onToggle(task: TodoTask): Promise<void> {
  try {
    await toggleTask(task.id)
    await refresh()
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : t('todo.err.action'))
  }
}

// ---------------------------------------------------------------------------
// 事件驱动刷新 + 键盘
// ---------------------------------------------------------------------------
let unsubscribe: (() => void) | undefined
let unsubscribeCountdown: (() => void) | undefined

function onVisible(): void {
  if (document.visibilityState !== 'hidden') void refresh()
}

function isTypingTarget(target: EventTarget | null): boolean {
  const el = target as HTMLElement | null
  if (!el) return false
  const tag = el.tagName
  return tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || el.isContentEditable
}

function onHotkey(e: KeyboardEvent): void {
  if (e.metaKey || e.ctrlKey || e.altKey || isTypingTarget(e.target)) return
  // 焦点落在侧边栏 / 标签栏时不要抢 ←/→（那边有自己的折叠语义）
  const active = document.activeElement as HTMLElement | null
  if (active && active !== document.body && !active.closest('[data-cal-scope]')) return
  if (e.key === 'ArrowLeft') {
    e.preventDefault()
    shiftMonth(-1)
  } else if (e.key === 'ArrowRight') {
    e.preventDefault()
    shiftMonth(1)
  } else if (e.key === 't') {
    e.preventDefault()
    goToday()
  }
}

onMounted(() => {
  void refresh()
  unsubscribe = subscribeTodoEvents({ onUpdated: () => void refresh() })
  unsubscribeCountdown = subscribeCountdownEvents({ onUpdated: () => void refreshCountdowns() })
  document.addEventListener('visibilitychange', onVisible)
  document.addEventListener('keydown', onHotkey)
})

onBeforeUnmount(() => {
  unsubscribe?.()
  unsubscribeCountdown?.()
  document.removeEventListener('visibilitychange', onVisible)
  document.removeEventListener('keydown', onHotkey)
})
</script>

<template>
  <div class="flex h-full min-h-0 flex-col" data-cal-scope>
    <header class="shrink-0 border-b border-c-border-soft bg-c-surface px-6 py-3.5">
      <div class="flex items-center justify-between gap-3">
        <div>
          <p class="wb-eyebrow">TODO</p>
          <h1 class="mt-0.5 font-display text-lg font-semibold text-c-strong">{{ t('todoCal.title') }}</h1>
          <p class="mt-0.5 text-[11px] text-c-placeholder">
            {{ t('todoCal.subtitle') }}
          </p>
        </div>
        <div class="hidden items-center gap-3 text-[11px] text-c-placeholder sm:flex">
          <span>{{ t('todoCal.summary.month') }} <strong class="font-mono text-c-secondary">{{ summary.month }}</strong></span>
          <span class="text-c-divider">|</span>
          <span>{{ t('todoCal.summary.today') }} <strong class="font-mono text-brand-300">{{ summary.today }}</strong></span>
          <span class="text-c-divider">|</span>
          <span>
            {{ t('todoCal.summary.overdue') }} <strong class="font-mono" :class="summary.overdue ? 'text-rose-300' : 'text-c-secondary'">{{ summary.overdue }}</strong>
          </span>
        </div>
      </div>
    </header>

    <el-alert v-if="error" type="error" :closable="false" :title="error" class="m-4 mb-0" />

    <div class="min-h-0 flex-1 overflow-hidden px-6 py-4">
      <div class="wb-panel flex h-full min-h-0 flex-col overflow-hidden">
        <!-- 月份工具条 -->
        <div class="flex shrink-0 flex-wrap items-center gap-2 border-b border-c-border-soft px-3 py-2">
          <div class="cal-nav">
            <button type="button" class="cal-nav__btn" :title="t('todoCal.prevMonthTip')" @click="shiftMonth(-1)">
              <el-icon :size="12"><ArrowLeft /></el-icon>
            </button>
            <span class="cal-nav__title">{{ monthTitle }}</span>
            <button type="button" class="cal-nav__btn" :title="t('todoCal.nextMonthTip')" @click="shiftMonth(1)">
              <el-icon :size="12"><ArrowRight /></el-icon>
            </button>
          </div>

          <button type="button" class="cal-chip" :title="t('todoCal.todayTip')" @click="goToday">{{ t('todoCal.todayBtn') }}</button>

          <button
            type="button"
            class="cal-chip"
            :class="showDone ? 'is-on' : ''"
            :title="showDone ? t('todoCal.hideDoneTip') : t('todoCal.showDoneTip')"
            @click="showDone = !showDone"
          >
            {{ showDone ? t('todoCal.includingDone') : t('todoCal.pendingOnly') }}
          </button>

          <button
            type="button"
            class="cal-chip"
            :class="showCountdowns ? 'is-on' : ''"
            :title="t('todoCal.showCountdownsTip')"
            @click="showCountdowns = !showCountdowns"
          >
            {{ t('todoCal.showCountdowns') }}
          </button>

          <div class="ml-auto flex items-center gap-2">
            <span class="hidden text-[10.5px] text-c-placeholder md:inline">
              {{ t('todoCal.undatedHidden', { count: summary.noDue }) }}
            </span>
            <button
              type="button"
              class="cal-nav__btn"
              :disabled="loading"
              :title="t('common.refresh')"
              @click="refresh"
            >
              <el-icon :size="12" :class="loading ? 'animate-spin' : ''"><Refresh /></el-icon>
            </button>
          </div>
        </div>

        <!-- 周头 -->
        <div class="cal-week">
          <span v-for="(w, wi) in calWeek" :key="wi">{{ w }}</span>
        </div>

        <!-- 月历网格 -->
        <div :key="monthKey" class="cal-grid">
          <div
            v-for="cell in cells"
            :key="cell.key"
            class="cal-cell"
            :class="[
              cell.inMonth ? '' : 'is-outside',
              cell.today ? 'is-today' : '',
              cell.inMonth ? '' : 'is-clickable',
            ]"
            @click="jumpTo(cell)"
          >
            <div class="cal-cell__head">
              <span class="cal-day">{{ cell.day }}</span>
              <span v-if="cell.pending" class="cal-pending" :title="t('todoCal.pendingCountTip', { count: cell.pending })">
                {{ cell.pending }}
              </span>
            </div>

            <div class="cal-cell__body">
              <button
                v-for="(cd, cIdx) in cell.countdowns"
                :key="`cd-${cd.occ.countdownId}-${cIdx}`"
                type="button"
                class="cal-countdown"
                :title="cd.tip"
                @click.stop="openWorkbenchView('todo-countdown')"
              >
                <span class="cal-countdown__dot" :style="cd.dotStyle" />
                <span class="cal-task__text">{{ cd.occ.title }}</span>
                <span v-if="cd.badgeText" class="cal-countdown__meta">{{ cd.badgeText }}</span>
              </button>
              <button
                v-for="item in cell.items"
                :key="item.task.id"
                type="button"
                class="cal-task"
                :class="[item.done ? 'is-done' : '', item.overdue ? 'is-overdue' : '']"
                :title="item.tip"
                @click.stop="onToggle(item.task)"
              >
                <span class="cal-task__bar" :class="item.bar" />
                <span class="cal-task__text">{{ item.label }}</span>
              </button>
            </div>
          </div>
        </div>

        <!-- 底部说明 -->
        <div
          class="flex shrink-0 items-center justify-between gap-2 border-t border-c-border-soft px-3 py-1.5 text-[10.5px] text-c-placeholder"
        >
          <span class="truncate">{{ t('todoCal.footerGuide') }}</span>
          <span class="shrink-0 font-mono">{{ t('todoCal.datedCount', { count: dated.length }) }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
/* ----- 工具条 ----- */
.cal-nav {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  border-radius: 7px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-fill-faint);
  padding: 1px;
}
.cal-nav__btn {
  display: flex;
  height: 22px;
  width: 22px;
  align-items: center;
  justify-content: center;
  border-radius: 5px;
  color: var(--c-placeholder);
  transition:
    background-color 140ms ease,
    color 140ms ease;
}
.cal-nav__btn:hover:not(:disabled) {
  background: var(--c-fill);
  color: var(--c-strong);
}
.cal-nav__btn:disabled {
  opacity: 0.45;
  cursor: default;
}
.cal-nav__title {
  min-width: 96px;
  text-align: center;
  font-size: 12px;
  font-weight: 500;
  color: var(--c-strong);
  font-variant-numeric: tabular-nums;
}

.cal-chip {
  border-radius: 999px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-fill-faint);
  padding: 1px 10px;
  font-size: 11px;
  line-height: 18px;
  color: var(--c-secondary);
  transition:
    background-color 140ms ease,
    border-color 140ms ease,
    color 140ms ease;
}
.cal-chip:hover {
  border-color: var(--c-border-strong);
  background: var(--c-fill);
  color: var(--c-strong);
}
.cal-chip.is-on {
  border-color: rgb(var(--ac-brand-400) / 0.45);
  background: rgb(var(--ac-brand-400) / 0.14);
  color: rgb(var(--ac-brand-300));
}

/* ----- 周头 ----- */
.cal-week {
  display: grid;
  grid-template-columns: repeat(7, minmax(0, 1fr));
  flex-shrink: 0;
  border-bottom: 1px solid var(--c-border-soft);
  background: var(--c-fill-faint);
}
.cal-week > span {
  padding: 5px 0;
  text-align: center;
  font-size: 10.5px;
  letter-spacing: 0.04em;
  color: var(--c-muted);
}
.cal-week > span:nth-child(n + 6) {
  color: var(--c-placeholder);
}

/* ----- 网格：固定 6 行，切月不跳高度 ----- */
.cal-grid {
  display: grid;
  grid-template-columns: repeat(7, minmax(0, 1fr));
  grid-template-rows: repeat(6, minmax(0, 1fr));
  min-height: 0;
  flex: 1;
  overflow: hidden;
  animation: cal-month-in 220ms cubic-bezier(0.16, 1, 0.3, 1) both;
}
@keyframes cal-month-in {
  from {
    opacity: 0;
    transform: translateY(4px);
  }
}

.cal-cell {
  display: flex;
  min-width: 0;
  min-height: 0;
  flex-direction: column;
  gap: 2px;
  border-right: 1px solid var(--c-border-soft);
  border-bottom: 1px solid var(--c-border-soft);
  padding: 4px 4px 3px;
  transition: background-color 140ms ease;
}
.cal-cell:hover {
  background: var(--c-fill-faint);
}
/* 今天：极淡品牌底，靠底色而不是框线提示，不与选中的任务块抢注意力 */
.cal-cell.is-today {
  background: rgb(var(--ac-brand-400) / 0.055);
  box-shadow: inset 0 1.5px 0 rgb(var(--ac-brand-400) / 0.5);
}
.cal-cell.is-outside {
  background: var(--c-bg);
}
.cal-cell.is-outside:hover {
  background: var(--c-fill-faint);
}
.cal-cell.is-clickable {
  cursor: pointer;
}

.cal-cell__head {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: space-between;
  gap: 4px;
  padding: 0 1px;
}
.cal-day {
  font-family: var(--wb-mono, monospace);
  font-size: 11.5px;
  line-height: 16px;
  color: var(--c-secondary);
  font-variant-numeric: tabular-nums;
}
.cal-cell.is-outside .cal-day {
  color: var(--c-placeholder);
  opacity: 0.6;
}
.cal-cell.is-today .cal-day {
  border-radius: 999px;
  background: rgb(var(--ac-brand-400) / 0.92);
  padding: 0 5px;
  color: #1a1206;
  font-weight: 600;
}
.cal-pending {
  border-radius: 999px;
  background: var(--c-fill);
  padding: 0 4px;
  font-family: var(--wb-mono, monospace);
  font-size: 9.5px;
  line-height: 14px;
  color: var(--c-muted);
}

.cal-cell__body {
  display: flex;
  min-height: 0;
  flex: 1;
  flex-direction: column;
  gap: 2px;
  overflow-y: auto;
  overflow-x: hidden;
  scrollbar-width: thin;
}

/* ----- 任务块 ----- */
.cal-task {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 0;
  flex-shrink: 0;
  overflow: hidden;
  border-radius: 4px;
  background: var(--c-surface-2);
  border: 1px solid var(--c-border-soft);
  padding: 2px 5px 2px 0;
  text-align: left;
  transition:
    background-color 140ms ease,
    border-color 140ms ease;
}
.cal-task:hover {
  border-color: rgb(var(--ac-brand-400) / 0.45);
  background: var(--c-fill);
}
.cal-task__bar {
  flex-shrink: 0;
  align-self: stretch;
  width: 2px;
  margin-right: 4px;
  border-radius: 1px;
}
.cal-task__text {
  min-width: 0;
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 10.5px;
  line-height: 16px;
  color: var(--c-text);
}
.cal-task.is-overdue {
  background: rgb(var(--ac-rose-400) / 0.08);
  border-color: rgb(var(--ac-rose-400) / 0.22);
}
.cal-task.is-overdue .cal-task__text {
  color: rgb(var(--ac-rose-300));
}
.cal-task.is-done {
  background: transparent;
  opacity: 0.55;
}
.cal-task.is-done .cal-task__bar {
  opacity: 0.45;
}
.cal-task.is-done .cal-task__text {
  color: var(--c-muted);
  text-decoration: line-through;
}

/* ----- 倒计时叠加块 ----- */
.cal-countdown {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 4px;
  flex-shrink: 0;
  overflow: hidden;
  border-radius: 4px;
  background: rgb(var(--ac-brand-400) / 0.08);
  border: 1px dashed rgb(var(--ac-brand-400) / 0.32);
  padding: 2px 5px;
  text-align: left;
  transition: background-color 140ms ease, border-color 140ms ease;
}
.cal-countdown:hover {
  border-color: rgb(var(--ac-brand-400) / 0.6);
  background: rgb(var(--ac-brand-400) / 0.14);
}
.cal-countdown__dot {
  width: 5px;
  height: 5px;
  flex-shrink: 0;
  border-radius: 9999px;
}
.cal-countdown__meta {
  flex-shrink: 0;
  font-family: var(--wb-mono, monospace);
  font-size: 9px;
  color: rgb(var(--ac-brand-300));
}

@media (prefers-reduced-motion: reduce) {
  .cal-grid {
    animation: none;
  }
}
</style>

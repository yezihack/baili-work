<script setup lang="ts">
/**
 * TODO → 打卡：与任务完全独立的打卡页。
 *
 * 自上而下：录入条 → 打卡卡片网格 → 年度贡献热力图。
 * 卡片上的进度条按目标时限推进，百分比与剩余天数取自后端同一次聚合，
 * 不另写一套日期口径；热力图汇总所有打卡目标的每日次数。
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, Refresh, Timer } from '@element-plus/icons-vue'
import type { EChartsCoreOption } from 'echarts/core'
import EChart from '@/components/baili-work/EChart.vue'
import {
  addCheckinGoal,
  archiveCheckinGoal,
  doCheckin,
  loadCheckinGoals,
  loadCheckinHeatmap,
  renewCheckinGoal,
  subscribeCheckinEvents,
  unarchiveCheckinGoal,
  undoCheckinRecord,
} from '@/api/checkin'
import { useI18n } from '@/i18n'
import { useChartColors, withAlpha } from '@/utils/chartColors'
import { isPlainEnter } from '@/utils/ime'
import {
  CHECKIN_BASE_CULTIVATION,
  CHECKIN_BASE_STONE,
  CHECKIN_STAGES,
} from '@/utils/game-rules'
import type { CheckinGoalDetail, CheckinHeatmap, CheckinRecord } from '@/types/checkin'

const { t, locale } = useI18n()

const goals = ref<CheckinGoalDetail[]>([])
const heat = ref<CheckinHeatmap | null>(null)
const loading = ref(false)
const includeArchived = ref(false)

const title = ref('')
const preset = ref<number | 'custom'>(7)
const customDays = ref(30)
const adding = ref(false)
const busyId = ref<number | null>(null)
const backfillOpen = ref<Record<number, boolean>>({})
const backfillDay = ref<Record<number, string>>({})

const colors = useChartColors()
const checkinStageSummary = computed(() =>
  CHECKIN_STAGES.map((stage) =>
    t('checkin.stageItem', {
      label: t(`checkin.stage.${stage.key}`),
      stone: stage.stone,
      cultivation: stage.cultivation,
    }),
  ).join(' · '),
)
let unsubscribe: (() => void) | null = null

function ymd(d: Date): string {
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

function shiftDay(day: string, offset: number): string {
  const d = new Date(`${day}T00:00:00`)
  d.setDate(d.getDate() + offset)
  return ymd(d)
}

const today = computed(() => ymd(new Date()))
const yesterday = computed(() => shiftDay(today.value, -1))
const effectiveDays = computed(() =>
  preset.value === 'custom' ? Math.max(1, Math.floor(customDays.value || 1)) : preset.value,
)

async function refresh(): Promise<void> {
  loading.value = true
  try {
    const [list, heatmap] = await Promise.all([
      loadCheckinGoals(includeArchived.value),
      loadCheckinHeatmap(),
    ])
    goals.value = list
    heat.value = heatmap
  } finally {
    loading.value = false
  }
}

onMounted(async () => {
  await refresh()
  unsubscribe = subscribeCheckinEvents(() => void refresh())
})

onBeforeUnmount(() => {
  unsubscribe?.()
  unsubscribe = null
})

function durationOf(goal: CheckinGoalDetail): number {
  return presetOfDays(goal.goal.durationDays)
}
function presetOfDays(days: number): number {
  return days === 3 || days === 7 || days === 30 ? days : days
}

function statusOf(goal: CheckinGoalDetail): { label: string; cls: string } {
  if (goal.goal.archivedAt) return { label: t('checkin.status.archived'), cls: 'is-muted' }
  if (goal.remainingDays === 0) return { label: t('checkin.status.expired'), cls: 'is-done' }
  if (goal.checkedToday) return { label: t('checkin.status.doneToday'), cls: 'is-on' }
  return { label: t('checkin.status.active'), cls: 'is-active' }
}

function canCheckin(goal: CheckinGoalDetail): boolean {
  return !goal.goal.archivedAt && !goal.checkedToday && goal.remainingDays > 0
}

function percent(goal: CheckinGoalDetail): number {
  return Math.round(goal.progress * 100)
}

function backfillMax(goal: CheckinGoalDetail): string {
  return goal.goal.endDay < yesterday.value ? goal.goal.endDay : yesterday.value
}

function canBackfill(goal: CheckinGoalDetail): boolean {
  return !goal.goal.archivedAt && backfillMax(goal) >= goal.goal.startDay
}

function onAddKeydown(event: KeyboardEvent): void {
  if (isPlainEnter(event)) {
    event.preventDefault()
    void onAdd()
  }
}

async function onAdd(): Promise<void> {
  const name = title.value.trim()
  if (!name) {
    ElMessage.warning(t('checkin.toast.nameRequired'))
    return
  }
  adding.value = true
  try {
    await addCheckinGoal(name, effectiveDays.value)
    title.value = ''
    ElMessage.success(t('checkin.toast.created', { name }))
    await refresh()
  } finally {
    adding.value = false
  }
}

async function onCheckin(goal: CheckinGoalDetail, day = ''): Promise<void> {
  busyId.value = goal.goal.id
  try {
    const record = await doCheckin(goal.goal.id, day)
    if (day) backfillOpen.value[goal.goal.id] = false
    ElMessage.success(
      t(record.backfill ? 'checkin.toast.backfillOk' : 'checkin.toast.checkinOk', {
        stone: record.stone,
        cultivation: record.cultivation,
      }),
    )
    await refresh()
  } finally {
    busyId.value = null
  }
}

async function onUndo(record: CheckinRecord): Promise<void> {
  try {
    await ElMessageBox.confirm(
      t('checkin.confirm.undoMsg', {
        day: record.day,
        stone: record.stone,
        cultivation: record.cultivation,
      }),
      t('checkin.confirm.undoTitle'),
      {
        confirmButtonText: t('checkin.confirm.undoBtn'),
        cancelButtonText: t('common.cancel'),
        type: 'warning',
      },
    )
  } catch {
    return
  }
  busyId.value = record.goalId
  try {
    await undoCheckinRecord(record.id)
    ElMessage.success(t('checkin.toast.undone'))
    await refresh()
  } finally {
    busyId.value = null
  }
}

async function onRenew(goal: CheckinGoalDetail): Promise<void> {
  busyId.value = goal.goal.id
  try {
    await renewCheckinGoal(goal.goal.id)
    ElMessage.success(t('checkin.toast.renewed', { days: durationOf(goal) }))
    await refresh()
  } finally {
    busyId.value = null
  }
}

async function onArchive(goal: CheckinGoalDetail): Promise<void> {
  busyId.value = goal.goal.id
  try {
    if (goal.goal.archivedAt) {
      await unarchiveCheckinGoal(goal.goal.id)
      ElMessage.success(t('checkin.toast.restored'))
    } else {
      await archiveCheckinGoal(goal.goal.id)
      ElMessage.success(t('checkin.toast.archived'))
    }
    await refresh()
  } finally {
    busyId.value = null
  }
}

function recentDays(goal: CheckinGoalDetail) {
  const byDay = new Map(goal.records.map((r) => [r.day, r]))
  const out: Array<{ day: string; label: string; record?: CheckinRecord; enabled: boolean }> = []
  // 窗口锚定在目标内的最近一天：活跃目标取今天，已到期目标取结束日。
  // 不再渲染目标创建前的日期，同时保留已到期目标最后 7 天的补签/撤销入口。
  const anchor = goal.goal.endDay < today.value ? goal.goal.endDay : today.value
  for (let offset = 0; offset < 7; offset += 1) {
    const day = shiftDay(anchor, -offset)
    if (day < goal.goal.startDay) break
    const record = byDay.get(day)
    out.unshift({
      day,
      label: day === today.value ? t('checkin.todayShort') : String(Number(day.slice(8))),
      record,
      enabled: !goal.goal.archivedAt && day <= today.value,
    })
  }
  return out
}

function onRecent(goal: CheckinGoalDetail, item: { day: string; record?: CheckinRecord; enabled: boolean }): void {
  if (!item.enabled || busyId.value !== null) return
  if (item.record) void onUndo(item.record)
  else void onCheckin(goal, item.day === today.value ? '' : item.day)
}

const heatOption = computed<EChartsCoreOption | null>(() => {
  const h = heat.value
  if (!h || h.heatmap.length === 0) return null
  const c = colors.value
  const loc = locale.value
  return {
    backgroundColor: 'transparent',
    tooltip: {
      ...c.tooltip,
      formatter: (p: any) => t('checkin.heat.tooltip', { date: p.value[0], count: p.value[1] }),
    },
    visualMap: {
      type: 'piecewise',
      show: false,
      pieces: [
        { min: 4, label: '4+', color: c.emerald },
        { min: 3, max: 3, label: '3', color: withAlpha(c.emerald, 0.85) },
        { min: 2, max: 2, label: '2', color: withAlpha(c.emerald, 0.6) },
        { min: 1, max: 1, label: '1', color: withAlpha(c.emerald, 0.35) },
        { min: 0, max: 0, label: '0', color: c.idleSoft },
      ],
    },
    calendar: {
      range: [h.heatStart, h.heatEnd],
      left: 34,
      right: 12,
      top: 26,
      bottom: 22,
      cellSize: ['auto', 13],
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
        data: h.heatmap.map((cell) => [cell.date, cell.count]),
      },
    ],
  }
})
</script>

<template>
  <div class="flex h-full min-h-0 flex-col">
    <header class="flex shrink-0 items-center justify-between gap-3 border-b border-c-border-soft bg-c-surface px-6 py-3">
      <div class="min-w-0">
        <div class="flex items-baseline gap-2">
          <h1 class="font-display text-[15px] font-semibold text-c-strong">{{ t('checkin.title') }}</h1>
          <span class="truncate text-[11px] text-c-placeholder">
            {{ t('checkin.subtitle', { stone: CHECKIN_BASE_STONE, cultivation: CHECKIN_BASE_CULTIVATION }) }}
          </span>
        </div>
      </div>
      <div class="flex shrink-0 items-center gap-2">
        <label class="checkin-filter">
          <input v-model="includeArchived" type="checkbox" @change="refresh" />
          {{ t('checkin.showArchived') }}
        </label>
        <button type="button" class="checkin-icon-btn" :title="t('common.refresh')" :disabled="loading" @click="refresh">
          <el-icon :size="13"><Refresh /></el-icon>
        </button>
      </div>
    </header>

    <div class="min-h-0 flex-1 overflow-y-auto px-6 py-4">
      <div class="mx-auto flex w-full max-w-[1100px] flex-col gap-4">
        <!-- 录入 -->
        <section class="checkin-composer wb-panel">
          <div class="checkin-composer-title">
            <el-icon :size="14" class="text-brand-300"><Timer /></el-icon>
            {{ t('checkin.composer.title') }}
          </div>
          <div class="checkin-composer-row">
            <input
              v-model="title"
              type="text"
              class="checkin-input"
              :placeholder="t('checkin.composer.placeholder')"
              maxlength="80"
              @keydown="onAddKeydown"
            />
            <select v-model="preset" class="checkin-select" :title="t('checkin.composer.durationTitle')">
              <option :value="3">{{ t('checkin.composer.d3') }}</option>
              <option :value="7">{{ t('checkin.composer.d7') }}</option>
              <option :value="30">{{ t('checkin.composer.d30') }}</option>
              <option value="custom">{{ t('checkin.composer.custom') }}</option>
            </select>
            <input
              v-if="preset === 'custom'"
              v-model.number="customDays"
              type="number"
              min="1"
              max="3650"
              class="checkin-input is-number"
              :title="t('checkin.composer.customTitle')"
            />
            <button type="button" class="checkin-primary" :disabled="adding" @click="onAdd">
              <el-icon :size="12"><Plus /></el-icon>{{ t('common.create') }}
            </button>
          </div>
        </section>

        <!-- 卡片网格 -->
        <div v-if="loading && goals.length === 0" class="py-12 text-center text-[12px] text-c-placeholder">
          {{ t('common.loading') }}
        </div>
        <div v-else-if="goals.length === 0" class="checkin-empty wb-panel">
          <el-icon :size="26" class="text-c-placeholder"><Timer /></el-icon>
          <p class="text-[12.5px] text-c-muted">{{ t('checkin.empty.title') }}</p>
          <p class="text-[11px] text-c-placeholder">{{ t('checkin.empty.guide') }}</p>
        </div>

        <div v-else class="checkin-grid">
          <article
            v-for="goal in goals"
            :key="goal.goal.id"
            class="checkin-card wb-panel"
            :class="{ 'is-archived': !!goal.goal.archivedAt, 'is-expired': goal.remainingDays === 0 }"
          >
            <header class="checkin-card-head">
              <div class="min-w-0">
                <h2 class="truncate text-[13px] font-semibold text-c-strong">{{ goal.goal.title }}</h2>
                <p class="mt-0.5 text-[10px] text-c-placeholder">
                  {{ goal.goal.startDay }} → {{ goal.goal.endDay }} · {{ t('checkin.card.totalDays', { days: goal.goal.durationDays }) }}
                  <span v-if="goal.goal.renewCount > 0" class="checkin-renew-count"> {{ t('checkin.card.renewed', { count: goal.goal.renewCount }) }}</span>
                </p>
              </div>
              <span class="checkin-status" :class="statusOf(goal).cls">{{ statusOf(goal).label }}</span>
            </header>

            <div class="checkin-progress-head">
              <span class="text-[10.5px] text-c-muted">
                {{ t('checkin.card.remainingPrefix') }} <b class="font-mono text-c-strong tabular-nums">{{ goal.remainingDays }}</b> {{ t('checkin.card.remainingUnit') }}
                <span class="text-c-placeholder">{{ t('checkin.card.dayIndex', { day: goal.elapsedDays }) }}</span>
              </span>
              <span class="font-mono text-[11px] font-semibold text-c-strong tabular-nums">{{ percent(goal) }}%</span>
            </div>
            <div class="checkin-progress-track" role="progressbar" :aria-valuenow="percent(goal)" aria-valuemin="0" aria-valuemax="100">
              <div class="checkin-progress-fill" :style="{ width: `${percent(goal)}%` }" />
            </div>

            <div class="checkin-card-meta">
              <span>{{ t('checkin.card.streakPrefix') }} <b class="font-mono text-c-strong">{{ goal.currentStreak }}</b> {{ t('checkin.card.bestStreak', { best: goal.bestStreak }) }}</span>
              <span>{{ t('checkin.card.baseCredit', { stone: CHECKIN_BASE_STONE, cultivation: CHECKIN_BASE_CULTIVATION }) }}</span>
            </div>
            <div class="checkin-card-meta">
              <span>{{ t('checkin.card.stages', { summary: checkinStageSummary }) }}</span>
            </div>

            <div class="checkin-card-actions">
              <button
                v-if="canCheckin(goal)"
                type="button"
                class="checkin-primary is-small"
                :disabled="busyId === goal.goal.id"
                @click="onCheckin(goal)"
              >
                {{ t('checkin.card.checkinToday') }}
              </button>
              <span v-else class="checkin-hint">{{ goal.checkedToday ? t('checkin.card.doneTodayHint') : t('checkin.card.unavailableHint') }}</span>
              <button
                type="button"
                class="checkin-ghost"
                :disabled="!canBackfill(goal) || busyId === goal.goal.id"
                @click="backfillOpen[goal.goal.id] = !backfillOpen[goal.goal.id]"
              >
                {{ t('checkin.card.backfill') }}
              </button>
              <button
                v-if="goal.remainingDays === 0 && !goal.goal.archivedAt"
                type="button"
                class="checkin-ghost"
                :disabled="busyId === goal.goal.id"
                @click="onRenew(goal)"
              >
                {{ t('checkin.card.renew') }}
              </button>
              <button type="button" class="checkin-ghost" :disabled="busyId === goal.goal.id" @click="onArchive(goal)">
                {{ goal.goal.archivedAt ? t('common.restore') : t('common.archive') }}
              </button>
            </div>

            <div v-if="backfillOpen[goal.goal.id]" class="checkin-backfill">
              <input
                v-model="backfillDay[goal.goal.id]"
                type="date"
                class="checkin-input is-date"
                :min="goal.goal.startDay"
                :max="backfillMax(goal)"
              />
              <button
                type="button"
                class="checkin-primary is-small"
                :disabled="!backfillDay[goal.goal.id] || busyId === goal.goal.id"
                @click="onCheckin(goal, backfillDay[goal.goal.id])"
              >
                {{ t('checkin.card.confirmBackfill') }}
              </button>
            </div>

            <div class="checkin-days">
              <button
                v-for="item in recentDays(goal)"
                :key="item.day"
                type="button"
                class="checkin-day"
                :class="{ 'is-on': !!item.record, 'is-muted': !item.enabled }"
                :disabled="!item.enabled || busyId !== null"
                :title="item.record ? t('checkin.day.checkedTip', { day: item.day }) : t('checkin.day.uncheckedTip', { day: item.day })"
                @click="onRecent(goal, item)"
              >
                {{ item.label }}
              </button>
            </div>
          </article>
        </div>

        <!-- 年度贡献热力图 -->
        <section class="checkin-heat wb-panel">
          <header class="checkin-heat-head">
            <div class="min-w-0">
              <h2 class="font-display text-[13px] font-semibold text-c-strong">{{ t('checkin.heat.title') }}</h2>
              <p class="mt-0.5 text-[10.5px] text-c-placeholder">
                {{ t('checkin.heat.subtitle', { total: heat?.total ?? 0 }) }}
              </p>
            </div>
            <div class="checkin-heat-legend">
              <span class="text-[10px] text-c-placeholder">{{ t('checkin.heat.less') }}</span>
              <span v-for="level in 4" :key="level" class="checkin-heat-cell" :class="`is-${level}`" />
              <span class="text-[10px] text-c-placeholder">{{ t('checkin.heat.more') }}</span>
            </div>
          </header>
          <div class="checkin-heat-chart">
            <EChart v-if="heatOption" :option="heatOption" />
            <div v-else class="flex h-full items-center justify-center text-[11px] text-c-placeholder">
              {{ t('checkin.heat.empty') }}
            </div>
          </div>
        </section>
      </div>
    </div>
  </div>
</template>

<style scoped>
.checkin-composer {
  flex: 0 0 auto;
  padding: 12px 14px;
  border-radius: 12px;
}
.checkin-composer-title {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 8px;
  font-size: 11.5px;
  font-weight: 600;
  color: var(--c-secondary);
}
.checkin-composer-row {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.checkin-input,
.checkin-select {
  height: 30px;
  padding: 0 9px;
  border: 1px solid var(--c-border-soft);
  border-radius: 7px;
  background: var(--c-fill-faint);
  color: var(--c-strong);
  font-size: 11.5px;
  outline: none;
}
.checkin-input {
  flex: 1 1 260px;
  min-width: 180px;
}
.checkin-input.is-number {
  flex: 0 0 86px;
  min-width: 86px;
}
.checkin-input.is-date {
  flex: 0 0 160px;
  min-width: 160px;
  color-scheme: inherit;
}
.checkin-select {
  flex: 0 0 auto;
  cursor: pointer;
}
.checkin-primary,
.checkin-ghost,
.checkin-icon-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 4px;
  height: 30px;
  padding: 0 12px;
  border-radius: 7px;
  border: 1px solid var(--c-strong);
  background: var(--c-strong);
  color: var(--c-bg);
  font-size: 11.5px;
  cursor: pointer;
  transition: opacity 160ms ease, background 160ms ease;
}
.checkin-primary:hover:not(:disabled) {
  opacity: 0.86;
}
.checkin-primary.is-small {
  height: 26px;
  padding: 0 10px;
  font-size: 11px;
}
.checkin-ghost {
  height: 26px;
  padding: 0 9px;
  border-color: var(--c-border-soft);
  background: var(--c-surface);
  color: var(--c-secondary);
  font-size: 10.5px;
}
.checkin-ghost:hover:not(:disabled) {
  background: var(--c-fill);
  color: var(--c-strong);
}
.checkin-icon-btn {
  width: 26px;
  height: 26px;
  padding: 0;
  border-color: var(--c-border-soft);
  background: var(--c-surface);
  color: var(--c-muted);
}
.checkin-primary:disabled,
.checkin-ghost:disabled,
.checkin-icon-btn:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}
.checkin-filter {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: var(--c-muted);
  font-size: 10.5px;
  cursor: pointer;
}
.checkin-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 12px;
}
.checkin-card {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 13px 14px 12px;
  border-radius: 12px;
  min-width: 0;
}
.checkin-card.is-archived {
  opacity: 0.65;
}
.checkin-card.is-expired .checkin-progress-fill {
  background: var(--c-muted);
}
.checkin-card-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 8px;
}
.checkin-renew-count {
  color: var(--c-muted);
  font-variant-numeric: tabular-nums;
}
.checkin-status {
  flex: 0 0 auto;
  padding: 2px 7px;
  border-radius: 999px;
  border: 1px solid var(--c-border-soft);
  color: var(--c-muted);
  font-size: 10px;
}
.checkin-status.is-active {
  border-color: rgb(var(--ac-emerald-400) / 0.4);
  background: rgb(var(--ac-emerald-400) / 0.12);
  color: var(--c-strong);
}
.checkin-status.is-on {
  border-color: rgb(var(--ac-brand-400) / 0.4);
  background: rgb(var(--ac-brand-400) / 0.12);
  color: var(--c-strong);
}
.checkin-progress-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
}
.checkin-progress-track {
  height: 7px;
  border-radius: 999px;
  background: var(--c-fill-faint);
  overflow: hidden;
}
.checkin-progress-fill {
  height: 100%;
  border-radius: inherit;
  background: rgb(var(--ac-emerald-400) / 0.85);
  transition: width 280ms ease;
}
.checkin-card-meta {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  color: var(--c-muted);
  font-size: 10.5px;
}
.checkin-card-actions {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}
.checkin-hint {
  color: var(--c-placeholder);
  font-size: 10.5px;
}
.checkin-backfill {
  display: flex;
  align-items: center;
  gap: 6px;
}
.checkin-days {
  display: flex;
  align-items: center;
  gap: 4px;
  padding-top: 2px;
}
.checkin-day {
  min-width: 28px;
  height: 22px;
  padding: 0 5px;
  border-radius: 5px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface);
  color: var(--c-muted);
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 9.5px;
  cursor: pointer;
}
.checkin-day.is-on {
  background: rgb(var(--ac-emerald-400) / 0.26);
  border-color: rgb(var(--ac-emerald-400) / 0.45);
  color: var(--c-strong);
}
.checkin-day.is-muted {
  opacity: 0.35;
  cursor: not-allowed;
}
.checkin-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  padding: 40px 16px;
  border-radius: 12px;
}
.checkin-heat {
  flex: 0 0 auto;
  padding: 12px 14px 10px;
  border-radius: 12px;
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
}
.checkin-heat-cell {
  width: 11px;
  height: 11px;
  border-radius: 2px;
  background: var(--c-fill-faint);
}
.checkin-heat-cell.is-1 {
  background: rgb(var(--ac-emerald-400) / 0.35);
}
.checkin-heat-cell.is-2 {
  background: rgb(var(--ac-emerald-400) / 0.6);
}
.checkin-heat-cell.is-3 {
  background: rgb(var(--ac-emerald-400) / 0.85);
}
.checkin-heat-cell.is-4 {
  background: rgb(var(--ac-emerald-400));
}
.checkin-heat-chart {
  height: 156px;
  margin-top: 4px;
}
</style>

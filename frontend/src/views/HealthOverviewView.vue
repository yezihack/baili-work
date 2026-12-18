<script setup lang="ts">
/**
 * 健康管理 → 健康提醒主视图。
 *
 * 精密现代工坊风格：顶部运行状态与全局控制 → 今日统计 KPI → 提醒任务卡片网格
 * （支持间隔与每日定点排程、单任务暂停/重置/立即休息/自定义编辑）→ 近 7 日趋势与最近记录。
 */
import { computed, h, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  AlarmClock,
  Delete,
  EditPen,
  Lock,
  Plus,
  RefreshLeft,
  RefreshRight,
  Setting,
  VideoPause,
  VideoPlay,
} from '@element-plus/icons-vue'
import type { EChartsCoreOption } from 'echarts/core'

import { useI18n } from '@/i18n'
import EChart from '@/components/baili-work/EChart.vue'
import HealthTaskIcon from '@/components/health/HealthTaskIcon.vue'
import { openWorkbenchView } from '@/api/workbench'
import { useHealthStore } from '@/stores/health'
import { useNavigationStore } from '@/stores/navigation'
import type { HealthTaskConfig, HealthTaskRuntime } from '@/types/health'
import { useChartColors } from '@/utils/chartColors'
import {
  HEALTH_DEFAULT_BUILTIN_TASKS,
  HEALTH_DEFAULT_DYNAMIC_STRATEGY,
  HEALTH_DEFAULT_MEDIA_MODE,
  HEALTH_DYNAMIC_STRATEGIES,
  HEALTH_LOCK_DURATION_PRESETS,
  HEALTH_MEDIA_MODES,
  HEALTH_SOUND_PRESETS,
  HEALTH_TASK_ICONS,
  countdownProgressPercent,
  formatDynamicDeltaShort,
  formatDynamicDuration,
  formatHealthCountdown,
  localizedTaskDesc,
  localizedTaskTitle,
  parseDailyTimesList,
  summarizeDynamicAdjustEvent,
} from '@/utils/health-rules'

const healthStore = useHealthStore()
const navStore = useNavigationStore()
const colors = useChartColors()
const { t: tr } = useI18n()
const hasGameBadges = computed(() => !!navStore.findByViewKey('todo-game'))

const snap = computed(() => healthStore.snapshot)
const tasks = computed(() => healthStore.tasks)
const settings = computed(() => healthStore.settings)
const dynamicSchedule = computed(() => healthStore.dynamicSchedule)

const runtimeMap = computed(() => {
  const m = new Map<string, HealthTaskRuntime>()
  for (const rt of healthStore.runtimes) m.set(rt.id, rt)
  return m
})

const statusMeta = computed(() => {
  const s = snap.value
  if (!s) return { label: tr('health.status.initializing'), dot: 'bg-c-placeholder', text: 'text-c-muted' }
  if (s.activeLock) return { label: tr('health.status.locking'), dot: 'bg-brand-400 animate-pulse', text: 'text-brand-400' }
  if (s.systemLocked) return { label: tr('health.status.systemLocked'), dot: 'bg-sky-400', text: 'text-sky-300' }
  if (s.paused) return { label: tr('health.status.paused'), dot: 'bg-amber-400', text: 'text-amber-400' }
  if (s.isIdle) {
    return {
      label: tr('health.status.idle', { minutes: Math.floor(s.idleSeconds / 60) }),
      dot: 'bg-violet-400',
      text: 'text-violet-300',
    }
  }
  return { label: tr('health.status.active'), dot: 'bg-emerald-500', text: 'text-emerald-400' }
})

const mediaModeLabel = computed(() => {
  const mode = settings.value?.lockMediaMode ?? HEALTH_DEFAULT_MEDIA_MODE
  const item = HEALTH_MEDIA_MODES.find((m) => m.value === mode)
  return item ? tr(item.labelKey) : tr('health.media.all.label')
})

const soundPresetLabel = computed(() => {
  const s = settings.value
  if (!s) return tr('health.preset.chime.name')
  if (!s.soundEnabled) return tr('health.sound.muted')
  if (s.customSoundPath) return tr('health.sound.custom')
  const preset = HEALTH_SOUND_PRESETS.find((p) => p.id === s.soundPreset)
  return preset?.nameKey ? tr(preset.nameKey) : tr('health.preset.chime.name')
})

const dynamicStrategyLabel = computed(() => {
  const key = dynamicSchedule.value?.strategy ?? settings.value?.dynamicSpacingStrategy ?? HEALTH_DEFAULT_DYNAMIC_STRATEGY
  const strategy = HEALTH_DYNAMIC_STRATEGIES.find((item) => item.value === key)
  return strategy ? tr(strategy.labelKey) : tr('health.strategy.balanced.label')
})

const dynamicPolicyLabel = computed(() => {
  const ds = dynamicSchedule.value
  if (!settings.value?.enableDynamicSpacing) return tr('common.disabled')
  if (ds?.active) {
    return tr('health.dynamic.policyActive', {
      count: ds.activeTaskCount,
      gap: formatDynamicDuration(ds.safeGapSec, tr),
    })
  }
  return tr('health.dynamic.policyStandby')
})

const dynamicTooltipText = computed(() => {
  const ds = dynamicSchedule.value
  if (!ds || !ds.enabled) return tr('health.dynamicTooltip.off')
  if (!ds.active) return tr('health.dynamicTooltip.standby')
  const base = tr('health.dynamicTooltip.active', {
    strategy: dynamicStrategyLabel.value,
    count: ds.activeTaskCount,
    min: Math.max(1, Math.round(ds.minIntervalSec / 60)),
    gap: formatDynamicDuration(ds.safeGapSec, tr),
  })
  return ds.adjustCountSession > 0
    ? `${base} ${tr('health.dynamicTooltip.adjusted', { count: ds.adjustCountSession })}`
    : base
})

function localizedTaskName(name: string): string {
  if (!name) return ''
  const match = tasks.value.find((task) => task.title === name)
  return match ? localizedTaskTitle(match, tr) : name
}

const localizedIdleTaskNames = computed(() =>
  (healthStore.idleResetBanner?.resetTasks ?? []).map(localizedTaskName).join(tr('health.listJoin')),
)

// ---------------------------------------------------------------------------
// 任务新增 / 编辑弹窗
// ---------------------------------------------------------------------------

const dialogVisible = ref(false)
const savingTask = ref(false)
const dailyTimeInput = ref('')

const taskForm = reactive<HealthTaskConfig>({
  id: '',
  title: '',
  desc: '',
  icon: 'custom',
  builtin: false,
  enabled: true,
  scheduleType: 'interval',
  intervalMinutes: 45,
  dailyTimes: [],
  lockDurationSec: 20,
  preNotifySec: 5,
  snoozeMinutes: 5,
  autoResetOnIdle: true,
})

const LOCK_DUR_PRESETS = HEALTH_LOCK_DURATION_PRESETS
const INTERVAL_MAX = 60
const INTERVAL_MARKS: Record<number, string> = { 10: '10', 20: '20', 30: '30', 40: '40', 50: '50' }

function openCreateDialog(): void {
  Object.assign(taskForm, {
    id: '',
    title: '',
    desc: tr('health.dialog.defaultDesc'),
    icon: 'stretch',
    builtin: false,
    enabled: true,
    scheduleType: 'interval',
    intervalMinutes: 45,
    dailyTimes: [],
    lockDurationSec: 20,
    preNotifySec: 5,
    snoozeMinutes: 5,
    autoResetOnIdle: true,
  })
  dailyTimeInput.value = ''
  dialogVisible.value = true
}

function openEditDialog(t: HealthTaskConfig): void {
  Object.assign(taskForm, {
    ...t,
    dailyTimes: [...(t.dailyTimes ?? [])],
  })
  dailyTimeInput.value = ''
  dialogVisible.value = true
}

function addDailyTime(): void {
  const raw = dailyTimeInput.value.trim()
  if (!raw) return
  const parsed = parseDailyTimesList([...taskForm.dailyTimes, raw])
  if (parsed.invalid.length > 0) {
    ElMessage.warning(tr('health.msg.invalidTime'))
    return
  }
  taskForm.dailyTimes = parsed.valid
  dailyTimeInput.value = ''
}

function removeDailyTime(val: string): void {
  taskForm.dailyTimes = taskForm.dailyTimes.filter((t) => t !== val)
}

async function submitTask(): Promise<void> {
  if (!taskForm.title.trim()) {
    ElMessage.warning(tr('health.msg.nameRequired'))
    return
  }
  if (taskForm.scheduleType === 'daily' && taskForm.dailyTimes.length === 0) {
    ElMessage.warning(tr('health.msg.dailyTimeRequired'))
    return
  }
  savingTask.value = true
  try {
    const ok = await healthStore.saveTask({
      ...taskForm,
      title: taskForm.title.trim(),
      desc: taskForm.desc.trim(),
      dailyTimes: [...taskForm.dailyTimes],
    })
    if (ok) {
      dialogVisible.value = false
      ElMessage.success(tr(taskForm.id ? 'health.msg.taskUpdated' : 'health.msg.taskAdded'))
    }
  } finally {
    savingTask.value = false
  }
}

async function toggleTaskEnabled(t: HealthTaskConfig, enabled: boolean): Promise<void> {
  await healthStore.saveTask({ ...t, enabled })
}

async function confirmDeleteTask(t: HealthTaskConfig): Promise<void> {
  try {
    await ElMessageBox.confirm(
      tr('health.msg.confirmDelete', { title: localizedTaskTitle(t, tr) }),
      tr('health.msg.confirmDeleteTitle'),
      {
        confirmButtonText: tr('common.delete'),
        cancelButtonText: tr('common.cancel'),
        type: 'warning',
      },
    )
  } catch {
    return
  }
  if (await healthStore.removeTask(t.id)) {
    dialogVisible.value = false
    ElMessage.success(tr('health.msg.taskDeleted', { title: localizedTaskTitle(t, tr) }))
  }
}

async function confirmRestoreDefaultTasks(): Promise<void> {
  const message = h('div', { class: 'space-y-2 text-xs leading-relaxed' }, [
    h('div', { class: 'text-c-secondary' }, tr('health.msg.restoreIntro')),
    h(
      'ul',
      { class: 'space-y-1 rounded-lg border border-c-border-soft bg-c-surface px-3 py-2 font-mono text-[11.5px] tabular-nums' },
      HEALTH_DEFAULT_BUILTIN_TASKS.map((task) =>
        h(
          'li',
          { key: task.id },
          tr('health.msg.restoreItem', {
            title: localizedTaskTitle(task, tr),
            interval: task.intervalMinutes,
            rest: task.lockDurationSec,
            pre: task.preNotifySec,
            snooze: task.snoozeMinutes,
          }),
        ),
      ),
    ),
    h('div', { class: 'text-[11px] text-c-muted' }, tr('health.msg.restoreKeep')),
  ])
  try {
    await ElMessageBox.confirm(message, tr('health.msg.restoreTitle'), {
      confirmButtonText: tr('health.msg.restoreConfirm'),
      cancelButtonText: tr('common.cancel'),
      type: 'info',
    })
  } catch {
    return
  }
  await healthStore.restoreDefaultTasks()
}

function iconToneClass(icon: string): string {
  switch (icon) {
    case 'sit':
      return 'bg-amber-500/12 text-amber-400 border-amber-500/25'
    case 'water':
      return 'bg-sky-500/12 text-sky-400 border-sky-500/25'
    case 'eye':
      return 'bg-emerald-500/12 text-emerald-400 border-emerald-500/25'
    case 'stretch':
      return 'bg-violet-500/12 text-violet-400 border-violet-500/25'
    default:
      return 'bg-brand-500/12 text-brand-400 border-brand-500/25'
  }
}

function formatLogTime(unixSec: number): string {
  if (!unixSec) return ''
  const d = new Date(unixSec * 1000)
  return `${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')} ${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`
}

function logKindMeta(kind: string): { label: string; cls: string } {
  switch (kind) {
    case 'completed':
      return { label: tr('health.log.completed'), cls: 'bg-emerald-500/12 text-emerald-400' }
    case 'snoozed':
      return { label: tr('health.log.snoozed'), cls: 'bg-amber-500/12 text-amber-400' }
    default:
      return { label: tr('health.log.skipped'), cls: 'bg-c-fill text-c-muted' }
  }
}

const trendOption = computed<EChartsCoreOption>(() => {
  const pts = snap.value?.trend7Days ?? []
  const c = colors.value
  return {
    animationDuration: 320,
    tooltip: {
      ...c.tooltip,
      trigger: 'axis',
    },
    grid: { left: 10, right: 12, top: 24, bottom: 6, containLabel: true },
    xAxis: {
      type: 'category',
      data: pts.map((p) => p.day.slice(5)),
      axisLine: { lineStyle: { color: c.axis } },
      axisTick: { show: false },
      axisLabel: { color: c.label, fontSize: 11 },
    },
    yAxis: [
      {
        type: 'value',
        name: tr('health.chart.axisCount'),
        minInterval: 1,
        nameTextStyle: { color: c.label, fontSize: 10 },
        axisLabel: { color: c.label, fontSize: 10 },
        splitLine: { lineStyle: { color: c.split, type: 'dashed' } },
      },
      {
        type: 'value',
        name: tr('health.chart.axisFocus'),
        nameTextStyle: { color: c.label, fontSize: 10 },
        axisLabel: { color: c.label, fontSize: 10 },
        splitLine: { show: false },
      },
    ],
    series: [
      {
        name: tr('health.chart.seriesRests'),
        type: 'bar',
        barMaxWidth: 22,
        itemStyle: { color: c.palette[0], borderRadius: [4, 4, 0, 0] },
        data: pts.map((p) => p.totalRests),
      },
      {
        name: tr('health.chart.seriesFocus'),
        type: 'line',
        yAxisIndex: 1,
        smooth: true,
        symbolSize: 6,
        lineStyle: { width: 2, color: c.palette[1] },
        itemStyle: { color: c.palette[1] },
        data: pts.map((p) => p.workMinutes),
      },
    ],
  } as unknown as EChartsCoreOption
})

onMounted(() => {
  void healthStore.ensureStarted()
})
</script>

<template>
  <div class="h-full overflow-y-auto px-5 py-5 lg:px-7">
    <div class="mx-auto max-w-[1240px] space-y-5">
      <!-- 顶部栏 -->
      <header class="flex flex-wrap items-start justify-between gap-3">
        <div>
          <div class="flex items-center gap-2">
            <span class="wb-eyebrow">{{ tr('health.overview.eyebrow') }}</span>
            <span class="inline-flex items-center gap-1.5 rounded-full border border-c-border bg-c-surface-2 px-2.5 py-0.5 text-[11px] font-medium" :class="statusMeta.text">
              <span class="h-1.5 w-1.5 rounded-full" :class="statusMeta.dot" />
              {{ statusMeta.label }}
            </span>
          </div>
          <h1 class="mt-1 font-display text-xl font-semibold tracking-tight text-c-strong">
            {{ tr('health.overview.title') }}
          </h1>
          <p class="mt-0.5 text-xs text-c-muted">
            {{ tr('health.overview.desc') }}
          </p>
        </div>

        <div class="flex flex-wrap items-center gap-2">
          <el-button
            size="small"
            :type="snap?.paused ? 'primary' : 'default'"
            @click="healthStore.toggleGlobalPause()"
          >
            <el-icon class="mr-1"><component :is="snap?.paused ? VideoPlay : VideoPause" /></el-icon>
            {{ snap?.paused ? tr('health.action.resumeAll') : tr('health.action.pauseAll') }}
          </el-button>
          <el-button size="small" @click="healthStore.resetAll()">
            <el-icon class="mr-1"><RefreshLeft /></el-icon>
            {{ tr('health.action.resetAll') }}
          </el-button>
          <el-button
            size="small"
            @click="healthStore.triggerNow('', true, 12)"
          >
            <el-icon class="mr-1"><Lock /></el-icon>
            {{ tr('health.action.experienceLock', { sec: 12 }) }}
          </el-button>
          <el-button size="small" type="primary" @click="openCreateDialog">
            <el-icon class="mr-1"><Plus /></el-icon>
            {{ tr('health.action.newTask') }}
          </el-button>
          <el-button size="small" plain @click="openWorkbenchView('health-settings')">
            <el-icon class="mr-1"><Setting /></el-icon>
            {{ tr('health.action.settings') }}
          </el-button>
        </div>
      </header>

      <!-- 核心策略状态条（一键感知四大必加项当前配置） -->
      <section
        v-if="settings"
        class="wb-panel flex flex-wrap items-center justify-between gap-2 px-3.5 py-2.5 text-xs"
      >
        <div class="flex flex-wrap items-center gap-x-4 gap-y-1.5 text-c-secondary">
          <span class="inline-flex items-center gap-1.5">
            <span
              class="h-1.5 w-1.5 rounded-full"
              :class="settings.strictMode ? 'bg-rose-500' : 'bg-c-placeholder'"
            />
            {{ tr('health.strictModeLabel') }}
            <strong :class="settings.strictMode ? 'text-rose-400' : 'text-c-strong'">
              {{ settings.strictMode ? tr('health.strictMode.on') : tr('health.strictMode.off') }}
            </strong>
          </span>
          <span class="text-c-divider">|</span>
          <span>
            {{ tr('health.lockMediaLabel') }}<strong class="text-c-strong">{{ mediaModeLabel }}</strong>
          </span>
          <span class="text-c-divider">|</span>
          <span>
            {{ tr('health.maxSnoozeLabel') }}
            <strong class="font-mono tabular-nums text-c-strong">
              {{
                settings.maxSnoozeCount === 0
                  ? tr('health.maxSnooze.forbidden')
                  : tr('health.maxSnooze.times', { count: settings.maxSnoozeCount })
              }}
            </strong>
          </span>
          <span class="text-c-divider">|</span>
          <span>
            {{ tr('health.soundLabel') }}<strong class="text-c-strong">{{ soundPresetLabel }}</strong>
          </span>
          <span class="text-c-divider">|</span>
          <span class="inline-flex items-center gap-1.5">
            <span
              class="h-1.5 w-1.5 rounded-full"
              :class="dynamicSchedule?.active ? 'bg-sky-300' : 'bg-c-placeholder'"
            />
            {{ tr('health.dynamicAlarmLabel') }}
            <strong :class="dynamicSchedule?.active ? 'text-sky-300' : 'text-c-strong'">
              {{ dynamicPolicyLabel }}
            </strong>
          </span>
        </div>
        <div class="flex items-center gap-3">
          <button
            v-if="hasGameBadges"
            type="button"
            class="text-[11.5px] font-medium text-emerald-400 hover:underline"
            @click="openWorkbenchView('todo-game')"
          >
            {{ tr('health.action.badge') }}
          </button>
          <button
            type="button"
            class="text-[11.5px] font-medium text-brand-400 hover:underline"
            @click="openWorkbenchView('health-settings')"
          >
            {{ tr('health.action.adjustStrategy') }}
          </button>
        </div>
      </section>

      <!-- 动态闹钟实时错峰横幅 -->
      <div
        v-if="healthStore.dynamicAdjustBanner"
        class="flex items-center justify-between gap-3 rounded-xl border border-sky-300/35 bg-sky-300/10 px-4 py-2.5 text-xs text-sky-300"
      >
        <div class="flex flex-wrap items-center gap-2">
          <span class="rounded bg-sky-300/15 px-1.5 py-0.5 text-[10.5px] font-semibold">{{ tr('health.dynamic.badge') }}</span>
          <span>{{ summarizeDynamicAdjustEvent(healthStore.dynamicAdjustBanner, tr) }}</span>
        </div>
        <button
          type="button"
          class="shrink-0 rounded px-2 py-0.5 text-[11px] font-medium hover:bg-sky-300/20"
          @click="healthStore.dismissDynamicBanner()"
        >
          {{ tr('health.dismiss') }}
        </button>
      </div>

      <!-- 空闲恢复横幅 -->
      <div
        v-if="healthStore.idleResetBanner"
        class="flex items-center justify-between gap-3 rounded-xl border border-violet-500/35 bg-violet-500/10 px-4 py-2.5 text-xs text-violet-300"
      >
        <span>
          {{
            tr('health.idleBanner.message', {
              minutes: Math.max(1, Math.round(healthStore.idleResetBanner.idleSeconds / 60)),
              tasks: localizedIdleTaskNames,
            })
          }}
        </span>
        <button
          type="button"
          class="shrink-0 rounded px-2 py-0.5 text-[11px] font-medium hover:bg-violet-500/20"
          @click="healthStore.dismissIdleBanner()"
        >
          {{ tr('health.dismiss') }}
        </button>
      </div>

      <!-- 错误提示 -->
      <el-alert v-if="healthStore.error" :title="healthStore.error" type="warning" show-icon :closable="false" />

      <!-- 今日 KPI 概览 -->
      <section v-if="snap" class="grid grid-cols-2 gap-3 lg:grid-cols-4">
        <div class="wb-card px-4 py-3.5">
          <div class="wb-label">{{ tr('health.kpi.sit') }}</div>
          <div class="mt-1.5 flex items-baseline gap-1.5">
            <span class="font-mono text-2xl font-semibold tabular-nums text-c-strong">
              {{ snap.todayStats.sitBreaks }}
            </span>
            <span class="text-xs text-c-muted">{{ tr('health.unit.times') }}</span>
          </div>
        </div>
        <div class="wb-card px-4 py-3.5">
          <div class="wb-label">{{ tr('health.kpi.water') }}</div>
          <div class="mt-1.5 flex items-baseline gap-1.5">
            <span class="font-mono text-2xl font-semibold tabular-nums text-c-strong">
              {{ snap.todayStats.waterCups }}
            </span>
            <span class="text-xs text-c-muted">{{ tr('health.unit.cups') }}</span>
          </div>
        </div>
        <div class="wb-card px-4 py-3.5">
          <div class="wb-label">{{ tr('health.kpi.eye') }}</div>
          <div class="mt-1.5 flex items-baseline gap-1.5">
            <span class="font-mono text-2xl font-semibold tabular-nums text-c-strong">
              {{ snap.todayStats.eyeRests }}
            </span>
            <span class="text-xs text-c-muted">{{ tr('health.unit.times') }}</span>
          </div>
        </div>
        <div class="wb-card px-4 py-3.5">
          <div class="wb-label">{{ tr('health.kpi.focus') }}</div>
          <div class="mt-1.5 flex items-baseline gap-1.5">
            <span class="font-mono text-2xl font-semibold tabular-nums text-brand-400">
              {{ snap.todayStats.workMinutes }}
            </span>
            <span class="text-xs text-c-muted">
              {{ tr('health.unit.minutesTotal', { count: snap.todayStats.totalRests }) }}
            </span>
          </div>
        </div>
      </section>

      <!-- 提醒任务卡片网格 -->
      <section class="space-y-2.5">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="flex flex-wrap items-center gap-2">
            <h2 class="wb-section-title flex items-center gap-1.5">
              <el-icon :size="14" class="text-brand-400"><AlarmClock /></el-icon>
              {{ tr('health.tasks.title', { count: tasks.length }) }}
            </h2>
            <el-tooltip :content="dynamicTooltipText" placement="top" :show-after="200">
              <span
                v-if="dynamicSchedule?.active"
                class="inline-flex cursor-help items-center gap-1.5 rounded-full border border-sky-300/30 bg-sky-300/10 px-2.5 py-0.5 text-[11px] font-medium text-sky-300"
              >
                <span class="h-1.5 w-1.5 rounded-full bg-sky-300 animate-pulse" />
                {{
                  tr('health.dynamic.pillActive', {
                    count: dynamicSchedule.activeTaskCount,
                    gap: formatDynamicDuration(dynamicSchedule.safeGapSec, tr),
                  })
                }}
              </span>
              <span
                v-else-if="dynamicSchedule?.enabled"
                class="inline-flex cursor-help items-center gap-1 rounded-full border border-c-border bg-c-surface px-2 py-0.5 text-[10.5px] text-c-muted"
              >
                {{ tr('health.dynamic.pillStandby') }}
              </span>
            </el-tooltip>
          </div>
          <div class="flex flex-wrap items-center gap-2.5">
            <span class="text-[11px] text-c-muted">
              <template v-if="dynamicSchedule?.adjustCountSession">
                {{ tr('health.schedule.footerAdjust', { count: dynamicSchedule.adjustCountSession }) }}
              </template>
              {{ tr('health.schedule.footerHint') }}
            </span>
            <el-tooltip
              :content="tr('health.restore.tooltip')"
              placement="top"
            >
              <button
                type="button"
                class="inline-flex items-center gap-1 rounded-md border border-c-border bg-c-surface px-2 py-1 text-[11px] font-medium text-c-secondary transition hover:border-brand-400/60 hover:text-brand-400"
                @click="confirmRestoreDefaultTasks"
              >
                <el-icon :size="12"><RefreshRight /></el-icon>
                {{ tr('health.action.restore') }}
              </button>
            </el-tooltip>
          </div>
        </div>

        <div class="grid grid-cols-1 gap-3.5 md:grid-cols-2 xl:grid-cols-3">
          <article
            v-for="task in tasks"
            :key="task.id"
            class="wb-card flex flex-col justify-between p-4 transition-colors"
            :class="!task.enabled ? 'opacity-65' : 'hover:border-c-border-strong'"
          >
            <div>
              <!-- 卡片头 -->
              <div class="flex items-start justify-between gap-2">
                <div class="flex min-w-0 items-center gap-2.5">
                  <div
                    class="grid h-9 w-9 shrink-0 place-items-center rounded-lg border"
                    :class="iconToneClass(task.icon)"
                  >
                    <HealthTaskIcon :icon="task.icon" :size="18" />
                  </div>
                  <div class="min-w-0">
                    <div class="flex flex-wrap items-center gap-1.5">
                      <h3 class="truncate text-sm font-semibold text-c-strong">{{ localizedTaskTitle(task, tr) }}</h3>
                      <span
                        v-if="!task.builtin"
                        class="rounded bg-c-fill px-1.5 py-0.5 text-[10px] text-c-muted"
                      >
                        {{ tr('health.task.custom') }}
                      </span>
                      <el-tooltip
                        v-if="task.enabled && (runtimeMap.get(task.id)?.dynamicShiftSec ?? 0) > 0"
                        :content="runtimeMap.get(task.id)?.dynamicReason || tr('health.task.dynamicReasonFallback')"
                        placement="top"
                      >
                        <span
                          class="cursor-help rounded border border-sky-300/35 bg-sky-300/12 px-1.5 py-0.5 font-mono text-[10px] font-semibold tabular-nums text-sky-300"
                        >
                          {{ tr('health.task.dynamicBadge', { delta: formatDynamicDeltaShort(runtimeMap.get(task.id)?.dynamicShiftSec ?? 0) }) }}
                        </span>
                      </el-tooltip>
                      <el-tooltip
                        v-else-if="task.enabled && (runtimeMap.get(task.id)?.dynamicPreviewAddSec ?? 0) > 0"
                        :content="tr('health.task.dynamicPreviewTooltip', { source: localizedTaskName(runtimeMap.get(task.id)?.dynamicPreviewSource ?? ''), delta: formatDynamicDeltaShort(runtimeMap.get(task.id)?.dynamicPreviewAddSec ?? 0) })"
                        placement="top"
                      >
                        <span
                          class="cursor-help rounded border border-dashed border-sky-300/40 bg-sky-300/6 px-1.5 py-0.5 font-mono text-[10px] font-medium tabular-nums text-sky-300"
                        >
                          {{ tr('health.task.dynamicPreviewBadge', { delta: formatDynamicDeltaShort(runtimeMap.get(task.id)?.dynamicPreviewAddSec ?? 0) }) }}
                        </span>
                      </el-tooltip>
                      <el-tooltip
                        v-else-if="dynamicSchedule?.active && task.enabled && !runtimeMap.get(task.id)?.taskPaused && task.scheduleType !== 'daily'"
                        :content="tr('health.task.dynamicIdleTooltip')"
                        placement="top"
                      >
                        <span
                          class="cursor-help rounded border border-sky-300/25 bg-sky-300/8 px-1.5 py-0.5 text-[10px] font-medium text-sky-300"
                        >
                          {{ tr('health.task.dynamicIdleBadge') }}
                        </span>
                      </el-tooltip>
                    </div>
                    <p class="mt-0.5 truncate text-[11.5px] text-c-muted" :title="localizedTaskDesc(task, tr)">
                      {{ localizedTaskDesc(task, tr) || tr('health.task.descFallback') }}
                    </p>
                  </div>
                </div>

                <el-switch
                  :model-value="task.enabled"
                  size="small"
                  @change="(v: string | number | boolean) => toggleTaskEnabled(task, Boolean(v))"
                />
              </div>

              <!-- 倒计时主显示 -->
              <div class="mt-4 flex items-end justify-between gap-2">
                <div>
                  <div class="font-mono text-3xl font-semibold tracking-tight tabular-nums text-c-strong">
                    {{
                      !task.enabled
                        ? '--:--'
                        : formatHealthCountdown(runtimeMap.get(task.id)?.remainingSec ?? task.intervalMinutes * 60)
                    }}
                  </div>
                  <div class="mt-1 flex flex-wrap items-center gap-1.5 text-[11px] text-c-muted">
                    <span v-if="!task.enabled">{{ tr('health.task.disabled') }}</span>
                    <span v-else-if="runtimeMap.get(task.id)?.taskPaused" class="text-amber-400">{{ tr('health.task.paused') }}</span>
                    <span v-else-if="runtimeMap.get(task.id)?.snoozed" class="text-brand-400">
                      {{
                        tr('health.task.snoozing', {
                          current: runtimeMap.get(task.id)?.snoozeCount ?? 0,
                          max: settings?.maxSnoozeCount ?? 0,
                        })
                      }}
                    </span>
                    <span v-else-if="runtimeMap.get(task.id)?.nextTriggerAt">
                      {{ tr('health.task.nextAt', { time: runtimeMap.get(task.id)?.nextTriggerAt }) }}
                      <span
                        v-if="(runtimeMap.get(task.id)?.dynamicShiftSec ?? 0) > 0"
                        class="ml-1 font-medium text-sky-300"
                      >
                        · {{ tr('health.task.delayed', { delta: formatDynamicDeltaShort(runtimeMap.get(task.id)?.dynamicShiftSec ?? 0) }) }}
                      </span>
                      <span
                        v-else-if="(runtimeMap.get(task.id)?.dynamicPreviewAddSec ?? 0) > 0"
                        class="ml-1 text-sky-300"
                      >
                        · {{ tr('health.task.previewAfter', { source: localizedTaskName(runtimeMap.get(task.id)?.dynamicPreviewSource ?? ''), delta: formatDynamicDeltaShort(runtimeMap.get(task.id)?.dynamicPreviewAddSec ?? 0) }) }}
                      </span>
                    </span>
                    <span v-else>{{ tr('health.task.waiting') }}</span>
                  </div>
                </div>

                <div class="text-right text-[11px] text-c-muted">
                  <div class="font-medium text-c-secondary">
                    {{
                      task.scheduleType === 'daily'
                        ? tr('health.task.dailyAt', { times: `${task.dailyTimes.slice(0, 2).join(' / ')}${task.dailyTimes.length > 2 ? '…' : ''}` })
                        : tr('health.task.intervalEvery', { minutes: task.intervalMinutes })
                    }}
                  </div>
                  <div class="mt-0.5">
                    {{ tr('health.task.lockSnooze', { sec: task.lockDurationSec, min: task.snoozeMinutes }) }}
                  </div>
                </div>
              </div>

              <!-- 进度条 -->
              <div class="mt-3 h-1.5 w-full overflow-hidden rounded-full bg-c-fill">
                <div
                  class="h-full rounded-full transition-all duration-300"
                  :class="
                    runtimeMap.get(task.id)?.snoozed
                      ? 'bg-amber-400'
                      : (runtimeMap.get(task.id)?.dynamicShiftSec ?? 0) > 0
                        ? 'bg-sky-300'
                        : task.enabled
                          ? 'bg-brand-500'
                          : 'bg-c-placeholder'
                  "
                  :style="{
                    width: `${
                      task.enabled
                        ? countdownProgressPercent(
                            runtimeMap.get(task.id)?.remainingSec ?? task.intervalMinutes * 60,
                            runtimeMap.get(task.id)?.totalSec ?? task.intervalMinutes * 60,
                          )
                        : 0
                    }%`,
                  }"
                />
              </div>
            </div>

            <!-- 底部操作栏 -->
            <div class="mt-4 flex items-center justify-between border-t border-c-divider pt-2.5">
              <div class="flex items-center gap-1">
                <el-tooltip
                  :content="runtimeMap.get(task.id)?.taskPaused ? tr('health.task.resumeTip') : tr('health.task.pauseTip')"
                  placement="top"
                >
                  <button
                    type="button"
                    class="rounded-md px-2 py-1 text-xs text-c-secondary transition hover:bg-c-fill hover:text-c-strong disabled:opacity-40"
                    :disabled="!task.enabled"
                    @click="healthStore.toggleTaskPause(task.id, !!runtimeMap.get(task.id)?.taskPaused)"
                  >
                    {{ runtimeMap.get(task.id)?.taskPaused ? tr('health.task.resume') : tr('health.task.pause') }}
                  </button>
                </el-tooltip>
                <button
                  type="button"
                  class="rounded-md px-2 py-1 text-xs text-c-secondary transition hover:bg-c-fill hover:text-c-strong"
                  @click="healthStore.resetTask(task.id)"
                >
                  {{ tr('health.task.reset') }}
                </button>
                <button
                  type="button"
                  class="rounded-md px-2 py-1 text-xs font-medium text-brand-400 transition hover:bg-brand-500/10"
                  @click="healthStore.triggerNow(task.id, false, 0)"
                >
                  {{ tr('health.task.restNow') }}
                </button>
              </div>

              <button
                type="button"
                class="inline-flex items-center gap-1 rounded-md px-2 py-1 text-xs text-c-muted transition hover:bg-c-fill hover:text-c-strong"
                @click="openEditDialog(task)"
              >
                <el-icon :size="12"><EditPen /></el-icon>
                {{ tr('health.task.edit') }}
              </button>
            </div>
          </article>
        </div>
      </section>

      <!-- 底部洞察：近 7 天趋势 + 最近休息记录 -->
      <section v-if="snap" class="grid grid-cols-1 gap-4 lg:grid-cols-5">
        <div class="wb-card p-4 lg:col-span-3">
          <div class="flex items-center justify-between">
            <h2 class="wb-section-title">{{ tr('health.chart.title') }}</h2>
            <span class="text-[11px] text-c-muted">{{ tr('health.chart.legend') }}</span>
          </div>
          <div class="mt-2 h-[210px] w-full">
            <EChart :option="trendOption" />
          </div>
        </div>

        <div class="wb-card flex flex-col p-4 lg:col-span-2">
          <div class="flex items-center justify-between">
            <h2 class="wb-section-title">{{ tr('health.logs.title') }}</h2>
            <span class="text-[11px] text-c-muted">{{ tr('health.logs.snoozeToday', { count: snap.todayStats.totalSnooze }) }}</span>
          </div>
          <div v-if="!snap.recentLogs.length" class="grid flex-1 place-items-center py-8 text-xs text-c-placeholder">
            {{ tr('health.logs.empty') }}
          </div>
          <ul v-else class="mt-2.5 max-h-[210px] space-y-1.5 overflow-y-auto pr-1">
            <li
              v-for="item in snap.recentLogs"
              :key="item.id"
              class="flex items-center justify-between gap-2 rounded-lg border border-c-border-soft bg-c-surface px-2.5 py-2 text-xs"
            >
              <div class="min-w-0">
                <div class="flex items-center gap-1.5">
                  <span class="truncate font-medium text-c-strong">{{ localizedTaskName(item.taskTitle) }}</span>
                  <span
                    class="shrink-0 rounded px-1.5 py-0.5 text-[10px] font-medium"
                    :class="logKindMeta(item.kind).cls"
                  >
                    {{ logKindMeta(item.kind).label }}
                  </span>
                </div>
                <div class="mt-0.5 text-[11px] text-c-muted">
                  {{ formatLogTime(item.createdAt) }}
                </div>
              </div>
              <span class="shrink-0 font-mono text-[11px] tabular-nums text-c-secondary">
                {{ item.durationSec >= 60 ? `${Math.round(item.durationSec / 60)}m` : `${item.durationSec}s` }}
              </span>
            </li>
          </ul>
        </div>
      </section>
    </div>

    <!-- 新建 / 编辑任务弹窗 -->
    <el-dialog
      v-model="dialogVisible"
      :title="tr(taskForm.id ? 'health.dialog.editTitle' : 'health.dialog.createTitle')"
      width="520px"
      destroy-on-close
    >
      <el-form label-position="top" size="small" class="space-y-1">
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
          <el-form-item :label="tr('health.dialog.name')" class="sm:col-span-2">
            <el-input v-model="taskForm.title" maxlength="30" :placeholder="tr('health.dialog.namePh')" />
          </el-form-item>
          <el-form-item :label="tr('health.dialog.icon')">
            <el-select v-model="taskForm.icon" class="w-full">
              <el-option v-for="ic in HEALTH_TASK_ICONS" :key="ic.value" :label="tr(ic.labelKey)" :value="ic.value" />
            </el-select>
          </el-form-item>
        </div>

        <el-form-item :label="tr('health.dialog.restHint')">
          <el-input v-model="taskForm.desc" maxlength="80" :placeholder="tr('health.dialog.restHintPh')" />
        </el-form-item>

        <el-form-item :label="tr('health.dialog.schedule')">
          <el-radio-group v-model="taskForm.scheduleType">
            <el-radio-button value="interval">{{ tr('health.dialog.intervalMode') }}</el-radio-button>
            <el-radio-button value="daily">{{ tr('health.dialog.dailyMode') }}</el-radio-button>
          </el-radio-group>
        </el-form-item>

        <el-form-item v-if="taskForm.scheduleType === 'interval'" :label="tr('health.dialog.intervalMinutes')">
          <div class="flex w-full items-center gap-4 pt-2">
            <el-input-number
              v-model="taskForm.intervalMinutes"
              :min="1"
              :max="INTERVAL_MAX"
              class="!w-32 shrink-0"
            />
            <el-slider
              v-model="taskForm.intervalMinutes"
              :min="1"
              :max="INTERVAL_MAX"
              :step="1"
              :marks="INTERVAL_MARKS"
              class="interval-slider min-w-0 flex-1"
            />
          </div>
        </el-form-item>

        <el-form-item v-else :label="tr('health.dialog.dailyTimes')">
          <div class="w-full space-y-2">
            <div class="flex gap-2">
              <el-input
                v-model="dailyTimeInput"
                :placeholder="tr('health.dialog.timePh')"
                @keyup.enter="addDailyTime"
              />
              <el-button @click="addDailyTime">{{ tr('health.dialog.add') }}</el-button>
            </div>
            <div v-if="taskForm.dailyTimes.length" class="flex flex-wrap gap-1.5">
              <el-tag
                v-for="tm in taskForm.dailyTimes"
                :key="tm"
                closable
                size="small"
                @close="removeDailyTime(tm)"
              >
                {{ tm }}
              </el-tag>
            </div>
            <p v-else class="text-[11px] text-c-muted">{{ tr('health.dialog.noTimes') }}</p>
          </div>
        </el-form-item>

        <div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
          <el-form-item :label="tr('health.dialog.lockDuration')">
            <div class="w-full space-y-1.5">
              <el-input-number v-model="taskForm.lockDurationSec" :min="5" :max="600" class="!w-full" />
              <div class="flex flex-wrap gap-1">
                <button
                  v-for="sec in LOCK_DUR_PRESETS"
                  :key="sec"
                  type="button"
                  class="rounded border px-1.5 py-0.5 text-[10px] transition"
                  :class="
                    taskForm.lockDurationSec === sec
                      ? 'border-brand-400 bg-brand-500/12 font-medium text-brand-400'
                      : 'border-c-border text-c-muted hover:border-brand-400 hover:text-brand-400'
                  "
                  @click="taskForm.lockDurationSec = sec"
                >
                  {{ sec }}s
                </button>
              </div>
            </div>
          </el-form-item>
          <el-form-item :label="tr('health.dialog.preNotify')">
            <el-input-number v-model="taskForm.preNotifySec" :min="0" :max="60" class="!w-full" />
          </el-form-item>
          <el-form-item :label="tr('health.dialog.snoozeMinutes')">
            <el-input-number v-model="taskForm.snoozeMinutes" :min="1" :max="60" class="!w-full" />
          </el-form-item>
        </div>

        <div class="flex items-center justify-between rounded-lg border border-c-border-soft bg-c-surface px-3 py-2">
          <div>
            <div class="text-xs font-medium text-c-strong">{{ tr('health.dialog.autoReset') }}</div>
            <div class="text-[11px] text-c-muted">{{ tr('health.dialog.autoResetHint') }}</div>
          </div>
          <el-switch v-model="taskForm.autoResetOnIdle" />
        </div>
      </el-form>

      <template #footer>
        <div class="flex items-center justify-between">
          <div>
            <el-button
              v-if="taskForm.id && !taskForm.builtin"
              size="small"
              type="danger"
              plain
              @click="confirmDeleteTask(taskForm)"
            >
              <el-icon class="mr-1"><Delete /></el-icon>
              {{ tr('health.dialog.deleteTask') }}
            </el-button>
          </div>
          <div class="flex gap-2">
            <el-button size="small" @click="dialogVisible = false">{{ tr('common.cancel') }}</el-button>
            <el-button size="small" type="primary" :loading="savingTask" @click="submitTask">
              {{ tr('common.save') }}
            </el-button>
          </div>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.interval-slider :deep(.el-slider__marks-text) {
  top: -15px;
  margin-top: 0;
  font-size: 10px;
  line-height: 1;
  font-weight: 500;
  letter-spacing: 0.02em;
  font-variant-numeric: tabular-nums;
  color: var(--c-muted);
  pointer-events: none;
}
</style>

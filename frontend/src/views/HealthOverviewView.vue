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
  parseDailyTimesList,
  summarizeDynamicAdjustEvent,
} from '@/utils/health-rules'

const healthStore = useHealthStore()
const navStore = useNavigationStore()
const colors = useChartColors()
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
  if (!s) return { label: '初始化中', dot: 'bg-c-placeholder', text: 'text-c-muted' }
  if (s.activeLock) return { label: '锁屏休息中', dot: 'bg-brand-400 animate-pulse', text: 'text-brand-400' }
  if (s.systemLocked) return { label: '系统锁屏冻结', dot: 'bg-sky-400', text: 'text-sky-300' }
  if (s.paused) return { label: '已全局暂停', dot: 'bg-amber-400', text: 'text-amber-400' }
  if (s.isIdle) return { label: `空闲暂停 (${Math.floor(s.idleSeconds / 60)}m)`, dot: 'bg-violet-400', text: 'text-violet-300' }
  return { label: '守护运行中', dot: 'bg-emerald-500', text: 'text-emerald-400' }
})

const mediaModeLabel = computed(() => {
  const mode = settings.value?.lockMediaMode ?? HEALTH_DEFAULT_MEDIA_MODE
  return HEALTH_MEDIA_MODES.find((m) => m.value === mode)?.label ?? '暂停全部媒体'
})

const soundPresetLabel = computed(() => {
  const s = settings.value
  if (!s) return '清泉风铃'
  if (!s.soundEnabled) return '已静音'
  if (s.customSoundPath) return '自定义音频'
  return HEALTH_SOUND_PRESETS.find((p) => p.id === s.soundPreset)?.name ?? '清泉风铃'
})

const dynamicStrategyLabel = computed(() => {
  const key = dynamicSchedule.value?.strategy ?? settings.value?.dynamicSpacingStrategy ?? HEALTH_DEFAULT_DYNAMIC_STRATEGY
  return HEALTH_DYNAMIC_STRATEGIES.find((item) => item.value === key)?.label ?? '智能均衡'
})

const dynamicPolicyLabel = computed(() => {
  const ds = dynamicSchedule.value
  if (!settings.value?.enableDynamicSpacing) return '已关闭'
  if (ds?.active) {
    return `${ds.activeTaskCount} 项联动 · 间距 ${formatDynamicDuration(ds.safeGapSec)}`
  }
  return '待命（需 ≥2 项开启）'
})

const dynamicTooltipText = computed(() => {
  const ds = dynamicSchedule.value
  if (!ds || !ds.enabled) {
    return '动态错峰排程已关闭，可在「提醒设置」中开启以防止多闹钟连续打断。'
  }
  if (!ds.active) {
    return '当前活跃闹钟不足 2 项；同时开启 2 项及以上提醒后将自动激活多闹钟动态错峰联动。'
  }
  const minMin = Math.max(1, Math.round(ds.minIntervalSec / 60))
  const base = `动态错峰算法运行中（策略：${dynamicStrategyLabel.value}）：当前 ${ds.activeTaskCount} 个闹钟同时联动，最短周期 ${minMin} 分钟。任一休息完成后，剩余不足 ${formatDynamicDuration(ds.safeGapSec)} 的临近闹钟将结合休息时长与时间轴空隙自动追加合理时间，避免连环休息。`
  return ds.adjustCountSession > 0 ? `${base} 本次运行已自动避让 ${ds.adjustCountSession} 次。` : base
})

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

function openCreateDialog(): void {
  Object.assign(taskForm, {
    id: '',
    title: '',
    desc: '稍微停下脚步，让身体和思绪喘口气',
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
    ElMessage.warning('请输入有效时间格式 HH:mm（例如 11:00、16:30）')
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
    ElMessage.warning('请输入提醒名称')
    return
  }
  if (taskForm.scheduleType === 'daily' && taskForm.dailyTimes.length === 0) {
    ElMessage.warning('定点模式请至少添加一个 HH:mm 时间点')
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
      ElMessage.success(taskForm.id ? '已更新提醒配置' : '已添加自定义健康提醒')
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
    await ElMessageBox.confirm(`确定删除自定义提醒「${t.title}」吗？`, '删除提醒', {
      confirmButtonText: '删除',
      cancelButtonText: '取消',
      type: 'warning',
    })
  } catch {
    return
  }
  if (await healthStore.removeTask(t.id)) {
    dialogVisible.value = false
    ElMessage.success(`已删除「${t.title}」`)
  }
}

async function confirmRestoreDefaultTasks(): Promise<void> {
  const message = h('div', { class: 'space-y-2 text-xs leading-relaxed' }, [
    h('div', { class: 'text-c-secondary' }, '将内置 3 项闹钟恢复为初始推荐排程并重新计时：'),
    h(
      'ul',
      { class: 'space-y-1 rounded-lg border border-c-border-soft bg-c-surface px-3 py-2 font-mono text-[11.5px] tabular-nums' },
      HEALTH_DEFAULT_BUILTIN_TASKS.map((t) =>
        h(
          'li',
          { key: t.id },
          `${t.title}：每 ${t.intervalMinutes} 分钟 · 休息 ${t.lockDurationSec} 秒 · 预告 ${t.preNotifySec} 秒 · 推迟 ${t.snoozeMinutes} 分钟`,
        ),
      ),
    ),
    h('div', { class: 'text-[11px] text-c-muted' }, '保留自定义提醒、全局提醒设置与历史休息记录。'),
  ])
  try {
    await ElMessageBox.confirm(message, '恢复初始设置', {
      confirmButtonText: '确认恢复',
      cancelButtonText: '取消',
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
      return { label: '完成休息', cls: 'bg-emerald-500/12 text-emerald-400' }
    case 'snoozed':
      return { label: '推迟提醒', cls: 'bg-amber-500/12 text-amber-400' }
    default:
      return { label: '提前结束', cls: 'bg-c-fill text-c-muted' }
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
        name: '次数',
        minInterval: 1,
        nameTextStyle: { color: c.label, fontSize: 10 },
        axisLabel: { color: c.label, fontSize: 10 },
        splitLine: { lineStyle: { color: c.split, type: 'dashed' } },
      },
      {
        type: 'value',
        name: '专注(分)',
        nameTextStyle: { color: c.label, fontSize: 10 },
        axisLabel: { color: c.label, fontSize: 10 },
        splitLine: { show: false },
      },
    ],
    series: [
      {
        name: '完成休息',
        type: 'bar',
        barMaxWidth: 22,
        itemStyle: { color: c.palette[0], borderRadius: [4, 4, 0, 0] },
        data: pts.map((p) => p.totalRests),
      },
      {
        name: '活跃专注(分)',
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
            <span class="wb-eyebrow">HEALTH GUARD · 科学作息</span>
            <span class="inline-flex items-center gap-1.5 rounded-full border border-c-border bg-c-surface-2 px-2.5 py-0.5 text-[11px] font-medium" :class="statusMeta.text">
              <span class="h-1.5 w-1.5 rounded-full" :class="statusMeta.dot" />
              {{ statusMeta.label }}
            </span>
          </div>
          <h1 class="mt-1 font-display text-xl font-semibold tracking-tight text-c-strong">
            健康提醒
          </h1>
          <p class="mt-0.5 text-xs text-c-muted">
            后台精准排程久坐、补水与用眼休息，支持多闹钟动态错峰防连环休息、强制锁屏屏蔽键盘、媒体暂停与多提示音。
          </p>
        </div>

        <div class="flex flex-wrap items-center gap-2">
          <el-button
            size="small"
            :type="snap?.paused ? 'primary' : 'default'"
            @click="healthStore.toggleGlobalPause()"
          >
            <el-icon class="mr-1"><component :is="snap?.paused ? VideoPlay : VideoPause" /></el-icon>
            {{ snap?.paused ? '继续计时' : '全局暂停' }}
          </el-button>
          <el-button size="small" @click="healthStore.resetAll()">
            <el-icon class="mr-1"><RefreshLeft /></el-icon>
            全部重置
          </el-button>
          <el-button
            size="small"
            @click="healthStore.triggerNow('', true, 12)"
          >
            <el-icon class="mr-1"><Lock /></el-icon>
            体验锁屏 (12s)
          </el-button>
          <el-button size="small" type="primary" @click="openCreateDialog">
            <el-icon class="mr-1"><Plus /></el-icon>
            新建提醒
          </el-button>
          <el-button size="small" plain @click="openWorkbenchView('health-settings')">
            <el-icon class="mr-1"><Setting /></el-icon>
            提醒设置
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
            强制休息模式：
            <strong :class="settings.strictMode ? 'text-rose-400' : 'text-c-strong'">
              {{ settings.strictMode ? '已开启（全键盘屏蔽）' : '未开启' }}
            </strong>
          </span>
          <span class="text-c-divider">|</span>
          <span>
            锁屏媒体：<strong class="text-c-strong">{{ mediaModeLabel }}</strong>
          </span>
          <span class="text-c-divider">|</span>
          <span>
            最大推迟：
            <strong class="font-mono tabular-nums text-c-strong">
              {{ settings.maxSnoozeCount === 0 ? '禁止推迟' : `${settings.maxSnoozeCount} 次` }}
            </strong>
          </span>
          <span class="text-c-divider">|</span>
          <span>
            提示音：<strong class="text-c-strong">{{ soundPresetLabel }}</strong>
          </span>
          <span class="text-c-divider">|</span>
          <span class="inline-flex items-center gap-1.5">
            <span
              class="h-1.5 w-1.5 rounded-full"
              :class="dynamicSchedule?.active ? 'bg-sky-300' : 'bg-c-placeholder'"
            />
            动态闹钟：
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
            养生徽章 →
          </button>
          <button
            type="button"
            class="text-[11.5px] font-medium text-brand-400 hover:underline"
            @click="openWorkbenchView('health-settings')"
          >
            调整策略 →
          </button>
        </div>
      </section>

      <!-- 动态闹钟实时错峰横幅 -->
      <div
        v-if="healthStore.dynamicAdjustBanner"
        class="flex items-center justify-between gap-3 rounded-xl border border-sky-300/35 bg-sky-300/10 px-4 py-2.5 text-xs text-sky-300"
      >
        <div class="flex flex-wrap items-center gap-2">
          <span class="rounded bg-sky-300/15 px-1.5 py-0.5 text-[10.5px] font-semibold">动态闹钟</span>
          <span>{{ summarizeDynamicAdjustEvent(healthStore.dynamicAdjustBanner) }}</span>
        </div>
        <button
          type="button"
          class="shrink-0 rounded px-2 py-0.5 text-[11px] font-medium hover:bg-sky-300/20"
          @click="healthStore.dismissDynamicBanner()"
        >
          我知道了
        </button>
      </div>

      <!-- 空闲恢复横幅 -->
      <div
        v-if="healthStore.idleResetBanner"
        class="flex items-center justify-between gap-3 rounded-xl border border-violet-500/35 bg-violet-500/10 px-4 py-2.5 text-xs text-violet-300"
      >
        <span>
          检测到离开电脑 {{ Math.max(1, Math.round(healthStore.idleResetBanner.idleSeconds / 60)) }} 分钟，
          已自动重置并重新开始计时：{{ healthStore.idleResetBanner.resetTasks.join('、') }}
        </span>
        <button
          type="button"
          class="shrink-0 rounded px-2 py-0.5 text-[11px] font-medium hover:bg-violet-500/20"
          @click="healthStore.dismissIdleBanner()"
        >
          我知道了
        </button>
      </div>

      <!-- 错误提示 -->
      <el-alert v-if="healthStore.error" :title="healthStore.error" type="warning" show-icon :closable="false" />

      <!-- 今日 KPI 概览 -->
      <section v-if="snap" class="grid grid-cols-2 gap-3 lg:grid-cols-4">
        <div class="wb-card px-4 py-3.5">
          <div class="wb-label">今日久坐休息</div>
          <div class="mt-1.5 flex items-baseline gap-1.5">
            <span class="font-mono text-2xl font-semibold tabular-nums text-c-strong">
              {{ snap.todayStats.sitBreaks }}
            </span>
            <span class="text-xs text-c-muted">次</span>
          </div>
        </div>
        <div class="wb-card px-4 py-3.5">
          <div class="wb-label">今日补水喝水</div>
          <div class="mt-1.5 flex items-baseline gap-1.5">
            <span class="font-mono text-2xl font-semibold tabular-nums text-c-strong">
              {{ snap.todayStats.waterCups }}
            </span>
            <span class="text-xs text-c-muted">杯</span>
          </div>
        </div>
        <div class="wb-card px-4 py-3.5">
          <div class="wb-label">今日护眼放松</div>
          <div class="mt-1.5 flex items-baseline gap-1.5">
            <span class="font-mono text-2xl font-semibold tabular-nums text-c-strong">
              {{ snap.todayStats.eyeRests }}
            </span>
            <span class="text-xs text-c-muted">次</span>
          </div>
        </div>
        <div class="wb-card px-4 py-3.5">
          <div class="wb-label">今日活跃专注</div>
          <div class="mt-1.5 flex items-baseline gap-1.5">
            <span class="font-mono text-2xl font-semibold tabular-nums text-brand-400">
              {{ snap.todayStats.workMinutes }}
            </span>
            <span class="text-xs text-c-muted">分钟 · 累计休息 {{ snap.todayStats.totalRests }} 次</span>
          </div>
        </div>
      </section>

      <!-- 提醒任务卡片网格 -->
      <section class="space-y-2.5">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="flex flex-wrap items-center gap-2">
            <h2 class="wb-section-title flex items-center gap-1.5">
              <el-icon :size="14" class="text-brand-400"><AlarmClock /></el-icon>
              提醒排程（{{ tasks.length }} 项）
            </h2>
            <el-tooltip :content="dynamicTooltipText" placement="top" :show-after="200">
              <span
                v-if="dynamicSchedule?.active"
                class="inline-flex cursor-help items-center gap-1.5 rounded-full border border-sky-300/30 bg-sky-300/10 px-2.5 py-0.5 text-[11px] font-medium text-sky-300"
              >
                <span class="h-1.5 w-1.5 rounded-full bg-sky-300 animate-pulse" />
                动态闹钟 · {{ dynamicSchedule.activeTaskCount }} 项联动 · 安全间距 {{ formatDynamicDuration(dynamicSchedule.safeGapSec) }}
              </span>
              <span
                v-else-if="dynamicSchedule?.enabled"
                class="inline-flex cursor-help items-center gap-1 rounded-full border border-c-border bg-c-surface px-2 py-0.5 text-[10.5px] text-c-muted"
              >
                动态闹钟 · 待命（开启 ≥2 项自动联动）
              </span>
            </el-tooltip>
          </div>
          <div class="flex flex-wrap items-center gap-2.5">
            <span class="text-[11px] text-c-muted">
              <template v-if="dynamicSchedule?.adjustCountSession">
                已动态错峰 {{ dynamicSchedule.adjustCountSession }} 次 ·
              </template>
              所有倒计时由 Go 后台驱动，最小化至系统托盘仍准时触发
            </span>
            <el-tooltip
              content="将久坐(40m/180s)、喝水(60m/30s)、护眼(20m/30s)恢复为严格健康推荐排程（保留自定义提醒与历史记录）"
              placement="top"
            >
              <button
                type="button"
                class="inline-flex items-center gap-1 rounded-md border border-c-border bg-c-surface px-2 py-1 text-[11px] font-medium text-c-secondary transition hover:border-brand-400/60 hover:text-brand-400"
                @click="confirmRestoreDefaultTasks"
              >
                <el-icon :size="12"><RefreshRight /></el-icon>
                恢复初始设置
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
                      <h3 class="truncate text-sm font-semibold text-c-strong">{{ task.title }}</h3>
                      <span
                        v-if="!task.builtin"
                        class="rounded bg-c-fill px-1.5 py-0.5 text-[10px] text-c-muted"
                      >
                        自定义
                      </span>
                      <el-tooltip
                        v-if="task.enabled && (runtimeMap.get(task.id)?.dynamicShiftSec ?? 0) > 0"
                        :content="runtimeMap.get(task.id)?.dynamicReason || '已由动态错峰算法自动追加时间'"
                        placement="top"
                      >
                        <span
                          class="cursor-help rounded border border-sky-300/35 bg-sky-300/12 px-1.5 py-0.5 font-mono text-[10px] font-semibold tabular-nums text-sky-300"
                        >
                          动态 {{ formatDynamicDeltaShort(runtimeMap.get(task.id)?.dynamicShiftSec ?? 0) }}
                        </span>
                      </el-tooltip>
                      <el-tooltip
                        v-else-if="task.enabled && (runtimeMap.get(task.id)?.dynamicPreviewAddSec ?? 0) > 0"
                        :content="`${runtimeMap.get(task.id)?.dynamicPreviewSource} 休息完成后本项将过近，动态闹钟届时预计自动追加 ${formatDynamicDeltaShort(runtimeMap.get(task.id)?.dynamicPreviewAddSec ?? 0)} 以避免连环休息`"
                        placement="top"
                      >
                        <span
                          class="cursor-help rounded border border-dashed border-sky-300/40 bg-sky-300/6 px-1.5 py-0.5 font-mono text-[10px] font-medium tabular-nums text-sky-300"
                        >
                          预计错峰 {{ formatDynamicDeltaShort(runtimeMap.get(task.id)?.dynamicPreviewAddSec ?? 0) }}
                        </span>
                      </el-tooltip>
                      <el-tooltip
                        v-else-if="dynamicSchedule?.active && task.enabled && !runtimeMap.get(task.id)?.taskPaused && task.scheduleType !== 'daily'"
                        content="已加入动态闹钟多任务联动：其他提醒完成休息后若本项临近，将自动动态追加合理时间"
                        placement="top"
                      >
                        <span
                          class="cursor-help rounded border border-sky-300/25 bg-sky-300/8 px-1.5 py-0.5 text-[10px] font-medium text-sky-300"
                        >
                          动态
                        </span>
                      </el-tooltip>
                    </div>
                    <p class="mt-0.5 truncate text-[11.5px] text-c-muted" :title="task.desc">
                      {{ task.desc || '定时提醒，科学休息' }}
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
                    <span v-if="!task.enabled">已停用</span>
                    <span v-else-if="runtimeMap.get(task.id)?.taskPaused" class="text-amber-400">单任务已暂停</span>
                    <span v-else-if="runtimeMap.get(task.id)?.snoozed" class="text-brand-400">
                      推迟中 · 已用 {{ runtimeMap.get(task.id)?.snoozeCount ?? 0 }}/{{ settings?.maxSnoozeCount ?? 0 }} 次
                    </span>
                    <span v-else-if="runtimeMap.get(task.id)?.nextTriggerAt">
                      预计 {{ runtimeMap.get(task.id)?.nextTriggerAt }} 触发
                      <span
                        v-if="(runtimeMap.get(task.id)?.dynamicShiftSec ?? 0) > 0"
                        class="ml-1 font-medium text-sky-300"
                      >
                        · 已顺延 {{ formatDynamicDeltaShort(runtimeMap.get(task.id)?.dynamicShiftSec ?? 0) }}
                      </span>
                      <span
                        v-else-if="(runtimeMap.get(task.id)?.dynamicPreviewAddSec ?? 0) > 0"
                        class="ml-1 text-sky-300"
                      >
                        · {{ runtimeMap.get(task.id)?.dynamicPreviewSource }}后预计 {{ formatDynamicDeltaShort(runtimeMap.get(task.id)?.dynamicPreviewAddSec ?? 0) }}
                      </span>
                    </span>
                    <span v-else>等待恢复计时</span>
                  </div>
                </div>

                <div class="text-right text-[11px] text-c-muted">
                  <div class="font-medium text-c-secondary">
                    {{
                      task.scheduleType === 'daily'
                        ? `定点 ${task.dailyTimes.slice(0, 2).join(' / ')}${task.dailyTimes.length > 2 ? '…' : ''}`
                        : `每 ${task.intervalMinutes} 分钟`
                    }}
                  </div>
                  <div class="mt-0.5">锁屏 {{ task.lockDurationSec }}s · 推迟 {{ task.snoozeMinutes }}m</div>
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
                  :content="runtimeMap.get(task.id)?.taskPaused ? '恢复该任务' : '暂停该任务'"
                  placement="top"
                >
                  <button
                    type="button"
                    class="rounded-md px-2 py-1 text-xs text-c-secondary transition hover:bg-c-fill hover:text-c-strong disabled:opacity-40"
                    :disabled="!task.enabled"
                    @click="healthStore.toggleTaskPause(task.id, !!runtimeMap.get(task.id)?.taskPaused)"
                  >
                    {{ runtimeMap.get(task.id)?.taskPaused ? '恢复' : '暂停' }}
                  </button>
                </el-tooltip>
                <button
                  type="button"
                  class="rounded-md px-2 py-1 text-xs text-c-secondary transition hover:bg-c-fill hover:text-c-strong"
                  @click="healthStore.resetTask(task.id)"
                >
                  重置
                </button>
                <button
                  type="button"
                  class="rounded-md px-2 py-1 text-xs font-medium text-brand-400 transition hover:bg-brand-500/10"
                  @click="healthStore.triggerNow(task.id, false, 0)"
                >
                  立即休息
                </button>
              </div>

              <button
                type="button"
                class="inline-flex items-center gap-1 rounded-md px-2 py-1 text-xs text-c-muted transition hover:bg-c-fill hover:text-c-strong"
                @click="openEditDialog(task)"
              >
                <el-icon :size="12"><EditPen /></el-icon>
                编辑
              </button>
            </div>
          </article>
        </div>
      </section>

      <!-- 底部洞察：近 7 天趋势 + 最近休息记录 -->
      <section v-if="snap" class="grid grid-cols-1 gap-4 lg:grid-cols-5">
        <div class="wb-card p-4 lg:col-span-3">
          <div class="flex items-center justify-between">
            <h2 class="wb-section-title">近 7 日休息与活跃专注趋势</h2>
            <span class="text-[11px] text-c-muted">柱状：完成休息次数 · 折线：专注分钟</span>
          </div>
          <div class="mt-2 h-[210px] w-full">
            <EChart :option="trendOption" />
          </div>
        </div>

        <div class="wb-card flex flex-col p-4 lg:col-span-2">
          <div class="flex items-center justify-between">
            <h2 class="wb-section-title">最近记录</h2>
            <span class="text-[11px] text-c-muted">今日推迟 {{ snap.todayStats.totalSnooze }} 次</span>
          </div>
          <div v-if="!snap.recentLogs.length" class="grid flex-1 place-items-center py-8 text-xs text-c-placeholder">
            暂无休息记录，完成首次休息后将自动记录在此
          </div>
          <ul v-else class="mt-2.5 max-h-[210px] space-y-1.5 overflow-y-auto pr-1">
            <li
              v-for="item in snap.recentLogs"
              :key="item.id"
              class="flex items-center justify-between gap-2 rounded-lg border border-c-border-soft bg-c-surface px-2.5 py-2 text-xs"
            >
              <div class="min-w-0">
                <div class="flex items-center gap-1.5">
                  <span class="truncate font-medium text-c-strong">{{ item.taskTitle }}</span>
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
      :title="taskForm.id ? '编辑健康提醒' : '新建自定义健康提醒'"
      width="520px"
      destroy-on-close
    >
      <el-form label-position="top" size="small" class="space-y-1">
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
          <el-form-item label="提醒名称" class="sm:col-span-2">
            <el-input v-model="taskForm.title" maxlength="30" placeholder="例如：肩颈拉伸 / 泡脚提醒" />
          </el-form-item>
          <el-form-item label="图标">
            <el-select v-model="taskForm.icon" class="w-full">
              <el-option v-for="ic in HEALTH_TASK_ICONS" :key="ic.value" :label="ic.label" :value="ic.value" />
            </el-select>
          </el-form-item>
        </div>

        <el-form-item label="休息提示语">
          <el-input v-model="taskForm.desc" maxlength="80" placeholder="锁屏界面上展示的温馨提醒文案" />
        </el-form-item>

        <el-form-item label="调度方式">
          <el-radio-group v-model="taskForm.scheduleType">
            <el-radio-button value="interval">按间隔循环</el-radio-button>
            <el-radio-button value="daily">每日定点 (HH:mm)</el-radio-button>
          </el-radio-group>
        </el-form-item>

        <el-form-item v-if="taskForm.scheduleType === 'interval'" label="提醒间隔（分钟）">
          <el-input-number v-model="taskForm.intervalMinutes" :min="1" :max="720" />
        </el-form-item>

        <el-form-item v-else label="每日定点时间（可添加多个 HH:mm）">
          <div class="w-full space-y-2">
            <div class="flex gap-2">
              <el-input
                v-model="dailyTimeInput"
                placeholder="例如 11:00 或 16:30"
                @keyup.enter="addDailyTime"
              />
              <el-button @click="addDailyTime">添加</el-button>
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
            <p v-else class="text-[11px] text-c-muted">暂未添加时间点</p>
          </div>
        </el-form-item>

        <div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
          <el-form-item label="锁屏时长（秒）">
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
          <el-form-item label="提前预告（秒）">
            <el-input-number v-model="taskForm.preNotifySec" :min="0" :max="60" class="!w-full" />
          </el-form-item>
          <el-form-item label="单次推迟（分钟）">
            <el-input-number v-model="taskForm.snoozeMinutes" :min="1" :max="60" class="!w-full" />
          </el-form-item>
        </div>

        <div class="flex items-center justify-between rounded-lg border border-c-border-soft bg-c-surface px-3 py-2">
          <div>
            <div class="text-xs font-medium text-c-strong">空闲/系统锁屏时自动重置本任务</div>
            <div class="text-[11px] text-c-muted">离开电脑超过空闲阈值后重新计算本轮倒计时</div>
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
              删除任务
            </el-button>
          </div>
          <div class="flex gap-2">
            <el-button size="small" @click="dialogVisible = false">取消</el-button>
            <el-button size="small" type="primary" :loading="savingTask" @click="submitTask">
              保存
            </el-button>
          </div>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

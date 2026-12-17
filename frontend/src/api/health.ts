/**
 * 健康管理数据访问层：Wails 运行时全部经由 Go 绑定调用 internal/health，
 * 浏览器独立预览模式提供本地实时模拟（含倒计时、锁屏、最大推迟次数、强制模式与 Web Audio 3 款提示音）。
 */
import {
  HealthCompleteActiveLock,
  HealthDeleteTask,
  HealthEmergencyUnlock,
  HealthGetSnapshot,
  HealthPauseTask,
  HealthPickBgImage,
  HealthPickSoundFile,
  HealthPreviewSound,
  HealthResetAll,
  HealthResetTask,
  HealthRestoreDefaultTasks,
  HealthResumeTask,
  HealthSaveTask,
  HealthSetPaused,
  HealthSnoozeActiveLock,
  HealthTriggerNow,
  HealthUpdateSettings,
} from '../../wailsjs/go/app/App'
import { health as GoHealthModels } from '../../wailsjs/go/models'
import { EventsOn } from '../../wailsjs/runtime/runtime'
import { isWailsRuntime } from '@/api/backend'
import type {
  HealthActiveLock,
  HealthDynamicAdjustEvent,
  HealthDynamicAdjustmentItem,
  HealthIdleResetEvent,
  HealthPreNotifyEvent,
  HealthSettings,
  HealthSnapshot,
  HealthSoundPresetId,
  HealthTaskConfig,
} from '@/types/health'
import {
  HEALTH_DEFAULT_BUILTIN_TASKS,
  HEALTH_DEFAULT_DYNAMIC_STRATEGY,
  HEALTH_SOUND_PRESETS,
  computeDailyNext,
  estimateDynamicSafeGapSec,
  formatDynamicDuration,
} from '@/utils/health-rules'
import { playWebAudioPreset } from '@/utils/health-sound'

export interface HealthEventHandlers {
  onState?: (snap: HealthSnapshot) => void
  onPreNotify?: (ev: HealthPreNotifyEvent) => void
  onLockStart?: (lock: HealthActiveLock) => void
  onLockTick?: (lock: HealthActiveLock) => void
  onLockEnd?: () => void
  onDynamicAdjust?: (ev: HealthDynamicAdjustEvent) => void
  onIdleReset?: (ev: HealthIdleResetEvent) => void
  onPauseLocalMedia?: (mode: string) => void
}

// ---------------------------------------------------------------------------
// 浏览器预览模式内存模拟器（仅 !isWailsRuntime() 时启用）
// ---------------------------------------------------------------------------

function buildPreviewSnapshot(): HealthSnapshot {
  const today = new Date()
  const fmtDay = (d: Date) =>
    `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
  const trend7Days = Array.from({ length: 7 }, (_, i) => {
    const d = new Date(today)
    d.setDate(d.getDate() - (6 - i))
    return {
      day: fmtDay(d),
      totalRests: i === 6 ? 5 : 4 + ((i * 3) % 5),
      workMinutes: i === 6 ? 145 : 220 + ((i * 47) % 180),
    }
  })
  const day = fmtDay(today)
  return {
    config: {
      tasks: HEALTH_DEFAULT_BUILTIN_TASKS.map((t) => ({ ...t, dailyTimes: [...t.dailyTimes] })),
      settings: {
        strictMode: false,
        allowStrictSnooze: false,
        autoUnlock: true,
        lockMediaMode: 'all',
        maxSnoozeCount: 2,
        enableMerge: true,
        mergeThresholdSec: 60,
        enableDynamicSpacing: true,
        dynamicSpacingStrategy: HEALTH_DEFAULT_DYNAMIC_STRATEGY,
        resetOnIdle: true,
        idleThresholdSec: 300,
        soundEnabled: true,
        soundPreset: 'chime',
        soundVolume: 80,
        customSoundPath: '',
        lockBgImagePath: '',
        preNotifyToast: true,
      },
    },
    runtimes: [
      { id: 'sit', remainingSec: 12 * 60 + 40, totalSec: 40 * 60, enabled: true, taskPaused: false, snoozed: false, snoozeRemaining: 0, snoozeCount: 0, nextTriggerAt: '10:35', dynamicShiftSec: 0, dynamicShiftCount: 0, dynamicReason: '', dynamicPreviewAddSec: 360, dynamicPreviewSource: '护眼提醒' },
      { id: 'water', remainingSec: 41 * 60 + 5, totalSec: 60 * 60, enabled: true, taskPaused: false, snoozed: false, snoozeRemaining: 0, snoozeCount: 0, nextTriggerAt: '10:52', dynamicShiftSec: 0, dynamicShiftCount: 0, dynamicReason: '', dynamicPreviewAddSec: 0, dynamicPreviewSource: '' },
      { id: 'eye', remainingSec: 8 * 60 + 42, totalSec: 20 * 60, enabled: true, taskPaused: false, snoozed: false, snoozeRemaining: 0, snoozeCount: 0, nextTriggerAt: '10:19', dynamicShiftSec: 0, dynamicShiftCount: 0, dynamicReason: '', dynamicPreviewAddSec: 0, dynamicPreviewSource: '' },
    ],
    paused: false,
    systemLocked: false,
    isIdle: false,
    idleSeconds: 0,
    activeLock: null,
    dynamicSchedule: {
      enabled: true,
      active: true,
      strategy: HEALTH_DEFAULT_DYNAMIC_STRATEGY,
      activeTaskCount: 3,
      minIntervalSec: 20 * 60,
      safeGapSec: 440,
      adjustCountSession: 0,
      lastEvent: null,
    },
    todayStats: {
      day,
      sitBreaks: 2,
      waterCups: 1,
      eyeRests: 2,
      customRests: 0,
      totalRests: 5,
      totalSnooze: 1,
      workMinutes: 145,
    },
    trend7Days,
    recentLogs: [
      { id: 3, day, taskId: 'eye', taskTitle: '护眼提醒', taskIcon: 'eye', kind: 'completed', durationSec: 20, createdAt: Math.floor(Date.now() / 1000) - 900 },
      { id: 2, day, taskId: 'sit', taskTitle: '久坐提醒', taskIcon: 'sit', kind: 'completed', durationSec: 180, createdAt: Math.floor(Date.now() / 1000) - 2600 },
      { id: 1, day, taskId: 'water', taskTitle: '喝水提醒', taskIcon: 'water', kind: 'snoozed', durationSec: 300, createdAt: Math.floor(Date.now() / 1000) - 3400 },
    ],
    soundPresets: [...HEALTH_SOUND_PRESETS],
    capabilities: {
      platform: 'browser-preview',
      keyboardHookSupported: true,
      multiMonitorSupported: true,
      mediaControlSupported: true,
      idleDetectionSupported: true,
      sessionLockSupported: true,
      nativeAudioSupported: true,
    },
  }
}

let previewState: HealthSnapshot | null = null
let previewTimer: number | null = null
const previewListeners = new Set<HealthEventHandlers>()

function ensurePreviewState(): HealthSnapshot {
  if (!previewState) {
    previewState = buildPreviewSnapshot()
  }
  return previewState
}

function clonePreview(): HealthSnapshot {
  return JSON.parse(JSON.stringify(ensurePreviewState())) as HealthSnapshot
}

function formatHHMM(offsetSec: number): string {
  const target = new Date(Date.now() + Math.max(0, offsetSec) * 1000)
  return `${String(target.getHours()).padStart(2, '0')}:${String(target.getMinutes()).padStart(2, '0')}`
}

function refreshPreviewDynamicState(st: HealthSnapshot): void {
  const s = st.config.settings
  const active = st.runtimes
    .map((rt) => ({ rt, task: st.config.tasks.find((t) => t.id === rt.id) }))
    .filter((x): x is { rt: typeof st.runtimes[number]; task: HealthTaskConfig } => !!x.task && x.rt.enabled && !x.rt.taskPaused)

  let minIntervalSec = 0
  let soonest: { rt: typeof st.runtimes[number]; task: HealthTaskConfig } | null = null
  for (const item of active) {
    if (item.task.scheduleType !== 'daily') {
      const iv = Math.max(60, item.task.intervalMinutes * 60)
      if (minIntervalSec === 0 || iv < minIntervalSec) minIntervalSec = iv
    }
    if (!soonest || item.rt.remainingSec < soonest.rt.remainingSec) soonest = item
  }

  const isActive = s.enableDynamicSpacing && active.length >= 2 && minIntervalSec > 0
  const safeGapSec = isActive
    ? estimateDynamicSafeGapSec(minIntervalSec, soonest?.task.lockDurationSec ?? 20, s.dynamicSpacingStrategy)
    : 0
  st.dynamicSchedule = {
    ...st.dynamicSchedule,
    enabled: s.enableDynamicSpacing,
    active: isActive,
    strategy: s.dynamicSpacingStrategy,
    activeTaskCount: active.length,
    minIntervalSec,
    safeGapSec,
  }

  for (const rt of st.runtimes) {
    rt.dynamicPreviewAddSec = 0
    rt.dynamicPreviewSource = ''
  }
  if (!isActive || !soonest) return

  const adv = Math.max(0, soonest.rt.remainingSec)
  for (const item of active) {
    if (item.task.id === soonest.task.id || item.task.scheduleType === 'daily') continue
    const remAfter = Math.max(0, item.rt.remainingSec - adv)
    if (remAfter > 0 && remAfter < safeGapSec) {
      const rawAdd = Math.max(60, Math.round((safeGapSec - remAfter + 60) / 60) * 60)
      item.rt.dynamicPreviewAddSec = Math.min(rawAdd, Math.floor(item.task.intervalMinutes * 60 * 0.35))
      item.rt.dynamicPreviewSource = soonest.task.title
    }
  }
}

function emitPreviewState(): void {
  const st = ensurePreviewState()
  refreshPreviewDynamicState(st)
  const snap = clonePreview()
  for (const h of previewListeners) h.onState?.(snap)
}

function ensurePreviewTicker(): void {
  if (previewTimer !== null || typeof window === 'undefined') return
  previewTimer = window.setInterval(() => {
    const st = ensurePreviewState()
    if (st.activeLock) {
      if (st.activeLock.remainingSec > 0) {
        st.activeLock.remainingSec -= 1
      }
      if (st.activeLock.remainingSec <= 0) {
        if (st.config.settings.autoUnlock) {
          finishPreviewLock(false)
          return
        }
        st.activeLock.waitingConfirm = true
      }
      const lockCopy = JSON.parse(JSON.stringify(st.activeLock)) as HealthActiveLock
      for (const h of previewListeners) h.onLockTick?.(lockCopy)
      emitPreviewState()
      return
    }
    if (st.paused) return
    for (const rt of st.runtimes) {
      if (!rt.enabled || rt.taskPaused) continue
      if (rt.remainingSec > 0) rt.remainingSec -= 1
      if (rt.snoozed) rt.snoozeRemaining = rt.remainingSec
    }
    emitPreviewState()
  }, 1000)
}

function finishPreviewLock(snoozed: boolean): void {
  const st = ensurePreviewState()
  const lock = st.activeLock
  if (!lock) return
  if (!snoozed) {
    const rt = st.runtimes.find((r) => r.id === lock.primaryTaskId)
    const task = st.config.tasks.find((t) => t.id === lock.primaryTaskId)
    if (rt && task) {
      rt.remainingSec = task.intervalMinutes * 60
      rt.totalSec = task.intervalMinutes * 60
      rt.snoozed = false
      rt.snoozeRemaining = 0
      rt.snoozeCount = 0
      rt.dynamicShiftSec = 0
      rt.dynamicShiftCount = 0
      rt.dynamicReason = ''
    }
    if (st.config.settings.enableDynamicSpacing) {
      refreshPreviewDynamicState(st)
      const safeGap = st.dynamicSchedule.safeGapSec
      if (st.dynamicSchedule.active && safeGap > 0) {
        const adjustments: HealthDynamicAdjustmentItem[] = []
        for (const otherRt of st.runtimes) {
          if (otherRt.id === lock.primaryTaskId || !otherRt.enabled || otherRt.taskPaused) continue
          const otherTask = st.config.tasks.find((t) => t.id === otherRt.id)
          if (!otherTask || otherTask.scheduleType === 'daily') continue
          if (otherRt.remainingSec < safeGap) {
            const oldRem = otherRt.remainingSec
            const maxAdd = Math.min(900, Math.floor(otherTask.intervalMinutes * 60 * 0.35), Math.max(0, otherTask.intervalMinutes * 60 - oldRem))
            const added = Math.min(maxAdd, Math.max(60, Math.round((safeGap - oldRem + 60) / 60) * 60))
            if (added >= 30) {
              otherRt.remainingSec += added
              otherRt.nextTriggerAt = formatHHMM(otherRt.remainingSec)
              otherRt.dynamicShiftSec += added
              otherRt.dynamicShiftCount += 1
              otherRt.dynamicReason = `${lock.title} 休息后原仅剩 ${formatDynamicDuration(oldRem)}，动态错峰自动追加 +${formatDynamicDuration(added)}`
              adjustments.push({
                taskId: otherTask.id,
                taskTitle: otherTask.title,
                taskIcon: otherTask.icon,
                oldRemainingSec: oldRem,
                addedSec: added,
                newRemainingSec: otherRt.remainingSec,
                nextTriggerAt: otherRt.nextTriggerAt,
                safeGapSec: safeGap,
              })
            }
          }
        }
        if (adjustments.length > 0) {
          const ev: HealthDynamicAdjustEvent = {
            triggerTaskIds: [...lock.mergedTaskIds],
            triggerTitle: lock.title,
            restDurationSec: lock.totalSec,
            safeGapSec: safeGap,
            activeTaskCount: st.dynamicSchedule.activeTaskCount,
            adjustments,
            createdAt: Math.floor(Date.now() / 1000),
          }
          st.dynamicSchedule.adjustCountSession += 1
          st.dynamicSchedule.lastEvent = ev
          for (const h of previewListeners) h.onDynamicAdjust?.(ev)
        }
      }
    }
    st.todayStats.totalRests += 1
    if (lock.primaryTaskId === 'sit') st.todayStats.sitBreaks += 1
    else if (lock.primaryTaskId === 'water') st.todayStats.waterCups += 1
    else if (lock.primaryTaskId === 'eye') st.todayStats.eyeRests += 1
    else st.todayStats.customRests += 1
    st.recentLogs.unshift({
      id: Date.now(),
      day: st.todayStats.day,
      taskId: lock.primaryTaskId,
      taskTitle: lock.title,
      taskIcon: lock.icon,
      kind: 'completed',
      durationSec: lock.totalSec,
      createdAt: Math.floor(Date.now() / 1000),
    })
  }
  st.activeLock = null
  for (const h of previewListeners) h.onLockEnd?.()
  emitPreviewState()
}

// ---------------------------------------------------------------------------
// 公共 API（Wails 运行时调用 Go，预览态走本地模拟）
// ---------------------------------------------------------------------------

export async function fetchHealthSnapshot(): Promise<HealthSnapshot> {
  if (!isWailsRuntime()) {
    ensurePreviewTicker()
    return clonePreview()
  }
  const raw = await HealthGetSnapshot()
  return raw as unknown as HealthSnapshot
}

export async function updateHealthSettings(settings: HealthSettings): Promise<HealthSnapshot> {
  if (!isWailsRuntime()) {
    const st = ensurePreviewState()
    st.config.settings = { ...st.config.settings, ...settings }
    emitPreviewState()
    return clonePreview()
  }
  const payload = GoHealthModels.Settings.createFrom(settings)
  const raw = await HealthUpdateSettings(payload)
  return raw as unknown as HealthSnapshot
}

export async function saveHealthTask(task: HealthTaskConfig): Promise<HealthSnapshot> {
  if (!isWailsRuntime()) {
    const st = ensurePreviewState()
    const id = task.id || `custom-${Date.now()}`
    const nextTask: HealthTaskConfig = { ...task, id }
    const idx = st.config.tasks.findIndex((t) => t.id === id)
    const calcInitialTiming = (t: HealthTaskConfig) => {
      if (t.scheduleType === 'daily' && t.dailyTimes.length > 0) {
        const next = computeDailyNext(t.dailyTimes)
        return { remainingSec: next.remainingSec, totalSec: 24 * 3600, nextTriggerAt: next.nextTriggerAt }
      }
      const totalSec = t.intervalMinutes * 60
      const target = new Date(Date.now() + totalSec * 1000)
      const nextTriggerAt = `${String(target.getHours()).padStart(2, '0')}:${String(target.getMinutes()).padStart(2, '0')}`
      return { remainingSec: totalSec, totalSec, nextTriggerAt }
    }
    const timing = calcInitialTiming(nextTask)
    if (idx >= 0) {
      st.config.tasks[idx] = nextTask
      const rt = st.runtimes.find((r) => r.id === id)
      if (rt) {
        rt.enabled = nextTask.enabled
        rt.totalSec = timing.totalSec
        rt.remainingSec = timing.remainingSec
        rt.nextTriggerAt = timing.nextTriggerAt
      }
    } else {
      st.config.tasks.push(nextTask)
      st.runtimes.push({
        id,
        remainingSec: timing.remainingSec,
        totalSec: timing.totalSec,
        enabled: nextTask.enabled,
        taskPaused: false,
        snoozed: false,
        snoozeRemaining: 0,
        snoozeCount: 0,
        nextTriggerAt: timing.nextTriggerAt,
        dynamicShiftSec: 0,
        dynamicShiftCount: 0,
        dynamicReason: '',
        dynamicPreviewAddSec: 0,
        dynamicPreviewSource: '',
      })
    }
    emitPreviewState()
    return clonePreview()
  }
  const payload = GoHealthModels.TaskConfig.createFrom(task)
  const raw = await HealthSaveTask(payload)
  return raw as unknown as HealthSnapshot
}

export async function deleteHealthTask(taskId: string): Promise<HealthSnapshot> {
  if (!isWailsRuntime()) {
    const st = ensurePreviewState()
    const target = st.config.tasks.find((t) => t.id === taskId)
    if (target?.builtin) throw new Error('内置健康提醒任务不可删除，可选择停用')
    st.config.tasks = st.config.tasks.filter((t) => t.id !== taskId)
    st.runtimes = st.runtimes.filter((r) => r.id !== taskId)
    emitPreviewState()
    return clonePreview()
  }
  const raw = await HealthDeleteTask(taskId)
  return raw as unknown as HealthSnapshot
}

export async function setHealthPaused(paused: boolean): Promise<HealthSnapshot> {
  if (!isWailsRuntime()) {
    const st = ensurePreviewState()
    st.paused = paused
    emitPreviewState()
    return clonePreview()
  }
  const raw = await HealthSetPaused(paused)
  return raw as unknown as HealthSnapshot
}

export async function pauseHealthTask(taskId: string): Promise<HealthSnapshot> {
  if (!isWailsRuntime()) {
    const st = ensurePreviewState()
    const rt = st.runtimes.find((r) => r.id === taskId)
    if (rt) rt.taskPaused = true
    emitPreviewState()
    return clonePreview()
  }
  const raw = await HealthPauseTask(taskId)
  return raw as unknown as HealthSnapshot
}

export async function resumeHealthTask(taskId: string): Promise<HealthSnapshot> {
  if (!isWailsRuntime()) {
    const st = ensurePreviewState()
    const rt = st.runtimes.find((r) => r.id === taskId)
    if (rt) rt.taskPaused = false
    emitPreviewState()
    return clonePreview()
  }
  const raw = await HealthResumeTask(taskId)
  return raw as unknown as HealthSnapshot
}

export async function resetHealthTask(taskId: string): Promise<HealthSnapshot> {
  if (!isWailsRuntime()) {
    const st = ensurePreviewState()
    const task = st.config.tasks.find((t) => t.id === taskId)
    const rt = st.runtimes.find((r) => r.id === taskId)
    if (task && rt) {
      rt.remainingSec = task.intervalMinutes * 60
      rt.totalSec = task.intervalMinutes * 60
      rt.snoozed = false
      rt.snoozeRemaining = 0
      rt.snoozeCount = 0
      rt.dynamicShiftSec = 0
      rt.dynamicShiftCount = 0
      rt.dynamicReason = ''
    }
    emitPreviewState()
    return clonePreview()
  }
  const raw = await HealthResetTask(taskId)
  return raw as unknown as HealthSnapshot
}

export async function resetAllHealthTasks(): Promise<HealthSnapshot> {
  if (!isWailsRuntime()) {
    const st = ensurePreviewState()
    for (const task of st.config.tasks) {
      const rt = st.runtimes.find((r) => r.id === task.id)
      if (rt) {
        rt.remainingSec = task.intervalMinutes * 60
        rt.totalSec = task.intervalMinutes * 60
        rt.snoozed = false
        rt.snoozeRemaining = 0
        rt.snoozeCount = 0
        rt.dynamicShiftSec = 0
        rt.dynamicShiftCount = 0
        rt.dynamicReason = ''
      }
    }
    emitPreviewState()
    return clonePreview()
  }
  const raw = await HealthResetAll()
  return raw as unknown as HealthSnapshot
}

export async function restoreDefaultHealthTasks(): Promise<HealthSnapshot> {
  if (!isWailsRuntime()) {
    const st = ensurePreviewState()
    const defaults = HEALTH_DEFAULT_BUILTIN_TASKS.map((t) => ({ ...t, dailyTimes: [...t.dailyTimes] }))
    const builtinIds = new Set(defaults.map((t) => t.id))
    const customTasks = st.config.tasks.filter((t) => !builtinIds.has(t.id))
    const customRuntimes = st.runtimes.filter((rt) => !builtinIds.has(rt.id))

    st.config.tasks = [...defaults, ...customTasks]
    st.runtimes = [
      ...defaults.map((t) => {
        const totalSec = t.intervalMinutes * 60
        return {
          id: t.id,
          remainingSec: totalSec,
          totalSec,
          enabled: true,
          taskPaused: false,
          snoozed: false,
          snoozeRemaining: 0,
          snoozeCount: 0,
          nextTriggerAt: formatHHMM(totalSec),
          dynamicShiftSec: 0,
          dynamicShiftCount: 0,
          dynamicReason: '',
          dynamicPreviewAddSec: 0,
          dynamicPreviewSource: '',
        }
      }),
      ...customRuntimes,
    ]
    emitPreviewState()
    return clonePreview()
  }
  const raw = await HealthRestoreDefaultTasks()
  return raw as unknown as HealthSnapshot
}

export async function triggerHealthNow(
  taskId = '',
  testMode = false,
  overrideDurationSec = 0,
): Promise<HealthSnapshot> {
  if (!isWailsRuntime()) {
    const st = ensurePreviewState()
    const task = st.config.tasks.find((t) => t.id === taskId) ?? st.config.tasks[0]
    if (!task) throw new Error('暂无可用健康任务')
    const rt = st.runtimes.find((r) => r.id === task.id)
    const s = st.config.settings
    const currentSnooze = rt?.snoozeCount ?? 0
    let canSnooze = true
    let hint = ''
    if (s.strictMode && !s.allowStrictSnooze) {
      canSnooze = false
      hint = '强制休息模式已禁止推迟'
    } else if (s.maxSnoozeCount <= 0) {
      canSnooze = false
      hint = '当前配置已禁止推迟'
    } else if (!testMode && currentSnooze >= s.maxSnoozeCount) {
      canSnooze = false
      hint = '已达到最大推迟次数上限，请先休息一下'
    }
    const dur = overrideDurationSec > 0 ? overrideDurationSec : task.lockDurationSec
    if (s.soundEnabled) {
      playWebAudioPreset(s.soundPreset, s.soundVolume)
    }
    if (s.lockMediaMode === 'all') {
      for (const h of previewListeners) h.onPauseLocalMedia?.('all')
    }
    st.activeLock = {
      sessionId: `preview-${Date.now()}`,
      primaryTaskId: task.id,
      mergedTaskIds: [task.id],
      title: task.title,
      desc: task.desc,
      icon: task.icon,
      totalSec: dur,
      remainingSec: dur,
      strictMode: s.strictMode,
      keyboardLocked: s.strictMode,
      waitingConfirm: false,
      canSnooze,
      snoozeBlockedHint: hint,
      snoozeMinutes: task.snoozeMinutes,
      currentSnooze,
      maxSnoozeCount: s.maxSnoozeCount,
      bgImageUrl: '',
      startedAt: Math.floor(Date.now() / 1000),
      plannedDynamicAdjustments: [],
    }
    const lockCopy = JSON.parse(JSON.stringify(st.activeLock)) as HealthActiveLock
    for (const h of previewListeners) h.onLockStart?.(lockCopy)
    emitPreviewState()
    return clonePreview()
  }
  const raw = await HealthTriggerNow(taskId, testMode, overrideDurationSec)
  return raw as unknown as HealthSnapshot
}

export async function snoozeHealthLock(): Promise<HealthSnapshot> {
  if (!isWailsRuntime()) {
    const st = ensurePreviewState()
    const lock = st.activeLock
    if (!lock) throw new Error('当前未处于锁屏休息状态')
    if (!lock.canSnooze) throw new Error(lock.snoozeBlockedHint || '已达推迟上限')
    const rt = st.runtimes.find((r) => r.id === lock.primaryTaskId)
    if (rt) {
      rt.snoozed = true
      rt.snoozeCount += 1
      rt.remainingSec = lock.snoozeMinutes * 60
      rt.totalSec = lock.snoozeMinutes * 60
      rt.snoozeRemaining = rt.remainingSec
    }
    st.todayStats.totalSnooze += 1
    st.recentLogs.unshift({
      id: Date.now(),
      day: st.todayStats.day,
      taskId: lock.primaryTaskId,
      taskTitle: lock.title,
      taskIcon: lock.icon,
      kind: 'snoozed',
      durationSec: lock.snoozeMinutes * 60,
      createdAt: Math.floor(Date.now() / 1000),
    })
    finishPreviewLock(true)
    return clonePreview()
  }
  const raw = await HealthSnoozeActiveLock()
  return raw as unknown as HealthSnapshot
}

export async function completeHealthLock(): Promise<HealthSnapshot> {
  if (!isWailsRuntime()) {
    const st = ensurePreviewState()
    if (!st.activeLock) throw new Error('当前未处于锁屏休息状态')
    if (st.activeLock.remainingSec > 0 && !st.activeLock.waitingConfirm) {
      throw new Error('休息倒计时尚未结束')
    }
    finishPreviewLock(false)
    return clonePreview()
  }
  const raw = await HealthCompleteActiveLock()
  return raw as unknown as HealthSnapshot
}

export async function emergencyUnlockHealthLock(): Promise<HealthSnapshot> {
  if (!isWailsRuntime()) {
    const st = ensurePreviewState()
    if (!st.activeLock) throw new Error('当前未处于锁屏休息状态')
    if (st.activeLock.strictMode) {
      throw new Error('强制休息模式已启用，禁止紧急解锁')
    }
    finishPreviewLock(false)
    return clonePreview()
  }
  const raw = await HealthEmergencyUnlock()
  return raw as unknown as HealthSnapshot
}

export async function previewHealthSound(
  preset: HealthSoundPresetId,
  customPath = '',
  volume = 80,
): Promise<void> {
  if (!isWailsRuntime()) {
    playWebAudioPreset(preset, volume)
    return
  }
  await HealthPreviewSound(preset, customPath, volume)
}

export async function pickHealthSoundFile(): Promise<string> {
  if (!isWailsRuntime()) return ''
  return (await HealthPickSoundFile()) ?? ''
}

export async function pickHealthBgImage(): Promise<string> {
  if (!isWailsRuntime()) return ''
  return (await HealthPickBgImage()) ?? ''
}

export function subscribeHealthEvents(handlers: HealthEventHandlers): () => void {
  if (!isWailsRuntime()) {
    ensurePreviewTicker()
    previewListeners.add(handlers)
    return () => {
      previewListeners.delete(handlers)
    }
  }
  const offs: Array<() => void> = []
  if (handlers.onState) {
    offs.push(EventsOn('health:state', (snap: HealthSnapshot) => handlers.onState?.(snap)))
  }
  if (handlers.onPreNotify) {
    offs.push(EventsOn('health:pre-notify', (ev: HealthPreNotifyEvent) => handlers.onPreNotify?.(ev)))
  }
  if (handlers.onLockStart) {
    offs.push(EventsOn('health:lock-start', (lock: HealthActiveLock) => handlers.onLockStart?.(lock)))
  }
  if (handlers.onLockTick) {
    offs.push(EventsOn('health:lock-tick', (lock: HealthActiveLock) => handlers.onLockTick?.(lock)))
  }
  if (handlers.onLockEnd) {
    offs.push(EventsOn('health:lock-end', () => handlers.onLockEnd?.()))
  }
  if (handlers.onDynamicAdjust) {
    offs.push(EventsOn('health:dynamic-adjust', (ev: HealthDynamicAdjustEvent) => handlers.onDynamicAdjust?.(ev)))
  }
  if (handlers.onIdleReset) {
    offs.push(EventsOn('health:idle-reset', (ev: HealthIdleResetEvent) => handlers.onIdleReset?.(ev)))
  }
  if (handlers.onPauseLocalMedia) {
    offs.push(EventsOn('health:pause-local-media', (mode: string) => handlers.onPauseLocalMedia?.(mode)))
  }
  return () => {
    for (const off of offs) off()
  }
}

/** 浏览器预览模式汇总健康休息指标，供 preview-game 同步展示养生徽章进度。 */
export function getPreviewHealthBadgeMetrics(): Record<string, number> {
  const st = ensurePreviewState()
  const completed = st.recentLogs.filter((l) => l.kind === 'completed')
  const snoozed = st.recentLogs.filter((l) => l.kind === 'snoozed')
  const byDayTasks = new Map<string, Set<string>>()
  const completedDays = new Set<string>()
  let sitBreaks = 0
  let waterCups = 0
  let eyeRests = 0
  let restSeconds = 0

  for (const log of completed) {
    completedDays.add(log.day)
    restSeconds += Math.max(0, log.durationSec)
    if (log.taskId === 'sit') sitBreaks += 1
    else if (log.taskId === 'water') waterCups += 1
    else if (log.taskId === 'eye') eyeRests += 1
    if (log.taskId === 'sit' || log.taskId === 'water' || log.taskId === 'eye') {
      let set = byDayTasks.get(log.day)
      if (!set) {
        set = new Set<string>()
        byDayTasks.set(log.day, set)
      }
      set.add(log.taskId)
    }
  }

  let trifectaDays = 0
  for (const set of byDayTasks.values()) {
    if (set.size >= 3) trifectaDays += 1
  }

  const sortedDays = [...completedDays].sort()
  let bestStreak = 0
  let curStreak = 0
  let prevMs = Number.NaN
  for (const d of sortedDays) {
    const ms = Date.parse(`${d}T00:00:00Z`)
    if (Number.isNaN(ms)) continue
    curStreak = !Number.isNaN(prevMs) && ms - prevMs === 86400 * 1000 ? curStreak + 1 : 1
    prevMs = ms
    if (curStreak > bestStreak) bestStreak = curStreak
  }

  return {
    health_rests_total: completed.length,
    health_sit_breaks: sitBreaks,
    health_water_cups: waterCups,
    health_eye_rests: eyeRests,
    health_rest_seconds: restSeconds,
    health_trifecta_days: trifectaDays,
    health_best_streak: bestStreak,
    health_snoozes: snoozed.length,
  }
}

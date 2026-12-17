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
  HealthIdleResetEvent,
  HealthPreNotifyEvent,
  HealthSettings,
  HealthSnapshot,
  HealthSoundPresetId,
  HealthTaskConfig,
} from '@/types/health'
import { HEALTH_SOUND_PRESETS, computeDailyNext } from '@/utils/health-rules'
import { playWebAudioPreset } from '@/utils/health-sound'

export interface HealthEventHandlers {
  onState?: (snap: HealthSnapshot) => void
  onPreNotify?: (ev: HealthPreNotifyEvent) => void
  onLockStart?: (lock: HealthActiveLock) => void
  onLockTick?: (lock: HealthActiveLock) => void
  onLockEnd?: () => void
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
      tasks: [
        {
          id: 'sit',
          title: '久坐提醒',
          desc: '该起来活动筋骨了，站起来走动一两分钟吧',
          icon: 'sit',
          builtin: true,
          enabled: true,
          scheduleType: 'interval',
          intervalMinutes: 45,
          dailyTimes: [],
          lockDurationSec: 30,
          preNotifySec: 5,
          snoozeMinutes: 5,
          autoResetOnIdle: true,
        },
        {
          id: 'water',
          title: '喝水提醒',
          desc: '补水时间到，喝几口温水保持专注与代谢',
          icon: 'water',
          builtin: true,
          enabled: true,
          scheduleType: 'interval',
          intervalMinutes: 60,
          dailyTimes: [],
          lockDurationSec: 20,
          preNotifySec: 5,
          snoozeMinutes: 5,
          autoResetOnIdle: true,
        },
        {
          id: 'eye',
          title: '护眼提醒',
          desc: '遵循 20-20-20 法则，向 6 米外远眺放松睫状肌',
          icon: 'eye',
          builtin: true,
          enabled: true,
          scheduleType: 'interval',
          intervalMinutes: 20,
          dailyTimes: [],
          lockDurationSec: 20,
          preNotifySec: 5,
          snoozeMinutes: 2,
          autoResetOnIdle: true,
        },
      ],
      settings: {
        strictMode: false,
        allowStrictSnooze: false,
        autoUnlock: true,
        lockMediaMode: 'none',
        maxSnoozeCount: 2,
        enableMerge: true,
        mergeThresholdSec: 60,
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
      { id: 'sit', remainingSec: 24 * 60 + 18, totalSec: 45 * 60, enabled: true, taskPaused: false, snoozed: false, snoozeRemaining: 0, snoozeCount: 0, nextTriggerAt: '10:35' },
      { id: 'water', remainingSec: 41 * 60 + 5, totalSec: 60 * 60, enabled: true, taskPaused: false, snoozed: false, snoozeRemaining: 0, snoozeCount: 0, nextTriggerAt: '10:52' },
      { id: 'eye', remainingSec: 8 * 60 + 42, totalSec: 20 * 60, enabled: true, taskPaused: false, snoozed: false, snoozeRemaining: 0, snoozeCount: 0, nextTriggerAt: '10:19' },
    ],
    paused: false,
    systemLocked: false,
    isIdle: false,
    idleSeconds: 0,
    activeLock: null,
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
      { id: 2, day, taskId: 'sit', taskTitle: '久坐提醒', taskIcon: 'sit', kind: 'completed', durationSec: 30, createdAt: Math.floor(Date.now() / 1000) - 2600 },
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

function emitPreviewState(): void {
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
      }
    }
    emitPreviewState()
    return clonePreview()
  }
  const raw = await HealthResetAll()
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

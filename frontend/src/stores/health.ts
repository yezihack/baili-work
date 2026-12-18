import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { ElMessage, ElNotification } from 'element-plus'

import {
  completeHealthLock,
  deleteHealthTask,
  emergencyUnlockHealthLock,
  fetchHealthSnapshot,
  pauseHealthTask,
  pickHealthBgImage,
  pickHealthSoundFile,
  previewHealthSound,
  resetAllHealthTasks,
  resetHealthTask,
  restoreDefaultHealthTasks,
  resumeHealthTask,
  saveHealthTask,
  setHealthPaused,
  snoozeHealthLock,
  subscribeHealthEvents,
  triggerHealthNow,
  updateHealthSettings,
} from '@/api/health'
import { t } from '@/i18n'
import { useMusicPlayerStore } from '@/stores/musicPlayer'
import type {
  HealthActiveLock,
  HealthDynamicAdjustEvent,
  HealthDynamicScheduleState,
  HealthIdleResetEvent,
  HealthPreNotifyEvent,
  HealthSettings,
  HealthSnapshot,
  HealthSoundPresetId,
  HealthTaskConfig,
} from '@/types/health'
import { localizedTaskTitle, pickNextDueTask, summarizeDynamicAdjustEvent } from '@/utils/health-rules'

/**
 * 健康管理全局状态 store：挂载在 MainLayout 生命周期中，无论用户停留在哪个选项卡，
 * 都能即时响应后端倒计时、提前预告、全屏锁屏休息与内置音乐暂停联动。
 */
export const useHealthStore = defineStore('health', () => {
  const snapshot = ref<HealthSnapshot | null>(null)
  const loading = ref(false)
  const error = ref('')
  const idleResetBanner = ref<HealthIdleResetEvent | null>(null)
  const dynamicAdjustBanner = ref<HealthDynamicAdjustEvent | null>(null)
  const preNotifyBanner = ref<HealthPreNotifyEvent | null>(null)

  let initialized = false
  let unsubscribe: (() => void) | null = null
  let preNotifyTimer: number | null = null

  const activeLock = computed<HealthActiveLock | null>(() => snapshot.value?.activeLock ?? null)
  const dynamicSchedule = computed<HealthDynamicScheduleState | null>(() => snapshot.value?.dynamicSchedule ?? null)
  const tasks = computed(() => snapshot.value?.config.tasks ?? [])
  const runtimes = computed(() => snapshot.value?.runtimes ?? [])
  const settings = computed(() => snapshot.value?.config.settings ?? null)
  const nextDue = computed(() => pickNextDueTask(tasks.value, runtimes.value))

  function applySnapshot(next: HealthSnapshot): void {
    snapshot.value = next
    error.value = ''
  }

  async function refresh(): Promise<void> {
    loading.value = true
    try {
      applySnapshot(await fetchHealthSnapshot())
    } catch (err) {
      error.value = err instanceof Error ? err.message : String(err)
    } finally {
      loading.value = false
    }
  }

  async function ensureStarted(): Promise<void> {
    if (initialized) {
      if (!snapshot.value) await refresh()
      return
    }
    initialized = true
    const player = useMusicPlayerStore()
    unsubscribe = subscribeHealthEvents({
      onState: (snap) => {
        applySnapshot(snap)
      },
      onPreNotify: (ev) => {
        preNotifyBanner.value = ev
        if (preNotifyTimer !== null) window.clearTimeout(preNotifyTimer)
        preNotifyTimer = window.setTimeout(() => {
          preNotifyBanner.value = null
          preNotifyTimer = null
        }, Math.max(4000, (ev.remainingSeconds + 2) * 1000))
        ElNotification({
          title: t('health.notify.preTitle', {
            title: localizedTaskTitle({ id: ev.taskId, title: ev.title }, t),
          }),
          message: t('health.notify.preBody', { sec: ev.remainingSeconds }),
          type: 'warning',
          duration: Math.max(3500, ev.remainingSeconds * 1000),
        })
      },
      onLockStart: (lock) => {
        preNotifyBanner.value = null
        if (snapshot.value) {
          snapshot.value = { ...snapshot.value, activeLock: lock }
        }
      },
      onLockTick: (lock) => {
        if (snapshot.value) {
          snapshot.value = { ...snapshot.value, activeLock: lock }
        }
      },
      onLockEnd: () => {
        if (snapshot.value) {
          snapshot.value = { ...snapshot.value, activeLock: null }
        }
      },
      onDynamicAdjust: (ev) => {
        dynamicAdjustBanner.value = ev
        const msg = summarizeDynamicAdjustEvent(ev, t)
        if (msg) {
          ElNotification({
            title: t('health.notify.dynamicTitle'),
            message: msg,
            type: 'info',
            duration: 5000,
          })
        }
      },
      onIdleReset: (ev) => {
        idleResetBanner.value = ev
      },
      onPauseLocalMedia: (mode) => {
        if (mode === 'all' && player.isPlaying) {
          void player.togglePlay()
        }
      },
    })
    await refresh()
  }

  function dispose(): void {
    unsubscribe?.()
    unsubscribe = null
    if (preNotifyTimer !== null) {
      window.clearTimeout(preNotifyTimer)
      preNotifyTimer = null
    }
    initialized = false
  }

  function dismissIdleBanner(): void {
    idleResetBanner.value = null
  }

  function dismissDynamicBanner(): void {
    dynamicAdjustBanner.value = null
  }

  async function saveSettings(next: HealthSettings): Promise<boolean> {
    try {
      applySnapshot(await updateHealthSettings(next))
      return true
    } catch (err) {
      ElMessage.error(err instanceof Error ? err.message : String(err))
      return false
    }
  }

  async function saveTask(task: HealthTaskConfig): Promise<boolean> {
    try {
      applySnapshot(await saveHealthTask(task))
      return true
    } catch (err) {
      ElMessage.error(err instanceof Error ? err.message : String(err))
      return false
    }
  }

  async function removeTask(taskId: string): Promise<boolean> {
    try {
      applySnapshot(await deleteHealthTask(taskId))
      return true
    } catch (err) {
      ElMessage.error(err instanceof Error ? err.message : String(err))
      return false
    }
  }

  async function toggleGlobalPause(): Promise<void> {
    if (!snapshot.value) return
    try {
      applySnapshot(await setHealthPaused(!snapshot.value.paused))
    } catch (err) {
      ElMessage.error(err instanceof Error ? err.message : String(err))
    }
  }

  async function toggleTaskPause(taskId: string, currentlyPaused: boolean): Promise<void> {
    try {
      applySnapshot(currentlyPaused ? await resumeHealthTask(taskId) : await pauseHealthTask(taskId))
    } catch (err) {
      ElMessage.error(err instanceof Error ? err.message : String(err))
    }
  }

  async function resetTask(taskId: string): Promise<void> {
    try {
      applySnapshot(await resetHealthTask(taskId))
      ElMessage.success(t('health.msg.resetTask'))
    } catch (err) {
      ElMessage.error(err instanceof Error ? err.message : String(err))
    }
  }

  async function resetAll(): Promise<void> {
    try {
      applySnapshot(await resetAllHealthTasks())
      ElMessage.success(t('health.msg.resetAll'))
    } catch (err) {
      ElMessage.error(err instanceof Error ? err.message : String(err))
    }
  }

  async function restoreDefaultTasks(): Promise<boolean> {
    try {
      applySnapshot(await restoreDefaultHealthTasks())
      ElMessage.success(t('health.msg.restored'))
      return true
    } catch (err) {
      ElMessage.error(err instanceof Error ? err.message : String(err))
      return false
    }
  }

  async function triggerNow(taskId = '', testMode = false, overrideDurationSec = 0): Promise<void> {
    try {
      applySnapshot(await triggerHealthNow(taskId, testMode, overrideDurationSec))
    } catch (err) {
      ElMessage.error(err instanceof Error ? err.message : String(err))
    }
  }

  async function snoozeLock(): Promise<void> {
    try {
      applySnapshot(await snoozeHealthLock())
    } catch (err) {
      ElMessage.warning(err instanceof Error ? err.message : String(err))
    }
  }

  async function completeLock(): Promise<void> {
    try {
      applySnapshot(await completeHealthLock())
    } catch (err) {
      ElMessage.warning(err instanceof Error ? err.message : String(err))
    }
  }

  async function emergencyUnlock(): Promise<void> {
    try {
      applySnapshot(await emergencyUnlockHealthLock())
    } catch (err) {
      ElMessage.error(err instanceof Error ? err.message : String(err))
    }
  }

  async function previewSound(preset: HealthSoundPresetId, customPath = '', volume = 80): Promise<void> {
    try {
      await previewHealthSound(preset, customPath, volume)
    } catch (err) {
      ElMessage.error(err instanceof Error ? err.message : String(err))
    }
  }

  return {
    snapshot,
    loading,
    error,
    activeLock,
    dynamicSchedule,
    tasks,
    runtimes,
    settings,
    nextDue,
    idleResetBanner,
    dynamicAdjustBanner,
    preNotifyBanner,
    refresh,
    ensureStarted,
    dispose,
    dismissIdleBanner,
    dismissDynamicBanner,
    saveSettings,
    saveTask,
    removeTask,
    toggleGlobalPause,
    toggleTaskPause,
    resetTask,
    resetAll,
    restoreDefaultTasks,
    triggerNow,
    snoozeLock,
    completeLock,
    emergencyUnlock,
    previewSound,
    pickSoundFile: pickHealthSoundFile,
    pickBgImage: pickHealthBgImage,
  }
})

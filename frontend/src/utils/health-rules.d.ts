import type {
  HealthActiveLock,
  HealthMediaMode,
  HealthSoundPreset,
  HealthTaskConfig,
  HealthTaskIcon,
  HealthTaskRuntime,
} from '@/types/health'

export declare const HEALTH_SOUND_PRESETS: ReadonlyArray<HealthSoundPreset>
export declare const HEALTH_MEDIA_MODES: ReadonlyArray<{
  value: HealthMediaMode
  label: string
  description: string
}>
export declare const HEALTH_TASK_ICONS: ReadonlyArray<{
  value: HealthTaskIcon
  label: string
}>

export declare function formatHealthCountdown(seconds: number): string
export declare function formatLockClock(seconds: number): string
export declare function parseDailyTimesList(items: ReadonlyArray<string>): {
  valid: string[]
  invalid: string[]
}
export declare function evaluateLockSnooze(lock: HealthActiveLock | null): {
  allowed: boolean
  hint: string
}
export declare function pickNextDueTask(
  tasks: ReadonlyArray<HealthTaskConfig>,
  runtimes: ReadonlyArray<HealthTaskRuntime>,
): { task: HealthTaskConfig; runtime: HealthTaskRuntime } | null
export declare function countdownProgressPercent(remainingSec: number, totalSec: number): number
export declare function computeDailyNext(
  dailyTimes: ReadonlyArray<string>,
  nowDate?: Date,
): { remainingSec: number; nextTriggerAt: string }

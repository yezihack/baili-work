import type {
  HealthActiveLock,
  HealthDynamicAdjustEvent,
  HealthDynamicStrategy,
  HealthMediaMode,
  HealthSoundPreset,
  HealthTaskConfig,
  HealthTaskIcon,
  HealthTaskRuntime,
} from '@/types/health'

export declare const HEALTH_DEFAULT_MEDIA_MODE: HealthMediaMode
export declare const HEALTH_DEFAULT_DYNAMIC_STRATEGY: HealthDynamicStrategy
export declare const HEALTH_DYNAMIC_STRATEGIES: ReadonlyArray<{
  value: HealthDynamicStrategy
  label: string
  description: string
}>
export declare const HEALTH_LOCK_DURATION_PRESETS: ReadonlyArray<number>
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
export declare function formatDynamicDeltaShort(seconds: number): string
export declare function formatDynamicDuration(seconds: number): string
export declare function summarizeDynamicAdjustEvent(ev: HealthDynamicAdjustEvent | null): string
export declare function estimateDynamicSafeGapSec(
  minIntervalSec: number,
  restDurationSec?: number,
  strategy?: HealthDynamicStrategy | string,
): number

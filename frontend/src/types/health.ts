/**
 * 健康管理模块前端数据类型（与 Go 侧 internal/health/model.go 一一对应）。
 */

export type HealthScheduleType = 'interval' | 'daily'
export type HealthMediaMode = 'none' | 'video' | 'all'
export type HealthSoundPresetId = 'chime' | 'zen' | 'pulse'
export type HealthDynamicStrategy = 'compact' | 'balanced' | 'relaxed'
export type HealthTaskIcon = 'sit' | 'water' | 'eye' | 'stretch' | 'custom'
export type HealthLogKind = 'completed' | 'snoozed' | 'skipped'

export interface HealthMedicalFact {
  id: string
  category: HealthTaskIcon
  categoryLabel: string
  categoryLabelKey?: string
  badge: string
  badgeKey?: string
  headline: string
  headlineKey?: string
  detail: string
  detailKey?: string
  action: string
  actionKey?: string
  source: string
  sourceKey?: string
}

export interface HealthSoundPreset {
  id: HealthSoundPresetId
  name: string
  nameKey?: string
  description: string
  descriptionKey?: string
}

export interface HealthTaskConfig {
  id: string
  title: string
  titleKey?: string
  desc: string
  descKey?: string
  icon: HealthTaskIcon | string
  builtin: boolean
  enabled: boolean
  scheduleType: HealthScheduleType
  intervalMinutes: number
  dailyTimes: string[]
  lockDurationSec: number
  preNotifySec: number
  snoozeMinutes: number
  autoResetOnIdle: boolean
}

export interface HealthSettings {
  strictMode: boolean
  allowStrictSnooze: boolean
  autoUnlock: boolean
  lockMediaMode: HealthMediaMode
  maxSnoozeCount: number
  enableMerge: boolean
  mergeThresholdSec: number
  enableDynamicSpacing: boolean
  dynamicSpacingStrategy: HealthDynamicStrategy
  resetOnIdle: boolean
  idleThresholdSec: number
  soundEnabled: boolean
  soundPreset: HealthSoundPresetId
  soundVolume: number
  customSoundPath: string
  lockBgImagePath: string
  preNotifyToast: boolean
}

export interface HealthConfig {
  tasks: HealthTaskConfig[]
  settings: HealthSettings
}

export interface HealthDynamicAdjustmentItem {
  taskId: string
  taskTitle: string
  taskIcon: string
  oldRemainingSec: number
  addedSec: number
  newRemainingSec: number
  nextTriggerAt: string
  safeGapSec: number
}

export interface HealthDynamicAdjustEvent {
  triggerTaskIds: string[]
  triggerTitle: string
  restDurationSec: number
  safeGapSec: number
  activeTaskCount: number
  adjustments: HealthDynamicAdjustmentItem[]
  createdAt: number
}

export interface HealthDynamicScheduleState {
  enabled: boolean
  active: boolean
  strategy: HealthDynamicStrategy
  activeTaskCount: number
  minIntervalSec: number
  safeGapSec: number
  adjustCountSession: number
  lastEvent: HealthDynamicAdjustEvent | null
}

export interface HealthTaskRuntime {
  id: string
  remainingSec: number
  totalSec: number
  enabled: boolean
  taskPaused: boolean
  snoozed: boolean
  snoozeRemaining: number
  snoozeCount: number
  nextTriggerAt: string
  dynamicShiftSec: number
  dynamicShiftCount: number
  dynamicReason: string
  dynamicPreviewAddSec: number
  dynamicPreviewSource: string
}

export interface HealthActiveLock {
  sessionId: string
  primaryTaskId: string
  mergedTaskIds: string[]
  title: string
  desc: string
  icon: string
  totalSec: number
  remainingSec: number
  strictMode: boolean
  keyboardLocked: boolean
  waitingConfirm: boolean
  canSnooze: boolean
  snoozeBlockedHint: string
  snoozeMinutes: number
  currentSnooze: number
  maxSnoozeCount: number
  bgImageUrl: string
  startedAt: number
  plannedDynamicAdjustments: HealthDynamicAdjustmentItem[]
}

export interface HealthPreNotifyEvent {
  taskId: string
  title: string
  desc: string
  remainingSeconds: number
}

export interface HealthIdleResetEvent {
  idleSeconds: number
  resetTasks: string[]
}

export interface HealthDailyStats {
  day: string
  sitBreaks: number
  waterCups: number
  eyeRests: number
  customRests: number
  totalRests: number
  totalSnooze: number
  workMinutes: number
}

export interface HealthDailyTrendPoint {
  day: string
  totalRests: number
  workMinutes: number
}

export interface HealthLogEntry {
  id: number
  day: string
  taskId: string
  taskTitle: string
  taskIcon: string
  kind: HealthLogKind
  durationSec: number
  createdAt: number
}

export interface HealthCapabilities {
  platform: string
  keyboardHookSupported: boolean
  multiMonitorSupported: boolean
  mediaControlSupported: boolean
  idleDetectionSupported: boolean
  sessionLockSupported: boolean
  nativeAudioSupported: boolean
}

export interface HealthSnapshot {
  config: HealthConfig
  runtimes: HealthTaskRuntime[]
  paused: boolean
  systemLocked: boolean
  isIdle: boolean
  idleSeconds: number
  activeLock: HealthActiveLock | null
  dynamicSchedule: HealthDynamicScheduleState
  todayStats: HealthDailyStats
  trend7Days: HealthDailyTrendPoint[]
  recentLogs: HealthLogEntry[]
  soundPresets: HealthSoundPreset[]
  capabilities: HealthCapabilities
}

import type {
  CountdownCategory,
  CountdownDetail,
  CountdownInput,
  CountdownPreviewOccurrence,
  CountdownReminder,
  CountdownReminderUnit,
  CountdownRepeatMode,
} from '@/types/countdown'

export declare const COUNTDOWN_CATEGORIES: CountdownCategory[]
export declare const MAX_REMINDERS: number
export declare const MIN_LUNAR_YEAR: number
export declare const MAX_LUNAR_YEAR: number
export declare const DASHBOARD_SOON_DAYS: number
export declare const LUNAR_MONTH_NAMES: string[]
export declare const LUNAR_DAY_NAMES: string[]
export declare const REMINDER_PRESETS: Array<{
  preset: string
  value: number
  unit: CountdownReminderUnit
}>

export declare function defaultCategorySettings(category: CountdownCategory): {
  allDay: boolean
  timeOfDay: string
  repeatMode: CountdownRepeatMode
}
export declare function reminderOffsetSec(rem: CountdownReminder): number
export declare function canonicalReminderPreset(value: number, unit: CountdownReminderUnit): string
export declare function dedupeAndSortReminders(list: CountdownReminder[]): CountdownReminder[]
export declare function getLunarLeapMonth(year: number): number
export declare function getLunarMonthOptions(year: number): Array<{
  key: string
  month: number
  isLeap: boolean
  label: string
}>
export declare function getLunarMonthDayCount(year: number, month: number, isLeap?: boolean): number
export declare function getLunarDayOptions(
  year: number,
  month: number,
  isLeap?: boolean,
): Array<{ day: number; label: string }>
export declare function pad2(n: number): string
export declare function formatYmd(y: number, m: number, d: number): string
export declare function lunarToSolarParts(
  year: number,
  month: number,
  day: number,
  isLeap?: boolean,
): {
  year: number
  month: number
  day: number
  ymd: string
  lunarShort: string
  lunarFull: string
}
export declare function solarToLunarParts(
  year: number,
  month: number,
  day: number,
): {
  year: number
  month: number
  day: number
  isLeap: boolean
  lunarShort: string
  lunarFull: string
}
export declare function generatePreviewOccurrences(
  item: CountdownInput,
  windowStart: { y: number; m: number; d: number },
  windowEnd: { y: number; m: number; d: number } | null,
  minAtUnix?: number,
  limit?: number,
): Array<CountdownPreviewOccurrence & { date: { y: number; m: number; d: number } }>
export declare function evaluateCountdownLocal(
  item: CountdownInput & { id: number; createdAt: number; updatedAt: number; archivedAt: number },
  nowDate?: Date,
): CountdownDetail

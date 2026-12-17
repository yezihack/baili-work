export type CountdownCategory = 'schedule' | 'anniversary' | 'birthday' | 'countdown'
export type CountdownCalendarType = 'solar' | 'lunar'
export type CountdownRepeatMode = 'none' | 'daily' | 'weekdays' | 'monthly' | 'yearly' | 'custom'
export type CountdownCustomFreq = 'day' | 'week' | 'month' | 'year'
export type CountdownMonthRuleMode = 'by_day' | 'by_nth_weekday'
export type CountdownYearRuleMode = 'by_date' | 'by_nth_weekday'
export type CountdownEndType = 'never' | 'until' | 'count'
export type CountdownReminderUnit = 'minute' | 'hour' | 'day' | 'week'
export type CountdownState = 'upcoming' | 'today' | 'countup' | 'finished' | 'archived'
export type CountdownDashboardReason = '' | 'today' | 'soon' | 'reminder' | 'pinned'

export interface CountdownRecurrenceRule {
  mode: CountdownRepeatMode
  freq?: CountdownCustomFreq
  interval?: number
  weekdays?: number[] // 1=Mon .. 7=Sun
  monthMode?: CountdownMonthRuleMode
  monthDays?: number[]
  yearMode?: CountdownYearRuleMode
  yearMonths?: number[]
  nthWeek?: number // 1..4 or -1
  nthWeekday?: number // 1..7
  endType?: CountdownEndType
  endUntil?: string // YYYY-MM-DD
  endCount?: number // 1..99
}

export interface CountdownReminder {
  preset?: string
  value: number
  unit: CountdownReminderUnit
}

export interface CountdownInput {
  title: string
  category: CountdownCategory
  calendarType: CountdownCalendarType
  allDay: boolean
  targetYear: number
  targetMonth: number
  targetDay: number
  targetLeap: boolean
  timeOfDay: string
  recurrence: CountdownRecurrenceRule
  reminders: CountdownReminder[]
  pinned: boolean
  note: string
}

export interface CountdownDetail extends CountdownInput {
  id: number
  startSolarDate: string
  createdAt: number
  updatedAt: number
  archivedAt: number
  nextOccurrenceAt: number
  nextSolarDate: string
  nextLunarLabel: string
  startLunarLabel: string
  daysRemaining: number
  elapsedDays: number
  state: CountdownState
  cycleNumber: number
  occurrenceIndex: number
  dashboardEligible: boolean
  dashboardReason: CountdownDashboardReason
  earliestReminderAt: number
}

export interface CountdownPreviewOccurrence {
  solarDate: string
  timeOfDay: string
  lunarLabel: string
  cycleNumber: number
  index: number
  at: number
}

export interface CountdownCalendarOccurrence {
  countdownId: number
  title: string
  category: CountdownCategory
  date: string // YYYY-MM-DD
  timeOfDay: string
  allDay: boolean
  calendarType: CountdownCalendarType
  lunarLabel: string
  cycleNumber: number
  note: string
}

export interface CountdownReminderEvent {
  id: number
  title: string
  category: CountdownCategory
  allDay: boolean
  occurrenceAt: number
  solarDate: string
  timeOfDay: string
  lunarLabel: string
  cycleNumber: number
  offsetSec: number
  notifTitle: string
  notifBody: string
}

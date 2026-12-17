/**
 * 浏览器预览模式（非 Wails 运行时）下的倒计时本地内存服务。
 * 复用与 Go 端同口径的 countdown-rules.js（含真实 lunar-javascript 公农历与重复引擎），
 * 使浏览器调试与 L3 走查可以完整体验增删改查、置顶、归档、仪表盘按需显隐与月历叠加。
 */
import type {
  CountdownCalendarOccurrence,
  CountdownDetail,
  CountdownInput,
  CountdownPreviewOccurrence,
} from '@/types/countdown'
import {
  dedupeAndSortReminders,
  evaluateCountdownLocal,
  generatePreviewOccurrences,
  solarToLunarParts,
} from '@/utils/countdown-rules'

type StoredCountdown = CountdownInput & {
  id: number
  createdAt: number
  updatedAt: number
  archivedAt: number
}

function shiftDays(base: Date, delta: number): { y: number; m: number; d: number } {
  const dt = new Date(base.getFullYear(), base.getMonth(), base.getDate() + delta)
  return { y: dt.getFullYear(), m: dt.getMonth() + 1, d: dt.getDate() }
}

function seedItems(): StoredCountdown[] {
  const now = new Date()
  const nowSec = Math.floor(now.getTime() / 1000)
  const plus2 = shiftDays(now, 2)
  const plus2Lunar = solarToLunarParts(plus2.y, plus2.m, plus2.d)
  const plus5 = shiftDays(now, 5)
  const minus180 = shiftDays(now, -180)

  return [
    {
      id: 1,
      title: '妈妈农历生日',
      category: 'birthday',
      calendarType: 'lunar',
      allDay: true,
      targetYear: 1972,
      targetMonth: plus2Lunar.month,
      targetDay: plus2Lunar.day,
      targetLeap: plus2Lunar.isLeap,
      timeOfDay: '',
      recurrence: { mode: 'yearly', endType: 'never' },
      reminders: [
        { preset: 'at_start', value: 0, unit: 'minute' },
        { preset: '1d', value: 1, unit: 'day' },
        { preset: '1w', value: 1, unit: 'week' },
      ],
      pinned: true,
      note: '提前订蛋糕与长寿面',
      createdAt: nowSec - 86400 * 30,
      updatedAt: nowSec - 86400 * 2,
      archivedAt: 0,
    },
    {
      id: 2,
      title: '版本发布评审',
      category: 'schedule',
      calendarType: 'solar',
      allDay: false,
      targetYear: plus5.y,
      targetMonth: plus5.m,
      targetDay: plus5.d,
      targetLeap: false,
      timeOfDay: '15:00',
      recurrence: {
        mode: 'custom',
        freq: 'week',
        interval: 2,
        weekdays: [1, 3, 5],
        endType: 'count',
        endCount: 8,
      },
      reminders: [
        { preset: '15m', value: 15, unit: 'minute' },
        { preset: '1h', value: 1, unit: 'hour' },
      ],
      pinned: false,
      note: '双周节奏同步里程碑',
      createdAt: nowSec - 86400 * 10,
      updatedAt: nowSec - 3600,
      archivedAt: 0,
    },
    {
      id: 3,
      title: '独立项目启动纪念',
      category: 'anniversary',
      calendarType: 'solar',
      allDay: true,
      targetYear: minus180.y,
      targetMonth: minus180.m,
      targetDay: minus180.d,
      targetLeap: false,
      timeOfDay: '',
      recurrence: { mode: 'none', endType: 'never' },
      reminders: [],
      pinned: false,
      note: '从第一行代码算起',
      createdAt: nowSec - 86400 * 180,
      updatedAt: nowSec - 86400 * 180,
      archivedAt: 0,
    },
  ]
}

const stateRank: Record<string, number> = {
  today: 0,
  upcoming: 1,
  countup: 2,
  finished: 3,
  archived: 4,
}

const reasonRank: Record<string, number> = {
  today: 0,
  soon: 1,
  reminder: 2,
  pinned: 3,
}

let store: StoredCountdown[] = seedItems()
let nextId = 4

function sortDetails(list: CountdownDetail[]): CountdownDetail[] {
  return list.sort((a, b) => {
    const ra = stateRank[a.state] ?? 9
    const rb = stateRank[b.state] ?? 9
    if (ra !== rb) return ra - rb
    if (a.state === 'today' || a.state === 'upcoming') {
      if (a.daysRemaining !== b.daysRemaining) return a.daysRemaining - b.daysRemaining
      if (a.nextOccurrenceAt !== b.nextOccurrenceAt) return a.nextOccurrenceAt - b.nextOccurrenceAt
    }
    if (a.state === 'countup' && a.elapsedDays !== b.elapsedDays) {
      return a.elapsedDays - b.elapsedDays
    }
    if (a.pinned !== b.pinned) return a.pinned ? -1 : 1
    return b.id - a.id
  })
}

export const previewCountdownService = {
  list(includeArchived = false): CountdownDetail[] {
    const now = new Date()
    const items = store
      .filter((it) => includeArchived || it.archivedAt === 0)
      .map((it) => evaluateCountdownLocal(it, now))
    return sortDetails(items)
  },

  dashboard(): CountdownDetail[] {
    return this.list(false)
      .filter((d) => d.dashboardEligible)
      .sort((a, b) => {
        const ra = reasonRank[a.dashboardReason] ?? 9
        const rb = reasonRank[b.dashboardReason] ?? 9
        if (ra !== rb) return ra - rb
        if (a.daysRemaining !== b.daysRemaining) return a.daysRemaining - b.daysRemaining
        return a.nextOccurrenceAt - b.nextOccurrenceAt
      })
  },

  occurrences(startDate: string, endDate: string): CountdownCalendarOccurrence[] {
    const [sy, sm, sd] = startDate.split('-').map(Number)
    const [ey, em, ed] = endDate.split('-').map(Number)
    const s = { y: sy, m: sm, d: sd }
    const e = { y: ey, m: em, d: ed }
    const out: CountdownCalendarOccurrence[] = []
    for (const item of store) {
      if (item.archivedAt > 0) continue
      const occs = generatePreviewOccurrences(item, s, e, 0, 0)
      for (const o of occs) {
        out.push({
          countdownId: item.id,
          title: item.title,
          category: item.category,
          date: o.solarDate,
          timeOfDay: item.allDay ? '' : item.timeOfDay,
          allDay: item.allDay,
          calendarType: item.calendarType,
          lunarLabel: o.lunarLabel,
          cycleNumber: o.cycleNumber,
          note: item.note,
        })
      }
    }
    return out.sort((a, b) => a.date.localeCompare(b.date) || a.countdownId - b.countdownId)
  },

  preview(input: CountdownInput): CountdownPreviewOccurrence[] {
    const now = new Date()
    const today = { y: now.getFullYear(), m: now.getMonth() + 1, d: now.getDate() }
    const minAt = input.allDay ? 0 : Math.floor(now.getTime() / 1000)
    return generatePreviewOccurrences(input, today, null, minAt, 3).map((o) => ({
      solarDate: o.solarDate,
      timeOfDay: o.timeOfDay,
      lunarLabel: o.lunarLabel,
      cycleNumber: o.cycleNumber,
      index: o.index,
      at: o.at,
    }))
  },

  add(input: CountdownInput): CountdownDetail {
    const now = new Date()
    const nowSec = Math.floor(now.getTime() / 1000)
    const item: StoredCountdown = {
      ...input,
      title: input.title.trim(),
      note: input.note.trim(),
      reminders: dedupeAndSortReminders(input.reminders),
      id: nextId++,
      createdAt: nowSec,
      updatedAt: nowSec,
      archivedAt: 0,
    }
    store = [item, ...store]
    return evaluateCountdownLocal(item, now)
  },

  update(id: number, input: CountdownInput): CountdownDetail {
    const now = new Date()
    const nowSec = Math.floor(now.getTime() / 1000)
    const idx = store.findIndex((it) => it.id === id)
    if (idx < 0) throw new Error(`Countdown #${id} not found`)
    const updated: StoredCountdown = {
      ...store[idx],
      ...input,
      title: input.title.trim(),
      note: input.note.trim(),
      reminders: dedupeAndSortReminders(input.reminders),
      updatedAt: nowSec,
    }
    store[idx] = updated
    return evaluateCountdownLocal(updated, now)
  },

  remove(id: number): void {
    store = store.filter((it) => it.id !== id)
  },

  setPinned(id: number, pinned: boolean): void {
    const target = store.find((it) => it.id === id)
    if (target) {
      target.pinned = pinned
      target.updatedAt = Math.floor(Date.now() / 1000)
    }
  },

  archive(id: number): void {
    const target = store.find((it) => it.id === id)
    if (target) {
      target.archivedAt = Math.floor(Date.now() / 1000)
    }
  },

  unarchive(id: number): void {
    const target = store.find((it) => it.id === id)
    if (target) {
      target.archivedAt = 0
    }
  },
}

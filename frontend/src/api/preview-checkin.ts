/**
 * 浏览器预览下的独立打卡数据。与 Wails 后端 API 一一对应，
 * 写操作由 api/checkin.ts 统一广播 checkin:updated。
 */
import { checkinAwardForStages } from '@/utils/game-rules'
import type {
  CheckinGoal,
  CheckinGoalDetail,
  CheckinHeatCell,
  CheckinHeatmap,
  CheckinRecord,
} from '@/types/checkin'

const DAY = 86400
const nowSec = (): number => Math.floor(Date.now() / 1000)

function ymd(ts: number): string {
  const d = new Date(ts * 1000)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

function dayValue(day: string): number {
  return new Date(`${day}T00:00:00`).getTime() / 1000
}

function addDays(ts: number, n: number): number {
  const d = new Date(ts * 1000)
  d.setDate(d.getDate() + n)
  return Math.floor(d.getTime() / 1000)
}

function shiftYmd(day: string, n: number): string {
  return ymd(addDays(dayValue(day), n))
}

let goalSeq = 100
let recordSeq = 1000
let goals: CheckinGoal[] = [
  { id: 1, title: '每天读书 30 分钟', durationDays: 30, startDay: ymd(addDays(nowSec(), -6)), endDay: ymd(addDays(nowSec(), 23)), createdAt: nowSec() - 6 * DAY, archivedAt: 0, renewCount: 2 },
  { id: 2, title: '早起喝水', durationDays: 7, startDay: ymd(addDays(nowSec(), -2)), endDay: ymd(addDays(nowSec(), 4)), createdAt: nowSec() - 2 * DAY, archivedAt: 0, renewCount: 0 },
  { id: 3, title: '练字', durationDays: 3, startDay: ymd(addDays(nowSec(), -5)), endDay: ymd(addDays(nowSec(), -3)), createdAt: nowSec() - 5 * DAY, archivedAt: 0, renewCount: 1 },
]

let records: CheckinRecord[] = []
// 阶段发放状态：stage -> 触发记录 ID，-1 表示升级前已达成但不补发。
const awardedStages = new Map<number, Map<string, number>>()
const stagesByRecord = new Map<number, string[]>()
function seed(): void {
  const today0 = addDays(nowSec(), 0)
  // 近一年贡献样例：按目标交错出现，形成深浅不一的格子
  for (let i = 0; i < 365; i += 1) {
    const dayTs = addDays(today0, -i)
    const day = ymd(dayTs)
    const hits = [
      { goalId: 1, on: (i * 17) % 13 < 7 },
      { goalId: 2, on: (i * 29) % 17 < 5 },
      { goalId: 3, on: i < 20 && i % 3 !== 2 },
    ]
    for (const hit of hits) {
      if (!hit.on) continue
      records.push({
        id: recordSeq++,
        goalId: hit.goalId,
        day,
        at: dayTs + 9 * 3600,
        backfill: false,
        streak: 1,
        stone: 10,
        cultivation: 5,
        stoneLedgerId: 0,
        cultivationLedgerId: 0,
      })
    }
  }
  // 让两个活跃目标在近期形成可见的连续段
  for (let i = 3; i >= 0; i -= 1) {
    const day = ymd(addDays(today0, -i))
    for (const goalId of [1, 2]) {
      const g = goals.find((x) => x.id === goalId)!
      if (records.some((r) => r.goalId === goalId && r.day === day)) continue
      if (day >= g.startDay && day <= g.endDay) {
        records.push({
          id: recordSeq++,
          goalId,
          day,
          at: dayTs(day) + 8 * 3600,
          backfill: false,
          streak: 5 - i,
          stone: 18,
          cultivation: 9,
          stoneLedgerId: 0,
          cultivationLedgerId: 0,
        })
      }
    }
  }
}
function dayTs(day: string): number {
  return Math.floor(dayValue(day))
}
seed()
seedAwardedStages()

function streakEnding(days: Set<string>, from: string): number {
  let cursor = from
  let streak = 0
  while (days.has(cursor)) {
    streak += 1
    cursor = shiftYmd(cursor, -1)
  }
  return streak
}

function streaks(days: Set<string>, today: string): { current: number; best: number } {
  if (!days.size) return { current: 0, best: 0 }
  const sorted = [...days].sort()
  let run = 0
  let best = 0
  let prev = ''
  for (const day of sorted) {
    run = prev && shiftYmd(prev, 1) === day ? run + 1 : 1
    best = Math.max(best, run)
    prev = day
  }
  const cursor = days.has(today) ? today : shiftYmd(today, -1)
  return { current: streakEnding(days, cursor), best }
}

function goalDayIndex(goal: CheckinGoal, day: string): number {
  return Math.floor((dayValue(day) - dayValue(goal.startDay)) / DAY) + 1
}

function allDaysCovered(goal: CheckinGoal, days: Set<string>): boolean {
  for (let d = goal.startDay; d <= goal.endDay; d = shiftYmd(d, 1)) {
    if (!days.has(d)) return false
  }
  return true
}

function seedAwardedStages(): void {
  for (const goal of goals) {
    const days = new Set(records.filter((r) => r.goalId === goal.id).map((r) => r.day))
    const best = streaks(days, goal.endDay).best
    const half = Math.ceil(goal.durationDays / 2)
    const flags = new Map<string, number>()
    if (best >= 3) flags.set('streak3', -1)
    if (best >= 7 || [...days].some((day) => goalDayIndex(goal, day) >= half)) flags.set('milestone', -1)
    if (allDaysCovered(goal, days)) flags.set('completion', -1)
    awardedStages.set(goal.id, flags)
  }
}

function stagesFor(goal: CheckinGoal, day: string, streak: number): string[] {
  const flags = awardedStages.get(goal.id) ?? new Map<string, number>()
  const days = new Set(records.filter((r) => r.goalId === goal.id).map((r) => r.day))
  days.add(day)
  const stages = ['base']
  if (!flags.has('streak3') && streak >= 3) stages.push('streak3')
  if (!flags.has('milestone') && (streak >= 7 || goalDayIndex(goal, day) >= Math.ceil(goal.durationDays / 2))) {
    stages.push('milestone')
  }
  if (!flags.has('completion') && allDaysCovered(goal, days)) stages.push('completion')
  return stages
}

function detailOf(goal: CheckinGoal): CheckinGoalDetail {
  const all = records.filter((r) => r.goalId === goal.id)
  const byDay = new Map(all.map((r) => [r.day, r]))
  const days = new Set(byDay.keys())
  const today = ymd(nowSec())
  const s = streaks(days, today)
  let remaining = 0
  for (let d = today; d <= goal.endDay; d = shiftYmd(d, 1)) remaining += 1
  let elapsed = 0
  for (let d = goal.startDay; d <= today && d <= goal.endDay; d = shiftYmd(d, 1)) elapsed += 1
  const progress = Math.min(1, Math.max(0, elapsed / Math.max(1, goal.durationDays)))
  return {
    goal: { ...goal },
    records: all.slice().sort((a, b) => (a.day < b.day ? 1 : a.day > b.day ? -1 : b.id - a.id)).slice(0, 60),
    currentStreak: s.current,
    bestStreak: s.best,
    checkedToday: days.has(today),
    nextAward: { streak: s.current + 1, ...checkinAwardForStages([]) },
    remainingDays: remaining,
    elapsedDays: elapsed,
    progress,
  }
}

export const previewCheckinService = {
  add(title: string, durationDays: number): CheckinGoal {
    const clean = title.trim()
    if (!clean) throw new Error('打卡名称不能为空')
    const days = Math.min(3650, Math.max(1, Math.floor(durationDays)))
    const start = ymd(nowSec())
    const goal: CheckinGoal = {
      id: ++goalSeq,
      title: clean.slice(0, 80),
      durationDays: days,
      startDay: start,
      endDay: shiftYmd(start, days - 1),
      createdAt: nowSec(),
      archivedAt: 0,
      renewCount: 0,
    }
    goals.push(goal)
    return { ...goal }
  },
  list(includeArchived = false): CheckinGoalDetail[] {
    return goals
      .filter((g) => includeArchived || !g.archivedAt)
      .slice()
      .sort((a, b) => a.archivedAt - b.archivedAt || b.id - a.id)
      .map(detailOf)
  },
  renew(id: number): void {
    const goal = goals.find((g) => g.id === id)
    if (!goal) throw new Error('打卡目标不存在')
    const start = ymd(nowSec())
    goal.startDay = start
    goal.endDay = shiftYmd(start, goal.durationDays - 1)
    goal.archivedAt = 0
    goal.renewCount += 1
    awardedStages.delete(goal.id)
  },
  archive(id: number): void {
    const goal = goals.find((g) => g.id === id)
    if (goal) goal.archivedAt = nowSec()
  },
  unarchive(id: number): void {
    const goal = goals.find((g) => g.id === id)
    if (goal) goal.archivedAt = 0
  },
  checkin(goalId: number, dayInput: string): CheckinRecord {
    const goal = goals.find((g) => g.id === goalId)
    if (!goal) throw new Error('打卡目标不存在')
    if (goal.archivedAt) throw new Error('打卡目标已归档')
    const today = ymd(nowSec())
    const day = dayInput ? ymd(dayValue(dayInput)) : today
    if (day > today || day < goal.startDay || day > goal.endDay) {
      throw new Error('打卡日期不在当前时限内')
    }
    if (records.some((r) => r.goalId === goalId && r.day === day)) {
      throw new Error('该自然日已经打卡')
    }
    const days = new Set(records.filter((r) => r.goalId === goalId).map((r) => r.day))
    const streak = streakEnding(days, shiftYmd(day, -1)) + 1
    const stages = stagesFor(goal, day, streak)
    const award = checkinAwardForStages(stages)
    const record: CheckinRecord = {
      id: ++recordSeq,
      goalId,
      day,
      at: nowSec(),
      backfill: day < today,
      streak,
      stone: award.stone,
      cultivation: award.cultivation,
      stoneLedgerId: 0,
      cultivationLedgerId: 0,
    }
    records.push(record)
    const flags = awardedStages.get(goalId) ?? new Map<string, number>()
    for (const stage of stages) {
      if (stage !== 'base') flags.set(stage, record.id)
    }
    awardedStages.set(goalId, flags)
    stagesByRecord.set(record.id, stages.filter((stage) => stage !== 'base'))
    return { ...record }
  },
  undo(recordId: number): void {
    const record = records.find((r) => r.id === recordId)
    if (record) {
      const flags = awardedStages.get(record.goalId)
      for (const stage of stagesByRecord.get(recordId) ?? []) {
        if (flags?.get(stage) === recordId) flags.delete(stage)
      }
    }
    stagesByRecord.delete(recordId)
    records = records.filter((r) => r.id !== recordId)
  },
  heatmap(): CheckinHeatmap {
    const today0 = addDays(nowSec(), 0)
    const weekday = (new Date(today0 * 1000).getDay() + 6) % 7
    const monday = addDays(today0, -weekday)
    const start = addDays(monday, -7 * 52)
    const end = addDays(monday, 6)
    const counts = new Map<string, number>()
    let total = 0
    for (const r of records) {
      if (r.day < ymd(start) || r.day > ymd(end)) continue
      counts.set(r.day, (counts.get(r.day) ?? 0) + 1)
      total += 1
    }
    const heatmap: CheckinHeatCell[] = []
    for (let ts = start; ts <= end; ts = addDays(ts, 1)) {
      const day = ymd(ts)
      heatmap.push({ date: day, count: counts.get(day) ?? 0 })
    }
    return { heatmap, heatStart: ymd(start), heatEnd: ymd(end), total }
  },
}

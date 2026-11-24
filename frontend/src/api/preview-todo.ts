/**
 * 浏览器预览（npm run dev，非 Wails 运行时）下的 TODO 样例数据与服务。
 *
 * 与 Wails 后端暴露的 API 一一对应：新增可带截止日期、改名、改期、拖拽改序、
 * 带条件搜索、级联完成/删除、统计。预览里的写操作由 api/todo.ts 统一广播，
 * 让「事件驱动刷新」在浏览器里也有相同的行为。
 */
import type {
  TodoPriority,
  TodoTask,
  TodoStats,
  TodoStatus,
  TodoAgeBucket,
  TodoDailyCount,
  TodoDueBucket,
  TodoHeatCell,
  TodoPriorityBucket,
  TodoReorderItem,
  TodoCheckinPlan,
  TodoCheckinRecord,
  TodoCheckinDetail,
  TodoCheckinHeatmap,
} from '@/types/todo'
import { checkinAwardFor } from '@/utils/game-rules'

const DAY = 86400
const nowSec = (): number => Math.floor(Date.now() / 1000)

/** 相对今天第 offsetDays 天、当天的 hour:minute（用于造临期样例） */
function at(offsetDays: number, hour: number, minute = 0): number {
  const d = new Date()
  d.setDate(d.getDate() + offsetDays)
  d.setHours(hour, minute, 0, 0)
  return Math.floor(d.getTime() / 1000)
}

function mk(
  id: number,
  parentId: number,
  title: string,
  done: boolean,
  ageDays: number,
  doneDaysAgo = 0,
  dueAt = 0,
  priority: TodoPriority = 1,
): TodoTask {
  const createdAt = nowSec() - Math.floor(ageDays * DAY)
  const doneAt = done ? nowSec() - Math.floor(doneDaysAgo * DAY) : 0
  return {
    id,
    parentId,
    title,
    done,
    status: done ? 'done' : 'todo',
    createdAt,
    doneAt,
    orderNo: createdAt,
    note: '',
    dueAt,
    priority,
    droppedAt: 0,
    frozenAt: 0,
    failedAt: 0,
    startedAt: 0,
    focusSec: 0,
  }
}

/** 把某条任务直接置为指定状态（仅用于构造样例数据） */
function forceStatus(id: number, status: TodoStatus): void {
  const t = tasks.find((x) => x.id === id)
  if (!t) return
  applyStatusTo(t, status, nowSec() - 2 * DAY)
}

let seq = 1000
let tasks: TodoTask[] = [
  mk(1, 0, '完成工作台 TODO 模块', true, 6, 1, 0, 3),
  // 两条已完成任务带截止日期：一条按时、一条逾期，预览里守约率才有样本
  mk(11, 1, '设计数据模型与 API', true, 6, 2, at(-1, 18), 3),
  mk(12, 1, '实现后端 service（SQLite）', true, 5, 1.5, at(-3, 18), 3),
  mk(13, 1, '实现前端视图与图表', true, 4, 0.5, 0, 3),
  mk(2, 0, '准备周会演示', false, 2, 0, at(0, 18, 0), 3),
  mk(21, 2, '整理功能截图', false, 1, 0, 0, 2),
  mk(22, 2, '写演讲稿', true, 1.2, 0.8, 0, 2),
  mk(3, 0, '读书《设计心理学》', false, 22, 0, at(-1, 15, 0), 2),
  mk(4, 0, '健身计划', false, 3, 0, at(2, 9, 0), 1),
  mk(41, 4, '周一跑步 5km', true, 3, 2, 0, 1),
  mk(42, 4, '周三力量训练', false, 2, 0, 0, 1),
  mk(5, 0, '修复登录页偶发白屏', false, 0.1, 0, at(0, 20, 30), 3),
  mk(6, 0, '学习 Rust 异步', false, 11, 0, 0, 1),
  mk(7, 0, '整理桌面文件', true, 9, 7, 0, 1),
]

// 预览数据里各留一条封存样例，便于直接查看「已冻结 / 已放弃」折叠分组
forceStatus(6, 'frozen')
forceStatus(7, 'dropped')

// 再留一条「进行中」样例，浏览器预览里也能看到左侧进行中卡片与进度条
tasks.find((t) => t.id === 5)!.startedAt = nowSec() - 20 * 60
tasks.find((t) => t.id === 5)!.focusSec = 45 * 60

/** 本地自然日 00:00（unix 秒） */
function dayStartOf(ts: number): number {
  const d = new Date(ts * 1000)
  d.setHours(0, 0, 0, 0)
  return Math.floor(d.getTime() / 1000)
}

/** 在「某天 00:00」的基础上加减天数，规避夏令时偏移 */
function addDays(ts: number, n: number): number {
  const d = new Date(ts * 1000)
  d.setDate(d.getDate() + n)
  return Math.floor(d.getTime() / 1000)
}

/** MM-DD 标签 */
function mdLabel(ts: number): string {
  const d = new Date(ts * 1000)
  return `${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

/** YYYY-MM-DD 标签（热力图用） */
function ymdLabel(ts: number): string {
  const d = new Date(ts * 1000)
  return `${d.getFullYear()}-${mdLabel(ts)}`
}

// ---------------------------------------------------------------------------
// 打卡预览状态：与 Go 侧 todo_checkin_plans / todo_checkins 同口径，
// 只是不接修行账本（预览里没有真实流水）；金额用同一份 game-rules 计算。
// ---------------------------------------------------------------------------
const DAY_SEC = 86400
const checkinPlans = new Map<number, TodoCheckinPlan>()
let checkinRecords: TodoCheckinRecord[] = []
let checkinSeq = 1

/** 造一批年度贡献样例，让浏览器预览里能看到与截图同形的热力图 */
function seedCheckinRecords(): void {
  const today0 = dayStartOf(nowSec())
  for (let i = 0; i < 365; i += 1) {
    const dayTs = addDays(today0, -i)
    const day = ymdLabel(dayTs)
    const candidates: Array<{ id: number; hit: boolean }> = [
      { id: 4, hit: (i * 17) % 13 < 7 },
      { id: 3, hit: (i * 29) % 17 < 5 },
      { id: 2, hit: i < 12 && i % 3 !== 2 },
    ]
    for (const c of candidates) {
      if (!c.hit) continue
      checkinRecords.push({
        id: checkinSeq++,
        taskId: c.id,
        day,
        at: dayTs + 9 * 3600,
        backfill: false,
        streak: 1,
        stone: 0,
        cultivation: 0,
        stoneLedgerId: 0,
        cultivationLedgerId: 0,
      })
    }
  }
}
seedCheckinRecords()

function checkinDayValue(day: string): number {
  return new Date(`${day}T00:00:00`).getTime() / 1000
}

function shiftYmd(day: string, offset: number): string {
  const d = new Date(`${day}T00:00:00`)
  d.setDate(d.getDate() + offset)
  return ymdLabel(d.getTime() / 1000)
}

function checkinStreakOf(days: Set<string>, fromDay: string): number {
  let cursor = checkinDayValue(fromDay)
  let streak = 0
  while (days.has(ymdLabel(cursor))) {
    streak += 1
    cursor = addDays(cursor, -1)
  }
  return streak
}

function checkinStreaks(days: Set<string>, today: string): { current: number; best: number } {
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
  const cursor = days.has(today) ? today : ymdLabel(addDays(checkinDayValue(today), -1))
  return { current: checkinStreakOf(days, cursor), best }
}

function planEndDay(plan: TodoCheckinPlan): string {
  if (!plan.periodDays) return ''
  return ymdLabel(addDays(checkinDayValue(plan.startDay), plan.periodDays - 1))
}

/**
 * 与 Go 侧 todo.Service.Stats 同口径的本地实现。
 * 浏览器预览没有后端，这里必须逐项对齐，否则「预览好看、真实数据不对」。
 */
function computeStats(list: TodoTask[]): TodoStats {
  const now = nowSec()
  const today0 = dayStartOf(now)
  const tomorrow0 = addDays(today0, 1)
  const yest0 = addDays(today0, -1)
  const week0 = addDays(today0, -7)
  const prev0 = addDays(today0, -14)
  const days14Start = addDays(today0, -13)
  const nowDate = new Date(today0 * 1000)

  // 热力图范围：本周一往前 52 周 → 本周日（一年 53 列）
  const weekdayOffset = (nowDate.getDay() + 6) % 7
  const monday = addDays(today0, -weekdayOffset)
  const heatStart = addDays(monday, -7 * 52)
  const heatEnd = addDays(monday, 6)

  let total = 0
  let done = 0
  let unfinished = 0
  let dropped = 0
  let frozen = 0
  let failed = 0
  let running = 0
  let completedYesterday = 0
  let createdYesterday = 0
  let completedLast7Days = 0
  let completedPrev7Days = 0
  let createdLast7Days = 0
  let within3 = 0
  let within7 = 0
  let within30 = 0
  let overdueUnfinished = 0
  let ageSum = 0
  let dueDone = 0
  let onTimeDone = 0

  const buckets: TodoAgeBucket[] = [
    { label: '1天内', count: 0 },
    { label: '1–3天', count: 0 },
    { label: '3–7天', count: 0 },
    { label: '7–30天', count: 0 },
    { label: '30天以上', count: 0 },
  ]
  const dueHealth: TodoDueBucket[] = [
    { key: 'overdue', label: '已逾期', count: 0 },
    { key: 'today', label: '今天', count: 0 },
    { key: 'd3', label: '3天内', count: 0 },
    { key: 'd7', label: '7天内', count: 0 },
    { key: 'later', label: '更远', count: 0 },
    { key: 'none', label: '无期限', count: 0 },
  ]
  const prioTotal = new Map<number, number>()
  const prioDone = new Map<number, number>()
  const doneDays = new Set<number>()
  const dailyDone = new Map<number, number>()
  const dailyCreated = new Map<number, number>()
  const heatDone = new Map<number, number>()
  const cycles: number[] = []

  for (const t of list) {
    // 新建口径：任何状态都算
    if (t.createdAt >= yest0 && t.createdAt < today0) createdYesterday++
    if (t.createdAt >= week0) createdLast7Days++
    if (t.createdAt >= days14Start && t.createdAt < tomorrow0) {
      const k = dayStartOf(t.createdAt)
      dailyCreated.set(k, (dailyCreated.get(k) ?? 0) + 1)
    }

    if (t.status === 'done') {
      total++
      done++
      prioTotal.set(t.priority, (prioTotal.get(t.priority) ?? 0) + 1)
      prioDone.set(t.priority, (prioDone.get(t.priority) ?? 0) + 1)
      if (t.doneAt > 0) {
        const day = dayStartOf(t.doneAt)
        doneDays.add(day)
        if (t.doneAt >= yest0 && t.doneAt < today0) completedYesterday++
        if (t.doneAt >= week0) completedLast7Days++
        else if (t.doneAt >= prev0) completedPrev7Days++
        if (t.doneAt >= days14Start && t.doneAt < tomorrow0) {
          dailyDone.set(day, (dailyDone.get(day) ?? 0) + 1)
        }
        if (t.doneAt >= heatStart && t.doneAt <= addDays(heatEnd, 1)) {
          heatDone.set(day, (heatDone.get(day) ?? 0) + 1)
        }
        if (t.doneAt > t.createdAt) cycles.push((t.doneAt - t.createdAt) / 3600)
        if (t.dueAt > 0) {
          dueDone++
          if (t.doneAt <= t.dueAt) onTimeDone++
        }
      }
      continue
    }

    if (t.status === 'todo') {
      total++
      unfinished++
      prioTotal.set(t.priority, (prioTotal.get(t.priority) ?? 0) + 1)
      if (t.startedAt > 0) running++

      const age = (now - t.createdAt) / DAY
      ageSum += age
      if (age < 1) buckets[0].count++
      else if (age < 3) buckets[1].count++
      else if (age < 7) buckets[2].count++
      else if (age < 30) buckets[3].count++
      else buckets[4].count++
      if (age <= 3) within3++
      if (age <= 7) within7++
      if (age <= 30) within30++

      if (t.dueAt <= 0) dueHealth[5].count++
      else if (t.dueAt < now) {
        dueHealth[0].count++
        overdueUnfinished++
      } else if (t.dueAt < tomorrow0) dueHealth[1].count++
      else if ((t.dueAt - now) / DAY <= 3) dueHealth[2].count++
      else if ((t.dueAt - now) / DAY <= 7) dueHealth[3].count++
      else dueHealth[4].count++
      continue
    }

    if (t.status === 'dropped') dropped++
    else if (t.status === 'frozen') frozen++
    else if (t.status === 'failed') failed++
  }

  const dailyCompleted: TodoDailyCount[] = []
  const dailyCreatedList: TodoDailyCount[] = []
  for (let i = 0; i < 14; i++) {
    const ts = addDays(days14Start, i)
    dailyCompleted.push({ date: mdLabel(ts), count: dailyDone.get(ts) ?? 0 })
    dailyCreatedList.push({ date: mdLabel(ts), count: dailyCreated.get(ts) ?? 0 })
  }

  const heatmap: TodoHeatCell[] = []
  for (let ts = heatStart; ts <= heatEnd; ts = addDays(ts, 1)) {
    heatmap.push({ date: ymdLabel(ts), count: heatDone.get(ts) ?? 0 })
  }

  const byPriority: TodoPriorityBucket[] = [1, 2, 3].map((p) => {
    const all = prioTotal.get(p) ?? 0
    const ok = prioDone.get(p) ?? 0
    return { priority: p, total: all, done: ok, todo: all - ok }
  })

  let activeDays30 = 0
  for (let ts = addDays(today0, -29); ts <= today0; ts = addDays(ts, 1)) {
    if (doneDays.has(ts)) activeDays30++
  }

  cycles.sort((a, b) => a - b)
  const avgCycleHours = cycles.length ? cycles.reduce((s, h) => s + h, 0) / cycles.length : 0
  const medianCycleHours = cycles.length
    ? cycles.length % 2 === 1
      ? cycles[(cycles.length - 1) / 2]
      : (cycles[cycles.length / 2 - 1] + cycles[cycles.length / 2]) / 2
    : 0

  const { current, best } = streakOf(doneDays, today0)

  return {
    total,
    done,
    unfinished,
    dropped,
    frozen,
    failed,
    running,
    completedYesterday,
    createdYesterday,
    completedLast7Days,
    completedPrev7Days,
    createdLast7Days,
    unfinishedByAge: buckets,
    unfinishedWithin3d: within3,
    unfinishedWithin7d: within7,
    unfinishedWithin30d: within30,
    avgAgeDays: unfinished ? ageSum / unfinished : 0,
    dailyCompleted,
    dailyCreated: dailyCreatedList,
    heatmap,
    heatStart: ymdLabel(heatStart),
    heatEnd: ymdLabel(heatEnd),
    byPriority,
    dueHealth,
    overdueUnfinished,
    currentStreak: current,
    bestStreak: best,
    activeDays30,
    avgCycleHours,
    medianCycleHours,
    dueDone,
    onTimeDone,
    onTimeRate: dueDone ? onTimeDone / dueDone : 0,
  }
}

/** 连续完成天数：今天还没完成不算断档，从昨天往前数 */
function streakOf(days: Set<number>, today0: number): { current: number; best: number } {
  if (days.size === 0) return { current: 0, best: 0 }
  const keys = [...days].sort((a, b) => a - b)
  let run = 1
  let best = 1
  for (let i = 1; i < keys.length; i++) {
    if (addDays(keys[i - 1], 1) === keys[i]) {
      run++
      if (run > best) best = run
    } else {
      run = 1
    }
  }
  let cursor = today0
  if (!days.has(cursor)) cursor = addDays(cursor, -1)
  let current = 0
  while (days.has(cursor)) {
    current++
    cursor = addDays(cursor, -1)
  }
  return { current, best }
}

/** 把状态与四个时间戳一起写到任务上，保证 done 与 status 自洽（对齐后端语义） */
function applyStatusTo(t: TodoTask, status: TodoStatus, ts: number): void {
  t.status = status
  t.done = status === 'done'
  t.doneAt = status === 'done' ? ts : 0
  t.droppedAt = status === 'dropped' ? ts : 0
  t.frozenAt = status === 'frozen' ? ts : 0
  t.failedAt = status === 'failed' ? ts : 0
  // 任务离场就停表，与 Go 侧 setStatusCascade 一致
  t.startedAt = 0
  t.focusSec = 0
}

/** 按谓词把状态级联到子孙（谓词对每一层重新求值，与后端 SQL 的条件一致） */
function cascadeStatus(
  list: TodoTask[],
  id: number,
  status: TodoStatus,
  ts: number,
  pred: (t: TodoTask) => boolean,
): void {
  for (const t of list) {
    if (t.parentId !== id || !pred(t)) continue
    applyStatusTo(t, status, ts)
    cascadeStatus(list, t.id, status, ts, pred)
  }
}

function collectDescendants(list: TodoTask[], id: number, acc: Set<number>): void {
  for (const t of list) {
    if (t.parentId === id && !acc.has(t.id)) {
      acc.add(t.id)
      collectDescendants(list, t.id, acc)
    }
  }
}

export const previewTodoService = {
  list(): TodoTask[] {
    return tasks.map((t) => ({ ...t }))
  },
  search(keyword: string): TodoTask[] {
    const k = keyword.trim().toLowerCase()
    if (!k) return tasks.map((t) => ({ ...t }))
    return tasks
      .filter((t) => t.title.toLowerCase().includes(k) || t.note.toLowerCase().includes(k))
      .map((t) => ({ ...t }))
  },
  add(title: string, parentId = 0, dueAt = 0): TodoTask {
    const id = ++seq
    const t = mk(id, parentId, title, false, 0, 0, dueAt)
    tasks.push(t)
    return { ...t }
  },
  addWithPriority(title: string, priority: TodoPriority, parentId = 0, dueAt = 0): TodoTask {
    const id = ++seq
    const t = mk(id, parentId, title, false, 0, 0, dueAt, priority)
    tasks.push(t)
    return { ...t }
  },
  setPriority(id: number, priority: TodoPriority): void {
    const t = tasks.find((x) => x.id === id)
    if (t) t.priority = priority
  },
  setTitle(id: number, title: string): void {
    const t = tasks.find((x) => x.id === id)
    if (t) t.title = title
  },
  setDue(id: number, dueAt: number): void {
    const t = tasks.find((x) => x.id === id)
    if (t) t.dueAt = dueAt
  },
  reorder(items: TodoReorderItem[]): void {
    for (const item of items) {
      const t = tasks.find((x) => x.id === item.id)
      if (t) {
        t.parentId = item.parent_id
        t.orderNo = item.order_no
      }
    }
  },
  toggle(id: number): void {
    const t = tasks.find((x) => x.id === id)
    if (!t) return
    const ts = nowSec()
    const target: TodoStatus = t.status === 'done' ? 'todo' : 'done'
    applyStatusTo(t, target, ts)
    cascadeStatus(tasks, id, target, ts, () => true)
  },
  /** 切换状态并级联子孙，规则与 Go 侧 setStatusCascade 保持一致 */
  setStatus(id: number, status: TodoStatus): void {
    const t = tasks.find((x) => x.id === id)
    if (!t) return
    const from = t.status
    const ts = nowSec()
    applyStatusTo(t, status, ts)
    if (status === 'dropped' || status === 'frozen' || status === 'failed') {
      // 封存：只带走仍在办的子孙，已完成的保持完成
      cascadeStatus(tasks, id, status, ts, (c) => c.status === 'todo')
    } else if (status === 'done') {
      // 完成：整棵子树一起完成
      cascadeStatus(tasks, id, status, ts, () => true)
    } else if (from === 'done') {
      // 取消完成：整棵子树重新打开
      cascadeStatus(tasks, id, status, ts, () => true)
    } else if (from === 'dropped' || from === 'frozen' || from === 'failed') {
      // 恢复封存：只回滚与自身原状态相同的子孙
      cascadeStatus(tasks, id, status, ts, (c) => c.status === from)
    }
  },
  /** 恢复为待办 */
  restore(id: number): void {
    this.setStatus(id, 'todo')
  },
  remove(id: number): void {
    const remove = new Set<number>([id])
    collectDescendants(tasks, id, remove)
    tasks = tasks.filter((t) => !remove.has(t.id))
    checkinRecords = checkinRecords.filter((r) => !remove.has(r.taskId))
    for (const taskId of remove) checkinPlans.delete(taskId)
  },
  setNote(id: number, note: string): void {
    const t = tasks.find((x) => x.id === id)
    if (t) t.note = note
  },
  /** 开始计时：计划时长按「到截止的剩余时间」，否则默认 25 分钟（对齐 Go 侧 StartFocus） */
  startFocus(id: number): number {
    const t = tasks.find((x) => x.id === id)
    if (!t) throw new Error(`任务 ${id} 不存在`)
    if (t.status === 'done') throw new Error('已完成的任务不能开始计时')
    if (t.status !== 'todo') throw new Error('已封存的任务请先恢复再开始')
    if (t.startedAt > 0 && t.focusSec > 0) return t.focusSec
    const now = nowSec()
    let span = 25 * 60
    if (t.dueAt > now) span = t.dueAt - now
    t.startedAt = now
    t.focusSec = span
    return span
  },
  stopFocus(id: number): void {
    const t = tasks.find((x) => x.id === id)
    if (!t) return
    t.startedAt = 0
    t.focusSec = 0
  },
  extendFocus(id: number, addSec: number): void {
    const t = tasks.find((x) => x.id === id)
    if (!t || t.startedAt <= 0) throw new Error(`任务 ${id} 不在进行中`)
    if (addSec <= 0) throw new Error('追加时长必须大于 0')
    t.focusSec += addSec
  },
  failFocus(id: number): void {
    this.setStatus(id, 'failed')
  },
  stats(): TodoStats {
    return computeStats(tasks)
  },
  setCheckinPlan(taskId: number, periodDays: number): void {
    if (!tasks.some((t) => t.id === taskId)) throw new Error(`任务 ${taskId} 不存在`)
    const startDay = ymdLabel(nowSec())
    checkinPlans.set(taskId, {
      taskId,
      periodDays: Math.max(0, Math.floor(periodDays)),
      startDay,
      endDay: periodDays > 0 ? planEndDay({ taskId, periodDays, startDay, endDay: '', createdAt: 0 }) : '',
      createdAt: nowSec(),
    })
  },
  clearCheckinPlan(taskId: number): void {
    checkinPlans.delete(taskId)
  },
  checkin(taskId: number, dayInput: string): TodoCheckinRecord {
    const plan = checkinPlans.get(taskId)
    if (!plan) throw new Error('请先为该任务开启打卡周期')
    const today = ymdLabel(nowSec())
    const day = dayInput ? ymdLabel(checkinDayValue(dayInput)) : today
    if (day > today) throw new Error('不能提前打卡未来的日期')
    if (day < plan.startDay || (plan.endDay && day > plan.endDay)) {
      throw new Error('打卡日期不在当前周期范围内')
    }
    if (checkinRecords.some((r) => r.taskId === taskId && r.day === day)) {
      throw new Error('该自然日已经打卡')
    }
    const task = tasks.find((t) => t.id === taskId)
    if (!task) throw new Error(`任务 ${taskId} 不存在`)
    const days = new Set(checkinRecords.filter((r) => r.taskId === taskId).map((r) => r.day))
    const streak = checkinStreakOf(days, shiftYmd(day, -1)) + 1
    const award = checkinAwardFor(task.priority, streak)
    const record: TodoCheckinRecord = {
      id: checkinSeq++,
      taskId,
      day,
      at: nowSec(),
      backfill: day < today,
      streak,
      stone: award.stone,
      cultivation: award.cultivation,
      stoneLedgerId: 0,
      cultivationLedgerId: 0,
    }
    checkinRecords.push(record)
    return { ...record }
  },
  undoCheckin(recordId: number): void {
    checkinRecords = checkinRecords.filter((r) => r.id !== recordId)
  },
  checkinDetail(taskId: number): TodoCheckinDetail {
    const plan = checkinPlans.get(taskId) ? { ...checkinPlans.get(taskId)! } : null
    const records = checkinRecords
      .filter((r) => r.taskId === taskId)
      .slice()
      .sort((a, b) => (a.day === b.day ? b.id - a.id : a.day < b.day ? 1 : -1))
      .slice(0, 60)
      .map((r) => ({ ...r }))
    const today = ymdLabel(nowSec())
    const days = new Set(checkinRecords.filter((r) => r.taskId === taskId).map((r) => r.day))
    const streaks = checkinStreaks(days, today)
    const priority = tasks.find((t) => t.id === taskId)?.priority ?? 1
    let remainingDays = -1
    if (plan?.periodDays) {
      remainingDays = Math.max(
        0,
        Math.round((checkinDayValue(plan.endDay) - checkinDayValue(today)) / DAY_SEC) + 1,
      )
    }
    return {
      plan,
      records,
      currentStreak: streaks.current,
      bestStreak: streaks.best,
      checkedToday: days.has(today),
      nextAward: { streak: streaks.current + 1, ...checkinAwardFor(priority, streaks.current + 1) },
      remainingDays,
    }
  },
  checkinHeatmap(): TodoCheckinHeatmap {
    const today0 = dayStartOf(nowSec())
    const weekdayOffset = (new Date(today0 * 1000).getDay() + 6) % 7
    const monday = addDays(today0, -weekdayOffset)
    const start = addDays(monday, -7 * 52)
    const end = addDays(monday, 6)
    const counts = new Map<string, number>()
    let total = 0
    for (const r of checkinRecords) {
      if (r.day < ymdLabel(start) || r.day > ymdLabel(end)) continue
      counts.set(r.day, (counts.get(r.day) ?? 0) + 1)
      total += 1
    }
    const heatmap: TodoHeatCell[] = []
    for (let ts = start; ts <= end; ts = addDays(ts, 1)) {
      const day = ymdLabel(ts)
      heatmap.push({ date: day, count: counts.get(day) ?? 0 })
    }
    return { heatmap, heatStart: ymdLabel(start), heatEnd: ymdLabel(end), total }
  },
}

/**
 * 浏览器预览（npm run dev，非 Wails 运行时）下的 TODO 样例数据与服务。
 *
 * 仅当未运行在 Wails 运行时 + DEV 构建时由 api/todo.ts 调用，
 * 生产构建时整段被摇树移除。提供一个带级联的内存数据层，
 * 让「新增 / 勾选 / 删除 / 统计」在预览里也能完整跑通，便于确认界面与图表。
 */
import type { TodoTask, TodoStats, TodoAgeBucket, TodoDailyCount } from '@/types/todo'

const DAY = 86400
const nowSec = (): number => Math.floor(Date.now() / 1000)

function mk(
  id: number,
  parentId: number,
  title: string,
  done: boolean,
  ageDays: number,
  doneDaysAgo = 0,
): TodoTask {
  const createdAt = nowSec() - Math.floor(ageDays * DAY)
  const doneAt = done ? nowSec() - Math.floor(doneDaysAgo * DAY) : 0
  return { id, parentId, title, done, createdAt, doneAt, orderNo: createdAt, note: '' }
}

// 样例树：覆盖「刚建 / 数小时 / 数天 / 超一月」与「已完成 / 未完成」各种状态，
// 让年龄分桶、时间窗、趋势折线都有内容可看。
let seq = 1000
let tasks: TodoTask[] = [
  mk(1, 0, '完成 WorkBuddy TODO 模块', true, 6, 1),
  mk(11, 1, '设计数据模型与 API', true, 6, 2),
  mk(12, 1, '实现后端 service（SQLite）', true, 5, 1.5),
  mk(13, 1, '实现前端视图与图表', true, 4, 0.5),
  mk(2, 0, '准备周会演示', false, 2),
  mk(21, 2, '整理功能截图', false, 1),
  mk(22, 2, '写演讲稿', true, 1.2, 0.8),
  mk(3, 0, '读书《设计心理学》', false, 22),
  mk(4, 0, '健身计划', false, 3),
  mk(41, 4, '周一跑步 5km', true, 3, 2),
  mk(42, 4, '周三力量训练', false, 2),
  mk(5, 0, '修复登录页偶发白屏', false, 0.1),
  mk(6, 0, '学习 Rust 异步', false, 11),
  mk(7, 0, '整理桌面文件', true, 9, 7),
]

function computeStats(list: TodoTask[]): TodoStats {
  const now = nowSec()
  const today0 = (() => {
    const d = new Date()
    d.setHours(0, 0, 0, 0)
    return Math.floor(d.getTime() / 1000)
  })()
  const yest0 = today0 - DAY
  const week0 = today0 - 7 * DAY
  const days14Start = today0 - 13 * DAY

  const total = list.length
  const done = list.filter((t) => t.done).length
  const unfinished = total - done

  const completedYesterday = list.filter(
    (t) => t.done && t.doneAt >= yest0 && t.doneAt < today0,
  ).length
  const completedLast7Days = list.filter((t) => t.done && t.doneAt >= week0).length
  const createdLast7Days = list.filter((t) => t.createdAt >= week0).length

  const buckets: TodoAgeBucket[] = [
    { label: '1天内', count: 0 },
    { label: '1–3天', count: 0 },
    { label: '3–7天', count: 0 },
    { label: '7–30天', count: 0 },
    { label: '30天以上', count: 0 },
  ]
  let within3 = 0
  let within7 = 0
  let within30 = 0
  for (const t of list) {
    if (t.done) continue
    const age = (now - t.createdAt) / DAY
    if (age < 1) buckets[0].count++
    else if (age < 3) buckets[1].count++
    else if (age < 7) buckets[2].count++
    else if (age < 30) buckets[3].count++
    else buckets[4].count++
    if (age <= 3) within3++
    if (age <= 7) within7++
    if (age <= 30) within30++
  }

  const dailyMap = new Map<string, number>()
  for (const t of list) {
    if (!t.done || t.doneAt < days14Start) continue
    const d = new Date(t.doneAt * 1000)
    const key = `${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
    dailyMap.set(key, (dailyMap.get(key) ?? 0) + 1)
  }
  const dailyCompleted: TodoDailyCount[] = []
  for (let i = 0; i < 14; i++) {
    const d = new Date((days14Start + i * DAY) * 1000)
    const key = `${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
    dailyCompleted.push({ date: key, count: dailyMap.get(key) ?? 0 })
  }

  return {
    total,
    done,
    unfinished,
    completedYesterday,
    completedLast7Days,
    createdLast7Days,
    unfinishedByAge: buckets,
    unfinishedWithin3d: within3,
    unfinishedWithin7d: within7,
    unfinishedWithin30d: within30,
    dailyCompleted,
  }
}

function cascade(list: TodoTask[], id: number, done: boolean, ts: number): void {
  for (const t of list) {
    if (t.parentId === id) {
      t.done = done
      t.doneAt = done ? ts : 0
      cascade(list, t.id, done, ts)
    }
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
  add(title: string, parentId = 0): TodoTask {
    const id = ++seq
    const t = mk(id, parentId, title, false, 0)
    tasks.push(t)
    return { ...t }
  },
  toggle(id: number): void {
    const t = tasks.find((x) => x.id === id)
    if (!t) return
    const ts = nowSec()
    t.done = !t.done
    t.doneAt = t.done ? ts : 0
    cascade(tasks, id, t.done, ts)
  },
  remove(id: number): void {
    const remove = new Set<number>([id])
    collectDescendants(tasks, id, remove)
    tasks = tasks.filter((t) => !remove.has(t.id))
  },
  setNote(id: number, note: string): void {
    const t = tasks.find((x) => x.id === id)
    if (t) t.note = note
  },
  stats(): TodoStats {
    return computeStats(tasks)
  },
}

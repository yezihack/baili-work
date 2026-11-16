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
  TodoReorderItem,
} from '@/types/todo'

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
  mk(1, 0, '完成 WorkBuddy TODO 模块', true, 6, 1, 0, 3),
  mk(11, 1, '设计数据模型与 API', true, 6, 2, 0, 3),
  mk(12, 1, '实现后端 service（SQLite）', true, 5, 1.5, 0, 3),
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

  // 口径与后端一致：只在办（todo + done）参与完成度，封存状态单列
  const inPlay = list.filter((t) => t.status === 'todo' || t.status === 'done')
  const total = inPlay.length
  const done = inPlay.filter((t) => t.status === 'done').length
  const unfinished = inPlay.filter((t) => t.status === 'todo').length
  const dropped = list.filter((t) => t.status === 'dropped').length
  const frozen = list.filter((t) => t.status === 'frozen').length

  const completedYesterday = list.filter(
    (t) => t.status === 'done' && t.doneAt >= yest0 && t.doneAt < today0,
  ).length
  const completedLast7Days = list.filter((t) => t.status === 'done' && t.doneAt >= week0).length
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
    if (t.status !== 'todo') continue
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
    if (t.status !== 'done' || t.doneAt < days14Start) continue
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
    dropped,
    frozen,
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

/** 把状态与三个时间戳一起写到任务上，保证 done 与 status 自洽（对齐后端语义） */
function applyStatusTo(t: TodoTask, status: TodoStatus, ts: number): void {
  t.status = status
  t.done = status === 'done'
  t.doneAt = status === 'done' ? ts : 0
  t.droppedAt = status === 'dropped' ? ts : 0
  t.frozenAt = status === 'frozen' ? ts : 0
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
    if (status === 'dropped' || status === 'frozen') {
      // 封存：只带走仍在办的子孙，已完成的保持完成
      cascadeStatus(tasks, id, status, ts, (c) => c.status === 'todo')
    } else if (status === 'done') {
      // 完成：整棵子树一起完成
      cascadeStatus(tasks, id, status, ts, () => true)
    } else if (from === 'done') {
      // 取消完成：整棵子树重新打开
      cascadeStatus(tasks, id, status, ts, () => true)
    } else if (from === 'dropped' || from === 'frozen') {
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
  },
  setNote(id: number, note: string): void {
    const t = tasks.find((x) => x.id === id)
    if (t) t.note = note
  },
  stats(): TodoStats {
    return computeStats(tasks)
  },
}

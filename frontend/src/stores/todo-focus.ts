/**
 * 「进行中」全局状态：左侧进行中卡片、任务行 / 看板卡片上的标记都读这里。
 *
 * 为什么不放在页面里：
 *   - 进行中卡片挂在左侧导航上，始终存在，切页不丢计时；
 *   - 到点确认弹窗必须「不管在哪个页面」都能弹出来，只能由常驻组件驱动；
 *   - 后端在 startedAt/focusSec 上落库，刷新 / 重启后倒计时接着走，所以状态必须以
 *     库里的任务列表为真相，页面组件只做投影。
 *
 * 计时走一个 1 秒的本地定时器（只有存在进行中任务时才开），进度直接由
 * startedAt + focusSec + now 现算，不再多存一份会漂移的计数。
 */
import { defineStore } from 'pinia'
import { computed, ref, watch } from 'vue'

import {
  extendTaskFocus,
  failTaskFocus,
  loadTasks,
  setTaskStatus,
  startTaskFocus,
  stopTaskFocus,
  subscribeTodoEvents,
} from '@/api/todo'
import { focusProgress, isFocusing, type TodoFocusProgress } from '@/utils/todo-focus'
import type { TodoTask } from '@/types/todo'

export interface TodoFocusSession {
  task: TodoTask
  progress: TodoFocusProgress
}

export const useTodoFocusStore = defineStore('todo-focus', () => {
  const tasks = ref<TodoTask[]>([])
  /** 独立时钟：1 秒一跳，只在有进行中任务时运行 */
  const now = ref(Date.now())
  const loaded = ref(false)
  const loading = ref(false)

  /** 到点后正在等用户表态的任务（弹窗）；同一时刻只问一个，其余排队 */
  const promptId = ref<number | null>(null)
  const queue = ref<number[]>([])
  /**
   * 已经问过的会话（键 = id:开始时刻:计划时长）。追加时间后计划时长变化 → 键变化，
   * 下一次到点会重新询问，不会因为「问过一次」就永远静音。
   */
  const asked = new Set<string>()

  const sessions = computed<TodoFocusSession[]>(() => {
    const out: TodoFocusSession[] = []
    for (const t of tasks.value) {
      const p = focusProgress(t, now.value)
      if (p) out.push({ task: t, progress: p })
    }
    return out.sort((a, b) => a.task.startedAt - b.task.startedAt)
  })

  const sessionMap = computed(() => new Map(sessions.value.map((s) => [s.task.id, s] as const)))

  /** 按任务 ID 取会话（含 1 秒一跳的进度）：行内 / 看板卡片都用它，避免各算一套超时 */
  function sessionOf(id: number): TodoFocusSession | undefined {
    return sessionMap.value.get(id)
  }
  const promptSession = computed(
    () => sessions.value.find((s) => s.task.id === promptId.value) ?? null,
  )
  /** 顶部状态条要用的「进行中」计数（含已到点还在等确认的） */
  const expiredCount = computed(() => sessions.value.filter((s) => s.progress.expired).length)

  /** 计划到点时刻（unix 秒）：用来在状态栏选出「最该被看到」的那条 */
  function dueAtOf(s: TodoFocusSession): number {
    return s.task.startedAt + s.task.focusSec
  }

  /**
   * 最需要关注的一条会话：已到点优先，其次到点时刻最早。
   *
   * 底部状态栏只有一格位置，用它来回答「现在最该看哪件事」——已到点等确认的
   * 永远排在进行中的前面，否则就是最快到期的那条。
   */
  const nextDueSession = computed<TodoFocusSession | null>(() => {
    const list = sessions.value
    if (!list.length) return null
    const expired = list.filter((s) => s.progress.expired)
    const pool = expired.length ? expired : list
    return pool.reduce((a, b) => (dueAtOf(a) <= dueAtOf(b) ? a : b))
  })

  function keyOf(task: TodoTask): string {
    return `${task.id}:${task.startedAt}:${task.focusSec}`
  }

  // ---------------------------------------------------------------------------
  // 到点提示：把刚过点的会话排进队列
  // ---------------------------------------------------------------------------
  function enqueueExpired(): void {
    for (const s of sessions.value) {
      if (!s.progress.expired) continue
      const key = keyOf(s.task)
      if (asked.has(key)) continue
      asked.add(key)
      if (!queue.value.includes(s.task.id)) queue.value.push(s.task.id)
    }
    // 只保留「仍在进行中且计划没变」的键，其余（完成 / 暂停 / 追加过时间）就清掉
    for (const k of [...asked]) {
      const id = Number(k.split(':')[0])
      const t = tasks.value.find((x) => x.id === id)
      if (!t || !isFocusing(t) || keyOf(t) !== k) asked.delete(k)
    }
    openNextPrompt()
  }

  function openNextPrompt(): void {
    if (promptId.value !== null) return
    while (queue.value.length) {
      const id = queue.value.shift() as number
      // 队列里的任务可能已经被完成 / 暂停，弹之前再确认一次
      const hit = sessions.value.find((s) => s.task.id === id)
      if (!hit || !hit.progress.expired) continue
      promptId.value = id
      return
    }
  }

  /** 关掉弹窗但不做选择（稍后再说）：任务仍然停在「已到点」状态等你处理 */
  function dismissPrompt(): void {
    promptId.value = null
    openNextPrompt()
  }

  // ---------------------------------------------------------------------------
  // 数据
  // ---------------------------------------------------------------------------
  async function refresh(): Promise<void> {
    loading.value = true
    try {
      tasks.value = await loadTasks()
      loaded.value = true
      enqueueExpired()
    } finally {
      loading.value = false
    }
  }

  async function ensureLoaded(): Promise<void> {
    if (loaded.value || loading.value) return
    await refresh()
  }

  /** 任何写操作之后都重拉一次：以后端为准，避免本地推测出半套状态 */
  async function mutate(fn: () => Promise<unknown>): Promise<void> {
    await fn()
    try {
      await refresh()
    } catch {
      // 刷新失败不覆盖写操作本身的错误提示
    }
  }

  async function start(id: number): Promise<number> {
    let span = 0
    await mutate(async () => {
      span = await startTaskFocus(id)
    })
    // 换了一次会话，之前「已问过」的记录作废
    const t = tasks.value.find((x) => x.id === id)
    if (t) asked.delete(keyOf(t))
    return span
  }

  async function stop(id: number): Promise<void> {
    await mutate(() => stopTaskFocus(id))
  }

  async function extend(id: number, addSec: number): Promise<void> {
    await mutate(() => extendTaskFocus(id, addSec))
  }

  async function fail(id: number): Promise<void> {
    await mutate(() => failTaskFocus(id))
  }

  async function finish(id: number): Promise<void> {
    await mutate(() => setTaskStatus(id, 'done'))
  }

  // ---------------------------------------------------------------------------
  // 时钟：只在有会话时跑，空闲时不留定时器
  // ---------------------------------------------------------------------------
  let timer: number | undefined

  function tick(): void {
    now.value = Date.now()
    enqueueExpired()
  }

  function stopTimer(): void {
    if (timer) {
      window.clearInterval(timer)
      timer = undefined
    }
  }

  watch(
    () => sessions.value.length,
    (n) => {
      if (n > 0 && !timer) {
        now.value = Date.now()
        timer = window.setInterval(tick, 1000)
      } else if (n === 0) {
        stopTimer()
        // 会话清空后弹窗 / 队列也没有意义了
        promptId.value = null
        queue.value = []
      }
    },
  )

  // 页面可见性变化时立刻校时：窗口在后台时定时器可能被节流，回前台要马上对齐
  function onVisible(): void {
    if (document.visibilityState !== 'hidden' && sessions.value.length) tick()
  }

  let unsubscribe: (() => void) | undefined

  function attach(): void {
    if (unsubscribe) return
    unsubscribe = subscribeTodoEvents({ onUpdated: () => void refresh() })
    document.addEventListener('visibilitychange', onVisible)
    void ensureLoaded()
  }

  function detach(): void {
    unsubscribe?.()
    unsubscribe = undefined
    document.removeEventListener('visibilitychange', onVisible)
    stopTimer()
  }

  return {
    tasks,
    sessions,
    expiredCount,
    nextDueSession,
    promptSession,
    loaded,
    loading,
    attach,
    detach,
    refresh,
    ensureLoaded,
    sessionOf,
    start,
    stop,
    extend,
    fail,
    finish,
    dismissPrompt,
  }
})

/**
 * 「进行中」计时的纯函数层：进度、倒计时、文案格式。
 *
 * 会话只有两个字段：startedAt（开始时刻，unix 秒）与 focusSec（计划总时长，秒）。
 * 进度 = 已用 / 计划，全部现算，不落库；因此改截止日期、重启应用都不会让进度错位。
 *
 * 依赖时间的地方一律把 now 作为入参传进来，方便复用共享时钟（useNowTick）与单测。
 */
import type { TodoTask } from '@/types/todo'

/**
 * 单次追加的时长档位（秒）：30 分钟 → 48 小时，共 8 档。
 * 弹窗里的滑块按索引取值（0..7），label 同时用于刻度与确认按钮文案。
 */
export const FOCUS_EXTEND_OPTIONS: Array<{ label: string; sec: number }> = [
  { label: '30 分钟', sec: 30 * 60 },
  { label: '1 小时', sec: 60 * 60 },
  { label: '2 小时', sec: 2 * 60 * 60 },
  { label: '4 小时', sec: 4 * 60 * 60 },
  { label: '8 小时', sec: 8 * 60 * 60 },
  { label: '16 小时', sec: 16 * 60 * 60 },
  { label: '24 小时', sec: 24 * 60 * 60 },
  { label: '48 小时', sec: 48 * 60 * 60 },
]

export interface TodoFocusProgress {
  /** 已用秒数（可能大于计划时长） */
  elapsedSec: number
  /** 剩余秒数：到点后为 0 */
  remainSec: number
  /** 完成百分比 0..100（到点即 100，不越界） */
  percent: number
  /** 是否已到点（计划时间用完） */
  expired: boolean
  /** 是否进入「最后 20%」的告急区间 */
  urgent: boolean
}

/** 判断任务是否「进行中」：未完成且已经点过开始 */
export function isFocusing(t: TodoTask): boolean {
  return t.status === 'todo' && t.startedAt > 0
}

/** 计算某个任务的计时进度；没在计时返回 null */
export function focusProgress(t: TodoTask, now: number): TodoFocusProgress | null {
  if (!isFocusing(t) || t.focusSec <= 0) return null
  const startMs = t.startedAt * 1000
  const spanMs = t.focusSec * 1000
  const elapsedMs = Math.max(0, now - startMs)
  const percent = Math.min(100, Math.max(0, (elapsedMs / spanMs) * 100))
  return {
    elapsedSec: Math.floor(elapsedMs / 1000),
    remainSec: Math.max(0, Math.ceil((spanMs - elapsedMs) / 1000)),
    percent,
    expired: elapsedMs >= spanMs,
    urgent: percent >= 80 && elapsedMs < spanMs,
  }
}

/** 计划时长的人话：「45 分钟」「1 小时 20 分」 */
export function focusSpanText(sec: number): string {
  if (sec <= 0) return '—'
  if (sec < 60) return `${Math.round(sec)} 秒`
  const mins = Math.round(sec / 60)
  if (mins < 60) return `${mins} 分钟`
  const h = Math.floor(mins / 60)
  const m = mins % 60
  return m ? `${h} 小时 ${m} 分` : `${h} 小时`
}

/**
 * 剩余时间：走表时给「12:34」（不足 1 小时）或「1:02:34」，
 * 让进度条旁边的数字每秒都在变，但字宽稳定（tabular-nums）。
 */
export function focusRemainText(sec: number): string {
  const s = Math.max(0, Math.floor(sec))
  const h = Math.floor(s / 3600)
  const m = Math.floor((s % 3600) / 60)
  const ss = s % 60
  const pad = (n: number): string => String(n).padStart(2, '0')
  return h > 0 ? `${h}:${pad(m)}:${pad(ss)}` : `${pad(m)}:${pad(ss)}`
}

/** 已用时长：给卡片副标题用（「已用 20 分钟 / 计划 45 分钟」） */
export function focusElapsedText(sec: number): string {
  if (sec < 60) return '不到 1 分钟'
  const mins = Math.floor(sec / 60)
  if (mins < 60) return `${mins} 分钟`
  const h = Math.floor(mins / 60)
  const m = mins % 60
  return m ? `${h} 小时 ${m} 分` : `${h} 小时`
}

/**
 * 状态栏紧凑文案与多任务排序纯函数（供 AppStatusBar 与单测共用）。
 */

const GB = 1024 ** 3

function trimTrailingZero(text) {
  return text.endsWith('.0') ? text.slice(0, -2) : text
}

/**
 * 格式化百分比（状态栏紧凑展示，避免出现 100.0% 拉宽）。
 */
export function formatPercentCompact(percent) {
  const v = Number(percent)
  if (!Number.isFinite(v) || v <= 0) return '0.0%'
  if (v >= 99.95) return '100%'
  return `${v.toFixed(1)}%`
}

/**
 * 状态栏紧凑容量对（已用 / 总量，如 35.9/64G、10.2/16G、1.6/8G）。
 * 相比「35.85 / 63.85 GB」缩短一半以上字符数，精确 2 位小数放在悬浮提示里展示。
 */
export function formatCompactGBPair(usedBytes, totalBytes) {
  const total = Number(totalBytes)
  if (!Number.isFinite(total) || total <= 0) return '—'
  const used = Math.max(0, Number(usedBytes) || 0)
  const usedGB = used / GB
  const totalGB = total / GB

  const usedText = usedGB >= 100 ? String(Math.round(usedGB)) : usedGB.toFixed(1)
  const totalText =
    totalGB >= 10 ? String(Math.round(totalGB)) : trimTrailingZero(totalGB.toFixed(1))

  return `${usedText}/${totalText}G`
}

/**
 * 悬浮提示用的精确容量对（保留 2 位小数，如 35.85 / 63.85 GB）。
 */
export function formatExactGBPair(usedBytes, totalBytes) {
  const total = Number(totalBytes)
  if (!Number.isFinite(total) || total <= 0) return '—'
  const used = Math.max(0, Number(usedBytes) || 0)
  return `${(used / GB).toFixed(2)} / ${(total / GB).toFixed(2)} GB`
}

/**
 * 精简健康提醒在状态栏上的名称：去掉末尾冗余的「提醒」二字（护眼提醒 → 护眼）。
 * 若剥离后为空则保留原名。
 */
export function compactHealthTitle(title) {
  const raw = String(title ?? '').trim()
  if (!raw) return '健康'
  if (raw.endsWith('提醒') && raw.length > 2) {
    return raw.slice(0, -2)
  }
  return raw
}

/** 后端下发的 3 项内建任务短标签（状态栏宽度有限，按当前语言展示）。 */
const BUILTIN_TASK_SHORT_KEYS = new Map([
  ['sit', 'health.task.sit.short'],
  ['water', 'health.task.water.short'],
  ['eye', 'health.task.eye.short'],
])

/**
 * 状态栏健康标题：内建任务走三语短标签，自定义任务保留用户原文并去掉末尾「提醒」。
 */
export function compactLocalizedHealthTitle(task, t) {
  const id = String(task?.id ?? '').trim().toLowerCase()
  const key = BUILTIN_TASK_SHORT_KEYS.get(id)
  if (key && typeof t === 'function') {
    const localized = t(key)
    if (localized && localized !== key) return localized
  }
  return compactHealthTitle(task?.title)
}

/**
 * 排序进行中任务列表：已到点排最前，其次按最快到期升序（与 nextDueSession 保持一致）。
 */
export function sortFocusSessionsForBar(sessions) {
  const list = Array.isArray(sessions) ? sessions : []
  return list.toSorted((a, b) => {
    const aExp = a?.progress?.expired ? 1 : 0
    const bExp = b?.progress?.expired ? 1 : 0
    if (aExp !== bExp) return bExp - aExp
    const aDue = (a?.task?.startedAt ?? 0) + (a?.task?.focusSec ?? 0)
    const bDue = (b?.task?.startedAt ?? 0) + (b?.task?.focusSec ?? 0)
    return aDue - bDue
  })
}

/**
 * 汇总已启用的健康提醒并按剩余时间升序排列（暂停单任务排在末尾），供状态栏悬浮清单展示。
 */
export function listActiveHealthItems(tasks, runtimes) {
  const byId = new Map((tasks ?? []).map((t) => [t.id, t]))
  const out = []
  for (const rt of runtimes ?? []) {
    if (!rt.enabled) continue
    const task = byId.get(rt.id)
    if (!task) continue
    out.push({ task, runtime: rt })
  }
  return out.toSorted((a, b) => {
    const aPaused = a.runtime.taskPaused ? 1 : 0
    const bPaused = b.runtime.taskPaused ? 1 : 0
    if (aPaused !== bPaused) return aPaused - bPaused
    return (a.runtime.remainingSec ?? 0) - (b.runtime.remainingSec ?? 0)
  })
}

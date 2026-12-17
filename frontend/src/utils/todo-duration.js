/**
 * 任务「历经时长」的纯函数层。
 *
 * 两条口径并列展示：
 *   - 自然时长：创建时刻 → 现在（在办）/ 完成 / 失败 / 放弃 / 冻结时刻；
 *   - 专注累计：已结算的 focusTotalSec + 当前会话实际用时。
 *
 * 当前会话的用时按 min(now - startedAt, focusSec) 计，与后端 StopFocus /
 * setStatusCascade 的结算口径一致：到点之后不再继续累加。
 * 依赖时间的地方一律把 nowMs 作为入参传入，便于复用共享时钟与单测。
 */

/** 任务结束时刻（unix 秒）；仍在办时取当前时刻 */
function endAtOf(task, nowSec) {
  switch (task.status) {
    case 'done':
      return task.doneAt || nowSec
    case 'failed':
      return task.failedAt || nowSec
    case 'dropped':
      return task.droppedAt || nowSec
    case 'frozen':
      return task.frozenAt || nowSec
    default:
      return nowSec
  }
}

/** 自然历经时长（秒）。状态时间戳缺失时回退到当前时刻，避免出现负数。 */
export function naturalElapsedSec(task, nowMs) {
  const nowSec = Math.floor(nowMs / 1000)
  return Math.max(0, endAtOf(task, nowSec) - (task.createdAt || 0))
}

/** 累计专注时长（秒），含当前正在进行的会话。 */
export function focusElapsedSec(task, nowMs) {
  const nowSec = Math.floor(nowMs / 1000)
  let total = Math.max(0, task.focusTotalSec || 0)
  if (task.status === 'todo' && task.startedAt > 0 && task.focusSec > 0) {
    total += Math.min(Math.max(nowSec - task.startedAt, 0), task.focusSec)
  }
  return total
}

/** 时长文案：按量级自适应，最多两段，避免把任务行撑宽。 */
export function formatDuration(sec, locale = 'zh-CN') {
  const s = Math.max(0, Math.floor(sec || 0))
  const mins = Math.floor(s / 60)
  const hours = Math.floor(mins / 60)
  const restMin = mins % 60
  const days = Math.floor(hours / 24)
  const restHour = hours % 24

  if (locale === 'en') {
    if (s < 60) return `${s}s`
    if (mins < 60) return `${mins} min`
    if (hours < 24) return restMin ? `${hours}h ${restMin}m` : `${hours}h`
    return restHour ? `${days}d ${restHour}h` : `${days}d`
  }

  if (locale === 'ja') {
    if (s < 60) return `${s}秒`
    if (mins < 60) return `${mins}分`
    if (hours < 24) return restMin ? `${hours}時間${restMin}分` : `${hours}時間`
    return restHour ? `${days}日${restHour}時間` : `${days}日`
  }

  if (s < 60) return `${s} 秒`
  if (mins < 60) return `${mins} 分钟`
  if (hours < 24) return restMin ? `${hours} 小时 ${restMin} 分` : `${hours} 小时`
  return restHour ? `${days} 天 ${restHour} 小时` : `${days} 天`
}

/** 看板紧凑文案：不带空格，如「3天4时」「1时20分」。 */
export function formatDurationCompact(sec, locale = 'zh-CN') {
  const s = Math.max(0, Math.floor(sec || 0))
  const mins = Math.floor(s / 60)
  const hours = Math.floor(mins / 60)
  const restMin = mins % 60
  const days = Math.floor(hours / 24)
  const restHour = hours % 24

  if (locale === 'en') {
    if (s < 60) return `${s}s`
    if (mins < 60) return `${mins}m`
    if (hours < 24) return restMin ? `${hours}h${restMin}m` : `${hours}h`
    return restHour ? `${days}d${restHour}h` : `${days}d`
  }

  if (locale === 'ja') {
    if (s < 60) return `${s}秒`
    if (mins < 60) return `${mins}分`
    if (hours < 24) return restMin ? `${hours}時間${restMin}分` : `${hours}時間`
    return restHour ? `${days}日${restHour}時間` : `${days}日`
  }

  if (s < 60) return `${s}秒`
  if (mins < 60) return `${mins}分`
  if (hours < 24) return restMin ? `${hours}时${restMin}分` : `${hours}时`
  return restHour ? `${days}天${restHour}时` : `${days}天`
}

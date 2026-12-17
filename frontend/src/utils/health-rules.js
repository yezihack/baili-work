/**
 * 健康管理模块纯规则与格式化函数。
 *
 * 与 internal/health/model.go 保持严格一致（内建 3 款提示音与媒体模式由
 * scripts/check-conventions.mjs 机械校验 parity），使用 .js + .d.ts 便于 node:test 直接断言。
 */

/** 默认提供的 3 个内置提示音（与 Go 侧 SoundPresetChime / Zen / Pulse 一一对应） */
export const HEALTH_SOUND_PRESETS = [
  { id: 'chime', name: '清泉风铃', description: '清澈温暖的大三和弦风铃音，舒缓不刺耳' },
  { id: 'zen', name: '空灵颂钵', description: '柔和悠长的泛音颂钵声，适合闭目放松' },
  { id: 'pulse', name: '轻快双音', description: '清晰利落的现代双音敲击，提示辨识度高' },
]

/** 默认锁屏媒体处理策略（与 Go 侧 DefaultSettings().LockMediaMode 对齐） */
export const HEALTH_DEFAULT_MEDIA_MODE = 'all'

/** 默认动态错峰排程策略（与 Go 侧 DefaultSettings().DynamicSpacingStrategy 对齐） */
export const HEALTH_DEFAULT_DYNAMIC_STRATEGY = 'balanced'

/** 动态错峰排程 3 档策略（与 Go 侧 DynamicStrategyCompact / Balanced / Relaxed 一一对应） */
export const HEALTH_DYNAMIC_STRATEGIES = [
  {
    value: 'compact',
    label: '紧凑保频',
    description: '温和避让连环打断，单次顺延幅度较小，优先贴近原始提醒频率。',
  },
  {
    value: 'balanced',
    label: '智能均衡',
    description: '根据活跃周期、休息时长与时间轴空隙动态居中错峰，兼顾专注与健康节奏。',
  },
  {
    value: 'relaxed',
    label: '深度专注',
    description: '每次休息后预留更充裕的无打扰专注窗口，最大程度减少短时连续中断。',
  },
]

/** 锁屏时长快捷预设（秒），包含 120s 与 180s 久坐常用档位 */
export const HEALTH_LOCK_DURATION_PRESETS = [10, 20, 30, 60, 120, 180]

/** 锁屏媒体处理 3 档策略（与 Go 侧 MediaModeNone / Video / All 一一对应） */
export const HEALTH_MEDIA_MODES = [
  {
    value: 'none',
    label: '不暂停媒体',
    description: '锁屏休息时不干预任何外部播放器和内置音乐，保持当前音频继续播放。',
  },
  {
    value: 'video',
    label: '仅暂停识别到的视频',
    description: '仅暂停 Windows 系统明确报告为视频的媒体会话（如网页/本地视频），不打断音乐。',
  },
  {
    value: 'all',
    label: '暂停全部媒体',
    description: '暂停系统全部播放中的媒体会话、正在出声的本地播放器及工作台内置音乐。',
  },
]

export const HEALTH_TASK_ICONS = [
  { value: 'sit', label: '久坐' },
  { value: 'water', label: '补水' },
  { value: 'eye', label: '护眼' },
  { value: 'stretch', label: '拉伸' },
  { value: 'custom', label: '自定义' },
]

/** 把秒数格式化为等宽倒计时 MM:SS 或 HH:MM:SS */
export function formatHealthCountdown(seconds) {
  const safe = Math.max(0, Math.floor(Number(seconds) || 0))
  const hours = Math.floor(safe / 3600)
  const mins = Math.floor((safe % 3600) / 60)
  const secs = safe % 60
  const mm = String(mins).padStart(2, '0')
  const ss = String(secs).padStart(2, '0')
  if (hours > 0) {
    return `${String(hours).padStart(2, '0')}:${mm}:${ss}`
  }
  return `${mm}:${ss}`
}

/** 格式化锁屏倒计时短读数（>=60s 用 M:SS，否则用 NN 秒） */
export function formatLockClock(seconds) {
  const safe = Math.max(0, Math.floor(Number(seconds) || 0))
  const mins = Math.floor(safe / 60)
  const secs = safe % 60
  return `${String(mins).padStart(2, '0')}:${String(secs).padStart(2, '0')}`
}

/** 校验并规范化 HH:mm 定点时间列表，返回去重排序后的合法时间与无效项 */
export function parseDailyTimesList(items) {
  const valid = []
  const invalid = []
  const seen = new Set()
  for (const raw of items ?? []) {
    const s = String(raw ?? '').trim()
    if (!s) continue
    const m = /^(\d{1,2}):(\d{2})$/.exec(s)
    if (!m) {
      invalid.push(s)
      continue
    }
    const hh = Number(m[1])
    const mm = Number(m[2])
    if (hh < 0 || hh > 23 || mm < 0 || mm > 59) {
      invalid.push(s)
      continue
    }
    const canon = `${String(hh).padStart(2, '0')}:${String(mm).padStart(2, '0')}`
    if (!seen.has(canon)) {
      seen.add(canon)
      valid.push(canon)
    }
  }
  valid.sort()
  return { valid, invalid }
}

/** 计算锁屏是否允许推迟及提示文案（与 Go 侧 Engine.checkCanSnooze 语义对齐） */
export function evaluateLockSnooze(lock) {
  if (!lock) return { allowed: false, hint: '' }
  if (lock.canSnooze) {
    return {
      allowed: true,
      hint: `剩余可推迟 ${Math.max(0, lock.maxSnoozeCount - lock.currentSnooze)} 次`,
    }
  }
  return {
    allowed: false,
    hint: lock.snoozeBlockedHint || (lock.maxSnoozeCount <= 0 ? '已禁止推迟' : '已达推迟上限'),
  }
}

/** 计算当前最近即将触发的活跃任务，供状态栏与仪表盘快速展示 */
export function pickNextDueTask(tasks, runtimes) {
  const byId = new Map((tasks ?? []).map((t) => [t.id, t]))
  let best = null
  for (const rt of runtimes ?? []) {
    if (!rt.enabled || rt.taskPaused) continue
    const task = byId.get(rt.id)
    if (!task) continue
    if (!best || rt.remainingSec < best.runtime.remainingSec) {
      best = { task, runtime: rt }
    }
  }
  return best
}

/** 计算剩余比例（0–100，用于进度条） */
export function countdownProgressPercent(remainingSec, totalSec) {
  const total = Math.max(1, Number(totalSec) || 1)
  const rem = Math.max(0, Math.min(total, Number(remainingSec) || 0))
  return Math.round(((total - rem) / total) * 100)
}

/** 计算每日定点任务（HH:mm 列表）距离下一次触发的剩余秒数与触发时刻 */
export function computeDailyNext(dailyTimes, nowDate = new Date()) {
  const { valid } = parseDailyTimesList(dailyTimes)
  if (valid.length === 0) return { remainingSec: 0, nextTriggerAt: '' }
  const nowSec = nowDate.getHours() * 3600 + nowDate.getMinutes() * 60 + nowDate.getSeconds()
  let bestRem = -1
  let bestLabel = ''
  for (const hm of valid) {
    const [hh, mm] = hm.split(':').map(Number)
    const targetSec = hh * 3600 + mm * 60
    let rem = targetSec - nowSec
    if (rem <= 0) rem += 24 * 3600
    if (bestRem < 0 || rem < bestRem) {
      bestRem = rem
      bestLabel = hm
    }
  }
  return { remainingSec: bestRem, nextTriggerAt: bestLabel }
}

/** 将动态追加秒数格式化为紧凑角标（如 +5m、+45s、+1m30s） */
export function formatDynamicDeltaShort(seconds) {
  const safe = Math.max(0, Math.round(Number(seconds) || 0))
  if (safe === 0) return '+0s'
  if (safe % 60 === 0) return `+${safe / 60}m`
  if (safe < 60) return `+${safe}s`
  return `+${Math.floor(safe / 60)}m${safe % 60}s`
}

/** 将动态时长格式化为自然中文表达（如 5 分钟、45 秒、1 分 30 秒） */
export function formatDynamicDuration(seconds) {
  const safe = Math.max(0, Math.round(Number(seconds) || 0))
  if (safe === 0) return '0 秒'
  if (safe % 60 === 0) return `${safe / 60} 分钟`
  if (safe < 60) return `${safe} 秒`
  return `${Math.floor(safe / 60)} 分 ${safe % 60} 秒`
}

/** 汇总单次动态错峰事件为可读中文说明 */
export function summarizeDynamicAdjustEvent(ev) {
  if (!ev || !Array.isArray(ev.adjustments) || ev.adjustments.length === 0) return ''
  const parts = ev.adjustments.map(
    (item) => `「${item.taskTitle}」+${formatDynamicDuration(item.addedSec)}`,
  )
  return `${ev.triggerTitle} 休息完成后，动态闹钟已自动为临近的 ${parts.join('、')} 错峰顺延`
}

/** 按策略档位与活跃闹钟最短周期估算预览态动态安全间距（秒，与 Go 侧算法对齐） */
export function estimateDynamicSafeGapSec(minIntervalSec, restDurationSec = 30, strategy = 'balanced') {
  const minInt = Math.max(0, Math.floor(Number(minIntervalSec) || 0))
  if (minInt <= 0) return 0
  const profiles = {
    compact: { baseRatio: 0.28, maxSafeRatio: 0.42, maxSafeGapSec: 480, restWeight: 0.75, maxRestRatio: 0.12, maxRestBonusSec: 120 },
    balanced: { baseRatio: 0.35, maxSafeRatio: 0.5, maxSafeGapSec: 720, restWeight: 1.0, maxRestRatio: 0.15, maxRestBonusSec: 180 },
    relaxed: { baseRatio: 0.45, maxSafeRatio: 0.55, maxSafeGapSec: 900, restWeight: 1.25, maxRestRatio: 0.2, maxRestBonusSec: 240 },
  }
  const prof = profiles[strategy] ?? profiles.balanced
  const periodGap = Math.round(minInt * prof.baseRatio)
  const restCap = Math.min(prof.maxRestBonusSec, Math.floor(minInt * prof.maxRestRatio))
  const restBonus = Math.min(Math.round(Math.max(0, Number(restDurationSec) || 0) * prof.restWeight), Math.max(0, restCap))
  const minFloor = Math.min(60, Math.max(15, Math.floor(minInt / 4)))
  const maxCap = Math.max(minFloor, Math.min(prof.maxSafeGapSec, Math.floor(minInt * prof.maxSafeRatio)))
  return Math.max(minFloor, Math.min(maxCap, periodGap + restBonus))
}

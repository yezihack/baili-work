/**
 * 音乐模块的时间格式化口径（毫秒用于曲目标签，秒用于播放器进度）。
 *
 * 播放器与曲目列表共用这里的转换，避免各处对无效值的处理不一致：
 * 曲目标签无有效时长显示 --:--，播放器进度无有效秒数显示 0:00。
 */

/** 毫秒时长 → m:ss，用于曲目、队列与搜索结果列表。 */
export function formatDuration(ms: number): string {
  if (!Number.isFinite(ms) || ms <= 0) return '--:--'
  const total = Math.floor(ms / 1000)
  return `${Math.floor(total / 60)}:${String(total % 60).padStart(2, '0')}`
}

/** 秒 → m:ss，用于播放器进度与正在播放卡。 */
export function formatTime(sec: number): string {
  if (!Number.isFinite(sec) || sec < 0) return '0:00'
  const m = Math.floor(sec / 60)
  const s = Math.floor(sec % 60)
  return `${m}:${String(s).padStart(2, '0')}`
}

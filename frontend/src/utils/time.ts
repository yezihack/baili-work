/**
 * 人性化相对时间：把 unix 秒转成「刚刚 / x 分钟前 / x 小时前 / 昨天 / 前天 / x 天前 …」。
 */

export function relativeTime(ts: number): string {
  if (!ts || ts <= 0) return ''
  const diff = Math.floor(Date.now() / 1000) - ts
  if (diff < 60) return '刚刚'
  if (diff < 3600) return `${Math.floor(diff / 60)} 分钟前`
  if (diff < 86400) return `${Math.floor(diff / 3600)} 小时前`
  const days = Math.floor(diff / 86400)
  if (days === 1) return '昨天'
  if (days === 2) return '前天'
  if (days < 30) return `${days} 天前`
  if (days < 365) return `${Math.floor(days / 30)} 个月前`
  return `${Math.floor(days / 365)} 年前`
}

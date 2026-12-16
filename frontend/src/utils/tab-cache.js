/**
 * 多标签 LRU 缓存键管理器（驱动 ViewContainer 的 <KeepAlive :max="6">）。
 * 保持最近访问的 N 个标签实例活跃，超限时淘汰最久未用项，关闭标签时立即剔除。
 */

export const DEFAULT_KEEP_ALIVE_MAX = 6

export function touchTabCache(cacheKeys, key, max = DEFAULT_KEEP_ALIVE_MAX) {
  if (!key) return cacheKeys.slice()
  const next = cacheKeys.filter((k) => k !== key)
  next.push(key)
  if (next.length > max) {
    return next.slice(next.length - max)
  }
  return next
}

export function pruneTabCache(cacheKeys, openKeys, activeKey = '', max = DEFAULT_KEEP_ALIVE_MAX) {
  const openSet = new Set(openKeys)
  let next = cacheKeys.filter((k) => openSet.has(k))
  if (activeKey && openSet.has(activeKey)) {
    next = touchTabCache(next, activeKey, max)
  }
  return next
}

export function clampSidebarWidth(width, min = 180, max = 320) {
  const n = Number(width)
  if (!Number.isFinite(n)) return 224
  return Math.round(Math.min(max, Math.max(min, n)))
}

export const DEFAULT_KEEP_ALIVE_MAX: number
export function touchTabCache(cacheKeys: string[], key: string, max?: number): string[]
export function pruneTabCache(cacheKeys: string[], openKeys: string[], activeKey?: string, max?: number): string[]
export function clampSidebarWidth(width: number, min?: number, max?: number): number

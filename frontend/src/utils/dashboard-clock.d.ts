/** 解析 Go 侧 `2006-01-02 15:04:05` 时间字符串，失败返回 null */
export function parseServerTime(text: string | null | undefined): number | null
/** 毫秒时间戳 → 本地时区 `YYYY-MM-DD HH:mm:ss` */
export function formatClockTime(ms: number): string
/** 秒数 → 本地化口语运行时长 */
export function fmtUptime(sec: number, locale?: string): string
/** 按自然日对比快照日期与今天，给出标签与是否陈旧 */
export function snapshotFreshness(
  latestDate: string,
  todayDate: string,
  locale?: string,
): { label: string; stale: boolean }

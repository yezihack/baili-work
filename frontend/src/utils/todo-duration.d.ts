import type { SupportedLocale } from '@/utils/locale'
import type { TodoTask } from '@/types/todo'

/** 自然历经时长（秒）：创建 → 现在 / 完成 / 失败 / 放弃 / 冻结 */
export declare function naturalElapsedSec(task: TodoTask, nowMs: number): number

/** 累计专注时长（秒），含当前进行中的会话 */
export declare function focusElapsedSec(task: TodoTask, nowMs: number): number

/** 时长文案：「3 天 4 小时」「1 小时 20 分」 */
export declare function formatDuration(sec: number, locale?: SupportedLocale): string

/** 看板紧凑文案：「3天4时」「1时20分」 */
export declare function formatDurationCompact(sec: number, locale?: SupportedLocale): string

import type { HealthTaskConfig, HealthTaskRuntime } from '@/types/health'
import type { TodoFocusSession } from '@/stores/todo-focus'
import type { HealthTranslate } from '@/utils/health-rules'

export interface StatusBarHealthItem {
  task: HealthTaskConfig
  runtime: HealthTaskRuntime
}

export function formatPercentCompact(percent: number): string
export function formatCompactGBPair(usedBytes: number, totalBytes: number): string
export function formatExactGBPair(usedBytes: number, totalBytes: number): string
export function compactHealthTitle(title: string): string
export function compactLocalizedHealthTitle(
  task: { id?: string; title?: string } | null | undefined,
  t?: HealthTranslate | null,
): string
export function sortFocusSessionsForBar(sessions: TodoFocusSession[]): TodoFocusSession[]
export function listActiveHealthItems(
  tasks: HealthTaskConfig[],
  runtimes: HealthTaskRuntime[],
): StatusBarHealthItem[]

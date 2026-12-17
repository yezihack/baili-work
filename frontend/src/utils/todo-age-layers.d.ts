import type { TodoAgeTierKey, TodoTaskNode } from '@/types/todo'

export const AGE_TIER_ORDER: readonly TodoAgeTierKey[]
export const DORMANT_TIER_ORDER: readonly Exclude<TodoAgeTierKey, 'recent'>[]

export interface TodoAgeTierGroup {
  key: TodoAgeTierKey
  nodes: TodoTaskNode[]
  count: number
  overdueCount: number
  focusingCount: number
}

export interface TodoAgeCounts {
  all: number
  recent: number
  d3: number
  d7: number
  m1: number
  dormant: number
}

export interface TodoAgeProportion {
  key: TodoAgeTierKey
  count: number
  percent: number
}

export interface TodoAgeStratification {
  recent: TodoAgeTierGroup
  dormant: TodoAgeTierGroup[]
  tiers: TodoAgeTierGroup[]
  counts: TodoAgeCounts
  proportions: TodoAgeProportion[]
}

export function taskActivitySec(node: TodoTaskNode): number
export function taskIdleDays(node: TodoTaskNode, nowMs?: number): number
export function hasRunningDescendant(node: TodoTaskNode): boolean
export function classifyAgeTier(node: TodoTaskNode, nowMs?: number): TodoAgeTierKey
export function stratifyTasksByAge(nodes: TodoTaskNode[], nowMs?: number): TodoAgeStratification
export function defaultTierExpanded(key: TodoAgeTierKey, counts?: TodoAgeCounts): boolean

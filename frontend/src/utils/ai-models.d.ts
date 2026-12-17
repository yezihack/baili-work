import type { AICandidate, AIModelStatus, AITestResult } from '@/types/settings'

export type ProviderBadgeTone = 'indigo' | 'violet' | 'sky' | 'amber' | 'emerald' | 'blue' | 'slate'

export interface ProviderBadge {
  label: string
  tone: ProviderBadgeTone
}

export type CandidateHealthState = 'unconfigured' | 'cooling' | 'failed' | 'verified' | 'unchecked'

export interface CandidateHealth {
  state: CandidateHealthState
  label: string
  detail: string
  latencyText: string
}

export interface AIHealthSummary {
  total: number
  verified: number
  unchecked: number
  unavailable: number
  latestCheckedAt: string
}

export function isCandidateConfigured(c: Partial<AICandidate> | null | undefined): boolean
export function shortModelTitle(c: Partial<AICandidate> | null | undefined, index: number): string
export function extractProviderBadge(baseURL?: string, protocol?: string): ProviderBadge
export function maskKeyFingerprint(apiKey?: string): string
export function formatLatencyMs(ms?: number): string
export function formatShortTime(iso?: string): string
export function resolveCandidateHealth(
  candidate: Partial<AICandidate> | null | undefined,
  status?: AIModelStatus,
  testResult?: AITestResult,
): CandidateHealth
export function summarizeAIHealth(
  candidates: AICandidate[],
  statuses: AIModelStatus[],
  testResults?: Record<number, AITestResult>,
): AIHealthSummary

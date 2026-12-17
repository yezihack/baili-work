import type { SupportedLocale } from './locale'

export interface CategoryMeta {
  label: string
  tone: 'brand' | 'sky' | 'amber' | 'violet' | 'emerald' | 'rose' | 'neutral'
}

export interface SearchQueryValidation {
  ok: boolean
  query: string
  error: string
}

export interface StatusMeta {
  label: string
  tone: 'success' | 'brand' | 'sky' | 'warning' | 'danger' | 'info'
}

export function categoryMeta(
  category: string | null | undefined,
  locale?: SupportedLocale,
): CategoryMeta
export function validateSearchQuery(
  raw: string | null | undefined,
  locale?: SupportedLocale,
): SearchQueryValidation
export function safeNewsUrl(raw: string | null | undefined): string
export function formatNewsRelativeTime(
  iso: string | null | undefined,
  nowMs?: number,
  locale?: SupportedLocale,
): string
export function formatNewsDateTime(iso: string | null | undefined): string
export function formatResetStatus(
  presentationStatus: string | null | undefined,
  fallbackStatus?: string | null | undefined,
  locale?: SupportedLocale,
): StatusMeta
export function formatMonitorStatus(
  status: string | null | undefined,
  locale?: SupportedLocale,
): StatusMeta
export function formatPeriodRange(
  start: string | null | undefined,
  end: string | null | undefined,
): string
export function splitDigestParagraphs(text: string | null | undefined): string[]

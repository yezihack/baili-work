export type NoteTimeGroupKey = 'today' | 'week' | 'month' | 'earlier'
export type NoteTagTone = 'amber' | 'sky' | 'emerald' | 'violet' | 'rose' | 'slate'

export const NOTE_TIME_GROUP_ORDER: readonly NoteTimeGroupKey[]
export const NOTE_TAG_TONES: readonly NoteTagTone[]

export interface NoteTimeGroup<T> {
  key: NoteTimeGroupKey
  items: T[]
}

export interface NoteReadingMetrics {
  words: number
  lines: number
  readMinutes: number
}

export function classifyNoteTimeGroup(updatedAt: number, nowMs?: number): NoteTimeGroupKey
export function groupNotesByTime<T extends { updatedAt: number }>(
  items: T[],
  nowMs?: number,
): NoteTimeGroup<T>[]
export function noteReadingMetrics(body: string): NoteReadingMetrics
export function noteTagTone(tag: string): NoteTagTone

export interface SlashCommandFilterable {
  id: string
  label: string
  description: string
  keywords: string[]
}

export function filterSlashCommands<T extends SlashCommandFilterable>(
  commands: T[],
  query: string,
): T[]

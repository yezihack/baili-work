import type { AINewsItem, AINewsStory } from '@/types/ainews'
import type { TrendItem } from '@/types/trendshift'

export interface NoteDraftPayload {
  title: string
  body: string
  tags: string[]
}

export interface TodoDraftPayload {
  title: string
  note: string
}

export function buildNoteFromAINews(item: Partial<AINewsItem>): NoteDraftPayload
export function buildNoteFromAIStory(story: Partial<AINewsStory> & { links?: { aihot?: string; story?: string; original?: string } }): NoteDraftPayload
export function buildNoteFromTrendRepo(item: Partial<TrendItem>): NoteDraftPayload
export function buildTodoFromLink(
  prefix: string,
  rawTitle: string | null | undefined,
  summary: string | null | undefined,
  url: string | null | undefined,
): TodoDraftPayload
export function parseQuickTodoCommand(raw: string | null | undefined): string
export function formatBytesHuman(bytes: number | null | undefined): string

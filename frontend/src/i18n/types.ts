import type { LocaleMode, SupportedLocale } from '@/utils/locale'

export type { LocaleMode, SupportedLocale }

export type MessageEntry = Record<SupportedLocale, string>
export type MessageDict = Record<string, MessageEntry>
export type MessageParams = Record<string, string | number | boolean | null | undefined>

export type SupportedLocale = 'zh-CN' | 'en' | 'ja'
export type LocaleMode = 'auto' | SupportedLocale

export declare const SUPPORTED_LOCALES: readonly SupportedLocale[]
export declare const LOCALE_MODES: readonly LocaleMode[]

export declare function matchSupportedLocale(tag: string | null | undefined): SupportedLocale | null
export declare function normalizeLocaleMode(value: string | null | undefined): LocaleMode
export declare function detectSystemLocale(
  candidates: ReadonlyArray<string | null | undefined> | string | null | undefined,
  fallback?: SupportedLocale,
): SupportedLocale
export declare function resolveLocale(
  mode: string | null | undefined,
  systemLocale: string | null | undefined,
): SupportedLocale
export declare function dateLocaleFor(locale: SupportedLocale): string
export declare function browserLanguageCandidates(nav?: Pick<Navigator, 'language' | 'languages'> | null): string[]
export declare function formatMessage(
  template: string,
  params?: Record<string, string | number | boolean | null | undefined>,
): string

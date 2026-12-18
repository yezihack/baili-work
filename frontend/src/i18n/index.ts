import { computed, readonly, ref, type App } from 'vue'

import type { MenuNode } from '@/types/baili-work'
import {
  browserLanguageCandidates,
  dateLocaleFor,
  detectSystemLocale,
  formatMessage,
  normalizeLocaleMode,
  resolveLocale,
  type SupportedLocale,
} from '@/utils/locale'
import { aboutMessages } from './locales/about'
import { ainewsMessages } from './locales/ainews'
import { commonMessages } from './locales/common'
import { dashboardMessages } from './locales/dashboard'
import { healthMessages } from './locales/health'
import { investMessages } from './locales/invest'
import { musicMessages } from './locales/music'
import { notesMessages } from './locales/notes'
import { settingsMessages } from './locales/settings'
import { todoMessages } from './locales/todo'
import { toolsMessages } from './locales/tools'
import { trafficMessages } from './locales/traffic'
import { trendMessages } from './locales/trend'
import type { MessageDict, MessageParams } from './types'

const LOCALE_STORAGE_KEY = 'wb-locale'
const SYSTEM_LOCALE_CACHE_KEY = 'wb-locale-system'

function detectInitialLocale(): SupportedLocale {
  let savedMode = 'auto'
  let cachedSystem = ''
  try {
    savedMode = localStorage.getItem(LOCALE_STORAGE_KEY) ?? 'auto'
    cachedSystem = localStorage.getItem(SYSTEM_LOCALE_CACHE_KEY) ?? ''
  } catch {
    /* ignore */
  }
  const sys = detectSystemLocale(
    [cachedSystem, ...browserLanguageCandidates()],
    'en',
  )
  return resolveLocale(normalizeLocaleMode(savedMode), sys)
}

/** 当前生效语言的响应式真相源；由 useLocaleStore 驱动更新。 */
const activeLocaleRef = ref<SupportedLocale>(detectInitialLocale())

/** 全站翻译词典（按领域模块合并注册，所有键均强制提供 zh-CN / en / ja 三语）。 */
const catalog: MessageDict = {
  ...aboutMessages,
  ...commonMessages,
  ...dashboardMessages,
  ...healthMessages,
  ...settingsMessages,
  ...todoMessages,
  ...notesMessages,
  ...trendMessages,
  ...ainewsMessages,
  ...investMessages,
  ...musicMessages,
  ...toolsMessages,
  ...trafficMessages,
}

export function registerMessages(dict: MessageDict): void {
  Object.assign(catalog, dict)
}

export function getAllMessages(): Readonly<MessageDict> {
  return catalog
}

export function setActiveLocale(locale: SupportedLocale): void {
  activeLocaleRef.value = locale
}

export function getCurrentLocale(): SupportedLocale {
  return activeLocaleRef.value
}

export function getDateLocale(): string {
  return dateLocaleFor(activeLocaleRef.value)
}

export const activeLocale = readonly(activeLocaleRef)

/**
 * 响应式翻译函数：在模板与 computed 中调用时自动追踪语言切换。
 */
export function t(key: string, params?: MessageParams): string {
  const loc = activeLocaleRef.value
  const entry = catalog[key]
  if (!entry) return key
  const raw = entry[loc] ?? entry['zh-CN'] ?? key
  return params ? formatMessage(raw, params) : raw
}

/**
 * 判断应用标题是否为默认标题（未由用户自定义）；默认标题随语言自动切换。
 */
export function localizedAppTitle(rawTitle?: string): string {
  const trimmed = (rawTitle ?? '').trim()
  if (
    !trimmed ||
    trimmed === '百里觅码工作台' ||
    trimmed === 'Baili Workbench' ||
    trimmed === '百里ワークベンチ'
  ) {
    return t('app.title')
  }
  return trimmed
}

/**
 * 按导航节点 viewKey / id 实时翻译导航标题，兼容任意自定义节点回退原 label。
 */
export function translateNavLabel(node: Pick<MenuNode, 'id' | 'viewKey' | 'label'>): string {
  if (node.viewKey) {
    const viewKeyId = `nav.view.${node.viewKey}`
    if (catalog[viewKeyId]) return t(viewKeyId)
  }
  const idKey = `nav.id.${node.id}`
  if (catalog[idKey]) return t(idKey)
  return node.label
}

/**
 * 按导航节点 viewKey 实时翻译悬停描述，回退原 description。
 */
export function translateNavDescription(node: Pick<MenuNode, 'id' | 'viewKey' | 'description'>): string {
  if (node.viewKey) {
    const descKey = `nav.desc.${node.viewKey}`
    if (catalog[descKey]) return t(descKey)
  }
  return node.description ?? ''
}

export function translateViewTitle(viewKey: string, fallback = ''): string {
  const key = `nav.view.${viewKey}`
  if (catalog[key]) return t(key)
  return fallback
}

export function translateViewDescription(viewKey: string, fallback = ''): string {
  const key = `nav.desc.${viewKey}`
  if (catalog[key]) return t(key)
  return fallback
}

export function useI18n() {
  const dateLocale = computed(() => dateLocaleFor(activeLocaleRef.value))
  return {
    t,
    locale: activeLocale,
    dateLocale,
    translateNavLabel,
    translateNavDescription,
    translateViewTitle,
    translateViewDescription,
  }
}

export function installI18n(app: App): void {
  app.config.globalProperties.$t = t
}

declare module 'vue' {
  interface ComponentCustomProperties {
    $t: typeof t
  }
}

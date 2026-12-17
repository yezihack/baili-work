import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import en from 'element-plus/es/locale/lang/en'
import ja from 'element-plus/es/locale/lang/ja'
import zhCn from 'element-plus/es/locale/lang/zh-cn'

import { GetLocale, GetSystemLocale, SetLocale, isWailsRuntime } from '@/api/backend'
import { setActiveLocale, t } from '@/i18n'
import {
  LOCALE_MODES,
  browserLanguageCandidates,
  detectSystemLocale,
  matchSupportedLocale,
  normalizeLocaleMode,
  resolveLocale,
  type LocaleMode,
  type SupportedLocale,
} from '@/utils/locale'

const STORAGE_KEY = 'wb-locale'
const STORAGE_SYS_KEY = 'wb-locale-system'

const EL_LOCALES = {
  'zh-CN': zhCn,
  en,
  ja,
} as const

function readCachedMode(): LocaleMode | null {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    return raw ? normalizeLocaleMode(raw) : null
  } catch {
    return null
  }
}

function readCachedSystemLocale(): SupportedLocale | null {
  try {
    return matchSupportedLocale(localStorage.getItem(STORAGE_SYS_KEY))
  } catch {
    return null
  }
}

function writeStorage(key: string, value: string): void {
  try {
    localStorage.setItem(key, value)
  } catch {
    /* ignore */
  }
}

function applyDocumentLocale(loc: SupportedLocale): void {
  if (typeof document === 'undefined') return
  document.documentElement.lang = loc
  document.title = t('app.title')
}

/**
 * 界面语言 store：四态（auto 跟随系统 / zh-CN / en / ja）的单一真相源。
 *
 * - systemLocale：优先来自 Go 侧操作系统显示语言，浏览器预览或 OS 不可判定时自动回落到 navigator.languages；
 * - locale：实际生效的语言（zh-CN / en / ja），实时驱动全站翻译词典、Element Plus 组件包与 <html lang>；
 * - 持久化：localStorage 缓存（首屏零闪烁）+ 后端 SQLite（跨清缓存保留，并同步原生窗口标题与托盘菜单）。
 */
export const useLocaleStore = defineStore('locale', () => {
  const browserFallback = detectSystemLocale(browserLanguageCandidates(), 'en')
  const mode = ref<LocaleMode>(readCachedMode() ?? 'auto')
  const systemLocale = ref<SupportedLocale>(readCachedSystemLocale() ?? browserFallback)

  const locale = computed<SupportedLocale>(() => resolveLocale(mode.value, systemLocale.value))
  const elLocale = computed(() => EL_LOCALES[locale.value])

  let langListenerBound = false

  function commit(): void {
    const resolved = locale.value
    setActiveLocale(resolved)
    applyDocumentLocale(resolved)
  }

  async function syncBackend(nextMode: LocaleMode): Promise<void> {
    if (!isWailsRuntime()) return
    try {
      await SetLocale(nextMode)
    } catch {
      /* 预览或旧版运行时静默忽略 */
    }
  }

  function setMode(next: LocaleMode): void {
    if (!LOCALE_MODES.includes(next)) return
    const changed = mode.value !== next
    mode.value = next
    writeStorage(STORAGE_KEY, next)
    commit()
    if (changed || isWailsRuntime()) {
      void syncBackend(next)
    }
  }

  function onBrowserLanguageChange(): void {
    if (isWailsRuntime()) return
    const nextSys = detectSystemLocale(browserLanguageCandidates(), 'en')
    systemLocale.value = nextSys
    writeStorage(STORAGE_SYS_KEY, nextSys)
    commit()
  }

  async function init(): Promise<void> {
    // 1) 本地缓存 + 浏览器语言立刻落盘，避免首屏语言闪烁
    const cachedMode = readCachedMode()
    mode.value = cachedMode ?? 'auto'
    const browserSys = detectSystemLocale(browserLanguageCandidates(), 'en')
    systemLocale.value = isWailsRuntime() ? (readCachedSystemLocale() ?? browserSys) : browserSys
    commit()

    // 2) 桌面端向 Go 侧读取权威系统显示语言与持久化语言模式
    if (isWailsRuntime()) {
      try {
        const [osLoc, storedMode] = await Promise.all([
          GetSystemLocale().catch(() => ''),
          GetLocale().catch(() => ''),
        ])
        const resolvedSys = matchSupportedLocale(osLoc) ?? browserSys
        systemLocale.value = resolvedSys
        writeStorage(STORAGE_SYS_KEY, resolvedSys)

        if (storedMode && cachedMode === null) {
          const normalized = normalizeLocaleMode(storedMode)
          mode.value = normalized
          writeStorage(STORAGE_KEY, normalized)
        }
        commit()
        void syncBackend(mode.value)
      } catch {
        /* 保持当前判定 */
      }
    }

    if (!langListenerBound && typeof window !== 'undefined') {
      langListenerBound = true
      window.addEventListener('languagechange', onBrowserLanguageChange)
    }
  }

  return {
    mode,
    systemLocale,
    locale,
    elLocale,
    init,
    setMode,
  }
})

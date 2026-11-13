import { defineStore } from 'pinia'
import { computed, ref } from 'vue'

import { GetTheme, SetTheme } from '@/api/backend'
import { wipeTheme, type ThemeOrigin } from '@/utils/theme-wipe'

/** 主题模式：暗 / 白 / 随系统 */
export type ThemeMode = 'dark' | 'light' | 'system'

const STORAGE_KEY = 'wb-theme'
const VALID: ThemeMode[] = ['dark', 'light', 'system']

function systemPrefersDark(): boolean {
  return window.matchMedia('(prefers-color-scheme: dark)').matches
}

/** 把解析后的明暗结果落到 <html> 的 dark 类（Tailwind darkMode:'class' + Element Plus 暗色变量均依赖它） */
function applyDOM(resolved: 'dark' | 'light'): void {
  document.documentElement.classList.toggle('dark', resolved === 'dark')
}

/**
 * 主题 store：三态（暗 / 白 / 随系统）的单一真相源。
 *
 * - resolved：实际生效的明暗，system 模式下随系统实时变化。
 * - DOM 应用：切换 <html>.dark 类；首屏防闪烁由 index.html 内联脚本与 here 共同保证。
 * - 持久化：localStorage 缓存（供首屏内联脚本读取）+ 后端 SQLite（权威源，跨清缓存保留）。
 * - 原生窗口：每次变更调用 SetTheme，由 Go 侧用 DWM 切换系统标题栏/边框明暗。
 */
export const useThemeStore = defineStore('theme', () => {
  const mode = ref<ThemeMode>('system')
  const systemDark = ref(systemPrefersDark())

  const resolved = computed<'dark' | 'light'>(() =>
    mode.value === 'system'
      ? systemDark.value
        ? 'dark'
        : 'light'
      : (mode.value as 'dark' | 'light'),
  )

  let mql: MediaQueryList | null = null

  function cacheMode(m: ThemeMode): void {
    try {
      localStorage.setItem(STORAGE_KEY, m)
    } catch {
      /* 隐私模式等场景忽略 */
    }
  }

  /** 把当前状态同步到 DOM 与原生窗口 */
  function apply(origin?: ThemeOrigin): void {
    cacheMode(mode.value)
    commitDom(origin)
    void syncNativeWindow()
  }

  /**
   * 落 <html>.dark 类。
   * 明暗真的转变时才走「斜扫」过渡；只是从「暗」切到「随系统(暗)」这类
   * 视觉上没变化的情况直接落类，免得白扫一遍全屏。
   */
  function commitDom(origin?: ThemeOrigin): void {
    const next = resolved.value
    const wasDark = document.documentElement.classList.contains('dark')
    if ((next === 'dark') === wasDark) {
      applyDOM(next)
      return
    }
    wipeTheme(() => applyDOM(next), origin)
  }

  /** 同步原生窗口的标题栏明暗（后端解析 system；预览/无后端时静默失败） */
  async function syncNativeWindow(): Promise<void> {
    try {
      await SetTheme(mode.value)
    } catch {
      /* ignore */
    }
  }

  /**
   * 切换主题模式（暗 / 白 / 随系统）
   * @param origin 斜扫起点来源（点击事件/按钮元素），缺省按右上角算
   */
  function setMode(m: ThemeMode, origin?: ThemeOrigin): void {
    if (!VALID.includes(m)) return
    // 重复点同一个按钮：不重扫全屏，只补一次原生窗口同步
    if (mode.value === m) {
      void syncNativeWindow()
      return
    }
    mode.value = m
    apply(origin)
  }

  function onSystemChange(e: MediaQueryListEvent): void {
    systemDark.value = e.matches
    // 仅 system 模式下实时跟随系统；用户手动选了暗/白则不被动摇
    if (mode.value === 'system') {
      apply()
    }
  }

  /** 启动：先按缓存/系统落 DOM，再以后端持久值为权威源校正，最后挂系统监听 */
  async function init(): Promise<void> {
    // 1) 先用 localStorage 缓存立刻落 DOM（防闪烁 + 用户最近意图优先）
    let initial: ThemeMode = 'system'
    let hadCache = false
    try {
      const cached = localStorage.getItem(STORAGE_KEY) as ThemeMode | null
      if (cached && VALID.includes(cached)) {
        initial = cached
        hadCache = true
      }
    } catch {
      /* ignore */
    }
    mode.value = initial
    applyDOM(resolved.value)

    // 2) 仅在无本地缓存时，以「后端持久化值」为权威源校正；
    //    有缓存说明是用户最近一次显式选择，不应被后端默认 system 覆盖。
    try {
      const stored = (await GetTheme()) as ThemeMode
      if (stored && VALID.includes(stored) && !hadCache && stored !== initial) {
        mode.value = stored
        applyDOM(resolved.value)
      }
    } catch {
      /* 预览模式无后端，沿用缓存/系统值 */
    }

    mql = window.matchMedia('(prefers-color-scheme: dark)')
    mql.addEventListener('change', onSystemChange)

    // 窗口创建后确保原生标题栏主题生效（前端比 Go Startup 更晚，作为兜底）
    await syncNativeWindow()
  }

  function dispose(): void {
    mql?.removeEventListener('change', onSystemChange)
  }

  return { mode, systemDark, resolved, init, setMode, apply, dispose }
})

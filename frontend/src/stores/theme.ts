import { defineStore } from 'pinia'
import { computed, ref } from 'vue'

import { GetAutoTheme, GetTheme, SetTheme } from '@/api/backend'
import { wipeTheme, type ThemeOrigin } from '@/utils/theme-wipe'

/** 主题模式：暗 / 白 / 自动（按日出日落切换） */
export type ThemeMode = 'dark' | 'light' | 'auto'

const STORAGE_KEY = 'wb-theme'
/** 缓存最近一次由后端判定的昼夜结果：1=暗、0=白，供首屏无等待落色 */
const STORAGE_AUTO_DARK = 'wb-theme-auto-dark'
const VALID: ThemeMode[] = ['dark', 'light', 'auto']
/** 自动模式刷新间隔：5 分钟，足以覆盖日出/日落边界 */
const AUTO_REFRESH_MS = 5 * 60 * 1000

/** 兼容旧值 system → auto，其它非法值按 auto 处理 */
function normalizeMode(v: string | null | undefined): ThemeMode {
  return v === 'dark' || v === 'light' ? v : 'auto'
}

/** 把解析后的明暗结果落到 <html> 的 dark 类（Tailwind darkMode:'class' + Element Plus 暗色变量均依赖它） */
function applyDOM(resolved: 'dark' | 'light'): void {
  const el = document.documentElement
  el.classList.toggle('dark', resolved === 'dark')
  el.style.colorScheme = resolved
  el.style.background = resolved === 'dark' ? '#0c0d10' : '#f7f7f8'
  el.style.color = resolved === 'dark' ? '#e4e6eb' : '#1f2329'
}

/** 预览/无后端时的本地兜底：6:00–18:00 为白昼 */
function localAutoDark(): boolean {
  const h = new Date().getHours()
  return h < 6 || h >= 18
}

function readCachedAutoDark(): boolean | null {
  try {
    const v = localStorage.getItem(STORAGE_AUTO_DARK)
    return v === '1' ? true : v === '0' ? false : null
  } catch {
    return null
  }
}

/**
 * 主题 store：三态（暗 / 白 / 自动）的单一真相源。
 *
 * - resolved：实际生效的明暗；auto 模式下由后端按经纬度与日出日落判定，
 *   前端每 5 分钟刷新一次，并在窗口重新可见时补刷。
 * - DOM 应用：切换 <html>.dark 类；首屏防闪烁由 index.html 内联脚本与本 store 共同保证。
 * - 持久化：localStorage 缓存（供首屏内联脚本读取）+ 后端 SQLite（权威源，跨清缓存保留）。
 * - 原生窗口：每次实际明暗变化调用 SetTheme，由 Go 侧用 DWM 切换标题栏/边框明暗。
 */
export const useThemeStore = defineStore('theme', () => {
  const mode = ref<ThemeMode>('auto')
  /** auto 模式下当前是否应为暗色；来自后端判定，预览模式按本地时段兜底 */
  const autoDark = ref<boolean>(readCachedAutoDark() ?? localAutoDark())
  /** 后端返回的最近一次日出/日落与定位来源，供「关于」等页面展示 */
  const autoInfo = ref<{ sunrise: string; sunset: string; source: string } | null>(null)

  const resolved = computed<'dark' | 'light'>(() =>
    mode.value === 'auto'
      ? autoDark.value
        ? 'dark'
        : 'light'
      : (mode.value as 'dark' | 'light'),
  )

  let refreshTimer: number | undefined
  let catchUpTimer: number | undefined

  function cacheMode(m: ThemeMode): void {
    try {
      localStorage.setItem(STORAGE_KEY, m)
    } catch {
      /* 隐私模式等场景忽略 */
    }
  }

  function cacheAutoDark(dark: boolean): void {
    try {
      localStorage.setItem(STORAGE_AUTO_DARK, dark ? '1' : '0')
    } catch {
      /* ignore */
    }
  }

  /**
   * 落 <html>.dark 类。
   * 明暗真的转变时才走「斜扫」过渡；只是从「暗」切到「自动(暗)」这类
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

  /** 同步原生窗口的标题栏明暗（后端解析 auto 的昼夜；预览/无后端时静默失败） */
  async function syncNativeWindow(): Promise<void> {
    try {
      await SetTheme(mode.value)
    } catch {
      /* ignore */
    }
  }

  /** 把当前状态同步到 DOM 与原生窗口（用户显式切换时调用） */
  function apply(origin?: ThemeOrigin): void {
    cacheMode(mode.value)
    commitDom(origin)
    void syncNativeWindow()
  }

  /** 切换主题模式（暗 / 白 / 自动） */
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

  /** 用后端判定的昼夜结果更新 auto；animate=false 用于初始化，避免首屏斜扫 */
  function applyAutoDark(dark: boolean, animate: boolean, origin?: ThemeOrigin): void {
    const changed = autoDark.value !== dark
    autoDark.value = dark
    cacheAutoDark(dark)
    if (mode.value === 'auto' && changed) {
      if (animate) commitDom(origin)
      else applyDOM(resolved.value)
      void syncNativeWindow()
    }
  }

  /** 拉取后端按日出日落判定的昼夜；预览模式无后端时沿用缓存/本地兜底 */
  async function refreshAuto(animate = true, origin?: ThemeOrigin): Promise<void> {
    try {
      const info = await GetAutoTheme()
      autoInfo.value = { sunrise: info.sunrise, sunset: info.sunset, source: info.source }
      applyAutoDark(info.dark, animate, origin)
    } catch {
      /* 预览模式无后端，保留现有判定 */
    }
  }

  function startTimer(): void {
    stopTimer()
    refreshTimer = window.setInterval(() => {
      void refreshAuto(true)
    }, AUTO_REFRESH_MS)
  }

  function stopTimer(): void {
    if (refreshTimer !== undefined) {
      window.clearInterval(refreshTimer)
      refreshTimer = undefined
    }
    if (catchUpTimer !== undefined) {
      window.clearTimeout(catchUpTimer)
      catchUpTimer = undefined
    }
  }

  function onVisibility(): void {
    if (document.visibilityState === 'visible') void refreshAuto(true)
  }

  /**
   * 启动：先按缓存/本地时段立刻落 DOM（防闪烁），再以后端持久值为权威源校正；
   * 随后异步拉取精确昼夜，并挂定时与可见性监听。
   */
  async function init(): Promise<void> {
    // 1) localStorage 缓存立刻落 DOM（防闪烁 + 用户最近意图优先）
    let initial: ThemeMode = 'auto'
    let hadCache = false
    try {
      const cached = localStorage.getItem(STORAGE_KEY)
      if (cached) {
        initial = normalizeMode(cached)
        hadCache = true
      }
    } catch {
      /* ignore */
    }
    mode.value = initial
    applyDOM(resolved.value)

    // 2) 仅在无本地缓存时，以「后端持久化值」为权威源校正
    try {
      const stored = await GetTheme()
      if (stored && !hadCache) {
        const normalized = normalizeMode(stored)
        if (normalized !== initial) {
          mode.value = normalized
          applyDOM(resolved.value)
        }
      }
    } catch {
      /* 预览模式无后端，沿用缓存值 */
    }

    // 3) 异步拉取后端昼夜判定，不阻塞首屏挂载
    void refreshAuto(false)
    // 后端首次定位在后台完成，延后补一次以拿到精确日出/日落结果
    catchUpTimer = window.setTimeout(() => {
      void refreshAuto(false)
      catchUpTimer = undefined
    }, 6000)

    document.addEventListener('visibilitychange', onVisibility)
    startTimer()

    // 窗口原生标题栏主题同步不阻塞首屏挂载
    void syncNativeWindow()
  }

  function dispose(): void {
    stopTimer()
    document.removeEventListener('visibilitychange', onVisibility)
  }

  return { mode, autoDark, autoInfo, resolved, init, dispose, setMode, refreshAuto }
})

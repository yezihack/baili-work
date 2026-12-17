import { defineStore } from 'pinia'
import { computed, ref } from 'vue'

import { fetchBootstrap, isWailsRuntime, logger } from '@/api/backend'
import { PREVIEW_BOOTSTRAP } from '@/api/preview'
import { localizedAppTitle } from '@/i18n'
import { useNavigationStore } from '@/stores/navigation'
import type { Bootstrap, RuntimeInfo, UIPreferences } from '@/types/baili-work'
import { clampSidebarWidth } from '@/utils/tab-cache'

const SIDEBAR_WIDTH_KEY = 'wb-sidebar-width'
const SIDEBAR_COLLAPSED_KEY = 'wb-sidebar-collapsed'

function readSavedSidebarWidth(): number | null {
  try {
    const raw = localStorage.getItem(SIDEBAR_WIDTH_KEY)
    if (!raw) return null
    const parsed = Number(raw)
    return Number.isFinite(parsed) ? clampSidebarWidth(parsed) : null
  } catch {
    return null
  }
}

function readSavedCollapsed(): boolean | null {
  try {
    const raw = localStorage.getItem(SIDEBAR_COLLAPSED_KEY)
    if (raw === '1') return true
    if (raw === '0') return false
    return null
  } catch {
    return null
  }
}

/**
 * 应用级状态：运行信息、界面偏好、侧栏尺寸与初始化流程。
 */
export const useAppStore = defineStore('app', () => {
  const runtime = ref<RuntimeInfo>({
    appName: 'baili-work',
    appTitle: '百里觅码工作台',
    version: '-',
    commit: '-',
    go: '-',
    platform: '-',
    debug: false,
  })

  const preferences = ref<UIPreferences>({
    sidebarWidth: readSavedSidebarWidth() ?? 224,
    sidebarCollapsed: readSavedCollapsed() ?? false,
    homeViewKey: 'home',
    theme: 'auto',
  })

  const sidebarCollapsed = ref(preferences.value.sidebarCollapsed)
  const previewMode = ref(false)
  const ready = ref(false)
  const error = ref<string | null>(null)
  const commandPaletteOpen = ref(false)

  const appTitle = computed(() => localizedAppTitle(runtime.value.appTitle))
  const versionText = computed(() => `${runtime.value.version} (${runtime.value.commit})`)

  let booting: Promise<void> | null = null

  function bootstrap(): Promise<void> {
    if (!booting) {
      booting = doBootstrap()
    }
    return booting
  }

  async function doBootstrap(): Promise<void> {
    let data: Bootstrap
    try {
      if (!isWailsRuntime()) {
        previewMode.value = true
        data = PREVIEW_BOOTSTRAP
        if (import.meta.env.DEV) {
          const view = new URLSearchParams(window.location.search).get('view')
          if (view) {
            data = { ...data, preferences: { ...data.preferences, homeViewKey: view } }
          }
        }
        logger.warn('未检测到 Wails 运行时，已启用浏览器预览数据')
      } else {
        data = await fetchBootstrap()
        logger.info('已加载后端引导数据')
      }
    } catch (e) {
      error.value = e instanceof Error ? e.message : String(e)
      logger.error('加载引导数据失败', error.value)
      previewMode.value = true
      data = PREVIEW_BOOTSTRAP
    }

    runtime.value = data.runtime
    const savedWidth = readSavedSidebarWidth()
    const savedCollapsed = readSavedCollapsed()
    preferences.value = {
      ...data.preferences,
      sidebarWidth: savedWidth ?? clampSidebarWidth(data.preferences.sidebarWidth || 224),
      sidebarCollapsed: savedCollapsed ?? data.preferences.sidebarCollapsed,
    }
    sidebarCollapsed.value = preferences.value.sidebarCollapsed
    useNavigationStore().setTree(data.menu ?? [])
    ready.value = true
  }

  async function refreshBootstrap(): Promise<void> {
    if (!isWailsRuntime()) {
      useNavigationStore().setTree(PREVIEW_BOOTSTRAP.menu ?? [])
      return
    }
    const data = await fetchBootstrap()
    runtime.value = data.runtime
    const savedWidth = readSavedSidebarWidth()
    const savedCollapsed = readSavedCollapsed()
    preferences.value = {
      ...data.preferences,
      sidebarWidth: savedWidth ?? clampSidebarWidth(data.preferences.sidebarWidth || 224),
      sidebarCollapsed: savedCollapsed ?? data.preferences.sidebarCollapsed,
    }
    sidebarCollapsed.value = preferences.value.sidebarCollapsed
    useNavigationStore().setTree(data.menu ?? [])
  }

  function toggleSidebar(): void {
    setSidebarCollapsed(!sidebarCollapsed.value)
  }

  function setSidebarCollapsed(value: boolean): void {
    sidebarCollapsed.value = value
    preferences.value.sidebarCollapsed = value
    try {
      localStorage.setItem(SIDEBAR_COLLAPSED_KEY, value ? '1' : '0')
    } catch {
      /* ignore */
    }
  }

  function setSidebarWidth(width: number): void {
    const next = clampSidebarWidth(width)
    preferences.value.sidebarWidth = next
    try {
      localStorage.setItem(SIDEBAR_WIDTH_KEY, String(next))
    } catch {
      /* ignore */
    }
  }

  function openCommandPalette(): void {
    commandPaletteOpen.value = true
  }

  function closeCommandPalette(): void {
    commandPaletteOpen.value = false
  }

  return {
    runtime,
    preferences,
    sidebarCollapsed,
    previewMode,
    ready,
    error,
    commandPaletteOpen,
    appTitle,
    versionText,
    bootstrap,
    refreshBootstrap,
    toggleSidebar,
    setSidebarCollapsed,
    setSidebarWidth,
    openCommandPalette,
    closeCommandPalette,
  }
})

import { defineStore } from 'pinia'
import { computed, ref } from 'vue'

import { fetchBootstrap, isWailsRuntime, logger } from '@/api/backend'
import { PREVIEW_BOOTSTRAP } from '@/api/preview'
import { useNavigationStore } from '@/stores/navigation'
import type { Bootstrap, RuntimeInfo, UIPreferences } from '@/types/baili-work'

/**
 * 应用级状态：运行信息、界面偏好、初始化流程。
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
    sidebarWidth: 248,
    sidebarCollapsed: false,
    homeViewKey: 'home',
    theme: 'auto',
  })

  const sidebarCollapsed = ref(false)
  /** 是否处于浏览器预览模式（未连接 Go 后端） */
  const previewMode = ref(false)
  const ready = ref(false)
  const error = ref<string | null>(null)

  const appTitle = computed(() => runtime.value.appTitle || '百里觅码工作台')
  const versionText = computed(() => `${runtime.value.version} (${runtime.value.commit})`)

  let booting: Promise<void> | null = null

  /** 拉取启动引导数据，进程内只执行一次 */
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
        // 浏览器预览：使用降级数据，便于脱离 Wails 单独调试界面
        previewMode.value = true
        data = PREVIEW_BOOTSTRAP
        // DEV 下可用 ?view=<viewKey> 把指定页面设为启动页，方便单独调某个视图。
        // 生产构建的 import.meta.env.DEV 为 false，这段不会进入桌面应用产物。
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
      // 保证界面仍可用
      previewMode.value = true
      data = PREVIEW_BOOTSTRAP
    }

    runtime.value = data.runtime
    preferences.value = data.preferences
    sidebarCollapsed.value = data.preferences.sidebarCollapsed
    useNavigationStore().setTree(data.menu ?? [])
    ready.value = true
  }

  /**
   * 设置页保存模块开关后重新拉取引导数据，让导航树即时按新开关过滤。
   * 与 bootstrap() 不同：本方法不缓存、不重置首屏启动流程，只刷新数据。
   */
  async function refreshBootstrap(): Promise<void> {
    if (!isWailsRuntime()) {
      useNavigationStore().setTree(PREVIEW_BOOTSTRAP.menu ?? [])
      return
    }
    const data = await fetchBootstrap()
    runtime.value = data.runtime
    preferences.value = data.preferences
    sidebarCollapsed.value = data.preferences.sidebarCollapsed
    useNavigationStore().setTree(data.menu ?? [])
  }

  function toggleSidebar(): void {
    sidebarCollapsed.value = !sidebarCollapsed.value
  }

  function setSidebarCollapsed(value: boolean): void {
    sidebarCollapsed.value = value
  }

  return {
    runtime,
    preferences,
    sidebarCollapsed,
    previewMode,
    ready,
    error,
    appTitle,
    versionText,
    bootstrap,
    refreshBootstrap,
    toggleSidebar,
    setSidebarCollapsed,
  }
})

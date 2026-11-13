import * as ElementPlusIconsVue from '@element-plus/icons-vue'
import ElementPlus from 'element-plus'
import zhCn from 'element-plus/es/locale/lang/zh-cn'
import { createPinia } from 'pinia'
import { createApp } from 'vue'
import type { Component } from 'vue'

import App from './App.vue'

// 样式加载顺序：Tailwind 基础层在前，Element Plus 组件样式在后，
// 避免 Tailwind 的 preflight 重置覆盖组件内部样式。
import './styles/index.css'
import 'element-plus/dist/index.css'
// 启用 Element Plus 官方暗色主题变量（配合 <html class="dark">），
// 再于 index.css 中把主色与表面变量收敛到本项目调色板。
import 'element-plus/theme-chalk/dark/css-vars.css'

import { logger } from '@/api/backend'
import { useAppStore } from '@/stores/app'
import { useNavigationStore } from '@/stores/navigation'
import { useTabsStore } from '@/stores/tabs'
import { useThemeStore } from '@/stores/theme'

const app = createApp(App)

app.use(createPinia())
app.use(ElementPlus, { locale: zhCn })

// 全量注册 Element Plus 图标，使导航树可以直接用后端下发的图标名渲染
Object.entries(ElementPlusIconsVue).forEach(([name, component]) => {
  if (name === 'default') return
  app.component(name, component as Component)
})

/**
 * 启动流程：先取后端引导数据（导航树 / 运行信息 / 界面偏好），
 * 再恢复首页选项卡，最后挂载界面，避免首屏闪烁与状态回填。
 */
async function bootstrap(): Promise<void> {
  const appStore = useAppStore()
  await appStore.bootstrap()

  // 主题须在挂载前初始化：按缓存/系统落 DOM，并从后端校正持久化主题、挂系统监听
  const themeStore = useThemeStore()
  await themeStore.init()

  const navStore = useNavigationStore()
  const tabsStore = useTabsStore()

  tabsStore.setPinnedViewKeys([appStore.preferences.homeViewKey])

  const homeNode =
    navStore.findByViewKey(appStore.preferences.homeViewKey) ?? navStore.firstPage

  if (homeNode?.viewKey) {
    tabsStore.openFromNode(homeNode, navStore.parentOf(homeNode.id)?.label)
    navStore.setCurrentByViewKey(homeNode.viewKey)
  }

  app.mount('#app')
  logger.info('前端界面已挂载')
}

void bootstrap()

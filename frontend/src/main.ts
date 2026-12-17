import { createPinia } from 'pinia'
import { createApp } from 'vue'

import App from './App.vue'

// 样式顺序：Tailwind preflight 基础层在前 → Element Plus 按需组件样式 → 项目语义令牌与工具层，
// 既避免 preflight 覆盖 .el-button 等组件背景，又确保本项目主题变量覆盖 Element Plus 默认变量。
import './styles/tailwind-base.css'
import { registerElementPlus } from './plugins/element-plus'
import './styles/index.css'

import { logger } from '@/api/backend'
import { installI18n } from '@/i18n'
import { useAppStore } from '@/stores/app'
import { useLocaleStore } from '@/stores/locale'
import { useNavigationStore } from '@/stores/navigation'
import { useTabsStore } from '@/stores/tabs'
import { useThemeStore } from '@/stores/theme'

const app = createApp(App)

app.use(createPinia())
installI18n(app)
registerElementPlus(app)

/**
 * 启动流程：并行初始化引导数据、语言与主题状态，避免串行等待原生窗口同步阻塞首屏挂载。
 */
async function bootstrap(): Promise<void> {
  const appStore = useAppStore()
  const themeStore = useThemeStore()
  const localeStore = useLocaleStore()

  await Promise.all([appStore.bootstrap(), themeStore.init(), localeStore.init()])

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

/**
 * 视图注册表（全量异步按需懒加载）。
 *
 * 所有业务视图通过 defineAsyncComponent 按需加载，避免首屏打包并解析
 * ECharts、markdown-it、lunar-javascript 及未访问模块代码。
 */
import { defineAsyncComponent, defineComponent, h, type Component } from 'vue'

import { t } from '@/i18n'
import PlaceholderView from './PlaceholderView.vue'

const ViewLoadingState = defineComponent({
  name: 'ViewLoadingState',
  setup() {
    return () =>
      h(
        'div',
        {
          class: 'flex h-full w-full items-center justify-center gap-2 text-xs text-c-muted',
          role: 'status',
          'aria-live': 'polite',
        },
        [
          h('span', {
            class:
              'inline-block h-3.5 w-3.5 animate-spin rounded-full border-2 border-c-border-strong border-t-brand-400',
          }),
          h('span', t('view.loading')),
        ],
      )
  },
})

const ViewErrorState = defineComponent({
  name: 'ViewErrorState',
  setup() {
    return () =>
      h(
        'div',
        { class: 'flex h-full w-full flex-col items-center justify-center gap-2 text-xs text-c-muted' },
        [h('p', { class: 'text-c-danger font-medium' }, t('view.loadError'))],
      )
  },
})

function lazyView(loader: () => Promise<{ default: Component }>): Component {
  return defineAsyncComponent({
    loader,
    loadingComponent: ViewLoadingState,
    errorComponent: ViewErrorState,
    delay: 140,
    timeout: 15_000,
  })
}

const TrendListAsync = lazyView(() => import('./TrendListView.vue'))
const TodoAsync = lazyView(() => import('./TodoView.vue'))

const registry: Record<string, Component> = {
  home: lazyView(() => import('./HomeView.vue')),
  about: lazyView(() => import('./AboutView.vue')),
  settings: lazyView(() => import('./SettingsView.vue')),

  // TrendShift 六个榜单共用同一个异步视图组件，靠 viewKey 区分数据源
  'trend-daily': TrendListAsync,
  'trend-weekly': TrendListAsync,
  'trend-monthly': TrendListAsync,
  'trend-yearly': TrendListAsync,
  'trend-live-mentions': TrendListAsync,
  'trend-github-trending': TrendListAsync,
  'trend-atlas': lazyView(() => import('./TrendAtlasView.vue')),
  'trend-favorites': lazyView(() => import('./TrendFavoritesView.vue')),

  // 系统工具
  'system-ports': lazyView(() => import('./PortListView.vue')),
  'system-gpu': lazyView(() => import('./GpuMonitorView.vue')),
  'system-processes': lazyView(() => import('./ProcessMonitorView.vue')),
  'system-traffic': lazyView(() => import('./TrafficMonitorView.vue')),

  // TODO 体系
  todo: TodoAsync,
  'todo-board': TodoAsync,
  'todo-checkin': lazyView(() => import('./CheckinView.vue')),
  'todo-countdown': lazyView(() => import('./CountdownView.vue')),
  'todo-calendar': lazyView(() => import('./TodoCalendarView.vue')),
  'todo-stats': lazyView(() => import('./TodoStatsView.vue')),
  'todo-game': lazyView(() => import('./TodoGameView.vue')),

  // 投资管理
  'invest-ledger': lazyView(() => import('./InvestLedgerView.vue')),
  'invest-market': lazyView(() => import('./StockMarketView.vue')),

  // 音乐模块
  'music-discover': lazyView(() => import('./MusicDiscoverView.vue')),
  'music-player': lazyView(() => import('./MusicPlayerView.vue')),
  'music-search': lazyView(() => import('./MusicSearchView.vue')),
  'music-playlists': lazyView(() => import('./MusicPlaylistsView.vue')),
  'music-liked': lazyView(() => import('./MusicLikedView.vue')),

  // 笔记模块
  notes: lazyView(() => import('./NotesView.vue')),
  'notes-trash': lazyView(() => import('./NotesTrashView.vue')),

  // AI 新闻：基于 AIHOT 公共 REST API 的最新资讯、热点事件、周期简报与额度重置监控
  'ainews-feed': lazyView(() => import('./AINewsFeedView.vue')),
  'ainews-hot': lazyView(() => import('./AINewsHotView.vue')),
  'ainews-reports': lazyView(() => import('./AINewsReportsView.vue')),
  'ainews-resets': lazyView(() => import('./AINewsResetsView.vue')),

  // 健康管理：久坐 / 喝水 / 护眼与自定义排程 + 强制锁屏提醒设置
  'health-overview': lazyView(() => import('./HealthOverviewView.vue')),
  'health-settings': lazyView(() => import('./HealthSettingsView.vue')),
}

/** 运行时注册视图，可用于按需加载的业务模块 */
export function registerView(viewKey: string, component: Component): void {
  registry[viewKey] = component
}

/** 按 viewKey 解析视图组件，未注册时返回占位组件 */
export function resolveView(viewKey: string): Component {
  return registry[viewKey] ?? PlaceholderView
}

export { PlaceholderView }

/**
 * 视图注册表。
 *
 * 新增一个页面的完整步骤：
 *   1. 在 src/views/ 下新建组件（例如 FeatureView.vue）；
 *   2. 在下方 registry 中登记 viewKey；
 *   3. 在 Go 侧 internal/navigation/defaults.go 增加同 viewKey 的页面节点。
 *
 * 未登记的 viewKey 会自动落到 PlaceholderView 占位页，不会白屏。
 */
import type { Component } from 'vue'

import AboutView from './AboutView.vue'
import AINewsFeedView from './AINewsFeedView.vue'
import AINewsHotView from './AINewsHotView.vue'
import AINewsReportsView from './AINewsReportsView.vue'
import AINewsResetsView from './AINewsResetsView.vue'
import CheckinView from './CheckinView.vue'
import GpuMonitorView from './GpuMonitorView.vue'
import HomeView from './HomeView.vue'
import InvestLedgerView from './InvestLedgerView.vue'
import MusicDiscoverView from './MusicDiscoverView.vue'
import MusicLikedView from './MusicLikedView.vue'
import MusicPlaylistsView from './MusicPlaylistsView.vue'
import MusicPlayerView from './MusicPlayerView.vue'
import MusicSearchView from './MusicSearchView.vue'
import NotesView from './NotesView.vue'
import NotesTrashView from './NotesTrashView.vue'
import PlaceholderView from './PlaceholderView.vue'
import ProcessMonitorView from './ProcessMonitorView.vue'
import PortListView from './PortListView.vue'
import SettingsView from './SettingsView.vue'
import StockMarketView from './StockMarketView.vue'
import TodoCalendarView from './TodoCalendarView.vue'
import TodoGameView from './TodoGameView.vue'
import TodoStatsView from './TodoStatsView.vue'
import TodoView from './TodoView.vue'
import TrendListView from './TrendListView.vue'
import TrendAtlasView from './TrendAtlasView.vue'
import TrendFavoritesView from './TrendFavoritesView.vue'

const registry: Record<string, Component> = {
  home: HomeView,
  about: AboutView,
  // 系统管理 → 基础设置
  settings: SettingsView,
  // TrendShift 六个榜单共用同一个列表组件，靠 viewKey 区分数据源
  'trend-daily': TrendListView,
  'trend-weekly': TrendListView,
  'trend-monthly': TrendListView,
  'trend-yearly': TrendListView,
  'trend-live-mentions': TrendListView,
  'trend-github-trending': TrendListView,
  // 全库仓库主题星图：跨榜单跨快照去重后按主题聚合展示
  'trend-atlas': TrendAtlasView,
  // 系统工具：本机监听端口
  'system-ports': PortListView,
  // 系统工具：GPU 使用率、显存、功耗温度曲线与进程占用
  'system-gpu': GpuMonitorView,
  // 系统工具：按软件聚合的 CPU / 内存 / 显存占用与详情饼图
  'system-processes': ProcessMonitorView,
  // TODO：任务（录入 + 列表 + 看板三合一，页内切换）、日历概览、统计与修行
  todo: TodoView,
  // 兼容旧会话里已打开的「任务列表」tab：映射到同一合并视图，避免白屏
  'todo-board': TodoView,
  // 独立打卡：与任务完全解耦，有自己的目标、时限与热力图
  'todo-checkin': CheckinView,
  'todo-calendar': TodoCalendarView,
  'todo-stats': TodoStatsView,
  'todo-game': TodoGameView,
  // 仓库收藏：从任意榜单一键收藏，集中查看地址 / 简介 / 解决了什么 / 备注
  'trend-favorites': TrendFavoritesView,
  // 投资管理：跨平台持仓、昨日收益、历史分析与 AI 报告
  'invest-ledger': InvestLedgerView,
  // 投资管理：股票市场，按交易所与板块浏览在市 A 股
  'invest-market': StockMarketView,
  // 音乐模块：发现音乐（热门推荐 / 个性化推荐 / 榜单）
  'music-discover': MusicDiscoverView,
  // 音乐模块：播放页（左侧曲目与播放控制，右侧逐字歌词）
  'music-player': MusicPlayerView,
  // 音乐模块：搜索页（点击曲目即播放，播放器条常驻外壳）
  'music-search': MusicSearchView,
  // 音乐模块：歌单页（我创建的 / 我收藏的，详情与「播放全部」填入播放队列）
  'music-playlists': MusicPlaylistsView,
  // 音乐模块：我喜欢的音乐（本地红心曲目，离线可看，云端尽力同步）
  'music-liked': MusicLikedView,
  // 笔记：Markdown 源码 + 预览 + 目录，图片本地落盘
  notes: NotesView,
  'notes-trash': NotesTrashView,
  // AI 新闻：基于 AIHOT 公共 REST API 的最新资讯、热点事件、周期简报与额度重置监控
  'ainews-feed': AINewsFeedView,
  'ainews-hot': AINewsHotView,
  'ainews-reports': AINewsReportsView,
  'ainews-resets': AINewsResetsView,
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

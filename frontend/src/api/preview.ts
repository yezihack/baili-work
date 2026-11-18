/**
 * 浏览器预览降级数据。
 *
 * 仅在「未运行在 Wails 运行时中」时使用（例如直接在浏览器里执行 npm run dev
 * 调试界面样式）。真正运行时一律以 Go 侧 internal/navigation 返回的导航树为准，
 * 本文件不参与正常业务流程。
 */
import type { AppInfo, Bootstrap, MenuNode } from '@/types/workbench'

export const PREVIEW_MENU: MenuNode[] = [
  {
    id: 'page.home',
    label: '仪表盘',
    icon: 'Odometer',
    kind: 'page',
    viewKey: 'home',
    description: '系统仪表盘：汇总榜单、端口、GPU 与运行状态。',
  },
  {
    id: 'group.demo',
    label: 'TODO',
    icon: 'List',
    kind: 'group',
    children: [
      {
        id: 'page.todo',
        label: '新增',
        icon: 'Plus',
        kind: 'page',
        viewKey: 'todo',
        description: '新增任务与子任务，树形管理、级联完成，支持人性化相对时间。',
      },
      {
        id: 'page.todo.board',
        label: '任务列表',
        icon: 'Tickets',
        kind: 'page',
        viewKey: 'todo-board',
        description: '按优先级（元婴期 / 结丹期 / 练气期）分列的卡片看板，可直接拖动切换档位。',
      },
      {
        id: 'page.todo.calendar',
        label: '日历',
        icon: 'Calendar',
        kind: 'page',
        viewKey: 'todo-calendar',
        description: '月历概览：有截止日期的任务铺在对应日期上，未设日期的不显示。',
      },
      {
        id: 'page.todo.stats',
        label: '统计',
        icon: 'DataLine',
        kind: 'page',
        viewKey: 'todo-stats',
        description: '完成情况统计：昨日完成、未完成挂起时长分布、近 14 天完成趋势。',
      },
      {
        id: 'page.todo.game',
        label: '修行',
        icon: 'MagicStick',
        kind: 'page',
        viewKey: 'todo-game',
        description: '修行成长：完成任务攒灵石与修为，提升境界，用灵石兑换奖励并跟踪兑现。',
      },
    ],
  },
  {
    id: 'group.trendshift',
    label: 'GitHub 榜单',
    icon: 'DataAnalysis',
    kind: 'group',
    children: [
      { id: 'page.trend.daily', label: '今日榜', icon: 'TrendCharts', kind: 'page', viewKey: 'trend-daily',
        description: 'TrendShift 日榜：过去 24 小时内 GitHub 上增长最快的仓库。' },
      { id: 'page.trend.weekly', label: '周榜', icon: 'Histogram', kind: 'page', viewKey: 'trend-weekly',
        description: 'TrendShift 周榜：最近一周增长最快的仓库。' },
      { id: 'page.trend.monthly', label: '月榜', icon: 'DataLine', kind: 'page', viewKey: 'trend-monthly',
        description: 'TrendShift 月榜：最近一个月增长最快的仓库。' },
      { id: 'page.trend.yearly', label: '年榜', icon: 'Trophy', kind: 'page', viewKey: 'trend-yearly',
        description: 'TrendShift 年榜：年度增长最快的仓库。' },
      { id: 'page.trend.live', label: '实时提及', icon: 'Bell', kind: 'page', viewKey: 'trend-live-mentions',
        description: '来自 Reddit、X、Hacker News 等平台的即时讨论热度。' },
      { id: 'page.trend.trending', label: 'GitHub 趋势', icon: 'Star', kind: 'page', viewKey: 'trend-github-trending',
        description: 'GitHub Trending 历史榜：按历史上榜热度排序的常青仓库。' },
      { id: 'page.trend.atlas', label: '仓库星图', icon: 'Connection', kind: 'page', viewKey: 'trend-atlas',
        description: '全库仓库按主题聚成星座：AI 智能体、技能资源、多模态创作等，可切换查看。' },
      { id: 'page.trend.favorites', label: '收藏', icon: 'Collection', kind: 'page', viewKey: 'trend-favorites',
        description: '我收藏的仓库：地址、简介、解决了什么与可编辑备注。' },
    ],
  },
  {
    id: 'group.tools',
    label: '系统工具',
    icon: 'Tools',
    kind: 'group',
    children: [
      {
        id: 'page.tool.ports',
        label: '端口查看',
        icon: 'Connection',
        kind: 'page',
        viewKey: 'system-ports',
        description: '列出本机所有处于监听状态的 TCP/UDP 端口。',
      },
      {
        id: 'page.tool.gpu',
        label: 'GPU 监控',
        icon: 'Cpu',
        kind: 'page',
        viewKey: 'system-gpu',
        description: '实时查看显卡使用率、显存、功耗温度曲线与进程占用。',
      },
      {
        id: 'page.tool.processes',
        label: '进程资源',
        icon: 'Monitor',
        kind: 'page',
        viewKey: 'system-processes',
        description: '按软件聚合 CPU / 内存 / 显存占用，点击查看详情与占比饼图。',
      },
    ],
  },
  {
    id: 'group.system',
    label: '系统管理',
    icon: 'Setting',
    kind: 'group',
    children: [
      {
        id: 'page.settings',
        label: '基础设置',
        icon: 'Tools',
        kind: 'page',
        viewKey: 'settings',
        description: '配置项编辑占位页。',
      },
      {
        id: 'page.about',
        label: '关于',
        icon: 'InfoFilled',
        kind: 'page',
        viewKey: 'about',
        description: '应用版本与构建信息。',
      },
    ],
  },
]

export const PREVIEW_BOOTSTRAP: Bootstrap = {
  runtime: {
    appName: 'workbench',
    appTitle: '百里觅码工作台',
    version: 'preview',
    commit: 'browser',
    go: '-',
    platform: 'browser',
    debug: true,
  },
  preferences: {
    sidebarWidth: 248,
    sidebarCollapsed: false,
    homeViewKey: 'home',
    theme: 'system',
  },
  menu: PREVIEW_MENU,
}

/**
 * 「关于」页的预览数据。
 *
 * 浏览器预览没有真实后端，这里保留全部字段维度（含各文件落点），
 * 让页面结构与真实环境一致，走查与截图时不出现空行。
 */
export const PREVIEW_APP_INFO: AppInfo = {
  appName: 'workbench',
  appTitle: '百里觅码工作台',
  version: '0.1.0',
  commit: 'preview',
  buildTime: 'unknown',
  goVersion: 'go1.26.0',
  osVersion: 'Windows 11 专业版 24H2 (26100.2314)',
  arch: 'amd64',
  debug: true,
  executablePath: 'C:\\Program Files\\百里觅码\\bailiwork\\bailiwork.exe',
  databasePath: 'C:\\Users\\demo\\.bailiwork\\workbench.db',
  logPath: 'C:\\Users\\demo\\.bailiwork\\logs\\workbench.log',
  configPath: 'C:\\Users\\demo\\.bailiwork\\config.yaml',
}

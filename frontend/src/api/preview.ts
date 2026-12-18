/**
 * 浏览器预览降级数据。
 *
 * 仅在「未运行在 Wails 运行时中」时使用（例如直接在浏览器里执行 npm run dev
 * 调试界面样式）。真正运行时一律以 Go 侧 internal/navigation 返回的导航树为准，
 * 本文件不参与正常业务流程。
 */
import type { AppInfo, Bootstrap, MenuNode } from '@/types/baili-work'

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
        label: '任务',
        icon: 'Tickets',
        kind: 'page',
        viewKey: 'todo',
        description: '自然语言录入与树形管理，列表 / 看板两种看法自由切换，支持拖拽、计时与级联完成。',
      },
      {
        id: 'page.todo.checkin',
        label: '打卡',
        icon: 'Timer',
        kind: 'page',
        viewKey: 'todo-checkin',
        description: '独立打卡：为习惯设定时限，按日打卡并查看年度贡献热力图。',
      },
      {
        id: 'page.todo.countdown',
        label: '倒计时',
        icon: 'AlarmClock',
        kind: 'page',
        viewKey: 'todo-countdown',
        description: '日程、纪念日、生日与倒数日管理，支持公农历、自定义重复、多档提醒与仪表盘临期上墙。',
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
    id: 'group.invest',
    label: '投资管理',
    icon: 'Wallet',
    kind: 'group',
    children: [
      {
        id: 'page.invest.ledger',
        label: '持仓管理',
        icon: 'TrendCharts',
        kind: 'page',
        viewKey: 'invest-ledger',
        description: '跨平台记录基金 / 股票持仓，自动补昨日收益，计算累计与年化收益，生成历史分析与 AI 报告。',
      },
      {
        id: 'page.invest.market',
        label: '股票市场',
        icon: 'DataLine',
        kind: 'page',
        viewKey: 'invest-market',
        description: '按上交所、深交所与北交所分类浏览全部在市 A 股，检索代码与名称，可一键加入持仓。',
      },
    ],
  },
  {
    id: 'group.trendshift',
    label: '开源榜单',
    icon: 'DataAnalysis',
    kind: 'group',
    description: 'GitHub / TrendShift 各周期榜单数据，由 Agent 侧定时采集并生成中文解读。',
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
      { id: 'page.trend.trending', label: '趋势榜', icon: 'Star', kind: 'page', viewKey: 'trend-github-trending',
        description: 'GitHub Trending 历史榜：按历史上榜热度排序的常青仓库。' },
      { id: 'page.trend.atlas', label: '仓库星图', icon: 'Connection', kind: 'page', viewKey: 'trend-atlas',
        description: '全库仓库按主题聚成星座：AI 智能体、技能资源、多模态创作等，可切换查看。' },
      { id: 'page.trend.favorites', label: '收藏', icon: 'Collection', kind: 'page', viewKey: 'trend-favorites',
        description: '我收藏的仓库：地址、简介、解决了什么与可编辑备注。' },
    ],
  },
  {
    id: 'group.ainews',
    label: 'AI 新闻',
    icon: 'Reading',
    kind: 'group',
    children: [
      { id: 'page.ainews.feed', label: '最新资讯', icon: 'Postcard', kind: 'page', viewKey: 'ainews-feed',
        description: 'AIHOT 编辑精选与全部公开 AI 动态，支持按分类、时间范围、排序与关键词筛选浏览。' },
      { id: 'page.ainews.hot', label: '热点事件', icon: 'Lightning', kind: 'page', viewKey: 'ainews-hot',
        description: '当前多信源交叉验证的 Top 10 AI 热点事件，点击可查看 AI 综述与事件报道脉络。' },
      { id: 'page.ainews.reports', label: '周期简报', icon: 'Memo', kind: 'page', viewKey: 'ainews-reports',
        description: 'AIHOT 日报、周报与月报中文简报，涵盖头条导读、今日看点、分类摘要与历史归档。' },
      { id: 'page.ainews.resets', label: '额度重置', icon: 'Refresh', kind: 'page', viewKey: 'ainews-resets',
        description: 'Codex、Antigravity、Claude 与 Grok Bot 的官方额度重置与重置卡事件监控。' },
    ],
  },
  {
    id: 'group.health',
    label: '健康管理',
    icon: 'Timer',
    kind: 'group',
    children: [
      { id: 'page.health.overview', label: '健康提醒', icon: 'AlarmClock', kind: 'page', viewKey: 'health-overview',
        description: '久坐、喝水、护眼与自定义排程倒计时，支持空闲检测、临近任务合并与强制锁屏休息。' },
      { id: 'page.health.settings', label: '提醒设置', icon: 'Setting', kind: 'page', viewKey: 'health-settings',
        description: '配置强制休息模式、锁屏媒体处理、最大推迟次数、提示音（3 款内置 + 自定义）与空闲策略。' },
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
      {
        id: 'page.tool.traffic',
        label: '流量监听',
        icon: 'Sort',
        kind: 'page',
        viewKey: 'system-traffic',
        description: '实时监听本机网络下载与上传速率、历史波形、各网卡明细与活跃 TCP 连接。',
      },
    ],
  },
  {
    id: 'group.music',
    label: '音乐',
    icon: 'Headset',
    kind: 'group',
    children: [
      { id: 'page.music.discover', label: '发现音乐', icon: 'Compass', kind: 'page', viewKey: 'music-discover',
        description: '热门推荐、个性化推荐、每日推荐与榜单，一次浏览并直接播放。' },
      { id: 'page.music.player', label: '播放', icon: 'VideoPlay', kind: 'page', viewKey: 'music-player',
        description: '播放页：当前曲目封面、信息与逐字歌词。' },
      { id: 'page.music.search', label: '搜索', icon: 'Search', kind: 'page', viewKey: 'music-search',
        description: '按关键词检索曲目、歌单与歌手。' },
      { id: 'page.music.playlists', label: '歌单', icon: 'List', kind: 'page', viewKey: 'music-playlists',
        description: '浏览账号下创建与收藏的歌单。' },
      { id: 'page.music.liked', label: '我的喜欢', icon: 'Star', kind: 'page', viewKey: 'music-liked',
        description: '我喜欢的音乐：集中查看红心曲目，本地保存、尽力同步云端。' },
    ],
  },
  {
    id: 'group.notes',
    label: '笔记',
    icon: 'Notebook',
    kind: 'group',
    children: [
      { id: 'page.notes.all', label: '全部笔记', icon: 'Document', kind: 'page', viewKey: 'notes',
        description: '自由撰写 Markdown 笔记：记录想法与代码片段，粘贴图片、自动生成目录，按标签与全文检索。' },
      { id: 'page.notes.trash', label: '回收站', icon: 'Delete', kind: 'page', viewKey: 'notes-trash',
        description: '已删除的笔记：可恢复或彻底删除，图片资源保留。' },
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
    appName: 'baili-work',
    appTitle: '百里觅码工作台',
    version: 'preview',
    commit: 'browser',
    go: '-',
    platform: 'browser',
    debug: true,
  },
  preferences: {
    sidebarWidth: 200,
    sidebarCollapsed: false,
    homeViewKey: 'home',
    theme: 'auto',
    locale: 'auto',
    systemLocale: '',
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
  appName: 'baili-work',
  appTitle: '百里觅码工作台',
  version: '0.1.0',
  commit: 'preview',
  buildTime: 'unknown',
  goVersion: 'go1.26.12',
  osVersion: 'Windows 11 专业版 24H2 (26100.2314)',
  arch: 'amd64',
  debug: true,
  executablePath: 'C:\\Program Files\\百里觅码\\bailiwork\\bailiwork.exe',
  databasePath: 'C:\\Users\\demo\\.bailiwork\\baili-work.db',
  logPath: 'C:\\Users\\demo\\.bailiwork\\logs\\baili-work.log',
  configPath: 'C:\\Users\\demo\\.bailiwork\\config.yaml',
}

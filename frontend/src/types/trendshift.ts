/**
 * TrendShift 榜单数据类型定义。
 *
 * 与 Go 侧 internal/trendshift/service.go 的结构体一一对应。
 * 数据源头是 Go 采集器写入工作台库的 snapshots 表，工作台库是唯一数据源。
 */

/** 单个仓库在榜单上的快照条目 */
export interface TrendItem {
  rank: number
  repo: string
  repo_url: string
  stars: number
  forks: number
  stars_gained: number
  score: number
  language: string

  /** 英文原描述 */
  description: string
  /** 中文简介（Agent 生成） */
  description_zh: string
  /** 解决了什么问题（Agent 生成） */
  problem_solved_zh: string

  tags: string[]
  period_label: string
  repo_created_at: string

  mention_platforms: string[]
  like_count: number
  bookmark_count: number

  // github-trending 专有
  best_ranking: number
  featured_count: number
  contributors: number
  license_name: string

  // 历史上下文
  /** 本次是否首次出现在该榜 */
  is_new: boolean
  /** 该仓库在该榜累计出现次数 */
  times_listed: number
  /** 首次出现在该榜的日期 */
  first_seen_date: string
  /** 上一次出现的日期（不含本次） */
  last_seen_date: string
  /** 上一次的名次（0 表示没有上一期） */
  prev_rank: number
  /** 名次变化：正数=名次上升 */
  rank_change: number
}

/** 榜单概要 */
export interface TrendBoardBrief {
  source: string
  label: string
  url: string
  count: number
  latest_date: string
  snapshot_days: number
  has_history: boolean
}

/** 数据元信息 */
export interface TrendMeta {
  snapshot_path: string
  generated_at: string
  latest_date: string
  oldest_date: string
  snapshot_days: number
  stale_days: number
  is_stale: boolean
  has_history: boolean
  total_repos: number
  total_rows: number
  profiled_zh: number
  load_error: string
  refresh_at: string
  boards: TrendBoardBrief[]
  /** 仅后台自动抓取事件携带：本次抓取后自动补全中文解读的结果 */
  autoInterpret?: AutoInterpretSummary
}

/** 自动抓取后中文解读补全的结果摘要 */
export interface AutoInterpretSummary {
  succeeded: number
  failed: number
  skipped: number
}

/** 榜单查询参数 */
export interface TrendListOptions {
  source?: string
  /** 查看哪一天的快照（YYYY-MM-DD）；留空 = 最新一天 */
  date?: string
  keyword?: string
  sortBy?: string
  order?: 'asc' | 'desc'
  onlyNew?: boolean
}

/** 榜单查询结果 */
export interface TrendListResult {
  source: string
  label: string
  /** 该榜最新快照日期 */
  latest_date: string
  /** 本次实际展示的快照日期 */
  date: string
  /** 是否正在查看历史快照 */
  is_historical: boolean
  snapshot_days: number
  has_history: boolean
  new_count: number
  total: number
  items: TrendItem[]
}

/** 日历上某一天的榜单情况 */
export interface TrendCalendarDay {
  /** YYYY-MM-DD */
  date: string
  /** 当天该榜的条目数（>0 表示有榜单） */
  count: number
}

/** 某仓库在某榜单上的记录 */
export interface TrendRepoRecord {
  source: string
  label: string
  rank: number
  stars: number
  stars_gained: number
  is_new: boolean
  times_listed: number
  last_seen_date: string
  prev_rank: number
  rank_change: number
}

/** 仓库跨榜详情 */
export interface TrendRepoDetail {
  repo: string
  repo_url: string
  description_zh: string
  problem_solved_zh: string
  description: string
  language: string
  tags: string[]
  records: TrendRepoRecord[]
}

/** zread.ai 仓库概览页抽出的重点信息 */
export interface ZreadBrief {
  overview: string
  highlights: string[]
  latest: string[]
  url: string
}

/** 仓库星图：一个主题分组 */
export interface TrendAtlasTopic {
  key: string
  label: string
  description: string
  count: number
}

/** 仓库星图：一个去重后的仓库节点 */
export interface TrendAtlasRepo {
  repo: string
  repo_url: string
  stars: number
  language: string
  topic: string
  description: string
  description_zh: string
  tags: string[]
  /** 该仓库出现过的榜单标识 */
  sources: string[]
  best_rank: number
  times_listed: number
  first_seen_at: string
  last_seen_at: string
}

/** 仓库星图：全库仓库全集 + 主题分组 */
export interface TrendAtlas {
  generated_at: string
  latest_date: string
  total: number
  topics: TrendAtlasTopic[]
  repos: TrendAtlasRepo[]
}

/** 视图键 → 榜单标识 */
export const VIEW_TO_SOURCE: Record<string, string> = {
  'trend-daily': 'daily',
  'trend-weekly': 'weekly',
  'trend-monthly': 'monthly',
  'trend-yearly': 'yearly',
  'trend-live-mentions': 'live-mentions',
  'trend-github-trending': 'github-trending',
}

/** 单仓库 AI 解读结果（与 Go 侧 app.AIInterpretResult 对应） */
export interface AIInterpretResult {
  /** 模型原始输出（弹窗全文） */
  text: string
  /** 解析出的中文简介（已写入后端缓存） */
  description_zh: string
  /** 解析出的「解决了什么」（已写入后端缓存） */
  problem_solved_zh: string
}

/** 榜单标识 → 中文名（兜底，优先用后端下发） */
export const SOURCE_LABELS: Record<string, string> = {
  daily: '今日榜',
  weekly: '周榜',
  monthly: '月榜',
  yearly: '年榜',
  'live-mentions': '实时提及',
  'github-trending': 'GitHub 趋势',
}

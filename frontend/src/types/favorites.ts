/**
 * 收藏数据类型定义。
 *
 * 与 Go 侧 internal/favorites 的 Favorite / Input 一一对应。
 * 纯快照语义：收藏时由后端抓拍展示字段，前端只负责展示与触发写操作。
 */

/** 一条收藏记录 */
export interface Favorite {
  /** 仓库名 owner/name（身份主键） */
  repo: string
  /** 来自哪个榜单（仅展示，不参与身份） */
  source: string
  /** 仓库地址 */
  repo_url: string
  /** 主语言 */
  language: string
  /** 英文原描述 */
  description: string
  /** 中文简介（Agent 生成） */
  description_zh: string
  /** 解决了什么问题（Agent 生成） */
  problem_solved_zh: string
  /** 标签 */
  tags: string[]
  /** 收藏时的星标数 */
  stars: number
  /** 收藏时的 Fork 数 */
  forks: number
  /** 收藏时的 Score */
  score: number
  /** 用户可编辑备注 */
  note: string
  /** 收藏时间（unix 秒） */
  created_at: number
}

/** 新增/更新收藏的入参（榜单条目抓拍，不含 note 与 created_at） */
export interface FavoriteInput {
  repo: string
  source: string
  repo_url: string
  language: string
  description: string
  description_zh: string
  problem_solved_zh: string
  tags: string[]
  stars: number
  forks: number
  score: number
}

/** 按地址添加收藏的结果（与 Go 侧 AddFavoriteByRefResult 对应） */
export interface AddFavoriteByRefResult {
  /** 解析出的规范仓库名 owner/name */
  repo: string
  /** 仓库网页地址 */
  repo_url: string
  /** 命中榜单时为榜单标识，否则为 manual */
  source: string
  /** 元数据是否来自本地榜单快照 */
  from_cache: boolean
  /** 是否拿到展示元数据（本地或 GitHub） */
  meta_ok: boolean
  /** 中文解读是否就绪（本地已有或本次生成成功） */
  interpret_ok: boolean
  /** 元数据获取失败原因（不影响收藏成功） */
  meta_note: string
  /** 解读生成失败原因（不影响收藏成功） */
  interpret_note: string
  /** 面向用户的一句话结果摘要 */
  message: string
}

/** 榜单标识 → 中文名（兜底，优先用后端下发） */
export const SOURCE_LABELS: Record<string, string> = {
  daily: '今日榜',
  weekly: '周榜',
  monthly: '月榜',
  yearly: '年榜',
  'live-mentions': '实时提及',
  'github-trending': 'GitHub 趋势',
  manual: '手动添加',
}

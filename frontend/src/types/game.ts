/**
 * 与 Go 侧 internal/game 的输出模型对应的前端类型。
 * 字段名与后端 json tag 保持一致（camelCase），便于直接类型断言。
 */

/** 币种：灵石可消费，修为只增且决定境界 */
export type GameCurrency = 'stone' | 'cultivation'

/** 流水方向：earn 收入 / spend 支出 */
export type GameLedgerKind = 'earn' | 'spend'

/** 流水来源原因，与后端 Reason* 常量一一对应 */
export type GameReason = 'task_done' | 'task_done_reversal' | 'focus' | 'starter' | 'redeem'

/** 流水关联对象类型，与后端 RefType* 常量一一对应 */
export type GameRefType = 'todo' | 'reward' | 'redemption' | 'system'

/** 修行档案：全部由流水派生，不落库 */
export interface GameProfile {
  /** 灵石余额（可消费） */
  stone: number
  /** 修为总额（只增，决定境界） */
  cultivation: number
  /** 当前境界名：练气 / 筑基 / 结丹 / 元婴 / 化神 */
  realm: string
  /** 境界序号，0 起 */
  realmIndex: number
  /** 距下一境界的进度 0~1；已登顶恒为 1 */
  realmProgress: number
  /** 下一境界所需修为；已登顶为 0 */
  nextRealmAt: number
  /** 当前连续完成天数 */
  currentStreak: number
  /** 历史最长连续完成天数 */
  bestStreak: number
}

/** 一笔流水。append-only：写入后不修改、不删除 */
export interface GameLedgerEntry {
  id: number
  /** 发生时刻（unix 秒） */
  at: number
  kind: GameLedgerKind
  currency: GameCurrency
  /** 金额：收入为正，支出为负 */
  amount: number
  reason: GameReason
  /** 关联对象类型：todo / reward / redemption / system */
  refType: GameRefType
  /** 关联对象 ID，0 表示无 */
  refId: number
  /** 任务优先级（仅任务相关流水有值） */
  priority: number
  meta: string
}

/** 奖励图标语义键：后端只存键，前端映射到具体图标组件 */
export type GameRewardIcon = 'coffee' | 'video' | 'food' | 'sunrise' | 'gift' | 'star'

/** 一项可兑换的奖励。删除通过归档实现，历史兑换靠快照保留 */
export interface GameReward {
  id: number
  title: string
  /** 所需灵石 */
  cost: number
  /** 图标键 */
  icon: GameRewardIcon
  /** 是否系统预置 */
  preset: boolean
  sortOrder: number
  /** 是否已归档（软删除） */
  archived: boolean
}

/** 徽章分类：任务 / 打卡 / 养生 */
export type BadgeCategory = 'todo' | 'checkin' | 'health'

/** 一枚徽章的静态目录项，与 Go 侧 internal/badge 的 Definition 对应 */
export interface BadgeDefinition {
  id: string
  name: string
  category: BadgeCategory
  description: string
  /** 单字图标，避免引入 emoji 与字体依赖 */
  icon: string
  unit: string
  target: number
}

/** 徽章对当前用户的状态：进度按当前数据重算，获得记录不回收 */
export interface BadgeStatus extends BadgeDefinition {
  earned: boolean
  /** unix 秒；未获得为 0 */
  earnedAt: number
  progress: number
}

/** 徽章墙汇总 */
export interface BadgeSummary {
  earned: number
  total: number
  badges: BadgeStatus[]
}

/** 兑换状态：两步——先待兑现，实际享受后标记已兑现 */
export type GameRedemptionStatus = 'pending' | 'fulfilled'

/** 一次兑换记录 */
export interface GameRedemption {
  id: number
  rewardId: number
  /** 兑换时的奖励标题快照 */
  title: string
  /** 兑换时的代价快照 */
  cost: number
  status: GameRedemptionStatus
  /** 兑换时刻（unix 秒） */
  createdAt: number
  /** 兑现时刻（unix 秒）；0 表示未兑现 */
  fulfilledAt: number
}

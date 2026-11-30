/** 独立的打卡目标，与 TODO 任务无任何关联；renewCount 为该目标累计续期次数 */
export interface CheckinGoal {
  id: number
  title: string
  durationDays: number
  startDay: string
  endDay: string
  createdAt: number
  archivedAt: number
  renewCount: number
}

/** 一个自然日的打卡记录，金额是当时快照 */
export interface CheckinRecord {
  id: number
  goalId: number
  day: string
  at: number
  backfill: boolean
  streak: number
  stone: number
  cultivation: number
  stoneLedgerId: number
  cultivationLedgerId: number
}

export interface CheckinAwardPreview {
  streak: number
  stone: number
  cultivation: number
}

/** 打卡卡片状态：进度条、连续天数、打卡操作都从这里取 */
export interface CheckinGoalDetail {
  goal: CheckinGoal
  records: CheckinRecord[]
  currentStreak: number
  bestStreak: number
  checkedToday: boolean
  nextAward: CheckinAwardPreview
  remainingDays: number
  elapsedDays: number
  progress: number
}

export interface CheckinHeatCell {
  date: string
  count: number
}

/** 年度打卡贡献热力图 */
export interface CheckinHeatmap {
  heatmap: CheckinHeatCell[]
  heatStart: string
  heatEnd: string
  total: number
}

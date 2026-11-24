/**
 * 与 Go 侧 internal/todo 模型对应的前端类型。
 * 字段名与后端 json tag 保持一致（camelCase），便于直接类型断言。
 */

/**
 * 优先级：数字越大越重要。
 * 1 = 次要（默认）/ 2 = 一般 / 3 = 重要
 */
export type TodoPriority = 1 | 2 | 3

/**
 * 任务状态。status 是唯一真相源，done 只是它的派生镜像。
 *   todo    待办
 *   done    已完成
 *   dropped 已放弃（中途不做了，不计入完成度，可恢复）
 *   frozen  已冻结（挂起封存，不计入完成度，可恢复）
 *   failed  已失败（开始计时后计划时间用完仍未完成，不计入完成度，可恢复）
 *
 * 「进行中」不是独立状态：仍是 todo，靠 startedAt > 0 标记。
 */
export type TodoStatus = 'todo' | 'done' | 'dropped' | 'frozen' | 'failed'

/** 单条任务（含子任务，通过 parentId 形成树） */
export interface TodoTask {
  /** 任务 ID */
  id: number
  /** 父任务 ID，0 表示根任务 */
  parentId: number
  /** 标题 */
  title: string
  /** 是否已完成（由 status 派生） */
  done: boolean
  /** 任务状态：todo / done / dropped / frozen / failed */
  status: TodoStatus
  /** 创建时刻（unix 秒） */
  createdAt: number
  /** 完成时刻（unix 秒）；0 表示未完成 */
  doneAt: number
  /** 同层排序权重（越大越靠前） */
  orderNo: number
  /** 备注（最多 32K 字） */
  note: string
  /** 截止时刻（unix 秒）；0 表示无截止日期 */
  dueAt: number
  /** 优先级：1 次要 / 2 一般 / 3 重要 */
  priority: TodoPriority
  /** 放弃时刻（unix 秒）；0 表示未放弃 */
  droppedAt: number
  /** 冻结时刻（unix 秒）；0 表示未冻结 */
  frozenAt: number
  /** 失败时刻（unix 秒）；0 表示未失败 */
  failedAt: number
  /** 本次计时开始时刻（unix 秒）；0 表示没在计时。>0 且未完成即「进行中」 */
  startedAt: number
  /** 本次计划总时长（秒）：进度条与倒计时都靠它 */
  focusSec: number
}

/** 树形节点（在 TodoTask 基础上带 children） */
export interface TodoTaskNode extends TodoTask {
  children: TodoTaskNode[]
}

/** 拖拽后提交的单条新位置（字段名对齐 Wails 生成的 todo.ReorderItem） */
export interface TodoReorderItem {
  id: number
  parent_id: number
  order_no: number
}

/** 到点提醒事件载荷（对齐 app.TodoReminder） */
export interface TodoReminder {
  id: number
  title: string
  dueAt: number
  overdue: boolean
}

/** 分区：按根任务的截止时刻划分 */
export type TodoBucket = 'all' | 'today' | 'soon' | 'overdue' | 'none'

/** 分区筛选标签项（供 TodoFilterTabs 渲染） */
export interface TodoFilterTab {
  key: string
  label: string
  count: number
}

/** 排序方式；manual 才允许拖拽改序 */
export type TodoSort = 'manual' | 'due' | 'created' | 'title'

/** 拖拽落点：同层插到前面 / 成为子任务 / 同层插到后面 */
export type TodoDropPosition = 'before' | 'inside' | 'after'

export interface TodoDragHint {
  id: number
  position: TodoDropPosition
}

/** 未完成任务按「已挂起天数」分桶 */
export interface TodoAgeBucket {
  label: string
  count: number
}

/** 某个自然日的计数（完成 / 新建，趋势折线用） */
export interface TodoDailyCount {
  date: string
  count: number
}

/** 热力图单日数据，date 为 YYYY-MM-DD（ECharts calendar 直接消费） */
export interface TodoHeatCell {
  date: string
  count: number
}

/** 按优先级分组的在办任务完成情况 */
export interface TodoPriorityBucket {
  priority: number
  total: number
  done: number
  todo: number
}

/** 未完成任务的截止健康度分档 */
export interface TodoDueBucket {
  key: 'overdue' | 'today' | 'd3' | 'd7' | 'later' | 'none'
  label: string
  count: number
}

/** TODO 统计聚合结果（口径：total = todo + done，封存状态单列） */
export interface TodoStats {
  /** 任务总数（todo + done，含子任务） */
  total: number
  /** 已完成数 */
  done: number
  /** 未完成数（status=todo） */
  unfinished: number
  /** 已放弃数（不计入完成度） */
  dropped: number
  /** 已冻结数（不计入完成度） */
  frozen: number
  /** 已失败数（不计入完成度） */
  failed: number
  /** 进行中数（todo 且已开始计时） */
  running: number
  /** 昨日完成 */
  completedYesterday: number
  /** 昨日新建 */
  createdYesterday: number
  /** 近 7 天完成 */
  completedLast7Days: number
  /** 前 7 天完成（环比用） */
  completedPrev7Days: number
  /** 近 7 天新建 */
  createdLast7Days: number
  /** 未完成按挂起天数分桶 */
  unfinishedByAge: TodoAgeBucket[]
  /** 未完成且挂起 ≤3 天 */
  unfinishedWithin3d: number
  /** 未完成且挂起 ≤7 天 */
  unfinishedWithin7d: number
  /** 未完成且挂起 ≤30 天 */
  unfinishedWithin30d: number
  /** 未完成平均挂起天数 */
  avgAgeDays: number
  /** 近 14 天每日完成数 */
  dailyCompleted: TodoDailyCount[]
  /** 近 14 天每日新建数 */
  dailyCreated: TodoDailyCount[]
  /** 近 12 周每日完成数（按周对齐） */
  heatmap: TodoHeatCell[]
  /** 热力图起始日 YYYY-MM-DD */
  heatStart: string
  /** 热力图结束日 YYYY-MM-DD */
  heatEnd: string
  /** 按优先级统计在办任务 */
  byPriority: TodoPriorityBucket[]
  /** 未完成任务的截止健康度 */
  dueHealth: TodoDueBucket[]
  /** 已逾期未完成数 */
  overdueUnfinished: number
  /** 当前连续完成天数 */
  currentStreak: number
  /** 历史最长连续完成天数 */
  bestStreak: number
  /** 近 30 天有完成记录的天数 */
  activeDays30: number
  /** 已完成任务平均周转时长（小时） */
  avgCycleHours: number
  /** 已完成任务周转中位数（小时） */
  medianCycleHours: number
  /** 设了截止且已完成的样本数 */
  dueDone: number
  /** 其中按时完成数 */
  onTimeDone: number
  /** 守约率 0~1 */
  onTimeRate: number
}

/** 单个任务的打卡周期：periodDays=0 表示无时间限制 */
export interface TodoCheckinPlan {
  taskId: number
  periodDays: number
  startDay: string
  endDay: string
  createdAt: number
}

/** 一个自然日的打卡记录；金额是当时的快照，撤销按原额冲正 */
export interface TodoCheckinRecord {
  id: number
  taskId: number
  day: string
  at: number
  backfill: boolean
  streak: number
  stone: number
  cultivation: number
  stoneLedgerId: number
  cultivationLedgerId: number
}

/** 下一次打卡的奖励预告 */
export interface TodoCheckinAwardPreview {
  streak: number
  stone: number
  cultivation: number
}

/** 任务打卡卡片状态 */
export interface TodoCheckinDetail {
  plan: TodoCheckinPlan | null
  records: TodoCheckinRecord[]
  currentStreak: number
  bestStreak: number
  checkedToday: boolean
  nextAward: TodoCheckinAwardPreview
  /** 周期剩余天数；-1=无限制，0=已到期 */
  remainingDays: number
}

/** 全部任务的年度打卡贡献热力图 */
export interface TodoCheckinHeatmap {
  heatmap: TodoHeatCell[]
  heatStart: string
  heatEnd: string
  total: number
}

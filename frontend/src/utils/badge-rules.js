/**
 * 徽章规则镜像：与 Go 侧 internal/badge/catalog.go 一一对应。
 *
 * 真实判定永远由后端执行，这里只提供预览模式的判定与徽章墙所需的展示元数据。
 * 修改任何 ID / 名称 / 阈值 / step 时，必须同步 Go 目录、本文件与两份测试。
 */

export const BADGE_CATEGORY_TODO = 'todo'
export const BADGE_CATEGORY_CHECKIN = 'checkin'

/** metric 与 step 只用于浏览器预览：step 把原始指标换算为 unit 展示单位。 */
export const BADGE_CATALOG = [
  { id: 'todo-first-done', name: '初露锋芒', category: BADGE_CATEGORY_TODO, description: '完成第一个任务', icon: '一', unit: '个任务', target: 1, metric: 'todos_done', step: 1 },
  { id: 'todo-fifty-done', name: '百战之姿', category: BADGE_CATEGORY_TODO, description: '累计完成 50 个任务', icon: '百', unit: '个任务', target: 50, metric: 'todos_done', step: 1 },
  { id: 'todo-important-ten', name: '迎难而上', category: BADGE_CATEGORY_TODO, description: '完成 10 个重要任务', icon: '艰', unit: '个任务', target: 10, metric: 'important_done', step: 1 },
  { id: 'todo-on-time-ten', name: '惜时如金', category: BADGE_CATEGORY_TODO, description: '准时完成 10 个任务', icon: '时', unit: '个任务', target: 10, metric: 'on_time_done', step: 1 },
  { id: 'todo-focus-day', name: '聚沙成塔', category: BADGE_CATEGORY_TODO, description: '累计专注 24 小时', icon: '专', unit: '小时', target: 24, metric: 'focus_seconds', step: 3600 },
  { id: 'todo-streak-seven', name: '连战连捷', category: BADGE_CATEGORY_TODO, description: '连续完成 7 天', icon: '连', unit: '天', target: 7, metric: 'completion_streak', step: 1 },

  { id: 'checkin-first', name: '迈出第一步', category: BADGE_CATEGORY_CHECKIN, description: '完成首次打卡', icon: '始', unit: '次打卡', target: 1, metric: 'checkins_total', step: 1 },
  { id: 'checkin-streak-seven', name: '七日不辍', category: BADGE_CATEGORY_CHECKIN, description: '单个目标连续打卡 7 天', icon: '七', unit: '天', target: 7, metric: 'checkin_streak', step: 1 },
  { id: 'checkin-streak-thirty', name: '月度坚守', category: BADGE_CATEGORY_CHECKIN, description: '单个目标连续打卡 30 天', icon: '月', unit: '天', target: 30, metric: 'checkin_streak', step: 1 },
  { id: 'checkin-backfill-ten', name: '拾遗补缺', category: BADGE_CATEGORY_CHECKIN, description: '累计补签 10 次', icon: '补', unit: '次', target: 10, metric: 'checkin_backfills', step: 1 },
  { id: 'checkin-three-goals', name: '三线并进', category: BADGE_CATEGORY_CHECKIN, description: '同一天为 3 个目标打卡', icon: '三', unit: '个目标', target: 3, metric: 'checkin_same_day', step: 1 },
  { id: 'checkin-goal-complete', name: '圆满收官', category: BADGE_CATEGORY_CHECKIN, description: '某个目标在时限内打满天数', icon: '圆', unit: '个目标', target: 1, metric: 'checkin_completed_goal', step: 1 },

  // 续期成就：按累计续期次数解锁，与 Go catalog 一一对应。
  { id: 'checkin-renew-one', name: '再启新程', category: BADGE_CATEGORY_CHECKIN, description: '累计续期打卡目标 1 次', icon: '续', unit: '次续期', target: 1, metric: 'checkin_renewals', step: 1 },
  { id: 'checkin-renew-three', name: '三度扬帆', category: BADGE_CATEGORY_CHECKIN, description: '累计续期打卡目标 3 次', icon: '帆', unit: '次续期', target: 3, metric: 'checkin_renewals', step: 1 },
  { id: 'checkin-renew-five', name: '五轮不倦', category: BADGE_CATEGORY_CHECKIN, description: '累计续期打卡目标 5 次', icon: '轮', unit: '次续期', target: 5, metric: 'checkin_renewals', step: 1 },
  { id: 'checkin-renew-ten', name: '十期恒心', category: BADGE_CATEGORY_CHECKIN, description: '累计续期打卡目标 10 次', icon: '恒', unit: '次续期', target: 10, metric: 'checkin_renewals', step: 1 },
]

export const BADGE_TOTAL = BADGE_CATALOG.length

/** 徽章墙的分类标题，顺序即展示顺序。 */
export const BADGE_GROUPS = [
  { key: BADGE_CATEGORY_TODO, label: '任务' },
  { key: BADGE_CATEGORY_CHECKIN, label: '打卡' },
]

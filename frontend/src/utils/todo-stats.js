/**
 * TODO 统计响应的兼容层。
 *
 * 开发期前端热重载可能与旧的 Go dev 二进制短暂错配：页面按新结构读取旧响应时，
 * 任一缺失数组或数字都会在 computed / 模板里抛错，Vue 会保留首屏骨架，看起来像
 * 「统计全部空白」。这里把边界上的响应补齐到完整形状，让页面至少能渲染已有字段，
 * 缺失的新指标则走各面板自己的空态，而不是拖垮整页。
 */

const NUMBER_FIELDS = [
  'total', 'done', 'unfinished', 'dropped', 'frozen', 'failed', 'running',
  'completedYesterday', 'createdYesterday', 'completedLast7Days',
  'completedPrev7Days', 'createdLast7Days', 'unfinishedWithin3d',
  'unfinishedWithin7d', 'unfinishedWithin30d', 'avgAgeDays',
  'overdueUnfinished', 'currentStreak', 'bestStreak', 'activeDays30',
  'avgCycleHours', 'medianCycleHours', 'dueDone', 'onTimeDone', 'onTimeRate',
]

const STRING_FIELDS = ['heatStart', 'heatEnd']

function finite(value) {
  return typeof value === 'number' && Number.isFinite(value)
}

function asArray(value) {
  return Array.isArray(value) ? value : []
}

function normalizeCounts(rows, dateKey) {
  return asArray(rows)
    .filter((row) => row && typeof row[dateKey] === 'string' && finite(row.count))
    .map((row) => ({ [dateKey]: row[dateKey], count: row.count }))
}

/**
 * @param {unknown} raw 后端返回的统计响应
 * @returns {object} 字段完整的统计对象
 */
export function normalizeTodoStats(raw) {
  let source = raw
  if (typeof source === 'string') {
    try {
      source = JSON.parse(source)
    } catch {
      throw new Error('统计数据格式无效')
    }
  }
  if (!source || typeof source !== 'object' || Array.isArray(source)) {
    throw new Error('统计数据格式无效')
  }

  const out = { ...source }

  for (const key of NUMBER_FIELDS) {
    if (!finite(out[key])) out[key] = 0
  }
  for (const key of STRING_FIELDS) {
    if (typeof out[key] !== 'string') out[key] = ''
  }

  out.unfinishedByAge = asArray(out.unfinishedByAge)
    .filter((row) => row && typeof row.label === 'string' && finite(row.count))
    .map((row) => ({ label: row.label, count: row.count }))
  out.dailyCompleted = normalizeCounts(out.dailyCompleted, 'date')
  out.dailyCreated = normalizeCounts(out.dailyCreated, 'date')
  out.heatmap = normalizeCounts(out.heatmap, 'date')
  out.byPriority = asArray(out.byPriority)
    .filter((row) => row && finite(row.priority) && finite(row.total) && finite(row.done) && finite(row.todo))
    .map((row) => ({ priority: row.priority, total: row.total, done: row.done, todo: row.todo }))
  out.dueHealth = asArray(out.dueHealth)
    .filter((row) => row && typeof row.key === 'string' && typeof row.label === 'string' && finite(row.count))
    .map((row) => ({ key: row.key, label: row.label, count: row.count }))

  return out
}

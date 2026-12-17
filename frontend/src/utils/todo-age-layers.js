/**
 * TODO 任务时间分层（新鲜度 / 久置分流）纯函数层。
 *
 * 将未完成根任务按「最近一次活跃距今天数」划分为四层：
 *   - recent : 最近 3 天（< 3 天），主战场
 *   - d3     : 3 天前（3–7 天），本周冷却
 *   - d7     : 7 天前（7–30 天），需要复盘或设截止
 *   - m1     : 1 个月前（≥ 30 天），久置积压，默认折叠减轻焦虑
 *
 * 活跃时间口径：取节点自身 createdAt / startedAt 与整棵子树最新活跃时刻
 * （含子任务创建、开始计时或完成时刻）的最大值。这样正在专注计时或刚推进了
 * 子任务的老任务会自动回到「最近 3 天」，真正长期没动的任务才沉淀到右侧。
 */

const DAY_SEC = 86400

/** 四档时间层的顺序（由新到旧） */
export const AGE_TIER_ORDER = Object.freeze(['recent', 'd3', 'd7', 'm1'])

/** 右侧沉淀区包含的三档（超过 3 天未动） */
export const DORMANT_TIER_ORDER = Object.freeze(['d3', 'd7', 'm1'])

/**
 * 递归计算一棵任务子树最近的活跃时刻（unix 秒）。
 * 缺失时间戳（<= 0）返回 0。
 */
export function taskActivitySec(node) {
  if (!node || typeof node !== 'object') return 0
  let latest = Math.max(Number(node.createdAt) || 0, Number(node.startedAt) || 0)
  if (Array.isArray(node.children)) {
    for (const child of node.children) {
      if (!child) continue
      const childAct = taskActivitySec(child)
      const childDone = child.status === 'done' ? Number(child.doneAt) || 0 : 0
      const candidate = Math.max(childAct, childDone)
      if (candidate > latest) latest = candidate
    }
  }
  return latest
}

/** 任务距最近一次活跃经过的天数（浮点，>= 0）。时间戳缺失时视为 0（不误判为久置）。 */
export function taskIdleDays(node, nowMs = Date.now()) {
  const act = taskActivitySec(node)
  if (act <= 0) return 0
  const nowSec = Math.floor(nowMs / 1000)
  return Math.max(0, (nowSec - act) / DAY_SEC)
}

/**
 * 判断任务是否处于活跃推进中（自身或任意未完成子任务正在计时）。
 * 正在计时的任务无论何时创建，都保留在「最近 3 天」主战场。
 */
export function hasRunningDescendant(node) {
  if (!node || typeof node !== 'object') return false
  if (node.status === 'todo' && Number(node.startedAt) > 0) return true
  if (Array.isArray(node.children)) {
    return node.children.some((c) => hasRunningDescendant(c))
  }
  return false
}

/** 将一条根任务归入四档时间层之一。 */
export function classifyAgeTier(node, nowMs = Date.now()) {
  if (hasRunningDescendant(node)) return 'recent'
  const days = taskIdleDays(node, nowMs)
  if (days < 3) return 'recent'
  if (days < 7) return 'd3'
  if (days < 30) return 'd7'
  return 'm1'
}

/** 判断一条在办根任务是否已逾期 */
function isOverdueRoot(node, nowMs) {
  return (
    node &&
    node.status === 'todo' &&
    Number(node.dueAt) > 0 &&
    Number(node.dueAt) * 1000 < nowMs
  )
}

/**
 * 把一组在办根任务按四档时间层分桶，保持每层内部原有的排序顺序。
 * 返回各层明细、计数与新鲜度占比条数据。
 */
export function stratifyTasksByAge(nodes, nowMs = Date.now()) {
  const buckets = {
    recent: [],
    d3: [],
    d7: [],
    m1: [],
  }

  const list = Array.isArray(nodes) ? nodes : []
  for (const node of list) {
    const key = classifyAgeTier(node, nowMs)
    buckets[key].push(node)
  }

  const buildTier = (key) => {
    const items = buckets[key]
    let overdueCount = 0
    let focusingCount = 0
    for (const item of items) {
      if (isOverdueRoot(item, nowMs)) overdueCount++
      if (hasRunningDescendant(item)) focusingCount++
    }
    return {
      key,
      nodes: items,
      count: items.length,
      overdueCount,
      focusingCount,
    }
  }

  const tiers = AGE_TIER_ORDER.map(buildTier)
  const tierMap = Object.fromEntries(tiers.map((t) => [t.key, t]))
  const dormant = DORMANT_TIER_ORDER.map((k) => tierMap[k])
  const allCount = list.length
  const dormantCount = buckets.d3.length + buckets.d7.length + buckets.m1.length

  const counts = {
    all: allCount,
    recent: buckets.recent.length,
    d3: buckets.d3.length,
    d7: buckets.d7.length,
    m1: buckets.m1.length,
    dormant: dormantCount,
  }

  const proportions = AGE_TIER_ORDER.map((key) => ({
    key,
    count: buckets[key].length,
    percent: allCount > 0 ? (buckets[key].length / allCount) * 100 : 0,
  }))

  return {
    recent: tierMap.recent,
    dormant,
    tiers,
    counts,
    proportions,
  }
}

/**
 * 各时间层默认的展开策略：
 *   - recent / d3 / d7 默认展开，方便直接看到近一月内的待办；
 *   - m1（1 个月前）在存在更新任务时默认折叠，避免历史积压一上来制造视觉焦虑；
 *     但若全部待办都在 1 个月前，则自动展开以免空白。
 */
export function defaultTierExpanded(key, counts) {
  if (key !== 'm1') return true
  if (!counts) return false
  const fresher = (counts.recent || 0) + (counts.d3 || 0) + (counts.d7 || 0)
  return fresher === 0
}

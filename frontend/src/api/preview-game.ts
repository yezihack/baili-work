/**
 * 浏览器预览（npm run dev，非 Wails 运行时）下的修行样例数据与服务。
 *
 * 与 Go 侧 internal/game 同口径：
 *   - 起步 50 灵石、修为 0；
 *   - 完成奖励按优先级 10/25/60 灵石、5/15/40 修为，准时灵石 ×1.2；
 *   - 按任务 ID 终身幂等，取消完成后再完成也不重发；
 *   - 兑换在同一时刻扣款并生成待兑现记录，灵石不允许为负；
 *   - 负向状态只中断连续完成，不产生流水；
 *   - 重置只清修行进度，奖励商店与 TODO 任务保留，已完成任务不因懒结算立刻回血。
 *
 * 预览没有后端事件，完成记账采用「懒结算」：每次读取档案或流水时扫描
 * preview-todo 的已完成任务，把尚未记账的补上。这样在浏览器里勾选任务后，
 * 修行页的灵石与流水也会跟着变，无需改动 TODO 的事件机制。
 */
import { getPreviewHealthBadgeMetrics } from '@/api/health'
import { previewCheckinService } from '@/api/preview-checkin'
import { previewTodoService } from '@/api/preview-todo'
import { dayStartOf } from '@/utils/game-time'
import { BADGE_CATALOG } from '@/utils/badge-rules'
import { REALMS, STARTER_STONE, awardForPriority } from '@/utils/game-rules'
import type {
  BadgeSummary,
  GameCurrency,
  GameLedgerEntry,
  GameProfile,
  GameReason,
  GameRedemption,
  GameRefType,
  GameReward,
  GameRewardIcon,
} from '@/types/game'

const DAY = 86400
const nowSec = (): number => Math.floor(Date.now() / 1000)

let ledgerSeq = 0
let rewardSeq = 0
let redemptionSeq = 0

let ledger: GameLedgerEntry[] = []

const PRESET_REWARDS: Array<{ title: string; cost: number; icon: GameRewardIcon }> = [
  { title: '休息十五分钟', cost: 30, icon: 'coffee' },
  { title: '看一集喜欢的剧', cost: 80, icon: 'video' },
  { title: '一顿喜欢的食物', cost: 150, icon: 'food' },
  { title: '半天自由时间', cost: 400, icon: 'sunrise' },
]

let rewards: GameReward[] = PRESET_REWARDS.map((r, i) => ({
  id: ++rewardSeq,
  title: r.title,
  cost: r.cost,
  icon: r.icon,
  preset: true,
  sortOrder: i,
  archived: false,
}))

let redemptions: GameRedemption[] = []

/** 已完成记账的幂等键集合，与后端 idem_key 同形 */
const credited = new Set<string>()
let starterSettled = false
/** 最近一次重置时刻：连续完成不能跨过这个点继续累计旧任务的记录 */
let resetAt = 0

function appendLedger(entry: Omit<GameLedgerEntry, 'id'>): void {
  ledger.push({ ...entry, id: ++ledgerSeq })
}

/** 一次发放灵石 + 修为（任一为 0 则跳过），统一处理同一组账面字段 */
function award(
  at: number,
  stone: number,
  cultivation: number,
  reason: GameReason,
  refType: GameRefType,
  refId: number,
  priority = 0,
): void {
  const base = { at, kind: 'earn' as const, reason, refType, refId, priority, meta: '' }
  if (stone !== 0) appendLedger({ ...base, currency: 'stone', amount: stone })
  if (cultivation !== 0) appendLedger({ ...base, currency: 'cultivation', amount: cultivation })
}

/** 把 TODO 里已完成但还没记账的任务补上；按任务 ID 终身幂等 */
function syncFromTodos(): void {
  if (!starterSettled) {
    starterSettled = true
    award(nowSec(), STARTER_STONE, 0, 'starter', 'system', 0)
  }

  for (const task of previewTodoService.list()) {
    if (task.status !== 'done' || task.doneAt <= 0) continue
    const key = `done:${task.id}`
    if (credited.has(key)) continue
    credited.add(key)

    const onTime = task.dueAt > 0 && task.doneAt <= task.dueAt
    const amount = awardForPriority(task.priority, onTime)
    award(task.doneAt, amount.stone, amount.cultivation, 'task_done', 'todo', task.id, task.priority)
  }
}

function balanceOf(currency: GameCurrency): number {
  return ledger.reduce((sum, e) => (e.currency === currency ? sum + e.amount : sum), 0)
}

/** 连续完成：取 TODO 统计，若最近中断日落在今天/昨天则当前连续归零，最佳保留 */
function streakOf(): { current: number; best: number } {
  const stats = previewTodoService.stats()
  let current = stats.currentStreak
  let best = stats.bestStreak

  // 重置后旧任务的连续天数不再算数，两条曲线都从重置那天重新开始。
  if (resetAt > 0) {
    const days = Math.floor((dayStartOf(nowSec()) - dayStartOf(resetAt)) / 86400) + 1
    current = Math.min(current, days)
    best = Math.min(best, days)
  }

  let lastBreak = 0
  for (const task of previewTodoService.list()) {
    for (const ts of [task.droppedAt, task.frozenAt, task.failedAt]) {
      if (ts > 0) lastBreak = Math.max(lastBreak, dayStartOf(ts))
    }
  }
  if (current > 0 && lastBreak >= dayStartOf(nowSec()) - DAY) current = 0
  return { current, best }
}

/** 预览模式的徽章获得记录：与后端同样只增不减，重置修行进度不会清除。 */
const earnedBadges = new Map<string, number>()

/** 预览判定用的原始指标，字段名与 badge-rules 的 metric 一致。 */
function badgeMetrics(): Record<string, number> {
  const tasks = previewTodoService.list()
  const done = tasks.filter((t) => t.status === 'done' && t.doneAt > 0)
  const checkinDetails = previewCheckinService.list(true)
  const records = checkinDetails.flatMap((g) => g.records)

  const byDay = new Map<string, number>()
  let backfills = 0
  let bestCheckinStreak = 0
  for (const r of records) {
    byDay.set(r.day, (byDay.get(r.day) ?? 0) + 1)
    if (r.backfill) backfills += 1
    bestCheckinStreak = Math.max(bestCheckinStreak, r.streak)
  }
  const completedGoals = checkinDetails.filter((g) => {
    if (g.goal.durationDays <= 0) return false
    const days = new Set(
      g.records
        .filter((r) => r.day >= g.goal.startDay && r.day <= g.goal.endDay)
        .map((r) => r.day),
    )
    return days.size >= g.goal.durationDays
  }).length

  const focusStones = ledger
    .filter((e) => e.reason === 'focus' && e.currency === 'stone')
    .reduce((sum, e) => sum + e.amount, 0)

  return {
    todos_done: done.length,
    important_done: done.filter((t) => t.priority === 3).length,
    on_time_done: done.filter((t) => t.dueAt > 0 && t.doneAt <= t.dueAt).length,
    focus_seconds: focusStones * 86400,
    completion_streak: streakOf().best,
    checkins_total: records.length,
    checkin_streak: bestCheckinStreak,
    checkin_backfills: backfills,
    checkin_same_day: Math.max(0, ...byDay.values()),
    checkin_completed_goal: completedGoals,
    checkin_renewals: checkinDetails.reduce((sum, g) => sum + (g.goal.renewCount ?? 0), 0),
    ...getPreviewHealthBadgeMetrics(),
  }
}

/** 预览模式按当前数据增量补发徽章，已获记录不因撤销或重置回退。 */
function badgesSummary(): BadgeSummary {
  const metrics = badgeMetrics()
  const badges = BADGE_CATALOG.map((def) => {
    const step = def.step > 0 ? def.step : 1
    const raw = metrics[def.metric] ?? 0
    const progress = Math.max(0, Math.min(def.target, Math.floor(raw / step)))
    let earnedAt = earnedBadges.get(def.id) ?? 0
    if (!earnedAt && progress >= def.target) {
      earnedAt = nowSec()
      earnedBadges.set(def.id, earnedAt)
    }
    return { ...def, earned: earnedAt > 0, earnedAt, progress }
  })
  return {
    earned: badges.filter((b) => b.earned).length,
    total: badges.length,
    badges,
  }
}

export const previewGameService = {
  profile(): GameProfile {
    syncFromTodos()
    const stone = balanceOf('stone')
    const cultivation = balanceOf('cultivation')

    let index = 0
    REALMS.forEach((realm, i) => {
      if (cultivation >= realm.at) index = i
    })
    const current = REALMS[index]
    const next = REALMS[index + 1]
    const span = next ? next.at - current.at : 0
    const progress = next ? (span > 0 ? (cultivation - current.at) / span : 0) : 1
    const streak = streakOf()

    return {
      stone,
      cultivation,
      realm: current.name,
      realmIndex: index,
      realmProgress: Math.max(0, Math.min(1, progress)),
      nextRealmAt: next ? next.at : 0,
      currentStreak: streak.current,
      bestStreak: streak.best,
    }
  },

  ledgerList(limit = 100): GameLedgerEntry[] {
    syncFromTodos()
    const sorted = ledger.toSorted((a, b) => b.at - a.at || b.id - a.id)
    return sorted.slice(0, limit > 0 ? limit : 100)
  },

  rewards(includeArchived = false): GameReward[] {
    return rewards
      .filter((r) => includeArchived || !r.archived)
      .sort((a, b) => a.sortOrder - b.sortOrder || a.id - b.id)
      .map((r) => ({ ...r }))
  },

  addReward(title: string, cost: number, icon: string): void {
    const name = title.trim()
    if (!name) throw new Error('奖励名称不能为空')
    if (cost <= 0) throw new Error('奖励所需灵石必须大于 0')
    const maxOrder = rewards.reduce((max, r) => Math.max(max, r.sortOrder), -1)
    rewards.push({
      id: ++rewardSeq,
      title: name,
      cost,
      icon: icon as GameRewardIcon,
      preset: false,
      sortOrder: maxOrder + 1,
      archived: false,
    })
  },

  updateReward(id: number, title: string, cost: number, icon: string, archived: boolean): void {
    const reward = rewards.find((r) => r.id === id)
    if (!reward) throw new Error(`奖励 ${id} 不存在`)
    const name = title.trim()
    if (!name) throw new Error('奖励名称不能为空')
    if (cost <= 0) throw new Error('奖励所需灵石必须大于 0')
    reward.title = name
    reward.cost = cost
    reward.icon = icon as GameRewardIcon
    reward.archived = archived
  },

  redeem(rewardId: number): GameRedemption {
    syncFromTodos()
    const reward = rewards.find((r) => r.id === rewardId)
    if (!reward) throw new Error(`奖励 ${rewardId} 不存在`)
    if (reward.archived) throw new Error(`奖励 ${rewardId} 已归档，不能兑换`)

    const stone = balanceOf('stone')
    if (stone < reward.cost) {
      throw new Error(`灵石不足：需要 ${reward.cost}，当前 ${stone}`)
    }

    const now = nowSec()
    const redemption: GameRedemption = {
      id: ++redemptionSeq,
      rewardId,
      title: reward.title,
      cost: reward.cost,
      status: 'pending',
      createdAt: now,
      fulfilledAt: 0,
    }
    redemptions.push(redemption)
    appendLedger({
      at: now,
      kind: 'spend',
      currency: 'stone',
      amount: -reward.cost,
      reason: 'redeem',
      refType: 'redemption',
      refId: redemption.id,
      priority: 0,
      meta: '',
    })
    return { ...redemption }
  },

  /** 与后端 GameBadges 同口径：目录、进度、获得状态与获得时刻。 */
  badges(): BadgeSummary {
    return badgesSummary()
  },

  redemptions(): GameRedemption[] {
    return redemptions
      .toSorted((a, b) => b.createdAt - a.createdAt || b.id - a.id)
      .map((r) => ({ ...r }))
  },

  fulfill(id: number): void {
    const redemption = redemptions.find((r) => r.id === id)
    if (!redemption || redemption.status !== 'pending') return
    redemption.status = 'fulfilled'
    redemption.fulfilledAt = nowSec()
  },

  /** 与后端 GameReset 同口径：只清修行进度，奖励商店与 TODO 任务保留。 */
  reset(): void {
    ledger = []
    redemptions = []
    credited.clear()
    starterSettled = false
    resetAt = nowSec()
    // 重置前已完成的任务不因懒结算立刻重新发奖，只有新的完成才产生新流水。
    for (const task of previewTodoService.list()) {
      if (task.status !== 'done' || task.doneAt <= 0) continue
      credited.add(`done:${task.id}`)
    }
  },
}

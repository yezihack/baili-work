/**
 * 浏览器预览（npm run dev，非 Wails 运行时）下的修行样例数据与服务。
 *
 * 与 Go 侧 internal/game 同口径：
 *   - 起步 50 灵石、修为 0；
 *   - 完成奖励按优先级 10/25/60 灵石、5/15/40 修为，准时灵石 ×1.2；
 *   - 按 (任务ID, 完成自然日) 幂等，重复完成不重发；
 *   - 兑换在同一时刻扣款并生成待兑现记录，灵石不允许为负；
 *   - 负向状态只中断连续完成，不产生流水。
 *
 * 预览没有后端事件，完成记账采用「懒结算」：每次读取档案或流水时扫描
 * preview-todo 的已完成任务，把尚未记账的补上。这样在浏览器里勾选任务后，
 * 修行页的灵石与流水也会跟着变，无需改动 TODO 的事件机制。
 */
import { previewTodoService } from '@/api/preview-todo'
import { dayKeyOf, dayStartOf } from '@/utils/game-time'
import type {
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

/** 与 internal/game/model.go 的数值常量保持一致 */
const STARTER_STONE = 50
const ON_TIME_PERMILL = 1200

/** 境界阶梯，按修为阈值升序 */
const REALMS = [
  { name: '练气', at: 0 },
  { name: '筑基', at: 100 },
  { name: '结丹', at: 300 },
  { name: '元婴', at: 700 },
  { name: '化神', at: 1500 },
]

/** 完成奖励档位：下标即优先级 */
const DONE_AWARDS: Record<number, { stone: number; cultivation: number }> = {
  1: { stone: 10, cultivation: 5 },
  2: { stone: 25, cultivation: 15 },
  3: { stone: 60, cultivation: 40 },
}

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

/** 把 TODO 里已完成但还没记账的任务补上；按 (任务ID, 完成自然日) 幂等 */
function syncFromTodos(): void {
  if (!starterSettled) {
    starterSettled = true
    award(nowSec(), STARTER_STONE, 0, 'starter', 'system', 0)
  }

  for (const task of previewTodoService.list()) {
    if (task.status !== 'done' || task.doneAt <= 0) continue
    const key = `done:${task.id}:${dayKeyOf(task.doneAt)}`
    if (credited.has(key)) continue
    credited.add(key)

    const awardDef = DONE_AWARDS[task.priority] ?? DONE_AWARDS[1]
    let stone = awardDef.stone
    if (task.dueAt > 0 && task.doneAt <= task.dueAt) {
      stone = Math.floor((stone * ON_TIME_PERMILL) / 1000)
    }
    award(task.doneAt, stone, awardDef.cultivation, 'task_done', 'todo', task.id, task.priority)
  }
}

function balanceOf(currency: GameCurrency): number {
  return ledger.reduce((sum, e) => (e.currency === currency ? sum + e.amount : sum), 0)
}

/** 连续完成：取 TODO 统计，若最近中断日落在今天/昨天则当前连续归零，最佳保留 */
function streakOf(): { current: number; best: number } {
  const stats = previewTodoService.stats()
  let current = stats.currentStreak
  const best = stats.bestStreak

  let lastBreak = 0
  for (const task of previewTodoService.list()) {
    for (const ts of [task.droppedAt, task.frozenAt, task.failedAt]) {
      if (ts > 0) lastBreak = Math.max(lastBreak, dayStartOf(ts))
    }
  }
  if (current > 0 && lastBreak >= dayStartOf(nowSec()) - DAY) current = 0
  return { current, best }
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
    const sorted = [...ledger].sort((a, b) => b.at - a.at || b.id - a.id)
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

  redemptions(): GameRedemption[] {
    return [...redemptions]
      .sort((a, b) => b.createdAt - a.createdAt || b.id - a.id)
      .map((r) => ({ ...r }))
  },

  fulfill(id: number): void {
    const redemption = redemptions.find((r) => r.id === id)
    if (!redemption || redemption.status !== 'pending') return
    redemption.status = 'fulfilled'
    redemption.fulfilledAt = nowSec()
  },
}

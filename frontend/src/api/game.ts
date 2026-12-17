/**
 * 修行数据层：统一封装「Wails 运行时走后端 / 浏览器预览走本地 mock」两条路径。
 *
 * 写操作完成后由后端广播 game:updated，修行页据此重拉档案、奖励与流水。
 * 任务的完成/专注同样会改变灵石与修为，因此这里同时订阅 todo:updated；
 * 预览模式没有 Wails 事件，用内存监听器模拟同样的行为。
 */
import {
  GameBadges,
  GameLedger,
  GameProfile as GoGameProfile,
  GameRedeem,
  GameRedemptionFulfill,
  GameRedemptionList,
  GameReset,
  GameRewardAdd,
  GameRewardList,
  GameRewardUpdate,
} from '../../wailsjs/go/app/App'
import { EventsOn } from '../../wailsjs/runtime/runtime'
import { isWailsRuntime } from '@/api/backend'
import { subscribeCheckinEvents } from '@/api/checkin'
import { subscribeHealthEvents } from '@/api/health'
import { previewGameService } from '@/api/preview-game'
import { subscribeTodoEvents } from '@/api/todo'
import type { BadgeSummary, GameLedgerEntry, GameProfile, GameRedemption, GameReward } from '@/types/game'

export interface GameEventHandlers {
  onUpdated?: () => void
  /** 新徽章获得时额外触发，便于弹提示；默认刷新由 onUpdated 覆盖 */
  onBadgeUpdated?: () => void
}

const previewHandlers = new Set<GameEventHandlers>()

/** 预览模式没有 Wails 事件，写操作后手动广播一次 */
function emitLocalIfPreview(): void {
  if (isWailsRuntime()) return
  previewHandlers.forEach((h) => {
    h.onUpdated?.()
    h.onBadgeUpdated?.()
  })
}

/**
 * 订阅修行相关事件；返回解绑函数（组件卸载时调用）。
 * 同时监听 todo:updated —— 勾选任务会发放灵石与修为，修行页必须跟着刷新。
 */
export function subscribeGameEvents(handlers: GameEventHandlers): () => void {
  if (isWailsRuntime()) {
    const offGame = EventsOn('game:updated', () => handlers.onUpdated?.())
    const offTodo = EventsOn('todo:updated', () => handlers.onUpdated?.())
    const offCheckin = EventsOn('checkin:updated', () => handlers.onUpdated?.())
    const offBadge = EventsOn('badge:updated', () => {
      handlers.onUpdated?.()
      handlers.onBadgeUpdated?.()
    })
    return () => {
      offGame()
      offTodo()
      offCheckin()
      offBadge()
    }
  }
  previewHandlers.add(handlers)
  const notify = () => {
    handlers.onUpdated?.()
    handlers.onBadgeUpdated?.()
  }
  const offTodo = subscribeTodoEvents({ onUpdated: notify })
  const offCheckin = subscribeCheckinEvents(notify)
  const offHealth = subscribeHealthEvents({ onLockEnd: notify })
  return () => {
    previewHandlers.delete(handlers)
    offTodo()
    offCheckin()
    offHealth()
  }
}

/** 订阅新解锁徽章 ID 列表事件（由后端 badge:updated 广播），供全局弹出祝贺通知。 */
export function subscribeBadgeEarned(handler: (ids: string[]) => void): () => void {
  if (!isWailsRuntime()) return () => {}
  return EventsOn('badge:updated', (payload: unknown) => {
    if (!Array.isArray(payload)) return
    const ids = payload.filter((v): v is string => typeof v === 'string' && v.trim().length > 0)
    if (ids.length > 0) handler(ids)
  })
}

/** 读取修行档案（灵石 / 修为 / 境界 / 连续完成） */
export async function loadGameProfile(): Promise<GameProfile> {
  if (isWailsRuntime()) {
    return (await GoGameProfile()) as unknown as GameProfile
  }
  return previewGameService.profile()
}

/** 读取徽章墙：目录、当前进度、获得状态与获得时刻 */
export async function loadBadges(): Promise<BadgeSummary> {
  if (isWailsRuntime()) {
    return (await GameBadges()) as unknown as BadgeSummary
  }
  return previewGameService.badges()
}

/** 读取最近流水；limit<=0 时由后端取默认条数 */
export async function loadGameLedger(limit = 100): Promise<GameLedgerEntry[]> {
  if (isWailsRuntime()) {
    return (await GameLedger(limit)) as unknown as GameLedgerEntry[]
  }
  return previewGameService.ledgerList(limit)
}

/** 读取奖励列表；includeArchived 为 true 时包含已归档项 */
export async function loadRewards(includeArchived = false): Promise<GameReward[]> {
  if (isWailsRuntime()) {
    return (await GameRewardList(includeArchived)) as unknown as GameReward[]
  }
  return previewGameService.rewards(includeArchived)
}

/** 新增自定义奖励 */
export async function addReward(title: string, cost: number, icon: string): Promise<void> {
  if (isWailsRuntime()) {
    await GameRewardAdd(title, cost, icon)
    return
  }
  previewGameService.addReward(title, cost, icon)
  emitLocalIfPreview()
}

/** 修改奖励（名称 / 代价 / 图标），archived 为 true 时归档 */
export async function updateReward(
  id: number,
  title: string,
  cost: number,
  icon: string,
  archived: boolean,
): Promise<void> {
  if (isWailsRuntime()) {
    await GameRewardUpdate(id, title, cost, icon, archived)
    return
  }
  previewGameService.updateReward(id, title, cost, icon, archived)
  emitLocalIfPreview()
}

/** 用灵石兑换奖励，生成待兑现记录并同步扣款 */
export async function redeemReward(rewardId: number): Promise<GameRedemption> {
  if (isWailsRuntime()) {
    return (await GameRedeem(rewardId)) as unknown as GameRedemption
  }
  const redemption = previewGameService.redeem(rewardId)
  emitLocalIfPreview()
  return redemption
}

/** 读取全部兑换记录 */
export async function loadRedemptions(): Promise<GameRedemption[]> {
  if (isWailsRuntime()) {
    return (await GameRedemptionList()) as unknown as GameRedemption[]
  }
  return previewGameService.redemptions()
}

/** 标记兑换已兑现；重复调用由后端保证幂等 */
export async function fulfillRedemption(id: number): Promise<void> {
  if (isWailsRuntime()) {
    await GameRedemptionFulfill(id)
    return
  }
  previewGameService.fulfill(id)
  emitLocalIfPreview()
}

/** 重置修行进度：清空灵石/修为流水与兑换记录，重新发放起步灵石；奖励与任务保留 */
export async function resetGame(): Promise<void> {
  if (isWailsRuntime()) {
    await GameReset()
    return
  }
  previewGameService.reset()
  emitLocalIfPreview()
}

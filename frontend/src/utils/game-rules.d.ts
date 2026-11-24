export interface DoneAwardRule {
  /** TODO 优先级 1/2/3 */
  priority: number
  /** 档位名：次要 / 一般 / 重要（任务侧术语） */
  label: string
  /** 基础灵石 */
  stone: number
  /** 基础修为 */
  cultivation: number
}

export interface RewardAmount {
  stone: number
  cultivation: number
}

export const STARTER_STONE: number
export const ON_TIME_PERMILL: number
export const FOCUS_BLOCK_SEC: number
export const FOCUS_STONE: number
export const FOCUS_CULTIVATION: number
export const REALMS: Array<{ name: string; at: number }>
export const DONE_AWARDS: DoneAwardRule[]

export function awardRuleOf(priority: number): DoneAwardRule
export function awardForPriority(priority: number, onTime?: boolean): RewardAmount
export function doneRewardText(priority: number): string
export const CHECKIN_BASE_STONE: number
export const CHECKIN_BASE_CULTIVATION: number
export const CHECKIN_STAGES: Array<{
  key: string
  label: string
  stone: number
  cultivation: number
}>
export function checkinAwardForStages(stages?: string[]): RewardAmount
export function checkinRewardText(stages?: string[]): string

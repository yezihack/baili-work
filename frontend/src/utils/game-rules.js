/**
 * 修行数值规则的前端真相源。
 *
 * 必须与 internal/game/model.go 的常量保持一致：完成奖励按优先级分档，
 * 灵石可消费、修为只增；准时完成只在灵石上加 20%，修为不加成。
 * 用 .js + .d.ts 而不是 .ts，是为了让 node:test 能直接引用同一份规则做断言。
 */

/** 起步灵石（修为 0） */
export const STARTER_STONE = 50

/** 准时加成，千分比：1200 = 灵石 ×1.2 */
export const ON_TIME_PERMILL = 1200

/** 一个有效专注块 = 跨会话累计 24 小时，每块 1 灵石 + 1 修为（基准 0.5 修为进位） */
export const FOCUS_BLOCK_SEC = 24 * 60 * 60
export const FOCUS_STONE = 1
export const FOCUS_CULTIVATION = 1

/** 境界阶梯：按修为阈值升序，与后端 Realms 一致；难度按 ×4 → ×8 → ×16 累乘 */
export const REALMS = [
  { name: '练气', at: 0 },
  { name: '筑基', at: 100 },
  { name: '结丹', at: 400 },
  { name: '元婴', at: 3200 },
  { name: '化神', at: 51200 },
]

/**
 * 完成奖励档位。下标不是优先级，priority 字段才是（与 TODO 优先级 1/2/3 对齐）。
 * 档位名与任务侧一致：次要 / 一般 / 重要，此处只作说明，不代表用户境界。
 */
export const DONE_AWARDS = [
  { priority: 1, label: '次要', stone: 10, cultivation: 5 },
  { priority: 2, label: '一般', stone: 25, cultivation: 15 },
  { priority: 3, label: '重要', stone: 60, cultivation: 40 },
]

/** 越界优先级一律按最低档处理，与后端 DoneAwards[1] 兜底一致 */
export function awardRuleOf(priority) {
  return DONE_AWARDS.find((item) => item.priority === priority) ?? DONE_AWARDS[0]
}

/** 计算一次完成的发放量；onTime 只影响灵石 */
export function awardForPriority(priority, onTime = false) {
  const rule = awardRuleOf(priority)
  return {
    stone: onTime ? Math.floor((rule.stone * ON_TIME_PERMILL) / 1000) : rule.stone,
    cultivation: rule.cultivation,
  }
}

/** 任务行 / 规则卡共用的一行文案：「10 灵石 + 5 修为」 */
export function doneRewardText(priority) {
  const rule = awardRuleOf(priority)
  return `${rule.stone} 灵石 + ${rule.cultivation} 修为`
}

/** 打卡连续递增：每多连续一天 +20%，最多 5 档（第 6 天起 2 倍），与后端一致 */
export const CHECKIN_STEP_PERMILL = 200
export const CHECKIN_MAX_STEPS = 5

/** 计算一次打卡的发放量；streak 为打卡当天的连续天数 */
export function checkinAwardFor(priority, streak) {
  const rule = awardRuleOf(priority)
  let steps = Math.max(0, Math.floor(streak || 0) - 1)
  if (steps > CHECKIN_MAX_STEPS) steps = CHECKIN_MAX_STEPS
  const permill = 1000 + steps * CHECKIN_STEP_PERMILL
  return {
    stone: Math.floor((rule.stone * permill) / 1000),
    cultivation: Math.floor((rule.cultivation * permill) / 1000),
  }
}

/** 打卡卡片的奖励文案 */
export function checkinRewardText(priority, streak) {
  const award = checkinAwardFor(priority, streak)
  return `${award.stone} 灵石 + ${award.cultivation} 修为`
}

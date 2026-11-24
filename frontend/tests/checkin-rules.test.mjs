import test from 'node:test'
import assert from 'node:assert/strict'

import { checkinAwardForStages, checkinRewardText } from '../src/utils/game-rules.js'

test('独立打卡基础发放固定为 2 灵石 + 1 修为', () => {
  assert.deepEqual(checkinAwardForStages([]), { stone: 2, cultivation: 1 })
  assert.deepEqual(checkinAwardForStages(['base']), { stone: 2, cultivation: 1 })
})

test('阶段发放按档位叠加，完成档最高', () => {
  assert.deepEqual(checkinAwardForStages(['base', 'streak3']), { stone: 6, cultivation: 3 })
  assert.deepEqual(checkinAwardForStages(['base', 'milestone']), { stone: 10, cultivation: 5 })
  assert.deepEqual(checkinAwardForStages(['base', 'completion']), { stone: 12, cultivation: 6 })
  assert.deepEqual(
    checkinAwardForStages(['base', 'streak3', 'milestone', 'completion']),
    { stone: 24, cultivation: 12 },
  )
})

test('阶段文案沿用灵石与修为术语', () => {
  assert.equal(checkinRewardText([]), '2 灵石 + 1 修为')
  assert.equal(checkinRewardText(['base', 'milestone']), '10 灵石 + 5 修为')
})

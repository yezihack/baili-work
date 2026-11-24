import test from 'node:test'
import assert from 'node:assert/strict'

import { checkinAwardFor, checkinRewardText } from '../src/utils/game-rules.js'

test('独立打卡奖励按连续天数递增并封顶 2 倍', () => {
  assert.deepEqual(checkinAwardFor(1), { stone: 10, cultivation: 5 })
  assert.deepEqual(checkinAwardFor(2), { stone: 12, cultivation: 6 })
  assert.deepEqual(checkinAwardFor(6), { stone: 20, cultivation: 10 })
  assert.deepEqual(checkinAwardFor(99), { stone: 20, cultivation: 10 })
})

test('打卡奖励文案沿用灵石与修为术语', () => {
  assert.equal(checkinRewardText(1), '10 灵石 + 5 修为')
})

import test from 'node:test'
import assert from 'node:assert/strict'

import { checkinAwardFor, checkinRewardText } from '../src/utils/game-rules.js'

test('checkin award rises by 20% per consecutive day and caps at 2x', () => {
  assert.deepEqual(checkinAwardFor(1, 1), { stone: 10, cultivation: 5 })
  assert.deepEqual(checkinAwardFor(1, 2), { stone: 12, cultivation: 6 })
  assert.deepEqual(checkinAwardFor(1, 3), { stone: 14, cultivation: 7 })
  assert.deepEqual(checkinAwardFor(1, 6), { stone: 20, cultivation: 10 })
  assert.deepEqual(checkinAwardFor(1, 99), { stone: 20, cultivation: 10 })
  assert.deepEqual(checkinAwardFor(3, 2), { stone: 72, cultivation: 48 })
})

test('checkin reward text uses split currencies', () => {
  assert.equal(checkinRewardText(2, 1), '25 灵石 + 15 修为')
})

import assert from 'node:assert/strict'
import test from 'node:test'

import {
  DONE_AWARDS,
  REALMS,
  awardForPriority,
  awardRuleOf,
  doneRewardText,
} from '../src/utils/game-rules.js'

test('different priorities grant different stone and cultivation amounts', () => {
  assert.deepEqual(DONE_AWARDS.map((rule) => rule.label), ['次要', '一般', '重要'])
  assert.deepEqual(DONE_AWARDS.map((rule) => rule.stone), [10, 25, 60])
  assert.deepEqual(DONE_AWARDS.map((rule) => rule.cultivation), [5, 15, 40])
  assert.deepEqual(awardForPriority(1), { stone: 10, cultivation: 5 })
  assert.deepEqual(awardForPriority(2), { stone: 25, cultivation: 15 })
  assert.deepEqual(awardForPriority(3), { stone: 60, cultivation: 40 })
})

test('on-time bonus applies to stone only', () => {
  assert.deepEqual(awardForPriority(2, true), { stone: 30, cultivation: 15 })
  assert.deepEqual(awardForPriority(3, true), { stone: 72, cultivation: 40 })
})

test('unknown priority falls back to the lowest tier', () => {
  assert.equal(awardRuleOf(0).priority, 1)
  assert.equal(awardRuleOf(9).priority, 1)
  assert.equal(doneRewardText(0), '10 灵石 + 5 修为')
})

test('realm thresholds grow by multiplying 4, then 8, then 16', () => {
  assert.deepEqual(REALMS.map((r) => r.name), ['练气', '筑基', '结丹', '元婴', '化神'])
  assert.deepEqual(REALMS.map((r) => r.at), [0, 100, 400, 3200, 51200])
})

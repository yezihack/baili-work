import assert from 'node:assert/strict'
import test from 'node:test'

import { pickNextIndexForMode } from '../src/utils/musicAdvance.js'

test('sequence advances to the next track and stops at the end of the queue', () => {
  assert.equal(pickNextIndexForMode('sequence', 0, 6), 1)
  assert.equal(pickNextIndexForMode('sequence', 4, 6), 5)
  assert.equal(pickNextIndexForMode('sequence', 5, 6), -1)
})

test('repeat-all wraps from the last track back to the first', () => {
  assert.equal(pickNextIndexForMode('repeat-all', 0, 6), 1)
  assert.equal(pickNextIndexForMode('repeat-all', 5, 6), 0)
  // currentIndex 为 -1（当前曲目不在会话列表）时从第一首开始。
  assert.equal(pickNextIndexForMode('repeat-all', -1, 6), 0)
})

test('repeat-one still moves forward on manual next', () => {
  assert.equal(pickNextIndexForMode('repeat-one', 1, 3), 2)
  assert.equal(pickNextIndexForMode('repeat-one', 2, 3), -1)
})

test('shuffle never picks the current track when more than one is available', () => {
  // random()=0.5 -> 1 命中当前曲目，重试后仍为 1，最终强制 +1 落到 2。
  assert.equal(pickNextIndexForMode('shuffle', 1, 3, () => 0.5), 2)
  // 只有一个候选时回到自身。
  assert.equal(pickNextIndexForMode('shuffle', 0, 1, () => 0), 0)
})

test('an empty queue always reports no next track', () => {
  for (const mode of ['sequence', 'repeat-all', 'shuffle', 'repeat-one']) {
    assert.equal(pickNextIndexForMode(mode, -1, 0), -1)
  }
})

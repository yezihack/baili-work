import assert from 'node:assert/strict'
import test from 'node:test'

import { insertAfterCurrent } from '../src/utils/musicQueue.js'

const track = (id) => ({ id, title: `曲 ${id}` })
const ids = (list) => list.map((t) => t.id)

test('inserts the clicked track right after the current one', () => {
  const list = [track('a'), track('b'), track('c')]
  const result = insertAfterCurrent(list, track('x'), 'b')

  assert.deepEqual(ids(result), ['a', 'b', 'x', 'c'])
})

test('appends to the end when the current track is not in the queue', () => {
  const list = [track('a'), track('b')]
  const result = insertAfterCurrent(list, track('x'), 'not-in-queue')

  assert.deepEqual(ids(result), ['a', 'b', 'x'])
})

test('an empty queue becomes a single track', () => {
  const result = insertAfterCurrent([], track('x'), null)

  assert.deepEqual(ids(result), ['x'])
})

test('a track already in the queue is not inserted twice', () => {
  const list = [track('a'), track('b'), track('c')]
  const result = insertAfterCurrent(list, track('b'), 'a')

  assert.equal(result, list, 'returns the original array when no insert is needed')
  assert.deepEqual(ids(result), ['a', 'b', 'c'])
})

test('appends when no current track id is provided', () => {
  const list = [track('a')]
  const result = insertAfterCurrent(list, track('x'), undefined)

  assert.deepEqual(ids(result), ['a', 'x'])
})

test('does not mutate the input array', () => {
  const list = [track('a'), track('b')]
  insertAfterCurrent(list, track('x'), 'a')

  assert.deepEqual(ids(list), ['a', 'b'])
})

test('ignores an invalid track', () => {
  const list = [track('a')]

  assert.equal(insertAfterCurrent(list, null, 'a'), list)
  assert.equal(insertAfterCurrent(list, { title: 'no id' }, 'a'), list)
})

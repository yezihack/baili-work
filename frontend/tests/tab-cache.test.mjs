import assert from 'node:assert/strict'
import test from 'node:test'

import { clampSidebarWidth, pruneTabCache, touchTabCache } from '../src/utils/tab-cache.js'

test('touchTabCache enforces LRU eviction at max=6 and refreshes active recency', () => {
  let cache = []
  for (const k of ['a', 'b', 'c', 'd', 'e', 'f']) {
    cache = touchTabCache(cache, k, 6)
  }
  assert.deepEqual(cache, ['a', 'b', 'c', 'd', 'e', 'f'])

  // Accessing 'a' moves it to most-recent; adding 'g' evicts 'b' instead of 'a'.
  cache = touchTabCache(cache, 'a', 6)
  cache = touchTabCache(cache, 'g', 6)
  assert.deepEqual(cache, ['c', 'd', 'e', 'f', 'a', 'g'])
})

test('pruneTabCache drops closed tabs and retains active tab', () => {
  const next = pruneTabCache(['home', 'todo', 'notes', 'gpu'], ['home', 'notes'], 'notes', 6)
  assert.deepEqual(next, ['home', 'notes'])
})

test('clampSidebarWidth bounds drag width cleanly', () => {
  assert.equal(clampSidebarWidth(120), 180)
  assert.equal(clampSidebarWidth(240.4), 240)
  assert.equal(clampSidebarWidth(500), 320)
  assert.equal(clampSidebarWidth(Number.NaN), 224)
})

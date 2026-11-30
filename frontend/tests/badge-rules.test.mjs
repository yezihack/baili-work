import assert from 'node:assert/strict'
import test from 'node:test'

import {
  BADGE_CATALOG,
  BADGE_CATEGORY_CHECKIN,
  BADGE_CATEGORY_TODO,
  BADGE_GROUPS,
  BADGE_TOTAL,
} from '../src/utils/badge-rules.js'

test('catalog has sixteen unique badges split between tasks and checkins', () => {
  assert.equal(BADGE_TOTAL, 16)
  assert.equal(BADGE_CATALOG.length, 16)
  assert.equal(new Set(BADGE_CATALOG.map((b) => b.id)).size, 16)
  assert.equal(BADGE_CATALOG.filter((b) => b.category === BADGE_CATEGORY_TODO).length, 6)
  assert.equal(BADGE_CATALOG.filter((b) => b.category === BADGE_CATEGORY_CHECKIN).length, 10)
  assert.deepEqual(BADGE_GROUPS.map((g) => g.key), [BADGE_CATEGORY_TODO, BADGE_CATEGORY_CHECKIN])
})

test('thresholds and names mirror the Go catalog', () => {
  const byID = Object.fromEntries(BADGE_CATALOG.map((b) => [b.id, b]))
  assert.equal(byID['todo-first-done'].name, '初露锋芒')
  assert.equal(byID['todo-first-done'].target, 1)
  assert.equal(byID['todo-fifty-done'].target, 50)
  assert.equal(byID['todo-important-ten'].target, 10)
  assert.equal(byID['todo-on-time-ten'].target, 10)
  assert.equal(byID['todo-focus-day'].target, 24)
  assert.equal(byID['todo-focus-day'].step, 3600)
  assert.equal(byID['todo-streak-seven'].target, 7)
  assert.equal(byID['checkin-first'].target, 1)
  assert.equal(byID['checkin-streak-seven'].target, 7)
  assert.equal(byID['checkin-streak-thirty'].target, 30)
  assert.equal(byID['checkin-backfill-ten'].target, 10)
  assert.equal(byID['checkin-three-goals'].target, 3)
  assert.equal(byID['checkin-goal-complete'].target, 1)
  assert.equal(byID['checkin-renew-one'].target, 1)
  assert.equal(byID['checkin-renew-three'].target, 3)
  assert.equal(byID['checkin-renew-five'].target, 5)
  assert.equal(byID['checkin-renew-ten'].target, 10)
  for (const id of ['checkin-renew-one', 'checkin-renew-three', 'checkin-renew-five', 'checkin-renew-ten']) {
    assert.equal(byID[id].metric, 'checkin_renewals')
    assert.equal(byID[id].step, 1)
  }
})

test('every badge has display metadata for the wall', () => {
  for (const badge of BADGE_CATALOG) {
    assert.ok(badge.name.length > 0, badge.id)
    assert.ok(badge.description.length > 0, badge.id)
    assert.ok(badge.icon.length > 0, badge.id)
    assert.ok(badge.unit.length > 0, badge.id)
    assert.ok(badge.target > 0, badge.id)
    assert.ok(badge.step > 0, badge.id)
  }
})

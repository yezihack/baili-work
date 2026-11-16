import assert from 'node:assert/strict'
import test from 'node:test'

import { normalizeTodoStats } from '../src/utils/todo-stats.js'

const legacyPayload = {
  total: 12,
  done: 5,
  unfinished: 7,
  dropped: 1,
  frozen: 0,
  failed: 0,
  running: 2,
  completedYesterday: 1,
  completedLast7Days: 3,
  createdLast7Days: 4,
  unfinishedByAge: [{ label: '1天内', count: 2 }],
  unfinishedWithin3d: 2,
  unfinishedWithin7d: 4,
  unfinishedWithin30d: 6,
  dailyCompleted: [{ date: '11-01', count: 1 }, { date: '11-02', count: 0 }],
}

test('fills fields introduced after the old Go binary was built', () => {
  const stats = normalizeTodoStats(legacyPayload)

  assert.equal(stats.total, 12)
  assert.equal(stats.done, 5)
  assert.deepEqual(stats.dailyCompleted, legacyPayload.dailyCompleted)
  assert.deepEqual(stats.dailyCreated, [])
  assert.deepEqual(stats.heatmap, [])
  assert.deepEqual(stats.byPriority, [])
  assert.deepEqual(stats.dueHealth, [])
  assert.equal(stats.heatStart, '')
  assert.equal(stats.heatEnd, '')
  assert.equal(stats.avgAgeDays, 0)
  assert.equal(stats.currentStreak, 0)
  assert.equal(stats.onTimeRate, 0)
})

test('drops malformed rows that would break chart options', () => {
  const stats = normalizeTodoStats({
    dailyCompleted: [{ date: '11-01', count: 1 }, null, { date: 3, count: 1 }],
    dailyCreated: [{ date: '11-01', count: 'x' }],
    byPriority: [{ priority: 1, total: 2, done: 1, todo: 1 }, { priority: 'x' }],
  })

  assert.deepEqual(stats.dailyCompleted, [{ date: '11-01', count: 1 }])
  assert.deepEqual(stats.dailyCreated, [])
  assert.deepEqual(stats.byPriority, [{ priority: 1, total: 2, done: 1, todo: 1 }])
})

test('accepts JSON strings but rejects non-object payloads', () => {
  assert.deepEqual(normalizeTodoStats(JSON.stringify(legacyPayload)).dailyCompleted, legacyPayload.dailyCompleted)
  assert.throws(() => normalizeTodoStats(null), /统计数据格式无效/)
  assert.throws(() => normalizeTodoStats([]), /统计数据格式无效/)
})

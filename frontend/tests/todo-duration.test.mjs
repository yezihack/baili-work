import test from 'node:test'
import assert from 'node:assert/strict'

import {
  focusElapsedSec,
  formatDuration,
  formatDurationCompact,
  naturalElapsedSec,
} from '../src/utils/todo-duration.js'

const NOW = 1_700_000_000_000
const NOW_SEC = Math.floor(NOW / 1000)

const base = (overrides = {}) => ({
  createdAt: NOW_SEC - 10 * 86400,
  doneAt: 0,
  failedAt: 0,
  droppedAt: 0,
  frozenAt: 0,
  status: 'todo',
  startedAt: 0,
  focusSec: 0,
  focusTotalSec: 0,
  ...overrides,
})

test('自然时长：在办算到现在，完成 / 失败 / 放弃 / 冻结算到各自时刻', () => {
  assert.equal(naturalElapsedSec(base(), NOW), 10 * 86400)
  assert.equal(naturalElapsedSec(base({ status: 'done', doneAt: NOW_SEC - 3 * 86400 }), NOW), 7 * 86400)
  assert.equal(naturalElapsedSec(base({ status: 'failed', failedAt: NOW_SEC - 2 * 86400 }), NOW), 8 * 86400)
  assert.equal(naturalElapsedSec(base({ status: 'dropped', droppedAt: NOW_SEC - 86400 }), NOW), 9 * 86400)
  assert.equal(naturalElapsedSec(base({ status: 'frozen', frozenAt: NOW_SEC - 86400 }), NOW), 9 * 86400)
})

test('自然时长：结束时刻缺失回退当前时刻，时钟回拨不产生负数', () => {
  assert.equal(naturalElapsedSec(base({ status: 'done', doneAt: 0 }), NOW), 10 * 86400)
  assert.equal(naturalElapsedSec(base({ createdAt: NOW_SEC + 500 }), NOW), 0)
})

test('专注累计：已结算 + 当前会话，到点后封顶', () => {
  // 已结算 1 小时，当前会话 20 分钟前开始、计划 30 分钟
  const running = base({ startedAt: NOW_SEC - 20 * 60, focusSec: 30 * 60, focusTotalSec: 3600 })
  assert.equal(focusElapsedSec(running, NOW), 3600 + 20 * 60)

  // 到点 10 分钟后仍只计计划时长，与后端结算一致
  const expired = base({ startedAt: NOW_SEC - 40 * 60, focusSec: 30 * 60, focusTotalSec: 3600 })
  assert.equal(focusElapsedSec(expired, NOW), 3600 + 30 * 60)
})

test('专注累计：非在办状态不叠加 startedAt', () => {
  const done = base({
    status: 'done',
    doneAt: NOW_SEC - 60,
    startedAt: NOW_SEC - 3600,
    focusSec: 7200,
    focusTotalSec: 600,
  })
  assert.equal(focusElapsedSec(done, NOW), 600)
})

test('时长文案按量级自适应，紧凑版不带空格', () => {
  assert.equal(formatDuration(45), '45 秒')
  assert.equal(formatDuration(20 * 60), '20 分钟')
  assert.equal(formatDuration(3600 + 20 * 60), '1 小时 20 分')
  assert.equal(formatDuration(3 * 86400), '3 天')
  assert.equal(formatDuration(3 * 86400 + 4 * 3600), '3 天 4 小时')

  assert.equal(formatDurationCompact(20 * 60), '20分')
  assert.equal(formatDurationCompact(3600 + 20 * 60), '1时20分')
  assert.equal(formatDurationCompact(3 * 86400 + 4 * 3600), '3天4时')
})

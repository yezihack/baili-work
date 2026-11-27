import test from 'node:test'
import assert from 'node:assert/strict'

import {
  fmtUptime,
  formatClockTime,
  parseServerTime,
  snapshotFreshness,
} from '../src/utils/dashboard-clock.js'

test('解析并格式化后端时间（同机本地时区）', () => {
  const ms = parseServerTime('2026-11-27 09:09:18')
  assert.ok(ms !== null)
  assert.equal(formatClockTime(ms), '2026-11-27 09:09:18')
  assert.equal(parseServerTime('2026-11-27T09:09:18Z'), null)
  assert.equal(parseServerTime(''), null)
  assert.equal(parseServerTime(null), null)
})

test('运行时长按口语化档位显示', () => {
  assert.equal(fmtUptime(0), '—')
  assert.equal(fmtUptime(56), '56秒')
  assert.equal(fmtUptime(5 * 60 + 28), '5分28秒')
  assert.equal(fmtUptime(5 * 3600 + 12 * 60), '5时12分')
  assert.equal(fmtUptime(2 * 86400 + 3 * 3600), '2天3时')
})

test('快照新鲜度按自然日对比，昨天不再误报今日已更新', () => {
  assert.deepEqual(snapshotFreshness('2026-11-27', '2026-11-27'), {
    label: '今日已更新',
    stale: false,
  })
  assert.deepEqual(snapshotFreshness('2026-11-26', '2026-11-27'), {
    label: '昨天',
    stale: true,
  })
  assert.deepEqual(snapshotFreshness('2026-11-25', '2026-11-27'), {
    label: '已 2 天未更新',
    stale: true,
  })
})

test('跨月与闰年按自然日计算', () => {
  assert.deepEqual(snapshotFreshness('2026-02-28', '2026-03-01'), {
    label: '昨天',
    stale: true,
  })
  assert.deepEqual(snapshotFreshness('2024-02-28', '2024-03-01'), {
    label: '已 2 天未更新',
    stale: true,
  })
})

test('异常日期不下发误导性的「今日已更新」', () => {
  assert.deepEqual(snapshotFreshness('', '2026-11-27'), {
    label: '日期待核对',
    stale: true,
  })
  assert.deepEqual(snapshotFreshness('2026-11-28', '2026-11-27'), {
    label: '日期待核对',
    stale: true,
  })
})

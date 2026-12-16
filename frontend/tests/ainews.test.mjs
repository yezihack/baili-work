import assert from 'node:assert/strict'
import test from 'node:test'

import {
  categoryMeta,
  formatMonitorStatus,
  formatNewsRelativeTime,
  formatPeriodRange,
  formatResetStatus,
  safeNewsUrl,
  splitDigestParagraphs,
  validateSearchQuery,
} from '../src/utils/ainews.js'

test('categoryMeta maps known categories and tolerates unknown future values', () => {
  assert.deepEqual(categoryMeta('ai-models'), { label: '模型', tone: 'brand' })
  assert.deepEqual(categoryMeta('tip'), { label: '教程', tone: 'emerald' })
  assert.deepEqual(categoryMeta('future-topic'), { label: 'future-topic', tone: 'neutral' })
  assert.deepEqual(categoryMeta(''), { label: '未分类', tone: 'neutral' })
})

test('validateSearchQuery enforces AIHOT 2-200 char bounds', () => {
  assert.equal(validateSearchQuery('').ok, true)
  assert.equal(validateSearchQuery('   ').query, '')
  assert.equal(validateSearchQuery('a').ok, false)
  assert.equal(validateSearchQuery('AI').ok, true)
  assert.equal(validateSearchQuery('x'.repeat(201)).ok, false)
})

test('safeNewsUrl accepts http/https and rejects javascript/data schemes', () => {
  assert.equal(safeNewsUrl('https://aihot.news/items/1'), 'https://aihot.news/items/1')
  assert.equal(safeNewsUrl('http://example.com/a'), 'http://example.com/a')
  assert.equal(safeNewsUrl('javascript:alert(1)'), '')
  assert.equal(safeNewsUrl('data:text/html,hi'), '')
  assert.equal(safeNewsUrl('not a url'), '')
})

test('formatNewsRelativeTime formats recent and older ISO timestamps', () => {
  const now = Date.parse('2026-12-15T12:00:00Z')
  assert.equal(formatNewsRelativeTime('2026-12-15T11:59:30Z', now), '刚刚')
  assert.equal(formatNewsRelativeTime('2026-12-15T11:45:00Z', now), '15 分钟前')
  assert.equal(formatNewsRelativeTime('2026-12-15T09:00:00Z', now), '3 小时前')
  assert.equal(formatNewsRelativeTime('2026-12-14T11:00:00Z', now), '昨天')
  assert.equal(formatNewsRelativeTime('2026-12-12T11:00:00Z', now), '3 天前')
})

test('formatResetStatus prefers presentation status over legacy status', () => {
  assert.equal(formatResetStatus('likely_completed', 'announced').label, '大概率已完成')
  assert.equal(formatResetStatus('in_progress', 'announced').label, '发放中')
  assert.equal(formatResetStatus('', 'confirmed').label, '已确认')
  assert.equal(formatMonitorStatus('healthy').label, '监控正常')
  assert.equal(formatMonitorStatus('delayed').tone, 'warning')
})

test('formatPeriodRange and splitDigestParagraphs handle empty and multi-line input', () => {
  assert.equal(formatPeriodRange('2026-12-07', '2026-12-13'), '2026-12-07 ~ 2026-12-13')
  assert.equal(formatPeriodRange('2026-12-15', '2026-12-15'), '2026-12-15')
  assert.deepEqual(splitDigestParagraphs('第一段\n\n  第二段  \n\n'), ['第一段', '第二段'])
})

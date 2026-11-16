import assert from 'node:assert/strict'
import test from 'node:test'

import { downsampleSeries } from '../src/utils/series-downsample.js'

const series = (n, valueAt) => Array.from({ length: n }, (_, i) => ({ ts: i, value: valueAt(i) }))
const valueAt = (p) => p.value

test('returns the original array when already short enough', () => {
  const list = series(100, (i) => i)

  assert.equal(downsampleSeries(list, valueAt, 600), list)
  assert.equal(downsampleSeries(list, valueAt, 100), list)
  assert.equal(downsampleSeries(list, valueAt, 0), list)
})

test('caps the number of points while keeping first and last', () => {
  const list = series(20000, (i) => Math.sin(i / 50))

  const kept = downsampleSeries(list, valueAt, 600)

  assert.ok(kept.length <= 620, `kept ${kept.length} points`)
  assert.equal(kept[0], list[0])
  assert.equal(kept[kept.length - 1], list[list.length - 1])
  // 保持时间升序，否则 ECharts time 轴会画出错乱折线
  for (let i = 1; i < kept.length; i++) {
    assert.ok(kept[i].ts > kept[i - 1].ts)
  }
})

test('preserves the global peak and valley', () => {
  const list = series(10000, (i) => (i === 3711 ? 999 : i === 8200 ? -500 : i / 100))

  const kept = downsampleSeries(list, valueAt, 600)

  assert.ok(kept.some((p) => p.ts === 3711), 'peak sample must survive')
  assert.ok(kept.some((p) => p.ts === 8200), 'valley sample must survive')
})

test('preserves both ends of every null gap', () => {
  // 3000..3050 之间软件退出，Go 侧持续出点但值为 null；两端必须各留一个断点
  const list = series(4000, (i) => (i >= 3000 && i <= 3050 ? null : i))
  const kept = downsampleSeries(list, valueAt, 300)
  const ts = new Set(kept.map((p) => p.ts))

  assert.ok(ts.has(2999), 'last valid point before gap')
  assert.ok(ts.has(3000), 'first null of gap')
  assert.ok(ts.has(3050), 'last null of gap')
  assert.ok(ts.has(3051), 'first valid point after gap')
  // 断点中间不必全留：null 段撑爆预算就失去降采样意义
  assert.ok(kept.length <= 320)
  assert.equal(kept.filter((p) => p.value === null).length, 2)
})

test('handles all-null series and multiple gaps', () => {
  const allNull = series(5000, () => null)
  assert.deepEqual(downsampleSeries(allNull, valueAt, 100).map((p) => p.ts), [0, 4999])

  const multi = series(4000, (i) => ((i % 1000) < 100 ? null : i))
  const kept = downsampleSeries(multi, valueAt, 400)
  const ts = new Set(kept.map((p) => p.ts))
  assert.ok(ts.has(99) && ts.has(100))
  assert.ok(ts.has(1099) && ts.has(1100))
  assert.ok(kept.length <= 420)
})

import test from 'node:test'
import assert from 'node:assert/strict'

import { describeLunarDay } from '../src/utils/lunar-calendar.js'

test('无节日/节气时只显示农历', () => {
  assert.equal(describeLunarDay(new Date(2026, 10, 27)), '十月十九')
  assert.equal(describeLunarDay(new Date(2026, 10, 26)), '十月十八')
})

test('传统节日追加节日名', () => {
  assert.equal(describeLunarDay(new Date(2026, 1, 16)), '腊月廿九 · 除夕')
  assert.equal(describeLunarDay(new Date(2026, 1, 17)), '正月初一 · 春节')
  assert.equal(describeLunarDay(new Date(2026, 5, 19)), '五月初五 · 端午节')
})

test('二十四节气追加节气名', () => {
  assert.equal(describeLunarDay(new Date(2026, 11, 7)), '十月廿九 · 大雪')
})

test('公历节日不混入传统节日口径', () => {
  assert.equal(describeLunarDay(new Date(2026, 9, 1)), '八月廿一')
})

test('无效日期返回空串', () => {
  assert.equal(describeLunarDay(new Date('not-a-date')), '')
  assert.equal(describeLunarDay(null), '')
})

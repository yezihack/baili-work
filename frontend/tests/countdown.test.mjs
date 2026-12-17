import assert from 'node:assert/strict'
import test from 'node:test'

import {
  dedupeAndSortReminders,
  evaluateCountdownLocal,
  generatePreviewOccurrences,
  getLunarLeapMonth,
  getLunarMonthOptions,
  lunarToSolarParts,
  solarToLunarParts,
} from '../src/utils/countdown-rules.js'

test('lunar helpers match Go lunar-go leap months and solar conversions', () => {
  assert.equal(getLunarLeapMonth(2023), 2)
  assert.equal(getLunarLeapMonth(2025), 6)
  assert.equal(getLunarLeapMonth(2026), 0)
  assert.equal(getLunarLeapMonth(2028), 5)
  assert.equal(getLunarLeapMonth(2033), 11)

  const opts2025 = getLunarMonthOptions(2025)
  assert.equal(opts2025.length, 13)
  assert.ok(opts2025.some((o) => o.month === 6 && o.isLeap && o.label === '闰六月'))

  const opts2026 = getLunarMonthOptions(2026)
  assert.equal(opts2026.length, 12)

  // 2026 正月初一 = 2026-02-17
  assert.equal(lunarToSolarParts(2026, 1, 1, false).ymd, '2026-02-17')
  // 2025 闰六月初一 = 2025-07-25
  const leap2025 = lunarToSolarParts(2025, 6, 1, true)
  assert.equal(leap2025.ymd, '2025-07-25')
  assert.equal(leap2025.lunarShort, '闰六月初一')

  const back = solarToLunarParts(2025, 7, 25)
  assert.equal(back.year, 2025)
  assert.equal(back.month, 6)
  assert.equal(back.day, 1)
  assert.equal(back.isLeap, true)
})

test('reminders deduplicate equivalent offsets and cap at 5', () => {
  const deduped = dedupeAndSortReminders([
    { preset: '1h', value: 1, unit: 'hour' },
    { preset: 'custom', value: 60, unit: 'minute' },
    { preset: 'at_start', value: 0, unit: 'minute' },
    { preset: '1d', value: 1, unit: 'day' },
  ])
  assert.equal(deduped.length, 3)
  assert.deepEqual(
    deduped.map((r) => r.preset),
    ['at_start', '1h', '1d'],
  )

  const capped = dedupeAndSortReminders([
    { preset: 'at_start', value: 0, unit: 'minute' },
    { preset: '5m', value: 5, unit: 'minute' },
    { preset: '10m', value: 10, unit: 'minute' },
    { preset: '15m', value: 15, unit: 'minute' },
    { preset: '30m', value: 30, unit: 'minute' },
    { preset: '1h', value: 1, unit: 'hour' },
  ])
  assert.equal(capped.length, 5)
})

test('custom recurrence and dashboard eligibility match ADR-0010 contract', () => {
  // 每年 5 月第 2 个周日（母亲节）
  const mothers = generatePreviewOccurrences(
    {
      title: '母亲节',
      category: 'anniversary',
      calendarType: 'solar',
      allDay: true,
      targetYear: 2025,
      targetMonth: 5,
      targetDay: 1,
      targetLeap: false,
      timeOfDay: '',
      recurrence: {
        mode: 'custom',
        freq: 'year',
        interval: 1,
        yearMode: 'by_nth_weekday',
        yearMonths: [5],
        nthWeek: 2,
        nthWeekday: 7,
        endType: 'never',
      },
      reminders: [],
      pinned: false,
      note: '',
    },
    { y: 2025, m: 1, d: 1 },
    { y: 2027, m: 12, d: 31 },
  )
  assert.deepEqual(
    mothers.map((o) => o.solarDate),
    ['2025-05-11', '2026-05-10', '2027-05-09'],
  )

  // 非重复纪念日过期自动转正数日
  const now = new Date(2026, 11, 17, 15, 0, 0)
  const countup = evaluateCountdownLocal(
    {
      id: 10,
      title: '入职日',
      category: 'anniversary',
      calendarType: 'solar',
      allDay: true,
      targetYear: 2026,
      targetMonth: 12,
      targetDay: 7,
      targetLeap: false,
      timeOfDay: '',
      recurrence: { mode: 'none', endType: 'never' },
      reminders: [],
      pinned: false,
      note: '',
      createdAt: 0,
      updatedAt: 0,
      archivedAt: 0,
    },
    now,
  )
  assert.equal(countup.state, 'countup')
  assert.equal(countup.elapsedDays, 10)
  assert.equal(countup.dashboardEligible, false)
})

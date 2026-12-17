import assert from 'node:assert/strict'
import test from 'node:test'

import {
  HEALTH_MEDIA_MODES,
  HEALTH_SOUND_PRESETS,
  computeDailyNext,
  countdownProgressPercent,
  evaluateLockSnooze,
  formatHealthCountdown,
  formatLockClock,
  parseDailyTimesList,
  pickNextDueTask,
} from '../src/utils/health-rules.js'

test('provides exactly 3 default sound presets and 3 media modes', () => {
  assert.equal(HEALTH_SOUND_PRESETS.length, 3)
  assert.deepEqual(
    HEALTH_SOUND_PRESETS.map((p) => p.id),
    ['chime', 'zen', 'pulse'],
  )
  assert.deepEqual(
    HEALTH_MEDIA_MODES.map((m) => m.value),
    ['none', 'video', 'all'],
  )
})

test('formatHealthCountdown and formatLockClock handle seconds, minutes, and hours', () => {
  assert.equal(formatHealthCountdown(0), '00:00')
  assert.equal(formatHealthCountdown(65), '01:05')
  assert.equal(formatHealthCountdown(3661), '01:01:01')
  assert.equal(formatHealthCountdown(-5), '00:00')
  assert.equal(formatLockClock(20), '00:20')
  assert.equal(formatLockClock(90), '01:30')
})

test('parseDailyTimesList deduplicates, sorts, and flags invalid HH:mm strings', () => {
  const res = parseDailyTimesList(['16:30', '9:05', '16:30', '25:00', 'abc', '00:00'])
  assert.deepEqual(res.valid, ['00:00', '09:05', '16:30'])
  assert.deepEqual(res.invalid, ['25:00', 'abc'])
})

test('evaluateLockSnooze reflects strict and max snooze constraints', () => {
  assert.deepEqual(
    evaluateLockSnooze({
      canSnooze: true,
      maxSnoozeCount: 2,
      currentSnooze: 1,
      snoozeBlockedHint: '',
    }),
    { allowed: true, hint: '剩余可推迟 1 次' },
  )
  assert.deepEqual(
    evaluateLockSnooze({
      canSnooze: false,
      maxSnoozeCount: 1,
      currentSnooze: 1,
      snoozeBlockedHint: '已达到最大推迟次数上限，请先休息一下',
    }),
    { allowed: false, hint: '已达到最大推迟次数上限，请先休息一下' },
  )
})

test('pickNextDueTask skips disabled and paused tasks and returns nearest', () => {
  const tasks = [
    { id: 'sit', title: '久坐提醒' },
    { id: 'water', title: '喝水提醒' },
    { id: 'eye', title: '护眼提醒' },
  ]
  const runtimes = [
    { id: 'sit', enabled: true, taskPaused: true, remainingSec: 10 },
    { id: 'water', enabled: true, taskPaused: false, remainingSec: 900 },
    { id: 'eye', enabled: true, taskPaused: false, remainingSec: 120 },
  ]
  const picked = pickNextDueTask(tasks, runtimes)
  assert.equal(picked?.task.id, 'eye')
  assert.equal(countdownProgressPercent(300, 1200), 75)
})

test('computeDailyNext computes exact remaining seconds and wraps across midnight', () => {
  const morning = new Date(2026, 11, 17, 10, 30, 0)
  assert.deepEqual(computeDailyNext(['11:00', '16:30'], morning), {
    remainingSec: 1800,
    nextTriggerAt: '11:00',
  })
  const lateNight = new Date(2026, 11, 17, 23, 0, 0)
  assert.deepEqual(computeDailyNext(['09:00', '16:30'], lateNight), {
    remainingSec: 10 * 3600,
    nextTriggerAt: '09:00',
  })
})

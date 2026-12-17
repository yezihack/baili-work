import assert from 'node:assert/strict'
import test from 'node:test'

import {
  HEALTH_DEFAULT_DYNAMIC_STRATEGY,
  HEALTH_DEFAULT_MEDIA_MODE,
  HEALTH_DYNAMIC_STRATEGIES,
  HEALTH_LOCK_DURATION_PRESETS,
  HEALTH_MEDIA_MODES,
  HEALTH_SOUND_PRESETS,
  computeDailyNext,
  countdownProgressPercent,
  estimateDynamicSafeGapSec,
  evaluateLockSnooze,
  formatDynamicDeltaShort,
  formatDynamicDuration,
  formatHealthCountdown,
  formatLockClock,
  parseDailyTimesList,
  pickNextDueTask,
  summarizeDynamicAdjustEvent,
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
  assert.equal(HEALTH_DEFAULT_MEDIA_MODE, 'all')
  assert.deepEqual(HEALTH_LOCK_DURATION_PRESETS, [10, 20, 30, 60, 120, 180])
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

test('dynamic alarm rules expose 3 strategies and format dynamic spacing outputs', () => {
  assert.equal(HEALTH_DEFAULT_DYNAMIC_STRATEGY, 'balanced')
  assert.deepEqual(
    HEALTH_DYNAMIC_STRATEGIES.map((s) => s.value),
    ['compact', 'balanced', 'relaxed'],
  )
  assert.equal(formatDynamicDeltaShort(300), '+5m')
  assert.equal(formatDynamicDeltaShort(45), '+45s')
  assert.equal(formatDynamicDeltaShort(90), '+1m30s')
  assert.equal(formatDynamicDuration(300), '5 分钟')
  assert.equal(formatDynamicDuration(90), '1 分 30 秒')

  const gCompact = estimateDynamicSafeGapSec(20 * 60, 60, 'compact')
  const gBalanced = estimateDynamicSafeGapSec(20 * 60, 60, 'balanced')
  const gRelaxed = estimateDynamicSafeGapSec(20 * 60, 60, 'relaxed')
  assert.equal(gBalanced, 480)
  assert.ok(gCompact < gBalanced && gBalanced < gRelaxed)

  const summary = summarizeDynamicAdjustEvent({
    triggerTitle: '护眼提醒',
    adjustments: [{ taskTitle: '久坐提醒', addedSec: 300 }],
  })
  assert.ok(summary.includes('护眼提醒') && summary.includes('久坐提醒') && summary.includes('5 分钟'))
})

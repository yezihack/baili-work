import assert from 'node:assert/strict'
import test from 'node:test'

import {
  HEALTH_DEFAULT_BUILTIN_TASKS,
  HEALTH_DEFAULT_DYNAMIC_STRATEGY,
  HEALTH_DEFAULT_MEDIA_MODE,
  HEALTH_DYNAMIC_STRATEGIES,
  HEALTH_LOCK_DURATION_PRESETS,
  HEALTH_MEDIA_MODES,
  HEALTH_MEDICAL_FACTS,
  HEALTH_SOUND_PRESETS,
  computeDailyNext,
  countdownProgressPercent,
  estimateDynamicSafeGapSec,
  evaluateLockSnooze,
  formatDynamicDeltaShort,
  formatDynamicDuration,
  formatHealthCountdown,
  formatLockClock,
  localizedTaskTitle,
  parseDailyTimesList,
  pickLockMedicalFact,
  pickNextDueTask,
  resolveLockMedicalCategories,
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
  assert.deepEqual(
    HEALTH_DEFAULT_BUILTIN_TASKS.map((t) => [t.id, t.intervalMinutes, t.lockDurationSec, t.preNotifySec, t.snoozeMinutes]),
    [
      ['sit', 40, 180, 20, 5],
      ['water', 60, 30, 10, 5],
      ['eye', 20, 30, 10, 3],
    ],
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

test('localized formatters and built-in task text follow the supplied translator', () => {
  const en = (key, params = {}) => {
    const table = {
      'health.duration.minutes': '{n} min',
      'health.duration.mixed': '{m}m {s}s',
      'health.snooze.remaining': '{count} snoozes remaining',
      'health.task.sit.title': 'Sitting reminder',
    }
    return (table[key] ?? key).replace(/\{(\w+)\}/g, (_, k) => String(params[k]))
  }

  assert.equal(formatDynamicDuration(300, en), '5 min')
  assert.equal(formatDynamicDuration(90, en), '1m 30s')
  assert.equal(
    evaluateLockSnooze({ canSnooze: true, maxSnoozeCount: 2, currentSnooze: 1 }, en).hint,
    '1 snoozes remaining',
  )
  assert.equal(localizedTaskTitle({ id: 'sit', title: '久坐提醒' }, en), 'Sitting reminder')
  assert.equal(localizedTaskTitle({ id: 'custom-1', title: 'My task' }, en), 'My task')
})

test('medical facts library covers all reminder categories and matches merged locks by priority', () => {
  for (const cat of ['sit', 'water', 'eye', 'stretch', 'custom']) {
    const items = HEALTH_MEDICAL_FACTS[cat]
    assert.ok(Array.isArray(items) && items.length >= 2, `category ${cat} should have >=2 facts`)
    for (const f of items) {
      assert.ok(f.badge && f.headline && f.detail && f.action && f.source)
    }
  }

  // 合并场景（护眼 + 久坐）优先展示久坐医学，同时支持切换护眼医学
  const mergedLock = {
    sessionId: 'lock-1700000000-1',
    primaryTaskId: 'eye',
    mergedTaskIds: ['eye', 'sit'],
    icon: 'eye',
  }
  assert.deepEqual(resolveLockMedicalCategories(mergedLock), ['sit', 'eye'])
  const pickedSit = pickLockMedicalFact(mergedLock)
  assert.equal(pickedSit.category, 'sit')
  assert.equal(pickedSit.fact.category, 'sit')

  const pickedEye = pickLockMedicalFact(mergedLock, 'eye')
  assert.equal(pickedEye.category, 'eye')
  assert.equal(pickedEye.fact.category, 'eye')

  // 手动切换下一条科普卡片会循环切换且不越界
  const nextSit = pickLockMedicalFact(mergedLock, 'sit', 1)
  assert.notEqual(nextSit.fact.id, pickedSit.fact.id)

  // 自定义任务回退至 custom 科普
  const customLock = { sessionId: 'lock-custom-1', primaryTaskId: 'custom-123', mergedTaskIds: ['custom-123'], icon: 'custom' }
  assert.deepEqual(resolveLockMedicalCategories(customLock), ['custom'])
  assert.equal(pickLockMedicalFact(customLock).category, 'custom')
})

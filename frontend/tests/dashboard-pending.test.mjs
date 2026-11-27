import assert from 'node:assert/strict'
import test from 'node:test'

import { pendingCheckins, pendingTodos } from '../src/utils/dashboard-pending.js'

function task(id, overrides = {}) {
  return {
    id,
    parentId: 0,
    title: `任务 ${id}`,
    done: false,
    status: 'todo',
    createdAt: 1000 + id,
    doneAt: 0,
    orderNo: id,
    note: '',
    dueAt: 0,
    priority: 1,
    droppedAt: 0,
    frozenAt: 0,
    failedAt: 0,
    startedAt: 0,
    focusSec: 0,
    ...overrides,
  }
}

function goal(id, overrides = {}) {
  return {
    goal: {
      id,
      title: `目标 ${id}`,
      durationDays: 7,
      startDay: '2026-11-20',
      endDay: '2026-11-30',
      createdAt: 1000,
      archivedAt: 0,
    },
    records: [],
    currentStreak: 0,
    bestStreak: 0,
    checkedToday: false,
    nextAward: { streak: 1, stone: 10, cultivation: 5 },
    remainingDays: 3,
    elapsedDays: 1,
    progress: 0.1,
    ...overrides,
  }
}

test('未完成任务包含子任务，排除已完成/放弃/冻结/失败', () => {
  const tasks = [
    task(1),
    task(2, { parentId: 1 }),
    task(3, { status: 'done', done: true }),
    task(4, { status: 'dropped' }),
    task(5, { status: 'frozen' }),
    task(6, { status: 'failed' }),
  ]
  // 同优先级、都无截止时按 createdAt 倒序，较新的子任务 2 在前
  assert.deepEqual(
    pendingTodos(tasks).map((t) => t.id),
    [2, 1],
  )
})

test('未完成任务按优先级、截止日排序，无截止排在同档末尾', () => {
  const tasks = [
    task(1, { priority: 1, dueAt: 100 }),
    task(2, { priority: 3, dueAt: 0 }),
    task(3, { priority: 3, dueAt: 900 }),
    task(4, { priority: 3, dueAt: 500 }),
    task(5, { priority: 1, dueAt: 0 }),
  ]
  const before = tasks.map((t) => t.id)
  assert.deepEqual(
    pendingTodos(tasks).map((t) => t.id),
    [4, 3, 2, 1, 5],
  )
  assert.deepEqual(tasks.map((t) => t.id), before)
})

test('今日待打卡排除已打卡、已到期与已归档目标，并按剩余天数排序', () => {
  const goals = [
    goal(1, { remainingDays: 5 }),
    goal(2, { remainingDays: 2 }),
    goal(3, { remainingDays: 4, checkedToday: true }),
    goal(4, { remainingDays: 0 }),
    goal(5, { remainingDays: 1, goal: { ...goal(5).goal, archivedAt: 123 } }),
  ]
  assert.deepEqual(
    pendingCheckins(goals).map((g) => g.goal.id),
    [2, 1],
  )
})

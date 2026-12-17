import assert from 'node:assert/strict'
import test from 'node:test'

import {
  AGE_TIER_ORDER,
  DORMANT_TIER_ORDER,
  classifyAgeTier,
  defaultTierExpanded,
  hasRunningDescendant,
  stratifyTasksByAge,
  taskActivitySec,
  taskIdleDays,
} from '../src/utils/todo-age-layers.js'

const DAY = 86400
const NOW_SEC = 1_780_000_000
const NOW_MS = NOW_SEC * 1000

function makeNode(overrides = {}) {
  return {
    id: 1,
    parentId: 0,
    title: '任务',
    done: false,
    status: 'todo',
    createdAt: NOW_SEC - DAY,
    doneAt: 0,
    orderNo: NOW_SEC - DAY,
    note: '',
    dueAt: 0,
    priority: 1,
    droppedAt: 0,
    frozenAt: 0,
    failedAt: 0,
    startedAt: 0,
    focusSec: 0,
    focusTotalSec: 0,
    children: [],
    ...overrides,
  }
}

test('时间分层边界：<3天 recent，3–7天 d3，7–30天 d7，≥30天 m1', () => {
  assert.deepEqual([...AGE_TIER_ORDER], ['recent', 'd3', 'd7', 'm1'])
  assert.deepEqual([...DORMANT_TIER_ORDER], ['d3', 'd7', 'm1'])

  assert.equal(classifyAgeTier(makeNode({ createdAt: NOW_SEC - 3600 }), NOW_MS), 'recent')
  assert.equal(classifyAgeTier(makeNode({ createdAt: NOW_SEC - 2.99 * DAY }), NOW_MS), 'recent')
  assert.equal(classifyAgeTier(makeNode({ createdAt: NOW_SEC - 3 * DAY }), NOW_MS), 'd3')
  assert.equal(classifyAgeTier(makeNode({ createdAt: NOW_SEC - 6.9 * DAY }), NOW_MS), 'd3')
  assert.equal(classifyAgeTier(makeNode({ createdAt: NOW_SEC - 7 * DAY }), NOW_MS), 'd7')
  assert.equal(classifyAgeTier(makeNode({ createdAt: NOW_SEC - 29.9 * DAY }), NOW_MS), 'd7')
  assert.equal(classifyAgeTier(makeNode({ createdAt: NOW_SEC - 30 * DAY }), NOW_MS), 'm1')
  assert.equal(classifyAgeTier(makeNode({ createdAt: NOW_SEC - 90 * DAY }), NOW_MS), 'm1')
})

test('正在专注计时或子任务近期有推进的老任务自动归回 recent 主区', () => {
  // 20 天前创建，但此刻正在计时
  const focusingOld = makeNode({
    id: 10,
    createdAt: NOW_SEC - 20 * DAY,
    startedAt: NOW_SEC - 600,
  })
  assert.equal(hasRunningDescendant(focusingOld), true)
  assert.equal(classifyAgeTier(focusingOld, NOW_MS), 'recent')

  // 40 天前创建的父任务，昨天刚加了一个子任务
  const activeParent = makeNode({
    id: 11,
    createdAt: NOW_SEC - 40 * DAY,
    children: [makeNode({ id: 111, parentId: 11, createdAt: NOW_SEC - DAY })],
  })
  assert.equal(taskActivitySec(activeParent), NOW_SEC - DAY)
  assert.equal(classifyAgeTier(activeParent, NOW_MS), 'recent')

  // 40 天前创建的父任务，昨天刚完成了一个子任务
  const parentWithRecentDoneChild = makeNode({
    id: 12,
    createdAt: NOW_SEC - 40 * DAY,
    children: [
      makeNode({
        id: 121,
        parentId: 12,
        status: 'done',
        done: true,
        createdAt: NOW_SEC - 35 * DAY,
        doneAt: NOW_SEC - 1.5 * DAY,
      }),
    ],
  })
  assert.equal(classifyAgeTier(parentWithRecentDoneChild, NOW_MS), 'recent')

  // 40 天前创建的父任务与 35 天前的子任务均无新动静，应留在 m1
  const trulyDormant = makeNode({
    id: 13,
    createdAt: NOW_SEC - 40 * DAY,
    children: [makeNode({ id: 131, parentId: 13, createdAt: NOW_SEC - 35 * DAY })],
  })
  assert.equal(classifyAgeTier(trulyDormant, NOW_MS), 'm1')
  assert.equal(Math.floor(taskIdleDays(trulyDormant, NOW_MS)), 35)
})

test('时间异常兜底：缺失时间戳或未来时间不误归入久置层', () => {
  assert.equal(taskIdleDays(makeNode({ createdAt: 0 }), NOW_MS), 0)
  assert.equal(classifyAgeTier(makeNode({ createdAt: 0 }), NOW_MS), 'recent')
  assert.equal(taskIdleDays(makeNode({ createdAt: NOW_SEC + 3600 }), NOW_MS), 0)
  assert.equal(classifyAgeTier(makeNode({ createdAt: NOW_SEC + 3600 }), NOW_MS), 'recent')
})

test('stratifyTasksByAge 保持层内原序并准确汇总逾期、占比与沉淀计数', () => {
  const list = [
    makeNode({ id: 1, createdAt: NOW_SEC - 100 }),
    makeNode({ id: 2, createdAt: NOW_SEC - 4 * DAY }),
    makeNode({ id: 3, createdAt: NOW_SEC - 12 * DAY, dueAt: NOW_SEC - 3600 }),
    makeNode({ id: 4, createdAt: NOW_SEC - 18 * DAY }),
    makeNode({ id: 5, createdAt: NOW_SEC - 45 * DAY, dueAt: NOW_SEC - 10 * DAY }),
    makeNode({ id: 6, createdAt: NOW_SEC - 2 * DAY }),
  ]

  const res = stratifyTasksByAge(list, NOW_MS)
  assert.deepEqual(
    res.recent.nodes.map((n) => n.id),
    [1, 6],
  )
  assert.deepEqual(
    res.dormant.map((t) => [t.key, t.nodes.map((n) => n.id)]),
    [
      ['d3', [2]],
      ['d7', [3, 4]],
      ['m1', [5]],
    ],
  )
  assert.deepEqual(res.counts, { all: 6, recent: 2, d3: 1, d7: 2, m1: 1, dormant: 4 })
  assert.equal(res.dormant.find((t) => t.key === 'd7')?.overdueCount, 1)
  assert.equal(res.dormant.find((t) => t.key === 'm1')?.overdueCount, 1)

  const totalPct = res.proportions.reduce((sum, p) => sum + p.percent, 0)
  assert.ok(Math.abs(totalPct - 100) < 0.001)
})

test('默认展开策略：存在更新任务时 1 个月前默认折叠，仅剩 1 个月前时自动展开', () => {
  assert.equal(defaultTierExpanded('recent', { all: 5, recent: 1, d3: 1, d7: 1, m1: 2, dormant: 4 }), true)
  assert.equal(defaultTierExpanded('d3', { all: 5, recent: 1, d3: 1, d7: 1, m1: 2, dormant: 4 }), true)
  assert.equal(defaultTierExpanded('d7', { all: 5, recent: 1, d3: 1, d7: 1, m1: 2, dormant: 4 }), true)
  assert.equal(defaultTierExpanded('m1', { all: 5, recent: 1, d3: 1, d7: 1, m1: 2, dormant: 4 }), false)
  assert.equal(defaultTierExpanded('m1', { all: 2, recent: 0, d3: 0, d7: 0, m1: 2, dormant: 2 }), true)
})

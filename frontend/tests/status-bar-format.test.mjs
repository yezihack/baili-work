import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

import {
  compactHealthTitle,
  compactLocalizedHealthTitle,
  formatCompactGBPair,
  formatExactGBPair,
  formatPercentCompact,
  listActiveHealthItems,
  sortFocusSessionsForBar,
} from '../src/utils/status-bar-format.js'

const ROOT = resolve(dirname(fileURLToPath(import.meta.url)), '..')
const GB = 1024 ** 3

test('formatPercentCompact formats normal, edge, and 100% cleanly', () => {
  assert.equal(formatPercentCompact(0), '0.0%')
  assert.equal(formatPercentCompact(-3), '0.0%')
  assert.equal(formatPercentCompact(Number.NaN), '0.0%')
  assert.equal(formatPercentCompact(43.54), '43.5%')
  assert.equal(formatPercentCompact(99.96), '100%')
  assert.equal(formatPercentCompact(100), '100%')
})

test('formatCompactGBPair compresses memory/VRAM readouts cleanly while formatExactGBPair keeps precision', () => {
  assert.equal(formatCompactGBPair(0, 0), '—')
  assert.equal(formatCompactGBPair(35.85 * GB, 63.85 * GB), '35.9/64G')
  assert.equal(formatCompactGBPair(10.21 * GB, 16 * GB), '10.2/16G')
  assert.equal(formatCompactGBPair(1.55 * GB, 8 * GB), '1.6/8G')
  assert.equal(formatCompactGBPair(0.8 * GB, 1.5 * GB), '0.8/1.5G')
  assert.equal(formatCompactGBPair(108.4 * GB, 128 * GB), '108/128G')

  assert.equal(formatExactGBPair(0, 0), '—')
  assert.equal(formatExactGBPair(35.85 * GB, 63.85 * GB), '35.85 / 63.85 GB')
  assert.equal(formatExactGBPair(10.21 * GB, 16 * GB), '10.21 / 16.00 GB')
})

test('compactHealthTitle strips redundant trailing 提醒 without emptying short labels', () => {
  assert.equal(compactHealthTitle('护眼提醒'), '护眼')
  assert.equal(compactHealthTitle('久坐提醒'), '久坐')
  assert.equal(compactHealthTitle('喝水提醒'), '喝水')
  assert.equal(compactHealthTitle('站立拉伸提醒'), '站立拉伸')
  assert.equal(compactHealthTitle('提醒'), '提醒')
  assert.equal(compactHealthTitle('伸展一下'), '伸展一下')
  assert.equal(compactHealthTitle(''), '健康')
})

test('compactLocalizedHealthTitle uses short labels for built-in tasks and keeps custom titles', () => {
  const dict = {
    'health.task.sit.short': { 'zh-CN': '久坐', en: 'Sitting', ja: '座りすぎ' },
    'health.task.water.short': { 'zh-CN': '喝水', en: 'Hydration', ja: '水分補給' },
    'health.task.eye.short': { 'zh-CN': '护眼', en: 'Eye care', ja: '目の休息' },
  }
  const translatorFor = (locale) => (key) => dict[key]?.[locale] ?? key

  assert.equal(compactLocalizedHealthTitle({ id: 'eye', title: '护眼提醒' }, translatorFor('zh-CN')), '护眼')
  assert.equal(compactLocalizedHealthTitle({ id: 'eye', title: '护眼提醒' }, translatorFor('en')), 'Eye care')
  assert.equal(compactLocalizedHealthTitle({ id: 'sit', title: '久坐提醒' }, translatorFor('en')), 'Sitting')
  assert.equal(compactLocalizedHealthTitle({ id: 'water', title: '喝水提醒' }, translatorFor('ja')), '水分補給')
  // 自定义任务保留用户原文，并沿用去掉「提醒」后缀的逻辑
  assert.equal(
    compactLocalizedHealthTitle({ id: 'custom-1', title: '肩颈拉伸提醒' }, translatorFor('en')),
    '肩颈拉伸',
  )
  // 无翻译函数时回退到原文
  assert.equal(compactLocalizedHealthTitle({ id: 'eye', title: '护眼提醒' }), '护眼')
})

test('sortFocusSessionsForBar puts expired sessions first and sorts remaining by due time', () => {
  const input = [
    { task: { id: 1, startedAt: 100, focusSec: 600 }, progress: { expired: false } },
    { task: { id: 2, startedAt: 100, focusSec: 300 }, progress: { expired: true } },
    { task: { id: 3, startedAt: 100, focusSec: 400 }, progress: { expired: false } },
    { task: { id: 4, startedAt: 50, focusSec: 200 }, progress: { expired: true } },
  ]
  const sorted = sortFocusSessionsForBar(input)
  assert.deepEqual(
    sorted.map((s) => s.task.id),
    [4, 2, 3, 1],
  )
  // Does not mutate original array
  assert.deepEqual(
    input.map((s) => s.task.id),
    [1, 2, 3, 4],
  )
})

test('listActiveHealthItems returns enabled reminders sorted by remaining seconds with paused last', () => {
  const tasks = [
    { id: 'sit', title: '久坐提醒' },
    { id: 'water', title: '喝水提醒' },
    { id: 'eye', title: '护眼提醒' },
    { id: 'off', title: '停用提醒' },
  ]
  const runtimes = [
    { id: 'sit', enabled: true, taskPaused: false, remainingSec: 1800 },
    { id: 'water', enabled: true, taskPaused: true, remainingSec: 300 },
    { id: 'eye', enabled: true, taskPaused: false, remainingSec: 900 },
    { id: 'off', enabled: false, taskPaused: false, remainingSec: 100 },
  ]
  const items = listActiveHealthItems(tasks, runtimes)
  assert.deepEqual(
    items.map((x) => x.task.id),
    ['eye', 'sit', 'water'],
  )
})

test('AppStatusBar layout guards against left/right overflow overlap and verbose labels', () => {
  const src = readFileSync(resolve(ROOT, 'src/components/layout/AppStatusBar.vue'), 'utf8')
  assert.match(src, /container-type:\s*inline-size/, 'footer must use CSS container queries')
  assert.match(src, /class="sb-left[^"]*min-w-0[^"]*overflow-hidden/, 'left container must clip overflow to avoid colliding with right telemetry')
  assert.doesNotMatch(src, /已打开\s*\{\{.*\}\}\s*个选项卡/, 'must not render verbose tab count inline')
  assert.doesNotMatch(src, /<span[^>]*>\s*当前视图：\{\{/, 'must not render verbose 当前视图： prefix inline')
  assert.doesNotMatch(src, /<span[^>]*>\s*流量\s*<\/span>/, 'must not render redundant 流量 prefix before ↓/↑')
  assert.match(src, /compactLocalizedHealthTitle\(healthNext\.value\.task, t\)/, 'status bar label must be localized')
  assert.match(src, /localizedTaskTitle\(item\.task, t\)/, 'health popover titles must be localized')
  assert.doesNotMatch(src, /\{\{\s*item\.task\.title\s*\}\}/, 'must not render raw backend task titles')
})

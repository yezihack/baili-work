import assert from 'node:assert/strict'
import test from 'node:test'

import {
  NOTE_TAG_TONES,
  classifyNoteTimeGroup,
  filterSlashCommands,
  groupNotesByTime,
  noteReadingMetrics,
  noteTagTone,
} from '../src/utils/note-helpers.js'

const DAY = 86400
// 固定在本地某日 15:00，避免跨午夜用例抖动
const NOW_MS = new Date(2026, 11, 17, 15, 0, 0).getTime()
const NOW_SEC = Math.floor(NOW_MS / 1000)

test('笔记时间分组：今天 / 近 7 天 / 近 30 天 / 更早，空组不输出', () => {
  assert.equal(classifyNoteTimeGroup(NOW_SEC - 3600, NOW_MS), 'today')
  assert.equal(classifyNoteTimeGroup(NOW_SEC - 2 * DAY, NOW_MS), 'week')
  assert.equal(classifyNoteTimeGroup(NOW_SEC - 14 * DAY, NOW_MS), 'month')
  assert.equal(classifyNoteTimeGroup(NOW_SEC - 45 * DAY, NOW_MS), 'earlier')

  const groups = groupNotesByTime(
    [
      { id: 1, updatedAt: NOW_SEC - 120 },
      { id: 2, updatedAt: NOW_SEC - 3 * DAY },
      { id: 3, updatedAt: NOW_SEC - 40 * DAY },
    ],
    NOW_MS,
  )
  assert.deepEqual(
    groups.map((g) => [g.key, g.items.map((i) => i.id)]),
    [
      ['today', [1]],
      ['week', [2]],
      ['earlier', [3]],
    ],
  )
})

test('阅读指标兼容中英文混排并忽略图片与 Markdown 符号', () => {
  assert.deepEqual(noteReadingMetrics(''), { words: 0, lines: 0, readMinutes: 0 })
  const m = noteReadingMetrics('# 标题\n\n这是 Notion 风格的 Markdown 笔记\n![img](assets/a.png)')
  // 汉字：标 题 这 是 风 格 的 笔 记 = 9；英文词：Notion, Markdown = 2 → 共 11
  assert.equal(m.words, 11)
  assert.equal(m.lines, 4)
  assert.equal(m.readMinutes, 1)
})

test('标签配色具有确定性且落在约定柔和色板内', () => {
  const toneA = noteTagTone('设计')
  const toneB = noteTagTone('设计')
  assert.equal(toneA, toneB)
  assert.ok(NOTE_TAG_TONES.includes(toneA))
  assert.equal(noteTagTone(''), 'slate')
})

test('斜杠命令过滤支持中英文关键词与命令 ID', () => {
  const cmds = [
    { id: 'h2', label: '二级标题', description: '中号小节', keywords: ['heading2', '标题'] },
    { id: 'todo', label: '待办清单', description: '复选框', keywords: ['checkbox', '待办'] },
    { id: 'code', label: '代码块', description: '代码段', keywords: ['snippet', '代码'] },
  ]
  assert.deepEqual(
    filterSlashCommands(cmds, 'todo').map((c) => c.id),
    ['todo'],
  )
  assert.deepEqual(
    filterSlashCommands(cmds, '代码').map((c) => c.id),
    ['code'],
  )
  assert.equal(filterSlashCommands(cmds, '').length, 3)
})

import assert from 'node:assert/strict'
import test from 'node:test'

import {
  buildNoteFromAINews,
  buildNoteFromAIStory,
  buildNoteFromTrendRepo,
  buildTodoFromLink,
  formatBytesHuman,
  parseQuickTodoCommand,
} from '../src/utils/workbench-handoff.js'

test('buildNoteFromAINews builds clean markdown with safe links and category tag', () => {
  const draft = buildNoteFromAINews({
    title: 'DeepSeek V4 发布',
    category: 'ai-models',
    source: { name: 'DeepSeek 官网' },
    summary: '强化工具调用与编码能力。',
    reason: '高性价比主力模型更新。',
    links: { original: 'https://deepseek.com/v4', aihot: 'https://aihot.news/items/1' },
  })
  assert.equal(draft.title, 'DeepSeek V4 发布')
  assert.deepEqual(draft.tags, ['AI新闻', '模型'])
  assert.match(draft.body, /## 摘要/)
  assert.match(draft.body, /## 推荐理由/)
  assert.match(draft.body, /https:\/\/deepseek\.com\/v4/)
})

test('buildNoteFromAIStory drops unsafe URLs and keeps digest', () => {
  const draft = buildNoteFromAIStory({
    title: '热点测试',
    sourceCount: 5,
    reportCount: 9,
    digest: '多方报道综述',
    links: { aihot: 'javascript:alert(1)' },
  })
  assert.deepEqual(draft.tags, ['AI新闻', '热点事件'])
  assert.match(draft.body, /多方报道综述/)
  assert.doesNotMatch(draft.body, /javascript:/)
})

test('buildNoteFromTrendRepo formats repo metadata and problem solved', () => {
  const draft = buildNoteFromTrendRepo({
    repo: 'owner/demo',
    language: 'Go',
    stars: 12345,
    description_zh: '一个本地优先工具',
    problem_solved_zh: '解决数据分散问题',
  })
  assert.equal(draft.title, 'owner/demo')
  assert.deepEqual(draft.tags, ['GitHub', 'Go'])
  assert.match(draft.body, /12,345/)
  assert.match(draft.body, /https:\/\/github\.com\/owner\/demo/)
})

test('buildTodoFromLink truncates long titles and attaches safe URL', () => {
  const t = buildTodoFromLink('关注：', 'A'.repeat(100), '测试摘要', 'https://aihot.news/1')
  assert.equal(t.title.length, 80)
  assert.match(t.note, /测试摘要/)
  assert.match(t.note, /https:\/\/aihot\.news\/1/)
})

test('parseQuickTodoCommand parses todo / 待办 prefixes cleanly', () => {
  assert.equal(parseQuickTodoCommand('todo 买牛奶'), '买牛奶')
  assert.equal(parseQuickTodoCommand('TODO: 测试备份功能'), '测试备份功能')
  assert.equal(parseQuickTodoCommand('待办：体验新模型'), '体验新模型')
  assert.equal(parseQuickTodoCommand('todo'), '')
  assert.equal(parseQuickTodoCommand('普通搜索词'), '')
})

test('formatBytesHuman formats byte scales cleanly', () => {
  assert.equal(formatBytesHuman(0), '0 B')
  assert.equal(formatBytesHuman(512), '512 B')
  assert.equal(formatBytesHuman(2048), '2.0 KB')
  assert.equal(formatBytesHuman(5 * 1024 * 1024), '5.0 MB')
})

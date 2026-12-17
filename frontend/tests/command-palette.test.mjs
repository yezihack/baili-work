import assert from 'node:assert/strict'
import test from 'node:test'

import { aliasesForView, rankCommandItems } from '../src/utils/command-palette.js'

test('rankCommandItems matches Chinese, English aliases, multi-token queries, and prefers exact/open hits', () => {
  const items = [
    { id: '1', title: '任务', group: 'TODO', keywords: aliasesForView('todo'), isOpen: false },
    { id: '2', title: '持仓管理', group: '投资管理', keywords: aliasesForView('invest-ledger'), isOpen: true },
    { id: '3', title: '股票市场', group: '投资管理', keywords: aliasesForView('invest-market'), isOpen: false },
    { id: '4', title: '全部笔记', group: '笔记', keywords: aliasesForView('notes'), isOpen: false },
    { id: '5', title: '流量监听', group: '系统工具', keywords: aliasesForView('system-traffic'), isOpen: false },
  ]

  const byAlias = rankCommandItems(items, 'kanban')
  assert.equal(byAlias.length, 1)
  assert.equal(byAlias[0].title, '任务')

  const byTrafficAlias = rankCommandItems(items, 'bandwidth')
  assert.equal(byTrafficAlias.length, 1)
  assert.equal(byTrafficAlias[0].title, '流量监听')

  const byGroup = rankCommandItems(items, '投资')
  assert.equal(byGroup.length, 2)
  assert.equal(byGroup[0].title, '持仓管理')

  const byMultiToken = rankCommandItems(items, 'biji 笔记')
  assert.equal(byMultiToken.length, 1)
  assert.equal(byMultiToken[0].title, '全部笔记')

  assert.equal(rankCommandItems(items, 'nonexistent-xyz').length, 0)
})

import test from 'node:test'
import assert from 'node:assert/strict'

import {
  capTierOf,
  changeColor,
  matchesStockFilters,
  moveTierOf,
  sortStocks,
} from '../src/utils/stock-market.js'

const row = (overrides = {}) => ({
  code: '600000', name: '测试股票', exchange: 'sh', board: 'sh-main', secId: '1.600000',
  price: 10, changePct: 1, fetchedAt: 0, industry: '银行', marketCap: 300e8,
  pe: 5, pb: 0.6, amount: 1e8, turnover: 0.5, listedAt: 19991110, watched: false,
  ...overrides,
})

test('市值档阈值与后端口径一致', () => {
  assert.equal(capTierOf(0), '')
  assert.equal(capTierOf(19e8), 'micro')
  assert.equal(capTierOf(20e8), 'small')
  assert.equal(capTierOf(99e8), 'small')
  assert.equal(capTierOf(100e8), 'mid')
  assert.equal(capTierOf(500e8), 'large')
})

test('涨跌区间按板块涨停阈值判定', () => {
  assert.equal(moveTierOf(9.9, 'sh-main'), 'limit-up')
  assert.equal(moveTierOf(9.9, 'star'), 'big-up')
  assert.equal(moveTierOf(19.9, 'chinext'), 'limit-up')
  assert.equal(moveTierOf(29.9, 'bse'), 'limit-up')
  assert.equal(moveTierOf(-9.9, 'sz-main'), 'limit-down')
  assert.equal(moveTierOf(3, 'sh-main'), 'up')
  assert.equal(moveTierOf(0, 'sh-main'), 'flat')
  assert.equal(moveTierOf(-6, 'sh-main'), 'big-down')
})

test('点击筛选组合：行业、市值、涨跌、关注与关键词', () => {
  const target = row({ industry: '银行', marketCap: 300e8, changePct: 6, watched: true })
  assert.equal(matchesStockFilters(target, { industry: '银行', capTier: 'mid', moveTier: 'big-up' }), true)
  assert.equal(matchesStockFilters(target, { onlyWatched: true }), true)
  assert.equal(matchesStockFilters(target, { onlyWatched: true, industry: '电池' }), false)
  assert.equal(matchesStockFilters(target, { keyword: '600000' }), true)
  assert.equal(matchesStockFilters(target, { keyword: '银行' }), true)
  const unknown = row({ industry: '' })
  assert.equal(matchesStockFilters(unknown, { industry: 'unknown' }), true)
})

test('快捷榜排序与涨红跌绿配色', () => {
  const rows = [
    row({ code: '000001', marketCap: 100e8, amount: 5e8, turnover: 1, listedAt: 20200101 }),
    row({ code: '600000', marketCap: 900e8, amount: 1e8, turnover: 4, listedAt: 20100101 }),
  ]
  assert.equal(sortStocks(rows, 'market-cap-desc')[0].code, '600000')
  assert.equal(sortStocks(rows, 'amount-desc')[0].code, '000001')
  assert.equal(sortStocks(rows, 'turnover-desc')[0].code, '600000')
  assert.equal(sortStocks(rows, 'listed-desc')[0].code, '000001')
  assert.match(changeColor(2.3), /^rgba\(214, 48, 49/)
  assert.match(changeColor(-2.3), /^rgba\(14, 156, 105/)
})

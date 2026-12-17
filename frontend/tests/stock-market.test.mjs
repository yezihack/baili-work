import test from 'node:test'
import assert from 'node:assert/strict'

import {
  capTierOf,
  changeColor,
  changeTone,
  computeKLineIndicators,
  countUserFollowups,
  extractPortfolioStockCodes,
  filterAndPaginateStocks,
  formatAmount,
  formatMoney,
  formatSignedAmount,
  formatSignedPct,
  inflowColor,
  isCNTradingSession,
  isInactiveStock,
  matchesStockFilters,
  moveTierOf,
  normalizeSentimentWeight,
  pickCoreIndices,
  sentimentMeta,
  sortStocks,
  valuationZone,
} from '../src/utils/stock-market.js'

const row = (overrides = {}) => ({
  code: '600000', name: '测试股票', exchange: 'sh', board: 'sh-main', secId: '1.600000',
  price: 10, changePct: 1, fetchedAt: 0, industry: '银行', marketCap: 300e8,
  pe: 5, pb: 0.6, amount: 1e8, turnover: 0.5, listedAt: 19991110, watched: false, inPortfolio: false,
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

test('无行情退市过滤与已持仓筛选兼容旧口径', () => {
  const inactive = row({ code: '600001', name: '邯郸钢铁', price: 0, marketCap: 0 })
  const activeNoPrice = row({ code: '600003', price: 0, marketCap: 120e8 })
  const held = row({ code: '600519', name: '贵州茅台', inPortfolio: true })

  assert.equal(isInactiveStock(inactive), true)
  assert.equal(isInactiveStock(activeNoPrice), false)
  assert.equal(isInactiveStock(held), false)

  // 未显式传 hideInactive 时默认向后兼容不过滤
  assert.equal(matchesStockFilters(inactive, {}), true)
  assert.equal(matchesStockFilters(inactive, { hideInactive: true }), false)
  assert.equal(matchesStockFilters(activeNoPrice, { hideInactive: true }), true)

  assert.equal(matchesStockFilters(held, { onlyPortfolio: true }), true)
  assert.equal(matchesStockFilters(row(), { onlyPortfolio: true }), false)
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
  assert.match(inflowColor(10e8, 20e8), /^rgba\(214, 48, 49/)
  assert.match(inflowColor(-10e8, 20e8), /^rgba\(14, 156, 105/)
  assert.equal(changeTone(1.2), 'up')
  assert.equal(changeTone(-0.5), 'down')
  assert.equal(changeTone(0), 'flat')
})

test('情绪温度与估值分位区间判定', () => {
  assert.equal(normalizeSentimentWeight(0.3), 30)
  assert.equal(normalizeSentimentWeight(0.15), 15)
  assert.equal(normalizeSentimentWeight(30), 30)
  assert.equal(normalizeSentimentWeight(0), 0)

  assert.equal(sentimentMeta(15).level, '冰点')
  assert.equal(sentimentMeta(30).level, '谨慎')
  assert.equal(sentimentMeta(50).level, '震荡')
  assert.equal(sentimentMeta(64).level, '偏暖')
  assert.equal(sentimentMeta(82).level, '过热')

  assert.equal(valuationZone(-1).label, '不适用')
  assert.equal(valuationZone(12).label, '低估')
  assert.equal(valuationZone(38).label, '适中')
  assert.equal(valuationZone(68).label, '偏高')
  assert.equal(valuationZone(91).label, '极高')
})

test('金额与涨跌幅格式化', () => {
  assert.equal(formatAmount(1.485e12), '1.49万亿')
  assert.equal(formatAmount(68.5e8), '68.50亿')
  assert.equal(formatAmount(-12.34e8), '-12.34亿')
  assert.equal(formatAmount(54000), '5.40万')
  assert.equal(formatAmount(0), '0')
  assert.equal(formatSignedAmount(18.6e8), '+18.60亿')
  assert.equal(formatSignedAmount(-6.4e8), '-6.40亿')
  assert.equal(formatMoney(1586.4, 2), '1,586.40')
  assert.equal(formatSignedPct(2.316), '+2.32%')
  assert.equal(formatSignedPct(2.31), '+2.31%')
  assert.equal(formatSignedPct(-0.82), '-0.82%')
  assert.equal(formatSignedPct(0), '0.00%')
})

test('A 股盘中交易时段判断（按 UTC+8 周一至周五 09:15-15:05）', () => {
  // 2026-04-15 是周三
  assert.equal(isCNTradingSession(new Date('2026-04-15T09:15:00+08:00')), true)
  assert.equal(isCNTradingSession(new Date('2026-04-15T14:30:00+08:00')), true)
  assert.equal(isCNTradingSession(new Date('2026-04-15T15:05:00+08:00')), true)
  assert.equal(isCNTradingSession(new Date('2026-04-15T09:14:00+08:00')), false)
  assert.equal(isCNTradingSession(new Date('2026-04-15T15:06:00+08:00')), false)
  // 2026-04-18 是周六，2026-04-19 是周日
  assert.equal(isCNTradingSession(new Date('2026-04-18T10:30:00+08:00')), false)
  assert.equal(isCNTradingSession(new Date('2026-04-19T10:30:00+08:00')), false)
})

test('本地 K 线技术指标计算（MA/MACD/RSI/BOLL）', () => {
  const bars = Array.from({ length: 70 }, (_, i) => ({
    date: `2026-01-${String((i % 28) + 1).padStart(2, '0')}`,
    open: 100 + i * 0.5,
    close: 100 + i * 0.6,
    high: 101 + i * 0.6,
    low: 99 + i * 0.5,
    volume: 10000,
    amount: 1e8,
    amplitude: 2,
    changePct: 0.6,
    turnover: 1,
  }))
  const ind = computeKLineIndicators(bars)
  assert.equal(ind.ma5.length, 70)
  assert.equal(ind.ma5[3], null)
  assert.ok(typeof ind.ma5[4] === 'number')
  assert.equal(ind.ma60[58], null)
  assert.ok(typeof ind.ma60[59] === 'number')
  // 单调上涨序列：MA5 > MA10 > MA20 > MA60，RSI14 应为 100，MACD DIF > 0，BOLL 上轨 > 中轨 > 下轨
  const last = 69
  assert.ok(ind.ma5[last] > ind.ma10[last] && ind.ma10[last] > ind.ma20[last] && ind.ma20[last] > ind.ma60[last])
  assert.equal(ind.rsi14[last], 100)
  assert.ok(ind.dif[last] > 0)
  assert.ok(ind.bollUpper[last] > ind.bollMid[last] && ind.bollMid[last] > ind.bollLower[last])
})

test('持仓代码提取与独立持仓分页不会因前200截断丢失低排名持仓股', () => {
  const holdings = [
    { code: 'sh600519', assetType: 'stock' },
    { code: '600519', assetType: 'stock' },
    { code: 'sz002999', assetType: 'stock' },
    { code: '110011', assetType: 'index' },
    { code: '  ', assetType: 'stock' },
  ]
  assert.deepEqual(extractPortfolioStockCodes(holdings), ['600519', '002999'])

  // 模拟市场里排名第 500 位的冷门持仓股也能通过持仓集合完整筛出并分页
  const heldRows = [
    row({ code: '002999', name: '冷门持仓', exchange: 'sz', board: 'sz-main', amount: 0.1e8, inPortfolio: true }),
    row({ code: '600519', name: '贵州茅台', exchange: 'sh', board: 'sh-main', amount: 60e8, inPortfolio: true }),
    row({ code: '600001', name: '退市空壳', exchange: 'sh', board: 'sh-main', price: 0, marketCap: 0, inPortfolio: true }),
  ]
  const page1 = filterAndPaginateStocks(
    heldRows,
    { onlyPortfolio: true, hideInactive: true },
    'amount-desc',
    1,
    1,
  )
  assert.equal(page1.total, 2)
  assert.equal(page1.rows.length, 1)
  assert.equal(page1.rows[0].code, '600519')

  const page2 = filterAndPaginateStocks(
    heldRows,
    { onlyPortfolio: true, hideInactive: true },
    'amount-desc',
    2,
    1,
  )
  assert.equal(page2.rows[0].code, '002999')
})

test('追问轮次统计仅计 user 消息，与 Go SQL 口径一致', () => {
  assert.equal(countUserFollowups(null), 0)
  assert.equal(countUserFollowups([]), 0)
  assert.equal(
    countUserFollowups([
      { role: 'user' },
      { role: 'assistant' },
    ]),
    1,
  )
  assert.equal(
    countUserFollowups([
      { role: 'user' },
      { role: 'assistant' },
      { role: 'user' },
      { role: 'assistant' },
    ]),
    2,
  )
})

test('核心三指数匹配兼容 Go code/symbol 格式与乱序输入', () => {
  const goShuffled = [
    { code: '000300', symbol: 'sh000300', name: '沪深300' },
    { code: '399006', symbol: 'sz399006', name: '创业板指' },
    { code: '000688', symbol: 'sh000688', name: '科创50' },
    { code: '000001', symbol: 'sh000001', name: '上证指数' },
    { code: '399001', symbol: 'sz399001', name: '深证成指' },
  ]
  assert.deepEqual(
    pickCoreIndices(goShuffled, 3).map((i) => i.name),
    ['上证指数', '深证成指', '创业板指'],
  )

  const previewShuffled = [
    { code: 'sz399006', name: '创业板指' },
    { code: 'sh000001', name: '上证指数' },
    { code: 'sz399001', name: '深证成指' },
  ]
  assert.deepEqual(
    pickCoreIndices(previewShuffled, 3).map((i) => i.name),
    ['上证指数', '深证成指', '创业板指'],
  )
})

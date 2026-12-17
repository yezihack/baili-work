/**
 * 股票市场筛选/排序口径（浏览器预览与图谱共用）。
 * 分类维度与阈值须与 internal/investledger/stockmarket.go 保持一致。
 */

export const CAP_TIERS = [
  { key: 'all', label: '全部市值' },
  { key: 'micro', label: '微盘' },
  { key: 'small', label: '小盘' },
  { key: 'mid', label: '中盘' },
  { key: 'large', label: '大盘' },
]

export const MOVE_TIERS = [
  { key: 'all', label: '全部涨跌' },
  { key: 'limit-up', label: '涨停' },
  { key: 'big-up', label: '大涨' },
  { key: 'up', label: '上涨' },
  { key: 'flat', label: '平盘' },
  { key: 'down', label: '下跌' },
  { key: 'big-down', label: '大跌' },
  { key: 'limit-down', label: '跌停' },
]

export const SORT_OPTIONS = [
  { key: 'code', label: '代码升序' },
  { key: 'name', label: '名称升序' },
  { key: 'industry', label: '行业升序' },
  { key: 'change-desc', label: '涨幅优先' },
  { key: 'change-asc', label: '跌幅优先' },
  { key: 'price-desc', label: '价格优先' },
  { key: 'market-cap-desc', label: '市值优先' },
  { key: 'amount-desc', label: '成交额榜' },
  { key: 'turnover-desc', label: '换手榜' },
  { key: 'listed-desc', label: '新股榜' },
]

const CAP_MICRO = 20e8
const CAP_SMALL = 100e8
const CAP_MID = 500e8

/** 市值档：0 表示行情缺失，不落入任何档位。 */
export function capTierOf(marketCap) {
  const value = Number(marketCap) || 0
  if (value <= 0) return ''
  if (value < CAP_MICRO) return 'micro'
  if (value < CAP_SMALL) return 'small'
  if (value < CAP_MID) return 'mid'
  return 'large'
}

/** 涨跌区间：涨停/跌停按板块阈值判定，与后端 SQL 一致。 */
export function moveTierOf(changePct, board) {
  const value = Number(changePct) || 0
  const limit = board === 'bse' ? 29.8 : board === 'star' || board === 'chinext' ? 19.8 : 9.8
  if (value >= limit) return 'limit-up'
  if (value <= -limit) return 'limit-down'
  if (value >= 5) return 'big-up'
  if (value > 0) return 'up'
  if (value === 0) return 'flat'
  if (value > -5) return 'down'
  return 'big-down'
}

/** 预览模式的本地筛选；真实模式同一口径在后端 SQL 中执行。 */
export function matchesStockFilters(row, filters = {}) {
  const {
    exchange = 'all', board = 'all', industry = 'all', capTier = 'all',
    moveTier = 'all', keyword = '', onlyWatched = false,
  } = filters
  if (exchange !== 'all' && row.exchange !== exchange) return false
  if (board !== 'all' && row.board !== board) return false
  if (industry !== 'all') {
    const actual = row.industry || 'unknown'
    if (actual !== industry) return false
  }
  if (capTier !== 'all' && capTierOf(row.marketCap) !== capTier) return false
  if (moveTier !== 'all' && moveTierOf(row.changePct, row.board) !== moveTier) return false
  if (onlyWatched && !row.watched) return false
  const kw = String(keyword).trim().toLowerCase()
  if (kw && ![row.code, row.name, row.industry || ''].some((v) => String(v).toLowerCase().includes(kw))) return false
  return true
}

export function sortStocks(rows, sortBy, locale = 'zh-CN') {
  const sorted = [...rows]
  switch (sortBy) {
    case 'change-asc': sorted.sort((a, b) => a.changePct - b.changePct || a.code.localeCompare(b.code)); break
    case 'change-desc': sorted.sort((a, b) => b.changePct - a.changePct || a.code.localeCompare(b.code)); break
    case 'name': sorted.sort((a, b) => a.name.localeCompare(b.name, locale)); break
    case 'industry': sorted.sort((a, b) => (a.industry || '').localeCompare(b.industry || '', locale) || a.code.localeCompare(b.code)); break
    case 'price-desc': sorted.sort((a, b) => b.price - a.price || a.code.localeCompare(b.code)); break
    case 'market-cap-desc': sorted.sort((a, b) => b.marketCap - a.marketCap || a.code.localeCompare(b.code)); break
    case 'amount-desc': sorted.sort((a, b) => b.amount - a.amount || a.code.localeCompare(b.code)); break
    case 'turnover-desc': sorted.sort((a, b) => b.turnover - a.turnover || a.code.localeCompare(b.code)); break
    case 'listed-desc': sorted.sort((a, b) => b.listedAt - a.listedAt || a.code.localeCompare(b.code)); break
    default: sorted.sort((a, b) => a.code.localeCompare(b.code))
  }
  return sorted
}

/** 图谱瓦片颜色：涨红跌绿，透明度随幅度增强；无行情用中性灰。 */
export function changeColor(changePct) {
  const value = Number(changePct) || 0
  if (value === 0) return 'rgba(130, 140, 155, 0.35)'
  const alpha = Math.min(0.95, 0.25 + Math.abs(value) / 12)
  return value > 0 ? `rgba(214, 48, 49, ${alpha.toFixed(2)})` : `rgba(14, 156, 105, ${alpha.toFixed(2)})`
}

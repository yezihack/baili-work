/**
 * 股票市场筛选、排序、格式化、情绪/估值映射与本地技术指标工具。
 * 分类维度与阈值须与 internal/investledger/stockmarket.go 及 internal/stockmarket/ 保持一致。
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

/** 判定是否为无行情/已退市空壳标的（price <= 0 且 marketCap <= 0）。 */
export function isInactiveStock(row) {
  const price = Number(row?.price) || 0
  const cap = Number(row?.marketCap) || 0
  return price <= 0 && cap <= 0
}

/** 预览模式的本地筛选；真实模式同一口径在后端 SQL 中执行。 */
export function matchesStockFilters(row, filters = {}) {
  const {
    exchange = 'all',
    board = 'all',
    industry = 'all',
    capTier = 'all',
    moveTier = 'all',
    keyword = '',
    onlyWatched = false,
    onlyPortfolio = false,
    hideInactive = false,
  } = filters
  if (hideInactive && isInactiveStock(row)) return false
  if (exchange !== 'all' && row.exchange !== exchange) return false
  if (board !== 'all' && row.board !== board) return false
  if (industry !== 'all') {
    const actual = row.industry || 'unknown'
    if (actual !== industry) return false
  }
  if (capTier !== 'all' && capTierOf(row.marketCap) !== capTier) return false
  if (moveTier !== 'all' && moveTierOf(row.changePct, row.board) !== moveTier) return false
  if (onlyWatched && !row.watched) return false
  if (onlyPortfolio && !row.inPortfolio) return false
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

/** 从活跃持仓中提取去重后的股票代码（去除 sh/sz/bj 前缀，仅保留 assetType === 'stock'）。 */
export function extractPortfolioStockCodes(holdings) {
  const seen = new Set()
  const codes = []
  for (const item of Array.isArray(holdings) ? holdings : []) {
    if (!item || item.assetType !== 'stock') continue
    const clean = String(item.code || '').trim().replace(/^(sh|sz|bj)(\d{6})$/i, '$2')
    if (!clean || seen.has(clean)) continue
    seen.add(clean)
    codes.push(clean)
  }
  return codes
}

/** 对股票集合应用统一筛选、排序与分页（预览模式及 Wails 持仓集合复用）。 */
export function filterAndPaginateStocks(rows, filters = {}, sortBy = 'code', page = 1, pageSize = 50, locale = 'zh-CN') {
  const safePage = Math.max(1, Math.floor(Number(page) || 1))
  const safeSize = Math.max(1, Math.floor(Number(pageSize) || 50))
  const list = Array.isArray(rows) ? rows : []
  const matched = sortStocks(list.filter((row) => matchesStockFilters(row, filters)), sortBy, locale)
  return {
    rows: matched.slice((safePage - 1) * safeSize, safePage * safeSize),
    total: matched.length,
    page: safePage,
    pageSize: safeSize,
  }
}

/** 统计追问轮次：与 Go SQL（role = 'user'）保持 1:1 一致，避免把助手回复计入造成双倍计数。 */
export function countUserFollowups(followups) {
  return (Array.isArray(followups) ? followups : []).filter((item) => item?.role === 'user').length
}

const CORE_INDEX_SLOTS = [
  ['sh000001', '000001'],
  ['sz399001', '399001'],
  ['sz399006', '399006'],
]

/**
 * 选出核心三大指数（上证 / 深证 / 创业板）：
 * 同时兼容 Go 返回的 { code: '000001', symbol: 'sh000001' } 与预览样例 { code: 'sh000001' }，
 * 不依赖切片顺序；不足 count 时按原序补齐且不重复。
 */
export function pickCoreIndices(indices, count = 3) {
  const list = Array.isArray(indices) ? indices : []
  if (list.length === 0 || count <= 0) return []
  const picked = []
  const used = new Set()
  for (const [sym, bare] of CORE_INDEX_SLOTS) {
    if (picked.length >= count) break
    const idx = list.findIndex((item, i) => {
      if (used.has(i) || !item) return false
      const itemSymbol = String(item.symbol || '').toLowerCase()
      const itemCode = String(item.code || '').toLowerCase()
      return itemSymbol === sym || itemCode === sym || itemCode === bare
    })
    if (idx !== -1) {
      used.add(idx)
      picked.push(list[idx])
    }
  }
  for (let i = 0; i < list.length && picked.length < count; i++) {
    if (!used.has(i)) {
      used.add(i)
      picked.push(list[i])
    }
  }
  return picked
}

/** 图谱瓦片颜色：涨红跌绿，透明度随幅度增强；无行情用中性灰。 */
export function changeColor(changePct) {
  const value = Number(changePct) || 0
  if (value === 0) return 'rgba(130, 140, 155, 0.35)'
  const alpha = Math.min(0.95, 0.25 + Math.abs(value) / 12)
  return value > 0 ? `rgba(214, 48, 49, ${alpha.toFixed(2)})` : `rgba(14, 156, 105, ${alpha.toFixed(2)})`
}

/** 主力资金净流入热力色：净流入红，净流出绿，0 为中性灰。 */
export function inflowColor(netInflow, maxAbs = 20e8) {
  const value = Number(netInflow) || 0
  if (value === 0) return 'rgba(130, 140, 155, 0.35)'
  const denom = Math.max(1, Number(maxAbs) || 20e8)
  const alpha = Math.min(0.95, 0.25 + (Math.abs(value) / denom) * 0.7)
  return value > 0 ? `rgba(214, 48, 49, ${alpha.toFixed(2)})` : `rgba(14, 156, 105, ${alpha.toFixed(2)})`
}

/** A 股涨跌语义类名（涨红跌绿平中性）。 */
export function changeTone(value) {
  const n = Number(value)
  if (!Number.isFinite(n) || n === 0) return 'flat'
  return n > 0 ? 'up' : 'down'
}

/** 情绪因子权重归一化：兼容后端 0-1 小数（如 0.30）与 0-100 百分比（如 30），统一返回 0-100 整数。 */
export function normalizeSentimentWeight(weight) {
  const w = Number(weight)
  if (!Number.isFinite(w) || w <= 0) return 0
  return w <= 1 ? Math.round(w * 100) : Math.round(w)
}

/** 情绪温度计分段与语义配色（与后端 internal/stockmarket/sentiment.go 口径一致）。 */
export function sentimentMeta(score) {
  const s = Math.max(0, Math.min(100, Number(score) || 0))
  if (s < 25) {
    return { level: '冰点', key: 'freezing', color: '#0ea5e9', bg: 'rgba(14, 165, 233, 0.14)' }
  }
  if (s < 42) {
    return { level: '谨慎', key: 'cautious', color: '#22c55e', bg: 'rgba(34, 197, 94, 0.14)' }
  }
  if (s < 58) {
    return { level: '震荡', key: 'neutral', color: '#94a3b8', bg: 'rgba(148, 163, 184, 0.16)' }
  }
  if (s < 75) {
    return { level: '偏暖', key: 'warm', color: '#f59e0b', bg: 'rgba(245, 158, 11, 0.16)' }
  }
  return { level: '过热', key: 'hot', color: '#f0556b', bg: 'rgba(240, 85, 107, 0.16)' }
}

/** 估值历史分位区间判定（0–100；负值或非法值为不适用）。 */
export function valuationZone(pct) {
  const n = Number(pct)
  if (!Number.isFinite(n) || n < 0) {
    return { label: '不适用', key: 'na', color: '#94a3b8', bg: 'rgba(148, 163, 184, 0.14)' }
  }
  if (n <= 20) {
    return { label: '低估', key: 'low', color: '#22c55e', bg: 'rgba(34, 197, 94, 0.14)' }
  }
  if (n <= 50) {
    return { label: '适中', key: 'fair', color: '#0ea5e9', bg: 'rgba(14, 165, 233, 0.14)' }
  }
  if (n <= 80) {
    return { label: '偏高', key: 'high', color: '#f59e0b', bg: 'rgba(245, 158, 11, 0.16)' }
  }
  return { label: '极高', key: 'extreme', color: '#f0556b', bg: 'rgba(240, 85, 107, 0.16)' }
}

/** 金额紧凑格式化（万亿 / 亿 / 万 / 元），支持负数。 */
export function formatAmount(value, digits = 2) {
  const n = Number(value)
  if (!Number.isFinite(n) || n === 0) return '0'
  const sign = n < 0 ? '-' : ''
  const abs = Math.abs(n)
  if (abs >= 1e12) return `${sign}${(abs / 1e12).toFixed(digits)}万亿`
  if (abs >= 1e8) return `${sign}${(abs / 1e8).toFixed(digits)}亿`
  if (abs >= 1e4) return `${sign}${(abs / 1e4).toFixed(digits)}万`
  return `${sign}${abs.toFixed(0)}`
}

/** 带符号金额格式化（资金流展示用，如 +12.35亿 / -4.82亿）。 */
export function formatSignedAmount(value, digits = 2) {
  const n = Number(value)
  if (!Number.isFinite(n) || n === 0) return '0'
  const prefix = n > 0 ? '+' : ''
  return `${prefix}${formatAmount(n, digits)}`
}

/** 价格 / 数值千分位格式化。 */
export function formatMoney(value, digits = 2) {
  const n = Number(value)
  if (!Number.isFinite(n)) return '—'
  return n.toLocaleString('zh-CN', {
    minimumFractionDigits: digits,
    maximumFractionDigits: digits,
  })
}

/** 带符号百分比格式化（如 +2.31% / -0.82% / 0.00%）。 */
export function formatSignedPct(value, digits = 2) {
  const n = Number(value)
  if (!Number.isFinite(n)) return '—'
  const prefix = n > 0 ? '+' : ''
  return `${prefix}${n.toFixed(digits)}%`
}

/**
 * 判断给定时间是否处于 A 股盘中交易窗口（北京时间 周一至周五 09:15–15:05）。
 * 统一以 UTC+8 计算，不依赖宿主机本地时区。
 */
export function isCNTradingSession(date = new Date()) {
  const d = date instanceof Date ? date : new Date(date)
  if (Number.isNaN(d.getTime())) return false
  const bjMs = d.getTime() + 8 * 3600 * 1000
  const bj = new Date(bjMs)
  const day = bj.getUTCDay()
  if (day === 0 || day === 6) return false
  const mins = bj.getUTCHours() * 60 + bj.getUTCMinutes()
  return mins >= 9 * 60 + 15 && mins <= 15 * 60 + 5
}

const round3 = (v) => Math.round(v * 1000) / 1000

/**
 * 纯前端确定性计算 K 线技术指标序列（MA5/10/20/60、MACD(12,26,9)、RSI14、BOLL(20,2)）。
 * 当后端仅返回 KLineBar[] 时，前端 K 线图面板可直接调用此函数绘制叠加线与副图。
 */
export function computeKLineIndicators(bars) {
  const list = Array.isArray(bars) ? bars : []
  const closes = list.map((b) => Number(b?.close) || 0)
  const n = closes.length

  const sma = (period) => {
    const out = new Array(n).fill(null)
    let sum = 0
    for (let i = 0; i < n; i++) {
      sum += closes[i]
      if (i >= period) sum -= closes[i - period]
      if (i >= period - 1) out[i] = round3(sum / period)
    }
    return out
  }

  const ma5 = sma(5)
  const ma10 = sma(10)
  const ma20 = sma(20)
  const ma60 = sma(60)

  // MACD(12, 26, 9)
  const dif = new Array(n).fill(null)
  const dea = new Array(n).fill(null)
  const macdHist = new Array(n).fill(null)
  if (n > 0) {
    let ema12 = closes[0]
    let ema26 = closes[0]
    let deaVal = 0
    for (let i = 0; i < n; i++) {
      const c = closes[i]
      ema12 = i === 0 ? c : ema12 * (11 / 13) + c * (2 / 13)
      ema26 = i === 0 ? c : ema26 * (25 / 27) + c * (2 / 27)
      const d = ema12 - ema26
      deaVal = i === 0 ? d : deaVal * (8 / 10) + d * (2 / 10)
      dif[i] = round3(d)
      dea[i] = round3(deaVal)
      macdHist[i] = round3((d - deaVal) * 2)
    }
  }

  // RSI(14) Wilder 平滑
  const rsi14 = new Array(n).fill(null)
  const rsiPeriod = 14
  if (n > rsiPeriod) {
    let gainSum = 0
    let lossSum = 0
    for (let i = 1; i <= rsiPeriod; i++) {
      const diff = closes[i] - closes[i - 1]
      if (diff >= 0) gainSum += diff
      else lossSum -= diff
    }
    let avgGain = gainSum / rsiPeriod
    let avgLoss = lossSum / rsiPeriod
    rsi14[rsiPeriod] = round3(avgLoss === 0 ? 100 : 100 - 100 / (1 + avgGain / avgLoss))
    for (let i = rsiPeriod + 1; i < n; i++) {
      const diff = closes[i] - closes[i - 1]
      const gain = diff > 0 ? diff : 0
      const loss = diff < 0 ? -diff : 0
      avgGain = (avgGain * (rsiPeriod - 1) + gain) / rsiPeriod
      avgLoss = (avgLoss * (rsiPeriod - 1) + loss) / rsiPeriod
      rsi14[i] = round3(avgLoss === 0 ? 100 : 100 - 100 / (1 + avgGain / avgLoss))
    }
  }

  // BOLL(20, 2)
  const bollUpper = new Array(n).fill(null)
  const bollMid = new Array(n).fill(null)
  const bollLower = new Array(n).fill(null)
  const bollPeriod = 20
  for (let i = bollPeriod - 1; i < n; i++) {
    let sum = 0
    for (let j = i - bollPeriod + 1; j <= i; j++) sum += closes[j]
    const mean = sum / bollPeriod
    let varSum = 0
    for (let j = i - bollPeriod + 1; j <= i; j++) {
      const d = closes[j] - mean
      varSum += d * d
    }
    const std = Math.sqrt(varSum / bollPeriod)
    bollMid[i] = round3(mean)
    bollUpper[i] = round3(mean + 2 * std)
    bollLower[i] = round3(mean - 2 * std)
  }

  return {
    ma5,
    ma10,
    ma20,
    ma60,
    dif,
    dea,
    macdHist,
    rsi14,
    bollUpper,
    bollMid,
    bollLower,
  }
}

/**
 * 股票市场数据层：Wails 运行时走 Go 后端，浏览器预览用本地样例数据。
 * 预览模式不抓取行情，只用于界面调试；真实清单始终缓存在工作台库。
 */
import {
  StockMarketHoldingPrefill as GoHoldingPrefill,
  StockMarketIndustries as GoIndustries,
  StockMarketIndustryStocks as GoIndustryStocks,
  StockMarketDetail as GoDetail,
  StockMarketList as GoList,
  StockMarketOverview as GoOverview,
  StockMarketRefresh as GoRefresh,
  StockMarketWatchlist as GoWatchlist,
  StockMarketWatchSet as GoWatchSet,
} from '../../wailsjs/go/app/App'
import { isWailsRuntime } from '@/api/backend'
import { getDateLocale, t } from '@/i18n'
import {
  matchesStockFilters,
  sortStocks,
  type StockMarketFilters,
} from '@/utils/stock-market'
import {
  STOCK_BOARDS,
  STOCK_EXCHANGES,
  STOCK_INDUSTRY_UNKNOWN_LABEL,
  type StockHoldingPrefill,
  type StockIndustryGroup,
  type StockMarketListResult,
  type StockMarketOverview,
  type StockMarketRefreshResult,
  type StockRow,
} from '@/types/stockMarket'

const PREVIEW_KEY = 'bailiwork.stock-market-preview-v1'
const PREVIEW_WATCH_KEY = 'bailiwork.stock-market-watchlist-v1'

const PREVIEW_ROWS: StockRow[] = [
  { code: '600000', name: '浦发银行', exchange: 'sh', board: 'sh-main', secId: '1.600000', price: 10.52, changePct: 1.25, fetchedAt: 0, industry: '银行', marketCap: 3100e8, pe: 5.2, pb: 0.55, amount: 8.2e8, turnover: 0.32, listedAt: 19991110, watched: false },
  { code: '601398', name: '工商银行', exchange: 'sh', board: 'sh-main', secId: '1.601398', price: 7.31, changePct: 0.41, fetchedAt: 0, industry: '银行', marketCap: 26000e8, pe: 6.1, pb: 0.62, amount: 12.5e8, turnover: 0.18, listedAt: 20061027, watched: false },
  { code: '688001', name: '华兴源创', exchange: 'sh', board: 'star', secId: '1.688001', price: 30.18, changePct: -0.82, fetchedAt: 0, industry: '半导体', marketCap: 135e8, pe: 48.2, pb: 3.1, amount: 2.4e8, turnover: 1.42, listedAt: 20190722, watched: false },
  { code: '688981', name: '中芯国际', exchange: 'sh', board: 'star', secId: '1.688981', price: 92.6, changePct: 2.14, fetchedAt: 0, industry: '半导体', marketCap: 7300e8, pe: 88.5, pb: 5.4, amount: 36.8e8, turnover: 1.06, listedAt: 20200716, watched: false },
  { code: '000001', name: '平安银行', exchange: 'sz', board: 'sz-main', secId: '0.000001', price: 12.04, changePct: 0.52, fetchedAt: 0, industry: '银行', marketCap: 2340e8, pe: 5.8, pb: 0.61, amount: 10.3e8, turnover: 0.44, listedAt: 19910403, watched: false },
  { code: '000858', name: '五粮液', exchange: 'sz', board: 'sz-main', secId: '0.000858', price: 128.9, changePct: -1.16, fetchedAt: 0, industry: '酿酒', marketCap: 5000e8, pe: 17.3, pb: 4.2, amount: 25.6e8, turnover: 0.51, listedAt: 19980427, watched: false },
  { code: '300750', name: '宁德时代', exchange: 'sz', board: 'chinext', secId: '0.300750', price: 201.35, changePct: 2.31, fetchedAt: 0, industry: '电池', marketCap: 8900e8, pe: 24.6, pb: 4.8, amount: 78.2e8, turnover: 0.94, listedAt: 20180611, watched: false },
  { code: '300059', name: '东方财富', exchange: 'sz', board: 'chinext', secId: '0.300059', price: 22.17, changePct: -0.34, fetchedAt: 0, industry: '证券', marketCap: 3500e8, pe: 28.1, pb: 3.7, amount: 42.1e8, turnover: 1.31, listedAt: 20100319, watched: false },
  { code: '920319', name: '天广实', exchange: 'bj', board: 'bse', secId: '0.920319', price: 80.37, changePct: 29.9, fetchedAt: 0, industry: '生物制品', marketCap: 96e8, pe: 62.4, pb: 6.2, amount: 4.6e8, turnover: 5.1, listedAt: 20230321, watched: false },
  { code: '830001', name: '国电科环', exchange: 'bj', board: 'bse', secId: '0.830001', price: 5.62, changePct: 0.88, fetchedAt: 0, industry: '', marketCap: 12e8, pe: 0, pb: 0, amount: 0.3e8, turnover: 0.6, listedAt: 20140211, watched: false },
]

function previewWatchCodes(): string[] {
  try {
    const raw = localStorage.getItem(PREVIEW_WATCH_KEY)
    const codes = raw ? JSON.parse(raw) : []
    return Array.isArray(codes) ? codes.filter((v): v is string => typeof v === 'string') : []
  } catch {
    return []
  }
}

function normalizePreviewRow(row: Partial<StockRow>, watched: Set<string>): StockRow {
  const base: StockRow = {
    code: '', name: '', exchange: '', board: '', secId: '', price: 0, changePct: 0,
    fetchedAt: 0, industry: '', marketCap: 0, pe: 0, pb: 0, amount: 0, turnover: 0,
    listedAt: 0, watched: false,
    ...row,
  }
  return { ...base, watched: watched.has(base.code) }
}

function previewRows(): StockRow[] {
  const watched = new Set(previewWatchCodes())
  try {
    const raw = localStorage.getItem(PREVIEW_KEY)
    if (raw) {
      const rows = JSON.parse(raw) as Partial<StockRow>[]
      if (Array.isArray(rows) && rows.length > 0) return rows.map((row) => normalizePreviewRow(row, watched))
    }
  } catch {
    // 预览数据损坏时回退到内置样例
  }
  localStorage.setItem(PREVIEW_KEY, JSON.stringify(PREVIEW_ROWS))
  return PREVIEW_ROWS.map((row) => normalizePreviewRow(row, watched))
}

export async function loadStockMarketOverview(): Promise<StockMarketOverview> {
  if (isWailsRuntime()) return (await GoOverview()) as unknown as StockMarketOverview
  const rows = previewRows()
  return {
    total: rows.length,
    fetchedAt: Math.floor(Date.now() / 1000),
    hasCache: true,
    exchanges: STOCK_EXCHANGES.filter((e) => e.key !== 'all').map((e) => ({
      key: e.key, name: e.name, count: rows.filter((r) => r.exchange === e.key).length,
    })),
    boards: STOCK_BOARDS.filter((b) => b.key !== 'all').map((b) => ({
      key: b.key, name: b.name, exchange: b.exchange, count: rows.filter((r) => r.board === b.key).length,
    })),
  }
}

export async function listStocks(
  exchange: string, board: string, industry: string, capTier: string, moveTier: string,
  keyword: string, sortBy: string, onlyWatched: boolean, page: number, pageSize: number,
): Promise<StockMarketListResult> {
  if (isWailsRuntime()) {
    return (await GoList(exchange, board, industry, capTier, moveTier, keyword, sortBy, onlyWatched, page, pageSize)) as unknown as StockMarketListResult
  }
  const filters: StockMarketFilters = { exchange, board, industry, capTier, moveTier, keyword, onlyWatched }
  const matched = sortStocks(previewRows().filter((row) => matchesStockFilters(row, filters)), sortBy, getDateLocale())
  return {
    rows: matched.slice((page - 1) * pageSize, page * pageSize),
    total: matched.length,
    page,
    pageSize,
    fetchedAt: Math.floor(Date.now() / 1000),
  }
}

export async function loadStockDetail(code: string): Promise<StockRow> {
  if (isWailsRuntime()) return (await GoDetail(code)) as unknown as StockRow
  const row = previewRows().find((r) => r.code === code)
  if (!row) throw new Error(t('stock.preview.notFound', { code }))
  return row
}

export async function loadStockIndustries(exchange: string, board: string, onlyWatched: boolean): Promise<StockIndustryGroup[]> {
  if (isWailsRuntime()) {
    return (await GoIndustries(exchange, board, onlyWatched)) as unknown as StockIndustryGroup[]
  }
  const rows = previewRows().filter((row) => matchesStockFilters(row, { exchange, board, onlyWatched }))
  const map = new Map<string, StockIndustryGroup>()
  for (const row of rows) {
    const name = row.industry || STOCK_INDUSTRY_UNKNOWN_LABEL
    const group = map.get(name) || { name, count: 0, avgChange: 0, marketCap: 0 }
    group.count += 1
    group.avgChange += row.changePct
    group.marketCap += row.marketCap
    map.set(name, group)
  }
  return [...map.values()]
    .map((group) => ({ ...group, avgChange: group.avgChange / group.count }))
    .sort((a, b) => b.count - a.count || a.name.localeCompare(b.name, getDateLocale()))
}

export async function loadIndustryStocks(
  industry: string, exchange: string, board: string, onlyWatched: boolean, limit: number,
): Promise<StockRow[]> {
  if (isWailsRuntime()) {
    return (await GoIndustryStocks(industry, exchange, board, onlyWatched, limit)) as unknown as StockRow[]
  }
  return sortStocks(
    previewRows().filter((row) => matchesStockFilters(row, { exchange, board, industry, onlyWatched })),
    'market-cap-desc',
    getDateLocale(),
  ).slice(0, limit)
}

export async function loadWatchlist(): Promise<string[]> {
  if (isWailsRuntime()) return (await GoWatchlist()) as unknown as string[]
  return previewWatchCodes()
}

export async function setWatch(code: string, watched: boolean): Promise<void> {
  if (isWailsRuntime()) {
    await GoWatchSet(code, watched)
    return
  }
  const codes = new Set(previewWatchCodes())
  if (watched) codes.add(code)
  else codes.delete(code)
  localStorage.setItem(PREVIEW_WATCH_KEY, JSON.stringify([...codes]))
}

export async function refreshStocks(): Promise<StockMarketRefreshResult> {
  if (isWailsRuntime()) return (await GoRefresh()) as unknown as StockMarketRefreshResult
  const rows = previewRows()
  return {
    total: rows.length,
    fetchedAt: Math.floor(Date.now() / 1000),
    boards: STOCK_BOARDS.filter((b) => b.key !== 'all').map((b) => ({
      key: b.key, name: b.name, exchange: b.exchange, count: rows.filter((r) => r.board === b.key).length,
    })),
    message: t('stock.preview.refreshNotice'),
  }
}

export async function prefillForHolding(code: string): Promise<StockHoldingPrefill> {
  if (isWailsRuntime()) {
    return (await GoHoldingPrefill(code)) as unknown as StockHoldingPrefill
  }
  const row = previewRows().find((r) => r.code === code)
  if (!row) throw new Error(t('stock.preview.notFound', { code }))
  return { code: row.code, name: row.name, assetType: 'stock', nav: row.price }
}

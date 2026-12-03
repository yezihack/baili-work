/**
 * 股票市场数据层：Wails 运行时走 Go 后端，浏览器预览用本地样例数据。
 * 预览模式不抓取行情，只用于界面调试；真实清单始终缓存在工作台库。
 */
import {
  StockMarketHoldingPrefill,
  StockMarketList,
  StockMarketOverview as GoStockMarketOverview,
  StockMarketRefresh,
} from '../../wailsjs/go/app/App'
import { isWailsRuntime } from '@/api/backend'
import {
  STOCK_BOARDS,
  STOCK_EXCHANGES,
  type StockHoldingPrefill,
  type StockMarketListResult,
  type StockMarketOverview,
  type StockMarketRefreshResult,
  type StockRow,
} from '@/types/stockMarket'

const PREVIEW_KEY = 'bailiwork.stock-market-preview-v1'

const PREVIEW_ROWS: StockRow[] = [
  { code: '600000', name: '浦发银行', exchange: 'sh', board: 'sh-main', secId: '1.600000', price: 10.52, changePct: 1.25, fetchedAt: 0 },
  { code: '601398', name: '工商银行', exchange: 'sh', board: 'sh-main', secId: '1.601398', price: 7.31, changePct: 0.41, fetchedAt: 0 },
  { code: '688001', name: '华兴源创', exchange: 'sh', board: 'star', secId: '1.688001', price: 30.18, changePct: -0.82, fetchedAt: 0 },
  { code: '688981', name: '中芯国际', exchange: 'sh', board: 'star', secId: '1.688981', price: 92.6, changePct: 2.14, fetchedAt: 0 },
  { code: '000001', name: '平安银行', exchange: 'sz', board: 'sz-main', secId: '0.000001', price: 12.04, changePct: 0.52, fetchedAt: 0 },
  { code: '000858', name: '五粮液', exchange: 'sz', board: 'sz-main', secId: '0.000858', price: 128.9, changePct: -1.16, fetchedAt: 0 },
  { code: '300750', name: '宁德时代', exchange: 'sz', board: 'chinext', secId: '0.300750', price: 201.35, changePct: 2.31, fetchedAt: 0 },
  { code: '300059', name: '东方财富', exchange: 'sz', board: 'chinext', secId: '0.300059', price: 22.17, changePct: -0.34, fetchedAt: 0 },
  { code: '920319', name: '天广实', exchange: 'bj', board: 'bse', secId: '0.920319', price: 80.37, changePct: 44.42, fetchedAt: 0 },
  { code: '830001', name: '国电科环', exchange: 'bj', board: 'bse', secId: '0.830001', price: 5.62, changePct: 0.88, fetchedAt: 0 },
]

function previewRows(): StockRow[] {
  try {
    const raw = localStorage.getItem(PREVIEW_KEY)
    if (raw) {
      const rows = JSON.parse(raw) as StockRow[]
      if (Array.isArray(rows) && rows.length > 0) return rows
    }
  } catch {
    // 预览数据损坏时回退到内置样例
  }
  localStorage.setItem(PREVIEW_KEY, JSON.stringify(PREVIEW_ROWS))
  return PREVIEW_ROWS
}

function match(row: StockRow, exchange: string, board: string, keyword: string): boolean {
  if (exchange && exchange !== 'all' && row.exchange !== exchange) return false
  if (board && board !== 'all' && row.board !== board) return false
  const kw = keyword.trim().toLowerCase()
  return !kw || row.code.includes(kw) || row.name.toLowerCase().includes(kw)
}

function sortRows(rows: StockRow[], sortBy: string): StockRow[] {
  const sorted = [...rows]
  switch (sortBy) {
    case 'change-asc': sorted.sort((a, b) => a.changePct - b.changePct || a.code.localeCompare(b.code)); break
    case 'change-desc': sorted.sort((a, b) => b.changePct - a.changePct || a.code.localeCompare(b.code)); break
    case 'name': sorted.sort((a, b) => a.name.localeCompare(b.name, 'zh-CN')); break
    case 'price-desc': sorted.sort((a, b) => b.price - a.price || a.code.localeCompare(b.code)); break
    default: sorted.sort((a, b) => a.code.localeCompare(b.code))
  }
  return sorted
}

export async function loadStockMarketOverview(): Promise<StockMarketOverview> {
  if (isWailsRuntime()) return (await GoStockMarketOverview()) as unknown as StockMarketOverview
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
  exchange: string, board: string, keyword: string, sortBy: string, page: number, pageSize: number,
): Promise<StockMarketListResult> {
  if (isWailsRuntime()) {
    return (await StockMarketList(exchange, board, keyword, sortBy, page, pageSize)) as unknown as StockMarketListResult
  }
  const matched = sortRows(previewRows().filter((r) => match(r, exchange, board, keyword)), sortBy)
  return {
    rows: matched.slice((page - 1) * pageSize, page * pageSize),
    total: matched.length,
    page,
    pageSize,
    fetchedAt: Math.floor(Date.now() / 1000),
  }
}

export async function refreshStocks(): Promise<StockMarketRefreshResult> {
  if (isWailsRuntime()) return (await StockMarketRefresh()) as unknown as StockMarketRefreshResult
  const rows = previewRows()
  return {
    total: rows.length,
    fetchedAt: Math.floor(Date.now() / 1000),
    boards: STOCK_BOARDS.filter((b) => b.key !== 'all').map((b) => ({
      key: b.key, name: b.name, exchange: b.exchange, count: rows.filter((r) => r.board === b.key).length,
    })),
    message: '浏览器预览模式不抓取行情，仅展示内置样例。',
  }
}

export async function prefillForHolding(code: string): Promise<StockHoldingPrefill> {
  if (isWailsRuntime()) {
    return (await StockMarketHoldingPrefill(code)) as unknown as StockHoldingPrefill
  }
  const row = previewRows().find((r) => r.code === code)
  if (!row) throw new Error(`预览数据中没有股票 ${code}`)
  return { code: row.code, name: row.name, assetType: 'stock', nav: row.price }
}

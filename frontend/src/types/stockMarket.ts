/** 股票市场：按交易所与板块分类的在市 A 股清单。 */

export interface StockRow {
  code: string
  name: string
  exchange: string
  board: string
  secId: string
  price: number
  changePct: number
  fetchedAt: number
}

export interface StockExchangeCount {
  key: string
  name: string
  count: number
}

export interface StockBoardCount {
  key: string
  name: string
  exchange: string
  count: number
}

export interface StockMarketOverview {
  total: number
  fetchedAt: number
  hasCache: boolean
  exchanges: StockExchangeCount[]
  boards: StockBoardCount[]
}

export interface StockMarketListResult {
  rows: StockRow[]
  total: number
  page: number
  pageSize: number
  fetchedAt: number
}

export interface StockMarketRefreshResult {
  total: number
  fetchedAt: number
  boards: StockBoardCount[]
  message?: string
}

export interface StockHoldingPrefill {
  code: string
  name: string
  assetType: string
  nav: number
}

/** 一级分类：国内三大交易所。 */
export const STOCK_EXCHANGES = [
  { key: 'all', name: '全部' },
  { key: 'sh', name: '上交所' },
  { key: 'sz', name: '深交所' },
  { key: 'bj', name: '北交所' },
] as const

/** 二级分类：交易所下的市场板块。 */
export const STOCK_BOARDS = [
  { key: 'all', name: '全部板块', exchange: '' },
  { key: 'sh-main', name: '上交所主板', exchange: 'sh' },
  { key: 'star', name: '科创板', exchange: 'sh' },
  { key: 'sz-main', name: '深交所主板', exchange: 'sz' },
  { key: 'chinext', name: '创业板', exchange: 'sz' },
  { key: 'bse', name: '北交所', exchange: 'bj' },
] as const

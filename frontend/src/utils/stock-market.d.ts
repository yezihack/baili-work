import type { IndexQuote, KLineBar, StockAIFollowup, StockRow, TechnicalSeries } from '@/types/stockMarket'

export interface StockMarketFilters {
  exchange?: string
  board?: string
  industry?: string
  capTier?: string
  moveTier?: string
  keyword?: string
  onlyWatched?: boolean
  onlyPortfolio?: boolean
  hideInactive?: boolean
}

export interface SentimentMetaInfo {
  level: string
  key: 'freezing' | 'cautious' | 'neutral' | 'warm' | 'hot'
  color: string
  bg: string
}

export interface ValuationZoneInfo {
  label: string
  key: 'na' | 'low' | 'fair' | 'high' | 'extreme'
  color: string
  bg: string
}

export declare const CAP_TIERS: ReadonlyArray<{ key: string; label: string }>
export declare const MOVE_TIERS: ReadonlyArray<{ key: string; label: string }>
export declare const SORT_OPTIONS: ReadonlyArray<{ key: string; label: string }>

export declare function capTierOf(marketCap: number): string
export declare function moveTierOf(changePct: number, board: string): string
export declare function isInactiveStock(row: Pick<StockRow, 'price' | 'marketCap'>): boolean
export declare function matchesStockFilters(row: StockRow, filters?: StockMarketFilters): boolean
export declare function sortStocks(rows: StockRow[], sortBy: string, locale?: string): StockRow[]
export declare function extractPortfolioStockCodes(
  holdings: ReadonlyArray<{ code?: string; assetType?: string }> | null | undefined,
): string[]
export declare function filterAndPaginateStocks(
  rows: StockRow[],
  filters?: StockMarketFilters,
  sortBy?: string,
  page?: number,
  pageSize?: number,
  locale?: string,
): { rows: StockRow[]; total: number; page: number; pageSize: number }
export declare function countUserFollowups(
  followups: ReadonlyArray<Pick<StockAIFollowup, 'role'>> | null | undefined,
): number
export declare function pickCoreIndices(indices: IndexQuote[] | null | undefined, count?: number): IndexQuote[]
export declare function changeColor(changePct: number): string
export declare function inflowColor(netInflow: number, maxAbs?: number): string
export declare function changeTone(value: number): 'up' | 'down' | 'flat'
export declare function normalizeSentimentWeight(weight: number): number
export declare function sentimentMeta(score: number): SentimentMetaInfo
export declare function valuationZone(pct: number): ValuationZoneInfo
export declare function formatAmount(value: number, digits?: number): string
export declare function formatSignedAmount(value: number, digits?: number): string
export declare function formatMoney(value: number, digits?: number): string
export declare function formatSignedPct(value: number, digits?: number): string
export declare function isCNTradingSession(date?: Date | number | string): boolean
export declare function computeKLineIndicators(bars: KLineBar[]): TechnicalSeries

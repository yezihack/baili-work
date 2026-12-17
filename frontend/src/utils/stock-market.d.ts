import type { StockRow } from '@/types/stockMarket'

export interface StockMarketFilters {
  exchange?: string
  board?: string
  industry?: string
  capTier?: string
  moveTier?: string
  keyword?: string
  onlyWatched?: boolean
}

export declare const CAP_TIERS: ReadonlyArray<{ key: string; label: string }>
export declare const MOVE_TIERS: ReadonlyArray<{ key: string; label: string }>
export declare const SORT_OPTIONS: ReadonlyArray<{ key: string; label: string }>

export declare function capTierOf(marketCap: number): string
export declare function moveTierOf(changePct: number, board: string): string
export declare function matchesStockFilters(row: StockRow, filters?: StockMarketFilters): boolean
export declare function sortStocks(rows: StockRow[], sortBy: string, locale?: string): StockRow[]
export declare function changeColor(changePct: number): string

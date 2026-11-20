/** 与 Go 侧 internal/investledger 的输出模型对应（字段名保持 camelCase）。 */

export type AssetType = 'index' | 'bond' | 'money' | 'fof' | 'qdii' | 'stock' | 'mixed' | 'other'

export const ASSET_TYPES: { value: AssetType; label: string }[] = [
  { value: 'index', label: '指数' },
  { value: 'bond', label: '债券' },
  { value: 'money', label: '货币' },
  { value: 'fof', label: 'FOF' },
  { value: 'qdii', label: 'QDII' },
  { value: 'stock', label: '股票' },
  { value: 'mixed', label: '混合' },
  { value: 'other', label: '其他' },
]

export const PLATFORM_PRESETS = ['天天基金', '支付宝', '同花顺', '且慢', '银行', '券商', '其他']

export interface AssetLookup {
  code: string
  name: string
  assetType: string
  nav: number
  navDate: string
  source: string
}

export interface HoldingInput {
  platform: string
  code: string
  name: string
  assetType: AssetType | string
  buyDate: string
  principal: number
  shares: number
  shareBasis: 'nav' | 'cost' | string
  currentBalance: number
  nav: number
  note: string
}

export interface Summary {
  id: number
  platform: string
  code: string
  name: string
  assetType: string
  assetTypeLabel: string
  buyDate: string
  principal: number
  shares: number
  shareBasis: 'nav' | 'cost' | string
  currentBalance: number
  nav: number
  navDate: string
  dailyProfit: number
  totalProfit: number
  profitRate: number
  annualizedRate: number
  holdingDays: number
  note: string
  updatedAt: number
}

export interface Allocation {
  assetType: string
  label: string
  balance: number
  ratio: number
}

export interface DailyProfitPoint {
  date: string
  profit: number
}

export interface Totals {
  principal: number
  currentBalance: number
  dailyProfit: number
  totalProfit: number
  profitRate: number
}

export interface Overview {
  holdings: Summary[]
  totals: Totals
  allocation: Allocation[]
  daily: DailyProfitPoint[]
}

export interface SnapshotInput {
  date: string
  balance: number
  nav: number
}

export interface Snapshot {
  id: number
  holdingId: number
  date: string
  balance: number
  nav: number
  dailyProfit: number
  cumulativeProfit: number
  source: string
  createdAt: number
}

export interface Analysis {
  sampleDays: number
  startDate: string
  endDate: string
  cumulativeReturn: number
  annualizedVolatility: number
  maxDrawdown: number
  winRate: number
  bestDayReturn: number
  bestDayDate: string
  worstDayReturn: number
  worstDayDate: string
  recent30Return: number
  currentStreak: number
  streakKind: string
  observations: string[]
}

export interface HistoryResult {
  holding: Summary
  snapshots: Snapshot[]
  analysis: Analysis
}

export interface RefreshResult {
  updated: number
  skipped: number
  latestDate: string
  errors: string[]
}

export interface Report {
  id: number
  holdingId: number
  kind: 'data' | 'ai'
  title: string
  content: string
  createdAt: number
}

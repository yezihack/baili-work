/**
 * 股票市场与投研工作台领域类型定义。
 * 与 Go 后端 internal/investledger 及 internal/stockmarket JSON 契约保持 1:1 对齐。
 */

export type StockTabKey = 'barometer' | 'sectors' | 'news' | 'screener' | 'ai-history'
export type KLinePeriod = 'day' | 'week' | 'month'
export type StockAIMode = 'quick' | 'debate'
export type NewsCategory = 'all' | 'policy' | 'industry' | 'company' | 'global' | 'market'
export type SectorType = 'industry' | 'concept'

// ---------------------------------------------------------------------------
// 全市场主表与基础筛选
// ---------------------------------------------------------------------------

export interface StockRow {
  code: string
  name: string
  exchange: string
  board: string
  secId: string
  price: number
  changePct: number
  fetchedAt: number
  industry: string
  marketCap: number
  pe: number
  pb: number
  amount: number
  turnover: number
  listedAt: number
  watched: boolean
  inPortfolio: boolean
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

/** 行业图谱首层节点。 */
export interface StockIndustryGroup {
  name: string
  count: number
  avgChange: number
  marketCap: number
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
  source?: string
  message?: string
}

export interface StockHoldingPrefill {
  code: string
  name: string
  assetType: string
  nav: number
}

// ---------------------------------------------------------------------------
// 股市晴雨表与市场脉冲
// ---------------------------------------------------------------------------

export interface IndexQuote {
  code: string
  symbol?: string
  name: string
  region: 'cn' | 'global' | string
  price: number
  prevClose?: number
  change: number
  changePct: number
  amount: number
  amplitude: number
  updatedAt: string
}

export interface DistributionBucket {
  key: string
  label: string
  count: number
}

export interface MarketBreadth {
  upCount: number
  downCount: number
  flatCount: number
  activeCount: number
  ztCount: number
  dtCount: number
  zbCount: number
  zbRate: number
  poolDate: string
  distribution: DistributionBucket[]
  totalAmount: number
  prevTotalAmount?: number
  amountDeltaRatio: number
  mainNetInflow: number
  marketFlows?: CapitalFlowDay[]
}

export interface SentimentFactor {
  key: string
  label: string
  weight: number
  score: number
  detail: string
}

export interface SentimentScore {
  score: number
  level: string
  levelKey?: string
  summary: string
  factors: SentimentFactor[]
}

export interface LimitUpStock {
  code: string
  name: string
  industry: string
  price: number
  changePct: number
  continuousDays: number
  openCount: number
  firstSealTime: string
  sealAmount: number
  turnover: number
  amount: number
}

export interface BarometerHistoryPoint {
  tradeDate: string
  sentiment: number
  shChangePct: number
  totalAmount: number
  upCount: number
  downCount: number
  upDownRatio?: number
  ztCount: number
  dtCount: number
  leadSectors: string[]
  updatedAt?: number
}

export interface SectorItem {
  code: string
  name: string
  type: SectorType | string
  stockCount: number
  changePct: number
  amount: number
  turnover: number
  netInflow: number
  netInflowRatio: number
  leadCode: string
  leadName: string
  leadChangePct: number
}

export interface MarketBarometer {
  tradeDate?: string
  indices: IndexQuote[]
  globalIndices: IndexQuote[]
  breadth: MarketBreadth
  sentiment: SentimentScore
  limitUpLadder: LimitUpStock[]
  leadIndustries: SectorItem[]
  lagIndustries: SectorItem[]
  leadConcepts: SectorItem[]
  topInflowSectors: SectorItem[]
  history: BarometerHistoryPoint[]
  isTradingSession: boolean
  fetchedAt: number
  sources: string[]
  warnings: string[]
}

// ---------------------------------------------------------------------------
// 板块轮动与资金流
// ---------------------------------------------------------------------------

export interface SectorOverview {
  industries: SectorItem[]
  concepts: SectorItem[]
  fetchedAt: number
  sources: string[]
  warnings: string[]
}

// ---------------------------------------------------------------------------
// 7×24 财经快讯与政策影响解读
// ---------------------------------------------------------------------------

export interface NewsRelatedStock {
  code: string
  name: string
}

export interface NewsItem {
  id: string
  source: string
  publishedAt: number
  timeText: string
  title: string
  summary: string
  importance: 'normal' | 'highlight' | string
  category: Exclude<NewsCategory, 'all'> | string
  relatedSectors: string[]
  relatedStocks: NewsRelatedStock[]
  url: string
}

export interface NewsFeedResult {
  items: NewsItem[]
  total?: number
  fetchedAt: number
  sources: string[]
  warnings: string[]
}

export interface PolicyImpactItem {
  event: string
  direction: 'bullish' | 'bearish' | 'neutral' | string
  sector: string
  logic: string
  stocks: NewsRelatedStock[]
  sustainability: string
}

export interface PolicyDigest {
  id: number
  kind: 'daily_policy' | 'single_news' | string
  title: string
  sourceRef: string
  impacts: PolicyImpactItem[]
  content: string
  modelName: string
  createdAt: number
}

// ---------------------------------------------------------------------------
// 个股研究台深度数据
// ---------------------------------------------------------------------------

export interface StockRealtimeQuote {
  code: string
  name: string
  exchange: string
  board: string
  secId?: string
  industry: string
  price: number
  prevClose: number
  open: number
  high: number
  low: number
  change: number
  changePct: number
  volume: number
  amount: number
  turnover: number
  volumeRatio: number
  amplitude: number
  pe: number
  pb: number
  marketCap: number
  floatCap: number
  limitUp?: number
  limitDown?: number
  high52w: number
  low52w: number
  updatedAt: string
}

export interface KLineBar {
  date: string
  open: number
  close: number
  high: number
  low: number
  volume: number
  amount: number
  amplitude: number
  changePct: number
  turnover: number
}

export interface TechnicalSeries {
  ma5: (number | null)[]
  ma10: (number | null)[]
  ma20: (number | null)[]
  ma60: (number | null)[]
  dif: (number | null)[]
  dea: (number | null)[]
  macdHist: (number | null)[]
  rsi14: (number | null)[]
  bollUpper: (number | null)[]
  bollMid: (number | null)[]
  bollLower: (number | null)[]
}

export interface TechnicalSnapshot {
  ma5: number
  ma10: number
  ma20: number
  ma60: number
  maAlignment: string
  macdDif: number
  macdDea: number
  macdHist: number
  macdSignal: string
  rsi14: number
  rsiState: string
  bollUpper: number
  bollMid: number
  bollLower: number
  bollPosition: number
  volumeRatio: number
  volatility20d: number
  volatility60d: number
  maxDrawdown1Y: number
  maxDrawdownStart: string
  maxDrawdownEnd: string
  high52w: number
  low52w: number
  price52wPct: number
  return1M: number
  return3M: number
  return6M: number
  return1Y: number
  excess1M: number
  excess3M: number
  excess6M: number
  excess1Y: number
  beta: number
  signals?: string[]
  series?: TechnicalSeries
}

export interface ValuationPoint {
  date: string
  pe: number
  pb: number
}

export interface ValuationLevel {
  peTtm: number
  pbMrq: number
  pePct1Y: number
  pePct3Y: number
  pePct5Y: number
  pbPct1Y: number
  pbPct3Y: number
  pbPct5Y: number
  peMedian: number
  peMin: number
  peMax: number
  pbMedian: number
  pbMin: number
  pbMax: number
  peLevel: string
  pbLevel: string
  level?: string
  industryName: string
  industryPeMedian: number
  industryPbMedian: number
  industryPeerCount?: number
  sampleDays: number
  history: ValuationPoint[]
}

export interface FinancialPeriod {
  reportDate: string
  reportName: string
  reportType: string
  revenue: number
  revenueYoY: number
  netProfit: number
  netProfitYoY: number
  deductNetProfit: number
  deductNetProfitYoY: number
  roe: number
  roic: number
  grossMargin: number
  netMargin: number
  debtRatio: number
  currentRatio: number
  eps: number
  bps: number
  ocfPerShare: number
  cashProfitRatio: number
}

export interface CapitalFlowDay {
  date: string
  mainNet: number
  superLargeNet: number
  largeNet: number
  mediumNet: number
  smallNet: number
  mainRatio: number
}

export interface StockNoticeItem {
  id: string
  title: string
  date: string
  category: string
  url: string
}

export interface StockNewsItem {
  id: string
  title: string
  summary?: string
  date: string
  source: string
  url: string
}

export interface StockDeepProfile {
  code: string
  name: string
  industry?: string
  period: KLinePeriod | string
  quote: StockRealtimeQuote
  concepts: string[]
  inPortfolio: boolean
  holdingId: number
  watched: boolean
  kline: KLineBar[]
  technical: TechnicalSnapshot
  valuation: ValuationLevel
  financials: FinancialPeriod[]
  capitalFlow: CapitalFlowDay[]
  notices: StockNoticeItem[]
  news: StockNewsItem[]
  fetchedAt: number
  warnings: string[]
}

// ---------------------------------------------------------------------------
// AI 股票深度分析与历史回溯
// ---------------------------------------------------------------------------

export interface AIDecisionCard {
  score: number
  rating: string
  trend: string
  valuationLevel: string
  riskLevel: string
  supportLevels: number[]
  resistanceLevels: number[]
  oneLineThesis: string
  catalysts: string[]
  risks: string[]
}

export interface StockAIAnalysis {
  id: number
  code: string
  name: string
  mode: StockAIMode | string
  modelName: string
  focus: string
  priceAtAnalysis: number
  changeAtAnalysis: number
  peAtAnalysis: number
  pbAtAnalysis: number
  sentimentAtTime: number
  decision: AIDecisionCard
  content: string
  debateLog: string
  createdAt: number
  currentPrice: number
  returnSincePct: number
  hasLiveReturn?: boolean
  followupCount: number
}

export interface StockAIFollowup {
  id: number
  analysisId: number
  role: 'user' | 'assistant' | string
  content: string
  modelName: string
  createdAt: number
}

export interface StockAIAnalysisDetail {
  analysis: StockAIAnalysis
  followups: StockAIFollowup[]
}

export interface StockAIProgressEvent {
  code: string
  mode: StockAIMode | string
  stage: string
  message: string
  percent: number
}

// ---------------------------------------------------------------------------
// 静态分类常量
// ---------------------------------------------------------------------------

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

/** 股票市场页内 5 子视图定义。 */
export const STOCK_TABS: ReadonlyArray<{ key: StockTabKey; label: string; shortLabel: string }> = [
  { key: 'barometer', label: '市场晴雨表', shortLabel: '晴雨表' },
  { key: 'sectors', label: '板块轮动与图谱', shortLabel: '板块轮动' },
  { key: 'news', label: '快讯与政策', shortLabel: '7×24 快讯' },
  { key: 'screener', label: '全市场选股', shortLabel: '选股清单' },
  { key: 'ai-history', label: 'AI 投研记录', shortLabel: 'AI 投研' },
]

/** 7×24 快讯分类选项。 */
export const NEWS_CATEGORIES: ReadonlyArray<{ key: NewsCategory; label: string }> = [
  { key: 'all', label: '全部' },
  { key: 'policy', label: '宏观政策' },
  { key: 'industry', label: '行业催化' },
  { key: 'company', label: '公司公告' },
  { key: 'global', label: '海外市场' },
  { key: 'market', label: '盘面异动' },
]

/** K 线周期选项。 */
export const KLINE_PERIODS: ReadonlyArray<{ key: KLinePeriod; label: string }> = [
  { key: 'day', label: '日 K' },
  { key: 'week', label: '周 K' },
  { key: 'month', label: '月 K' },
]

/** 行业缺失在前端的筛选键与展示名，须与后端一致。 */
export const STOCK_INDUSTRY_UNKNOWN = 'unknown'
export const STOCK_INDUSTRY_UNKNOWN_LABEL = '未分类'
export const STOCK_VIEW_KEY = 'bailiwork.stock-market.view-mode'

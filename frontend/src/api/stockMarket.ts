/**
 * 股票市场与投研工作台数据层：
 * - Wails 桌面运行时走 Go 后端绑定（wailsjs/go/app/App + EventsOn）。
 * - 浏览器预览模式提供完整、逼真、可交互的本地样例与 localStorage 状态持久化。
 */
import {
  LedgerOverview as GoLedgerOverview,
  StockMarketAnalyzeDailyPolicy as GoAnalyzeDailyPolicy,
  StockMarketAnalyzeNewsItem as GoAnalyzeNewsItem,
  StockMarketBarometer as GoBarometer,
  StockMarketDeepProfile as GoDeepProfile,
  StockMarketDeleteAIAnalysis as GoDeleteAIAnalysis,
  StockMarketDeletePolicyDigest as GoDeletePolicyDigest,
  StockMarketDetail as GoDetail,
  StockMarketFollowupAI as GoFollowupAI,
  StockMarketGetAIAnalysis as GoGetAIAnalysis,
  StockMarketHoldingPrefill as GoHoldingPrefill,
  StockMarketIndustries as GoIndustries,
  StockMarketIndustryStocks as GoIndustryStocks,
  StockMarketList as GoList,
  StockMarketListAIAnalyses as GoListAIAnalyses,
  StockMarketNews as GoNews,
  StockMarketOverview as GoOverview,
  StockMarketPolicyDigests as GoPolicyDigests,
  StockMarketRefresh as GoRefresh,
  StockMarketRunAIAnalysis as GoRunAIAnalysis,
  StockMarketSectorStocks as GoSectorStocks,
  StockMarketSectors as GoSectors,
  StockMarketWatchSet as GoWatchSet,
  StockMarketWatchlist as GoWatchlist,
} from '../../wailsjs/go/app/App'
import { EventsOn } from '../../wailsjs/runtime/runtime'
import { isWailsRuntime } from '@/api/backend'
import { getDateLocale, t } from '@/i18n'
import {
  computeKLineIndicators,
  countUserFollowups,
  extractPortfolioStockCodes,
  filterAndPaginateStocks,
  matchesStockFilters,
  normalizeSentimentWeight,
  sentimentMeta,
  sortStocks,
  valuationZone,
  type StockMarketFilters,
} from '@/utils/stock-market'
import {
  STOCK_BOARDS,
  STOCK_EXCHANGES,
  STOCK_INDUSTRY_UNKNOWN_LABEL,
  type AIDecisionCard,
  type BarometerHistoryPoint,
  type CapitalFlowDay,
  type FinancialPeriod,
  type IndexQuote,
  type KLineBar,
  type KLinePeriod,
  type LimitUpStock,
  type MarketBarometer,
  type NewsCategory,
  type NewsFeedResult,
  type NewsItem,
  type PolicyDigest,
  type SectorItem,
  type SectorOverview,
  type SectorType,
  type StockAIAnalysis,
  type StockAIAnalysisDetail,
  type StockAIFollowup,
  type StockAIMode,
  type StockAIProgressEvent,
  type StockDeepProfile,
  type StockHoldingPrefill,
  type StockIndustryGroup,
  type StockMarketListResult,
  type StockMarketOverview,
  type StockMarketRefreshResult,
  type StockNewsItem,
  type StockNoticeItem,
  type StockRow,
  type TechnicalSnapshot,
  type ValuationLevel,
  type ValuationPoint,
} from '@/types/stockMarket'

const PREVIEW_KEY = 'bailiwork.stock-market-preview-v2'
const PREVIEW_WATCH_KEY = 'bailiwork.stock-market-watchlist-v1'
const PREVIEW_DIGESTS_KEY = 'bailiwork.stock-policy-digests-v1'
const PREVIEW_ANALYSES_KEY = 'bailiwork.stock-ai-analyses-v1'
const PREVIEW_FOLLOWUPS_KEY = 'bailiwork.stock-ai-followups-v1'
const LEDGER_PREVIEW_KEY = 'invest-ledger-preview-v1'
const AI_PROGRESS_EVENT = 'stock:ai-progress'

// ---------------------------------------------------------------------------
// Go -> TS 轻量归一化（防 Go nil slice 序列化为 null，并统一情绪因子权重 0-100 口径）
// ---------------------------------------------------------------------------

function normalizeBarometer(raw: unknown): MarketBarometer {
  const b = raw as MarketBarometer
  return {
    ...b,
    indices: b.indices ?? [],
    globalIndices: b.globalIndices ?? [],
    breadth: {
      ...b.breadth,
      distribution: b.breadth?.distribution ?? [],
      marketFlows: b.breadth?.marketFlows ?? [],
    },
    sentiment: {
      ...b.sentiment,
      factors: (b.sentiment?.factors ?? []).map((f) => ({
        ...f,
        weight: normalizeSentimentWeight(f.weight),
      })),
    },
    limitUpLadder: b.limitUpLadder ?? [],
    leadIndustries: b.leadIndustries ?? [],
    lagIndustries: b.lagIndustries ?? [],
    leadConcepts: b.leadConcepts ?? [],
    topInflowSectors: b.topInflowSectors ?? [],
    history: (b.history ?? []).map((h) => ({ ...h, leadSectors: h.leadSectors ?? [] })),
    sources: b.sources ?? [],
    warnings: b.warnings ?? [],
  }
}

function normalizeSectors(raw: unknown): SectorOverview {
  const s = raw as SectorOverview
  return {
    ...s,
    industries: s.industries ?? [],
    concepts: s.concepts ?? [],
    sources: s.sources ?? [],
    warnings: s.warnings ?? [],
  }
}

function normalizeNewsFeed(raw: unknown): NewsFeedResult {
  const n = raw as NewsFeedResult
  return {
    ...n,
    items: (n.items ?? []).map((it) => ({
      ...it,
      relatedSectors: it.relatedSectors ?? [],
      relatedStocks: it.relatedStocks ?? [],
    })),
    sources: n.sources ?? [],
    warnings: n.warnings ?? [],
  }
}

function normalizePolicyDigest(raw: unknown): PolicyDigest {
  const d = raw as PolicyDigest
  return {
    ...d,
    impacts: (d.impacts ?? []).map((imp) => ({
      ...imp,
      stocks: imp.stocks ?? [],
    })),
  }
}

function normalizeDeepProfile(raw: unknown): StockDeepProfile {
  const p = raw as StockDeepProfile
  return {
    ...p,
    concepts: p.concepts ?? [],
    kline: p.kline ?? [],
    technical: {
      ...p.technical,
      signals: p.technical?.signals ?? [],
    },
    valuation: {
      ...p.valuation,
      history: p.valuation?.history ?? [],
    },
    financials: p.financials ?? [],
    capitalFlow: p.capitalFlow ?? [],
    notices: p.notices ?? [],
    news: p.news ?? [],
    warnings: p.warnings ?? [],
  }
}

function normalizeAIAnalysis(raw: unknown): StockAIAnalysis {
  const a = raw as StockAIAnalysis
  return {
    ...a,
    decision: {
      score: a.decision?.score ?? 0,
      rating: a.decision?.rating ?? '中性震荡',
      trend: a.decision?.trend ?? '',
      valuationLevel: a.decision?.valuationLevel ?? '',
      riskLevel: a.decision?.riskLevel ?? '中',
      supportLevels: a.decision?.supportLevels ?? [],
      resistanceLevels: a.decision?.resistanceLevels ?? [],
      oneLineThesis: a.decision?.oneLineThesis ?? '',
      catalysts: a.decision?.catalysts ?? [],
      risks: a.decision?.risks ?? [],
    },
  }
}

// ---------------------------------------------------------------------------
// 浏览器预览：全市场股票样例（含活跃龙头、已持仓标的与 2 只已退市空壳用于验证默认过滤）
// ---------------------------------------------------------------------------

const DEFAULT_PORTFOLIO_CODES = new Set(['600519', '300750', '688981'])

const PREVIEW_ROWS: StockRow[] = [
  { code: '600519', name: '贵州茅台', exchange: 'sh', board: 'sh-main', secId: '1.600519', price: 1586.4, changePct: 1.68, fetchedAt: 0, industry: '酿酒行业', marketCap: 19928e8, pe: 22.8, pb: 8.6, amount: 64.5e8, turnover: 0.32, listedAt: 20010827, watched: true, inPortfolio: true },
  { code: '300750', name: '宁德时代', exchange: 'sz', board: 'chinext', secId: '0.300750', price: 248.6, changePct: 3.42, fetchedAt: 0, industry: '电池', marketCap: 10945e8, pe: 21.4, pb: 4.5, amount: 96.8e8, turnover: 0.96, listedAt: 20180611, watched: true, inPortfolio: true },
  { code: '688981', name: '中芯国际', exchange: 'sh', board: 'star', secId: '1.688981', price: 96.85, changePct: 4.62, fetchedAt: 0, industry: '半导体', marketCap: 7725e8, pe: 86.4, pb: 5.2, amount: 112.4e8, turnover: 5.82, listedAt: 20200716, watched: true, inPortfolio: true },
  { code: '300059', name: '东方财富', exchange: 'sz', board: 'chinext', secId: '0.300059', price: 24.36, changePct: 2.85, fetchedAt: 0, industry: '证券', marketCap: 3845e8, pe: 31.2, pb: 4.1, amount: 108.2e8, turnover: 3.38, listedAt: 20100319, watched: false, inPortfolio: false },
  { code: '300308', name: '中际旭创', exchange: 'sz', board: 'chinext', secId: '0.300308', price: 146.2, changePct: 6.18, fetchedAt: 0, industry: '通信设备', marketCap: 1638e8, pe: 28.9, pb: 8.1, amount: 88.6e8, turnover: 5.56, listedAt: 20120410, watched: false, inPortfolio: false },
  { code: '688256', name: '寒武纪', exchange: 'sh', board: 'star', secId: '1.688256', price: 642.0, changePct: 8.15, fetchedAt: 0, industry: '半导体', marketCap: 2680e8, pe: 0, pb: 42.3, amount: 91.2e8, turnover: 3.41, listedAt: 20200720, watched: false, inPortfolio: false },
  { code: '002594', name: '比亚迪', exchange: 'sz', board: 'sz-main', secId: '0.002594', price: 326.5, changePct: 2.12, fetchedAt: 0, industry: '汽车整车', marketCap: 9502e8, pe: 24.2, pb: 5.6, amount: 58.4e8, turnover: 1.54, listedAt: 20110630, watched: false, inPortfolio: false },
  { code: '601138', name: '工业富联', exchange: 'sh', board: 'sh-main', secId: '1.601138', price: 25.48, changePct: 5.24, fetchedAt: 0, industry: '消费电子', marketCap: 5060e8, pe: 20.6, pb: 3.3, amount: 68.9e8, turnover: 1.38, listedAt: 20180608, watched: false, inPortfolio: false },
  { code: '002371', name: '北方华创', exchange: 'sz', board: 'sz-main', secId: '0.002371', price: 418.9, changePct: 3.86, fetchedAt: 0, industry: '半导体', marketCap: 2236e8, pe: 36.5, pb: 7.4, amount: 46.2e8, turnover: 2.08, listedAt: 20100316, watched: false, inPortfolio: false },
  { code: '601318', name: '中国平安', exchange: 'sh', board: 'sh-main', secId: '1.601318', price: 54.82, changePct: 1.15, fetchedAt: 0, industry: '保险', marketCap: 9982e8, pe: 8.6, pb: 1.06, amount: 44.1e8, turnover: 0.74, listedAt: 20070301, watched: false, inPortfolio: false },
  { code: '600036', name: '招商银行', exchange: 'sh', board: 'sh-main', secId: '1.600036', price: 41.25, changePct: 0.68, fetchedAt: 0, industry: '银行', marketCap: 10402e8, pe: 6.9, pb: 0.98, amount: 31.4e8, turnover: 0.37, listedAt: 20020409, watched: false, inPortfolio: false },
  { code: '601899', name: '紫金矿业', exchange: 'sh', board: 'sh-main', secId: '1.601899', price: 18.42, changePct: 2.96, fetchedAt: 0, industry: '贵金属', marketCap: 4895e8, pe: 15.2, pb: 3.6, amount: 52.3e8, turnover: 1.39, listedAt: 20080425, watched: false, inPortfolio: false },
  { code: '600900', name: '长江电力', exchange: 'sh', board: 'sh-main', secId: '1.600900', price: 29.18, changePct: -0.48, fetchedAt: 0, industry: '电力行业', marketCap: 7140e8, pe: 21.8, pb: 3.4, amount: 22.8e8, turnover: 0.32, listedAt: 20031118, watched: false, inPortfolio: false },
  { code: '000858', name: '五粮液', exchange: 'sz', board: 'sz-main', secId: '0.000858', price: 138.6, changePct: 0.92, fetchedAt: 0, industry: '酿酒行业', marketCap: 5380e8, pe: 16.4, pb: 3.9, amount: 28.4e8, turnover: 0.53, listedAt: 19980427, watched: false, inPortfolio: false },
  { code: '300760', name: '迈瑞医疗', exchange: 'sz', board: 'chinext', secId: '0.300760', price: 262.4, changePct: -1.14, fetchedAt: 0, industry: '医疗器械', marketCap: 3182e8, pe: 24.5, pb: 8.8, amount: 19.6e8, turnover: 0.62, listedAt: 20181016, watched: false, inPortfolio: false },
  { code: '000333', name: '美的集团', exchange: 'sz', board: 'sz-main', secId: '0.000333', price: 74.15, changePct: 0.54, fetchedAt: 0, industry: '家电行业', marketCap: 5620e8, pe: 13.8, pb: 2.7, amount: 24.2e8, turnover: 0.47, listedAt: 20130918, watched: false, inPortfolio: false },
  { code: '601398', name: '工商银行', exchange: 'sh', board: 'sh-main', secId: '1.601398', price: 7.31, changePct: -0.27, fetchedAt: 0, industry: '银行', marketCap: 26050e8, pe: 6.4, pb: 0.68, amount: 18.5e8, turnover: 0.11, listedAt: 20061027, watched: false, inPortfolio: false },
  { code: '600000', name: '浦发银行', exchange: 'sh', board: 'sh-main', secId: '1.600000', price: 10.52, changePct: 0.48, fetchedAt: 0, industry: '银行', marketCap: 3088e8, pe: 6.8, pb: 0.48, amount: 11.2e8, turnover: 0.36, listedAt: 19991110, watched: false, inPortfolio: false },
  { code: '000001', name: '平安银行', exchange: 'sz', board: 'sz-main', secId: '0.000001', price: 11.86, changePct: -0.34, fetchedAt: 0, industry: '银行', marketCap: 2301e8, pe: 5.2, pb: 0.54, amount: 13.8e8, turnover: 0.61, listedAt: 19910403, watched: false, inPortfolio: false },
  { code: '688001', name: '华兴源创', exchange: 'sh', board: 'star', secId: '1.688001', price: 32.45, changePct: 1.92, fetchedAt: 0, industry: '半导体', marketCap: 144e8, pe: 46.2, pb: 3.4, amount: 3.6e8, turnover: 2.52, listedAt: 20190722, watched: false, inPortfolio: false },
  { code: '002230', name: '科大讯飞', exchange: 'sz', board: 'sz-main', secId: '0.002230', price: 54.6, changePct: 10.01, fetchedAt: 0, industry: '软件开发', marketCap: 1262e8, pe: 118.4, pb: 7.2, amount: 74.3e8, turnover: 6.18, listedAt: 20080512, watched: false, inPortfolio: false },
  { code: '002050', name: '三花智控', exchange: 'sz', board: 'sz-main', secId: '0.002050', price: 31.88, changePct: 9.99, fetchedAt: 0, industry: '人形机器人', marketCap: 1190e8, pe: 36.8, pb: 6.2, amount: 62.1e8, turnover: 5.42, listedAt: 20050607, watched: false, inPortfolio: false },
  { code: '920319', name: '天广实', exchange: 'bj', board: 'bse', secId: '0.920319', price: 80.37, changePct: 29.9, fetchedAt: 0, industry: '生物制品', marketCap: 96e8, pe: 62.4, pb: 6.2, amount: 6.4e8, turnover: 8.12, listedAt: 20230321, watched: false, inPortfolio: false },
  { code: '830001', name: '国电科环', exchange: 'bj', board: 'bse', secId: '0.830001', price: 5.86, changePct: 4.27, fetchedAt: 0, industry: '电网设备', marketCap: 14e8, pe: 19.5, pb: 1.7, amount: 0.92e8, turnover: 3.4, listedAt: 20140211, watched: false, inPortfolio: false },
  // 2 只无行情退市空壳，默认 hideInactive=true 时自动过滤
  { code: '600001', name: '邯郸钢铁', exchange: 'sh', board: 'sh-main', secId: '1.600001', price: 0, changePct: 0, fetchedAt: 0, industry: '', marketCap: 0, pe: 0, pb: 0, amount: 0, turnover: 0, listedAt: 19980122, watched: false, inPortfolio: false },
  { code: '600002', name: '齐鲁石化', exchange: 'sh', board: 'sh-main', secId: '1.600002', price: 0, changePct: 0, fetchedAt: 0, industry: '', marketCap: 0, pe: 0, pb: 0, amount: 0, turnover: 0, listedAt: 19980408, watched: false, inPortfolio: false },
]

function previewWatchCodes(): string[] {
  try {
    const raw = localStorage.getItem(PREVIEW_WATCH_KEY)
    if (raw === null) return ['600519', '300750', '688981']
    const codes = JSON.parse(raw)
    return Array.isArray(codes) ? codes.filter((v): v is string => typeof v === 'string') : []
  } catch {
    return ['600519', '300750', '688981']
  }
}

function previewPortfolioCodes(): Set<string> {
  const codes = new Set<string>(DEFAULT_PORTFOLIO_CODES)
  try {
    const raw = localStorage.getItem(LEDGER_PREVIEW_KEY)
    if (raw) {
      const items = JSON.parse(raw) as Array<{ code?: string; assetType?: string }>
      if (Array.isArray(items)) {
        for (const it of items) {
          if (it?.code && it.assetType === 'stock') codes.add(String(it.code).replace(/^(sh|sz|bj)/i, ''))
        }
      }
    }
  } catch {
    // 忽略损坏的持仓预览数据
  }
  return codes
}

function normalizePreviewRow(
  row: Partial<StockRow>,
  watched: Set<string>,
  portfolio: Set<string>,
): StockRow {
  const base: StockRow = {
    code: '', name: '', exchange: '', board: '', secId: '', price: 0, changePct: 0,
    fetchedAt: 0, industry: '', marketCap: 0, pe: 0, pb: 0, amount: 0, turnover: 0,
    listedAt: 0, watched: false, inPortfolio: false,
    ...row,
  }
  return {
    ...base,
    watched: watched.has(base.code),
    inPortfolio: portfolio.has(base.code),
  }
}

function previewRows(): StockRow[] {
  const watched = new Set(previewWatchCodes())
  const portfolio = previewPortfolioCodes()
  try {
    const raw = localStorage.getItem(PREVIEW_KEY)
    if (raw) {
      const rows = JSON.parse(raw) as Partial<StockRow>[]
      if (Array.isArray(rows) && rows.length > 0) {
        return rows.map((row) => normalizePreviewRow(row, watched, portfolio))
      }
    }
  } catch {
    // 预览数据损坏时回退到内置样例
  }
  try {
    localStorage.setItem(PREVIEW_KEY, JSON.stringify(PREVIEW_ROWS))
  } catch {
    // 无存储权限时忽略
  }
  return PREVIEW_ROWS.map((row) => normalizePreviewRow(row, watched, portfolio))
}

// ---------------------------------------------------------------------------
// 浏览器预览：晴雨表、板块、快讯、政策解读、个股深度、AI 历史
// ---------------------------------------------------------------------------

function formatDateOffset(daysAgo: number): string {
  const d = new Date()
  d.setDate(d.getDate() - daysAgo)
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${y}-${m}-${day}`
}

function buildPreviewSectors(): { industries: SectorItem[]; concepts: SectorItem[] } {
  const industries: SectorItem[] = [
    { code: 'new_bdth', name: '半导体', type: 'industry', stockCount: 162, changePct: 3.84, amount: 1184e8, turnover: 4.12, netInflow: 68.5e8, netInflowRatio: 5.79, leadCode: '688256', leadName: '寒武纪', leadChangePct: 8.15 },
    { code: 'new_txsb', name: '通信设备', type: 'industry', stockCount: 128, changePct: 3.26, amount: 842e8, turnover: 3.86, netInflow: 46.2e8, netInflowRatio: 5.49, leadCode: '300308', leadName: '中际旭创', leadChangePct: 6.18 },
    { code: 'new_rjkf', name: '软件开发', type: 'industry', stockCount: 215, changePct: 2.94, amount: 965e8, turnover: 4.45, netInflow: 38.9e8, netInflowRatio: 4.03, leadCode: '002230', leadName: '科大讯飞', leadChangePct: 10.01 },
    { code: 'new_dc', name: '电池', type: 'industry', stockCount: 94, changePct: 2.58, amount: 612e8, turnover: 2.84, netInflow: 31.4e8, netInflowRatio: 5.13, leadCode: '300750', leadName: '宁德时代', leadChangePct: 3.42 },
    { code: 'new_xfdz', name: '消费电子', type: 'industry', stockCount: 146, changePct: 2.41, amount: 728e8, turnover: 3.12, netInflow: 24.7e8, netInflowRatio: 3.39, leadCode: '601138', leadName: '工业富联', leadChangePct: 5.24 },
    { code: 'new_zq', name: '证券', type: 'industry', stockCount: 51, changePct: 1.95, amount: 685e8, turnover: 2.48, netInflow: 27.6e8, netInflowRatio: 4.03, leadCode: '300059', leadName: '东方财富', leadChangePct: 2.85 },
    { code: 'new_gjs', name: '贵金属', type: 'industry', stockCount: 14, changePct: 1.82, amount: 218e8, turnover: 2.65, netInflow: 14.3e8, netInflowRatio: 6.56, leadCode: '601899', leadName: '紫金矿业', leadChangePct: 2.96 },
    { code: 'new_qczc', name: '汽车整车', type: 'industry', stockCount: 24, changePct: 1.36, amount: 342e8, turnover: 1.92, netInflow: 9.8e8, netInflowRatio: 2.87, leadCode: '002594', leadName: '比亚迪', leadChangePct: 2.12 },
    { code: 'new_njhy', name: '酿酒行业', type: 'industry', stockCount: 38, changePct: 0.88, amount: 294e8, turnover: 1.14, netInflow: 5.6e8, netInflowRatio: 1.9, leadCode: '600519', leadName: '贵州茅台', leadChangePct: 1.68 },
    { code: 'new_yh', name: '银行', type: 'industry', stockCount: 42, changePct: 0.14, amount: 268e8, turnover: 0.42, netInflow: -6.4e8, netInflowRatio: -2.39, leadCode: '600036', leadName: '招商银行', leadChangePct: 0.68 },
    { code: 'new_dlhy', name: '电力行业', type: 'industry', stockCount: 86, changePct: -0.62, amount: 246e8, turnover: 1.08, netInflow: -12.8e8, netInflowRatio: -5.2, leadCode: '600900', leadName: '长江电力', leadChangePct: -0.48 },
    { code: 'new_ylqx', name: '医疗器械', type: 'industry', stockCount: 124, changePct: -1.08, amount: 214e8, turnover: 1.46, netInflow: -16.5e8, netInflowRatio: -7.71, leadCode: '300760', leadName: '迈瑞医疗', leadChangePct: -1.14 },
  ]

  const concepts: SectorItem[] = [
    { code: 'gn_aisl', name: 'AI 算力', type: 'concept', stockCount: 148, changePct: 4.52, amount: 1320e8, turnover: 5.18, netInflow: 74.2e8, netInflowRatio: 5.62, leadCode: '300308', leadName: '中际旭创', leadChangePct: 6.18 },
    { code: 'gn_rxjqr', name: '人形机器人', type: 'concept', stockCount: 112, changePct: 4.18, amount: 912e8, turnover: 4.92, netInflow: 52.6e8, netInflowRatio: 5.77, leadCode: '002050', leadName: '三花智控', leadChangePct: 9.99 },
    { code: 'gn_gcxp', name: '国产芯片', type: 'concept', stockCount: 186, changePct: 3.74, amount: 1140e8, turnover: 4.35, netInflow: 61.8e8, netInflowRatio: 5.42, leadCode: '688981', leadName: '中芯国际', leadChangePct: 4.62 },
    { code: 'gn_aiyy', name: 'AI 智能体', type: 'concept', stockCount: 134, changePct: 3.35, amount: 886e8, turnover: 5.04, netInflow: 41.2e8, netInflowRatio: 4.65, leadCode: '002230', leadName: '科大讯飞', leadChangePct: 10.01 },
    { code: 'gn_cpo', name: 'CPO 光模块', type: 'concept', stockCount: 46, changePct: 3.12, amount: 524e8, turnover: 4.86, netInflow: 33.4e8, netInflowRatio: 6.37, leadCode: '300308', leadName: '中际旭创', leadChangePct: 6.18 },
    { code: 'gn_gtdc', name: '固态电池', type: 'concept', stockCount: 82, changePct: 2.66, amount: 548e8, turnover: 3.42, netInflow: 26.8e8, netInflowRatio: 4.89, leadCode: '300750', leadName: '宁德时代', leadChangePct: 3.42 },
    { code: 'gn_dkjj', name: '低空经济', type: 'concept', stockCount: 95, changePct: 2.14, amount: 462e8, turnover: 3.68, netInflow: 18.5e8, netInflowRatio: 4.0, leadCode: '601138', leadName: '工业富联', leadChangePct: 5.24 },
    { code: 'gn_hjgn', name: '黄金概念', type: 'concept', stockCount: 36, changePct: 1.76, amount: 245e8, turnover: 2.34, netInflow: 13.1e8, netInflowRatio: 5.35, leadCode: '601899', leadName: '紫金矿业', leadChangePct: 2.96 },
    { code: 'gn_xnyq', name: '智能驾驶', type: 'concept', stockCount: 118, changePct: 1.54, amount: 512e8, turnover: 2.75, netInflow: 11.4e8, netInflowRatio: 2.23, leadCode: '002594', leadName: '比亚迪', leadChangePct: 2.12 },
    { code: 'gn_hljr', name: '互联网金融', type: 'concept', stockCount: 64, changePct: 1.48, amount: 584e8, turnover: 3.12, netInflow: 19.2e8, netInflowRatio: 3.29, leadCode: '300059', leadName: '东方财富', leadChangePct: 2.85 },
    { code: 'gn_ggx', name: '高股息红利', type: 'concept', stockCount: 105, changePct: -0.35, amount: 386e8, turnover: 0.78, netInflow: -14.2e8, netInflowRatio: -3.68, leadCode: '600900', leadName: '长江电力', leadChangePct: -0.48 },
    { code: 'gn_cxy', name: '创新药', type: 'concept', stockCount: 92, changePct: -0.84, amount: 298e8, turnover: 1.88, netInflow: -18.4e8, netInflowRatio: -6.17, leadCode: '920319', leadName: '天广实', leadChangePct: 29.9 },
  ]

  return { industries, concepts }
}

function buildPreviewBarometer(): MarketBarometer {
  const nowStr = new Date().toLocaleTimeString('zh-CN', { hour12: false })
  const indices: IndexQuote[] = [
    { code: 'sh000001', symbol: 'sh000001', name: '上证指数', region: 'cn', price: 3384.62, change: 32.18, changePct: 0.96, amount: 6124e8, amplitude: 1.18, updatedAt: nowStr },
    { code: 'sz399001', symbol: 'sz399001', name: '深证成指', region: 'cn', price: 10726.45, change: 156.82, changePct: 1.48, amount: 8688e8, amplitude: 1.62, updatedAt: nowStr },
    { code: 'sz399006', symbol: 'sz399006', name: '创业板指', region: 'cn', price: 2218.74, change: 46.92, changePct: 2.16, amount: 3926e8, amplitude: 2.34, updatedAt: nowStr },
    { code: 'sh000688', symbol: 'sh000688', name: '科创50', region: 'cn', price: 1036.18, change: 27.45, changePct: 2.72, amount: 1482e8, amplitude: 2.95, updatedAt: nowStr },
    { code: 'bj899050', symbol: 'bj899050', name: '北证50', region: 'cn', price: 1294.36, change: 23.12, changePct: 1.82, amount: 286e8, amplitude: 2.48, updatedAt: nowStr },
    { code: 'sh000300', symbol: 'sh000300', name: '沪深300', region: 'cn', price: 3982.15, change: 41.26, changePct: 1.05, amount: 3840e8, amplitude: 1.21, updatedAt: nowStr },
  ]

  const globalIndices: IndexQuote[] = [
    { code: 'r_hkHSI', name: '恒生指数', region: 'global', price: 22845.3, change: 312.6, changePct: 1.39, amount: 0, amplitude: 1.54, updatedAt: nowStr },
    { code: 'r_hkHSTECH', name: '恒生科技', region: 'global', price: 5412.8, change: 118.4, changePct: 2.24, amount: 0, amplitude: 2.61, updatedAt: nowStr },
    { code: 'usIXIC', name: '纳斯达克', region: 'global', price: 19428.65, change: 148.2, changePct: 0.77, amount: 0, amplitude: 1.12, updatedAt: nowStr },
    { code: 'usINX', name: '标普500', region: 'global', price: 5984.12, change: 24.85, changePct: 0.42, amount: 0, amplitude: 0.68, updatedAt: nowStr },
    { code: 'hf_CHA50CFD', name: '富时中国A50', region: 'global', price: 13562.0, change: 128.5, changePct: 0.96, amount: 0, amplitude: 1.15, updatedAt: nowStr },
    { code: 'hf_GC', name: '纽约黄金', region: 'global', price: 3142.8, change: 28.4, changePct: 0.91, amount: 0, amplitude: 1.24, updatedAt: nowStr },
    { code: 'fx_susdcnh', name: '离岸人民币', region: 'global', price: 7.2412, change: -0.0148, changePct: -0.2, amount: 0, amplitude: 0.31, updatedAt: nowStr },
  ]

  const { industries, concepts } = buildPreviewSectors()

  const limitUpLadder: LimitUpStock[] = [
    { code: '002050', name: '三花智控', industry: '人形机器人', price: 31.88, changePct: 9.99, continuousDays: 4, openCount: 0, firstSealTime: '09:34:18', sealAmount: 4.82e8, turnover: 5.42, amount: 62.1e8 },
    { code: '002230', name: '科大讯飞', industry: '软件开发', price: 54.6, changePct: 10.01, continuousDays: 3, openCount: 1, firstSealTime: '10:08:42', sealAmount: 3.16e8, turnover: 6.18, amount: 74.3e8 },
    { code: '300308', name: '中际旭创', industry: '通信设备', price: 146.2, changePct: 10.02, continuousDays: 3, openCount: 0, firstSealTime: '09:42:15', sealAmount: 5.64e8, turnover: 5.56, amount: 88.6e8 },
    { code: '688256', name: '寒武纪', industry: '半导体', price: 642.0, changePct: 19.99, continuousDays: 2, openCount: 1, firstSealTime: '10:25:03', sealAmount: 2.94e8, turnover: 3.41, amount: 91.2e8 },
    { code: '601138', name: '工业富联', industry: '消费电子', price: 25.48, changePct: 10.02, continuousDays: 2, openCount: 0, firstSealTime: '09:51:20', sealAmount: 6.12e8, turnover: 1.38, amount: 68.9e8 },
    { code: '002371', name: '北方华创', industry: '半导体', price: 418.9, changePct: 10.0, continuousDays: 2, openCount: 0, firstSealTime: '10:14:36', sealAmount: 2.45e8, turnover: 2.08, amount: 46.2e8 },
    { code: '920319', name: '天广实', industry: '生物制品', price: 80.37, changePct: 29.9, continuousDays: 2, openCount: 2, firstSealTime: '11:02:11', sealAmount: 0.86e8, turnover: 8.12, amount: 6.4e8 },
    { code: '688981', name: '中芯国际', industry: '半导体', price: 96.85, changePct: 10.0, continuousDays: 1, openCount: 1, firstSealTime: '13:18:22', sealAmount: 4.38e8, turnover: 5.82, amount: 112.4e8 },
    { code: '300750', name: '宁德时代', industry: '电池', price: 248.6, changePct: 10.0, continuousDays: 1, openCount: 0, firstSealTime: '13:42:08', sealAmount: 5.21e8, turnover: 0.96, amount: 96.8e8 },
    { code: '300059', name: '东方财富', industry: '证券', price: 24.36, changePct: 10.01, continuousDays: 1, openCount: 1, firstSealTime: '14:05:19', sealAmount: 3.92e8, turnover: 3.38, amount: 108.2e8 },
    { code: '601899', name: '紫金矿业', industry: '贵金属', price: 18.42, changePct: 10.04, continuousDays: 1, openCount: 0, firstSealTime: '14:16:44', sealAmount: 2.18e8, turnover: 1.39, amount: 52.3e8 },
    { code: '688001', name: '华兴源创', industry: '半导体', price: 32.45, changePct: 19.98, continuousDays: 1, openCount: 0, firstSealTime: '14:31:50', sealAmount: 1.12e8, turnover: 2.52, amount: 3.6e8 },
  ]

  const history: BarometerHistoryPoint[] = []
  const cycleLeads = ['半导体', 'AI 算力', '人形机器人', '电池', '证券', '贵金属']
  for (let i = 29; i >= 0; i--) {
    const wave = Math.sin(i * 0.34) * 18 + Math.cos(i * 0.17) * 9
    const sentiment = Math.round(Math.max(18, Math.min(86, 56 + wave)))
    const shChangePct = Number(((sentiment - 50) * 0.042 + Math.sin(i) * 0.25).toFixed(2))
    const totalAmount = Math.round((1.05 + (sentiment / 100) * 0.68) * 1e12)
    const upCount = Math.round(1100 + (sentiment / 100) * 3200)
    const downCount = Math.max(400, 5100 - upCount)
    history.push({
      tradeDate: formatDateOffset(i),
      sentiment,
      shChangePct,
      totalAmount,
      upCount,
      downCount,
      ztCount: Math.round(22 + (sentiment / 100) * 78),
      dtCount: Math.max(2, Math.round(32 - (sentiment / 100) * 28)),
      leadSectors: [cycleLeads[i % cycleLeads.length], cycleLeads[(i + 2) % cycleLeads.length]],
    })
  }
  history[history.length - 1] = {
    tradeDate: formatDateOffset(0),
    sentiment: 64,
    shChangePct: 0.96,
    totalAmount: 1.4812e12,
    upCount: 3512,
    downCount: 1468,
    ztCount: 78,
    dtCount: 6,
    leadSectors: ['半导体', 'AI 算力'],
  }

  return {
    indices,
    globalIndices,
    breadth: {
      upCount: 3512,
      downCount: 1468,
      flatCount: 142,
      activeCount: 5122,
      ztCount: 78,
      dtCount: 6,
      zbCount: 21,
      zbRate: 21.2,
      poolDate: formatDateOffset(0),
      distribution: [
        { key: 'limit-up', label: '涨停', count: 78 },
        { key: 'big-up', label: '大涨 ≥5%', count: 294 },
        { key: 'up', label: '上涨', count: 3140 },
        { key: 'flat', label: '平盘', count: 142 },
        { key: 'down', label: '下跌', count: 1384 },
        { key: 'big-down', label: '大跌 ≤-5%', count: 78 },
        { key: 'limit-down', label: '跌停', count: 6 },
      ],
      totalAmount: 1.4812e12,
      amountDeltaRatio: 11.6,
      mainNetInflow: 186.4e8,
    },
    sentiment: {
      score: 64,
      level: sentimentMeta(64).level,
      summary: '赚钱效应偏暖，科技主线量价齐升，封板稳定性良好。',
      factors: [
        { key: 'breadth', label: '市场宽度', weight: 30, score: 69, detail: '上涨占比 70.5%（3512 涨 / 1468 跌）' },
        { key: 'limit', label: '涨跌停强弱', weight: 25, score: 74, detail: '涨停 78 家 vs 跌停 6 家，最高 4 连板' },
        { key: 'seal', label: '封板稳定性', weight: 15, score: 61, detail: '炸板 21 家，炸板率 21.2%' },
        { key: 'index', label: '核心指数动能', weight: 15, score: 58, detail: '四大指数均收红，科创50 +2.72% 领跑' },
        { key: 'volume', label: '成交量能', weight: 15, score: 56, detail: '两市 1.48 万亿，较前日放量 +11.6%' },
      ],
    },
    limitUpLadder,
    leadIndustries: industries.slice(0, 6),
    lagIndustries: [...industries].sort((a, b) => a.changePct - b.changePct).slice(0, 6),
    leadConcepts: concepts.slice(0, 6),
    topInflowSectors: [...industries, ...concepts].sort((a, b) => b.netInflow - a.netInflow).slice(0, 6),
    history,
    isTradingSession: true,
    fetchedAt: Math.floor(Date.now() / 1000),
    sources: ['preview'],
    warnings: ['当前为浏览器预览模式样例数据，桌面端将直连腾讯/新浪/东财实时数据源。'],
  }
}

const PREVIEW_NEWS: NewsItem[] = [
  {
    id: 'news-01', source: 'eastmoney', publishedAt: Math.floor(Date.now() / 1000) - 180, timeText: '14:42',
    title: '工信部印发算力基础设施高质量发展行动细则，明确国产智能算力占比目标',
    summary: '细则提出加快智算中心集群与高速光互联部署，加大对自主可控芯片及大模型推理生态的政策与财政贴息支持。',
    importance: 'highlight', category: 'policy',
    relatedSectors: ['半导体', 'AI 算力', 'CPO 光模块'],
    relatedStocks: [{ code: '688981', name: '中芯国际' }, { code: '688256', name: '寒武纪' }, { code: '300308', name: '中际旭创' }],
    url: 'https://finance.eastmoney.com/',
  },
  {
    id: 'news-02', source: 'sina', publishedAt: Math.floor(Date.now() / 1000) - 420, timeText: '14:38',
    title: '央行开展 7 天期逆回购操作维护季末流动性平稳，资金面维持宽松',
    summary: '银行间 DR007 加权利率回落至政策利率附近，市场对二季度结构性降准预期有所升温。',
    importance: 'highlight', category: 'policy',
    relatedSectors: ['证券', '银行'],
    relatedStocks: [{ code: '300059', name: '东方财富' }, { code: '600036', name: '招商银行' }],
    url: 'https://finance.sina.com.cn/',
  },
  {
    id: 'news-03', source: 'eastmoney', publishedAt: Math.floor(Date.now() / 1000) - 760, timeText: '14:32',
    title: '两市成交额突破 1.48 万亿元，较上一交易日同期放量超 11%',
    summary: '午后半导体与人形机器人板块持续走强，主力资金净流入居前，创业板指与科创50 涨幅均超 2%。',
    importance: 'normal', category: 'market',
    relatedSectors: ['半导体', '人形机器人', '证券'],
    relatedStocks: [{ code: '300059', name: '东方财富' }],
    url: 'https://finance.eastmoney.com/',
  },
  {
    id: 'news-04', source: 'sina', publishedAt: Math.floor(Date.now() / 1000) - 1100, timeText: '14:26',
    title: '头部整车厂披露人形机器人产线试点进展，核心执行器定点加速落地',
    summary: '多家产业链 Tier-1 供应商进入小批量交付验证阶段，丝杠、热管理与灵巧手环节景气度提升。',
    importance: 'highlight', category: 'industry',
    relatedSectors: ['人形机器人', '汽车整车'],
    relatedStocks: [{ code: '002050', name: '三花智控' }, { code: '002594', name: '比亚迪' }],
    url: 'https://finance.sina.com.cn/',
  },
  {
    id: 'news-05', source: 'eastmoney', publishedAt: Math.floor(Date.now() / 1000) - 1540, timeText: '14:19',
    title: '宁德时代发布新一代高能量密度凝聚态与固态电池路线图，2027 年实现小批量装车',
    summary: '公司表示研发投入持续向全固态电芯与快充储能倾斜，海外欧洲基地产能爬坡顺利。',
    importance: 'highlight', category: 'company',
    relatedSectors: ['电池', '固态电池'],
    relatedStocks: [{ code: '300750', name: '宁德时代' }],
    url: 'https://finance.eastmoney.com/',
  },
  {
    id: 'news-06', source: 'sina', publishedAt: Math.floor(Date.now() / 1000) - 1980, timeText: '14:12',
    title: '国际现货黄金站上 3140 美元/盎司关口，刷新阶段新高',
    summary: '全球央行购金需求与降息预期共振，国内贵金属与铜金矿企盈利弹性显著增强。',
    importance: 'normal', category: 'global',
    relatedSectors: ['贵金属', '黄金概念'],
    relatedStocks: [{ code: '601899', name: '紫金矿业' }],
    url: 'https://finance.sina.com.cn/',
  },
  {
    id: 'news-07', source: 'eastmoney', publishedAt: Math.floor(Date.now() / 1000) - 2420, timeText: '14:04',
    title: '中际旭创：800G/1.6T 高速光模块订单饱满，东南亚产能利用率维持高位',
    summary: '公司在投资者互动平台表示，北美及国内云厂商资本开支指引积极，高阶光模块出货占比持续提升。',
    importance: 'normal', category: 'company',
    relatedSectors: ['通信设备', 'CPO 光模块', 'AI 算力'],
    relatedStocks: [{ code: '300308', name: '中际旭创' }],
    url: 'https://finance.eastmoney.com/',
  },
  {
    id: 'news-08', source: 'sina', publishedAt: Math.floor(Date.now() / 1000) - 2900, timeText: '13:56',
    title: '发改委：加力扩围实施消费品以旧换新政策，扩大绿色智能家电与新能源车补贴覆盖',
    summary: '首批超长期特别国债支持资金加快下达地方，有望带动 Q2 社零及耐用品换新需求回暖。',
    importance: 'highlight', category: 'policy',
    relatedSectors: ['家电行业', '汽车整车'],
    relatedStocks: [{ code: '000333', name: '美的集团' }, { code: '002594', name: '比亚迪' }],
    url: 'https://finance.sina.com.cn/',
  },
  {
    id: 'news-09', source: 'eastmoney', publishedAt: Math.floor(Date.now() / 1000) - 3480, timeText: '13:47',
    title: '北方华创：晶圆厂扩产周期带动刻蚀、薄膜沉积设备订单同比稳健增长',
    summary: '国产半导体设备平台化优势进一步巩固，先进制程工艺验证覆盖率持续抬升。',
    importance: 'normal', category: 'company',
    relatedSectors: ['半导体', '国产芯片'],
    relatedStocks: [{ code: '002371', name: '北方华创' }],
    url: 'https://finance.eastmoney.com/',
  },
  {
    id: 'news-10', source: 'sina', publishedAt: Math.floor(Date.now() / 1000) - 4100, timeText: '13:36',
    title: '恒生科技指数午后涨超 2.2%，南向资金净买入超 85 亿港元',
    summary: '港股互联网与 AI 应用权重领涨，风险偏好回暖同步传导至 A 股科创与软件板块。',
    importance: 'normal', category: 'global',
    relatedSectors: ['AI 智能体', '软件开发'],
    relatedStocks: [{ code: '002230', name: '科大讯飞' }],
    url: 'https://finance.sina.com.cn/',
  },
  {
    id: 'news-11', source: 'eastmoney', publishedAt: Math.floor(Date.now() / 1000) - 4680, timeText: '13:27',
    title: '贵州茅台发布年度分红回报规划进展，现金分红率维持 75% 高水平',
    summary: '公司强调持续优化直销与 i茅台渠道结构，稳步推进市值管理与股东长期回报。',
    importance: 'normal', category: 'company',
    relatedSectors: ['酿酒行业', '高股息红利'],
    relatedStocks: [{ code: '600519', name: '贵州茅台' }, { code: '000858', name: '五粮液' }],
    url: 'https://finance.eastmoney.com/',
  },
  {
    id: 'news-12', source: 'sina', publishedAt: Math.floor(Date.now() / 1000) - 5400, timeText: '13:15',
    title: '医疗器械集采规则征求意见稿强调“反内卷、稳质量”，高端创新产品获豁免窗口',
    summary: '业内人士指出，政策边际缓和利好具备海外放量能力与高端影像/监护壁垒的龙头企业。',
    importance: 'normal', category: 'policy',
    relatedSectors: ['医疗器械'],
    relatedStocks: [{ code: '300760', name: '迈瑞医疗' }],
    url: 'https://finance.sina.com.cn/',
  },
  {
    id: 'news-13', source: 'eastmoney', publishedAt: Math.floor(Date.now() / 1000) - 6100, timeText: '11:28',
    title: '工业富联：AI 服务器机柜交付爬坡提速，液冷解决方案渗透率提升',
    summary: '云服务商液冷架构切换加速，公司高精度结构件与整机组装业务盈利结构持续改善。',
    importance: 'normal', category: 'company',
    relatedSectors: ['消费电子', 'AI 算力'],
    relatedStocks: [{ code: '601138', name: '工业富联' }],
    url: 'https://finance.eastmoney.com/',
  },
  {
    id: 'news-14', source: 'sina', publishedAt: Math.floor(Date.now() / 1000) - 7200, timeText: '11:10',
    title: '美联储最新会议纪要显示多数官员认可通胀温和回落，美债收益率小幅下行',
    summary: '十年期美债收益率回落 4bp，离岸人民币小幅走强，外资对新兴市场成长风格配置意愿抬升。',
    importance: 'normal', category: 'global',
    relatedSectors: ['贵金属', 'AI 算力'],
    relatedStocks: [{ code: '601899', name: '紫金矿业' }],
    url: 'https://finance.sina.com.cn/',
  },
  {
    id: 'news-15', source: 'eastmoney', publishedAt: Math.floor(Date.now() / 1000) - 8400, timeText: '10:48',
    title: '电网设备招标规模同比增 18%，特高压及配网数字化改造提速',
    summary: '新能源装机消纳需求推动主网与配网同步扩容，一二次融合设备企业订单可见度增强。',
    importance: 'normal', category: 'industry',
    relatedSectors: ['电网设备', '电力行业'],
    relatedStocks: [{ code: '830001', name: '国电科环' }, { code: '600900', name: '长江电力' }],
    url: 'https://finance.eastmoney.com/',
  },
]

function defaultPreviewDigests(): PolicyDigest[] {
  return [
    {
      id: 1001,
      kind: 'daily_policy',
      title: `${formatDateOffset(0)} 今日盘面与政策影响复盘`,
      sourceRef: '聚合 15 条核心快讯 + 当日市场晴雨表',
      impacts: [
        {
          event: '工信部明确国产智能算力占比与高速光互联部署目标',
          direction: 'bullish',
          sector: '半导体 / AI 算力',
          logic: '[事实] 政策直接定向支持自主芯片与智算集群财政贴息 → [推断] 算力基建资本开支确定性抬升，国产芯片、光模块与 AI 服务器链条形成业绩+估值共振。',
          stocks: [{ code: '688981', name: '中芯国际' }, { code: '300308', name: '中际旭创' }, { code: '688256', name: '寒武纪' }],
          sustainability: '中期主线',
        },
        {
          event: '发改委加力扩围以旧换新补贴覆盖智能家电与新能源车',
          direction: 'bullish',
          sector: '家电行业 / 汽车整车',
          logic: '[事实] 超长期特别国债资金加快下达地方 → [推断] 龙头车企与白电龙头内销增速获托底，渠道去库与均价结构改善。',
          stocks: [{ code: '002594', name: '比亚迪' }, { code: '000333', name: '美的集团' }],
          sustainability: '中期主线',
        },
        {
          event: '国际金价站上 3140 美元/盎司 + 美债收益率回落',
          direction: 'bullish',
          sector: '贵金属',
          logic: '[事实] 金价创阶段新高且流动性边际转松 → [推断] 资源自给率高的金铜矿企吨毛利扩张。',
          stocks: [{ code: '601899', name: '紫金矿业' }],
          sustainability: '短期催化',
        },
        {
          event: '成长风格吸金导致高股息防御板块短期虹吸承压',
          direction: 'bearish',
          sector: '电力行业 / 银行',
          logic: '[事实] 今日主力资金向科技成长集中，电力与高股息板块呈净流出 → [推断] 风险偏好偏暖阶段防御板块以震荡消化为主，适合回踩关注股息率保护。',
          stocks: [{ code: '600900', name: '长江电力' }, { code: '600036', name: '招商银行' }],
          sustainability: '短期催化',
        },
      ],
      content: [
        `## ${formatDateOffset(0)} 盘面与政策传导复盘`,
        '',
        '### 一、大盘情绪与资金脉络',
        '- **[事实]** 市场情绪温度 **64（偏暖）**，两市成交额 **1.48 万亿**（较前日放量 +11.6%），上涨 3512 家、涨停 78 家、炸板率 21.2%。',
        '- **[推断]** 放量普涨配合科创50（+2.72%）与创业板指（+2.16%）领跑，资金明显由防御红利切换至科技成长主线。',
        '',
        '### 二、核心政策传导链',
        '1. **国产算力细则**：财政贴息 + 国产化比例硬约束，直接抬升半导体设备/晶圆代工与光模块订单能见度。',
        '2. **消费以旧换新扩围**：对冲外需扰动，利好内需占比高、渠道掌控力强的整车与白电龙头。',
        '3. **海外流动性**：美债收益率小幅回落 + 离岸人民币企稳，降低外资风险折价。',
        '',
        '> **免责声明**：本复盘基于公开快讯与盘面事实整理，仅作个人投研辅助，不构成任何投资建议或收益承诺。',
      ].join('\n'),
      modelName: 'preview-analyst',
      createdAt: Math.floor(Date.now() / 1000) - 600,
    },
  ]
}

function readPreviewDigests(): PolicyDigest[] {
  try {
    const raw = localStorage.getItem(PREVIEW_DIGESTS_KEY)
    if (raw) {
      const parsed = JSON.parse(raw) as PolicyDigest[]
      if (Array.isArray(parsed)) return parsed
    }
  } catch {
    // 忽略损坏缓存
  }
  const seeded = defaultPreviewDigests()
  try {
    localStorage.setItem(PREVIEW_DIGESTS_KEY, JSON.stringify(seeded))
  } catch {
    // 忽略
  }
  return seeded
}

function writePreviewDigests(list: PolicyDigest[]): void {
  try {
    localStorage.setItem(PREVIEW_DIGESTS_KEY, JSON.stringify(list))
  } catch {
    // 忽略
  }
}

// ---------------------------------------------------------------------------
// 确定性个股研究台样例构造（覆盖 150 根 K 线、技术指标、5 年估值分位、8 期财报、20 日资金流）
// ---------------------------------------------------------------------------

function hashSeed(str: string): number {
  let h = 2166136261
  for (let i = 0; i < str.length; i++) {
    h ^= str.charCodeAt(i)
    h = Math.imul(h, 16777619)
  }
  return h >>> 0
}

function makeRng(seed: number): () => number {
  let s = seed || 1
  return () => {
    s = (Math.imul(1664525, s) + 1013904223) >>> 0
    return s / 4294967296
  }
}

function buildPreviewDeepProfile(code: string, period: KLinePeriod = 'day'): StockDeepProfile {
  const clean = code.trim().replace(/^(sh|sz|bj)/i, '')
  const rows = previewRows()
  const row = rows.find((r) => r.code === clean) ?? {
    code: clean || '600519',
    name: `示例标的 ${clean || '600519'}`,
    exchange: clean.startsWith('6') ? 'sh' : clean.startsWith('8') || clean.startsWith('9') ? 'bj' : 'sz',
    board: clean.startsWith('688') ? 'star' : clean.startsWith('300') ? 'chinext' : clean.startsWith('6') ? 'sh-main' : 'sz-main',
    secId: `${clean.startsWith('6') ? '1' : '0'}.${clean}`,
    price: 58.6,
    changePct: 1.85,
    fetchedAt: Math.floor(Date.now() / 1000),
    industry: '半导体',
    marketCap: 420e8,
    pe: 28.4,
    pb: 3.6,
    amount: 12.6e8,
    turnover: 2.15,
    listedAt: 20180518,
    watched: false,
    inPortfolio: false,
  }

  const rng = makeRng(hashSeed(`${row.code}:${period}`))
  const barCount = period === 'month' ? 60 : period === 'week' ? 120 : 160
  const stepDays = period === 'month' ? 30 : period === 'week' ? 7 : 1
  const endPrice = row.price > 0 ? row.price : 42.5

  // 从目标收盘价倒推 160 根真实感 K 线，确保最后一根精确落在当前价
  const closes = new Array<number>(barCount)
  closes[barCount - 1] = endPrice
  for (let i = barCount - 2; i >= 0; i--) {
    const drift = -0.0008 + Math.sin(i * 0.14) * 0.004
    const shock = (rng() - 0.49) * (period === 'day' ? 0.036 : period === 'week' ? 0.068 : 0.11)
    closes[i] = Math.max(1.2, Number((closes[i + 1] / (1 + drift + shock)).toFixed(2)))
  }

  const kline: KLineBar[] = []
  let prevClose = closes[0] * 0.992
  for (let i = 0; i < barCount; i++) {
    const close = closes[i]
    const open = i === 0 ? Number((close * 0.995).toFixed(2)) : Number((prevClose * (1 + (rng() - 0.5) * 0.012)).toFixed(2))
    const spread = Math.max(Math.abs(close - open), close * (0.006 + rng() * 0.022))
    const high = Number((Math.max(open, close) + spread * (0.35 + rng() * 0.65)).toFixed(2))
    const low = Number(Math.max(0.5, Math.min(open, close) - spread * (0.35 + rng() * 0.65)).toFixed(2))
    const changePct = prevClose > 0 ? Number((((close - prevClose) / prevClose) * 100).toFixed(2)) : 0
    const amplitude = prevClose > 0 ? Number((((high - low) / prevClose) * 100).toFixed(2)) : 0
    const baseAmt = row.amount > 0 ? row.amount : 10e8
    const amount = Math.round(baseAmt * (0.55 + rng() * 0.95) * (period === 'day' ? 1 : period === 'week' ? 4.8 : 20))
    const volume = Math.max(100, Math.round(amount / Math.max(1, close) / 100))
    const turnover = Number(((row.turnover > 0 ? row.turnover : 1.5) * (0.6 + rng() * 0.85)).toFixed(2))
    kline.push({
      date: formatDateOffset((barCount - 1 - i) * stepDays),
      open,
      close,
      high,
      low,
      volume,
      amount,
      amplitude,
      changePct,
      turnover,
    })
    prevClose = close
  }

  const series = computeKLineIndicators(kline)
  const lastIdx = kline.length - 1
  const lastBar = kline[lastIdx]
  const ma5 = series.ma5[lastIdx] ?? endPrice
  const ma10 = series.ma10[lastIdx] ?? endPrice
  const ma20 = series.ma20[lastIdx] ?? endPrice
  const ma60 = series.ma60[lastIdx] ?? endPrice
  const maAlignment = ma5 > ma10 && ma10 > ma20 && ma20 > ma60
    ? '多头排列'
    : ma5 < ma10 && ma10 < ma20 && ma20 < ma60
      ? '空头排列'
      : '均线粘合震荡'

  const dif = series.dif[lastIdx] ?? 0
  const dea = series.dea[lastIdx] ?? 0
  const hist = series.macdHist[lastIdx] ?? 0
  const prevDif = series.dif[Math.max(0, lastIdx - 1)] ?? dif
  const prevDea = series.dea[Math.max(0, lastIdx - 1)] ?? dea
  const macdSignal = prevDif <= prevDea && dif > dea
    ? '金叉'
    : prevDif >= prevDea && dif < dea
      ? '死叉'
      : hist > 0
        ? '红柱放大'
        : '绿柱缩短'

  const rsi14 = series.rsi14[lastIdx] ?? 54.2
  const rsiState = rsi14 >= 70 ? '超买' : rsi14 <= 30 ? '超卖' : '中性'
  const bollUpper = series.bollUpper[lastIdx] ?? Number((endPrice * 1.08).toFixed(2))
  const bollMid = series.bollMid[lastIdx] ?? endPrice
  const bollLower = series.bollLower[lastIdx] ?? Number((endPrice * 0.92).toFixed(2))
  const bollPosition = bollUpper > bollLower
    ? Number((((endPrice - bollLower) / (bollUpper - bollLower)) * 100).toFixed(1))
    : 50

  const high52w = Math.max(...kline.map((b) => b.high))
  const low52w = Math.min(...kline.map((b) => b.low))
  const price52wPct = high52w > low52w ? Number((((endPrice - low52w) / (high52w - low52w)) * 100).toFixed(1)) : 50

  // 计算最大回撤
  let peak = kline[0].high
  let peakDate = kline[0].date
  let maxDd = 0
  let ddStart = kline[0].date
  let ddEnd = kline[0].date
  for (const b of kline) {
    if (b.high > peak) {
      peak = b.high
      peakDate = b.date
    }
    const dd = (b.low - peak) / peak
    if (dd < maxDd) {
      maxDd = dd
      ddStart = peakDate
      ddEnd = b.date
    }
  }

  const retAt = (lookback: number): number => {
    const idx = Math.max(0, lastIdx - lookback)
    const base = kline[idx]?.close || endPrice
    return Number((((endPrice - base) / base) * 100).toFixed(2))
  }
  const return1M = retAt(20)
  const return3M = retAt(60)
  const return6M = retAt(120)
  const return1Y = retAt(lastIdx)

  const technical: TechnicalSnapshot = {
    ma5, ma10, ma20, ma60, maAlignment,
    macdDif: dif, macdDea: dea, macdHist: hist, macdSignal,
    rsi14, rsiState,
    bollUpper, bollMid, bollLower, bollPosition,
    volumeRatio: Number((0.95 + rng() * 0.85).toFixed(2)),
    volatility20d: Number((22 + rng() * 16).toFixed(1)),
    volatility60d: Number((24 + rng() * 14).toFixed(1)),
    maxDrawdown1Y: Number((maxDd * 100).toFixed(2)),
    maxDrawdownStart: ddStart,
    maxDrawdownEnd: ddEnd,
    high52w: Number(high52w.toFixed(2)),
    low52w: Number(low52w.toFixed(2)),
    price52wPct,
    return1M,
    return3M,
    return6M,
    return1Y,
    excess1M: Number((return1M - 2.4).toFixed(2)),
    excess3M: Number((return3M - 5.1).toFixed(2)),
    excess6M: Number((return6M - 8.6).toFixed(2)),
    excess1Y: Number((return1Y - 12.2).toFixed(2)),
    beta: Number((0.78 + rng() * 0.56).toFixed(2)),
    series,
  }

  // 估值历史分位（1Y/3Y/5Y + 60 点走势曲线）
  const basePe = row.pe > 0 ? row.pe : 26.5
  const basePb = row.pb > 0 ? row.pb : 3.8
  const pePct5Y = row.code === '600519' ? 18.4 : row.code === '300750' ? 24.6 : Number((16 + rng() * 68).toFixed(1))
  const pePct3Y = Number(Math.max(4, Math.min(96, pePct5Y + (rng() - 0.45) * 16)).toFixed(1))
  const pePct1Y = Number(Math.max(5, Math.min(95, pePct3Y + (rng() - 0.45) * 18)).toFixed(1))
  const pbPct5Y = Number(Math.max(6, Math.min(94, pePct5Y + (rng() - 0.5) * 14)).toFixed(1))
  const pbPct3Y = Number(Math.max(6, Math.min(94, pbPct5Y + (rng() - 0.5) * 14)).toFixed(1))
  const pbPct1Y = Number(Math.max(6, Math.min(94, pbPct3Y + (rng() - 0.5) * 14)).toFixed(1))

  const valHistory: ValuationPoint[] = []
  for (let i = 59; i >= 0; i--) {
    const wave = Math.sin(i * 0.22) * 0.18 + Math.cos(i * 0.09) * 0.12
    const pe = i === 0 ? basePe : Number(Math.max(4, basePe * (1.06 + wave)).toFixed(2))
    const pb = i === 0 ? basePb : Number(Math.max(0.4, basePb * (1.05 + wave * 0.85)).toFixed(2))
    valHistory.push({ date: formatDateOffset(i * 30), pe, pb })
  }
  const allPe = valHistory.map((v) => v.pe)
  const allPb = valHistory.map((v) => v.pb)

  const valuation: ValuationLevel = {
    peTtm: row.pe,
    pbMrq: row.pb,
    pePct1Y: row.pe > 0 ? pePct1Y : -1,
    pePct3Y: row.pe > 0 ? pePct3Y : -1,
    pePct5Y: row.pe > 0 ? pePct5Y : -1,
    pbPct1Y,
    pbPct3Y,
    pbPct5Y,
    peMedian: Number((basePe * 1.12).toFixed(2)),
    peMin: Number(Math.min(...allPe).toFixed(2)),
    peMax: Number(Math.max(...allPe).toFixed(2)),
    pbMedian: Number((basePb * 1.1).toFixed(2)),
    pbMin: Number(Math.min(...allPb).toFixed(2)),
    pbMax: Number(Math.max(...allPb).toFixed(2)),
    peLevel: row.pe > 0 ? valuationZone(pePct5Y).label : '不适用',
    pbLevel: valuationZone(pbPct5Y).label,
    industryName: row.industry || '未分类',
    industryPeMedian: Number((basePe * 1.18).toFixed(2)),
    industryPbMedian: Number((basePb * 0.94).toFixed(2)),
    sampleDays: 1218,
    history: valHistory,
  }

  // 近 8 期核心财报
  const periodLabels = [
    ['2026-09-30', '2026三季报', '三季报'],
    ['2026-06-30', '2026中报', '中报'],
    ['2026-03-31', '2026一季报', '一季报'],
    ['2025-12-31', '2025年报', '年报'],
    ['2025-09-30', '2025三季报', '三季报'],
    ['2025-06-30', '2025中报', '中报'],
    ['2025-03-31', '2025一季报', '一季报'],
    ['2024-12-31', '2024年报', '年报'],
  ]
  const scaleRev = Math.max(8e8, (row.marketCap || 400e8) * 0.085)
  const financials: FinancialPeriod[] = periodLabels.map(([reportDate, reportName, reportType], idx) => {
    const seasonFactor = reportType === '年报' ? 1 : reportType === '三季报' ? 0.74 : reportType === '中报' ? 0.49 : 0.24
    const rev = Math.round(scaleRev * seasonFactor * (1.06 - idx * 0.025))
    const margin = row.industry === '酿酒行业' ? 52.4 : row.industry === '半导体' ? 18.6 : 16.2
    const netProfit = Math.round(rev * (margin / 100))
    const revYoY = Number((12.4 - idx * 0.9 + Math.sin(idx) * 3.2).toFixed(2))
    const npYoY = Number((15.8 - idx * 1.1 + Math.cos(idx) * 4.1).toFixed(2))
    return {
      reportDate,
      reportName,
      reportType,
      revenue: rev,
      revenueYoY: revYoY,
      netProfit,
      netProfitYoY: npYoY,
      deductNetProfit: Math.round(netProfit * 0.94),
      deductNetProfitYoY: Number((npYoY - 0.8).toFixed(2)),
      roe: Number((18.6 - idx * 0.45 + (row.code === '600519' ? 11.2 : 0)).toFixed(2)),
      roic: Number((14.2 - idx * 0.32 + (row.code === '600519' ? 9.6 : 0)).toFixed(2)),
      grossMargin: Number((row.industry === '酿酒行业' ? 91.8 : 34.6 + Math.sin(idx) * 1.8).toFixed(2)),
      netMargin: Number((margin + Math.cos(idx) * 0.8).toFixed(2)),
      debtRatio: Number((row.industry === '银行' ? 91.2 : row.industry === '酿酒行业' ? 18.4 : 42.6 - idx * 0.5).toFixed(2)),
      currentRatio: Number((row.industry === '酿酒行业' ? 4.6 : 1.85 + Math.sin(idx) * 0.12).toFixed(2)),
      eps: Number(((endPrice / Math.max(8, basePe)) * seasonFactor).toFixed(2)),
      bps: Number((endPrice / Math.max(0.6, basePb)).toFixed(2)),
      ocfPerShare: Number(((endPrice / Math.max(8, basePe)) * seasonFactor * 1.14).toFixed(2)),
      cashProfitRatio: Number((1.08 + Math.sin(idx) * 0.14).toFixed(2)),
    }
  })

  // 近 20 日主力资金流
  const capitalFlow: CapitalFlowDay[] = []
  for (let i = 19; i >= 0; i--) {
    const signBias = i < 5 ? 0.38 : 0.48
    const mainNet = Math.round(((rng() - signBias) * (row.amount || 10e8) * 0.18))
    const superLargeNet = Math.round(mainNet * (0.52 + rng() * 0.25))
    const largeNet = mainNet - superLargeNet
    const mediumNet = Math.round(-mainNet * 0.42)
    const smallNet = -mainNet - mediumNet
    const mainRatio = Number(((mainNet / Math.max(1e7, row.amount || 10e8)) * 100).toFixed(2))
    capitalFlow.push({
      date: formatDateOffset(i),
      mainNet,
      superLargeNet,
      largeNet,
      mediumNet,
      smallNet,
      mainRatio,
    })
  }

  const conceptMap: Record<string, string[]> = {
    '600519': ['白酒龙头', '核心资产', '高股息红利', 'MSCI中国', '沪股通标的'],
    '300750': ['动力电池', '固态电池', '储能龙头', '创业板权重', '深股通标的'],
    '688981': ['国产芯片', '晶圆代工', 'AI 算力', '科创50权重', '先进封装'],
    '300308': ['AI 算力', 'CPO 光模块', '算力互联', '出海高增', '深股通标的'],
    '002050': ['人形机器人', '新能源汽车热管理', '特斯拉链', '出海制造'],
  }
  const concepts = conceptMap[row.code] ?? [row.industry || '核心主线', '融资融券', '沪深股通', '机构重仓']

  const notices: StockNoticeItem[] = [
    { id: `${row.code}-n1`, title: `${row.name}：2026年第三季度报告正文`, date: formatDateOffset(6), category: '定期报告', url: 'https://data.eastmoney.com/notices/' },
    { id: `${row.code}-n2`, title: `${row.name}：关于推进股份回购及回报股东规划进展的公告`, date: formatDateOffset(14), category: '回购分红', url: 'https://data.eastmoney.com/notices/' },
    { id: `${row.code}-n3`, title: `${row.name}：投资者关系活动记录表（含产能与研发指引）`, date: formatDateOffset(22), category: '调研纪要', url: 'https://data.eastmoney.com/notices/' },
    { id: `${row.code}-n4`, title: `${row.name}：关于核心项目获得阶段性验收的提示性公告`, date: formatDateOffset(35), category: '重大事项', url: 'https://data.eastmoney.com/notices/' },
  ]

  const news: StockNewsItem[] = [
    { id: `${row.code}-nw1`, title: `机构点评 ${row.name}：主业景气度延续，关注毛利率与现金流兑现节奏`, date: formatDateOffset(1), source: '东方财富', url: 'https://finance.eastmoney.com/' },
    { id: `${row.code}-nw2`, title: `${row.industry || '行业'} 板块资金净流入居前，${row.name} 获主力连续加仓`, date: formatDateOffset(3), source: '新浪财经', url: 'https://finance.sina.com.cn/' },
    { id: `${row.code}-nw3`, title: `${row.name} 产业链上游订单反馈积极，Q4 排产预期稳健`, date: formatDateOffset(8), source: '证券时报', url: 'https://finance.eastmoney.com/' },
  ]

  const prevCloseQuote = Number((endPrice / (1 + (row.changePct || 0) / 100)).toFixed(2))

  return {
    code: row.code,
    name: row.name,
    period,
    quote: {
      code: row.code,
      name: row.name,
      exchange: row.exchange,
      board: row.board,
      industry: row.industry,
      price: endPrice,
      prevClose: prevCloseQuote,
      open: lastBar.open,
      high: lastBar.high,
      low: lastBar.low,
      change: Number((endPrice - prevCloseQuote).toFixed(2)),
      changePct: row.changePct,
      volume: lastBar.volume,
      amount: row.amount || lastBar.amount,
      turnover: row.turnover || lastBar.turnover,
      volumeRatio: technical.volumeRatio,
      amplitude: lastBar.amplitude,
      pe: row.pe,
      pb: row.pb,
      marketCap: row.marketCap,
      floatCap: Math.round(row.marketCap * 0.88),
      high52w: technical.high52w,
      low52w: technical.low52w,
      updatedAt: new Date().toLocaleTimeString('zh-CN', { hour12: false }),
    },
    concepts,
    inPortfolio: row.inPortfolio,
    holdingId: row.inPortfolio ? 101 : 0,
    watched: row.watched,
    kline,
    technical,
    valuation,
    financials,
    capitalFlow,
    notices,
    news,
    fetchedAt: Math.floor(Date.now() / 1000),
    warnings: ['当前为浏览器预览样例数据，桌面端将直连东财/腾讯/新浪实时行情与 F10 数据源。'],
  }
}

// ---------------------------------------------------------------------------
// 浏览器预览：AI 股票深度分析 + 收益回溯 + 多轮追问（localStorage 持久化）
// ---------------------------------------------------------------------------

function defaultPreviewAnalyses(): StockAIAnalysis[] {
  const now = Math.floor(Date.now() / 1000)
  return [
    {
      id: 2001,
      code: '600519',
      name: '贵州茅台',
      mode: 'debate',
      modelName: 'preview-committee',
      focus: '当前估值历史分位与高分红安全边际',
      priceAtAnalysis: 1518.0,
      changeAtAnalysis: -0.45,
      peAtAnalysis: 21.8,
      pbAtAnalysis: 8.2,
      sentimentAtTime: 52,
      decision: {
        score: 76,
        rating: '偏多观察',
        trend: '缩量筑底后温和修复，均线逐步多头收敛',
        valuationLevel: '近5年 18.4% 低估区间',
        riskLevel: '低',
        supportLevels: [1520, 1480],
        resistanceLevels: [1635, 1690],
        oneLineThesis: '5 年估值处于底部低估带叠加 75% 高分红锚，赔率与防御属性突出，等待批价企稳催化。',
        catalysts: ['75% 现金分红回报规划兑现', '近5年 PE 分位低于 20% 历史底部', '外资与长线红利资金回补'],
        risks: ['高端商务消费恢复斜率偏慢', '渠道批价阶段性波动影响情绪'],
      },
      content: [
        '### 【1 核心事实与数据校验】',
        '- **[事实]** 分析时股价 **¥1,518.00**，PE(TTM) **21.8x**（处于近 5 年 18.4% 低估分位），毛利率 91.8%，加权 ROE 29.8%。',
        '- **[事实]** 现金流质量优异，净现比持续高于 1.05，资产负债率仅 18.4%。',
        '',
        '### 【2 历史水平与估值锚】',
        '- 当前 PE 显著低于自身 5 年中位数，与酿酒行业中位数相比具备强龙头溢价与更高股息保护。',
        '',
        '### 【3 基本面与资金面体检】',
        '- 直销与 i茅台占比稳步提升，近 5 日主力资金由流出转为温和回流。',
        '',
        '### 【4 政策/新闻催化与板块共振】',
        '- 消费扩围与市值管理政策强化核心资产底部承接。',
        '',
        '### 【5 多空论点与反证清单】',
        '- **多头**：高毛利护城河 + 股息率锚定下行空间。',
        '- **空头反证**：若连续两季营收增速跌破 8% 或批价跌破关键心理位，则需重新评估估值中枢。',
        '',
        '### 【6 条件触发式观察策略】',
        '1. 若放量站稳 ¥1,635 且批价企稳 → 趋势确认度提升 → 关注右侧延续性。',
        '2. 若回踩 ¥1,520 缩量企稳 → 估值安全边际强化 → 列入分批观察区。',
        '',
        '> **免责声明**：本研报基于公开数据生成，仅作投研记录与辅助思考，不构成投资建议。',
      ].join('\n'),
      debateLog: [
        '#### 多头陈述（基本面与技术面）',
        '- 5 年 PE 百分位低于 20%，ROE 接近 30% 且自由现金流充沛，具备典型「好公司+合理低价」特征。',
        '- 日线 MACD 翻红，前期回撤已充分释放筹码压力。',
        '',
        '#### 空头反驳（独立风控视角）',
        '- 宏观消费复苏节奏仍有不确定性，市场对白酒长期增速中枢下移存在担忧。',
        '- 若科技成长风格持续虹吸资金，消费权重短期弹性可能落后大盘。',
        '',
        '#### 投委会终审结论',
        '- 给予 **76 分（偏多观察）**：安全边际充分但短期弹性有限，适合以分红+低分位视角中线跟踪。',
      ].join('\n'),
      createdAt: now - 86400 * 5,
      currentPrice: 1586.4,
      returnSincePct: Number((((1586.4 - 1518.0) / 1518.0) * 100).toFixed(2)),
      followupCount: 1,
    },
    {
      id: 2002,
      code: '300750',
      name: '宁德时代',
      mode: 'quick',
      modelName: 'preview-fast',
      focus: '固态电池路线与储能出海增速',
      priceAtAnalysis: 235.2,
      changeAtAnalysis: 1.12,
      peAtAnalysis: 20.3,
      pbAtAnalysis: 4.3,
      sentimentAtTime: 58,
      decision: {
        score: 81,
        rating: '偏多观察',
        trend: '均线多头排列，量能温和放大',
        valuationLevel: '近5年 24.6% 适中偏低',
        riskLevel: '中',
        supportLevels: [232, 224],
        resistanceLevels: [258, 272],
        oneLineThesis: '单位盈利韧性超预期叠加储能与固态电池技术领先，估值仍处于历史偏低区间。',
        catalysts: ['新一代凝聚态/固态电池路线图发布', '海外欧洲产能爬坡与储能高增', '主力资金连续净流入'],
        risks: ['海外贸易关税政策波动', '碳酸锂与行业产能利用率反复'],
      },
      content: [
        '### 【1 核心事实与数据校验】',
        '- **[事实]** 分析时股价 **¥235.20**，PE(TTM) **20.3x**（5 年分位 24.6%），ROE 18.6%，净现比 >1.1。',
        '',
        '### 【2 历史水平与估值锚】',
        '- 估值处于近 5 年较低四分位，相较新能源成长龙头具备明显估值修复空间。',
        '',
        '### 【3 基本面与资金面体检】',
        '- 储能电池出货占比抬升平滑动力电池周期，近 20 日主力资金整体呈净流入态势。',
        '',
        '### 【6 条件触发式观察策略】',
        '1. 若放量突破 ¥258 → 打开上行箱体 → 关注趋势加速。',
        '2. 若跌破 20 日均线 ¥232 且主力连续 3 日大幅净流出 → 降档观察。',
        '',
        '> **免责声明**：仅作个人投研辅助，不构成任何投资建议。',
      ].join('\n'),
      debateLog: '',
      createdAt: now - 86400 * 3,
      currentPrice: 248.6,
      returnSincePct: Number((((248.6 - 235.2) / 235.2) * 100).toFixed(2)),
      followupCount: 0,
    },
    {
      id: 2003,
      code: '688981',
      name: '中芯国际',
      mode: 'debate',
      modelName: 'preview-committee',
      focus: '国产替代景气度与资本开支折旧压力',
      priceAtAnalysis: 99.4,
      changeAtAnalysis: 3.85,
      peAtAnalysis: 89.2,
      pbAtAnalysis: 5.4,
      sentimentAtTime: 71,
      decision: {
        score: 68,
        rating: '中性震荡',
        trend: '高位放量震荡，短线乖离偏大',
        valuationLevel: 'PB 处于近3年偏高区间',
        riskLevel: '高',
        supportLevels: [89.5, 84.0],
        resistanceLevels: [102.5, 108.0],
        oneLineThesis: '国产算力与晶圆代工核心主线逻辑硬朗，但短期涨幅与折旧压力导致波动放大，宜回踩低吸勿追高。',
        catalysts: ['工信部国产智能算力政策细则', '产能利用率逐季回升'],
        risks: ['高额资本开支带来折旧拖累短期利润率', '高位换手率偏高，情绪退潮时回撤较大'],
      },
      content: [
        '### 【1 核心事实与数据校验】',
        '- **[事实]** 分析时股价 **¥99.40**，PB **5.4x**，换手率 5.82%，20 日年化波动率显著高于大盘。',
        '',
        '### 【5 多空论点与反证清单】',
        '- **多头**：自主可控战略地位不可替代，国产算力芯片流片需求旺盛。',
        '- **空头**：高 PE 叠加资本开支折旧，短期业绩兑现节奏落后于股价弹性。',
        '',
        '> **免责声明**：仅作个人投研辅助，不构成任何投资建议。',
      ].join('\n'),
      debateLog: '#### 多头陈述\n- 国产芯片景气主线核心中军，资金承接力极强。\n\n#### 空头反驳\n- 估值已计入较高预期，短线追高盈亏比偏低。\n\n#### 投委会终审\n- 综合评定 68 分（中性震荡），等待回踩 20 日线附近再评估。',
      createdAt: now - 86400 * 2,
      currentPrice: 96.85,
      returnSincePct: Number((((96.85 - 99.4) / 99.4) * 100).toFixed(2)),
      followupCount: 0,
    },
  ]
}

function defaultPreviewFollowups(): Record<number, StockAIFollowup[]> {
  const now = Math.floor(Date.now() / 1000)
  return {
    2001: [
      {
        id: 3001,
        analysisId: 2001,
        role: 'user',
        content: '如果后续跌破 1520 支撑位，应该如何调整观察策略？',
        modelName: '',
        createdAt: now - 86400 * 4,
      },
      {
        id: 3002,
        analysisId: 2001,
        role: 'assistant',
        content: '若有效跌破 **¥1,520**（收盘连续两日站不回且放量），建议按两步应对：\n1. **[校验基本面]** 优先核查飞天批价与季度直销增速是否出现预期外下滑；\n2. **[下移观察锚]** 将下一防守观察带下移至 **¥1,480**（对应近 5 年估值 15% 分位附近），等待缩量止跌与 MACD 底背离信号后再重新评估，切忌在放量阴线中盲目摊平。',
        modelName: 'preview-committee',
        createdAt: now - 86400 * 4 + 12,
      },
    ],
  }
}

function enrichAnalysisReturn(item: StockAIAnalysis, rows: StockRow[]): StockAIAnalysis {
  const live = rows.find((r) => r.code === item.code)
  const currentPrice = live && live.price > 0 ? live.price : item.currentPrice || item.priceAtAnalysis
  const returnSincePct = item.priceAtAnalysis > 0
    ? Number((((currentPrice - item.priceAtAnalysis) / item.priceAtAnalysis) * 100).toFixed(2))
    : 0
  return { ...item, currentPrice, returnSincePct }
}

function readPreviewAnalyses(): StockAIAnalysis[] {
  const rows = previewRows()
  const followupsMap = readPreviewFollowups()
  try {
    const raw = localStorage.getItem(PREVIEW_ANALYSES_KEY)
    if (raw) {
      const list = JSON.parse(raw) as StockAIAnalysis[]
      if (Array.isArray(list)) {
        return list.map((it) => ({
          ...enrichAnalysisReturn(it, rows),
          followupCount: countUserFollowups(followupsMap[it.id]),
        }))
      }
    }
  } catch {
    // 忽略损坏缓存
  }
  const seeded = defaultPreviewAnalyses()
  try {
    localStorage.setItem(PREVIEW_ANALYSES_KEY, JSON.stringify(seeded))
  } catch {
    // 忽略
  }
  return seeded.map((it) => ({
    ...enrichAnalysisReturn(it, rows),
    followupCount: countUserFollowups(followupsMap[it.id]),
  }))
}

function writePreviewAnalyses(list: StockAIAnalysis[]): void {
  try {
    localStorage.setItem(PREVIEW_ANALYSES_KEY, JSON.stringify(list))
  } catch {
    // 忽略
  }
}

function readPreviewFollowups(): Record<number, StockAIFollowup[]> {
  try {
    const raw = localStorage.getItem(PREVIEW_FOLLOWUPS_KEY)
    if (raw) {
      const parsed = JSON.parse(raw) as Record<number, StockAIFollowup[]>
      if (parsed && typeof parsed === 'object') return parsed
    }
  } catch {
    // 忽略
  }
  const seeded = defaultPreviewFollowups()
  try {
    localStorage.setItem(PREVIEW_FOLLOWUPS_KEY, JSON.stringify(seeded))
  } catch {
    // 忽略
  }
  return seeded
}

function writePreviewFollowups(map: Record<number, StockAIFollowup[]>): void {
  try {
    localStorage.setItem(PREVIEW_FOLLOWUPS_KEY, JSON.stringify(map))
  } catch {
    // 忽略
  }
}

function emitPreviewAIProgress(ev: StockAIProgressEvent): void {
  if (typeof window !== 'undefined') {
    window.dispatchEvent(new CustomEvent<StockAIProgressEvent>(AI_PROGRESS_EVENT, { detail: ev }))
  }
}

function delay(ms: number): Promise<void> {
  return new Promise((resolve) => window.setTimeout(resolve, ms))
}

// ---------------------------------------------------------------------------
// 导出 API：全市场主表、关注与持仓预填
// ---------------------------------------------------------------------------

export async function loadStockMarketOverview(): Promise<StockMarketOverview> {
  if (isWailsRuntime()) return (await GoOverview()) as unknown as StockMarketOverview
  const rows = previewRows().filter((r) => r.price > 0 || r.marketCap > 0)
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
  exchange: string,
  board: string,
  industry: string,
  capTier: string,
  moveTier: string,
  keyword: string,
  sortBy: string,
  onlyWatched: boolean,
  page: number,
  pageSize: number,
  hideInactive = true,
  onlyPortfolio = false,
): Promise<StockMarketListResult> {
  if (isWailsRuntime()) {
    if (onlyPortfolio) {
      const overview = await GoLedgerOverview()
      const codes = extractPortfolioStockCodes(overview?.holdings)
      if (codes.length === 0) {
        return { rows: [], total: 0, page, pageSize, fetchedAt: 0 }
      }
      const settled = await Promise.allSettled(codes.map((code) => GoDetail(code)))
      const heldRows: StockRow[] = []
      let fetchedAt = 0
      for (const result of settled) {
        if (result.status !== 'fulfilled' || !result.value) continue
        const row = { ...(result.value as unknown as StockRow), inPortfolio: true }
        if (row.fetchedAt > fetchedAt) fetchedAt = row.fetchedAt
        heldRows.push(row)
      }
      const filters: StockMarketFilters = {
        exchange, board, industry, capTier, moveTier, keyword, onlyWatched, onlyPortfolio: true, hideInactive,
      }
      return {
        ...filterAndPaginateStocks(heldRows, filters, sortBy, page, pageSize),
        fetchedAt,
      }
    }
    const res = (await GoList(
      exchange, board, industry, capTier, moveTier, keyword, sortBy, onlyWatched, page, pageSize, hideInactive,
    )) as unknown as StockMarketListResult
    return { ...res, rows: res.rows ?? [] }
  }
  const filters: StockMarketFilters = {
    exchange, board, industry, capTier, moveTier, keyword, onlyWatched, onlyPortfolio, hideInactive,
  }
  return {
    ...filterAndPaginateStocks(previewRows(), filters, sortBy, page, pageSize, getDateLocale()),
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
    return ((await GoIndustries(exchange, board, onlyWatched)) ?? []) as unknown as StockIndustryGroup[]
  }
  const rows = previewRows().filter((row) => matchesStockFilters(row, { exchange, board, onlyWatched, hideInactive: true }))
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
    return ((await GoIndustryStocks(industry, exchange, board, onlyWatched, limit)) ?? []) as unknown as StockRow[]
  }
  return sortStocks(
    previewRows().filter((row) => matchesStockFilters(row, { exchange, board, industry, onlyWatched, hideInactive: true })),
    'market-cap-desc',
    getDateLocale(),
  ).slice(0, limit)
}

export async function loadWatchlist(): Promise<string[]> {
  if (isWailsRuntime()) return ((await GoWatchlist()) ?? []) as unknown as string[]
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
  const rows = previewRows().filter((r) => r.price > 0 || r.marketCap > 0)
  return {
    total: rows.length,
    fetchedAt: Math.floor(Date.now() / 1000),
    boards: STOCK_BOARDS.filter((b) => b.key !== 'all').map((b) => ({
      key: b.key, name: b.name, exchange: b.exchange, count: rows.filter((r) => r.board === b.key).length,
    })),
    source: 'preview',
    message: t('stock.preview.refreshNotice'),
  }
}

export async function prefillForHolding(code: string): Promise<StockHoldingPrefill> {
  if (isWailsRuntime()) return (await GoHoldingPrefill(code)) as unknown as StockHoldingPrefill
  const row = previewRows().find((r) => r.code === code)
  if (!row) throw new Error(t('stock.preview.notFound', { code }))
  return { code: row.code, name: row.name, assetType: 'stock', nav: row.price }
}

// ---------------------------------------------------------------------------
// 导出 API：股市晴雨表、板块轮动、7×24 快讯与政策解读
// ---------------------------------------------------------------------------

export async function loadMarketBarometer(force = false): Promise<MarketBarometer> {
  if (isWailsRuntime()) return normalizeBarometer(await GoBarometer(force))
  return buildPreviewBarometer()
}

export async function loadMarketSectors(force = false): Promise<SectorOverview> {
  if (isWailsRuntime()) return normalizeSectors(await GoSectors(force))
  const { industries, concepts } = buildPreviewSectors()
  return {
    industries,
    concepts,
    fetchedAt: Math.floor(Date.now() / 1000),
    sources: ['preview'],
    warnings: ['当前为浏览器预览样例板块数据。'],
  }
}

export async function loadSectorStocks(
  sectorType: SectorType | string,
  key: string,
  name: string,
  limit = 50,
): Promise<StockRow[]> {
  if (isWailsRuntime()) {
    return ((await GoSectorStocks(sectorType, key, name, limit)) ?? []) as unknown as StockRow[]
  }
  const active = previewRows().filter((r) => r.price > 0 || r.marketCap > 0)
  if (sectorType === 'industry') {
    const exact = active.filter((r) => r.industry === name)
    if (exact.length > 0) return sortStocks(exact, 'change-desc').slice(0, limit)
  }
  // 概念或跨行业匹配：优先把该板块领涨股放前排，再补充活跃关联股
  const { industries, concepts } = buildPreviewSectors()
  const sec = [...industries, ...concepts].find((s) => s.code === key || s.name === name)
  const prioritized = active.filter((r) => r.code === sec?.leadCode || (name && r.industry.includes(name.slice(0, 2))))
  const rest = sortStocks(active.filter((r) => !prioritized.some((p) => p.code === r.code)), 'amount-desc').slice(0, 6)
  return [...prioritized, ...rest].slice(0, limit)
}

export async function loadMarketNews(
  category: NewsCategory | string = 'all',
  onlyHighlight = false,
  force = false,
): Promise<NewsFeedResult> {
  if (isWailsRuntime()) {
    return normalizeNewsFeed(await GoNews(category, onlyHighlight, force))
  }
  let items = [...PREVIEW_NEWS]
  if (category && category !== 'all') items = items.filter((n) => n.category === category)
  if (onlyHighlight) items = items.filter((n) => n.importance === 'highlight')
  return {
    items,
    fetchedAt: Math.floor(Date.now() / 1000),
    sources: ['preview'],
    warnings: [],
  }
}

export async function analyzeDailyPolicy(): Promise<PolicyDigest> {
  if (isWailsRuntime()) return normalizePolicyDigest(await GoAnalyzeDailyPolicy())
  await delay(360)
  const list = readPreviewDigests()
  const base = defaultPreviewDigests()[0]
  const created: PolicyDigest = {
    ...base,
    id: Date.now(),
    title: `${formatDateOffset(0)} 盘面与政策 AI 复盘 (${new Date().toLocaleTimeString('zh-CN', { hour12: false }).slice(0, 5)})`,
    createdAt: Math.floor(Date.now() / 1000),
  }
  writePreviewDigests([created, ...list])
  return created
}

export async function analyzeNewsItem(newsID: string): Promise<PolicyDigest> {
  if (isWailsRuntime()) return normalizePolicyDigest(await GoAnalyzeNewsItem(newsID))
  await delay(280)
  const item = PREVIEW_NEWS.find((n) => n.id === newsID)
  const title = item ? `快讯拆解：${item.title.slice(0, 28)}` : `快讯拆解：${newsID}`
  const sector = item?.relatedSectors[0] ?? '核心主线'
  const created: PolicyDigest = {
    id: Date.now(),
    kind: 'single_news',
    title,
    sourceRef: item?.title ?? newsID,
    impacts: [
      {
        event: item?.title ?? '单条重磅快讯',
        direction: 'bullish',
        sector,
        logic: `[事实] ${item?.summary || '政策/产业信号催化'} → [推断] 优先关注订单弹性与国产替代渗透率提升的龙头标的。`,
        stocks: item?.relatedStocks ?? [{ code: '688981', name: '中芯国际' }],
        sustainability: '短期催化',
      },
    ],
    content: [
      `## ${title}`,
      '',
      `- **[事实来源]** ${item?.summary || newsID}`,
      `- **[核心受影响板块]** ${(item?.relatedSectors ?? [sector]).join('、')}`,
      '- **[产业链传导]** 上游设备/核心零部件优先受益于资本开支预期，中游龙头受益于份额集中与盈利修复。',
      '',
      '> **免责声明**：本解读为浏览器预览演示输出，仅作投研参考，不构成投资建议。',
    ].join('\n'),
    modelName: 'preview-analyst',
    createdAt: Math.floor(Date.now() / 1000),
  }
  const list = readPreviewDigests()
  writePreviewDigests([created, ...list])
  return created
}

export async function listPolicyDigests(limit = 20): Promise<PolicyDigest[]> {
  if (isWailsRuntime()) {
    const list = (await GoPolicyDigests(limit)) ?? []
    return list.map((d) => normalizePolicyDigest(d))
  }
  return readPreviewDigests().slice(0, limit)
}

export async function deletePolicyDigest(id: number): Promise<void> {
  if (isWailsRuntime()) {
    await GoDeletePolicyDigest(id)
    return
  }
  writePreviewDigests(readPreviewDigests().filter((d) => d.id !== id))
}

// ---------------------------------------------------------------------------
// 导出 API：个股深度研究台 + 双模式 AI 股票分析 + 多轮追问
// ---------------------------------------------------------------------------

export async function loadStockDeepProfile(
  code: string,
  period: KLinePeriod = 'day',
  force = false,
): Promise<StockDeepProfile> {
  if (isWailsRuntime()) return normalizeDeepProfile(await GoDeepProfile(code, period, force))
  return buildPreviewDeepProfile(code, period)
}

export async function runStockAIAnalysis(
  code: string,
  mode: StockAIMode = 'quick',
  focus = '',
): Promise<StockAIAnalysis> {
  if (isWailsRuntime()) {
    return normalizeAIAnalysis(await GoRunAIAnalysis(code, mode, focus))
  }

  const profile = buildPreviewDeepProfile(code, 'day')
  if (mode === 'debate') {
    emitPreviewAIProgress({ code: profile.code, mode, stage: 'collect', message: '正在编译 K 线技术面、5 年估值分位与 F10 财报素材…', percent: 15 })
    await delay(260)
    emitPreviewAIProgress({ code: profile.code, mode, stage: 'bull', message: 'Step 1/3：多头研究员正在撰写基本面与技术面陈述…', percent: 42 })
    await delay(320)
    emitPreviewAIProgress({ code: profile.code, mode, stage: 'bear', message: 'Step 2/3：独立风控官正在审查估值、财报与反证风险…', percent: 72 })
    await delay(320)
    emitPreviewAIProgress({ code: profile.code, mode, stage: 'verdict', message: 'Step 3/3：投委会终审裁决与结构化决策卡生成中…', percent: 94 })
    await delay(220)
  } else {
    emitPreviewAIProgress({ code: profile.code, mode, stage: 'quick', message: '正在生成快速深度投研报告…', percent: 55 })
    await delay(280)
  }

  const price = profile.quote.price
  const score = profile.valuation.pePct5Y >= 0 && profile.valuation.pePct5Y < 35 ? 78 : 70
  const decision: AIDecisionCard = {
    score,
    rating: score >= 75 ? '偏多观察' : '中性震荡',
    trend: `${profile.technical.maAlignment} · MACD ${profile.technical.macdSignal}`,
    valuationLevel: profile.valuation.pePct5Y >= 0
      ? `PE 近5年 ${profile.valuation.pePct5Y}% (${profile.valuation.peLevel})`
      : `PB 近5年 ${profile.valuation.pbPct5Y}% (${profile.valuation.pbLevel})`,
    riskLevel: profile.technical.volatility20d > 34 ? '高' : '中',
    supportLevels: [Number((price * 0.94).toFixed(2)), Number((price * 0.89).toFixed(2))],
    resistanceLevels: [Number((price * 1.06).toFixed(2)), Number((price * 1.12).toFixed(2))],
    oneLineThesis: `${profile.name} 当前处于 ${profile.technical.maAlignment}，估值位于 ${profile.valuation.peLevel} 带，重点跟踪量能延续与财报利润兑现。`,
    catalysts: [
      `所属 ${profile.quote.industry || '核心主线'} 资金关注度提升`,
      `最新报告期加权 ROE ${profile.financials[0]?.roe ?? 0}%`,
    ],
    risks: [
      `近1年最大回撤 ${profile.technical.maxDrawdown1Y}%，需严控回撤阈值`,
      '板块轮动加快时高位换手放大带来的短期波动',
    ],
  }

  const created: StockAIAnalysis = {
    id: Date.now(),
    code: profile.code,
    name: profile.name,
    mode,
    modelName: mode === 'debate' ? 'preview-committee' : 'preview-fast',
    focus: focus.trim(),
    priceAtAnalysis: price,
    changeAtAnalysis: profile.quote.changePct,
    peAtAnalysis: profile.quote.pe,
    pbAtAnalysis: profile.quote.pb,
    sentimentAtTime: 64,
    decision,
    content: [
      '### 【1 核心事实与数据校验】',
      `- **[事实]** 当前价 **¥${price.toFixed(2)}**（当日 ${profile.quote.changePct >= 0 ? '+' : ''}${profile.quote.changePct.toFixed(2)}%），PE(TTM) ${profile.quote.pe || '—'}，PB(MRQ) ${profile.quote.pb || '—'}。`,
      `- **[事实]** 52 周位置分位 **${profile.technical.price52wPct}%**，RSI14 为 **${profile.technical.rsi14}**（${profile.technical.rsiState}），近 1 年最大回撤 **${profile.technical.maxDrawdown1Y}%**。`,
      focus.trim() ? `- **[用户关注点]** ${focus.trim()}` : '',
      '',
      '### 【2 历史水平与估值锚】',
      `- PE 近 5 年分位 **${profile.valuation.pePct5Y >= 0 ? `${profile.valuation.pePct5Y}%` : '不适用'}**，同行业 PE 中位数 **${profile.valuation.industryPeMedian}**。`,
      '',
      '### 【3 基本面与资金面体检】',
      `- 最新财报（${profile.financials[0]?.reportName || '近期'}）营收同比 **${profile.financials[0]?.revenueYoY ?? 0}%**，归母净利同比 **${profile.financials[0]?.netProfitYoY ?? 0}%**，ROE **${profile.financials[0]?.roe ?? 0}%**。`,
      '',
      '### 【4 政策/新闻催化与板块共振】',
      `- 核心概念标签：${profile.concepts.join('、')}。`,
      '',
      '### 【5 多空论点与反证清单】',
      '- **多头论点**：行业景气与财务质量支撑中线趋势。',
      `- **反证阈值**：若跌破关键支撑位 ¥${decision.supportLevels[0]} 且主力连续净流出，需下调评级。`,
      '',
      '### 【6 条件触发式观察策略】',
      `1. 若放量突破压力位 ¥${decision.resistanceLevels[0]} → 则确认右侧加速 → 因筹码阻力区消化完成。`,
      `2. 若缩量回踩支撑位 ¥${decision.supportLevels[0]} 企稳 → 则盈亏比改善 → 因均线与历史分位提供安全垫。`,
      '',
      '> **免责声明**：本报告仅基于公开数据与规则推演，供个人投研记录使用，不构成任何投资建议。',
    ].filter(Boolean).join('\n'),
    debateLog: mode === 'debate'
      ? `#### 多头陈述\n- ${profile.name} 技术面呈现 ${profile.technical.maAlignment}，基本面 ROE 与现金流质量扎实。\n\n#### 空头风控反驳\n- 20日年化波动率 ${profile.technical.volatility20d}%，需防范板块轮动回撤与业绩不及预期风险。\n\n#### 投委会终审\n- 综合评分 **${score}（${decision.rating}）**，严格以支撑位 ¥${decision.supportLevels[0]} 作为风控观察锚。`
      : '',
    createdAt: Math.floor(Date.now() / 1000),
    currentPrice: price,
    returnSincePct: 0,
    followupCount: 0,
  }

  const list = readPreviewAnalyses()
  writePreviewAnalyses([created, ...list])
  emitPreviewAIProgress({ code: profile.code, mode, stage: 'done', message: '研报已生成并入库', percent: 100 })
  return created
}

export async function listStockAIAnalyses(code = '', limit = 50): Promise<StockAIAnalysis[]> {
  if (isWailsRuntime()) {
    const list = (await GoListAIAnalyses(code, limit)) ?? []
    return list.map((a) => normalizeAIAnalysis(a))
  }
  const clean = code.trim()
  const list = readPreviewAnalyses()
  const filtered = clean ? list.filter((a) => a.code === clean) : list
  return filtered.slice(0, limit)
}

export async function getStockAIAnalysis(id: number): Promise<StockAIAnalysisDetail> {
  if (isWailsRuntime()) {
    const raw = (await GoGetAIAnalysis(id)) as unknown as StockAIAnalysisDetail
    return {
      analysis: normalizeAIAnalysis(raw.analysis),
      followups: raw.followups ?? [],
    }
  }
  const item = readPreviewAnalyses().find((a) => a.id === id)
  if (!item) throw new Error(`未找到 ID=${id} 的历史分析记录`)
  const followups = readPreviewFollowups()[id] ?? []
  return { analysis: item, followups }
}

export async function followupStockAI(analysisId: number, question: string): Promise<StockAIFollowup> {
  if (isWailsRuntime()) {
    return (await GoFollowupAI(analysisId, question)) as unknown as StockAIFollowup
  }
  await delay(260)
  const q = question.trim()
  const list = readPreviewAnalyses()
  const target = list.find((a) => a.id === analysisId)
  const now = Math.floor(Date.now() / 1000)
  const userMsg: StockAIFollowup = {
    id: Date.now(),
    analysisId,
    role: 'user',
    content: q,
    modelName: '',
    createdAt: now,
  }
  const assistantMsg: StockAIFollowup = {
    id: Date.now() + 1,
    analysisId,
    role: 'assistant',
    content: `针对「${target?.name ?? '该标的'}」的追问「${q}」：\n- **[事实校验]** 报告基准价 ¥${target?.priceAtAnalysis?.toFixed(2) ?? '—'}，关键支撑 ${target?.decision.supportLevels.join(' / ') ?? '—'}，压力 ${target?.decision.resistanceLevels.join(' / ') ?? '—'}。\n- **[应对框架]** 建议结合成交量能与 20 日均线斜率做二次确认：若放量突破且基本面无负面公告，维持原观察框架；若跌破支撑位伴随主力连续净流出，则优先收紧风控纪律。`,
    modelName: target?.modelName || 'preview-analyst',
    createdAt: now + 1,
  }
  const map = readPreviewFollowups()
  map[analysisId] = [...(map[analysisId] ?? []), userMsg, assistantMsg]
  writePreviewFollowups(map)
  return assistantMsg
}

export async function deleteStockAIAnalysis(id: number): Promise<void> {
  if (isWailsRuntime()) {
    await GoDeleteAIAnalysis(id)
    return
  }
  writePreviewAnalyses(readPreviewAnalyses().filter((a) => a.id !== id))
  const map = readPreviewFollowups()
  delete map[id]
  writePreviewFollowups(map)
}

/** 订阅 AI 股票分析实时进度事件（桌面端走 Wails EventsOn，浏览器预览走 CustomEvent）。 */
export function subscribeStockAIProgress(
  handler: (event: StockAIProgressEvent) => void,
): () => void {
  if (isWailsRuntime()) {
    return EventsOn(AI_PROGRESS_EVENT, (payload: unknown) => {
      if (payload && typeof payload === 'object') {
        handler(payload as StockAIProgressEvent)
      }
    })
  }
  if (typeof window === 'undefined') return () => {}
  const listener = (ev: Event): void => {
    const detail = (ev as CustomEvent<StockAIProgressEvent>).detail
    if (detail) handler(detail)
  }
  window.addEventListener(AI_PROGRESS_EVENT, listener)
  return () => window.removeEventListener(AI_PROGRESS_EVENT, listener)
}

/**
 * AI 新闻模块数据类型（与 Go 侧 internal/ainews/model.go 一一对应）。
 * 数据源：AIHOT Public REST API v1 (https://aihot.news/openapi-v1.json)。
 */

export type AINewsMode = 'selected' | 'all'
export type AINewsWindow = '24h' | '7d'
export type AINewsSortBy = 'timeline' | 'published'
export type AINewsLang = 'zh' | 'en'
export type AINewsReportKind = 'daily' | 'weekly' | 'monthly'
export type AINewsResetProvider = 'codex' | 'antigravity' | 'claude' | 'grok-bot'

export interface AINewsAttribution {
  name: string
  url: string
}

export interface AINewsNotice {
  type: string
  audience: string
  message: string
  url: string
  hint?: string
  latest?: string
  sunset?: string
}

export interface AINewsSourceRef {
  id?: string
  name: string
}

export interface AINewsItemLinks {
  aihot: string
  original: string
}

export interface AINewsAIHOTLink {
  aihot: string
}

export interface AINewsCacheMeta {
  fromCache: boolean
  stale: boolean
  fetchedAt: string
  expiresAt: string
  warning?: string
}

// ---------------------------------------------------------------------------
// 最新资讯 (/api/v1/items)
// ---------------------------------------------------------------------------

export interface AINewsListItemsOptions {
  mode?: AINewsMode
  category?: string
  window?: AINewsWindow
  by?: AINewsSortBy
  query?: string
  limit?: number
  cursor?: string
  lang?: AINewsLang
  forceRefresh?: boolean
}

export interface AINewsItemsQuery {
  mode: string
  category: string
  window: string
  q: string
  by: string
  ordering: string
}

export interface AINewsItem {
  id: string
  title: string
  originalTitle: string
  summary: string
  source: AINewsSourceRef
  links: AINewsItemLinks
  publishedAt: string
  discoveredAt: string
  category: string
  score: number | null
  selected: boolean
  reason: string
  attribution?: AINewsAttribution
}

export interface AINewsPage {
  count: number
  hasMore: boolean
  nextCursor: string
}

export interface AINewsItemsResult {
  schemaVersion: number
  query: AINewsItemsQuery
  items: AINewsItem[]
  page: AINewsPage
  notice?: AINewsNotice
  cache: AINewsCacheMeta
}

// ---------------------------------------------------------------------------
// 热点事件 (/api/v1/hot-topics) & 事件脉络 (/api/v1/stories/{publicId})
// ---------------------------------------------------------------------------

export interface AINewsHotTopicLinks {
  aihot: string
  original: string
  story?: string
}

export interface AINewsHotTopic {
  rank: number
  id: string
  storyPublicId: string
  title: string
  source: AINewsSourceRef
  links: AINewsHotTopicLinks
  sourceCount: number
  signalCount: number
  participantCount: number
  sourceNames: string[]
  latestAt: string
}

export interface AINewsHotTopicsResult {
  schemaVersion: number
  count: number
  items: AINewsHotTopic[]
  notice?: AINewsNotice
  cache: AINewsCacheMeta
}

export interface AINewsStoryReportSource {
  id?: string
  name: string
  firstParty: boolean
}

export interface AINewsStoryReportLinks {
  aihot: string
  original?: string
}

export interface AINewsStoryReport {
  id: string
  title: string
  summary: string
  source: AINewsStoryReportSource
  publishedAt: string
  links: AINewsStoryReportLinks
}

export interface AINewsStoryNeighbor {
  publicId: string
  title: string
  relation: string
  links: { aihot: string; api: string }
}

export interface AINewsStory {
  publicId: string
  title: string
  status: string
  sourceCount: number
  reportCount: number
  firstReportAt: string
  latestAt: string
  latest: string
  digest: string
  digestUpdatedAt: string
  links: AINewsAIHOTLink
  reports: AINewsStoryReport[]
  storyline: AINewsStoryNeighbor[]
  related: AINewsStoryNeighbor[]
}

export interface AINewsStoryResult {
  schemaVersion: number
  story: AINewsStory
  notice?: AINewsNotice
  cache: AINewsCacheMeta
}

// ---------------------------------------------------------------------------
// 日报 / 周报 / 月报
// ---------------------------------------------------------------------------

export interface AINewsDailyEntry {
  date: string
  generatedAt: string
  leadTitle: string
  leadParagraph: string
  links: AINewsAIHOTLink
  attribution?: AINewsAttribution
}

export interface AINewsDailiesResult {
  schemaVersion: number
  count: number
  items: AINewsDailyEntry[]
  notice?: AINewsNotice
  cache: AINewsCacheMeta
}

export interface AINewsDailyLead {
  title: string
  leadParagraph: string
}

export interface AINewsDailySectionItem {
  id: string
  title: string
  summary: string
  source: AINewsSourceRef
  links: AINewsItemLinks
  attribution?: AINewsAttribution
}

export interface AINewsDailySection {
  label: string
  items: AINewsDailySectionItem[]
}

export interface AINewsDailyFlash {
  id: string
  title: string
  source: AINewsSourceRef
  links: AINewsItemLinks
  publishedAt: string
  attribution?: AINewsAttribution
}

export interface AINewsDailyReport {
  date: string
  generatedAt: string
  windowStart: string
  windowEnd: string
  links: AINewsAIHOTLink
  attribution?: AINewsAttribution
  lead?: AINewsDailyLead
  sections: AINewsDailySection[]
  flashes: AINewsDailyFlash[]
  highlights: AINewsDailySectionItem[]
}

export interface AINewsDailyResult {
  schemaVersion: number
  report: AINewsDailyReport
  notice?: AINewsNotice
  cache: AINewsCacheMeta
}

export interface AINewsPeriodEntry {
  id: string
  week?: string
  month?: string
  periodStart: string
  periodEnd: string
  generatedAt: string
  headline: string
  links: AINewsAIHOTLink
  attribution?: AINewsAttribution
}

export interface AINewsPeriodListResult {
  kind: 'weekly' | 'monthly'
  schemaVersion: number
  count: number
  items: AINewsPeriodEntry[]
  notice?: AINewsNotice
  cache: AINewsCacheMeta
}

export interface AINewsPeriodReportItem {
  id: string
  title: string
  summary: string
  source: AINewsSourceRef
  links: AINewsItemLinks
  publishedAt: string
  attribution?: AINewsAttribution
}

export interface AINewsPeriodSection {
  label: string
  summary: string
  items: AINewsPeriodReportItem[]
}

export interface AINewsPeriodReport {
  id: string
  week?: string
  month?: string
  periodStart: string
  periodEnd: string
  generatedAt: string
  windowStart: string
  windowEnd: string
  links: AINewsAIHOTLink
  attribution?: AINewsAttribution
  headline: string
  overview: string
  sections: AINewsPeriodSection[]
}

export interface AINewsPeriodReportResult {
  kind: 'weekly' | 'monthly'
  schemaVersion: number
  report: AINewsPeriodReport
  notice?: AINewsNotice
  cache: AINewsCacheMeta
}

// ---------------------------------------------------------------------------
// 额度重置监控
// ---------------------------------------------------------------------------

export interface AINewsResetContextPost {
  id: string
  author: string
  relation: string
  text: string
  originalText: string
  url: string
}

export interface AINewsResetActivity {
  id: string
  author: string
  publishedAt: string
  eventIds: string[]
  kind: string
  text: string
  originalText: string
  context: AINewsResetContextPost[]
  statusChanged: boolean
  action: string
  url: string
}

export interface AINewsResetPost {
  id: string
  author: string
  publishedAt: string
  stage: string
  text: string
  originalText: string
  fullText: string
  fullOriginalText: string
  context: AINewsResetContextPost[]
  url: string
}

export interface AINewsResetPresentation {
  reportedAt: string
  status: string
  scopeKnown: boolean
  scopeLabel: string
  kindExplicit: boolean
  timeInferred: boolean
  audienceZh: string
  productsZh: string
}

export interface AINewsResetEstimate {
  from: string
  through: string
  basis: string
  label: string
  reason: string
}

export interface AINewsResetSchedule {
  precision: string
  from: string
  through: string
  label: string
}

export interface AINewsResetEvent {
  id: string
  type: string
  label: string
  displayLabel: string
  presentation?: AINewsResetPresentation
  estimate?: AINewsResetEstimate
  status: string
  title: string
  scope: string
  createdAt: string
  updatedAt: string
  confirmedAt: string
  occurredOn: string
  confirmationBasis: string
  schedule?: AINewsResetSchedule
  posts: AINewsResetPost[]
  url: string
}

export interface AINewsResetOutage {
  id: string
  author: string
  publishedAt: string
  text: string
  originalText: string
  recoveredAt: string
  resetEventId: string
  url: string
}

export interface AINewsResetMonitor {
  status: string
  lastAttemptAt: string
  lastCollectedAt: string
  lastVerifiedAt: string
  heldWindowCount: number
  pendingCount: number
  reviewCount: number
}

export interface AINewsResetsResult {
  provider: AINewsResetProvider
  recentOnly: boolean
  schemaVersion: number
  timezone: string
  today: string
  checkedAt: string
  historyFrom: string
  count: number
  events: AINewsResetEvent[]
  activities: AINewsResetActivity[]
  outage?: AINewsResetOutage
  monitor?: AINewsResetMonitor
  notice?: AINewsNotice
  cache: AINewsCacheMeta
}

export const AINEWS_CATEGORIES = [
  { key: '', label: '全部' },
  { key: 'ai-models', label: '模型' },
  { key: 'ai-products', label: '产品' },
  { key: 'industry', label: '行业' },
  { key: 'paper', label: '论文' },
  { key: 'tip', label: '教程' },
  { key: 'opinion', label: '观点' },
] as const

export const AINEWS_RESET_PROVIDERS: ReadonlyArray<{
  key: AINewsResetProvider
  label: string
  accounts: string
}> = [
  { key: 'codex', label: 'Codex', accounts: 'Tibo / Andrew' },
  { key: 'antigravity', label: 'Antigravity', accounts: 'Varun' },
  { key: 'claude', label: 'Claude', accounts: 'ClaudeDevs / Lydia' },
  { key: 'grok-bot', label: 'Grok Bot', accounts: '@bot' },
]

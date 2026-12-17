/**
 * 投资管理数据层：Wails 运行时走 Go 后端，浏览器预览走 localStorage 模拟。
 *
 * 这样 npm run dev 下也能完整走通录入 / 收益计算 / 报告界面，
 * 但真实数据永远只保存在本机 SQLite，不依赖浏览器存储。
 */
import {
  LedgerAddHolding,
  LedgerAddSnapshot,
  LedgerArchiveHolding,
  LedgerDeleteReport,
  LedgerGenerateReport,
  LedgerHistory,
  LedgerListReports,
  LedgerLookupAsset,
  LedgerOverview,
  LedgerRefreshDaily,
  LedgerUpdateHolding,
} from '../../wailsjs/go/app/App'
import { EventsOn } from '../../wailsjs/runtime/runtime'
import { isWailsRuntime } from '@/api/backend'
import { t } from '@/i18n'
import type {
  Analysis,
  AssetLookup,
  HistoryResult,
  HoldingInput,
  Overview,
  RefreshResult,
  Report,
  Snapshot,
  SnapshotInput,
  Summary,
} from '@/types/investLedger'

const PREVIEW_KEY = 'invest-ledger-preview-v1'
const LEDGER_EVENT = 'invest-ledger:updated'

interface PreviewHolding extends Summary {
  snapshots: Snapshot[]
  reports: Report[]
}

function today(): string {
  return new Date().toISOString().slice(0, 10)
}

function readPreview(): PreviewHolding[] {
  try {
    const raw = localStorage.getItem(PREVIEW_KEY)
    return raw ? (JSON.parse(raw) as PreviewHolding[]) : []
  } catch {
    return []
  }
}

function writePreview(items: PreviewHolding[]): void {
  localStorage.setItem(PREVIEW_KEY, JSON.stringify(items))
}

function recomputePreview(item: PreviewHolding): void {
  item.snapshots.sort((a, b) => a.date.localeCompare(b.date))
  // 份额口径：余额 = 份额 × 净值，每日收益 = 份额 × 当日净值差。
  const navBasis = item.shares > 0 && item.assetType !== 'money'
  let prevBalance = 0
  for (const sn of item.snapshots) {
    if (navBasis && sn.nav > 0) sn.balance = item.shares * sn.nav
    sn.dailyProfit = prevBalance > 0 ? sn.balance - prevBalance : 0
    sn.cumulativeProfit = sn.balance - item.principal
    prevBalance = sn.balance
  }
  const latest = item.snapshots[item.snapshots.length - 1]
  if (latest) {
    item.currentBalance = latest.balance
    item.nav = latest.nav
    item.navDate = latest.date
    item.dailyProfit = latest.dailyProfit
  }
  item.totalProfit = item.currentBalance - item.principal
  item.profitRate = item.principal > 0 ? item.totalProfit / item.principal : 0
  item.holdingDays = Math.max(0, Math.floor((Date.now() - new Date(item.buyDate).getTime()) / 86400000))
  item.annualizedRate =
    item.holdingDays > 0 && item.currentBalance > 0
      ? Math.pow(item.currentBalance / item.principal, 365 / item.holdingDays) - 1
      : 0
  item.updatedAt = Date.now()
}

function buildPreviewOverview(items: PreviewHolding[]): Overview {
  const holdings = items.map(({ snapshots: _s, reports: _r, ...h }) => h)
  const totals = holdings.reduce(
    (acc, h) => {
      acc.principal += h.principal
      acc.currentBalance += h.currentBalance
      acc.dailyProfit += h.dailyProfit
      acc.totalProfit += h.totalProfit
      return acc
    },
    { principal: 0, currentBalance: 0, dailyProfit: 0, totalProfit: 0, profitRate: 0 },
  )
  totals.profitRate = totals.principal > 0 ? totals.totalProfit / totals.principal : 0

  const byType = new Map<string, number>()
  for (const h of holdings) byType.set(h.assetType, (byType.get(h.assetType) ?? 0) + h.currentBalance)
  const allocation = [...byType.entries()].map(([assetType, balance]) => ({
    assetType,
    label: holdings.find((h) => h.assetType === assetType)?.assetTypeLabel ?? assetType,
    balance,
    ratio: totals.currentBalance > 0 ? balance / totals.currentBalance : 0,
  }))

  const byDate = new Map<string, number>()
  for (const item of items) {
    for (const sn of item.snapshots) byDate.set(sn.date, (byDate.get(sn.date) ?? 0) + sn.dailyProfit)
  }
  const daily = [...byDate.entries()]
    .sort(([a], [b]) => a.localeCompare(b))
    .slice(-30)
    .map(([date, profit]) => ({ date, profit }))

  return { holdings, totals, allocation, daily }
}

function previewAnalysis(item: PreviewHolding): Analysis {
  const observations: string[] = []
  const returns = item.snapshots.slice(1).map((s, i) => (item.snapshots[i].balance > 0 ? s.balance / item.snapshots[i].balance - 1 : 0))
  const peak = Math.max(...item.snapshots.map((s) => s.balance), 0)
  const trough = Math.min(...item.snapshots.map((s) => s.balance), peak)
  const upDays = returns.filter((r) => r > 0).length
  observations.push(t('invest.preview.obsSnapshots', { total: item.snapshots.length, upDays }))
  observations.push(t('invest.preview.obsNote'))
  return {
    sampleDays: item.snapshots.length,
    startDate: item.snapshots[0]?.date ?? '',
    endDate: item.snapshots[item.snapshots.length - 1]?.date ?? '',
    cumulativeReturn: item.profitRate,
    annualizedVolatility: 0,
    maxDrawdown: peak > 0 ? trough / peak - 1 : 0,
    winRate: returns.length > 0 ? upDays / returns.length : 0,
    bestDayReturn: Math.max(0, ...returns),
    bestDayDate: '',
    worstDayReturn: Math.min(0, ...returns),
    worstDayDate: '',
    recent30Return: item.profitRate,
    currentStreak: 0,
    streakKind: 'flat',
    observations,
  }
}

function emitPreview(): void {
  window.dispatchEvent(new CustomEvent(LEDGER_EVENT))
}

/** 根据代码查询标的名称与最新净值，用于录入表单自动填充。 */
export async function lookupAsset(code: string, assetType: string): Promise<AssetLookup> {
  if (isWailsRuntime()) return (await LedgerLookupAsset(code, assetType)) as unknown as AssetLookup
  const clean = code.trim()
  return {
    code: clean,
    name: clean
      ? t('invest.preview.lookupName', {
          kind: assetType === 'stock' ? t('invest.assetType.stock') : t('invest.preview.fundKind'),
          code: clean,
        })
      : '',
    assetType,
    nav: 0,
    navDate: '',
    source: 'preview',
  }
}

export async function loadLedgerOverview(): Promise<Overview> {
  if (isWailsRuntime()) return (await LedgerOverview()) as unknown as Overview
  return buildPreviewOverview(readPreview())
}

export async function addHolding(input: HoldingInput): Promise<number> {
  if (isWailsRuntime()) return await LedgerAddHolding(input as never)
  const items = readPreview()
  const id = Date.now()
  const shares = input.shares > 0 || input.nav <= 0 ? input.shares : input.principal / input.nav
  const item: PreviewHolding = {
    id,
    ...input,
    shares,
    assetTypeLabel: input.assetType,
    navDate: input.buyDate,
    dailyProfit: 0,
    totalProfit: input.currentBalance - input.principal,
    profitRate: input.currentBalance / input.principal - 1,
    annualizedRate: 0,
    holdingDays: 0,
    note: input.note,
    updatedAt: id,
    snapshots: [
      { id: id + 1, holdingId: id, date: input.buyDate, balance: input.principal, nav: input.nav, dailyProfit: 0, cumulativeProfit: 0, source: 'manual', createdAt: id },
    ],
    reports: [],
  }
  recomputePreview(item)
  items.unshift(item)
  writePreview(items)
  emitPreview()
  return id
}

export async function updateHolding(id: number, input: HoldingInput): Promise<void> {
  if (isWailsRuntime()) {
    await LedgerUpdateHolding(id, input as never)
    return
  }
  const items = readPreview()
  const item = items.find((h) => h.id === id)
  if (!item) return
  Object.assign(item, input, { assetTypeLabel: input.assetType })
  recomputePreview(item)
  writePreview(items)
  emitPreview()
}

export async function archiveHolding(id: number): Promise<void> {
  if (isWailsRuntime()) {
    await LedgerArchiveHolding(id)
    return
  }
  writePreview(readPreview().filter((h) => h.id !== id))
  emitPreview()
}

export async function addSnapshot(id: number, input: SnapshotInput): Promise<void> {
  if (isWailsRuntime()) {
    await LedgerAddSnapshot(id, input as never)
    return
  }
  const items = readPreview()
  const item = items.find((h) => h.id === id)
  if (!item) return
  const existing = item.snapshots.find((s) => s.date === input.date)
  if (existing) {
    existing.balance = input.balance
    existing.nav = input.nav
    existing.source = 'manual'
  } else {
    item.snapshots.push({
      id: Date.now(),
      holdingId: id,
      date: input.date,
      balance: input.balance,
      nav: input.nav,
      dailyProfit: 0,
      cumulativeProfit: 0,
      source: 'manual',
      createdAt: Date.now(),
    })
  }
  recomputePreview(item)
  writePreview(items)
  emitPreview()
}

export async function refreshDaily(): Promise<RefreshResult> {
  if (isWailsRuntime()) return (await LedgerRefreshDaily()) as unknown as RefreshResult
  return { updated: 0, skipped: 0, latestDate: today(), errors: [t('invest.preview.refreshUnsupported')] }
}

export async function loadHistory(id: number, limit = 0): Promise<HistoryResult> {
  if (isWailsRuntime()) return (await LedgerHistory(id, limit)) as unknown as HistoryResult
  const item = readPreview().find((h) => h.id === id)
  if (!item) throw new Error(t('invest.preview.holdingNotFound'))
  const { snapshots: _s, reports: _r, ...holding } = item
  return { holding, snapshots: item.snapshots, analysis: previewAnalysis(item) }
}

export async function generateReport(id: number, withAI: boolean, focus: string): Promise<Report> {
  if (isWailsRuntime()) return (await LedgerGenerateReport(id, withAI, focus)) as unknown as Report
  const item = readPreview().find((h) => h.id === id)
  if (!item) throw new Error(t('invest.preview.holdingNotFound'))
  const report: Report = {
    id: Date.now(),
    holdingId: id,
    kind: withAI ? 'ai' : 'data',
    title: t(withAI ? 'invest.preview.reportTitleAi' : 'invest.preview.reportTitleData', { name: item.name }),
    content:
      t('invest.preview.reportBody', {
        name: item.name,
        principal: item.principal,
        balance: item.currentBalance,
        profit: item.totalProfit,
      }) + (focus ? t('invest.preview.reportFocusLine', { focus }) : ''),
    createdAt: Date.now(),
  }
  item.reports.unshift(report)
  writePreview(readPreview().map((h) => (h.id === id ? item : h)))
  emitPreview()
  return report
}

export async function listReports(id: number): Promise<Report[]> {
  if (isWailsRuntime()) return (await LedgerListReports(id)) as unknown as Report[]
  return readPreview().find((h) => h.id === id)?.reports ?? []
}

export async function deleteReport(id: number): Promise<void> {
  if (isWailsRuntime()) {
    await LedgerDeleteReport(id)
    return
  }
  writePreview(readPreview().map((h) => ({ ...h, reports: h.reports.filter((r) => r.id !== id) })))
  emitPreview()
}

/** 订阅投资管理变更事件；返回取消订阅函数。 */
export function subscribeLedgerEvents(handler: () => void): () => void {
  if (isWailsRuntime()) return EventsOn(LEDGER_EVENT, handler)
  window.addEventListener(LEDGER_EVENT, handler)
  return () => window.removeEventListener(LEDGER_EVENT, handler)
}

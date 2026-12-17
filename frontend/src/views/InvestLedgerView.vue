<script setup lang="ts">
/**
 * 投资管理页。
 *
 * 三块能力：
 *   1) 持仓：跨平台记录基金 / 股票的首次买入、本金、当前余额与类型；
 *   2) 收益：昨日收益、累计收益、年化收益与资产分布，行情由后端每日补齐；
 *   3) 分析：历史快照指标 + 数据报告 + AI 深度分析，报告落库可回看。
 *
 * 所有计算口径由 Go 侧 internal/investledger 负责，本页只负责展示与动作编排。
 */
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { ElMessage, ElMessageBox, type ComponentSize, type FormInstance, type FormRules } from 'element-plus'
import {
  Delete,
  Document,
  Download,
  EditPen,
  MagicStick,
  Plus,
  Refresh,
  TrendCharts,
  View,
} from '@element-plus/icons-vue'
import type { EChartsCoreOption } from 'echarts/core'

import MarkdownIt from 'markdown-it'
import EChart from '@/components/baili-work/EChart.vue'
import { getDateLocale, useI18n } from '@/i18n'
import { useInvestHandoffStore } from '@/stores/investHandoff'
import { openWorkbenchView } from '@/api/workbench'
import { useChartColors } from '@/utils/chartColors'
import {
  addHolding,
  addSnapshot,
  archiveHolding,
  deleteReport,
  generateReport,
  listReports,
  loadHistory,
  lookupAsset,
  loadLedgerOverview,
  refreshDaily,
  subscribeLedgerEvents,
  updateHolding,
} from '@/api/investLedger'
import {
  ASSET_TYPES,
  PLATFORM_PRESETS,
  type HistoryResult,
  type HoldingInput,
  type Overview,
  type Report,
  type Snapshot,
  type Summary,
} from '@/types/investLedger'

const handoff = useInvestHandoffStore()
const { t, locale } = useI18n()

const overview = ref<Overview | null>(null)
const loading = ref(false)
const refreshing = ref(false)
const error = ref('')
const colors = useChartColors()

const ASSET_TYPE_KEYS = new Set<string>(ASSET_TYPES.map((a) => a.value))
function assetTypeLabel(assetType: string, fallback?: string): string {
  if (ASSET_TYPE_KEYS.has(assetType)) return t(`invest.assetType.${assetType}`)
  return fallback || assetType
}

const PLATFORM_KEY_MAP: Record<string, string> = {
  天天基金: 'invest.platform.tiantian',
  支付宝: 'invest.platform.alipay',
  同花顺: 'invest.platform.ths',
  且慢: 'invest.platform.qieman',
  银行: 'invest.platform.bank',
  券商: 'invest.platform.broker',
  其他: 'invest.platform.other',
}
function platformLabel(raw: string): string {
  const key = PLATFORM_KEY_MAP[raw]
  return key ? t(key) : raw
}

function money(v: number): string {
  return Number(v || 0).toLocaleString(getDateLocale(), { minimumFractionDigits: 2, maximumFractionDigits: 2 })
}
function pct(v: number): string {
  return `${((v || 0) * 100).toFixed(2)}%`
}
function signed(v: number): string {
  const n = Number(v || 0)
  return `${n > 0 ? '+' : ''}${money(n)}`
}
function profitClass(v: number): string {
  if (v > 0) return 'profit-up'
  if (v < 0) return 'profit-down'
  return ''
}
function dateTime(ts: number): string {
  if (!ts) return '—'
  return new Date(ts * 1000).toLocaleString(getDateLocale(), { hour12: false })
}

type ChartMode = 'daily' | 'cumulative'
const chartMode = ref<ChartMode>('daily')

interface KpiItem {
  key: string
  label: string
  value: string
  valueClass: string
  foot: string
  footClass: string
  primary: boolean
  action?: ChartMode
}

const kpis = computed<KpiItem[]>(() => {
  const o = overview.value
  if (!o) return []
  return [
    {
      key: 'principal', label: t('invest.kpi.principal'), value: `¥ ${money(o.totals.principal)}`,
      valueClass: '', foot: t('invest.kpi.holdingsCount', { count: o.holdings.length }), footClass: '', primary: false,
    },
    {
      key: 'balance', label: t('invest.kpi.currentBalance'), value: `¥ ${money(o.totals.currentBalance)}`,
      valueClass: '', foot: t('invest.kpi.latestSnapshotBasis'), footClass: '', primary: true,
    },
    {
      key: 'total', label: t('invest.kpi.totalProfit'), value: signed(o.totals.totalProfit),
      valueClass: profitClass(o.totals.totalProfit), foot: pct(o.totals.profitRate),
      footClass: profitClass(o.totals.profitRate), primary: true, action: 'cumulative',
    },
    {
      key: 'daily', label: t('invest.kpi.dailyProfit'), value: signed(o.totals.dailyProfit),
      valueClass: profitClass(o.totals.dailyProfit),
      foot: o.daily.findLast((d) => d.profit !== 0)?.date || o.daily.at(-1)?.date || t('invest.kpi.noSnapshot'),
      footClass: '', primary: false, action: 'daily',
    },
  ]
})

function selectChart(mode?: ChartMode): void {
  if (mode) chartMode.value = mode
}

async function refresh(): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    overview.value = await loadLedgerOverview()
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
  } finally {
    loading.value = false
  }
}

async function refreshQuotes(): Promise<void> {
  refreshing.value = true
  try {
    const res = await refreshDaily()
    await refresh()
    const messages = [...res.errors]
    if (res.updated > 0) messages.unshift(t('invest.refresh.updated', { count: res.updated, date: res.latestDate || '—' }))
    if (messages.length === 0) messages.push(t('invest.refresh.upToDate'))
    await ElMessageBox.alert(messages.join('\n'), t('invest.refresh.resultTitle'), {
      confirmButtonText: t('invest.refresh.ack'),
      customClass: 'ledger-messagebox',
    })
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : String(err))
  } finally {
    refreshing.value = false
  }
}

// ---------------------------------------------------------------------------
// 新增 / 编辑表单
// ---------------------------------------------------------------------------
const formVisible = ref(false)
const editingId = ref(0)
const formRef = ref<FormInstance>()
const form = reactive<HoldingInput>({
  platform: '天天基金',
  code: '',
  name: '',
  assetType: 'index',
  buyDate: new Date().toISOString().slice(0, 10),
  principal: 0,
  shares: 0,
  shareBasis: 'nav',
  currentBalance: 0,
  nav: 0,
  note: '',
})
const formRules = computed<FormRules>(() => ({
  platform: [{ required: true, message: t('invest.form.rulePlatform'), trigger: 'blur' }],
  code: [{ required: true, message: t('invest.form.ruleCode'), trigger: 'blur' }],
  name: [{ required: true, message: t('invest.form.ruleName'), trigger: 'blur' }],
  buyDate: [{ required: true, message: t('invest.form.ruleBuyDate'), trigger: 'change' }],
  principal: [{ required: true, type: 'number', min: 0.01, message: t('invest.form.rulePrincipal'), trigger: 'blur' }],
}))

// ---------------------------------------------------------------------------
// 成本反推：定投 / 多次买入后只记得「持有成本单价」与「持有收益」时，
// 再补一个已知值（当前市值 / 持有份额 / 当前净值）即可反推初始本金。
// 恒等式：C=P/S，M=S×N，R=M−P（C 成本单价、P 本金、S 份额、M 当前市值、N 当前净值、R 收益）。
// ---------------------------------------------------------------------------
type DeriveBasis = 'balance' | 'shares' | 'nav'
type EntryMode = 'direct' | 'cost'
const entryMode = ref<EntryMode>('direct')
const costForm = reactive({
  costPrice: 0,
  holdingProfit: 0,
  basis: 'balance' as DeriveBasis,
  shares: 0,
  balance: 0,
  nav: 0,
})

interface DeriveOutcome {
  ok: boolean
  message: string
  principal: number
  shares: number
  currentBalance: number
  nav: number
}

const emptyOutcome = (message = ''): DeriveOutcome => ({
  ok: false, message, principal: 0, shares: 0, currentBalance: 0, nav: 0,
})

function deriveHoldingFromCost(inp: typeof costForm): DeriveOutcome {
  const c = Number(inp.costPrice)
  const r = Number(inp.holdingProfit)
  if (!(c > 0)) return emptyOutcome(t('invest.derive.errCostPrice'))

  let p = 0
  let s = 0
  let m = 0
  let n = 0
  if (inp.basis === 'shares') {
    s = Number(inp.shares)
    if (!(s > 0)) return emptyOutcome(t('invest.derive.errShares'))
    p = c * s
    m = p + r
    if (!(m > 0)) return emptyOutcome(t('invest.derive.errBalanceSign'))
    n = m / s
  } else if (inp.basis === 'balance') {
    m = Number(inp.balance)
    if (!(m > 0)) return emptyOutcome(t('invest.derive.errBalance'))
    p = m - r
    if (!(p > 0)) return emptyOutcome(t('invest.derive.errPrincipalSign'))
    s = p / c
    n = m / s
  } else {
    n = Number(inp.nav)
    if (!(n > 0)) return emptyOutcome(t('invest.derive.errNav'))
    const gap = n - c
    if (Math.abs(gap) < 1e-8) return emptyOutcome(t('invest.derive.errNavEqualsCost'))
    s = r / gap
    if (!(s > 0)) return emptyOutcome(t('invest.derive.errSharesNegative'))
    p = c * s
    m = p + r
  }
  if (!(p > 0) || !(s > 0) || !(m > 0) || !(n > 0)) return emptyOutcome(t('invest.derive.errInvalid'))
  return { ok: true, message: '', principal: p, shares: s, currentBalance: m, nav: n }
}

const deriveOutcome = computed<DeriveOutcome>(() =>
  entryMode.value === 'cost' ? deriveHoldingFromCost(costForm) : emptyOutcome(),
)

const round2 = (v: number) => Math.round(v * 100) / 100
const round4 = (v: number) => Math.round(v * 10000) / 10000

watch(deriveOutcome, (o) => {
  if (entryMode.value !== 'cost' || editingId.value) return
  form.principal = o.ok ? round2(o.principal) : 0
  form.shares = o.ok ? round4(o.shares) : 0
  form.currentBalance = o.ok ? round2(o.currentBalance) : 0
  form.nav = o.ok ? round4(o.nav) : 0
})

watch(entryMode, (mode) => {
  if (editingId.value) return
  if (mode === 'cost') {
    form.shareBasis = 'cost'
    return
  }
  form.principal = 0
  form.shares = 0
  form.currentBalance = 0
  form.nav = 0
  form.shareBasis = 'nav'
})

// 代码联想：输入 6 位基金代码（或 sh/sz/bj + 6 位股票代码）后自动查名称与最新净值。
const codeLookupLoading = ref(false)
const nameAutoFilled = ref(false)
type LookupState = 'idle' | 'loading' | 'done' | 'error'
const lookupState = ref<LookupState>('idle')
const lookupNotice = ref<{ key: string; params?: Record<string, string>; raw?: string } | null>(null)
const lookupMessage = computed(() => {
  const n = lookupNotice.value
  if (!n) return ''
  return n.raw ?? t(n.key, n.params)
})
let codeLookupTimer: number | undefined
let lookupSeq = 0

function resetLookup(): void {
  lookupState.value = 'idle'
  lookupNotice.value = null
}

async function lookupCode(manual = false): Promise<void> {
  const code = form.code.trim()
  if (!code) return
  const valid = /^\d{6}$/.test(code) || /^(sh|sz|bj)\d{6}$/i.test(code)
  if (!valid) {
    if (manual) {
      resetLookup()
      lookupState.value = 'error'
      lookupNotice.value = { key: 'invest.lookup.invalidCode' }
      ElMessage.warning(t('invest.lookup.invalidCode'))
    }
    return
  }
  const seq = ++lookupSeq
  codeLookupLoading.value = true
  lookupState.value = 'loading'
  lookupNotice.value = { key: 'invest.lookup.loading' }
  try {
    const info = await lookupAsset(code, form.assetType)
    if (seq !== lookupSeq) return
    if (!form.name || nameAutoFilled.value) form.name = info.name
    if (!form.nav || nameAutoFilled.value) form.nav = info.nav
    // 只在默认值或已自动填充过时才纠正类型，避免覆盖用户主动选择。
    if (info.assetType && (form.assetType === 'index' || nameAutoFilled.value)) form.assetType = info.assetType
    nameAutoFilled.value = true
    lookupState.value = 'done'
    lookupNotice.value = { key: 'invest.lookup.foundHint', params: { name: info.name } }
    if (manual) ElMessage.success(t('invest.lookup.foundToast', { name: info.name }))
  } catch (err) {
    if (seq !== lookupSeq) return
    const message = err instanceof Error ? err.message : String(err)
    lookupState.value = 'error'
    lookupNotice.value = manual ? { key: '', raw: message } : { key: 'invest.lookup.notFound' }
    if (manual) ElMessage.error(message)
  } finally {
    if (seq === lookupSeq) codeLookupLoading.value = false
  }
}

watch(
  () => form.code,
  () => {
    if (!formVisible.value) return
    resetLookup()
    if (codeLookupTimer) window.clearTimeout(codeLookupTimer)
    codeLookupTimer = window.setTimeout(() => void lookupCode(false), 350)
  },
)
watch(
  () => form.assetType,
  () => {
    if (!formVisible.value || !form.code.trim()) return
    void lookupCode(false)
  },
)

function openAdd(): void {
  editingId.value = 0
  nameAutoFilled.value = false
  resetLookup()
  entryMode.value = 'direct'
  Object.assign(costForm, { costPrice: 0, holdingProfit: 0, basis: 'balance', shares: 0, balance: 0, nav: 0 })
  Object.assign(form, {
    platform: '天天基金', code: '', name: '', assetType: 'index',
    buyDate: new Date().toISOString().slice(0, 10), principal: 0, shares: 0, shareBasis: 'nav', currentBalance: 0, nav: 0, note: '',
  })
  formVisible.value = true
}

// 从股票市场「加入持仓」跳转过来：只预填表单，不写入任何数据。
// 用 watch 而非 onMounted：持仓页常驻在选项卡里，重复进入时组件不会重新挂载。
watch(
  () => handoff.prefill,
  (pending) => {
    if (!pending) return
    const prefill = handoff.takePrefill()
    if (!prefill) return
    openAdd()
    Object.assign(form, {
      platform: '券商',
      code: prefill.code,
      name: prefill.name,
      assetType: prefill.assetType,
      nav: prefill.nav || 0,
    })
  },
  { immediate: true },
)

function openEdit(h: Summary): void {
  editingId.value = h.id
  nameAutoFilled.value = false
  resetLookup()
  entryMode.value = 'direct'
  Object.assign(form, {
    platform: h.platform, code: h.code, name: h.name, assetType: h.assetType,
    buyDate: h.buyDate, principal: h.principal, shares: h.shares, shareBasis: h.shareBasis || 'nav',
    currentBalance: h.currentBalance, nav: h.nav, note: h.note,
  })
  formVisible.value = true
}

async function saveForm(): Promise<void> {
  if (entryMode.value === 'cost' && !deriveOutcome.value.ok) {
    ElMessage.warning(deriveOutcome.value.message || t('invest.derive.errIncomplete'))
    return
  }
  const ok = await formRef.value?.validate().catch(() => false)
  if (!ok) return
  try {
    if (editingId.value) await updateHolding(editingId.value, { ...form })
    else await addHolding({ ...form })
    formVisible.value = false
    await refresh()
    ElMessage.success(editingId.value ? t('invest.toast.updated') : t('invest.toast.added'))
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : String(err))
  }
}

async function archive(h: Summary): Promise<void> {
  try {
    await ElMessageBox.confirm(t('invest.archive.confirmMsg', { name: h.name }), t('invest.archive.confirmTitle'), {
      type: 'warning', confirmButtonText: t('common.archive'), cancelButtonText: t('common.cancel'),
    })
    await archiveHolding(h.id)
    if (detailVisible.value && detailId.value === h.id) detailVisible.value = false
    await refresh()
  } catch (err) {
    if (err !== 'cancel' && err !== 'close') ElMessage.error(err instanceof Error ? err.message : String(err))
  }
}

// ---------------------------------------------------------------------------
// 详情：历史、分析、报告
// ---------------------------------------------------------------------------
const detailVisible = ref(false)
const detailId = ref(0)
const detail = ref<HistoryResult | null>(null)
const reports = ref<Report[]>([])
const detailLoading = ref(false)
// 报告生成（尤其是 AI 调用）会等待后端模型返回，最长可能到配置的超时时间。
// 没有进行中标记时按钮看起来完全没有反应，且重复点击会叠加请求。
const generating = ref<'data' | 'ai' | ''>('')
const focus = ref('')

async function loadDetail(): Promise<void> {
  if (!detailId.value) return
  detailLoading.value = true
  try {
    const [history, list] = await Promise.all([loadHistory(detailId.value, 0), listReports(detailId.value)])
    detail.value = history
    reports.value = list
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : String(err))
  } finally {
    detailLoading.value = false
  }
}

async function openDetail(h: Summary): Promise<void> {
  detailId.value = h.id
  detailVisible.value = true
  await loadDetail()
}

function onRowClick(row: Summary): void {
  void openDetail(row)
}

function openStockResearchDesk(row: Summary): void {
  handoff.requestOpenStock(row.code)
  openWorkbenchView('invest-market')
}

async function doGenerate(withAI: boolean): Promise<void> {
  if (!detailId.value || generating.value) return
  const kind: 'data' | 'ai' = withAI ? 'ai' : 'data'
  generating.value = kind
  if (withAI) {
    ElMessage.info(t('invest.report.aiStarted'))
  }
  try {
    const report = await generateReport(detailId.value, withAI, focus.value)
    await loadDetail()
    openReport(report)
    ElMessage.success(withAI ? t('invest.report.aiDone') : t('invest.report.dataDone'))
  } catch (err) {
    const message = err instanceof Error ? err.message : String(err)
    // AI 失败往往来自模型服务（未启用 / 未配置密钥 / 超时 / 被限速），
    // 延长停留时间并允许手动关闭，避免用户误以为「点击无反应」。
    ElMessage.error(withAI
      ? { message: t('invest.report.aiFailed', { error: message }), duration: 8000, showClose: true }
      : { message, duration: 3000, showClose: true })
  } finally {
    generating.value = ''
  }
}

async function doDeleteReport(report: Report): Promise<void> {
  try {
    await ElMessageBox.confirm(t('invest.report.deleteConfirmMsg', { title: report.title }), t('invest.report.deleteConfirmTitle'), {
      type: 'warning', confirmButtonText: t('common.delete'), cancelButtonText: t('common.cancel'),
    })
    await deleteReport(report.id)
    if (reportViewing.value?.id === report.id) reportViewing.value = null
    await loadDetail()
  } catch (err) {
    if (err !== 'cancel' && err !== 'close') ElMessage.error(err instanceof Error ? err.message : String(err))
  }
}

const reportViewing = ref<Report | null>(null)
const reportMode = ref<'preview' | 'source'>('preview')
// html:false 会对报告里的原始 HTML 做转义，避免 AI 生成内容注入脚本。
const md = new MarkdownIt({ html: false, linkify: true, breaks: true })
const reportHtml = computed(() => (reportViewing.value ? md.render(reportViewing.value.content) : ''))
function openReport(report: Report): void {
  reportViewing.value = report
  reportMode.value = 'preview'
}
function downloadReport(report: Report): void {
  const blob = new Blob([report.content], { type: 'text/markdown;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `${report.title.replace(/[\\/:*?"<>|]/g, '_')}.md`
  a.click()
  URL.revokeObjectURL(url)
}

// 人工补录某日余额
const snapshotVisible = ref(false)
const snapshotForm = reactive({ date: new Date().toISOString().slice(0, 10), balance: 0, nav: 0 })
function openSnapshot(): void {
  const h = detail.value?.holding
  snapshotForm.date = new Date().toISOString().slice(0, 10)
  snapshotForm.balance = h?.currentBalance ?? 0
  snapshotForm.nav = h?.nav ?? 0
  snapshotVisible.value = true
}
async function saveSnapshot(): Promise<void> {
  try {
    await addSnapshot(detailId.value, { ...snapshotForm })
    snapshotVisible.value = false
    await Promise.all([refresh(), loadDetail()])
    ElMessage.success(t('invest.snapshot.saved'))
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : String(err))
  }
}

// ---------------------------------------------------------------------------
// 图表
// ---------------------------------------------------------------------------
const dailyCumulative = computed(() => {
  let sum = 0
  return (overview.value?.daily ?? []).map((d) => {
    sum += d.profit
    return { date: d.date, value: Number(sum.toFixed(2)) }
  })
})

const allocationOption = computed<EChartsCoreOption | null>(() => {
  void locale.value
  const list = overview.value?.allocation ?? []
  if (!list.length) return null
  return {
    backgroundColor: 'transparent',
    tooltip: {
      trigger: 'item',
      formatter: (params: unknown) => {
        const p = params as { name?: string; value?: number; percent?: number }
        return t('invest.chart.allocationTip', {
          name: p.name ?? '',
          value: money(Number(p.value ?? 0)),
          pct: p.percent ?? 0,
        })
      },
    },
    legend: { bottom: 0, textStyle: { color: colors.value.label, fontSize: 11 } },
    series: [
      {
        type: 'pie', radius: ['42%', '68%'], center: ['50%', '44%'],
        itemStyle: { borderColor: colors.value.surface, borderWidth: 2 },
        label: { color: colors.value.label, formatter: '{b} {d}%' },
        data: list.map((a, i) => ({
          name: assetTypeLabel(a.assetType, a.label),
          value: Number(a.balance.toFixed(2)),
          itemStyle: { color: colors.value.palette[i % colors.value.palette.length] },
        })),
      },
    ],
  }
})

const dailyOption = computed<EChartsCoreOption | null>(() => {
  const list = overview.value?.daily ?? []
  if (!list.length) return null
  const cumulative = chartMode.value === 'cumulative'
  const total = dailyCumulative.value.at(-1)?.value ?? 0
  const seriesColor = cumulative
    ? (total >= 0 ? colors.value.danger : colors.value.green)
    : colors.value.brand
  return {
    backgroundColor: 'transparent',
    grid: { left: 48, right: 16, top: 22, bottom: 26 },
    tooltip: { trigger: 'axis' },
    xAxis: {
      type: 'category', data: list.map((d) => d.date),
      axisLabel: { color: colors.value.label, fontSize: 10 }, axisLine: { lineStyle: { color: colors.value.axis } },
    },
    yAxis: {
      type: 'value',
      axisLabel: { color: colors.value.label, fontSize: 10 }, splitLine: { lineStyle: { color: colors.value.split } },
    },
    series: [
      cumulative
        ? {
          type: 'line', name: t('invest.kpi.totalProfit'), smooth: true, showSymbol: false,
          data: dailyCumulative.value.map((p) => p.value),
          lineStyle: { color: seriesColor, width: 2 },
          areaStyle: { color: seriesColor, opacity: 0.1 },
        }
        : {
          type: 'bar', name: t('invest.chart.dailyProfit'), data: list.map((d) => Number(d.profit.toFixed(2))),
          itemStyle: { color: seriesColor, borderRadius: [3, 3, 0, 0] },
        },
    ],
  }
})

const balanceOption = computed<EChartsCoreOption | null>(() => {
  const list = detail.value?.snapshots ?? []
  if (!list.length) return null
  const cumulativeColor = (detail.value?.holding.totalProfit ?? 0) >= 0 ? colors.value.danger : colors.value.green
  return {
    backgroundColor: 'transparent',
    grid: { left: 56, right: 20, top: 28, bottom: 30 },
    tooltip: { trigger: 'axis' },
    xAxis: {
      type: 'category', data: list.map((s) => s.date),
      axisLabel: { color: colors.value.label, fontSize: 10 }, axisLine: { lineStyle: { color: colors.value.axis } },
    },
    yAxis: {
      type: 'value', scale: true,
      axisLabel: { color: colors.value.label, fontSize: 10 }, splitLine: { lineStyle: { color: colors.value.split } },
    },
    series: [
      {
        type: 'line', name: t('invest.chart.balance'), smooth: true, showSymbol: false,
        data: list.map((s) => Number(s.balance.toFixed(2))),
        lineStyle: { color: colors.value.brand, width: 2 },
        areaStyle: { color: colors.value.brand, opacity: 0.12 },
      },
      {
        type: 'line', name: t('invest.kpi.totalProfit'), smooth: true, showSymbol: false,
        data: list.map((s) => Number(s.cumulativeProfit.toFixed(2))),
        lineStyle: { color: cumulativeColor, width: 1.5, type: 'dashed' },
      },
    ],
    legend: { top: 0, textStyle: { color: colors.value.label, fontSize: 11 } },
  }
})

let offEvents: (() => void) | null = null
onMounted(async () => {
  offEvents = subscribeLedgerEvents(() => {
    void refresh()
    if (detailVisible.value) void loadDetail()
  })
  await refresh()
})
onBeforeUnmount(() => {
  if (codeLookupTimer) window.clearTimeout(codeLookupTimer)
  offEvents?.()
  offEvents = null
})

const size = 'small' as ComponentSize
</script>

<template>
  <div class="invest-ledger-page">
    <div class="page-head">
      <div>
        <h2>{{ t('invest.title') }}</h2>
        <p class="sub">{{ t('invest.subtitle') }}</p>
      </div>
      <div class="head-actions">
        <el-button :icon="Refresh" :loading="refreshing" @click="refreshQuotes">{{ t('invest.action.refreshDaily') }}</el-button>
        <el-button type="primary" :icon="Plus" @click="openAdd">{{ t('invest.action.addHolding') }}</el-button>
      </div>
    </div>

    <el-alert v-if="error" type="error" :closable="false" show-icon class="mb-4">{{ error }}</el-alert>

    <template v-if="overview">
      <div class="kpi-grid">
        <button
          v-for="(kpi, i) in kpis"
          :key="kpi.key"
          type="button"
          class="kpi-card"
          :class="{
            'is-primary': kpi.primary,
            'is-actionable': !!kpi.action,
            'is-static': !kpi.action,
            'is-active': kpi.action === chartMode,
          }"
          :style="{ animationDelay: `${i * 70}ms` }"
          :tabindex="kpi.action ? 0 : -1"
          :aria-disabled="!kpi.action"
          :title="kpi.action === 'cumulative' ? t('invest.kpi.viewCumulativeTip') : kpi.action === 'daily' ? t('invest.kpi.viewDailyTip') : undefined"
          @click="selectChart(kpi.action)"
        >
          <span class="kpi-label">{{ kpi.label }}</span>
          <strong :class="kpi.valueClass">{{ kpi.value }}</strong>
          <span class="kpi-foot" :class="kpi.footClass">{{ kpi.foot }}</span>
        </button>
      </div>

      <div class="chart-row">
        <el-card shadow="never" class="chart-card">
          <template #header>{{ t('invest.chart.allocationTitle') }}</template>
          <div v-if="overview.allocation.length" class="chart-box"><EChart :option="allocationOption" /></div>
          <el-empty v-else :description="t('invest.empty.noHoldingsShort')" :image-size="60" />
        </el-card>
        <el-card shadow="never" class="chart-card">
          <template #header>
            <div class="chart-head">
              <span>{{ chartMode === 'cumulative' ? t('invest.chart.cumulative30Title') : t('invest.chart.daily30Title') }}</span>
              <span class="chart-hint">{{ t('invest.chart.switchHint') }}</span>
            </div>
          </template>
          <div v-if="overview.daily.length" class="chart-box"><EChart :option="dailyOption" /></div>
          <el-empty v-else :description="t('invest.empty.noProfitHistory')" :image-size="60" />
        </el-card>
      </div>

      <el-card shadow="never" class="table-card">
        <template #header>
          <div class="flex items-center justify-between">
            <span>{{ t('invest.table.title') }}</span>
            <span class="text-xs text-[var(--el-text-color-secondary)]">{{ t('invest.table.hint') }}</span>
          </div>
        </template>
        <el-table
          class="holdings-table"
          :data="overview.holdings"
          v-loading="loading"
          row-key="id"
          size="small"
          stripe
          @row-click="onRowClick"
        >
          <el-table-column :label="t('invest.col.platform')" :width="locale === 'en' ? 116 : locale === 'ja' ? 112 : 90">
            <template #default="{ row }: { row: Summary }">{{ platformLabel(row.platform) }}</template>
          </el-table-column>
          <el-table-column :label="t('invest.col.asset')" min-width="220">
            <template #default="{ row }: { row: Summary }">
              <div class="asset-name font-medium" :title="row.name">{{ row.name }}</div>
              <div class="text-xs text-[var(--el-text-color-secondary)]">{{ row.code }} · {{ assetTypeLabel(row.assetType, row.assetTypeLabel) }}</div>
            </template>
          </el-table-column>
          <el-table-column prop="buyDate" :label="t('invest.col.buyDate')" width="100" />
          <el-table-column :label="t('invest.col.principal')" width="108" align="right">
            <template #default="{ row }: { row: Summary }">{{ money(row.principal) }}</template>
          </el-table-column>
          <el-table-column :label="t('invest.col.currentBalance')" :width="locale === 'en' ? 130 : 116" align="right">
            <template #default="{ row }: { row: Summary }">{{ money(row.currentBalance) }}</template>
          </el-table-column>
          <el-table-column :label="t('invest.col.dailyProfit')" :width="locale === 'en' ? 136 : 108" align="right">
            <template #default="{ row }: { row: Summary }">
              <span :class="profitClass(row.dailyProfit)">{{ signed(row.dailyProfit) }}</span>
            </template>
          </el-table-column>
          <el-table-column :label="t('invest.col.totalProfit')" width="116" align="right">
            <template #default="{ row }: { row: Summary }">
              <span :class="profitClass(row.totalProfit)">{{ signed(row.totalProfit) }}</span>
              <div class="text-xs" :class="profitClass(row.profitRate)">{{ pct(row.profitRate) }}</div>
            </template>
          </el-table-column>
          <el-table-column :label="t('invest.col.annualized')" :width="locale === 'en' ? 104 : 84" align="right">
            <template #default="{ row }: { row: Summary }">
              <span :class="profitClass(row.annualizedRate)">{{ row.holdingDays > 0 ? pct(row.annualizedRate) : '—' }}</span>
            </template>
          </el-table-column>
          <el-table-column :label="t('invest.col.actions')" :width="locale === 'en' ? 276 : locale === 'ja' ? 256 : 228" fixed="right">
            <template #default="{ row }: { row: Summary }">
              <div class="row-actions" @click.stop>
                <el-button
                  v-if="row.assetType === 'stock'"
                  link
                  type="warning"
                  :icon="TrendCharts"
                  @click="openStockResearchDesk(row)"
                >
                  {{ t('invest.action.researchDesk') }}
                </el-button>
                <el-button link type="primary" :icon="View" @click="openDetail(row)">{{ t('invest.action.detail') }}</el-button>
                <el-button link :icon="EditPen" @click="openEdit(row)">{{ t('common.edit') }}</el-button>
                <el-button link type="danger" :icon="Delete" @click="archive(row)">{{ t('common.archive') }}</el-button>
              </div>
            </template>
          </el-table-column>
          <template #empty>
            <el-empty :description="t('invest.empty.noHoldings')" />
          </template>
        </el-table>
      </el-card>
    </template>

    <!-- 新增 / 编辑 -->
    <el-dialog v-model="formVisible" :title="editingId ? t('invest.form.editTitle') : t('invest.form.addTitle')" width="600px">
      <el-form ref="formRef" :model="form" :rules="formRules" :label-width="locale === 'en' ? '124px' : locale === 'ja' ? '104px' : '88px'" :size="size">
        <el-form-item v-if="!editingId" :label="t('invest.form.entryMode')">
          <el-radio-group v-model="entryMode" size="small">
            <el-radio-button value="direct">{{ t('invest.form.modeDirect') }}</el-radio-button>
            <el-radio-button value="cost">{{ t('invest.form.modeCost') }}</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item :label="t('invest.col.platform')" prop="platform">
          <el-select v-model="form.platform" filterable allow-create default-first-option :placeholder="t('invest.form.platformPh')">
            <el-option v-for="p in PLATFORM_PRESETS" :key="p" :label="platformLabel(p)" :value="p" />
          </el-select>
        </el-form-item>
        <div class="form-row">
          <el-form-item :label="t('invest.form.code')" prop="code">
            <el-input v-model="form.code" :placeholder="t('invest.form.codePh')">
              <template #suffix>
                <el-button link type="primary" :loading="codeLookupLoading" @click="lookupCode(true)">{{ t('invest.form.lookup') }}</el-button>
              </template>
            </el-input>
            <div v-if="lookupMessage" class="lookup-hint" :class="`is-${lookupState}`">{{ lookupMessage }}</div>
          </el-form-item>
          <el-form-item :label="t('invest.form.name')" prop="name">
            <el-input v-model="form.name" :placeholder="t('invest.form.namePh')" @input="nameAutoFilled = false" />
          </el-form-item>
        </div>
        <div class="form-row">
          <el-form-item :label="t('invest.form.assetType')" prop="assetType">
            <el-select v-model="form.assetType" :placeholder="t('invest.form.assetTypePh')" style="width: 100%">
              <el-option v-for="item in ASSET_TYPES" :key="item.value" :label="assetTypeLabel(item.value, item.label)" :value="item.value" />
            </el-select>
          </el-form-item>
          <el-form-item :label="t('invest.col.buyDate')" prop="buyDate">
            <el-date-picker v-model="form.buyDate" type="date" value-format="YYYY-MM-DD" style="width: 100%" />
          </el-form-item>
        </div>
        <template v-if="entryMode === 'cost' && !editingId">
          <div class="derive-box">
            <div class="derive-title">
              {{ t('invest.derive.title') }} <span class="derive-hint">{{ t('invest.derive.hint') }}</span>
            </div>
            <div class="form-row">
              <el-form-item :label="t('invest.derive.costPrice')">
                <el-input-number v-model="costForm.costPrice" :min="0" :precision="4" :step="0.01" controls-position="right" style="width: 100%" />
              </el-form-item>
              <el-form-item :label="t('invest.derive.holdingProfit')">
                <el-input-number v-model="costForm.holdingProfit" :precision="2" :step="100" controls-position="right" style="width: 100%" />
              </el-form-item>
            </div>
            <el-form-item :label="t('invest.derive.basis')">
              <el-radio-group v-model="costForm.basis" size="small">
                <el-radio-button value="balance">{{ t('invest.derive.basisBalance') }}</el-radio-button>
                <el-radio-button value="shares">{{ t('invest.derive.basisShares') }}</el-radio-button>
                <el-radio-button value="nav">{{ t('invest.derive.basisNav') }}</el-radio-button>
              </el-radio-group>
            </el-form-item>
            <el-form-item v-if="costForm.basis === 'balance'" :label="t('invest.derive.basisBalance')">
              <el-input-number v-model="costForm.balance" :min="0" :precision="2" :step="100" controls-position="right" style="width: 100%" />
            </el-form-item>
            <el-form-item v-else-if="costForm.basis === 'shares'" :label="t('invest.derive.basisShares')">
              <el-input-number v-model="costForm.shares" :min="0" :precision="4" :step="100" controls-position="right" style="width: 100%" />
            </el-form-item>
            <el-form-item v-else :label="t('invest.derive.basisNav')">
              <el-input-number v-model="costForm.nav" :min="0" :precision="4" :step="0.01" controls-position="right" style="width: 100%" />
            </el-form-item>
            <div v-if="deriveOutcome.ok" class="derive-result">
              <span>{{ t('invest.derive.outPrincipal') }} <b>¥ {{ money(deriveOutcome.principal) }}</b></span>
              <span>{{ t('invest.derive.outShares') }} <b>{{ deriveOutcome.shares.toFixed(4) }}</b></span>
              <span>{{ t('invest.derive.basisBalance') }} <b>¥ {{ money(deriveOutcome.currentBalance) }}</b></span>
              <span>{{ t('invest.derive.basisNav') }} <b>{{ deriveOutcome.nav.toFixed(4) }}</b></span>
            </div>
            <div v-else-if="deriveOutcome.message" class="derive-error">{{ deriveOutcome.message }}</div>
          </div>
        </template>
        <div v-else class="form-row">
          <el-form-item :label="t('invest.form.initialPrincipal')" prop="principal">
            <el-input-number v-model="form.principal" :min="0.01" :precision="2" :step="100" controls-position="right" style="width: 100%" />
          </el-form-item>
          <el-form-item :label="t('invest.col.currentBalance')">
            <el-input-number v-model="form.currentBalance" :min="0" :precision="2" :step="100" controls-position="right" style="width: 100%" />
          </el-form-item>
        </div>
        <el-form-item v-if="entryMode === 'direct' || editingId" :label="t('invest.form.currentNav')">
          <el-input-number v-model="form.nav" :min="0" :precision="4" :step="0.01" controls-position="right" style="width: 100%" />
        </el-form-item>
        <el-form-item :label="t('invest.form.note')">
          <el-input v-model="form.note" type="textarea" :rows="2" :placeholder="t('invest.form.notePh')" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="formVisible = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" @click="saveForm">{{ t('common.save') }}</el-button>
      </template>
    </el-dialog>

    <!-- 详情抽屉 -->
    <el-drawer v-model="detailVisible" :title="detail ? `${detail.holding.name} · ${detail.holding.code}` : t('invest.detail.title')" size="62%" destroy-on-close>
      <div v-loading="detailLoading">
        <template v-if="detail">
          <div class="detail-kpis">
            <div><span>{{ t('invest.col.principal') }}</span><strong>{{ money(detail.holding.principal) }}</strong></div>
            <div :title="detail.holding.shareBasis === 'cost' ? t('invest.detail.costBasisTip') : t('invest.detail.navBasisTip')">
              <span>{{ t('invest.detail.shares') }}<em v-if="detail.holding.shareBasis === 'cost'" class="basis-tag">{{ t('invest.shareBasis.cost') }}</em></span>
              <strong>{{ detail.holding.shares ? detail.holding.shares.toFixed(4) : '—' }}</strong>
            </div>
            <div><span>{{ t('invest.col.currentBalance') }}</span><strong>{{ money(detail.holding.currentBalance) }}</strong></div>
            <div><span>{{ t('invest.kpi.totalProfit') }}</span><strong :class="profitClass(detail.holding.totalProfit)">{{ signed(detail.holding.totalProfit) }}</strong></div>
            <div><span>{{ t('invest.detail.profitRate') }}</span><strong :class="profitClass(detail.holding.profitRate)">{{ pct(detail.holding.profitRate) }}</strong></div>
            <div><span>{{ t('invest.detail.annualizedRate') }}</span><strong :class="profitClass(detail.holding.annualizedRate)">{{ pct(detail.holding.annualizedRate) }}</strong></div>
            <div><span>{{ t('invest.detail.holdingDays') }}</span><strong>{{ t('invest.detail.daysValue', { days: detail.holding.holdingDays }) }}</strong></div>
          </div>

          <el-card shadow="never" class="section-card">
            <template #header>
              <div class="flex items-center justify-between">
                <span>{{ t('invest.detail.trendTitle') }}</span>
                <el-button size="small" :icon="Plus" @click="openSnapshot">{{ t('invest.snapshot.addBtn') }}</el-button>
              </div>
            </template>
            <div v-if="detail.snapshots.length" class="detail-chart"><EChart :option="balanceOption" /></div>
            <el-empty v-else :description="t('invest.empty.noSnapshots')" :image-size="60" />
          </el-card>

          <el-card shadow="never" class="section-card">
            <template #header>{{ t('invest.analysis.title') }}</template>
            <div class="analysis-grid">
              <div><span>{{ t('invest.analysis.sampleRange') }}</span><strong>{{ detail.analysis.startDate }} ~ {{ detail.analysis.endDate }}</strong></div>
              <div><span>{{ t('invest.analysis.volatility') }}</span><strong>{{ pct(detail.analysis.annualizedVolatility) }}</strong></div>
              <div><span>{{ t('invest.analysis.maxDrawdown') }}</span><strong class="profit-down">{{ pct(detail.analysis.maxDrawdown) }}</strong></div>
              <div><span>{{ t('invest.analysis.winRate') }}</span><strong>{{ pct(detail.analysis.winRate) }}</strong></div>
              <div><span>{{ t('invest.analysis.recent30') }}</span><strong :class="profitClass(detail.analysis.recent30Return)">{{ pct(detail.analysis.recent30Return) }}</strong></div>
              <div><span>{{ t('invest.analysis.bestWorstDay') }}</span><strong>{{ pct(detail.analysis.bestDayReturn) }} / {{ pct(detail.analysis.worstDayReturn) }}</strong></div>
            </div>
            <ul class="observations">
              <li v-for="(item, i) in detail.analysis.observations" :key="i">{{ item }}</li>
            </ul>
          </el-card>

          <el-card shadow="never" class="section-card">
            <template #header>{{ t('invest.report.centerTitle') }}</template>
            <div class="report-actions">
              <el-input v-model="focus" :placeholder="t('invest.report.focusPh')" size="small" />
              <el-button size="small" :icon="Document" :loading="generating === 'data'" :disabled="!!generating" @click="doGenerate(false)">
                {{ generating === 'data' ? t('invest.report.generating') : t('invest.report.generateData') }}
              </el-button>
              <el-button size="small" type="primary" :icon="MagicStick" :loading="generating === 'ai'" :disabled="!!generating" @click="doGenerate(true)">
                {{ generating === 'ai' ? t('invest.report.analyzing') : t('invest.report.generateAi') }}
              </el-button>
            </div>
            <div v-if="generating" class="report-progress" role="status">
              {{ generating === 'ai' ? t('invest.report.aiProgress') : t('invest.report.dataProgress') }}
            </div>
            <div v-if="reports.length" class="report-list">
              <div v-for="r in reports" :key="r.id" class="report-row">
                <div class="min-w-0 flex-1">
                  <div class="font-medium truncate">{{ r.title }}</div>
                  <div class="text-xs text-[var(--el-text-color-secondary)]">
                    {{ r.kind === 'ai' ? t('invest.report.kindAi') : t('invest.report.kindData') }} · {{ dateTime(r.createdAt) }}
                  </div>
                </div>
                <el-button link :icon="View" @click="openReport(r)">{{ t('common.view') }}</el-button>
                <el-button link :icon="Download" @click="downloadReport(r)">{{ t('invest.report.download') }}</el-button>
                <el-button link type="danger" :icon="Delete" :aria-label="t('common.delete')" :title="t('common.delete')" @click="doDeleteReport(r)" />
              </div>
            </div>
            <el-empty v-else :description="t('invest.empty.noReports')" :image-size="60" />
          </el-card>

          <el-card shadow="never" class="section-card">
            <template #header>{{ t('invest.snapshot.tableTitle') }}</template>
            <el-table :data="[...detail.snapshots].reverse()" size="small" max-height="260" stripe>
              <el-table-column prop="date" :label="t('invest.snapshot.colDate')" width="112" />
              <el-table-column :label="t('invest.snapshot.colBalance')" align="right">
                <template #default="{ row }: { row: Snapshot }">{{ money(row.balance) }}</template>
              </el-table-column>
              <el-table-column :label="t('invest.snapshot.colNav')" align="right" width="92">
                <template #default="{ row }: { row: Snapshot }">{{ row.nav ? row.nav.toFixed(4) : '—' }}</template>
              </el-table-column>
              <el-table-column :label="t('invest.snapshot.colDailyProfit')" align="right">
                <template #default="{ row }: { row: Snapshot }"><span :class="profitClass(row.dailyProfit)">{{ signed(row.dailyProfit) }}</span></template>
              </el-table-column>
              <el-table-column :label="t('invest.snapshot.colSource')" width="86">
                <template #default="{ row }: { row: Snapshot }">{{ row.source === 'provider' ? t('invest.snapshot.sourceAuto') : t('invest.snapshot.sourceManual') }}</template>
              </el-table-column>
            </el-table>
          </el-card>
        </template>
      </div>
    </el-drawer>

    <!-- 补录快照 -->
    <el-dialog v-model="snapshotVisible" :title="t('invest.snapshot.dialogTitle')" width="420px">
      <el-form :model="snapshotForm" :label-width="locale === 'en' ? '92px' : '80px'" :size="size">
        <el-form-item :label="t('invest.snapshot.colDate')">
          <el-date-picker v-model="snapshotForm.date" type="date" value-format="YYYY-MM-DD" style="width: 100%" />
        </el-form-item>
        <el-form-item :label="t('invest.snapshot.colBalance')">
          <el-input-number v-model="snapshotForm.balance" :min="0.01" :precision="2" style="width: 100%" />
        </el-form-item>
        <el-form-item :label="t('invest.snapshot.colNav')">
          <el-input-number v-model="snapshotForm.nav" :min="0" :precision="4" style="width: 100%" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="snapshotVisible = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" @click="saveSnapshot">{{ t('invest.snapshot.saveAndRecalc') }}</el-button>
      </template>
    </el-dialog>

    <!-- 报告全文 -->
    <el-dialog v-model="reportViewing" :title="reportViewing?.title || t('invest.report.viewerTitle')" width="70%" top="6vh">
      <div class="report-toolbar">
        <el-radio-group v-model="reportMode" size="small">
          <el-radio-button value="preview">{{ t('invest.report.modePreview') }}</el-radio-button>
          <el-radio-button value="source">{{ t('invest.report.modeSource') }}</el-radio-button>
        </el-radio-group>
      </div>
      <div v-if="reportMode === 'preview'" class="report-content report-preview" v-html="reportHtml" />
      <pre v-else class="report-content">{{ reportViewing?.content }}</pre>
      <template #footer>
        <el-button @click="reportViewing = null">{{ t('common.close') }}</el-button>
        <el-button v-if="reportViewing" type="primary" :icon="Download" @click="downloadReport(reportViewing)">{{ t('invest.report.downloadMd') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.invest-ledger-page { padding: 18px 20px 24px; }

/* 页头：一条细分隔线把「标题 / 动作」与数据层分开，避免卡片漂浮感 */
.page-head {
  display: flex; align-items: center; justify-content: space-between; gap: 16px;
  padding-bottom: 14px; margin-bottom: 16px;
  border-bottom: 1px solid var(--el-border-color-lighter);
}
.page-head h2 { margin: 0; font-size: 18px; font-weight: 650; letter-spacing: 0.01em; }
.sub { margin: 5px 0 0; color: var(--el-text-color-secondary); font-size: 12px; }
.head-actions { display: flex; gap: 8px; }

/* KPI：余额 / 收益为主层级，其余压一档；数字统一等宽便于纵向扫读 */
.kpi-grid { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 10px; margin-bottom: 14px; }
.kpi-card {
  display: flex; flex-direction: column; gap: 6px; width: 100%;
  padding: 13px 15px; border: 1px solid var(--el-border-color-lighter);
  border-radius: 10px; background: var(--el-bg-color);
  font: inherit; color: inherit; text-align: left;
  animation: ledger-rise 520ms cubic-bezier(0.16, 1, 0.3, 1) backwards;
}
.kpi-label { color: var(--el-text-color-secondary); font-size: 12px; }
.kpi-card strong {
  color: var(--c-strong); font-size: 20px; font-weight: 650;
  letter-spacing: -0.02em; font-variant-numeric: tabular-nums;
}
.kpi-card.is-primary strong { font-size: 24px; font-weight: 700; }
.kpi-foot { color: var(--el-text-color-secondary); font-size: 11px; font-variant-numeric: tabular-nums; }
.kpi-card.is-actionable {
  cursor: pointer;
  transition: border-color 160ms ease, transform 160ms cubic-bezier(0.16, 1, 0.3, 1);
}
.kpi-card.is-actionable:hover { border-color: var(--el-color-primary-light-5); transform: translateY(-2px); }
.kpi-card.is-active { border-color: var(--el-color-primary-light-5); }
.kpi-card.is-static { cursor: default; }

/* 图表：弱化容器，把注意力留给数据 */
.chart-row { display: grid; grid-template-columns: 1fr 1.3fr; gap: 12px; margin-bottom: 14px; }
.chart-card { border-radius: 10px; animation: ledger-rise 620ms cubic-bezier(0.16, 1, 0.3, 1) backwards; }
.chart-card:nth-child(1) { animation-delay: 280ms; }
.chart-card:nth-child(2) { animation-delay: 350ms; }
.chart-head { display: flex; align-items: baseline; justify-content: space-between; gap: 12px; }
.chart-hint { color: var(--el-text-color-placeholder); font-size: 11px; font-weight: 400; }
.chart-card :deep(.el-card__header) {
  padding: 11px 16px; border-bottom: 1px solid var(--el-border-color-lighter);
  color: var(--c-strong); font-size: 13px; font-weight: 600;
}
.chart-card :deep(.el-card__body) { padding: 8px 12px 12px; }
.chart-box { height: 224px; }
.detail-chart { height: 260px; }

/* 明细表：整行可点，操作区独立阻断冒泡 */
.table-card { border-radius: 10px; animation: ledger-rise 620ms cubic-bezier(0.16, 1, 0.3, 1) 420ms backwards; }
.table-card :deep(.el-card__body) { padding: 0; }
.holdings-table :deep(.el-table__body tr) { transition: background-color 160ms ease; }
.holdings-table :deep(.el-table__body tr:hover > td.el-table__cell) { cursor: pointer; }
.holdings-table :deep(.el-table__cell.is-right) { font-variant-numeric: tabular-nums; }
.asset-name { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.row-actions { display: flex; align-items: center; gap: 4px; }

/* 表单：识别状态就地反馈，不打断输入节奏 */
.form-row { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
.lookup-hint { margin-top: 4px; font-size: 11px; line-height: 1.4; }
.lookup-hint.is-loading { color: var(--el-text-color-secondary); }
.lookup-hint.is-done { color: var(--el-color-primary); }
.lookup-hint.is-error { color: var(--c-danger); }

/* 成本反推：把推导结果 inline 呈现，让用户确认后再保存 */
.derive-box {
  padding: 12px; margin-bottom: 14px; border: 1px dashed var(--el-color-primary-light-5);
  border-radius: 8px; background: var(--el-fill-color-lighter);
}
.derive-title { margin-bottom: 10px; font-size: 13px; font-weight: 600; color: var(--c-strong); }
.derive-hint { margin-left: 6px; font-size: 11px; font-weight: 400; color: var(--el-text-color-secondary); }
.derive-result {
  display: grid; grid-template-columns: 1fr 1fr; gap: 4px 12px;
  padding-top: 8px; border-top: 1px solid var(--el-border-color-lighter);
  font-size: 12px; color: var(--el-text-color-secondary);
}
.derive-result b { color: var(--c-strong); font-variant-numeric: tabular-nums; }
.derive-error { padding-top: 6px; font-size: 12px; color: var(--c-danger); }

/* 详情抽屉 */
.detail-kpis { display: grid; grid-template-columns: repeat(6, minmax(0, 1fr)); gap: 10px; margin-bottom: 14px; }
.detail-kpis > div {
  --stagger-step: 45ms;
  display: flex; flex-direction: column; gap: 4px; padding: 10px;
  border: 1px solid var(--c-border); border-radius: 8px;
  background: var(--c-surface-2);
  animation: ledger-rise 360ms cubic-bezier(0.16, 1, 0.3, 1) backwards;
}
@supports (animation-delay: calc(sibling-index() * 0.1s)) {
  .detail-kpis > div {
    animation-delay: calc(sibling-index() * var(--stagger-step));
  }
}
@supports not (animation-delay: calc(sibling-index() * 0.1s)) {
  .detail-kpis > div:nth-child(1) { animation-delay: 40ms; }
  .detail-kpis > div:nth-child(2) { animation-delay: 85ms; }
  .detail-kpis > div:nth-child(3) { animation-delay: 130ms; }
  .detail-kpis > div:nth-child(4) { animation-delay: 175ms; }
  .detail-kpis > div:nth-child(5) { animation-delay: 220ms; }
  .detail-kpis > div:nth-child(6) { animation-delay: 265ms; }
}
.detail-kpis span, .analysis-grid span { color: var(--el-text-color-secondary); font-size: 11px; }
.detail-kpis strong, .analysis-grid strong { font-size: 15px; font-variant-numeric: tabular-nums; }
.basis-tag {
  margin-left: 5px; padding: 0 5px; border: 1px solid var(--el-color-primary-light-5);
  border-radius: 8px; color: var(--el-color-primary); font-size: 10px; font-style: normal;
}
.section-card { margin-bottom: 12px; border-radius: 10px; }
.analysis-grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 10px; }
.analysis-grid > div { display: flex; flex-direction: column; gap: 4px; }
.observations { margin: 14px 0 0; padding-left: 18px; font-size: 12px; line-height: 1.8; color: var(--el-text-color-regular); }
.report-actions { display: flex; gap: 8px; margin-bottom: 10px; }
.report-progress { margin: -2px 0 10px; color: var(--el-color-primary); font-size: 12px; }
.report-list { display: flex; flex-direction: column; gap: 6px; }
.report-row {
  display: flex; align-items: center; gap: 8px; padding: 8px 10px;
  border: 1px solid var(--el-border-color-lighter); border-radius: 8px;
  transition: border-color 160ms ease, background-color 160ms ease;
}
.report-row:hover { border-color: var(--el-border-color); background: var(--el-fill-color-lighter); }
/* 报告查看器：预览渲染 Markdown，源码保留原始文本；两种模式共用滚动容器。 */
.report-toolbar { display: flex; justify-content: flex-end; margin-bottom: 10px; }
.report-content { max-height: 68vh; overflow: auto; margin: 0; padding: 12px 16px; border-radius: 6px; background: var(--el-fill-color-light); font-size: 13px; line-height: 1.7; word-break: break-word; }
.report-content.report-preview { font-family: inherit; color: var(--el-text-color-primary); }
/* v-html 注入的 DOM 不带 scoped 的 data-v 属性，必须用 :deep 才能让样式命中后代元素。 */
:deep(.report-preview > :first-child) { margin-top: 0; }
:deep(.report-preview > :last-child) { margin-bottom: 0; }
:deep(.report-preview h1), :deep(.report-preview h2), :deep(.report-preview h3), :deep(.report-preview h4) {
  margin: 18px 0 10px; font-weight: 650; line-height: 1.35; color: var(--c-strong);
}
:deep(.report-preview h1) { font-size: 20px; padding-bottom: 8px; border-bottom: 1px solid var(--el-border-color-lighter); }
:deep(.report-preview h2) { font-size: 16px; padding-bottom: 6px; border-bottom: 1px solid var(--el-border-color-lighter); }
:deep(.report-preview h3) { font-size: 14px; }
:deep(.report-preview h4) { font-size: 13px; }
:deep(.report-preview p) { margin: 8px 0; }
:deep(.report-preview strong) { font-weight: 650; color: var(--c-strong); }
:deep(.report-preview ul), :deep(.report-preview ol) { margin: 8px 0; padding-left: 22px; }
:deep(.report-preview li) { margin: 4px 0; }
:deep(.report-preview blockquote) {
  margin: 10px 0; padding: 6px 12px; border-left: 3px solid var(--el-color-primary-light-5);
  background: var(--el-fill-color); color: var(--el-text-color-secondary); font-size: 12px;
}
:deep(.report-preview code) {
  padding: 1px 5px; border-radius: 4px; background: var(--el-fill-color);
  font-family: ui-monospace, SFMono-Regular, Consolas, monospace; font-size: 12px;
}
:deep(.report-preview pre) {
  margin: 10px 0; padding: 12px; border-radius: 6px; overflow: auto;
  background: var(--el-fill-color); font-family: ui-monospace, SFMono-Regular, Consolas, monospace; font-size: 12px;
}
:deep(.report-preview pre code) { padding: 0; background: transparent; }
:deep(.report-preview table) {
  width: 100%; margin: 12px 0; border-collapse: collapse; font-size: 12px;
  font-variant-numeric: tabular-nums;
}
:deep(.report-preview th), :deep(.report-preview td) {
  padding: 7px 10px; border: 1px solid var(--el-border-color-lighter); text-align: left;
}
:deep(.report-preview th) { background: var(--el-fill-color); font-weight: 650; color: var(--c-strong); }
:deep(.report-preview tr:nth-child(even) td) { background: var(--el-fill-color-lighter); }
:deep(.report-preview a) { color: var(--el-color-primary); }
/* 源码模式保留等宽字体 */
.report-content:not(.report-preview) { font-family: ui-monospace, SFMono-Regular, Consolas, monospace; font-size: 12px; white-space: pre-wrap; }

/* A 股习惯：涨为红、跌为绿；取主题令牌以自动适配暗色 */
.profit-up { color: var(--c-danger) !important; }
.profit-down { color: var(--c-success) !important; }

:deep(.ledger-messagebox .el-message-box__message) { white-space: pre-line; }

@keyframes ledger-rise {
  from { opacity: 0; transform: translateY(8px); }
  to { opacity: 1; transform: translateY(0); }
}

@media (max-width: 1100px) {
  .kpi-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .chart-row { grid-template-columns: 1fr; }
  .detail-kpis { grid-template-columns: repeat(3, minmax(0, 1fr)); }
  .analysis-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
</style>

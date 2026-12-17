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

const overview = ref<Overview | null>(null)
const loading = ref(false)
const refreshing = ref(false)
const error = ref('')
const colors = useChartColors()

function money(v: number): string {
  return Number(v || 0).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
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
  return new Date(ts * 1000).toLocaleString('zh-CN', { hour12: false })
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
      key: 'principal', label: '总本金', value: `¥ ${money(o.totals.principal)}`,
      valueClass: '', foot: `${o.holdings.length} 笔持仓`, footClass: '', primary: false,
    },
    {
      key: 'balance', label: '当前余额', value: `¥ ${money(o.totals.currentBalance)}`,
      valueClass: '', foot: '以最新快照为准', footClass: '', primary: true,
    },
    {
      key: 'total', label: '累计收益', value: signed(o.totals.totalProfit),
      valueClass: profitClass(o.totals.totalProfit), foot: pct(o.totals.profitRate),
      footClass: profitClass(o.totals.profitRate), primary: true, action: 'cumulative',
    },
    {
      key: 'daily', label: '昨日收益', value: signed(o.totals.dailyProfit),
      valueClass: profitClass(o.totals.dailyProfit),
      foot: o.daily.findLast((d) => d.profit !== 0)?.date || o.daily.at(-1)?.date || '暂无快照',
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
    if (res.updated > 0) messages.unshift(`已补齐 ${res.updated} 条昨日收益（最新 ${res.latestDate || '—'}）`)
    if (messages.length === 0) messages.push('暂无新增数据，历史快照已是最新')
    await ElMessageBox.alert(messages.join('\n'), '刷新结果', {
      confirmButtonText: '知道了',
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
const formRules: FormRules = {
  platform: [{ required: true, message: '请选择或填写平台', trigger: 'blur' }],
  code: [{ required: true, message: '请输入基金 / 股票代码', trigger: 'blur' }],
  name: [{ required: true, message: '请输入名称', trigger: 'blur' }],
  buyDate: [{ required: true, message: '请选择首次购买日期', trigger: 'change' }],
  principal: [{ required: true, type: 'number', min: 0.01, message: '本金必须大于 0', trigger: 'blur' }],
}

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
  if (!(c > 0)) return emptyOutcome('持有成本单价必须大于 0')

  let p = 0
  let s = 0
  let m = 0
  let n = 0
  if (inp.basis === 'shares') {
    s = Number(inp.shares)
    if (!(s > 0)) return emptyOutcome('持有份额必须大于 0')
    p = c * s
    m = p + r
    if (!(m > 0)) return emptyOutcome('当前市值必须大于 0，请检查持有收益的符号')
    n = m / s
  } else if (inp.basis === 'balance') {
    m = Number(inp.balance)
    if (!(m > 0)) return emptyOutcome('当前市值必须大于 0')
    p = m - r
    if (!(p > 0)) return emptyOutcome('反推本金必须大于 0，请检查持有收益是否填反')
    s = p / c
    n = m / s
  } else {
    n = Number(inp.nav)
    if (!(n > 0)) return emptyOutcome('当前净值必须大于 0')
    const gap = n - c
    if (Math.abs(gap) < 1e-8) return emptyOutcome('当前净值与成本单价相同，无法据此反推，请改用份额或当前市值')
    s = r / gap
    if (!(s > 0)) return emptyOutcome('份额反推为负，请确认收益方向与净值相对成本的高低一致')
    p = c * s
    m = p + r
  }
  if (!(p > 0) || !(s > 0) || !(m > 0) || !(n > 0)) return emptyOutcome('反推结果无效，请检查输入')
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
const lookupMessage = ref('')
let codeLookupTimer: number | undefined
let lookupSeq = 0

function resetLookup(): void {
  lookupState.value = 'idle'
  lookupMessage.value = ''
}

async function lookupCode(manual = false): Promise<void> {
  const code = form.code.trim()
  if (!code) return
  const valid = /^\d{6}$/.test(code) || /^(sh|sz|bj)\d{6}$/i.test(code)
  if (!valid) {
    if (manual) {
      resetLookup()
      lookupState.value = 'error'
      lookupMessage.value = '请输入 6 位基金代码，或 sh/sz/bj + 6 位股票代码'
      ElMessage.warning(lookupMessage.value)
    }
    return
  }
  const seq = ++lookupSeq
  codeLookupLoading.value = true
  lookupState.value = 'loading'
  lookupMessage.value = '正在识别代码…'
  try {
    const info = await lookupAsset(code, form.assetType)
    if (seq !== lookupSeq) return
    if (!form.name || nameAutoFilled.value) form.name = info.name
    if (!form.nav || nameAutoFilled.value) form.nav = info.nav
    // 只在默认值或已自动填充过时才纠正类型，避免覆盖用户主动选择。
    if (info.assetType && (form.assetType === 'index' || nameAutoFilled.value)) form.assetType = info.assetType
    nameAutoFilled.value = true
    lookupState.value = 'done'
    lookupMessage.value = `已识别 · ${info.name}`
    if (manual) ElMessage.success(`已识别：${info.name}`)
  } catch (err) {
    if (seq !== lookupSeq) return
    const message = err instanceof Error ? err.message : String(err)
    lookupState.value = 'error'
    lookupMessage.value = manual ? message : '未识别，可手动填写名称'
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
    ElMessage.warning(deriveOutcome.value.message || '请先完整填写反推所需数据')
    return
  }
  const ok = await formRef.value?.validate().catch(() => false)
  if (!ok) return
  try {
    if (editingId.value) await updateHolding(editingId.value, { ...form })
    else await addHolding({ ...form })
    formVisible.value = false
    await refresh()
    ElMessage.success(editingId.value ? '持仓已更新' : '持仓已添加')
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : String(err))
  }
}

async function archive(h: Summary): Promise<void> {
  try {
    await ElMessageBox.confirm(`确定归档「${h.name}」吗？历史数据会保留，但不再显示在持仓中。`, '归档持仓', {
      type: 'warning', confirmButtonText: '归档', cancelButtonText: '取消',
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
    ElMessage.info('AI 深度分析已开始，模型返回通常需要几十秒，请留意按钮状态。')
  }
  try {
    const report = await generateReport(detailId.value, withAI, focus.value)
    await loadDetail()
    openReport(report)
    ElMessage.success(withAI ? 'AI 深度分析已生成' : '数据报告已生成')
  } catch (err) {
    const message = err instanceof Error ? err.message : String(err)
    // AI 失败往往来自模型服务（未启用 / 未配置密钥 / 超时 / 被限速），
    // 延长停留时间并允许手动关闭，避免用户误以为「点击无反应」。
    ElMessage.error(withAI
      ? { message: `AI 深度分析失败：${message}`, duration: 8000, showClose: true }
      : { message, duration: 3000, showClose: true })
  } finally {
    generating.value = ''
  }
}

async function doDeleteReport(report: Report): Promise<void> {
  try {
    await ElMessageBox.confirm(`删除报告「${report.title}」？`, '删除报告', {
      type: 'warning', confirmButtonText: '删除', cancelButtonText: '取消',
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
    ElMessage.success('快照已保存，收益已重算')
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
  const list = overview.value?.allocation ?? []
  if (!list.length) return null
  return {
    backgroundColor: 'transparent',
    tooltip: { trigger: 'item', formatter: '{b}<br/>{c} 元 ({d}%)' },
    legend: { bottom: 0, textStyle: { color: colors.value.label, fontSize: 11 } },
    series: [
      {
        type: 'pie', radius: ['42%', '68%'], center: ['50%', '44%'],
        itemStyle: { borderColor: colors.value.surface, borderWidth: 2 },
        label: { color: colors.value.label, formatter: '{b} {d}%' },
        data: list.map((a, i) => ({ name: a.label, value: Number(a.balance.toFixed(2)), itemStyle: { color: colors.value.palette[i % colors.value.palette.length] } })),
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
          type: 'line', name: '累计收益', smooth: true, showSymbol: false,
          data: dailyCumulative.value.map((p) => p.value),
          lineStyle: { color: seriesColor, width: 2 },
          areaStyle: { color: seriesColor, opacity: 0.1 },
        }
        : {
          type: 'bar', name: '每日收益', data: list.map((d) => Number(d.profit.toFixed(2))),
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
        type: 'line', name: '余额', smooth: true, showSymbol: false,
        data: list.map((s) => Number(s.balance.toFixed(2))),
        lineStyle: { color: colors.value.brand, width: 2 },
        areaStyle: { color: colors.value.brand, opacity: 0.12 },
      },
      {
        type: 'line', name: '累计收益', smooth: true, showSymbol: false,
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
        <h2>投资管理</h2>
        <p class="sub">跨平台记录基金 / 股票持仓，自动补昨日收益，沉淀历史分析与 AI 报告。</p>
      </div>
      <div class="head-actions">
        <el-button :icon="Refresh" :loading="refreshing" @click="refreshQuotes">刷新昨日收益</el-button>
        <el-button type="primary" :icon="Plus" @click="openAdd">新增持仓</el-button>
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
          :title="kpi.action === 'cumulative' ? '查看累计收益曲线' : kpi.action === 'daily' ? '查看每日收益' : undefined"
          @click="selectChart(kpi.action)"
        >
          <span class="kpi-label">{{ kpi.label }}</span>
          <strong :class="kpi.valueClass">{{ kpi.value }}</strong>
          <span class="kpi-foot" :class="kpi.footClass">{{ kpi.foot }}</span>
        </button>
      </div>

      <div class="chart-row">
        <el-card shadow="never" class="chart-card">
          <template #header>资产类型分布</template>
          <div v-if="overview.allocation.length" class="chart-box"><EChart :option="allocationOption" /></div>
          <el-empty v-else description="暂无持仓" :image-size="60" />
        </el-card>
        <el-card shadow="never" class="chart-card">
          <template #header>
            <div class="chart-head">
              <span>{{ chartMode === 'cumulative' ? '近 30 日累计收益' : '近 30 日每日收益' }}</span>
              <span class="chart-hint">点击上方收益卡片切换</span>
            </div>
          </template>
          <div v-if="overview.daily.length" class="chart-box"><EChart :option="dailyOption" /></div>
          <el-empty v-else description="暂无历史收益" :image-size="60" />
        </el-card>
      </div>

      <el-card shadow="never" class="table-card">
        <template #header>
          <div class="flex items-center justify-between">
            <span>持仓明细</span>
            <span class="text-xs text-[var(--el-text-color-secondary)]">点击任意一行查看历史、分析与报告</span>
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
          <el-table-column prop="platform" label="平台" width="90" />
          <el-table-column label="标的" min-width="220">
            <template #default="{ row }: { row: Summary }">
              <div class="asset-name font-medium" :title="row.name">{{ row.name }}</div>
              <div class="text-xs text-[var(--el-text-color-secondary)]">{{ row.code }} · {{ row.assetTypeLabel }}</div>
            </template>
          </el-table-column>
          <el-table-column prop="buyDate" label="买入日" width="100" />
          <el-table-column label="本金" width="108" align="right">
            <template #default="{ row }: { row: Summary }">{{ money(row.principal) }}</template>
          </el-table-column>
          <el-table-column label="当前余额" width="116" align="right">
            <template #default="{ row }: { row: Summary }">{{ money(row.currentBalance) }}</template>
          </el-table-column>
          <el-table-column label="昨日收益" width="108" align="right">
            <template #default="{ row }: { row: Summary }">
              <span :class="profitClass(row.dailyProfit)">{{ signed(row.dailyProfit) }}</span>
            </template>
          </el-table-column>
          <el-table-column label="累计收益" width="116" align="right">
            <template #default="{ row }: { row: Summary }">
              <span :class="profitClass(row.totalProfit)">{{ signed(row.totalProfit) }}</span>
              <div class="text-xs" :class="profitClass(row.profitRate)">{{ pct(row.profitRate) }}</div>
            </template>
          </el-table-column>
          <el-table-column label="年化" width="84" align="right">
            <template #default="{ row }: { row: Summary }">
              <span :class="profitClass(row.annualizedRate)">{{ row.holdingDays > 0 ? pct(row.annualizedRate) : '—' }}</span>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="228" fixed="right">
            <template #default="{ row }: { row: Summary }">
              <div class="row-actions" @click.stop>
                <el-button
                  v-if="row.assetType === 'stock'"
                  link
                  type="warning"
                  :icon="TrendCharts"
                  @click="openStockResearchDesk(row)"
                >
                  研究台
                </el-button>
                <el-button link type="primary" :icon="View" @click="openDetail(row)">详情</el-button>
                <el-button link :icon="EditPen" @click="openEdit(row)">编辑</el-button>
                <el-button link type="danger" :icon="Delete" @click="archive(row)">归档</el-button>
              </div>
            </template>
          </el-table-column>
          <template #empty>
            <el-empty description="还没有持仓，点右上角「新增持仓」开始记录" />
          </template>
        </el-table>
      </el-card>
    </template>

    <!-- 新增 / 编辑 -->
    <el-dialog v-model="formVisible" :title="editingId ? '编辑持仓' : '新增持仓'" width="600px">
      <el-form ref="formRef" :model="form" :rules="formRules" label-width="88px" :size="size">
        <el-form-item v-if="!editingId" label="录入方式">
          <el-radio-group v-model="entryMode" size="small">
            <el-radio-button value="direct">按初始金额</el-radio-button>
            <el-radio-button value="cost">按成本反推</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="平台" prop="platform">
          <el-select v-model="form.platform" filterable allow-create default-first-option placeholder="选择或输入平台">
            <el-option v-for="p in PLATFORM_PRESETS" :key="p" :label="p" :value="p" />
          </el-select>
        </el-form-item>
        <div class="form-row">
          <el-form-item label="代码" prop="code">
            <el-input v-model="form.code" placeholder="输入 6 位代码自动识别名称">
              <template #suffix>
                <el-button link type="primary" :loading="codeLookupLoading" @click="lookupCode(true)">查询</el-button>
              </template>
            </el-input>
            <div v-if="lookupMessage" class="lookup-hint" :class="`is-${lookupState}`">{{ lookupMessage }}</div>
          </el-form-item>
          <el-form-item label="名称" prop="name">
            <el-input v-model="form.name" placeholder="自动识别，也可手动修改" @input="nameAutoFilled = false" />
          </el-form-item>
        </div>
        <div class="form-row">
          <el-form-item label="类型" prop="assetType">
            <el-select v-model="form.assetType" placeholder="选择类型" style="width: 100%">
              <el-option v-for="t in ASSET_TYPES" :key="t.value" :label="t.label" :value="t.value" />
            </el-select>
          </el-form-item>
          <el-form-item label="买入日" prop="buyDate">
            <el-date-picker v-model="form.buyDate" type="date" value-format="YYYY-MM-DD" style="width: 100%" />
          </el-form-item>
        </div>
        <template v-if="entryMode === 'cost' && !editingId">
          <div class="derive-box">
            <div class="derive-title">
              成本反推 <span class="derive-hint">只记得持有成本单价与收益？再填一项即可反推本金</span>
            </div>
            <div class="form-row">
              <el-form-item label="成本单价">
                <el-input-number v-model="costForm.costPrice" :min="0" :precision="4" :step="0.01" controls-position="right" style="width: 100%" />
              </el-form-item>
              <el-form-item label="持有收益">
                <el-input-number v-model="costForm.holdingProfit" :precision="2" :step="100" controls-position="right" style="width: 100%" />
              </el-form-item>
            </div>
            <el-form-item label="反推依据">
              <el-radio-group v-model="costForm.basis" size="small">
                <el-radio-button value="balance">当前市值</el-radio-button>
                <el-radio-button value="shares">持有份额</el-radio-button>
                <el-radio-button value="nav">当前净值</el-radio-button>
              </el-radio-group>
            </el-form-item>
            <el-form-item v-if="costForm.basis === 'balance'" label="当前市值">
              <el-input-number v-model="costForm.balance" :min="0" :precision="2" :step="100" controls-position="right" style="width: 100%" />
            </el-form-item>
            <el-form-item v-else-if="costForm.basis === 'shares'" label="持有份额">
              <el-input-number v-model="costForm.shares" :min="0" :precision="4" :step="100" controls-position="right" style="width: 100%" />
            </el-form-item>
            <el-form-item v-else label="当前净值">
              <el-input-number v-model="costForm.nav" :min="0" :precision="4" :step="0.01" controls-position="right" style="width: 100%" />
            </el-form-item>
            <div v-if="deriveOutcome.ok" class="derive-result">
              <span>反推本金 <b>¥ {{ money(deriveOutcome.principal) }}</b></span>
              <span>份额 <b>{{ deriveOutcome.shares.toFixed(4) }}</b></span>
              <span>当前市值 <b>¥ {{ money(deriveOutcome.currentBalance) }}</b></span>
              <span>当前净值 <b>{{ deriveOutcome.nav.toFixed(4) }}</b></span>
            </div>
            <div v-else-if="deriveOutcome.message" class="derive-error">{{ deriveOutcome.message }}</div>
          </div>
        </template>
        <div v-else class="form-row">
          <el-form-item label="初始金额" prop="principal">
            <el-input-number v-model="form.principal" :min="0.01" :precision="2" :step="100" controls-position="right" style="width: 100%" />
          </el-form-item>
          <el-form-item label="当前余额">
            <el-input-number v-model="form.currentBalance" :min="0" :precision="2" :step="100" controls-position="right" style="width: 100%" />
          </el-form-item>
        </div>
        <el-form-item v-if="entryMode === 'direct' || editingId" label="当前净值">
          <el-input-number v-model="form.nav" :min="0" :precision="4" :step="0.01" controls-position="right" style="width: 100%" />
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="form.note" type="textarea" :rows="2" placeholder="可选：买入理由、平台活动等" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="formVisible = false">取消</el-button>
        <el-button type="primary" @click="saveForm">保存</el-button>
      </template>
    </el-dialog>

    <!-- 详情抽屉 -->
    <el-drawer v-model="detailVisible" :title="detail ? `${detail.holding.name} · ${detail.holding.code}` : '持仓详情'" size="62%" destroy-on-close>
      <div v-loading="detailLoading">
        <template v-if="detail">
          <div class="detail-kpis">
            <div><span>本金</span><strong>{{ money(detail.holding.principal) }}</strong></div>
            <div>
              <span>持有份额<em v-if="detail.holding.shareBasis === 'cost'" class="basis-tag">定投</em></span>
              <strong>{{ detail.holding.shares ? detail.holding.shares.toFixed(4) : '—' }}</strong>
            </div>
            <div><span>当前余额</span><strong>{{ money(detail.holding.currentBalance) }}</strong></div>
            <div><span>累计收益</span><strong :class="profitClass(detail.holding.totalProfit)">{{ signed(detail.holding.totalProfit) }}</strong></div>
            <div><span>收益率</span><strong :class="profitClass(detail.holding.profitRate)">{{ pct(detail.holding.profitRate) }}</strong></div>
            <div><span>年化收益</span><strong :class="profitClass(detail.holding.annualizedRate)">{{ pct(detail.holding.annualizedRate) }}</strong></div>
            <div><span>持有天数</span><strong>{{ detail.holding.holdingDays }} 天</strong></div>
          </div>

          <el-card shadow="never" class="section-card">
            <template #header>
              <div class="flex items-center justify-between">
                <span>余额 / 累计收益走势</span>
                <el-button size="small" :icon="Plus" @click="openSnapshot">补录快照</el-button>
              </div>
            </template>
            <div v-if="detail.snapshots.length" class="detail-chart"><EChart :option="balanceOption" /></div>
            <el-empty v-else description="暂无历史快照" :image-size="60" />
          </el-card>

          <el-card shadow="never" class="section-card">
            <template #header>历史数据分析</template>
            <div class="analysis-grid">
              <div><span>样本区间</span><strong>{{ detail.analysis.startDate }} ~ {{ detail.analysis.endDate }}</strong></div>
              <div><span>年化波动率</span><strong>{{ pct(detail.analysis.annualizedVolatility) }}</strong></div>
              <div><span>最大回撤</span><strong class="profit-down">{{ pct(detail.analysis.maxDrawdown) }}</strong></div>
              <div><span>上涨日占比</span><strong>{{ pct(detail.analysis.winRate) }}</strong></div>
              <div><span>近 30 交易日</span><strong :class="profitClass(detail.analysis.recent30Return)">{{ pct(detail.analysis.recent30Return) }}</strong></div>
              <div><span>最佳 / 最差单日</span><strong>{{ pct(detail.analysis.bestDayReturn) }} / {{ pct(detail.analysis.worstDayReturn) }}</strong></div>
            </div>
            <ul class="observations">
              <li v-for="(item, i) in detail.analysis.observations" :key="i">{{ item }}</li>
            </ul>
          </el-card>

          <el-card shadow="never" class="section-card">
            <template #header>报告中心</template>
            <div class="report-actions">
              <el-input v-model="focus" placeholder="可选：本次分析关注点，如「回撤原因」「是否适合长期持有」" size="small" />
              <el-button size="small" :icon="Document" :loading="generating === 'data'" :disabled="!!generating" @click="doGenerate(false)">
                {{ generating === 'data' ? '生成中…' : '生成数据报告' }}
              </el-button>
              <el-button size="small" type="primary" :icon="MagicStick" :loading="generating === 'ai'" :disabled="!!generating" @click="doGenerate(true)">
                {{ generating === 'ai' ? '分析中…' : 'AI 深度分析' }}
              </el-button>
            </div>
            <div v-if="generating" class="report-progress" role="status">
              {{ generating === 'ai' ? 'AI 正在分析持仓数据，最长约 60 秒；期间请勿重复点击。' : '正在生成数据报告…' }}
            </div>
            <div v-if="reports.length" class="report-list">
              <div v-for="r in reports" :key="r.id" class="report-row">
                <div class="min-w-0 flex-1">
                  <div class="font-medium truncate">{{ r.title }}</div>
                  <div class="text-xs text-[var(--el-text-color-secondary)]">
                    {{ r.kind === 'ai' ? 'AI 深度分析' : '数据报告' }} · {{ dateTime(r.createdAt) }}
                  </div>
                </div>
                <el-button link :icon="View" @click="openReport(r)">查看</el-button>
                <el-button link :icon="Download" @click="downloadReport(r)">下载</el-button>
                <el-button link type="danger" :icon="Delete" @click="doDeleteReport(r)" />
              </div>
            </div>
            <el-empty v-else description="还没有报告，点上方按钮生成" :image-size="60" />
          </el-card>

          <el-card shadow="never" class="section-card">
            <template #header>历史快照</template>
            <el-table :data="[...detail.snapshots].reverse()" size="small" max-height="260" stripe>
              <el-table-column prop="date" label="日期" width="112" />
              <el-table-column label="余额" align="right">
                <template #default="{ row }: { row: Snapshot }">{{ money(row.balance) }}</template>
              </el-table-column>
              <el-table-column label="净值" align="right" width="92">
                <template #default="{ row }: { row: Snapshot }">{{ row.nav ? row.nav.toFixed(4) : '—' }}</template>
              </el-table-column>
              <el-table-column label="当日收益" align="right">
                <template #default="{ row }: { row: Snapshot }"><span :class="profitClass(row.dailyProfit)">{{ signed(row.dailyProfit) }}</span></template>
              </el-table-column>
              <el-table-column label="来源" width="86">
                <template #default="{ row }: { row: Snapshot }">{{ row.source === 'provider' ? '自动' : '人工' }}</template>
              </el-table-column>
            </el-table>
          </el-card>
        </template>
      </div>
    </el-drawer>

    <!-- 补录快照 -->
    <el-dialog v-model="snapshotVisible" title="补录某日余额" width="420px">
      <el-form :model="snapshotForm" label-width="80px" :size="size">
        <el-form-item label="日期">
          <el-date-picker v-model="snapshotForm.date" type="date" value-format="YYYY-MM-DD" style="width: 100%" />
        </el-form-item>
        <el-form-item label="余额">
          <el-input-number v-model="snapshotForm.balance" :min="0.01" :precision="2" style="width: 100%" />
        </el-form-item>
        <el-form-item label="净值">
          <el-input-number v-model="snapshotForm.nav" :min="0" :precision="4" style="width: 100%" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="snapshotVisible = false">取消</el-button>
        <el-button type="primary" @click="saveSnapshot">保存并重算</el-button>
      </template>
    </el-dialog>

    <!-- 报告全文 -->
    <el-dialog v-model="reportViewing" :title="reportViewing?.title || '报告'" width="70%" top="6vh">
      <div class="report-toolbar">
        <el-radio-group v-model="reportMode" size="small">
          <el-radio-button value="preview">预览</el-radio-button>
          <el-radio-button value="source">源码</el-radio-button>
        </el-radio-group>
      </div>
      <div v-if="reportMode === 'preview'" class="report-content report-preview" v-html="reportHtml" />
      <pre v-else class="report-content">{{ reportViewing?.content }}</pre>
      <template #footer>
        <el-button @click="reportViewing = null">关闭</el-button>
        <el-button v-if="reportViewing" type="primary" :icon="Download" @click="downloadReport(reportViewing)">下载 Markdown</el-button>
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

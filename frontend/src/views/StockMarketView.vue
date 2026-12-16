<script setup lang="ts">
/**
 * 股票市场页：按交易所 / 市场板块 / 行业浏览全市场在市 A 股。
 * 页内提供「清单」与「行业图谱」双视图，共享同一套点击式筛选状态。
 * 清单来自后端本地缓存，检索与排序都在本地完成；只有手动刷新才访问行情接口。
 * 「加入持仓」只预填表单，实际写入仍由用户确认；「关注清单」只存代码，不发奖励。
 */
import { computed, onMounted, ref, watch } from 'vue'
import type { EChartsCoreOption } from 'echarts/core'
import { ElMessage } from 'element-plus'
import { ArrowLeft, Plus, Refresh, Search, Star, StarFilled } from '@element-plus/icons-vue'

import {
  listStocks,
  loadIndustryStocks,
  loadStockDetail,
  loadStockIndustries,
  loadStockMarketOverview,
  loadWatchlist,
  prefillForHolding,
  refreshStocks,
  setWatch,
} from '@/api/stockMarket'
import { useDraftsStore } from '@/stores/drafts'
import { useInvestHandoffStore } from '@/stores/investHandoff'
import { useNavigationStore } from '@/stores/navigation'
import { useTabsStore } from '@/stores/tabs'
import {
  CAP_TIERS,
  MOVE_TIERS,
  SORT_OPTIONS,
  changeColor,
} from '@/utils/stock-market'
import EChart from '@/components/baili-work/EChart.vue'
import {
  STOCK_BOARDS,
  STOCK_EXCHANGES,
  STOCK_INDUSTRY_UNKNOWN,
  STOCK_INDUSTRY_UNKNOWN_LABEL,
  STOCK_VIEW_KEY,
  type StockIndustryGroup,
  type StockMarketListResult,
  type StockMarketOverview,
  type StockRow,
} from '@/types/stockMarket'

const drafts = useDraftsStore()
const handoff = useInvestHandoffStore()
const navigation = useNavigationStore()
const tabs = useTabsStore()

type ViewMode = 'list' | 'atlas'

const view = ref<ViewMode>('list')
const overview = ref<StockMarketOverview | null>(null)
const rows = ref<StockRow[]>([])
const industries = ref<StockIndustryGroup[]>([])
const atlasRows = ref<StockRow[]>([])
const drillIndustry = ref('')
const total = ref(0)
const exchange = ref(drafts.stockMarketFilter?.exchange ?? 'all')
const board = ref(drafts.stockMarketFilter?.board ?? 'all')
const industry = ref(drafts.stockMarketFilter?.industry ?? 'all')
const capTier = ref('all')
const moveTier = ref('all')
const keyword = ref(drafts.stockMarketFilter?.keyword ?? '')
const sortBy = ref('code')
const onlyWatched = ref(drafts.stockMarketFilter?.onlyWatched ?? false)

watch([exchange, board, industry, keyword, onlyWatched], ([ex, bd, ind, kw, ow]) => {
  drafts.saveStockMarketFilter({ exchange: ex, board: bd, industry: ind, keyword: kw, onlyWatched: ow })
})
const page = ref(1)
const pageSize = ref(50)
const loading = ref(false)
const refreshing = ref(false)
const atlasLoading = ref(false)
const error = ref('')
const notice = ref('')
const watchedCodes = ref<Set<string>>(new Set())
const detailVisible = ref(false)
const detail = ref<StockRow | null>(null)
const detailLoading = ref(false)

const boardsForExchange = computed(() =>
  STOCK_BOARDS.filter((b) => !b.exchange || b.exchange === exchange.value),
)

const industryOptions = computed(() => [
  { key: 'all', label: '全部行业' },
  ...industries.value.map((group) => ({
    key: group.name === STOCK_INDUSTRY_UNKNOWN_LABEL ? STOCK_INDUSTRY_UNKNOWN : group.name,
    label: group.name,
  })),
])

const cacheTime = computed(() => {
  const ts = Number(overview.value?.fetchedAt || 0)
  return ts > 0 ? new Date(ts * 1000).toLocaleString('zh-CN', { hour12: false }) : '尚未加载'
})

const staleQuote = computed(() => {
  const ts = Number(overview.value?.fetchedAt || 0)
  if (ts <= 0) return false
  return new Date(ts * 1000).toDateString() !== new Date().toDateString()
})

// 旧版本缓存只有代码/名称/价格，扩展字段全为 0；此时应提示补齐而不是让用户猜「—」。
const fieldsMissing = computed(() => {
  const sample = rows.value.length ? rows.value : detail.value ? [detail.value] : []
  if (!sample.length) return false
  return !sample.some((r) =>
    r.marketCap > 0 || r.pe > 0 || r.pb > 0 || r.amount > 0 || r.turnover > 0 ||
    r.listedAt > 0 || !!r.industry,
  )
})

const detailFieldsMissing = computed(() => {
  const r = detail.value
  if (!r) return false
  return !(r.marketCap > 0 || r.pe > 0 || r.pb > 0 || r.amount > 0 ||
    r.turnover > 0 || r.listedAt > 0 || !!r.industry)
})

function price(v: number): string {
  return v > 0 ? v.toFixed(2) : '—'
}

function change(v: number): string {
  return v !== 0 ? `${v > 0 ? '+' : ''}${v.toFixed(2)}%` : '—'
}

function changeClass(v: number): string {
  if (v > 0) return 'stock-up'
  if (v < 0) return 'stock-down'
  return ''
}

function boardName(key: string): string {
  return STOCK_BOARDS.find((b) => b.key === key)?.name ?? key
}

function bigNumber(v: number): string {
  if (!v || v <= 0) return '—'
  if (v >= 1e12) return `${(v / 1e12).toFixed(2)} 万亿`
  if (v >= 1e8) return `${(v / 1e8).toFixed(1)} 亿`
  if (v >= 1e4) return `${(v / 1e4).toFixed(1)} 万`
  return String(Math.round(v))
}

function listedDate(v: number): string {
  const text = String(v || '')
  if (text.length !== 8) return '—'
  return `${text.slice(0, 4)}-${text.slice(4, 6)}-${text.slice(6)}`
}

function industryFilterKey(name: string): string {
  return name === STOCK_INDUSTRY_UNKNOWN_LABEL ? STOCK_INDUSTRY_UNKNOWN : name
}

async function load(): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    const result: StockMarketListResult = await listStocks(
      exchange.value, board.value, industry.value, capTier.value, moveTier.value,
      keyword.value, sortBy.value, onlyWatched.value, page.value, pageSize.value,
    )
    rows.value = result.rows
    total.value = result.total
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
  } finally {
    loading.value = false
  }
}

async function loadIndustries(): Promise<void> {
  try {
    industries.value = await loadStockIndustries(exchange.value, board.value, onlyWatched.value)
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
  }
}

async function loadAtlas(): Promise<void> {
  if (!drillIndustry.value) {
    atlasRows.value = []
    return
  }
  atlasLoading.value = true
  try {
    atlasRows.value = await loadIndustryStocks(
      industryFilterKey(drillIndustry.value), exchange.value, board.value, onlyWatched.value, 500,
    )
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
  } finally {
    atlasLoading.value = false
  }
}

async function loadOverview(): Promise<void> {
  try {
    overview.value = await loadStockMarketOverview()
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
  }
}

async function refresh(): Promise<void> {
  refreshing.value = true
  notice.value = ''
  error.value = ''
  try {
    const result = await refreshStocks()
    notice.value = result.message || `已更新 ${result.total} 只股票（${new Date(result.fetchedAt * 1000).toLocaleString('zh-CN', { hour12: false })}）`
    await loadOverview()
    await loadIndustries()
    await load()
    await loadAtlas()
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
  } finally {
    refreshing.value = false
  }
}

async function syncDetail(code: string): Promise<void> {
  // 实时查本地缓存，避免详情沿用列表里可能过期的行对象。
  detailLoading.value = true
  try {
    const fresh = await loadStockDetail(code)
    if (detail.value?.code === code) detail.value = fresh
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
  } finally {
    detailLoading.value = false
  }
}

async function refreshFromDetail(): Promise<void> {
  if (!detail.value) return
  const code = detail.value.code
  detailVisible.value = false
  await refresh()
  // 刷新后重新打开该股详情，确保展示的是最新缓存快照。
  detailVisible.value = true
  await syncDetail(code)
}

async function addToHolding(row: StockRow): Promise<void> {
  try {
    const prefill = await prefillForHolding(row.code)
    handoff.setPrefill(prefill)
    const node = navigation.findByViewKey('invest-ledger')
    if (node) tabs.openFromNode(node, '投资管理')
    else tabs.activate('invest-ledger')
    detailVisible.value = false
    ElMessage.success(`已预填「${row.name}」，请在持仓表单确认本金等信息`)
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : String(err))
  }
}

function openDetail(row: StockRow): void {
  // 先用列表行占位，再实时查库覆盖（库里可能已有刷新补齐的扩展字段）。
  detail.value = { ...row }
  detailVisible.value = true
  void syncDetail(row.code)
}

async function toggleWatch(row: StockRow): Promise<void> {
  const next = !row.watched
  try {
    await setWatch(row.code, next)
    row.watched = next
    if (detail.value?.code === row.code) detail.value.watched = next
    const codes = new Set(watchedCodes.value)
    if (next) codes.add(row.code)
    else codes.delete(row.code)
    watchedCodes.value = codes
    if (onlyWatched.value || view.value === 'atlas') {
      await loadIndustries()
      await load()
      await loadAtlas()
    }
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : String(err))
  }
}

function drillInto(name: string): void {
  drillIndustry.value = name
  industry.value = industryFilterKey(name)
  void loadAtlas()
}

function backToIndustries(): void {
  drillIndustry.value = ''
  industry.value = 'all'
  void loadAtlas()
}

const atlasOption = computed<EChartsCoreOption>(() => {
  const data = drillIndustry.value
    ? atlasRows.value.map((row) => ({
        name: `${row.code} ${row.name}`,
        code: row.code,
        value: Math.max(row.marketCap, 1),
        itemStyle: { color: changeColor(row.changePct) },
      }))
    : industries.value.map((group) => ({
        name: group.name,
        value: group.count,
        itemStyle: { color: changeColor(group.avgChange) },
      }))
  return {
    animationDuration: 320,
    tooltip: {
      trigger: 'item',
      formatter: (params: any) => {
        if (drillIndustry.value) {
          const row = atlasRows.value.find((item) => item.code === params?.data?.code)
          return row ? `${row.name}（${row.code}）<br/>总市值 ${bigNumber(row.marketCap)}<br/>涨跌 ${change(row.changePct)}` : ''
        }
        const group = industries.value.find((item) => item.name === params?.name)
        return group ? `${group.name}<br/>${group.count} 只股票<br/>平均涨跌 ${change(group.avgChange)}` : ''
      },
    },
    series: [
      {
        type: 'treemap',
        roam: false,
        nodeClick: false,
        breadcrumb: { show: false },
        left: 4, right: 4, top: 4, bottom: 4,
        label: {
          show: true,
          formatter: (params: any) => params?.name || '',
          color: '#ffffff',
          fontSize: 12,
          overflow: 'truncate',
          textBorderColor: 'rgba(0, 0, 0, 0.45)',
          textBorderWidth: 2,
        },
        itemStyle: { borderColor: 'rgba(127, 127, 127, 0.35)', borderWidth: 1, gapWidth: 2 },
        levels: [
          { itemStyle: { borderWidth: 3, gapWidth: 4 } },
          { itemStyle: { borderWidth: 1, gapWidth: 2 } },
        ],
        data,
      },
    ],
  } as EChartsCoreOption
})

function onChartClick(params: unknown): void {
  const data = (params as { data?: { code?: string; name?: string } } | null)?.data
  if (!data) return
  if (drillIndustry.value) {
    const row = atlasRows.value.find((item) => item.code === data.code)
    if (row) openDetail(row)
  } else if (typeof data.name === 'string') {
    drillInto(data.name)
  }
}

watch(exchange, () => {
  board.value = 'all'
  industry.value = 'all'
  drillIndustry.value = ''
  page.value = 1
})
watch(industry, (value) => {
  if (view.value !== 'atlas') return
  drillIndustry.value = value === 'all' ? '' : (value === STOCK_INDUSTRY_UNKNOWN ? STOCK_INDUSTRY_UNKNOWN_LABEL : value)
  void loadAtlas()
})
watch([board, capTier, moveTier, keyword, sortBy, onlyWatched], () => {
  page.value = 1
  drillIndustry.value = ''
  void loadAtlas()
})
watch([page, exchange, board, industry, capTier, moveTier, keyword, sortBy, onlyWatched], () => {
  void load()
  if (view.value === 'atlas') void loadIndustries()
})
watch([view, drillIndustry], () => {
  localStorage.setItem(STOCK_VIEW_KEY, view.value)
  if (view.value === 'atlas') void loadAtlas()
})

onMounted(async () => {
  try {
    const saved = localStorage.getItem(STOCK_VIEW_KEY)
    if (saved === 'atlas' || saved === 'list') view.value = saved
  } catch {
    // 预览模式禁用存储时维持默认清单视图
  }
  try {
    watchedCodes.value = new Set(await loadWatchlist())
  } catch {
    watchedCodes.value = new Set()
  }
  await loadOverview()
  await loadIndustries()
  await load()
  await loadAtlas()
})
</script>

<template>
  <div class="stock-market-page">
    <div class="page-head">
      <div>
        <h2>股票市场</h2>
        <p class="sub">上交所 · 深交所 · 北交所全部在市 A 股，按交易所、板块与行业分类，点击即可浏览。</p>
      </div>
      <div class="head-actions">
        <div class="view-switch" aria-label="浏览视图">
          <button type="button" :class="{ active: view === 'list' }" @click="view = 'list'">清单</button>
          <button type="button" :class="{ active: view === 'atlas' }" @click="view = 'atlas'">行业图谱</button>
        </div>
        <el-button :icon="Refresh" :loading="refreshing" @click="refresh">刷新股票清单</el-button>
      </div>
    </div>

    <el-alert v-if="error" type="error" :closable="false" show-icon class="mb-4">{{ error }}</el-alert>
    <el-alert v-if="notice" type="info" :closable="true" show-icon class="mb-4" @close="notice = ''">{{ notice }}</el-alert>
    <el-alert v-if="staleQuote" type="warning" :closable="false" show-icon class="mb-4">
      行情时间不是当日，当前排行与分类基于上次缓存；请点击「刷新股票清单」补齐。
    </el-alert>

    <template v-if="overview && overview.hasCache">
      <div class="exchange-grid">
        <button
          v-for="item in STOCK_EXCHANGES"
          :key="item.key"
          type="button"
          class="exchange-card"
          :class="{ 'is-active': exchange === item.key }"
          @click="exchange = item.key"
        >
          <span class="exchange-name">{{ item.name }}</span>
          <strong>{{ item.key === 'all' ? overview.total : (overview.exchanges.find((e) => e.key === item.key)?.count ?? 0) }}</strong>
          <span class="exchange-unit">只股票</span>
        </button>
      </div>

      <div class="cache-line">
        <span>行情时间：{{ cacheTime }}</span>
        <span class="cache-hint">检索与排序只读取本地缓存；关注清单只存代码，不缓存价格。</span>
      </div>
      <el-alert v-if="fieldsMissing" type="warning" :closable="false" show-icon class="mb-4">
        当前缓存由旧版本生成，行业 / 市值 / PE 等扩展字段尚未补齐，因此显示为「—」。请点击「刷新股票清单」更新（不会自动联网）。
      </el-alert>

      <el-card shadow="never" class="filter-card">
        <div class="filter-row">
          <el-select v-model="industry" size="small" class="industry-select" aria-label="行业">
            <el-option v-for="item in industryOptions" :key="item.key" :label="item.label" :value="item.key" />
          </el-select>
          <el-select v-model="board" size="small" class="board-select" aria-label="市场板块">
            <el-option v-for="item in boardsForExchange" :key="item.key" :label="item.name" :value="item.key" />
          </el-select>
          <el-input
            v-model="keyword"
            size="small"
            class="search-input"
            :prefix-icon="Search"
            placeholder="搜索代码 / 名称 / 行业"
            clearable
          />
          <el-select v-model="sortBy" size="small" class="sort-select" aria-label="排序方式">
            <el-option v-for="item in SORT_OPTIONS" :key="item.key" :label="item.label" :value="item.key" />
          </el-select>
        </div>
        <div class="filter-row chip-row">
          <span class="chip-label">市值</span>
          <button
            v-for="item in CAP_TIERS"
            :key="item.key"
            type="button"
            class="chip"
            :class="{ active: capTier === item.key }"
            @click="capTier = item.key"
          >{{ item.label }}</button>
          <span class="chip-divider" />
          <span class="chip-label">涨跌</span>
          <button
            v-for="item in MOVE_TIERS"
            :key="item.key"
            type="button"
            class="chip"
            :class="{ active: moveTier === item.key }"
            @click="moveTier = item.key"
          >{{ item.label }}</button>
          <span class="chip-divider" />
          <button type="button" class="chip watch-chip" :class="{ active: onlyWatched }" @click="onlyWatched = !onlyWatched">
            <el-icon><StarFilled v-if="onlyWatched" /><Star v-else /></el-icon>
            只看关注
          </button>
        </div>
      </el-card>

      <el-card v-if="view === 'list'" shadow="never" class="list-card">
        <template #header>
          <div class="list-toolbar">
            <span class="result-count">共 {{ total }} 只 · 点击任意行查看详情</span>
            <span class="list-hint">涨红跌绿 · 星标加入关注清单</span>
          </div>
        </template>

        <el-table
          :data="rows"
          v-loading="loading"
          size="small"
          stripe
          row-key="code"
          class="stock-table"
          @row-click="openDetail"
        >
          <el-table-column prop="code" label="代码" width="100" />
          <el-table-column label="名称" min-width="140" show-overflow-tooltip>
            <template #default="{ row }: { row: StockRow }">
              <span class="stock-name">{{ row.name }}</span>
            </template>
          </el-table-column>
          <el-table-column label="行业" width="120" show-overflow-tooltip>
            <template #default="{ row }: { row: StockRow }">{{ row.industry || STOCK_INDUSTRY_UNKNOWN_LABEL }}</template>
          </el-table-column>
          <el-table-column label="板块" width="130">
            <template #default="{ row }: { row: StockRow }">{{ boardName(row.board) }}</template>
          </el-table-column>
          <el-table-column label="最新价" width="100" align="right">
            <template #default="{ row }: { row: StockRow }">{{ price(row.price) }}</template>
          </el-table-column>
          <el-table-column label="涨跌幅" width="100" align="right">
            <template #default="{ row }: { row: StockRow }">
              <span :class="changeClass(row.changePct)">{{ change(row.changePct) }}</span>
            </template>
          </el-table-column>
          <el-table-column label="总市值" width="110" align="right">
            <template #default="{ row }: { row: StockRow }">{{ bigNumber(row.marketCap) }}</template>
          </el-table-column>
          <el-table-column label="换手" width="90" align="right">
            <template #default="{ row }: { row: StockRow }">{{ row.turnover > 0 ? `${row.turnover.toFixed(2)}%` : '—' }}</template>
          </el-table-column>
          <el-table-column label="关注" width="70" align="center">
            <template #default="{ row }: { row: StockRow }">
              <el-button link :type="row.watched ? 'warning' : 'info'" size="small" @click.stop="toggleWatch(row)">
                <el-icon><StarFilled v-if="row.watched" /><Star v-else /></el-icon>
              </el-button>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="105" align="right">
            <template #default="{ row }: { row: StockRow }">
              <el-button link type="primary" size="small" :icon="Plus" @click.stop="addToHolding(row)">加入持仓</el-button>
            </template>
          </el-table-column>
        </el-table>

        <div class="pager">
          <el-pagination
            v-model:current-page="page"
            v-model:page-size="pageSize"
            :total="total"
            :page-sizes="[20, 50, 100, 200]"
            layout="total, sizes, prev, pager, next"
            background
            small
          />
        </div>
      </el-card>

      <el-card v-else shadow="never" class="atlas-card">
        <template #header>
          <div class="list-toolbar">
            <div class="atlas-crumb">
              <button type="button" class="crumb-link" @click="backToIndustries">行业总览</button>
              <template v-if="drillIndustry">
                <span class="crumb-sep">/</span>
                <span class="crumb-current">{{ drillIndustry }}</span>
              </template>
            </div>
            <span class="list-hint">
              {{ drillIndustry ? `显示 ${atlasRows.length} 只 · 点击方块查看详情` : `显示 ${industries.length} 个行业 · 点击行业下钻` }}
            </span>
          </div>
        </template>
        <div v-loading="atlasLoading" class="atlas-canvas">
          <EChart v-if="drillIndustry ? atlasRows.length > 0 : industries.length > 0" :option="atlasOption" @chart-click="onChartClick" />
          <el-empty v-else description="当前筛选条件下没有可展示的股票" />
        </div>
        <div class="atlas-legend">
          <span><i class="legend-dot up" />上涨</span>
          <span><i class="legend-dot down" />下跌</span>
          <span>
            {{ drillIndustry ? '方块大小 = 总市值' : '方块大小 = 股票数' }} · 颜色深浅 = 涨跌幅
          </span>
        </div>
      </el-card>
    </template>

    <el-card v-else shadow="never" class="empty-card">
      <el-empty description="股票清单尚未加载，点击右上角「刷新股票清单」首次拉取。">
        <el-button type="primary" :loading="refreshing" :icon="Refresh" @click="refresh">首次加载</el-button>
      </el-empty>
    </el-card>

    <el-drawer v-model="detailVisible" size="420px" :title="detail ? `${detail.name} ${detail.code}` : '股票详情'">
      <div v-if="detail" class="detail-body">
        <div class="detail-tags">
          <span class="detail-tag">{{ detail.industry || STOCK_INDUSTRY_UNKNOWN_LABEL }}</span>
          <span class="detail-tag">{{ boardName(detail.board) }}</span>
          <span class="detail-tag">{{ STOCK_EXCHANGES.find((e) => e.key === detail?.exchange)?.name ?? detail?.exchange }}</span>
        </div>
        <div class="detail-price">
          <strong>{{ price(detail.price) }}</strong>
          <span :class="changeClass(detail.changePct)">{{ change(detail.changePct) }}</span>
        </div>
        <div class="detail-grid">
          <div><span>总市值</span><strong>{{ bigNumber(detail.marketCap) }}</strong></div>
          <div><span>市盈率</span><strong>{{ detail.pe > 0 ? detail.pe.toFixed(2) : '—' }}</strong></div>
          <div><span>市净率</span><strong>{{ detail.pb > 0 ? detail.pb.toFixed(2) : '—' }}</strong></div>
          <div><span>成交额</span><strong>{{ bigNumber(detail.amount) }}</strong></div>
          <div><span>换手率</span><strong>{{ detail.turnover > 0 ? `${detail.turnover.toFixed(2)}%` : '—' }}</strong></div>
          <div><span>上市日期</span><strong>{{ listedDate(detail.listedAt) }}</strong></div>
        </div>
        <p class="detail-note">
          {{ detailFieldsMissing ? '当前缓存缺少行业 / 市值等扩展字段，可点「同步数据」拉取最新清单后查看。' : '' }}
          行情来自本地缓存快照，仅作浏览参考，不构成投资建议。
        </p>
        <div class="detail-actions">
          <el-button :icon="Refresh" :loading="refreshing || detailLoading" @click="refreshFromDetail">同步数据</el-button>
          <el-button type="primary" :icon="Plus" @click="addToHolding(detail)">加入持仓</el-button>
          <el-button :icon="detail.watched ? StarFilled : Star" @click="toggleWatch(detail)">
            {{ detail.watched ? '取消关注' : '加入关注' }}
          </el-button>
        </div>
      </div>
    </el-drawer>
  </div>
</template>

<style scoped>
.stock-market-page {
  height: 100%;
  overflow-y: auto;
  padding: 24px 30px 40px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.page-head { display: flex; align-items: flex-start; justify-content: space-between; gap: 16px; }
.page-head h2 { margin: 0; font-size: 20px; font-weight: 650; color: var(--c-strong); }
.page-head .sub { margin: 6px 0 0; font-size: 12px; color: var(--el-text-color-secondary); }
.head-actions { display: flex; align-items: center; gap: 8px; }
.view-switch {
  display: inline-flex; padding: 3px; gap: 2px; border-radius: 10px;
  background: var(--el-fill-color-light); border: 1px solid var(--el-border-color-lighter);
}
.view-switch button {
  border: 0; background: transparent; cursor: pointer; padding: 5px 14px; border-radius: 8px;
  color: var(--el-text-color-secondary); font-size: 12px;
}
.view-switch button.active { background: var(--el-bg-color); color: var(--c-strong); box-shadow: 0 1px 4px rgba(0, 0, 0, 0.12); }

.exchange-grid { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 12px; }
.exchange-card {
  display: flex; flex-direction: column; gap: 4px; align-items: flex-start;
  padding: 13px 15px; border: 1px solid var(--c-border); border-radius: 10px;
  background: var(--c-surface-2); box-shadow: var(--c-shadow-card); color: var(--c-text); cursor: pointer;
  transition: border-color 140ms ease, background-color 140ms ease;
}
.exchange-card:hover { border-color: var(--c-border-strong); }
.exchange-card.is-active { border-color: var(--el-color-primary); background: var(--c-surface-3); }
.exchange-name { font-size: 12px; color: var(--c-muted); }
.exchange-card strong { font-size: 22px; font-variant-numeric: tabular-nums; color: var(--c-strong); }
.exchange-unit { font-size: 11px; color: var(--c-muted); }

.cache-line { display: flex; flex-wrap: wrap; gap: 12px; font-size: 12px; color: var(--c-muted); }
.cache-hint { color: var(--c-placeholder); }
.filter-card { border-radius: 10px; }
/* Element Plus 默认给 .el-card__body 设了 overflow:auto，窄窗口下会出现横向滚动条；
   筛选条改为换行平铺，不需要滚动容器。 */
.filter-card :deep(.el-card__body) { overflow: visible; }
.filter-row { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; width: 100%; min-width: 0; }
.filter-row + .filter-row { margin-top: 10px; }
.industry-select { width: 150px; }
.board-select { width: 140px; }
.search-input { width: 220px; }
.sort-select { width: 125px; }
.chip-row { gap: 6px; width: 100%; min-width: 0; }
.chip-label { font-size: 12px; color: var(--el-text-color-secondary); margin-right: 2px; }
.chip-divider { width: 1px; height: 16px; background: var(--el-border-color-lighter); margin: 0 6px; }
.chip {
  display: inline-flex; flex: 0 0 auto; align-items: center; gap: 4px; white-space: nowrap;
  border: 1px solid var(--el-border-color-lighter);
  background: var(--el-bg-color); color: var(--el-text-color-regular); border-radius: 999px;
  padding: 4px 11px; font-size: 12px; cursor: pointer; transition: all 160ms ease;
}
.chip:hover { border-color: var(--el-color-primary-light-5); }
.chip.active { color: var(--el-color-primary); border-color: var(--el-color-primary); background: var(--el-fill-color-light); }
.watch-chip.active { color: rgb(var(--ac-brand-400)); border-color: rgb(var(--ac-brand-500)); }

.list-card, .atlas-card { border-radius: 10px; }
.list-toolbar { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
.result-count { font-size: 12px; color: var(--el-text-color-secondary); }
.list-hint { font-size: 12px; color: var(--el-text-color-placeholder); }
.stock-name { font-weight: 550; color: var(--c-strong); cursor: pointer; }
.stock-up { color: var(--c-danger); font-variant-numeric: tabular-nums; }
.stock-down { color: var(--c-success); font-variant-numeric: tabular-nums; }
.pager { display: flex; justify-content: flex-end; margin-top: 14px; }
.empty-card { border-radius: 14px; }

.atlas-canvas { height: 560px; width: 100%; }
.atlas-crumb { display: flex; align-items: center; gap: 8px; font-size: 13px; }
.crumb-link { border: 0; background: transparent; cursor: pointer; color: var(--el-color-primary); padding: 0; font-size: 13px; }
.crumb-sep { color: var(--el-text-color-placeholder); }
.crumb-current { color: var(--c-strong); font-weight: 600; }
.atlas-legend { display: flex; flex-wrap: wrap; gap: 16px; margin-top: 12px; font-size: 12px; color: var(--el-text-color-secondary); }
.atlas-legend span { display: inline-flex; align-items: center; gap: 5px; }
.legend-dot { width: 10px; height: 10px; border-radius: 3px; display: inline-block; }
.legend-dot.up { background: var(--c-danger); }
.legend-dot.down { background: var(--c-success); }

.detail-tags { display: flex; flex-wrap: wrap; gap: 8px; }
.detail-tag { padding: 3px 9px; border-radius: 999px; background: var(--el-fill-color-light); color: var(--el-text-color-secondary); font-size: 12px; }
.detail-price { display: flex; align-items: baseline; gap: 12px; margin: 18px 0; }
.detail-price strong { font-size: 30px; color: var(--c-strong); font-variant-numeric: tabular-nums; }
.detail-price span { font-size: 16px; }
.detail-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 12px; }
.detail-grid > div {
  display: flex; flex-direction: column; gap: 5px; padding: 12px 14px; border-radius: 12px;
  background: var(--el-fill-color-light);
}
.detail-grid span { font-size: 11px; color: var(--el-text-color-secondary); }
.detail-grid strong { font-size: 15px; color: var(--c-strong); font-variant-numeric: tabular-nums; }
.detail-note { margin: 18px 0; font-size: 12px; color: var(--el-text-color-placeholder); }
.detail-actions { display: flex; gap: 10px; }

@media (max-width: 1100px) {
  .exchange-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .filter-row { width: 100%; }
  .atlas-canvas { height: 460px; }
}
</style>

<script setup lang="ts">
/**
 * 全市场选股清单子视图（重构原列表页）：
 * - 交易所 KPI 卡片 + 行业/板块/市值档/涨跌区间/排序/关键词/只看关注/只看持仓/隐藏无行情退市股（默认开启）
 * - 默认按成交额降序（amount-desc）展示活跃标的，告别退市空壳刷屏
 * - 表格标记「已持仓」微标，提供关注星标、快捷「AI 研报」与「加入持仓」入口，点击行直达个股研究台
 */
import { computed, onMounted, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import {
  MagicStick,
  Plus,
  Refresh,
  RefreshLeft,
  Search,
  Star,
  StarFilled,
  Wallet,
} from '@element-plus/icons-vue'

import {
  listStocks,
  loadStockIndustries,
  setWatch,
} from '@/api/stockMarket'
import { useDraftsStore } from '@/stores/drafts'
import {
  STOCK_BOARDS,
  STOCK_EXCHANGES,
  STOCK_INDUSTRY_UNKNOWN,
  STOCK_INDUSTRY_UNKNOWN_LABEL,
  type StockIndustryGroup,
  type StockMarketOverview,
  type StockRow,
} from '@/types/stockMarket'
import {
  CAP_TIERS,
  MOVE_TIERS,
  SORT_OPTIONS,
  changeTone,
  formatAmount,
  formatSignedPct,
} from '@/utils/stock-market'

// 列宽总预算 <= 1060px（1440×900 表格视口约 1114px），防止最右侧操作列被裁切或触发横向滚动条。
const TABLE_COL_WIDTHS = {
  code: 78,
  nameMin: 126,
  industry: 92,
  board: 86,
  price: 76,
  changePct: 80,
  pe: 66,
  marketCap: 84,
  amount: 84,
  turnover: 68,
  watch: 48,
  actions: 136,
} as const

const props = defineProps<{
  overview: StockMarketOverview | null
  refreshingFull: boolean
  externalMoveTier?: string
  externalMoveSeq?: number
  refreshSeq?: number
  watchSync?: { code: string; watched: boolean; seq: number } | null
}>()

const emit = defineEmits<{
  openStock: [code: string, rightTab?: 'ai' | 'news']
  addToHolding: [code: string]
  watchChanged: [code: string, watched: boolean]
  requestFullRefresh: []
}>()

const drafts = useDraftsStore()

const exchange = ref(drafts.stockMarketFilter?.exchange ?? 'all')
const board = ref(drafts.stockMarketFilter?.board ?? 'all')
const industry = ref(drafts.stockMarketFilter?.industry ?? 'all')
const capTier = ref('all')
const moveTier = ref(props.externalMoveTier || 'all')
const keyword = ref(drafts.stockMarketFilter?.keyword ?? '')
const sortBy = ref('amount-desc')
const onlyWatched = ref(drafts.stockMarketFilter?.onlyWatched ?? false)
const onlyPortfolio = ref(false)
const hideInactive = ref(true)

const page = ref(1)
const pageSize = ref(50)
const rows = ref<StockRow[]>([])
const total = ref(0)
const industries = ref<StockIndustryGroup[]>([])
const loading = ref(false)
const error = ref('')
let listSeq = 0

watch([exchange, board, industry, keyword, onlyWatched], ([ex, bd, ind, kw, ow]) => {
  drafts.saveStockMarketFilter({
    exchange: ex,
    board: bd,
    industry: ind,
    keyword: kw,
    onlyWatched: ow,
  })
})

const boardsForExchange = computed(() =>
  STOCK_BOARDS.filter((b) => !b.exchange || b.exchange === exchange.value),
)

const industryOptions = computed(() => [
  { key: 'all', label: '全部行业' },
  ...industries.value.map((group) => ({
    key: group.name === STOCK_INDUSTRY_UNKNOWN_LABEL ? STOCK_INDUSTRY_UNKNOWN : group.name,
    label: `${group.name} (${group.count})`,
  })),
])

const cacheTime = computed(() => {
  const ts = Number(props.overview?.fetchedAt || 0)
  return ts > 0 ? new Date(ts * 1000).toLocaleString('zh-CN', { hour12: false }) : '尚未加载'
})

const hasActiveFilters = computed(
  () =>
    exchange.value !== 'all' ||
    board.value !== 'all' ||
    industry.value !== 'all' ||
    capTier.value !== 'all' ||
    moveTier.value !== 'all' ||
    keyword.value.trim() !== '' ||
    onlyWatched.value ||
    onlyPortfolio.value ||
    !hideInactive.value ||
    sortBy.value !== 'amount-desc',
)

const fieldsMissing = computed(() => {
  if (!hideInactive.value || !rows.value.length) return false
  return !rows.value.some(
    (r) =>
      r.marketCap > 0 ||
      r.pe > 0 ||
      r.pb > 0 ||
      r.amount > 0 ||
      r.turnover > 0 ||
      r.listedAt > 0 ||
      Boolean(r.industry),
  )
})

function toneClass(v: number): string {
  const t = changeTone(v)
  if (t === 'up') return 'tone-up'
  if (t === 'down') return 'tone-down'
  return 'tone-flat'
}

function boardName(key: string): string {
  return STOCK_BOARDS.find((b) => b.key === key)?.name ?? key
}

function formatPrice(v: number): string {
  return v > 0 ? v.toFixed(2) : '—'
}

function resetFilters(): void {
  exchange.value = 'all'
  board.value = 'all'
  industry.value = 'all'
  capTier.value = 'all'
  moveTier.value = 'all'
  keyword.value = ''
  sortBy.value = 'amount-desc'
  onlyWatched.value = false
  onlyPortfolio.value = false
  hideInactive.value = true
  page.value = 1
}

async function loadList(): Promise<void> {
  const seq = ++listSeq
  loading.value = true
  error.value = ''
  try {
    const result = await listStocks(
      exchange.value,
      board.value,
      industry.value,
      capTier.value,
      moveTier.value,
      keyword.value,
      sortBy.value,
      onlyWatched.value,
      page.value,
      pageSize.value,
      hideInactive.value,
      onlyPortfolio.value,
    )
    if (seq !== listSeq) return
    rows.value = result.rows ?? []
    total.value = result.total ?? 0
  } catch (err) {
    if (seq !== listSeq) return
    error.value = err instanceof Error ? err.message : String(err)
  } finally {
    if (seq === listSeq) loading.value = false
  }
}

async function loadIndustries(): Promise<void> {
  try {
    industries.value = await loadStockIndustries(exchange.value, board.value, onlyWatched.value)
  } catch {
    // 行业筛选项降级为空，不影响列表主功能
  }
}

async function toggleWatch(row: StockRow): Promise<void> {
  const next = !row.watched
  try {
    await setWatch(row.code, next)
    row.watched = next
    emit('watchChanged', row.code, next)
    if (onlyWatched.value) {
      await loadIndustries()
      await loadList()
    }
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : String(err))
  }
}

watch(exchange, () => {
  board.value = 'all'
  industry.value = 'all'
  page.value = 1
  void loadIndustries()
})

watch([board, industry, capTier, moveTier, keyword, sortBy, onlyWatched, onlyPortfolio, hideInactive], () => {
  page.value = 1
})

watch([board, onlyWatched], () => {
  void loadIndustries()
})

watch(
  [
    page,
    pageSize,
    exchange,
    board,
    industry,
    capTier,
    moveTier,
    keyword,
    sortBy,
    onlyWatched,
    onlyPortfolio,
    hideInactive,
  ],
  () => {
    void loadList()
  },
)

watch(
  () => props.externalMoveSeq,
  () => {
    if (props.externalMoveSeq && props.externalMoveTier) {
      moveTier.value = props.externalMoveTier
      page.value = 1
    }
  },
)

watch(
  () => props.refreshSeq,
  () => {
    if (props.refreshSeq) {
      void loadIndustries()
      void loadList()
    }
  },
)

watch(
  () => props.watchSync?.seq,
  () => {
    const sync = props.watchSync
    if (!sync) return
    const target = rows.value.find((r) => r.code === sync.code)
    if (target) target.watched = sync.watched
    if (onlyWatched.value) void loadList()
  },
)

onMounted(() => {
  void loadIndustries()
  void loadList()
})
</script>

<template>
  <div class="screener-tab">
    <el-alert v-if="error" type="error" :closable="false" show-icon>{{ error }}</el-alert>

    <template v-if="overview && overview.hasCache">
      <!-- 交易所 KPI 卡片 -->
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
          <strong>
            {{
              item.key === 'all'
                ? overview.total
                : (overview.exchanges.find((e) => e.key === item.key)?.count ?? 0)
            }}
          </strong>
          <span class="exchange-unit">只股票</span>
        </button>
      </div>

      <div class="cache-line">
        <span>本地底表时间：{{ cacheTime }}</span>
        <span class="cache-hint">检索与排序全部在本地执行，默认隐藏无行情退市股并按成交额优先展示。</span>
      </div>

      <el-alert v-if="fieldsMissing" type="warning" :closable="false" show-icon>
        当前缓存由旧版本生成，行业 / 市值 / PE 等扩展字段尚未补齐。请点击顶栏「更新全量清单」补齐。
      </el-alert>

      <!-- 筛选面板 -->
      <section class="wb-card filter-panel">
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
          <button
            v-if="hasActiveFilters"
            type="button"
            class="reset-btn"
            @click="resetFilters"
          >
            <el-icon :size="12"><RefreshLeft /></el-icon>
            <span>重置</span>
          </button>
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
          >
            {{ item.label }}
          </button>

          <span class="chip-divider" />
          <span class="chip-label">涨跌</span>
          <button
            v-for="item in MOVE_TIERS"
            :key="item.key"
            type="button"
            class="chip"
            :class="{ active: moveTier === item.key }"
            @click="moveTier = item.key"
          >
            {{ item.label }}
          </button>

          <span class="chip-divider" />
          <button
            type="button"
            class="chip watch-chip"
            :class="{ active: onlyWatched }"
            @click="onlyWatched = !onlyWatched"
          >
            <el-icon><StarFilled v-if="onlyWatched" /><Star v-else /></el-icon>
            <span>只看关注</span>
          </button>
          <button
            type="button"
            class="chip portfolio-chip"
            :class="{ active: onlyPortfolio }"
            @click="onlyPortfolio = !onlyPortfolio"
          >
            <el-icon><Wallet /></el-icon>
            <span>只看持仓</span>
          </button>
          <button
            type="button"
            class="chip"
            :class="{ active: hideInactive }"
            title="隐藏价格与市值均为 0 的退市或停牌空壳标的"
            @click="hideInactive = !hideInactive"
          >
            <span>隐藏无行情退市股</span>
          </button>
        </div>
      </section>

      <!-- 全市场列表 -->
      <section class="wb-card list-panel">
        <header class="list-toolbar">
          <span class="result-count">共 <b>{{ total }}</b> 只 · 点击任意行打开全宽个股研究台</span>
          <span class="list-hint">涨红跌绿 · 快捷直达 AI 深度研报与持仓预填</span>
        </header>

        <el-table
          :data="rows"
          v-loading="loading"
          size="small"
          stripe
          row-key="code"
          class="stock-table"
          @row-click="(row: StockRow) => emit('openStock', row.code)"
        >
          <el-table-column prop="code" label="代码" :width="TABLE_COL_WIDTHS.code" />
          <el-table-column label="名称" :min-width="TABLE_COL_WIDTHS.nameMin" show-overflow-tooltip>
            <template #default="{ row }: { row: StockRow }">
              <div class="name-cell">
                <span class="stock-name">{{ row.name }}</span>
                <span v-if="row.inPortfolio" class="holding-badge">已持仓</span>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="行业" :width="TABLE_COL_WIDTHS.industry" show-overflow-tooltip>
            <template #default="{ row }: { row: StockRow }">
              <span class="muted-cell">{{ row.industry || STOCK_INDUSTRY_UNKNOWN_LABEL }}</span>
            </template>
          </el-table-column>
          <el-table-column label="板块" :width="TABLE_COL_WIDTHS.board" show-overflow-tooltip>
            <template #default="{ row }: { row: StockRow }">
              <span class="muted-cell">{{ boardName(row.board) }}</span>
            </template>
          </el-table-column>
          <el-table-column label="最新价" :width="TABLE_COL_WIDTHS.price" align="right">
            <template #default="{ row }: { row: StockRow }">
              <span class="tabular">{{ formatPrice(row.price) }}</span>
            </template>
          </el-table-column>
          <el-table-column label="涨跌幅" :width="TABLE_COL_WIDTHS.changePct" align="right">
            <template #default="{ row }: { row: StockRow }">
              <span class="tabular font-semibold" :class="toneClass(row.changePct)">
                {{ formatSignedPct(row.changePct) }}
              </span>
            </template>
          </el-table-column>
          <el-table-column label="市盈率" :width="TABLE_COL_WIDTHS.pe" align="right">
            <template #default="{ row }: { row: StockRow }">
              <span class="tabular">{{ row.pe > 0 ? row.pe.toFixed(1) : '—' }}</span>
            </template>
          </el-table-column>
          <el-table-column label="总市值" :width="TABLE_COL_WIDTHS.marketCap" align="right">
            <template #default="{ row }: { row: StockRow }">
              <span class="tabular">{{ formatAmount(row.marketCap) }}</span>
            </template>
          </el-table-column>
          <el-table-column label="成交额" :width="TABLE_COL_WIDTHS.amount" align="right">
            <template #default="{ row }: { row: StockRow }">
              <span class="tabular">{{ formatAmount(row.amount) }}</span>
            </template>
          </el-table-column>
          <el-table-column label="换手" :width="TABLE_COL_WIDTHS.turnover" align="right">
            <template #default="{ row }: { row: StockRow }">
              <span class="tabular">{{ row.turnover > 0 ? `${row.turnover.toFixed(2)}%` : '—' }}</span>
            </template>
          </el-table-column>
          <el-table-column label="关注" :width="TABLE_COL_WIDTHS.watch" align="center">
            <template #default="{ row }: { row: StockRow }">
              <el-button
                link
                :type="row.watched ? 'warning' : 'info'"
                size="small"
                :aria-label="row.watched ? '取消关注' : '加入关注'"
                @click.stop="toggleWatch(row)"
              >
                <el-icon><StarFilled v-if="row.watched" /><Star v-else /></el-icon>
              </el-button>
            </template>
          </el-table-column>
          <el-table-column label="操作" :width="TABLE_COL_WIDTHS.actions" align="right" fixed="right">
            <template #default="{ row }: { row: StockRow }">
              <div class="row-actions">
                <el-button
                  link
                  type="primary"
                  size="small"
                  :icon="MagicStick"
                  @click.stop="emit('openStock', row.code, 'ai')"
                >
                  AI 研报
                </el-button>
                <el-button
                  link
                  type="primary"
                  size="small"
                  :icon="Plus"
                  @click.stop="emit('addToHolding', row.code)"
                >
                  持仓
                </el-button>
              </div>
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
      </section>
    </template>

    <section v-else class="wb-card p-6">
      <el-empty description="本地全市场股票清单尚未加载，点击下方按钮首次拉取。">
        <el-button
          type="primary"
          :icon="Refresh"
          :loading="refreshingFull"
          @click="emit('requestFullRefresh')"
        >
          首次加载全量清单
        </el-button>
      </el-empty>
    </section>
  </div>
</template>

<style scoped>
.screener-tab {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.exchange-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 10px;
}
.exchange-card {
  display: flex;
  flex-direction: column;
  gap: 3px;
  align-items: flex-start;
  padding: 11px 14px;
  border: 1px solid var(--c-border);
  border-radius: 10px;
  background: var(--c-surface-2);
  box-shadow: var(--c-shadow-card);
  color: var(--c-text);
  cursor: pointer;
  transition: border-color 140ms ease, background-color 140ms ease;
}
.exchange-card:hover {
  border-color: var(--c-border-strong);
}
.exchange-card.is-active {
  border-color: rgb(var(--ac-brand-400));
  background: var(--c-surface-3);
}
.exchange-name {
  font-size: 11.5px;
  color: var(--c-muted);
}
.exchange-card strong {
  font-size: 20px;
  font-variant-numeric: tabular-nums;
  color: var(--c-strong);
  font-family: 'Cascadia Mono', Consolas, ui-monospace, monospace;
}
.exchange-unit {
  font-size: 11px;
  color: var(--c-placeholder);
}

.cache-line {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  font-size: 11.5px;
  color: var(--c-muted);
  font-variant-numeric: tabular-nums;
}
.cache-hint {
  color: var(--c-placeholder);
}

.filter-panel {
  padding: 12px 14px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.filter-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
.industry-select {
  width: 155px;
}
.board-select {
  width: 132px;
}
.search-input {
  width: 210px;
}
.sort-select {
  width: 122px;
}
.reset-btn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 4px 10px;
  border-radius: 7px;
  border: 1px solid var(--c-border);
  background: var(--c-surface);
  color: var(--c-secondary);
  font-size: 12px;
  cursor: pointer;
}
.reset-btn:hover {
  border-color: var(--c-border-strong);
  color: var(--c-strong);
}

.chip-row {
  gap: 6px;
}
.chip-label {
  font-size: 11.5px;
  color: var(--c-muted);
  margin-right: 2px;
}
.chip-divider {
  width: 1px;
  height: 15px;
  background: var(--c-divider);
  margin: 0 4px;
}
.chip {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  gap: 4px;
  white-space: nowrap;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface);
  color: var(--c-secondary);
  border-radius: 999px;
  padding: 3px 10px;
  font-size: 11.5px;
  cursor: pointer;
  transition: border-color 140ms ease, background-color 140ms ease, color 140ms ease;
}
.chip:hover {
  border-color: var(--c-border-strong);
  color: var(--c-strong);
}
.chip.active {
  color: rgb(var(--ac-brand-400));
  border-color: rgb(var(--ac-brand-400));
  background: rgba(240, 163, 42, 0.12);
  font-weight: 550;
}

.list-panel {
  padding: 12px 14px 14px;
}
.list-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 10px;
}
.result-count {
  font-size: 12px;
  color: var(--c-secondary);
}
.result-count b {
  color: var(--c-strong);
  font-variant-numeric: tabular-nums;
}
.list-hint {
  font-size: 11.5px;
  color: var(--c-placeholder);
}

.stock-table :deep(.el-table__body tr) {
  cursor: pointer;
}
.stock-table :deep(.el-table__cell .cell) {
  padding: 0 7px;
}
.name-cell {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  min-width: 0;
}
.stock-name {
  font-weight: 600;
  color: var(--c-strong);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.holding-badge {
  flex-shrink: 0;
  padding: 0 5px;
  border-radius: 4px;
  background: rgba(240, 163, 42, 0.16);
  color: rgb(var(--ac-brand-400));
  font-size: 10px;
  font-weight: 650;
}
.muted-cell {
  color: var(--c-secondary);
}
.tabular {
  font-variant-numeric: tabular-nums;
}
.row-actions {
  display: inline-flex;
  align-items: center;
  justify-content: flex-end;
  gap: 6px;
  white-space: nowrap;
}
.row-actions :deep(.el-button + .el-button) {
  margin-left: 0;
}

.tone-up {
  color: var(--c-danger);
}
.tone-down {
  color: var(--c-success);
}
.tone-flat {
  color: var(--c-muted);
}

.pager {
  display: flex;
  justify-content: flex-end;
  margin-top: 12px;
}

@media (max-width: 1020px) {
  .exchange-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>

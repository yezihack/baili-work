<script setup lang="ts">
/**
 * 股票市场页：按交易所与板块浏览全市场在市 A 股。
 * 清单来自后端本地缓存，检索与排序都在本地完成；只有手动刷新才访问行情接口。
 * 「加入持仓」只预填表单，实际写入仍由用户确认。
 */
import { computed, onMounted, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { Plus, Refresh, Search } from '@element-plus/icons-vue'

import {
  listStocks,
  loadStockMarketOverview,
  prefillForHolding,
  refreshStocks,
} from '@/api/stockMarket'
import { useInvestHandoffStore } from '@/stores/investHandoff'
import { useNavigationStore } from '@/stores/navigation'
import { useTabsStore } from '@/stores/tabs'
import {
  STOCK_BOARDS,
  STOCK_EXCHANGES,
  type StockMarketListResult,
  type StockMarketOverview,
  type StockRow,
} from '@/types/stockMarket'

const handoff = useInvestHandoffStore()
const navigation = useNavigationStore()
const tabs = useTabsStore()

const overview = ref<StockMarketOverview | null>(null)
const rows = ref<StockRow[]>([])
const total = ref(0)
const exchange = ref('all')
const board = ref('all')
const keyword = ref('')
const sortBy = ref('code')
const page = ref(1)
const pageSize = ref(50)
const loading = ref(false)
const refreshing = ref(false)
const error = ref('')
const notice = ref('')

const boardsForExchange = computed(() =>
  STOCK_BOARDS.filter((b) => !b.exchange || b.exchange === exchange.value),
)

const cacheTime = computed(() => {
  const ts = Number(overview.value?.fetchedAt || 0)
  return ts > 0 ? new Date(ts * 1000).toLocaleString('zh-CN', { hour12: false }) : '尚未加载'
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

async function load(): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    const result: StockMarketListResult = await listStocks(
      exchange.value, board.value, keyword.value, sortBy.value, page.value, pageSize.value,
    )
    rows.value = result.rows
    total.value = result.total
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
  } finally {
    loading.value = false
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
    await load()
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
  } finally {
    refreshing.value = false
  }
}

async function addToHolding(row: StockRow): Promise<void> {
  try {
    const prefill = await prefillForHolding(row.code)
    handoff.setPrefill(prefill)
    const node = navigation.findByViewKey('invest-ledger')
    if (node) tabs.openFromNode(node, '投资管理')
    else tabs.activate('invest-ledger')
    ElMessage.success(`已预填「${row.name}」，请在持仓表单确认本金等信息`)
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : String(err))
  }
}

watch(exchange, () => {
  board.value = 'all'
  page.value = 1
})
watch([board, keyword, sortBy], () => {
  page.value = 1
})
watch([page, exchange, board, keyword, sortBy], () => {
  void load()
})

onMounted(async () => {
  await loadOverview()
  await load()
})
</script>

<template>
  <div class="stock-market-page">
    <div class="page-head">
      <div>
        <h2>股票市场</h2>
        <p class="sub">上交所 · 深交所 · 北交所全部在市 A 股，按交易所与板块分类浏览。</p>
      </div>
      <div class="head-actions">
        <el-button :icon="Refresh" :loading="refreshing" @click="refresh">刷新股票清单</el-button>
      </div>
    </div>

    <el-alert v-if="error" type="error" :closable="false" show-icon class="mb-4">{{ error }}</el-alert>
    <el-alert v-if="notice" type="info" :closable="true" show-icon class="mb-4" @close="notice = ''">{{ notice }}</el-alert>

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
        <span>缓存时间：{{ cacheTime }}</span>
        <span class="cache-hint">检索与排序只读取本地缓存，行情价格存在刷新间隔。</span>
      </div>

      <el-card shadow="never" class="list-card">
        <template #header>
          <div class="list-toolbar">
            <div class="toolbar-left">
              <el-select v-model="board" size="small" class="board-select" aria-label="市场板块">
                <el-option
                  v-for="item in boardsForExchange"
                  :key="item.key"
                  :label="item.name"
                  :value="item.key"
                />
              </el-select>
              <el-input
                v-model="keyword"
                size="small"
                class="search-input"
                :prefix-icon="Search"
                placeholder="搜索代码或名称"
                clearable
              />
              <el-select v-model="sortBy" size="small" class="sort-select" aria-label="排序方式">
                <el-option label="代码升序" value="code" />
                <el-option label="名称升序" value="name" />
                <el-option label="涨幅优先" value="change-desc" />
                <el-option label="跌幅优先" value="change-asc" />
                <el-option label="价格优先" value="price-desc" />
              </el-select>
            </div>
            <span class="result-count">共 {{ total }} 只</span>
          </div>
        </template>

        <el-table
          :data="rows"
          v-loading="loading"
          size="small"
          stripe
          row-key="code"
          class="stock-table"
        >
          <el-table-column prop="code" label="代码" width="110" />
          <el-table-column label="名称" min-width="180">
            <template #default="{ row }: { row: StockRow }">
              <span class="stock-name">{{ row.name }}</span>
            </template>
          </el-table-column>
          <el-table-column label="板块" width="140">
            <template #default="{ row }: { row: StockRow }">{{ boardName(row.board) }}</template>
          </el-table-column>
          <el-table-column label="最新价" width="110" align="right">
            <template #default="{ row }: { row: StockRow }">{{ price(row.price) }}</template>
          </el-table-column>
          <el-table-column label="涨跌幅" width="110" align="right">
            <template #default="{ row }: { row: StockRow }">
              <span :class="changeClass(row.changePct)">{{ change(row.changePct) }}</span>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="120" align="right">
            <template #default="{ row }: { row: StockRow }">
              <el-button link type="primary" size="small" :icon="Plus" @click="addToHolding(row)">加入持仓</el-button>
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
    </template>

    <el-card v-else shadow="never" class="empty-card">
      <el-empty description="股票清单尚未加载，点击右上角「刷新股票清单」首次拉取。">
        <el-button type="primary" :loading="refreshing" :icon="Refresh" @click="refresh">首次加载</el-button>
      </el-empty>
    </el-card>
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
.head-actions { display: flex; gap: 8px; }

.exchange-grid { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 12px; }
.exchange-card {
  display: flex; flex-direction: column; gap: 4px; align-items: flex-start;
  padding: 14px 16px; border: 1px solid var(--el-border-color-lighter); border-radius: 14px;
  background: var(--el-bg-color); color: var(--el-text-color-primary); cursor: pointer;
  transition: border-color 160ms ease, background-color 160ms ease, transform 160ms ease;
}
.exchange-card:hover { transform: translateY(-2px); border-color: var(--el-color-primary-light-5); }
.exchange-card.is-active { border-color: var(--el-color-primary); background: var(--el-fill-color-light); }
.exchange-name { font-size: 12px; color: var(--el-text-color-secondary); }
.exchange-card strong { font-size: 24px; font-variant-numeric: tabular-nums; color: var(--c-strong); }
.exchange-unit { font-size: 11px; color: var(--el-text-color-secondary); }

.cache-line { display: flex; flex-wrap: wrap; gap: 12px; font-size: 12px; color: var(--el-text-color-secondary); }
.cache-hint { color: var(--el-text-color-placeholder); }
.list-card { border-radius: 14px; }
.list-toolbar { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
.toolbar-left { display: flex; flex-wrap: wrap; gap: 8px; }
.board-select { width: 150px; }
.search-input { width: 220px; }
.sort-select { width: 130px; }
.result-count { font-size: 12px; color: var(--el-text-color-secondary); }
.stock-name { font-weight: 550; color: var(--c-strong); }
.stock-up { color: var(--c-danger); font-variant-numeric: tabular-nums; }
.stock-down { color: var(--c-success); font-variant-numeric: tabular-nums; }
.pager { display: flex; justify-content: flex-end; margin-top: 14px; }
.empty-card { border-radius: 14px; }

@media (max-width: 1100px) {
  .exchange-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .toolbar-left { width: 100%; }
}
</style>

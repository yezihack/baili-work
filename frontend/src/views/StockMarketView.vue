<script setup lang="ts">
/**
 * 股票市场与投研工作台主容器：
 * - 顶栏：标题 + 实时交易状态徽章（交易中/已休市）+ 5 枚分段子标签 + 盘中自动刷新开关（60s，仅交易时段 & 活跃标签 & 非详情态生效）+ 刷新动态 + 更新全量清单
 * - 挂载秒开晴雨表与关注清单；若本地全量底表为空或非当日，后台异步静默补齐，不阻塞首屏
 * - 消费 investHandoff（来自仪表盘或持仓管理页的直达研究台 / 子视图请求）
 * - 点击任意个股平滑切入全宽 StockDetailDesk；5 子视图通过 v-show 保留筛选、分页与滚动位置
 */
import { computed, nextTick, onActivated, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { Close, Loading, Refresh, RefreshRight } from '@element-plus/icons-vue'

import {
  listPolicyDigests,
  loadMarketBarometer,
  loadMarketNews,
  loadMarketSectors,
  loadStockMarketOverview,
  loadWatchlist,
  prefillForHolding,
  refreshStocks,
} from '@/api/stockMarket'
import { openWorkbenchView } from '@/api/workbench'
import StockAIHistoryTab from '@/components/stock/StockAIHistoryTab.vue'
import StockBarometerTab from '@/components/stock/StockBarometerTab.vue'
import StockDetailDesk from '@/components/stock/StockDetailDesk.vue'
import StockNewsTab from '@/components/stock/StockNewsTab.vue'
import StockScreenerTab from '@/components/stock/StockScreenerTab.vue'
import StockSectorsTab from '@/components/stock/StockSectorsTab.vue'
import { useTabActive } from '@/composables/useTabActive'
import { getDateLocale, useI18n } from '@/i18n'
import { useInvestHandoffStore } from '@/stores/investHandoff'
import { useTabsStore } from '@/stores/tabs'
import {
  STOCK_TABS,
  type MarketBarometer,
  type NewsCategory,
  type NewsFeedResult,
  type PolicyDigest,
  type SectorItem,
  type SectorOverview,
  type SectorType,
  type StockMarketOverview,
  type StockTabKey,
} from '@/types/stockMarket'
import { isCNTradingSession } from '@/utils/stock-market'

const AUTO_REFRESH_STORAGE_KEY = 'bailiwork.stock-market.auto-refresh'
const ACTIVE_TAB_STORAGE_KEY = 'bailiwork.stock-market.active-tab'
const AUTO_REFRESH_MS = 60_000

const handoff = useInvestHandoffStore()
const tabsStore = useTabsStore()
const { t } = useI18n()

const pageEl = ref<HTMLDivElement | null>(null)
let savedScrollTop = 0

// ---------------------------------------------------------------------------
// 子视图导航 & 页内全宽研究台状态
// ---------------------------------------------------------------------------
const activeTab = ref<StockTabKey>('barometer')
const visitedTabs = reactive<Record<StockTabKey, boolean>>({
  barometer: true,
  sectors: false,
  news: false,
  screener: false,
  'ai-history': false,
})

const activeStockCode = ref('')
const activeAnalysisId = ref<number | undefined>(undefined)
const activeRightTab = ref<'ai' | 'news' | undefined>(undefined)

// 跨子视图联动传参
const screenerMoveTier = ref('all')
const screenerMoveSeq = ref(0)
const screenerRefreshSeq = ref(0)
const historyRefreshSeq = ref(0)
const watchSync = ref<{ code: string; watched: boolean; seq: number } | null>(null)
let watchSeqCounter = 0

const sectorFocusType = ref<SectorType | undefined>(undefined)
const sectorFocusKey = ref('')
const sectorFocusName = ref('')
const sectorFocusSeq = ref(0)

// ---------------------------------------------------------------------------
// 分层数据状态（晴雨表 / 板块 / 快讯与解读 / 全量底表）
// ---------------------------------------------------------------------------
const overview = ref<StockMarketOverview | null>(null)
const watchedCodes = ref<Set<string>>(new Set())

const barometer = ref<MarketBarometer | null>(null)
const barometerLoading = ref(false)
const barometerError = ref('')

const sectors = ref<SectorOverview | null>(null)
const sectorsLoading = ref(false)
const sectorsError = ref('')

const newsResult = ref<NewsFeedResult | null>(null)
const newsLoading = ref(false)
const newsError = ref('')
const lastNewsCategory = ref<NewsCategory>('all')
const lastNewsHighlight = ref(false)

const digests = ref<PolicyDigest[]>([])
const digestsLoading = ref(false)

const refreshingDynamic = ref(false)
const refreshingFull = ref(false)
const bgSyncBanner = ref('')
const noticeBanner = ref('')

// ---------------------------------------------------------------------------
// 交易时段与盘中 60s 自动轮询
// ---------------------------------------------------------------------------
const autoRefresh = ref(true)
const clockTick = ref(Date.now())
let pollTimer: number | null = null
let disposed = false

const isTradingSession = computed<boolean>(() => {
  // 依赖 clockTick 以在跨 9:15/15:05 边界时自动更新
  void clockTick.value
  if (typeof barometer.value?.isTradingSession === 'boolean') {
    return barometer.value.isTradingSession
  }
  return isCNTradingSession()
})

const tabActive = useTabActive((active) => {
  if (active) {
    clockTick.value = Date.now()
    consumeHandoff()
  }
})

watch(autoRefresh, (val) => {
  try {
    localStorage.setItem(AUTO_REFRESH_STORAGE_KEY, val ? '1' : '0')
  } catch {
    // 忽略存储受限场景
  }
})

watch(activeTab, (tab) => {
  visitedTabs[tab] = true
  try {
    localStorage.setItem(ACTIVE_TAB_STORAGE_KEY, tab)
  } catch {
    // 忽略存储受限场景
  }
  void ensureTabData(tab)
})

// ---------------------------------------------------------------------------
// 数据加载方法
// ---------------------------------------------------------------------------
async function fetchBarometer(force = false): Promise<void> {
  if (barometerLoading.value && !force) return
  barometerLoading.value = true
  barometerError.value = ''
  try {
    const res = await loadMarketBarometer(force)
    if (disposed) return
    barometer.value = res
  } catch (err) {
    if (disposed) return
    barometerError.value = err instanceof Error ? err.message : String(err)
  } finally {
    if (!disposed) barometerLoading.value = false
  }
}

async function fetchSectors(force = false): Promise<void> {
  if (sectorsLoading.value && !force) return
  sectorsLoading.value = true
  sectorsError.value = ''
  try {
    const res = await loadMarketSectors(force)
    if (disposed) return
    sectors.value = res
  } catch (err) {
    if (disposed) return
    sectorsError.value = err instanceof Error ? err.message : String(err)
  } finally {
    if (!disposed) sectorsLoading.value = false
  }
}

async function fetchNews(
  cat: NewsCategory = lastNewsCategory.value,
  highlight = lastNewsHighlight.value,
  force = false,
): Promise<void> {
  lastNewsCategory.value = cat
  lastNewsHighlight.value = highlight
  newsLoading.value = true
  newsError.value = ''
  try {
    const res = await loadMarketNews(cat, highlight, force)
    if (disposed) return
    newsResult.value = res
  } catch (err) {
    if (disposed) return
    newsError.value = err instanceof Error ? err.message : String(err)
  } finally {
    if (!disposed) newsLoading.value = false
  }
}

async function fetchDigests(): Promise<void> {
  digestsLoading.value = true
  try {
    const res = await listPolicyDigests(30)
    if (disposed) return
    digests.value = res ?? []
  } catch {
    // 历史政策解读加载失败不影响主快讯流
  } finally {
    if (!disposed) digestsLoading.value = false
  }
}

async function fetchOverview(): Promise<StockMarketOverview | null> {
  try {
    const res = await loadStockMarketOverview()
    if (disposed) return null
    overview.value = res
    return res
  } catch {
    return null
  }
}

async function ensureTabData(tab: StockTabKey): Promise<void> {
  if (tab === 'barometer' && !barometer.value) {
    await fetchBarometer(false)
  } else if (tab === 'sectors' && !sectors.value) {
    await fetchSectors(false)
  } else if (tab === 'news') {
    if (!newsResult.value) void fetchNews(lastNewsCategory.value, lastNewsHighlight.value, false)
    if (!digests.value.length) void fetchDigests()
  } else if (tab === 'screener' && !overview.value) {
    await fetchOverview()
  } else if (tab === 'ai-history') {
    historyRefreshSeq.value += 1
  }
}

async function refreshDynamicNow(): Promise<void> {
  if (refreshingDynamic.value) return
  refreshingDynamic.value = true
  try {
    if (activeTab.value === 'barometer') {
      await fetchBarometer(true)
    } else if (activeTab.value === 'sectors') {
      await fetchSectors(true)
    } else if (activeTab.value === 'news') {
      await Promise.all([
        fetchNews(lastNewsCategory.value, lastNewsHighlight.value, true),
        fetchDigests(),
      ])
    } else if (activeTab.value === 'screener') {
      await fetchOverview()
      screenerRefreshSeq.value += 1
    } else if (activeTab.value === 'ai-history') {
      historyRefreshSeq.value += 1
    }
    clockTick.value = Date.now()
  } finally {
    if (!disposed) refreshingDynamic.value = false
  }
}

async function runFullRefresh(silent = false): Promise<void> {
  if (refreshingFull.value) return
  refreshingFull.value = true
  if (silent) {
    bgSyncBanner.value = t('stock.intel.bgSyncBanner')
  } else {
    noticeBanner.value = ''
  }
  try {
    const result = await refreshStocks()
    if (disposed) return
    await fetchOverview()
    screenerRefreshSeq.value += 1
    // 若晴雨表已加载，全量清单更新后轻刷新一次晴雨表让 7 档涨跌分布同步
    if (barometer.value) void fetchBarometer(false)
    if (silent) {
      bgSyncBanner.value = ''
    } else {
      noticeBanner.value =
        result.message ||
        t('stock.refresh.done', {
          count: result.total,
          time: new Date(result.fetchedAt * 1000).toLocaleTimeString(getDateLocale(), { hour12: false }),
        })
    }
  } catch (err) {
    if (disposed) return
    const msg = err instanceof Error ? err.message : String(err)
    if (silent) {
      bgSyncBanner.value = ''
    } else {
      ElMessage.error(`更新全量清单失败：${msg}`)
    }
  } finally {
    if (!disposed) refreshingFull.value = false
  }
}

function isOverviewStale(ov: StockMarketOverview | null): boolean {
  if (!ov || !ov.hasCache || !ov.fetchedAt) return true
  return new Date(ov.fetchedAt * 1000).toDateString() !== new Date().toDateString()
}

// ---------------------------------------------------------------------------
// 个股研究台切换 & 跨页交接（保留原 5 子视图滚动与筛选状态）
// ---------------------------------------------------------------------------
function openDetailDesk(
  code: string,
  options?: { analysisId?: number; rightTab?: 'ai' | 'news' },
): void {
  const clean = code.trim()
  if (!clean) return
  if (!activeStockCode.value && pageEl.value) {
    savedScrollTop = pageEl.value.scrollTop
  }
  activeAnalysisId.value = options?.analysisId
  activeRightTab.value = options?.rightTab
  activeStockCode.value = clean
  void nextTick(() => {
    if (pageEl.value) pageEl.value.scrollTop = 0
  })
}

function closeDetailDesk(): void {
  activeStockCode.value = ''
  activeAnalysisId.value = undefined
  activeRightTab.value = undefined
  historyRefreshSeq.value += 1
  void nextTick(() => {
    if (pageEl.value) pageEl.value.scrollTop = savedScrollTop
  })
}

async function handleAddToHolding(code: string): Promise<void> {
  try {
    const prefill = await prefillForHolding(code)
    handoff.setPrefill(prefill)
    if (!openWorkbenchView('invest-ledger')) {
      tabsStore.activate('invest-ledger')
    }
    ElMessage.success(t('stock.toast.prefilled', { name: prefill.name }))
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : String(err))
  }
}

function handleWatchChanged(code: string, watched: boolean): void {
  const next = new Set(watchedCodes.value)
  if (watched) next.add(code)
  else next.delete(code)
  watchedCodes.value = next
  watchSync.value = { code, watched, seq: ++watchSeqCounter }
}

function handleJumpScreener(moveTier: string): void {
  screenerMoveTier.value = moveTier || 'all'
  screenerMoveSeq.value += 1
  activeTab.value = 'screener'
}

function handleJumpSector(sectorType: SectorType, sector: SectorItem): void {
  sectorFocusType.value = sectorType
  sectorFocusKey.value = sector.code
  sectorFocusName.value = sector.name
  sectorFocusSeq.value += 1
  activeTab.value = 'sectors'
}

function handleJumpSectorsTab(sectorType: SectorType): void {
  sectorFocusType.value = sectorType
  sectorFocusKey.value = ''
  sectorFocusName.value = ''
  sectorFocusSeq.value += 1
  activeTab.value = 'sectors'
}

function handleJumpSectorByName(sectorName: string): void {
  sectorFocusType.value = undefined
  sectorFocusKey.value = ''
  sectorFocusName.value = sectorName
  sectorFocusSeq.value += 1
  activeTab.value = 'sectors'
}

function consumeHandoff(): void {
  const stockReq = handoff.takeOpenStock()
  if (stockReq) {
    if (stockReq.tab) {
      activeTab.value = stockReq.tab
      visitedTabs[stockReq.tab] = true
    }
    openDetailDesk(stockReq.code, {
      analysisId: stockReq.analysisId,
      rightTab: stockReq.rightTab,
    })
    return
  }
  const tabReq = handoff.takeOpenTab()
  if (tabReq) {
    if (activeStockCode.value) closeDetailDesk()
    activeTab.value = tabReq
    visitedTabs[tabReq] = true
    void ensureTabData(tabReq)
  }
}

watch(
  () => handoff.openStockRequest,
  (req) => {
    if (req) consumeHandoff()
  },
)

watch(
  () => handoff.targetTab,
  (tab) => {
    if (tab) consumeHandoff()
  },
)

// ---------------------------------------------------------------------------
// 生命周期：首屏秒开晴雨表 + 后台补齐底表 + 盘中自动轮询定时器
// ---------------------------------------------------------------------------
onMounted(async () => {
  try {
    const savedAuto = localStorage.getItem(AUTO_REFRESH_STORAGE_KEY)
    if (savedAuto === '0') autoRefresh.value = false
    const savedTab = localStorage.getItem(ACTIVE_TAB_STORAGE_KEY) as StockTabKey | null
    if (savedTab && STOCK_TABS.some((t) => t.key === savedTab)) {
      activeTab.value = savedTab
      visitedTabs[savedTab] = true
    }
  } catch {
    // 忽略预览模式禁用存储
  }

  // 优先消费来自仪表盘或持仓页的直达交接
  consumeHandoff()

  // 首屏并行加载：晴雨表（<1s）+ 关注清单 + 底表概览
  const [, ov] = await Promise.all([
    fetchBarometer(false),
    fetchOverview(),
    loadWatchlist()
      .then((codes) => {
        if (!disposed) watchedCodes.value = new Set(codes)
      })
      .catch(() => {
        if (!disposed) watchedCodes.value = new Set()
      }),
  ])

  if (activeTab.value !== 'barometer') {
    void ensureTabData(activeTab.value)
  }

  // 本地全量底表为空或非当日时，后台静默异步补齐，绝不阻塞晴雨表展示
  if (!disposed && isOverviewStale(ov)) {
    void runFullRefresh(true)
  }

  // 60s 盘中自动刷新定时器（仅在 开启自动刷新 && 交易时段 && 标签页活跃 && 未处于个股研究台 时触发）
  pollTimer = window.setInterval(() => {
    clockTick.value = Date.now()
    if (!autoRefresh.value || !isTradingSession.value || !tabActive.value || activeStockCode.value) {
      return
    }
    if (activeTab.value === 'barometer') {
      void fetchBarometer(true)
    } else if (activeTab.value === 'sectors') {
      void fetchSectors(true)
    } else if (activeTab.value === 'news') {
      void fetchNews(lastNewsCategory.value, lastNewsHighlight.value, true)
    }
  }, AUTO_REFRESH_MS)
})

onActivated(() => {
  clockTick.value = Date.now()
  consumeHandoff()
})

onBeforeUnmount(() => {
  disposed = true
  if (pollTimer !== null) {
    window.clearInterval(pollTimer)
    pollTimer = null
  }
})
</script>

<template>
  <div ref="pageEl" class="stock-market-page" :class="{ 'is-detail': Boolean(activeStockCode) }">
    <!-- 5 子视图主工作区（进入个股研究台时通过 v-show 隐藏以完整保留筛选、分页与状态） -->
    <div v-show="!activeStockCode" class="market-workspace">
      <!-- 顶栏 -->
      <header class="market-topbar">
        <div class="topbar-main">
          <div class="title-block">
            <div class="title-line">
              <h1>{{ t('stock.title') }}</h1>
              <span
                class="session-badge"
                :class="isTradingSession ? 'is-live' : 'is-closed'"
                :title="isTradingSession ? t('stock.intel.sessionLiveTip') : t('stock.intel.sessionClosedTip')"
              >
                <i class="session-dot" />
                <span>{{ isTradingSession ? t('stock.intel.sessionLive') : t('stock.intel.sessionClosed') }}</span>
              </span>
            </div>
            <p class="sub">
              {{ t('stock.intel.subtitle') }}
            </p>
          </div>

          <div class="topbar-actions">
            <label
              class="auto-refresh-control"
              :title="t('stock.intel.autoRefreshTip')"
            >
              <span class="auto-label">{{ t('stock.intel.autoRefresh') }}</span>
              <el-switch v-model="autoRefresh" size="small" />
            </label>

            <el-button
              size="small"
              :icon="Refresh"
              :loading="refreshingDynamic"
              @click="refreshDynamicNow"
            >
              {{ t('stock.intel.refreshDynamic') }}
            </el-button>

            <el-button
              size="small"
              :icon="RefreshRight"
              :loading="refreshingFull"
              @click="runFullRefresh(false)"
            >
              {{ t('stock.intel.refreshFull') }}
            </el-button>
          </div>
        </div>

        <!-- 5 枚分段子标签 -->
        <nav class="sub-tabs" role="tablist" :aria-label="t('stock.view.ariaLabel')">
          <button
            v-for="tab in STOCK_TABS"
            :key="tab.key"
            type="button"
            role="tab"
            class="sub-tab-btn"
            :aria-selected="activeTab === tab.key"
            :class="{ active: activeTab === tab.key }"
            @click="activeTab = tab.key"
          >
            {{ t(`stock.tab.${tab.key}`) }}
          </button>
        </nav>
      </header>

      <!-- 非阻塞后台补齐状态条 / 操作反馈条 -->
      <div v-if="bgSyncBanner" class="bg-sync-banner">
        <el-icon class="is-loading sync-icon"><Loading /></el-icon>
        <span>{{ bgSyncBanner }}</span>
      </div>

      <div v-if="noticeBanner" class="notice-banner">
        <span>{{ noticeBanner }}</span>
        <button type="button" class="banner-close" :aria-label="t('common.close')" @click="noticeBanner = ''">
          <el-icon :size="12"><Close /></el-icon>
        </button>
      </div>

      <!-- 5 子视图内容区（首次访问后保持挂载，切回不丢状态） -->
      <div class="tab-stage">
        <StockBarometerTab
          v-if="visitedTabs.barometer"
          v-show="activeTab === 'barometer'"
          :barometer="barometer"
          :loading="barometerLoading"
          :error="barometerError"
          @open-stock="(code) => openDetailDesk(code)"
          @jump-screener="handleJumpScreener"
          @jump-sector="handleJumpSector"
          @jump-sectors-tab="handleJumpSectorsTab"
          @refresh="fetchBarometer(true)"
        />

        <StockSectorsTab
          v-if="visitedTabs.sectors"
          v-show="activeTab === 'sectors'"
          :overview="sectors"
          :loading="sectorsLoading"
          :error="sectorsError"
          :focus-type="sectorFocusType"
          :focus-key="sectorFocusKey"
          :focus-name="sectorFocusName"
          :focus-seq="sectorFocusSeq"
          @open-stock="(code, rightTab) => openDetailDesk(code, { rightTab })"
          @refresh="fetchSectors(true)"
        />

        <StockNewsTab
          v-if="visitedTabs.news"
          v-show="activeTab === 'news'"
          :news-result="newsResult"
          :news-loading="newsLoading"
          :news-error="newsError"
          :digests="digests"
          :digests-loading="digestsLoading"
          @open-stock="(code) => openDetailDesk(code)"
          @jump-sector-name="handleJumpSectorByName"
          @refresh-news="(cat, hl, force) => fetchNews(cat, hl, force)"
          @digests-changed="(next) => (digests = next)"
        />

        <StockScreenerTab
          v-if="visitedTabs.screener"
          v-show="activeTab === 'screener'"
          :overview="overview"
          :refreshing-full="refreshingFull"
          :external-move-tier="screenerMoveTier"
          :external-move-seq="screenerMoveSeq"
          :refresh-seq="screenerRefreshSeq"
          :watch-sync="watchSync"
          @open-stock="(code, rightTab) => openDetailDesk(code, { rightTab })"
          @add-to-holding="handleAddToHolding"
          @watch-changed="handleWatchChanged"
          @request-full-refresh="runFullRefresh(false)"
        />

        <StockAIHistoryTab
          v-if="visitedTabs['ai-history']"
          v-show="activeTab === 'ai-history'"
          :refresh-seq="historyRefreshSeq"
          @open-analysis="(code, analysisId) => openDetailDesk(code, { analysisId, rightTab: 'ai' })"
          @jump-screener="activeTab = 'screener'"
        />
      </div>
    </div>

    <!-- 页内全宽「个股研究台」 -->
    <StockDetailDesk
      v-if="activeStockCode"
      :code="activeStockCode"
      :initial-analysis-id="activeAnalysisId"
      :initial-right-tab="activeRightTab"
      @back="closeDetailDesk"
      @open-stock="(code) => openDetailDesk(code)"
      @add-to-holding="handleAddToHolding"
      @watch-changed="handleWatchChanged"
    />
  </div>
</template>

<style scoped>
.stock-market-page {
  height: 100%;
  overflow-y: auto;
  padding: 20px 26px 36px;
}
/* 进入全宽个股研究台时去掉顶部外边距，让研究台吸顶栏紧贴滚容器顶部，杜绝滚动内容从缝隙透出。 */
.stock-market-page.is-detail {
  padding-top: 0;
}

.market-workspace {
  display: flex;
  flex-direction: column;
  gap: 14px;
  max-width: 1640px;
  margin: 0 auto;
}

.market-topbar {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.topbar-main {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
}

.title-block {
  min-width: 0;
}
.title-line {
  display: flex;
  align-items: center;
  gap: 10px;
}
.title-line h1 {
  margin: 0;
  font-size: 20px;
  font-weight: 650;
  letter-spacing: -0.015em;
  color: var(--c-strong);
}
.sub {
  margin: 5px 0 0;
  font-size: 12px;
  color: var(--c-muted);
}

.session-badge {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 2px 9px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 600;
  border: 1px solid var(--c-border-soft);
}
.session-badge.is-live {
  background: rgba(240, 85, 107, 0.12);
  border-color: rgba(240, 85, 107, 0.3);
  color: var(--c-danger);
}
.session-badge.is-closed {
  background: var(--c-fill);
  color: var(--c-muted);
}
.session-dot {
  width: 6px;
  height: 6px;
  border-radius: 999px;
  background: currentColor;
}
.session-badge.is-live .session-dot {
  animation: pulse-dot 1.8s ease-in-out infinite;
}

@keyframes pulse-dot {
  0%,
  100% {
    opacity: 1;
  }
  50% {
    opacity: 0.35;
  }
}

.topbar-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.auto-refresh-control {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  padding: 3px 10px;
  border-radius: 8px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface-2);
  cursor: pointer;
}
.auto-label {
  font-size: 11.5px;
  color: var(--c-secondary);
  user-select: none;
}

.sub-tabs {
  display: inline-flex;
  flex-wrap: wrap;
  align-self: flex-start;
  padding: 3px;
  gap: 2px;
  border-radius: 10px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface-3);
}
.sub-tab-btn {
  padding: 6px 15px;
  border: 0;
  border-radius: 7px;
  background: transparent;
  color: var(--c-muted);
  font-size: 12.5px;
  font-weight: 500;
  cursor: pointer;
  transition: background-color 140ms ease, color 140ms ease;
}
.sub-tab-btn:hover {
  color: var(--c-strong);
}
.sub-tab-btn.active {
  background: var(--c-elevated);
  color: var(--c-strong);
  font-weight: 650;
  box-shadow: var(--c-shadow-card);
}

.bg-sync-banner {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 7px 12px;
  border-radius: 9px;
  border: 1px solid rgba(240, 163, 42, 0.28);
  background: rgba(240, 163, 42, 0.08);
  color: var(--c-secondary);
  font-size: 12px;
}
.sync-icon {
  color: rgb(var(--ac-brand-400));
}

.notice-banner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 7px 12px;
  border-radius: 9px;
  border: 1px solid var(--c-border);
  background: var(--c-surface-2);
  color: var(--c-secondary);
  font-size: 12px;
}
.banner-close {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  border: 0;
  border-radius: 5px;
  background: transparent;
  color: var(--c-muted);
  cursor: pointer;
}
.banner-close:hover {
  background: var(--c-hover);
  color: var(--c-strong);
}

.tab-stage {
  min-width: 0;
}

@media (max-width: 900px) {
  .stock-market-page {
    padding: 14px 14px 28px;
  }
  .stock-market-page.is-detail {
    padding-top: 0;
  }
}
</style>

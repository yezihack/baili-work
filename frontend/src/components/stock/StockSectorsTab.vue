<script setup lang="ts">
/**
 * 板块轮动与升级图谱子视图：
 * - 支持「行业板块 / 概念题材」与「排行视图 / 热力图谱」双维度切换
 * - 排行视图：左栏涨跌幅排行（领涨/领跌切换），右栏主力资金流排行（净流入/净流出切换）
 * - 热力图谱：升级版 ECharts Treemap，支持按「涨跌幅 / 主力净流入」着色、按「成交额 / 成分股家数」映射方块大小
 * - 任意点击板块即加载并展示成分股明细面板，点击任意个股直达个股研究台
 */
import { computed, ref, watch } from 'vue'
import type { EChartsCoreOption } from 'echarts/core'
import { Close, DataAnalysis, Grid, List, Refresh, Search, WarningFilled } from '@element-plus/icons-vue'

import { loadSectorStocks } from '@/api/stockMarket'
import EChart from '@/components/baili-work/EChart.vue'
import type { SectorItem, SectorOverview, SectorType, StockRow } from '@/types/stockMarket'
import { useChartColors } from '@/utils/chartColors'
import {
  changeColor,
  changeTone,
  formatAmount,
  formatSignedAmount,
  formatSignedPct,
  inflowColor,
} from '@/utils/stock-market'

type DisplayMode = 'ranking' | 'treemap'
type ColorMode = 'change' | 'inflow'
type SizeMode = 'amount' | 'count'

interface TreemapClickPayload {
  data?: {
    sectorCode?: string
    sectorName?: string
  }
}

interface TreemapTooltipPayload {
  data?: {
    sectorCode?: string
    sectorName?: string
  }
}

const props = defineProps<{
  overview: SectorOverview | null
  loading: boolean
  error: string
  focusType?: SectorType
  focusKey?: string
  focusName?: string
  focusSeq?: number
}>()

const emit = defineEmits<{
  openStock: [code: string, rightTab?: 'ai' | 'news']
  refresh: []
}>()

const colors = useChartColors()

const sectorType = ref<SectorType>('industry')
const displayMode = ref<DisplayMode>('ranking')
const changeDir = ref<'up' | 'down'>('up')
const inflowDir = ref<'in' | 'out'>('in')
const colorMode = ref<ColorMode>('change')
const sizeMode = ref<SizeMode>('amount')
const keyword = ref('')

const selectedSector = ref<SectorItem | null>(null)
const constituents = ref<StockRow[]>([])
const constituentsLoading = ref(false)
const constituentsError = ref('')
let loadSeq = 0

const rawList = computed<SectorItem[]>(() => {
  if (!props.overview) return []
  return sectorType.value === 'industry' ? (props.overview.industries ?? []) : (props.overview.concepts ?? [])
})

const filteredList = computed<SectorItem[]>(() => {
  const kw = keyword.value.trim().toLowerCase()
  if (!kw) return rawList.value
  return rawList.value.filter(
    (s) =>
      s.name.toLowerCase().includes(kw) ||
      s.leadName.toLowerCase().includes(kw) ||
      s.leadCode.toLowerCase().includes(kw),
  )
})

const changeRanked = computed<SectorItem[]>(() => {
  const arr = [...filteredList.value]
  arr.sort((a, b) =>
    changeDir.value === 'up'
      ? b.changePct - a.changePct || b.netInflow - a.netInflow
      : a.changePct - b.changePct || a.netInflow - b.netInflow,
  )
  return arr.slice(0, 30)
})

const inflowRanked = computed<SectorItem[]>(() => {
  const arr = [...filteredList.value]
  arr.sort((a, b) =>
    inflowDir.value === 'in'
      ? b.netInflow - a.netInflow || b.changePct - a.changePct
      : a.netInflow - b.netInflow || a.changePct - b.changePct,
  )
  return arr.slice(0, 30)
})

const maxAbsChange = computed(() =>
  Math.max(1, ...changeRanked.value.map((s) => Math.abs(s.changePct))),
)

const maxAbsInflow = computed(() =>
  Math.max(1e8, ...filteredList.value.map((s) => Math.abs(s.netInflow))),
)

function toneClass(v: number): string {
  const t = changeTone(v)
  if (t === 'up') return 'tone-up'
  if (t === 'down') return 'tone-down'
  return 'tone-flat'
}

function pctBarWidth(pct: number): string {
  return `${Math.max(6, Math.min(100, (Math.abs(pct) / maxAbsChange.value) * 100))}%`
}

function inflowBarWidth(netInflow: number): string {
  const maxVal = Math.max(1e8, ...inflowRanked.value.map((s) => Math.abs(s.netInflow)))
  return `${Math.max(6, Math.min(100, (Math.abs(netInflow) / maxVal) * 100))}%`
}

async function selectSector(sector: SectorItem): Promise<void> {
  selectedSector.value = sector
  const seq = ++loadSeq
  constituentsLoading.value = true
  constituentsError.value = ''
  try {
    const type: SectorType = sector.type === 'concept' ? 'concept' : sectorType.value
    const list = await loadSectorStocks(type, sector.code, sector.name, 50)
    if (seq !== loadSeq) return
    constituents.value = list ?? []
  } catch (err) {
    if (seq !== loadSeq) return
    constituentsError.value = err instanceof Error ? err.message : String(err)
    constituents.value = []
  } finally {
    if (seq === loadSeq) constituentsLoading.value = false
  }
}

function clearSelected(): void {
  selectedSector.value = null
  constituents.value = []
  constituentsError.value = ''
}

// ---------------------------------------------------------------------------
// 升级版 ECharts Treemap 热力图谱
// ---------------------------------------------------------------------------
const treemapOption = computed<EChartsCoreOption | null>(() => {
  const list = filteredList.value
  if (!list.length) return null
  const c = colors.value
  const cMode = colorMode.value
  const sMode = sizeMode.value
  const maxInflow = maxAbsInflow.value

  const hasAmount = list.some((s) => s.amount > 0)
  const useAmount = sMode === 'amount' && hasAmount

  const data = list.map((sec) => {
    const tileValue = useAmount ? Math.max(sec.amount, 1e7) : Math.max(sec.stockCount, 1)
    const tileColor = cMode === 'change' ? changeColor(sec.changePct) : inflowColor(sec.netInflow, maxInflow)
    const metricText = cMode === 'change' ? formatSignedPct(sec.changePct) : formatSignedAmount(sec.netInflow)
    return {
      name: `${sec.name}\n${metricText}`,
      sectorCode: sec.code,
      sectorName: sec.name,
      value: tileValue,
      itemStyle: {
        color: tileColor,
        borderColor:
          selectedSector.value && (selectedSector.value.code === sec.code || selectedSector.value.name === sec.name)
            ? c.brand
            : c.surface,
        borderWidth:
          selectedSector.value && (selectedSector.value.code === sec.code || selectedSector.value.name === sec.name)
            ? 2.5
            : 1.5,
      },
    }
  })

  return {
    backgroundColor: 'transparent',
    animationDuration: 280,
    tooltip: {
      ...c.tooltip,
      trigger: 'item',
      formatter: (params: unknown) => {
        const p = params as TreemapTooltipPayload | null
        const sec = list.find(
          (item) => item.code === p?.data?.sectorCode || item.name === p?.data?.sectorName,
        )
        if (!sec) return ''
        const pctColor = sec.changePct > 0 ? c.danger : sec.changePct < 0 ? c.emerald : c.label
        const flowColor = sec.netInflow > 0 ? c.danger : sec.netInflow < 0 ? c.emerald : c.label
        const leadLine = sec.leadName
          ? `<div>领涨股：<b>${sec.leadName}</b> (${formatSignedPct(sec.leadChangePct)})</div>`
          : ''
        return `<div style="min-width:170px;line-height:1.6">
          <div style="font-weight:650;color:${c.strong};margin-bottom:4px">${sec.name} · ${sec.stockCount} 只</div>
          <div>涨跌幅：<b style="color:${pctColor}">${formatSignedPct(sec.changePct)}</b></div>
          <div>主力净流入：<b style="color:${flowColor}">${formatSignedAmount(sec.netInflow)}</b> (${formatSignedPct(sec.netInflowRatio)})</div>
          <div>成交额：<b>${formatAmount(sec.amount)}</b> · 换手 ${sec.turnover.toFixed(2)}%</div>
          ${leadLine}
          <div style="margin-top:4px;font-size:10px;color:${c.label}">点击方块展开成分股明细</div>
        </div>`
      },
    },
    series: [
      {
        type: 'treemap',
        roam: false,
        nodeClick: false,
        breadcrumb: { show: false },
        left: 2,
        right: 2,
        top: 2,
        bottom: 2,
        label: {
          show: true,
          color: '#ffffff',
          fontSize: 12,
          lineHeight: 16,
          fontWeight: 600,
          overflow: 'truncate',
          textBorderColor: 'rgba(0, 0, 0, 0.45)',
          textBorderWidth: 2,
        },
        itemStyle: {
          gapWidth: 2,
          borderRadius: 4,
        },
        data,
      },
    ],
  } as EChartsCoreOption
})

function onTreemapClick(params: unknown): void {
  const payload = params as TreemapClickPayload | null
  const code = payload?.data?.sectorCode
  const name = payload?.data?.sectorName
  const sec = filteredList.value.find((item) => (code && item.code === code) || (name && item.name === name))
  if (sec) void selectSector(sec)
}

function applyExternalFocus(): void {
  if (!props.overview) return
  if (props.focusType) sectorType.value = props.focusType
  const allIndustries = props.overview.industries ?? []
  const allConcepts = props.overview.concepts ?? []
  const key = (props.focusKey ?? '').trim()
  const name = (props.focusName ?? '').trim()
  if (!key && !name) {
    if (rawList.value.length > 0) {
      const top = [...rawList.value].sort((a, b) => b.changePct - a.changePct)[0]
      if (top) void selectSector(top)
    }
    return
  }

  let found: SectorItem | undefined
  if (props.focusType === 'concept') {
    found = allConcepts.find((s) => (key && s.code === key) || (name && (s.name === name || s.name.includes(name))))
  } else if (props.focusType === 'industry') {
    found = allIndustries.find((s) => (key && s.code === key) || (name && (s.name === name || s.name.includes(name))))
  }
  if (!found) {
    found = allIndustries.find((s) => (key && s.code === key) || (name && (s.name === name || s.name.includes(name))))
    if (found) sectorType.value = 'industry'
  }
  if (!found) {
    found = allConcepts.find((s) => (key && s.code === key) || (name && (s.name === name || s.name.includes(name))))
    if (found) sectorType.value = 'concept'
  }
  if (found) {
    keyword.value = ''
    void selectSector(found)
  } else if (name) {
    keyword.value = name
  }
}

// 首次拿到数据时自动选中第一领涨板块，让下方成分股明细区开箱即用
watch(
  () => props.overview,
  (ov) => {
    if (!ov) return
    if (props.focusType || props.focusKey || props.focusName) {
      applyExternalFocus()
      return
    }
    if (!selectedSector.value && rawList.value.length > 0) {
      const top = [...rawList.value].sort((a, b) => b.changePct - a.changePct)[0]
      if (top) void selectSector(top)
    }
  },
  { immediate: true },
)

watch(
  () => props.focusSeq,
  () => {
    if (props.focusSeq) applyExternalFocus()
  },
)

watch(sectorType, () => {
  if (!rawList.value.length) {
    clearSelected()
    return
  }
  if (selectedSector.value && rawList.value.some((s) => s.code === selectedSector.value?.code)) return
  const top = [...rawList.value].sort((a, b) => b.changePct - a.changePct)[0]
  if (top) void selectSector(top)
})
</script>

<template>
  <div class="sectors-tab">
    <div v-if="error && !overview" class="wb-card p-4 flex flex-col items-start gap-3">
      <el-alert type="error" :closable="false" show-icon>{{ error }}</el-alert>
      <el-button size="small" :icon="Refresh" @click="emit('refresh')">重新加载板块数据</el-button>
    </div>

    <div v-else-if="loading && !overview" class="wb-card p-5">
      <el-skeleton :rows="6" animated />
    </div>

    <template v-else-if="overview">
      <div v-if="overview.warnings?.length" class="warning-strip">
        <el-icon class="warning-icon"><WarningFilled /></el-icon>
        <span>{{ overview.warnings.join('；') }}</span>
      </div>

      <!-- 顶栏控制条 -->
      <section class="wb-card toolbar-card">
        <div class="toolbar-left">
          <div class="seg-group" role="tablist" aria-label="板块维度">
            <button
              type="button"
              class="seg-btn"
              :class="{ active: sectorType === 'industry' }"
              @click="sectorType = 'industry'"
            >
              行业板块
              <span class="seg-count">{{ overview.industries?.length ?? 0 }}</span>
            </button>
            <button
              type="button"
              class="seg-btn"
              :class="{ active: sectorType === 'concept' }"
              @click="sectorType = 'concept'"
            >
              概念题材
              <span class="seg-count">{{ overview.concepts?.length ?? 0 }}</span>
            </button>
          </div>

          <div class="seg-group" role="tablist" aria-label="展示方式">
            <button
              type="button"
              class="seg-btn"
              :class="{ active: displayMode === 'ranking' }"
              @click="displayMode = 'ranking'"
            >
              <el-icon :size="12"><List /></el-icon>
              <span>排行视图</span>
            </button>
            <button
              type="button"
              class="seg-btn"
              :class="{ active: displayMode === 'treemap' }"
              @click="displayMode = 'treemap'"
            >
              <el-icon :size="12"><Grid /></el-icon>
              <span>热力图谱</span>
            </button>
          </div>

          <template v-if="displayMode === 'treemap'">
            <div class="seg-divider" />
            <div class="pill-group">
              <span class="pill-caption">着色</span>
              <button type="button" class="mini-pill" :class="{ active: colorMode === 'change' }" @click="colorMode = 'change'">
                涨跌幅
              </button>
              <button type="button" class="mini-pill" :class="{ active: colorMode === 'inflow' }" @click="colorMode = 'inflow'">
                主力净流入
              </button>
            </div>
            <div class="pill-group">
              <span class="pill-caption">面积</span>
              <button type="button" class="mini-pill" :class="{ active: sizeMode === 'amount' }" @click="sizeMode = 'amount'">
                成交额
              </button>
              <button type="button" class="mini-pill" :class="{ active: sizeMode === 'count' }" @click="sizeMode = 'count'">
                股票家数
              </button>
            </div>
          </template>
        </div>

        <div class="toolbar-right">
          <el-input
            v-model="keyword"
            size="small"
            class="sector-search"
            :prefix-icon="Search"
            placeholder="筛选板块或领涨股"
            clearable
          />
          <el-button size="small" :icon="Refresh" :loading="loading" @click="emit('refresh')">
            刷新
          </el-button>
        </div>
      </section>

      <!-- 视图 A：排行视图（涨跌排行 + 主力净流入排行并排） -->
      <section v-if="displayMode === 'ranking'" class="ranking-grid">
        <div class="wb-card rank-card">
          <header class="rank-head">
            <span class="wb-section-title">
              {{ sectorType === 'industry' ? '行业' : '概念' }}涨跌幅排行
            </span>
            <div class="mini-seg">
              <button type="button" :class="{ active: changeDir === 'up' }" @click="changeDir = 'up'">领涨</button>
              <button type="button" :class="{ active: changeDir === 'down' }" @click="changeDir = 'down'">领跌</button>
            </div>
          </header>

          <div v-if="changeRanked.length" class="rank-list">
            <div
              v-for="(sec, idx) in changeRanked"
              :key="sec.code || sec.name"
              class="rank-row"
              :class="{ 'is-selected': selectedSector?.code === sec.code && selectedSector?.name === sec.name }"
              @click="selectSector(sec)"
            >
              <span class="rank-idx" :class="idx < 3 ? 'is-top' : ''">{{ idx + 1 }}</span>
              <div class="rank-info">
                <div class="rank-name-line">
                  <span class="rank-name">{{ sec.name }}</span>
                  <span class="rank-count">{{ sec.stockCount }}只</span>
                </div>
                <div class="rank-bar-track">
                  <div
                    class="rank-bar-fill"
                    :class="sec.changePct >= 0 ? 'is-up' : 'is-down'"
                    :style="{ width: pctBarWidth(sec.changePct) }"
                  />
                </div>
              </div>
              <span class="rank-metric" :class="toneClass(sec.changePct)">
                {{ formatSignedPct(sec.changePct) }}
              </span>
              <button
                v-if="sec.leadCode"
                type="button"
                class="leader-btn"
                :title="`打开 ${sec.leadName} (${sec.leadCode}) 研究台`"
                @click.stop="emit('openStock', sec.leadCode)"
              >
                <span>{{ sec.leadName }}</span>
                <em :class="toneClass(sec.leadChangePct)">{{ formatSignedPct(sec.leadChangePct, 1) }}</em>
              </button>
            </div>
          </div>
          <el-empty v-else description="没有匹配的板块" :image-size="52" />
        </div>

        <div class="wb-card rank-card">
          <header class="rank-head">
            <span class="wb-section-title">
              {{ sectorType === 'industry' ? '行业' : '概念' }}主力资金排行
            </span>
            <div class="mini-seg">
              <button type="button" :class="{ active: inflowDir === 'in' }" @click="inflowDir = 'in'">净流入</button>
              <button type="button" :class="{ active: inflowDir === 'out' }" @click="inflowDir = 'out'">净流出</button>
            </div>
          </header>

          <div v-if="inflowRanked.length" class="rank-list">
            <div
              v-for="(sec, idx) in inflowRanked"
              :key="sec.code || sec.name"
              class="rank-row"
              :class="{ 'is-selected': selectedSector?.code === sec.code && selectedSector?.name === sec.name }"
              @click="selectSector(sec)"
            >
              <span class="rank-idx" :class="idx < 3 ? 'is-top' : ''">{{ idx + 1 }}</span>
              <div class="rank-info">
                <div class="rank-name-line">
                  <span class="rank-name">{{ sec.name }}</span>
                  <span class="rank-count">净占比 {{ formatSignedPct(sec.netInflowRatio, 1) }}</span>
                </div>
                <div class="rank-bar-track">
                  <div
                    class="rank-bar-fill"
                    :class="sec.netInflow >= 0 ? 'is-up' : 'is-down'"
                    :style="{ width: inflowBarWidth(sec.netInflow) }"
                  />
                </div>
              </div>
              <span class="rank-metric" :class="toneClass(sec.netInflow)">
                {{ formatSignedAmount(sec.netInflow) }}
              </span>
              <button
                v-if="sec.leadCode"
                type="button"
                class="leader-btn"
                :title="`打开 ${sec.leadName} (${sec.leadCode}) 研究台`"
                @click.stop="emit('openStock', sec.leadCode)"
              >
                <span>{{ sec.leadName }}</span>
                <em :class="toneClass(sec.leadChangePct)">{{ formatSignedPct(sec.leadChangePct, 1) }}</em>
              </button>
            </div>
          </div>
          <el-empty v-else description="没有匹配的板块" :image-size="52" />
        </div>
      </section>

      <!-- 视图 B：升级版热力图谱 -->
      <section v-else class="wb-card treemap-card">
        <div class="treemap-head">
          <span class="wb-section-title">
            {{ sectorType === 'industry' ? '行业板块' : '概念题材' }}热力图谱（{{ filteredList.length }}）
          </span>
          <div class="treemap-legend">
            <span><i class="dot-up" />{{ colorMode === 'change' ? '上涨' : '主力净流入' }}</span>
            <span><i class="dot-down" />{{ colorMode === 'change' ? '下跌' : '主力净流出' }}</span>
            <span>方块面积 = {{ sizeMode === 'amount' ? '成交额' : '成分股家数' }} · 点击下钻成分股</span>
          </div>
        </div>
        <div class="treemap-canvas">
          <EChart v-if="treemapOption" :option="treemapOption" @chart-click="onTreemapClick" />
          <el-empty v-else description="暂无可展示的板块图谱" :image-size="60" />
        </div>
      </section>

      <!-- 成分股下钻面板 -->
      <section v-if="selectedSector" class="wb-card constituents-card">
        <header class="const-head">
          <div class="const-title-wrap">
            <span class="const-kind">{{ selectedSector.type === 'concept' ? '概念' : '行业' }}</span>
            <h3 class="const-name">{{ selectedSector.name }} · 成分股</h3>
            <span class="const-stat" :class="toneClass(selectedSector.changePct)">
              {{ formatSignedPct(selectedSector.changePct) }}
            </span>
            <span class="const-stat" :class="toneClass(selectedSector.netInflow)">
              主力 {{ formatSignedAmount(selectedSector.netInflow) }}
            </span>
            <span class="const-muted">成交额 {{ formatAmount(selectedSector.amount) }}</span>
          </div>
          <button type="button" class="close-btn" title="收起成分股面板" @click="clearSelected">
            <el-icon :size="14"><Close /></el-icon>
          </button>
        </header>

        <el-alert v-if="constituentsError" type="warning" :closable="false" show-icon class="mb-3">
          {{ constituentsError }}
        </el-alert>

        <el-table
          :data="constituents"
          v-loading="constituentsLoading"
          size="small"
          stripe
          row-key="code"
          class="const-table"
          @row-click="(row: StockRow) => emit('openStock', row.code)"
        >
          <el-table-column prop="code" label="代码" width="94" />
          <el-table-column label="名称" min-width="145" show-overflow-tooltip>
            <template #default="{ row }: { row: StockRow }">
              <div class="name-cell">
                <span class="stock-name">{{ row.name }}</span>
                <span v-if="row.inPortfolio" class="holding-pill">已持仓</span>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="最新价" width="90" align="right">
            <template #default="{ row }: { row: StockRow }">
              <span class="tabular">{{ row.price > 0 ? row.price.toFixed(2) : '—' }}</span>
            </template>
          </el-table-column>
          <el-table-column label="涨跌幅" width="94" align="right">
            <template #default="{ row }: { row: StockRow }">
              <span class="tabular font-semibold" :class="toneClass(row.changePct)">
                {{ formatSignedPct(row.changePct) }}
              </span>
            </template>
          </el-table-column>
          <el-table-column label="市盈率" width="84" align="right">
            <template #default="{ row }: { row: StockRow }">
              <span class="tabular">{{ row.pe > 0 ? row.pe.toFixed(1) : '—' }}</span>
            </template>
          </el-table-column>
          <el-table-column label="总市值" width="104" align="right">
            <template #default="{ row }: { row: StockRow }">
              <span class="tabular">{{ formatAmount(row.marketCap) }}</span>
            </template>
          </el-table-column>
          <el-table-column label="成交额" width="104" align="right">
            <template #default="{ row }: { row: StockRow }">
              <span class="tabular">{{ formatAmount(row.amount) }}</span>
            </template>
          </el-table-column>
          <el-table-column label="换手" width="84" align="right">
            <template #default="{ row }: { row: StockRow }">
              <span class="tabular">{{ row.turnover > 0 ? `${row.turnover.toFixed(2)}%` : '—' }}</span>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="92" align="right">
            <template #default="{ row }: { row: StockRow }">
              <el-button
                link
                type="primary"
                size="small"
                :icon="DataAnalysis"
                @click.stop="emit('openStock', row.code)"
              >
                研究台
              </el-button>
            </template>
          </el-table-column>
        </el-table>
      </section>
    </template>
  </div>
</template>

<style scoped>
.sectors-tab {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.warning-strip {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 7px 12px;
  border-radius: 9px;
  border: 1px solid rgba(240, 163, 42, 0.28);
  background: rgba(240, 163, 42, 0.08);
  font-size: 12px;
  color: var(--c-secondary);
}
.warning-icon {
  color: var(--c-warning);
  flex-shrink: 0;
}

.toolbar-card {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 10px 14px;
}
.toolbar-left,
.toolbar-right {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
.sector-search {
  width: 190px;
}

.seg-group {
  display: inline-flex;
  padding: 2px;
  gap: 2px;
  border-radius: 8px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface-3);
}
.seg-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 4px 11px;
  border: 0;
  border-radius: 6px;
  background: transparent;
  color: var(--c-muted);
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
  transition: background-color 140ms ease, color 140ms ease;
}
.seg-btn:hover {
  color: var(--c-strong);
}
.seg-btn.active {
  background: var(--c-elevated);
  color: var(--c-strong);
  font-weight: 600;
  box-shadow: var(--c-shadow-card);
}
.seg-count {
  font-family: ui-monospace, monospace;
  font-size: 10.5px;
  color: var(--c-placeholder);
}
.seg-divider {
  width: 1px;
  height: 18px;
  background: var(--c-divider);
}

.pill-group {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}
.pill-caption {
  font-size: 11px;
  color: var(--c-muted);
  margin-right: 2px;
}
.mini-pill {
  padding: 3px 9px;
  border-radius: 999px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface);
  color: var(--c-secondary);
  font-size: 11.5px;
  cursor: pointer;
  transition: border-color 140ms ease, color 140ms ease;
}
.mini-pill:hover {
  border-color: var(--c-border-strong);
  color: var(--c-strong);
}
.mini-pill.active {
  border-color: rgb(var(--ac-brand-400));
  background: rgba(240, 163, 42, 0.12);
  color: rgb(var(--ac-brand-400));
  font-weight: 600;
}

/* 排行双栏 */
.ranking-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
}
.rank-card {
  padding: 14px 15px;
  display: flex;
  flex-direction: column;
}
.rank-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 10px;
}
.mini-seg {
  display: inline-flex;
  padding: 2px;
  border-radius: 7px;
  background: var(--c-surface-3);
  border: 1px solid var(--c-border-soft);
}
.mini-seg button {
  padding: 2px 9px;
  border: 0;
  border-radius: 5px;
  background: transparent;
  color: var(--c-muted);
  font-size: 11px;
  cursor: pointer;
}
.mini-seg button.active {
  background: var(--c-elevated);
  color: var(--c-strong);
  font-weight: 600;
}

.rank-list {
  display: flex;
  flex-direction: column;
  gap: 3px;
  max-height: 430px;
  overflow-y: auto;
  padding-right: 2px;
}
.rank-row {
  display: flex;
  align-items: center;
  gap: 9px;
  padding: 7px 8px;
  border-radius: 8px;
  border: 1px solid transparent;
  cursor: pointer;
  transition: background-color 140ms ease, border-color 140ms ease;
}
.rank-row:hover {
  background: var(--c-hover);
}
.rank-row.is-selected {
  background: rgba(240, 163, 42, 0.1);
  border-color: rgba(240, 163, 42, 0.35);
}
.rank-idx {
  width: 20px;
  height: 20px;
  border-radius: 5px;
  flex-shrink: 0;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 10.5px;
  font-weight: 700;
  font-family: ui-monospace, monospace;
  background: var(--c-fill);
  color: var(--c-muted);
}
.rank-idx.is-top {
  background: rgba(240, 163, 42, 0.18);
  color: rgb(var(--ac-brand-400));
}
.rank-info {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.rank-name-line {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 6px;
}
.rank-name {
  font-size: 12.5px;
  font-weight: 600;
  color: var(--c-strong);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.rank-count {
  font-size: 10.5px;
  color: var(--c-placeholder);
  flex-shrink: 0;
  font-variant-numeric: tabular-nums;
}
.rank-bar-track {
  height: 4px;
  border-radius: 999px;
  background: var(--c-fill);
  overflow: hidden;
}
.rank-bar-fill {
  height: 100%;
  border-radius: 999px;
}
.rank-bar-fill.is-up {
  background: var(--c-danger);
}
.rank-bar-fill.is-down {
  background: var(--c-success);
}
.rank-metric {
  width: 72px;
  text-align: right;
  flex-shrink: 0;
  font-size: 12.5px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}
.leader-btn {
  flex-shrink: 0;
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 2px 7px;
  border-radius: 6px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface);
  color: var(--c-secondary);
  font-size: 11px;
  cursor: pointer;
  transition: border-color 140ms ease, color 140ms ease;
}
.leader-btn:hover {
  border-color: rgb(var(--ac-brand-400));
  color: var(--c-strong);
}
.leader-btn em {
  font-style: normal;
  font-variant-numeric: tabular-nums;
}

/* 热力图谱 */
.treemap-card {
  padding: 14px 16px;
}
.treemap-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 10px;
}
.treemap-legend {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 14px;
  font-size: 11.5px;
  color: var(--c-muted);
}
.treemap-legend span {
  display: inline-flex;
  align-items: center;
  gap: 5px;
}
.dot-up,
.dot-down {
  width: 9px;
  height: 9px;
  border-radius: 2px;
  display: inline-block;
}
.dot-up {
  background: var(--c-danger);
}
.dot-down {
  background: var(--c-success);
}
.treemap-canvas {
  height: 440px;
  width: 100%;
}

/* 成分股下钻面板 */
.constituents-card {
  padding: 14px 16px;
}
.const-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}
.const-title-wrap {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
.const-kind {
  padding: 1px 6px;
  border-radius: 5px;
  background: rgba(240, 163, 42, 0.16);
  color: rgb(var(--ac-brand-400));
  font-size: 11px;
  font-weight: 600;
}
.const-name {
  margin: 0;
  font-size: 14px;
  font-weight: 650;
  color: var(--c-strong);
}
.const-stat {
  font-size: 12.5px;
  font-weight: 650;
  font-variant-numeric: tabular-nums;
}
.const-muted {
  font-size: 11.5px;
  color: var(--c-muted);
  font-variant-numeric: tabular-nums;
}
.close-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  border-radius: 6px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface);
  color: var(--c-muted);
  cursor: pointer;
}
.close-btn:hover {
  background: var(--c-hover);
  color: var(--c-strong);
}

.const-table :deep(.el-table__body tr) {
  cursor: pointer;
}
.name-cell {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}
.stock-name {
  font-weight: 600;
  color: var(--c-strong);
}
.holding-pill {
  padding: 0 5px;
  border-radius: 4px;
  background: rgba(240, 163, 42, 0.16);
  color: rgb(var(--ac-brand-400));
  font-size: 10px;
  font-weight: 600;
}
.tabular {
  font-variant-numeric: tabular-nums;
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

@media (max-width: 1100px) {
  .ranking-grid {
    grid-template-columns: 1fr;
  }
  .treemap-canvas {
    height: 380px;
  }
}
</style>

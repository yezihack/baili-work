<script setup lang="ts">
/**
 * TrendShift 榜单视图。
 *
 * 六个榜单共用本组件，靠 viewKey 解析出 source 区分。
 * 数据来自 Go 侧 internal/trendshift（优先读 DuckDB，回退 JSON 快照），
 * 历史上下文（是否首次上榜 / 名次变化）由读层计算。
 *
 * 本视图能力：
 *   - 「更新数据」：后端 Go 采集器抓取 trendshift.io 并写入本地数据库（点击更新）；
 *   - 后台自动采集完成时会收到 trend:updated 事件并自动刷新（自身更新）；
 *   - 每条仓库的「AI 解读」：调用已配置的 AI 生成中文解说；
 *   - 「历史日历」：按日期查看任意一天有快照的榜单，日历对有数据的日期着色区分。
 */
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'

import {
  fetchTrendCalendar,
  fetchTrendList,
  fetchTrendMeta,
  logger,
  openExternal,
  refreshTrendData,
  updateTrendData,
  aiInterpretRepo,
  getSettings,
  onTrendUpdated,
  onTrendUpdateLog,
  listFavorites,
  addFavorite,
  removeFavorite,
} from '@/api/backend'
import {
  VIEW_TO_SOURCE,
  type TrendCalendarDay,
  type TrendItem,
  type TrendListResult,
  type TrendMeta,
} from '@/types/trendshift'
import TrendCalendar from '@/components/workbench/TrendCalendar.vue'
import type { TabItem } from '@/types/tab'
import type { UpdateResult } from '@/types/settings'

const props = defineProps<{ tab?: TabItem }>()

const viewKey = computed(() => props.tab?.viewKey ?? '')
const source = computed(() => VIEW_TO_SOURCE[viewKey.value] ?? 'daily')

const loading = ref(false)
const refreshing = ref(false)
const updating = ref(false)
const error = ref('')
const meta = ref<TrendMeta | null>(null)
const result = ref<TrendListResult | null>(null)

// 历史日历：有快照的日期 + 当前选中的历史日期（空串 = 看最新一天）
const calendarDays = ref<TrendCalendarDay[]>([])
const calendarLoading = ref(false)
const calendarError = ref('')
const calendarOpen = ref(false)
const selectedDate = ref('')

// AI 是否启用（决定「AI 解读」入口是否展示）
const aiEnabled = ref(false)

// 收藏集合：进入页面时拉取全部已收藏 repo，用于列表星标状态与乐观切换
const favSet = ref<Set<string>>(new Set())
// 正在切换收藏的仓库（防止连点重复请求）
const favBusy = ref('')

/** 拉取已收藏集合 */
async function loadFavSet(): Promise<void> {
  try {
    const list = await listFavorites()
    favSet.value = new Set(list.map((f) => f.repo))
  } catch (err) {
    logger.warn('读取收藏集合失败', String(err))
  }
}

/** 某仓库是否已收藏 */
function isFav(repo: string): boolean {
  return favSet.value.has(repo)
}

/** 切换收藏状态（乐观更新 + 失败回滚） */
async function toggleFav(item: TrendItem): Promise<void> {
  if (favBusy.value) return
  const repo = item.repo
  favBusy.value = repo
  const wasFav = isFav(repo)
  // 乐观更新集合
  const next = new Set(favSet.value)
  if (wasFav) next.delete(repo)
  else next.add(repo)
  favSet.value = next
  try {
    if (wasFav) {
      await removeFavorite(repo)
    } else {
      await addFavorite({
        repo,
        source: source.value,
        repo_url: item.repo_url || `https://github.com/${repo}`,
        language: item.language,
        description: item.description,
        description_zh: item.description_zh,
        problem_solved_zh: item.problem_solved_zh,
        tags: item.tags ?? [],
        stars: item.stars,
        forks: item.forks,
        score: item.score,
      })
      ElMessage.success(`已收藏 ${repo}`)
    }
  } catch (err) {
    // 回滚
    const rollback = new Set(favSet.value)
    if (wasFav) rollback.add(repo)
    else rollback.delete(repo)
    favSet.value = rollback
    ElMessage.error(err instanceof Error ? err.message : '收藏操作失败')
  } finally {
    favBusy.value = ''
  }
}

// 「更新数据」实时进度：后端逐行推送采集日志 + 前端计时
const updateLogs = ref<string[]>([])
const updateElapsed = ref(0)
let updateTimer: ReturnType<typeof setInterval> | null = null

// 「AI 补全解读」批量进度
const batchRunning = ref(false)
const batchDone = ref(0)
const batchTotal = ref(0)
const batchCurrent = ref('')
const batchStopFlag = ref(false)
const batchFailed = ref(0)
// 批量失败时的首个后端错误（直接展示给用户，避免只报「N 条失败」无从排障）
const batchError = ref('')
// 连续失败达到该数量即自动停止，避免服务不可用时把整榜空跑一遍
const BATCH_FAIL_ABORT = 3

// 「更新数据」结果弹窗
const updateDialog = ref(false)
const updateResult = ref<UpdateResult | null>(null)

// 「AI 解读」对话框
const aiDialog = ref(false)
const aiLoading = ref(false)
const aiTarget = ref<TrendItem | null>(null)
const aiDesc = ref('')
const aiProblem = ref('')
const aiError = ref('')

// 筛选状态
const keyword = ref('')
const sortBy = ref('rank')
const order = ref<'asc' | 'desc'>('asc')
const onlyNew = ref(false)

const activeBoard = computed(() =>
  meta.value?.boards.find((b) => b.source === source.value) ?? null,
)

/** 当前正在查看的快照日期（选中历史日期时优先用选中值） */
const viewingDate = computed(
  () => selectedDate.value || activeBoard.value?.latest_date || meta.value?.latest_date || '',
)

/** 是否处于历史快照视图（决定提示文案与「返回最新」入口） */
const isHistoricalView = computed(() => {
  const latest = activeBoard.value?.latest_date || meta.value?.latest_date || ''
  return !!selectedDate.value && selectedDate.value !== latest
})

const items = computed<TrendItem[]>(() => result.value?.items ?? [])
const newCount = computed(() => result.value?.new_count ?? 0)

const sortOptions = [
  { label: '名次', value: 'rank' },
  { label: '涨星数', value: 'stars_gained' },
  { label: '总星数', value: 'stars' },
  { label: '上榜次数', value: 'times_listed' },
  { label: '仓库名', value: 'repo' },
  { label: '语言', value: 'language' },
]

async function loadMeta(): Promise<void> {
  try {
    meta.value = await fetchTrendMeta()
  } catch (err) {
    logger.warn('读取 TrendShift 元信息失败', String(err))
  }
}

/** 读取该榜每天的快照日期与条数，供日历着色 */
async function loadCalendar(): Promise<void> {
  if (!source.value) return
  calendarLoading.value = true
  calendarError.value = ''
  try {
    calendarDays.value = await fetchTrendCalendar(source.value)
  } catch (err) {
    calendarError.value = err instanceof Error ? err.message : String(err)
    calendarDays.value = []
    logger.warn('读取榜单日历失败', source.value, calendarError.value)
  } finally {
    calendarLoading.value = false
  }
}

async function loadList(): Promise<void> {
  if (!source.value) return
  loading.value = true
  error.value = ''
  try {
    result.value = await fetchTrendList({
      source: source.value,
      date: selectedDate.value || undefined,
      keyword: keyword.value,
      sortBy: sortBy.value,
      order: order.value,
      onlyNew: onlyNew.value,
    })
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
    result.value = null
    logger.error('查询榜单失败', source.value, selectedDate.value, error.value)
  } finally {
    loading.value = false
  }
}

/** 日历选中有快照的日期 → 切换到该日历史榜单 */
function onPickDate(date: string): void {
  const latest = activeBoard.value?.latest_date || meta.value?.latest_date || ''
  selectedDate.value = date === latest ? '' : date
  calendarOpen.value = false
  void loadList()
}

/** 回到最新一天的榜单 */
function backToLatest(): void {
  selectedDate.value = ''
  void loadList()
}

/** 「更新数据」：后端 Go 采集器抓取 trendshift.io 并写入本地数据库（期间展示实时日志进度） */
async function onUpdate(): Promise<void> {
  updating.value = true
  updateResult.value = null
  updateLogs.value = []
  updateElapsed.value = 0
  // 计时器：脚本没有百分比进度，用「不确定进度条 + 已耗时 + 实时日志」表达
  updateTimer = setInterval(() => {
    updateElapsed.value += 1
  }, 1000)
  try {
    const res = await updateTrendData()
    updateResult.value = res
    updateDialog.value = true
    if (res.success) {
      meta.value = res.meta
      await loadCalendar()
      await loadList()
      ElMessage.success('榜单数据已更新')
    } else {
      ElMessage.warning('更新未完全成功，详见弹窗')
    }
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
    ElMessage.error('更新请求失败：' + error.value)
  } finally {
    if (updateTimer) {
      clearInterval(updateTimer)
      updateTimer = null
    }
    updating.value = false
  }
}

/** 仅重新读取本地快照（不做采集） */
async function onRefresh(): Promise<void> {
  refreshing.value = true
  try {
    meta.value = await refreshTrendData()
    await loadCalendar()
    await loadList()
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
  } finally {
    refreshing.value = false
  }
}

function onOpenRepo(item: TrendItem): void {
  void openExternal(item.repo_url || `https://github.com/${item.repo}`)
}

function onOpenBoard(): void {
  const url = activeBoard.value?.url
  if (url) void openExternal(url)
}

/** 打开「AI 解读」对话框并请求解读 */
async function onAIInterpret(item: TrendItem): Promise<void> {
  aiTarget.value = item
  aiDialog.value = true
  aiLoading.value = true
  aiDesc.value = ''
  aiProblem.value = ''
  aiError.value = ''
  try {
    const r = await aiInterpretRepo(item.repo, item.language, item.description, item.stars)
    aiDesc.value = r.description_zh
    aiProblem.value = r.problem_solved_zh
    applyInterpret(item.repo, r.description_zh, r.problem_solved_zh)
  } catch (err) {
    aiError.value = err instanceof Error ? err.message : String(err)
  } finally {
    aiLoading.value = false
  }
}

/** 把生成的中文解读就地补到列表条目上（无需重新拉取） */
function applyInterpret(repo: string, descZh: string, problemZh: string): void {
  const list = result.value?.items
  if (!list) return
  for (const it of list) {
    if (it.repo === repo) {
      if (descZh) it.description_zh = descZh
      if (problemZh) it.problem_solved_zh = problemZh
      return
    }
  }
}

// ---------------------------------------------------------------------------
// AI 批量补全中文解读
// ---------------------------------------------------------------------------

/** 当前榜单缺中文解读的条目数 */
const missingCount = computed(() => items.value.filter((it) => !it.description_zh).length)

const batchPct = computed(() =>
  batchTotal.value === 0 ? 0 : Math.round((batchDone.value / batchTotal.value) * 100),
)

/** 批量补全：逐个调用 AI 生成缺失的中文解读，边生成边刷新卡片 */
async function onBatchInterpret(): Promise<void> {
  const missing = items.value.filter((it) => !it.description_zh)
  if (missing.length === 0) {
    ElMessage.info('当前榜单的中文解读已全部生成')
    return
  }
  batchRunning.value = true
  batchDone.value = 0
  batchFailed.value = 0
  batchTotal.value = missing.length
  batchStopFlag.value = false
  batchError.value = ''
  let consecutiveFailures = 0
  let autoAborted = false
  for (const it of missing) {
    if (batchStopFlag.value) break
    batchCurrent.value = it.repo
    try {
      const r = await aiInterpretRepo(it.repo, it.language, it.description, it.stars)
      applyInterpret(it.repo, r.description_zh, r.problem_solved_zh)
      consecutiveFailures = 0
    } catch (err) {
      batchFailed.value += 1
      consecutiveFailures += 1
      const msg = err instanceof Error ? err.message : String(err)
      if (!batchError.value) batchError.value = msg
      logger.warn('批量 AI 解读失败', it.repo, msg)
      // 地址写错 / 服务没启动 / 密钥无效时，后续条目必然同样失败，及时止损
      if (consecutiveFailures >= BATCH_FAIL_ABORT) {
        autoAborted = true
        break
      }
    }
    batchDone.value += 1
  }
  batchRunning.value = false
  batchCurrent.value = ''
  const succeeded = batchDone.value - batchFailed.value
  if (batchStopFlag.value) {
    ElMessage.info(`已停止，完成 ${succeeded}/${batchTotal.value}`)
  } else if (batchFailed.value > 0) {
    const prefix = autoAborted ? `连续 ${BATCH_FAIL_ABORT} 条失败，已自动停止；` : ''
    ElMessage.warning(`${prefix}完成 ${succeeded}/${batchTotal.value}，${batchFailed.value} 条失败，详见上方错误提示`)
  } else {
    ElMessage.success(`全部完成，共 ${batchTotal.value} 条`)
  }
}

/** 后台自动采集完成时触发：刷新元信息、日历与列表（新的一天会多出可选日期） */
function handleTrendUpdated(m: TrendMeta): void {
  meta.value = m
  void loadCalendar()
  void loadList()
  ElMessage.info('榜单已自动更新')
}

let offTrendUpdated: (() => void) | null = null
let offTrendUpdateLog: (() => void) | null = null

/** 名次变化 → 展示文案与颜色（沿用中国习惯：涨红跌绿） */
function rankChangeText(item: TrendItem): string {
  if (item.is_new || !item.prev_rank) return '新上榜'
  if (item.rank_change > 0) return `↑ ${item.rank_change}`
  if (item.rank_change < 0) return `↓ ${Math.abs(item.rank_change)}`
  return '持平'
}

function rankChangeClass(item: TrendItem): string {
  if (item.is_new || !item.prev_rank) return 'text-brand-300 bg-brand-500/15 border-brand-500/30'
  if (item.rank_change > 0) return 'text-rose-400 bg-rose-500/10 border-rose-500/30'
  if (item.rank_change < 0) return 'text-emerald-400 bg-emerald-500/10 border-emerald-500/30'
  return 'text-slate-400 bg-white/5 border-white/10'
}

/** 千分位 */
function fmt(v: number): string {
  if (!v) return '—'
  return v.toLocaleString('en-US')
}

/** 涨星数简写：13046 → 13.0k */
function fmtGain(v: number): string {
  if (!v) return '—'
  if (v >= 1000) return `${(v / 1000).toFixed(1)}k`
  return String(v)
}

/** 元信息条上的时效提示 */
const staleText = computed(() => {
  const m = meta.value
  if (!m) return ''
  if (m.load_error) return '数据未加载'
  if (!m.latest_date) return '暂无数据'
  if (m.is_stale) return `数据滞后 ${m.stale_days} 天`
  return '数据最新'
})

const staleType = computed<'success' | 'warning' | 'info' | 'danger'>(() => {
  const m = meta.value
  if (!m || m.load_error) return 'danger'
  if (m.is_stale) return 'warning'
  return 'success'
})

/** 历史提示：历史视图下说明口径，否则提示累计天数与日历入口 */
const historyHint = computed(() => {
  const m = meta.value
  if (!m) return ''
  if (m.load_error) return m.load_error
  if (isHistoricalView.value) {
    return `正在查看 ${viewingDate.value} 的历史榜单：名次变化与「新上榜」均以该日之前的快照计算。`
  }
  if (!m.has_history) {
    return '历史数据仅 1 天，全部条目暂时都会显示为「新上榜」——连续采集多天后即可在日历上回看。'
  }
  return `已积累 ${m.snapshot_days} 天快照，可对比昨日名次变化；点「历史日历」可查看任意一天的榜单。`
})

watch([sortBy, order, onlyNew], () => {
  void loadList()
})

watch(keyword, () => {
  void loadList()
})

// 切换榜单：各榜可用的快照日期不同，清空历史选择后重拉日历与列表
watch(source, () => {
  selectedDate.value = ''
  void loadCalendar()
  void loadList()
})

onMounted(() => {
  void loadMeta()
  void loadCalendar()
  void loadList()
  // 拉取已收藏集合（决定列表星标状态），失败不影响榜单本身
  void loadFavSet()
  // 读取 AI 启用状态（决定入口展示），失败不影响榜单本身
  void getSettings()
    .then((s) => {
      aiEnabled.value = s.ai.enabled
    })
    .catch(() => {
      aiEnabled.value = false
    })
  // 订阅后台自动更新事件
  offTrendUpdated = onTrendUpdated(handleTrendUpdated)
  // 订阅「更新数据」实时日志（仅 updating 期间展示）
  offTrendUpdateLog = onTrendUpdateLog((line) => {
    updateLogs.value.push(line)
    if (updateLogs.value.length > 200) {
      updateLogs.value.splice(0, updateLogs.value.length - 200)
    }
  })
})

onUnmounted(() => {
  offTrendUpdated?.()
  offTrendUpdateLog?.()
  if (updateTimer) {
    clearInterval(updateTimer)
    updateTimer = null
  }
})
</script>

<template>
  <div class="flex h-full min-h-0 flex-col">
    <!-- 顶部：榜单标题 + 时效 + 筛选 -->
    <header class="shrink-0 border-b border-white/[0.07] bg-shell-900 px-6 py-4">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div class="min-w-0">
          <div class="flex items-center gap-2">
            <h1 class="text-base font-semibold text-slate-100">
              {{ result?.label || activeBoard?.label || '榜单' }}
            </h1>
            <el-tag v-if="newCount > 0" size="small" type="warning" effect="plain">
              {{ newCount }} 个新上榜
            </el-tag>
          </div>
          <p class="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-slate-400">
            <span>
              查看
              <span class="font-medium" :class="isHistoricalView ? 'text-amber-300' : 'text-slate-300'">
                {{ viewingDate || meta?.latest_date || '—' }}
              </span>
            </span>
            <el-tag v-if="isHistoricalView" size="small" type="warning" effect="dark">历史快照</el-tag>
            <span v-if="meta">最新 {{ meta.latest_date }}</span>
            <span v-if="meta">
              共 {{ meta.total_repos }} 个仓库 · {{ meta.total_rows }} 条记录 · 快照 {{ meta.snapshot_days }} 天
            </span>
            <span v-if="meta && meta.profiled_zh">
              已生成 {{ meta.profiled_zh }} 条中文解读
            </span>
          </p>
        </div>

        <div class="flex shrink-0 flex-wrap items-center gap-2">
          <el-tag :type="staleType" size="small" effect="light">{{ staleText }}</el-tag>
          <el-button
            size="small"
            plain
            :type="isHistoricalView ? 'warning' : undefined"
            @click="calendarOpen = true"
          >
            <el-icon class="mr-1"><Calendar /></el-icon>
            {{ isHistoricalView ? `历史 ${viewingDate}` : '历史日历' }}
          </el-button>
          <el-button v-if="isHistoricalView" size="small" text type="primary" @click="backToLatest">
            返回最新
          </el-button>
          <el-button size="small" :loading="updating" @click="onUpdate">
            <el-icon class="mr-1"><Refresh /></el-icon>
            {{ updating ? '更新中…' : '更新数据' }}
          </el-button>
          <el-button size="small" :loading="refreshing" @click="onRefresh">重读本地</el-button>
          <el-tooltip
            v-if="aiEnabled"
            content="用已接入的 AI 为缺中文解读的仓库批量生成「介绍 / 解决了什么」，并缓存到本地"
          >
            <el-button
              size="small"
              type="warning"
              plain
              :loading="batchRunning"
              :disabled="updating"
              @click="onBatchInterpret"
            >
              <el-icon class="mr-1"><MagicStick /></el-icon>
              {{ batchRunning ? `补全中 ${batchDone}/${batchTotal}` : missingCount > 0 ? `AI 补全解读（缺 ${missingCount}）` : 'AI 补全解读' }}
            </el-button>
          </el-tooltip>
          <el-button v-if="activeBoard" size="small" type="primary" plain @click="onOpenBoard">
            打开源站
          </el-button>
        </div>
      </div>

      <!-- 筛选栏 -->
      <div class="mt-3 flex flex-wrap items-center gap-2">
        <el-input
          v-model="keyword"
          size="small"
          placeholder="搜索仓库 / 描述 / 中文解读"
          clearable
          class="!w-64"
        >
          <template #prefix>
            <el-icon><Search /></el-icon>
          </template>
        </el-input>

        <el-select v-model="sortBy" size="small" class="!w-32">
          <el-option v-for="opt in sortOptions" :key="opt.value" :label="opt.label" :value="opt.value" />
        </el-select>

        <el-radio-group v-model="order" size="small">
          <el-radio-button value="asc">升序</el-radio-button>
          <el-radio-button value="desc">降序</el-radio-button>
        </el-radio-group>

        <el-checkbox v-model="onlyNew" size="small">只看首次上榜</el-checkbox>

        <span class="ml-auto text-xs text-slate-500">
          共 {{ result?.total ?? 0 }} 条
        </span>
      </div>

      <el-alert
        v-if="historyHint"
        class="mt-3"
        :type="isHistoricalView ? 'info' : meta?.has_history ? 'success' : 'warning'"
        :closable="false"
        :title="historyHint"
      />

      <!-- 更新数据实时进度（脚本无百分比，用不确定进度条 + 耗时 + 实时日志表达） -->
      <div v-if="updating" class="mt-3 rounded-md border border-brand-500/30 bg-brand-500/5 p-3">
        <div class="flex items-center gap-3">
          <el-progress
            class="flex-1"
            :percentage="100"
            :indeterminate="true"
            :duration="2"
            :show-text="false"
            status="warning"
          />
          <span class="shrink-0 text-xs font-medium text-brand-300">
            正在采集更新… 已进行 {{ updateElapsed }}s
          </span>
        </div>
        <pre
          v-if="updateLogs.length"
          class="mt-2 max-h-32 overflow-auto rounded-md border border-white/10 bg-shell-950 p-2.5 font-mono text-[11px] leading-relaxed text-slate-400 whitespace-pre-wrap"
        >{{ updateLogs.slice(-30).join('\n') }}</pre>
      </div>

      <!-- AI 批量补全进度 -->
      <div v-if="batchRunning" class="mt-3 rounded-md border border-amber-500/30 bg-amber-500/5 p-3">
        <div class="flex items-center gap-3">
          <el-progress class="flex-1" :percentage="batchPct" :stroke-width="10" status="warning" />
          <span class="shrink-0 text-xs font-medium text-amber-300">
            {{ batchDone }}/{{ batchTotal }} · {{ batchCurrent }}
          </span>
          <el-button size="small" text type="danger" @click="batchStopFlag = true">停止</el-button>
        </div>
        <p class="mt-1.5 text-[11px] text-slate-500">
          正在逐个调用 AI 生成中文解读（每条几秒到几十秒，取决于模型速度），生成结果会缓存到本地、刷新不丢。
        </p>
      </div>

      <!-- AI 补全失败原因：常驻展示到下次运行，便于自助排障 -->
      <div v-if="batchError" class="mt-3 rounded-md border border-rose-500/30 bg-rose-500/5 p-3">
        <div class="flex items-start justify-between gap-3">
          <div class="min-w-0">
            <div class="text-xs font-medium text-rose-300">AI 补全解读失败</div>
            <pre class="mt-1 whitespace-pre-wrap break-all font-mono text-[11px] leading-relaxed text-slate-400">{{ batchError }}</pre>
            <p class="mt-1 text-[11px] leading-relaxed text-slate-500">
              常见原因：AI 服务地址未启动或端口写错、API Key 无效、模型只输出思考过程没有正文、请求超时。
              请到「系统管理 → 设置」用「测试连接」验证后重试。
            </p>
          </div>
          <el-button size="small" text @click="batchError = ''">关闭</el-button>
        </div>
      </div>
    </header>

    <!-- 主体：仓库列表 -->
    <div class="min-h-0 flex-1 overflow-auto px-6 py-4">
      <el-skeleton v-if="loading && items.length === 0" :rows="6" animated />

      <el-empty
        v-else-if="error"
        :description="error"
      >
        <el-button size="small" @click="loadList">重试</el-button>
      </el-empty>

      <el-empty v-else-if="items.length === 0" description="没有符合条件的仓库" />

      <div v-else class="space-y-2">
        <article
          v-for="item in items"
          :key="`${item.repo}-${item.rank}`"
          class="wb-card p-3.5 transition hover:border-brand-500/40"
        >
          <div class="flex items-start gap-3">
            <!-- 名次 -->
            <div
              class="grid h-9 w-9 shrink-0 place-items-center rounded-md text-sm font-semibold"
              :class="item.rank <= 3 ? 'bg-brand-500 text-shell-950' : 'bg-white/5 text-slate-300'"
            >
              {{ item.rank }}
            </div>

            <!-- 主体 -->
            <div class="min-w-0 flex-1">
              <!-- 标题行 -->
              <div class="flex flex-wrap items-center gap-2">
                <button
                  type="button"
                  class="truncate text-[13.5px] font-medium text-brand-400 hover:text-brand-300 hover:underline"
                  :title="item.repo_url"
                  @click="onOpenRepo(item)"
                >
                  {{ item.repo }}
                </button>

                <span
                  class="shrink-0 rounded border px-1.5 py-0.5 text-[10.5px] font-medium"
                  :class="rankChangeClass(item)"
                >
                  {{ rankChangeText(item) }}
                </span>

                <el-tag v-if="item.language" size="small" effect="plain" type="info">
                  {{ item.language }}
                </el-tag>

                <span v-if="item.period_label" class="text-[11px] text-slate-500">
                  {{ item.period_label }}
                </span>

                <el-button
                  size="small"
                  text
                  :class="isFav(item.repo) ? '!text-amber-400' : '!text-slate-500 hover:!text-amber-300'"
                  :title="isFav(item.repo) ? '取消收藏' : '收藏'"
                  @click="toggleFav(item)"
                >
                  <el-icon><Star /></el-icon>
                </el-button>

                <el-button
                  v-if="aiEnabled"
                  size="small"
                  text
                  class="!ml-1 !px-1.5 !text-brand-300"
                  @click="onAIInterpret(item)"
                >
                  <el-icon class="mr-0.5"><MagicStick /></el-icon>
                  AI 解读
                </el-button>
              </div>

              <!-- 数值行 -->
              <div class="mt-1.5 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-slate-400">
                <span>
                  总星标
                  <span class="font-mono font-medium text-slate-200">{{ fmt(item.stars) }}</span>
                </span>
                <span>
                  本榜涨星
                  <span class="font-mono font-medium text-rose-400">{{ fmtGain(item.stars_gained) }}</span>
                </span>
                <span v-if="item.forks">
                  Fork
                  <span class="font-mono text-slate-300">{{ fmt(item.forks) }}</span>
                </span>
                <span v-if="item.score">
                  Score
                  <span class="font-mono text-slate-300">{{ fmt(item.score) }}</span>
                </span>
                <span v-if="item.contributors">
                  贡献者
                  <span class="font-mono text-slate-300">{{ item.contributors }}</span>
                </span>
                <span v-if="item.license_name">
                  {{ item.license_name }}
                </span>
              </div>

              <!-- 中文解读 -->
              <p v-if="item.description_zh" class="mt-2 text-[13px] leading-relaxed text-slate-300">
                {{ item.description_zh }}
              </p>
              <p v-else-if="item.description" class="mt-2 text-[13px] leading-relaxed text-slate-500">
                {{ item.description }}
              </p>

              <!-- 解决了什么问题 -->
              <div
                v-if="item.problem_solved_zh"
                class="mt-2 rounded-md border-l-2 border-brand-500/40 bg-brand-500/10 px-2.5 py-1.5"
              >
                <span class="text-[11px] font-medium text-brand-300">解决了什么</span>
                <p class="mt-0.5 text-[12.5px] leading-relaxed text-slate-300">
                  {{ item.problem_solved_zh }}
                </p>
              </div>

              <!-- 标签 + 历史 -->
              <div class="mt-2 flex flex-wrap items-center gap-1.5">
                <el-tag
                  v-for="tag in item.tags"
                  :key="tag"
                  size="small"
                  effect="plain"
                  class="!text-[10.5px]"
                >
                  {{ tag }}
                </el-tag>

                <span class="ml-auto text-[11px] text-slate-500">
                  <template v-if="item.times_listed > 1">
                    累计上榜 {{ item.times_listed }} 次 · 上次 {{ item.last_seen_date }}
                  </template>
                  <template v-else> 首次出现在 {{ item.first_seen_date || viewingDate }} </template>
                </span>
              </div>
            </div>
          </div>
        </article>
      </div>
    </div>

    <!-- 历史榜单日历弹窗 -->
    <el-dialog
      v-model="calendarOpen"
      title="历史榜单日历"
      width="540px"
      align-center
      class="wb-dialog"
    >
      <p class="mb-3 text-xs leading-relaxed text-slate-400">
        点选日历上有榜单的日期，即可查看当天「{{ result?.label || activeBoard?.label || '榜单' }}」的完整排名；
        灰色日期没有快照，不能选择。可翻月查看更早的记录。
      </p>
      <el-alert
        v-if="calendarError"
        class="mb-3"
        type="error"
        :closable="false"
        :title="`读取日历失败：${calendarError}`"
      />
      <el-skeleton v-else-if="calendarLoading" :rows="4" animated />
      <TrendCalendar
        v-else
        :days="calendarDays"
        :viewing-date="viewingDate"
        :latest-date="activeBoard?.latest_date || meta?.latest_date"
        @select="onPickDate"
      />
      <template #footer>
        <el-button size="small" @click="calendarOpen = false">关闭</el-button>
        <el-button
          v-if="isHistoricalView"
          size="small"
          type="primary"
          @click="backToLatest(); calendarOpen = false"
        >
          返回最新
        </el-button>
      </template>
    </el-dialog>

    <!-- 更新结果弹窗 -->
    <el-dialog
      v-model="updateDialog"
      title="更新数据"
      width="640px"
      align-center
      class="wb-dialog"
    >
      <div v-if="updateResult">
        <el-alert
          :type="updateResult.success ? 'success' : 'error'"
          :closable="false"
          :title="updateResult.success ? '采集成功，快照已刷新' : '更新未完成'"
        />
        <p v-if="updateResult.error" class="mt-2 text-xs text-rose-400">{{ updateResult.error }}</p>
        <div class="mt-3">
          <div class="mb-1 text-[11px] font-medium uppercase tracking-wide text-slate-500">
            采集脚本输出
          </div>
          <pre
            class="max-h-64 overflow-auto rounded-md border border-white/10 bg-shell-950 p-3 font-mono text-[11.5px] leading-relaxed text-slate-300 whitespace-pre-wrap"
          >{{ updateResult.output || '（无输出）' }}</pre>
        </div>
      </div>
      <template #footer>
        <el-button size="small" @click="updateDialog = false">关闭</el-button>
      </template>
    </el-dialog>

    <!-- AI 解读弹窗 -->
    <el-dialog
      v-model="aiDialog"
      title="AI 解读"
      width="600px"
      align-center
      class="wb-dialog"
    >
      <div v-if="aiTarget" class="mb-2 text-sm text-slate-400">
        仓库：<span class="font-medium text-brand-300">{{ aiTarget.repo }}</span>
        <span v-if="aiTarget.language" class="ml-2 text-slate-500">{{ aiTarget.language }}</span>
      </div>

      <el-skeleton v-if="aiLoading" :rows="5" animated />
      <el-alert
        v-else-if="aiError"
        type="error"
        :closable="false"
        :title="aiError"
      />
      <template v-else>
        <div class="rounded-md border border-white/10 bg-shell-950 p-3.5 text-[13.5px] leading-relaxed text-slate-200">
          <span class="mr-2 text-[11px] font-medium uppercase tracking-wide text-brand-300">介绍</span>
          {{ aiDesc || '（模型未返回介绍）' }}
        </div>
        <div
          v-if="aiProblem"
          class="mt-2 rounded-md border-l-2 border-brand-500/40 bg-brand-500/10 px-3 py-2.5 text-[13px] leading-relaxed text-slate-200"
        >
          <span class="mr-2 text-[11px] font-medium text-brand-300">解决了什么</span>
          {{ aiProblem }}
        </div>
        <p class="mt-2 text-[11px] text-slate-500">已缓存到本地，榜单卡片与刷新后会直接显示。</p>
      </template>
      <template #footer>
        <el-button size="small" @click="aiDialog = false">关闭</el-button>
      </template>
    </el-dialog>
  </div>
</template>

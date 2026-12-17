<script setup lang="ts">
/**
 * TrendShift 榜单视图。
 *
 * 六个榜单共用本组件，靠 viewKey 解析出 source 区分。
 * 数据来自 Go 侧 internal/trendshift（直读工作台库），
 * 历史上下文（是否首次上榜 / 名次变化）由读层计算。
 *
 * 本视图能力：
 *   - 「更新数据」：后端 Go 采集器抓取 trendshift.io 并写入本地数据库（点击更新）；
 *   - 后台自动采集完成时会收到 trend:updated 事件并自动刷新（自身更新）；
 *   - 每条仓库的「AI 解读」：用系统浏览器打开 zread.ai 上该仓库的解读页（外链，不依赖本地模型）；
 *   - 「收藏」：新增成功时从星标按钮处爆开一簇花瓣，标题行末尾盖上「已收藏」方印；
 *   - 「历史日历」：按日期查看任意一天有快照的榜单，日历对有数据的日期着色区分；
 *   - 「快照步进器」：顶部读数行里「快照」日期两侧的箭头，在有快照的历史日之间前后跳，
 *     并支持键盘 ←/→（焦点不在输入框、且本页可见时才响应）。
 */
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'

import { useTabActive } from '@/composables/useTabActive'

import {
  fetchTrendCalendar,
  fetchTrendList,
  fetchTrendMeta,
  isWailsRuntime,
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
import TrendCalendar from '@/components/baili-work/TrendCalendar.vue'
import TrendRow from '@/components/trend/TrendRow.vue'
import TrendCard from '@/components/trend/TrendCard.vue'
import TrendViewSwitch from '@/components/trend/TrendViewSwitch.vue'
import { trendViewMode } from '@/utils/trend-view-mode'
import { burstPetals, petalOrigin } from '@/utils/petals'
import { getDateLocale, useI18n } from '@/i18n'
import { notifyActionError, saveDraftAsNote, saveDraftAsTodo } from '@/api/workbench'
import { useNavigationStore } from '@/stores/navigation'
import { buildNoteFromTrendRepo, buildTodoFromLink } from '@/utils/workbench-handoff'
import type { TabItem } from '@/types/tab'
import type { UpdateResult } from '@/types/settings'

const props = defineProps<{ tab?: TabItem }>()

const { t, locale } = useI18n()
const navStore = useNavigationStore()
const canSaveNote = computed(() => !!navStore.findByViewKey('notes'))
const canAddTodo = computed(() => !!navStore.findByViewKey('todo'))

const KNOWN_BOARDS = new Set([
  'daily',
  'weekly',
  'monthly',
  'yearly',
  'live-mentions',
  'github-trending',
])

async function onRepoToNote(item: TrendItem): Promise<void> {
  try {
    await saveDraftAsNote(buildNoteFromTrendRepo(item))
  } catch (err) {
    notifyActionError(t('trend.msg.toNoteFailed'), err)
  }
}

async function onRepoToTodo(item: TrendItem): Promise<void> {
  const url = item.repo_url || `https://github.com/${item.repo}`
  const summary =
    locale.value === 'zh-CN'
      ? item.description_zh || item.description
      : item.description || item.description_zh
  try {
    await saveDraftAsTodo(
      buildTodoFromLink(t('trend.handoff.todoPrefix'), item.repo, summary, url),
    )
  } catch (err) {
    notifyActionError(t('trend.msg.toTodoFailed'), err)
  }
}

/** 浏览器预览模式（脱离 Wails 单独调界面）：数据来自 api/preview-trend.ts */
const previewMode = !isWailsRuntime()

/** 预览模式下取样例数据模块；生产构建里 import 分支会被摇树移除 */
async function previewTrend() {
  if (!import.meta.env.DEV) {
    throw new Error(t('trend.msg.previewError'))
  }
  return import('@/api/preview-trend')
}

const viewKey = computed(() => props.tab?.viewKey ?? '')
const source = computed(() => VIEW_TO_SOURCE[viewKey.value] ?? 'daily')

const loading = ref(false)
const refreshing = ref(false)
const updating = ref(false)
const error = ref('')
const meta = ref<TrendMeta | null>(null)
const result = ref<TrendListResult | null>(null)

/** 本页根节点：键盘守卫用它判断「本页当前是否真的可见」（未激活的标签页用 v-show 隐藏） */
const rootEl = ref<HTMLElement | null>(null)

/** 列表请求序号：连点翻页时丢弃过期响应，避免旧日期的结果盖掉新选中的日期 */
let loadSeq = 0

// 历史日历：有快照的日期 + 当前选中的历史日期（空串 = 看最新一天）
const calendarDays = ref<TrendCalendarDay[]>([])
const calendarLoading = ref(false)
const calendarError = ref('')
const calendarOpen = ref(false)
const selectedDate = ref('')

// AI 是否启用（仅决定「批量补全解读」入口；单仓库「AI 解读」是外链，始终展示）
const aiEnabled = ref(false)

// 收藏集合：进入页面时拉取全部已收藏 repo，用于列表星标状态与乐观切换
const favSet = ref<Set<string>>(new Set())
// 正在切换收藏的仓库（防止连点重复请求）
const favBusy = ref('')

/** 拉取已收藏集合 */
async function loadFavSet(): Promise<void> {
  try {
    const list = previewMode ? (await previewTrend()).previewFavorites() : await listFavorites()
    favSet.value = new Set(list.map((f) => f.repo))
  } catch (err) {
    logger.warn('读取收藏集合失败', String(err))
  }
}

/** 某仓库是否已收藏 */
function isFav(repo: string): boolean {
  return favSet.value.has(repo)
}

/** 切换收藏状态（乐观更新 + 失败回滚；新增成功时散花） */
async function toggleFav(item: TrendItem, ev: MouseEvent): Promise<void> {
  if (favBusy.value) return
  // 事件坐标必须在 await 之前取：浏览器在事件派发结束后会清空 currentTarget
  const origin = petalOrigin(ev)
  const repo = item.repo
  favBusy.value = repo
  const wasFav = isFav(repo)
  // 乐观更新集合
  const next = new Set(favSet.value)
  if (wasFav) next.delete(repo)
  else next.add(repo)
  favSet.value = next
  // 预览模式没有后端：只做本地切换，保证交互与动效可完整走查
  if (previewMode) {
    favBusy.value = ''
    if (!wasFav) {
      burstPetals(origin.x, origin.y)
      ElMessage.success(t('trend.msg.favAdded', { repo }))
    }
    return
  }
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
        // 后端 Item 对这两列加了 omitempty，无解读时字段会缺失，补空串避免绑定拿到 undefined
        description_zh: item.description_zh || '',
        problem_solved_zh: item.problem_solved_zh || '',
        tags: item.tags ?? [],
        stars: item.stars,
        forks: item.forks,
        score: item.score,
      })
      // 只在「新增收藏成功」时散花；失败回滚与取消收藏都不放
      burstPetals(origin.x, origin.y)
      ElMessage.success(t('trend.msg.favAdded', { repo }))
    }
  } catch (err) {
    // 回滚
    const rollback = new Set(favSet.value)
    if (wasFav) rollback.add(repo)
    else rollback.delete(repo)
    favSet.value = rollback
    ElMessage.error(err instanceof Error ? err.message : t('trend.msg.favFailed'))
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

// 采集成功后自动关闭：默认 3 秒，倒计时逐秒递减；失败时保持 0（不自动关闭）
const AUTO_CLOSE_SECONDS = 3
const updateCloseCountdown = ref(0)
let updateCloseTimer: ReturnType<typeof setInterval> | null = null

/** 清除自动关闭定时器与倒计时（手动关闭 / 重新更新 / 弹窗关闭动画结束 / 卸载时调用） */
function resetAutoClose(): void {
  if (updateCloseTimer) {
    clearInterval(updateCloseTimer)
    updateCloseTimer = null
  }
  updateCloseCountdown.value = 0
}

/** 采集成功弹窗：3 秒倒计时结束后自动关闭；弹窗已被用户关掉则直接返回 */
function startAutoClose(): void {
  if (!updateDialog.value) return
  resetAutoClose()
  updateCloseCountdown.value = AUTO_CLOSE_SECONDS
  updateCloseTimer = setInterval(() => {
    updateCloseCountdown.value -= 1
    if (updateCloseCountdown.value <= 0) {
      resetAutoClose()
      updateDialog.value = false
    }
  }, 1000)
}

/** 手动关闭「更新数据」弹窗：同时停掉自动关闭倒计时 */
function closeUpdateDialog(): void {
  resetAutoClose()
  updateDialog.value = false
}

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

const sortOptions = computed(() => [
  { label: t('trend.sort.rank'), value: 'rank' },
  { label: t('trend.sort.starsGained'), value: 'stars_gained' },
  { label: t('trend.sort.stars'), value: 'stars' },
  { label: t('trend.sort.timesListed'), value: 'times_listed' },
  { label: t('trend.sort.repo'), value: 'repo' },
  { label: t('trend.sort.language'), value: 'language' },
])

async function loadMeta(): Promise<void> {
  try {
    meta.value = previewMode ? (await previewTrend()).previewTrendMeta() : await fetchTrendMeta()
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
    calendarDays.value = previewMode
      ? (await previewTrend()).previewTrendCalendar(source.value)
      : await fetchTrendCalendar(source.value)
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
  const seq = (loadSeq += 1)
  loading.value = true
  error.value = ''
  try {
    const opts = {
      source: source.value,
      date: selectedDate.value || undefined,
      keyword: keyword.value,
      sortBy: sortBy.value,
      order: order.value,
      onlyNew: onlyNew.value,
    }
    const res = previewMode ? (await previewTrend()).previewTrendList(opts) : await fetchTrendList(opts)
    // 期间又发了新请求：本次结果已过期，直接丢弃（loading 交给最新那次收尾）
    if (seq !== loadSeq) return
    result.value = res
  } catch (err) {
    if (seq !== loadSeq) return
    error.value = err instanceof Error ? err.message : String(err)
    result.value = null
    logger.error('查询榜单失败', source.value, selectedDate.value, error.value)
  } finally {
    if (seq === loadSeq) loading.value = false
  }
}

/** 跳到指定日期（传最新一天时用空串表示「跟随最新」，与日历选中逻辑一致） */
function jumpToDate(date: string): void {
  const latest = activeBoard.value?.latest_date || meta.value?.latest_date || ''
  selectedDate.value = date === latest ? '' : date
  void loadList()
}

/** 日历选中有快照的日期 → 切换到该日历史榜单 */
function onPickDate(date: string): void {
  jumpToDate(date)
  calendarOpen.value = false
}

/** 回到最新一天的榜单 */
function backToLatest(): void {
  selectedDate.value = ''
  void loadList()
}

// ---------------------------------------------------------------------------
// 快照翻页：只在「有快照的日期」之间前后移动
// ---------------------------------------------------------------------------

/** 当前榜单有快照的日期（升序）；后端已按日期升序下发，这里再兜一层 */
const tabActive = useTabActive()

const snapshotDates = computed(() =>
  calendarDays.value.map((d) => d.date).toSorted(),
)

/** 当前查看日期在快照序列里的下标；不在序列中（元信息刚刷新、日历没加载完）时为 -1 */
const viewingIndex = computed(() => snapshotDates.value.indexOf(viewingDate.value))

/** 上一份 / 下一份快照的日期；空串表示已到头，按钮置灰 */
const prevDate = computed(() => {
  const i = viewingIndex.value
  return i > 0 ? snapshotDates.value[i - 1] : ''
})

const nextDate = computed(() => {
  const i = viewingIndex.value
  return i >= 0 && i < snapshotDates.value.length - 1 ? snapshotDates.value[i + 1] : ''
})

/** 步进器只在「至少有 2 天快照」时出现：只有一天时前后都是空的，留着反而碍眼 */
const canStep = computed(() => snapshotDates.value.length > 1)

/** 位置读数，如 3 / 12 */
const positionText = computed(() =>
  viewingIndex.value < 0
    ? `— / ${snapshotDates.value.length}`
    : `${viewingIndex.value + 1} / ${snapshotDates.value.length}`,
)

/** 前/后移动一格；越界或当前日期不在序列中时什么都不做 */
function stepSnapshot(delta: number): void {
  const i = viewingIndex.value
  if (i < 0) return
  const target = snapshotDates.value[i + delta]
  if (!target) return
  jumpToDate(target)
}

/** 焦点在输入类控件里时不抢按键（搜索框要能正常移光标） */
function isTypingTarget(target: EventTarget | null): boolean {
  const el = target as HTMLElement | null
  if (!el) return false
  const tag = el.tagName
  return tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || el.isContentEditable
}

/**
 * ←/→ 翻上一份 / 下一份快照。
 *
 * 视图容器用 v-show 保留所有打开的标签页，隐藏页依然挂着监听，
 * 所以必须双重守卫：① 本页根节点可见（offsetParent 为 null 即被 display:none 隐藏）；
 * ② 日历/更新弹窗打开时不响应，避免背景列表跟着翻。
 */
function onHotkey(e: KeyboardEvent): void {
  if (!tabActive.value) return
  if (e.metaKey || e.ctrlKey || e.altKey || e.shiftKey) return
  if (e.key !== 'ArrowLeft' && e.key !== 'ArrowRight') return
  if (calendarOpen.value || updateDialog.value) return
  if (isTypingTarget(e.target)) return
  if (!rootEl.value || rootEl.value.offsetParent === null) return
  if (!canStep.value) return
  e.preventDefault()
  stepSnapshot(e.key === 'ArrowLeft' ? -1 : 1)
}

/** 「更新数据」：后端 Go 采集器抓取 trendshift.io 并写入本地数据库（期间展示实时日志进度） */
async function onUpdate(): Promise<void> {
  updating.value = true
  resetAutoClose()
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
      ElMessage.success(t('trend.msg.updated'))
      startAutoClose()
    } else {
      ElMessage.warning(t('trend.msg.updatePartial'))
    }
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
    ElMessage.error(t('trend.msg.updateFailed', { error: error.value }))
  } finally {
    if (updateTimer) {
      clearInterval(updateTimer)
      updateTimer = null
    }
    updating.value = false
  }
}

/** 仅重新读取本地工作台库，不做采集 */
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

/** 由 owner/name 拼 zread.ai 仓库解读页地址；异常仓库名返回空串 */
function zreadUrl(repo: string): string {
  const slug = repo.trim().replace(/^\/+|\/+$/g, '')
  if (!slug || slug.includes('://')) return ''
  const parts = slug.split('/').filter(Boolean).map(encodeURIComponent)
  if (parts.length === 0) return ''
  return `https://zread.ai/${parts.join('/')}`
}

/**
 * 「AI 解读」用系统浏览器打开 zread.ai 上的仓库解读页，
 * 例：pingdotgg/t3code → https://zread.ai/pingdotgg/t3code。
 * 属于外链能力，不依赖本地 AI 配置，因此每个仓库常驻显示。
 */
function onAIInterpret(item: TrendItem): void {
  const url = zreadUrl(item.repo)
  if (!url) {
    ElMessage.warning(t('trend.msg.invalidRepo', { repo: item.repo }))
    return
  }
  void openExternal(url).catch((err: unknown) => {
    ElMessage.error(err instanceof Error ? err.message : t('trend.msg.openZreadFailed'))
  })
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
    ElMessage.info(t('trend.batch.allDone'))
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
    ElMessage.info(t('trend.batch.stopped', { done: succeeded, total: batchTotal.value }))
  } else if (batchFailed.value > 0) {
    ElMessage.warning(
      autoAborted
        ? t('trend.batch.abortedSummary', {
            limit: BATCH_FAIL_ABORT,
            done: succeeded,
            total: batchTotal.value,
            failed: batchFailed.value,
          })
        : t('trend.batch.failedSummary', {
            done: succeeded,
            total: batchTotal.value,
            failed: batchFailed.value,
          }),
    )
  } else {
    ElMessage.success(t('trend.batch.completed', { total: batchTotal.value }))
  }
}

/** 后台自动采集完成时触发：刷新元信息、日历与列表（新的一天会多出可选日期） */
function handleTrendUpdated(m: TrendMeta): void {
  meta.value = m
  void loadCalendar()
  void loadList()
  const ai = m.autoInterpret
  if (ai && ai.succeeded > 0) {
    ElMessage.info(
      ai.failed > 0
        ? t('trend.msg.autoUpdatedAiWithFail', { succeeded: ai.succeeded, failed: ai.failed })
        : t('trend.msg.autoUpdatedAi', { succeeded: ai.succeeded }),
    )
  } else {
    ElMessage.info(t('trend.msg.autoUpdated'))
  }
}

let offTrendUpdated: (() => void) | null = null
let offTrendUpdateLog: (() => void) | null = null

/** 千分位 */
function fmt(v: number): string {
  if (!v) return '—'
  return v.toLocaleString(getDateLocale())
}

/** 榜单标题（优先走多语言词典，未知榜单回退后端下发名） */
const boardLabel = computed(() => {
  if (KNOWN_BOARDS.has(source.value)) return t(`trend.board.${source.value}`)
  return result.value?.label || activeBoard.value?.label || t('trend.board.fallback')
})

/** 榜单编码：右上角的仪器铭牌，如 TRENDSHIFT · DAILY */
const boardCode = computed(() => (source.value || 'trend').replace(/-/g, ' ').toUpperCase())

/** 元信息条上的时效提示 */
const staleText = computed(() => {
  const m = meta.value
  if (!m) return t('trend.stale.loading')
  if (m.load_error) return t('trend.stale.error')
  if (!m.latest_date) return t('common.noData')
  if (m.is_stale) return t('trend.stale.behind', { days: m.stale_days })
  return t('trend.stale.fresh')
})

/** 时效指示灯：最新常亮绿点，滞后琥珀，异常玫红 */
const staleDot = computed(() => {
  const m = meta.value
  if (!m || m.load_error) return 'bg-rose-400'
  if (m.is_stale) return 'bg-amber-400'
  return 'bg-emerald-400'
})

/** 历史提示：历史视图下说明口径，否则提示累计天数与日历入口 */
const historyHint = computed(() => {
  const m = meta.value
  if (!m) return ''
  if (m.load_error) return m.load_error
  if (isHistoricalView.value) {
    return t('trend.hint.historical', { date: viewingDate.value })
  }
  if (!m.has_history) {
    return t('trend.hint.singleDay')
  }
  return ''
})

/** 提示染色：只有需要用户注意（无历史 / 加载失败）时才用琥珀 */
const hintClass = computed(() => {
  const m = meta.value
  if (!m) return 'text-c-placeholder'
  if (m.load_error) return 'text-rose-400'
  if (!m.has_history) return 'text-amber-300/85'
  return 'text-c-placeholder'
})

/** 排序方向：一个按钮循环切换，省掉一组 radio 的占地与噪音 */
function toggleOrder(): void {
  order.value = order.value === 'asc' ? 'desc' : 'asc'
}

/** 本榜最大涨星，供行内读数带换算条宽 */
const maxGain = computed(() => {
  let max = 0
  for (const it of items.value) {
    const v = it.mention_platforms.length ? it.like_count : it.stars_gained
    if (v > max) max = v
  }
  return max
})

/** 历史提示：历史视图下说明口径，否则提示累计天数与日历入口 */
watch([sortBy, order, onlyNew], () => {
  void loadList()
})

watch(keyword, () => {
  void loadList()
})

// 切换榜单：各榜可用的快照日期不同，清空历史选择与旧日历后重拉日历与列表
watch(source, () => {
  selectedDate.value = ''
  calendarDays.value = []
  void loadCalendar()
  void loadList()
})

onMounted(() => {
  void loadMeta()
  void loadCalendar()
  void loadList()
  // 拉取已收藏集合（决定列表星标状态），失败不影响榜单本身
  void loadFavSet()
  // 读取 AI 启用状态（仅决定「批量补全解读」入口是否展示），失败不影响榜单本身
  if (previewMode) {
    aiEnabled.value = true
  } else {
  void getSettings()
    .then((s) => {
      aiEnabled.value = s.ai.enabled
    })
    .catch(() => {
      aiEnabled.value = false
    })
  }
  // 订阅后台自动更新事件（预览模式没有事件总线，跳过）
  if (!previewMode) {
    offTrendUpdated = onTrendUpdated(handleTrendUpdated)
    // 订阅「更新数据」实时日志（仅 updating 期间展示）
    offTrendUpdateLog = onTrendUpdateLog((line) => {
      updateLogs.value.push(line)
      if (updateLogs.value.length > 200) {
        updateLogs.value.splice(0, updateLogs.value.length - 200)
      }
    })
  }
  document.addEventListener('keydown', onHotkey)
})

onUnmounted(() => {
  document.removeEventListener('keydown', onHotkey)
  offTrendUpdated?.()
  offTrendUpdateLog?.()
  if (updateTimer) {
    clearInterval(updateTimer)
    updateTimer = null
  }
  resetAutoClose()
})
</script>

<template>
  <div ref="rootEl" class="flex h-full min-h-0 flex-col">
    <!-- 顶部：榜单控制台（标识 / 读数 / 操作 / 工具条） -->
    <header class="shrink-0 border-b border-c-border-soft bg-c-surface px-6 pb-3 pt-4">
      <div class="flex flex-wrap items-start justify-between gap-x-6 gap-y-3">
        <div class="min-w-0">
          <!-- 榜单标识 + 数据时效 + 数据来源外链 -->
          <div class="flex flex-wrap items-center gap-x-2 gap-y-1">
            <span class="wb-eyebrow">{{ boardCode }}</span>
            <span class="h-2.5 w-px bg-c-border" aria-hidden="true" />
            <span class="flex items-center gap-1.5 text-[10.5px] text-c-muted">
              <span class="h-1.5 w-1.5 rounded-full" :class="staleDot" />
              {{ staleText }}
            </span>
            <span class="h-2.5 w-px bg-c-border" aria-hidden="true" />
            <button
              type="button"
              class="inline-flex items-center gap-1 text-[10.5px] text-c-muted transition-colors hover:text-brand-400"
              :title="`前往 TrendShift 原站查看：${activeBoard?.url || 'https://trendshift.io/'}`"
              @click="openExternal(activeBoard?.url || 'https://trendshift.io/')"
            >
              <el-icon :size="11" aria-hidden="true"><Link /></el-icon>
              <span>数据来源：TrendShift</span>
            </button>
          </div>

          <h1 class="mt-1.5 flex flex-wrap items-baseline gap-x-3 gap-y-1">
            <span class="font-display text-[19px] font-semibold leading-tight tracking-[-0.01em] text-c-strong">
              {{ boardLabel }}
            </span>
            <span v-if="newCount > 0" class="text-[11.5px] tabular-nums text-brand-300">
              {{ t('trend.header.newCount', { count: newCount }) }}
            </span>
            <span v-if="isHistoricalView" class="hist-flag">{{ t('trend.header.historicalFlag') }}</span>
          </h1>

          <!-- 读数行：标签小字 + 等宽数值，比一串 el-tag 安静得多 -->
          <dl class="mt-2 flex flex-wrap items-baseline gap-x-5 gap-y-1">
            <!-- 快照读数：直接做成步进器 —— 日期两侧的箭头在「有快照的历史日」之间前后跳 -->
            <div class="flex items-center gap-1.5">
              <dt class="text-[10px] uppercase tracking-[0.12em] text-c-placeholder">
                {{ t('trend.metric.snapshot') }}
              </dt>
              <dd v-if="canStep" class="step-box">
                <button
                  type="button"
                  class="step-arrow"
                  :disabled="!prevDate"
                  :title="prevDate ? t('trend.step.prev', { date: prevDate }) : t('trend.step.earliest')"
                  :aria-label="prevDate ? t('trend.step.prev', { date: prevDate }) : t('trend.step.earliest')"
                  @click="stepSnapshot(-1)"
                >
                  <el-icon><ArrowLeft /></el-icon>
                </button>
                <span class="step-date" :class="isHistoricalView ? 'is-hist' : ''">
                  {{ viewingDate || '—' }}
                </span>
                <button
                  type="button"
                  class="step-arrow"
                  :disabled="!nextDate"
                  :title="nextDate ? t('trend.step.next', { date: nextDate }) : t('trend.step.latest')"
                  :aria-label="nextDate ? t('trend.step.next', { date: nextDate }) : t('trend.step.latest')"
                  @click="stepSnapshot(1)"
                >
                  <el-icon><ArrowRight /></el-icon>
                </button>
                <span class="step-pos">{{ positionText }}</span>
              </dd>
              <dd v-else class="font-mono text-[11.5px] tabular-nums text-c-secondary">
                {{ viewingDate || '—' }}
              </dd>
            </div>
            <div v-if="meta" class="flex items-baseline gap-1.5">
              <dt class="text-[10px] uppercase tracking-[0.12em] text-c-placeholder">
                {{ t('trend.metric.history') }}
              </dt>
              <dd class="font-mono text-[11.5px] tabular-nums text-c-secondary">
                {{ t('trend.metric.days', { count: meta.snapshot_days }) }}
              </dd>
            </div>
            <div v-if="meta" class="flex items-baseline gap-1.5">
              <dt class="text-[10px] uppercase tracking-[0.12em] text-c-placeholder">
                {{ t('trend.metric.repos') }}
              </dt>
              <dd class="font-mono text-[11.5px] tabular-nums text-c-secondary">
                {{ fmt(meta.total_repos) }}
              </dd>
            </div>
            <div v-if="meta?.profiled_zh" class="flex items-baseline gap-1.5">
              <dt class="text-[10px] uppercase tracking-[0.12em] text-c-placeholder">
                {{ t('trend.metric.summaries') }}
              </dt>
              <dd class="font-mono text-[11.5px] tabular-nums text-c-secondary">
                {{ fmt(meta.profiled_zh) }}
              </dd>
            </div>
          </dl>
        </div>

        <!-- 操作：安静的次要动作用 text，只有「更新数据」是有重量的按钮 -->
        <div class="flex shrink-0 flex-wrap items-center gap-1">
          <el-button v-if="isHistoricalView" size="small" text type="warning" @click="backToLatest">
            {{ t('trend.action.backToLatest') }}
          </el-button>
          <el-button size="small" text @click="calendarOpen = true">
            <el-icon class="mr-1"><Calendar /></el-icon>
            {{ isHistoricalView ? t('trend.action.historyShort') : t('trend.action.calendar') }}
          </el-button>
          <el-button size="small" text :loading="refreshing" @click="onRefresh">
            {{ t('trend.action.reloadLocal') }}
          </el-button>
          <el-tooltip
            v-if="aiEnabled"
            :content="t('trend.action.batchTip')"
          >
            <el-button
              size="small"
              text
              :loading="batchRunning"
              :disabled="updating"
              class="!text-amber-300/90 hover:!bg-amber-500/10"
              @click="onBatchInterpret"
            >
              <el-icon class="mr-1"><MagicStick /></el-icon>
              {{
                batchRunning
                  ? t('trend.action.batchRunning', { done: batchDone, total: batchTotal })
                  : missingCount > 0
                    ? t('trend.action.batchCount', { count: missingCount })
                    : t('trend.action.batch')
              }}
            </el-button>
          </el-tooltip>
          <el-button v-if="activeBoard" size="small" text @click="onOpenBoard">
            {{ t('trend.action.sourceSite') }}
          </el-button>
          <span class="mx-1.5 h-4 w-px bg-c-border" aria-hidden="true" />
          <el-button size="small" type="primary" :loading="updating" @click="onUpdate">
            <el-icon class="mr-1"><Refresh /></el-icon>
            {{ updating ? t('trend.action.updating') : t('trend.action.updateData') }}
          </el-button>
        </div>
      </div>

      <!-- 工具条：搜索 / 排序 / 方向 / 只看首上 -->
      <div class="mt-3 flex flex-wrap items-center gap-1.5 border-t border-c-border-soft pt-3">
        <el-input
          v-model="keyword"
          size="small"
          :placeholder="t('trend.search.placeholder')"
          clearable
          class="!w-56"
        >
          <template #prefix>
            <el-icon><Search /></el-icon>
          </template>
        </el-input>

        <span class="mx-0.5 h-4 w-px bg-c-border" aria-hidden="true" />

        <el-select v-model="sortBy" size="small" class="!w-[132px]">
          <el-option v-for="opt in sortOptions" :key="opt.value" :label="opt.label" :value="opt.value" />
        </el-select>

        <button
          type="button"
          class="tb"
          :title="order === 'asc' ? t('trend.sort.ascTip') : t('trend.sort.descTip')"
          @click="toggleOrder"
        >
          <el-icon><component :is="order === 'asc' ? 'SortUp' : 'SortDown'" /></el-icon>
          <span>{{ order === 'asc' ? t('trend.sort.asc') : t('trend.sort.desc') }}</span>
        </button>

        <button type="button" class="tb tb-toggle" :class="onlyNew ? 'tb-on' : ''" @click="onlyNew = !onlyNew">
          <span class="tb-led" />
          {{ t('trend.filter.onlyNew') }}
        </button>

        <span class="ml-auto flex items-baseline gap-1.5 text-[11px] tabular-nums text-c-placeholder">
          {{ t('trend.toolbar.totalCount', { count: result?.total ?? 0 }) }}
          <template v-if="loading && items.length">
            <span class="ml-1 h-1.5 w-1.5 animate-pulse rounded-full bg-brand-400" />
          </template>
        </span>

        <span class="mx-0.5 h-4 w-px bg-c-border" aria-hidden="true" />
        <TrendViewSwitch />
      </div>

      <!-- 口径提示：一行淡字代替整块 el-alert，警告态才染琥珀 -->
      <p v-if="historyHint" class="mt-2 flex items-start gap-1.5 text-[11px] leading-relaxed" :class="hintClass">
        <span class="mt-[7px] h-1 w-1 shrink-0 rounded-full bg-current opacity-70" aria-hidden="true" />
        <span>{{ historyHint }}</span>
      </p>

      <!-- 更新数据实时进度（脚本无百分比，用不确定进度条 + 耗时 + 实时日志表达） -->
      <div v-if="updating" class="mt-3 rounded-lg border border-brand-500/25 bg-brand-500/[0.06] px-3 py-2.5">
        <div class="flex items-center gap-3">
          <div class="run-track">
            <span class="run-bar is-indeterminate" />
          </div>
          <span class="shrink-0 font-mono text-[11px] tabular-nums text-brand-300">
            {{ updateElapsed }}s
          </span>
        </div>
        <pre
          v-if="updateLogs.length"
          class="mt-2 max-h-32 overflow-auto rounded-md border border-c-border-soft bg-c-bg px-2.5 py-2 font-mono text-[11px] leading-relaxed text-c-muted whitespace-pre-wrap"
        >{{ updateLogs.slice(-30).join('\n') }}</pre>
      </div>

      <!-- AI 批量补全进度 -->
      <div v-if="batchRunning" class="mt-3 rounded-lg border border-amber-500/25 bg-amber-500/[0.06] px-3 py-2.5">
        <div class="flex items-center gap-3">
          <div class="run-track">
            <span class="run-bar is-determinate bg-amber-400/80" :style="{ width: `${batchPct}%` }" />
          </div>
          <span class="shrink-0 font-mono text-[11px] tabular-nums text-amber-300">
            {{ batchDone }}/{{ batchTotal }}
          </span>
          <button type="button" class="tb tb-danger" @click="batchStopFlag = true">
            {{ t('trend.batch.stop') }}
          </button>
        </div>
        <p class="mt-1.5 truncate text-[11px] text-c-placeholder">
          {{ t('trend.batch.runningHint', { repo: batchCurrent }) }}
        </p>
      </div>

      <!-- AI 补全失败原因：常驻展示到下次运行，便于自助排障 -->
      <div v-if="batchError" class="mt-3 rounded-lg border border-rose-500/25 bg-rose-500/[0.06] px-3 py-2.5">
        <div class="flex items-start justify-between gap-3">
          <div class="min-w-0">
            <div class="text-[11.5px] font-medium text-rose-300">{{ t('trend.batch.errorTitle') }}</div>
            <pre class="mt-1 whitespace-pre-wrap break-all font-mono text-[11px] leading-relaxed text-c-muted">{{ batchError }}</pre>
            <p class="mt-1 text-[11px] leading-relaxed text-c-placeholder">
              {{ t('trend.batch.errorHelp') }}
            </p>
          </div>
          <button type="button" class="tb" @click="batchError = ''">{{ t('common.close') }}</button>
        </div>
      </div>
    </header>

    <!-- 主体：仓库列表 -->
    <div class="min-h-0 flex-1 overflow-auto px-6 py-4">
      <!-- 骨架：形状对齐真实行，加载完不跳版 -->
      <div v-if="loading && items.length === 0" class="space-y-1.5">
        <div v-for="k in 6" :key="k" class="skeleton-row">
          <div class="sk-rank" />
          <div class="min-w-0 flex-1 space-y-2">
            <div class="sk-line w-1/3" />
            <div class="sk-line w-4/5" />
            <div class="sk-line w-2/3" />
          </div>
        </div>
      </div>

      <div v-else-if="error" class="empty">
        <p class="text-[12.5px] text-c-secondary">{{ error }}</p>
        <button type="button" class="tb mt-3" @click="loadList">{{ t('common.retry') }}</button>
      </div>

      <div v-else-if="items.length === 0" class="empty">
        <p class="text-[12.5px] text-c-secondary">
          {{ keyword || onlyNew ? t('trend.empty.noMatch') : t('trend.empty.noData') }}
        </p>
        <p class="mt-1 text-[11px] text-c-placeholder">
          {{ keyword || onlyNew ? t('trend.empty.noMatchHint') : t('trend.empty.noDataHint') }}
        </p>
        <button
          v-if="keyword || onlyNew"
          type="button"
          class="tb mt-3"
          @click="keyword = ''; onlyNew = false"
        >
          {{ t('trend.empty.clearFilters') }}
        </button>
      </div>

      <!-- 列表模式：名次 / 简介 / 涨星读数带 + 完整操作（首屏以下启用 content-visibility: auto） -->
      <div v-else-if="trendViewMode === 'list'" class="space-y-1.5">
        <TrendRow
          v-for="(item, i) in items"
          :key="`${item.repo}-${item.rank}`"
          :class="i >= 4 ? 'wb-cv-auto' : ''"
          :item="item"
          :index="i"
          :max-gain="maxGain"
          :fav="isFav(item.repo)"
          :can-note="canSaveNote"
          :can-todo="canAddTodo"
          @open="onOpenRepo"
          @fav="toggleFav"
          @ai="onAIInterpret"
          @to-note="onRepoToNote"
          @to-todo="onRepoToTodo"
        />
      </div>

      <!-- 卡片模式：一行多张、按容器宽度自动换行的流体网格；只保留精简信息 -->
      <div v-else class="card-grid">
        <TrendCard
          v-for="(item, i) in items"
          :key="`${item.repo}-${item.rank}`"
          :class="i >= 6 ? 'wb-cv-auto' : ''"
          :item="item"
          :index="i"
          :max-gain="maxGain"
          :fav="isFav(item.repo)"
          @open="onOpenRepo"
          @fav="toggleFav"
        />
      </div>
    </div>

    <!-- 历史榜单日历弹窗 -->
    <el-dialog
      v-model="calendarOpen"
      :title="t('trend.calDialog.title')"
      width="560px"
      align-center
      class="wb-dialog"
    >
      <p class="mb-3 text-[11.5px] leading-relaxed text-c-muted">
        {{ t('trend.calDialog.desc', { board: boardLabel }) }}
      </p>
      <p v-if="calendarError" class="mb-3 flex items-start gap-1.5 text-[11px] leading-relaxed text-rose-400">
        <span class="mt-[7px] h-1 w-1 shrink-0 rounded-full bg-current" aria-hidden="true" />
        <span>{{ t('trend.calDialog.loadError', { error: calendarError }) }}</span>
      </p>
      <el-skeleton v-else-if="calendarLoading" :rows="4" animated />
      <TrendCalendar
        v-else
        :days="calendarDays"
        :viewing-date="viewingDate"
        :latest-date="activeBoard?.latest_date || meta?.latest_date"
        @select="onPickDate"
      />
      <template #footer>
        <el-button size="small" @click="calendarOpen = false">{{ t('common.close') }}</el-button>
        <el-button
          v-if="isHistoricalView"
          size="small"
          type="primary"
          @click="backToLatest(); calendarOpen = false"
        >
          {{ t('trend.action.backToLatest') }}
        </el-button>
      </template>
    </el-dialog>

    <!-- 更新结果弹窗 -->
    <el-dialog
      v-model="updateDialog"
      :title="t('trend.updateDialog.title')"
      width="640px"
      align-center
      class="wb-dialog"
      @closed="resetAutoClose"
    >
      <div v-if="updateResult">
        <el-alert
          :type="updateResult.success ? 'success' : 'error'"
          :closable="false"
          :title="updateResult.success ? t('trend.updateDialog.success') : t('trend.updateDialog.failed')"
        />
        <p v-if="updateResult.error" class="mt-2 text-xs text-rose-400">{{ updateResult.error }}</p>
        <div class="mt-3">
          <div class="mb-1 text-[11px] font-medium uppercase tracking-wide text-c-placeholder">
            {{ t('trend.updateDialog.outputLabel') }}
          </div>
          <pre
            class="max-h-64 overflow-auto rounded-md border border-c-border bg-c-bg p-3 font-mono text-[11.5px] leading-relaxed text-c-secondary whitespace-pre-wrap"
          >{{ updateResult.output || t('trend.updateDialog.noOutput') }}</pre>
        </div>
      </div>
      <template #footer>
        <el-button size="small" @click="closeUpdateDialog">
          {{
            updateCloseCountdown > 0
              ? t('trend.updateDialog.closeCountdown', { seconds: updateCloseCountdown })
              : t('common.close')
          }}
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
/* ---------------------------------------------------------------------------
 * 榜单控制台的几个小件
 * 全部走主题令牌，明暗自动适配；不引入新的色值。
 * ------------------------------------------------------------------------- */

/* 卡片模式的流体网格：固定最小列宽，容器有多宽就塞多少列，
   不需要断点；min() 防止窗口极窄时列宽被撑破。 */
.card-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(100%, 268px), 1fr));
  gap: 10px;
}

/* 工具条按钮：比 el-button 更薄，用于排序方向 / 开关 / 轻量操作 */
.tb {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: 24px;
  border: 1px solid var(--c-border-soft);
  border-radius: 6px;
  padding: 0 8px;
  font-size: 11px;
  line-height: 1;
  color: var(--c-muted);
  background: transparent;
  transition:
    color 140ms ease,
    border-color 140ms ease,
    background-color 140ms ease;
}

.tb:hover {
  border-color: var(--c-border);
  background: var(--c-hover);
  color: var(--c-text);
}

.tb .el-icon {
  font-size: 12px;
  opacity: 0.75;
}

.tb-toggle {
  gap: 6px;
}

/* 开关指示灯：未激活是空心灰环，激活后变成实心琥珀 */
.tb-led {
  height: 6px;
  width: 6px;
  border-radius: 50%;
  border: 1px solid var(--c-border-strong);
  background: transparent;
  transition:
    background-color 160ms ease,
    border-color 160ms ease,
    box-shadow 160ms ease;
}

.tb-on {
  border-color: rgb(var(--ac-brand-500) / 0.4);
  background: rgb(var(--ac-brand-500) / 0.1);
  color: rgb(var(--ac-brand-300));
}

.tb-on .tb-led {
  border-color: transparent;
  background: rgb(var(--ac-brand-400));
  box-shadow: 0 0 0 2px rgb(var(--ac-brand-500) / 0.18);
}

.tb-danger {
  border-color: rgb(var(--ac-rose-500) / 0.35);
  color: rgb(var(--ac-rose-400));
}

.tb-danger:hover {
  border-color: rgb(var(--ac-rose-500) / 0.55);
  background: rgb(var(--ac-rose-500) / 0.1);
  color: rgb(var(--ac-rose-400));
}

/* 快照步进器：日期读数两侧的小箭头，跟在「快照」标签后面，像仪表盘上的拨盘 */
.step-box {
  display: inline-flex;
  align-items: center;
  gap: 1px;
  border: 1px solid var(--c-border-soft);
  border-radius: 6px;
  padding: 1px 2px;
}

.step-arrow {
  display: grid;
  place-items: center;
  height: 18px;
  width: 18px;
  border-radius: 4px;
  color: var(--c-muted);
  transition:
    color 140ms ease,
    background-color 140ms ease,
    opacity 140ms ease;
}

.step-arrow:hover:not(:disabled) {
  background: var(--c-hover);
  color: var(--c-text);
}

.step-arrow:disabled {
  opacity: 0.28;
  cursor: not-allowed;
}

.step-arrow .el-icon {
  font-size: 11px;
}

.step-date {
  padding: 0 3px;
  font-family:
    'JetBrains Mono', 'Cascadia Code', Consolas, ui-monospace, monospace;
  font-size: 11.5px;
  font-variant-numeric: tabular-nums;
  letter-spacing: -0.01em;
  color: var(--c-secondary);
}

/* 历史视图下日期转琥珀，与标题旁的「历史快照」小签呼应 */
.step-date.is-hist {
  color: rgb(var(--ac-amber-300));
}

.step-pos {
  padding-left: 4px;
  font-size: 10px;
  font-variant-numeric: tabular-nums;
  color: var(--c-placeholder);
}

/* 历史快照标记：细描边小签，不抢标题 */
.hist-flag {
  border: 1px solid rgb(var(--ac-amber-500) / 0.35);
  border-radius: 3px;
  padding: 1px 5px;
  font-size: 9.5px;
  font-weight: 500;
  letter-spacing: 0.06em;
  color: rgb(var(--ac-amber-300));
}

/* 进度轨：2px 细线 + 一段跑动的光带，比默认进度条克制 */
.run-track {
  position: relative;
  height: 2px;
  flex: 1;
  overflow: hidden;
  border-radius: 2px;
  background: var(--c-fill);
}

.run-bar {
  position: absolute;
  inset-block: 0;
  left: 0;
  border-radius: 2px;
  background: rgb(var(--ac-brand-400) / 0.85);
}

.is-determinate {
  transition: width 320ms cubic-bezier(0.16, 1, 0.3, 1);
}

.is-indeterminate {
  width: 34%;
  animation: run 1.5s cubic-bezier(0.65, 0, 0.35, 1) infinite;
}

@keyframes run {
  0% {
    transform: translateX(-100%);
  }

  100% {
    transform: translateX(300%);
  }
}

/* 空态：不用 el-empty 那套插画，保持与整页同一种安静语气 */
.empty {
  display: flex;
  max-width: 560px;
  margin: 0 auto;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 56px 24px;
  border: 1px dashed var(--c-border-soft);
  border-radius: 10px;
  text-align: center;
}

/* 骨架：行高与真实行接近，加载完不跳版 */
.skeleton-row {
  display: flex;
  gap: 16px;
  border: 1px solid var(--c-border-soft);
  border-radius: 10px;
  padding: 14px;
}

.sk-rank,
.sk-line {
  border-radius: 4px;
  background: linear-gradient(
    90deg,
    var(--c-fill-faint) 25%,
    var(--c-fill) 37%,
    var(--c-fill-faint) 63%
  );
  background-size: 400% 100%;
  animation: sk 1.6s ease infinite;
}

.sk-rank {
  height: 26px;
  width: 34px;
  flex: none;
}

.sk-line {
  height: 10px;
}

@keyframes sk {
  0% {
    background-position: 100% 50%;
  }

  100% {
    background-position: 0 50%;
  }
}

@media (prefers-reduced-motion: reduce) {
  .is-indeterminate,
  .sk-rank,
  .sk-line {
    animation: none;
  }
}
</style>

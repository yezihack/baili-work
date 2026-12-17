<script setup lang="ts">
/**
 * TODO · 任务页（三区空间工作台：左侧导航轨 + 近期主战场 + 右侧久置沉淀区 + 全宽看板）。
 *
 * 空间结构：
 *   1. 顶部精炼状态条：视图切换（列表 / 看板）+ 完成率环 + 四个滚动计数 + 刷新；
 *   2. 列表视图采用全宽自适应三区布局（取消旧版 920px 居中窄框与纵向堆砌）：
 *      - 左侧导航栏（TodoRail，可折叠，窄屏自动降级为紧凑横条）：排期范围、时间分层与新鲜度分布条、标签、归档箱；
 *      - 中央主战场：快速录入条（TodoComposer）+ 统一搜索/排序/分层工具条 + 「最近 3 天」活跃任务区；
 *      - 右侧沉淀栏：按「3 天前（3–7 天）/ 7 天前（7–30 天）/ 1 个月前（30 天+）」时间分层收纳长期未动任务，
 *        其中「1 个月前」默认折叠且提供一键冻结，消除任务增多时的视觉压迫感；无沉淀任务时自动让出全部宽度；
 *   3. 看板视图同样解放全宽，按优先级分三列并支持按时间分层快筛。
 *
 * 写操作统一由 Go 侧广播 todo:updated 触发刷新，不轮询。
 */
import { computed, onBeforeUnmount, onMounted, provide, reactive, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  ArrowLeft,
  Check,
  CircleClose,
  Expand,
  Grid,
  List,
  Refresh,
  Search,
  Tickets,
  Timer,
  VideoPause,
  WarningFilled,
} from '@element-plus/icons-vue'
import TodoAgeTierSection from '@/components/todo/TodoAgeTierSection.vue'
import TodoComposer from '@/components/todo/TodoComposer.vue'
import TodoFilterTabs from '@/components/todo/TodoFilterTabs.vue'
import TodoNode from '@/components/todo/TodoNode.vue'
import TodoProgressRing from '@/components/todo/TodoProgressRing.vue'
import TodoRail from '@/components/todo/TodoRail.vue'
import {
  addTask,
  addTaskWithPriority,
  buildTree,
  deleteTask,
  flattenReorderItems,
  loadTasks,
  reorderTasks,
  restoreTask,
  searchTasks,
  setTaskDue,
  setTaskNote,
  setTaskPriority,
  setTaskStatus,
  setTaskTitle,
  subscribeTodoEvents,
  toggleTask,
} from '@/api/todo'
import { useI18n } from '@/i18n'
import { TODO_ADD_SUB_KEY, type TodoAddSubRequest } from '@/utils/todo-shortcuts'
import { useCountUp } from '@/utils/animate'
import { useTabActive } from '@/composables/useTabActive'
import { useDraftsStore } from '@/stores/drafts'
import { useTodoFocusStore } from '@/stores/todo-focus'
import { isImeComposing } from '@/utils/ime'
import { useNowTick } from '@/utils/now-tick'
import { focusSpanText } from '@/utils/todo-focus'
import { hasTag, splitTags } from '@/utils/todo-tags'
import { getTodoPriorities, type TodoPriorityMeta } from '@/utils/todo-priority'
import {
  classifyAgeTier,
  defaultTierExpanded,
  stratifyTasksByAge,
} from '@/utils/todo-age-layers'
import type {
  TodoAgeFilter,
  TodoAgeTierKey,
  TodoArchiveTab,
  TodoBucket,
  TodoDragHint,
  TodoFilterTab,
  TodoPriority,
  TodoReminder,
  TodoSort,
  TodoStatus,
  TodoTask,
  TodoTaskNode,
} from '@/types/todo'

type TodoViewMode = 'list' | 'board'
type TodoSplitLayout = 'split' | 'stack'

const VIEW_MODE_KEY = 'bailiwork.todo.view-mode'
const STRATIFY_KEY = 'bailiwork.todo.stratify'
const SPLIT_LAYOUT_KEY = 'bailiwork.todo.split-layout'
const RAIL_OPEN_KEY = 'bailiwork.todo.rail-open'

function readStorage(key: string): string | null {
  try {
    return localStorage.getItem(key)
  } catch {
    return null
  }
}

function writeStorage(key: string, val: string): void {
  try {
    localStorage.setItem(key, val)
  } catch {
    /* 隐私模式下 localStorage 可能不可用，忽略即可 */
  }
}

const tasks = ref<TodoTaskNode[]>([])
const loading = ref(false)
const error = ref('')
const showBoardDone = ref(false)

/** 视图模式 / 时间分层 / 宽屏分栏 / 左侧导航栏展开态（均持久化） */
const viewMode = ref<TodoViewMode>(readStorage(VIEW_MODE_KEY) === 'board' ? 'board' : 'list')
const stratified = ref<boolean>(readStorage(STRATIFY_KEY) !== '0')
const splitLayout = ref<TodoSplitLayout>(readStorage(SPLIT_LAYOUT_KEY) === 'stack' ? 'stack' : 'split')
const railOpen = ref<boolean>(readStorage(RAIL_OPEN_KEY) !== '0')

watch(viewMode, (v) => writeStorage(VIEW_MODE_KEY, v))
watch(stratified, (v) => writeStorage(STRATIFY_KEY, v ? '1' : '0'))
watch(splitLayout, (v) => writeStorage(SPLIT_LAYOUT_KEY, v))
watch(railOpen, (v) => writeStorage(RAIL_OPEN_KEY, v ? '1' : '0'))

/** 看板跨列拖拽 */
const boardDraggingId = ref<number | null>(null)
const boardDragOver = ref<TodoPriority | null>(null)

const { t } = useI18n()
const now = useNowTick()
const drafts = useDraftsStore()
const tabActive = useTabActive()

const keyword = ref(drafts.todoFilter?.keyword ?? '')
const bucket = ref<TodoBucket>((drafts.todoFilter?.statusTab as TodoBucket) || 'all')
const ageFilter = ref<TodoAgeFilter>(drafts.todoFilter?.ageFilter ?? 'all')
const archiveTab = ref<TodoArchiveTab>(drafts.todoFilter?.archiveTab ?? null)
const sortBy = ref<TodoSort>('manual')
const tagFilter = ref<string | null>(drafts.todoFilter?.selectedTag || null)

watch(
  [viewMode, bucket, ageFilter, archiveTab, keyword, tagFilter],
  ([vm, b, af, at, kw, tag]) => {
    drafts.saveTodoFilter({
      viewMode: vm,
      statusTab: b,
      ageFilter: af,
      archiveTab: at,
      keyword: kw,
      selectedTag: tag ?? '',
      composerDraft: drafts.todoFilter?.composerDraft ?? '',
    })
  },
  { immediate: true },
)

const matchedIds = ref<Set<number> | null>(null)
const reminder = ref<TodoReminder | null>(null)

const draggingId = ref<number | null>(null)
const dropHint = ref<TodoDragHint | null>(null)
const justDoneId = ref<number | null>(null)
const doneFlash = ref(false)
const frozenFlash = ref(false)
const droppedFlash = ref(false)

/** 用户手动点击折叠/展开各时间层的覆写记录（未点过时按 defaultTierExpanded 决策） */
const tierExpandOverrides = reactive<Partial<Record<TodoAgeTierKey, boolean>>>({})

/** 鼠标当前悬停的任务行 id；回车快捷键据此决定「加子任务」还是「聚焦录入框」 */
const hoveredTodoId = ref<number | null>(null)
const addSubRequest = ref<TodoAddSubRequest | null>(null)
provide(TODO_ADD_SUB_KEY, addSubRequest)
let addSubSeq = 0

/** 列表入场错峰开关：只在主动切换筛选后打开一小会儿 */
const staggering = ref(false)

const searchEl = ref<HTMLInputElement | null>(null)
const composerEl = ref<InstanceType<typeof TodoComposer> | null>(null)

const buckets = computed<Array<{ key: TodoBucket; label: string }>>(() => [
  { key: 'all', label: t('todo.bucket.all') },
  { key: 'today', label: t('todo.bucket.today') },
  { key: 'soon', label: t('todo.bucket.soon') },
  { key: 'overdue', label: t('todo.bucket.overdue') },
  { key: 'none', label: t('todo.bucket.none') },
])

const sortOptions = computed<Array<{ value: TodoSort; label: string }>>(() => [
  { value: 'manual', label: t('todo.sort.manual') },
  { value: 'due', label: t('todo.sort.due') },
  { value: 'created', label: t('todo.sort.created') },
  { value: 'title', label: t('todo.sort.name') },
])

const draggableEnabled = computed(
  () =>
    archiveTab.value === null &&
    sortBy.value === 'manual' &&
    matchedIds.value === null &&
    tagFilter.value === null,
)

/**
 * 主列表只保留在办（status=todo）的根任务；子节点全量下传，
 * 由 TodoNode 按状态拆成「在办 / 已完成子任务」两区。
 */
function pruneTodo(node: TodoTaskNode): TodoTaskNode {
  return {
    ...node,
    children: node.children.map(pruneTodo),
  }
}

function bucketOf(node: TodoTaskNode): Exclude<TodoBucket, 'all'> {
  if (!node.dueAt) return 'none'
  if (node.dueAt * 1000 < now.value) return 'overdue'
  const end = new Date(now.value)
  end.setHours(23, 59, 59, 999)
  if (node.dueAt * 1000 <= end.getTime()) return 'today'
  return 'soon'
}

function filterTree(nodes: TodoTaskNode[], ids: Set<number>): TodoTaskNode[] {
  const keep = (n: TodoTaskNode): boolean => ids.has(n.id) || n.children.some(keep)
  const walk = (arr: TodoTaskNode[]): TodoTaskNode[] =>
    arr
      .filter(keep)
      .map((n) => ({ ...n, children: ids.has(n.id) ? n.children : walk(n.children) }))
  return walk(nodes)
}

/** 标签筛选保留祖先链，保证树不断层 */
function filterByTag(nodes: TodoTaskNode[], tag: string): TodoTaskNode[] {
  const keep = (n: TodoTaskNode): boolean => hasTag(n.title, tag) || n.children.some(keep)
  const walk = (arr: TodoTaskNode[]): TodoTaskNode[] =>
    arr
      .filter(keep)
      .map((n) => ({ ...n, children: hasTag(n.title, tag) ? n.children : walk(n.children) }))
  return walk(nodes)
}

const pruned = computed(() => tasks.value.filter((n) => n.status === 'todo').map(pruneTodo))

/** 搜索 / 标签筛选后的在办全集（排期分区计数基于它，保证数字与列表一致） */
const baseTasks = computed(() => {
  let list = pruned.value
  if (matchedIds.value) list = filterTree(list, matchedIds.value)
  if (tagFilter.value) list = filterByTag(list, tagFilter.value)
  return list
})

/** 按排期分区过滤后的在办任务（时间分层计数与分层面板均基于它） */
const scheduleTasks = computed(() =>
  bucket.value === 'all' ? baseTasks.value : baseTasks.value.filter((n) => bucketOf(n) === bucket.value),
)

/** 时间分层聚合结果（最近 3 天 / 3–7 天 / 7–30 天 / 30 天+） */
const stratification = computed(() => stratifyTasksByAge(scheduleTasks.value, now.value))

/** 当前时间分层筛选后的任务集合（用于平铺列表与单时段聚焦视图） */
const visibleActiveTasks = computed(() => {
  if (ageFilter.value === 'all') return scheduleTasks.value
  return stratification.value.tiers.find((t) => t.key === ageFilter.value)?.nodes ?? []
})

const nonEmptyDormantTiers = computed(() =>
  stratification.value.dormant.filter((tier) => tier.count > 0),
)

const nonEmptyAllTiers = computed(() =>
  stratification.value.tiers.filter((tier) => tier.count > 0),
)

/** 当前聚焦单个时间层时的层对象 */
const focusedTier = computed(() =>
  ageFilter.value === 'all'
    ? null
    : stratification.value.tiers.find((tier) => tier.key === ageFilter.value) ?? null,
)

/** 是否启用「左主区近期活跃 + 右沉淀栏」双栏分流布局 */
const isDualColumnActive = computed(
  () =>
    viewMode.value === 'list' &&
    archiveTab.value === null &&
    stratified.value &&
    ageFilter.value === 'all' &&
    splitLayout.value === 'split' &&
    nonEmptyDormantTiers.value.length > 0,
)

const isSearching = computed(() => keyword.value.trim().length > 0)

function isTierExpanded(key: TodoAgeTierKey): boolean {
  // 搜索时自动展开所有命中时段，避免结果藏在折叠区里
  if (isSearching.value) return true
  const override = tierExpandOverrides[key]
  if (override !== undefined) return override
  return defaultTierExpanded(key, stratification.value.counts)
}

function toggleTierExpand(key: TodoAgeTierKey): void {
  tierExpandOverrides[key] = !isTierExpanded(key)
}

const allDormantExpanded = computed(() =>
  nonEmptyDormantTiers.value.length > 0 &&
  nonEmptyDormantTiers.value.every((tier) => isTierExpanded(tier.key)),
)

function toggleAllDormant(): void {
  const next = !allDormantExpanded.value
  for (const tier of nonEmptyDormantTiers.value) {
    tierExpandOverrides[tier.key] = next
  }
}

const doneTasks = computed(() => {
  let list = tasks.value.filter((n) => n.status === 'done')
  if (matchedIds.value) list = list.filter((n) => matchedIds.value!.has(n.id))
  if (tagFilter.value) list = list.filter((n) => hasTag(n.title, tagFilter.value!))
  return list
})

function closedRoots(status: Extract<TodoStatus, 'frozen' | 'dropped' | 'failed'>): TodoTaskNode[] {
  let list = tasks.value.filter((n) => n.status === status)
  if (matchedIds.value) list = list.filter((n) => matchedIds.value!.has(n.id))
  if (tagFilter.value) list = list.filter((n) => hasTag(n.title, tagFilter.value!))
  return list
}

const frozenTasks = computed(() => closedRoots('frozen'))
const droppedTasks = computed(() => closedRoots('dropped'))
const failedTasks = computed(() => closedRoots('failed'))

const archiveMeta = computed(() => {
  switch (archiveTab.value) {
    case 'done':
      return {
        label: t('todo.section.done'),
        tip: t('todo.section.doneTip'),
        nodes: doneTasks.value,
      }
    case 'frozen':
      return {
        label: t('todo.section.frozen'),
        tip: t('todo.section.frozenTip'),
        nodes: frozenTasks.value,
      }
    case 'dropped':
      return {
        label: t('todo.section.dropped'),
        tip: t('todo.section.droppedTip'),
        nodes: droppedTasks.value,
      }
    case 'failed':
      return {
        label: t('todo.section.failed'),
        tip: t('todo.section.failedTip'),
        nodes: failedTasks.value,
      }
    default:
      return null
  }
})

const emptyHint = computed(() => {
  if (bucket.value !== 'all') return t('todo.empty.bucket')
  if (frozenTasks.value.length || droppedTasks.value.length || failedTasks.value.length) {
    return t('todo.empty.onlyClosed')
  }
  return t('todo.empty.filtered')
})

const bucketCounts = computed(() => {
  const counts: Record<TodoBucket, number> = { all: 0, today: 0, soon: 0, overdue: 0, none: 0 }
  counts.all = baseTasks.value.length
  baseTasks.value.forEach((n) => counts[bucketOf(n)]++)
  return counts
})

const tabDefs = computed<TodoFilterTab[]>(() =>
  buckets.value.map((b) => ({ key: b.key, label: b.label, count: bucketCounts.value[b.key] })),
)

/** 窄屏与看板工具条共用的时间分层快筛胶囊 */
const compactAgePills = computed<Array<{ key: TodoAgeFilter; label: string; count: number; dot: string }>>(() => [
  { key: 'all', label: t('todo.age.all'), count: stratification.value.counts.all, dot: 'bg-c-muted/70' },
  { key: 'recent', label: t('todo.age.recent'), count: stratification.value.counts.recent, dot: 'bg-emerald-400' },
  { key: 'd3', label: t('todo.age.d3'), count: stratification.value.counts.d3, dot: 'bg-sky-300' },
  { key: 'd7', label: t('todo.age.d7'), count: stratification.value.counts.d7, dot: 'bg-amber-400' },
  { key: 'm1', label: t('todo.age.m1'), count: stratification.value.counts.m1, dot: 'bg-rose-400' },
])

/** 看板用的全量在办时间统计（不随列表排期桶变动） */
const boardAgeStratification = computed(() => stratifyTasksByAge(pruned.value, now.value))
const boardAgePills = computed<Array<{ key: TodoAgeFilter; label: string; count: number; dot: string }>>(() => [
  { key: 'all', label: t('todo.age.all'), count: boardAgeStratification.value.counts.all, dot: 'bg-c-muted/70' },
  { key: 'recent', label: t('todo.age.recent'), count: boardAgeStratification.value.counts.recent, dot: 'bg-emerald-400' },
  { key: 'd3', label: t('todo.age.d3'), count: boardAgeStratification.value.counts.d3, dot: 'bg-sky-300' },
  { key: 'd7', label: t('todo.age.d7'), count: boardAgeStratification.value.counts.d7, dot: 'bg-amber-400' },
  { key: 'm1', label: t('todo.age.m1'), count: boardAgeStratification.value.counts.m1, dot: 'bg-rose-400' },
])

/** 未完成任务里出现过的标签，按出现次数排序 */
const allTags = computed(() => {
  const map = new Map<string, { tag: string; count: number }>()
  const walk = (nodes: TodoTaskNode[]): void => {
    for (const n of nodes) {
      splitTags(n.title).tags.forEach((tag) => {
        const key = tag.toLowerCase()
        const hit = map.get(key)
        if (hit) hit.count++
        else map.set(key, { tag, count: 1 })
      })
      walk(n.children.filter((c) => c.status === 'todo'))
    }
  }
  walk(pruned.value)
  return [...map.values()].sort((a, b) => b.count - a.count || a.tag.localeCompare(b.tag))
})

const hasActiveFilters = computed(
  () =>
    bucket.value !== 'all' ||
    ageFilter.value !== 'all' ||
    tagFilter.value !== null ||
    keyword.value.trim().length > 0,
)

function resetFilters(): void {
  bucket.value = 'all'
  ageFilter.value = 'all'
  tagFilter.value = null
  keyword.value = ''
  archiveTab.value = null
}

// ---------------------------------------------------------------------------
// 看板视图：全宽三列按优先级分组，并支持时间分层快筛与搜索
// ---------------------------------------------------------------------------
interface BoardColumn {
  meta: TodoPriorityMeta
  nodes: TodoTaskNode[]
  unfinished: number
}

const boardSearchIds = computed(() => matchedIds.value)

const boardColumns = computed<BoardColumn[]>(() =>
  getTodoPriorities().map((meta) => {
    let roots = pruned.value.filter((n) => n.priority === meta.value)
    if (ageFilter.value !== 'all') {
      roots = roots.filter((n) => classifyAgeTier(n, now.value) === ageFilter.value)
    }
    const nodes = boardSearchIds.value
      ? roots.filter((root) => {
          if (boardSearchIds.value!.has(root.id)) return true
          const walk = (n: TodoTaskNode): boolean =>
            n.children
              .filter((c) => c.status === 'todo')
              .some((c) => boardSearchIds.value!.has(c.id) || walk(c))
          return walk(root)
        })
      : roots
    return {
      meta,
      nodes,
      unfinished: nodes.length,
    }
  }),
)

const boardDoneByPriority = computed(() => {
  const map = new Map<TodoPriority, TodoTaskNode[]>()
  for (const meta of getTodoPriorities()) map.set(meta.value, [])
  for (const root of tasks.value) {
    if (root.status !== 'done') continue
    if (boardSearchIds.value && !boardSearchIds.value.has(root.id)) continue
    map.get(root.priority)?.push(root)
  }
  return map
})

// ---------------------------------------------------------------------------
// 顶部状态：未完成 / 今日待办（含逾期）/ 进行中 / 已完成 + 完成率环
// ---------------------------------------------------------------------------
function dueTodayOrOverdue(task: TodoTask): boolean {
  if (!task.dueAt) return false
  if (task.dueAt * 1000 < now.value) return true
  const end = new Date(now.value)
  end.setHours(23, 59, 59, 999)
  return task.dueAt * 1000 <= end.getTime()
}

const flatTasks = computed<TodoTask[]>(() => {
  const out: TodoTask[] = []
  const walk = (n: TodoTaskNode): void => {
    out.push(n)
    n.children.forEach(walk)
  }
  tasks.value.forEach(walk)
  return out
})

const status = computed(() => {
  const all = flatTasks.value.filter((item) => item.status === 'todo' || item.status === 'done')
  const total = all.length
  const done = all.filter((item) => item.status === 'done').length
  const unfinished = all.filter((item) => item.status === 'todo').length
  const today = all.filter((item) => item.status === 'todo' && dueTodayOrOverdue(item)).length
  const running = all.filter((item) => item.status === 'todo' && item.startedAt > 0).length
  const rate = total ? Math.round((done / total) * 100) : 0
  return { total, done, unfinished, today, running, rate }
})

const unfinishedShown = useCountUp(computed(() => status.value.unfinished))
const todayShown = useCountUp(computed(() => status.value.today))
const runningShown = useCountUp(computed(() => status.value.running))
const doneShown = useCountUp(computed(() => status.value.done))

const stats = computed(() => [
  { key: 'unfinished', label: t('todo.stat.unfinished'), value: unfinishedShown.value, cls: 'text-c-strong' },
  { key: 'today', label: t('todo.stat.today'), value: todayShown.value, cls: 'text-amber-300' },
  { key: 'running', label: t('todo.stat.running'), value: runningShown.value, cls: 'text-brand-300' },
  { key: 'done', label: t('todo.stat.done'), value: doneShown.value, cls: 'text-emerald-300' },
])

// ---------------------------------------------------------------------------
// 数据与写操作
// ---------------------------------------------------------------------------
async function refresh(): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    tasks.value = buildTree(await loadTasks(), sortBy.value)
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
  } finally {
    loading.value = false
  }
}

async function onAdd(payload: { title: string; dueAt: number; priority: TodoPriority }): Promise<void> {
  try {
    await addTaskWithPriority(payload.title, payload.priority, 0, payload.dueAt)
    await refresh()
    // 刚新建的任务落在「最近 3 天」：自动切回活跃视图，避免新建后看不见
    if (archiveTab.value !== null) archiveTab.value = null
    if (bucket.value !== 'all') bucket.value = 'all'
    if (ageFilter.value !== 'all' && ageFilter.value !== 'recent') ageFilter.value = 'all'
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : t('todo.err.add'))
  }
}

async function onAddSub(payload: { parentId: number; title: string }): Promise<void> {
  try {
    await addTask(payload.title, payload.parentId)
    await refresh()
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : t('todo.err.addSub'))
  }
}

function findNode(nodes: TodoTaskNode[], id: number): TodoTaskNode | null {
  for (const n of nodes) {
    if (n.id === id) return n
    const found = findNode(n.children, id)
    if (found) return found
  }
  return null
}

/** 勾选完成后闪烁左侧「已完成」计数，清楚反馈任务去向而不挤占主区 */
function markJustDone(id: number): void {
  justDoneId.value = id
  doneFlash.value = true
  window.setTimeout(() => (doneFlash.value = false), 950)
  window.setTimeout(() => {
    if (justDoneId.value === id) justDoneId.value = null
  }, 1700)
}

async function onToggle(id: number): Promise<void> {
  const node = findNode(tasks.value, id)
  const becomingDone = Boolean(node && !node.done)
  try {
    await toggleTask(id)
    await refresh()
    if (becomingDone) markJustDone(id)
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : t('todo.err.action'))
  }
}

/** 冻结 / 放弃：闪烁左侧对应归档计数，保持主区干净 */
async function onStatus(payload: { id: number; status: TodoStatus }): Promise<void> {
  try {
    await setTaskStatus(payload.id, payload.status)
    await refresh()
    if (payload.status === 'frozen') {
      frozenFlash.value = true
      window.setTimeout(() => (frozenFlash.value = false), 950)
    }
    if (payload.status === 'dropped') {
      droppedFlash.value = true
      window.setTimeout(() => (droppedFlash.value = false), 950)
    }
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : t('todo.err.status'))
  }
}

/** 批量冻结「1 个月前」久置层，带二次确认且可随时恢复 */
async function onBatchFreezeMonthOld(): Promise<void> {
  const targets = stratification.value.tiers.find((tier) => tier.key === 'm1')?.nodes ?? []
  if (targets.length === 0) return
  try {
    await ElMessageBox.confirm(
      t('todo.age.freezeTierConfirm', { count: targets.length }),
      t('todo.age.freezeTierTitle'),
      {
        type: 'info',
        confirmButtonText: t('todo.age.freezeTierBtn'),
        cancelButtonText: t('common.cancel'),
      },
    )
  } catch {
    return
  }
  try {
    await Promise.all(targets.map((node) => setTaskStatus(node.id, 'frozen')))
    await refresh()
    frozenFlash.value = true
    window.setTimeout(() => (frozenFlash.value = false), 950)
    ElMessage.success(t('todo.age.freezeTierDone', { count: targets.length }))
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : t('todo.err.status'))
  }
}

async function onRestore(id: number): Promise<void> {
  try {
    await restoreTask(id)
    await refresh()
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : t('todo.err.restore'))
  }
}

async function onRemove(id: number): Promise<void> {
  try {
    await ElMessageBox.confirm(t('todo.confirm.deleteMsg'), t('todo.confirm.deleteTitle'), {
      type: 'warning',
      confirmButtonText: t('common.delete'),
      cancelButtonText: t('common.cancel'),
      confirmButtonClass: 'el-button--danger',
    })
  } catch {
    return
  }
  try {
    await deleteTask(id)
    await refresh()
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : t('todo.err.delete'))
  }
}

async function onNote(payload: { id: number; note: string }): Promise<void> {
  try {
    await setTaskNote(payload.id, payload.note)
    await refresh()
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : t('todo.err.note'))
  }
}

async function onTitle(payload: { id: number; title: string }): Promise<void> {
  try {
    await setTaskTitle(payload.id, payload.title)
    await refresh()
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : t('todo.err.rename'))
  }
}

async function onDue(payload: { id: number; dueAt: number }): Promise<void> {
  try {
    await setTaskDue(payload.id, payload.dueAt)
    await refresh()
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : t('todo.err.due'))
  }
}

async function onChangePriority(payload: { id: number; priority: TodoPriority }): Promise<void> {
  const current = findNode(tasks.value, payload.id)?.priority
  if (current === payload.priority) return
  try {
    await setTaskPriority(payload.id, payload.priority)
    await refresh()
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : t('todo.err.priority'))
  }
}

function onBoardAddTo(priority: TodoPriority): void {
  composerEl.value?.focusWithPriority(priority)
}

function onBoardDragStart(id: number, e: DragEvent): void {
  boardDraggingId.value = id
  if (e.dataTransfer) {
    e.dataTransfer.effectAllowed = 'move'
    e.dataTransfer.setData('text/plain', String(id))
  }
}

function onBoardDragEnd(): void {
  boardDraggingId.value = null
  boardDragOver.value = null
}

async function onBoardDrop(priority: TodoPriority): Promise<void> {
  const id = boardDraggingId.value
  boardDraggingId.value = null
  boardDragOver.value = null
  if (id === null) return
  await onChangePriority({ id, priority })
}

// ---------------------------------------------------------------------------
// 进行中（全局 focusStore）
// ---------------------------------------------------------------------------
const focusStore = useTodoFocusStore()

async function onStartFocus(id: number): Promise<void> {
  try {
    const span = await focusStore.start(id)
    ElMessage({
      message: t('todo.toast.focusStarted', { span: focusSpanText(span) }),
      type: 'success',
      duration: 2600,
    })
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : t('todo.err.startFocus'))
  }
}

async function onStopFocus(id: number): Promise<void> {
  try {
    await focusStore.stop(id)
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : t('todo.err.stopFocus'))
  }
}

function onTag(tag: string): void {
  tagFilter.value = tagFilter.value === tag ? null : tag
}

function onSelectArchive(tab: TodoArchiveTab): void {
  archiveTab.value = tab
}

// ---------------------------------------------------------------------------
// 搜索
// ---------------------------------------------------------------------------
let searchTimer: number | undefined
watch(keyword, (value) => {
  if (searchTimer) window.clearTimeout(searchTimer)
  const k = value.trim()
  if (!k) {
    matchedIds.value = null
    return
  }
  searchTimer = window.setTimeout(async () => {
    try {
      const hits = await searchTasks(k)
      matchedIds.value = new Set(hits.map((item) => item.id))
    } catch (err) {
      ElMessage.error(err instanceof Error ? err.message : t('todo.err.search'))
    }
  }, 250)
})

// ---------------------------------------------------------------------------
// 入场错峰
// ---------------------------------------------------------------------------
let staggerTimer: number | undefined
function kickStagger(): void {
  if (staggerTimer) window.clearTimeout(staggerTimer)
  justDoneId.value = null
  staggering.value = false
  staggerTimer = window.setTimeout(() => {
    staggering.value = true
    staggerTimer = window.setTimeout(() => (staggering.value = false), 640)
  }, 20)
}

watch([bucket, ageFilter, archiveTab, sortBy, tagFilter], () => kickStagger())
watch(sortBy, () => void refresh())

// ---------------------------------------------------------------------------
// 拖拽改序 / 改父
// ---------------------------------------------------------------------------
function cloneNode(n: TodoTaskNode): TodoTaskNode {
  return { ...n, children: n.children.map(cloneNode) }
}

function containsId(node: TodoTaskNode, id: number): boolean {
  return node.id === id || node.children.some((c) => containsId(c, id))
}

function takeOut(nodes: TodoTaskNode[], id: number): TodoTaskNode | null {
  for (let i = 0; i < nodes.length; i++) {
    if (nodes[i].id === id) return nodes.splice(i, 1)[0]
    const found = takeOut(nodes[i].children, id)
    if (found) return found
  }
  return null
}

function siblingsOf(
  nodes: TodoTaskNode[],
  id: number,
): { arr: TodoTaskNode[]; index: number; parentId: number } | null {
  for (const n of nodes) {
    const idx = n.children.findIndex((c) => c.id === id)
    if (idx >= 0) return { arr: n.children, index: idx, parentId: n.id }
    const sub = siblingsOf(n.children, id)
    if (sub) return sub
  }
  return null
}

async function onDragDrop(hint: TodoDragHint): Promise<void> {
  const id = draggingId.value
  draggingId.value = null
  dropHint.value = null
  if (id === null || id === hint.id) return

  const tree = tasks.value.map(cloneNode)
  const moved = findNode(tree, id)
  if (!moved) return
  if (containsId(moved, hint.id)) {
    ElMessage.warning(t('todo.toast.noSelfNest'))
    return
  }
  takeOut(tree, id)

  if (hint.position === 'inside') {
    const target = findNode(tree, hint.id)
    if (!target) return
    moved.parentId = target.id
    target.children.push(moved)
  } else {
    const rootIdx = tree.findIndex((n) => n.id === hint.id)
    if (rootIdx >= 0) {
      moved.parentId = 0
      tree.splice(hint.position === 'before' ? rootIdx : rootIdx + 1, 0, moved)
    } else {
      const sib = siblingsOf(tree, hint.id)
      if (!sib) return
      moved.parentId = sib.parentId
      sib.arr.splice(hint.position === 'before' ? sib.index : sib.index + 1, 0, moved)
    }
  }

  const base = Math.floor(Date.now() / 1000) + 100000
  const renumber = (nodes: TodoTaskNode[]): void => {
    nodes.forEach((n, i) => {
      n.orderNo = base - i
      renumber(n.children)
    })
  }
  renumber(tree)

  try {
    await reorderTasks(flattenReorderItems(tree))
    await refresh()
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : t('todo.err.reorder'))
  }
}

// ---------------------------------------------------------------------------
// 事件订阅 + 到点提醒 + 快捷键
// ---------------------------------------------------------------------------
function onRemind(payload: TodoReminder): void {
  reminder.value = payload
  ElMessage({
    message: t('todo.reminder.toast', {
      state: payload.overdue ? t('todo.reminder.overdue') : t('todo.reminder.dueSoon'),
      title: payload.title,
    }),
    type: 'warning',
    duration: 8000,
  })
}

let unsubscribe: (() => void) | undefined

function onVisible(): void {
  if (document.visibilityState !== 'hidden') void refresh()
}

function isTypingTarget(target: EventTarget | null): boolean {
  const el = target as HTMLElement | null
  if (!el) return false
  const tag = el.tagName
  return (
    tag === 'INPUT' ||
    tag === 'TEXTAREA' ||
    tag === 'SELECT' ||
    tag === 'BUTTON' ||
    tag === 'A' ||
    el.isContentEditable ||
    el.getAttribute('role') === 'button'
  )
}

function onTaskHover(e: MouseEvent): void {
  const el = (e.target as HTMLElement | null)?.closest?.('[data-todo-id]') as HTMLElement | null
  const raw = el?.dataset.todoId
  hoveredTodoId.value = raw ? Number(raw) : null
}

function onHotkey(e: KeyboardEvent): void {
  if (!tabActive.value || isImeComposing(e)) return
  if (e.metaKey || e.ctrlKey || e.altKey || isTypingTarget(e.target)) return
  if (e.key === '/') {
    e.preventDefault()
    searchEl.value?.focus()
  } else if (e.key === 'n') {
    e.preventDefault()
    composerEl.value?.focus()
  } else if (e.key === 'Enter') {
    e.preventDefault()
    if (hoveredTodoId.value !== null) {
      addSubSeq += 1
      addSubRequest.value = { id: hoveredTodoId.value, seq: addSubSeq }
    } else {
      composerEl.value?.focus()
    }
  }
}

onMounted(async () => {
  await refresh()
  kickStagger()
  unsubscribe = subscribeTodoEvents({
    onUpdated: () => void refresh(),
    onRemind,
  })
  document.addEventListener('visibilitychange', onVisible)
  document.addEventListener('keydown', onHotkey)
})

onBeforeUnmount(() => {
  unsubscribe?.()
  document.removeEventListener('visibilitychange', onVisible)
  document.removeEventListener('keydown', onHotkey)
  if (searchTimer) window.clearTimeout(searchTimer)
  if (staggerTimer) window.clearTimeout(staggerTimer)
})
</script>

<template>
  <div class="flex h-full min-h-0 flex-col" @mouseover="onTaskHover" @mouseleave="hoveredTodoId = null">
    <!-- 顶部状态条 -->
    <header
      class="flex shrink-0 flex-wrap items-center justify-between gap-x-4 gap-y-2 border-b border-c-border-soft bg-c-surface px-5 py-2.5"
    >
      <div class="min-w-0">
        <div class="flex items-baseline gap-2">
          <h1 class="font-display text-[15px] font-semibold tracking-tight text-c-strong">{{ t('todo.view.title') }}</h1>
          <span class="truncate text-[11px] text-c-placeholder">
            {{ t('todo.view.subtitle') }}
          </span>
        </div>
      </div>

      <div class="flex shrink-0 items-center gap-3">
        <!-- 视图切换：列表 / 看板 -->
        <div class="todo-view-switch" role="tablist" :aria-label="t('todo.view.switchAria')">
          <button
            type="button"
            role="tab"
            :aria-selected="viewMode === 'list'"
            :class="viewMode === 'list' ? 'is-on' : ''"
            :title="t('todo.view.listTip')"
            @click="viewMode = 'list'"
          >
            <el-icon :size="12"><List /></el-icon>
            <span>{{ t('todo.view.list') }}</span>
          </button>
          <button
            type="button"
            role="tab"
            :aria-selected="viewMode === 'board'"
            :class="viewMode === 'board' ? 'is-on' : ''"
            :title="t('todo.view.boardTip')"
            @click="viewMode = 'board'"
          >
            <el-icon :size="12"><Tickets /></el-icon>
            <span>{{ t('todo.view.board') }}</span>
          </button>
        </div>

        <div class="flex items-center gap-2.5">
          <TodoProgressRing :value="status.rate" :size="34" />
          <div class="flex items-center">
            <div
              v-for="item in stats"
              :key="item.key"
              class="border-l border-c-border-soft px-3 first:border-l-0 first:pl-0"
            >
              <div class="font-mono text-[14px] font-semibold leading-none tabular-nums" :class="item.cls">
                {{ item.value }}
              </div>
              <div class="mt-1 text-[10px] text-c-placeholder">{{ item.label }}</div>
            </div>
          </div>
        </div>
        <button
          type="button"
          class="todo-header-btn"
          :class="loading ? 'is-busy' : ''"
          :title="t('common.refresh')"
          @click="refresh"
        >
          <el-icon :size="13"><Refresh /></el-icon>
        </button>
      </div>
    </header>

    <el-alert v-if="error" type="error" :closable="false" :title="error" class="mx-5 mt-3" />

    <!-- 全宽三区空间工作台（容器查询自适应） -->
    <div class="todo-workspace flex min-h-0 flex-1 overflow-hidden">
      <!-- 左侧导航轨（列表视图 + 宽容器 + 未折叠时显示） -->
      <TodoRail
        v-if="viewMode === 'list' && railOpen"
        class="todo-workspace__rail"
        :bucket="bucket"
        :bucket-counts="bucketCounts"
        :age-filter="ageFilter"
        :age-counts="stratification.counts"
        :age-proportions="stratification.proportions"
        :all-tags="allTags"
        :tag-filter="tagFilter"
        :archive-tab="archiveTab"
        :done-count="doneTasks.length"
        :frozen-count="frozenTasks.length"
        :dropped-count="droppedTasks.length"
        :failed-count="failedTasks.length"
        :done-flash="doneFlash"
        :frozen-flash="frozenFlash"
        :dropped-flash="droppedFlash"
        @update:bucket="(v) => (bucket = v)"
        @update:age-filter="(v) => (ageFilter = v)"
        @toggle-tag="onTag"
        @clear-tag="tagFilter = null"
        @select-archive="onSelectArchive"
        @collapse="railOpen = false"
      />

      <!-- 右侧主工作区（填满全部剩余宽度；作为容器查询宿主同步驱动工具条与双栏舞台） -->
      <div class="todo-main flex min-h-0 min-w-0 flex-1 flex-col gap-3 overflow-hidden px-5 py-3.5">
        <!-- 快速录入条 -->
        <TodoComposer ref="composerEl" :busy="loading" @submit="onAdd" />

        <!-- 到点提醒条 -->
        <div
          v-if="reminder"
          class="flex shrink-0 items-center justify-between gap-3 rounded-lg border border-brand-400/25 bg-brand-400/[0.07] px-3 py-1.5 text-[11.5px] text-brand-200"
        >
          <span class="min-w-0 truncate">
            <span class="font-medium">{{ t('todo.reminder.prefix') }}</span>
            {{ reminder.overdue ? t('todo.reminder.overdue') : t('todo.reminder.dueSoon') }} · {{ reminder.title }}
          </span>
          <div class="flex shrink-0 items-center gap-1">
            <button
              type="button"
              class="rounded px-1.5 py-0.5 transition-colors hover:bg-c-fill"
              @click="archiveTab = null; bucket = reminder?.overdue ? 'overdue' : 'today'"
            >
              {{ t('common.view') }}
            </button>
            <button
              type="button"
              class="rounded px-1.5 py-0.5 transition-colors hover:bg-c-fill"
              @click="reminder = null"
            >
              {{ t('common.close') }}
            </button>
          </div>
        </div>

        <!-- ===== 列表视图（三区空间 / 时间分层） ===== -->
        <template v-if="viewMode === 'list'">
          <!-- 统一控制工具条 -->
          <div class="todo-toolbar flex shrink-0 flex-wrap items-center gap-2 rounded-xl border border-c-border-soft bg-c-surface px-3 py-2">
            <!-- 展开左侧栏入口（仅在左侧栏被用户手动收起时于宽容器显示） -->
            <button
              v-if="!railOpen"
              type="button"
              class="todo-rail-reopen"
              :title="t('todo.rail.expand')"
              @click="railOpen = true"
            >
              <el-icon :size="12"><Expand /></el-icon>
            </button>

            <!-- 窄屏或左侧栏收起时的紧凑筛选控件（不与左侧栏同时出现，零重复） -->
            <div
              class="todo-compact-filters flex flex-wrap items-center gap-2"
              :class="railOpen ? 'is-narrow-only' : 'is-always'"
            >
              <TodoFilterTabs
                :model-value="bucket"
                :tabs="tabDefs"
                @update:model-value="(v) => { archiveTab = null; bucket = v as TodoBucket }"
              />

              <div class="flex flex-wrap items-center gap-1">
                <button
                  v-for="pill in compactAgePills"
                  :key="pill.key"
                  type="button"
                  class="todo-age-pill"
                  :class="archiveTab === null && ageFilter === pill.key ? 'is-on' : ''"
                  @click="archiveTab = null; ageFilter = pill.key"
                >
                  <span class="h-1.5 w-1.5 rounded-full" :class="pill.dot" />
                  <span>{{ pill.label }}</span>
                  <span class="font-mono text-[9.5px] opacity-65">{{ pill.count }}</span>
                </button>
              </div>
            </div>

            <!-- 宽屏左侧栏展开时，这里呈现干净的当前视角摘要与快重置 -->
            <div v-if="railOpen" class="todo-wide-context flex min-w-0 items-center gap-2">
              <span class="font-display text-[12px] font-medium text-c-strong">
                {{
                  archiveMeta
                    ? archiveMeta.label
                    : focusedTier
                      ? t(`todo.age.${focusedTier.key}`)
                      : stratified
                        ? t('todo.workspace.stratifyOn')
                        : t('todo.workspace.flatListTitle')
                }}
              </span>
              <span
                v-if="bucket !== 'all' && archiveTab === null"
                class="todo-context-chip"
              >
                {{ t(`todo.bucket.${bucket}`) }}
              </span>
              <span
                v-if="tagFilter"
                class="todo-context-chip is-tag"
              >
                #{{ tagFilter }}
              </span>
              <button
                v-if="hasActiveFilters && archiveTab === null"
                type="button"
                class="text-[11px] text-brand-300 transition-colors hover:text-brand-200"
                @click="resetFilters"
              >
                {{ t('todo.workspace.clearFilters') }}
              </button>
            </div>

            <!-- 右侧：时间分层开关 / 分栏切换 / 搜索 / 排序 -->
            <div class="ml-auto flex flex-wrap items-center gap-1.5">
              <button
                v-if="archiveTab === null"
                type="button"
                class="todo-pill-btn"
                :class="stratified ? 'is-on' : ''"
                :title="t('todo.workspace.stratifyTip')"
                @click="stratified = !stratified"
              >
                <el-icon :size="11"><Timer /></el-icon>
                <span>{{ t('todo.workspace.stratifyOn') }}</span>
              </button>

              <button
                v-if="archiveTab === null && stratified && ageFilter === 'all' && nonEmptyDormantTiers.length > 0"
                type="button"
                class="todo-pill-btn todo-split-toggle"
                :class="splitLayout === 'split' ? 'is-on' : ''"
                :title="t('todo.workspace.layoutToggleTip')"
                @click="splitLayout = splitLayout === 'split' ? 'stack' : 'split'"
              >
                <el-icon :size="11"><Grid /></el-icon>
                <span>
                  {{ splitLayout === 'split' ? t('todo.workspace.layoutSplit') : t('todo.workspace.layoutStack') }}
                </span>
              </button>

              <label class="todo-search">
                <el-icon :size="11" class="shrink-0 text-c-placeholder"><Search /></el-icon>
                <input
                  ref="searchEl"
                  v-model="keyword"
                  type="text"
                  spellcheck="false"
                  :placeholder="t('todo.search.placeholder')"
                  class="min-w-0 flex-1 bg-transparent text-[11.5px] text-c-strong outline-none placeholder:text-c-placeholder"
                  @keydown.esc="keyword = ''"
                />
                <kbd v-if="!keyword" class="todo-kbd">/</kbd>
              </label>

              <div class="relative">
                <select v-model="sortBy" class="todo-select" :title="t('todo.sort.title')">
                  <option v-for="opt in sortOptions" :key="opt.value" :value="opt.value">
                    {{ opt.label }}
                  </option>
                </select>
                <span class="todo-select__arrow">▾</span>
              </div>
            </div>
          </div>

          <!-- 窄屏或左侧栏收起时的归档与标签行 -->
          <div
            v-if="allTags.length || doneTasks.length || frozenTasks.length || droppedTasks.length || failedTasks.length"
            class="todo-compact-secondary flex shrink-0 flex-wrap items-center justify-between gap-2 px-1"
            :class="railOpen ? 'is-narrow-only' : 'is-always'"
          >
            <div v-if="allTags.length" class="flex flex-wrap items-center gap-1">
              <span class="text-[10px] uppercase tracking-[0.08em] text-c-placeholder">{{ t('todo.tags.label') }}</span>
              <button
                v-for="item in allTags"
                :key="item.tag"
                type="button"
                class="todo-filter-tag"
                :class="tagFilter === item.tag ? 'is-on' : ''"
                @click="onTag(item.tag)"
              >
                #{{ item.tag }}
                <span class="font-mono text-[9.5px] opacity-55">{{ item.count }}</span>
              </button>
            </div>

            <div class="flex flex-wrap items-center gap-1">
              <button
                v-if="doneTasks.length || archiveTab === 'done'"
                type="button"
                class="todo-archive-chip"
                :class="[archiveTab === 'done' ? 'is-on' : '', doneFlash ? 'is-flash' : '']"
                @click="onSelectArchive(archiveTab === 'done' ? null : 'done')"
              >
                <el-icon :size="10" class="text-emerald-400"><Check /></el-icon>
                <span>{{ t('todo.section.done') }}</span>
                <span class="font-mono text-[9.5px]">{{ doneTasks.length }}</span>
              </button>
              <button
                v-if="frozenTasks.length || archiveTab === 'frozen'"
                type="button"
                class="todo-archive-chip"
                :class="archiveTab === 'frozen' ? 'is-on' : ''"
                @click="onSelectArchive(archiveTab === 'frozen' ? null : 'frozen')"
              >
                <el-icon :size="10" class="text-sky-300"><VideoPause /></el-icon>
                <span>{{ t('todo.section.frozen') }}</span>
                <span class="font-mono text-[9.5px]">{{ frozenTasks.length }}</span>
              </button>
              <button
                v-if="droppedTasks.length || archiveTab === 'dropped'"
                type="button"
                class="todo-archive-chip"
                :class="archiveTab === 'dropped' ? 'is-on' : ''"
                @click="onSelectArchive(archiveTab === 'dropped' ? null : 'dropped')"
              >
                <el-icon :size="10" class="text-c-muted"><CircleClose /></el-icon>
                <span>{{ t('todo.section.dropped') }}</span>
                <span class="font-mono text-[9.5px]">{{ droppedTasks.length }}</span>
              </button>
              <button
                v-if="failedTasks.length || archiveTab === 'failed'"
                type="button"
                class="todo-archive-chip"
                :class="archiveTab === 'failed' ? 'is-on' : ''"
                @click="onSelectArchive(archiveTab === 'failed' ? null : 'failed')"
              >
                <el-icon :size="10" class="text-rose-400"><WarningFilled /></el-icon>
                <span>{{ t('todo.section.failed') }}</span>
                <span class="font-mono text-[9.5px]">{{ failedTasks.length }}</span>
              </button>
            </div>
          </div>

          <!-- 任务主舞台（容器查询决定左右分栏 vs 单栏垂直） -->
          <div class="todo-stage min-h-0 flex-1 overflow-hidden" :class="{ 'is-stagger': staggering }">
            <!-- 初始加载 -->
            <div
              v-if="loading && tasks.length === 0"
              class="wb-panel flex h-full items-center justify-center text-[12px] text-c-placeholder"
            >
              {{ t('common.loading') }}
            </div>

            <!-- 全库为空 -->
            <div v-else-if="tasks.length === 0" class="wb-panel flex h-full items-center justify-center p-6">
              <div class="todo-empty">
                <el-icon :size="26" class="text-c-placeholder"><List /></el-icon>
                <p class="text-[12.5px] text-c-muted">{{ t('todo.empty.title') }}</p>
                <p class="text-[11px] text-c-placeholder">
                  {{ t('todo.empty.guide') }}
                </p>
              </div>
            </div>

            <!-- 1) 归档查看态（已完成 / 已冻结 / 已放弃 / 已失败） -->
            <section
              v-else-if="archiveMeta"
              class="todo-stage-single wb-panel flex h-full min-h-0 flex-col overflow-hidden"
            >
              <header class="flex shrink-0 items-center justify-between gap-3 border-b border-c-border-soft px-4 py-2.5">
                <div class="flex min-w-0 items-center gap-2">
                  <button
                    type="button"
                    class="todo-back-btn"
                    @click="archiveTab = null"
                  >
                    <el-icon :size="12"><ArrowLeft /></el-icon>
                    <span>{{ t('todo.workspace.backToActive') }}</span>
                  </button>
                  <span class="h-3.5 w-px bg-c-border-soft" aria-hidden="true" />
                  <h2 class="font-display text-[13px] font-semibold text-c-strong">{{ archiveMeta.label }}</h2>
                  <span class="rounded-full bg-c-fill px-2 py-px font-mono text-[10.5px] tabular-nums text-c-secondary">
                    {{ archiveMeta.nodes.length }}
                  </span>
                  <span class="hidden truncate text-[11px] text-c-placeholder md:inline">
                    {{ archiveMeta.tip }}
                  </span>
                </div>
              </header>

              <div class="min-h-0 flex-1 overflow-y-auto px-3 py-2.5">
                <div
                  v-if="archiveMeta.nodes.length === 0"
                  class="py-12 text-center text-[12px] text-c-placeholder"
                >
                  {{ t('todo.workspace.archiveEmpty', { label: archiveMeta.label }) }}
                </div>

                <TransitionGroup v-else name="todo" tag="div" class="todo-list space-y-[2px]">
                  <TodoNode
                    v-for="(node, i) in archiveMeta.nodes"
                    :key="node.id"
                    class="wb-cv-row"
                    :node="node"
                    :index="i"
                    :depth="0"
                    :draggable-enabled="false"
                    :dragging-id="null"
                    :drop-hint="null"
                    :highlight="justDoneId"
                    @toggle="onToggle"
                    @add="onAddSub"
                    @remove="onRemove"
                    @note="onNote"
                    @title="onTitle"
                    @due="onDue"
                    @status="onStatus"
                    @restore="onRestore"
                    @start-focus="onStartFocus"
                    @stop-focus="onStopFocus"
                    @tag="onTag"
                  />
                </TransitionGroup>
              </div>
            </section>

            <!-- 2) 筛选下无活跃待办 -->
            <div
              v-else-if="scheduleTasks.length === 0"
              class="wb-panel flex h-full flex-col items-center justify-center gap-2 p-6 text-center"
            >
              <p class="text-[12.5px] text-c-placeholder">{{ emptyHint }}</p>
              <button
                v-if="hasActiveFilters"
                type="button"
                class="todo-pill-btn is-on mt-1"
                @click="resetFilters"
              >
                {{ t('todo.workspace.clearFilters') }}
              </button>
            </div>

            <!-- 3) 宽屏左右双栏分流：左侧主区（最近 3 天）+ 右侧沉淀栏（3 天前 / 7 天前 / 1 个月前） -->
            <div v-else-if="isDualColumnActive" class="todo-dual-grid">
              <!-- 中央主区：最近 3 天 -->
              <section class="todo-stage-card is-primary flex min-h-0 flex-col overflow-hidden">
                <header class="todo-stage-card__head">
                  <div class="flex min-w-0 items-center gap-2">
                    <span class="h-2 w-2 shrink-0 rounded-full bg-emerald-400" />
                    <h2 class="font-display text-[13px] font-semibold text-c-strong">
                      {{ t('todo.age.recent') }}
                    </h2>
                    <span class="text-[10.5px] text-c-placeholder">{{ t('todo.age.recentRange') }}</span>
                    <span
                      v-if="stratification.recent.overdueCount > 0"
                      class="rounded-full bg-rose-500/15 px-1.5 py-px font-mono text-[10px] text-rose-300"
                    >
                      {{ t('todo.age.overdueBadge', { count: stratification.recent.overdueCount }) }}
                    </span>
                  </div>
                  <div class="flex shrink-0 items-center gap-2">
                    <span class="hidden text-[10.5px] text-c-placeholder xl:inline">
                      {{ t('todo.age.recentHint') }}
                    </span>
                    <span class="todo-stage-badge is-recent">{{ stratification.recent.count }}</span>
                  </div>
                </header>

                <div class="todo-stage-card__body">
                  <div v-if="stratification.recent.count === 0" class="todo-recent-calm">
                    <p class="text-[12.5px] font-medium text-c-secondary">
                      {{ t('todo.workspace.recentEmptyTitle') }}
                    </p>
                    <p class="mt-1 text-[11px] text-c-placeholder">
                      {{ t('todo.workspace.recentEmptyWithDormant', { count: stratification.counts.dormant }) }}
                    </p>
                  </div>

                  <TransitionGroup v-else name="todo" tag="div" class="todo-list space-y-[2px]">
                    <TodoNode
                      v-for="(node, i) in stratification.recent.nodes"
                      :key="node.id"
                      class="wb-cv-row"
                      :node="node"
                      :index="i"
                      :depth="0"
                      :draggable-enabled="draggableEnabled"
                      :dragging-id="draggingId"
                      :drop-hint="dropHint"
                      :highlight="justDoneId"
                      @toggle="onToggle"
                      @add="onAddSub"
                      @remove="onRemove"
                      @note="onNote"
                      @title="onTitle"
                      @due="onDue"
                      @status="onStatus"
                      @restore="onRestore"
                      @start-focus="onStartFocus"
                      @stop-focus="onStopFocus"
                      @tag="onTag"
                      @drag-start="(id) => (draggingId = id)"
                      @drag-hint="(h) => (dropHint = h)"
                      @drag-drop="onDragDrop"
                      @drag-end="draggingId = null; dropHint = null"
                    />
                  </TransitionGroup>
                </div>
              </section>

              <!-- 右侧沉淀区：3 天前 / 7 天前 / 1 个月前 -->
              <aside class="todo-stage-card is-dormant flex min-h-0 flex-col overflow-hidden">
                <header class="todo-stage-card__head">
                  <div class="flex min-w-0 items-center gap-2">
                    <h2 class="font-display text-[12.5px] font-semibold text-c-strong">
                      {{ t('todo.workspace.dormantShelfTitle') }}
                    </h2>
                    <span class="truncate text-[10.5px] text-c-placeholder">
                      {{ t('todo.workspace.dormantShelfSub') }}
                    </span>
                  </div>
                  <div class="flex shrink-0 items-center gap-1.5">
                    <button
                      type="button"
                      class="todo-mini-action"
                      @click="toggleAllDormant"
                    >
                      {{ allDormantExpanded ? t('todo.workspace.collapseAll') : t('todo.workspace.expandAll') }}
                    </button>
                    <span class="todo-stage-badge is-dormant">{{ stratification.counts.dormant }}</span>
                  </div>
                </header>

                <div class="todo-stage-card__body space-y-2.5">
                  <TodoAgeTierSection
                    v-for="tier in nonEmptyDormantTiers"
                    :key="tier.key"
                    :tier-key="tier.key"
                    :nodes="tier.nodes"
                    :overdue-count="tier.overdueCount"
                    :expanded="isTierExpanded(tier.key)"
                    :shelf="true"
                    :show-batch-freeze="tier.key === 'm1'"
                    :draggable-enabled="draggableEnabled"
                    :dragging-id="draggingId"
                    :drop-hint="dropHint"
                    :highlight="justDoneId"
                    @toggle-expand="toggleTierExpand(tier.key)"
                    @batch-freeze="onBatchFreezeMonthOld"
                    @toggle="onToggle"
                    @add="onAddSub"
                    @remove="onRemove"
                    @note="onNote"
                    @title="onTitle"
                    @due="onDue"
                    @status="onStatus"
                    @restore="onRestore"
                    @start-focus="onStartFocus"
                    @stop-focus="onStopFocus"
                    @tag="onTag"
                    @drag-start="(id) => (draggingId = id)"
                    @drag-hint="(h) => (dropHint = h)"
                    @drag-drop="onDragDrop"
                    @drag-end="draggingId = null; dropHint = null"
                  />
                </div>
              </aside>
            </div>

            <!-- 4) 聚焦单个时间层（点击左侧「最近3天 / 3天前 / 7天前 / 1个月前」） -->
            <section
              v-else-if="focusedTier"
              class="todo-stage-single todo-stage-card is-primary flex h-full min-h-0 flex-col overflow-hidden"
            >
              <header class="todo-stage-card__head">
                <div class="flex min-w-0 items-center gap-2">
                  <span
                    class="h-2 w-2 shrink-0 rounded-full"
                    :class="
                      focusedTier.key === 'recent'
                        ? 'bg-emerald-400'
                        : focusedTier.key === 'd3'
                          ? 'bg-sky-300'
                          : focusedTier.key === 'd7'
                            ? 'bg-amber-400'
                            : 'bg-rose-400'
                    "
                  />
                  <h2 class="font-display text-[13px] font-semibold text-c-strong">
                    {{ t(`todo.age.${focusedTier.key}`) }}
                  </h2>
                  <span class="text-[10.5px] text-c-placeholder">{{ t(`todo.age.${focusedTier.key}Range`) }}</span>
                  <span class="hidden truncate text-[11px] text-c-placeholder md:inline">
                    · {{ t('todo.workspace.singleTierHint') }}
                  </span>
                </div>
                <div class="flex shrink-0 items-center gap-2">
                  <button
                    v-if="focusedTier.key === 'm1' && focusedTier.count > 0"
                    type="button"
                    class="todo-mini-action"
                    :title="t('todo.age.freezeTierTip')"
                    @click="onBatchFreezeMonthOld"
                  >
                    {{ t('todo.age.freezeTierBtn') }}
                  </button>
                  <button
                    type="button"
                    class="todo-mini-action"
                    @click="ageFilter = 'all'"
                  >
                    {{ t('todo.age.all') }}
                  </button>
                  <span class="todo-stage-badge is-recent">{{ focusedTier.count }}</span>
                </div>
              </header>

              <div class="todo-stage-card__body">
                <div
                  v-if="focusedTier.count === 0"
                  class="py-12 text-center text-[12px] text-c-placeholder"
                >
                  {{ t('todo.empty.filtered') }}
                </div>
                <TransitionGroup v-else name="todo" tag="div" class="todo-list space-y-[2px]">
                  <TodoNode
                    v-for="(node, i) in focusedTier.nodes"
                    :key="node.id"
                    class="wb-cv-row"
                    :node="node"
                    :index="i"
                    :depth="0"
                    :draggable-enabled="draggableEnabled"
                    :dragging-id="draggingId"
                    :drop-hint="dropHint"
                    :highlight="justDoneId"
                    @toggle="onToggle"
                    @add="onAddSub"
                    @remove="onRemove"
                    @note="onNote"
                    @title="onTitle"
                    @due="onDue"
                    @status="onStatus"
                    @restore="onRestore"
                    @start-focus="onStartFocus"
                    @stop-focus="onStopFocus"
                    @tag="onTag"
                    @drag-start="(id) => (draggingId = id)"
                    @drag-hint="(h) => (dropHint = h)"
                    @drag-drop="onDragDrop"
                    @drag-end="draggingId = null; dropHint = null"
                  />
                </TransitionGroup>
              </div>
            </section>

            <!-- 5) 单栏垂直分层（用户切单栏分层，或全部任务均在近 3 天内无沉淀任务） -->
            <section
              v-else-if="stratified"
              class="todo-stage-single todo-stage-card is-primary flex h-full min-h-0 flex-col overflow-hidden"
            >
              <header class="todo-stage-card__head">
                <div class="flex min-w-0 items-center gap-2">
                  <span class="h-2 w-2 shrink-0 rounded-full bg-emerald-400" />
                  <h2 class="font-display text-[13px] font-semibold text-c-strong">
                    {{
                      nonEmptyDormantTiers.length === 0
                        ? t('todo.age.recent')
                        : t('todo.workspace.activeStageTitle')
                    }}
                  </h2>
                  <span class="text-[11px] text-c-placeholder">
                    {{
                      nonEmptyDormantTiers.length === 0
                        ? t('todo.workspace.dormantEmpty')
                        : t('todo.age.recentHint')
                    }}
                  </span>
                </div>
                <span class="todo-stage-badge is-recent">{{ stratification.counts.all }}</span>
              </header>

              <div class="todo-stage-card__body space-y-2.5">
                <!-- 无沉淀任务时直接平铺「最近 3 天」避免多余套壳 -->
                <TransitionGroup
                  v-if="nonEmptyDormantTiers.length === 0"
                  name="todo"
                  tag="div"
                  class="todo-list space-y-[2px]"
                >
                  <TodoNode
                    v-for="(node, i) in stratification.recent.nodes"
                    :key="node.id"
                    class="wb-cv-row"
                    :node="node"
                    :index="i"
                    :depth="0"
                    :draggable-enabled="draggableEnabled"
                    :dragging-id="draggingId"
                    :drop-hint="dropHint"
                    :highlight="justDoneId"
                    @toggle="onToggle"
                    @add="onAddSub"
                    @remove="onRemove"
                    @note="onNote"
                    @title="onTitle"
                    @due="onDue"
                    @status="onStatus"
                    @restore="onRestore"
                    @start-focus="onStartFocus"
                    @stop-focus="onStopFocus"
                    @tag="onTag"
                    @drag-start="(id) => (draggingId = id)"
                    @drag-hint="(h) => (dropHint = h)"
                    @drag-drop="onDragDrop"
                    @drag-end="draggingId = null; dropHint = null"
                  />
                </TransitionGroup>

                <!-- 单栏分层模式：四层依次排列，各层可折叠 -->
                <template v-else>
                  <TodoAgeTierSection
                    v-for="tier in nonEmptyAllTiers"
                    :key="tier.key"
                    :tier-key="tier.key"
                    :nodes="tier.nodes"
                    :overdue-count="tier.overdueCount"
                    :expanded="isTierExpanded(tier.key)"
                    :collapsible="tier.key !== 'recent'"
                    :show-batch-freeze="tier.key === 'm1'"
                    :draggable-enabled="draggableEnabled"
                    :dragging-id="draggingId"
                    :drop-hint="dropHint"
                    :highlight="justDoneId"
                    @toggle-expand="toggleTierExpand(tier.key)"
                    @batch-freeze="onBatchFreezeMonthOld"
                    @toggle="onToggle"
                    @add="onAddSub"
                    @remove="onRemove"
                    @note="onNote"
                    @title="onTitle"
                    @due="onDue"
                    @status="onStatus"
                    @restore="onRestore"
                    @start-focus="onStartFocus"
                    @stop-focus="onStopFocus"
                    @tag="onTag"
                    @drag-start="(id) => (draggingId = id)"
                    @drag-hint="(h) => (dropHint = h)"
                    @drag-drop="onDragDrop"
                    @drag-end="draggingId = null; dropHint = null"
                  />
                </template>
              </div>
            </section>

            <!-- 6) 经典平铺列表（用户主动关闭「时间分层」时） -->
            <section
              v-else
              class="todo-stage-single todo-stage-card is-primary flex h-full min-h-0 flex-col overflow-hidden"
            >
              <div class="todo-stage-card__body">
                <TransitionGroup name="todo" tag="div" class="todo-list space-y-[2px]">
                  <TodoNode
                    v-for="(node, i) in visibleActiveTasks"
                    :key="node.id"
                    class="wb-cv-row"
                    :node="node"
                    :index="i"
                    :depth="0"
                    :draggable-enabled="draggableEnabled"
                    :dragging-id="draggingId"
                    :drop-hint="dropHint"
                    :highlight="justDoneId"
                    @toggle="onToggle"
                    @add="onAddSub"
                    @remove="onRemove"
                    @note="onNote"
                    @title="onTitle"
                    @due="onDue"
                    @status="onStatus"
                    @restore="onRestore"
                    @start-focus="onStartFocus"
                    @stop-focus="onStopFocus"
                    @tag="onTag"
                    @drag-start="(id) => (draggingId = id)"
                    @drag-hint="(h) => (dropHint = h)"
                    @drag-drop="onDragDrop"
                    @drag-end="draggingId = null; dropHint = null"
                  />
                </TransitionGroup>
              </div>
            </section>
          </div>

          <!-- 底部提示条 -->
          <div
            class="flex shrink-0 items-center justify-between gap-2 px-1 text-[10.5px] text-c-placeholder"
          >
            <span class="truncate">
              {{ draggableEnabled ? t('todo.footer.listDraggable') : t('todo.footer.listLocked') }}
            </span>
            <span class="shrink-0 font-mono tabular-nums">
              {{ t('todo.footer.counts', { roots: pruned.length, total: status.total }) }}
            </span>
          </div>
        </template>

        <!-- ===== 看板视图（全宽三列 + 时间分层快筛） ===== -->
        <div v-else class="wb-panel flex min-h-0 flex-1 flex-col overflow-hidden">
          <div class="flex shrink-0 flex-wrap items-center gap-2 border-b border-c-border-soft px-3 py-2">
            <span class="font-display text-[12px] font-medium text-c-secondary">
              {{ t('todo.board.toolbarHint') }}
            </span>

            <div class="flex flex-wrap items-center gap-1">
              <button
                v-for="pill in boardAgePills"
                :key="pill.key"
                type="button"
                class="todo-age-pill"
                :class="ageFilter === pill.key ? 'is-on' : ''"
                @click="ageFilter = pill.key"
              >
                <span class="h-1.5 w-1.5 rounded-full" :class="pill.dot" />
                <span>{{ pill.label }}</span>
                <span class="font-mono text-[9.5px] opacity-65">{{ pill.count }}</span>
              </button>
            </div>

            <div class="ml-auto flex items-center gap-2">
              <button
                type="button"
                class="board-done-toggle"
                :class="showBoardDone ? 'is-on' : ''"
                @click="showBoardDone = !showBoardDone"
              >
                {{ showBoardDone ? t('todo.board.hideDone') : t('todo.board.showDone') }}
              </button>

              <label class="todo-search">
                <el-icon :size="11" class="shrink-0 text-c-placeholder"><Search /></el-icon>
                <input
                  ref="searchEl"
                  v-model="keyword"
                  type="text"
                  spellcheck="false"
                  :placeholder="t('todo.search.placeholder')"
                  class="min-w-0 flex-1 bg-transparent text-[11.5px] text-c-strong outline-none placeholder:text-c-placeholder"
                  @keydown.esc="keyword = ''"
                />
                <kbd v-if="!keyword" class="todo-kbd">/</kbd>
              </label>
            </div>
          </div>

          <div class="min-h-0 flex-1 overflow-hidden px-3 py-3">
            <div class="grid h-full min-h-0 grid-cols-1 gap-3 lg:grid-cols-3">
              <section
                v-for="col in boardColumns"
                :key="col.meta.value"
                class="board-col wb-panel flex min-h-0 flex-col overflow-hidden"
                :class="boardDragOver === col.meta.value ? 'is-drop' : ''"
                @dragover.prevent="boardDragOver = col.meta.value"
                @dragleave="boardDragOver = null"
                @drop.prevent="onBoardDrop(col.meta.value)"
              >
                <header
                  class="flex shrink-0 items-center gap-2 border-b border-c-border-soft px-3 py-2"
                  :class="col.meta.header"
                >
                  <span class="h-2 w-2 shrink-0 rounded-full" :class="col.meta.dot" />
                  <h2 class="font-display text-[13px] font-semibold text-c-strong">{{ col.meta.label }}</h2>
                  <span class="rounded bg-c-fill-faint px-1.5 py-0.5 text-[10px] font-medium" :class="col.meta.text">
                    {{ col.meta.rank }}
                  </span>
                  <span class="ml-auto font-mono text-[11px] tabular-nums text-c-muted">{{ col.unfinished }}</span>
                  <button
                    type="button"
                    class="board-add"
                    :title="t('todo.board.addToColTip', { label: col.meta.label })"
                    @click="onBoardAddTo(col.meta.value)"
                  >
                    +
                  </button>
                </header>

                <div class="min-h-0 flex-1 overflow-y-auto px-2 py-2">
                  <TransitionGroup name="bc" tag="div" class="board-list space-y-2">
                    <div
                      v-for="node in col.nodes"
                      :key="node.id"
                      class="board-card group"
                      :class="[col.meta.card, boardDraggingId === node.id ? 'is-dragging' : '']"
                      draggable="true"
                      @dragstart="onBoardDragStart(node.id, $event)"
                      @dragend="onBoardDragEnd"
                    >
                      <TodoNode
                        :node="node"
                        :index="0"
                        :depth="0"
                        compact
                        :draggable-enabled="false"
                        :dragging-id="null"
                        :drop-hint="null"
                        :highlight="null"
                        @toggle="onToggle"
                        @add="onAddSub"
                        @remove="onRemove"
                        @note="onNote"
                        @title="onTitle"
                        @due="onDue"
                        @status="onStatus"
                        @restore="onRestore"
                        @start-focus="onStartFocus"
                        @stop-focus="onStopFocus"
                        @tag="onTag"
                        @priority="onChangePriority"
                      />
                    </div>
                  </TransitionGroup>

                  <TransitionGroup
                    v-if="showBoardDone && boardDoneByPriority.get(col.meta.value)?.length"
                    name="bc"
                    tag="div"
                    class="board-list mt-2 space-y-2 border-t border-dashed border-c-border pt-2 opacity-60"
                  >
                    <div
                      v-for="node in boardDoneByPriority.get(col.meta.value)"
                      :key="node.id"
                      class="board-card group"
                      :class="col.meta.card"
                    >
                      <TodoNode
                        :node="node"
                        :index="0"
                        :depth="0"
                        compact
                        :draggable-enabled="false"
                        :dragging-id="null"
                        :drop-hint="null"
                        :highlight="null"
                        @toggle="onToggle"
                        @add="onAddSub"
                        @remove="onRemove"
                        @note="onNote"
                        @title="onTitle"
                        @due="onDue"
                        @status="onStatus"
                        @restore="onRestore"
                        @start-focus="onStartFocus"
                        @stop-focus="onStopFocus"
                        @tag="onTag"
                        @priority="onChangePriority"
                      />
                    </div>
                  </TransitionGroup>

                  <div v-if="col.nodes.length === 0" class="board-empty">
                    <el-icon :size="18" class="text-c-placeholder"><Tickets /></el-icon>
                    <p class="text-[11px] text-c-placeholder">{{ t('todo.board.colEmpty') }}</p>
                  </div>
                </div>
              </section>
            </div>
          </div>

          <div
            class="flex shrink-0 items-center justify-between gap-2 border-t border-c-border-soft px-3 py-1.5 text-[10.5px] text-c-placeholder"
          >
            <span class="truncate">{{ t('todo.footer.board') }}</span>
            <span class="shrink-0 font-mono tabular-nums">
              {{ t('todo.footer.counts', { roots: pruned.length, total: status.total }) }}
            </span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
/* ---------------------------------------------------------------------------
 * 容器查询驱动的三区自适应空间布局（全宽三区 + 左右分栏）
 * ------------------------------------------------------------------------- */
.todo-workspace {
  container-type: inline-size;
  container-name: todo-workspace;
}

.todo-main {
  container-type: inline-size;
  container-name: todo-main;
}

.todo-compact-filters.is-narrow-only,
.todo-compact-secondary.is-narrow-only {
  display: none;
}

/* 窄容器（< 820px）：自动隐藏左侧导航轨，切出顶部紧凑筛选条 */
@container todo-workspace (max-width: 819px) {
  .todo-workspace__rail {
    display: none;
  }
  .todo-wide-context {
    display: none;
  }
  .todo-compact-filters.is-narrow-only,
  .todo-compact-secondary.is-narrow-only {
    display: flex;
  }
  .todo-rail-reopen {
    display: none;
  }
}

/* 双栏分流舞台：窄容器为自然纵排单列（无嵌套双滚动条、无卡片重叠），宽容器（>= 820px）左右并排独立滚动 */
.todo-dual-grid {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
  gap: 12px;
  overflow-y: auto;
  padding-bottom: 4px;
}

.todo-dual-grid > .todo-stage-card {
  flex: none;
  min-height: auto;
  overflow: visible;
}

.todo-dual-grid > .todo-stage-card > .todo-stage-card__body {
  flex: none;
  overflow: visible;
}

@container todo-main (min-width: 860px) {
  .todo-dual-grid {
    display: grid;
    grid-template-columns: minmax(0, 1.38fr) minmax(320px, min(470px, 42%));
    grid-template-rows: minmax(0, 1fr);
    align-content: stretch;
    overflow: hidden;
    padding-bottom: 0;
  }
  .todo-dual-grid > .todo-stage-card {
    min-height: 0;
    overflow: hidden;
  }
  .todo-dual-grid > .todo-stage-card > .todo-stage-card__body {
    flex: 1 1 0%;
    overflow-y: auto;
  }
}

.todo-stage-single {
  width: 100%;
  max-width: 1120px;
  margin-inline: auto;
}

/* 面板表面层级：主区（近期活跃）亮一层，沉淀栏略退一层，直观建立心理边界 */
.todo-stage-card {
  border-radius: 12px;
  border: 1px solid var(--c-border-soft);
}
.todo-stage-card.is-primary {
  border-color: var(--c-border);
  background: var(--c-surface-2);
  box-shadow: var(--c-shadow-card);
}
.todo-stage-card.is-dormant {
  background: var(--c-surface);
}

.todo-stage-card__head {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  border-bottom: 1px solid var(--c-border-soft);
  padding: 9px 14px;
}

.todo-stage-card__body {
  min-height: 0;
  flex: 1;
  overflow-y: auto;
  padding: 8px 10px;
}

.todo-stage-badge {
  flex-shrink: 0;
  min-width: 22px;
  border-radius: 999px;
  padding: 0 7px;
  text-align: center;
  font-family: var(--wb-mono, monospace);
  font-size: 11px;
  line-height: 19px;
  font-variant-numeric: tabular-nums;
}
.todo-stage-badge.is-recent {
  background: rgb(var(--ac-emerald-400) / 0.14);
  color: rgb(var(--ac-emerald-300));
}
.todo-stage-badge.is-dormant {
  background: rgb(var(--ac-amber-400) / 0.14);
  color: rgb(var(--ac-amber-300));
}

.todo-recent-calm {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  margin: 20px 8px;
  border-radius: 10px;
  border: 1px dashed var(--c-border);
  padding: 36px 16px;
  text-align: center;
}

/* 离场行绝对定位的上下文 */
.todo-list {
  position: relative;
}

.todo-header-btn,
.todo-rail-reopen {
  display: flex;
  height: 24px;
  width: 24px;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  border-radius: 6px;
  border: 1px solid var(--c-border-soft);
  color: var(--c-placeholder);
  transition: background-color 140ms ease, color 140ms ease, border-color 140ms ease;
}
.todo-header-btn:hover,
.todo-rail-reopen:hover {
  border-color: var(--c-border-strong);
  background: var(--c-fill-faint);
  color: var(--c-strong);
}
.todo-header-btn.is-busy :deep(.el-icon) {
  animation: todo-spin 900ms linear infinite;
}
@keyframes todo-spin {
  to {
    transform: rotate(360deg);
  }
}

.todo-context-chip {
  display: inline-flex;
  align-items: center;
  border-radius: 999px;
  background: var(--c-fill);
  padding: 1px 7px;
  font-size: 10.5px;
  color: var(--c-secondary);
}
.todo-context-chip.is-tag {
  background: rgb(var(--ac-sky-300) / 0.14);
  color: rgb(var(--ac-sky-300));
}

.todo-pill-btn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  border-radius: 6px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-fill-faint);
  padding: 2px 8px;
  font-size: 11px;
  color: var(--c-muted);
  transition: background-color 140ms ease, border-color 140ms ease, color 140ms ease;
}
.todo-pill-btn:hover {
  border-color: var(--c-border-strong);
  color: var(--c-strong);
}
.todo-pill-btn.is-on {
  border-color: rgb(var(--ac-brand-400) / 0.42);
  background: rgb(var(--ac-brand-400) / 0.11);
  color: rgb(var(--ac-brand-300));
}
.todo-pill-btn.todo-split-toggle {
  display: none;
}
@container todo-main (min-width: 860px) {
  .todo-pill-btn.todo-split-toggle {
    display: inline-flex;
  }
}

.todo-mini-action {
  border-radius: 5px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface-2);
  padding: 1px 7px;
  font-size: 10.5px;
  color: var(--c-muted);
  transition: border-color 140ms ease, color 140ms ease, background-color 140ms ease;
}
.todo-mini-action:hover {
  border-color: var(--c-border-strong);
  color: var(--c-strong);
}

.todo-back-btn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  border-radius: 6px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface-2);
  padding: 2px 8px;
  font-size: 11px;
  color: var(--c-secondary);
  transition: border-color 140ms ease, color 140ms ease, background-color 140ms ease;
}
.todo-back-btn:hover {
  border-color: var(--c-border-strong);
  color: var(--c-strong);
}

.todo-age-pill {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  border-radius: 999px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-fill-faint);
  padding: 1px 7px;
  font-size: 10.5px;
  line-height: 17px;
  color: var(--c-secondary);
  transition: background-color 140ms ease, border-color 140ms ease, color 140ms ease;
}
.todo-age-pill:hover {
  border-color: var(--c-border-strong);
  color: var(--c-strong);
}
.todo-age-pill.is-on {
  border-color: rgb(var(--ac-brand-400) / 0.45);
  background: rgb(var(--ac-brand-400) / 0.13);
  color: var(--c-strong);
  font-weight: 500;
}

.todo-archive-chip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  border-radius: 6px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface);
  padding: 1px 7px;
  font-size: 10.5px;
  line-height: 18px;
  color: var(--c-muted);
  transition: background-color 140ms ease, border-color 140ms ease, color 140ms ease;
}
.todo-archive-chip:hover {
  border-color: var(--c-border-strong);
  color: var(--c-strong);
}
.todo-archive-chip.is-on {
  border-color: rgb(var(--ac-brand-400) / 0.45);
  background: rgb(var(--ac-brand-400) / 0.12);
  color: var(--c-strong);
}
.todo-archive-chip.is-flash {
  animation: todo-done-flash 900ms cubic-bezier(0.16, 1, 0.3, 1) both;
}

.todo-search {
  display: flex;
  align-items: center;
  gap: 5px;
  width: 176px;
  border-radius: 6px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-fill-faint);
  padding: 2px 6px;
  transition: border-color 150ms ease, background-color 150ms ease;
}
.todo-search:focus-within {
  border-color: rgb(var(--ac-brand-400) / 0.45);
  background: var(--c-surface-2);
}
.todo-kbd {
  flex-shrink: 0;
  border-radius: 3px;
  border: 1px solid var(--c-border-soft);
  padding: 0 3px;
  font-family: var(--wb-mono, monospace);
  font-size: 9.5px;
  line-height: 13px;
  color: var(--c-placeholder);
}

.todo-select {
  appearance: none;
  cursor: pointer;
  border-radius: 6px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-fill-faint);
  padding: 3px 18px 3px 8px;
  font-size: 11px;
  color: var(--c-secondary);
  outline: none;
  transition: border-color 150ms ease;
}
.todo-select:hover {
  border-color: var(--c-border-strong);
}
.todo-select__arrow {
  pointer-events: none;
  position: absolute;
  right: 6px;
  top: 50%;
  transform: translateY(-50%);
  font-size: 9px;
  color: var(--c-placeholder);
}

.todo-filter-tag {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  border-radius: 999px;
  border: 1px solid transparent;
  padding: 0 7px;
  font-size: 10.5px;
  line-height: 17px;
  color: rgb(var(--ac-sky-300));
  background: rgb(var(--ac-sky-300) / 0.1);
  transition: background-color 140ms ease, border-color 140ms ease;
}
.todo-filter-tag:hover {
  background: rgb(var(--ac-sky-300) / 0.18);
}
.todo-filter-tag.is-on {
  border-color: rgb(var(--ac-sky-300) / 0.55);
  background: rgb(var(--ac-sky-300) / 0.24);
}

.todo-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  max-width: 440px;
  width: 100%;
  padding: 36px 16px;
  border-radius: 10px;
  border: 1px dashed var(--c-border);
  text-align: center;
}

@keyframes todo-done-flash {
  0% {
    background: rgb(var(--ac-emerald-400) / 0.2);
    color: rgb(var(--ac-emerald-300));
  }
  100% {
    background: transparent;
  }
}

/* 入场错峰：切换筛选后短暂生效 */
.is-stagger :deep(.todo-row) {
  animation: todo-row-in 200ms cubic-bezier(0.16, 1, 0.3, 1) both;
  animation-delay: calc(var(--i, 0) * 16ms);
}
@keyframes todo-row-in {
  from {
    opacity: 0;
    transform: translateY(-3px);
  }
  to {
    opacity: 1;
    transform: none;
  }
}

/* ----- 视图切换：列表 / 看板 ----- */
.todo-view-switch {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  border-radius: 7px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-fill-faint);
  padding: 2px;
}
.todo-view-switch button {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  border-radius: 5px;
  padding: 2px 8px;
  font-size: 11px;
  color: var(--c-placeholder);
  transition: background-color 150ms ease, color 150ms ease;
}
.todo-view-switch button:hover {
  color: var(--c-secondary);
}
.todo-view-switch button.is-on {
  background: var(--c-surface-2);
  color: var(--c-strong);
  box-shadow: 0 1px 2px rgb(0 0 0 / 0.14);
}

/* ----- 看板列 ----- */
.board-col {
  transition:
    background-color 180ms cubic-bezier(0.16, 1, 0.3, 1),
    box-shadow 180ms cubic-bezier(0.16, 1, 0.3, 1);
}
.board-col.is-drop {
  background-color: rgb(var(--ac-brand-400) / 0.045);
  box-shadow: inset 0 0 0 1px rgb(var(--ac-brand-400) / 0.32);
}
.board-add {
  display: flex;
  height: 18px;
  width: 18px;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  border-radius: 5px;
  border: 1px solid var(--c-border-soft);
  font-size: 14px;
  line-height: 1;
  color: var(--c-placeholder);
  transition: background-color 140ms ease, color 140ms ease, border-color 140ms ease;
}
.board-add:hover {
  border-color: rgb(var(--ac-brand-400) / 0.5);
  background: rgb(var(--ac-brand-400) / 0.12);
  color: rgb(var(--ac-brand-300));
}

.board-done-toggle {
  border-radius: 6px;
  border: 1px solid var(--c-border-soft);
  padding: 2px 8px;
  font-size: 11px;
  color: var(--c-placeholder);
  transition: background-color 140ms ease, color 140ms ease, border-color 140ms ease;
}
.board-done-toggle:hover {
  color: var(--c-secondary);
}
.board-done-toggle.is-on {
  border-color: rgb(var(--ac-brand-400) / 0.4);
  background: rgb(var(--ac-brand-400) / 0.1);
  color: rgb(var(--ac-brand-200));
}

.board-card {
  border-radius: 8px;
  border-width: 1px;
  border-style: solid;
  cursor: grab;
  transition:
    transform 160ms cubic-bezier(0.16, 1, 0.3, 1),
    opacity 160ms cubic-bezier(0.16, 1, 0.3, 1);
}
.board-card:active {
  cursor: grabbing;
}
.board-card:hover {
  transform: translateY(-1px);
}
.board-card.is-dragging {
  opacity: 0.45;
  transform: scale(0.985);
}

.board-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  margin: 6px 2px;
  padding: 24px 10px;
  border-radius: 8px;
  border: 1px dashed var(--c-border);
  text-align: center;
}

.board-list {
  position: relative;
}
.bc-enter-from,
.bc-leave-to {
  opacity: 0;
  transform: translateY(-4px) scale(0.99);
}
.bc-enter-active {
  transition:
    opacity 180ms cubic-bezier(0.16, 1, 0.3, 1),
    transform 180ms cubic-bezier(0.16, 1, 0.3, 1);
}
.bc-leave-active {
  position: absolute;
  left: 0;
  right: 0;
  transition:
    opacity 140ms cubic-bezier(0.16, 1, 0.3, 1),
    transform 140ms cubic-bezier(0.16, 1, 0.3, 1);
}
.bc-move {
  transition: transform 180ms cubic-bezier(0.16, 1, 0.3, 1);
}

@media (prefers-reduced-motion: reduce) {
  .board-card,
  .board-col {
    transition: none;
  }
  .board-card:hover,
  .board-card.is-dragging {
    transform: none;
  }
  .bc-enter-active,
  .bc-leave-active,
  .bc-move {
    transition: none;
  }
}
</style>

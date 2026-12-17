<script setup lang="ts">
/**
 * TODO · 任务页（录入 + 列表 + 看板三合一）。
 *
 * 版面自上而下三层，越往下越「重」（表面亮度逐层抬升）：
 *   1. 顶部状态条：完成率环 + 四个会滚动的计数，只读，不抢注意力；
 *   2. 快速录入条：自然语言（日期 / #标签 / !优先级）边打边解析，两种视图共用；
 *   3. 任务面板：视图切换（列表 / 看板）+ 搜索，一种数据两种看法。
 *
 * 列表视图：分区标签、排序、标签筛选、树形任务与已完成/封存折叠区，可拖拽改序。
 * 看板视图：按优先级分三列，卡片即紧凑任务行，可就地切档或跨列拖拽；列头「+」
 * 预填该列优先级并聚焦顶部录入条，不再保留列底输入框。搜索对两种视图都生效，
 * 分区 / 标签 / 排序只在列表视图出现。
 *
 * 动效一律由用户动作触发（切视图、切分区、勾选、拖拽、提交），不做常驻自播动画。
 * 两种视图共用同一份 tasks 与同一套刷新 / 事件订阅；写操作由 Go 侧广播
 * todo:updated，本页与统计页据此刷新，不再轮询。
 */
import { computed, nextTick, onBeforeUnmount, onMounted, provide, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ArrowRight, List, Refresh, Search, Tickets } from '@element-plus/icons-vue'
import TodoComposer from '@/components/todo/TodoComposer.vue'
import TodoFilterTabs from '@/components/todo/TodoFilterTabs.vue'
import TodoNode from '@/components/todo/TodoNode.vue'
import TodoProgressRing from '@/components/todo/TodoProgressRing.vue'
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
import { focusSpanText } from '@/utils/todo-focus'
import { hasTag, splitTags } from '@/utils/todo-tags'
import { getTodoPriorities, type TodoPriorityMeta } from '@/utils/todo-priority'
import type {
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
const VIEW_MODE_KEY = 'bailiwork.todo.view-mode'

function readViewMode(): TodoViewMode {
  try {
    return localStorage.getItem(VIEW_MODE_KEY) === 'board' ? 'board' : 'list'
  } catch {
    return 'list'
  }
}

const tasks = ref<TodoTaskNode[]>([])
const loading = ref(false)
const error = ref('')
const showDone = ref(false)
const showFrozen = ref(false)
const showDropped = ref(false)
const showFailed = ref(false)

/** 列表 / 看板视图模式，用户选择记在本地，下次打开沿用 */
const viewMode = ref<TodoViewMode>(readViewMode())
watch(viewMode, (v) => {
  try {
    localStorage.setItem(VIEW_MODE_KEY, v)
  } catch {
    /* 隐私模式下 localStorage 可能不可用，忽略即可 */
  }
})

/** 看板跨列拖拽 */
const boardDraggingId = ref<number | null>(null)
const boardDragOver = ref<TodoPriority | null>(null)

const { t } = useI18n()

const drafts = useDraftsStore()
const tabActive = useTabActive()

const keyword = ref(drafts.todoFilter?.keyword ?? '')
const bucket = ref<TodoBucket>((drafts.todoFilter?.statusTab as TodoBucket) || 'all')
const sortBy = ref<TodoSort>('manual')
const tagFilter = ref<string | null>(drafts.todoFilter?.selectedTag || null)

watch([viewMode, bucket, keyword, tagFilter], ([vm, b, kw, tag]) => {
  drafts.saveTodoFilter({
    viewMode: vm,
    statusTab: b,
    keyword: kw,
    selectedTag: tag ?? '',
    composerDraft: drafts.todoFilter?.composerDraft ?? '',
  })
}, { immediate: true })
const matchedIds = ref<Set<number> | null>(null)
const reminder = ref<TodoReminder | null>(null)

const draggingId = ref<number | null>(null)
const dropHint = ref<TodoDragHint | null>(null)
const justDoneId = ref<number | null>(null)
const doneFlash = ref(false)

/** 鼠标当前悬停的任务行 id；回车快捷键据此决定「加子任务」还是「聚焦录入框」 */
const hoveredTodoId = ref<number | null>(null)
/** 加子任务请求信号：seq 递增保证悬停同一任务连续回车也能逐次触发 */
const addSubRequest = ref<TodoAddSubRequest | null>(null)
provide(TODO_ADD_SUB_KEY, addSubRequest)
let addSubSeq = 0

/** 列表入场错峰开关：只在主动切换筛选后打开一小会儿 */
const staggering = ref(false)

const searchEl = ref<HTMLInputElement | null>(null)
const listEl = ref<HTMLElement | null>(null)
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
  () => sortBy.value === 'manual' && matchedIds.value === null && tagFilter.value === null,
)

// ---------------------------------------------------------------------------
// 看板视图：同一批任务按优先级分三列。只受搜索影响（分区 / 标签 / 排序仅列表用）。
// 卡片渲染复用 TodoNode 的紧凑态，不再维护第二套任务卡片模板。
// ---------------------------------------------------------------------------
interface BoardColumn {
  meta: TodoPriorityMeta
  nodes: TodoTaskNode[]
  unfinished: number
}

const boardSearchIds = computed(() => matchedIds.value)

const boardColumns = computed<BoardColumn[]>(() =>
  getTodoPriorities().map((meta) => {
    const roots = pruned.value.filter((n) => n.priority === meta.value)
    // 搜索命中时，根任务自身或其子孙命中都保留（filterTree 已保留祖先链，
    // 这里 pruned 是根集合，需判断子树里是否有命中 id）。
    const nodes = boardSearchIds.value
      ? roots.filter((root) => {
          if (boardSearchIds.value!.has(root.id)) return true
          // 看板只承载在办任务：已完成的子任务在父任务下另有折叠区，不参与看板搜索命中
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

/** 看板「显示已完成」：从完整树里取已完成的根任务，同样只受搜索影响 */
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

/**
 * 主列表只保留在办（status=todo）的根任务；子节点全量下传，
 * 由 TodoNode 按状态拆成「在办 / 已完成子任务」两区，避免已完成任务从界面上凭空消失。
 */
function pruneTodo(node: TodoTaskNode): TodoTaskNode {
  return {
    ...node,
    children: node.children.map(pruneTodo),
  }
}

function bucketOf(node: TodoTaskNode): Exclude<TodoBucket, 'all'> {
  if (!node.dueAt) return 'none'
  if (node.dueAt * 1000 < Date.now()) return 'overdue'
  const end = new Date()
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

/** 标签筛选同样保留祖先链，保证树不断层 */
function filterByTag(nodes: TodoTaskNode[], tag: string): TodoTaskNode[] {
  const keep = (n: TodoTaskNode): boolean => hasTag(n.title, tag) || n.children.some(keep)
  const walk = (arr: TodoTaskNode[]): TodoTaskNode[] =>
    arr
      .filter(keep)
      .map((n) => ({ ...n, children: hasTag(n.title, tag) ? n.children : walk(n.children) }))
  return walk(nodes)
}

const pruned = computed(() => tasks.value.filter((n) => n.status === 'todo').map(pruneTodo))

/** 搜索 / 标签筛选后的全集（分区计数也基于它，保证数字和列表一致） */
const baseTasks = computed(() => {
  let list = pruned.value
  if (matchedIds.value) list = filterTree(list, matchedIds.value)
  if (tagFilter.value) list = filterByTag(list, tagFilter.value)
  return list
})

const activeTasks = computed(() =>
  bucket.value === 'all' ? baseTasks.value : baseTasks.value.filter((n) => bucketOf(n) === bucket.value),
)

const doneTasks = computed(() => {
  let list = tasks.value.filter((n) => n.status === 'done')
  if (matchedIds.value) list = list.filter((n) => matchedIds.value!.has(n.id))
  if (tagFilter.value) list = list.filter((n) => hasTag(n.title, tagFilter.value!))
  return list
})

/** 状态分组：只列根任务，搜索与标签筛选同样生效 */
function closedRoots(status: Extract<TodoStatus, 'frozen' | 'dropped' | 'failed'>): TodoTaskNode[] {
  let list = tasks.value.filter((n) => n.status === status)
  if (matchedIds.value) list = list.filter((n) => matchedIds.value!.has(n.id))
  if (tagFilter.value) list = list.filter((n) => hasTag(n.title, tagFilter.value!))
  return list
}

const frozenTasks = computed(() => closedRoots('frozen'))
const droppedTasks = computed(() => closedRoots('dropped'))
const failedTasks = computed(() => closedRoots('failed'))

/** 空列表提示：只有封存任务时，告诉用户东西在下面的分组里，而不是「没有待办」 */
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
      // 标签筛选仍只统计未完成任务，口径与改动前一致
      walk(n.children.filter((c) => c.status === 'todo'))
    }
  }
  walk(pruned.value)
  return [...map.values()].sort((a, b) => b.count - a.count || a.tag.localeCompare(b.tag))
})

// ---------------------------------------------------------------------------
// 顶部状态：未完成 / 今日待办（含逾期）/ 已完成 + 完成率环
// ---------------------------------------------------------------------------
function dueTodayOrOverdue(t: TodoTask): boolean {
  if (!t.dueAt) return false
  const now = Date.now()
  if (t.dueAt * 1000 < now) return true
  const end = new Date()
  end.setHours(23, 59, 59, 999)
  return t.dueAt * 1000 <= end.getTime()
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

// 完成度口径与后端一致：分母只算在办任务（todo + done），封存状态不进分母，
// 否则「放弃一堆」会让完成率虚高。
const status = computed(() => {
  const all = flatTasks.value.filter((t) => t.status === 'todo' || t.status === 'done')
  const total = all.length
  const done = all.filter((t) => t.status === 'done').length
  const unfinished = all.filter((t) => t.status === 'todo').length
  const today = all.filter((t) => t.status === 'todo' && dueTodayOrOverdue(t)).length
  // 进行中 = 未完成且已点开始（startedAt > 0），与左侧卡片同一口径
  const running = all.filter((t) => t.status === 'todo' && t.startedAt > 0).length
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
// 数据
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
    if (bucket.value !== 'all') bucket.value = 'all'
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

/** 勾选完成后把任务「送」进已完成区：展开分组、闪一下行、计数滚动，并滚到可见处 */
function markJustDone(id: number): void {
  justDoneId.value = id
  showDone.value = true
  doneFlash.value = true
  window.setTimeout(() => (doneFlash.value = false), 900)
  window.setTimeout(() => {
    if (justDoneId.value === id) justDoneId.value = null
  }, 1700)
  void nextTick(() => {
    window.setTimeout(() => {
      listEl.value
        ?.querySelector<HTMLElement>(`[data-todo-id="${id}"]`)
        ?.scrollIntoView({ block: 'nearest', behavior: 'smooth' })
    }, 200)
  })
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

/** 冻结 / 放弃：切完立即展开对应分组，让用户看见「它去哪了」 */
async function onStatus(payload: { id: number; status: TodoStatus }): Promise<void> {
  try {
    await setTaskStatus(payload.id, payload.status)
    await refresh()
    if (payload.status === 'frozen') showFrozen.value = true
    if (payload.status === 'dropped') showDropped.value = true
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : t('todo.err.status'))
  }
}

/** 从冻结 / 放弃恢复为待办 */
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

/** 看板列头「+」：把该列优先级预填到录入条并聚焦，省去列底输入框 */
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
// 进行中：计时状态放在全局 store（左侧卡片、看板、行内徽章共用同一份）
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

// ---------------------------------------------------------------------------
// 搜索（后端带条件查询，前端保留匹配节点及其祖先链）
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
      matchedIds.value = new Set(hits.map((t) => t.id))
    } catch (err) {
      ElMessage.error(err instanceof Error ? err.message : t('todo.err.search'))
    }
  }, 250)
})

// ---------------------------------------------------------------------------
// 入场错峰：切换分区 / 排序 / 标签后，让列表「刷」一次错峰淡入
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

watch([bucket, sortBy, tagFilter], () => kickStagger())
watch(sortBy, () => void refresh())

// ---------------------------------------------------------------------------
// 拖拽改序 / 改父：在完整树上重排后一次性提交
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

  // orderNo 越大越靠前；整棵树重编号，同层兄弟顺序即用户看到的新顺序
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
// 事件驱动刷新 + 到点提醒 + 快捷键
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

/** 焦点是否在交互控件上：文案输入、按钮、链接等。这些元素要保留自己的回车/键盘行为 */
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

/** 鼠标悬停追踪：找到最近的任务行，记下它的 id；不在任务行上则清空 */
function onTaskHover(e: MouseEvent): void {
  const el = (e.target as HTMLElement | null)?.closest?.('[data-todo-id]') as HTMLElement | null
  const raw = el?.dataset.todoId
  hoveredTodoId.value = raw ? Number(raw) : null
}

/**
 * 键盘快捷键：
 *   - 「/」聚焦搜索、「n」聚焦新增；
 *   - Enter：悬停任务行 → 给该任务加子任务；悬停页面其它处 → 聚焦顶部录入框。
 */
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
    <!-- 状态条 -->
    <header
      class="flex shrink-0 flex-wrap items-center justify-between gap-x-4 gap-y-2 border-b border-c-border-soft bg-c-surface px-6 py-2.5"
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
        <!-- 视图切换：列表 / 看板，选择记在本地 -->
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

    <el-alert v-if="error" type="error" :closable="false" :title="error" class="m-4 mb-0" />

    <div class="flex min-h-0 flex-1 flex-col overflow-hidden px-6 py-4">
      <div class="mx-auto flex min-h-0 w-full max-w-[920px] flex-1 flex-col gap-3">
        <!-- 快速录入 -->
        <TodoComposer ref="composerEl" :busy="loading" @submit="onAdd" />

        <!-- 提醒条 -->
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
              @click="bucket = reminder?.overdue ? 'overdue' : 'today'"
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

        <!-- 任务面板 -->
        <div class="wb-panel flex min-h-0 flex-1 flex-col overflow-hidden">
          <!-- 工具条：分区 / 排序只在列表视图；搜索两种视图共用 -->
          <div class="flex shrink-0 flex-wrap items-center gap-2 border-b border-c-border-soft px-3 py-2">
            <TodoFilterTabs
              v-if="viewMode === 'list'"
              :model-value="bucket"
              :tabs="tabDefs"
              @update:model-value="(v) => (bucket = v as TodoBucket)"
            />
            <span v-else class="font-display text-[12px] font-medium text-c-secondary">
              {{ t('todo.board.toolbarHint') }}
            </span>

            <div class="ml-auto flex items-center gap-2">
              <button
                v-if="viewMode === 'board'"
                type="button"
                class="board-done-toggle"
                :class="showDone ? 'is-on' : ''"
                @click="showDone = !showDone"
              >
                {{ showDone ? t('todo.board.hideDone') : t('todo.board.showDone') }}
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

              <div v-if="viewMode === 'list'" class="relative">
                <select v-model="sortBy" class="todo-select" :title="t('todo.sort.title')">
                  <option v-for="opt in sortOptions" :key="opt.value" :value="opt.value">
                    {{ opt.label }}
                  </option>
                </select>
                <span class="todo-select__arrow">▾</span>
              </div>
            </div>
          </div>

          <!-- 标签筛选：仅列表视图 -->
          <div
            v-if="viewMode === 'list' && allTags.length"
            class="flex shrink-0 flex-wrap items-center gap-1.5 border-b border-c-border-soft px-3 py-1.5"
          >
            <span class="text-[10px] uppercase tracking-[0.1em] text-c-placeholder">{{ t('todo.tags.label') }}</span>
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
            <button
              v-if="tagFilter"
              type="button"
              class="ml-0.5 text-[10.5px] text-brand-300 transition-colors hover:text-brand-200"
              @click="tagFilter = null"
            >
              {{ t('todo.tags.clear') }}
            </button>
          </div>

          <!-- ===== 列表视图 ===== -->
          <div
            v-if="viewMode === 'list'"
            ref="listEl"
            class="min-h-0 flex-1 overflow-y-auto px-2 py-2"
            :class="{ 'is-stagger': staggering }"
          >
            <div
              v-if="loading && tasks.length === 0"
              class="py-12 text-center text-[12px] text-c-placeholder"
            >
              {{ t('common.loading') }}
            </div>

            <div v-else-if="tasks.length === 0" class="todo-empty">
              <el-icon :size="26" class="text-c-placeholder"><List /></el-icon>
              <p class="text-[12.5px] text-c-muted">{{ t('todo.empty.title') }}</p>
              <p class="text-[11px] text-c-placeholder">
                {{ t('todo.empty.guide') }}
              </p>
            </div>

            <template v-else>
              <div
                v-if="activeTasks.length === 0"
                class="py-12 text-center text-[12px] text-c-placeholder"
              >
                {{ emptyHint }}
              </div>

              <TransitionGroup name="todo" tag="div" class="todo-list space-y-[2px]">
                <TodoNode
                  v-for="(node, i) in activeTasks"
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

              <!-- 已完成（默认折叠，完成一条会自动展开） -->
              <div v-if="doneTasks.length" class="mt-2 border-t border-dashed border-c-border pt-1.5">
                <button
                  type="button"
                  class="todo-done-toggle"
                  :class="doneFlash ? 'is-flash' : ''"
                  :title="t('todo.section.doneTip')"
                  @click="showDone = !showDone"
                >
                  <el-icon
                    :size="11"
                    class="transition-transform duration-200"
                    :class="showDone ? 'rotate-90' : ''"
                  >
                    <ArrowRight />
                  </el-icon>
                  {{ t('todo.section.done') }}
                  <!-- key 随计数变化重挂一次，完成一条时数字闪一下 -->
                  <span
                    :key="doneTasks.length"
                    class="done-count font-mono text-[10px] tabular-nums"
                  >
                    {{ doneTasks.length }}
                  </span>
                </button>

                <TransitionGroup
                  v-if="showDone"
                  name="todo"
                  tag="div"
                  class="todo-list mt-1 space-y-[2px] opacity-75"
                >
                  <TodoNode
                    v-for="(node, i) in doneTasks"
                    :key="node.id"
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

              <!-- 已冻结（挂起封存，不计入完成度） -->
              <div
                v-if="frozenTasks.length"
                class="mt-2 border-t border-dashed border-c-border pt-1.5"
              >
                <button
                  type="button"
                  class="todo-done-toggle"
                  :title="t('todo.section.frozenTip')"
                  @click="showFrozen = !showFrozen"
                >
                  <el-icon
                    :size="11"
                    class="transition-transform duration-200"
                    :class="showFrozen ? 'rotate-90' : ''"
                  >
                    <ArrowRight />
                  </el-icon>
                  {{ t('todo.section.frozen') }}
                  <span class="font-mono text-[10px] tabular-nums">{{ frozenTasks.length }}</span>
                </button>

                <TransitionGroup
                  v-if="showFrozen"
                  name="todo"
                  tag="div"
                  class="todo-list mt-1 space-y-[2px] opacity-75"
                >
                  <TodoNode
                    v-for="(node, i) in frozenTasks"
                    :key="node.id"
                    :node="node"
                    :index="i"
                    :depth="0"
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
                  />
                </TransitionGroup>
              </div>

              <!-- 已放弃（中途不做了，不计入完成度） -->
              <div
                v-if="droppedTasks.length"
                class="mt-2 border-t border-dashed border-c-border pt-1.5"
              >
                <button
                  type="button"
                  class="todo-done-toggle"
                  :title="t('todo.section.droppedTip')"
                  @click="showDropped = !showDropped"
                >
                  <el-icon
                    :size="11"
                    class="transition-transform duration-200"
                    :class="showDropped ? 'rotate-90' : ''"
                  >
                    <ArrowRight />
                  </el-icon>
                  {{ t('todo.section.dropped') }}
                  <span class="font-mono text-[10px] tabular-nums">{{ droppedTasks.length }}</span>
                </button>

                <TransitionGroup
                  v-if="showDropped"
                  name="todo"
                  tag="div"
                  class="todo-list mt-1 space-y-[2px] opacity-75"
                >
                  <TodoNode
                    v-for="(node, i) in droppedTasks"
                    :key="node.id"
                    :node="node"
                    :index="i"
                    :depth="0"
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
                  />
                </TransitionGroup>
              </div>

              <!-- 已失败（计时到点未完成，不计入完成度） -->
              <div
                v-if="failedTasks.length"
                class="mt-2 border-t border-dashed border-c-border pt-1.5"
              >
                <button
                  type="button"
                  class="todo-done-toggle"
                  :title="t('todo.section.failedTip')"
                  @click="showFailed = !showFailed"
                >
                  <el-icon
                    :size="11"
                    class="transition-transform duration-200"
                    :class="showFailed ? 'rotate-90' : ''"
                  >
                    <ArrowRight />
                  </el-icon>
                  {{ t('todo.section.failed') }}
                  <span class="font-mono text-[10px] tabular-nums text-rose-300/80">
                    {{ failedTasks.length }}
                  </span>
                </button>

                <TransitionGroup
                  v-if="showFailed"
                  name="todo"
                  tag="div"
                  class="todo-list mt-1 space-y-[2px] opacity-75"
                >
                  <TodoNode
                    v-for="(node, i) in failedTasks"
                    :key="node.id"
                    :node="node"
                    :index="i"
                    :depth="0"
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
                  />
                </TransitionGroup>
              </div>

            </template>
          </div>

          <!-- ===== 看板视图 ===== -->
          <div
            v-else
            class="min-h-0 flex-1 overflow-hidden px-3 py-3"
          >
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
                <!-- 列头：优先级 + 计数 + 就地新增 -->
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

                <!-- 卡片列：复用紧凑任务行 -->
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

                  <!-- 已完成的根任务（显示已完成时） -->
                  <TransitionGroup
                    v-if="showDone && boardDoneByPriority.get(col.meta.value)?.length"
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

          <!-- 底部提示 -->
          <div
            class="flex shrink-0 items-center justify-between gap-2 border-t border-c-border-soft px-3 py-1.5 text-[10.5px] text-c-placeholder"
          >
            <span class="truncate">
              {{
                viewMode === 'board'
                  ? t('todo.footer.board')
                  : draggableEnabled
                    ? t('todo.footer.listDraggable')
                    : t('todo.footer.listLocked')
              }}
            </span>
            <span class="shrink-0 font-mono">{{ t('todo.footer.counts', { roots: pruned.length, total: status.total }) }}</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
/* 离场行是绝对定位的，容器需要建立定位上下文 */
.todo-list {
  position: relative;
}

.todo-header-btn {
  display: flex;
  height: 24px;
  width: 24px;
  align-items: center;
  justify-content: center;
  border-radius: 6px;
  border: 1px solid var(--c-border-soft);
  color: var(--c-placeholder);
  transition:
    background-color 140ms ease,
    color 140ms ease,
    border-color 140ms ease;
}
.todo-header-btn:hover {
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

.todo-search {
  display: flex;
  align-items: center;
  gap: 5px;
  width: 172px;
  border-radius: 6px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-fill-faint);
  padding: 2px 6px;
  transition:
    border-color 150ms ease,
    background-color 150ms ease;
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
  transition:
    background-color 140ms ease,
    border-color 140ms ease;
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
  margin: 28px 6px;
  padding: 34px 12px;
  border-radius: 10px;
  border: 1px dashed var(--c-border);
  text-align: center;
}

.todo-done-toggle {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 6px;
  border-radius: 6px;
  padding: 3px 10px;
  font-size: 10.5px;
  color: var(--c-placeholder);
  transition:
    color 140ms ease,
    background-color 140ms ease;
}
.todo-done-toggle:hover {
  background: var(--c-fill-faint);
  color: var(--c-secondary);
}
.todo-done-toggle.is-flash {
  animation: todo-done-flash 900ms cubic-bezier(0.16, 1, 0.3, 1) both;
}
@keyframes todo-done-flash {
  0% {
    background: rgb(var(--ac-emerald-400) / 0.18);
    color: rgb(var(--ac-emerald-300));
  }
  100% {
    background: transparent;
  }
}

/* 已完成计数：数量变化时闪一下，配合上方的分组展开动画说明「它去哪了」 */
.done-count {
  border-radius: 3px;
  padding: 0 3px;
  margin-right: -3px;
  animation: todo-count-flash 420ms cubic-bezier(0.16, 1, 0.3, 1) both;
}
@keyframes todo-count-flash {
  from {
    background: var(--c-fill);
    color: var(--c-strong);
  }
  to {
    background: transparent;
  }
}

/* 入场错峰：只在主动切换筛选后短暂生效，行数再多也只错峰前 20 行 */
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
  transition:
    background-color 150ms ease,
    color 150ms ease;
}
.todo-view-switch button:hover {
  color: var(--c-secondary);
}
.todo-view-switch button.is-on {
  background: var(--c-surface-2);
  color: var(--c-strong);
  box-shadow: 0 1px 2px rgb(0 0 0 / 0.12);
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
  transition:
    background-color 140ms ease,
    color 140ms ease,
    border-color 140ms ease;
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
  transition:
    background-color 140ms ease,
    color 140ms ease,
    border-color 140ms ease;
}
.board-done-toggle:hover {
  color: var(--c-secondary);
}
.board-done-toggle.is-on {
  border-color: rgb(var(--ac-brand-400) / 0.4);
  background: rgb(var(--ac-brand-400) / 0.1);
  color: rgb(var(--ac-brand-200));
}

/* 卡片：拖拽中的卡片缩一点并淡下去 */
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

/* 看板卡片进出场 */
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

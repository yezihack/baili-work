<script setup lang="ts">
/**
 * TODO · 新增页。
 *
 * 快速录入框支持自然语言日期（「明天下午3点交周报」→ 自动带上截止时刻）；
 * 列表可按「今天 / 即将 / 逾期 / 无日期」分区、搜索、排序，手动排序模式下
 * 还能拖拽改序与改父节点。统计在独立的「统计」页。
 *
 * 写操作由 Go 侧广播 todo:updated，本页与统计页据此刷新，不再 15 秒轮询。
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { ElButton, ElIcon, ElInput, ElMessage, ElMessageBox } from 'element-plus'
import { Plus, Refresh, List, ArrowRight, Search } from '@element-plus/icons-vue'
import TodoNode from '@/components/todo/TodoNode.vue'
import EChart from '@/components/workbench/EChart.vue'
import type { EChartsCoreOption } from 'echarts/core'
import {
  addTask,
  buildTree,
  deleteTask,
  flattenReorderItems,
  loadTasks,
  reorderTasks,
  searchTasks,
  setTaskDue,
  setTaskNote,
  setTaskTitle,
  subscribeTodoEvents,
  toggleTask,
} from '@/api/todo'
import { parseQuickAdd } from '@/utils/todo-nlp'
import { useChartColors } from '@/utils/chartColors'
import type {
  TodoBucket,
  TodoDragHint,
  TodoReminder,
  TodoSort,
  TodoTask,
  TodoTaskNode,
} from '@/types/todo'

const tasks = ref<TodoTaskNode[]>([])
const colors = useChartColors()
const newTitle = ref('')
const loading = ref(false)
const error = ref('')
const showDone = ref(false)

const keyword = ref('')
const bucket = ref<TodoBucket>('all')
const sortBy = ref<TodoSort>('manual')
const matchedIds = ref<Set<number> | null>(null)
const reminder = ref<TodoReminder | null>(null)

const draggingId = ref<number | null>(null)
const dropHint = ref<TodoDragHint | null>(null)

const buckets: Array<{ key: TodoBucket; label: string }> = [
  { key: 'all', label: '全部' },
  { key: 'today', label: '今天' },
  { key: 'soon', label: '即将' },
  { key: 'overdue', label: '逾期' },
  { key: 'none', label: '无日期' },
]

const quickParsed = computed(() => parseQuickAdd(newTitle.value))
const draggableEnabled = computed(() => sortBy.value === 'manual' && matchedIds.value === null)

function pruneDone(node: TodoTaskNode): TodoTaskNode {
  return { ...node, children: node.children.filter((c) => !c.done).map(pruneDone) }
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

const pruned = computed(() => tasks.value.filter((n) => !n.done).map(pruneDone))
const activeTasks = computed(() => {
  let list = pruned.value
  if (matchedIds.value) list = filterTree(list, matchedIds.value)
  if (bucket.value !== 'all') list = list.filter((n) => bucketOf(n) === bucket.value)
  return list
})
const doneTasks = computed(() => tasks.value.filter((n) => n.done))
const bucketCounts = computed(() => {
  const counts: Record<TodoBucket, number> = { all: 0, today: 0, soon: 0, overdue: 0, none: 0 }
  counts.all = pruned.value.length
  pruned.value.forEach((n) => counts[bucketOf(n)]++)
  return counts
})

// ---------------------------------------------------------------------------
// 顶部状态概览：未完成 / 今日待办（含逾期）/ 已完成 + 完成率环形图。
// 直接基于已加载的 tasks（事件驱动刷新），不额外请求后端。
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

const status = computed(() => {
  const all = flatTasks.value
  const total = all.length
  const done = all.filter((t) => t.done).length
  const unfinished = total - done
  const today = all.filter((t) => !t.done && dueTodayOrOverdue(t)).length
  const rate = total ? Math.round((done / total) * 100) : 0
  return { total, done, unfinished, today, rate }
})

const progressOption = computed<EChartsCoreOption | null>(() => {
  const s = status.value
  return {
    backgroundColor: 'transparent',
    series: [
      {
        type: 'pie',
        radius: ['68%', '92%'],
        center: ['50%', '50%'],
        silent: true,
        label: { show: false },
        labelLine: { show: false },
        data: [
          { value: s.done, itemStyle: { color: colors.value.emerald } },
          {
            value: Math.max(0, s.total - s.done),
            itemStyle: { color: 'rgba(255,255,255,0.08)' },
          },
        ],
      },
    ],
  }
})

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

async function addRoot(): Promise<void> {
  const parsed = parseQuickAdd(newTitle.value)
  if (!parsed.title) return
  try {
    await addTask(parsed.title, 0, parsed.dueAt)
    newTitle.value = ''
    await refresh()
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : '新增失败')
  }
}

async function onAddSub(payload: { parentId: number; title: string }): Promise<void> {
  try {
    await addTask(payload.title, payload.parentId)
    await refresh()
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : '新增子任务失败')
  }
}

async function onToggle(id: number): Promise<void> {
  try {
    await toggleTask(id)
    await refresh()
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : '操作失败')
  }
}

async function onRemove(id: number): Promise<void> {
  try {
    await ElMessageBox.confirm('确定删除该任务及其全部子任务吗？此操作不可撤销。', '删除任务', {
      type: 'warning',
      confirmButtonText: '删除',
      cancelButtonText: '取消',
      confirmButtonClass: 'el-button--danger',
    })
  } catch {
    return
  }
  try {
    await deleteTask(id)
    await refresh()
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : '删除失败')
  }
}

async function onNote(payload: { id: number; note: string }): Promise<void> {
  try {
    await setTaskNote(payload.id, payload.note)
    await refresh()
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : '保存备注失败')
  }
}

async function onTitle(payload: { id: number; title: string }): Promise<void> {
  try {
    await setTaskTitle(payload.id, payload.title)
    await refresh()
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : '重命名失败')
  }
}

async function onDue(payload: { id: number; dueAt: number }): Promise<void> {
  try {
    await setTaskDue(payload.id, payload.dueAt)
    await refresh()
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : '设置截止日期失败')
  }
}

// ---------------------------------------------------------------------------
// 搜索（后端带条件查询，前端保留匹配节点及其祖先链，保证树不断层）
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
      ElMessage.error(err instanceof Error ? err.message : '搜索失败')
    }
  }, 250)
})

watch(sortBy, () => void refresh())

// ---------------------------------------------------------------------------
// 拖拽改序 / 改父：在完整树上重排后一次性提交
// ---------------------------------------------------------------------------
function cloneNode(n: TodoTaskNode): TodoTaskNode {
  return { ...n, children: n.children.map(cloneNode) }
}

function findNode(nodes: TodoTaskNode[], id: number): TodoTaskNode | null {
  for (const n of nodes) {
    if (n.id === id) return n
    const found = findNode(n.children, id)
    if (found) return found
  }
  return null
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
    ElMessage.warning('不能把任务拖进它自己的子任务里')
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
    ElMessage.error(err instanceof Error ? err.message : '调整顺序失败')
  }
}

// ---------------------------------------------------------------------------
// 事件驱动刷新 + 到点提醒
// ---------------------------------------------------------------------------
function onRemind(payload: TodoReminder): void {
  reminder.value = payload
  ElMessage({
    message: `${payload.overdue ? '已逾期' : '即将到期'}：${payload.title}`,
    type: 'warning',
    duration: 8000,
  })
}

let unsubscribe: (() => void) | undefined
function onVisible(): void {
  if (document.visibilityState !== 'hidden') void refresh()
}

onMounted(() => {
  void refresh()
  unsubscribe = subscribeTodoEvents({
    onUpdated: () => void refresh(),
    onRemind,
  })
  document.addEventListener('visibilitychange', onVisible)
})
onBeforeUnmount(() => {
  unsubscribe?.()
  document.removeEventListener('visibilitychange', onVisible)
  if (searchTimer) window.clearTimeout(searchTimer)
})
</script>

<template>
  <div class="flex h-full min-h-0 flex-col">
    <header class="shrink-0 border-b border-c-border-soft bg-c-surface px-6 py-3.5">
      <div class="flex items-center justify-between gap-3">
        <div>
          <p class="wb-eyebrow">TODO</p>
          <h1 class="mt-0.5 font-display text-lg font-semibold text-c-strong">新增</h1>
          <p class="mt-0.5 text-[11px] text-c-placeholder">
            自然语言快速录入 · 按日期分区 · 手动排序可拖拽 · 到点提醒
          </p>
        </div>
        <el-button size="small" :loading="loading" @click="refresh">
          <el-icon class="mr-1"><Refresh /></el-icon>
          刷新
        </el-button>
      </div>
    </header>

    <el-alert v-if="error" type="error" :closable="false" :title="error" class="m-4 mb-0" />

    <div
      v-if="reminder"
      class="mx-6 mt-3 flex shrink-0 items-center justify-between gap-3 rounded-lg border border-brand-400/30 bg-brand-400/10 px-4 py-2 text-[12px] text-brand-100"
    >
      <span>
        <strong class="font-medium">待办提醒：</strong>
        {{ reminder.overdue ? '已逾期' : '即将到期' }} · {{ reminder.title }}
      </span>
      <div class="flex items-center gap-2">
        <button
          type="button"
          class="rounded px-2 py-0.5 text-[11px] hover:bg-c-fill"
          @click="bucket = reminder?.overdue ? 'overdue' : 'today'"
        >
          查看
        </button>
        <button
          type="button"
          class="rounded px-2 py-0.5 text-[11px] hover:bg-c-fill"
          @click="reminder = null"
        >
          关闭
        </button>
      </div>
    </div>

    <div class="flex min-h-0 flex-1 flex-col overflow-hidden px-6 py-4">
      <div class="mx-auto flex min-h-0 w-full max-w-[880px] flex-1 flex-col gap-4">
        <!-- 状态概览：未完成 / 今日待办 / 已完成 + 完成率环形图 -->
        <div class="wb-panel flex shrink-0 items-center gap-4 px-5 py-4">
          <div class="grid flex-1 grid-cols-3 gap-3">
            <div class="flex flex-col items-center justify-center rounded-lg bg-c-fill-faint py-3">
              <div class="font-mono text-2xl font-semibold leading-none text-rose-300">{{ status.unfinished }}</div>
              <div class="mt-1.5 text-[11px] text-c-muted">未完成</div>
            </div>
            <div class="flex flex-col items-center justify-center rounded-lg bg-c-fill-faint py-3">
              <div class="font-mono text-2xl font-semibold leading-none text-amber-300">{{ status.today }}</div>
              <div class="mt-1.5 text-[11px] text-c-muted">今日待办 · 含逾期</div>
            </div>
            <div class="flex flex-col items-center justify-center rounded-lg bg-c-fill-faint py-3">
              <div class="font-mono text-2xl font-semibold leading-none text-emerald-300">{{ status.done }}</div>
              <div class="mt-1.5 text-[11px] text-c-muted">已完成</div>
            </div>
          </div>
          <div class="relative h-[88px] w-[88px] shrink-0">
            <EChart v-if="progressOption" :option="progressOption" class="h-full w-full" />
            <div class="pointer-events-none absolute inset-0 flex flex-col items-center justify-center">
              <div class="font-mono text-lg font-bold leading-none text-c-strong">{{ status.rate }}%</div>
              <div class="mt-0.5 text-[10px] text-c-placeholder">完成率</div>
            </div>
          </div>
        </div>

        <!-- 快速录入 -->
        <div class="wb-panel relative shrink-0 overflow-hidden px-5 py-5">
          <div
            class="pointer-events-none absolute -right-16 -top-20 h-48 w-48 rounded-full bg-brand-500/20 blur-3xl"
          />
          <p class="wb-label mb-2">新增任务</p>
          <div class="flex items-center gap-2.5">
            <el-input
              v-model="newTitle"
              size="large"
              placeholder="如：明天下午3点交周报 #工作，回车即可添加…"
              class="todo-add-input flex-1"
              @keyup.enter="addRoot"
            >
              <template #prefix>
                <el-icon class="text-c-placeholder"><Plus /></el-icon>
              </template>
            </el-input>
            <el-button type="primary" size="large" :disabled="!quickParsed.title" @click="addRoot">
              添加
            </el-button>
          </div>
          <p class="mt-2 text-[11px] text-c-placeholder">
            <span v-if="quickParsed.hint" class="text-brand-300/90">
              识别到截止：{{ quickParsed.hint }} · 保存为「{{ quickParsed.title }}」
            </span>
            <span v-else>
              支持「明天 / 下周三 / 11月20日 / 下午3点」等日期时间；标签与优先级暂原样保留
            </span>
          </p>
        </div>

        <!-- 任务列表 -->
        <div class="wb-panel flex min-h-0 flex-1 flex-col">
          <div class="flex shrink-0 flex-wrap items-center justify-between gap-2 border-b border-c-border-soft px-4 py-2.5">
            <h2 class="wb-section-title">任务列表</h2>
            <span class="text-[11px] text-c-placeholder">{{ tasks.length }} 个根任务</span>
          </div>

          <!-- 工具条 -->
          <div class="flex shrink-0 flex-wrap items-center gap-2 border-b border-c-border-soft px-4 py-2.5">
            <el-input
              v-model="keyword"
              size="small"
              clearable
              placeholder="搜索标题 / 备注"
              class="w-[190px]"
            >
              <template #prefix>
                <el-icon class="text-c-placeholder"><Search /></el-icon>
              </template>
            </el-input>
            <div class="flex flex-wrap items-center gap-1">
              <button
                v-for="b in buckets"
                :key="b.key"
                type="button"
                class="rounded-md px-2 py-1 text-[11px] transition-colors"
                :class="
                  bucket === b.key
                    ? 'bg-brand-400/15 text-brand-200'
                    : 'text-c-placeholder hover:bg-c-fill-faint hover:text-c-secondary'
                "
                @click="bucket = b.key"
              >
                {{ b.label }} <span class="opacity-70">{{ bucketCounts[b.key] }}</span>
              </button>
            </div>
            <el-select v-model="sortBy" size="small" class="w-[122px]">
              <el-option label="手动排序" value="manual" />
              <el-option label="按截止日期" value="due" />
              <el-option label="按创建时间" value="created" />
              <el-option label="按标题" value="title" />
            </el-select>
          </div>

          <div class="min-h-0 flex-1 overflow-y-auto px-2.5 py-2">
            <div v-if="loading && tasks.length === 0" class="py-10 text-center text-sm text-c-placeholder">
              加载中…
            </div>
            <div v-else-if="tasks.length === 0" class="flex flex-col items-center gap-2 py-14 text-center">
              <el-icon :size="30" class="text-c-placeholder"><List /></el-icon>
              <p class="text-sm text-c-muted">还没有任务，先在上方添加一条吧</p>
            </div>
            <div v-else class="space-y-0.5">
              <div v-if="activeTasks.length === 0" class="py-10 text-center text-sm text-c-placeholder">
                🎉 当前筛选下没有待办
              </div>
              <TodoNode
                v-for="node in activeTasks"
                :key="node.id"
                :node="node"
                :depth="0"
                :draggable-enabled="draggableEnabled"
                :dragging-id="draggingId"
                :drop-hint="dropHint"
                @toggle="onToggle"
                @add="onAddSub"
                @remove="onRemove"
                @note="onNote"
                @title="onTitle"
                @due="onDue"
                @drag-start="(id) => (draggingId = id)"
                @drag-hint="(h) => (dropHint = h)"
                @drag-drop="onDragDrop"
                @drag-end="draggingId = null; dropHint = null"
              />
            </div>

            <!-- 已完成（默认折叠） -->
            <div v-if="doneTasks.length" class="mt-1.5 border-t border-c-border-soft pt-1.5">
              <button
                type="button"
                class="flex w-full items-center gap-1.5 rounded-lg px-2.5 py-1.5 text-[11px] text-c-placeholder transition-colors hover:text-c-secondary"
                @click="showDone = !showDone"
              >
                <el-icon
                  :size="12"
                  class="transition-transform duration-200"
                  :class="showDone ? 'rotate-90' : ''"
                >
                  <ArrowRight />
                </el-icon>
                已完成（{{ doneTasks.length }}）
              </button>
              <div v-if="showDone" class="space-y-0.5 opacity-70">
                <TodoNode
                  v-for="node in doneTasks"
                  :key="node.id"
                  :node="node"
                  :depth="0"
                  :draggable-enabled="false"
                  :dragging-id="null"
                  :drop-hint="null"
                  @toggle="onToggle"
                  @add="onAddSub"
                  @remove="onRemove"
                  @note="onNote"
                  @title="onTitle"
                  @due="onDue"
                />
              </div>
            </div>
          </div>
          <div class="shrink-0 border-t border-c-border-soft px-4 py-1.5 text-[10.5px] text-c-placeholder">
            {{
              draggableEnabled
                ? '拖动任务到目标的上 / 中 / 下三段：插到前面 / 成为子任务 / 插到后面'
                : '切换到「手动排序」并清空搜索后可拖拽改序'
            }}
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.todo-add-input :deep(.el-input__wrapper) {
  background: rgba(255, 255, 255, 0.04);
  box-shadow: inset 0 0 0 1px rgba(255, 255, 255, 0.08);
  transition: box-shadow 0.2s ease;
}
.todo-add-input :deep(.el-input__wrapper.is-focus) {
  box-shadow:
    inset 0 0 0 1px rgba(245, 165, 36, 0.6),
    0 0 0 3px rgba(245, 165, 36, 0.12);
}
</style>

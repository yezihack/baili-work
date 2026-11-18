<script setup lang="ts">
/**
 * TODO · 任务列表（优先级看板）。
 *
 * 同一批任务（与「新增」页同源，共用 todos 表），但换一种看法：
 * 不用表格，按优先级拆成三列便签卡片——元婴期（紫）/ 结丹期（金）/ 练气期（青），
 * 一眼看出哪一档在堆积。卡片支持勾选完成、删除、点三色点或直接跨列拖拽改优先级，
 * 每列底部还能就地新增该优先级的任务。
 *
 * 写操作由 Go 侧广播 todo:updated，本页据此刷新；浏览器预览走本地 mock。
 */
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { ElIcon, ElInput, ElMessage, ElMessageBox } from 'element-plus'
import {
  ArrowDown,
  Close,
  Refresh,
  Tickets,
  Timer,
  VideoPause,
  VideoPlay,
} from '@element-plus/icons-vue'
import TodoBoardSubtasks from '@/components/todo/TodoBoardSubtasks.vue'
import TodoFocusBar from '@/components/todo/TodoFocusBar.vue'
import {
  addTaskWithPriority,
  buildTree,
  deleteTask,
  loadTasks,
  setTaskPriority,
  subscribeTodoEvents,
  toggleTask,
} from '@/api/todo'
import { useTodoFocusStore } from '@/stores/todo-focus'
import { dueCountdown, formatDueAt, relativeTime } from '@/utils/time'
import { useNowTick } from '@/utils/now-tick'
import { focusRemainText, focusSpanText, type TodoFocusProgress } from '@/utils/todo-focus'
import { TODO_PRIORITIES, priorityMeta } from '@/utils/todo-priority'
import type { TodoPriority, TodoReminder, TodoTask, TodoTaskNode } from '@/types/todo'

interface ColumnCard {
  node: TodoTaskNode
  /** 子孙总数 */
  total: number
  /** 已完成的子孙数 */
  done: number
  /** 截止倒计时徽章（无截止或已完成时为 null） */
  badge: { text: string; cls: string; tip: string } | null
  /** 进行中进度（没在计时为 null），用于卡片上的进度条与「进行中」标记 */
  focus: TodoFocusProgress | null
}

const tasks = ref<TodoTask[]>([])
const loading = ref(false)
const error = ref('')
const showDone = ref(false)
const reminder = ref<TodoReminder | null>(null)

/** 进行中计时状态在全局 store 里：左侧卡片、行内徽章、本页卡片共用一份进度 */
const focusStore = useTodoFocusStore()

/** 每列底部的新增输入框内容，键为优先级值 */
const drafts = reactive<Record<number, string>>({ 3: '', 2: '', 1: '' })

const draggingId = ref<number | null>(null)
const dragOverPriority = ref<TodoPriority | null>(null)

/**
 * 手动折起来的卡片：只记「折叠」而不记「展开」，缺省即展开。
 * 这样刷新 / 新增卡片时不用额外判断，有子任务的卡片天然是摊开的。
 */
const foldedCards = ref<Set<number>>(new Set())

function isFolded(id: number): boolean {
  return foldedCards.value.has(id)
}

function toggleFold(id: number): void {
  const next = new Set(foldedCards.value)
  if (next.has(id)) next.delete(id)
  else next.add(id)
  foldedCards.value = next
}

/** 看板只承载「在办 + 完成」，封存（冻结 / 放弃）任务留在新增页的折叠区处理 */
const boardTasks = computed(() =>
  tasks.value.filter((t) => t.status === 'todo' || t.status === 'done'),
)

const roots = computed(() => buildTree(boardTasks.value, 'manual'))

function childProgress(node: TodoTaskNode): { total: number; done: number } {
  let total = 0
  let done = 0
  const walk = (n: TodoTaskNode): void => {
    n.children.forEach((c) => {
      // 封存的子任务连同其子树一起跳过，不计入「子任务 x/y」
      if (c.status !== 'todo' && c.status !== 'done') return
      total++
      if (c.status === 'done') done++
      walk(c)
    })
  }
  walk(node)
  return { total, done }
}

const columns = computed(() =>
  TODO_PRIORITIES.map((meta) => {
    const cards: ColumnCard[] = []
    for (const root of roots.value) {
      if (priorityMeta(root.priority).value !== meta.value) continue
      if (root.done && !showDone.value) continue
  cards.push({
    node: root,
    ...childProgress(root),
    badge: dueBadge(root.dueAt, root.done),
    // 进行中进度走全局 store 的 1 秒时钟（截止倒计时仍用 30 秒时钟，够用且不抖）
    focus: root.done ? null : (focusStore.sessionOf(root.id)?.progress ?? null),
  })
    }
    // 未完成在前；有截止日期的按时间升序（近的在前）；其余按创建时间倒序
    cards.sort((a, b) => {
      if (a.node.done !== b.node.done) return a.node.done ? 1 : -1
      const ad = a.node.dueAt || Number.MAX_SAFE_INTEGER
      const bd = b.node.dueAt || Number.MAX_SAFE_INTEGER
      if (ad !== bd) return ad - bd
      return b.node.createdAt - a.node.createdAt
    })
    return {
      meta,
      cards,
      unfinished: cards.filter((c) => !c.node.done).length,
    }
  }),
)

const summary = computed(() => {
  const unfinished = boardTasks.value.filter((t) => t.status === 'todo').length
  return { total: boardTasks.value.length, unfinished }
})

// ---------------------------------------------------------------------------
// 截止倒计时：未到期「还剩 X」、已过期「已逾期 X」，随共享时钟自动走字
// ---------------------------------------------------------------------------
const now = useNowTick()

const TONE_CLASS: Record<string, string> = {
  overdue: 'bg-rose-300/[0.14] text-rose-300',
  urgent: 'bg-amber-300/[0.20] text-amber-300',
  soon: 'bg-amber-300/[0.10] text-amber-300',
  later: 'bg-c-fill text-c-muted',
}

function dueBadge(ts: number, done: boolean): { text: string; cls: string; tip: string } | null {
  if (!ts || done) return null
  const cd = dueCountdown(ts, now.value)
  if (!cd) return null
  return { text: cd.text, cls: TONE_CLASS[cd.tone], tip: `截止 ${formatDueAt(ts)}` }
}

// ---------------------------------------------------------------------------
// 写操作
// ---------------------------------------------------------------------------
async function refresh(): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    tasks.value = await loadTasks()
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
  } finally {
    loading.value = false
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

async function onChangePriority(id: number, priority: TodoPriority): Promise<void> {
  const current = tasks.value.find((t) => t.id === id)?.priority
  if (current === priority) return
  try {
    await setTaskPriority(id, priority)
    await refresh()
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : '调整优先级失败')
  }
}

async function onAdd(priority: TodoPriority): Promise<void> {
  const title = (drafts[priority] ?? '').trim()
  if (!title) return
  try {
    await addTaskWithPriority(title, priority)
    drafts[priority] = ''
    await refresh()
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : '新增失败')
  }
}

// ---------------------------------------------------------------------------
// 进行中：计时状态放在全局 store，卡片上的进度条与左侧卡片同源
// ---------------------------------------------------------------------------
async function onStartFocus(id: number): Promise<void> {
  try {
    const span = await focusStore.start(id)
    ElMessage({
      message: `已开始计时 · 计划 ${focusSpanText(span)}`,
      type: 'success',
      duration: 2400,
    })
    await refresh()
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : '开始计时失败')
  }
}

async function onStopFocus(id: number): Promise<void> {
  try {
    await focusStore.stop(id)
    await refresh()
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : '暂停计时失败')
  }
}

// ---------------------------------------------------------------------------
// 跨列拖拽：直接把卡片拖到另一列即改优先级
// ---------------------------------------------------------------------------
function onDragStart(id: number, e: DragEvent): void {
  draggingId.value = id
  if (e.dataTransfer) {
    e.dataTransfer.effectAllowed = 'move'
    e.dataTransfer.setData('text/plain', String(id))
  }
}

async function onDrop(priority: TodoPriority): Promise<void> {
  const id = draggingId.value
  draggingId.value = null
  dragOverPriority.value = null
  if (id === null) return
  await onChangePriority(id, priority)
}

function onDragEnd(): void {
  draggingId.value = null
  dragOverPriority.value = null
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
  unsubscribe = subscribeTodoEvents({ onUpdated: () => void refresh(), onRemind })
  document.addEventListener('visibilitychange', onVisible)
})
onBeforeUnmount(() => {
  unsubscribe?.()
  document.removeEventListener('visibilitychange', onVisible)
})
</script>

<template>
  <div class="flex h-full min-h-0 flex-col">
    <header class="shrink-0 border-b border-c-border-soft bg-c-surface px-6 py-3.5">
      <div class="flex items-center justify-between gap-3">
        <div>
          <p class="wb-eyebrow">TODO</p>
          <h1 class="mt-0.5 font-display text-lg font-semibold text-c-strong">任务列表</h1>
          <p class="mt-0.5 text-[11px] text-c-placeholder">
            按优先级分列的任务看板 · 点三色点或拖动卡片切换优先级 · 每列底部就地新增
          </p>
        </div>
        <div class="flex items-center gap-2">
          <div class="hidden items-center gap-3 text-[11px] text-c-placeholder sm:flex">
            <span>未完成 <strong class="font-mono text-c-secondary">{{ summary.unfinished }}</strong></span>
            <span class="text-c-divider">|</span>
            <span>共 <strong class="font-mono text-c-secondary">{{ summary.total }}</strong></span>
          </div>
          <button
            type="button"
            class="rounded-md border px-2.5 py-1 text-[11px] transition-colors"
            :class="
              showDone
                ? 'border-brand-400/40 bg-brand-400/10 text-brand-200'
                : 'border-c-border text-c-muted hover:bg-c-fill-faint hover:text-c-secondary'
            "
            @click="showDone = !showDone"
          >
            {{ showDone ? '隐藏已完成' : '显示已完成' }}
          </button>
          <button
            type="button"
            class="rounded-md border border-c-border px-2 py-1 text-c-muted transition-colors hover:bg-c-fill-faint hover:text-c-secondary disabled:opacity-50"
            :disabled="loading"
            @click="refresh"
          >
            <el-icon :size="13" :class="loading ? 'animate-spin' : ''"><Refresh /></el-icon>
          </button>
        </div>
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
      <button type="button" class="rounded px-2 py-0.5 text-[11px] hover:bg-c-fill" @click="reminder = null">
        关闭
      </button>
    </div>

    <div class="min-h-0 flex-1 overflow-hidden px-6 py-4">
      <div class="grid h-full min-h-0 grid-cols-1 gap-4 lg:grid-cols-3">
        <section
          v-for="col in columns"
          :key="col.meta.value"
          class="board-col wb-panel flex min-h-0 flex-col overflow-hidden"
          :class="dragOverPriority === col.meta.value ? 'is-drop' : ''"
          @dragover.prevent="dragOverPriority = col.meta.value"
          @dragleave="dragOverPriority = null"
          @drop.prevent="onDrop(col.meta.value)"
        >
          <!-- 列头 -->
          <header
            class="flex shrink-0 items-center gap-2 border-b border-c-border-soft px-3.5 py-2.5"
            :class="col.meta.header"
          >
            <span class="h-2 w-2 shrink-0 rounded-full" :class="col.meta.dot" />
            <h2 class="font-display text-[13px] font-semibold text-c-strong">{{ col.meta.label }}</h2>
            <span class="rounded bg-c-fill-faint px-1.5 py-0.5 text-[10px] font-medium" :class="col.meta.text">
              {{ col.meta.rank }}
            </span>
            <!-- key 随计数变化：数量一变就重挂一次，触发一次短闪，提示「这一档变了」 -->
            <span
              :key="col.unfinished"
              class="col-count ml-auto font-mono text-[11px] text-c-muted"
            >
              {{ col.unfinished }}
              <span v-if="col.cards.length !== col.unfinished" class="opacity-60">/ {{ col.cards.length }}</span>
            </span>
          </header>

          <!-- 卡片列 -->
          <div class="min-h-0 flex-1 overflow-y-auto px-2.5 py-2.5">
            <TransitionGroup name="bc" tag="div" class="board-list space-y-2">
              <article
                v-for="card in col.cards"
                :key="card.node.id"
                class="board-card group relative cursor-grab overflow-hidden rounded-lg border px-3 py-2.5 pl-3.5 active:cursor-grabbing"
                :class="[
                  col.meta.card,
                  col.meta.cardHover,
                  card.node.done ? 'opacity-55' : '',
                  draggingId === card.node.id ? 'is-dragging' : '',
                ]"
                draggable="true"
                @dragstart="onDragStart(card.node.id, $event)"
                @dragend="onDragEnd"
              >
                <span class="absolute inset-y-0 left-0 w-[3px]" :class="col.meta.bar" />

                <div class="flex items-start gap-2">
                  <button
                    type="button"
                    class="mt-[3px] flex h-4 w-4 shrink-0 items-center justify-center rounded-full border transition-colors"
                    :class="
                      card.node.done
                        ? 'border-emerald-300/60 bg-emerald-300/20 text-emerald-300'
                        : 'border-c-border-strong text-transparent hover:border-emerald-300/60 hover:text-emerald-300/70'
                    "
                    :title="card.node.done ? '标记为未完成' : '标记完成'"
                    @click="onToggle(card.node.id)"
                  >
                    <!-- 对勾用 stroke 描出来（与新增页同一个语言），不是整块换图标 -->
                    <svg viewBox="0 0 16 16" class="h-[10px] w-[10px]" fill="none" aria-hidden="true">
                      <path
                        d="M3.6 8.4 6.4 11.2 12.4 4.8"
                        stroke="currentColor"
                        stroke-width="2"
                        stroke-linecap="round"
                        stroke-linejoin="round"
                        class="board-check"
                        :class="card.node.done ? 'is-on' : ''"
                      />
                    </svg>
                  </button>

                  <p
                    class="min-w-0 flex-1 break-words text-[12.5px] leading-snug"
                    :class="card.node.done ? 'text-c-placeholder line-through' : 'text-c-text'"
                    :title="card.node.note || card.node.title"
                  >
                    {{ card.node.title }}
                  </p>

                  <!-- 计时开关：进行中的卡片常显暂停键，其余悬停才浮出 -->
                  <button
                    v-if="card.focus"
                    type="button"
                    class="board-icon shrink-0 text-brand-300"
                    title="暂停计时"
                    @click="onStopFocus(card.node.id)"
                  >
                    <el-icon :size="12"><VideoPause /></el-icon>
                  </button>
                  <button
                    v-else-if="!card.node.done"
                    type="button"
                    class="board-icon board-icon--hover shrink-0"
                    title="开始计时（进入进行中）"
                    @click="onStartFocus(card.node.id)"
                  >
                    <el-icon :size="12"><VideoPlay /></el-icon>
                  </button>

                  <button
                    type="button"
                    class="board-icon board-icon--hover shrink-0 hover:text-rose-300"
                    title="删除任务"
                    @click="onRemove(card.node.id)"
                  >
                    <el-icon :size="11"><Close /></el-icon>
                  </button>
                </div>

                <div class="mt-2 flex flex-wrap items-center gap-1.5 pl-6">
                  <!-- 进行中标记：呼吸点 + 剩余时间，与左侧卡片同一套语言 -->
                  <span
                    v-if="card.focus"
                    class="board-focus"
                    :class="
                      card.focus.expired
                        ? 'is-expired'
                        : card.focus.urgent
                          ? 'is-urgent'
                          : ''
                    "
                    :title="`进行中 · 计划剩余 ${focusRemainText(card.focus.remainSec)}`"
                  >
                    <span class="board-focus__dot" aria-hidden="true" />
                    进行中
                    <span class="font-mono tabular-nums opacity-80">
                      {{ card.focus.expired ? '已到点' : focusRemainText(card.focus.remainSec) }}
                    </span>
                  </span>
                  <span
                    v-if="card.badge"
                    class="inline-flex items-center gap-1 rounded px-1.5 py-0.5 text-[10px] font-medium"
                    :class="card.badge.cls"
                    :title="card.badge.tip"
                  >
                    <el-icon :size="9"><Timer /></el-icon>
                    {{ card.badge.text }}
                  </span>
                  <!-- 子任务计数＝折叠开关：默认展开，点一下收起，箭头朝下/朝右表示当前状态 -->
                  <button
                    v-if="card.total"
                    type="button"
                    class="sub-count"
                    :class="
                      card.done === card.total
                        ? 'bg-emerald-300/[0.12] text-emerald-300'
                        : 'bg-c-fill text-c-muted'
                    "
                    :title="isFolded(card.node.id) ? '展开子任务' : '折叠子任务'"
                    @click.stop="toggleFold(card.node.id)"
                  >
                    子任务 {{ card.done }}/{{ card.total }}
                    <el-icon
                      :size="8"
                      class="sub-count__chev"
                      :class="isFolded(card.node.id) ? '' : 'is-open'"
                    >
                      <ArrowDown />
                    </el-icon>
                  </button>
                  <span class="text-[10px] text-c-placeholder">{{ relativeTime(card.node.createdAt) }}</span>

                  <!-- 三色点：就地切优先级 -->
                  <div class="ml-auto flex items-center gap-1">
                    <button
                      v-for="p in TODO_PRIORITIES"
                      :key="p.value"
                      type="button"
                      class="h-2.5 w-2.5 rounded-full transition-transform hover:scale-125"
                      :class="[p.dot, p.value === col.meta.value ? 'scale-125 opacity-100' : 'opacity-30']"
                      :title="`设为${p.label}`"
                      @click="onChangePriority(card.node.id, p.value)"
                    />
                  </div>
                </div>

                <!-- 进行中：卡片底部一条推进条（扫光 / 告急 / 到点三种状态见 TodoFocusBar） -->
                <div v-if="card.focus" class="mt-2 pl-6">
                  <TodoFocusBar
                    :percent="card.focus.percent"
                    size="sm"
                    :expired="card.focus.expired"
                    :urgent="card.focus.urgent"
                  />
                </div>

                <!-- 子任务：递归展开所有层级，可勾选、可计时；计数徽章收起 -->
                <div
                  v-if="card.total && !isFolded(card.node.id)"
                  class="sub-wrap mt-1.5 border-t border-c-border-soft pt-1 pl-3"
                >
                  <TodoBoardSubtasks
                    :nodes="card.node.children"
                    @toggle="onToggle"
                    @start="onStartFocus"
                    @stop="onStopFocus"
                  />
                </div>
              </article>
            </TransitionGroup>

            <div v-if="col.cards.length === 0" class="board-empty">
              <el-icon :size="18" class="text-c-placeholder"><Tickets /></el-icon>
              <p class="text-[11px] text-c-placeholder">这一优先级还没有任务</p>
            </div>
          </div>

          <!-- 列内新增 -->
          <div class="shrink-0 border-t border-c-border-soft p-2">
            <el-input
              v-model="drafts[col.meta.value]"
              size="small"
              :placeholder="`添加${col.meta.label}任务…`"
              @keyup.enter="onAdd(col.meta.value)"
            />
          </div>
        </section>
      </div>
    </div>
  </div>
</template>

<style scoped>
/* el-input 在小尺寸列底里更贴合卡片底色 */
:deep(.el-input__wrapper) {
  background: var(--c-fill-faint);
  box-shadow: inset 0 0 0 1px var(--c-border-soft);
}

/* ---------------------------------------------------------------------------
 * 看板微交互：统一 160–180ms / cubic-bezier(.16,1,.3,1)，只动 transform 与
 * opacity；拖拽中的落点用 inset 阴影提示，不产生布局位移。
 * ------------------------------------------------------------------------- */

/* 列：拖拽悬停时整列泛一层极淡品牌色 + 内描边 */
.board-col {
  transition:
    background-color 180ms cubic-bezier(0.16, 1, 0.3, 1),
    box-shadow 180ms cubic-bezier(0.16, 1, 0.3, 1);
}
.board-col.is-drop {
  background-color: rgb(var(--ac-brand-400) / 0.045);
  box-shadow: inset 0 0 0 1px rgb(var(--ac-brand-400) / 0.32);
}
.board-col.is-drop .board-empty {
  border-color: rgb(var(--ac-brand-400) / 0.4);
}

/* 卡片：悬停轻抬 1px；被拖起时缩一点并淡下去，明确「它正在被搬走」 */
.board-card {
  transition:
    transform 160ms cubic-bezier(0.16, 1, 0.3, 1),
    opacity 160ms cubic-bezier(0.16, 1, 0.3, 1),
    border-color 160ms cubic-bezier(0.16, 1, 0.3, 1),
    background-color 160ms cubic-bezier(0.16, 1, 0.3, 1);
}
.board-card:hover {
  transform: translateY(-1px);
}
.board-card.is-dragging {
  opacity: 0.45;
  transform: scale(0.985);
}

/* 卡片上的小图标按钮：默认隐身，悬停卡片时浮出（进行中的暂停键一直可见） */
.board-icon {
  display: flex;
  height: 18px;
  width: 18px;
  align-items: center;
  justify-content: center;
  border-radius: 4px;
  color: var(--c-placeholder);
  transition:
    background-color 140ms ease,
    color 140ms ease,
    opacity 140ms ease;
}
.board-icon--hover {
  opacity: 0;
}
.board-card:hover .board-icon--hover,
.board-card:focus-within .board-icon--hover {
  opacity: 1;
}
.board-icon:hover {
  background: var(--c-fill);
  color: var(--c-strong);
}

/* 「进行中」标记：呼吸点 + 剩余时间，与左侧卡片、任务行同一套语言 */
.board-focus {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  border-radius: 4px;
  border: 1px solid rgb(var(--ac-brand-400) / 0.35);
  background: rgb(var(--ac-brand-400) / 0.12);
  padding: 0 5px;
  font-size: 10px;
  line-height: 15px;
  color: rgb(var(--ac-brand-300));
}
.board-focus.is-urgent {
  border-color: rgb(var(--ac-amber-400) / 0.4);
  background: rgb(var(--ac-amber-400) / 0.16);
  color: rgb(var(--ac-amber-300));
}
.board-focus.is-expired {
  border-color: rgb(var(--ac-rose-400) / 0.45);
  background: rgb(var(--ac-rose-400) / 0.16);
  color: rgb(var(--ac-rose-300));
}
.board-focus__dot {
  position: relative;
  height: 5px;
  width: 5px;
  border-radius: 999px;
  background: currentColor;
}
.board-focus__dot::after {
  content: '';
  position: absolute;
  inset: -2.5px;
  border-radius: 999px;
  border: 1px solid currentColor;
  opacity: 0.55;
  animation: board-focus-wave 1.7s cubic-bezier(0.16, 1, 0.3, 1) infinite;
}
@keyframes board-focus-wave {
  0% {
    opacity: 0.7;
    transform: scale(0.55);
  }
  75%,
  100% {
    opacity: 0;
    transform: scale(1.9);
  }
}

/* 进行中的卡片整体泛一层极淡品牌色，扫一眼就知道「这张在计时」 */
.board-card:has(.board-focus) {
  box-shadow: inset 0 0 0 1px rgb(var(--ac-brand-400) / 0.18);
}

/* 对勾描边（与新增页同一个语言） */
.board-check {
  stroke-dasharray: 14;
  stroke-dashoffset: 14;
  transition: stroke-dashoffset 220ms cubic-bezier(0.16, 1, 0.3, 1);
}
.board-check.is-on {
  stroke-dashoffset: 0;
}

/* 子任务计数＝折叠开关：整块可点，箭头指示当前是展开还是收起 */
.sub-count {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  border-radius: 4px;
  padding: 0 5px;
  font-size: 10px;
  line-height: 16px;
  transition: filter 140ms ease;
}
.sub-count:hover {
  filter: brightness(1.22);
}
.sub-count__chev {
  transform: rotate(-90deg);
  transition: transform 160ms cubic-bezier(0.16, 1, 0.3, 1);
}
.sub-count__chev.is-open {
  transform: rotate(0deg);
}

/* 子任务展开时淡入：卡片高度会被撑开，靠这层短动画把跳变糊过去 */
.sub-wrap {
  animation: sub-wrap-in 180ms cubic-bezier(0.16, 1, 0.3, 1) both;
}
@keyframes sub-wrap-in {
  from {
    opacity: 0;
    transform: translateY(-2px);
  }
}

/* 列头计数变化时闪一下，提示「这一档动了」 */
.col-count {
  border-radius: 4px;
  padding: 0 3px;
  margin-right: -3px;
  animation: col-count-flash 420ms cubic-bezier(0.16, 1, 0.3, 1) both;
}
@keyframes col-count-flash {
  from {
    background: var(--c-fill);
    color: var(--c-strong);
  }
  to {
    background: transparent;
  }
}

/* 空列占位：与新增页的空态同一套虚线框语言，出现时淡入 */
.board-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  margin: 6px 2px;
  padding: 26px 10px;
  border-radius: 8px;
  border: 1px dashed var(--c-border);
  text-align: center;
  animation: board-empty-in 240ms cubic-bezier(0.16, 1, 0.3, 1) both;
  transition: border-color 180ms cubic-bezier(0.16, 1, 0.3, 1);
}
@keyframes board-empty-in {
  from {
    opacity: 0;
    transform: translateY(3px);
  }
}

/* 卡片进出场：离开的卡片脱离文档流（否则整列先塌一下再回流） */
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
  .board-empty,
  .col-count,
  .sub-wrap {
    animation: none;
  }
  .sub-count__chev {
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

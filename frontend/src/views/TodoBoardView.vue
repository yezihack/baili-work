<script setup lang="ts">
/**
 * TODO · 任务列表（境界看板）。
 *
 * 同一批任务（与「新增」页同源，共用 todos 表），但换一种看法：
 * 不用表格，按优先级拆成三列便签卡片——元婴期（紫）/ 结丹期（金）/ 练气期（青），
 * 一眼看出哪一档在堆积。卡片支持勾选完成、删除、点三色点或直接跨列拖拽改境界，
 * 每列底部还能就地新增该境界的任务。
 *
 * 写操作由 Go 侧广播 todo:updated，本页据此刷新；浏览器预览走本地 mock。
 */
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { ElIcon, ElInput, ElMessage, ElMessageBox } from 'element-plus'
import { Check, Close, Refresh, Tickets } from '@element-plus/icons-vue'
import {
  addTaskWithPriority,
  buildTree,
  deleteTask,
  loadTasks,
  setTaskPriority,
  subscribeTodoEvents,
  toggleTask,
} from '@/api/todo'
import { relativeTime } from '@/utils/time'
import { TODO_PRIORITIES, priorityMeta } from '@/utils/todo-priority'
import type { TodoPriority, TodoReminder, TodoTask, TodoTaskNode } from '@/types/todo'

interface ColumnCard {
  node: TodoTaskNode
  /** 子孙总数 */
  total: number
  /** 已完成的子孙数 */
  done: number
}

const tasks = ref<TodoTask[]>([])
const loading = ref(false)
const error = ref('')
const showDone = ref(false)
const reminder = ref<TodoReminder | null>(null)

/** 每列底部的新增输入框内容，键为境界值 */
const drafts = reactive<Record<number, string>>({ 3: '', 2: '', 1: '' })

const draggingId = ref<number | null>(null)
const dragOverPriority = ref<TodoPriority | null>(null)

const roots = computed(() => buildTree(tasks.value, 'manual'))

function childProgress(node: TodoTaskNode): { total: number; done: number } {
  let total = 0
  let done = 0
  const walk = (n: TodoTaskNode): void => {
    n.children.forEach((c) => {
      total++
      if (c.done) done++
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
      cards.push({ node: root, ...childProgress(root) })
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
  const unfinished = tasks.value.filter((t) => !t.done).length
  return { total: tasks.value.length, unfinished }
})

// ---------------------------------------------------------------------------
// 截止时间标签
// ---------------------------------------------------------------------------
function dueInfo(ts: number): { text: string; cls: string } | null {
  if (!ts) return null
  const d = new Date(ts * 1000)
  const now = new Date()
  const hm = `${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`
  if (ts * 1000 < now.getTime()) {
    const days = Math.floor((now.getTime() - ts * 1000) / 86400000)
    return { text: days >= 1 ? `逾期 ${days} 天` : `逾期 ${hm}`, cls: 'bg-rose-300/[0.12] text-rose-300' }
  }
  const tomorrow = new Date(now)
  tomorrow.setDate(now.getDate() + 1)
  if (d.toDateString() === now.toDateString()) {
    return { text: `今天 ${hm}`, cls: 'bg-amber-300/[0.14] text-amber-300' }
  }
  if (d.toDateString() === tomorrow.toDateString()) {
    return { text: `明天 ${hm}`, cls: 'bg-amber-300/[0.10] text-amber-300' }
  }
  return { text: `${d.getMonth() + 1}月${d.getDate()}日 ${hm}`, cls: 'bg-c-fill text-c-muted' }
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
    ElMessage.error(err instanceof Error ? err.message : '调整境界失败')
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
// 跨列拖拽：直接把卡片拖到另一列即改境界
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
            按境界分列的任务看板 · 点三色点或拖动卡片切换境界 · 每列底部就地新增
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
          class="wb-panel flex min-h-0 flex-col overflow-hidden transition-shadow"
          :class="dragOverPriority === col.meta.value ? 'ring-1 ring-inset ring-brand-400/50' : ''"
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
            <span class="ml-auto font-mono text-[11px] text-c-muted">
              {{ col.unfinished }}
              <span v-if="col.cards.length !== col.unfinished" class="opacity-60">/ {{ col.cards.length }}</span>
            </span>
          </header>

          <!-- 卡片列 -->
          <div class="min-h-0 flex-1 space-y-2 overflow-y-auto px-2.5 py-2.5">
            <article
              v-for="card in col.cards"
              :key="card.node.id"
              class="group relative cursor-grab overflow-hidden rounded-lg border px-3 py-2.5 pl-3.5 transition-colors active:cursor-grabbing"
              :class="[
                col.meta.card,
                col.meta.cardHover,
                card.node.done ? 'opacity-55' : '',
                draggingId === card.node.id ? 'opacity-40' : '',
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
                  <el-icon :size="10"><Check /></el-icon>
                </button>

                <p
                  class="min-w-0 flex-1 break-words text-[12.5px] leading-snug"
                  :class="card.node.done ? 'text-c-placeholder line-through' : 'text-c-text'"
                  :title="card.node.note || card.node.title"
                >
                  {{ card.node.title }}
                </p>

                <button
                  type="button"
                  class="shrink-0 rounded p-0.5 text-c-placeholder opacity-0 transition-opacity hover:bg-c-fill hover:text-rose-300 group-hover:opacity-100"
                  title="删除任务"
                  @click="onRemove(card.node.id)"
                >
                  <el-icon :size="11"><Close /></el-icon>
                </button>
              </div>

              <div class="mt-2 flex flex-wrap items-center gap-1.5 pl-6">
                <span
                  v-if="card.node.dueAt"
                  class="rounded px-1.5 py-0.5 text-[10px] font-medium"
                  :class="dueInfo(card.node.dueAt)?.cls"
                >
                  {{ dueInfo(card.node.dueAt)?.text }}
                </span>
                <span
                  v-if="card.total"
                  class="rounded px-1.5 py-0.5 text-[10px]"
                  :class="card.done === card.total ? 'bg-emerald-300/[0.12] text-emerald-300' : 'bg-c-fill text-c-muted'"
                >
                  子任务 {{ card.done }}/{{ card.total }}
                </span>
                <span class="text-[10px] text-c-placeholder">{{ relativeTime(card.node.createdAt) }}</span>

                <!-- 三色点：就地切境界 -->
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
            </article>

            <div
              v-if="col.cards.length === 0"
              class="flex flex-col items-center gap-1.5 py-10 text-center"
            >
              <el-icon :size="20" class="text-c-placeholder"><Tickets /></el-icon>
              <p class="text-[11px] text-c-placeholder">这一境界还没有任务</p>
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
</style>

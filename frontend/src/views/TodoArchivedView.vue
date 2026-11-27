<script setup lang="ts">
/**
 * TODO · 封存页：独立集中查看已冻结 / 已放弃 / 已失败的任务。
 *
 * 口径与任务页底部的封存折叠区一致：只列根任务（同状态的子孙随根一起恢复），
 * 不计入完成度；三种状态各自成组，默认展开，便于直接查看与恢复。
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { ElIcon, ElMessage, ElMessageBox } from 'element-plus'
import { ArrowRight, Refresh, Search } from '@element-plus/icons-vue'
import TodoNode from '@/components/todo/TodoNode.vue'
import {
  buildTree,
  deleteTask,
  loadTasks,
  restoreTask,
  setTaskDue,
  setTaskNote,
  setTaskTitle,
  subscribeTodoEvents,
} from '@/api/todo'
import { hasTag } from '@/utils/todo-tags'
import type { TodoStatus, TodoTaskNode } from '@/types/todo'

type ClosedStatus = Extract<TodoStatus, 'frozen' | 'dropped' | 'failed'>

const groups: Array<{ status: ClosedStatus; label: string; hint: string; dot: string }> = [
  { status: 'frozen', label: '已冻结', hint: '挂起封存，可随时恢复', dot: 'bg-sky-300' },
  { status: 'dropped', label: '已放弃', hint: '中途不做了，可随时恢复', dot: 'bg-amber-300' },
  { status: 'failed', label: '已失败', hint: '计时到点未完成，可随时恢复', dot: 'bg-rose-300' },
]

const tasks = ref<TodoTaskNode[]>([])
const loading = ref(false)
const error = ref('')
const keyword = ref('')
const expanded = ref<Record<ClosedStatus, boolean>>({
  frozen: true,
  dropped: true,
  failed: true,
})

async function refresh(): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    tasks.value = buildTree(await loadTasks())
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
  } finally {
    loading.value = false
  }
}

/** 与任务页底部一致：每组只列根任务，搜索同时匹配标题与 #标签 */
const rootsByStatus = computed<Record<ClosedStatus, TodoTaskNode[]>>(() => {
  const q = keyword.value.trim().toLowerCase().replace(/^#/, '')
  const pick = (status: ClosedStatus): TodoTaskNode[] => {
    let list = tasks.value.filter((n) => n.status === status)
    if (q) list = list.filter((n) => n.title.toLowerCase().includes(q) || hasTag(n.title, q))
    return list
  }
  return { frozen: pick('frozen'), dropped: pick('dropped'), failed: pick('failed') }
})

const total = computed(() =>
  groups.reduce((sum, g) => sum + rootsByStatus.value[g.status].length, 0),
)

/** 恢复为待办：同状态的子任务由后端一并恢复，成功后从本页消失 */
async function onRestore(id: number): Promise<void> {
  try {
    await restoreTask(id)
    await refresh()
    ElMessage.success('已恢复为待办')
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : '恢复失败')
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

let unsubscribe: (() => void) | null = null
onMounted(async () => {
  await refresh()
  unsubscribe = subscribeTodoEvents({ onUpdated: () => void refresh() })
})
onBeforeUnmount(() => {
  unsubscribe?.()
  unsubscribe = null
})
</script>

<template>
  <div class="flex h-full min-h-0 flex-col">
    <header
      class="flex shrink-0 flex-wrap items-center justify-between gap-x-4 gap-y-2 border-b border-c-border-soft px-6 py-2.5"
    >
      <div class="min-w-0">
        <div class="flex items-baseline gap-2">
          <h1 class="font-display text-[15px] font-semibold tracking-tight text-c-strong">封存</h1>
          <span class="truncate text-[11px] text-c-placeholder">
            已冻结 / 已放弃 / 已失败的任务 · 共 {{ total }} 项，均不计入完成度
          </span>
        </div>
      </div>
      <div class="flex items-center gap-2">
        <label class="archived-search">
          <el-icon :size="12" class="shrink-0 text-c-placeholder"><Search /></el-icon>
          <input
            v-model="keyword"
            type="search"
            placeholder="搜索封存任务 / #标签"
            aria-label="搜索封存任务"
          />
        </label>
        <button type="button" class="archived-refresh" title="刷新封存任务" @click="refresh">
          <el-icon :size="13"><Refresh /></el-icon>
        </button>
      </div>
    </header>

    <div class="min-h-0 flex-1 overflow-y-auto px-6 py-4">
      <div class="mx-auto flex w-full max-w-[980px] flex-col gap-3">
        <p class="text-[11px] leading-relaxed text-c-placeholder">
          封存任务不在待办池与完成率中。需要继续时，点任务行上的恢复按钮；同状态的子任务会一并恢复。
        </p>

        <div v-if="error" class="archived-empty text-rose-300/90">加载失败：{{ error }}</div>
        <div v-else-if="loading && !tasks.length" class="archived-empty">正在加载封存任务…</div>
        <template v-else>
          <section v-for="g in groups" :key="g.status" class="wb-panel archived-panel">
            <button
              type="button"
              class="archived-toggle"
              :title="g.hint"
              @click="expanded[g.status] = !expanded[g.status]"
            >
              <el-icon
                :size="11"
                class="shrink-0 transition-transform duration-200"
                :class="expanded[g.status] ? 'rotate-90' : ''"
              >
                <ArrowRight />
              </el-icon>
              <span class="h-1.5 w-1.5 shrink-0 rounded-full" :class="g.dot" />
              <span class="text-c-secondary">{{ g.label }}</span>
              <span class="font-mono text-[10px] tabular-nums text-c-placeholder">
                {{ rootsByStatus[g.status].length }}
              </span>
              <span class="ml-auto truncate text-[10px] text-c-placeholder">{{ g.hint }}</span>
            </button>

            <TransitionGroup
              v-if="expanded[g.status] && rootsByStatus[g.status].length"
              name="todo"
              tag="div"
              class="archived-list"
            >
              <TodoNode
                v-for="(node, i) in rootsByStatus[g.status]"
                :key="node.id"
                :node="node"
                :index="i"
                :depth="0"
                :draggable-enabled="false"
                :dragging-id="null"
                :drop-hint="null"
                :highlight="null"
                @restore="onRestore"
                @remove="onRemove"
                @note="onNote"
                @title="onTitle"
                @due="onDue"
              />
            </TransitionGroup>
            <p v-else-if="expanded[g.status]" class="px-3 pb-3 pt-1 text-[11px] text-c-placeholder">
              暂无{{ g.label }}任务
            </p>
          </section>
        </template>
      </div>
    </div>
  </div>
</template>

<style scoped>
.archived-search {
  display: flex;
  align-items: center;
  gap: 5px;
  width: 190px;
  border-radius: 6px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-fill-faint);
  padding: 2px 7px;
  transition:
    border-color 150ms ease,
    background-color 150ms ease;
}
.archived-search:focus-within {
  border-color: rgb(var(--ac-brand-400) / 0.45);
  background: var(--c-surface-2);
}
.archived-search input {
  min-width: 0;
  flex: 1;
  background: transparent;
  font-size: 11px;
  color: var(--c-strong);
  outline: none;
}
.archived-search input::placeholder {
  color: var(--c-placeholder);
}

.archived-refresh {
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
    color 140ms ease;
}
.archived-refresh:hover {
  background: var(--c-fill-faint);
  color: var(--c-strong);
}

.archived-panel {
  border-radius: 12px;
  padding: 6px;
}

.archived-toggle {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 6px;
  border-radius: 6px;
  padding: 4px 8px;
  font-size: 11px;
  color: var(--c-placeholder);
  transition:
    color 140ms ease,
    background-color 140ms ease;
}
.archived-toggle:hover {
  background: var(--c-fill-faint);
  color: var(--c-secondary);
}

.archived-list {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 4px 4px 2px;
}

.archived-empty {
  margin: 24px 0;
  padding: 30px 12px;
  border-radius: 10px;
  border: 1px dashed var(--c-border);
  text-align: center;
  font-size: 11px;
  color: var(--c-placeholder);
}
</style>

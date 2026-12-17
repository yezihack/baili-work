<script setup lang="ts">
/**
 * 仪表盘「未完成任务」卡片。
 *
 * 与 GetDashboard 的 10 秒轮询解耦：进页取一次，之后只跟 todo:updated 刷新。
 * 只读展示全部 status=todo 的任务（含子任务），点击跳到任务页操作；
 * 排序为「重要优先 → 临期优先 → 最新在前」，无截止排在同档末尾。
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { ArrowRight } from '@element-plus/icons-vue'

import { logger } from '@/api/backend'
import { loadTasks, subscribeTodoEvents } from '@/api/todo'
import { useI18n } from '@/i18n'
import { useNavigationStore } from '@/stores/navigation'
import { useTabsStore } from '@/stores/tabs'
import type { TodoTask } from '@/types/todo'
import { pendingTodos } from '@/utils/dashboard-pending'
import { useNowTick } from '@/utils/now-tick'
import { dueCountdown, formatDueAt } from '@/utils/time'
import { priorityMeta } from '@/utils/todo-priority'

const navStore = useNavigationStore()
const tabsStore = useTabsStore()
const { t } = useI18n()

const tasks = ref<TodoTask[]>([])
const loading = ref(false)
const error = ref('')
const now = useNowTick()

let disposed = false
let inFlight = false
let offEvents: (() => void) | null = null

/** 筛选与排序口径放在纯函数里，组件只负责展示映射 */
const rows = computed(() =>
  pendingTodos(tasks.value).map((task) => ({
      id: task.id,
      title: task.title,
      parentId: task.parentId,
      priority: task.priority,
      startedAt: task.startedAt,
      dueText: formatDueAt(task.dueAt),
      countdown: dueCountdown(task.dueAt, now.value),
    })),
)

async function load(): Promise<void> {
  if (inFlight || disposed) return
  inFlight = true
  loading.value = true
  try {
    tasks.value = await loadTasks()
    error.value = ''
  } catch (err) {
    const message = err instanceof Error ? err.message : String(err)
    error.value = message
    logger.warn('加载仪表盘未完成任务失败', message)
  } finally {
    loading.value = false
    inFlight = false
  }
}

function openPage(): void {
  const node = navStore.findByViewKey('todo')
  if (!node) return
  tabsStore.openFromNode(node, navStore.parentOf(node.id)?.label)
}

onMounted(() => {
  offEvents = subscribeTodoEvents({ onUpdated: () => void load() })
  void load()
})

onBeforeUnmount(() => {
  disposed = true
  offEvents?.()
  offEvents = null
})
</script>

<template>
  <section class="dash-card rise" style="--i: 2">
    <header class="dash-head">
      <div class="flex min-w-0 items-center gap-2">
        <span class="dash-mark">{{ t('dashTodo.mark') }}</span>
        <span class="wb-eyebrow">{{ t('dashTodo.eyebrow') }}</span>
        <span class="dash-count">{{ rows.length }}</span>
      </div>
      <button type="button" class="dash-link" :title="t('dashTodo.openTip')" @click="openPage">
        <span>{{ t('dashTodo.openBtn') }}</span>
        <el-icon :size="12"><ArrowRight /></el-icon>
      </button>
    </header>

    <p v-if="error" class="dash-error">{{ error }}</p>

    <div v-if="loading && !tasks.length" class="dash-empty">{{ t('dashTodo.loading') }}</div>
    <div v-else-if="!rows.length" class="dash-empty">
      {{ error ? t('dashTodo.unavailable') : t('dashTodo.empty') }}
    </div>
    <ul v-else class="dash-list">
      <li v-for="row in rows" :key="row.id">
        <button type="button" class="dash-row" :title="t('dashTodo.rowTip')" @click="openPage">
          <span class="prio-dot" :class="priorityMeta(row.priority).dot" />
          <span class="row-title" :title="row.title">{{ row.title }}</span>
          <span v-if="row.parentId > 0" class="row-chip">{{ t('dashTodo.subtask') }}</span>
          <span v-if="row.startedAt > 0" class="row-chip">{{ t('dashTodo.focusing') }}</span>
          <span
            v-if="row.countdown"
            class="row-due"
            :class="`due-${row.countdown.tone}`"
            :title="row.dueText"
          >
            {{ row.countdown.text }}
          </span>
        </button>
      </li>
    </ul>
  </section>
</template>

<style scoped>
.dash-card {
  display: flex;
  height: 100%;
  min-width: 0;
  flex-direction: column;
  border: 1px solid var(--c-border);
  border-radius: 10px;
  background: var(--c-surface-2);
  box-shadow: var(--c-shadow-card);
  padding: 11px 14px 12px;
  animation: dash-rise 360ms cubic-bezier(0.16, 1, 0.3, 1) backwards;
  animation-delay: calc(var(--i, 0) * 40ms);
}

.dash-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.dash-mark {
  display: inline-flex;
  width: 20px;
  height: 20px;
  align-items: center;
  justify-content: center;
  border-radius: 6px;
  background: var(--c-fill);
  color: var(--c-strong);
  font-size: 11px;
  line-height: 1;
}

.dash-count {
  border-radius: 9999px;
  background: var(--c-fill);
  padding: 1px 6px;
  color: var(--c-secondary);
  font-family: ui-monospace, monospace;
  font-size: 10px;
  line-height: 1.4;
}

.dash-link {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  gap: 3px;
  border-radius: 6px;
  padding: 4px 6px;
  color: var(--c-muted);
  font-size: 11px;
  line-height: 1;
  transition: background-color 160ms ease, color 160ms ease;
}

.dash-link:hover {
  background: var(--c-fill-faint);
  color: var(--c-strong);
}

.dash-error {
  margin-top: 8px;
  color: var(--c-warning);
  font-size: 10.5px;
}

.dash-empty {
  display: flex;
  flex: 1;
  min-height: 88px;
  align-items: center;
  justify-content: center;
  color: var(--c-placeholder);
  font-size: 11px;
}

.dash-list {
  max-height: 204px;
  margin-top: 7px;
  overflow-y: auto;
  overscroll-behavior: contain;
  scrollbar-width: thin;
  scrollbar-color: var(--scrollbar-thumb) transparent;
}

.dash-row {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 7px;
  border-radius: 7px;
  padding: 6px 7px;
  text-align: left;
  transition: background-color 160ms ease;
}

.dash-row:hover {
  background: var(--c-fill-faint);
}

.prio-dot {
  width: 6px;
  height: 6px;
  flex-shrink: 0;
  border-radius: 9999px;
}

.row-title {
  min-width: 0;
  flex: 1;
  overflow: hidden;
  color: var(--c-secondary);
  font-size: 11.5px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.row-chip {
  flex-shrink: 0;
  border-radius: 4px;
  background: var(--c-fill);
  padding: 1px 5px;
  color: var(--c-placeholder);
  font-size: 9.5px;
  line-height: 1.4;
}

.row-due {
  flex-shrink: 0;
  font-family: ui-monospace, monospace;
  font-size: 10px;
}

.due-overdue {
  color: var(--c-danger);
}

.due-urgent {
  color: var(--c-warning);
}

.due-soon,
.due-later {
  color: var(--c-placeholder);
}

@keyframes dash-rise {
  from {
    opacity: 0;
    transform: translateY(7px);
  }

  to {
    opacity: 1;
    transform: none;
  }
}
</style>

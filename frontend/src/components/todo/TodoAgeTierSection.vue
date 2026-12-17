<script setup lang="ts">
/**
 * 单个时间分层区块（最近 3 天 / 3 天前 / 7 天前 / 1 个月前）。
 *
 * 用于右侧沉淀栏与窄屏/单栏分层流：
 *   - 顶部色点 + 时段标题 + 范围标记 + 逾期提示 + 计数；
 *   - 支持平滑折叠/展开（1 个月前默认折叠以消除视觉压迫感）；
 *   - 「1 个月前」层可选提供「一键冻结」入口，帮用户体面清理长期不动任务。
 */
import { computed } from 'vue'
import { ArrowRight, VideoPause } from '@element-plus/icons-vue'
import { ElIcon } from 'element-plus'
import TodoNode from '@/components/todo/TodoNode.vue'
import { useI18n } from '@/i18n'
import type {
  TodoAgeTierKey,
  TodoDragHint,
  TodoPriority,
  TodoStatus,
  TodoTaskNode,
} from '@/types/todo'

const props = withDefaults(
  defineProps<{
    tierKey: TodoAgeTierKey
    nodes: TodoTaskNode[]
    overdueCount?: number
    expanded: boolean
    collapsible?: boolean
    shelf?: boolean
    showBatchFreeze?: boolean
    draggableEnabled: boolean
    draggingId: number | null
    dropHint: TodoDragHint | null
    highlight?: number | null
  }>(),
  {
    overdueCount: 0,
    collapsible: true,
    shelf: false,
    showBatchFreeze: false,
    highlight: null,
  },
)

const emit = defineEmits<{
  (e: 'toggle-expand'): void
  (e: 'batch-freeze'): void
  (e: 'toggle', id: number): void
  (e: 'add', payload: { parentId: number; title: string }): void
  (e: 'remove', id: number): void
  (e: 'note', payload: { id: number; note: string }): void
  (e: 'title', payload: { id: number; title: string }): void
  (e: 'due', payload: { id: number; dueAt: number }): void
  (e: 'status', payload: { id: number; status: TodoStatus }): void
  (e: 'restore', id: number): void
  (e: 'start-focus', id: number): void
  (e: 'stop-focus', id: number): void
  (e: 'tag', tag: string): void
  (e: 'drag-start', id: number): void
  (e: 'drag-hint', payload: TodoDragHint): void
  (e: 'drag-drop', payload: TodoDragHint): void
  (e: 'drag-end'): void
  (e: 'priority', payload: { id: number; priority: TodoPriority }): void
}>()

const { t } = useI18n()

const meta = computed(() => {
  switch (props.tierKey) {
    case 'recent':
      return {
        label: t('todo.age.recent'),
        range: t('todo.age.recentRange'),
        hint: t('todo.age.recentHint'),
        dot: 'bg-emerald-400',
        badge: 'is-recent',
      }
    case 'd3':
      return {
        label: t('todo.age.d3'),
        range: t('todo.age.d3Range'),
        hint: t('todo.age.d3Hint'),
        dot: 'bg-sky-300',
        badge: 'is-d3',
      }
    case 'd7':
      return {
        label: t('todo.age.d7'),
        range: t('todo.age.d7Range'),
        hint: t('todo.age.d7Hint'),
        dot: 'bg-amber-400',
        badge: 'is-d7',
      }
    case 'm1':
      return {
        label: t('todo.age.m1'),
        range: t('todo.age.m1Range'),
        hint: t('todo.age.m1Hint'),
        dot: 'bg-rose-400',
        badge: 'is-m1',
      }
  }
})
</script>

<template>
  <section class="age-tier" :class="[`is-${tierKey}`, shelf ? 'is-shelf' : '']">
    <header class="age-tier__head">
      <button
        type="button"
        class="age-tier__toggle"
        :class="collapsible ? 'cursor-pointer' : 'cursor-default'"
        :aria-expanded="expanded"
        :title="meta.hint"
        @click="collapsible && emit('toggle-expand')"
      >
        <el-icon
          v-if="collapsible"
          :size="11"
          class="shrink-0 text-c-placeholder transition-transform duration-200"
          :class="expanded ? 'rotate-90' : ''"
        >
          <ArrowRight />
        </el-icon>
        <span class="h-1.5 w-1.5 shrink-0 rounded-full" :class="meta.dot" />
        <span class="age-tier__title">{{ meta.label }}</span>
        <span class="age-tier__range">{{ meta.range }}</span>
        <span
          v-if="overdueCount > 0"
          class="age-tier__overdue"
        >
          {{ t('todo.age.overdueBadge', { count: overdueCount }) }}
        </span>
      </button>

      <div class="flex shrink-0 items-center gap-1.5">
        <button
          v-if="showBatchFreeze && nodes.length > 0"
          type="button"
          class="age-tier__freeze"
          :title="t('todo.age.freezeTierTip')"
          @click.stop="emit('batch-freeze')"
        >
          <el-icon :size="11"><VideoPause /></el-icon>
          <span>{{ t('todo.age.freezeTierBtn') }}</span>
        </button>

        <span class="age-tier__count" :class="meta.badge">{{ nodes.length }}</span>
      </div>
    </header>

    <!-- 折叠态简短提示（特别是 1 个月前，温和说明可展开复盘而不制造压迫感） -->
    <p
      v-if="!expanded && tierKey === 'm1' && nodes.length > 0"
      class="age-tier__collapsed-hint"
      @click="emit('toggle-expand')"
    >
      {{ meta.hint }}
    </p>

    <TransitionGroup
      v-if="expanded"
      name="todo"
      tag="div"
      class="todo-list mt-1 space-y-[2px]"
    >
      <TodoNode
        v-for="(node, i) in nodes"
        :key="node.id"
        class="wb-cv-row"
        :node="node"
        :index="i"
        :depth="0"
        :shelf="shelf"
        :draggable-enabled="draggableEnabled"
        :dragging-id="draggingId"
        :drop-hint="dropHint"
        :highlight="highlight"
        @toggle="(id) => emit('toggle', id)"
        @add="(p) => emit('add', p)"
        @remove="(id) => emit('remove', id)"
        @note="(p) => emit('note', p)"
        @title="(p) => emit('title', p)"
        @due="(p) => emit('due', p)"
        @status="(p) => emit('status', p)"
        @restore="(id) => emit('restore', id)"
        @start-focus="(id) => emit('start-focus', id)"
        @stop-focus="(id) => emit('stop-focus', id)"
        @tag="(tag) => emit('tag', tag)"
        @drag-start="(id) => emit('drag-start', id)"
        @drag-hint="(h) => emit('drag-hint', h)"
        @drag-drop="(h) => emit('drag-drop', h)"
        @drag-end="() => emit('drag-end')"
        @priority="(p) => emit('priority', p)"
      />
    </TransitionGroup>
  </section>
</template>

<style scoped>
.age-tier {
  border-radius: 10px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface-2);
  padding: 6px 6px 8px;
}

.age-tier.is-shelf {
  background: var(--c-surface-2);
  border-color: var(--c-border-soft);
  padding: 6px 5px 7px;
}

.age-tier.is-m1 {
  background: var(--c-surface);
  border-style: dashed;
}

.age-tier__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 2px 4px;
}

.age-tier__toggle {
  display: flex;
  min-width: 0;
  flex: 1;
  align-items: center;
  gap: 6px;
  border-radius: 6px;
  padding: 2px 4px;
  text-align: left;
  transition: background-color 140ms ease;
}
.age-tier__toggle.cursor-pointer:hover {
  background: var(--c-fill-faint);
}

.age-tier__title {
  font-size: 12px;
  font-weight: 600;
  color: var(--c-strong);
  white-space: nowrap;
}

.age-tier__range {
  font-size: 10.5px;
  color: var(--c-placeholder);
  white-space: nowrap;
}

.age-tier__overdue {
  flex-shrink: 0;
  border-radius: 999px;
  background: rgb(var(--ac-rose-400) / 0.14);
  padding: 0 6px;
  font-family: var(--wb-mono, monospace);
  font-size: 10px;
  line-height: 16px;
  color: rgb(var(--ac-rose-300));
}

.age-tier__freeze {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  border-radius: 5px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface-2);
  padding: 1px 6px;
  font-size: 10.5px;
  color: var(--c-muted);
  transition: border-color 140ms ease, color 140ms ease, background-color 140ms ease;
}
.age-tier__freeze:hover {
  border-color: rgb(var(--ac-sky-300) / 0.45);
  background: rgb(var(--ac-sky-300) / 0.1);
  color: rgb(var(--ac-sky-300));
}

.age-tier__count {
  flex-shrink: 0;
  min-width: 20px;
  border-radius: 999px;
  padding: 0 6px;
  text-align: center;
  font-family: var(--wb-mono, monospace);
  font-size: 10.5px;
  line-height: 17px;
  font-variant-numeric: tabular-nums;
}
.age-tier__count.is-recent {
  background: rgb(var(--ac-emerald-400) / 0.14);
  color: rgb(var(--ac-emerald-300));
}
.age-tier__count.is-d3 {
  background: rgb(var(--ac-sky-300) / 0.14);
  color: rgb(var(--ac-sky-300));
}
.age-tier__count.is-d7 {
  background: rgb(var(--ac-amber-400) / 0.15);
  color: rgb(var(--ac-amber-300));
}
.age-tier__count.is-m1 {
  background: rgb(var(--ac-rose-400) / 0.13);
  color: rgb(var(--ac-rose-300));
}

.age-tier__collapsed-hint {
  margin: 2px 8px 2px 24px;
  cursor: pointer;
  font-size: 11px;
  color: var(--c-placeholder);
  transition: color 140ms ease;
}
.age-tier__collapsed-hint:hover {
  color: var(--c-secondary);
}
</style>

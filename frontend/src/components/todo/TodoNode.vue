<script setup lang="ts">
/**
 * 递归任务节点：自身引用自身渲染子任务，形成树。
 *
 * 每个节点展示：自定义勾选框、标题（双击可改名）、截止时刻（可编辑 / 清除）、
 * 逾期高亮、人性化创建时间、可折叠的备注预览；操作区有「编辑备注」
 * 「加子任务」（内联输入框）与「删除」。
 *
 * 手动排序模式下节点可拖拽：按落点在节点高度的上 / 中 / 下三段，
 * 分别表示「插到前面」「成为子任务」「插到后面」，事件统一上抛给 TodoView。
 */
import { computed, ref } from 'vue'
import { ElIcon } from 'element-plus'
import { Check, Plus, Delete, ArrowRight, EditPen, Memo, Calendar, Close } from '@element-plus/icons-vue'
import type { TodoDragHint, TodoDropPosition, TodoTaskNode } from '@/types/todo'
import { dueCountdown, formatDueAt, relativeTime } from '@/utils/time'
import { useNowTick } from '@/utils/now-tick'

const MAX_NOTE = 32 * 1024
const NOTE_PREVIEW_LIMIT = 240

const props = defineProps<{
  node: TodoTaskNode
  depth: number
  draggableEnabled: boolean
  draggingId: number | null
  dropHint: TodoDragHint | null
}>()

const emit = defineEmits<{
  (e: 'toggle', id: number): void
  (e: 'add', payload: { parentId: number; title: string }): void
  (e: 'remove', id: number): void
  (e: 'note', payload: { id: number; note: string }): void
  (e: 'title', payload: { id: number; title: string }): void
  (e: 'due', payload: { id: number; dueAt: number }): void
  (e: 'drag-start', id: number): void
  (e: 'drag-hint', payload: TodoDragHint): void
  (e: 'drag-drop', payload: TodoDragHint): void
  (e: 'drag-end'): void
}>()

const adding = ref(false)
const subTitle = ref('')
const editingNote = ref(false)
const noteDraft = ref('')
const noteExpanded = ref(false)

const editingTitle = ref(false)
const titleDraft = ref('')
const editingDue = ref(false)
const dueDraft = ref<Date | null>(null)

const noteCount = computed(() => Array.from(noteDraft.value).length)
const noteTooLong = computed(() => noteCount.value > MAX_NOTE)
const noteChars = computed(() => Array.from(props.node.note ?? ''))
const noteTruncated = computed(() => noteChars.value.length > NOTE_PREVIEW_LIMIT)
const notePreview = computed(() =>
  noteTruncated.value && !noteExpanded.value
    ? `${noteChars.value.slice(0, NOTE_PREVIEW_LIMIT).join('')}…`
    : (props.node.note ?? ''),
)

const overdue = computed(
  () => !props.node.done && props.node.dueAt > 0 && props.node.dueAt * 1000 < Date.now(),
)
const dueLabel = computed(() => formatDueAt(props.node.dueAt))

// 倒计时随共享时钟走字：还剩多久 / 已逾期多久
const now = useNowTick()
const countdown = computed(() => (props.node.done ? null : dueCountdown(props.node.dueAt, now.value)))
const countdownClass = computed(() => {
  switch (countdown.value?.tone) {
    case 'overdue':
      return 'bg-rose-500/15 text-rose-300'
    case 'urgent':
      return 'bg-amber-400/[0.20] text-amber-300'
    case 'soon':
      return 'bg-amber-400/[0.12] text-amber-300'
    default:
      return 'bg-c-fill-faint text-c-muted'
  }
})

const hintPosition = computed<TodoDropPosition | null>(() =>
  props.dropHint?.id === props.node.id ? props.dropHint.position : null,
)
const isDragging = computed(() => props.draggingId === props.node.id)

function onToggle(): void {
  emit('toggle', props.node.id)
}

function startAdd(): void {
  adding.value = true
  subTitle.value = ''
}

function submitSub(): void {
  const title = subTitle.value.trim()
  if (!title) {
    adding.value = false
    return
  }
  emit('add', { parentId: props.node.id, title })
  subTitle.value = ''
  adding.value = false
}

function cancelSub(): void {
  adding.value = false
  subTitle.value = ''
}

function startEditTitle(): void {
  titleDraft.value = props.node.title
  editingTitle.value = true
}

function submitTitle(): void {
  if (!editingTitle.value) return
  const title = titleDraft.value.trim()
  if (title && title !== props.node.title) {
    emit('title', { id: props.node.id, title })
  }
  editingTitle.value = false
}

function cancelTitle(): void {
  editingTitle.value = false
}

function startEditDue(): void {
  dueDraft.value = props.node.dueAt ? new Date(props.node.dueAt * 1000) : new Date()
  editingDue.value = true
}

function submitDue(): void {
  const d = dueDraft.value
  if (!d) return
  // 只选了日期没选具体时刻时，Element Plus 给的是 00:00，按约定改为 9:00
  if (d.getHours() === 0 && d.getMinutes() === 0) {
    d.setHours(9, 0, 0, 0)
  }
  emit('due', { id: props.node.id, dueAt: Math.floor(d.getTime() / 1000) })
  editingDue.value = false
}

function clearDue(): void {
  emit('due', { id: props.node.id, dueAt: 0 })
  editingDue.value = false
}

function startEditNote(): void {
  noteDraft.value = props.node.note ?? ''
  editingNote.value = true
  noteExpanded.value = false
}

function submitNote(): void {
  if (noteTooLong.value) return
  emit('note', { id: props.node.id, note: noteDraft.value })
  editingNote.value = false
}

function cancelNote(): void {
  editingNote.value = false
  noteDraft.value = ''
}

function onRemove(): void {
  emit('remove', props.node.id)
}

// ---------------------------------------------------------------------------
// 拖拽
// ---------------------------------------------------------------------------
let lastHintKey = ''

function calcPosition(e: DragEvent): TodoDropPosition {
  const rect = (e.currentTarget as HTMLElement).getBoundingClientRect()
  const ratio = (e.clientY - rect.top) / Math.max(rect.height, 1)
  if (ratio < 0.28) return 'before'
  if (ratio > 0.72) return 'after'
  return 'inside'
}

function onDragStart(e: DragEvent): void {
  if (!props.draggableEnabled) return
  if (e.dataTransfer) {
    e.dataTransfer.effectAllowed = 'move'
    e.dataTransfer.setData('text/plain', String(props.node.id))
  }
  lastHintKey = ''
  emit('drag-start', props.node.id)
}

function onDragOver(e: DragEvent): void {
  if (!props.draggableEnabled || props.draggingId === null || props.draggingId === props.node.id) return
  e.preventDefault()
  if (e.dataTransfer) e.dataTransfer.dropEffect = 'move'
  const position = calcPosition(e)
  const key = `${props.node.id}:${position}`
  if (key === lastHintKey) return
  lastHintKey = key
  emit('drag-hint', { id: props.node.id, position })
}

function onDrop(e: DragEvent): void {
  if (!props.draggableEnabled || props.draggingId === null) return
  e.preventDefault()
  emit('drag-drop', { id: props.node.id, position: calcPosition(e) })
  emit('drag-end')
}

function onDragEnd(): void {
  lastHintKey = ''
  emit('drag-end')
}
</script>

<template>
  <div class="todo-node">
    <div
      class="group relative flex items-start gap-2.5 rounded-lg px-2.5 py-2 transition-colors"
      :class="[
        node.done ? 'opacity-55' : '',
        isDragging ? 'opacity-35' : '',
        draggableEnabled && !node.done ? 'cursor-grab' : '',
        hintPosition === 'inside' ? 'bg-brand-400/15 ring-1 ring-inset ring-brand-400/50' : 'hover:bg-c-fill-faint',
      ]"
      :draggable="draggableEnabled && !node.done"
      @dragstart.stop="onDragStart"
      @dragover.stop="onDragOver"
      @drop.stop="onDrop"
      @dragend.stop="onDragEnd"
    >
      <span
        v-if="hintPosition === 'before'"
        class="pointer-events-none absolute -top-px left-2 right-2 h-0.5 rounded bg-brand-400"
      />
      <span
        v-if="hintPosition === 'after'"
        class="pointer-events-none absolute -bottom-px left-2 right-2 h-0.5 rounded bg-brand-400"
      />

      <!-- 勾选框 -->
      <button
        type="button"
        class="mt-0.5 flex h-[18px] w-[18px] shrink-0 items-center justify-center rounded-[6px] border transition-all duration-200"
        :class="
          node.done
            ? 'border-emerald-400/70 bg-emerald-400/90 text-shell-950 shadow-[0_0_10px_-2px_rgba(52,211,153,0.6)]'
            : 'border-c-border-strong text-transparent hover:border-brand-400/70 hover:bg-brand-400/10'
        "
        :aria-pressed="node.done"
        :title="node.done ? '标记为未完成' : '标记为完成'"
        @click="onToggle"
      >
        <el-icon v-if="node.done" :size="13"><Check /></el-icon>
      </button>

      <!-- 主体 -->
      <div class="min-w-0 flex-1">
        <div class="flex items-baseline gap-2">
          <el-input
            v-if="editingTitle"
            v-model="titleDraft"
            size="small"
            class="max-w-[420px]"
            maxlength="500"
            @keyup.enter="submitTitle"
            @keyup.esc="cancelTitle"
            @blur="submitTitle"
          />
          <span
            v-else
            class="break-words text-[13.5px] leading-snug"
            :class="node.done ? 'text-c-muted line-through decoration-c-muted' : 'text-c-strong'"
            title="双击可改名"
            @dblclick="startEditTitle"
          >
            {{ node.title }}
          </span>
          <span
            v-if="countdown"
            class="shrink-0 rounded-full px-1.5 py-px text-[10.5px]"
            :class="countdownClass"
            :title="`截止 ${dueLabel}`"
          >
            {{ countdown.text }}
          </span>
        </div>

        <div class="mt-0.5 flex flex-wrap items-center gap-x-2.5 gap-y-0.5 text-[11px] text-c-placeholder">
          <span>{{ relativeTime(node.createdAt) }}</span>
          <span v-if="node.done && node.doneAt" class="text-emerald-400/80">
            完成于 {{ relativeTime(node.doneAt) }}
          </span>
          <button
            type="button"
            class="inline-flex items-center gap-1 rounded px-1 py-px transition-colors hover:bg-c-fill-faint"
            :class="overdue ? 'text-rose-300' : node.dueAt ? 'text-brand-300/90' : ''"
            :title="node.dueAt ? `截止 ${dueLabel} · 点击修改` : '点击设置截止日期'"
            @click="startEditDue"
          >
            <el-icon :size="11"><Calendar /></el-icon>
            {{ node.dueAt ? dueLabel : '设截止' }}
          </button>
          <span
            v-if="node.children.length"
            class="rounded-full bg-c-fill-faint px-1.5 py-px text-[10.5px] text-c-muted"
          >
            {{ node.children.length }} 子项
          </span>
        </div>

        <!-- 截止日期编辑 -->
        <div v-if="editingDue" class="mt-2 flex flex-wrap items-center gap-2">
          <el-date-picker
            v-model="dueDraft"
            type="datetime"
            size="small"
            placeholder="选择截止日期时间"
            :clearable="false"
            format="MM-DD HH:mm"
          />
          <el-button size="small" type="primary" @click="submitDue">保存</el-button>
          <el-button v-if="node.dueAt" size="small" @click="clearDue">清除</el-button>
          <el-button size="small" text @click="editingDue = false">
            <el-icon :size="13"><Close /></el-icon>
          </el-button>
          <span class="text-[11px] text-c-placeholder">只选日期默认 9:00</span>
        </div>

        <!-- 内联加子任务 -->
        <div v-if="adding" class="mt-2 flex items-center gap-2">
          <el-icon class="shrink-0 text-c-placeholder" :size="14"><ArrowRight /></el-icon>
          <el-input
            v-model="subTitle"
            size="small"
            placeholder="子任务标题，回车添加"
            class="flex-1"
            @keyup.enter="submitSub"
            @blur="cancelSub"
          />
          <el-button size="small" type="primary" @click="submitSub">添加</el-button>
        </div>

        <!-- 备注预览（长文默认折叠） -->
        <div
          v-if="!editingNote && node.note"
          class="mt-1.5 flex items-start gap-1.5 rounded-md bg-c-fill-faint px-2 py-1.5 text-[12px] text-c-muted"
        >
          <el-icon class="mt-px shrink-0 text-brand-300/80" :size="13"><Memo /></el-icon>
          <div class="min-w-0 flex-1">
            <span class="whitespace-pre-wrap break-words leading-snug">{{ notePreview }}</span>
            <button
              v-if="noteTruncated"
              type="button"
              class="ml-1 shrink-0 text-[11px] text-brand-300 hover:text-brand-200"
              @click="noteExpanded = !noteExpanded"
            >
              {{ noteExpanded ? '收起' : '展开' }}
            </button>
          </div>
        </div>

        <!-- 内联编辑备注 -->
        <div v-if="editingNote" class="mt-2 space-y-1.5">
          <el-input
            v-model="noteDraft"
            type="textarea"
            :rows="3"
            resize="vertical"
            placeholder="写点备注…（最多 32K 字）"
          />
          <div class="flex items-center justify-between gap-2">
            <span class="text-[11px]" :class="noteTooLong ? 'text-rose-400' : 'text-c-placeholder'">
              {{ noteCount }} / {{ MAX_NOTE }} 字<span v-if="noteTooLong"> · 已超限</span>
            </span>
            <div class="flex items-center gap-2">
              <el-button size="small" @click="cancelNote">取消</el-button>
              <el-button size="small" type="primary" :disabled="noteTooLong" @click="submitNote">
                保存
              </el-button>
            </div>
          </div>
        </div>
      </div>

      <!-- 操作 -->
      <div
        class="flex shrink-0 items-center gap-1 self-center opacity-0 transition-opacity group-hover:opacity-100 focus-within:opacity-100"
      >
        <el-button
          text
          size="small"
          class="!px-1.5"
          :class="node.note ? '!text-brand-300' : ''"
          :title="node.note ? '编辑备注' : '添加备注'"
          @click="startEditNote"
        >
          <el-icon :size="15"><EditPen /></el-icon>
        </el-button>
        <el-button text size="small" class="!px-1.5" title="添加子任务" @click="startAdd">
          <el-icon :size="15"><Plus /></el-icon>
        </el-button>
        <el-button
          text
          size="small"
          class="!px-1.5 !text-rose-300/80 hover:!text-rose-300"
          title="删除任务及其子任务"
          @click="onRemove"
        >
          <el-icon :size="15"><Delete /></el-icon>
        </el-button>
      </div>
    </div>

    <!-- 子孙（递归） -->
    <div v-if="node.children.length" class="ml-[14px] border-l border-c-border-soft pl-1">
      <TodoNode
        v-for="child in node.children"
        :key="child.id"
        :node="child"
        :depth="depth + 1"
        :draggable-enabled="draggableEnabled"
        :dragging-id="draggingId"
        :drop-hint="dropHint"
        @toggle="(id) => emit('toggle', id)"
        @add="(p) => emit('add', p)"
        @remove="(id) => emit('remove', id)"
        @note="(p) => emit('note', p)"
        @title="(p) => emit('title', p)"
        @due="(p) => emit('due', p)"
        @drag-start="(id) => emit('drag-start', id)"
        @drag-hint="(p) => emit('drag-hint', p)"
        @drag-drop="(p) => emit('drag-drop', p)"
        @drag-end="() => emit('drag-end')"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
/**
 * 递归任务节点：自身引用自身渲染子任务，形成树。
 *
 * 展示：优先级色条 + 勾选框 + 标题 + 标签 chip + 截止倒计时 + 时间/子项元信息，
 * 悬停才浮出操作区（备注 / 加子任务 / 删除），保持列表静态时干净。
 *
 * 交互：
 *   - 勾选：对勾描边由短到长「画」出来，同时标题划线与位置一起过渡；
 *   - 拖拽：落点按节点高度上 / 中 / 下三段，分别表示插到前面 / 成为子任务 /
 *     插到后面；前两者画一条会展开的细指示线，中间态给虚线框 + 文字角标。
 *
 * 事件一律上抛给 TodoView，节点自身不碰数据。
 */
import { computed, ref } from 'vue'
import { ElIcon } from 'element-plus'
import {
  ArrowRight,
  Calendar,
  CircleClose,
  Close,
  Delete,
  EditPen,
  Memo,
  Plus,
  RefreshLeft,
  VideoPause,
} from '@element-plus/icons-vue'
import type { TodoDragHint, TodoDropPosition, TodoStatus, TodoTaskNode } from '@/types/todo'
import { dueCountdown, formatDueAt, relativeTime } from '@/utils/time'
import { useNowTick } from '@/utils/now-tick'
import { DUE_PRESETS, dueAtFromPreset, presetOfRemaining } from '@/utils/todo-due'
import { priorityMeta } from '@/utils/todo-priority'
import { splitTags } from '@/utils/todo-tags'

const MAX_NOTE = 32 * 1024
const NOTE_PREVIEW_LIMIT = 240

const props = defineProps<{
  node: TodoTaskNode
  depth: number
  /** 同级序号，用于列表入场错峰 */
  index: number
  draggableEnabled: boolean
  draggingId: number | null
  dropHint: TodoDragHint | null
  /** 刚刚被勾选完成的任务 id，用于落进「已完成」时闪一下 */
  highlight?: number | null
}>()

const emit = defineEmits<{
  (e: 'toggle', id: number): void
  (e: 'add', payload: { parentId: number; title: string }): void
  (e: 'remove', id: number): void
  (e: 'note', payload: { id: number; note: string }): void
  (e: 'title', payload: { id: number; title: string }): void
  (e: 'due', payload: { id: number; dueAt: number }): void
  (e: 'status', payload: { id: number; status: TodoStatus }): void
  (e: 'restore', id: number): void
  (e: 'tag', tag: string): void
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
const pulse = ref(false)

/** 封存态：不参与完成度、不走进度倒计时，行上另给「恢复」入口 */
const isClosed = computed(
  () => props.node.status === 'dropped' || props.node.status === 'frozen',
)
const closedLabel = computed(() => (props.node.status === 'frozen' ? '已冻结' : '已放弃'))
const closedAt = computed(() =>
  props.node.status === 'frozen' ? props.node.frozenAt : props.node.droppedAt,
)

/** 标题里的 #标签 拆出来单独渲染成 chip，标题只留正文 */
const parsedTitle = computed(() => splitTags(props.node.title))
const tags = computed(() => parsedTitle.value.tags)
const meta = computed(() => priorityMeta(props.node.priority))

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
  () =>
    !props.node.done &&
    !isClosed.value &&
    props.node.dueAt > 0 &&
    props.node.dueAt * 1000 < Date.now(),
)
const dueLabel = computed(() => formatDueAt(props.node.dueAt))

// 倒计时随共享时钟走字：还剩多久 / 已逾期多久；封存任务不显示倒计时
const now = useNowTick()
const countdown = computed(() =>
  props.node.done || isClosed.value ? null : dueCountdown(props.node.dueAt, now.value),
)

/** 当前截止时间落在哪一档，用来点亮对应的档位按钮；已过期或超过 1 个月则不点亮 */
const activePreset = computed(() =>
  isClosed.value ? null : presetOfRemaining(props.node.dueAt, now.value),
)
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
const isHighlighted = computed(() => props.highlight != null && props.highlight === props.node.id)

function onToggle(): void {
  pulse.value = true
  window.setTimeout(() => (pulse.value = false), 420)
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
  editingDue.value = !editingDue.value
}

/** 点档位即提交：dueAt = 当前时刻 + N 天，面板随即收起，不弹日历也不二次确认 */
function applyDuePreset(days: number): void {
  emit('due', { id: props.node.id, dueAt: dueAtFromPreset(days) })
  editingDue.value = false
}

function clearDue(): void {
  emit('due', { id: props.node.id, dueAt: 0 })
  editingDue.value = false
}

// ---------------------------------------------------------------------------
// 状态：冻结 / 放弃 / 恢复
// ---------------------------------------------------------------------------
function onFreeze(): void {
  emit('status', { id: props.node.id, status: 'frozen' })
}

function onDropTask(): void {
  emit('status', { id: props.node.id, status: 'dropped' })
}

function onRestore(): void {
  emit('restore', props.node.id)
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
  <div class="todo-node" :data-todo-id="node.id" :style="{ '--i': index }">
    <div
      class="todo-row group"
      :class="[
        node.done ? 'is-done' : '',
        isClosed ? 'is-closed' : '',
        isDragging ? 'is-dragging' : '',
        isHighlighted ? 'is-just-done' : '',
        draggableEnabled && !node.done && !isClosed ? 'cursor-grab active:cursor-grabbing' : '',
      ]"
      :draggable="draggableEnabled && !node.done && !isClosed"
      @dragstart.stop="onDragStart"
      @dragover.stop="onDragOver"
      @drop.stop="onDrop"
      @dragend.stop="onDragEnd"
    >
      <!-- 优先级色条：静态极淡，悬停才实 -->
      <span class="todo-rail" :class="meta.bar" aria-hidden="true" />

      <!-- 三段落点：上 / 下 -> 细指示线 -->
      <span v-if="hintPosition === 'before'" class="todo-dropline todo-dropline--top" aria-hidden="true" />
      <span v-if="hintPosition === 'after'" class="todo-dropline todo-dropline--bottom" aria-hidden="true" />

      <!-- 中段 -> 虚线框 + 角标 -->
      <div v-if="hintPosition === 'inside'" class="todo-dropzone" aria-hidden="true">
        <span class="todo-dropzone__label">成为子任务</span>
      </div>

      <!-- 勾选框：封存任务不可直接勾选，需先恢复 -->
      <button
        type="button"
        class="todo-check"
        :class="[node.done ? 'is-done' : '', pulse ? 'is-pulse' : '', isClosed ? 'is-disabled' : '']"
        :aria-pressed="node.done"
        :disabled="isClosed"
        :title="isClosed ? `${closedLabel}，先恢复再勾选` : node.done ? '标记为未完成' : '标记为完成'"
        @click="onToggle"
      >
        <svg viewBox="0 0 16 16" aria-hidden="true">
          <path
            d="M3.7 8.4 6.4 11.1 12.3 4.9"
            fill="none"
            stroke="currentColor"
            stroke-width="1.9"
            stroke-linecap="round"
            stroke-linejoin="round"
          />
        </svg>
      </button>

      <!-- 主体 -->
      <div class="min-w-0 flex-1">
        <div class="flex flex-wrap items-baseline gap-x-2 gap-y-1">
          <input
            v-if="editingTitle"
            v-model="titleDraft"
            type="text"
            maxlength="500"
            class="todo-title-input"
            @keydown.enter.prevent="submitTitle"
            @keydown.esc="cancelTitle"
            @blur="submitTitle"
          />
          <span
            v-else
            class="todo-title"
            :class="[node.done ? 'is-done' : '', node.status === 'dropped' ? 'is-dropped' : '']"
            title="双击可改名"
            @dblclick="startEditTitle"
          >
            {{ parsedTitle.clean || node.title }}
          </span>

          <span
            v-if="node.priority >= 2"
            class="hidden shrink-0 items-center gap-1 rounded-full bg-c-fill-faint px-1.5 py-px text-[10px] sm:inline-flex"
            :class="meta.text"
            :title="`${meta.label} · ${meta.hint}`"
          >
            <span class="h-1 w-1 rounded-full" :class="meta.dot" />
            {{ meta.label }}
          </span>

          <span
            v-if="countdown"
            class="shrink-0 rounded-full px-1.5 py-px font-mono text-[10px] tabular-nums"
            :class="countdownClass"
            :title="`截止 ${dueLabel}`"
          >
            {{ countdown.text }}
          </span>
        </div>

        <div class="mt-1 flex flex-wrap items-center gap-x-2 gap-y-1 text-[11px] text-c-placeholder">
          <button
            v-for="tag in tags"
            :key="tag"
            type="button"
            class="todo-tag"
            :title="`按标签筛选 #${tag}`"
            @click.stop="emit('tag', tag)"
          >
            #{{ tag }}
          </button>

          <!-- 封存状态徽章：替代倒计时，说明这条已经不在待办池里 -->
          <span
            v-if="isClosed"
            class="shrink-0 rounded-full px-1.5 py-px text-[10px]"
            :class="
              node.status === 'frozen'
                ? 'bg-sky-400/[0.12] text-sky-300'
                : 'bg-c-fill text-c-muted'
            "
            :title="`${closedLabel}于 ${relativeTime(closedAt)}`"
          >
            {{ closedLabel }}
          </span>

          <button
            v-if="!isClosed"
            type="button"
            class="inline-flex items-center gap-1 rounded px-1 py-px transition-colors duration-150 hover:bg-c-fill"
            :class="overdue ? 'text-rose-300' : node.dueAt ? 'text-brand-300/90' : ''"
            :title="node.dueAt ? `截止 ${dueLabel} · 点击修改` : '点击设置截止时间'"
            @click="startEditDue"
          >
            <el-icon :size="11"><Calendar /></el-icon>
            {{ node.dueAt ? dueLabel : '设截止' }}
          </button>

          <span>{{ relativeTime(node.createdAt) }}</span>
          <span v-if="node.done && node.doneAt" class="text-emerald-400/80">
            完成于 {{ relativeTime(node.doneAt) }}
          </span>
          <span v-if="node.children.length" class="font-mono">
            {{ node.children.length }} 子项
          </span>
        </div>

        <!-- 截止时间：五档直接点击，不再弹出日历 -->
        <div v-if="editingDue" class="todo-editor">
          <span class="shrink-0 text-[10.5px] text-c-placeholder">从现在起</span>
          <button
            v-for="p in DUE_PRESETS"
            :key="p.key"
            type="button"
            class="todo-preset"
            :class="activePreset === p.key ? 'is-on' : ''"
            :title="`截止到 ${p.label.replace('内', '')}后（现在 + ${p.days} 天）`"
            @click="applyDuePreset(p.days)"
          >
            {{ p.label }}
          </button>
          <button v-if="node.dueAt" type="button" class="todo-btn" @click="clearDue">清除</button>
          <button type="button" class="todo-btn is-ghost" title="关闭" @click="editingDue = false">
            <el-icon :size="12"><Close /></el-icon>
          </button>
        </div>

        <!-- 内联加子任务 -->
        <div v-if="adding" class="todo-editor">
          <el-icon class="shrink-0 text-c-placeholder" :size="12"><ArrowRight /></el-icon>
          <input
            v-model="subTitle"
            type="text"
            placeholder="子任务标题，回车添加"
            class="todo-inline-input"
            @keydown.enter.prevent="submitSub"
            @keydown.esc="cancelSub"
          />
          <button type="button" class="todo-btn is-primary" @click="submitSub">添加</button>
        </div>

        <!-- 备注预览（长文默认折叠） -->
        <div
          v-if="!editingNote && node.note"
          class="mt-1.5 flex items-start gap-1.5 rounded-md bg-c-fill-faint px-2 py-1.5 text-[12px] text-c-muted"
        >
          <el-icon class="mt-px shrink-0 text-brand-300/80" :size="12"><Memo /></el-icon>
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
          <textarea
            v-model="noteDraft"
            rows="3"
            class="todo-textarea"
            placeholder="写点备注…（最多 32K 字）"
          />
          <div class="flex items-center justify-between gap-2">
            <span class="text-[10.5px]" :class="noteTooLong ? 'text-rose-400' : 'text-c-placeholder'">
              {{ noteCount }} / {{ MAX_NOTE }} 字<span v-if="noteTooLong"> · 已超限</span>
            </span>
            <div class="flex items-center gap-1.5">
              <button type="button" class="todo-btn" @click="cancelNote">取消</button>
              <button
                type="button"
                class="todo-btn is-primary"
                :disabled="noteTooLong"
                @click="submitNote"
              >
                保存
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- 操作区：悬停 / 聚焦时才浮出 -->
      <div class="todo-actions">
        <button
          type="button"
          class="todo-icon"
          :class="node.note ? 'text-brand-300' : ''"
          :title="node.note ? '编辑备注' : '添加备注'"
          @click="startEditNote"
        >
          <el-icon :size="14"><EditPen /></el-icon>
        </button>
        <button type="button" class="todo-icon" title="添加子任务" @click="startAdd">
          <el-icon :size="14"><Plus /></el-icon>
        </button>
        <button
          v-if="!isClosed && !node.done"
          type="button"
          class="todo-icon"
          title="冻结（挂起封存，不计入完成度，可恢复）"
          @click="onFreeze"
        >
          <el-icon :size="14"><VideoPause /></el-icon>
        </button>
        <button
          v-if="!isClosed && !node.done"
          type="button"
          class="todo-icon"
          title="放弃（中途不做了，不计入完成度，可恢复）"
          @click="onDropTask"
        >
          <el-icon :size="14"><CircleClose /></el-icon>
        </button>
        <button
          v-if="isClosed"
          type="button"
          class="todo-icon is-restore"
          title="恢复为待办（同状态的子任务一并恢复）"
          @click="onRestore"
        >
          <el-icon :size="14"><RefreshLeft /></el-icon>
        </button>
        <button
          type="button"
          class="todo-icon is-danger"
          title="删除任务及其子任务"
          @click="onRemove"
        >
          <el-icon :size="14"><Delete /></el-icon>
        </button>
      </div>
    </div>

    <!-- 子孙（递归） -->
    <TransitionGroup
      v-if="node.children.length"
      name="todo"
      tag="div"
      class="todo-children"
    >
      <TodoNode
        v-for="(child, ci) in node.children"
        :key="child.id"
        :node="child"
        :index="ci"
        :depth="depth + 1"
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
        @tag="(t) => emit('tag', t)"
        @drag-start="(id) => emit('drag-start', id)"
        @drag-hint="(p) => emit('drag-hint', p)"
        @drag-drop="(p) => emit('drag-drop', p)"
        @drag-end="() => emit('drag-end')"
      />
    </TransitionGroup>
  </div>
</template>

<!-- 非 scoped：递归子节点与 TransitionGroup 的过渡类都要命中，统一用 todo- 前缀隔离 -->
<style>
/* ----- 行 ----- */
.todo-row {
  position: relative;
  display: flex;
  align-items: flex-start;
  gap: 10px;
  border-radius: 7px;
  padding: 7px 10px 7px 12px;
  transition:
    background-color 160ms cubic-bezier(0.16, 1, 0.3, 1),
    box-shadow 160ms cubic-bezier(0.16, 1, 0.3, 1),
    opacity 160ms cubic-bezier(0.16, 1, 0.3, 1);
}
.todo-row:hover {
  background: var(--c-surface-2);
  box-shadow:
    inset 0 0 0 1px var(--c-border),
    0 0 22px -16px rgb(var(--ac-brand-400) / 0.9);
}
.todo-row.is-dragging {
  opacity: 0.38;
}
.todo-row.is-dragging:hover {
  box-shadow: none;
}

/* 封存态（已冻结 / 已放弃）：整行降噪，不和在办任务抢注意力 */
.todo-row.is-closed {
  opacity: 0.62;
}
.todo-row.is-closed:hover {
  opacity: 0.92;
}

/* ----- 优先级色条 ----- */
.todo-rail {
  position: absolute;
  left: 1px;
  top: 9px;
  bottom: 9px;
  width: 2px;
  border-radius: 99px;
  opacity: 0.26;
  transition: opacity 160ms cubic-bezier(0.16, 1, 0.3, 1);
}
.todo-row:hover .todo-rail {
  opacity: 1;
}

/* ----- 拖拽落点 ----- */
.todo-dropline {
  position: absolute;
  left: 8px;
  right: 8px;
  height: 2px;
  border-radius: 99px;
  background: rgb(var(--ac-brand-400));
  transform-origin: left center;
  animation: todo-dropline-in 120ms cubic-bezier(0.16, 1, 0.3, 1) both;
}
.todo-dropline::before {
  content: '';
  position: absolute;
  left: 0;
  top: 50%;
  width: 5px;
  height: 5px;
  border-radius: 99px;
  background: inherit;
  transform: translate(-50%, -50%);
}
.todo-dropline--top {
  top: -1px;
}
.todo-dropline--bottom {
  bottom: -1px;
}
@keyframes todo-dropline-in {
  from {
    opacity: 0;
    transform: scaleX(0.2);
  }
  to {
    opacity: 1;
    transform: scaleX(1);
  }
}

.todo-dropzone {
  position: absolute;
  inset: 0;
  border-radius: 7px;
  border: 1px dashed rgb(var(--ac-brand-400) / 0.65);
  background: rgb(var(--ac-brand-400) / 0.07);
  pointer-events: none;
  animation: todo-fade-in 120ms cubic-bezier(0.16, 1, 0.3, 1) both;
}
.todo-dropzone__label {
  position: absolute;
  right: 8px;
  top: 50%;
  transform: translateY(-50%);
  border-radius: 4px;
  background: rgb(var(--ac-brand-400));
  padding: 1px 6px;
  font-size: 10px;
  font-weight: 500;
  color: #1a1206;
}
@keyframes todo-fade-in {
  from {
    opacity: 0;
  }
  to {
    opacity: 1;
  }
}

/* ----- 勾选框：对勾描边动画 ----- */
.todo-check {
  position: relative;
  display: flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  margin-top: 1px;
  height: 17px;
  width: 17px;
  border-radius: 5px;
  border: 1px solid var(--c-border-strong);
  color: transparent;
  transition:
    border-color 160ms cubic-bezier(0.16, 1, 0.3, 1),
    background-color 160ms cubic-bezier(0.16, 1, 0.3, 1),
    box-shadow 160ms cubic-bezier(0.16, 1, 0.3, 1),
    color 120ms linear;
}
.todo-check svg {
  height: 12px;
  width: 12px;
}
.todo-check svg path {
  stroke-dasharray: 18;
  stroke-dashoffset: 18;
  transition: stroke-dashoffset 180ms cubic-bezier(0.16, 1, 0.3, 1);
}
.todo-check:hover {
  border-color: rgb(var(--ac-brand-400) / 0.7);
  background: rgb(var(--ac-brand-400) / 0.08);
}
.todo-check.is-done {
  border-color: rgb(var(--ac-emerald-400) / 0.75);
  background: rgb(var(--ac-emerald-400) / 0.92);
  color: #04150f;
  box-shadow: 0 0 12px -4px rgb(var(--ac-emerald-400) / 0.7);
}
.todo-check.is-done svg path {
  stroke-dashoffset: 0;
}
/* 封存任务不可直接勾选：先恢复再勾 */
.todo-check.is-disabled,
.todo-check.is-disabled:hover {
  cursor: not-allowed;
  border-color: var(--c-border);
  background: transparent;
  color: transparent;
  box-shadow: none;
  opacity: 0.5;
}
.todo-check.is-pulse::after {
  content: '';
  position: absolute;
  inset: -5px;
  border-radius: 9px;
  border: 1px solid rgb(var(--ac-emerald-400) / 0.55);
  animation: todo-check-pulse 420ms cubic-bezier(0.16, 1, 0.3, 1) both;
}
@keyframes todo-check-pulse {
  from {
    opacity: 0.9;
    transform: scale(0.7);
  }
  to {
    opacity: 0;
    transform: scale(1.35);
  }
}

/* ----- 标题：划线由左向右长出 ----- */
.todo-title {
  position: relative;
  font-size: 13.5px;
  line-height: 1.45;
  color: var(--c-strong);
  word-break: break-word;
  transition: color 180ms cubic-bezier(0.16, 1, 0.3, 1);
}
.todo-title::after {
  content: '';
  position: absolute;
  left: 0;
  top: 55%;
  height: 1px;
  width: 0;
  background: currentColor;
  opacity: 0.7;
  transition: width 180ms cubic-bezier(0.16, 1, 0.3, 1);
}
.todo-title.is-done {
  color: var(--c-muted);
}
.todo-title.is-done::after {
  width: 100%;
}
/* 放弃的任务划掉，但仍可读（与「完成」区分：更淡、不表示成绩） */
.todo-title.is-dropped {
  color: var(--c-muted);
}
.todo-title.is-dropped::after {
  width: 100%;
  opacity: 0.35;
}

.todo-title-input {
  min-width: 0;
  flex: 1;
  max-width: 460px;
  border-radius: 5px;
  border: 1px solid rgb(var(--ac-brand-400) / 0.5);
  background: var(--c-surface-2);
  padding: 2px 6px;
  font-size: 13.5px;
  color: var(--c-strong);
  outline: none;
}

.todo-tag {
  border-radius: 999px;
  padding: 0 6px;
  font-size: 10.5px;
  line-height: 16px;
  background: rgb(var(--ac-sky-300) / 0.1);
  color: rgb(var(--ac-sky-300));
  transition: background-color 140ms ease;
}
.todo-tag:hover {
  background: rgb(var(--ac-sky-300) / 0.2);
}

/* ----- 操作区 ----- */
.todo-actions {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  gap: 2px;
  align-self: flex-start;
  opacity: 0;
  transform: translateX(4px);
  transition:
    opacity 160ms cubic-bezier(0.16, 1, 0.3, 1),
    transform 160ms cubic-bezier(0.16, 1, 0.3, 1);
}
.todo-row:hover .todo-actions,
.todo-row:focus-within .todo-actions {
  opacity: 1;
  transform: none;
}
.todo-icon {
  display: flex;
  height: 22px;
  width: 22px;
  align-items: center;
  justify-content: center;
  border-radius: 5px;
  color: var(--c-placeholder);
  transition:
    background-color 140ms ease,
    color 140ms ease;
}
.todo-icon:hover {
  background: var(--c-fill);
  color: var(--c-strong);
}
.todo-icon.is-danger:hover {
  background: rgb(var(--ac-rose-400) / 0.14);
  color: rgb(var(--ac-rose-300));
}
.todo-icon.is-restore {
  color: rgb(var(--ac-emerald-300) / 0.75);
}
.todo-icon.is-restore:hover {
  background: rgb(var(--ac-emerald-400) / 0.14);
  color: rgb(var(--ac-emerald-300));
}

/* ----- 内联编辑器 ----- */
.todo-editor {
  margin-top: 8px;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}

/* 截止时间档位：点一下即写入，没有保存步骤 */
.todo-preset {
  border-radius: 999px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-fill-faint);
  padding: 1px 9px;
  font-size: 11px;
  line-height: 18px;
  color: var(--c-secondary);
  transition:
    background-color 140ms ease,
    border-color 140ms ease,
    color 140ms ease;
}
.todo-preset:hover {
  border-color: rgb(var(--ac-brand-400) / 0.5);
  background: rgb(var(--ac-brand-400) / 0.1);
  color: var(--c-strong);
}
.todo-preset.is-on {
  border-color: rgb(var(--ac-brand-400) / 0.6);
  background: rgb(var(--ac-brand-400) / 0.18);
  color: rgb(var(--ac-brand-300));
}
.todo-inline-input {
  min-width: 0;
  flex: 1;
  border-radius: 5px;
  border: 1px solid var(--c-border);
  background: var(--c-surface-2);
  padding: 3px 7px;
  font-size: 12px;
  color: var(--c-strong);
  outline: none;
}
.todo-inline-input:focus {
  border-color: rgb(var(--ac-brand-400) / 0.6);
}
.todo-textarea {
  width: 100%;
  resize: vertical;
  border-radius: 6px;
  border: 1px solid var(--c-border);
  background: var(--c-surface-2);
  padding: 6px 8px;
  font-size: 12px;
  line-height: 1.5;
  color: var(--c-strong);
  outline: none;
}
.todo-textarea:focus {
  border-color: rgb(var(--ac-brand-400) / 0.6);
}
.todo-btn {
  border-radius: 5px;
  border: 1px solid var(--c-border);
  padding: 2px 9px;
  font-size: 11.5px;
  color: var(--c-secondary);
  transition:
    background-color 140ms ease,
    border-color 140ms ease,
    color 140ms ease;
}
.todo-btn:hover {
  background: var(--c-fill);
}
.todo-btn.is-primary {
  border-color: rgb(var(--ac-brand-400) / 0.55);
  background: rgb(var(--ac-brand-400) / 0.95);
  color: #1a1206;
}
.todo-btn.is-primary:hover {
  background: rgb(var(--ac-brand-400));
}
.todo-btn.is-primary:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
.todo-btn.is-ghost {
  border-color: transparent;
  color: var(--c-placeholder);
}

/* ----- 子节点缩进 ----- */
.todo-children {
  position: relative;
  margin-left: 19px;
  padding-left: 6px;
  border-left: 1px solid var(--c-border-soft);
}

/* ----- 完成落位高亮 ----- */
.todo-row.is-just-done {
  animation: todo-just-done 1600ms cubic-bezier(0.16, 1, 0.3, 1) both;
}
@keyframes todo-just-done {
  0% {
    background: rgb(var(--ac-emerald-400) / 0.14);
    box-shadow: inset 0 0 0 1px rgb(var(--ac-emerald-400) / 0.45);
  }
  100% {
    background: transparent;
    box-shadow: inset 0 0 0 1px transparent;
  }
}

/* ----- 列表进出 / 回流 ----- */
/* 离场行走绝对定位（保留静态位置），兄弟节点立刻腾出空间并由 .todo-move 补间，
   否则要等 120ms 离场结束后整列「跳」一下 */
.todo-leave-active {
  position: absolute;
  left: 0;
  right: 0;
  pointer-events: none;
  transition:
    opacity 120ms cubic-bezier(0.16, 1, 0.3, 1),
    transform 120ms cubic-bezier(0.16, 1, 0.3, 1);
}
.todo-move {
  transition: transform 200ms cubic-bezier(0.16, 1, 0.3, 1);
}
.todo-enter-active {
  transition:
    opacity 180ms cubic-bezier(0.16, 1, 0.3, 1),
    transform 180ms cubic-bezier(0.16, 1, 0.3, 1);
}
.todo-enter-from {
  opacity: 0;
  transform: translateY(-4px);
}
.todo-leave-to {
  opacity: 0;
  transform: scale(0.985);
}
</style>

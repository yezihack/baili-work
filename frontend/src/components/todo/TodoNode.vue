<script setup lang="ts">
/**
 * 递归任务节点：自身引用自身渲染子任务，形成树。
 *
 * 展示：优先级色条 + 勾选框 + 标题 + 完成奖励预告 + 标签 chip + 截止倒计时 + 时间/子项元信息，
 * 悬停才浮出操作区（备注 / 删除），保持列表静态时干净。
 *
 * 交互：
 *   - 开始计时：标题右侧浮出「开始」，排在复制 / 加子任务之后（进行中徽章变宽也不遮挡前两者），
 *     点了进入「进行中」，行下出现进度条；
 *   - 开始之前的快捷图标：复制（带父级路径的完整任务名）、加子任务（进行中同样可用）；
 *   - 加子任务：点「＋」后内联输入框自动获得焦点，用户不必再点一次；
 *   - 截止日期：今天 / 明天 / 后天 一键落盘，「选择日期」再展开日历挑具体某天，
 *     「没有日期」清空；
 *   - 勾选：对勾描边由短到长「画」出来，同时标题划线与位置一起过渡；
 *   - 拖拽：落点按节点高度上 / 中 / 下三段，分别表示插到前面 / 成为子任务 /
 *     插到后面；前两者画一条会展开的细指示线，中间态给虚线框 + 文字角标。
 *
 * 事件一律上抛给 TodoView，节点自身不碰数据。
 */
import { computed, inject, nextTick, ref, watch } from 'vue'
import { ElIcon, ElMessage } from 'element-plus'
import {
  ArrowDown,
  ArrowLeft,
  ArrowRight,
  Calendar,
  CircleClose,
  CopyDocument,
  Delete,
  EditPen,
  Memo,
  Plus,
  RefreshLeft,
  VideoPause,
  VideoPlay,
} from '@element-plus/icons-vue'
import TodoFocusBar from '@/components/todo/TodoFocusBar.vue'
import { getDateLocale, useI18n } from '@/i18n'
import { useTodoFocusStore } from '@/stores/todo-focus'
import type {
  TodoDragHint,
  TodoDropPosition,
  TodoPriority,
  TodoStatus,
  TodoTaskNode,
} from '@/types/todo'
import { dueCountdown, formatDueAt, relativeTime } from '@/utils/time'
import { isPlainEnter } from '@/utils/ime'
import {
  focusElapsedSec,
  formatDuration,
  formatDurationCompact,
  naturalElapsedSec,
} from '@/utils/todo-duration'
import { taskIdleDays } from '@/utils/todo-age-layers'
import { useNowTick } from '@/utils/now-tick'
import { focusProgress, focusRemainText } from '@/utils/todo-focus'
import {
  dayKeyOfDate,
  dueAtFromDate,
  dueAtFromDayOffset,
  getDuePresets,
  presetOfDueAt,
} from '@/utils/todo-due'
import { getTodoPriorities, priorityMeta } from '@/utils/todo-priority'
import { awardForPriority, awardRuleOf } from '@/utils/game-rules'
import { splitTags } from '@/utils/todo-tags'
import { copyText } from '@/utils/clipboard'
import { TODO_ADD_SUB_KEY, type TodoAddSubRequest } from '@/utils/todo-shortcuts'

const { t, locale } = useI18n()
const priorities = computed(() => getTodoPriorities())
const duePresets = computed(() => getDuePresets())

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
  /** 祖先任务的干净标题（根 → 父），复制时拼成完整路径；根任务传空数组 */
  ancestorTitles?: string[]
  /** 紧凑模式（看板卡片）：常驻只留标题/优先级/截止/计时，其余点开再展开 */
  compact?: boolean
  /** 沉淀栏模式（右侧久置待办）：弱化冗余元信息，突出未动天数与快捷操作，适配中等列宽 */
  shelf?: boolean
}>()

/** 紧凑模式下是否展开完整编辑区（备注 / 截止 / 子任务 / 操作） */
const expanded = ref(false)

const emit = defineEmits<{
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

const adding = ref(false)
const subTitle = ref('')
const subInputEl = ref<HTMLInputElement | null>(null)
/** 已完成子任务折叠区：默认收起，展开后可取消勾选恢复为在办 */
const showDoneChildren = ref(false)
const editingNote = ref(false)
const noteDraft = ref('')
const noteExpanded = ref(false)

const editingTitle = ref(false)
const titleDraft = ref('')
const editingDue = ref(false)
const pickingDate = ref(false)
const pulse = ref(false)

/** 封存态：不参与完成度、不走进度倒计时，行上另给「恢复」入口 */
const isClosed = computed(
  () =>
    props.node.status === 'dropped' ||
    props.node.status === 'frozen' ||
    props.node.status === 'failed',
)

/** 子节点按状态拆分：在办的直接渲染，已完成的进折叠区，封存的仍不显示 */
const activeChildren = computed(() => props.node.children.filter((c) => c.status === 'todo'))
const doneChildren = computed(() => props.node.children.filter((c) => c.status === 'done'))

const closedLabel = computed(() => {
  switch (props.node.status) {
    case 'frozen':
      return t('todo.status.frozen')
    case 'failed':
      return t('todo.status.failed')
    default:
      return t('todo.status.dropped')
  }
})
const closedAt = computed(() => {
  switch (props.node.status) {
    case 'frozen':
      return props.node.frozenAt
    case 'failed':
      return props.node.failedAt
    default:
      return props.node.droppedAt
  }
})

/** 标题里的 #标签 拆出来单独渲染成 chip，标题只留正文 */
const parsedTitle = computed(() => splitTags(props.node.title))
const tags = computed(() => parsedTitle.value.tags)
const meta = computed(() => priorityMeta(props.node.priority))

/** 完成后可得的奖励：基础值按优先级，准时加成只影响灵石 */
const rewardRule = computed(() => awardRuleOf(props.node.priority))
const rewardBase = computed(() => awardForPriority(props.node.priority))
const rewardOnTime = computed(() => awardForPriority(props.node.priority, true))
const rewardShort = computed(() =>
  t('todo.node.rewardShort', {
    stone: rewardBase.value.stone,
    cultivation: rewardBase.value.cultivation,
  }),
)
const rewardHint = computed(() => {
  const params = {
    priority: rewardRule.value.priority,
    label: priorityMeta(rewardRule.value.priority).label,
    stone: rewardBase.value.stone,
    cultivation: rewardBase.value.cultivation,
    onTimeStone: rewardOnTime.value.stone,
    onTimeCultivation: rewardOnTime.value.cultivation,
  }
  return props.node.dueAt > 0
    ? t('todo.node.rewardHintWithDue', params)
    : t('todo.node.rewardHintNoDue', params)
})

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

/** 进行中会话的进度；没在计时时为 null（进度只在行内出现，不进 title 区）
 *  优先取全局 store 的 1 秒进度（与左侧卡片同一份），store 还没加载到这条时按本地时钟兜底 */
const focusStore = useTodoFocusStore()
const focus = computed(() => {
  if (isClosed.value) return null
  return (
    focusStore.sessionOf(props.node.id)?.progress ?? focusProgress(props.node, now.value)
  )
})
const focusing = computed(() => focus.value !== null)
/** 进行中的剩余时间，直接挂在徽章上（比百分比更让人有紧迫感） */
const focusRemain = computed(() => (focus.value ? focusRemainText(focus.value.remainSec) : ''))

/**
 * 历经时长：自然时长（创建 → 现在 / 完成 / 失败 / 放弃 / 冻结）与累计专注并列。
 * 在办任务随共享时钟每秒走字，已结束的任务定格在各自的结束时刻。
 */
const elapsedText = computed(() =>
  formatDuration(naturalElapsedSec(props.node, now.value), locale.value),
)
const focusText = computed(() =>
  formatDuration(focusElapsedSec(props.node, now.value), locale.value),
)
const hasFocusTime = computed(() => focusElapsedSec(props.node, now.value) > 0)
const idleDays = computed(() => Math.floor(taskIdleDays(props.node, now.value)))
const idlePillClass = computed(() => {
  if (idleDays.value >= 30) return 'todo-idle-pill is-m1'
  if (idleDays.value >= 7) return 'todo-idle-pill is-d7'
  return 'todo-idle-pill is-d3'
})
/** 看板紧凑卡片用不带空格的短文案，避免把卡片撑宽 */
const elapsedCompact = computed(() =>
  formatDurationCompact(naturalElapsedSec(props.node, now.value), locale.value),
)
const focusCompact = computed(() =>
  formatDurationCompact(focusElapsedSec(props.node, now.value), locale.value),
)

/** 当前截止落在今天 / 明天 / 后天 中的哪一档；更远的日子或已过期都不点亮 */
const activePreset = computed(() =>
  isClosed.value ? null : presetOfDueAt(props.node.dueAt, now.value),
)
/** 有截止但不属于三档快捷 —— 说明是翻日历挑的，点亮「选择日期」以示来源 */
const dueFromCalendar = computed(
  () => !isClosed.value && props.node.dueAt > 0 && activePreset.value === null,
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

/** 传给子节点的祖先链：在已有链末尾追加自身干净标题 */
const childAncestorTitles = computed(() => [
  ...(props.ancestorTitles ?? []),
  parsedTitle.value.clean || props.node.title,
])

/** 复制按钮提示：把将落到剪贴板的完整路径直接展示出来 */
const copyPathHint = computed(() => {
  const parts = [...childAncestorTitles.value]
  return t('todo.node.copyPathHint', { path: parts.join(' - ') })
})

/** 复制到剪贴板的完整路径：祖先标题（根 → 父）+ 自身，去掉 #标签，用「 - 」连接 */
async function onCopyPath(): Promise<void> {
  const parts = childAncestorTitles.value
  try {
    await copyText(parts.join(' - '))
    ElMessage.success({ message: t('todo.node.copiedPath'), duration: 1600 })
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : t('common.copyFailed'))
  }
}

function startAdd(): void {
  // 外部回车触发时，紧凑卡片可能还没展开，先展开否则内联输入框不会出现
  if (props.compact) expanded.value = true
  adding.value = true
  subTitle.value = ''
  // 展开后立刻把光标送进输入框：一次点击就能开始打字，省掉二次定位。
  // 等 nextTick 是因为输入框此刻还没渲染出来，拿不到 DOM。
  void nextTick(() => {
    subInputEl.value?.focus()
  })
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

/** 主页回车快捷键：只有被点名的、可加子任务的节点才展开内联输入框 */
const addSubRequest = inject(TODO_ADD_SUB_KEY, ref<TodoAddSubRequest | null>(null))
watch(addSubRequest, (req) => {
  if (req && req.id === props.node.id && !isClosed.value && !props.node.done && !focusing.value) {
    startAdd()
  }
})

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
  if (editingDue.value) {
    closeDuePanel()
    return
  }
  editingDue.value = true
}

/** 收起整个截止面板（日历一起收），Esc 与再次点入口都走这里 */
function closeDuePanel(): void {
  editingDue.value = false
  pickingDate.value = false
}

/** 点档位即提交：落到那一档的 23:59，面板随即收起，不弹日历也不二次确认 */
function applyDuePreset(days: number): void {
  emit('due', { id: props.node.id, dueAt: dueAtFromDayOffset(days) })
  closeDuePanel()
}

function clearDue(): void {
  emit('due', { id: props.node.id, dueAt: 0 })
  closeDuePanel()
}

// ---------------------------------------------------------------------------
// 日历：只挑具体某天，时分统一落在当天 23:59
// ---------------------------------------------------------------------------
interface CalCell {
  /** 渲染用 key：年月日，跨月格子也不会重复 */
  key: string
  day: number
  year: number
  month: number
  /** 是否属于当前展示月份（非本月的首尾补白格子弱化） */
  inMonth: boolean
  today: boolean
  selected: boolean
  /** 今天之前的日子不可选：过去的时间点设了也没意义 */
  disabled: boolean
}

const calWeek = computed(() => [
  t('todo.weekShort.sun'),
  t('todo.weekShort.mon'),
  t('todo.weekShort.tue'),
  t('todo.weekShort.wed'),
  t('todo.weekShort.thu'),
  t('todo.weekShort.fri'),
  t('todo.weekShort.sat'),
])

/** 日历当前翻到哪个月的 1 号（只用到年月，日恒为 1） */
const calCursor = ref(new Date(new Date().getFullYear(), new Date().getMonth(), 1))

const calTitle = computed(() =>
  new Intl.DateTimeFormat(getDateLocale(), { year: 'numeric', month: 'long' }).format(
    calCursor.value,
  ),
)
/** 不允许往前翻到本月之前 */
const canPrevMonth = computed(() => {
  const nowDate = new Date(now.value)
  return (
    calCursor.value.getFullYear() > nowDate.getFullYear() ||
    (calCursor.value.getFullYear() === nowDate.getFullYear() &&
      calCursor.value.getMonth() > nowDate.getMonth())
  )
})

const calCells = computed<CalCell[]>(() => {
  const cursor = calCursor.value
  const year = cursor.getFullYear()
  const month = cursor.getMonth()
  const firstWeekday = new Date(year, month, 1).getDay()
  const daysInMonth = new Date(year, month + 1, 0).getDate()
  // 首尾补白凑整周，行数按需：5 行够就不留第 6 行空行
  const total = Math.ceil((firstWeekday + daysInMonth) / 7) * 7

  const todayKey = dayKeyOfDate(new Date(now.value))
  const selectedKey = props.node.dueAt > 0 ? dayKeyOfDate(new Date(props.node.dueAt * 1000)) : 0

  return Array.from({ length: total }, (_, i) => {
    const date = new Date(year, month, 1 - firstWeekday + i)
    const key = dayKeyOfDate(date)
    return {
      key: `${date.getFullYear()}-${date.getMonth() + 1}-${date.getDate()}`,
      day: date.getDate(),
      year: date.getFullYear(),
      month: date.getMonth() + 1,
      inMonth: date.getMonth() === month,
      today: key === todayKey,
      selected: key === selectedKey,
      disabled: key < todayKey,
    }
  })
})

function togglePicker(): void {
  if (pickingDate.value) {
    pickingDate.value = false
    return
  }
  // 展开时翻到当前截止所在月；没有截止就回到本月
  const base = props.node.dueAt > 0 ? new Date(props.node.dueAt * 1000) : new Date(now.value)
  calCursor.value = new Date(base.getFullYear(), base.getMonth(), 1)
  pickingDate.value = true
}

function shiftMonth(delta: number): void {
  if (delta < 0 && !canPrevMonth.value) return
  calCursor.value = new Date(calCursor.value.getFullYear(), calCursor.value.getMonth() + delta, 1)
}

/** 点格子即落盘：该日 23:59 为准，面板收起 */
function pickDay(cell: CalCell): void {
  if (cell.disabled) return
  emit('due', { id: props.node.id, dueAt: dueAtFromDate(cell.year, cell.month, cell.day) })
  closeDuePanel()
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

/** 开始 / 暂停计时：任务进入或离开「进行中」，进度由 store 侧统一算 */
function onStartFocus(): void {
  emit('start-focus', props.node.id)
}

function onStopFocus(): void {
  emit('stop-focus', props.node.id)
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

function onChangePriority(level: TodoPriority): void {
  emit('priority', { id: props.node.id, priority: level })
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
        shelf ? 'is-shelf' : '',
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
        <span class="todo-dropzone__label">{{ t('todo.node.dropInside') }}</span>
      </div>

      <!-- 勾选框：封存任务不可直接勾选，需先恢复 -->
      <button
        type="button"
        class="todo-check"
        :class="[node.done ? 'is-done' : '', pulse ? 'is-pulse' : '', isClosed ? 'is-disabled' : '']"
        :aria-pressed="node.done"
        :disabled="isClosed"
        :title="isClosed ? t('todo.node.checkClosedTip', { status: closedLabel }) : node.done ? t('todo.node.markUndone') : t('todo.node.markDone')"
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
            @keydown="(e) => { if (isPlainEnter(e)) { e.preventDefault(); submitTitle() } else if (e.key === 'Escape') { cancelTitle() } }"
            @blur="submitTitle"
          />
          <span
            v-else
            class="todo-title"
            :class="[
              node.done ? 'is-done' : '',
              node.status === 'dropped' || node.status === 'failed' ? 'is-dropped' : '',
            ]"
            :title="t('todo.node.dblClickRename')"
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

          <!-- 完成奖励预告：按优先级分档，悬停看准时加成与幂等口径；紧凑态与沉淀栏收起 -->
          <span
            v-if="!compact && !shelf && !node.done && !isClosed"
            class="hidden shrink-0 items-center whitespace-nowrap rounded-full bg-c-fill-faint px-1.5 py-px font-mono text-[10px] text-c-muted sm:inline-flex"
            :title="rewardHint"
          >
            {{ t('todo.node.earnPrefix', { reward: rewardShort }) }}
          </span>

          <span
            v-if="countdown"
            class="shrink-0 rounded-full px-1.5 py-px font-mono text-[10px] tabular-nums"
            :class="countdownClass"
            :title="t('todo.node.dueTip', { due: dueLabel })"
          >
            {{ countdown.text }}
          </span>

          <!-- 复制 / 加子任务：未关闭且未完成时始终可用（含进行中），置于「开始」之前 -->
          <template v-if="!isClosed && !node.done">
            <button
              type="button"
              class="todo-inline-action"
              :title="copyPathHint"
              @click.stop="onCopyPath"
            >
              <el-icon :size="11"><CopyDocument /></el-icon>
            </button>
            <button
              type="button"
              class="todo-inline-action"
              :title="t('todo.node.addSubTip')"
              @click.stop="startAdd"
            >
              <el-icon :size="11"><Plus /></el-icon>
            </button>
          </template>

          <!-- 开始 / 进行中置于最后：徽章变宽也不会遮挡前面的复制与加子任务 -->
          <!-- 进行中：点一下即暂停，进度与剩余时间都在这里 -->
          <button
            v-if="focusing && focus"
            type="button"
            class="todo-focus-pill"
            :class="focus.expired ? 'is-expired' : focus.urgent ? 'is-urgent' : ''"
            :title="t('todo.node.focusingPillTip', { state: focus.expired ? t('todo.node.focusExpired') : t('todo.focus.remain', { time: focusRemain }) })"
            @click.stop="onStopFocus"
          >
            <span class="todo-focus-pill__dot" aria-hidden="true" />
            <span>{{ t('todo.focus.label') }}</span>
            <span class="font-mono tabular-nums opacity-75">
              {{ focus.expired ? t('todo.node.focusExpiredShort') : focusRemain }}
            </span>
          </button>
          <button
            v-else-if="!isClosed && !node.done"
            type="button"
            class="todo-start"
            :title="t('todo.node.startFocusTip')"
            @click.stop="onStartFocus"
          >
            <el-icon :size="10"><VideoPlay /></el-icon>
            {{ t('todo.node.start') }}
          </button>

          <!-- 紧凑态：点开才展开备注 / 子任务 / 截止 / 操作区 -->
          <button
            v-if="compact"
            type="button"
            class="todo-expand"
            :title="expanded ? t('todo.node.collapseDetails') : t('todo.node.expandDetails')"
            @click.stop="expanded = !expanded"
          >
            <el-icon :size="11" class="transition-transform duration-200" :class="expanded ? 'rotate-90' : ''">
              <ArrowRight />
            </el-icon>
            <span>{{ expanded ? t('common.collapse') : t('todo.node.details') }}</span>
          </button>
        </div>

        <!-- 进行中进度条：顶部标题下一条极窄的推进条，扫光效果见 TodoFocusBar -->
        <div v-if="focusing && focus" class="mt-1.5 pr-1">
          <TodoFocusBar
            :percent="focus.percent"
            size="sm"
            :expired="focus.expired"
            :urgent="focus.urgent"
          />
        </div>

        <!-- 紧凑态常驻：优先级三色点就地切换（看板看法的精髓，展开/收起都在） -->
        <div v-if="compact && !expanded" class="mt-1.5 flex flex-wrap items-center gap-1">
          <button
            v-for="p in priorities"
            :key="p.value"
            type="button"
            class="h-2.5 w-2.5 shrink-0 rounded-full transition-transform hover:scale-125"
            :class="[p.dot, node.priority === p.value ? 'scale-125 opacity-100' : 'opacity-30']"
            :title="t('todo.node.setPriorityTip', { label: p.label, hint: p.hint })"
            @click.stop="onChangePriority(p.value)"
          />
          <span v-if="activeChildren.length" class="ml-1 text-[10px] text-c-placeholder">
            {{ t('todo.node.subCount', { count: activeChildren.length }) }}
          </span>
          <span
            class="text-[10px] text-c-placeholder"
            :title="t('todo.node.elapsedTip', { created: relativeTime(node.createdAt), elapsed: elapsedText })"
          >
            {{ t('todo.node.elapsedShort', { val: elapsedCompact }) }}
          </span>
          <span
            class="text-[10px] text-c-placeholder"
            :title="t('todo.node.focusTip', { focus: focusText })"
          >
            {{ t('todo.node.focusShort', { val: focusCompact }) }}
          </span>
        </div>

        <div
          v-if="!compact || expanded"
          class="mt-1 flex flex-wrap items-center gap-x-2 gap-y-1 text-[11px] text-c-placeholder"
        >
          <button
            v-for="tag in tags"
            :key="tag"
            type="button"
            class="todo-tag"
            :title="t('todo.node.filterByTag', { tag })"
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
                : node.status === 'failed'
                  ? 'bg-rose-400/[0.12] text-rose-300'
                  : 'bg-c-fill text-c-muted'
            "
            :title="t('todo.node.closedAtTip', { status: closedLabel, time: relativeTime(closedAt) })"
          >
            {{ closedLabel }}
          </span>

          <button
            v-if="!isClosed"
            type="button"
            class="inline-flex items-center gap-1 rounded px-1 py-px transition-colors duration-150 hover:bg-c-fill"
            :class="overdue ? 'text-rose-300' : node.dueAt ? 'text-brand-300/90' : ''"
            :title="node.dueAt ? t('todo.node.dueEditTip', { due: dueLabel }) : t('todo.node.dueSetTip')"
            @click="startEditDue"
          >
            <el-icon :size="11"><Calendar /></el-icon>
            {{ node.dueAt ? dueLabel : t('todo.node.setDue') }}
          </button>

          <template v-if="shelf && !node.done && !isClosed">
            <span
              v-if="depth === 0 && idleDays >= 3"
              :class="idlePillClass"
              :title="t('todo.node.elapsedFullTip', { created: relativeTime(node.createdAt), until: t('todo.node.untilNow'), elapsed: elapsedText })"
            >
              {{ t('todo.age.idleDays', { days: idleDays }) }}
            </span>
            <span v-else>{{ relativeTime(node.createdAt) }}</span>
            <span
              v-if="hasFocusTime"
              class="text-c-secondary"
              :title="t('todo.node.focusTip', { focus: focusText })"
            >
              {{ t('todo.node.focusShort', { val: focusText }) }}
            </span>
          </template>
          <template v-else>
            <span>{{ relativeTime(node.createdAt) }}</span>
            <span
              class="text-c-secondary"
              :title="t('todo.node.elapsedFullTip', { created: relativeTime(node.createdAt), until: isClosed || node.done ? t('todo.node.untilEnd') : t('todo.node.untilNow'), elapsed: elapsedText })"
            >
              {{ t('todo.node.elapsedShort', { val: elapsedText }) }}
            </span>
            <span
              class="text-c-secondary"
              :title="t('todo.node.focusTip', { focus: focusText })"
            >
              {{ t('todo.node.focusShort', { val: focusText }) }}
            </span>
          </template>
          <span v-if="node.done && node.doneAt" class="text-emerald-400/80">
            {{ t('todo.node.doneAt', { time: relativeTime(node.doneAt) }) }}
          </span>
          <span v-if="activeChildren.length" class="font-mono">
            {{ t('todo.node.subCount', { count: activeChildren.length }) }}
          </span>
        </div>

        <!-- 截止日期：今天 / 明天 / 后天 一键，其余靠日历，或干脆没有日期 -->
        <div
          v-if="editingDue && (!compact || expanded)"
          class="todo-due"
          @keydown.esc="closeDuePanel"
        >
          <div class="todo-due-bar">
            <button
              v-for="p in duePresets"
              :key="p.key"
              type="button"
              class="todo-due-pill"
              :class="activePreset === p.key ? 'is-on' : ''"
              :title="t('todo.node.duePresetTip', { label: p.label })"
              @click="applyDuePreset(p.days)"
            >
              {{ p.label }}
            </button>

            <button
              type="button"
              class="todo-due-pill"
              :class="[pickingDate ? 'is-open' : '', dueFromCalendar ? 'is-on' : '']"
              :title="node.dueAt ? t('todo.node.pickDateCurrentTip', { due: dueLabel }) : t('todo.node.pickDateTip')"
              @click="togglePicker"
            >
              {{ t('todo.node.pickDate') }}
              <el-icon
                class="todo-due-caret"
                :class="pickingDate ? 'is-up' : ''"
                :size="10"
              >
                <ArrowDown />
              </el-icon>
            </button>

            <button
              type="button"
              class="todo-due-pill is-solid"
              :class="node.dueAt ? '' : 'is-idle'"
              :disabled="!node.dueAt"
              :title="node.dueAt ? t('todo.node.clearDueTip') : t('todo.node.noDueTip')"
              @click="clearDue"
            >
              {{ t('todo.node.clearDue') }}
            </button>
          </div>

          <!-- 日历：点格子即落盘，时分统一 23:59 -->
          <div v-if="pickingDate" class="todo-cal">
            <div class="todo-cal__head">
              <button
                type="button"
                class="todo-cal__nav"
                :disabled="!canPrevMonth"
                :title="t('todo.node.prevMonth')"
                @click="shiftMonth(-1)"
              >
                <el-icon :size="11"><ArrowLeft /></el-icon>
              </button>
              <span class="todo-cal__title">{{ calTitle }}</span>
              <button type="button" class="todo-cal__nav" :title="t('todo.node.nextMonth')" @click="shiftMonth(1)">
                <el-icon :size="11"><ArrowRight /></el-icon>
              </button>
            </div>

            <div class="todo-cal__week">
              <span v-for="(w, wi) in calWeek" :key="wi">{{ w }}</span>
            </div>

            <div class="todo-cal__grid">
              <button
                v-for="cell in calCells"
                :key="cell.key"
                type="button"
                class="todo-cal__day"
                :class="[
                  cell.inMonth ? '' : 'is-outside',
                  cell.today ? 'is-today' : '',
                  cell.selected ? 'is-selected' : '',
                ]"
                :disabled="cell.disabled"
                @click="pickDay(cell)"
              >
                {{ cell.day }}
              </button>
            </div>
          </div>
        </div>

        <!-- 内联加子任务 -->
        <div v-if="adding && (!compact || expanded)" class="todo-editor">
          <el-icon class="shrink-0 text-c-placeholder" :size="12"><ArrowRight /></el-icon>
          <input
            ref="subInputEl"
            v-model="subTitle"
            type="text"
            :placeholder="t('todo.node.subPlaceholder')"
            class="todo-inline-input"
            @keydown="(e) => { if (isPlainEnter(e)) { e.preventDefault(); submitSub() } else if (e.key === 'Escape') { cancelSub() } }"
          />
          <button type="button" class="todo-btn is-primary" @click="submitSub">{{ t('todo.composer.add') }}</button>
        </div>

        <!-- 备注预览（长文默认折叠） -->
        <div
          v-if="!editingNote && node.note && (!compact || expanded)"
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
              {{ noteExpanded ? t('common.collapse') : t('common.expand') }}
            </button>
          </div>
        </div>

        <!-- 内联编辑备注 -->
        <div v-if="editingNote && (!compact || expanded)" class="mt-2 space-y-1.5">
          <textarea
            v-model="noteDraft"
            rows="3"
            class="todo-textarea"
            :placeholder="t('todo.node.notePlaceholder')"
          />
          <div class="flex items-center justify-between gap-2">
            <span class="text-[10.5px]" :class="noteTooLong ? 'text-rose-400' : 'text-c-placeholder'">
              {{ t('todo.node.noteCount', { count: noteCount, max: MAX_NOTE }) }}<span v-if="noteTooLong">{{ t('todo.node.noteOverLimit') }}</span>
            </span>
            <div class="flex items-center gap-1.5">
              <button type="button" class="todo-btn" @click="cancelNote">{{ t('common.cancel') }}</button>
              <button
                type="button"
                class="todo-btn is-primary"
                :disabled="noteTooLong"
                @click="submitNote"
              >
                {{ t('common.save') }}
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- 操作区：悬停 / 聚焦时才浮出；紧凑态需展开才用 -->
      <div class="todo-actions" :class="compact && !expanded ? 'is-suppressed' : ''">
        <button
          type="button"
          class="todo-icon"
          :class="node.note ? 'text-brand-300' : ''"
          :title="node.note ? t('todo.node.editNote') : t('todo.node.addNote')"
          @click="startEditNote"
        >
          <el-icon :size="14"><EditPen /></el-icon>
        </button>
        <button
          v-if="!isClosed && !node.done"
          type="button"
          class="todo-icon"
          :title="t('todo.node.freezeTip')"
          @click="onFreeze"
        >
          <el-icon :size="14"><VideoPause /></el-icon>
        </button>
        <button
          v-if="!isClosed && !node.done"
          type="button"
          class="todo-icon"
          :title="t('todo.node.dropTip')"
          @click="onDropTask"
        >
          <el-icon :size="14"><CircleClose /></el-icon>
        </button>
        <button
          v-if="isClosed"
          type="button"
          class="todo-icon is-restore"
          :title="t('todo.node.restoreTip')"
          @click="onRestore"
        >
          <el-icon :size="14"><RefreshLeft /></el-icon>
        </button>
        <button
          type="button"
          class="todo-icon is-danger"
          :title="t('todo.node.deleteTip')"
          @click="onRemove"
        >
          <el-icon :size="14"><Delete /></el-icon>
        </button>
      </div>
    </div>

    <!-- 子孙（递归）：紧凑态随卡片展开才显示，子节点保持一致形态 -->
    <TransitionGroup
      v-if="activeChildren.length && (!compact || expanded)"
      name="todo"
      tag="div"
      class="todo-children"
    >
      <TodoNode
        v-for="(child, ci) in activeChildren"
        :key="child.id"
        :node="child"
        :index="ci"
        :depth="depth + 1"
        :draggable-enabled="draggableEnabled"
        :dragging-id="draggingId"
        :drop-hint="dropHint"
        :highlight="highlight"
        :ancestor-titles="childAncestorTitles"
        :compact="compact"
        :shelf="shelf"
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
        @tag="(t) => emit('tag', t)"
        @drag-start="(id) => emit('drag-start', id)"
        @drag-hint="(p) => emit('drag-hint', p)"
        @drag-drop="(p) => emit('drag-drop', p)"
        @drag-end="() => emit('drag-end')"
        @priority="(p) => emit('priority', p)"
      />
    </TransitionGroup>

    <!-- 已完成子任务：默认折叠，展开后可取消勾选恢复为在办 -->
    <div v-if="doneChildren.length && (!compact || expanded)" class="todo-subdone">
      <button
        type="button"
        class="todo-subdone-toggle"
        :title="showDoneChildren ? t('todo.node.doneSubHideTip') : t('todo.node.doneSubShowTip')"
        @click="showDoneChildren = !showDoneChildren"
      >
        <el-icon
          :size="11"
          class="transition-transform duration-200"
          :class="showDoneChildren ? 'rotate-90' : ''"
        >
          <ArrowRight />
        </el-icon>
        {{ t('todo.node.doneSubTitle') }}
        <span class="todo-subdone-count font-mono tabular-nums">{{ doneChildren.length }}</span>
      </button>

      <TransitionGroup v-if="showDoneChildren" name="todo" tag="div" class="todo-subdone-list">
        <TodoNode
          v-for="(child, ci) in doneChildren"
          :key="child.id"
          :node="child"
          :index="ci"
          :depth="depth + 1"
          :draggable-enabled="false"
          :dragging-id="null"
          :drop-hint="null"
          :highlight="highlight"
          :ancestor-titles="childAncestorTitles"
          :compact="compact"
          :shelf="shelf"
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
          @tag="(t) => emit('tag', t)"
          @priority="(p) => emit('priority', p)"
        />
      </TransitionGroup>
    </div>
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

/* ----- 进行中 ----- */
/* 徽章：一颗会呼吸的点 + 「进行中」 + 剩余时间；点一下暂停 */
.todo-focus-pill {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  gap: 4px;
  border-radius: 999px;
  border: 1px solid rgb(var(--ac-brand-400) / 0.35);
  background: rgb(var(--ac-brand-400) / 0.12);
  padding: 0 6px;
  font-size: 10px;
  line-height: 15px;
  color: rgb(var(--ac-brand-300));
  transition:
    background-color 150ms ease,
    border-color 150ms ease,
    color 150ms ease;
}
.todo-focus-pill:hover {
  background: rgb(var(--ac-brand-400) / 0.22);
}
.todo-focus-pill.is-urgent {
  border-color: rgb(var(--ac-amber-400) / 0.4);
  background: rgb(var(--ac-amber-400) / 0.16);
  color: rgb(var(--ac-amber-300));
}
.todo-focus-pill.is-expired {
  border-color: rgb(var(--ac-rose-400) / 0.45);
  background: rgb(var(--ac-rose-400) / 0.16);
  color: rgb(var(--ac-rose-300));
}

.todo-focus-pill__dot {
  position: relative;
  height: 5px;
  width: 5px;
  border-radius: 999px;
  background: currentColor;
}
.todo-focus-pill__dot::after {
  content: '';
  position: absolute;
  inset: -2.5px;
  border-radius: 999px;
  border: 1px solid currentColor;
  opacity: 0.55;
  animation: todo-focus-wave 1.7s cubic-bezier(0.16, 1, 0.3, 1) infinite;
}
@keyframes todo-focus-wave {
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

/* 「开始」入口：默认只在悬停时浮出，避免每行都挂一个按钮 */
.todo-start {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  gap: 2px;
  border-radius: 999px;
  border: 1px solid transparent;
  padding: 0 5px;
  font-size: 10px;
  line-height: 15px;
  color: var(--c-placeholder);
  opacity: 0.45;
  transition:
    opacity 150ms cubic-bezier(0.16, 1, 0.3, 1),
    color 150ms ease,
    background-color 150ms ease,
    border-color 150ms ease;
}
.todo-row:hover .todo-start,
.todo-row:focus-within .todo-start {
  opacity: 1;
}
.todo-start:hover {
  border-color: rgb(var(--ac-brand-400) / 0.4);
  background: rgb(var(--ac-brand-400) / 0.12);
  color: rgb(var(--ac-brand-300));
}

/* 开始旁的两个图标（复制 / 加子任务）：与「开始」同款悬停显隐，保持标题行静态时干净 */
.todo-inline-action {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  height: 18px;
  width: 18px;
  border-radius: 5px;
  border: 1px solid transparent;
  color: var(--c-placeholder);
  opacity: 0.45;
  transition:
    opacity 150ms cubic-bezier(0.16, 1, 0.3, 1),
    color 150ms ease,
    background-color 150ms ease,
    border-color 150ms ease;
}
.todo-row:hover .todo-inline-action,
.todo-row:focus-within .todo-inline-action {
  opacity: 1;
}
.todo-inline-action:hover {
  border-color: rgb(var(--ac-brand-400) / 0.4);
  background: rgb(var(--ac-brand-400) / 0.12);
  color: rgb(var(--ac-brand-300));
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

/* ----- 截止日期：胶囊条 ----- */
.todo-due {
  margin-top: 8px;
}

/* 整条是一条浅底胶囊，内部按钮按需点亮（参考滴答式的一排快捷） */
.todo-due-bar {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  border-radius: 999px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-fill-faint);
  padding: 2px;
}

.todo-due-pill {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  border-radius: 999px;
  padding: 1px 10px;
  font-size: 11.5px;
  line-height: 18px;
  white-space: nowrap;
  color: var(--c-secondary);
  transition:
    background-color 140ms ease,
    color 140ms ease;
}
.todo-due-pill:hover:not(:disabled) {
  background: var(--c-fill);
  color: var(--c-strong);
}
.todo-due-pill.is-on {
  background: rgb(var(--ac-brand-400) / 0.18);
  color: rgb(var(--ac-brand-300));
}
.todo-due-pill.is-open {
  background: var(--c-fill);
  color: var(--c-strong);
}

/* 「没有日期」是这一排的落点动作，实心到底；当前本来就没日期时降为不可点的浅态 */
.todo-due-pill.is-solid {
  background: rgb(var(--ac-brand-400) / 0.92);
  color: #1a1206;
}
.todo-due-pill.is-solid:hover:not(:disabled) {
  background: rgb(var(--ac-brand-400));
  color: #1a1206;
}
.todo-due-pill.is-idle {
  background: var(--c-fill);
  color: var(--c-placeholder);
  cursor: default;
}

.todo-due-caret {
  transition: transform 160ms cubic-bezier(0.16, 1, 0.3, 1);
}
.todo-due-caret.is-up {
  transform: rotate(180deg);
}

/* ----- 截止日期：日历（内联展开，不做浮层，免得被列表裁切） ----- */
.todo-cal {
  margin-top: 7px;
  width: 250px;
  border-radius: 9px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface);
  padding: 7px 8px 8px;
  box-shadow: 0 14px 30px -20px rgb(0 0 0 / 0.6);
  animation: todo-fade-in 140ms cubic-bezier(0.16, 1, 0.3, 1) both;
}
.todo-cal__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 5px;
}
.todo-cal__title {
  font-size: 11.5px;
  font-weight: 500;
  color: var(--c-strong);
  font-variant-numeric: tabular-nums;
}
.todo-cal__nav {
  display: flex;
  height: 18px;
  width: 18px;
  align-items: center;
  justify-content: center;
  border-radius: 5px;
  color: var(--c-placeholder);
  transition:
    background-color 140ms ease,
    color 140ms ease;
}
.todo-cal__nav:hover:not(:disabled) {
  background: var(--c-fill);
  color: var(--c-strong);
}
.todo-cal__nav:disabled {
  opacity: 0.28;
  cursor: default;
}

.todo-cal__week,
.todo-cal__grid {
  display: grid;
  grid-template-columns: repeat(7, 1fr);
  gap: 1px;
}
.todo-cal__week {
  margin-bottom: 2px;
  font-size: 10px;
  text-align: center;
  color: var(--c-placeholder);
}
.todo-cal__day {
  height: 24px;
  border-radius: 5px;
  font-size: 11.5px;
  font-variant-numeric: tabular-nums;
  color: var(--c-secondary);
  transition:
    background-color 120ms ease,
    color 120ms ease;
}
.todo-cal__day:hover:not(:disabled) {
  background: var(--c-fill);
  color: var(--c-strong);
}
.todo-cal__day.is-outside {
  color: var(--c-placeholder);
  opacity: 0.55;
}
/* 今天用一圈细描边，与「已选中」的实心底区分开 */
.todo-cal__day.is-today {
  box-shadow: inset 0 0 0 1px rgb(var(--ac-brand-400) / 0.55);
  color: rgb(var(--ac-brand-300));
}
.todo-cal__day.is-selected {
  background: rgb(var(--ac-brand-400) / 0.92);
  color: #1a1206;
  font-weight: 500;
  box-shadow: none;
}
.todo-cal__day:disabled {
  opacity: 0.26;
  cursor: default;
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

/* ----- 子节点缩进 ----- */
.todo-children {
  position: relative;
  margin-left: 19px;
  padding-left: 6px;
  border-left: 1px solid var(--c-border-soft);
}

/* ----- 已完成子任务：跟在在办子节点后面，默认只露一行折叠入口 ----- */
.todo-subdone {
  margin-left: 19px;
  padding-left: 6px;
  border-left: 1px solid var(--c-border-soft);
}
.todo-subdone-toggle {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 6px;
  border-radius: 6px;
  padding: 3px 6px;
  font-size: 10.5px;
  color: var(--c-placeholder);
  transition:
    color 140ms ease,
    background-color 140ms ease;
}
.todo-subdone-toggle:hover {
  background: var(--c-fill-faint);
  color: var(--c-secondary);
}
.todo-subdone-count {
  border-radius: 3px;
  padding: 0 3px;
  color: rgb(var(--ac-emerald-300));
}
.todo-subdone-list {
  margin-top: 2px;
  opacity: 0.75;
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

/* ----- 紧凑态（看板卡片）----- */
/* 展开 / 收起详情：默认大半透明，悬停整行才实，避免每张卡都抢眼 */
.todo-expand {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  gap: 2px;
  margin-left: auto;
  border-radius: 4px;
  padding: 0 3px;
  font-size: 10px;
  color: var(--c-placeholder);
  opacity: 0.55;
  transition:
    opacity 140ms ease,
    color 140ms ease,
    background-color 140ms ease;
}
.todo-row:hover .todo-expand,
.todo-expand:focus-visible {
  opacity: 1;
}
.todo-expand:hover {
  background: var(--c-fill);
  color: var(--c-secondary);
}

/* 沉淀栏紧凑行与久置天数徽章 */
.todo-row.is-shelf {
  padding: 6px 8px 6px 11px;
  gap: 8px;
}
.todo-row.is-shelf .todo-title {
  font-size: 13px;
}
.todo-idle-pill {
  display: inline-flex;
  align-items: center;
  border-radius: 999px;
  padding: 0 6px;
  font-family: var(--wb-mono, monospace);
  font-size: 10px;
  line-height: 16px;
  font-variant-numeric: tabular-nums;
}
.todo-idle-pill.is-d3 {
  background: rgb(var(--ac-sky-300) / 0.12);
  color: rgb(var(--ac-sky-300));
}
.todo-idle-pill.is-d7 {
  background: rgb(var(--ac-amber-400) / 0.13);
  color: rgb(var(--ac-amber-300));
}
.todo-idle-pill.is-m1 {
  background: rgb(var(--ac-rose-400) / 0.12);
  color: rgb(var(--ac-rose-300));
}

/* 紧凑态未展开时不显示悬停操作区，卡片只留标题 / 优先级 / 截止 / 计时 */
.todo-actions.is-suppressed {
  display: none;
}
</style>

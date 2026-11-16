<script setup lang="ts">
/**
 * 看板卡片里的子任务清单（递归）。
 *
 * 为什么单独一个组件：Vue 单文件组件靠文件名自引用，递归只在这一层展开，
 * 看板卡片的模板才不会为了「子任务下面还有子任务」写三层 v-for。
 *
 * 口径与父卡片的「子任务 x/y」计数一致：只算 todo / done（封存的子树整体跳过），
 * 排序沿用 buildTree 的手动顺序，完成项淡化而不是藏起来——卡片还挂着，说明这批
 * 子任务的完成情况正是它的关键信息。
 *
 * 操作只往上抛（toggle / start / stop），刷新与报错统一由页面负责，避免这里
 * 再维护一套本地状态。
 */
import { ElIcon } from 'element-plus'
import { Timer, VideoPause, VideoPlay } from '@element-plus/icons-vue'
import { useTodoFocusStore } from '@/stores/todo-focus'
import { useNowTick } from '@/utils/now-tick'
import { dueCountdown, formatDueAt } from '@/utils/time'
import { focusRemainText, type TodoFocusProgress } from '@/utils/todo-focus'
import type { TodoTaskNode } from '@/types/todo'

defineOptions({ name: 'TodoBoardSubtasks' })

withDefaults(defineProps<{ nodes: TodoTaskNode[]; depth?: number }>(), { depth: 0 })

const emit = defineEmits<{
  (e: 'toggle', id: number): void
  (e: 'start', id: number): void
  (e: 'stop', id: number): void
}>()

const focusStore = useTodoFocusStore()
/** 截止倒计时用共享的 30 秒时钟；进行中进度读 store 的 1 秒时钟（与行内/侧栏同源） */
const now = useNowTick()

/** 只看 todo / done，封存子树不往下列 */
function visible(children: TodoTaskNode[]): TodoTaskNode[] {
  return children.filter((c) => c.status === 'todo' || c.status === 'done')
}

function focusOf(node: TodoTaskNode): TodoFocusProgress | null {
  if (node.done) return null
  return focusStore.sessionOf(node.id)?.progress ?? null
}

const TONE_CLASS: Record<string, string> = {
  overdue: 'bg-rose-300/[0.14] text-rose-300',
  urgent: 'bg-amber-300/[0.20] text-amber-300',
  soon: 'bg-amber-300/[0.10] text-amber-300',
  later: 'bg-c-fill text-c-muted',
}

function dueOf(node: TodoTaskNode): { text: string; cls: string; tip: string } | null {
  if (!node.dueAt || node.done) return null
  const cd = dueCountdown(node.dueAt, now.value)
  if (!cd) return null
  return { text: cd.text, cls: TONE_CLASS[cd.tone], tip: `截止 ${formatDueAt(node.dueAt)}` }
}
</script>

<template>
  <ul class="sub-list" :class="depth > 0 ? 'sub-list--nested' : ''">
    <li v-for="node in visible(nodes)" :key="node.id">
      <div class="sub-row" :class="node.done ? 'is-done' : ''">
        <button
          type="button"
          class="sub-check"
          :class="
            node.done
              ? 'border-emerald-300/60 bg-emerald-300/20 text-emerald-300'
              : 'border-c-border-strong text-transparent hover:border-emerald-300/60 hover:text-emerald-300/70'
          "
          :title="node.done ? '标记为未完成' : '标记完成'"
          @click="emit('toggle', node.id)"
        >
          <svg viewBox="0 0 16 16" class="h-[8px] w-[8px]" fill="none" aria-hidden="true">
            <path
              d="M3.6 8.4 6.4 11.2 12.4 4.8"
              stroke="currentColor"
              stroke-width="2.4"
              stroke-linecap="round"
              stroke-linejoin="round"
              class="sub-check__tick"
              :class="node.done ? 'is-on' : ''"
            />
          </svg>
        </button>

        <div class="min-w-0 flex-1">
          <p
            class="sub-title"
            :class="node.done ? 'text-c-placeholder line-through' : 'text-c-secondary'"
            :title="node.note || node.title"
          >
            {{ node.title }}
          </p>

          <div v-if="focusOf(node) || dueOf(node)" class="mt-1 flex flex-wrap items-center gap-1">
            <span
              v-if="focusOf(node)"
              class="sub-focus"
              :class="
                focusOf(node)!.expired ? 'is-expired' : focusOf(node)!.urgent ? 'is-urgent' : ''
              "
              :title="`进行中 · 计划剩余 ${focusRemainText(focusOf(node)!.remainSec)}`"
            >
              <span class="sub-focus__dot" aria-hidden="true" />
              {{ focusOf(node)!.expired ? '已到点' : focusRemainText(focusOf(node)!.remainSec) }}
            </span>
            <span
              v-if="dueOf(node)"
              class="inline-flex items-center gap-1 rounded px-1 py-px text-[9.5px] font-medium"
              :class="dueOf(node)!.cls"
              :title="dueOf(node)!.tip"
            >
              <el-icon :size="8"><Timer /></el-icon>
              {{ dueOf(node)!.text }}
            </span>
          </div>
        </div>

        <!-- 计时开关：进行中常显暂停键，其余悬停才浮出（与父卡片同一套） -->
        <button
          v-if="focusOf(node)"
          type="button"
          class="sub-btn text-brand-300"
          title="暂停计时"
          @click="emit('stop', node.id)"
        >
          <el-icon :size="11"><VideoPause /></el-icon>
        </button>
        <button
          v-else-if="!node.done"
          type="button"
          class="sub-btn sub-btn--hover"
          title="开始计时（进入进行中）"
          @click="emit('start', node.id)"
        >
          <el-icon :size="11"><VideoPlay /></el-icon>
        </button>
      </div>

      <TodoBoardSubtasks
        v-if="visible(node.children).length"
        :nodes="node.children"
        :depth="depth + 1"
        @toggle="emit('toggle', $event)"
        @start="emit('start', $event)"
        @stop="emit('stop', $event)"
      />
    </li>
  </ul>
</template>

<style scoped>
.sub-list {
  margin: 0;
  padding: 0;
  list-style: none;
}

/* 每层 12px：三层以上还有 30px 左右给标题，不至于挤成竖排 */
.sub-list--nested {
  margin-left: 6px;
  padding-left: 6px;
  border-left: 1px solid var(--c-border-soft);
}

.sub-row {
  display: flex;
  align-items: flex-start;
  gap: 5px;
  border-radius: 5px;
  padding: 2px 4px;
  transition: background-color 140ms ease;
}
.sub-row:hover {
  background: var(--c-fill-faint);
}

.sub-check {
  display: flex;
  height: 12px;
  width: 12px;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  margin-top: 3px;
  border-radius: 999px;
  border-width: 1px;
  transition:
    border-color 140ms ease,
    background-color 140ms ease,
    color 140ms ease;
}

/* 对勾描边（与新增页、父卡片同一个语言） */
.sub-check__tick {
  stroke-dasharray: 14;
  stroke-dashoffset: 14;
  transition: stroke-dashoffset 200ms cubic-bezier(0.16, 1, 0.3, 1);
}
.sub-check__tick.is-on {
  stroke-dashoffset: 0;
}

.sub-title {
  font-size: 11.5px;
  line-height: 1.42;
  word-break: break-word;
}

/* 小图标按钮：默认隐身，悬停整行时浮出（进行中的暂停键一直可见） */
.sub-btn {
  display: flex;
  height: 16px;
  width: 16px;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  margin-top: 1px;
  border-radius: 4px;
  color: var(--c-placeholder);
  transition:
    background-color 140ms ease,
    color 140ms ease,
    opacity 140ms ease;
}
.sub-btn--hover {
  opacity: 0;
}
.sub-row:hover .sub-btn--hover,
.sub-row:focus-within .sub-btn--hover {
  opacity: 1;
}
.sub-btn:hover {
  background: var(--c-fill);
  color: var(--c-strong);
}

/* 「进行中」标记：呼吸点 + 剩余时间，与父卡片、侧栏卡片同一套语言 */
.sub-focus {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  border-radius: 4px;
  border: 1px solid rgb(var(--ac-brand-400) / 0.35);
  background: rgb(var(--ac-brand-400) / 0.12);
  padding: 0 4px;
  font-size: 9.5px;
  line-height: 14px;
  font-variant-numeric: tabular-nums;
  color: rgb(var(--ac-brand-300));
}
.sub-focus.is-urgent {
  border-color: rgb(var(--ac-amber-400) / 0.4);
  background: rgb(var(--ac-amber-400) / 0.16);
  color: rgb(var(--ac-amber-300));
}
.sub-focus.is-expired {
  border-color: rgb(var(--ac-rose-400) / 0.45);
  background: rgb(var(--ac-rose-400) / 0.16);
  color: rgb(var(--ac-rose-300));
}
.sub-focus__dot {
  position: relative;
  height: 4px;
  width: 4px;
  border-radius: 999px;
  background: currentColor;
}
.sub-focus__dot::after {
  content: '';
  position: absolute;
  inset: -2px;
  border-radius: 999px;
  border: 1px solid currentColor;
  opacity: 0.55;
  animation: sub-focus-wave 1.7s cubic-bezier(0.16, 1, 0.3, 1) infinite;
}
@keyframes sub-focus-wave {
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

@media (prefers-reduced-motion: reduce) {
  .sub-focus__dot::after {
    animation: none;
  }
  .sub-check__tick {
    transition: none;
  }
}
</style>

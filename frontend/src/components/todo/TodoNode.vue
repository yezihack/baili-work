<script setup lang="ts">
/**
 * 递归任务节点：自身引用自身渲染子任务，形成树。
 *
 * 每个节点展示：自定义勾选框、标题（完成则删除线 + 降透明度）、人性化创建时间、
 * 完成时间、可折叠的备注预览；操作区有「编辑备注」「加子任务」（内联输入框）
 * 与「删除」。勾选会级联子孙（后端实现）。备注按 Unicode 字符计数，上限 32K 字。
 *
 * 数据操作统一上抛给父组件（TodoView），由它调用 api/todo 并刷新，节点只管 UI 与事件。
 */
import { computed, ref } from 'vue'
import { ElIcon } from 'element-plus'
import { Check, Plus, Delete, ArrowRight, EditPen, Memo } from '@element-plus/icons-vue'
import type { TodoTaskNode } from '@/types/todo'
import { relativeTime } from '@/utils/time'

const MAX_NOTE = 32 * 1024
// 备注预览超过该字数时先折叠，避免 32K 长文把任务列表撑爆
const NOTE_PREVIEW_LIMIT = 240

const props = defineProps<{
  node: TodoTaskNode
  depth: number
}>()

const emit = defineEmits<{
  (e: 'toggle', id: number): void
  (e: 'add', payload: { parentId: number; title: string }): void
  (e: 'remove', id: number): void
  (e: 'note', payload: { id: number; note: string }): void
}>()

const adding = ref(false)
const subTitle = ref('')
const editingNote = ref(false)
const noteDraft = ref('')
const noteExpanded = ref(false)

// 按 Unicode 字符（rune）计数，与 Go 侧 len([]rune(note)) 的 32K 上限一致；
// 浏览器 maxlength 按 UTF-16 码元计数，遇到 emoji 等字符会比后端更早截断。
const noteCount = computed(() => Array.from(noteDraft.value).length)
const noteTooLong = computed(() => noteCount.value > MAX_NOTE)
const noteChars = computed(() => Array.from(props.node.note ?? ''))
const noteTruncated = computed(() => noteChars.value.length > NOTE_PREVIEW_LIMIT)
const notePreview = computed(() =>
  noteTruncated.value && !noteExpanded.value
    ? `${noteChars.value.slice(0, NOTE_PREVIEW_LIMIT).join('')}…`
    : (props.node.note ?? ''),
)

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

function startEditNote(): void {
  noteDraft.value = props.node.note ?? ''
  editingNote.value = true
  noteExpanded.value = false
}

function submitNote(): void {
  // 前端按 rune 校验，超限直接拒绝，避免用户白等一次后端报错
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
</script>

<template>
  <div class="todo-node">
    <div
      class="group flex items-start gap-2.5 rounded-lg px-2.5 py-2 transition-colors hover:bg-white/[0.03]"
      :class="{ 'opacity-55': node.done }"
    >
      <!-- 勾选框 -->
      <button
        type="button"
        class="mt-0.5 flex h-[18px] w-[18px] shrink-0 items-center justify-center rounded-[6px] border transition-all duration-200"
        :class="
          node.done
            ? 'border-emerald-400/70 bg-emerald-400/90 text-shell-950 shadow-[0_0_10px_-2px_rgba(52,211,153,0.6)]'
            : 'border-white/20 text-transparent hover:border-brand-400/70 hover:bg-brand-400/10'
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
          <span
            class="break-words text-[13.5px] leading-snug"
            :class="node.done ? 'text-slate-400 line-through decoration-white/20' : 'text-slate-100'"
          >
            {{ node.title }}
          </span>
        </div>
        <div class="mt-0.5 flex flex-wrap items-center gap-x-2.5 gap-y-0.5 text-[11px] text-slate-500">
          <span>{{ relativeTime(node.createdAt) }}</span>
          <span v-if="node.done && node.doneAt" class="text-emerald-400/80">
            完成于 {{ relativeTime(node.doneAt) }}
          </span>
          <span
            v-if="node.children.length"
            class="rounded-full bg-white/[0.05] px-1.5 py-px text-[10.5px] text-slate-400"
          >
            {{ node.children.length }} 子项
          </span>
        </div>

        <!-- 内联加子任务 -->
        <div v-if="adding" class="mt-2 flex items-center gap-2">
          <el-icon class="shrink-0 text-slate-500" :size="14"><ArrowRight /></el-icon>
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
          class="mt-1.5 flex items-start gap-1.5 rounded-md bg-white/[0.03] px-2 py-1.5 text-[12px] text-slate-400"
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
            <span class="text-[11px]" :class="noteTooLong ? 'text-rose-400' : 'text-slate-500'">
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
    <div v-if="node.children.length" class="ml-[14px] border-l border-white/[0.06] pl-1">
      <TodoNode
        v-for="child in node.children"
        :key="child.id"
        :node="child"
        :depth="depth + 1"
        @toggle="(id) => emit('toggle', id)"
        @add="(p) => emit('add', p)"
        @remove="(id) => emit('remove', id)"
        @note="(p) => emit('note', p)"
      />
    </div>
  </div>
</template>

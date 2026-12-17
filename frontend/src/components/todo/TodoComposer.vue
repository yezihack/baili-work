<script setup lang="ts">
/**
 * 快速录入条（TODO 的主要输入面）。
 *
 * 交互要点：
 *   - 边输入边解析，解析结果以 chip 形式即时回显（截止时刻 / 标签 / 优先级），
 *     用户能看见「系统怎么理解这句话」，而不是盲盒提交。
 *   - ⏎ 提交、Esc 清空；空输入时把 👉 提示语放在底栏，不额外占高度。
 *   - 三个优先级圆点可手动覆盖解析结果，再点一次取消覆盖（回到自动）。
 *
 * 视觉：常驻 1px 细边，聚焦时只把边染成品牌色 + 极淡内发光，不加阴影。
 */
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { ElIcon } from 'element-plus'
import { Clock } from '@element-plus/icons-vue'
import { useI18n } from '@/i18n'
import { useDraftsStore } from '@/stores/drafts'
import { isPlainEnter } from '@/utils/ime'
import { formatDueAt } from '@/utils/time'
import { parseQuickAdd } from '@/utils/todo-nlp'
import { composeTitle } from '@/utils/todo-tags'
import { DEFAULT_PRIORITY, getTodoPriorities, priorityMeta } from '@/utils/todo-priority'
import type { TodoPriority } from '@/types/todo'

const { t } = useI18n()
const priorities = computed(() => getTodoPriorities())

const props = defineProps<{ busy?: boolean }>()
const emit = defineEmits<{
  (e: 'submit', payload: { title: string; dueAt: number; priority: TodoPriority }): void
}>()

const drafts = useDraftsStore()
const text = ref(drafts.todoFilter?.composerDraft ?? '')
const inputEl = ref<HTMLInputElement | null>(null)
const override = ref<TodoPriority | null>(null)
/** 提交后 320ms 的确认反馈：录入条底边扫过一条品牌色细线 */
const sending = ref(false)
let sendTimer: number | undefined

watch(text, (val) => {
  if (drafts.todoFilter) {
    drafts.todoFilter.composerDraft = val
  }
})

function onKeydown(event: KeyboardEvent): void {
  if (event.key === 'Escape') {
    text.value = ''
    return
  }
  if (isPlainEnter(event)) {
    event.preventDefault()
    submit()
  }
}

const parsed = computed(() => parseQuickAdd(text.value))
const parsedDueLabel = computed(() =>
  parsed.value.dueAt > 0 ? formatDueAt(parsed.value.dueAt) : parsed.value.hint,
)
const priority = computed<TodoPriority>(() => override.value ?? parsed.value.priority ?? DEFAULT_PRIORITY)
const meta = computed(() => priorityMeta(priority.value))
const canSubmit = computed(() => parsed.value.title.length > 0 && !props.busy)
const hasChips = computed(
  () => Boolean(parsed.value.hint || parsed.value.tags.length || parsed.value.priority || override.value),
)

function toggleOverride(level: TodoPriority): void {
  override.value = override.value === level ? null : level
}

function submit(): void {
  if (!canSubmit.value) return
  emit('submit', {
    title: composeTitle(parsed.value.title, parsed.value.tags),
    dueAt: parsed.value.dueAt,
    priority: priority.value,
  })
  text.value = ''
  override.value = null
  inputEl.value?.focus()

  // 提交是这一页最高频的动作：用一条扫过底边的细线作为「收到了」的回执，
  // 不弹 toast、不占布局；连按 ⏎ 时只重播这一下。
  sending.value = true
  if (sendTimer) window.clearTimeout(sendTimer)
  sendTimer = window.setTimeout(() => (sending.value = false), 340)
}

onBeforeUnmount(() => {
  if (sendTimer) window.clearTimeout(sendTimer)
})

function focus(): void {
  inputEl.value?.focus()
}

/** 看板列头「+」：把该列优先级预填到录入条并聚焦，省去再点一次圆点 */
function focusWithPriority(level: TodoPriority): void {
  override.value = level
  inputEl.value?.focus()
}

defineExpose({ focus, focusWithPriority })
</script>

<template>
  <div
    class="todo-composer group/composer relative shrink-0 overflow-hidden rounded-xl border border-c-border bg-c-surface-2 shadow-card transition-[border-color,box-shadow] duration-150 focus-within:border-brand-400/55 focus-within:ring-1 focus-within:ring-brand-400/20"
    :class="sending ? 'is-sending' : ''"
  >
    <div class="relative flex items-center gap-2.5 px-3.5 py-2.5">
      <span class="select-none font-mono text-[13px] leading-none text-brand-400/75">▸</span>
      <input
        ref="inputEl"
        v-model="text"
        type="text"
        spellcheck="false"
        :placeholder="t('todo.composer.placeholder')"
        class="min-w-0 flex-1 bg-transparent text-[13.5px] leading-normal text-c-strong outline-none placeholder:text-c-placeholder"
        @keydown="onKeydown"
      />
      <span
        class="hidden shrink-0 items-center gap-1 font-mono text-[10px] text-c-placeholder sm:flex"
        aria-hidden="true"
      >
        <kbd class="rounded border border-c-border-soft px-1 py-px">⏎</kbd>
      </span>
      <button
        type="button"
        class="shrink-0 rounded-md px-2.5 py-1 text-[12px] font-medium transition-all duration-150"
        :class="
          canSubmit
            ? 'bg-brand-400 text-shell-950 hover:bg-brand-300'
            : 'bg-c-fill text-c-placeholder'
        "
        :disabled="!canSubmit"
        @click="submit"
      >
        {{ t('todo.composer.add') }}
      </button>
    </div>

    <!-- 解析回显栏：三个优先级圆点常驻，其余 chip 随解析结果出现 -->
    <div
      class="relative flex flex-wrap items-center gap-x-2 gap-y-1 border-t border-c-border-soft/70 px-3.5 py-1.5"
    >
      <div class="flex items-center gap-1">
        <button
          v-for="p in priorities"
          :key="p.value"
          type="button"
          class="h-2 w-2 rounded-full transition-all duration-150"
          :class="[p.dot, priority === p.value ? 'scale-125 opacity-100' : 'opacity-30 hover:opacity-70']"
          :title="`${p.label} · ${p.hint}`"
          @click="toggleOverride(p.value)"
        />
        <span class="ml-1 text-[10.5px]" :class="meta.text">{{ meta.label }}</span>
      </div>

      <template v-if="hasChips">
        <span v-if="parsedDueLabel" class="todo-chip todo-chip--due">
          <el-icon :size="10"><Clock /></el-icon>
          {{ parsedDueLabel }}
        </span>
        <span v-for="tag in parsed.tags" :key="tag" class="todo-chip todo-chip--tag">#{{ tag }}</span>
        <span class="text-[10.5px] text-c-placeholder">
          {{ t('todo.composer.saveAs', { title: parsed.title || '…' }) }}
        </span>
      </template>
      <span v-else class="text-[10.5px] text-c-placeholder">
        {{ t('todo.composer.syntaxHint') }}
      </span>
    </div>
  </div>
</template>

<style scoped>
/* 提交回执：底边一条品牌色细线扫过去，只动 transform / opacity */
.todo-composer::after {
  content: '';
  position: absolute;
  right: 0;
  bottom: 0;
  left: 0;
  height: 1px;
  background: linear-gradient(
    90deg,
    transparent,
    rgb(var(--ac-brand-400) / 0.85),
    transparent
  );
  opacity: 0;
  transform: scaleX(0);
  pointer-events: none;
}
.todo-composer.is-sending::after {
  animation: composer-send 340ms cubic-bezier(0.16, 1, 0.3, 1);
}
@keyframes composer-send {
  0% {
    opacity: 0.9;
    transform: scaleX(0);
  }
  55% {
    opacity: 0.9;
    transform: scaleX(1);
  }
  100% {
    opacity: 0;
    transform: scaleX(1);
  }
}
@media (prefers-reduced-motion: reduce) {
  .todo-composer.is-sending::after {
    animation: none;
  }
}

.todo-chip {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  border-radius: 999px;
  padding: 1px 7px;
  font-size: 10.5px;
  line-height: 16px;
}
.todo-chip--due {
  background: rgb(var(--ac-amber-400) / 0.12);
  color: rgb(var(--ac-amber-300));
}
.todo-chip--tag {
  background: rgb(var(--ac-sky-300) / 0.12);
  color: rgb(var(--ac-sky-300));
}
</style>

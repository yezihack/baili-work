<script setup lang="ts">
/**
 * 到点确认弹窗：进行中的任务计划时间用完后，问用户「这条到底完成没有」。
 *
 * 四个出口覆盖真实场景：
 *   - 标记完成：状态转 done（级联子任务，与勾选完成一致）；
 *   - 追加 10 / 30 分钟：接着倒计时，下一秒的进度从 0 继续往上走；
 *   - 标记失败：状态转 failed，不计入完成度，可在「已失败」里恢复。
 * 右上角 × 或「稍后再说」只是先不表态，任务会停在「已到点」状态（卡片和行内都会提示）。
 *
 * 只有左侧那张常驻卡片会挂这个弹窗，因此任何页面下都能弹出。
 */
import { computed, ref, watch } from 'vue'
import { ElIcon } from 'element-plus'
import { AlarmClock } from '@element-plus/icons-vue'
import TodoFocusBar from '@/components/todo/TodoFocusBar.vue'
import { useTodoFocusStore } from '@/stores/todo-focus'
import { FOCUS_EXTEND_OPTIONS, focusElapsedText, focusSpanText } from '@/utils/todo-focus'

const store = useTodoFocusStore()
const busy = ref(false)

const session = computed(() => store.promptSession)
const open = computed(() => Boolean(session.value))

// 换了一条任务就解除忙碌态，免得上一轮的 loading 卡在按钮上
watch(open, (v) => {
  if (!v) busy.value = false
})

async function run(fn: () => Promise<unknown>): Promise<void> {
  if (busy.value) return
  busy.value = true
  try {
    await fn()
    store.dismissPrompt()
  } finally {
    busy.value = false
  }
}

function onFinish(): void {
  const id = session.value?.task.id
  if (id === undefined) return
  void run(() => store.finish(id))
}

function onExtend(sec: number): void {
  const id = session.value?.task.id
  if (id === undefined) return
  void run(() => store.extend(id, sec))
}

function onFail(): void {
  const id = session.value?.task.id
  if (id === undefined) return
  void run(() => store.fail(id))
}
</script>

<template>
  <Teleport to="body">
    <Transition name="focus-prompt">
      <div
        v-if="session"
        class="fixed inset-0 z-[2600] flex items-center justify-center p-4"
        role="dialog"
        aria-modal="true"
        aria-label="任务时间到"
      >
        <div class="focus-prompt__mask absolute inset-0" @click="store.dismissPrompt()" />

        <div class="focus-prompt__card relative w-full max-w-[420px]">
          <header class="flex items-start gap-2.5">
            <span class="focus-prompt__badge">
              <el-icon :size="13"><AlarmClock /></el-icon>
            </span>
            <div class="min-w-0 flex-1">
              <p class="text-[10px] uppercase tracking-[0.14em] text-c-placeholder">进行中 · 时间到</p>
              <h2 class="mt-0.5 break-words text-[14.5px] font-semibold leading-snug text-c-strong">
                {{ session.task.title }}
              </h2>
              <p class="mt-1 text-[11px] text-c-muted">
                计划 {{ focusSpanText(session.task.focusSec) }} · 已用
                {{ focusElapsedText(session.progress.elapsedSec) }}
              </p>
            </div>
            <button type="button" class="focus-prompt__close" title="稍后再说" @click="store.dismissPrompt()">
              ×
            </button>
          </header>

          <div class="mt-3.5">
            <TodoFocusBar :percent="100" size="lg" expired />
          </div>

          <p class="mt-3 text-[12px] leading-relaxed text-c-secondary">
            计划时间已经用完，这条任务完成了吗？没完成可以追加时间接着做，或者标记为失败。
          </p>

          <div class="mt-4 flex flex-col gap-1.5">
            <button type="button" class="focus-btn is-primary" :disabled="busy" @click="onFinish">
              标记完成
            </button>
            <div class="grid grid-cols-2 gap-1.5">
              <button
                v-for="opt in FOCUS_EXTEND_OPTIONS"
                :key="opt.sec"
                type="button"
                class="focus-btn"
                :disabled="busy"
                @click="onExtend(opt.sec)"
              >
                {{ opt.label }}
              </button>
            </div>
            <button type="button" class="focus-btn is-danger" :disabled="busy" @click="onFail">
              标记失败
            </button>
          </div>

          <button
            type="button"
            class="mt-2.5 w-full rounded-md py-1 text-[11px] text-c-placeholder transition-colors hover:text-c-secondary"
            @click="store.dismissPrompt()"
          >
            稍后再说
          </button>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<style scoped>
.focus-prompt__mask {
  background: rgb(0 0 0 / 0.45);
  backdrop-filter: blur(2px);
}

.focus-prompt__card {
  border-radius: 12px;
  border: 1px solid var(--c-border);
  background: var(--c-elevated);
  padding: 14px 16px 12px;
  box-shadow:
    0 24px 60px -24px rgb(0 0 0 / 0.7),
    0 0 0 1px rgb(var(--ac-rose-400) / 0.14);
}

.focus-prompt__badge {
  display: grid;
  height: 26px;
  width: 26px;
  flex-shrink: 0;
  place-items: center;
  border-radius: 8px;
  background: rgb(var(--ac-rose-400) / 0.14);
  color: rgb(var(--ac-rose-300));
  animation: focus-badge-pulse 1.8s ease-in-out infinite;
}
@keyframes focus-badge-pulse {
  0%,
  100% {
    box-shadow: 0 0 0 0 rgb(var(--ac-rose-400) / 0.34);
  }
  55% {
    box-shadow: 0 0 0 6px rgb(var(--ac-rose-400) / 0);
  }
}

.focus-prompt__close {
  flex-shrink: 0;
  height: 20px;
  width: 20px;
  border-radius: 5px;
  font-size: 15px;
  line-height: 1;
  color: var(--c-placeholder);
  transition:
    background-color 140ms ease,
    color 140ms ease;
}
.focus-prompt__close:hover {
  background: var(--c-fill);
  color: var(--c-strong);
}

.focus-btn {
  width: 100%;
  border-radius: 7px;
  border: 1px solid var(--c-border);
  padding: 6px 10px;
  font-size: 12.5px;
  color: var(--c-secondary);
  transition:
    background-color 150ms cubic-bezier(0.16, 1, 0.3, 1),
    border-color 150ms cubic-bezier(0.16, 1, 0.3, 1),
    color 150ms ease,
    transform 150ms cubic-bezier(0.16, 1, 0.3, 1);
}
.focus-btn:hover:not(:disabled) {
  background: var(--c-fill);
  color: var(--c-strong);
  transform: translateY(-1px);
}
.focus-btn:disabled {
  opacity: 0.55;
  cursor: not-allowed;
  transform: none;
}
.focus-btn.is-primary {
  border-color: rgb(var(--ac-emerald-400) / 0.5);
  background: rgb(var(--ac-emerald-400) / 0.9);
  color: #04150f;
  font-weight: 500;
}
.focus-btn.is-primary:hover:not(:disabled) {
  background: rgb(var(--ac-emerald-400));
  color: #04150f;
}
.focus-btn.is-danger {
  border-color: transparent;
  color: rgb(var(--ac-rose-300));
}
.focus-btn.is-danger:hover:not(:disabled) {
  border-color: rgb(var(--ac-rose-400) / 0.4);
  background: rgb(var(--ac-rose-400) / 0.12);
  color: rgb(var(--ac-rose-300));
}

/* 入场：整体轻推 + 淡入，遮罩单独淡入，避免「整块闪现」 */
.focus-prompt-enter-active,
.focus-prompt-leave-active {
  transition: opacity 180ms cubic-bezier(0.16, 1, 0.3, 1);
}
.focus-prompt-enter-active .focus-prompt__card,
.focus-prompt-leave-active .focus-prompt__card {
  transition: transform 200ms cubic-bezier(0.16, 1, 0.3, 1);
}
.focus-prompt-enter-from,
.focus-prompt-leave-to {
  opacity: 0;
}
.focus-prompt-enter-from .focus-prompt__card,
.focus-prompt-leave-to .focus-prompt__card {
  transform: translateY(6px) scale(0.985);
}

@media (prefers-reduced-motion: reduce) {
  .focus-prompt__badge {
    animation: none;
  }
  .focus-prompt-enter-active,
  .focus-prompt-leave-active,
  .focus-prompt-enter-active .focus-prompt__card,
  .focus-prompt-leave-active .focus-prompt__card {
    transition: none;
  }
}
</style>

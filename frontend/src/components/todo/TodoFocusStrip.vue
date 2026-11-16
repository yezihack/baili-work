<script setup lang="ts">
/**
 * 新增页顶部的「进行中」横条：把正在计时的任务铺成一条大号进度条。
 *
 * 与左侧卡片分工：
 *   - 左侧卡片是常驻的「现在在做什么」，横向极简，跨页面可见；
 *   - 这条是页面内的主视角，进度条更宽更长，百分比和倒计时字号更大，
 *     点「完成 / 追加 10 分钟」都不用去翻任务行。
 * 两个地方读同一份 store 状态（1 秒时钟），所以数字永远一致。
 */
import { computed } from 'vue'
import { ElIcon } from 'element-plus'
import { AlarmClock } from '@element-plus/icons-vue'
import TodoFocusBar from '@/components/todo/TodoFocusBar.vue'
import { useTodoFocusStore } from '@/stores/todo-focus'
import { focusRemainText, focusSpanText } from '@/utils/todo-focus'

const store = useTodoFocusStore()
const sessions = computed(() => store.sessions)

function onFinish(id: number): void {
  void store.finish(id)
}

function onExtend(id: number): void {
  void store.extend(id, 10 * 60)
}

function onStop(id: number): void {
  void store.stop(id)
}
</script>

<template>
  <section v-if="sessions.length" class="focus-strip wb-panel shrink-0">
    <header class="focus-strip__head">
      <span class="focus-strip__pulse" :class="store.expiredCount ? 'is-alert' : ''" aria-hidden="true" />
      <span class="text-[11px] font-medium text-c-secondary">进行中</span>
      <span class="focus-strip__count">{{ sessions.length }}</span>
      <span class="ml-auto text-[10.5px] text-c-placeholder">
        到点会弹窗确认完成 / 追加时间 / 标记失败
      </span>
    </header>

    <ul class="mt-1.5 space-y-1.5">
      <li
        v-for="s in sessions"
        :key="s.task.id"
        class="focus-strip__row"
        :class="s.progress.expired ? 'is-expired' : s.progress.urgent ? 'is-urgent' : ''"
      >
        <div class="flex min-w-0 items-center gap-2">
          <el-icon
            :size="12"
            class="shrink-0"
            :class="s.progress.expired ? 'text-rose-300' : 'text-brand-300'"
          >
            <AlarmClock />
          </el-icon>
          <span class="min-w-0 flex-1 truncate text-[12.5px] text-c-strong" :title="s.task.title">
            {{ s.task.title }}
          </span>
          <span class="focus-strip__pct">{{ Math.floor(s.progress.percent) }}%</span>
          <span class="focus-strip__remain">
            {{ s.progress.expired ? '时间到' : focusRemainText(s.progress.remainSec) }}
          </span>
        </div>

        <div class="mt-1.5 flex items-center gap-2">
          <TodoFocusBar
            class="min-w-0 flex-1"
            :percent="s.progress.percent"
            size="lg"
            :expired="s.progress.expired"
            :urgent="s.progress.urgent"
          />
          <div class="flex shrink-0 items-center gap-1">
            <button type="button" class="focus-chip is-primary" @click="onFinish(s.task.id)">完成</button>
            <button type="button" class="focus-chip" @click="onExtend(s.task.id)">+10 分钟</button>
            <button type="button" class="focus-chip" @click="onStop(s.task.id)">暂停</button>
          </div>
        </div>

        <p class="mt-1 text-[10px] text-c-placeholder">
          计划 {{ focusSpanText(s.task.focusSec) }} ·
          {{ s.progress.expired ? '计划时间已用完，等待确认' : `剩余 ${focusRemainText(s.progress.remainSec)}` }}
        </p>
      </li>
    </ul>
  </section>
</template>

<style scoped>
.focus-strip {
  padding: 9px 11px 10px;
}

.focus-strip__head {
  display: flex;
  align-items: center;
  gap: 6px;
}

.focus-strip__pulse {
  position: relative;
  height: 6px;
  width: 6px;
  flex-shrink: 0;
  border-radius: 999px;
  background: rgb(var(--ac-brand-400));
  box-shadow: 0 0 8px 0 rgb(var(--ac-brand-400) / 0.7);
}
.focus-strip__pulse::after {
  content: '';
  position: absolute;
  inset: -3px;
  border-radius: 999px;
  border: 1px solid rgb(var(--ac-brand-400) / 0.55);
  animation: focus-strip-wave 1.8s cubic-bezier(0.16, 1, 0.3, 1) infinite;
}
.focus-strip__pulse.is-alert {
  background: rgb(var(--ac-rose-400));
  box-shadow: 0 0 8px 0 rgb(var(--ac-rose-400) / 0.8);
}
.focus-strip__pulse.is-alert::after {
  border-color: rgb(var(--ac-rose-400) / 0.6);
  animation-duration: 1.1s;
}
@keyframes focus-strip-wave {
  0% {
    opacity: 0.85;
    transform: scale(0.6);
  }
  70%,
  100% {
    opacity: 0;
    transform: scale(1.7);
  }
}

.focus-strip__count {
  border-radius: 999px;
  background: rgb(var(--ac-brand-400) / 0.16);
  padding: 0 5px;
  font-family: var(--wb-mono, monospace);
  font-size: 9.5px;
  line-height: 14px;
  color: rgb(var(--ac-brand-300));
}

.focus-strip__row {
  border-radius: 7px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-fill-faint);
  padding: 6px 8px 7px;
  transition:
    border-color 160ms cubic-bezier(0.16, 1, 0.3, 1),
    background-color 160ms cubic-bezier(0.16, 1, 0.3, 1);
}
.focus-strip__row.is-urgent {
  border-color: rgb(var(--ac-amber-400) / 0.3);
}
.focus-strip__row.is-expired {
  border-color: rgb(var(--ac-rose-400) / 0.4);
  background: rgb(var(--ac-rose-400) / 0.06);
}

.focus-strip__pct {
  font-family: var(--wb-mono, monospace);
  font-size: 13px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  color: var(--c-strong);
}
.is-expired .focus-strip__pct {
  color: rgb(var(--ac-rose-300));
}

.focus-strip__remain {
  min-width: 52px;
  text-align: right;
  font-family: var(--wb-mono, monospace);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
  color: var(--c-muted);
}
.is-expired .focus-strip__remain {
  color: rgb(var(--ac-rose-300));
}

.focus-chip {
  border-radius: 5px;
  border: 1px solid var(--c-border);
  padding: 1px 7px;
  font-size: 10.5px;
  line-height: 16px;
  color: var(--c-secondary);
  white-space: nowrap;
  transition:
    background-color 140ms ease,
    border-color 140ms ease,
    color 140ms ease;
}
.focus-chip:hover {
  background: var(--c-fill);
  color: var(--c-strong);
}
.focus-chip.is-primary {
  border-color: rgb(var(--ac-emerald-400) / 0.5);
  background: rgb(var(--ac-emerald-400) / 0.16);
  color: rgb(var(--ac-emerald-300));
}
.focus-chip.is-primary:hover {
  background: rgb(var(--ac-emerald-400) / 0.9);
  color: #04150f;
}

@media (prefers-reduced-motion: reduce) {
  .focus-strip__pulse::after {
    animation: none;
  }
}
</style>

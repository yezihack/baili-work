<script setup lang="ts">
/**
 * 左侧导航「进行中」列表：常驻在导航树下方，一条任务一行。
 *
 * 为什么要这么薄：侧边栏主要是导航，进行中只是「顺带看一眼」的信息，
 * 所以排版直接对齐导航项——同样 30px 行高、同样的左图标位和字号，
 * 让人扫一眼就知道「现在在跑哪几件事、还剩多久」，而不是在侧栏里塞一张大卡片。
 * 进度用贴在行底的一条 3px 细线表达（复用 TodoFocusBar 的高光扫过效果），
 * 百分比与计划时长收进 title 提示，不占行内宽度。
 *
 * 它同时是到点确认弹窗的宿主（常驻组件），保证在任意页面都能弹出来问一句。
 *
 * 数量策略：侧栏的空间属于导航，所以默认只显示前 3 条（超出部分给「展开全部」），
 * 整块还可以再折叠成一行标题。两个层级互不干扰：折叠管「要不要看」，展开管「看多少条」。
 * 没有进行中任务时整块不渲染，只在导航树下方留白，不再显示「暂无计时中的任务」空态；
 * 但组件本身仍常驻（弹窗宿主在其中），始终能弹出到点确认框。
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { ElIcon } from 'element-plus'
import { ArrowDown, CircleClose, Plus, Select, VideoPause } from '@element-plus/icons-vue'
import TodoFocusBar from '@/components/todo/TodoFocusBar.vue'
import TodoFocusPrompt from '@/components/todo/TodoFocusPrompt.vue'
import { useI18n } from '@/i18n'
import { useNavigationStore } from '@/stores/navigation'
import { useTabsStore } from '@/stores/tabs'
import { useTodoFocusStore } from '@/stores/todo-focus'
import { focusRemainText, focusSpanText } from '@/utils/todo-focus'

const props = defineProps<{ hidden?: boolean }>()
const { t } = useI18n()

const store = useTodoFocusStore()
const navStore = useNavigationStore()
const tabsStore = useTabsStore()

const sessions = computed(() => store.sessions)
/** 有任务到点未确认时，卡片头的点转成玫红并加快跳动 */
const alerting = computed(() => store.expiredCount > 0)

/** 未展开时最多显示几条（侧栏是导航区，列表不该把导航挤走） */
const COLLAPSED_LIMIT = 3
/** 整块折叠：只留一行标题，连列表容器一起收起 */
const collapsed = ref(false)
/** 列表内展开全部；只在超过上限时有意义 */
const expanded = ref(false)

const canExpand = computed(() => sessions.value.length > COLLAPSED_LIMIT)
const visibleSessions = computed(() =>
  expanded.value ? sessions.value : sessions.value.slice(0, COLLAPSED_LIMIT),
)

/** 任务变少（完成 / 暂停）后自动收回「全部」状态，避免残留一个无意义的展开态 */
watch(
  () => sessions.value.length,
  (n) => {
    if (n <= COLLAPSED_LIMIT) expanded.value = false
  },
)

function toggleCollapsed(): void {
  if (!sessions.value.length) return
  collapsed.value = !collapsed.value
}

function toggleExpanded(): void {
  expanded.value = !expanded.value
}

/** 点标题跳到 TODO 页面：这里只做「指路」，不在侧栏里编辑任务 */
function openTodoPage(): void {
  const node = navStore.findByViewKey('todo')
  if (!node) return
  tabsStore.openFromNode(node, navStore.parentOf(node.id)?.label)
}

function onFinish(id: number): void {
  void store.finish(id)
}

function onExtend(id: number): void {
  void store.extend(id, 10 * 60)
}

function onStop(id: number): void {
  void store.stop(id)
}

function onFail(id: number): void {
  void store.fail(id)
}

/** 悬停提示里带上进度与计划，行内只留倒计时 */
function rowHint(s: (typeof sessions.value)[number]): string {
  const pct = Math.floor(s.progress.percent)
  const plan = t('todo.focus.plan', { span: focusSpanText(s.task.focusSec) })
  const left = s.progress.expired
    ? t('todo.focus.expiredPending')
    : t('todo.focus.remain', { time: focusRemainText(s.progress.remainSec) })
  return `${s.task.title}\n${pct}% · ${plan} · ${left}`
}

onMounted(() => store.attach())
onBeforeUnmount(() => store.detach())
</script>

<template>
  <!-- 无进行中任务或侧栏折叠时隐藏卡片；弹窗宿主置于外层保持常驻 -->
  <section v-if="sessions.length && !props.hidden" class="focus-dock" :aria-label="t('todo.focus.dockAria')">
    <header
      class="focus-dock__head"
      :class="{ 'is-toggleable': sessions.length }"
      @click="toggleCollapsed"
    >
      <span class="focus-dock__pulse" :class="alerting ? 'is-alert' : ''" aria-hidden="true" />
      <span class="focus-dock__label">{{ t('todo.focus.label') }}</span>
      <span v-if="sessions.length" class="focus-dock__count" :class="alerting ? 'is-alert' : ''">
        {{ sessions.length }}
      </span>
      <button
        v-if="sessions.length"
        type="button"
        class="focus-dock__more"
        :title="t('todo.focus.openTodoTip')"
        @click.stop="openTodoPage"
      >
        {{ t('todo.focus.viewAll') }}
      </button>
      <span
        v-if="sessions.length"
        class="focus-dock__chev"
        :class="{ 'is-folded': collapsed }"
        aria-hidden="true"
      >
        <el-icon :size="11"><ArrowDown /></el-icon>
      </span>
    </header>

    <el-collapse-transition>
      <div v-show="!collapsed" class="focus-dock__body">
        <ul class="focus-dock__list">
          <li
            v-for="s in visibleSessions"
            :key="s.task.id"
            class="focus-row"
            :class="s.progress.expired ? 'is-expired' : s.progress.urgent ? 'is-urgent' : ''"
            :title="rowHint(s)"
          >
            <span class="focus-row__dot" aria-hidden="true" />
            <button
              type="button"
              class="focus-row__title"
              :title="t('todo.focus.rowTitleTip', { title: s.task.title })"
              @click="openTodoPage"
            >
              {{ s.task.title }}
            </button>
            <span class="focus-row__time">
              {{ s.progress.expired ? t('todo.focus.timeUp') : focusRemainText(s.progress.remainSec) }}
            </span>

            <!-- 操作区：悬停浮出，盖在时间上面，不额外占行高 -->
            <div class="focus-row__acts">
              <button
                type="button"
                class="focus-act is-primary"
                :title="t('todo.focus.markDone')"
                @click="onFinish(s.task.id)"
              >
                <el-icon :size="11"><Select /></el-icon>
              </button>
              <button
                type="button"
                class="focus-act"
                :title="t('todo.focus.extend10m')"
                @click="onExtend(s.task.id)"
              >
                <el-icon :size="11"><Plus /></el-icon>
              </button>
              <button type="button" class="focus-act" :title="t('todo.focus.pauseTimer')" @click="onStop(s.task.id)">
                <el-icon :size="11"><VideoPause /></el-icon>
              </button>
              <button
                type="button"
                class="focus-act is-danger"
                :title="t('todo.focus.markFailedTip')"
                @click="onFail(s.task.id)"
              >
                <el-icon :size="11"><CircleClose /></el-icon>
              </button>
            </div>

            <TodoFocusBar
              class="focus-row__bar"
              size="sm"
              :percent="s.progress.percent"
              :expired="s.progress.expired"
              :urgent="s.progress.urgent"
            />
          </li>
        </ul>

        <!-- 超过 3 条才出现：展开后看全部，收回来仍保留在侧栏内滚动 -->
        <button
          v-if="canExpand"
          type="button"
          class="focus-dock__expand"
          @click="toggleExpanded"
        >
          <span>{{ expanded ? t('todo.focus.showTop3') : t('todo.focus.expandAll', { count: sessions.length }) }}</span>
          <el-icon :size="10" class="focus-dock__expand-icon" :class="{ 'is-expanded': expanded }">
            <ArrowDown />
          </el-icon>
        </button>
      </div>
    </el-collapse-transition>
  </section>

  <!-- 到点确认弹窗的宿主：挂在常驻组件上，任何页面都能弹 -->
  <TodoFocusPrompt />
</template>

<style scoped>
/* 与导航树同一条视觉基线：都在 6px 外缩进里，行高 30px，圆角 6px */
.focus-dock {
  flex-shrink: 0;
  border-top: 1px solid var(--c-border-soft);
  padding: 5px 6px 8px;
}

.focus-dock__head {
  display: flex;
  align-items: center;
  gap: 6px;
  height: 22px;
  padding: 0 6px;
  border-radius: 5px;
  transition: background-color 140ms ease;
}
/* 有任务时整行可点：折叠 / 展开列表 */
.focus-dock__head.is-toggleable {
  cursor: pointer;
}
.focus-dock__head.is-toggleable:hover {
  background: var(--c-hover);
}

/* 头部的折叠指示：折叠时箭头转成「指向右侧」 */
.focus-dock__chev {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  color: var(--c-placeholder);
  transition:
    transform 180ms cubic-bezier(0.16, 1, 0.3, 1),
    color 140ms ease;
}
.focus-dock__chev.is-folded {
  transform: rotate(-90deg);
}
.focus-dock__head:hover .focus-dock__chev {
  color: var(--c-secondary);
}

.focus-dock__label {
  font-family: var(--wb-display, inherit);
  font-size: 11.5px;
  font-weight: 600;
  letter-spacing: 0.02em;
  color: var(--c-secondary);
}

.focus-dock__pulse {
  position: relative;
  height: 6px;
  width: 6px;
  flex-shrink: 0;
  border-radius: 999px;
  background: rgb(var(--ac-brand-400));
  box-shadow: 0 0 8px 0 rgb(var(--ac-brand-400) / 0.7);
}
.focus-dock__pulse::after {
  content: '';
  position: absolute;
  inset: -3px;
  border-radius: 999px;
  border: 1px solid rgb(var(--ac-brand-400) / 0.55);
  animation: focus-dot-wave 1.8s cubic-bezier(0.16, 1, 0.3, 1) infinite;
}
.focus-dock__pulse.is-alert {
  background: rgb(var(--ac-rose-400));
  box-shadow: 0 0 8px 0 rgb(var(--ac-rose-400) / 0.8);
}
.focus-dock__pulse.is-alert::after {
  border-color: rgb(var(--ac-rose-400) / 0.6);
  animation-duration: 1.1s;
}
@keyframes focus-dot-wave {
  0% {
    opacity: 0.85;
    transform: scale(0.6);
  }
  70% {
    opacity: 0;
    transform: scale(1.7);
  }
  100% {
    opacity: 0;
    transform: scale(1.7);
  }
}

.focus-dock__count {
  border-radius: 999px;
  background: rgb(var(--ac-brand-400) / 0.16);
  padding: 0 5px;
  font-family: var(--wb-mono, monospace);
  font-size: 9.5px;
  line-height: 14px;
  color: rgb(var(--ac-brand-300));
}
.focus-dock__count.is-alert {
  background: rgb(var(--ac-rose-400) / 0.18);
  color: rgb(var(--ac-rose-300));
}

.focus-dock__more {
  margin-left: auto;
  font-size: 10px;
  line-height: 22px;
  color: var(--c-placeholder);
  transition: color 140ms ease;
}
.focus-dock__more:hover {
  color: rgb(var(--ac-brand-300));
}

.focus-dock__list {
  display: flex;
  flex-direction: column;
  gap: 1px;
  max-height: 40vh;
  overflow-y: auto;
}

/* 「展开全部 / 只看前 3 条」：一行文字按钮，展开后列表才允许滚动 */
.focus-dock__expand {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 3px;
  width: 100%;
  height: 22px;
  margin-top: 2px;
  border-radius: 5px;
  font-size: 10.5px;
  color: var(--c-placeholder);
  transition:
    color 140ms ease,
    background-color 140ms ease;
}
.focus-dock__expand:hover {
  background: var(--c-hover);
  color: rgb(var(--ac-brand-300));
}
.focus-dock__expand-icon {
  transition: transform 180ms cubic-bezier(0.16, 1, 0.3, 1);
}
.focus-dock__expand-icon.is-expanded {
  transform: rotate(180deg);
}

/* 单行条目：圆点 + 标题 + 倒计时，底部一条进度线 */
.focus-row {
  position: relative;
  display: flex;
  align-items: center;
  gap: 6px;
  height: 30px;
  flex-shrink: 0;
  padding: 0 6px;
  border-radius: 6px;
  transition: background-color 140ms ease;
}
.focus-row:hover {
  background: var(--c-hover);
}
.focus-row.is-expired {
  background: rgb(var(--ac-rose-400) / 0.08);
}
.focus-row.is-urgent {
  background: rgb(var(--ac-amber-400) / 0.07);
}

.focus-row__dot {
  height: 6px;
  width: 6px;
  flex-shrink: 0;
  border-radius: 999px;
  background: rgb(var(--ac-brand-300));
  box-shadow: 0 0 6px 0 rgb(var(--ac-brand-300) / 0.6);
  animation: focus-row-breath 2.2s ease-in-out infinite;
}
.is-urgent .focus-row__dot {
  background: rgb(var(--ac-amber-300));
  box-shadow: 0 0 6px 0 rgb(var(--ac-amber-300) / 0.7);
  animation-duration: 1.5s;
}
.is-expired .focus-row__dot {
  background: rgb(var(--ac-rose-400));
  box-shadow: 0 0 7px 0 rgb(var(--ac-rose-400) / 0.85);
  animation-duration: 0.9s;
}
@keyframes focus-row-breath {
  0%,
  100% {
    opacity: 0.55;
    transform: scale(0.85);
  }
  50% {
    opacity: 1;
    transform: scale(1);
  }
}

.focus-row__title {
  min-width: 0;
  flex: 1;
  text-align: left;
  font-size: 12.5px;
  line-height: 1.35;
  color: var(--c-text);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  /* 悬停时操作按钮浮在右侧，这里同步收一点宽度，避免长标题压到按钮底下 */
  transition: padding-right 130ms cubic-bezier(0.16, 1, 0.3, 1);
}
.focus-row:hover .focus-row__title,
.focus-row:focus-within .focus-row__title,
.is-expired .focus-row__title {
  padding-right: 46px;
}
.focus-row__title:hover {
  color: rgb(var(--ac-brand-300));
}
.is-expired .focus-row__title {
  color: var(--c-strong);
}

.focus-row__time {
  flex-shrink: 0;
  font-family: var(--wb-mono, monospace);
  font-size: 10.5px;
  font-variant-numeric: tabular-nums;
  color: var(--c-muted);
  transition: opacity 120ms ease;
}
.is-urgent .focus-row__time {
  color: rgb(var(--ac-amber-300));
}
.is-expired .focus-row__time {
  color: rgb(var(--ac-rose-300));
  font-weight: 500;
}

/* 鼠标移上来就把时间腾出来给操作按钮，行高保持不变 */
.focus-row:hover .focus-row__time,
.focus-row:focus-within .focus-row__time {
  opacity: 0;
}

.focus-row__acts {
  position: absolute;
  right: 5px;
  top: 50%;
  display: flex;
  align-items: center;
  gap: 2px;
  transform: translateY(-50%);
  opacity: 0;
  pointer-events: none;
  transition: opacity 130ms cubic-bezier(0.16, 1, 0.3, 1);
}
.focus-row:hover .focus-row__acts,
.focus-row:focus-within .focus-row__acts {
  opacity: 1;
  pointer-events: auto;
}
/* 到点的那条常显操作，省得用户还要先去「找」按钮 */
.is-expired .focus-row__acts {
  opacity: 1;
  pointer-events: auto;
}
.is-expired .focus-row__time {
  opacity: 0;
}

.focus-act {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  height: 19px;
  width: 19px;
  border-radius: 4px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface-2);
  color: var(--c-muted);
  transition:
    background-color 130ms ease,
    border-color 130ms ease,
    color 130ms ease;
}
.focus-act:hover {
  border-color: var(--c-border);
  background: var(--c-fill);
  color: var(--c-strong);
}
.focus-act.is-primary {
  border-color: rgb(var(--ac-emerald-400) / 0.45);
  background: rgb(var(--ac-emerald-400) / 0.16);
  color: rgb(var(--ac-emerald-300));
}
.focus-act.is-primary:hover {
  background: rgb(var(--ac-emerald-400) / 0.9);
  border-color: transparent;
  color: #04150f;
}
.focus-act.is-danger:hover {
  border-color: rgb(var(--ac-rose-400) / 0.45);
  background: rgb(var(--ac-rose-400) / 0.14);
  color: rgb(var(--ac-rose-300));
}

/* 进度线压在行底边上：不占高度，又让「还剩多少」一眼可见 */
.focus-row > .focus-row__bar {
  position: absolute;
  left: 6px;
  right: 6px;
  bottom: 0;
  width: auto;
  opacity: 0.9;
}

@media (prefers-reduced-motion: reduce) {
  .focus-dock__pulse::after,
  .focus-row__dot {
    animation: none;
  }
}
</style>

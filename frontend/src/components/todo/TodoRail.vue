<script setup lang="ts">
/**
 * TODO 左侧空间筛选栏：把原本堆叠在列表顶部和底部的排期、时间分层、标签与归档
 * 收纳到左侧独立导航轨，解放主区垂直空间并直观呈现待办新鲜度分布。
 */
import { computed } from 'vue'
import {
  Calendar,
  Check,
  CircleClose,
  Clock,
  Fold,
  List,
  VideoPause,
  WarningFilled,
} from '@element-plus/icons-vue'
import { ElIcon } from 'element-plus'
import { useI18n } from '@/i18n'
import type {
  TodoAgeFilter,
  TodoAgeTierKey,
  TodoArchiveTab,
  TodoBucket,
} from '@/types/todo'
import type { TodoAgeCounts, TodoAgeProportion } from '@/utils/todo-age-layers'

const props = defineProps<{
  bucket: TodoBucket
  bucketCounts: Record<TodoBucket, number>
  ageFilter: TodoAgeFilter
  ageCounts: TodoAgeCounts
  ageProportions: TodoAgeProportion[]
  allTags: Array<{ tag: string; count: number }>
  tagFilter: string | null
  archiveTab: TodoArchiveTab
  doneCount: number
  frozenCount: number
  droppedCount: number
  failedCount: number
  doneFlash?: boolean
  frozenFlash?: boolean
  droppedFlash?: boolean
}>()

const emit = defineEmits<{
  (e: 'update:bucket', value: TodoBucket): void
  (e: 'update:ageFilter', value: TodoAgeFilter): void
  (e: 'toggle-tag', tag: string): void
  (e: 'clear-tag'): void
  (e: 'select-archive', tab: TodoArchiveTab): void
  (e: 'collapse'): void
}>()

const { t } = useI18n()

const scheduleItems = computed<
  Array<{ key: TodoBucket; label: string; count: number; tone?: 'amber' | 'rose' }>
>(() => [
  { key: 'all', label: t('todo.bucket.all'), count: props.bucketCounts.all },
  { key: 'today', label: t('todo.bucket.today'), count: props.bucketCounts.today, tone: 'amber' },
  { key: 'soon', label: t('todo.bucket.soon'), count: props.bucketCounts.soon },
  { key: 'overdue', label: t('todo.bucket.overdue'), count: props.bucketCounts.overdue, tone: 'rose' },
  { key: 'none', label: t('todo.bucket.none'), count: props.bucketCounts.none },
])

interface HorizonItem {
  key: TodoAgeFilter
  label: string
  range?: string
  count: number
  dotClass: string
}

const horizonItems = computed<HorizonItem[]>(() => [
  {
    key: 'all',
    label: t('todo.age.all'),
    count: props.ageCounts.all,
    dotClass: 'bg-c-muted/70',
  },
  {
    key: 'recent',
    label: t('todo.age.recent'),
    range: t('todo.age.recentRange'),
    count: props.ageCounts.recent,
    dotClass: 'bg-emerald-400',
  },
  {
    key: 'd3',
    label: t('todo.age.d3'),
    range: t('todo.age.d3Range'),
    count: props.ageCounts.d3,
    dotClass: 'bg-sky-300',
  },
  {
    key: 'd7',
    label: t('todo.age.d7'),
    range: t('todo.age.d7Range'),
    count: props.ageCounts.d7,
    dotClass: 'bg-amber-400',
  },
  {
    key: 'm1',
    label: t('todo.age.m1'),
    range: t('todo.age.m1Range'),
    count: props.ageCounts.m1,
    dotClass: 'bg-rose-400',
  },
])

const freshnessBarTip = computed(() =>
  t('todo.rail.freshnessBarTip', {
    recent: props.ageCounts.recent,
    d3: props.ageCounts.d3,
    d7: props.ageCounts.d7,
    m1: props.ageCounts.m1,
  }),
)

function barSegmentClass(key: TodoAgeTierKey): string {
  switch (key) {
    case 'recent':
      return 'bg-emerald-400/90'
    case 'd3':
      return 'bg-sky-300/90'
    case 'd7':
      return 'bg-amber-400/90'
    case 'm1':
      return 'bg-rose-400/85'
  }
}

function onPickBucket(key: TodoBucket): void {
  if (props.archiveTab !== null) emit('select-archive', null)
  emit('update:bucket', key)
}

function onPickHorizon(key: TodoAgeFilter): void {
  if (props.archiveTab !== null) emit('select-archive', null)
  // 再次点同一具体时段则回到「全部时段」，减少来回点击成本
  if (key !== 'all' && props.ageFilter === key && props.archiveTab === null) {
    emit('update:ageFilter', 'all')
  } else {
    emit('update:ageFilter', key)
  }
}

function onToggleArchive(tab: Exclude<TodoArchiveTab, null>): void {
  emit('select-archive', props.archiveTab === tab ? null : tab)
}
</script>

<template>
  <aside class="todo-nav-rail" :aria-label="t('todo.rail.schedule')">
    <div class="todo-nav-rail__scroll">
      <!-- 排期视图 -->
      <section class="todo-nav-rail__group">
        <div class="todo-nav-rail__head">
          <span class="todo-nav-rail__eyebrow">{{ t('todo.rail.schedule') }}</span>
          <button
            type="button"
            class="todo-nav-rail__fold"
            :title="t('todo.rail.collapse')"
            :aria-label="t('todo.rail.collapse')"
            @click="emit('collapse')"
          >
            <el-icon :size="12"><Fold /></el-icon>
          </button>
        </div>

        <nav class="todo-nav-rail__list">
          <button
            v-for="item in scheduleItems"
            :key="item.key"
            type="button"
            class="todo-nav-rail__item"
            :class="archiveTab === null && bucket === item.key ? 'is-active' : ''"
            @click="onPickBucket(item.key)"
          >
            <el-icon :size="12" class="shrink-0 opacity-75">
              <List v-if="item.key === 'all'" />
              <Clock v-else-if="item.key === 'today'" />
              <Calendar v-else-if="item.key === 'soon'" />
              <WarningFilled v-else-if="item.key === 'overdue'" />
              <List v-else />
            </el-icon>
            <span class="min-w-0 flex-1 truncate">{{ item.label }}</span>
            <span
              class="todo-nav-rail__count"
              :class="[
                item.count > 0 && item.tone === 'amber' ? 'is-amber' : '',
                item.count > 0 && item.tone === 'rose' ? 'is-rose' : '',
              ]"
            >
              {{ item.count }}
            </span>
          </button>
        </nav>
      </section>

      <!-- 时间分层 -->
      <section class="todo-nav-rail__group">
        <div class="todo-nav-rail__head">
          <span class="todo-nav-rail__eyebrow">{{ t('todo.rail.horizon') }}</span>
          <span class="font-mono text-[10px] tabular-nums text-c-placeholder">{{ ageCounts.all }}</span>
        </div>

        <!-- 4 段待办新鲜度比例微条 -->
        <div
          v-if="ageCounts.all > 0"
          class="todo-fresh-bar"
          :title="freshnessBarTip"
          aria-hidden="true"
        >
          <span
            v-for="seg in ageProportions"
            v-show="seg.count > 0"
            :key="seg.key"
            class="todo-fresh-bar__seg"
            :class="barSegmentClass(seg.key)"
            :style="{ width: `${Math.max(seg.percent, 5)}%` }"
          />
        </div>

        <nav class="todo-nav-rail__list">
          <button
            v-for="item in horizonItems"
            :key="item.key"
            type="button"
            class="todo-nav-rail__item"
            :class="[
              archiveTab === null && ageFilter === item.key ? 'is-active' : '',
              item.key !== 'all' && item.count === 0 ? 'is-zero' : '',
            ]"
            @click="onPickHorizon(item.key)"
          >
            <span class="h-1.5 w-1.5 shrink-0 rounded-full" :class="item.dotClass" />
            <span class="min-w-0 flex-1 truncate">{{ item.label }}</span>
            <span v-if="item.range" class="todo-nav-rail__range">{{ item.range }}</span>
            <span
              class="todo-nav-rail__count"
              :class="[
                item.key === 'd7' && item.count > 0 ? 'is-amber' : '',
                item.key === 'm1' && item.count > 0 ? 'is-rose' : '',
              ]"
            >
              {{ item.count }}
            </span>
          </button>
        </nav>
      </section>

      <!-- 标签筛选 -->
      <section v-if="allTags.length" class="todo-nav-rail__group">
        <div class="todo-nav-rail__head">
          <span class="todo-nav-rail__eyebrow">{{ t('todo.tags.label') }}</span>
          <button
            v-if="tagFilter"
            type="button"
            class="text-[10px] text-brand-300 transition-colors hover:text-brand-200"
            @click="emit('clear-tag')"
          >
            {{ t('todo.tags.clear') }}
          </button>
        </div>

        <div class="flex flex-wrap gap-1 pt-0.5">
          <button
            v-for="item in allTags"
            :key="item.tag"
            type="button"
            class="todo-nav-rail-tag"
            :class="tagFilter === item.tag ? 'is-on' : ''"
            @click="emit('toggle-tag', item.tag)"
          >
            <span>#{{ item.tag }}</span>
            <span class="font-mono text-[9.5px] opacity-60">{{ item.count }}</span>
          </button>
        </div>
      </section>
    </div>

    <!-- 底部归档区：已完成 / 已冻结 / 已放弃 / 已失败，不再堆在活跃列表底下 -->
    <section class="todo-nav-rail__archive">
      <div class="todo-nav-rail__head mb-1">
        <span class="todo-nav-rail__eyebrow">{{ t('todo.rail.archive') }}</span>
      </div>

      <div class="todo-nav-rail__list">
        <button
          type="button"
          class="todo-nav-rail__item"
          :class="[archiveTab === 'done' ? 'is-active' : '', doneFlash ? 'is-flash-done' : '']"
          :title="t('todo.section.doneTip')"
          @click="onToggleArchive('done')"
        >
          <el-icon :size="12" class="shrink-0 text-emerald-400"><Check /></el-icon>
          <span class="min-w-0 flex-1 truncate">{{ t('todo.section.done') }}</span>
          <span :key="doneCount" class="todo-nav-rail__count" :class="doneFlash ? 'is-emerald' : ''">
            {{ doneCount }}
          </span>
        </button>

        <button
          type="button"
          class="todo-nav-rail__item"
          :class="[archiveTab === 'frozen' ? 'is-active' : '', frozenFlash ? 'is-flash-frozen' : '']"
          :title="t('todo.section.frozenTip')"
          @click="onToggleArchive('frozen')"
        >
          <el-icon :size="12" class="shrink-0 text-sky-300"><VideoPause /></el-icon>
          <span class="min-w-0 flex-1 truncate">{{ t('todo.section.frozen') }}</span>
          <span class="todo-nav-rail__count">{{ frozenCount }}</span>
        </button>

        <button
          type="button"
          class="todo-nav-rail__item"
          :class="[archiveTab === 'dropped' ? 'is-active' : '', droppedFlash ? 'is-flash-dropped' : '']"
          :title="t('todo.section.droppedTip')"
          @click="onToggleArchive('dropped')"
        >
          <el-icon :size="12" class="shrink-0 text-c-muted"><CircleClose /></el-icon>
          <span class="min-w-0 flex-1 truncate">{{ t('todo.section.dropped') }}</span>
          <span class="todo-nav-rail__count">{{ droppedCount }}</span>
        </button>

        <button
          v-if="failedCount > 0 || archiveTab === 'failed'"
          type="button"
          class="todo-nav-rail__item"
          :class="archiveTab === 'failed' ? 'is-active' : ''"
          :title="t('todo.section.failedTip')"
          @click="onToggleArchive('failed')"
        >
          <el-icon :size="12" class="shrink-0 text-rose-400"><WarningFilled /></el-icon>
          <span class="min-w-0 flex-1 truncate">{{ t('todo.section.failed') }}</span>
          <span class="todo-nav-rail__count is-rose">{{ failedCount }}</span>
        </button>
      </div>
    </section>
  </aside>
</template>

<style scoped>
.todo-nav-rail {
  display: flex;
  width: 212px;
  flex-shrink: 0;
  flex-direction: column;
  min-height: 0;
  border-right: 1px solid var(--c-border-soft);
  background: var(--c-surface);
}

.todo-nav-rail__scroll {
  display: flex;
  min-height: 0;
  flex: 1;
  flex-direction: column;
  gap: 14px;
  overflow-y: auto;
  padding: 12px 10px;
}

.todo-nav-rail__group {
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.todo-nav-rail__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  padding: 0 6px;
}

.todo-nav-rail__eyebrow {
  font-size: 10px;
  font-weight: 600;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: var(--c-placeholder);
}

.todo-nav-rail__fold {
  display: inline-flex;
  height: 20px;
  width: 20px;
  align-items: center;
  justify-content: center;
  border-radius: 5px;
  color: var(--c-placeholder);
  transition: background-color 140ms ease, color 140ms ease;
}
.todo-nav-rail__fold:hover {
  background: var(--c-hover);
  color: var(--c-strong);
}

.todo-nav-rail__list {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.todo-nav-rail__item {
  position: relative;
  display: flex;
  width: 100%;
  align-items: center;
  gap: 7px;
  border-radius: 7px;
  border: 1px solid transparent;
  padding: 5px 8px;
  font-size: 12px;
  color: var(--c-secondary);
  text-align: left;
  transition:
    background-color 140ms ease,
    border-color 140ms ease,
    color 140ms ease;
}
.todo-nav-rail__item:hover {
  background: var(--c-hover);
  color: var(--c-strong);
}
.todo-nav-rail__item.is-zero {
  opacity: 0.62;
}
.todo-nav-rail__item.is-zero:hover {
  opacity: 1;
}
.todo-nav-rail__item.is-active {
  border-color: var(--c-border);
  background: var(--c-surface-2);
  color: var(--c-strong);
  font-weight: 500;
  box-shadow: var(--c-shadow-card);
}
.todo-nav-rail__item.is-active::before {
  content: '';
  position: absolute;
  left: 0;
  top: 6px;
  bottom: 6px;
  width: 2px;
  border-radius: 99px;
  background: rgb(var(--ac-brand-400));
}

.todo-nav-rail__range {
  flex-shrink: 0;
  font-size: 9.5px;
  color: var(--c-placeholder);
}

.todo-nav-rail__count {
  flex-shrink: 0;
  min-width: 18px;
  border-radius: 999px;
  padding: 0 5px;
  text-align: center;
  font-family: var(--wb-mono, monospace);
  font-size: 10px;
  line-height: 16px;
  font-variant-numeric: tabular-nums;
  color: var(--c-muted);
  background: var(--c-fill-faint);
}
.todo-nav-rail__count.is-amber {
  background: rgb(var(--ac-amber-400) / 0.14);
  color: rgb(var(--ac-amber-300));
}
.todo-nav-rail__count.is-rose {
  background: rgb(var(--ac-rose-400) / 0.14);
  color: rgb(var(--ac-rose-300));
}
.todo-nav-rail__count.is-emerald {
  background: rgb(var(--ac-emerald-400) / 0.18);
  color: rgb(var(--ac-emerald-300));
}

.todo-fresh-bar {
  display: flex;
  height: 4px;
  width: calc(100% - 12px);
  margin: 0 6px 2px;
  overflow: hidden;
  border-radius: 999px;
  background: var(--c-fill);
  gap: 1.5px;
}
.todo-fresh-bar__seg {
  height: 100%;
  border-radius: 999px;
  transition: width 260ms cubic-bezier(0.16, 1, 0.3, 1);
}

.todo-nav-rail-tag {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  border-radius: 999px;
  border: 1px solid transparent;
  padding: 1px 7px;
  font-size: 10.5px;
  line-height: 16px;
  color: rgb(var(--ac-sky-300));
  background: rgb(var(--ac-sky-300) / 0.1);
  transition: background-color 140ms ease, border-color 140ms ease;
}
.todo-nav-rail-tag:hover {
  background: rgb(var(--ac-sky-300) / 0.18);
}
.todo-nav-rail-tag.is-on {
  border-color: rgb(var(--ac-sky-300) / 0.55);
  background: rgb(var(--ac-sky-300) / 0.24);
}

.todo-nav-rail__archive {
  flex-shrink: 0;
  border-top: 1px solid var(--c-border-soft);
  padding: 10px 10px 12px;
}

.todo-nav-rail__item.is-flash-done {
  animation: rail-flash-done 900ms cubic-bezier(0.16, 1, 0.3, 1) both;
}
.todo-nav-rail__item.is-flash-frozen {
  animation: rail-flash-frozen 900ms cubic-bezier(0.16, 1, 0.3, 1) both;
}
.todo-nav-rail__item.is-flash-dropped {
  animation: rail-flash-dropped 900ms cubic-bezier(0.16, 1, 0.3, 1) both;
}
@keyframes rail-flash-done {
  0% {
    background: rgb(var(--ac-emerald-400) / 0.22);
    color: rgb(var(--ac-emerald-300));
  }
  100% {
    background: transparent;
  }
}
@keyframes rail-flash-frozen {
  0% {
    background: rgb(var(--ac-sky-300) / 0.2);
    color: rgb(var(--ac-sky-300));
  }
  100% {
    background: transparent;
  }
}
@keyframes rail-flash-dropped {
  0% {
    background: var(--c-fill);
    color: var(--c-strong);
  }
  100% {
    background: transparent;
  }
}
</style>

<script setup lang="ts">
/**
 * TODO · 倒计时主视图。
 *
 * 承载日程 / 纪念日 / 生日 / 倒数日的全量管理：
 *   - 顶栏统计摘要 + 新建按钮；
 *   - 类别筛选、关键词过滤、排序切换与已归档开关；
 *   - 卡片网格展示剩余/正数天数、公农历日期、满 N 岁 / 第 N 周年、重复与提醒摘要；
 *   - 写操作走后端并监听 countdown:updated 事件自动刷新，不轮询。
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  AlarmClock,
  Bell,
  Box,
  Delete,
  EditPen,
  Plus,
  Refresh,
  RefreshLeft,
  Search,
  Star,
  StarFilled,
} from '@element-plus/icons-vue'

import {
  addCountdown,
  archiveCountdown,
  deleteCountdown,
  loadCountdowns,
  setCountdownPinned,
  subscribeCountdownEvents,
  unarchiveCountdown,
  updateCountdown,
} from '@/api/countdown'
import CountdownEditorDialog from '@/components/todo/CountdownEditorDialog.vue'
import { useI18n } from '@/i18n'
import type { CountdownCategory, CountdownDetail, CountdownInput } from '@/types/countdown'
import { COUNTDOWN_CATEGORIES, DASHBOARD_SOON_DAYS } from '@/utils/countdown-rules'
import {
  categoryStyle,
  formatCycleBadge,
  formatRecurrenceSummary,
  formatReminderText,
  formatTodayTimeRemaining,
} from '@/utils/countdown-format'
import { useNowTick } from '@/utils/now-tick'

const { t } = useI18n()
const now = useNowTick()

const items = ref<CountdownDetail[]>([])
const loading = ref(false)
const error = ref('')
const includeArchived = ref(false)
const filterCategory = ref<'all' | CountdownCategory>('all')
const keyword = ref('')
const sortBy = ref<'nearest' | 'created' | 'category'>('nearest')

const dialogOpen = ref(false)
const editingItem = ref<CountdownDetail | null>(null)
const saving = ref(false)
const busyId = ref<number | null>(null)

let offEvents: (() => void) | null = null

async function refresh(): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    items.value = await loadCountdowns(includeArchived.value)
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  void refresh()
  offEvents = subscribeCountdownEvents({ onUpdated: () => void refresh() })
})

onBeforeUnmount(() => {
  offEvents?.()
  offEvents = null
})

function onToggleArchived(): void {
  includeArchived.value = !includeArchived.value
  void refresh()
}

// ---------------------------------------------------------------------------
// 统计、筛选与排序
// ---------------------------------------------------------------------------

const summary = computed(() => {
  const active = items.value.filter((i) => i.state !== 'archived' && i.state !== 'finished')
  return {
    today: active.filter((i) => i.state === 'today').length,
    soon: active.filter((i) => i.state === 'today' || (i.state === 'upcoming' && i.daysRemaining <= DASHBOARD_SOON_DAYS)).length,
    pinned: active.filter((i) => i.pinned).length,
    total: items.value.length,
  }
})

const categoryCounts = computed(() => {
  const map: Record<string, number> = { all: items.value.length }
  for (const cat of COUNTDOWN_CATEGORIES) map[cat] = 0
  for (const it of items.value) map[it.category] = (map[it.category] ?? 0) + 1
  return map
})

const filtered = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  const list = items.value.filter((it) => {
    if (filterCategory.value !== 'all' && it.category !== filterCategory.value) return false
    if (kw) {
      const hay = `${it.title} ${it.note} ${it.nextSolarDate} ${it.nextLunarLabel}`.toLowerCase()
      if (!hay.includes(kw)) return false
    }
    return true
  })

  if (sortBy.value === 'created') {
    return [...list].sort((a, b) => b.createdAt - a.createdAt || b.id - a.id)
  }
  if (sortBy.value === 'category') {
    const order: Record<string, number> = { birthday: 0, anniversary: 1, countdown: 2, schedule: 3 }
    return [...list].sort(
      (a, b) =>
        (order[a.category] ?? 9) - (order[b.category] ?? 9) ||
        a.daysRemaining - b.daysRemaining,
    )
  }
  return list
})

const activeList = computed(() =>
  filtered.value.filter((i) => i.state === 'today' || i.state === 'upcoming' || i.state === 'countup'),
)
const closedList = computed(() =>
  filtered.value.filter((i) => i.state === 'finished' || i.state === 'archived'),
)

// ---------------------------------------------------------------------------
// CRUD 操作
// ---------------------------------------------------------------------------

function openCreate(): void {
  editingItem.value = null
  dialogOpen.value = true
}

function openEdit(item: CountdownDetail): void {
  editingItem.value = item
  dialogOpen.value = true
}

async function onSubmitDialog(payload: CountdownInput): Promise<void> {
  saving.value = true
  try {
    if (editingItem.value) {
      await updateCountdown(editingItem.value.id, payload)
      ElMessage.success(t('countdown.toast.updated'))
    } else {
      await addCountdown(payload)
      ElMessage.success(t('countdown.toast.added'))
    }
    dialogOpen.value = false
    await refresh()
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : String(err))
  } finally {
    saving.value = false
  }
}

async function onTogglePin(item: CountdownDetail): Promise<void> {
  busyId.value = item.id
  try {
    await setCountdownPinned(item.id, !item.pinned)
    ElMessage.success(item.pinned ? t('countdown.toast.unpinned') : t('countdown.toast.pinned'))
    await refresh()
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : String(err))
  } finally {
    busyId.value = null
  }
}

async function onToggleArchive(item: CountdownDetail): Promise<void> {
  busyId.value = item.id
  try {
    if (item.archivedAt > 0) {
      await unarchiveCountdown(item.id)
      ElMessage.success(t('countdown.toast.unarchived'))
    } else {
      await archiveCountdown(item.id)
      ElMessage.success(t('countdown.toast.archived'))
    }
    await refresh()
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : String(err))
  } finally {
    busyId.value = null
  }
}

async function onDelete(item: CountdownDetail): Promise<void> {
  try {
    await ElMessageBox.confirm(
      t('countdown.action.deleteConfirm', { title: item.title }),
      t('countdown.action.deleteTitle'),
      { type: 'warning', confirmButtonText: t('common.delete'), cancelButtonText: t('common.cancel') },
    )
  } catch {
    return
  }
  busyId.value = item.id
  try {
    await deleteCountdown(item.id)
    ElMessage.success(t('countdown.toast.deleted'))
    await refresh()
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : String(err))
  } finally {
    busyId.value = null
  }
}

function reminderSummary(item: CountdownDetail): string {
  if (!item.reminders?.length) return t('countdown.rem.none')
  return item.reminders.map(formatReminderText).join(' · ')
}
</script>

<template>
  <div class="flex h-full min-h-0 flex-col">
    <!-- 顶栏 -->
    <header class="shrink-0 border-b border-c-border-soft bg-c-surface px-6 py-3.5">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="min-w-0">
          <p class="wb-eyebrow">TODO</p>
          <h1 class="mt-0.5 font-display text-lg font-semibold text-c-strong">{{ t('countdown.title') }}</h1>
          <p class="mt-0.5 text-[11px] text-c-placeholder">{{ t('countdown.subtitle') }}</p>
        </div>

        <div class="flex items-center gap-3">
          <div class="hidden items-center gap-3 text-[11px] text-c-placeholder lg:flex">
            <span>{{ t('countdown.summary.today') }} <strong class="font-mono text-brand-300">{{ summary.today }}</strong></span>
            <span class="text-c-divider">|</span>
            <span>{{ t('countdown.summary.soon') }} <strong class="font-mono text-c-secondary">{{ summary.soon }}</strong></span>
            <span class="text-c-divider">|</span>
            <span>{{ t('countdown.summary.pinned') }} <strong class="font-mono text-c-secondary">{{ summary.pinned }}</strong></span>
          </div>

          <el-button type="primary" size="small" @click="openCreate">
            <el-icon class="mr-1"><Plus /></el-icon>
            {{ t('countdown.newBtn') }}
          </el-button>
        </div>
      </div>
    </header>

    <el-alert v-if="error" type="error" :closable="false" :title="error" class="mx-6 mt-3" />

    <!-- 筛选控制栏 -->
    <div class="shrink-0 border-b border-c-border-soft bg-c-bg px-6 py-2.5">
      <div class="flex flex-wrap items-center gap-2">
        <!-- 类别过滤 -->
        <div class="flex flex-wrap items-center gap-1.5">
          <button
            type="button"
            class="cd-filter-chip"
            :class="filterCategory === 'all' ? 'is-on' : ''"
            @click="filterCategory = 'all'"
          >
            <span>{{ t('countdown.category.all') }}</span>
            <span class="cd-chip-num">{{ categoryCounts.all }}</span>
          </button>
          <button
            v-for="cat in COUNTDOWN_CATEGORIES"
            :key="cat"
            type="button"
            class="cd-filter-chip"
            :class="filterCategory === cat ? 'is-on' : ''"
            @click="filterCategory = cat"
          >
            <span class="h-1.5 w-1.5 rounded-full" :style="categoryStyle(cat).dotStyle" />
            <span>{{ t(`countdown.category.${cat}`) }}</span>
            <span class="cd-chip-num">{{ categoryCounts[cat] ?? 0 }}</span>
          </button>
        </div>

        <div class="ml-auto flex flex-wrap items-center gap-2">
          <el-input
            v-model="keyword"
            size="small"
            clearable
            :placeholder="t('countdown.searchPlaceholder')"
            style="width: 180px"
          >
            <template #prefix>
              <el-icon><Search /></el-icon>
            </template>
          </el-input>

          <el-select v-model="sortBy" size="small" style="width: 112px">
            <el-option value="nearest" :label="t('countdown.sort.nearest')" />
            <el-option value="created" :label="t('countdown.sort.created')" />
            <el-option value="category" :label="t('countdown.sort.category')" />
          </el-select>

          <button
            type="button"
            class="cd-filter-chip"
            :class="includeArchived ? 'is-on' : ''"
            @click="onToggleArchived"
          >
            {{ t('countdown.showArchived') }}
          </button>

          <button
            type="button"
            class="cd-icon-btn"
            :disabled="loading"
            :title="t('common.refresh')"
            @click="refresh"
          >
            <el-icon :size="13" :class="loading ? 'animate-spin' : ''"><Refresh /></el-icon>
          </button>
        </div>
      </div>
    </div>

    <!-- 主体卡片区 -->
    <div class="min-h-0 flex-1 overflow-y-auto px-6 py-4">
      <div
        v-if="!loading && !filtered.length"
        class="wb-panel flex min-h-[240px] flex-col items-center justify-center gap-3 px-6 py-10 text-center"
      >
        <div class="flex h-11 w-11 items-center justify-center rounded-xl bg-c-fill text-c-muted">
          <el-icon :size="22"><AlarmClock /></el-icon>
        </div>
        <p class="max-w-md text-xs text-c-muted">
          {{ items.length ? t('countdown.emptyFiltered') : t('countdown.empty') }}
        </p>
        <el-button v-if="!items.length" type="primary" size="small" @click="openCreate">
          <el-icon class="mr-1"><Plus /></el-icon>
          {{ t('countdown.newBtn') }}
        </el-button>
      </div>

      <template v-else>
        <!-- 活跃与正数日 -->
        <section v-if="activeList.length" class="space-y-2.5">
          <div class="grid grid-cols-1 gap-3 md:grid-cols-2 xl:grid-cols-3">
            <article
              v-for="item in activeList"
              :key="item.id"
              class="cd-card"
              :class="[
                `cat-${item.category}`,
                item.state === 'today' ? 'is-today' : '',
                item.state === 'countup' ? 'is-countup' : '',
              ]"
            >
              <div class="cd-card__bar" :class="categoryStyle(item.category).barClass" />

              <div class="flex min-w-0 flex-1 flex-col gap-2.5 p-3.5 pl-4">
                <!-- 顶行：类别 / 标题 / 剩余天数 -->
                <div class="flex items-start justify-between gap-3">
                  <div class="min-w-0 flex-1">
                    <div class="flex flex-wrap items-center gap-1.5">
                      <span class="cd-cat-badge" :class="categoryStyle(item.category).badgeClass">
                        {{ categoryStyle(item.category).label }}
                      </span>
                      <span v-if="item.calendarType === 'lunar'" class="cd-meta-pill">
                        {{ t('countdown.calendar.lunar') }}
                      </span>
                      <span v-if="formatCycleBadge(item)" class="cd-cycle-pill">
                        {{ formatCycleBadge(item) }}
                      </span>
                      <span
                        v-if="item.recurrence.endType === 'count' && item.occurrenceIndex > 0"
                        class="cd-meta-pill font-mono"
                      >
                        {{ t('countdown.countProgress', { cur: item.occurrenceIndex, total: item.recurrence.endCount }) }}
                      </span>
                    </div>

                    <h2 class="mt-1.5 truncate text-[14px] font-semibold text-c-strong" :title="item.title">
                      {{ item.title }}
                    </h2>
                  </div>

                  <!-- 右侧主数字徽章 -->
                  <div class="cd-counter shrink-0 text-right">
                    <template v-if="item.state === 'today'">
                      <span class="cd-counter__today">{{ t('countdown.daysLeft.today') }}</span>
                      <span v-if="!item.allDay && item.nextOccurrenceAt > 0" class="cd-counter__sub">
                        {{ formatTodayTimeRemaining(item.nextOccurrenceAt, now) }}
                      </span>
                      <span v-else class="cd-counter__sub">{{ t('countdown.allDayBadge') }}</span>
                    </template>
                    <template v-else-if="item.state === 'countup'">
                      <span class="cd-counter__label">{{ t('countdown.countup.prefix') }}</span>
                      <div class="cd-counter__num-wrap">
                        <span class="cd-counter__num">{{ item.elapsedDays }}</span>
                        <span class="cd-counter__unit">{{ t('countdown.daysLeft.unitDay') }}</span>
                      </div>
                    </template>
                    <template v-else>
                      <span class="cd-counter__label">{{ t('countdown.daysLeft.prefix') }}</span>
                      <div class="cd-counter__num-wrap">
                        <span class="cd-counter__num">{{ item.daysRemaining }}</span>
                        <span class="cd-counter__unit">{{ t('countdown.daysLeft.unitDay') }}</span>
                      </div>
                    </template>
                  </div>
                </div>

                <!-- 日期与历法详情 -->
                <div class="flex flex-wrap items-center gap-x-2 gap-y-1 text-[11px] text-c-secondary">
                  <span class="font-mono tabular-nums">
                    {{ item.nextSolarDate }}{{ !item.allDay && item.timeOfDay ? ` ${item.timeOfDay}` : '' }}
                  </span>
                  <span v-if="item.nextLunarLabel" class="text-c-muted">· {{ item.nextLunarLabel }}</span>
                </div>

                <!-- 重复与提醒摘要 -->
                <div class="space-y-1 text-[10.5px] text-c-muted">
                  <p class="truncate" :title="formatRecurrenceSummary(item.recurrence, item.calendarType)">
                    {{ formatRecurrenceSummary(item.recurrence, item.calendarType) }}
                  </p>
                  <p class="flex items-center gap-1 truncate" :title="reminderSummary(item)">
                    <el-icon :size="11" class="shrink-0"><Bell /></el-icon>
                    <span class="truncate">{{ reminderSummary(item) }}</span>
                  </p>
                </div>

                <p v-if="item.note" class="line-clamp-1 text-[11px] text-c-placeholder" :title="item.note">
                  {{ item.note }}
                </p>

                <!-- 底部操作栏 -->
                <div class="mt-auto flex items-center justify-between border-t border-c-border-soft pt-2">
                  <button
                    type="button"
                    class="cd-act-btn"
                    :class="item.pinned ? 'is-pinned' : ''"
                    :disabled="busyId === item.id"
                    :title="item.pinned ? t('countdown.action.unpin') : t('countdown.action.pin')"
                    @click="onTogglePin(item)"
                  >
                    <el-icon :size="12">
                      <StarFilled v-if="item.pinned" />
                      <Star v-else />
                    </el-icon>
                    <span>{{ item.pinned ? t('countdown.summary.pinned') : t('countdown.action.pin') }}</span>
                  </button>

                  <div class="flex items-center gap-1">
                    <button
                      type="button"
                      class="cd-act-icon"
                      :title="t('common.edit')"
                      @click="openEdit(item)"
                    >
                      <el-icon :size="12"><EditPen /></el-icon>
                    </button>
                    <button
                      type="button"
                      class="cd-act-icon"
                      :disabled="busyId === item.id"
                      :title="t('common.archive')"
                      @click="onToggleArchive(item)"
                    >
                      <el-icon :size="12"><Box /></el-icon>
                    </button>
                    <button
                      type="button"
                      class="cd-act-icon is-danger"
                      :disabled="busyId === item.id"
                      :title="t('common.delete')"
                      @click="onDelete(item)"
                    >
                      <el-icon :size="12"><Delete /></el-icon>
                    </button>
                  </div>
                </div>
              </div>
            </article>
          </div>
        </section>

        <!-- 已结束 / 已归档分区 -->
        <section v-if="closedList.length" class="mt-6 space-y-2.5">
          <div class="flex items-center gap-2 border-b border-c-border-soft pb-1.5">
            <h2 class="wb-section-title text-c-muted">{{ t('countdown.section.closed') }}</h2>
            <span class="font-mono text-[10.5px] text-c-placeholder">{{ closedList.length }}</span>
          </div>

          <div class="grid grid-cols-1 gap-2.5 md:grid-cols-2 xl:grid-cols-3">
            <article
              v-for="item in closedList"
              :key="item.id"
              class="cd-card is-muted"
            >
              <div class="cd-card__bar" :class="categoryStyle(item.category).barClass" />
              <div class="flex min-w-0 flex-1 flex-col gap-2 p-3 pl-4">
                <div class="flex items-start justify-between gap-2">
                  <div class="min-w-0">
                    <div class="flex items-center gap-1.5">
                      <span class="cd-cat-badge" :class="categoryStyle(item.category).badgeClass">
                        {{ categoryStyle(item.category).label }}
                      </span>
                      <span class="cd-meta-pill">
                        {{ item.state === 'archived' ? t('countdown.state.archived') : t('countdown.state.finished') }}
                      </span>
                    </div>
                    <h3 class="mt-1 truncate text-[13px] font-medium text-c-secondary">{{ item.title }}</h3>
                  </div>
                  <span class="shrink-0 font-mono text-[11px] text-c-placeholder">{{ item.nextSolarDate }}</span>
                </div>

                <div class="flex items-center justify-end gap-1 border-t border-c-border-soft pt-1.5">
                  <button
                    type="button"
                    class="cd-act-btn"
                    :title="t('common.edit')"
                    @click="openEdit(item)"
                  >
                    <el-icon :size="12"><EditPen /></el-icon>
                    <span>{{ t('common.edit') }}</span>
                  </button>
                  <button
                    v-if="item.archivedAt > 0"
                    type="button"
                    class="cd-act-btn"
                    :disabled="busyId === item.id"
                    @click="onToggleArchive(item)"
                  >
                    <el-icon :size="12"><RefreshLeft /></el-icon>
                    <span>{{ t('common.unarchive') }}</span>
                  </button>
                  <button
                    v-else
                    type="button"
                    class="cd-act-btn"
                    :disabled="busyId === item.id"
                    @click="onToggleArchive(item)"
                  >
                    <el-icon :size="12"><Box /></el-icon>
                    <span>{{ t('common.archive') }}</span>
                  </button>
                  <button
                    type="button"
                    class="cd-act-icon is-danger"
                    :disabled="busyId === item.id"
                    :title="t('common.delete')"
                    @click="onDelete(item)"
                  >
                    <el-icon :size="12"><Delete /></el-icon>
                  </button>
                </div>
              </div>
            </article>
          </div>
        </section>
      </template>
    </div>

    <CountdownEditorDialog
      v-model:visible="dialogOpen"
      :editing="editingItem"
      :saving="saving"
      @submit="onSubmitDialog"
    />
  </div>
</template>

<style scoped>
.cd-filter-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  border-radius: 9999px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface);
  padding: 2px 10px;
  font-size: 11px;
  line-height: 20px;
  color: var(--c-secondary);
  transition: background-color 140ms ease, border-color 140ms ease, color 140ms ease;
}

.cd-filter-chip:hover {
  border-color: var(--c-border-strong);
  background: var(--c-fill);
  color: var(--c-strong);
}

.cd-filter-chip.is-on {
  border-color: rgb(var(--ac-brand-400) / 0.5);
  background: rgb(var(--ac-brand-400) / 0.14);
  color: rgb(var(--ac-brand-300));
  font-weight: 500;
}

.cd-chip-num {
  font-family: ui-monospace, monospace;
  font-size: 10px;
  opacity: 0.75;
}

.cd-icon-btn {
  display: inline-flex;
  height: 26px;
  width: 26px;
  align-items: center;
  justify-content: center;
  border-radius: 6px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface);
  color: var(--c-muted);
  transition: background-color 140ms ease, color 140ms ease;
}

.cd-icon-btn:hover:not(:disabled) {
  background: var(--c-fill);
  color: var(--c-strong);
}

.cd-card {
  position: relative;
  display: flex;
  overflow: hidden;
  border-radius: 10px;
  border: 1px solid var(--c-border);
  background: var(--c-surface-2);
  box-shadow: var(--c-shadow-card);
  transition: border-color 160ms ease, transform 160ms ease;
}

.cd-card:hover {
  border-color: var(--c-border-strong);
}

.cd-card.is-today {
  border-color: rgb(var(--ac-brand-400) / 0.5);
  box-shadow: var(--c-shadow-glow);
}

.cd-card.is-muted {
  opacity: 0.72;
  background: var(--c-surface);
}

.cd-card__bar {
  position: absolute;
  left: 0;
  top: 0;
  bottom: 0;
  width: 3px;
}

.cat-bar--birthday { background: rgb(var(--ac-rose-400)); }
.cat-bar--anniversary { background: rgb(var(--ac-amber-400)); }
.cat-bar--schedule { background: rgb(var(--ac-emerald-400)); }
.cat-bar--countdown { background: rgb(var(--ac-sky-300)); }

.cd-cat-badge {
  border-radius: 4px;
  padding: 1px 6px;
  font-size: 10px;
  font-weight: 500;
  line-height: 15px;
}

.cat-badge--birthday {
  background: rgb(var(--ac-rose-400) / 0.14);
  color: rgb(var(--ac-rose-300));
}

.cat-badge--anniversary {
  background: rgb(var(--ac-amber-400) / 0.14);
  color: rgb(var(--ac-amber-300));
}

.cat-badge--schedule {
  background: rgb(var(--ac-emerald-400) / 0.14);
  color: rgb(var(--ac-emerald-300));
}

.cat-badge--countdown {
  background: rgb(var(--ac-sky-300) / 0.14);
  color: rgb(var(--ac-sky-300));
}

.cd-meta-pill {
  border-radius: 4px;
  background: var(--c-fill);
  padding: 1px 5px;
  font-size: 9.5px;
  line-height: 15px;
  color: var(--c-muted);
}

.cd-cycle-pill {
  border-radius: 4px;
  background: rgb(var(--ac-brand-400) / 0.14);
  padding: 1px 6px;
  font-size: 10px;
  font-weight: 500;
  line-height: 15px;
  color: rgb(var(--ac-brand-300));
}

.cd-counter {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  line-height: 1;
}

.cd-counter__today {
  border-radius: 6px;
  background: rgb(var(--ac-brand-400) / 0.18);
  padding: 4px 8px;
  font-size: 12px;
  font-weight: 600;
  color: rgb(var(--ac-brand-300));
}

.cd-counter__sub {
  margin-top: 4px;
  font-family: ui-monospace, monospace;
  font-size: 10px;
  color: var(--c-muted);
}

.cd-counter__label {
  font-size: 10px;
  color: var(--c-placeholder);
}

.cd-counter__num-wrap {
  margin-top: 3px;
  display: flex;
  align-items: baseline;
  gap: 2px;
}

.cd-counter__num {
  font-family: ui-monospace, monospace;
  font-size: 24px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  color: var(--c-strong);
}

.cd-card.is-countup .cd-counter__num {
  color: rgb(var(--ac-amber-300));
}

.cd-counter__unit {
  font-size: 10.5px;
  color: var(--c-muted);
}

.cd-act-btn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  border-radius: 5px;
  padding: 3px 7px;
  font-size: 11px;
  color: var(--c-muted);
  transition: background-color 140ms ease, color 140ms ease;
}

.cd-act-btn:hover:not(:disabled) {
  background: var(--c-fill);
  color: var(--c-strong);
}

.cd-act-btn.is-pinned {
  color: rgb(var(--ac-amber-300));
}

.cd-act-icon {
  display: inline-flex;
  height: 24px;
  width: 24px;
  align-items: center;
  justify-content: center;
  border-radius: 5px;
  color: var(--c-muted);
  transition: background-color 140ms ease, color 140ms ease;
}

.cd-act-icon:hover:not(:disabled) {
  background: var(--c-fill);
  color: var(--c-strong);
}

.cd-act-icon.is-danger:hover:not(:disabled) {
  background: rgb(var(--ac-rose-400) / 0.14);
  color: var(--c-danger);
}
</style>

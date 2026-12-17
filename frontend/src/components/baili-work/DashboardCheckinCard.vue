<script setup lang="ts">
/**
 * 仪表盘「今日待打卡」卡片。
 *
 * 与 GetDashboard 的 10 秒轮询解耦：进页取一次，之后只跟 checkin:updated 刷新。
 * 口径：未归档、尚未到期、今日未打卡的目标；只读展示，点击跳到打卡页操作。
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { ArrowRight } from '@element-plus/icons-vue'

import { logger } from '@/api/backend'
import { loadCheckinGoals, subscribeCheckinEvents } from '@/api/checkin'
import { useI18n } from '@/i18n'
import { useNavigationStore } from '@/stores/navigation'
import { useTabsStore } from '@/stores/tabs'
import type { CheckinGoalDetail } from '@/types/checkin'
import { pendingCheckins } from '@/utils/dashboard-pending'

const navStore = useNavigationStore()
const tabsStore = useTabsStore()
const { t } = useI18n()

const goals = ref<CheckinGoalDetail[]>([])
const loading = ref(false)
const error = ref('')

let disposed = false
let inFlight = false
let offEvents: (() => void) | null = null

/** 今日待打卡的筛选与排序口径放在纯函数里，组件只负责展示 */
const rows = computed(() => pendingCheckins(goals.value))

/** 今日已打卡的目标数，用于卡片副标题，不混入待办列表 */
const doneToday = computed(() => goals.value.filter((g) => g.checkedToday).length)

async function load(): Promise<void> {
  if (inFlight || disposed) return
  inFlight = true
  loading.value = true
  try {
    goals.value = await loadCheckinGoals()
    error.value = ''
  } catch (err) {
    const message = err instanceof Error ? err.message : String(err)
    error.value = message
    logger.warn('加载仪表盘待打卡目标失败', message)
  } finally {
    loading.value = false
    inFlight = false
  }
}

function openPage(): void {
  const node = navStore.findByViewKey('todo-checkin')
  if (!node) return
  tabsStore.openFromNode(node, navStore.parentOf(node.id)?.label)
}

onMounted(() => {
  offEvents = subscribeCheckinEvents(() => void load())
  void load()
})

onBeforeUnmount(() => {
  disposed = true
  offEvents?.()
  offEvents = null
})
</script>

<template>
  <section class="dash-card rise" style="--i: 3">
    <header class="dash-head">
      <div class="flex min-w-0 items-center gap-2">
        <span class="dash-mark">{{ t('dashCheckin.mark') }}</span>
        <span class="wb-eyebrow">{{ t('dashCheckin.eyebrow') }}</span>
        <span class="dash-count">{{ rows.length }}</span>
      </div>
      <button type="button" class="dash-link" :title="t('dashCheckin.openTip')" @click="openPage">
        <span>{{ t('dashCheckin.openBtn') }}</span>
        <el-icon :size="12"><ArrowRight /></el-icon>
      </button>
    </header>

    <p v-if="error" class="dash-error">{{ error }}</p>

    <div v-if="loading && !goals.length" class="dash-empty">{{ t('dashCheckin.loading') }}</div>
    <div v-else-if="!rows.length" class="dash-empty">
      {{ error ? t('dashCheckin.unavailable') : doneToday > 0 ? t('dashCheckin.allDone') : t('dashCheckin.empty') }}
    </div>
    <ul v-else class="dash-list">
      <li v-for="row in rows" :key="row.goal.id">
        <button type="button" class="dash-row" :title="t('dashCheckin.rowTip')" @click="openPage">
          <span class="row-title" :title="row.goal.title">{{ row.goal.title }}</span>
          <span v-if="row.currentStreak > 0" class="row-chip">{{ t('dashCheckin.streak', { days: row.currentStreak }) }}</span>
          <span class="row-days">{{ t('dashCheckin.remaining', { days: row.remainingDays }) }}</span>
        </button>
        <div class="bar-track">
          <div class="bar-fill" :style="{ width: `${Math.round(row.progress * 100)}%` }" />
        </div>
      </li>
    </ul>
  </section>
</template>

<style scoped>
.dash-card {
  display: flex;
  height: 100%;
  min-width: 0;
  flex-direction: column;
  border: 1px solid var(--c-border);
  border-radius: 10px;
  background: var(--c-surface-2);
  box-shadow: var(--c-shadow-card);
  padding: 11px 14px 12px;
  animation: dash-rise 360ms cubic-bezier(0.16, 1, 0.3, 1) backwards;
  animation-delay: calc(var(--i, 0) * 40ms);
}

.dash-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.dash-mark {
  display: inline-flex;
  width: 20px;
  height: 20px;
  align-items: center;
  justify-content: center;
  border-radius: 6px;
  background: var(--c-fill);
  color: var(--c-strong);
  font-size: 11px;
  line-height: 1;
}

.dash-count {
  border-radius: 9999px;
  background: var(--c-fill);
  padding: 1px 6px;
  color: var(--c-secondary);
  font-family: ui-monospace, monospace;
  font-size: 10px;
  line-height: 1.4;
}

.dash-link {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  gap: 3px;
  border-radius: 6px;
  padding: 4px 6px;
  color: var(--c-muted);
  font-size: 11px;
  line-height: 1;
  transition: background-color 160ms ease, color 160ms ease;
}

.dash-link:hover {
  background: var(--c-fill-faint);
  color: var(--c-strong);
}

.dash-error {
  margin-top: 8px;
  color: var(--c-warning);
  font-size: 10.5px;
}

.dash-empty {
  display: flex;
  flex: 1;
  min-height: 68px;
  align-items: center;
  justify-content: center;
  color: var(--c-placeholder);
  font-size: 11px;
}

.dash-list {
  max-height: 164px;
  margin-top: 7px;
  overflow-y: auto;
  overscroll-behavior: contain;
  scrollbar-width: thin;
  scrollbar-color: var(--scrollbar-thumb) transparent;
}

.dash-list li {
  padding-bottom: 5px;
}

.dash-row {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 7px;
  border-radius: 7px;
  padding: 6px 7px 4px;
  text-align: left;
  transition: background-color 160ms ease;
}

.dash-row:hover {
  background: var(--c-fill-faint);
}

.row-title {
  min-width: 0;
  flex: 1;
  overflow: hidden;
  color: var(--c-secondary);
  font-size: 11.5px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.row-chip {
  flex-shrink: 0;
  border-radius: 4px;
  background: var(--c-fill);
  padding: 1px 5px;
  color: var(--c-placeholder);
  font-size: 9.5px;
  line-height: 1.4;
}

.row-days {
  flex-shrink: 0;
  color: var(--c-muted);
  font-family: ui-monospace, monospace;
  font-size: 10px;
}

.bar-track {
  height: 3px;
  margin: 0 7px;
  overflow: hidden;
  border-radius: 9999px;
  background: var(--c-fill);
}

.bar-fill {
  height: 100%;
  border-radius: inherit;
  background: var(--c-strong);
  transition: width 320ms ease;
}

@keyframes dash-rise {
  from {
    opacity: 0;
    transform: translateY(7px);
  }

  to {
    opacity: 1;
    transform: none;
  }
}
</style>

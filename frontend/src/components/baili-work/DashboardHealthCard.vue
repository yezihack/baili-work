<script setup lang="ts">
/**
 * 仪表盘「健康守护」快捷卡片（仅在健康管理模块启用时展示）。
 *
 * 与全局 health store 共用同一份实时快照，不额外轮询，提供下一项提醒倒计时、
 * 今日休息次数与快捷暂停/立即休息入口。
 */
import { computed, onMounted } from 'vue'
import { ArrowRight, Lock, VideoPause, VideoPlay } from '@element-plus/icons-vue'

import HealthTaskIcon from '@/components/health/HealthTaskIcon.vue'
import { openWorkbenchView } from '@/api/workbench'
import { useI18n } from '@/i18n'
import { useHealthStore } from '@/stores/health'
import { formatDynamicDeltaShort, formatHealthCountdown, localizedTaskTitle } from '@/utils/health-rules'

const healthStore = useHealthStore()
const { t } = useI18n()

const snap = computed(() => healthStore.snapshot)
const nextDue = computed(() => healthStore.nextDue)

onMounted(() => {
  void healthStore.ensureStarted()
})
</script>

<template>
  <section class="dash-card rise" style="--i: 3">
    <header class="dash-head">
      <div class="flex min-w-0 items-center gap-2">
        <span class="dash-mark">健</span>
        <span class="wb-eyebrow">{{ t('health.dash.eyebrow') }}</span>
        <span
          v-if="snap?.dynamicSchedule?.active"
          class="rounded bg-sky-300/12 px-1.5 py-0.5 text-[10px] font-medium text-sky-300"
          :title="t('health.dash.dynamicTitle', { count: snap.dynamicSchedule.activeTaskCount })"
        >
          {{ t('health.dash.dynamicBadge') }}
        </span>
        <span
          v-if="snap?.config.settings.strictMode"
          class="rounded bg-rose-500/12 px-1.5 py-0.5 text-[10px] font-medium text-rose-400"
        >
          {{ t('health.dash.strictBadge') }}
        </span>
      </div>
      <div class="flex shrink-0 items-center gap-2">
        <button
          v-if="snap"
          type="button"
          class="dash-icon-btn"
          :title="snap.paused ? t('health.dash.resumeTip') : t('health.dash.pauseTip')"
          @click="healthStore.toggleGlobalPause()"
        >
          <el-icon :size="12"><component :is="snap.paused ? VideoPlay : VideoPause" /></el-icon>
        </button>
        <button
          v-if="snap"
          type="button"
          class="dash-icon-btn"
          :title="t('health.dash.lockTip')"
          @click="healthStore.triggerNow('', false, 0)"
        >
          <el-icon :size="12"><Lock /></el-icon>
        </button>
        <button type="button" class="dash-link" @click="openWorkbenchView('health-overview')">
          <span>{{ t('health.dash.link') }}</span>
          <el-icon :size="12"><ArrowRight /></el-icon>
        </button>
      </div>
    </header>

    <div v-if="!snap" class="mt-2.5 text-xs text-c-placeholder">{{ t('health.dash.loading') }}</div>
    <div v-else class="mt-2.5 flex flex-wrap items-center justify-between gap-3">
      <div class="flex min-w-0 items-center gap-2.5">
        <div
          class="grid h-8 w-8 shrink-0 place-items-center rounded-lg border border-brand-500/25 bg-brand-500/10 text-brand-400"
        >
          <HealthTaskIcon :icon="nextDue?.task.icon ?? 'sit'" :size="16" />
        </div>
        <div class="min-w-0">
          <div class="flex items-center gap-2 text-xs">
            <span class="truncate font-medium text-c-strong">
              {{
                snap.paused
                  ? t('health.dash.paused')
                  : nextDue
                    ? t('health.dash.next', { title: localizedTaskTitle(nextDue.task, t) })
                    : t('health.dash.none')
              }}
            </span>
            <span
              v-if="nextDue && !snap.paused"
              class="shrink-0 font-mono text-sm font-semibold tabular-nums text-brand-400"
            >
              {{ formatHealthCountdown(nextDue.runtime.remainingSec) }}
            </span>
            <span
              v-if="nextDue && !snap.paused && nextDue.runtime.dynamicShiftSec > 0"
              class="shrink-0 rounded bg-sky-300/12 px-1.5 py-0.5 font-mono text-[10px] font-medium tabular-nums text-sky-300"
              :title="nextDue.runtime.dynamicReason"
            >
              {{ t('health.task.dynamicBadge', { delta: formatDynamicDeltaShort(nextDue.runtime.dynamicShiftSec) }) }}
            </span>
          </div>
          <div class="mt-0.5 text-[11px] text-c-muted">
            {{
              t('health.dash.today', {
                total: snap.todayStats.totalRests,
                sit: snap.todayStats.sitBreaks,
                water: snap.todayStats.waterCups,
                eye: snap.todayStats.eyeRests,
              })
            }}
          </div>
        </div>
      </div>

      <div class="flex shrink-0 items-center gap-3 text-[11px] text-c-muted">
        <span>
          {{ t('health.dash.focus') }}
          <strong class="ml-0.5 font-mono tabular-nums text-c-strong">{{ snap.todayStats.workMinutes }}m</strong>
        </span>
      </div>
    </div>
  </section>
</template>

<style scoped>
.dash-card {
  min-width: 0;
  border: 1px solid var(--c-border-soft);
  border-radius: 12px;
  background: var(--c-surface);
  padding: 12px 14px 13px;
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

.dash-icon-btn {
  display: inline-flex;
  height: 22px;
  width: 22px;
  align-items: center;
  justify-content: center;
  border-radius: 6px;
  color: var(--c-muted);
  transition: background-color 140ms ease, color 140ms ease;
}

.dash-icon-btn:hover:not(:disabled) {
  background: var(--c-fill);
  color: var(--c-strong);
}

.dash-link {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  border-radius: 6px;
  padding: 2px 6px;
  color: var(--c-muted);
  font-size: 11px;
  transition: background-color 140ms ease, color 140ms ease;
}

.dash-link:hover {
  background: var(--c-fill);
  color: var(--c-strong);
}
</style>

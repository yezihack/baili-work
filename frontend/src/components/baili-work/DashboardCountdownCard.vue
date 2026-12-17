<script setup lang="ts">
/**
 * 仪表盘「临期倒计时」按需显隐卡片（ADR-0010）。
 *
 * 与 GetDashboard 的 10 秒轮询解耦：进页取一次，之后只跟 countdown:updated 刷新。
 * 准入口径由 Go 后端统一判定（7 天内 / 进入自身提醒窗口 / 手动置顶）；
 * 若当前无满足条件的条目，组件完全隐藏不占空间。
 */
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { ArrowRight, StarFilled } from '@element-plus/icons-vue'

import { logger } from '@/api/backend'
import { loadDashboardCountdowns, subscribeCountdownEvents } from '@/api/countdown'
import { useI18n } from '@/i18n'
import { useNavigationStore } from '@/stores/navigation'
import { useTabsStore } from '@/stores/tabs'
import type { CountdownDetail } from '@/types/countdown'
import {
  categoryStyle,
  formatCompactCountdown,
  formatCycleBadge,
} from '@/utils/countdown-format'
import { useNowTick } from '@/utils/now-tick'

const navStore = useNavigationStore()
const tabsStore = useTabsStore()
const { t } = useI18n()
const now = useNowTick()

const rows = ref<CountdownDetail[]>([])
let disposed = false
let inFlight = false
let offEvents: (() => void) | null = null

async function load(): Promise<void> {
  if (inFlight || disposed) return
  inFlight = true
  try {
    rows.value = await loadDashboardCountdowns()
  } catch (err) {
    const message = err instanceof Error ? err.message : String(err)
    logger.warn('加载仪表盘临期倒计时失败', message)
  } finally {
    inFlight = false
  }
}

function openPage(): void {
  const node = navStore.findByViewKey('todo-countdown')
  if (!node) return
  tabsStore.openFromNode(node, navStore.parentOf(node.id)?.label)
}

function isUrgent(item: CountdownDetail): boolean {
  return item.state === 'today' || (item.state === 'upcoming' && item.daysRemaining <= 1)
}

onMounted(() => {
  offEvents = subscribeCountdownEvents({ onUpdated: () => void load() })
  void load()
})

onBeforeUnmount(() => {
  disposed = true
  offEvents?.()
  offEvents = null
})
</script>

<template>
  <section v-if="rows.length > 0" class="dash-card rise mt-4" style="--i: 2">
    <header class="dash-head">
      <div class="flex min-w-0 items-center gap-2">
        <span class="dash-mark">{{ t('dashCountdown.mark') }}</span>
        <span class="wb-eyebrow">{{ t('dashCountdown.eyebrow') }}</span>
        <span class="dash-count">{{ rows.length }}</span>
      </div>
      <button type="button" class="dash-link" :title="t('dashCountdown.openTip')" @click="openPage">
        <span>{{ t('dashCountdown.openBtn') }}</span>
        <el-icon :size="12"><ArrowRight /></el-icon>
      </button>
    </header>

    <div class="cd-dash-grid">
      <button
        v-for="item in rows"
        :key="item.id"
        type="button"
        class="cd-dash-tile"
        :class="isUrgent(item) ? 'is-urgent' : ''"
        :title="t('dashCountdown.rowTip')"
        @click="openPage"
      >
        <span class="cd-dash-dot" :style="categoryStyle(item.category).dotStyle" />
        <div class="min-w-0 flex-1 text-left">
          <div class="flex items-center gap-1.5">
            <span class="truncate text-[12px] font-medium text-c-strong">{{ item.title }}</span>
            <el-icon v-if="item.pinned" :size="10" class="shrink-0 text-amber-400">
              <StarFilled />
            </el-icon>
            <span v-if="formatCycleBadge(item)" class="cd-dash-cycle">
              {{ formatCycleBadge(item) }}
            </span>
          </div>
          <p class="mt-0.5 truncate text-[10px] text-c-placeholder">
            <span class="font-mono">{{ item.nextSolarDate }}{{ !item.allDay && item.timeOfDay ? ` ${item.timeOfDay}` : '' }}</span>
            <span v-if="item.nextLunarLabel"> · {{ item.nextLunarLabel }}</span>
          </p>
        </div>

        <span
          class="cd-dash-badge"
          :class="[
            item.state === 'today' ? 'is-today' : '',
            item.state === 'upcoming' && item.daysRemaining <= 1 ? 'is-tomorrow' : '',
          ]"
        >
          {{ formatCompactCountdown(item, now) }}
        </span>
      </button>
    </div>
  </section>
</template>

<style scoped>
.dash-card {
  min-width: 0;
  border: 1px solid var(--c-border);
  border-radius: 10px;
  background: var(--c-surface-2);
  box-shadow: var(--c-shadow-card);
  padding: 12px 14px 13px;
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
  background: rgb(var(--ac-brand-400) / 0.16);
  color: rgb(var(--ac-brand-300));
  font-size: 11px;
  font-weight: 600;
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

.cd-dash-grid {
  margin-top: 9px;
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(290px, 1fr));
  gap: 8px;
}

.cd-dash-tile {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
  border-radius: 8px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface);
  padding: 8px 10px;
  transition: background-color 150ms ease, border-color 150ms ease;
}

.cd-dash-tile:hover {
  border-color: var(--c-border-strong);
  background: var(--c-hover);
}

.cd-dash-tile.is-urgent {
  border-color: rgb(var(--ac-brand-400) / 0.42);
  background: rgb(var(--ac-brand-400) / 0.06);
}

.cd-dash-dot {
  width: 7px;
  height: 7px;
  flex-shrink: 0;
  border-radius: 9999px;
}

.cd-dash-cycle {
  flex-shrink: 0;
  border-radius: 4px;
  background: rgb(var(--ac-brand-400) / 0.14);
  padding: 0 5px;
  font-size: 9.5px;
  line-height: 15px;
  color: rgb(var(--ac-brand-300));
}

.cd-dash-badge {
  flex-shrink: 0;
  border-radius: 6px;
  background: var(--c-fill);
  padding: 3px 7px;
  font-family: ui-monospace, monospace;
  font-size: 11px;
  font-weight: 600;
  color: var(--c-secondary);
}

.cd-dash-badge.is-today {
  background: rgb(var(--ac-rose-400) / 0.16);
  color: rgb(var(--ac-rose-300));
}

.cd-dash-badge.is-tomorrow {
  background: rgb(var(--ac-brand-400) / 0.18);
  color: rgb(var(--ac-brand-300));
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

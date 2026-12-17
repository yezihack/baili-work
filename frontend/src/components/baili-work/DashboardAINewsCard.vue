<script setup lang="ts">
/**
 * 仪表盘「AI 速览」卡片。
 *
 * 与 GetDashboard 的 10 秒轮询解耦：进页读取一次（命中 internal/ainews SQLite 缓存，
 * 不额外消耗 AIHOT 每小时请求配额），展示当前多信源热点 Top 5 与快捷入口，
 * 并实时回显后台轮询推送的最新额度重置提醒。
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { ArrowRight, Refresh } from '@element-plus/icons-vue'

import { fetchAINewsHotTopics, openNewsLink } from '@/api/ainews'
import { openWorkbenchView, subscribeAINewsResetAlert } from '@/api/workbench'
import { useI18n } from '@/i18n'
import { useAINewsStore } from '@/stores/ainews'
import type { AINewsHotTopic } from '@/types/ainews'
import type { AINewsResetAlert } from '@/types/workbench'
import { formatNewsRelativeTime } from '@/utils/ainews'

const newsStore = useAINewsStore()
const { t, locale } = useI18n()

const topics = ref<AINewsHotTopic[]>([])
const loading = ref(false)
const error = ref('')
const latestAlert = ref<AINewsResetAlert | null>(null)

let disposed = false
let inFlight = false
let offAlert: (() => void) | null = null

const topTopics = computed(() => topics.value.slice(0, 5))

async function load(forceRefresh = false): Promise<void> {
  if (inFlight || disposed) return
  inFlight = true
  loading.value = true
  try {
    const res = await fetchAINewsHotTopics(newsStore.lang, forceRefresh)
    if (disposed) return
    topics.value = res.items ?? []
    error.value = ''
  } catch (err) {
    if (disposed) return
    error.value = err instanceof Error ? err.message : String(err)
  } finally {
    loading.value = false
    inFlight = false
  }
}

function goView(viewKey: string): void {
  openWorkbenchView(viewKey)
}

function openTopic(item: AINewsHotTopic): void {
  if (item.links.original || item.links.aihot) {
    void openNewsLink(item.links.original || item.links.aihot)
  } else {
    goView('ainews-hot')
  }
}

onMounted(() => {
  offAlert = subscribeAINewsResetAlert((alert) => {
    latestAlert.value = alert
  })
  void load(false)
})

onBeforeUnmount(() => {
  disposed = true
  offAlert?.()
  offAlert = null
})
</script>

<template>
  <section class="dash-card rise" style="--i: 3">
    <header class="dash-head">
      <div class="flex min-w-0 items-center gap-2">
        <span class="dash-mark">{{ t('dashNews.mark') }}</span>
        <span class="wb-eyebrow">{{ t('dashNews.eyebrow') }}</span>
        <span v-if="topics.length" class="dash-count">Top {{ topTopics.length }}</span>
      </div>
      <div class="flex shrink-0 items-center gap-2">
        <button
          type="button"
          class="dash-icon-btn"
          :title="t('dashNews.refreshTip')"
          :aria-label="t('dashNews.refreshTip')"
          :disabled="loading"
          @click="load(true)"
        >
          <el-icon :size="12" :class="loading ? 'is-loading' : ''"><Refresh /></el-icon>
        </button>
        <button type="button" class="dash-link" @click="goView('ainews-hot')">
          <span>{{ t('dashNews.allHot') }}</span>
          <el-icon :size="12"><ArrowRight /></el-icon>
        </button>
      </div>
    </header>

    <div
      v-if="latestAlert"
      class="mt-2 flex items-center justify-between gap-2 rounded-lg border border-brand-500/35 bg-brand-500/10 px-2.5 py-1.5 text-[11.5px]"
    >
      <span class="min-w-0 truncate text-brand-300">
        {{ t('dashNews.latestAlert', { provider: latestAlert.providerName, title: latestAlert.title }) }}
      </span>
      <button
        type="button"
        class="shrink-0 font-medium text-brand-300 hover:underline"
        @click="goView('ainews-resets')"
      >
        {{ t('common.view') }}
      </button>
    </div>

    <p v-if="error && !topTopics.length" class="mt-2 text-[11.5px] text-c-warning">{{ error }}</p>

    <div v-if="loading && !topTopics.length" class="dash-empty">
      {{ t('dashNews.loading') }}
    </div>
    <div v-else-if="!topTopics.length" class="dash-empty">
      {{ t('dashNews.empty') }}
    </div>

    <ul v-else class="dash-list">
      <li v-for="item in topTopics" :key="item.id">
        <button type="button" class="dash-row" :title="item.title" @click="openTopic(item)">
          <span
            class="rank-pill"
            :class="item.rank === 1 ? 'rank-1' : 'rank-n'"
          >
            #{{ item.rank }}
          </span>
          <span class="row-title">{{ item.title }}</span>
          <span class="row-chip">{{ t('dashNews.sources', { count: item.sourceCount }) }}</span>
          <span class="row-time">{{ formatNewsRelativeTime(item.latestAt, undefined, locale) }}</span>
        </button>
      </li>
    </ul>

    <footer class="mt-auto flex flex-wrap items-center justify-between gap-2 border-t border-c-border-soft pt-2 text-[11px]">
      <div class="flex flex-wrap items-center gap-1.5">
        <button type="button" class="quick-pill" @click="goView('ainews-feed')">{{ t('dashNews.quickFeed') }}</button>
        <button type="button" class="quick-pill" @click="goView('ainews-reports')">{{ t('dashNews.quickReports') }}</button>
        <button type="button" class="quick-pill" @click="goView('ainews-resets')">{{ t('dashNews.quickResets') }}</button>
      </div>
      <span class="text-[10.5px] text-c-placeholder">{{ t('dashNews.sourceFooter') }}</span>
    </footer>
  </section>
</template>

<style scoped>
.dash-card {
  display: flex;
  height: 100%;
  min-width: 0;
  flex-direction: column;
  container-type: inline-size;
  border: 1px solid var(--c-border);
  border-radius: 10px;
  background: var(--c-surface-2);
  box-shadow: var(--c-shadow-card);
  padding: 11px 14px 12px;
  animation: dash-rise 360ms cubic-bezier(0.16, 1, 0.3, 1) backwards;
  animation-delay: calc(var(--i, 0) * 40ms);
}

.dash-empty {
  display: flex;
  flex: 1;
  min-height: 88px;
  align-items: center;
  justify-content: center;
  color: var(--c-placeholder);
  font-size: 11px;
}

.dash-list {
  max-height: 168px;
  margin: 7px 0 8px;
  overflow-y: auto;
  overscroll-behavior: contain;
  scrollbar-width: thin;
  scrollbar-color: var(--scrollbar-thumb) transparent;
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

.dash-row {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 7px;
  border-radius: 7px;
  padding: 5px 7px;
  text-align: left;
  transition: background-color 140ms ease;
}

.dash-row:hover {
  background: var(--c-fill-faint);
}

.rank-pill {
  flex-shrink: 0;
  border-radius: 5px;
  padding: 1px 5px;
  font-family: ui-monospace, monospace;
  font-size: 10.5px;
  font-weight: 600;
}

.rank-1 {
  background: rgba(245, 165, 36, 0.18);
  color: rgb(var(--ac-brand-300));
}

.rank-n {
  background: var(--c-fill);
  color: var(--c-muted);
}

.row-title {
  min-width: 0;
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 12px;
  color: var(--c-secondary);
}

.row-chip {
  flex-shrink: 0;
  border-radius: 4px;
  background: var(--c-fill-faint);
  padding: 1px 5px;
  font-size: 10px;
  color: var(--c-muted);
}

.row-time {
  flex-shrink: 0;
  font-family: ui-monospace, monospace;
  font-size: 10.5px;
  color: var(--c-placeholder);
}

.quick-pill {
  border: 1px solid var(--c-border-soft);
  border-radius: 9999px;
  background: var(--c-surface-2);
  padding: 2px 9px;
  color: var(--c-secondary);
  transition: border-color 140ms ease, color 140ms ease;
}

.quick-pill:hover {
  border-color: var(--c-border-strong);
  color: rgb(var(--ac-brand-300));
}

@container (max-width: 430px) {
  .row-chip {
    display: none;
  }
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

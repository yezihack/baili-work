<script setup lang="ts">
import { computed } from 'vue'
import { Link, WarningFilled } from '@element-plus/icons-vue'

import { openNewsLink } from '@/api/ainews'
import { useI18n } from '@/i18n'
import type { AINewsCacheMeta, AINewsNotice } from '@/types/ainews'
import { formatNewsDateTime, formatNewsRelativeTime } from '@/utils/ainews'

const { t, locale } = useI18n()

const props = defineProps<{
  cache?: AINewsCacheMeta | null
  notice?: AINewsNotice | null
  sourceUrl?: string
}>()

const freshnessText = computed(() => {
  const c = props.cache
  if (!c?.fetchedAt) return ''
  const rel = formatNewsRelativeTime(c.fetchedAt, undefined, locale.value)
  if (c.stale) return t('ainews.cache.stale', { rel })
  if (c.fromCache) return t('ainews.cache.local', { rel })
  return t('ainews.cache.live', { rel })
})

const fetchedFull = computed(() =>
  props.cache?.fetchedAt ? formatNewsDateTime(props.cache.fetchedAt) : '',
)

function openSource(): void {
  void openNewsLink(props.sourceUrl || 'https://aihot.news')
}

function openNoticeUrl(): void {
  if (props.notice?.url) {
    void openNewsLink(props.notice.url)
  }
}
</script>

<template>
  <div class="space-y-2">
    <div class="flex flex-wrap items-center justify-between gap-2 text-[11.5px] text-c-muted">
      <div class="flex flex-wrap items-center gap-2">
        <button
          type="button"
          class="inline-flex items-center gap-1 rounded px-1.5 py-0.5 text-c-muted transition-colors hover:bg-c-fill hover:text-brand-400 focus-visible:outline focus-visible:outline-2 focus-visible:outline-brand-500"
          @click="openSource"
        >
          <el-icon :size="12" aria-hidden="true"><Link /></el-icon>
          <span>{{ t('ainews.cache.source') }}</span>
        </button>
        <span v-if="freshnessText" class="text-c-border-strong" aria-hidden="true">·</span>
        <span
          v-if="freshnessText"
          :title="fetchedFull ? t('ainews.cache.syncedAt', { time: fetchedFull }) : undefined"
          class="inline-flex items-center gap-1.5"
          :class="cache?.stale ? 'text-amber-400' : 'text-c-placeholder'"
        >
          <span
            class="h-1.5 w-1.5 rounded-full"
            :class="cache?.stale ? 'bg-amber-400' : cache?.fromCache ? 'bg-sky-400/80' : 'bg-emerald-400'"
            aria-hidden="true"
          />
          <span>{{ freshnessText }}</span>
        </span>
      </div>
      <slot />
    </div>

    <div
      v-if="cache?.warning"
      role="status"
      aria-live="polite"
      class="flex items-start gap-2 rounded-lg border border-amber-500/30 bg-amber-500/10 px-3 py-2 text-xs leading-relaxed text-amber-300"
    >
      <el-icon :size="14" class="mt-0.5 shrink-0 text-amber-400" aria-hidden="true">
        <WarningFilled />
      </el-icon>
      <span class="min-w-0 flex-1">{{ cache.warning }}</span>
    </div>

    <div
      v-if="notice?.message"
      role="status"
      aria-live="polite"
      class="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-c-border bg-c-surface-2 px-3 py-2 text-xs text-c-secondary"
    >
      <span class="min-w-0 flex-1">{{ notice.message }}</span>
      <button
        v-if="notice.url"
        type="button"
        class="shrink-0 font-medium text-brand-400 hover:underline"
        @click="openNoticeUrl"
      >
        {{ t('ainews.cache.viewDetail') }}
      </button>
    </div>
  </div>
</template>

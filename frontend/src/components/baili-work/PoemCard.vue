<script setup lang="ts">
/**
 * 仪表盘诗词卡片。
 *
 * 与 GetDashboard 的 10 秒轮询解耦：本组件自己只在挂载时取一首，
 * 用户点「换一首」才再次请求，避免高频打第三方接口。
 * 抓取失败只在卡片内降级，不影响仪表盘其余区域。
 */
import { onBeforeUnmount, onMounted, ref } from 'vue'

import { fetchDashboardPoem, isWailsRuntime, logger } from '@/api/backend'
import { useI18n } from '@/i18n'
import type { DashboardPoem } from '@/types/dashboard'

const { t } = useI18n()

const poem = ref<DashboardPoem | null>(null)
const loading = ref(false)

let disposed = false
let inFlight = false

function unavailable(message: string): DashboardPoem {
  return {
    available: false,
    message,
    title: '',
    author: '',
    dynasty: '',
    type: '',
    content: [],
    fetchedAt: '',
  }
}

async function load(): Promise<void> {
  if (inFlight || disposed) return
  inFlight = true
  loading.value = true
  try {
    if (!isWailsRuntime()) {
      if (import.meta.env.DEV) {
        const mod = await import('@/api/preview-dashboard')
        poem.value = mod.previewPoem()
      } else {
        poem.value = unavailable(t('poem.previewUnavailable'))
      }
    } else {
      poem.value = await fetchDashboardPoem()
    }
  } catch (err) {
    const message = err instanceof Error ? err.message : String(err)
    poem.value = unavailable(message)
    logger.warn('加载随机诗词失败', message)
  } finally {
    loading.value = false
    inFlight = false
  }
}

onMounted(() => {
  void load()
})

onBeforeUnmount(() => {
  disposed = true
})
</script>

<template>
  <section v-if="poem" class="poem-card rise" style="--i: 1">
    <div class="poem-head">
      <div class="flex min-w-0 items-center gap-2">
        <span class="poem-mark">{{ t('poem.mark') }}</span>
        <span class="wb-eyebrow">{{ t('poem.eyebrow') }}</span>
      </div>
      <button
        type="button"
        class="poem-refresh"
        :disabled="loading"
        :title="t('poem.refreshTip')"
        @click="load()"
      >
        <el-icon class="text-[12px]" :class="loading ? 'is-loading' : ''"><Refresh /></el-icon>
        <span>{{ t('poem.refreshBtn') }}</span>
      </button>
    </div>

    <p v-if="!poem.available" class="poem-fallback">
      {{ poem.message || t('poem.fallback') }}
    </p>

    <template v-else>
      <p class="poem-title font-display">
        <span class="text-c-secondary">{{ poem.dynasty }} · {{ poem.author }}</span>
        <span class="text-c-strong">《{{ poem.title }}》</span>
      </p>
      <div v-if="poem.content.length" class="poem-body font-display">
        <p v-for="(line, i) in poem.content" :key="i" class="poem-line">{{ line }}</p>
      </div>
      <p class="poem-source">
        {{ poem.type ? `${poem.type} · ` : '' }}poetry.palemoky.com
      </p>
    </template>
  </section>
</template>

<style scoped>
.poem-card {
  position: relative;
  overflow: hidden;
  border: 1px solid var(--c-border);
  border-radius: 10px;
  background: var(--c-surface-2);
  box-shadow: var(--c-shadow-card);
  padding: 13px 18px 14px 20px;
  animation: poem-rise 360ms cubic-bezier(0.16, 1, 0.3, 1) backwards;
  animation-delay: calc(var(--i, 0) * 40ms);
}

.poem-card::before {
  content: '';
  position: absolute;
  top: 14px;
  bottom: 14px;
  left: 0;
  width: 2px;
  border-radius: 0 2px 2px 0;
  background: rgb(var(--ac-brand-500));
}

.poem-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.poem-mark {
  display: inline-flex;
  width: 20px;
  height: 20px;
  align-items: center;
  justify-content: center;
  border-radius: 6px;
  background: var(--c-fill);
  color: var(--c-strong);
  font-family: var(--el-font-family, serif);
  font-size: 11px;
  line-height: 1;
}

.poem-refresh {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  gap: 4px;
  border-radius: 6px;
  padding: 4px 8px;
  color: var(--c-muted);
  font-size: 11px;
  line-height: 1;
  transition: background-color 160ms ease, color 160ms ease;
}

.poem-refresh:hover:not(:disabled) {
  background: var(--c-fill-faint);
  color: var(--c-strong);
}

.poem-refresh:disabled {
  cursor: progress;
  opacity: 0.6;
}

.poem-title {
  margin-top: 10px;
  font-size: 13px;
  font-weight: 600;
  letter-spacing: 0.02em;
}

.poem-body {
  margin-top: 7px;
  column-count: 1;
  column-gap: 32px;
  color: var(--c-secondary);
  font-size: 12px;
  line-height: 1.85;
}

.poem-line {
  break-inside: avoid;
}

.poem-source {
  margin-top: 8px;
  color: var(--c-placeholder);
  font-size: 10px;
}

.poem-fallback {
  margin-top: 10px;
  color: var(--c-warning);
  font-size: 12px;
}

@media (min-width: 900px) {
  .poem-body {
    column-count: 2;
  }
}

@keyframes poem-rise {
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

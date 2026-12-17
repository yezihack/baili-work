<script setup lang="ts">
/**
 * 仪表盘「每日诗」卡片。
 *
 * 与 GetDashboard 的 10 秒轮询解耦：本组件只在挂载时取一首，
 * 用户点「换一首」才再次请求，避免高频打第三方接口。
 * 默认仅紧凑展示 1–2 句最具代表性的经典诗句，控制首屏纵向占用；
 * 用户点击诗句或「展开全诗」即可展开阅读完整诗词，切换新诗自动收起。
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'

import { fetchDashboardPoem, isWailsRuntime, logger } from '@/api/backend'
import { useI18n } from '@/i18n'
import type { DashboardPoem } from '@/types/dashboard'
import { selectPoemExcerpt } from '@/utils/poem-excerpt'

const { t } = useI18n()

const poem = ref<DashboardPoem | null>(null)
const loading = ref(false)
const expanded = ref(false)

let disposed = false
let inFlight = false

const excerpt = computed(() => selectPoemExcerpt(poem.value?.content))
const classicIndexSet = computed(() => new Set(excerpt.value.indices))
const multiColumnBody = computed(() => (poem.value?.content.length ?? 0) > 4)

const attribution = computed(() => {
  const p = poem.value
  if (!p) return ''
  const who = [p.dynasty, p.author].filter(Boolean).join(' · ')
  return p.title ? `${who}${who ? ' ' : ''}《${p.title}》` : who
})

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
    expanded.value = false
  } catch (err) {
    const message = err instanceof Error ? err.message : String(err)
    poem.value = unavailable(message)
    expanded.value = false
    logger.warn('加载随机诗词失败', message)
  } finally {
    loading.value = false
    inFlight = false
  }
}

function toggleExpanded(): void {
  if (!excerpt.value.hasMore) return
  expanded.value = !expanded.value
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
        <span class="wb-eyebrow shrink-0">{{ t('poem.eyebrow') }}</span>
        <template v-if="poem.available && attribution && !expanded">
          <span class="poem-sep" aria-hidden="true" />
          <span class="poem-meta font-display" :title="attribution">
            <span v-if="poem.dynasty || poem.author" class="text-c-muted">
              {{ [poem.dynasty, poem.author].filter(Boolean).join(' · ') }}
            </span>
            <span v-if="poem.title" class="text-c-secondary">《{{ poem.title }}》</span>
          </span>
        </template>
      </div>

      <div class="flex shrink-0 items-center gap-1">
        <button
          v-if="poem.available && excerpt.hasMore"
          type="button"
          class="poem-action"
          :aria-expanded="expanded"
          :title="expanded ? t('poem.collapseTip') : t('poem.expandTip', { count: excerpt.totalLines })"
          @click="toggleExpanded()"
        >
          <span>{{ expanded ? t('poem.collapseBtn') : t('poem.expandBtn') }}</span>
          <el-icon class="poem-chevron text-[11px]" :class="{ 'is-open': expanded }">
            <ArrowDown />
          </el-icon>
        </button>
        <button
          type="button"
          class="poem-action"
          :disabled="loading"
          :title="t('poem.refreshTip')"
          @click="load()"
        >
          <el-icon class="text-[12px]" :class="loading ? 'is-loading' : ''"><Refresh /></el-icon>
          <span>{{ t('poem.refreshBtn') }}</span>
        </button>
      </div>
    </div>

    <p v-if="!poem.available" class="poem-fallback">
      {{ poem.message || t('poem.fallback') }}
    </p>

    <template v-else-if="excerpt.lines.length">
      <!-- 默认紧凑态：仅显示 1–2 句经典诗句，点击可展开阅读全诗 -->
      <button
        v-if="!expanded && excerpt.hasMore"
        type="button"
        class="poem-excerpt font-display"
        :title="t('poem.clickExpandTip', { count: excerpt.totalLines })"
        @click="expanded = true"
      >
        <span v-for="(line, i) in excerpt.lines" :key="i" class="poem-excerpt-line">{{ line }}</span>
      </button>
      <div
        v-else-if="!expanded"
        class="poem-excerpt poem-excerpt--static font-display"
      >
        <span v-for="(line, i) in excerpt.lines" :key="i" class="poem-excerpt-line">{{ line }}</span>
      </div>

      <!-- 展开态：完整诗词内容，经典句保留轻度高亮以呼应折叠态 -->
      <div v-else class="poem-full">
        <p v-if="poem.title" class="poem-title font-display">
          <span v-if="poem.dynasty || poem.author" class="text-c-secondary">
            {{ [poem.dynasty, poem.author].filter(Boolean).join(' · ') }}
          </span>
          <span class="text-c-strong">《{{ poem.title }}》</span>
        </p>
        <div
          class="poem-body font-display"
          :class="{ 'poem-body--cols': multiColumnBody }"
        >
          <p
            v-for="(line, i) in poem.content"
            :key="i"
            class="poem-line"
            :class="{ 'is-classic': classicIndexSet.has(i) }"
          >
            {{ line }}
          </p>
        </div>
        <p class="poem-source">
          {{ poem.type ? `${poem.type} · ` : '' }}{{ t('poem.totalLines', { count: excerpt.totalLines }) }} · poetry.palemoky.com
        </p>
      </div>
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
  padding: 10px 16px 11px 18px;
  animation: poem-rise 360ms cubic-bezier(0.16, 1, 0.3, 1) backwards;
  animation-delay: calc(var(--i, 0) * 40ms);
}

.poem-card::before {
  content: '';
  position: absolute;
  top: 11px;
  bottom: 11px;
  left: 0;
  width: 2px;
  border-radius: 0 2px 2px 0;
  background: rgb(var(--ac-brand-500));
}

.poem-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.poem-mark {
  display: inline-flex;
  width: 20px;
  height: 20px;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  border-radius: 6px;
  background: var(--c-fill);
  color: var(--c-strong);
  font-family: var(--el-font-family, serif);
  font-size: 11px;
  line-height: 1;
}

.poem-sep {
  width: 1px;
  height: 11px;
  flex-shrink: 0;
  background: var(--c-divider);
}

.poem-meta {
  min-width: 0;
  overflow: hidden;
  font-size: 11.5px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.poem-action {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  gap: 3px;
  border-radius: 6px;
  padding: 3px 7px;
  color: var(--c-muted);
  font-size: 11px;
  line-height: 1.2;
  cursor: pointer;
  transition: background-color 160ms ease, color 160ms ease;
}

.poem-action:hover:not(:disabled) {
  background: var(--c-fill-faint);
  color: var(--c-strong);
}

.poem-action:focus-visible,
.poem-excerpt:focus-visible {
  outline: 2px solid rgb(var(--ac-brand-500));
  outline-offset: 1px;
}

.poem-action:disabled {
  cursor: progress;
  opacity: 0.6;
}

.poem-chevron {
  transition: transform 180ms cubic-bezier(0.16, 1, 0.3, 1);
}

.poem-chevron.is-open {
  transform: rotate(180deg);
}

.poem-excerpt {
  display: flex;
  width: 100%;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 2px 8px;
  margin-top: 6px;
  margin-left: -4px;
  border-radius: 6px;
  padding: 2px 4px;
  color: var(--c-strong);
  font-size: 13.5px;
  font-weight: 500;
  line-height: 1.6;
  letter-spacing: 0.02em;
  text-align: left;
  cursor: pointer;
  transition: background-color 160ms ease;
}

.poem-excerpt:hover {
  background: var(--c-fill-faint);
}

.poem-excerpt--static {
  cursor: default;
}

.poem-excerpt--static:hover {
  background: transparent;
}

.poem-full {
  margin-top: 8px;
  border-top: 1px solid var(--c-border-soft);
  padding-top: 8px;
}

.poem-title {
  font-size: 12.5px;
  font-weight: 600;
  letter-spacing: 0.02em;
}

.poem-body {
  margin-top: 6px;
  column-count: 1;
  column-gap: 32px;
  color: var(--c-secondary);
  font-size: 12.5px;
  line-height: 1.85;
}

.poem-line {
  break-inside: avoid;
}

.poem-line.is-classic {
  color: var(--c-strong);
  font-weight: 500;
}

.poem-source {
  margin-top: 8px;
  color: var(--c-placeholder);
  font-size: 10px;
}

.poem-fallback {
  margin-top: 8px;
  color: var(--c-warning);
  font-size: 12px;
}

@media (min-width: 900px) {
  .poem-body--cols {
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

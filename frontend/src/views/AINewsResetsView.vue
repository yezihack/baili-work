<script setup lang="ts">
/**
 * AI 新闻 → 额度重置监控（对接 /api/v1/{codex|antigravity|claude|grok-bot}-resets[/recent]）。
 *
 * 默认调用轻量 /recent 端点（近 7 天），可按需切换完整历史；
 * 优先展示 displayLabel 与 presentation 展示口径，保留原帖中文翻译与英文原文核对。
 */
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { Refresh, TopRight, WarningFilled } from '@element-plus/icons-vue'

import AINewsCacheBar from '@/components/ainews/AINewsCacheBar.vue'
import { fetchAINewsResets, openNewsLink } from '@/api/ainews'
import { useI18n } from '@/i18n'
import {
  AINEWS_RESET_PROVIDERS,
  type AINewsResetProvider,
  type AINewsResetsResult,
} from '@/types/ainews'
import {
  formatMonitorStatus,
  formatNewsDateTime,
  formatNewsRelativeTime,
  formatResetStatus,
} from '@/utils/ainews'

const { t, locale } = useI18n()

const provider = ref<AINewsResetProvider>('codex')
const recentOnly = ref(true)
const loading = ref(false)
const error = ref('')
const data = ref<AINewsResetsResult | null>(null)

// 控制单条原帖或动态是否展开英文原文
const showOriginal = reactive<Record<string, boolean>>({})

let loadSeq = 0

const activeProviderInfo = computed(
  () => AINEWS_RESET_PROVIDERS.find((p) => p.key === provider.value) ?? AINEWS_RESET_PROVIDERS[0],
)

const monitorMeta = computed(() => formatMonitorStatus(data.value?.monitor?.status, locale.value))

function statusToneClass(tone: string): string {
  switch (tone) {
    case 'success':
      return 'border-emerald-500/40 bg-emerald-500/15 text-emerald-300'
    case 'brand':
      return 'border-brand-500/40 bg-brand-500/15 text-brand-300'
    case 'sky':
      return 'border-sky-400/40 bg-sky-500/15 text-sky-300'
    case 'warning':
      return 'border-amber-400/40 bg-amber-500/15 text-amber-300'
    case 'danger':
      return 'border-rose-500/40 bg-rose-500/15 text-rose-300'
    default:
      return 'border-c-border bg-c-fill-faint text-c-muted'
  }
}

function toggleOriginal(key: string): void {
  showOriginal[key] = !showOriginal[key]
}

async function load(forceRefresh = false): Promise<void> {
  const seq = ++loadSeq
  loading.value = true
  error.value = ''
  try {
    const res = await fetchAINewsResets(provider.value, recentOnly.value, forceRefresh)
    if (seq !== loadSeq) return
    data.value = res
  } catch (err) {
    if (seq !== loadSeq) return
    error.value = err instanceof Error ? err.message : String(err)
  } finally {
    if (seq === loadSeq) loading.value = false
  }
}

function openExternalSafe(url?: string): void {
  void openNewsLink(url)
}

watch([provider, recentOnly], () => {
  void load(false)
})

onMounted(() => {
  void load(false)
})
</script>

<template>
  <main class="ainews-scroll h-full min-h-0 overflow-y-auto">
    <div class="mx-auto max-w-5xl space-y-4 px-6 py-5">
      <!-- 顶部栏 -->
      <header class="flex flex-wrap items-start justify-between gap-3">
        <div class="min-w-0">
          <p class="wb-eyebrow">{{ t('ainews.resets.eyebrow') }}</p>
          <h1 class="mt-0.5 text-lg font-semibold text-c-strong">{{ t('ainews.resets.title') }}</h1>
          <p class="mt-0.5 text-xs text-c-muted">
            {{ t('ainews.resets.subtitle') }}
          </p>
        </div>

        <div class="flex shrink-0 items-center gap-2">
          <div
            class="inline-flex rounded-lg border border-c-border bg-c-surface p-0.5 text-xs"
            role="group"
            :aria-label="t('ainews.resets.rangeAria')"
          >
            <button
              type="button"
              :aria-pressed="recentOnly"
              class="rounded-md px-2.5 py-1 transition-colors"
              :class="
                recentOnly
                  ? 'bg-brand-500/20 font-medium text-brand-300'
                  : 'text-c-muted hover:text-c-text'
              "
              @click="recentOnly = true"
            >
              {{ t('ainews.resets.recent') }}
            </button>
            <button
              type="button"
              :aria-pressed="!recentOnly"
              class="rounded-md px-2.5 py-1 transition-colors"
              :class="
                !recentOnly
                  ? 'bg-brand-500/20 font-medium text-brand-300'
                  : 'text-c-muted hover:text-c-text'
              "
              @click="recentOnly = false"
            >
              {{ t('ainews.resets.fullHistory') }}
            </button>
          </div>

          <el-button size="small" :loading="loading" @click="load(true)">
            <el-icon class="mr-1" aria-hidden="true"><Refresh /></el-icon>
            {{ t('common.refresh') }}
          </el-button>
        </div>
      </header>

      <!-- 产品切换卡片条 -->
      <nav :aria-label="t('ainews.resets.providerAria')" class="grid grid-cols-2 gap-2.5 sm:grid-cols-4">
        <button
          v-for="p in AINEWS_RESET_PROVIDERS"
          :key="p.key"
          type="button"
          :aria-pressed="provider === p.key"
          class="rounded-xl border px-3.5 py-2.5 text-left transition-colors"
          :class="
            provider === p.key
              ? 'border-brand-500/55 bg-brand-500/12 text-c-strong'
              : 'border-c-border bg-c-surface-2 text-c-secondary hover:border-c-border-strong'
          "
          @click="provider = p.key"
        >
          <div class="text-sm font-semibold">{{ p.label }}</div>
          <div class="mt-0.5 truncate text-[11px] text-c-placeholder">
            {{ t('ainews.resets.tracking', { accounts: p.accounts }) }}
          </div>
        </button>
      </nav>

      <!-- 缓存与监控状态条 -->
      <AINewsCacheBar
        :cache="data?.cache"
        :notice="data?.notice"
        :source-url="`https://aihot.news/${provider}-reset`"
      >
        <div v-if="data" class="flex flex-wrap items-center gap-2 text-[11.5px]">
          <span
            class="inline-flex items-center gap-1 rounded-md border px-2 py-0.5 text-[11px]"
            :class="statusToneClass(monitorMeta.tone)"
          >
            {{ monitorMeta.label }}
          </span>
          <span v-if="data.checkedAt" class="text-c-placeholder">
            {{ t('ainews.resets.checkedAt', { time: formatNewsDateTime(data.checkedAt) }) }}
          </span>
        </div>
      </AINewsCacheBar>

      <!-- 错误提示 -->
      <div
        v-if="error && !loading"
        role="alert"
        class="wb-card flex items-center justify-between gap-3 border-rose-500/35 p-4 text-xs text-rose-400"
      >
        <span>{{ error }}</span>
        <el-button size="small" type="primary" plain @click="load(true)">{{ t('common.retry') }}</el-button>
      </div>

      <div v-if="loading && !data" class="space-y-3">
        <div v-for="n in 3" :key="n" class="wb-card p-4">
          <el-skeleton :rows="4" animated />
        </div>
      </div>

      <template v-else-if="data">
        <!-- 服务中断告警（存在 outage 时展示） -->
        <section
          v-if="data.outage"
          role="status"
          class="wb-card border-amber-500/40 bg-amber-500/8 p-4"
        >
          <div class="flex flex-wrap items-start justify-between gap-2">
            <div class="flex items-center gap-2 text-xs font-semibold text-amber-300">
              <el-icon :size="15" aria-hidden="true"><WarningFilled /></el-icon>
              <span>{{ t('ainews.resets.outageTitle', { provider: activeProviderInfo.label }) }}</span>
              <span v-if="data.outage.author" class="font-mono text-[11px] font-normal text-amber-200/80">
                @{{ data.outage.author }}
              </span>
            </div>
            <button
              v-if="data.outage.url"
              type="button"
              class="inline-flex items-center gap-0.5 text-xs text-amber-300 hover:underline"
              @click="openExternalSafe(data.outage.url)"
            >
              <span>{{ t('ainews.resets.viewPost') }}</span>
              <el-icon :size="12" aria-hidden="true"><TopRight /></el-icon>
            </button>
          </div>
          <p class="mt-2 text-[13px] leading-relaxed text-c-text">
            {{ data.outage.text || data.outage.originalText }}
          </p>
          <div class="mt-2 flex flex-wrap items-center gap-3 text-[11px] text-c-muted">
            <span v-if="data.outage.publishedAt">
              {{ t('ainews.resets.outagePublished', { time: formatNewsDateTime(data.outage.publishedAt) }) }}
            </span>
            <span v-if="data.outage.recoveredAt" class="text-emerald-300">
              {{ t('ainews.resets.outageRecovered', { time: formatNewsDateTime(data.outage.recoveredAt) }) }}
            </span>
          </div>
        </section>

        <!-- 重置事件列表 -->
        <section class="space-y-3" :aria-label="t('ainews.resets.eventsAria')">
          <div class="flex items-center justify-between gap-2">
            <h2 class="wb-section-title">
              {{ t('ainews.resets.eventsTitle', { provider: activeProviderInfo.label, count: data.events.length }) }}
            </h2>
            <span v-if="data.historyFrom" class="text-[11px] text-c-placeholder">
              {{
                t('ainews.resets.historyFrom', {
                  time: formatNewsDateTime(data.historyFrom),
                  tz: data.timezone || 'Asia/Shanghai',
                })
              }}
            </span>
          </div>

          <div v-if="data.events.length === 0" class="wb-card py-10 text-center text-xs text-c-muted">
            {{ recentOnly ? t('ainews.resets.emptyRecent') : t('ainews.resets.emptyAll') }}
          </div>

          <article
            v-for="ev in data.events"
            :key="ev.id"
            class="wb-card space-y-3 p-4"
          >
            <header class="flex flex-wrap items-start justify-between gap-2">
              <div class="min-w-0 flex-1 space-y-1.5">
                <div class="flex flex-wrap items-center gap-1.5">
                  <span
                    class="rounded-md border border-brand-500/35 bg-brand-500/12 px-2 py-0.5 text-[11px] font-medium text-brand-300"
                  >
                    {{ ev.displayLabel || ev.label || t('ainews.resets.defaultEventLabel') }}
                  </span>
                  <span
                    class="rounded-md border px-2 py-0.5 text-[11px] font-medium"
                    :class="statusToneClass(formatResetStatus(ev.presentation?.status, ev.status, locale).tone)"
                  >
                    {{ formatResetStatus(ev.presentation?.status, ev.status, locale).label }}
                  </span>
                  <span
                    v-if="ev.occurredOn"
                    class="font-mono text-[11px] text-c-placeholder"
                  >
                    {{ ev.occurredOn }}
                  </span>
                </div>
                <h3 class="text-[15px] font-semibold leading-snug text-c-strong">
                  {{ ev.title }}
                </h3>
              </div>

              <button
                v-if="ev.url"
                type="button"
                class="inline-flex shrink-0 items-center gap-1 rounded-md px-2 py-1 text-xs text-c-muted transition-colors hover:bg-c-fill hover:text-brand-300"
                @click="openExternalSafe(ev.url)"
              >
                <span>AIHOT</span>
                <el-icon :size="12" aria-hidden="true"><TopRight /></el-icon>
              </button>
            </header>

            <!-- 适用范围与时间窗口 -->
            <div class="grid gap-2 rounded-lg border border-c-border-soft bg-c-bg/75 p-3 text-xs sm:grid-cols-2">
              <div v-if="ev.presentation?.scopeLabel || ev.presentation?.audienceZh || ev.scope">
                <span class="text-c-placeholder">{{ t('ainews.resets.fieldScope') }}</span>
                <span class="text-c-text">
                  {{ ev.presentation?.scopeLabel || ev.presentation?.audienceZh || ev.scope }}
                </span>
              </div>
              <div v-if="ev.presentation?.productsZh">
                <span class="text-c-placeholder">{{ t('ainews.resets.fieldProducts') }}</span>
                <span class="text-c-text">{{ ev.presentation.productsZh }}</span>
              </div>
              <div v-if="ev.schedule?.label">
                <span class="text-c-placeholder">{{ t('ainews.resets.fieldSchedule') }}</span>
                <span class="text-c-text">{{ ev.schedule.label }}</span>
              </div>
              <div v-if="ev.confirmedAt">
                <span class="text-c-placeholder">{{ t('ainews.resets.fieldConfirmed') }}</span>
                <span class="font-mono text-emerald-300">{{ formatNewsDateTime(ev.confirmedAt) }}</span>
              </div>
              <div v-else-if="ev.createdAt">
                <span class="text-c-placeholder">{{ t('ainews.resets.fieldRecorded') }}</span>
                <span class="font-mono text-c-secondary">{{ formatNewsDateTime(ev.createdAt) }}</span>
              </div>
            </div>

            <!-- 未确认时的 AIHOT 落地窗口估算 -->
            <div
              v-if="ev.estimate"
              class="rounded-lg border border-sky-500/30 bg-sky-500/8 px-3 py-2 text-xs leading-relaxed text-sky-300"
            >
              <span class="font-medium">{{ t('ainews.resets.estimateLabel') }}</span>
              <span>{{ ev.estimate.label }}</span>
              <span v-if="ev.estimate.reason" class="text-c-muted">
                {{ t('ainews.resets.estimateReason', { reason: ev.estimate.reason }) }}
              </span>
            </div>

            <!-- 依据原帖 -->
            <details v-if="ev.posts?.length" class="rounded-lg border border-c-border-soft bg-c-surface">
              <summary class="cursor-pointer select-none px-3 py-2 text-xs font-medium text-c-secondary hover:text-c-strong">
                {{ t('ainews.resets.expandPosts', { count: ev.posts.length }) }}
              </summary>
              <div class="space-y-2.5 border-t border-c-border-soft p-3">
                <div
                  v-for="post in ev.posts"
                  :key="post.id"
                  class="rounded-lg border border-c-border-soft bg-c-bg p-3 text-xs"
                >
                  <div class="flex flex-wrap items-center justify-between gap-2 text-[11px] text-c-placeholder">
                    <div class="flex items-center gap-1.5">
                      <span v-if="post.author" class="font-mono font-medium text-c-secondary">
                        @{{ post.author }}
                      </span>
                      <span v-if="post.stage" class="rounded bg-c-fill px-1.5 py-0.5 text-[10px]">
                        {{ post.stage }}
                      </span>
                    </div>
                    <div class="flex items-center gap-2">
                      <time v-if="post.publishedAt" class="font-mono">
                        {{ formatNewsDateTime(post.publishedAt) }}
                      </time>
                      <button
                        v-if="post.url"
                        type="button"
                        class="text-brand-400 hover:underline"
                        @click="openExternalSafe(post.url)"
                      >
                        {{ t('ainews.resets.postLink') }}
                      </button>
                    </div>
                  </div>
                  <p class="mt-2 whitespace-pre-line text-[12.5px] leading-relaxed text-c-text">
                    {{ post.fullText || post.text }}
                  </p>
                  <div v-if="post.fullOriginalText || post.originalText" class="mt-2">
                    <button
                      type="button"
                      class="text-[11px] text-c-muted hover:text-brand-300"
                      @click="toggleOriginal(`post-${post.id}`)"
                    >
                      {{
                        showOriginal[`post-${post.id}`]
                          ? t('ainews.resets.hideOriginal')
                          : t('ainews.resets.showOriginal')
                      }}
                    </button>
                    <p
                      v-if="showOriginal[`post-${post.id}`]"
                      class="mt-1.5 whitespace-pre-line rounded bg-c-surface-2 p-2 font-mono text-[11px] leading-relaxed text-c-muted"
                    >
                      {{ post.fullOriginalText || post.originalText }}
                    </p>
                  </div>
                </div>
              </div>
            </details>
          </article>
        </section>

        <!-- 被监控账号近期动态 -->
        <section v-if="data.activities?.length" class="space-y-2.5 pt-2" :aria-label="t('ainews.resets.activitiesAria')">
          <h2 class="wb-section-title">
            {{ t('ainews.resets.activitiesTitle', { count: data.activities.length }) }}
          </h2>
          <div class="space-y-2">
            <article
              v-for="act in data.activities"
              :key="act.id"
              class="wb-panel p-3.5 text-xs"
            >
              <div class="flex flex-wrap items-center justify-between gap-2 text-[11px] text-c-placeholder">
                <div class="flex flex-wrap items-center gap-1.5">
                  <span v-if="act.author" class="font-mono font-medium text-c-secondary">
                    @{{ act.author }}
                  </span>
                  <span
                    class="rounded border px-1.5 py-0.5 text-[10px]"
                    :class="
                      act.statusChanged
                        ? 'border-brand-500/40 bg-brand-500/12 text-brand-300'
                        : 'border-c-border bg-c-fill-faint text-c-muted'
                    "
                  >
                    {{
                      act.statusChanged
                        ? act.action || t('ainews.resets.statusUpdated')
                        : t('ainews.resets.relatedActivity')
                    }}
                  </span>
                </div>
                <div class="flex items-center gap-2">
                  <time v-if="act.publishedAt" :title="formatNewsDateTime(act.publishedAt)">
                    {{ formatNewsRelativeTime(act.publishedAt, undefined, locale) }}
                  </time>
                  <button
                    v-if="act.url"
                    type="button"
                    class="text-brand-400 hover:underline"
                    @click="openExternalSafe(act.url)"
                  >
                    {{ t('ainews.resets.postLink') }}
                  </button>
                </div>
              </div>
              <p class="mt-2 whitespace-pre-line text-[12.5px] leading-relaxed text-c-text">
                {{ act.text || act.originalText }}
              </p>
              <div v-if="act.text && act.originalText" class="mt-1.5">
                <button
                  type="button"
                  class="text-[11px] text-c-muted hover:text-brand-300"
                  @click="toggleOriginal(`act-${act.id}`)"
                >
                  {{
                    showOriginal[`act-${act.id}`]
                      ? t('ainews.resets.hideOriginal')
                      : t('ainews.resets.showOriginal')
                  }}
                </button>
                <p
                  v-if="showOriginal[`act-${act.id}`]"
                  class="mt-1.5 whitespace-pre-line rounded bg-c-bg p-2 font-mono text-[11px] leading-relaxed text-c-muted"
                >
                  {{ act.originalText }}
                </p>
              </div>
            </article>
          </div>
        </section>
      </template>
    </div>
  </main>
</template>

<style scoped>
.ainews-scroll {
  scrollbar-gutter: stable;
  overscroll-behavior: contain;
}
</style>

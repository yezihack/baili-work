<script setup lang="ts">
/**
 * 榜单「卡片模式」下的单张仓库卡片。
 *
 * 与列表行 TrendRow 同源数据，但卡片更精简，只保留四件事：
 *   - 名次（含名次变化小标），编号行右上带「复制地址 + 收藏」小图标；
 *   - 仓库名（点击打开仓库）+ 语言；
 *   - 简介（中文优先，英文兜底）；
 *   - 涨星读数带。
 * AI 解读 / 浏览器外链等次要操作在卡片模式隐藏，
 * 需要时用右上角切换回列表模式即可。
 *
 * 卡片宽度由父级流体网格决定，本组件只负责把内容铺满容器高度，
 * 底部读数带用 mt-auto 顶到底，保证一行里各卡片高度一致。
 */
import { computed } from 'vue'

import { getDateLocale, useI18n } from '@/i18n'
import type { TrendItem } from '@/types/trendshift'
import FavoriteStar from '@/components/trend/FavoriteStar.vue'
import CopyRepoButton from '@/components/trend/CopyRepoButton.vue'

const { t, locale } = useI18n()

const props = defineProps<{
  item: TrendItem
  /** 本榜最大涨星数，用于把读数换算成条宽 */
  maxGain: number
  /** 是否已收藏 */
  fav: boolean
  /** 入场错峰序号 */
  index: number
}>()

const emit = defineEmits<{
  (e: 'open', item: TrendItem): void
  (e: 'fav', item: TrendItem, ev: MouseEvent): void
}>()

/** 完整仓库地址：后端下发优先，缺失时按 owner/name 拼 GitHub 地址 */
const repoUrl = computed(() => props.item.repo_url || `https://github.com/${props.item.repo}`)

/** 实时提及榜看的是讨论热度，读数带换成点赞数 */
const isMention = computed(() => props.item.mention_platforms.length > 0)

const gainValue = computed(() => (isMention.value ? props.item.like_count : props.item.stars_gained))

const gainLabel = computed(() => (isMention.value ? t('trend.gain.mention') : t('trend.gain.stars')))

const gainPct = computed(() => {
  const max = props.maxGain || 0
  if (max <= 0) return 0
  return Math.max(2, Math.min(100, (gainValue.value / max) * 100))
})

/** 名次变化：首次上榜 / 上升 / 下降 / 持平 */
const delta = computed(() => {
  const it = props.item
  if (it.is_new || !it.prev_rank) {
    return { text: 'NEW', tone: 'new' as const, title: t('trend.delta.new') }
  }
  if (it.rank_change > 0) {
    return {
      text: `▲${it.rank_change}`,
      tone: 'up' as const,
      title: t('trend.delta.up', { count: it.rank_change }),
    }
  }
  if (it.rank_change < 0) {
    const diff = Math.abs(it.rank_change)
    return {
      text: `▼${diff}`,
      tone: 'down' as const,
      title: t('trend.delta.down', { count: diff }),
    }
  }
  return { text: '—', tone: 'flat' as const, title: t('trend.delta.flat') }
})

const descPrimary = computed(() => {
  const it = props.item
  if (locale.value === 'zh-CN') {
    return it.description_zh
      ? { text: it.description_zh, fallback: false }
      : { text: it.description, fallback: true }
  }
  return it.description
    ? { text: it.description, fallback: false }
    : { text: it.description_zh, fallback: true }
})

const deltaClass = computed(() => {
  if (delta.value.tone === 'up') return 'text-rose-400'
  if (delta.value.tone === 'down') return 'text-emerald-400'
  if (delta.value.tone === 'new') return 'text-brand-400'
  return 'text-c-placeholder'
})

/** 前三名给一点材质差异 */
const top = computed(() => props.item.rank <= 3)

/** 千分位；0 视为无数据 */
function fmt(v: number): string {
  if (!v) return '—'
  return v.toLocaleString(getDateLocale())
}

/** 涨星简写：3860 → 3.9k */
function fmtGain(v: number): string {
  if (!v) return '—'
  if (v >= 10000) return `${(v / 1000).toFixed(0)}k`
  if (v >= 1000) return `${(v / 1000).toFixed(1)}k`
  return String(v)
}
</script>

<template>
  <article class="tcard group relative flex flex-col" :style="`--i: ${index}`">
    <!-- 顶部细标：hover 时由短变长 -->
    <span class="rail" :class="top ? 'rail-top' : ''" aria-hidden="true" />

    <!-- 头部：名次变化 + 仓库名 + 收藏 -->
    <div class="px-3.5 pb-2 pt-3">
      <div class="flex items-center gap-2">
        <span
          class="font-mono text-[11px] font-semibold leading-none tabular-nums"
          :class="top ? 'text-brand-300' : 'text-c-placeholder'"
        >
          {{ String(item.rank).padStart(2, '0') }}
        </span>
        <span
          class="font-mono text-[9.5px] leading-none tabular-nums"
          :class="deltaClass"
          :title="delta.title"
        >
          {{ delta.text }}
        </span>
        <!-- 编号行右侧：复制地址 + 收藏，两枚小图标同簇 -->
        <span class="ml-auto flex items-center gap-0.5">
          <CopyRepoButton class="card-copy" :url="repoUrl" :size="13" />
          <button
            type="button"
            class="fav-btn"
            :class="fav ? 'fav-on' : ''"
            :title="fav ? t('trend.fav.remove') : t('trend.fav.add')"
            :aria-label="fav ? t('trend.fav.remove') : t('trend.fav.add')"
            :aria-pressed="fav"
            @click="emit('fav', item, $event)"
          >
            <FavoriteStar :on="fav" :size="15" />
          </button>
        </span>
      </div>

      <button type="button" class="repo mt-1.5" @click="emit('open', item)">
        {{ item.repo }}
      </button>

      <div class="mt-1.5 flex flex-wrap items-center gap-1.5">
        <span v-if="item.language" class="lang">{{ item.language }}</span>
        <span v-for="p in item.mention_platforms" :key="p" class="platform">{{ p }}</span>
      </div>
    </div>

    <!-- 简介：按当前语言优先展示对应简介；固定两行高度，保证同排卡片对齐 -->
    <div class="min-h-[44px] px-3.5">
      <p v-if="descPrimary.text" class="desc" :class="descPrimary.fallback ? 'desc-en' : ''">
        {{ descPrimary.text }}
      </p>
    </div>

    <!-- 底部读数带：mt-auto 顶到卡片底部 -->
    <div class="mt-auto px-3.5 pb-3 pt-2">
      <div class="flex items-baseline justify-between gap-2">
        <span class="text-[9px] uppercase tracking-[0.08em] text-c-placeholder">{{ gainLabel }}</span>
        <span
          class="font-mono text-[13px] font-semibold leading-none tabular-nums"
          :class="isMention ? 'text-sky-300' : 'text-rose-400'"
          :title="t('trend.card.gainTip', { label: gainLabel, value: fmt(gainValue) })"
        >
          {{ gainValue ? `${isMention ? '' : '+'}${fmtGain(gainValue)}` : '—' }}
        </span>
      </div>
      <div class="gain-track mt-1.5">
        <span
          class="gain-fill"
          :class="isMention ? 'bg-sky-300/70' : 'bg-rose-400/70'"
          :style="{ width: `${gainPct}%` }"
        />
      </div>
    </div>
  </article>
</template>

<style scoped>
.tcard {
  min-height: 132px;
  border: 1px solid var(--c-border-soft);
  border-radius: 10px;
  background: var(--c-surface);
  animation: card-in 360ms cubic-bezier(0.16, 1, 0.3, 1) backwards;
  animation-delay: calc(min(var(--i, 0), 9) * 26ms);
  transition:
    border-color 180ms ease,
    background-color 180ms ease,
    box-shadow 180ms ease;
}

.tcard:hover {
  border-color: var(--c-border);
  background: var(--c-surface-2);
  box-shadow: 0 4px 18px -10px rgb(0 0 0 / 0.35);
}

@keyframes card-in {
  from {
    opacity: 0;
    transform: translateY(6px);
  }

  to {
    opacity: 1;
    transform: none;
  }
}

/* 顶部细标：hover 由短变长 */
.rail {
  position: absolute;
  left: -1px;
  top: 12px;
  width: 2px;
  height: 14px;
  border-radius: 0 2px 2px 0;
  background: var(--c-border-strong);
  opacity: 0.5;
  transform-origin: top center;
  transition:
    height 220ms cubic-bezier(0.16, 1, 0.3, 1),
    opacity 220ms ease,
    background-color 220ms ease;
}

.rail-top {
  background: rgb(var(--ac-brand-500) / 0.75);
  opacity: 0.9;
}

.tcard:hover .rail {
  height: calc(100% - 24px);
  background: rgb(var(--ac-brand-500) / 0.9);
  opacity: 1;
}

.repo {
  display: block;
  width: 100%;
  overflow: hidden;
  text-align: left;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-family:
    'JetBrains Mono', 'Cascadia Code', Consolas, ui-monospace, monospace;
  font-size: 12.5px;
  font-weight: 500;
  letter-spacing: -0.01em;
  color: var(--c-strong);
  transition: color 150ms ease;
}

.repo:hover {
  color: rgb(var(--ac-brand-300));
  text-decoration: underline;
  text-underline-offset: 3px;
  text-decoration-thickness: 1px;
  text-decoration-color: rgb(var(--ac-brand-500) / 0.5);
}

/* 复制图标：常态隐形，鼠标进卡片或键盘落焦时与收藏同簇唤醒 */
.tcard:hover .card-copy,
.tcard:focus-within .card-copy {
  opacity: 1;
}

.fav-btn {
  display: grid;
  place-items: center;
  height: 22px;
  width: 22px;
  border-radius: 5px;
  color: var(--c-placeholder);
  transition:
    background-color 140ms ease,
    color 140ms ease;
}

.fav-btn:hover {
  background: var(--c-hover);
  color: var(--c-text);
}

.fav-on {
  background: rgb(var(--ac-brand-500) / 0.09);
}

.fav-on:hover {
  background: rgb(var(--ac-brand-500) / 0.16);
}

.lang {
  border: 1px solid var(--c-border-soft);
  border-radius: 3px;
  padding: 0 5px;
  font-size: 10px;
  line-height: 15px;
  color: var(--c-muted);
  white-space: nowrap;
}

.platform {
  border-radius: 3px;
  background: var(--c-fill-faint);
  padding: 0 5px;
  font-size: 10px;
  line-height: 15px;
  color: var(--c-muted);
}

.desc {
  display: -webkit-box;
  overflow: hidden;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
  font-size: 12px;
  line-height: 1.55;
  color: var(--c-secondary);
  text-wrap: pretty;
}

.desc-en {
  color: var(--c-placeholder);
}

.gain-track {
  height: 3px;
  width: 100%;
  overflow: hidden;
  border-radius: 2px;
  background: var(--c-fill);
}

.gain-fill {
  display: block;
  height: 100%;
  border-radius: 2px;
  transform-origin: left center;
  animation: gain-in 620ms cubic-bezier(0.16, 1, 0.3, 1) backwards;
  animation-delay: calc(min(var(--i, 0), 9) * 26ms + 120ms);
}

@keyframes gain-in {
  from {
    transform: scaleX(0);
    opacity: 0.4;
  }

  to {
    transform: scaleX(1);
    opacity: 1;
  }
}

@media (prefers-reduced-motion: reduce) {
  .tcard,
  .gain-fill {
    animation: none;
  }
}
</style>

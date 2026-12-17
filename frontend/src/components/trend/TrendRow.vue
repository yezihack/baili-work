<script setup lang="ts">
/**
 * 榜单里的一行仓库（排名行）。
 *
 * 设计取向与仪表盘一致：把「名次」当刻度读，而不是当奖牌发。
 *  - 名次用等宽数字右对齐，紧跟一枚名次变化标（涨红跌绿，符合国内习惯）；
 *  - 涨星数从原本「一行里的第四个数」提成右侧独立读数带：
 *    数字 + 一条相对本榜榜首的细条，一眼能看出「这个项目今天涨得有多猛」；
 *  - 「解决了什么」不再用「圆角卡 + 左彩色边条」的通用做法，
 *    改成一条发丝分隔 + 小标签，信息还在，视觉噪音拿掉；
 *  - 收藏 / AI 解读 / 打开 与「复制仓库地址」同处仓库名右侧，连成一簇：
 *    这四个动作都是「看着这个名字时想做的事」，离名字越近越顺；
 *    常态隐形，hover 或键盘聚焦时整簇一起现身，已收藏时星标常亮
 *    （状态本身要随时可读）；四枚图标同一网格、同一线重。
 *  - 右侧读数带因此只剩读数：名次之外的信息一眼可读，不再与按钮抢位置。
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
  /** 笔记模块是否启用（控制「转笔记」入口） */
  canNote?: boolean
  /** TODO 模块是否启用（控制「转待办」入口） */
  canTodo?: boolean
}>()

const emit = defineEmits<{
  (e: 'open', item: TrendItem): void
  (e: 'fav', item: TrendItem, ev: MouseEvent): void
  (e: 'ai', item: TrendItem): void
  (e: 'to-note', item: TrendItem): void
  (e: 'to-todo', item: TrendItem): void
}>()

/** 实时提及榜看的是讨论热度，读数带换成点赞数 */
const isMention = computed(() => props.item.mention_platforms.length > 0)

/** 完整仓库地址：后端下发优先，缺失时按 owner/name 拼 GitHub 地址 */
const repoUrl = computed(() => props.item.repo_url || `https://github.com/${props.item.repo}`)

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

/** 前三名给一点材质差异，但不做「金色奖牌」那种喧哗 */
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

/** 副信息行：按榜单口径拼装，避免把 8 个数字平铺成一行 */
const metas = computed(() => {
  const it = props.item
  const out: string[] = []
  out.push(`★ ${fmt(it.stars)}`)
  if (it.forks) out.push(t('trend.meta.forks', { count: fmt(it.forks) }))
  if (it.contributors) out.push(t('trend.meta.contributors', { count: fmt(it.contributors) }))
  if (it.license_name) out.push(it.license_name)
  if (it.best_ranking) out.push(t('trend.meta.bestRank', { rank: it.best_ranking }))
  if (it.featured_count) out.push(t('trend.meta.featured', { count: it.featured_count }))
  if (it.score && !it.best_ranking) out.push(t('trend.meta.score', { score: fmt(it.score) }))
  out.push(
    it.times_listed > 1
      ? t('trend.meta.timesListed', { count: it.times_listed })
      : t('trend.meta.firstListed'),
  )
  return out
})
</script>

<template>
  <article class="trow group relative" :style="`--i: ${index}`">
    <!-- 左侧竖标：hover 时由短变长，替代整行抬起的抖动 -->
    <span class="rail" :class="top ? 'rail-top' : ''" aria-hidden="true" />

    <div class="grid grid-cols-[54px_minmax(0,1fr)_auto] items-start gap-x-4 px-3.5 py-3">
      <!-- 名次 -->
      <div class="flex flex-col items-center pt-0.5">
        <span
          class="font-mono text-[17px] font-semibold leading-none tabular-nums"
          :class="top ? 'text-brand-300' : 'text-c-muted'"
        >
          {{ String(item.rank).padStart(2, '0') }}
        </span>
        <span
          class="mt-1 font-mono text-[10px] leading-none tabular-nums"
          :class="deltaClass"
          :title="delta.title"
        >
          {{ delta.text }}
        </span>
      </div>

      <!-- 主体 -->
      <div class="min-w-0">
        <div class="flex flex-wrap items-center gap-x-2 gap-y-1">
          <button type="button" class="repo" :title="repoUrl" @click="emit('open', item)">
            {{ item.repo }}
          </button>

          <!-- 复制地址 + 三枚动作：紧跟仓库名，hover / 聚焦才现身 -->
          <span class="opcluster -ml-1">
            <CopyRepoButton class="repocopy" :url="repoUrl" />
            <button
              type="button"
              class="act"
              :class="fav ? 'act-on' : ''"
              :title="fav ? t('trend.fav.remove') : t('trend.fav.add')"
              :aria-label="fav ? t('trend.fav.remove') : t('trend.fav.add')"
              :aria-pressed="fav"
              @click="emit('fav', item, $event)"
            >
              <FavoriteStar :on="fav" :size="13" />
            </button>
            <button
              type="button"
              class="act"
              :title="t('trend.row.aiTip')"
              :aria-label="t('trend.row.aiTip')"
              @click="emit('ai', item)"
            >
              <svg class="ico" viewBox="0 0 24 24" aria-hidden="true">
                <path
                  d="M11.4 3.2 C11.4 7.3 12.6 9.2 16.6 10.6 C12.6 12 11.4 13.9 11.4 18 C11.4 13.9 10.2 12 6.2 10.6 C10.2 9.2 11.4 7.3 11.4 3.2 Z"
                />
                <path d="M18.5 3.1 L19.1 4.7 L20.7 5.3 L19.1 5.9 L18.5 7.5 L17.9 5.9 L16.3 5.3 L17.9 4.7 Z" />
              </svg>
            </button>
            <button
              v-if="canNote"
              type="button"
              class="act"
              :title="t('trend.row.toNote')"
              :aria-label="t('trend.row.toNoteAria', { repo: item.repo })"
              @click="emit('to-note', item)"
            >
              <svg class="ico" viewBox="0 0 24 24" aria-hidden="true">
                <path d="M6 3.5h8.5L19 8v12.5H6z" />
                <path d="M14.5 3.5V8H19M9.5 13h5M12 10.5v5" />
              </svg>
            </button>
            <button
              v-if="canTodo"
              type="button"
              class="act"
              :title="t('trend.row.toTodo')"
              :aria-label="t('trend.row.toTodoAria', { repo: item.repo })"
              @click="emit('to-todo', item)"
            >
              <svg class="ico" viewBox="0 0 24 24" aria-hidden="true">
                <rect x="4" y="4" width="16" height="16" rx="3" />
                <path d="M8.5 12.2l2.3 2.3 4.8-4.8" />
              </svg>
            </button>
            <button
              type="button"
              class="act"
              :title="t('trend.row.openRepoTip')"
              :aria-label="t('trend.row.openRepoTip')"
              @click="emit('open', item)"
            >
              <svg class="ico" viewBox="0 0 24 24" aria-hidden="true">
                <path d="M7.5 16.5 L16.5 7.5 M9.2 7.5 H16.5 V14.8" />
              </svg>
            </button>
          </span>

          <span v-if="item.language" class="lang">{{ item.language }}</span>

          <span v-if="item.period_label" class="text-[10.5px] text-c-placeholder">
            {{ item.period_label }}
          </span>

          <!-- 实时提及：来源平台直接写出来，比一个「实时提及」标签有信息量 -->
          <span
            v-for="p in item.mention_platforms"
            :key="p"
            class="rounded-[3px] bg-c-fill-faint px-1.5 py-[1px] text-[10px] text-c-muted"
          >
            {{ p }}
          </span>

        </div>

        <!-- 简介：按当前语言优先展示对应简介 -->
        <p v-if="descPrimary.text" class="desc" :class="descPrimary.fallback ? 'desc-en' : ''">
          {{ descPrimary.text }}
        </p>

        <!-- 解决了什么：发丝分隔 + 小标签，不用彩色边条 -->
        <div v-if="item.problem_solved_zh" class="problem">
          <span class="problem-label">{{ t('trend.row.problemSolved') }}</span>
          <p class="problem-text">{{ item.problem_solved_zh }}</p>
        </div>

        <!-- 读数行 + 标签 -->
        <div class="mt-2 flex flex-wrap items-center gap-x-3 gap-y-1.5">
          <span v-for="(m, i) in metas" :key="m" class="flex items-center gap-3">
            <span v-if="i > 0" class="h-2.5 w-px bg-c-border" aria-hidden="true" />
            <span class="whitespace-nowrap font-mono text-[10.5px] text-c-placeholder">{{ m }}</span>
          </span>

          <span v-if="item.tags.length" class="ml-1 flex flex-wrap items-center gap-1">
            <span v-for="tag in item.tags" :key="tag" class="tag">#{{ tag }}</span>
          </span>
        </div>
      </div>

      <!-- 右侧：只留读数带（动作已上移到仓库名旁） -->
      <div class="flex w-[112px] shrink-0 flex-col items-end pt-0.5">
        <div
          class="w-full"
          :title="t('trend.row.gainTip', { label: gainLabel, value: fmt(gainValue), max: fmt(props.maxGain) })"
        >
          <div class="flex items-baseline justify-between gap-1">
            <span class="text-[9px] uppercase tracking-[0.08em] text-c-placeholder">{{ gainLabel }}</span>
            <span
              class="font-mono text-[13.5px] font-semibold leading-none tabular-nums"
              :class="isMention ? 'text-sky-300' : 'text-rose-400'"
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
      </div>
    </div>
  </article>
</template>

<style scoped>
.trow {
  position: relative;
  border: 1px solid var(--c-border-soft);
  border-radius: 10px;
  background: var(--c-surface);
  animation: row-in 360ms cubic-bezier(0.16, 1, 0.3, 1) backwards;
  animation-delay: calc(min(var(--i, 0), 9) * 30ms);
  transition:
    border-color 180ms ease,
    background-color 180ms ease;
}

.trow:hover {
  border-color: var(--c-border);
  background: var(--c-surface-2);
}

@keyframes row-in {
  from {
    opacity: 0;
    transform: translateY(6px);
  }

  to {
    opacity: 1;
    transform: none;
  }
}

/* 左侧竖标：常态只是行首的一小段，hover 拉满整行高 */
.rail {
  position: absolute;
  left: -1px;
  top: 50%;
  width: 2px;
  height: 18px;
  border-radius: 0 2px 2px 0;
  background: var(--c-border-strong);
  opacity: 0.5;
  transform: translateY(-50%);
  transition:
    height 220ms cubic-bezier(0.16, 1, 0.3, 1),
    opacity 220ms ease,
    background-color 220ms ease;
}

.rail-top {
  background: rgb(var(--ac-brand-500) / 0.75);
  opacity: 0.9;
}

.trow:hover .rail {
  height: calc(100% - 14px);
  background: rgb(var(--ac-brand-500) / 0.9);
  opacity: 1;
}

.repo {
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-family:
    'JetBrains Mono', 'Cascadia Code', Consolas, ui-monospace, monospace;
  font-size: 13px;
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

/* 动作簇常驻 DOM 但隐形，鼠标进到这一行或键盘落焦时整簇唤醒
   （子组件 CopyRepoButton 的根节点继承本组件的 scope，这条能命中它）；
   仓库名很长被省略号截断时也不影响它们待在名字右侧可点 */
.trow:hover .repocopy,
.trow:focus-within .repocopy {
  opacity: 1;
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

.desc {
  margin-top: 6px;
  font-size: 13px;
  line-height: 1.62;
  color: var(--c-secondary);
  text-wrap: pretty;
}

.desc-en {
  color: var(--c-placeholder);
}

.problem {
  margin-top: 8px;
  padding-top: 7px;
  border-top: 1px solid var(--c-border-soft);
}

.problem-label {
  font-size: 9.5px;
  font-weight: 600;
  letter-spacing: 0.12em;
  text-transform: uppercase;
  color: rgb(var(--ac-brand-400) / 0.85);
}

.problem-text {
  margin-top: 2px;
  font-size: 12.5px;
  line-height: 1.6;
  color: var(--c-muted);
  text-wrap: pretty;
}

.tag {
  border-radius: 3px;
  background: var(--c-fill-faint);
  padding: 1px 5px;
  font-family:
    'JetBrains Mono', 'Cascadia Code', Consolas, ui-monospace, monospace;
  font-size: 9.5px;
  color: var(--c-placeholder);
  transition: color 150ms ease;
}

.tag:hover {
  color: var(--c-muted);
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
  animation-delay: calc(min(var(--i, 0), 9) * 30ms + 120ms);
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

/* 操作区不能整体透明：那样父级 opacity 会把「已收藏」的星标一起藏掉，
   非 hover 时状态就完全不可读。改成每枚按钮各自淡入、已收藏那枚常显。 */
/* 动作簇：复制 + 收藏 + AI 解读 + 打开，四枚同一 18px 网格、同一 1.5 线重。
   包成一组，只跟仓库名贴一次；组内 1px 间距让它们读起来是一簇而不是四个散件。 */
.opcluster {
  display: inline-flex;
  align-items: center;
  gap: 1px;
  flex: none;
}

.act {
  display: grid;
  place-items: center;
  height: 18px;
  width: 18px;
  border-radius: 4px;
  color: var(--c-placeholder);
  opacity: 0;
  transition:
    color 140ms ease,
    background-color 140ms ease,
    opacity 160ms ease;
}

.trow:hover .act,
.trow:focus-within .act {
  opacity: 1;
}

.act:hover {
  background: var(--c-hover);
  color: var(--c-text);
}

/* 自绘图标共用 24 网格与 1.5 线重，端点圆角，与复制图标同源 */
.ico {
  width: 13px;
  height: 13px;
  fill: none;
  stroke: currentColor;
  stroke-width: 1.5;
  stroke-linecap: round;
  stroke-linejoin: round;
}

/* 已收藏：星标常显 + 一层极淡底，状态不依赖 hover */
.act-on,
.trow:hover .act-on,
.trow:focus-within .act-on {
  opacity: 1;
  background: rgb(var(--ac-brand-500) / 0.09);
}

.act-on:hover {
  background: rgb(var(--ac-brand-500) / 0.16);
}

@media (prefers-reduced-motion: reduce) {
  .trow,
  .gain-fill {
    animation: none;
  }
}
</style>

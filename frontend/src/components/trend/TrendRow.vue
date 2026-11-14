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
 *  - 收藏 / AI 解读 / 打开 收进右侧操作区，hover 或键盘聚焦时才现身，
 *    已收藏时星标常亮（状态本身要随时可读）。
 */
import { computed } from 'vue'

import type { TrendItem } from '@/types/trendshift'
import FavStamp from '@/components/workbench/FavStamp.vue'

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
  (e: 'ai', item: TrendItem): void
}>()

/** 实时提及榜看的是讨论热度，读数带换成点赞数 */
const isMention = computed(() => props.item.mention_platforms.length > 0)

const gainValue = computed(() => (isMention.value ? props.item.like_count : props.item.stars_gained))

const gainLabel = computed(() => (isMention.value ? '讨论热度' : '本榜涨星'))

const gainPct = computed(() => {
  const max = props.maxGain || 0
  if (max <= 0) return 0
  return Math.max(2, Math.min(100, (gainValue.value / max) * 100))
})

/** 名次变化：首次上榜 / 上升 / 下降 / 持平 */
const delta = computed(() => {
  const it = props.item
  if (it.is_new || !it.prev_rank) {
    return { text: 'NEW', tone: 'new' as const, title: '首次出现在该榜' }
  }
  if (it.rank_change > 0) {
    return { text: `▲${it.rank_change}`, tone: 'up' as const, title: `较上次上升 ${it.rank_change} 名` }
  }
  if (it.rank_change < 0) {
    return { text: `▼${Math.abs(it.rank_change)}`, tone: 'down' as const, title: `较上次下降 ${Math.abs(it.rank_change)} 名` }
  }
  return { text: '—', tone: 'flat' as const, title: '名次持平' }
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
  return v.toLocaleString('en-US')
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
  if (it.forks) out.push(`Fork ${fmt(it.forks)}`)
  if (it.contributors) out.push(`贡献者 ${it.contributors}`)
  if (it.license_name) out.push(it.license_name)
  if (it.best_ranking) out.push(`最佳 #${it.best_ranking}`)
  if (it.featured_count) out.push(`入选 ${it.featured_count} 次`)
  if (it.score && !it.best_ranking) out.push(`Score ${fmt(it.score)}`)
  out.push(it.times_listed > 1 ? `累计上榜 ${it.times_listed} 次` : '首次上榜')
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
          <button type="button" class="repo" :title="item.repo_url" @click="emit('open', item)">
            {{ item.repo }}
          </button>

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

          <!-- 已收藏：一枚小方印，还是原来那个签名细节，只是缩小到不抢标题 -->
          <FavStamp v-if="fav" :size="26" class="ml-0.5" />
        </div>

        <!-- 简介：中文优先，英文作淡色兜底 -->
        <p v-if="item.description_zh" class="desc">{{ item.description_zh }}</p>
        <p v-else-if="item.description" class="desc desc-en">{{ item.description }}</p>

        <!-- 解决了什么：发丝分隔 + 小标签，不用彩色边条 -->
        <div v-if="item.problem_solved_zh" class="problem">
          <span class="problem-label">解决了什么</span>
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

      <!-- 右侧：读数带 + 操作 -->
      <div class="flex w-[112px] shrink-0 flex-col items-end gap-1.5 pt-0.5">
        <div
          class="w-full"
          :title="`${gainLabel} ${fmt(gainValue)}（榜首 ${fmt(props.maxGain)}）`"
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

        <div class="actions flex items-center gap-0.5">
          <button
            type="button"
            class="act"
            :class="fav ? 'act-on' : ''"
            :title="fav ? '取消收藏' : '收藏'"
            :aria-pressed="fav"
            @click="emit('fav', item, $event)"
          >
            <el-icon><Star /></el-icon>
          </button>
          <button type="button" class="act" title="在 zread.ai 查看 AI 解读" @click="emit('ai', item)">
            <el-icon><MagicStick /></el-icon>
          </button>
          <button type="button" class="act" title="在浏览器打开仓库" @click="emit('open', item)">
            <el-icon><TopRight /></el-icon>
          </button>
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

.actions {
  opacity: 0;
  transition: opacity 160ms ease;
}

.trow:hover .actions,
.trow:focus-within .actions {
  opacity: 1;
}

.act {
  display: grid;
  place-items: center;
  height: 22px;
  width: 22px;
  border-radius: 4px;
  color: var(--c-placeholder);
  font-size: 12px;
  transition:
    color 140ms ease,
    background-color 140ms ease,
    opacity 140ms ease;
}

.act:hover {
  background: var(--c-hover);
  color: var(--c-text);
}

.act-on {
  color: rgb(var(--ac-amber-400));
  opacity: 1;
}

/* 已收藏的星标常显：状态要随时可读，不靠 hover 才看得见 */
.trow:hover .act-on,
.trow .act-on {
  opacity: 1;
}

@media (prefers-reduced-motion: reduce) {
  .trow,
  .gain-fill {
    animation: none;
  }
}
</style>

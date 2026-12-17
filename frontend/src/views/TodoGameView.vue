<script setup lang="ts">
/**
 * TODO · 修行页。
 *
 * 六块内容，围绕「荣誉 → 规则 → 赚 → 花 → 兑现 → 可审计」一条链路：
 *   1) 境界卡：境界名 + 修为进度环 + 灵石余额 + 连续完成；
 *   2) 徽章墙：任务与打卡成就的荣誉记录，已获不回收，卡片/列表两种看法；
 *   3) 规则卡：不同优先级的灵石/修为发放量、准时加成、专注与境界阶梯；
 *   4) 奖励商店：预置与自定义奖励，余额不足禁用兑换；
 *   5) 兑换记录：待兑现 / 已兑现两态，一键兑现；
 *   6) 灵石流水：按日期倒序，显示原因、金额与关联任务/兑换。
 *
 * 顶栏的「重置进度」只清修行数据，不动奖励商店与 TODO 任务，也不回收徽章。
 * 数值与幂等全部由后端 internal/game 负责，本页只做展示与动作编排；
 * 浏览器预览时 api/preview-game 以同口径实现同样的行为。
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Check, List, Plus, Refresh, Tickets } from '@element-plus/icons-vue'

import StatsPanel from '@/components/todo/StatsPanel.vue'
import TodoProgressRing from '@/components/todo/TodoProgressRing.vue'
import { useI18n } from '@/i18n'
import {
  addReward,
  fulfillRedemption,
  loadBadges,
  loadGameLedger,
  loadGameProfile,
  loadRedemptions,
  loadRewards,
  redeemReward,
  resetGame,
  subscribeGameEvents,
  updateReward,
} from '@/api/game'
import { dayKeyOf, dayLabel, timeLabel } from '@/utils/game-time'
import { BADGE_GROUPS } from '@/utils/badge-rules'
import { DONE_AWARDS, REALMS, STARTER_STONE } from '@/utils/game-rules'
import { priorityMeta } from '@/utils/todo-priority'
import type {
  BadgeCategory,
  BadgeStatus,
  BadgeSummary,
  GameLedgerEntry,
  GameProfile,
  GameRedemption,
  GameReward,
  GameRewardIcon,
} from '@/types/game'

const { t, locale } = useI18n()

function tOr(key: string, fallback: string): string {
  const res = t(key)
  return res === key ? fallback : res
}

function realmName(index: number | undefined, fallback = '—'): string {
  if (typeof index === 'number' && index >= 0 && index < REALMS.length) {
    return tOr(`game.realm.${index}`, fallback)
  }
  return fallback
}

function badgeName(item: BadgeStatus): string {
  return tOr(`game.badge.${item.id}.name`, item.name)
}

function badgeDesc(item: BadgeStatus): string {
  return tOr(`game.badge.${item.id}.desc`, item.description)
}

function badgeUnit(item: BadgeStatus): string {
  return tOr(`game.badge.${item.id}.unit`, item.unit)
}

function badgeIcon(item: BadgeStatus): string {
  return tOr(`game.badge.${item.id}.icon`, item.icon)
}

// ---------------------------------------------------------------------------
// 状态与加载
// ---------------------------------------------------------------------------

const profile = ref<GameProfile | null>(null)
const rewards = ref<GameReward[]>([])
const redemptions = ref<GameRedemption[]>([])
const ledger = ref<GameLedgerEntry[]>([])
const badges = ref<BadgeSummary | null>(null)
const loading = ref(false)
const resetting = ref(false)
const error = ref('')

/** 首屏还没拿到数据时先用骨架占位，避免「暂无数据」闪一下再跳成内容 */
const showSkeleton = computed(() => !profile.value && loading.value)

/** 只在后续刷新中提示新徽章，首屏不弹；已获集合只增不减与后端口径一致 */
let badgesReady = false
let knownBadgeIDs = new Set<string>()

async function refresh(): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    const [p, rw, rd, lg, bd] = await Promise.all([
      loadGameProfile(),
      loadRewards(),
      loadRedemptions(),
      loadGameLedger(200),
      loadBadges(),
    ])
    profile.value = p
    rewards.value = rw
    redemptions.value = rd
    ledger.value = lg
    badges.value = bd

    const earnedIDs = bd.badges.filter((b) => b.earned).map((b) => b.id)
    if (badgesReady) {
      const fresh = earnedIDs.filter((id) => !knownBadgeIDs.has(id))
      if (fresh.length > 0) {
        const names = fresh
          .map((id) => bd.badges.find((b) => b.id === id))
          .filter((b): b is BadgeStatus => !!b)
          .map((b) => badgeName(b))
        ElMessage.success(t('game.toast.newBadges', { names: names.join(t('game.listSep')) }))
      }
    }
    knownBadgeIDs = new Set(earnedIDs)
    badgesReady = true
  } catch (err) {
    error.value = errText(err)
  } finally {
    loading.value = false
  }
}

let offEvents: (() => void) | null = null

onMounted(async () => {
  // 写操作与任务完成都会改变灵石/修为，统一由事件触发重拉
  offEvents = subscribeGameEvents({ onUpdated: () => void refresh() })
  await refresh()
})

onBeforeUnmount(() => {
  offEvents?.()
  offEvents = null
})

// ---------------------------------------------------------------------------
// 派生展示值
// ---------------------------------------------------------------------------

const stone = computed(() => profile.value?.stone ?? 0)
const realmPercent = computed(() => Math.round((profile.value?.realmProgress ?? 0) * 100))
const currentRealmName = computed(() =>
  profile.value ? realmName(profile.value.realmIndex, profile.value.realm) : '—',
)
const nextRealmText = computed(() => {
  const p = profile.value
  if (!p) return '—'
  if (p.nextRealmAt <= 0) return t('game.hero.maxRealm')
  return t('game.hero.nextRealm', { need: Math.max(0, p.nextRealmAt - p.cultivation) })
})

/** 规则卡里的境界阶梯，直接由共享常量拼出，避免文案与数值分家 */
const realmLadderText = computed(() =>
  REALMS.map((r, i) => `${realmName(i, r.name)} ${r.at}`).join(' → '),
)

function canAfford(cost: number): boolean {
  return stone.value >= cost
}

function shortfall(cost: number): number {
  return Math.max(0, cost - stone.value)
}

/** 待兑现排在前面，同状态按兑换时间倒序 */
const sortedRedemptions = computed(() =>
  redemptions.value.toSorted((a, b) => {
    if (a.status !== b.status) return a.status === 'pending' ? -1 : 1
    return b.createdAt - a.createdAt || b.id - a.id
  }),
)

const pendingCount = computed(() => redemptions.value.filter((r) => r.status === 'pending').length)

// ---------------------------------------------------------------------------
// 徽章墙：按任务 / 打卡分组，未获得也展示条件与进度
// ---------------------------------------------------------------------------

function badgesOf(category: BadgeCategory): BadgeStatus[] {
  return badges.value?.badges.filter((b) => b.category === category) ?? []
}

function badgePercent(badgeItem: BadgeStatus): number {
  if (badgeItem.earned || badgeItem.target <= 0) return 100
  return Math.max(0, Math.min(100, Math.round((badgeItem.progress / badgeItem.target) * 100)))
}

/** 徽章看法与任务页一致：看板=卡片，默认卡片；选择记在本地 */
type BadgeViewMode = 'list' | 'card'
const BADGE_VIEW_KEY = 'bailiwork.badge.view-mode'
const badgeView = ref<BadgeViewMode>('card')

function setBadgeView(mode: BadgeViewMode): void {
  badgeView.value = mode
  try {
    localStorage.setItem(BADGE_VIEW_KEY, mode)
  } catch {
    // 隐私模式下 localStorage 不可写，仅影响下次打开时的偏好
  }
}

try {
  const saved = localStorage.getItem(BADGE_VIEW_KEY)
  if (saved === 'list' || saved === 'card') badgeView.value = saved
} catch {
  // 同样忽略读取失败，保持默认卡片视图
}

// ---------------------------------------------------------------------------
// 奖励图标：后端只存语义键，前端映射到 Element Plus 图标
// ---------------------------------------------------------------------------

const ICON_SPECS: ReadonlyArray<{ value: GameRewardIcon; icon: string }> = [
  { value: 'coffee', icon: 'Coffee' },
  { value: 'video', icon: 'VideoPlay' },
  { value: 'food', icon: 'Food' },
  { value: 'sunrise', icon: 'Sunny' },
  { value: 'gift', icon: 'Present' },
  { value: 'star', icon: 'Star' },
]

const iconOptions = computed(() =>
  ICON_SPECS.map((o) => ({
    value: o.value,
    icon: o.icon,
    label: t(`game.icon.${o.value}`),
  })),
)

function iconName(key: GameRewardIcon): string {
  return ICON_SPECS.find((o) => o.value === key)?.icon ?? 'Present'
}

// ---------------------------------------------------------------------------
// 流水文案
// ---------------------------------------------------------------------------

function reasonText(entry: GameLedgerEntry): string {
  return tOr(`game.reason.${entry.reason}`, entry.reason)
}

function currencyText(entry: GameLedgerEntry): string {
  return entry.currency === 'stone' ? t('game.rules.stoneUnit') : t('game.rules.cultivationUnit')
}

function amountText(entry: GameLedgerEntry): string {
  const sign = entry.amount > 0 ? '+' : ''
  return `${sign}${entry.amount} ${currencyText(entry)}`
}

/** 收入用 success、支出用 danger：主题令牌在明暗两套下调过对比度，不写死色值 */
function amountClass(entry: GameLedgerEntry): string {
  return entry.amount >= 0 ? 'text-c-success' : 'text-c-danger'
}

/** 兑换流水的关联对象只有 ID，标题取自兑换记录快照，补齐审计链 */
const redemptionTitleByID = computed(() => {
  const map = new Map<number, string>()
  for (const redemption of redemptions.value) map.set(redemption.id, redemption.title)
  return map
})

function refText(entry: GameLedgerEntry): string {
  if (entry.refType === 'todo' && entry.refId > 0) return t('game.ref.todo', { id: entry.refId })
  if (entry.refType === 'redemption' && entry.refId > 0) {
    const title = redemptionTitleByID.value.get(entry.refId)
    return title
      ? t('game.ref.redemptionTitle', { title })
      : t('game.ref.redemptionId', { id: entry.refId })
  }
  if (entry.refType === 'reward' && entry.refId > 0) return t('game.ref.reward', { id: entry.refId })
  return t('game.ref.system')
}

interface LedgerGroup {
  key: string
  label: string
  items: GameLedgerEntry[]
}

/** 后端已按时间倒序返回，这里只按自然日切组 */
const ledgerGroups = computed<LedgerGroup[]>(() => {
  const groups: LedgerGroup[] = []
  for (const entry of ledger.value) {
    const key = dayKeyOf(entry.at)
    let group = groups[groups.length - 1]
    if (!group || group.key !== key) {
      group = { key, label: dayLabel(entry.at), items: [] }
      groups.push(group)
    }
    group.items.push(entry)
  }
  return groups
})

// ---------------------------------------------------------------------------
// 动作：兑换 / 兑现 / 奖励增改与归档
// ---------------------------------------------------------------------------

function errText(err: unknown): string {
  return err instanceof Error ? err.message : String(err)
}

async function doRedeem(reward: GameReward): Promise<void> {
  try {
    await redeemReward(reward.id)
    ElMessage.success(t('game.toast.redeemed', { title: reward.title }))
  } catch (err) {
    ElMessage.error(errText(err))
  }
}

async function doFulfill(redemption: GameRedemption): Promise<void> {
  try {
    await fulfillRedemption(redemption.id)
    ElMessage.success(t('game.toast.fulfilled'))
  } catch (err) {
    ElMessage.error(errText(err))
  }
}

/** 重置只清修行进度：奖励商店与 TODO 任务都保留，已发放的奖励不回收 */
async function doReset(): Promise<void> {
  try {
    await ElMessageBox.confirm(
      t('game.confirm.resetMsg', { stone: STARTER_STONE }),
      t('game.confirm.resetTitle'),
      {
        type: 'warning',
        confirmButtonText: t('game.confirm.resetBtn'),
        cancelButtonText: t('common.cancel'),
        confirmButtonClass: 'el-button--danger',
      },
    )
  } catch {
    return
  }
  resetting.value = true
  try {
    await resetGame()
    ElMessage.success(t('game.toast.resetDone'))
    await refresh()
  } catch (err) {
    ElMessage.error(errText(err))
  } finally {
    resetting.value = false
  }
}

const dialogVisible = ref(false)
const editingID = ref<number | null>(null)
const form = ref({ title: '', cost: 30, icon: 'coffee' })

function openCreate(): void {
  editingID.value = null
  form.value = { title: '', cost: 30, icon: 'coffee' }
  dialogVisible.value = true
}

function openEdit(reward: GameReward): void {
  editingID.value = reward.id
  form.value = { title: reward.title, cost: reward.cost, icon: reward.icon || 'coffee' }
  dialogVisible.value = true
}

async function submitReward(): Promise<void> {
  const title = form.value.title.trim()
  if (!title) {
    ElMessage.warning(t('game.toast.nameRequired'))
    return
  }
  if (form.value.cost <= 0) {
    ElMessage.warning(t('game.toast.costPositive'))
    return
  }
  try {
    if (editingID.value === null) {
      await addReward(title, form.value.cost, form.value.icon)
      ElMessage.success(t('game.toast.rewardAdded'))
    } else {
      await updateReward(editingID.value, title, form.value.cost, form.value.icon, false)
      ElMessage.success(t('game.toast.rewardUpdated'))
    }
    dialogVisible.value = false
  } catch (err) {
    ElMessage.error(errText(err))
  }
}

async function archiveReward(reward: GameReward): Promise<void> {
  try {
    await ElMessageBox.confirm(
      t('game.confirm.archiveMsg', { title: reward.title }),
      t('game.confirm.archiveTitle'),
      { type: 'warning', confirmButtonText: t('common.archive'), cancelButtonText: t('common.cancel') },
    )
  } catch {
    return
  }
  try {
    await updateReward(reward.id, reward.title, reward.cost, reward.icon, true)
    ElMessage.success(t('game.toast.archived'))
  } catch (err) {
    ElMessage.error(errText(err))
  }
}
</script>

<template>
  <div class="flex h-full min-h-0 flex-col">
    <!-- 顶栏 -->
    <header class="shrink-0 border-b border-c-border-soft bg-c-surface px-6 py-3.5">
      <div class="flex items-center justify-between gap-3">
        <div class="min-w-0">
          <p class="wb-eyebrow">TODO</p>
          <h1 class="mt-0.5 font-display text-lg font-semibold text-c-strong">{{ t('game.title') }}</h1>
          <p class="mt-0.5 truncate text-[11px] text-c-placeholder">
            {{ t('game.subtitle') }}
          </p>
        </div>
        <div class="flex shrink-0 items-center gap-2">
          <el-button size="small" type="danger" plain :loading="resetting" @click="doReset">
            {{ t('game.resetBtn') }}
          </el-button>
          <el-button size="small" :loading="loading" @click="refresh">
            <el-icon class="mr-1"><Refresh /></el-icon>
            {{ t('common.refresh') }}
          </el-button>
        </div>
      </div>
    </header>

    <el-alert v-if="error" type="error" :closable="false" :title="error" class="m-4 mb-0" />

    <div class="min-h-0 flex-1 overflow-y-auto px-6 py-4">
      <div class="mx-auto flex w-full max-w-[1200px] flex-col gap-4">
        <!-- 一、境界卡 -->
        <section
          v-if="showSkeleton"
          class="wb-panel h-[148px] animate-pulse bg-c-fill-faint"
          aria-hidden="true"
        />
        <section v-else class="hero wb-panel relative overflow-hidden px-5 py-5">
          <div class="flex flex-wrap items-center gap-x-8 gap-y-5">
            <div class="flex items-center gap-4">
              <TodoProgressRing
                :value="realmPercent"
                :size="82"
                :thickness="6"
                :label="`${realmPercent}%`"
              />
              <div class="min-w-0">
                <p class="wb-eyebrow">{{ t('game.hero.realm') }}</p>
                <p class="mt-1 font-display text-2xl font-semibold leading-none text-c-strong">
                  {{ currentRealmName }}
                </p>
                <p class="mt-1.5 text-[11px] text-c-placeholder">{{ nextRealmText }}</p>
              </div>
            </div>

            <div class="hidden h-12 w-px bg-c-divider sm:block" />

            <div>
              <p class="wb-eyebrow">{{ t('game.hero.stone') }}</p>
              <p class="mt-1 font-mono text-2xl font-semibold leading-none tabular-nums text-brand-400">
                {{ stone }}
              </p>
              <p class="mt-1.5 text-[10.5px] text-c-placeholder">{{ t('game.hero.stoneDesc') }}</p>
            </div>

            <div>
              <p class="wb-eyebrow">{{ t('game.hero.cultivation') }}</p>
              <p class="mt-1 font-mono text-2xl font-semibold leading-none tabular-nums text-c-strong">
                {{ profile?.cultivation ?? 0 }}
              </p>
              <p class="mt-1.5 text-[10.5px] text-c-placeholder">{{ t('game.hero.cultivationDesc') }}</p>
            </div>

            <div>
              <p class="wb-eyebrow">{{ t('game.hero.streak') }}</p>
              <p class="mt-1 font-mono text-2xl font-semibold leading-none tabular-nums text-c-strong">
                {{ profile?.currentStreak ?? 0 }}<span class="ml-1 text-[12px] font-normal text-c-muted">{{ t('game.hero.streakUnit') }}</span>
              </p>
              <p class="mt-1.5 text-[10.5px] text-c-placeholder">
                {{ t('game.hero.streakDesc', { best: profile?.bestStreak ?? 0 }) }}
              </p>
            </div>
          </div>
        </section>

        <!-- 二、徽章墙：任务、打卡与养生的荣誉记录，撤销与重置都不回收 -->
        <StatsPanel
          :title="t('game.badges.title')"
          :hint="t('game.badges.hint', { earned: badges?.earned ?? 0, total: badges?.total ?? 0 })"
          :index="2"
          :skeleton="showSkeleton"
          :empty="!badges?.badges.length"
          min-height="auto"
        >
          <div class="px-4 pb-4">
            <div class="flex justify-end pt-2">
              <div class="badge-view-switch" role="tablist" :aria-label="t('game.badges.viewAria')">
                <button
                  type="button"
                  role="tab"
                  :aria-selected="badgeView === 'list'"
                  :class="badgeView === 'list' ? 'is-on' : ''"
                  :title="t('game.badges.listTip')"
                  @click="setBadgeView('list')"
                >
                  <el-icon :size="12"><List /></el-icon>
                  <span>{{ t('todo.view.list') }}</span>
                </button>
                <button
                  type="button"
                  role="tab"
                  :aria-selected="badgeView === 'card'"
                  :class="badgeView === 'card' ? 'is-on' : ''"
                  :title="t('game.badges.cardTip')"
                  @click="setBadgeView('card')"
                >
                  <el-icon :size="12"><Tickets /></el-icon>
                  <span>{{ t('todo.view.board') }}</span>
                </button>
              </div>
            </div>

            <div v-for="group in BADGE_GROUPS" :key="group.key" class="mt-3 first:mt-1">
              <p class="mb-2 text-[11px] font-medium text-c-muted">
                {{ tOr(`game.badgeGroup.${group.key}`, group.label) }}
                <span class="ml-1 text-[10px] font-normal text-c-placeholder">
                  {{ badgesOf(group.key).filter((b) => b.earned).length }} / {{ badgesOf(group.key).length }}
                </span>
              </p>

              <!-- 看板：一枚徽章一张卡，已获得突出，未获得保留条件与进度 -->
              <div
                v-if="badgeView === 'card'"
                class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4"
              >
                <article
                  v-for="item in badgesOf(group.key)"
                  :key="item.id"
                  class="badge-card flex min-h-[146px] flex-col rounded-xl border px-3.5 py-3"
                  :class="item.earned ? 'is-earned' : 'is-locked'"
                >
                  <div class="flex items-start justify-between gap-2">
                    <span
                      class="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl font-display"
                      :class="[
                        locale === 'en' ? 'text-[14px] font-semibold' : 'text-[18px]',
                        item.earned ? 'bg-brand-400/15 text-brand-400' : 'bg-c-fill-faint text-c-placeholder',
                      ]"
                      aria-hidden="true"
                    >
                      {{ badgeIcon(item) }}
                    </span>
                    <span
                      v-if="item.earned"
                      class="shrink-0 rounded bg-brand-400/15 px-1.5 py-0.5 text-[9px] text-brand-400"
                    >
                      {{ t('game.badges.earned') }}
                    </span>
                  </div>
                  <p class="mt-2.5 truncate text-[13px] font-semibold text-c-strong">{{ badgeName(item) }}</p>
                  <p
                    class="mt-1 line-clamp-2 min-h-[28px] text-[10.5px] leading-[14px] text-c-placeholder"
                    :title="badgeDesc(item)"
                  >
                    {{ badgeDesc(item) }}
                  </p>
                  <div class="mt-auto pt-2.5">
                    <div class="h-1 overflow-hidden rounded-full bg-c-fill-faint">
                      <div
                        class="h-full rounded-full transition-[width] duration-300"
                        :class="item.earned ? 'bg-brand-400' : 'bg-c-muted'"
                        :style="{ width: `${badgePercent(item)}%` }"
                      />
                    </div>
                    <p class="mt-1.5 font-mono text-[10px] tabular-nums text-c-placeholder">
                      {{
                        item.earned
                          ? t('game.badges.earnedOn', { day: dayLabel(item.earnedAt) })
                          : t('game.badges.progress', { progress: item.progress, target: item.target, unit: badgeUnit(item) })
                      }}
                    </p>
                  </div>
                </article>
              </div>

              <!-- 列表：紧凑横排，适合快速扫一遍全部徽章 -->
              <div v-else class="grid grid-cols-1 gap-2.5 sm:grid-cols-2 lg:grid-cols-3">
                <article
                  v-for="item in badgesOf(group.key)"
                  :key="item.id"
                  class="flex items-center gap-3 rounded-lg border px-3 py-2.5 transition-colors"
                  :class="
                    item.earned
                      ? 'border-brand-400/40 bg-brand-400/5'
                      : 'border-c-border-soft bg-c-surface-2'
                  "
                >
                  <span
                    class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg font-display"
                    :class="[
                      locale === 'en' ? 'text-[13px] font-semibold' : 'text-[16px]',
                      item.earned ? 'bg-brand-400/15 text-brand-400' : 'bg-c-fill-faint text-c-placeholder',
                    ]"
                    aria-hidden="true"
                  >
                    {{ badgeIcon(item) }}
                  </span>
                  <div class="min-w-0 flex-1">
                    <div class="flex items-center gap-1.5">
                      <p class="truncate text-[12px] font-medium text-c-strong">{{ badgeName(item) }}</p>
                      <span
                        v-if="item.earned"
                        class="shrink-0 rounded bg-brand-400/15 px-1 py-0.5 text-[9px] text-brand-400"
                      >
                        {{ t('game.badges.earned') }}
                      </span>
                    </div>
                    <p class="mt-0.5 truncate text-[10.5px] text-c-placeholder" :title="badgeDesc(item)">
                      {{ badgeDesc(item) }}
                    </p>
                    <div class="mt-1.5 h-1 overflow-hidden rounded-full bg-c-fill-faint">
                      <div
                        class="h-full rounded-full transition-[width] duration-300"
                        :class="item.earned ? 'bg-brand-400' : 'bg-c-muted'"
                        :style="{ width: `${badgePercent(item)}%` }"
                      />
                    </div>
                    <p class="mt-1 font-mono text-[10px] tabular-nums text-c-placeholder">
                      {{
                        item.earned
                          ? t('game.badges.earnedOn', { day: dayLabel(item.earnedAt) })
                          : t('game.badges.progress', { progress: item.progress, target: item.target, unit: badgeUnit(item) })
                      }}
                    </p>
                  </div>
                </article>
              </div>
            </div>
          </div>
        </StatsPanel>

        <!-- 三、奖励规则：写清一个任务到底发多少 -->
        <StatsPanel
          :title="t('game.rules.title')"
          :hint="t('game.rules.hint')"
          :index="3"
          :skeleton="showSkeleton"
          min-height="auto"
        >
          <div class="px-4 pb-4">
            <div class="grid grid-cols-1 gap-2 sm:grid-cols-3">
              <div
                v-for="rule in DONE_AWARDS"
                :key="rule.priority"
                class="rounded-lg border border-c-border-soft bg-c-surface-2 px-3 py-2"
              >
                <p class="text-[11px] text-c-muted">
                  {{ t('game.rules.tier', { priority: rule.priority, label: priorityMeta(rule.priority).label }) }}
                </p>
                <p class="mt-1 font-mono text-[12px] font-medium text-c-strong">
                  {{ rule.stone }} {{ t('game.rules.stoneUnit') }} <span class="text-c-placeholder">+</span> {{ rule.cultivation }} {{ t('game.rules.cultivationUnit') }}
                </p>
              </div>
            </div>
            <ul class="mt-3 flex flex-col gap-1 text-[11px] leading-relaxed text-c-secondary">
              <li>{{ t('game.rules.bulletOnTime') }}</li>
              <li>{{ t('game.rules.bulletFocus') }}</li>
              <li>
                {{ t('game.rules.bulletStarter', { stone: STARTER_STONE }) }}
              </li>
              <li>
                {{ t('game.rules.bulletRealm', { ladder: realmLadderText }) }}
              </li>
            </ul>
          </div>
        </StatsPanel>

        <!-- 四、奖励商店 + 兑换记录 -->
        <div class="grid grid-cols-1 gap-4 xl:grid-cols-2">
          <StatsPanel
            :title="t('game.shop.title')"
            :hint="t('game.shop.hint')"
            :index="4"
            :skeleton="showSkeleton"
            min-height="320px"
          >
            <div class="flex h-full flex-col">
              <div class="flex shrink-0 justify-end px-4 pb-2">
                <el-button size="small" @click="openCreate">
                  <el-icon class="mr-1"><Plus /></el-icon>
                  {{ t('game.shop.addBtn') }}
                </el-button>
              </div>
              <div class="min-h-0 flex-1 overflow-y-auto px-4 pb-4">
                <!-- 空态放在插槽内：面板的 empty 会连插槽一起隐藏，「新增奖励」就点不到了 -->
                <p
                  v-if="!rewards.length"
                  class="grid place-items-center py-10 text-xs text-c-placeholder"
                >
                  {{ t('game.shop.empty') }}
                </p>
                <div v-else class="grid grid-cols-1 gap-2.5 sm:grid-cols-2">
                  <article
                    v-for="reward in rewards"
                    :key="reward.id"
                    class="flex flex-col rounded-lg border border-c-border-soft bg-c-surface-2 px-3 py-2.5 transition-colors hover:border-c-border"
                  >
                    <div class="flex items-center gap-2.5">
                      <span
                        class="flex h-8 w-8 shrink-0 items-center justify-center rounded-md bg-brand-400/10 text-brand-400"
                      >
                        <el-icon :size="16"><component :is="iconName(reward.icon)" /></el-icon>
                      </span>
                      <div class="min-w-0 flex-1">
                        <p class="truncate text-[12px] font-medium text-c-strong" :title="reward.title">
                          {{ reward.title }}
                        </p>
                        <p class="mt-0.5 text-[10.5px] text-c-placeholder">
                          {{ t('game.shop.cost', { cost: reward.cost }) }}
                          <span v-if="reward.preset">{{ t('game.shop.preset') }}</span>
                        </p>
                      </div>
                    </div>
                    <div class="mt-2.5 flex items-center gap-1">
                      <el-button
                        size="small"
                        type="primary"
                        :disabled="!canAfford(reward.cost)"
                        @click="doRedeem(reward)"
                      >
                        {{ t('game.shop.redeem') }}
                      </el-button>
                      <el-button size="small" text @click="openEdit(reward)">{{ t('common.edit') }}</el-button>
                      <el-button size="small" text @click="archiveReward(reward)">{{ t('common.archive') }}</el-button>
                      <span
                        v-if="!canAfford(reward.cost)"
                        class="ml-auto text-[10px] text-c-placeholder"
                      >
                        {{ t('game.shop.shortfall', { n: shortfall(reward.cost) }) }}
                      </span>
                    </div>
                  </article>
                </div>
              </div>
            </div>
          </StatsPanel>

          <StatsPanel
            :title="t('game.redemptions.title')"
            :hint="pendingCount > 0 ? t('game.redemptions.pendingHint', { count: pendingCount }) : t('game.redemptions.emptyHint')"
            :index="5"
            :skeleton="showSkeleton"
            :empty="!redemptions.length"
            min-height="320px"
          >
            <div class="h-full overflow-y-auto px-4 pb-4">
              <ul class="flex flex-col gap-2">
                <li
                  v-for="redemption in sortedRedemptions"
                  :key="redemption.id"
                  class="flex items-center gap-3 rounded-lg border border-c-border-soft bg-c-surface-2 px-3 py-2"
                >
                  <span
                    class="h-1.5 w-1.5 shrink-0 rounded-full"
                    :class="redemption.status === 'pending' ? 'bg-c-warning' : 'bg-c-success'"
                  />
                  <div class="min-w-0 flex-1">
                    <p class="truncate text-[12px] text-c-strong" :title="redemption.title">
                      {{ redemption.title }}
                    </p>
                    <p class="mt-0.5 text-[10.5px] text-c-placeholder">
                      {{ t('game.redemptions.meta', { cost: redemption.cost, day: dayLabel(redemption.createdAt), time: timeLabel(redemption.createdAt) }) }}
                    </p>
                  </div>
                  <el-button
                    v-if="redemption.status === 'pending'"
                    size="small"
                    @click="doFulfill(redemption)"
                  >
                    <el-icon class="mr-1"><Check /></el-icon>
                    {{ t('game.redemptions.fulfill') }}
                  </el-button>
                  <span v-else class="shrink-0 text-[10.5px] text-c-placeholder">{{ t('game.redemptions.fulfilled') }}</span>
                </li>
              </ul>
            </div>
          </StatsPanel>
        </div>

        <!-- 五、灵石流水 -->
        <StatsPanel
          :title="t('game.ledger.title')"
          :hint="t('game.ledger.hint')"
          :index="6"
          :skeleton="showSkeleton"
          :empty="!ledger.length"
          min-height="260px"
        >
          <div class="h-full overflow-y-auto px-4 pb-4">
            <div v-for="group in ledgerGroups" :key="group.key" class="mb-3 last:mb-0">
              <p class="mb-1.5 text-[10.5px] font-medium tracking-[0.08em] text-c-muted">
                {{ group.label }}
              </p>
              <ul class="flex flex-col">
                <li
                  v-for="entry in group.items"
                  :key="entry.id"
                  class="flex items-center gap-3 border-b border-c-border-soft py-1.5 last:border-0"
                >
                  <span class="min-w-0 flex-1 truncate text-[11.5px] text-c-secondary">
                    {{ reasonText(entry) }}
                    <span class="text-c-placeholder">· {{ refText(entry) }}</span>
                  </span>
                  <span class="shrink-0 font-mono text-[10.5px] text-c-placeholder">
                    {{ timeLabel(entry.at) }}
                  </span>
                  <span
                    class="min-w-[104px] shrink-0 whitespace-nowrap text-right font-mono text-[11.5px] tabular-nums"
                    :class="amountClass(entry)"
                  >
                    {{ amountText(entry) }}
                  </span>
                </li>
              </ul>
            </div>
          </div>
        </StatsPanel>

      </div>
    </div>

    <!-- 奖励新增 / 编辑 -->
    <el-dialog
      v-model="dialogVisible"
      :title="editingID === null ? t('game.dialog.createTitle') : t('game.dialog.editTitle')"
      width="400px"
      append-to-body
    >
      <el-form :label-width="locale === 'en' ? '104px' : '64px'" @submit.prevent>
        <el-form-item :label="t('game.dialog.name')">
          <el-input v-model="form.title" maxlength="24" :placeholder="t('game.dialog.namePlaceholder')" />
        </el-form-item>
        <el-form-item :label="t('game.dialog.cost')">
          <el-input-number v-model="form.cost" :min="1" :step="10" class="w-full" />
        </el-form-item>
        <el-form-item :label="t('game.dialog.icon')">
          <el-select v-model="form.icon" class="w-full">
            <el-option
              v-for="option in iconOptions"
              :key="option.value"
              :label="option.label"
              :value="option.value"
            />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" @click="submitReward">{{ t('common.save') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
/* 与统计页同一套入场语言：240ms、同一条缓动，播完不占 transform */
.hero {
  animation: hero-in 240ms cubic-bezier(0.16, 1, 0.3, 1) backwards;
}

@keyframes hero-in {
  from {
    opacity: 0;
    transform: translateY(5px);
  }
}

@media (prefers-reduced-motion: reduce) {
  .hero {
    animation: none;
  }
}

/* ----- 徽章墙：与任务页同款视图切换 + 卡片 ----- */
.badge-view-switch {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  border-radius: 7px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-fill-faint);
  padding: 2px;
}
.badge-view-switch button {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  border-radius: 5px;
  padding: 2px 8px;
  font-size: 11px;
  color: var(--c-placeholder);
  transition:
    background-color 150ms ease,
    color 150ms ease;
}
.badge-view-switch button:hover {
  color: var(--c-secondary);
}
.badge-view-switch button.is-on {
  background: var(--c-surface-2);
  color: var(--c-strong);
  box-shadow: 0 1px 2px rgb(0 0 0 / 0.12);
}

.badge-card {
  border-color: var(--c-border-soft);
  background: var(--c-surface-2);
  transition:
    border-color 180ms ease,
    background-color 180ms ease,
    box-shadow 180ms ease,
    transform 180ms ease;
}
.badge-card.is-earned {
  border-color: rgb(var(--ac-brand-400) / 0.4);
  background: rgb(var(--ac-brand-400) / 0.05);
}
.badge-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 6px 18px rgb(0 0 0 / 0.07);
}
.badge-card.is-locked {
  opacity: 0.86;
}

@media (prefers-reduced-motion: reduce) {
  .badge-card {
    transition: none;
  }
  .badge-card:hover {
    transform: none;
  }
}
</style>

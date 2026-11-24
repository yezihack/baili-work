<script setup lang="ts">
/**
 * TODO · 修行页。
 *
 * 六块内容，围绕「规则 → 赚 → 花 → 兑现 → 可审计」一条链路：
 *   1) 境界卡：境界名 + 修为进度环 + 灵石余额 + 连续完成；
 *   2) 规则卡：不同优先级的灵石/修为发放量、准时加成、专注与境界阶梯；
 *   3) 奖励商店：预置与自定义奖励，余额不足禁用兑换；
 *   4) 兑换记录：待兑现 / 已兑现两态，一键兑现；
 *   5) 灵石流水：按日期倒序，显示原因、金额与关联任务/兑换；
 *   6) 徽章墙：任务与打卡成就的荣誉记录，已获不回收。
 *
 * 顶栏的「重置进度」只清修行数据，不动奖励商店与 TODO 任务，也不回收徽章。
 * 数值与幂等全部由后端 internal/game 负责，本页只做展示与动作编排；
 * 浏览器预览时 api/preview-game 以同口径实现同样的行为。
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Check, Plus, Refresh } from '@element-plus/icons-vue'

import StatsPanel from '@/components/todo/StatsPanel.vue'
import TodoProgressRing from '@/components/todo/TodoProgressRing.vue'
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
          .map((id) => bd.badges.find((b) => b.id === id)?.name)
          .filter((name): name is string => !!name)
        ElMessage.success(`获得新徽章：${names.join('、')}`)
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
const nextRealmText = computed(() => {
  const p = profile.value
  if (!p) return '—'
  if (p.nextRealmAt <= 0) return '已登顶，修为只进不退'
  return `距下一境界还需 ${Math.max(0, p.nextRealmAt - p.cultivation)} 修为`
})

/** 规则卡里的境界阶梯，直接由共享常量拼出，避免文案与数值分家 */
const realmLadderText = computed(() =>
  REALMS.map((r) => `${r.name} ${r.at}`).join(' → '),
)

function canAfford(cost: number): boolean {
  return stone.value >= cost
}

function shortfall(cost: number): number {
  return Math.max(0, cost - stone.value)
}

/** 待兑现排在前面，同状态按兑换时间倒序 */
const sortedRedemptions = computed(() =>
  [...redemptions.value].sort((a, b) => {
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

// ---------------------------------------------------------------------------
// 奖励图标：后端只存语义键，前端映射到 Element Plus 图标
// ---------------------------------------------------------------------------

const ICON_OPTIONS: Array<{ value: GameRewardIcon; label: string; icon: string }> = [
  { value: 'coffee', label: '休息', icon: 'Coffee' },
  { value: 'video', label: '影音', icon: 'VideoPlay' },
  { value: 'food', label: '美食', icon: 'Food' },
  { value: 'sunrise', label: '自由时间', icon: 'Sunny' },
  { value: 'gift', label: '礼物', icon: 'Present' },
  { value: 'star', label: '特别奖励', icon: 'Star' },
]

function iconName(key: GameRewardIcon): string {
  return ICON_OPTIONS.find((o) => o.value === key)?.icon ?? 'Present'
}

// ---------------------------------------------------------------------------
// 流水文案
// ---------------------------------------------------------------------------

const REASON_LABEL: Record<string, string> = {
  task_done: '完成任务',
  task_done_reversal: '重复奖励冲正',
  focus: '专注奖励',
  starter: '起步灵石',
  redeem: '兑换奖励',
}

function reasonText(entry: GameLedgerEntry): string {
  return REASON_LABEL[entry.reason] ?? entry.reason
}

function currencyText(entry: GameLedgerEntry): string {
  return entry.currency === 'stone' ? '灵石' : '修为'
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
  if (entry.refType === 'todo' && entry.refId > 0) return `任务 #${entry.refId}`
  if (entry.refType === 'redemption' && entry.refId > 0) {
    const title = redemptionTitleByID.value.get(entry.refId)
    return title ? `兑换「${title}」` : `兑换 #${entry.refId}`
  }
  return '系统'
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
    ElMessage.success(`已兑换「${reward.title}」，享受后记得标记兑现`)
  } catch (err) {
    ElMessage.error(errText(err))
  }
}

async function doFulfill(redemption: GameRedemption): Promise<void> {
  try {
    await fulfillRedemption(redemption.id)
    ElMessage.success('已标记兑现')
  } catch (err) {
    ElMessage.error(errText(err))
  }
}

/** 重置只清修行进度：奖励商店与 TODO 任务都保留，已发放的奖励不回收 */
async function doReset(): Promise<void> {
  try {
    await ElMessageBox.confirm(
      `将清空灵石、修为、全部流水与兑换记录，并重新发放 ${STARTER_STONE} 灵石；连续完成从今天重新计算。奖励商店与 TODO 任务不会删除，此操作不可撤销。`,
      '重置修行进度',
      {
        type: 'warning',
        confirmButtonText: '确认重置',
        cancelButtonText: '取消',
        confirmButtonClass: 'el-button--danger',
      },
    )
  } catch {
    return
  }
  resetting.value = true
  try {
    await resetGame()
    ElMessage.success('修行进度已重置')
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
    ElMessage.warning('请填写奖励名称')
    return
  }
  if (form.value.cost <= 0) {
    ElMessage.warning('灵石代价必须大于 0')
    return
  }
  try {
    if (editingID.value === null) {
      await addReward(title, form.value.cost, form.value.icon)
      ElMessage.success('奖励已添加')
    } else {
      await updateReward(editingID.value, title, form.value.cost, form.value.icon, false)
      ElMessage.success('奖励已更新')
    }
    dialogVisible.value = false
  } catch (err) {
    ElMessage.error(errText(err))
  }
}

async function archiveReward(reward: GameReward): Promise<void> {
  try {
    await ElMessageBox.confirm(
      `归档后「${reward.title}」不再出现在商店，历史兑换记录仍然保留。`,
      '归档奖励',
      { type: 'warning', confirmButtonText: '归档', cancelButtonText: '取消' },
    )
  } catch {
    return
  }
  try {
    await updateReward(reward.id, reward.title, reward.cost, reward.icon, true)
    ElMessage.success('已归档')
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
          <h1 class="mt-0.5 font-display text-lg font-semibold text-c-strong">修行</h1>
          <p class="mt-0.5 truncate text-[11px] text-c-placeholder">
            完成任务积累灵石与修为，境界随修为提升；灵石可兑换奖励，兑现后落一笔流水。
          </p>
        </div>
        <div class="flex shrink-0 items-center gap-2">
          <el-button size="small" type="danger" plain :loading="resetting" @click="doReset">
            重置进度
          </el-button>
          <el-button size="small" :loading="loading" @click="refresh">
            <el-icon class="mr-1"><Refresh /></el-icon>
            刷新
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
                <p class="wb-eyebrow">当前境界</p>
                <p class="mt-1 font-display text-2xl font-semibold leading-none text-c-strong">
                  {{ profile?.realm ?? '—' }}
                </p>
                <p class="mt-1.5 text-[11px] text-c-placeholder">{{ nextRealmText }}</p>
              </div>
            </div>

            <div class="hidden h-12 w-px bg-c-divider sm:block" />

            <div>
              <p class="wb-eyebrow">灵石余额</p>
              <p class="mt-1 font-mono text-2xl font-semibold leading-none tabular-nums text-brand-400">
                {{ stone }}
              </p>
              <p class="mt-1.5 text-[10.5px] text-c-placeholder">可消费，用于兑换奖励</p>
            </div>

            <div>
              <p class="wb-eyebrow">修为</p>
              <p class="mt-1 font-mono text-2xl font-semibold leading-none tabular-nums text-c-strong">
                {{ profile?.cultivation ?? 0 }}
              </p>
              <p class="mt-1.5 text-[10.5px] text-c-placeholder">只增不减，决定境界</p>
            </div>

            <div>
              <p class="wb-eyebrow">连续完成</p>
              <p class="mt-1 font-mono text-2xl font-semibold leading-none tabular-nums text-c-strong">
                {{ profile?.currentStreak ?? 0 }}<span class="ml-1 text-[12px] font-normal text-c-muted">天</span>
              </p>
              <p class="mt-1.5 text-[10.5px] text-c-placeholder">
                最佳 {{ profile?.bestStreak ?? 0 }} 天 · 放弃/冻结/失败会中断
              </p>
            </div>
          </div>
        </section>

        <!-- 二、奖励规则：写清一个任务到底发多少 -->
        <StatsPanel
          title="奖励规则"
          hint="一个任务发多少取决于优先级；灵石可花，修为只增"
          :index="2"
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
                <p class="text-[11px] text-c-muted">优先级 {{ rule.priority }} · {{ rule.label }}</p>
                <p class="mt-1 font-mono text-[12px] font-medium text-c-strong">
                  {{ rule.stone }} 灵石 <span class="text-c-placeholder">+</span> {{ rule.cultivation }} 修为
                </p>
              </div>
            </div>
            <ul class="mt-3 flex flex-col gap-1 text-[11px] leading-relaxed text-c-secondary">
              <li>· 准时完成：灵石 ×1.2、修为不变；按勾选完成时刻与截止时间比较。</li>
              <li>· 专注：跨会话累计每满 24 小时 +1 灵石 +1 修为，按任务与开始时刻去重。</li>
              <li>
                · 起步 {{ STARTER_STONE }} 灵石 / 0 修为；同一任务同一自然日只发一次，撤销完成不回收。
              </li>
              <li>
                · 境界：{{ realmLadderText }}（修为，门槛按 ×4 → ×8 → ×16 递增）。放弃/冻结/失败只中断连续完成，已得奖励不扣回。
              </li>
            </ul>
          </div>
        </StatsPanel>

        <!-- 三、奖励商店 + 兑换记录 -->
        <div class="grid grid-cols-1 gap-4 xl:grid-cols-2">
          <StatsPanel
            title="奖励商店"
            hint="用灵石兑换想要的奖励；先待兑现，享受后标记兑现"
            :index="3"
            :skeleton="showSkeleton"
            min-height="320px"
          >
            <div class="flex h-full flex-col">
              <div class="flex shrink-0 justify-end px-4 pb-2">
                <el-button size="small" @click="openCreate">
                  <el-icon class="mr-1"><Plus /></el-icon>
                  新增奖励
                </el-button>
              </div>
              <div class="min-h-0 flex-1 overflow-y-auto px-4 pb-4">
                <!-- 空态放在插槽内：面板的 empty 会连插槽一起隐藏，「新增奖励」就点不到了 -->
                <p
                  v-if="!rewards.length"
                  class="grid place-items-center py-10 text-xs text-c-placeholder"
                >
                  还没有奖励，先新增一个想兑换的吧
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
                          {{ reward.cost }} 灵石
                          <span v-if="reward.preset"> · 预置</span>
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
                        兑换
                      </el-button>
                      <el-button size="small" text @click="openEdit(reward)">编辑</el-button>
                      <el-button size="small" text @click="archiveReward(reward)">归档</el-button>
                      <span
                        v-if="!canAfford(reward.cost)"
                        class="ml-auto text-[10px] text-c-placeholder"
                      >
                        还差 {{ shortfall(reward.cost) }}
                      </span>
                    </div>
                  </article>
                </div>
              </div>
            </div>
          </StatsPanel>

          <StatsPanel
            title="兑换记录"
            :hint="pendingCount > 0 ? `${pendingCount} 项待兑现` : '兑换后在这里标记兑现'"
            :index="4"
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
                      {{ redemption.cost }} 灵石 · {{ dayLabel(redemption.createdAt) }}
                      {{ timeLabel(redemption.createdAt) }} 兑换
                    </p>
                  </div>
                  <el-button
                    v-if="redemption.status === 'pending'"
                    size="small"
                    @click="doFulfill(redemption)"
                  >
                    <el-icon class="mr-1"><Check /></el-icon>
                    标记已兑现
                  </el-button>
                  <span v-else class="shrink-0 text-[10.5px] text-c-placeholder">已兑现</span>
                </li>
              </ul>
            </div>
          </StatsPanel>
        </div>

        <!-- 四、灵石流水 -->
        <StatsPanel
          title="灵石流水"
          hint="灵石与修为的每一笔变动，按时间倒序；除主动重置外流水只增不改"
          :index="5"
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
                    class="w-[104px] shrink-0 text-right font-mono text-[11.5px] tabular-nums"
                    :class="amountClass(entry)"
                  >
                    {{ amountText(entry) }}
                  </span>
                </li>
              </ul>
            </div>
          </div>
        </StatsPanel>

        <!-- 五、徽章墙：任务与打卡的荣誉记录，撤销与重置都不回收 -->
        <StatsPanel
          title="徽章墙"
          :hint="`已获得 ${badges?.earned ?? 0} / ${badges?.total ?? 0} · 任务与打卡成就，获得后不回收`"
          :index="6"
          :skeleton="showSkeleton"
          :empty="!badges?.badges.length"
          min-height="auto"
        >
          <div class="px-4 pb-4">
            <div v-for="group in BADGE_GROUPS" :key="group.key" class="mt-3 first:mt-0">
              <p class="mb-2 text-[11px] font-medium text-c-muted">{{ group.label }}</p>
              <div class="grid grid-cols-1 gap-2.5 sm:grid-cols-2 lg:grid-cols-3">
                <article
                  v-for="item in badgesOf(group.key)"
                  :key="item.id"
                  class="flex items-center gap-3 rounded-lg border px-3 py-2.5 transition-colors"
                  :class="
                    item.earned
                      ? 'border-brand-400/40 bg-brand-400/5'
                      : 'border-c-border-soft bg-c-surface-2 opacity-70'
                  "
                >
                  <span
                    class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg font-display text-[16px]"
                    :class="item.earned ? 'bg-brand-400/15 text-brand-400' : 'bg-c-fill-faint text-c-placeholder'"
                    aria-hidden="true"
                  >
                    {{ item.icon }}
                  </span>
                  <div class="min-w-0 flex-1">
                    <div class="flex items-center gap-1.5">
                      <p class="truncate text-[12px] font-medium text-c-strong">{{ item.name }}</p>
                      <span
                        v-if="item.earned"
                        class="shrink-0 rounded bg-brand-400/15 px-1 py-0.5 text-[9px] text-brand-400"
                      >
                        已获得
                      </span>
                    </div>
                    <p class="mt-0.5 truncate text-[10.5px] text-c-placeholder" :title="item.description">
                      {{ item.description }}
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
                          ? `达成于 ${dayLabel(item.earnedAt)}`
                          : `${item.progress} / ${item.target} ${item.unit}`
                      }}
                    </p>
                  </div>
                </article>
              </div>
            </div>
          </div>
        </StatsPanel>
      </div>
    </div>

    <!-- 奖励新增 / 编辑 -->
    <el-dialog
      v-model="dialogVisible"
      :title="editingID === null ? '新增奖励' : '编辑奖励'"
      width="380px"
      append-to-body
    >
      <el-form label-width="64px" @submit.prevent>
        <el-form-item label="名称">
          <el-input v-model="form.title" maxlength="24" placeholder="例如：看一部电影" />
        </el-form-item>
        <el-form-item label="灵石">
          <el-input-number v-model="form.cost" :min="1" :step="10" class="w-full" />
        </el-form-item>
        <el-form-item label="图标">
          <el-select v-model="form.icon" class="w-full">
            <el-option
              v-for="option in ICON_OPTIONS"
              :key="option.value"
              :label="option.label"
              :value="option.value"
            />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submitReward">保存</el-button>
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
</style>

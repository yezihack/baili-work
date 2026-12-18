<script setup lang="ts">
/**
 * 全局全屏休息锁屏覆层（挂载于 MainLayout，Teleport 至 body 顶层）。
 *
 * 纵深防御输入屏蔽：
 *   1. Windows 桌面端在「强制休息模式」下由 Go 底层 WH_KEYBOARD_LL 全局吞掉全部键盘输入；
 *   2. 前端同时在 capture 阶段拦截所有 keydown/keyup/keypress/wheel/beforeinput/contextmenu
 *      与非控件点击，避免任何背景焦点或浏览器快捷键穿透；
 *   3. 强制休息模式下彻底移除「长按 3 秒紧急解锁」控件，后端 EmergencyUnlock 亦同步拒绝。
 */
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { Check, Lock, RefreshRight, Timer, Unlock } from '@element-plus/icons-vue'

import HealthTaskIcon from '@/components/health/HealthTaskIcon.vue'
import { useI18n } from '@/i18n'
import { useHealthStore } from '@/stores/health'
import type { HealthTaskIcon as HealthTaskIconType } from '@/types/health'
import {
  evaluateLockSnooze,
  formatDynamicDeltaShort,
  formatLockClock,
  localizedTaskDesc,
  localizedTaskTitle,
  pickLockMedicalFact,
} from '@/utils/health-rules'

const healthStore = useHealthStore()
const { t } = useI18n()

const lock = computed(() => healthStore.activeLock)
const snoozeState = computed(() => evaluateLockSnooze(lock.value, t))
const lockTitle = computed(() =>
  lock.value?.waitingConfirm
    ? t('health.lock.confirmTitle')
    : localizedTaskTitle({ id: lock.value?.primaryTaskId, title: lock.value?.title }, t),
)
const lockDesc = computed(() =>
  lock.value?.waitingConfirm
    ? t('health.lock.confirmDesc')
    : localizedTaskDesc({ id: lock.value?.primaryTaskId, desc: lock.value?.desc }, t),
)

// ---------------------------------------------------------------------------
// 分类型权威循证健康科普卡片（每次锁屏按类型呈现，支持合并切换与换一条）
// ---------------------------------------------------------------------------

const selectedMedicalCategory = ref<HealthTaskIconType | ''>('')
const medicalFactOffset = ref(0)

watch(
  () => lock.value?.sessionId,
  () => {
    selectedMedicalCategory.value = ''
    medicalFactOffset.value = 0
  },
)

const medicalCardState = computed(() =>
  pickLockMedicalFact(lock.value, selectedMedicalCategory.value, medicalFactOffset.value),
)

function medicalCategoryLabel(cat: HealthTaskIconType): string {
  return t(`health.lock.cat.${cat}`)
}

function medicalBadgeTone(cat: HealthTaskIconType): string {
  switch (cat) {
    case 'sit':
      return 'border-[#f59e0b]/35 bg-[#f59e0b]/12 text-[#fcd34d]'
    case 'water':
      return 'border-[#38bdf8]/35 bg-[#38bdf8]/12 text-[#7dd3fc]'
    case 'eye':
      return 'border-[#34d399]/35 bg-[#34d399]/12 text-[#6ee7b7]'
    case 'stretch':
      return 'border-[#a78bfa]/35 bg-[#a78bfa]/12 text-[#c4b5fd]'
    default:
      return 'border-[#f0a32a]/35 bg-[#f0a32a]/12 text-[#fcd34d]'
  }
}

function selectMedicalCategory(cat: HealthTaskIconType): void {
  selectedMedicalCategory.value = cat
  medicalFactOffset.value = 0
}

function nextMedicalFact(): void {
  medicalFactOffset.value += 1
}

const RING_RADIUS = 102
const RING_CIRCUMFERENCE = 2 * Math.PI * RING_RADIUS

const ringOffset = computed(() => {
  const l = lock.value
  if (!l || l.totalSec <= 0) return 0
  const ratio = Math.max(0, Math.min(1, l.remainingSec / l.totalSec))
  return RING_CIRCUMFERENCE * (1 - ratio)
})

const clockText = computed(() => formatLockClock(lock.value?.remainingSec ?? 0))

// ---------------------------------------------------------------------------
// 长按 3 秒紧急解锁（仅普通模式显示；Pointer 捕获 + 单调时间戳，防失焦中断）
// ---------------------------------------------------------------------------

const HOLD_DURATION_MS = 3000
const holdProgress = ref(0)
const holding = ref(false)
let holdStartedAt = 0
let holdRaf: number | null = null
let holdTimeout: number | null = null
let activePointerId: number | null = null
let activePointerTarget: HTMLElement | null = null

function updateHoldFrame(): void {
  if (!holding.value) return
  const elapsed = performance.now() - holdStartedAt
  holdProgress.value = Math.min(100, (elapsed / HOLD_DURATION_MS) * 100)
  if (holdProgress.value < 100) {
    holdRaf = window.requestAnimationFrame(updateHoldFrame)
  }
}

function startEmergencyHold(event: PointerEvent): void {
  const l = lock.value
  if (!l || l.strictMode || l.waitingConfirm || holding.value) return
  event.preventDefault()
  event.stopPropagation()

  const el = event.currentTarget as HTMLElement | null
  if (el && typeof el.setPointerCapture === 'function') {
    try {
      el.setPointerCapture(event.pointerId)
      activePointerId = event.pointerId
      activePointerTarget = el
    } catch {
      activePointerId = null
      activePointerTarget = null
    }
  }

  holding.value = true
  holdProgress.value = 0
  holdStartedAt = performance.now()
  holdRaf = window.requestAnimationFrame(updateHoldFrame)
  holdTimeout = window.setTimeout(() => {
    cancelEmergencyHold()
    void healthStore.emergencyUnlock()
  }, HOLD_DURATION_MS)
}

function cancelEmergencyHold(): void {
  if (activePointerTarget && activePointerId !== null) {
    try {
      activePointerTarget.releasePointerCapture(activePointerId)
    } catch {
      /* ignore */
    }
  }
  activePointerId = null
  activePointerTarget = null
  if (holdRaf !== null) {
    window.cancelAnimationFrame(holdRaf)
    holdRaf = null
  }
  if (holdTimeout !== null) {
    window.clearTimeout(holdTimeout)
    holdTimeout = null
  }
  holding.value = false
  holdProgress.value = 0
}

// ---------------------------------------------------------------------------
// 前端 Capture 阶段全量键盘/滚轮/无关点击拦截器
// ---------------------------------------------------------------------------

let guardInstalled = false

function swallowEvent(event: Event): void {
  event.preventDefault()
  event.stopPropagation()
  if (typeof event.stopImmediatePropagation === 'function') {
    event.stopImmediatePropagation()
  }
}

function onGuardKey(event: KeyboardEvent): void {
  const l = lock.value
  if (!l) return
  swallowEvent(event)
  // 强制休息模式下禁止任何键盘交互；仅普通模式且等待确认时允许 Enter/Space 确认完成
  if (!l.strictMode && l.waitingConfirm && event.type === 'keydown') {
    if (event.key === 'Enter' || event.key === ' ' || event.code === 'Space') {
      void healthStore.completeLock()
    }
  }
}

function onGuardBlocked(event: Event): void {
  if (!lock.value) return
  swallowEvent(event)
}

function onGuardPointer(event: Event): void {
  if (!lock.value) return
  const target = event.target
  if (target instanceof Element && target.closest('[data-health-lock-control]')) {
    return
  }
  swallowEvent(event)
}

function installGuard(): void {
  if (guardInstalled || typeof window === 'undefined') return
  guardInstalled = true
  const opts: AddEventListenerOptions = { capture: true, passive: false }
  window.addEventListener('keydown', onGuardKey, opts)
  window.addEventListener('keyup', onGuardKey, opts)
  window.addEventListener('keypress', onGuardKey, opts)
  window.addEventListener('wheel', onGuardBlocked, opts)
  window.addEventListener('beforeinput', onGuardBlocked, opts)
  window.addEventListener('contextmenu', onGuardBlocked, opts)
  window.addEventListener('pointerdown', onGuardPointer, opts)
  window.addEventListener('mousedown', onGuardPointer, opts)
  window.addEventListener('click', onGuardPointer, opts)
}

function removeGuard(): void {
  if (!guardInstalled || typeof window === 'undefined') return
  guardInstalled = false
  const opts: AddEventListenerOptions = { capture: true }
  window.removeEventListener('keydown', onGuardKey, opts)
  window.removeEventListener('keyup', onGuardKey, opts)
  window.removeEventListener('keypress', onGuardKey, opts)
  window.removeEventListener('wheel', onGuardBlocked, opts)
  window.removeEventListener('beforeinput', onGuardBlocked, opts)
  window.removeEventListener('contextmenu', onGuardBlocked, opts)
  window.removeEventListener('pointerdown', onGuardPointer, opts)
  window.removeEventListener('mousedown', onGuardPointer, opts)
  window.removeEventListener('click', onGuardPointer, opts)
}

watch(
  () => !!lock.value,
  (active) => {
    if (active) {
      if (document.activeElement instanceof HTMLElement) {
        document.activeElement.blur()
      }
      installGuard()
    } else {
      cancelEmergencyHold()
      removeGuard()
    }
  },
  { immediate: true },
)

onBeforeUnmount(() => {
  cancelEmergencyHold()
  removeGuard()
})
</script>

<template>
  <Teleport to="body">
    <div
      v-if="lock"
      class="health-lock-root fixed inset-0 z-[99999] flex select-none flex-col items-center justify-center overflow-hidden bg-[#0c0d10] text-[#f5f6f8]"
      role="dialog"
      aria-modal="true"
      :aria-label="t('health.lock.aria')"
    >
      <!-- 可选自定义背景图 + 深色保护遮罩 -->
      <img
        v-if="lock.bgImageUrl"
        :src="lock.bgImageUrl"
        alt=""
        class="pointer-events-none absolute inset-0 h-full w-full object-cover opacity-35"
      />
      <div
        class="pointer-events-none absolute inset-0"
        style="background: radial-gradient(circle at 50% 38%, rgba(240, 163, 42, 0.12), rgba(12, 13, 16, 0.92) 64%)"
      />

      <!-- 顶部琥珀细线 -->
      <div class="pointer-events-none absolute inset-x-0 top-0 h-[3px] bg-brand-500" />

      <!-- 中央内容容器 -->
      <div class="relative z-10 flex w-full max-w-[620px] flex-col items-center px-6 py-4 text-center">
        <!-- 锁屏状态徽标 -->
        <div
          class="inline-flex items-center gap-2 rounded-full border px-3.5 py-1 text-xs font-medium tracking-wide"
          :class="
            lock.strictMode
              ? 'border-rose-500/45 bg-rose-500/15 text-rose-300'
              : 'border-brand-500/35 bg-brand-500/12 text-brand-300'
          "
        >
          <el-icon :size="13"><Lock /></el-icon>
          <span v-if="lock.strictMode">
            {{ lock.keyboardLocked ? t('health.lock.strictKeyboard') : t('health.lock.strictBasic') }}
          </span>
          <span v-else>{{ t('health.lock.normalBadge') }}</span>
        </div>

        <!-- 倒计时圆环 -->
        <div class="relative mt-5 grid h-[204px] w-[204px] place-items-center">
          <svg class="h-full w-full -rotate-90" viewBox="0 0 232 232" aria-hidden="true">
            <circle
              cx="116"
              cy="116"
              :r="RING_RADIUS"
              fill="none"
              stroke="rgba(255,255,255,0.09)"
              stroke-width="6"
            />
            <circle
              cx="116"
              cy="116"
              :r="RING_RADIUS"
              fill="none"
              :stroke="lock.waitingConfirm ? '#22c55e' : '#f0a32a'"
              stroke-width="6"
              stroke-linecap="round"
              :stroke-dasharray="RING_CIRCUMFERENCE"
              :stroke-dashoffset="ringOffset"
              class="transition-[stroke-dashoffset] duration-500 ease-out"
            />
          </svg>

          <div class="absolute inset-0 flex flex-col items-center justify-center">
            <div class="mb-1.5 text-brand-400">
              <HealthTaskIcon :icon="lock.icon" :size="24" />
            </div>
            <div class="font-mono text-5xl font-semibold tracking-tight tabular-nums text-[#f5f6f8]">
              {{ lock.waitingConfirm ? '00:00' : clockText }}
            </div>
            <div class="mt-1.5 text-xs text-[#9ca3af]">
              {{ lock.waitingConfirm ? t('health.lock.timeUp') : t('health.lock.totalSec', { sec: lock.totalSec }) }}
            </div>
          </div>
        </div>

        <!-- 标题与提示语 -->
        <h1 class="mt-5 font-display text-2xl font-semibold tracking-tight text-[#f5f6f8]">
          {{ lockTitle }}
        </h1>
        <p class="mt-1.5 max-w-[480px] text-xs leading-relaxed text-[#b6bcc8]">
          {{ lockDesc }}
        </p>

        <!-- 合并任务标识 -->
        <div
          v-if="lock.mergedTaskIds.length > 1"
          class="mt-2.5 rounded-md border border-white/10 bg-white/5 px-2.5 py-1 text-[11px] text-[#b6bcc8]"
        >
          {{ t('health.lock.merged', { count: lock.mergedTaskIds.length }) }}
        </div>

        <!-- 动态闹钟联动预演提示 -->
        <div
          v-if="lock.plannedDynamicAdjustments?.length"
          class="mt-2 rounded-md border border-sky-300/30 bg-sky-300/10 px-3 py-1.5 text-[11px] text-[#bae6fd]"
        >
          {{ t('health.lock.plannedIntro') }}
          <span
            v-for="(adj, idx) in lock.plannedDynamicAdjustments"
            :key="adj.taskId"
            class="font-medium text-white"
          >{{ idx > 0 ? t('health.lock.listJoin') : '' }}{{ t('health.lock.plannedItem', { name: localizedTaskTitle({ id: adj.taskId, title: adj.taskTitle }, t), delta: formatDynamicDeltaShort(adj.addedSec) }) }}</span>{{ t('health.lock.plannedOutro') }}
        </div>

        <!-- 分类型权威医疗健康科普卡 -->
        <section
          :aria-label="t('health.lock.medicalAria')"
          class="mt-4 w-full rounded-2xl border border-white/12 bg-white/[0.045] px-5 py-4 text-left"
        >
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="flex flex-wrap items-center gap-1.5">
              <span
                class="inline-flex items-center rounded-full border px-2.5 py-0.5 text-[10.5px] font-semibold tracking-wide"
                :class="medicalBadgeTone(medicalCardState.category)"
              >
                {{ t(medicalCardState.fact.badgeKey ?? 'health.fact.custom-plos-2022.badge') }}
              </span>
              <template v-if="medicalCardState.categories.length > 1">
                <button
                  v-for="cat in medicalCardState.categories"
                  :key="cat"
                  data-health-lock-control
                  type="button"
                  class="rounded-full border px-2 py-0.5 text-[10.5px] transition"
                  :class="
                    medicalCardState.category === cat
                      ? 'border-white/35 bg-white/15 font-medium text-white'
                      : 'border-white/10 bg-white/5 text-[#9ca3af] hover:border-white/25 hover:text-white'
                  "
                  @click="selectMedicalCategory(cat)"
                >
                  {{ medicalCategoryLabel(cat) }}{{ t('health.lock.categorySuffix') }}
                </button>
              </template>
            </div>

            <button
              v-if="medicalCardState.total > 1"
              data-health-lock-control
              type="button"
              class="inline-flex items-center gap-1 rounded-md px-2 py-0.5 text-[11px] text-[#9ca3af] transition hover:bg-white/10 hover:text-white"
              @click="nextMedicalFact"
            >
              <el-icon :size="11"><RefreshRight /></el-icon>
              <span>{{ t('health.lock.nextFact', { index: medicalCardState.index + 1, total: medicalCardState.total }) }}</span>
            </button>
          </div>

          <h2 class="mt-2.5 text-[14px] font-semibold leading-snug text-[#f5f6f8]">
            {{ t(medicalCardState.fact.headlineKey ?? 'health.fact.custom-plos-2022.headline') }}
          </h2>
          <p class="mt-1.5 text-xs leading-relaxed text-[#c6ccd7]">
            {{ t(medicalCardState.fact.detailKey ?? 'health.fact.custom-plos-2022.detail') }}
          </p>

          <div class="mt-3 space-y-1 border-t border-white/10 pt-2.5 text-[11.5px]">
            <div class="text-[#fde68a]">
              <span class="font-medium">{{ t('health.lock.advice') }}</span>{{ t(medicalCardState.fact.actionKey ?? 'health.fact.custom-plos-2022.action') }}
            </div>
            <div class="text-[10.5px] text-[#8f98a8]">
              {{ t('health.lock.source') }}{{ t(medicalCardState.fact.sourceKey ?? 'health.fact.custom-plos-2022.source') }}
            </div>
          </div>
        </section>

        <!-- 操作控制区 -->
        <div class="mt-6 flex flex-wrap items-center justify-center gap-3">
          <!-- 等待手动确认按钮 -->
          <button
            v-if="lock.waitingConfirm"
            data-health-lock-control
            type="button"
            class="inline-flex h-11 items-center gap-2 rounded-xl bg-emerald-600 px-6 text-sm font-semibold text-white transition hover:bg-emerald-500"
            @click="healthStore.completeLock()"
          >
            <el-icon :size="16"><Check /></el-icon>
            {{ t('health.lock.done') }}
          </button>

          <template v-else>
            <!-- 推迟按钮（受最大推迟次数与强制模式约束） -->
            <button
              v-if="snoozeState.allowed"
              data-health-lock-control
              type="button"
              class="inline-flex h-10 items-center gap-2 rounded-xl border border-white/15 bg-white/8 px-4 text-xs font-medium text-[#f5f6f8] transition hover:border-brand-400/60 hover:bg-white/12"
              @click="healthStore.snoozeLock()"
            >
              <el-icon :size="14"><Timer /></el-icon>
              <span>{{ t('health.lock.snooze', { minutes: lock.snoozeMinutes }) }}</span>
              <span class="rounded bg-white/10 px-1.5 py-0.5 font-mono text-[10px] tabular-nums text-brand-300">
                {{ lock.currentSnooze }}/{{ lock.maxSnoozeCount }}
              </span>
            </button>
            <div
              v-else
              class="inline-flex h-10 items-center gap-1.5 rounded-xl border border-white/10 bg-white/5 px-4 text-xs text-[#828a99]"
            >
              <el-icon :size="13"><Lock /></el-icon>
              <span>{{ snoozeState.hint }}</span>
            </div>

            <!-- 长按 3 秒紧急解锁：强制休息模式下彻底隐藏 -->
            <button
              v-if="!lock.strictMode"
              data-health-lock-control
              type="button"
              class="relative inline-flex h-10 items-center gap-2 overflow-hidden rounded-xl border border-white/15 bg-white/5 px-4 text-xs font-medium text-[#b6bcc8] transition hover:border-white/30 hover:text-white"
              @pointerdown="startEmergencyHold"
              @pointerup="cancelEmergencyHold"
              @pointercancel="cancelEmergencyHold"
              @pointerleave="cancelEmergencyHold"
            >
              <span
                class="pointer-events-none absolute inset-y-0 left-0 bg-brand-500/30 transition-none"
                :style="{ width: `${holdProgress}%` }"
              />
              <el-icon :size="13" class="relative z-10"><Unlock /></el-icon>
              <span class="relative z-10">
                {{
                  holding
                    ? t('health.lock.holding', { sec: Math.ceil(((100 - holdProgress) / 100) * 3) })
                    : t('health.lock.hold')
                }}
              </span>
            </button>
          </template>
        </div>

        <!-- 底部温和提示 -->
        <p class="mt-5 text-[11px] text-[#6b7280]">
          <template v-if="lock.strictMode">
            {{ t('health.lock.footerStrict') }}
          </template>
          <template v-else>
            {{ t('health.lock.footerNormal') }}
          </template>
        </p>
      </div>
    </div>
  </Teleport>
</template>

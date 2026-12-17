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
import { Check, Lock, Timer, Unlock } from '@element-plus/icons-vue'

import HealthTaskIcon from '@/components/health/HealthTaskIcon.vue'
import { useHealthStore } from '@/stores/health'
import { evaluateLockSnooze, formatDynamicDeltaShort, formatLockClock } from '@/utils/health-rules'

const healthStore = useHealthStore()

const lock = computed(() => healthStore.activeLock)
const snoozeState = computed(() => evaluateLockSnooze(lock.value))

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
      aria-label="健康休息锁屏"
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
      <div class="relative z-10 flex w-full max-w-[540px] flex-col items-center px-6 text-center">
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
            强制休息锁定中 · {{ lock.keyboardLocked ? '全键盘输入已全局屏蔽' : '已屏蔽键盘与紧急解锁' }}
          </span>
          <span v-else>健康休息锁屏</span>
        </div>

        <!-- 倒计时圆环 -->
        <div class="relative mt-8 grid h-[232px] w-[232px] place-items-center">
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
            <div class="mb-2 text-brand-400">
              <HealthTaskIcon :icon="lock.icon" :size="26" />
            </div>
            <div class="font-mono text-5xl font-semibold tracking-tight tabular-nums text-[#f5f6f8]">
              {{ lock.waitingConfirm ? '00:00' : clockText }}
            </div>
            <div class="mt-2 text-xs text-[#9ca3af]">
              {{ lock.waitingConfirm ? '休息时间已到' : `总时长 ${lock.totalSec} 秒` }}
            </div>
          </div>
        </div>

        <!-- 标题与提示语 -->
        <h1 class="mt-7 font-display text-2xl font-semibold tracking-tight text-[#f5f6f8]">
          {{ lock.waitingConfirm ? '已完成本轮休息？' : lock.title }}
        </h1>
        <p class="mt-2 max-w-[440px] text-sm leading-relaxed text-[#b6bcc8]">
          {{ lock.waitingConfirm ? '点击下方按钮确认返回工作状态。' : lock.desc }}
        </p>

        <!-- 合并任务标识 -->
        <div
          v-if="lock.mergedTaskIds.length > 1"
          class="mt-3 rounded-md border border-white/10 bg-white/5 px-2.5 py-1 text-[11px] text-[#b6bcc8]"
        >
          已智能合并 {{ lock.mergedTaskIds.length }} 项临近提醒，一次性完成休息
        </div>

        <!-- 动态闹钟联动预演提示 -->
        <div
          v-if="lock.plannedDynamicAdjustments?.length"
          class="mt-2.5 rounded-md border border-sky-300/30 bg-sky-300/10 px-3 py-1.5 text-[11px] text-[#bae6fd]"
        >
          动态闹钟联动：本次休息完成后，将自动为
          <span
            v-for="(adj, idx) in lock.plannedDynamicAdjustments"
            :key="adj.taskId"
            class="font-medium text-white"
          >{{ idx > 0 ? '、' : '' }}「{{ adj.taskTitle }}」顺延 {{ formatDynamicDeltaShort(adj.addedSec) }}</span>，避免连续打断
        </div>

        <!-- 操作控制区 -->
        <div class="mt-8 flex flex-wrap items-center justify-center gap-3">
          <!-- 等待手动确认按钮 -->
          <button
            v-if="lock.waitingConfirm"
            data-health-lock-control
            type="button"
            class="inline-flex h-11 items-center gap-2 rounded-xl bg-emerald-600 px-6 text-sm font-semibold text-white transition hover:bg-emerald-500"
            @click="healthStore.completeLock()"
          >
            <el-icon :size="16"><Check /></el-icon>
            已完成休息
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
              <span>推迟 {{ lock.snoozeMinutes }} 分钟</span>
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
                {{ holding ? `继续按住解锁 (${Math.ceil(((100 - holdProgress) / 100) * 3)}s)` : '长按 3 秒紧急解锁' }}
              </span>
            </button>
          </template>
        </div>

        <!-- 底部温和提示 -->
        <p class="mt-9 text-[11px] text-[#6b7280]">
          <template v-if="lock.strictMode">
            强制休息期间所有键盘按键均已失效，请离开屏幕放松眼睛与肩颈，倒计时结束后自动恢复。
          </template>
          <template v-else>
            放松肩颈 · 远眺 6 米外 · 深呼吸三次
          </template>
        </p>
      </div>
    </div>
  </Teleport>
</template>

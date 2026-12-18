<script setup lang="ts">
/**
 * 健康管理 → 提醒设置视图。
 *
 * 集中承载四大核心必加项与高级行为：
 *   1. 强制休息模式（隐藏并禁止紧急解锁 + Windows WH_KEYBOARD_LL 全局键盘屏蔽）
 *   2. 锁屏媒体处理（不暂停 / 仅暂停识别到的视频 / 暂停全部媒体）
 *   3. 最大推迟次数（0–10 次，后端强校验）与临近任务合并
 *   4. 提示音（默认提供 3 款内置音色 + 音量 + 试听 + 自定义本地音频与回退）
 */
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import {
  ArrowLeft,
  Bell,
  Check,
  Lock,
  Monitor,
  Picture,
  VideoPlay,
  WarningFilled,
} from '@element-plus/icons-vue'

import { openWorkbenchView } from '@/api/workbench'
import { useI18n } from '@/i18n'
import { useHealthStore } from '@/stores/health'
import type {
  HealthDynamicStrategy,
  HealthMediaMode,
  HealthSettings,
  HealthSoundPresetId,
} from '@/types/health'
import {
  HEALTH_DEFAULT_DYNAMIC_STRATEGY,
  HEALTH_DEFAULT_MEDIA_MODE,
  HEALTH_DYNAMIC_STRATEGIES,
  HEALTH_MEDIA_MODES,
  HEALTH_SOUND_PRESETS,
  formatDynamicDuration,
} from '@/utils/health-rules'

const healthStore = useHealthStore()
const { t } = useI18n()

const savedNotice = ref('')
let saveNoticeTimer: number | null = null
let syncingFromStore = false

const form = reactive<HealthSettings>({
  strictMode: false,
  allowStrictSnooze: false,
  autoUnlock: true,
  lockMediaMode: HEALTH_DEFAULT_MEDIA_MODE,
  maxSnoozeCount: 2,
  enableMerge: true,
  mergeThresholdSec: 60,
  enableDynamicSpacing: true,
  dynamicSpacingStrategy: HEALTH_DEFAULT_DYNAMIC_STRATEGY,
  resetOnIdle: true,
  idleThresholdSec: 300,
  soundEnabled: true,
  soundPreset: 'chime',
  soundVolume: 80,
  customSoundPath: '',
  lockBgImagePath: '',
  preNotifyToast: true,
})

const idleMinutes = computed({
  get: () => Math.max(1, Math.round(form.idleThresholdSec / 60)),
  set: (v: number) => {
    const clamped = Math.max(1, Math.min(60, Math.round(Number(v) || 5)))
    form.idleThresholdSec = clamped * 60
    void persistSettings()
  },
})

const capabilities = computed(() => healthStore.snapshot?.capabilities ?? null)
const dynamicSchedule = computed(() => healthStore.dynamicSchedule)
const snoozeQuickOptions = [0, 1, 2, 3, 5]

function applyFromStore(s: HealthSettings | null): void {
  if (!s) return
  syncingFromStore = true
  Object.assign(form, s)
  syncingFromStore = false
}

watch(
  () => healthStore.settings,
  (s) => {
    if (s) applyFromStore(s)
  },
  { immediate: true },
)

async function persistSettings(): Promise<void> {
  if (syncingFromStore) return
  const ok = await healthStore.saveSettings({ ...form })
  if (ok) {
    savedNotice.value = t('health.settings.saved')
    if (saveNoticeTimer !== null) window.clearTimeout(saveNoticeTimer)
    saveNoticeTimer = window.setTimeout(() => {
      savedNotice.value = ''
      saveNoticeTimer = null
    }, 2000)
  }
}

function selectMediaMode(mode: HealthMediaMode): void {
  form.lockMediaMode = mode
  void persistSettings()
}

function selectDynamicStrategy(strategy: HealthDynamicStrategy): void {
  form.dynamicSpacingStrategy = strategy
  void persistSettings()
}

function selectSoundPreset(presetId: HealthSoundPresetId): void {
  form.soundPreset = presetId
  void persistSettings()
}

async function onPreviewPreset(presetId: HealthSoundPresetId): Promise<void> {
  await healthStore.previewSound(presetId, '', form.soundVolume)
}

async function onPreviewCustomSound(): Promise<void> {
  if (!form.customSoundPath) return
  await healthStore.previewSound(form.soundPreset, form.customSoundPath, form.soundVolume)
}

async function onPickSoundFile(): Promise<void> {
  const picked = await healthStore.pickSoundFile()
  if (!picked) return
  form.customSoundPath = picked
  await persistSettings()
  ElMessage.success(t('health.msg.customSoundSet'))
}

async function onClearCustomSound(): Promise<void> {
  form.customSoundPath = ''
  await persistSettings()
  ElMessage.success(t('health.msg.builtinSoundRestored'))
}

async function onPickBgImage(): Promise<void> {
  const picked = await healthStore.pickBgImage()
  if (!picked) return
  form.lockBgImagePath = picked
  await persistSettings()
  ElMessage.success(t('health.msg.bgImageSet'))
}

async function onClearBgImage(): Promise<void> {
  form.lockBgImagePath = ''
  await persistSettings()
}

function baseName(p: string): string {
  if (!p) return ''
  const parts = p.split(/[\\/]/)
  return parts[parts.length - 1] || p
}

onMounted(() => {
  void healthStore.ensureStarted()
})
</script>

<template>
  <div class="h-full overflow-y-auto px-5 py-5 lg:px-7">
    <div class="mx-auto max-w-[980px] space-y-5">
      <!-- 顶部栏 -->
      <header class="flex flex-wrap items-start justify-between gap-3">
        <div>
          <div class="flex items-center gap-2">
            <span class="wb-eyebrow">{{ t('health.settings.eyebrow') }}</span>
            <span
              v-if="savedNotice"
              class="inline-flex items-center gap-1 rounded-full bg-emerald-500/12 px-2 py-0.5 text-[11px] font-medium text-emerald-400"
            >
              <el-icon :size="11"><Check /></el-icon>
              {{ savedNotice }}
            </span>
          </div>
          <h1 class="mt-1 font-display text-xl font-semibold tracking-tight text-c-strong">
            {{ t('health.settings.title') }}
          </h1>
          <p class="mt-0.5 text-xs text-c-muted">
            {{ t('health.settings.desc') }}
          </p>
        </div>

        <div class="flex items-center gap-2">
          <el-button size="small" @click="openWorkbenchView('health-overview')">
            <el-icon class="mr-1"><ArrowLeft /></el-icon>
            {{ t('health.action.backOverview') }}
          </el-button>
          <el-button size="small" type="primary" @click="healthStore.triggerNow('', true, 10)">
            <el-icon class="mr-1"><Lock /></el-icon>
            {{ t('health.action.testLock', { sec: 10 }) }}
          </el-button>
        </div>
      </header>

      <!-- 1. 强制休息模式与锁屏策略 -->
      <section class="wb-card space-y-4 p-5">
        <div class="flex items-center justify-between gap-2 border-b border-c-divider pb-3">
          <div>
            <h2 class="wb-section-title flex items-center gap-1.5">
              <el-icon :size="15" class="text-brand-400"><Lock /></el-icon>
              {{ t('health.settings.strict.title') }}
            </h2>
            <p class="mt-0.5 text-xs text-c-muted">
              {{ t('health.settings.strict.desc') }}
            </p>
          </div>
        </div>

        <div class="flex items-start justify-between gap-4">
          <div class="space-y-1">
            <div class="flex items-center gap-2">
              <span class="text-sm font-semibold text-c-strong">{{ t('health.settings.strict.label') }}</span>
              <span
                v-if="form.strictMode"
                class="rounded bg-rose-500/15 px-1.5 py-0.5 text-[10.5px] font-semibold text-rose-400"
              >
                {{ t('health.settings.strict.badge') }}
              </span>
            </div>
            <p class="text-xs leading-relaxed text-c-muted">
              {{ t('health.settings.strict.longDesc', { hook: 'WH_KEYBOARD_LL', keys: t('health.settings.strict.keys') }) }}
            </p>
          </div>
          <el-switch v-model="form.strictMode" @change="persistSettings" />
        </div>

        <div
          v-if="form.strictMode"
          class="flex items-start gap-2.5 rounded-lg border border-rose-500/30 bg-rose-500/8 px-3.5 py-2.5 text-xs text-rose-300"
        >
          <el-icon :size="15" class="mt-0.5 shrink-0"><WarningFilled /></el-icon>
          <div>
            {{ t('health.settings.strict.warn') }}
          </div>
        </div>

        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <div class="flex items-center justify-between rounded-lg border border-c-border-soft bg-c-surface px-3.5 py-3">
            <div class="pr-3">
              <div class="text-xs font-medium text-c-strong">{{ t('health.settings.strict.allowSnooze') }}</div>
              <div class="mt-0.5 text-[11px] text-c-muted">
                {{ t('health.settings.strict.allowSnoozeHint') }}
              </div>
            </div>
            <el-switch
              v-model="form.allowStrictSnooze"
              :disabled="!form.strictMode"
              @change="persistSettings"
            />
          </div>

          <div class="flex items-center justify-between rounded-lg border border-c-border-soft bg-c-surface px-3.5 py-3">
            <div class="pr-3">
              <div class="text-xs font-medium text-c-strong">{{ t('health.settings.strict.autoUnlock') }}</div>
              <div class="mt-0.5 text-[11px] text-c-muted">
                {{ t('health.settings.strict.autoUnlockHint') }}
              </div>
            </div>
            <el-switch v-model="form.autoUnlock" @change="persistSettings" />
          </div>
        </div>

        <!-- 自定义锁屏背景 -->
        <div class="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-c-border-soft bg-c-surface px-3.5 py-3">
          <div class="min-w-0">
            <div class="flex items-center gap-1.5 text-xs font-medium text-c-strong">
              <el-icon :size="13" class="text-c-muted"><Picture /></el-icon>
              {{ t('health.settings.strict.bgImage') }}
            </div>
            <div class="mt-0.5 truncate text-[11px] text-c-muted">
              {{
                form.lockBgImagePath
                  ? t('health.settings.strict.bgSelected', { name: baseName(form.lockBgImagePath) })
                  : t('health.settings.strict.bgNone')
              }}
            </div>
          </div>
          <div class="flex items-center gap-2">
            <el-button size="small" @click="onPickBgImage">
              {{ form.lockBgImagePath ? t('health.settings.strict.bgChange') : t('health.settings.strict.bgPick') }}
            </el-button>
            <el-button v-if="form.lockBgImagePath" size="small" plain @click="onClearBgImage">
              {{ t('health.settings.strict.bgClear') }}
            </el-button>
          </div>
        </div>
      </section>

      <!-- 2. 锁屏媒体处理 -->
      <section class="wb-card space-y-4 p-5">
        <div class="border-b border-c-divider pb-3">
          <h2 class="wb-section-title">{{ t('health.settings.media.title') }}</h2>
          <p class="mt-0.5 text-xs text-c-muted">
            {{ t('health.settings.media.desc') }}
          </p>
        </div>

        <div class="grid grid-cols-1 gap-3 md:grid-cols-3">
          <button
            v-for="item in HEALTH_MEDIA_MODES"
            :key="item.value"
            type="button"
            class="flex flex-col justify-between rounded-xl border p-3.5 text-left transition"
            :class="
              form.lockMediaMode === item.value
                ? 'border-brand-500 bg-brand-500/8 shadow-sm'
                : 'border-c-border bg-c-surface hover:border-c-border-strong'
            "
            @click="selectMediaMode(item.value)"
          >
            <div class="flex items-center justify-between gap-2">
              <div class="flex items-center gap-1.5">
                <span class="text-xs font-semibold text-c-strong">{{ t(item.labelKey) }}</span>
                <span
                  v-if="item.value === HEALTH_DEFAULT_MEDIA_MODE"
                  class="rounded bg-brand-500/12 px-1.5 py-0.5 text-[10px] font-medium text-brand-400"
                >
                  {{ t('health.settings.default') }}
                </span>
              </div>
              <span
                class="grid h-4 w-4 place-items-center rounded-full border text-[10px]"
                :class="
                  form.lockMediaMode === item.value
                    ? 'border-brand-500 bg-brand-500 text-white'
                    : 'border-c-border-strong'
                "
              >
                <el-icon v-if="form.lockMediaMode === item.value" :size="10"><Check /></el-icon>
              </span>
            </div>
            <p class="mt-2 text-[11.5px] leading-relaxed text-c-muted">
              {{ t(item.descriptionKey) }}
            </p>
          </button>
        </div>
      </section>

      <!-- 3. 最大推迟次数、任务合并与动态错峰排程 -->
      <section class="wb-card space-y-4 p-5">
        <div class="border-b border-c-divider pb-3">
          <h2 class="wb-section-title">{{ t('health.settings.snooze.title') }}</h2>
          <p class="mt-0.5 text-xs text-c-muted">
            {{ t('health.settings.snooze.desc') }}
          </p>
        </div>

        <div class="flex flex-wrap items-center justify-between gap-4">
          <div class="space-y-0.5">
            <div class="text-xs font-semibold text-c-strong">{{ t('health.settings.snooze.maxTitle') }}</div>
            <div class="text-[11.5px] text-c-muted">
              {{ t('health.settings.snooze.maxDesc') }}
            </div>
          </div>
          <div class="flex flex-wrap items-center gap-2">
            <div class="flex items-center gap-1">
              <button
                v-for="n in snoozeQuickOptions"
                :key="n"
                type="button"
                class="rounded-md border px-2 py-1 font-mono text-[11px] tabular-nums transition"
                :class="
                  form.maxSnoozeCount === n
                    ? 'border-brand-500 bg-brand-500/12 font-semibold text-brand-400'
                    : 'border-c-border bg-c-surface text-c-muted hover:text-c-strong'
                "
                @click="form.maxSnoozeCount = n; persistSettings()"
              >
                {{ n === 0 ? t('health.settings.snooze.forbidden') : t('health.settings.snooze.times', { count: n }) }}
              </button>
            </div>
            <el-input-number
              v-model="form.maxSnoozeCount"
              size="small"
              :min="0"
              :max="10"
              @change="persistSettings"
            />
          </div>
        </div>

        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <div class="space-y-3 rounded-lg border border-c-border-soft bg-c-surface px-3.5 py-3">
            <div class="flex items-center justify-between">
              <div>
                <div class="text-xs font-medium text-c-strong">{{ t('health.settings.snooze.merge') }}</div>
                <div class="mt-0.5 text-[11px] text-c-muted">{{ t('health.settings.snooze.mergeHint') }}</div>
              </div>
              <el-switch v-model="form.enableMerge" @change="persistSettings" />
            </div>
            <div v-if="form.enableMerge" class="flex items-center justify-between border-t border-c-divider pt-2.5">
              <span class="text-[11.5px] text-c-secondary">{{ t('health.settings.snooze.mergeThreshold') }}</span>
              <el-input-number
                v-model="form.mergeThresholdSec"
                size="small"
                :min="10"
                :max="600"
                :step="10"
                @change="persistSettings"
              />
            </div>
          </div>

          <div class="flex items-center justify-between rounded-lg border border-c-border-soft bg-c-surface px-3.5 py-3">
            <div class="pr-3">
              <div class="text-xs font-medium text-c-strong">{{ t('health.settings.snooze.preNotify') }}</div>
              <div class="mt-0.5 text-[11px] text-c-muted">
                {{ t('health.settings.snooze.preNotifyHint') }}
              </div>
            </div>
            <el-switch v-model="form.preNotifyToast" @change="persistSettings" />
          </div>
        </div>

        <!-- 多闹钟动态错峰（动态闹钟） -->
        <div class="space-y-3 rounded-xl border border-c-border-soft bg-c-surface p-3.5">
          <div class="flex items-start justify-between gap-4">
            <div class="space-y-0.5">
              <div class="flex flex-wrap items-center gap-2">
                <span class="text-xs font-semibold text-c-strong">{{ t('health.settings.dynamic.label') }}</span>
                <span
                  v-if="form.enableDynamicSpacing && dynamicSchedule?.active"
                  class="rounded bg-sky-300/12 px-1.5 py-0.5 text-[10px] font-semibold text-sky-300"
                >
                  {{ t('health.settings.dynamic.linked', { count: dynamicSchedule.activeTaskCount }) }}
                </span>
              </div>
              <p class="text-[11px] leading-relaxed text-c-muted">
                {{ t('health.settings.dynamic.desc') }}
              </p>
            </div>
            <el-switch v-model="form.enableDynamicSpacing" @change="persistSettings" />
          </div>

          <template v-if="form.enableDynamicSpacing">
            <div class="grid grid-cols-1 gap-2.5 border-t border-c-divider pt-3 md:grid-cols-3">
              <button
                v-for="item in HEALTH_DYNAMIC_STRATEGIES"
                :key="item.value"
                type="button"
                class="flex flex-col justify-between rounded-lg border p-3 text-left transition"
                :class="
                  form.dynamicSpacingStrategy === item.value
                    ? 'border-sky-300 bg-sky-300/10 shadow-sm'
                    : 'border-c-border bg-c-surface-2 hover:border-c-border-strong'
                "
                @click="selectDynamicStrategy(item.value)"
              >
                <div class="flex items-center justify-between gap-2">
                  <div class="flex items-center gap-1.5">
                    <span class="text-xs font-semibold text-c-strong">{{ t(item.labelKey) }}</span>
                    <span
                      v-if="item.value === HEALTH_DEFAULT_DYNAMIC_STRATEGY"
                      class="rounded bg-sky-300/12 px-1.5 py-0.5 text-[10px] font-medium text-sky-300"
                    >
                      {{ t('health.settings.recommended') }}
                    </span>
                  </div>
                  <span
                    class="grid h-4 w-4 place-items-center rounded-full border text-[10px]"
                    :class="
                      form.dynamicSpacingStrategy === item.value
                        ? 'border-sky-300 bg-sky-300 text-white'
                        : 'border-c-border-strong'
                    "
                  >
                    <el-icon v-if="form.dynamicSpacingStrategy === item.value" :size="10"><Check /></el-icon>
                  </span>
                </div>
                <p class="mt-1.5 text-[11px] leading-relaxed text-c-muted">{{ t(item.descriptionKey) }}</p>
              </button>
            </div>

            <div class="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-sky-300/25 bg-sky-300/8 px-3 py-2 text-[11px] text-sky-300">
              <template v-if="dynamicSchedule?.active">
                <span>
                  {{
                    t('health.settings.dynamic.activeState', {
                      count: dynamicSchedule.activeTaskCount,
                      min: Math.max(1, Math.round(dynamicSchedule.minIntervalSec / 60)),
                      gap: formatDynamicDuration(dynamicSchedule.safeGapSec, t),
                    })
                  }}
                </span>
                <span v-if="dynamicSchedule.adjustCountSession > 0" class="font-mono tabular-nums">
                  {{ t('health.settings.dynamic.avoidCount', { count: dynamicSchedule.adjustCountSession }) }}
                </span>
              </template>
              <span v-else>
                {{ t('health.settings.dynamic.standby', { count: dynamicSchedule?.activeTaskCount ?? 0 }) }}
              </span>
            </div>
          </template>
        </div>
      </section>

      <!-- 4. 提示音（默认提供 3 个内置预设 + 自定义音频） -->
      <section class="wb-card space-y-4 p-5">
        <div class="flex flex-wrap items-center justify-between gap-2 border-b border-c-divider pb-3">
          <div>
            <h2 class="wb-section-title flex items-center gap-1.5">
              <el-icon :size="15" class="text-brand-400"><Bell /></el-icon>
              {{ t('health.settings.sound.title') }}
            </h2>
            <p class="mt-0.5 text-xs text-c-muted">
              {{ t('health.settings.sound.desc') }}
            </p>
          </div>
          <el-switch v-model="form.soundEnabled" @change="persistSettings" />
        </div>

        <div class="flex flex-wrap items-center gap-4">
          <span class="text-xs font-medium text-c-secondary">{{ t('health.settings.sound.volume') }}</span>
          <div class="min-w-[180px] flex-1 max-w-[320px]">
            <el-slider
              v-model="form.soundVolume"
              :min="0"
              :max="100"
              :disabled="!form.soundEnabled"
              @change="persistSettings"
            />
          </div>
          <span class="w-10 text-right font-mono text-xs tabular-nums text-c-strong">{{ form.soundVolume }}%</span>
        </div>

        <!-- 3 个默认提示音卡片 -->
        <div class="grid grid-cols-1 gap-3 md:grid-cols-3">
          <div
            v-for="preset in HEALTH_SOUND_PRESETS"
            :key="preset.id"
            role="button"
            tabindex="0"
            class="flex cursor-pointer flex-col justify-between rounded-xl border p-3.5 transition"
            :class="
              form.soundPreset === preset.id && !form.customSoundPath
                ? 'border-brand-500 bg-brand-500/8'
                : 'border-c-border bg-c-surface hover:border-c-border-strong'
            "
            @click="selectSoundPreset(preset.id)"
            @keydown.enter.prevent="selectSoundPreset(preset.id)"
          >
            <div>
              <div class="flex items-center justify-between gap-2">
                <span class="text-xs font-semibold text-c-strong">{{ preset.nameKey ? t(preset.nameKey) : preset.name }}</span>
                <span
                  v-if="form.soundPreset === preset.id"
                  class="rounded bg-brand-500/15 px-1.5 py-0.5 text-[10px] font-semibold text-brand-400"
                >
                  {{ form.customSoundPath ? t('health.settings.sound.fallback') : t('health.settings.sound.current') }}
                </span>
              </div>
              <p class="mt-1.5 text-[11.5px] leading-relaxed text-c-muted">
                {{ preset.descriptionKey ? t(preset.descriptionKey) : preset.description }}
              </p>
            </div>
            <div class="mt-3 flex justify-end">
              <el-button
                size="small"
                plain
                :disabled="!form.soundEnabled"
                @click.stop="onPreviewPreset(preset.id)"
              >
                <el-icon class="mr-1"><VideoPlay /></el-icon>
                {{ t('health.settings.sound.preview') }}
              </el-button>
            </div>
          </div>
        </div>

        <!-- 自定义本地提示音 -->
        <div class="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-c-border-soft bg-c-surface px-3.5 py-3">
          <div class="min-w-0">
            <div class="text-xs font-medium text-c-strong">{{ t('health.settings.sound.customTitle') }}</div>
            <div class="mt-0.5 truncate text-[11px] text-c-muted">
              {{
                form.customSoundPath
                  ? t('health.settings.sound.customCurrent', { name: baseName(form.customSoundPath) })
                  : t('health.settings.sound.customEmpty')
              }}
            </div>
          </div>
          <div class="flex items-center gap-2">
            <el-button size="small" @click="onPickSoundFile">
              {{ form.customSoundPath ? t('health.settings.sound.change') : t('health.settings.sound.pick') }}
            </el-button>
            <el-button
              v-if="form.customSoundPath"
              size="small"
              plain
              @click="onPreviewCustomSound"
            >
              {{ t('health.settings.sound.preview') }}
            </el-button>
            <el-button
              v-if="form.customSoundPath"
              size="small"
              plain
              @click="onClearCustomSound"
            >
              {{ t('health.settings.sound.useBuiltin') }}
            </el-button>
          </div>
        </div>
      </section>

      <!-- 5. 智能空闲检测 & 系统能力 -->
      <section class="wb-card space-y-4 p-5">
        <div class="border-b border-c-divider pb-3">
          <h2 class="wb-section-title flex items-center gap-1.5">
            <el-icon :size="15" class="text-brand-400"><Monitor /></el-icon>
            {{ t('health.settings.idle.title') }}
          </h2>
        </div>

        <div class="flex flex-wrap items-center justify-between gap-4">
          <div class="space-y-0.5">
            <div class="text-xs font-semibold text-c-strong">{{ t('health.settings.idle.autoReset') }}</div>
            <div class="text-[11.5px] text-c-muted">
              {{ t('health.settings.idle.autoResetHint') }}
            </div>
          </div>
          <el-switch v-model="form.resetOnIdle" @change="persistSettings" />
        </div>

        <div
          v-if="form.resetOnIdle"
          class="flex items-center justify-between rounded-lg border border-c-border-soft bg-c-surface px-3.5 py-2.5"
        >
          <span class="text-xs text-c-secondary">{{ t('health.settings.idle.threshold') }}</span>
          <el-input-number v-model="idleMinutes" size="small" :min="1" :max="60" />
        </div>

        <div v-if="capabilities" class="flex flex-wrap gap-2 pt-1 text-[11px]">
          <span
            class="rounded-md border border-c-border-soft bg-c-surface px-2.5 py-1"
            :class="capabilities.keyboardHookSupported ? 'text-emerald-400' : 'text-c-muted'"
          >
            {{
              t('health.settings.capability.keyboard', {
                state: t(capabilities.keyboardHookSupported ? 'health.capability.ready' : 'health.capability.unavailable'),
              })
            }}
          </span>
          <span
            class="rounded-md border border-c-border-soft bg-c-surface px-2.5 py-1"
            :class="capabilities.multiMonitorSupported ? 'text-emerald-400' : 'text-c-muted'"
          >
            {{
              t('health.settings.capability.multiMonitor', {
                state: t(capabilities.multiMonitorSupported ? 'health.capability.ready' : 'health.capability.unavailable'),
              })
            }}
          </span>
          <span
            class="rounded-md border border-c-border-soft bg-c-surface px-2.5 py-1"
            :class="capabilities.mediaControlSupported ? 'text-emerald-400' : 'text-c-muted'"
          >
            {{
              t('health.settings.capability.media', {
                state: t(capabilities.mediaControlSupported ? 'health.capability.ready' : 'health.capability.unavailable'),
              })
            }}
          </span>
          <span
            class="rounded-md border border-c-border-soft bg-c-surface px-2.5 py-1"
            :class="capabilities.sessionLockSupported ? 'text-emerald-400' : 'text-c-muted'"
          >
            {{
              t('health.settings.capability.sessionLock', {
                state: t(capabilities.sessionLockSupported ? 'health.capability.ready' : 'health.capability.unavailable'),
              })
            }}
          </span>
        </div>
      </section>
    </div>
  </div>
</template>

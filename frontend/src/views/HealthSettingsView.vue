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
    savedNotice.value = '已同步保存'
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
  ElMessage.success('已设置自定义提示音')
}

async function onClearCustomSound(): Promise<void> {
  form.customSoundPath = ''
  await persistSettings()
  ElMessage.success('已恢复使用内置默认提示音')
}

async function onPickBgImage(): Promise<void> {
  const picked = await healthStore.pickBgImage()
  if (!picked) return
  form.lockBgImagePath = picked
  await persistSettings()
  ElMessage.success('已设置自定义锁屏背景图')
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
            <span class="wb-eyebrow">HEALTH SETTINGS · 守护策略</span>
            <span
              v-if="savedNotice"
              class="inline-flex items-center gap-1 rounded-full bg-emerald-500/12 px-2 py-0.5 text-[11px] font-medium text-emerald-400"
            >
              <el-icon :size="11"><Check /></el-icon>
              {{ savedNotice }}
            </span>
          </div>
          <h1 class="mt-1 font-display text-xl font-semibold tracking-tight text-c-strong">
            提醒设置
          </h1>
          <p class="mt-0.5 text-xs text-c-muted">
            配置强制休息锁屏、锁屏媒体处理、最大推迟次数、提示音与空闲监测，改动实时生效并落盘工作台库。
          </p>
        </div>

        <div class="flex items-center gap-2">
          <el-button size="small" @click="openWorkbenchView('health-overview')">
            <el-icon class="mr-1"><ArrowLeft /></el-icon>
            返回健康提醒
          </el-button>
          <el-button size="small" type="primary" @click="healthStore.triggerNow('', true, 10)">
            <el-icon class="mr-1"><Lock /></el-icon>
            测试当前锁屏 (10s)
          </el-button>
        </div>
      </header>

      <!-- 1. 强制休息模式与锁屏策略 -->
      <section class="wb-card space-y-4 p-5">
        <div class="flex items-center justify-between gap-2 border-b border-c-divider pb-3">
          <div>
            <h2 class="wb-section-title flex items-center gap-1.5">
              <el-icon :size="15" class="text-brand-400"><Lock /></el-icon>
              强制休息模式与全屏锁屏
            </h2>
            <p class="mt-0.5 text-xs text-c-muted">
              确保休息倒计时期间不受工作打断，多显示器同步覆盖并保持置顶。
            </p>
          </div>
        </div>

        <div class="flex items-start justify-between gap-4">
          <div class="space-y-1">
            <div class="flex items-center gap-2">
              <span class="text-sm font-semibold text-c-strong">强制休息模式</span>
              <span
                v-if="form.strictMode"
                class="rounded bg-rose-500/15 px-1.5 py-0.5 text-[10.5px] font-semibold text-rose-400"
              >
                全键盘锁定已启用
              </span>
            </div>
            <p class="text-xs leading-relaxed text-c-muted">
              开启后将隐藏并禁用后端「长按 3 秒紧急解锁」，同时在 Windows 上启用底层低级键盘钩子（<code class="wb-kbd">WH_KEYBOARD_LL</code>），
              全面锁屏期间按任何键（含 <code class="wb-kbd">Alt+Tab</code>、<code class="wb-kbd">Win</code>、<code class="wb-kbd">Alt+F4</code>、<code class="wb-kbd">Ctrl+Shift+Esc</code>、<code class="wb-kbd">Esc</code> 及全部字符键）均完全失效，直至休息倒计时结束自动释放。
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
            强制休息模式下键盘输入将被底层全局拦截；请确认各任务的锁屏时长合理（建议 20–180 秒），
            并建议同时保持「倒计时结束自动解锁」开启，倒计时归零后会自动解除键盘锁定。
          </div>
        </div>

        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <div class="flex items-center justify-between rounded-lg border border-c-border-soft bg-c-surface px-3.5 py-3">
            <div class="pr-3">
              <div class="text-xs font-medium text-c-strong">强制休息时允许推迟</div>
              <div class="mt-0.5 text-[11px] text-c-muted">
                关闭时强制休息页隐藏推迟按钮；开启后仍受最大推迟次数约束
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
              <div class="text-xs font-medium text-c-strong">倒计时结束自动解锁</div>
              <div class="mt-0.5 text-[11px] text-c-muted">
                开启后倒计时归零自动退出锁屏；关闭后需点击「已完成休息」确认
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
              自定义锁屏背景图
            </div>
            <div class="mt-0.5 truncate text-[11px] text-c-muted">
              {{ form.lockBgImagePath ? `已选择：${baseName(form.lockBgImagePath)}` : '未设置（默认使用精密暗色护眼背景）' }}
            </div>
          </div>
          <div class="flex items-center gap-2">
            <el-button size="small" @click="onPickBgImage">
              {{ form.lockBgImagePath ? '更换图片' : '选择图片' }}
            </el-button>
            <el-button v-if="form.lockBgImagePath" size="small" plain @click="onClearBgImage">
              清除
            </el-button>
          </div>
        </div>
      </section>

      <!-- 2. 锁屏媒体处理 -->
      <section class="wb-card space-y-4 p-5">
        <div class="border-b border-c-divider pb-3">
          <h2 class="wb-section-title">锁屏媒体处理</h2>
          <p class="mt-0.5 text-xs text-c-muted">
            进入休息锁屏前对正在播放的视频、浏览器媒体会话及工作台内置音乐的处理策略（限时 800ms，不拖延锁屏）。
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
                <span class="text-xs font-semibold text-c-strong">{{ item.label }}</span>
                <span
                  v-if="item.value === HEALTH_DEFAULT_MEDIA_MODE"
                  class="rounded bg-brand-500/12 px-1.5 py-0.5 text-[10px] font-medium text-brand-400"
                >
                  默认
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
              {{ item.description }}
            </p>
          </button>
        </div>
      </section>

      <!-- 3. 最大推迟次数、任务合并与动态错峰排程 -->
      <section class="wb-card space-y-4 p-5">
        <div class="border-b border-c-divider pb-3">
          <h2 class="wb-section-title">最大推迟次数、智能合并与动态错峰</h2>
          <p class="mt-0.5 text-xs text-c-muted">
            限制反复拖延休息；通过临近合并与多闹钟动态错峰算法，杜绝刚休息完没几分钟又连续触发下一个提醒的尴尬。
          </p>
        </div>

        <div class="flex flex-wrap items-center justify-between gap-4">
          <div class="space-y-0.5">
            <div class="text-xs font-semibold text-c-strong">最大推迟次数</div>
            <div class="text-[11.5px] text-c-muted">
              单个任务本轮触发后最多可连续推迟的次数（设为 0 则完全禁止推迟；完成休息后清零）。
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
                {{ n === 0 ? '禁止(0)' : `${n}次` }}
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
                <div class="text-xs font-medium text-c-strong">合并临近任务</div>
                <div class="mt-0.5 text-[11px] text-c-muted">将剩余时间小于阈值的任务合并为一次休息</div>
              </div>
              <el-switch v-model="form.enableMerge" @change="persistSettings" />
            </div>
            <div v-if="form.enableMerge" class="flex items-center justify-between border-t border-c-divider pt-2.5">
              <span class="text-[11.5px] text-c-secondary">合并阈值（秒）</span>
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
              <div class="text-xs font-medium text-c-strong">提前预告桌面通知</div>
              <div class="mt-0.5 text-[11px] text-c-muted">
                锁屏前按任务预告秒数发送系统通知，方便提前保存代码与文档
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
                <span class="text-xs font-semibold text-c-strong">多闹钟动态错峰（动态闹钟）</span>
                <span
                  v-if="form.enableDynamicSpacing && dynamicSchedule?.active"
                  class="rounded bg-sky-300/12 px-1.5 py-0.5 text-[10px] font-semibold text-sky-300"
                >
                  {{ dynamicSchedule.activeTaskCount }} 项联动中
                </span>
              </div>
              <p class="text-[11px] leading-relaxed text-c-muted">
                同时开启 2 项及以上提醒时，监听任意一项完成休息，综合活跃周期、本次休息时长与后续时间轴空隙，为即将临近的其他闹钟自动追加合理时间，并受单轮防饥饿上限约束。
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
                    <span class="text-xs font-semibold text-c-strong">{{ item.label }}</span>
                    <span
                      v-if="item.value === HEALTH_DEFAULT_DYNAMIC_STRATEGY"
                      class="rounded bg-sky-300/12 px-1.5 py-0.5 text-[10px] font-medium text-sky-300"
                    >
                      推荐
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
                <p class="mt-1.5 text-[11px] leading-relaxed text-c-muted">{{ item.description }}</p>
              </button>
            </div>

            <div class="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-sky-300/25 bg-sky-300/8 px-3 py-2 text-[11px] text-sky-300">
              <template v-if="dynamicSchedule?.active">
                <span>
                  当前实时演算：{{ dynamicSchedule.activeTaskCount }} 项活跃闹钟联动 · 最短周期
                  {{ Math.max(1, Math.round(dynamicSchedule.minIntervalSec / 60)) }} 分钟 →
                  休息后动态安全专注间距约 <strong>{{ formatDynamicDuration(dynamicSchedule.safeGapSec) }}</strong>
                </span>
                <span v-if="dynamicSchedule.adjustCountSession > 0" class="font-mono tabular-nums">
                  本次运行已自动避让 {{ dynamicSchedule.adjustCountSession }} 次
                </span>
              </template>
              <span v-else>
                当前仅开启 {{ dynamicSchedule?.activeTaskCount ?? 0 }} 项活跃提醒；开启 2 项及以上提醒后自动激活多闹钟动态联动。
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
              提示音（内置 3 款默认音色）
            </h2>
            <p class="mt-0.5 text-xs text-c-muted">
              由 Go 原生离线合成并经系统音频通道播放，最小化到托盘也能清晰听见；亦可挂载本地自定义音频。
            </p>
          </div>
          <el-switch v-model="form.soundEnabled" @change="persistSettings" />
        </div>

        <div class="flex flex-wrap items-center gap-4">
          <span class="text-xs font-medium text-c-secondary">提醒音量</span>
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
                <span class="text-xs font-semibold text-c-strong">{{ preset.name }}</span>
                <span
                  v-if="form.soundPreset === preset.id"
                  class="rounded bg-brand-500/15 px-1.5 py-0.5 text-[10px] font-semibold text-brand-400"
                >
                  {{ form.customSoundPath ? '兜底音色' : '当前选用' }}
                </span>
              </div>
              <p class="mt-1.5 text-[11.5px] leading-relaxed text-c-muted">{{ preset.description }}</p>
            </div>
            <div class="mt-3 flex justify-end">
              <el-button
                size="small"
                plain
                :disabled="!form.soundEnabled"
                @click.stop="onPreviewPreset(preset.id)"
              >
                <el-icon class="mr-1"><VideoPlay /></el-icon>
                试听
              </el-button>
            </div>
          </div>
        </div>

        <!-- 自定义本地提示音 -->
        <div class="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-c-border-soft bg-c-surface px-3.5 py-3">
          <div class="min-w-0">
            <div class="text-xs font-medium text-c-strong">自定义本地提示音（可选）</div>
            <div class="mt-0.5 truncate text-[11px] text-c-muted">
              {{
                form.customSoundPath
                  ? `当前文件：${baseName(form.customSoundPath)}（文件丢失或播放失败时自动回退所选内置音色）`
                  : '支持 .wav / .mp3 / .m4a / .ogg；留空则使用上方选中的内置音色'
              }}
            </div>
          </div>
          <div class="flex items-center gap-2">
            <el-button size="small" @click="onPickSoundFile">
              {{ form.customSoundPath ? '更换音频' : '选择本地音频' }}
            </el-button>
            <el-button
              v-if="form.customSoundPath"
              size="small"
              plain
              @click="onPreviewCustomSound"
            >
              试听
            </el-button>
            <el-button
              v-if="form.customSoundPath"
              size="small"
              plain
              @click="onClearCustomSound"
            >
              使用内置
            </el-button>
          </div>
        </div>
      </section>

      <!-- 5. 智能空闲检测 & 系统能力 -->
      <section class="wb-card space-y-4 p-5">
        <div class="border-b border-c-divider pb-3">
          <h2 class="wb-section-title flex items-center gap-1.5">
            <el-icon :size="15" class="text-brand-400"><Monitor /></el-icon>
            智能空闲检测与系统原生能力
          </h2>
        </div>

        <div class="flex flex-wrap items-center justify-between gap-4">
          <div class="space-y-0.5">
            <div class="text-xs font-semibold text-c-strong">空闲时自动重置并暂停任务</div>
            <div class="text-[11.5px] text-c-muted">
              无键鼠操作超过阈值或系统锁屏（Win+L）时冻结倒计时，并重置已勾选「空闲重置」的任务。
            </div>
          </div>
          <el-switch v-model="form.resetOnIdle" @change="persistSettings" />
        </div>

        <div
          v-if="form.resetOnIdle"
          class="flex items-center justify-between rounded-lg border border-c-border-soft bg-c-surface px-3.5 py-2.5"
        >
          <span class="text-xs text-c-secondary">空闲判定阈值（分钟）</span>
          <el-input-number v-model="idleMinutes" size="small" :min="1" :max="60" />
        </div>

        <div v-if="capabilities" class="flex flex-wrap gap-2 pt-1 text-[11px]">
          <span
            class="rounded-md border border-c-border-soft bg-c-surface px-2.5 py-1"
            :class="capabilities.keyboardHookSupported ? 'text-emerald-400' : 'text-c-muted'"
          >
            WH_KEYBOARD_LL 全局键锁：{{ capabilities.keyboardHookSupported ? '就绪' : '不可用' }}
          </span>
          <span
            class="rounded-md border border-c-border-soft bg-c-surface px-2.5 py-1"
            :class="capabilities.multiMonitorSupported ? 'text-emerald-400' : 'text-c-muted'"
          >
            多显示器全屏遮罩：{{ capabilities.multiMonitorSupported ? '就绪' : '不可用' }}
          </span>
          <span
            class="rounded-md border border-c-border-soft bg-c-surface px-2.5 py-1"
            :class="capabilities.mediaControlSupported ? 'text-emerald-400' : 'text-c-muted'"
          >
            系统媒体会话暂停：{{ capabilities.mediaControlSupported ? '就绪' : '不可用' }}
          </span>
          <span
            class="rounded-md border border-c-border-soft bg-c-surface px-2.5 py-1"
            :class="capabilities.sessionLockSupported ? 'text-emerald-400' : 'text-c-muted'"
          >
            系统锁屏冻结：{{ capabilities.sessionLockSupported ? '就绪' : '不可用' }}
          </span>
        </div>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
/**
 * 全局状态栏：位于 MainLayout 底部，切换任何页面都不销毁。
 *
 * 布局原则：
 *   - 栏内文字极致精简（如「● Go」「2 标签」「护眼 15:38」「35.9/64G」「↓20.8K ↑79.3K」），
 *     完整精度与多任务明细全部收进悬浮浮层 / 提示，既省宽度又不丢信息；
 *   - 使用 CSS Container Queries（@container statusbar）按可用宽度逐级收紧，
 *     左侧容器强制 min-w-0 + overflow-hidden，杜绝窄屏下左右文字重叠；
 *   - 资源数值来自 Go 侧 GetResourceOverview()（后台 2 秒采样缓存），设置页保存后最多 2 秒生效；
 *   - 进行中任务与健康提醒分别复用 todo-focus / health store，悬停可一览全部任务，点击直达对应页。
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import {
  AlarmClock,
  Headset,
  List,
  Minus,
  Reading,
  SwitchButton,
  Timer,
  WarningFilled,
} from '@element-plus/icons-vue'

import {
  fetchResourceOverview,
  isWailsRuntime,
  minimizeToTray,
  openExternal,
  quitApp,
  readPreviewConfirmOnQuit,
  setConfirmOnQuit,
} from '@/api/backend'
import { getManualUrl } from '@/utils/links'
import LanguageSwitcher from '@/components/layout/LanguageSwitcher.vue'
import { getDateLocale, useI18n } from '@/i18n'
import type { ResourceBarSettings, ResourceOverview } from '@/types/settings'
import type { DashboardResources } from '@/types/dashboard'
import { useAppStore } from '@/stores/app'
import { useHealthStore } from '@/stores/health'
import { useMusicPlayerStore } from '@/stores/musicPlayer'
import { useNavigationStore } from '@/stores/navigation'
import { useTabsStore } from '@/stores/tabs'
import { useTodoFocusStore } from '@/stores/todo-focus'
import { formatHealthCountdown, localizedTaskTitle } from '@/utils/health-rules'
import { playModeMeta } from '@/utils/musicPlayMode'
import {
  compactLocalizedHealthTitle,
  formatCompactGBPair,
  formatExactGBPair,
  formatPercentCompact,
  listActiveHealthItems,
  sortFocusSessionsForBar,
} from '@/utils/status-bar-format'
import { focusRemainText } from '@/utils/todo-focus'
import { formatCompactSpeed, formatSpeed, formatTrafficBytes } from '@/utils/traffic-format'
import MusicQueuePanel from '@/components/MusicQueuePanel.vue'

const POLL_MS = 2000
const GB = 1024 ** 3

const appStore = useAppStore()
const navStore = useNavigationStore()
const tabsStore = useTabsStore()
const focusStore = useTodoFocusStore()
const healthStore = useHealthStore()
const player = useMusicPlayerStore()
const { t, locale, translateViewTitle } = useI18n()

function openView(viewKey: string): void {
  const node = navStore.findByViewKey(viewKey)
  if (!node) return
  tabsStore.openFromNode(node, navStore.parentOf(node.id)?.label)
}

// ---------------------------------------------------------------------------
// 左侧：连接态、当前视图与标签计数
// ---------------------------------------------------------------------------
const activeTitle = computed(() =>
  tabsStore.activeTab
    ? translateViewTitle(tabsStore.activeTab.viewKey, tabsStore.activeTab.title)
    : t('statusBar.noActiveView'),
)
const runtimeShortLabel = computed(() => (appStore.previewMode ? t('statusBar.previewShort') : 'Go'))
const runtimeHint = computed(() =>
  appStore.previewMode ? t('statusBar.previewHint') : t('statusBar.connected'),
)
const tabsHint = computed(() =>
  t('statusBar.tabsHint', { title: activeTitle.value, count: tabsStore.tabs.length }),
)

// ---------------------------------------------------------------------------
// 左侧：进行中任务（状态栏只露最急 1 条 + 超出计数，悬停浮层展开全部）
// ---------------------------------------------------------------------------
const focusPopoverOpen = ref(false)
const focusCount = computed(() => focusStore.sessions.length)
/** 最该被看到的一条：已到点优先，其次最快到期 */
const focusNext = computed(() => focusStore.nextDueSession)
const focusExpired = computed(() => focusNext.value?.progress.expired ?? false)
const focusUrgent = computed(() => focusNext.value?.progress.urgent ?? false)
const sortedFocusSessions = computed(() =>
  focusPopoverOpen.value ? sortFocusSessionsForBar(focusStore.sessions) : [],
)

const focusTimeText = computed(() => {
  const s = focusNext.value
  if (!s) return ''
  return s.progress.expired ? t('statusBar.focusExpired') : focusRemainText(s.progress.remainSec)
})

const focusAriaLabel = computed(() => {
  if (!focusNext.value) return t('statusBar.focusTitle')
  return t('statusBar.focusAria', {
    count: focusCount.value,
    title: focusNext.value.task.title,
    time: focusTimeText.value,
  })
})

const focusIconClass = computed(() => {
  if (focusExpired.value) return 'text-rose-400'
  if (focusUrgent.value) return 'text-amber-400'
  return 'text-brand-400'
})

const focusTitleClass = computed(() => {
  if (focusExpired.value) return 'text-rose-300'
  return 'text-c-secondary'
})

const focusTimeClass = computed(() => {
  if (focusExpired.value) return 'text-rose-300'
  if (focusUrgent.value) return 'text-amber-400'
  return 'text-c-muted'
})

const focusBadgeClass = computed(() => {
  if (focusExpired.value) return 'bg-rose-500/15 text-rose-300'
  return 'bg-c-fill text-c-muted'
})

// ---------------------------------------------------------------------------
// 左侧：健康提醒（状态栏用当前语言的短标签，悬停浮层展开全部启用排程）
// ---------------------------------------------------------------------------
const healthPopoverOpen = ref(false)
const showHealthPill = computed(
  () => !!navStore.findByViewKey('health-overview') && !!healthStore.snapshot,
)
const healthNext = computed(() => healthStore.nextDue)
const healthPaused = computed(() => !!healthStore.snapshot?.paused)
const healthIdle = computed(() => !healthPaused.value && !!healthStore.snapshot?.isIdle)
const healthShowCountdown = computed(
  () => !!healthNext.value && !healthPaused.value && !healthIdle.value,
)
const healthShortLabel = computed(() => {
  if (healthPaused.value) return t('statusBar.healthPausedShort')
  if (healthIdle.value) return t('statusBar.healthIdleShort')
  if (!healthNext.value) return t('statusBar.healthShort')
  return compactLocalizedHealthTitle(healthNext.value.task, t)
})
const healthIconClass = computed(() => {
  if (healthPaused.value || healthIdle.value) return 'text-amber-400'
  if (!healthNext.value) return 'text-c-placeholder'
  return 'text-emerald-500'
})
const healthStatusTag = computed(() => {
  if (healthPaused.value) return { text: t('statusBar.healthPausedTag'), cls: 'text-amber-400' }
  if (healthIdle.value) return { text: t('statusBar.healthIdleShort'), cls: 'text-amber-400' }
  return { text: t('statusBar.healthActiveTag'), cls: 'text-emerald-500' }
})
const activeHealthItems = computed(() =>
  healthPopoverOpen.value
    ? listActiveHealthItems(healthStore.tasks, healthStore.runtimes)
    : [],
)
const healthAriaLabel = computed(() => {
  if (healthPaused.value) return t('statusBar.healthAriaPaused')
  if (healthIdle.value) return t('statusBar.healthAriaIdle')
  if (!healthNext.value) return t('statusBar.healthAriaNone')
  return t('statusBar.healthAriaNext', {
    title: localizedTaskTitle(healthNext.value.task, t),
    countdown: formatHealthCountdown(healthNext.value.runtime.remainingSec),
  })
})

// ---------------------------------------------------------------------------
// 右侧：音乐模式与资源概览（每 2 秒读 Go 侧缓存）
// ---------------------------------------------------------------------------
/** 状态栏播放模式按钮的图标与文案，与播放器条、播放页共用同一映射 */
const modeMeta = computed(() => playModeMeta(player.playMode))
/** 播放模式切换的悬停说明：当前模式 + 行为，点击循环到下一种 */
const modeHint = computed(() =>
  t('statusBar.playModeHint', { label: modeMeta.value.label, hint: modeMeta.value.hint }),
)

const previewMode = !isWailsRuntime()
const overview = ref<ResourceOverview | null>(null)
let timer: number | undefined
let inFlight = false

const DEFAULT_SETTINGS: ResourceBarSettings = {
  showCpu: true,
  showMemory: true,
  showVram: true,
  showTraffic: true,
  showMinimize: true,
  confirmOnQuit: true,
  taskbarMetric: '',
  trafficBandwidthMbps: 0,
}

const settings = computed<ResourceBarSettings>(() => overview.value?.settings ?? DEFAULT_SETTINGS)
const minimizeLabel = computed(() =>
  overview.value?.trayAvailable ? t('statusBar.minimizeToTray') : t('statusBar.minimizeWindow'),
)
const confirmOnQuit = computed(() => settings.value.confirmOnQuit ?? true)
const quitTooltip = computed(() =>
  confirmOnQuit.value ? t('statusBar.quitWorkbench') : t('statusBar.quitDirectTip'),
)
const res = computed<DashboardResources | null>(() => overview.value?.resources ?? null)
const hasValues = computed(
  () =>
    settings.value.showCpu ||
    settings.value.showMemory ||
    settings.value.showVram ||
    settings.value.showTraffic,
)

const cpuText = computed(() => {
  const r = res.value
  return r && r.available && !r.warming ? formatPercentCompact(r.cpuPercent) : '—'
})
const memText = computed(() => {
  const r = res.value
  return r && r.available ? formatCompactGBPair(r.memoryBytes, r.totalMemoryBytes) : '—'
})
const vramText = computed(() => {
  const r = res.value
  return r && r.gpuAvailable && r.dedicatedTotalBytes > 0
    ? formatCompactGBPair(r.dedicatedUsedBytes, r.dedicatedTotalBytes)
    : '—'
})
const rxCompactText = computed(() => {
  const r = res.value
  return r && r.trafficAvailable && !r.trafficWarming ? formatCompactSpeed(r.rxBytesPerSec) : '—'
})
const txCompactText = computed(() => {
  const r = res.value
  return r && r.trafficAvailable && !r.trafficWarming ? formatCompactSpeed(r.txBytesPerSec) : '—'
})

const cpuHint = computed(() => {
  const r = res.value
  if (!r || !r.available) return t('statusBar.cpuSampling')
  const threads = r.logicalCpus > 0 ? t('statusBar.cpuThreads', { count: r.logicalCpus }) : ''
  const action = navStore.findByViewKey('system-processes') ? `\n${t('statusBar.openProcesses')}` : ''
  return `${t('statusBar.cpuHint', { value: cpuText.value, threads })}${action}`
})
const memHint = computed(() => {
  const r = res.value
  if (!r || !r.available) return t('statusBar.memSampling')
  const exact = formatExactGBPair(r.memoryBytes, r.totalMemoryBytes)
  const pct = Number.isFinite(r.memoryPercent) ? ` (${formatPercentCompact(r.memoryPercent)})` : ''
  const action = navStore.findByViewKey('system-processes') ? `\n${t('statusBar.openProcesses')}` : ''
  return `${t('statusBar.memHint', { exact, pct })}${action}`
})
const vramHint = computed(() => {
  const r = res.value
  if (!r || !r.gpuAvailable || r.dedicatedTotalBytes <= 0) return t('statusBar.vramUnavailable')
  const exact = formatExactGBPair(r.dedicatedUsedBytes, r.dedicatedTotalBytes)
  const pct = Number.isFinite(r.vramPercent) ? ` (${formatPercentCompact(r.vramPercent)})` : ''
  const action = navStore.findByViewKey('system-gpu') ? `\n${t('statusBar.openGpu')}` : ''
  return `${t('statusBar.vramHint', { exact, pct })}${action}`
})
const trafficHint = computed(() => {
  const r = res.value
  if (!r || !r.trafficAvailable) return t('statusBar.trafficUnavailable')
  const rxFull = !r.trafficWarming ? formatSpeed(r.rxBytesPerSec) : '—'
  const txFull = !r.trafficWarming ? formatSpeed(r.txBytesPerSec) : '—'
  const lines = [
    r.primaryAdapter
      ? t('statusBar.trafficAdapterName', { name: r.primaryAdapter })
      : t('statusBar.trafficAdapterCount', { count: r.activeAdapters }),
    t('statusBar.trafficSpeed', { rx: rxFull, tx: txFull }),
    t('statusBar.trafficSession', {
      rx: formatTrafficBytes(r.sessionRxBytes),
      tx: formatTrafficBytes(r.sessionTxBytes),
    }),
    t('statusBar.openTraffic'),
  ]
  return lines.join('\n')
})

/** 预览样例：给一点周期性抖动，肉眼能确认数值确实在实时变化 */
function previewOverview(): ResourceOverview {
  const t = Date.now() / 1000
  return {
    resources: {
      available: true,
      message: '',
      warming: false,
      generatedAt: new Date().toLocaleTimeString(getDateLocale(), { hour12: false }),
      cpuPercent: 7.2 + Math.abs(Math.sin(t / 3)) * 12.4,
      logicalCpus: 16,
      appCount: 42,
      processCount: 128,
      memoryBytes: (34.4 + Math.abs(Math.sin(t / 7)) * 2.6) * GB,
      totalMemoryBytes: 63.85 * GB,
      memoryPercent: 55.8,
      gpuAvailable: true,
      dedicatedUsedBytes: (9.55 + Math.abs(Math.sin(t / 5)) * 0.8) * GB,
      dedicatedTotalBytes: 16 * GB,
      vramPercent: 61.2,
      trafficAvailable: true,
      trafficWarming: false,
      rxBytesPerSec: (1.2 + Math.abs(Math.sin(t / 4)) * 6.8) * 1024 ** 2,
      txBytesPerSec: (0.18 + Math.abs(Math.cos(t / 5)) * 0.9) * 1024 ** 2,
      sessionRxBytes: 245 * 1024 ** 2,
      sessionTxBytes: 38 * 1024 ** 2,
      linkSpeedBps: 1_000_000_000,
      trafficPercent: 4.5,
      activeAdapters: 1,
      primaryAdapter: '以太网',
    },
    settings: {
      ...DEFAULT_SETTINGS,
      confirmOnQuit: readPreviewConfirmOnQuit(),
    },
    taskbarAvailable: false,
    trayAvailable: false,
  }
}

async function tick(): Promise<void> {
  if (inFlight) return
  inFlight = true
  try {
    if (!isWailsRuntime()) {
      if (import.meta.env.DEV) overview.value = previewOverview()
    } else {
      // 一次失败不清空上次数值，状态栏不会闪成「—」
      overview.value = await fetchResourceOverview()
    }
  } catch {
    // 保持上一轮数据
  } finally {
    inFlight = false
  }
}

async function onMinimize(): Promise<void> {
  if (previewMode) {
    ElMessage.info(t('statusBar.previewMinimize'))
    return
  }
  try {
    await minimizeToTray()
  } catch (err) {
    ElMessage.error(
      t('statusBar.minimizeFailed', { error: err instanceof Error ? err.message : String(err) }),
    )
  }
}

const quitDialogVisible = ref(false)
const rememberDirectQuit = ref(false)
const quitting = ref(false)

async function executeQuit(saveDirectMode: boolean): Promise<void> {
  if (quitting.value) return
  quitting.value = true
  try {
    if (saveDirectMode) {
      try {
        await setConfirmOnQuit(false)
        if (overview.value) {
          overview.value = {
            ...overview.value,
            settings: { ...overview.value.settings, confirmOnQuit: false },
          }
        }
      } catch {
        // 偏好落库失败不阻断本次退出，避免用户无法关闭应用
        ElMessage.warning(t('statusBar.quitSaveWarn'))
      }
    }
    quitDialogVisible.value = false
    if (previewMode) {
      ElMessage.info(saveDirectMode ? t('statusBar.previewQuitSaved') : t('statusBar.previewQuit'))
      return
    }
    await quitApp()
  } catch (err) {
    ElMessage.error(
      t('statusBar.quitFailed', { error: err instanceof Error ? err.message : String(err) }),
    )
  } finally {
    quitting.value = false
  }
}

function openManual(): void {
  void openExternal(getManualUrl(locale.value))
}

async function onQuit(): Promise<void> {
  if (quitting.value || quitDialogVisible.value) return
  // 点击时同步一次最新设置：即使刚在设置页恢复了退出确认，也不必等待 2 秒轮询。
  let needConfirm = confirmOnQuit.value
  if (previewMode) {
    needConfirm = readPreviewConfirmOnQuit()
    if (overview.value) {
      overview.value = {
        ...overview.value,
        settings: { ...overview.value.settings, confirmOnQuit: needConfirm },
      }
    }
  } else {
    try {
      const latest = await fetchResourceOverview()
      overview.value = latest
      needConfirm = latest.settings?.confirmOnQuit ?? true
    } catch {
      // 拉取失败沿用本地缓存（默认仍弹窗确认，防误触）
    }
  }

  if (!needConfirm) {
    await executeQuit(false)
    return
  }
  rememberDirectQuit.value = false
  quitDialogVisible.value = true
}

async function onConfirmQuit(): Promise<void> {
  await executeQuit(rememberDirectQuit.value)
}

onMounted(() => {
  void tick()
  timer = window.setInterval(() => void tick(), POLL_MS)
  // 幂等：侧栏卡片通常已经加载过，这里只是保证状态栏不会先空一格
  void focusStore.ensureLoaded()
})
onBeforeUnmount(() => {
  if (timer) window.clearInterval(timer)
})
</script>

<template>
  <footer
    class="sb-bar no-select flex h-[26px] w-full shrink-0 items-center justify-between gap-2 overflow-hidden border-t border-c-border-soft bg-c-surface px-2.5 text-[11px] text-c-muted"
  >
    <div class="sb-left flex min-w-0 flex-1 items-center gap-2 overflow-hidden">
      <!-- 运行态：圆点 + 精简标识，完整说明放在悬停提示 -->
      <span
        class="flex shrink-0 items-center gap-1.5 whitespace-nowrap"
        :title="runtimeHint"
      >
        <span
          class="h-1.5 w-1.5 shrink-0 rounded-full"
          :class="appStore.previewMode ? 'bg-brand-400' : 'bg-emerald-500'"
        />
        <span>{{ runtimeShortLabel }}</span>
      </span>

      <!-- 当前视图名：仅宽屏展示且省去「当前视图：」前缀，窄屏自动让位给任务与资源 -->
      <span class="sb-sep sb-view" aria-hidden="true" />
      <span
        class="sb-view min-w-0 max-w-[120px] truncate text-c-secondary"
        :title="t('statusBar.currentView', { title: activeTitle })"
      >
        {{ activeTitle }}
      </span>

      <!-- 标签数：精简为「N 标签」，悬停补全视图与总数 -->
      <span class="sb-sep sb-tabs" aria-hidden="true" />
      <span class="sb-tabs shrink-0 whitespace-nowrap" :title="tabsHint">
        {{ t('statusBar.tabsShort', { count: tabsStore.tabs.length }) }}
      </span>

      <!-- 进行中任务摘要：去「进行中」冗余前缀，超出 1 条用 +N 角标，悬停浮层展开全部任务 -->
      <template v-if="focusCount">
        <span class="sb-sep" aria-hidden="true" />
        <el-popover
          placement="top-start"
          :width="284"
          trigger="hover"
          :show-after="200"
          @show="focusPopoverOpen = true"
          @hide="focusPopoverOpen = false"
        >
          <template #reference>
            <button
              type="button"
              class="sb-pill flex min-w-0 items-center gap-1 rounded px-1 py-0.5 transition hover:bg-c-fill"
              :aria-label="focusAriaLabel"
              @click="openView('todo')"
            >
              <el-icon :size="12" class="shrink-0" :class="focusIconClass">
                <Timer />
              </el-icon>
              <span
                class="sb-focus-compact shrink-0 whitespace-nowrap font-mono tabular-nums"
                :class="focusTitleClass"
              >
                {{ t('statusBar.focusCountShort', { count: focusCount }) }}
              </span>
              <span
                v-if="focusNext"
                class="sb-focus-title min-w-0 truncate"
                :class="focusTitleClass"
              >
                {{ focusNext.task.title }}
              </span>
              <span
                v-if="focusNext"
                class="shrink-0 whitespace-nowrap font-mono tabular-nums"
                :class="focusTimeClass"
              >
                {{ focusTimeText }}
              </span>
              <span
                v-if="focusCount > 1"
                class="sb-focus-more shrink-0 rounded px-1 font-mono text-[10px] leading-[14px] tabular-nums"
                :class="focusBadgeClass"
              >
                +{{ focusCount - 1 }}
              </span>
            </button>
          </template>

          <div v-if="focusPopoverOpen" class="space-y-1.5 text-xs">
            <div class="flex items-center justify-between gap-2">
              <span class="font-medium text-c-strong">{{ t('statusBar.focusTitle') }}</span>
              <div class="flex items-center gap-1.5 text-[11px]">
                <span v-if="focusStore.expiredCount" class="font-medium text-rose-400">
                  {{ t('statusBar.focusExpiredCount', { count: focusStore.expiredCount }) }}
                </span>
                <span class="font-mono tabular-nums text-c-muted">{{ t('statusBar.focusCountLabel', { count: focusCount }) }}</span>
              </div>
            </div>
            <div class="max-h-[200px] space-y-0.5 overflow-y-auto border-t border-c-border-soft pt-1.5">
              <button
                v-for="session in sortedFocusSessions"
                :key="session.task.id"
                type="button"
                class="flex w-full items-center gap-2 rounded-md px-1.5 py-1 text-left transition hover:bg-c-hover"
                @click="openView('todo')"
              >
                <span
                  class="h-1.5 w-1.5 shrink-0 rounded-full"
                  :class="
                    session.progress.expired
                      ? 'bg-rose-400'
                      : session.progress.urgent
                        ? 'bg-amber-400'
                        : 'bg-brand-400'
                  "
                />
                <span
                  class="min-w-0 flex-1 truncate"
                  :class="session.progress.expired ? 'text-rose-300' : 'text-c-text'"
                >
                  {{ session.task.title }}
                </span>
                <span
                  class="shrink-0 font-mono text-[11px] tabular-nums"
                  :class="
                    session.progress.expired
                      ? 'text-rose-400'
                      : session.progress.urgent
                        ? 'text-amber-400'
                        : 'text-c-secondary'
                  "
                >
                  {{ session.progress.expired ? t('statusBar.focusExpired') : focusRemainText(session.progress.remainSec) }}
                </span>
              </button>
            </div>
            <div class="flex items-center justify-between border-t border-c-border-soft pt-1.5 text-[11px] text-c-placeholder">
              <span>{{ t('statusBar.focusPopoverFooter') }}</span>
              <span class="text-brand-400">TODO →</span>
            </div>
          </div>
        </el-popover>
      </template>

      <!-- 健康提醒迷你倒计时：内建任务按语言显示短标签，悬停浮层展开全部已启用排程 -->
      <template v-if="showHealthPill">
        <span class="sb-sep" aria-hidden="true" />
        <el-popover
          placement="top-start"
          :width="248"
          trigger="hover"
          :show-after="200"
          @show="healthPopoverOpen = true"
          @hide="healthPopoverOpen = false"
        >
          <template #reference>
            <button
              type="button"
              class="sb-pill flex min-w-0 items-center gap-1 rounded px-1 py-0.5 transition hover:bg-c-fill"
              :aria-label="healthAriaLabel"
              @click="openView('health-overview')"
            >
              <el-icon :size="12" class="shrink-0" :class="healthIconClass">
                <AlarmClock />
              </el-icon>
              <span
                class="min-w-0 max-w-[60px] truncate text-c-muted"
                :class="{ 'sb-health-label': healthShowCountdown }"
              >
                {{ healthShortLabel }}
              </span>
              <span
                v-if="healthShowCountdown"
                class="shrink-0 whitespace-nowrap font-mono tabular-nums text-c-secondary"
              >
                {{ formatHealthCountdown(healthNext!.runtime.remainingSec) }}
              </span>
            </button>
          </template>

          <div v-if="healthPopoverOpen" class="space-y-1.5 text-xs">
            <div class="flex items-center justify-between gap-2">
              <span class="font-medium text-c-strong">{{ t('statusBar.healthTitle') }}</span>
              <span class="text-[11px] font-medium" :class="healthStatusTag.cls">
                {{ healthStatusTag.text }}
              </span>
            </div>
            <div
              v-if="activeHealthItems.length"
              class="max-h-[180px] space-y-0.5 overflow-y-auto border-t border-c-border-soft pt-1.5"
            >
              <button
                v-for="item in activeHealthItems"
                :key="item.task.id"
                type="button"
                class="flex w-full items-center gap-2 rounded-md px-1.5 py-1 text-left transition hover:bg-c-hover"
                @click="openView('health-overview')"
              >
                <span
                  class="h-1.5 w-1.5 shrink-0 rounded-full"
                  :class="
                    healthPaused || healthIdle || item.runtime.taskPaused
                      ? 'bg-amber-400'
                      : 'bg-emerald-500'
                  "
                />
                <span class="min-w-0 flex-1 truncate text-c-text">{{ localizedTaskTitle(item.task, t) }}</span>
                <span class="shrink-0 font-mono text-[11px] tabular-nums text-c-secondary">
                  {{
                    item.runtime.taskPaused
                      ? t('statusBar.healthPausedTag')
                      : formatHealthCountdown(item.runtime.remainingSec)
                  }}
                </span>
              </button>
            </div>
            <div
              v-else
              class="border-t border-c-border-soft pt-1.5 text-[11px] text-c-placeholder"
            >
              {{ t('statusBar.healthEmpty') }}
            </div>
            <div class="flex items-center justify-between border-t border-c-border-soft pt-1.5 text-[11px] text-c-placeholder">
              <span>{{ t('statusBar.healthPopoverFooter') }}</span>
              <span class="text-brand-400">{{ t('statusBar.healthLink') }}</span>
            </div>
          </div>
        </el-popover>
      </template>
    </div>

    <div class="sb-right flex shrink-0 items-center gap-2">
      <template v-if="overview && hasValues">
        <div class="sb-metrics flex items-center gap-2 font-mono tabular-nums">
          <button
            v-if="settings.showCpu"
            type="button"
            class="sb-metric-btn inline-flex items-center gap-1 whitespace-nowrap rounded px-1 py-0.5 transition hover:bg-c-fill"
            :title="cpuHint"
            @click="openView('system-processes')"
          >
            <span class="text-c-placeholder">CPU</span>
            <span class="font-medium text-brand-400">{{ cpuText }}</span>
          </button>

          <button
            v-if="settings.showMemory"
            type="button"
            class="sb-metric-btn inline-flex items-center gap-1 whitespace-nowrap rounded px-1 py-0.5 transition hover:bg-c-fill"
            :title="memHint"
            @click="openView('system-processes')"
          >
            <span class="text-c-placeholder">
              <span class="sb-metric-full">{{ t('statusBar.mem') }}</span>
              <span class="sb-metric-short">M</span>
            </span>
            <span class="font-medium text-sky-300">{{ memText }}</span>
          </button>

          <button
            v-if="settings.showVram"
            type="button"
            class="sb-metric-btn inline-flex items-center gap-1 whitespace-nowrap rounded px-1 py-0.5 transition hover:bg-c-fill"
            :title="vramHint"
            @click="openView('system-gpu')"
          >
            <span class="text-c-placeholder">
              <span class="sb-metric-full">{{ t('statusBar.vram') }}</span>
              <span class="sb-metric-short">G</span>
            </span>
            <span class="font-medium text-violet-300">{{ vramText }}</span>
          </button>

          <button
            v-if="settings.showTraffic"
            type="button"
            class="sb-metric-btn inline-flex items-center gap-1 whitespace-nowrap rounded px-1 py-0.5 transition hover:bg-c-fill"
            :title="trafficHint"
            @click="openView('system-traffic')"
          >
            <span class="font-medium text-emerald-400">↓{{ rxCompactText }}</span>
            <span class="font-medium text-rose-400">↑{{ txCompactText }}</span>
          </button>
        </div>

        <span class="sb-sep" aria-hidden="true" />
      </template>

      <!-- 音乐快捷控制 + 窗口操作：收紧为紧凑图标簇 -->
      <div class="flex shrink-0 items-center gap-1">
        <el-tooltip :content="modeHint" placement="top" :show-after="300">
          <button
            type="button"
            class="sb-music-btn relative grid h-[18px] w-[18px] place-items-center rounded text-c-muted transition hover:bg-c-fill hover:text-c-strong"
            :class="{ 'is-active': player.playMode !== 'sequence' }"
            :aria-label="modeHint"
            @click="player.cyclePlayMode()"
          >
            <el-icon :size="12"><component :is="modeMeta.icon" /></el-icon>
            <span v-if="player.playMode === 'repeat-one'" class="sb-mode-one" aria-hidden="true">1</span>
          </button>
        </el-tooltip>

        <!-- 队列浮层：从状态栏按钮向上弹出，与播放器条/播放页共用 MusicQueuePanel -->
        <el-popover placement="top-end" :width="360" trigger="click" :show-after="80">
          <template #reference>
            <button
              type="button"
              class="grid h-[18px] w-[18px] place-items-center rounded text-c-muted transition hover:bg-c-fill hover:text-c-strong"
              :aria-label="t('statusBar.playQueue')"
            >
              <el-icon :size="12"><List /></el-icon>
            </button>
          </template>
          <MusicQueuePanel />
        </el-popover>

        <!-- 播放器条显示开关：隐藏只收起界面、播放不中断；状态栏常驻保证随时可恢复 -->
        <el-tooltip
          :content="player.barVisible ? t('statusBar.hidePlayerBar') : t('statusBar.showPlayerBar')"
          placement="top"
          :show-after="300"
        >
          <button
            type="button"
            class="sb-bar-toggle relative grid h-[18px] w-[18px] place-items-center rounded text-c-muted transition hover:bg-c-fill hover:text-c-strong"
            :class="{ 'is-bar-hidden': !player.barVisible }"
            :aria-label="player.barVisible ? t('statusBar.hidePlayerBarAria') : t('statusBar.showPlayerBar')"
            :aria-pressed="player.barVisible"
            @click="player.toggleBarVisibility()"
          >
            <el-icon :size="12"><Headset /></el-icon>
            <span v-if="!player.barVisible" class="sb-bar-off" aria-hidden="true" />
          </button>
        </el-tooltip>

        <!-- 语言快速切换入口（中 / EN / 日本語 / 跟随系统） -->
        <span class="sb-sep mx-0.5" aria-hidden="true" />
        <LanguageSwitcher variant="status-bar" />
        <span class="sb-sep mx-0.5" aria-hidden="true" />

        <el-tooltip :content="t('statusBar.openManual')" placement="top" :show-after="300">
          <button
            type="button"
            class="grid h-[18px] w-[18px] place-items-center rounded text-c-muted transition hover:bg-c-fill hover:text-c-strong"
            :aria-label="t('statusBar.openManual')"
            @click="openManual"
          >
            <el-icon :size="12"><Reading /></el-icon>
          </button>
        </el-tooltip>

        <el-tooltip
          v-if="settings.showMinimize"
          :content="minimizeLabel"
          placement="top"
          :show-after="300"
        >
          <button
            type="button"
            class="grid h-[18px] w-[18px] place-items-center rounded text-c-muted transition hover:bg-c-fill hover:text-c-strong"
            :aria-label="minimizeLabel"
            @click="onMinimize"
          >
            <el-icon :size="12"><Minus /></el-icon>
          </button>
        </el-tooltip>

        <el-tooltip :content="quitTooltip" placement="top" :show-after="300">
          <button
            type="button"
            class="grid h-[18px] w-[18px] place-items-center rounded text-c-muted transition hover:bg-c-fill hover:text-rose-400"
            :aria-label="quitTooltip"
            @click="onQuit"
          >
            <el-icon :size="12"><SwitchButton /></el-icon>
          </button>
        </el-tooltip>
      </div>
    </div>

    <el-dialog
      v-model="quitDialogVisible"
      :title="t('statusBar.quitConfirmTitle')"
      width="420px"
      align-center
      append-to-body
      :close-on-click-modal="!quitting"
      :close-on-press-escape="!quitting"
      :show-close="!quitting"
    >
      <div class="flex items-start gap-3">
        <el-icon :size="22" class="mt-0.5 shrink-0 text-amber-500">
          <WarningFilled />
        </el-icon>
        <div class="min-w-0 flex-1 space-y-2.5">
          <p class="m-0 text-sm leading-6 text-c-text">{{ t('statusBar.quitConfirmMsg') }}</p>
          <div class="space-y-1">
            <el-checkbox v-model="rememberDirectQuit" :disabled="quitting" class="!h-auto">
              {{ t('statusBar.quitRemember') }}
            </el-checkbox>
            <p class="m-0 pl-[22px] text-[11.5px] leading-relaxed text-c-placeholder">
              {{ t('statusBar.quitRememberHint') }}
            </p>
          </div>
        </div>
      </div>
      <template #footer>
        <el-button :disabled="quitting" @click="quitDialogVisible = false">{{ t('common.cancel') }}</el-button>
        <el-button type="danger" :loading="quitting" @click="onConfirmQuit">{{ t('statusBar.quitConfirmTitle') }}</el-button>
      </template>
    </el-dialog>
  </footer>
</template>

<style scoped>
.sb-bar {
  container-type: inline-size;
  container-name: statusbar;
}

.sb-sep {
  width: 1px;
  height: 11px;
  flex-shrink: 0;
  background: var(--c-divider);
}

/* 宽屏默认态 */
.sb-focus-compact,
.sb-metric-short {
  display: none;
}

.sb-focus-title {
  max-width: 148px;
}

/* 标准窗口（含 1080px MinWidth）：省去与顶部 TabBar 重复的当前视图标题，保证任务与资源宽裕展示 */
@container statusbar (max-width: 1239px) {
  .sb-view {
    display: none;
  }

  .sb-focus-title {
    max-width: 116px;
  }
}

/* 较窄窗口：省去标签数并略收紧间距 */
@container statusbar (max-width: 959px) {
  .sb-tabs {
    display: none;
  }

  .sb-focus-title {
    max-width: 88px;
  }

  .sb-left,
  .sb-right,
  .sb-metrics {
    gap: 6px;
  }
}

/* 极窄预览窗口：专注缩为「N项 倒计时」，健康仅留图标+倒计时，内存/显存缩为 M/G */
@container statusbar (max-width: 779px) {
  .sb-focus-title,
  .sb-focus-more,
  .sb-health-label,
  .sb-metric-full {
    display: none;
  }

  .sb-focus-compact,
  .sb-metric-short {
    display: inline;
  }
}

/* 音乐模式按钮：非顺序模式用当前封面取色高亮，与播放器条、播放页保持一致 */
.sb-music-btn.is-active {
  color: var(--music-accent);
}
/* 单曲循环的「1」角标，状态栏图标仅 18px，角标需足够小 */
.sb-mode-one {
  position: absolute;
  right: 1px;
  bottom: 0;
  color: var(--music-accent);
  font-size: 7px;
  font-weight: 700;
  line-height: 1;
}
/* 播放器条显示开关：隐藏态压暗并加斜线，避免与「无音乐」混淆 */
.sb-bar-toggle.is-bar-hidden {
  color: var(--c-placeholder);
}
.sb-bar-off {
  position: absolute;
  top: 50%;
  right: 2px;
  left: 2px;
  height: 1px;
  background: currentColor;
  transform: rotate(-45deg);
}
</style>

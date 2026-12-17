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
  SwitchButton,
  Timer,
  WarningFilled,
} from '@element-plus/icons-vue'

import {
  fetchResourceOverview,
  isWailsRuntime,
  minimizeToTray,
  quitApp,
  readPreviewConfirmOnQuit,
  setConfirmOnQuit,
} from '@/api/backend'
import type { ResourceBarSettings, ResourceOverview } from '@/types/settings'
import type { DashboardResources } from '@/types/dashboard'
import { useAppStore } from '@/stores/app'
import { useHealthStore } from '@/stores/health'
import { useMusicPlayerStore } from '@/stores/musicPlayer'
import { useNavigationStore } from '@/stores/navigation'
import { useTabsStore } from '@/stores/tabs'
import { useTodoFocusStore } from '@/stores/todo-focus'
import { formatHealthCountdown } from '@/utils/health-rules'
import { playModeMeta } from '@/utils/musicPlayMode'
import {
  compactHealthTitle,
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

function openView(viewKey: string): void {
  const node = navStore.findByViewKey(viewKey)
  if (!node) return
  tabsStore.openFromNode(node, navStore.parentOf(node.id)?.label)
}

// ---------------------------------------------------------------------------
// 左侧：连接态、当前视图与标签计数
// ---------------------------------------------------------------------------
const activeTitle = computed(() => tabsStore.activeTab?.title ?? '未打开页面')
const runtimeShortLabel = computed(() => (appStore.previewMode ? '预览' : 'Go'))
const runtimeHint = computed(() =>
  appStore.previewMode ? '浏览器预览模式（无 Wails 运行时，使用样例数据）' : 'Go 后端已连接',
)
const tabsHint = computed(
  () => `当前视图：${activeTitle.value} · 已打开 ${tabsStore.tabs.length} 个选项卡`,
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
  return s.progress.expired ? '时间到' : focusRemainText(s.progress.remainSec)
})

const focusAriaLabel = computed(() => {
  if (!focusNext.value) return '进行中任务'
  return `进行中 ${focusCount.value} 个任务：${focusNext.value.task.title}，${focusTimeText.value}（点击打开 TODO）`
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
// 左侧：健康提醒（状态栏精简去「提醒」二字，悬停浮层展开全部启用排程）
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
  if (healthPaused.value) return '健康暂停'
  if (healthIdle.value) return '空闲暂停'
  if (!healthNext.value) return '健康'
  return compactHealthTitle(healthNext.value.task.title)
})
const healthIconClass = computed(() => {
  if (healthPaused.value || healthIdle.value) return 'text-amber-400'
  if (!healthNext.value) return 'text-c-placeholder'
  return 'text-emerald-500'
})
const healthStatusTag = computed(() => {
  if (healthPaused.value) return { text: '已暂停', cls: 'text-amber-400' }
  if (healthIdle.value) return { text: '空闲暂停', cls: 'text-amber-400' }
  return { text: '守护中', cls: 'text-emerald-500' }
})
const activeHealthItems = computed(() =>
  healthPopoverOpen.value
    ? listActiveHealthItems(healthStore.tasks, healthStore.runtimes)
    : [],
)
const healthAriaLabel = computed(() => {
  if (healthPaused.value) return '健康提醒已暂停（点击打开健康管理）'
  if (healthIdle.value) return '健康提醒空闲暂停中（点击打开健康管理）'
  if (!healthNext.value) return '健康提醒（点击管理排程）'
  return `下一项健康提醒：${healthNext.value.task.title} ${formatHealthCountdown(healthNext.value.runtime.remainingSec)}（点击打开健康管理）`
})

// ---------------------------------------------------------------------------
// 右侧：音乐模式与资源概览（每 2 秒读 Go 侧缓存）
// ---------------------------------------------------------------------------
/** 状态栏播放模式按钮的图标与文案，与播放器条、播放页共用同一映射 */
const modeMeta = computed(() => playModeMeta(player.playMode))
/** 播放模式切换的悬停说明：当前模式 + 行为，点击循环到下一种 */
const modeHint = computed(
  () => `播放模式：${modeMeta.value.label} · ${modeMeta.value.hint}（点击切换）`,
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
  overview.value?.trayAvailable ? '最小化到系统托盘' : '最小化窗口',
)
const confirmOnQuit = computed(() => settings.value.confirmOnQuit ?? true)
const quitTooltip = computed(() =>
  confirmOnQuit.value ? '退出工作台' : '退出工作台（直接退出，可在基础设置恢复确认）',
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
  if (!r || !r.available) return 'CPU 监控采集中…'
  const core = r.logicalCpus > 0 ? `（${r.logicalCpus} 线程）` : ''
  const action = navStore.findByViewKey('system-processes') ? '\n点击打开「进程监控」' : ''
  return `CPU 占用：${cpuText.value}${core}${action}`
})
const memHint = computed(() => {
  const r = res.value
  if (!r || !r.available) return '内存监控采集中…'
  const exact = formatExactGBPair(r.memoryBytes, r.totalMemoryBytes)
  const pct = Number.isFinite(r.memoryPercent) ? `（${formatPercentCompact(r.memoryPercent)}）` : ''
  const action = navStore.findByViewKey('system-processes') ? '\n点击打开「进程监控」' : ''
  return `物理内存：${exact}${pct}${action}`
})
const vramHint = computed(() => {
  const r = res.value
  if (!r || !r.gpuAvailable || r.dedicatedTotalBytes <= 0) return '专用显存不可用'
  const exact = formatExactGBPair(r.dedicatedUsedBytes, r.dedicatedTotalBytes)
  const pct = Number.isFinite(r.vramPercent) ? `（${formatPercentCompact(r.vramPercent)}）` : ''
  const action = navStore.findByViewKey('system-gpu') ? '\n点击打开「显卡监控」' : ''
  return `专用显存：${exact}${pct}${action}`
})
const trafficHint = computed(() => {
  const r = res.value
  if (!r || !r.trafficAvailable) return '实时流量不可用（点击查看流量监听）'
  const rxFull = !r.trafficWarming ? formatSpeed(r.rxBytesPerSec) : '—'
  const txFull = !r.trafficWarming ? formatSpeed(r.txBytesPerSec) : '—'
  const lines = [
    r.primaryAdapter ? `活跃网卡：${r.primaryAdapter}` : `活跃网卡：${r.activeAdapters} 个`,
    `实时下载：${rxFull} · 实时上传：${txFull}`,
    `本次累计：↓ ${formatTrafficBytes(r.sessionRxBytes)} / ↑ ${formatTrafficBytes(r.sessionTxBytes)}`,
    '点击打开「流量监听」',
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
      generatedAt: new Date().toLocaleTimeString('zh-CN', { hour12: false }),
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
    ElMessage.info('浏览器预览模式无法最小化窗口（桌面端可用）')
    return
  }
  try {
    await minimizeToTray()
  } catch (err) {
    ElMessage.error('最小化失败：' + (err instanceof Error ? err.message : String(err)))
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
        ElMessage.warning('记忆直接退出模式失败，本次仍将继续退出')
      }
    }
    quitDialogVisible.value = false
    if (previewMode) {
      ElMessage.info(
        saveDirectMode
          ? '已记住下次点击直接退出（浏览器预览模式无法关闭窗口，桌面端可用）'
          : '浏览器预览模式无法退出应用（桌面端可用）',
      )
      return
    }
    await quitApp()
  } catch (err) {
    ElMessage.error('退出失败：' + (err instanceof Error ? err.message : String(err)))
  } finally {
    quitting.value = false
  }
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
        :title="`当前视图：${activeTitle}`"
      >
        {{ activeTitle }}
      </span>

      <!-- 标签数：精简为「N 标签」，悬停补全视图与总数 -->
      <span class="sb-sep sb-tabs" aria-hidden="true" />
      <span class="sb-tabs shrink-0 whitespace-nowrap" :title="tabsHint">
        {{ tabsStore.tabs.length }} 标签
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
                {{ focusCount }}项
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
              <span class="font-medium text-c-strong">进行中任务</span>
              <div class="flex items-center gap-1.5 text-[11px]">
                <span v-if="focusStore.expiredCount" class="font-medium text-rose-400">
                  {{ focusStore.expiredCount }} 项到点
                </span>
                <span class="font-mono tabular-nums text-c-muted">{{ focusCount }} 项</span>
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
                  {{ session.progress.expired ? '时间到' : focusRemainText(session.progress.remainSec) }}
                </span>
              </button>
            </div>
            <div class="flex items-center justify-between border-t border-c-border-soft pt-1.5 text-[11px] text-c-placeholder">
              <span>点击状态栏或条目管理计时</span>
              <span class="text-brand-400">TODO →</span>
            </div>
          </div>
        </el-popover>
      </template>

      <!-- 健康提醒迷你倒计时：精简去「提醒」后缀，悬停浮层展开全部已启用排程 -->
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
              <span class="font-medium text-c-strong">健康提醒</span>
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
                <span class="min-w-0 flex-1 truncate text-c-text">{{ item.task.title }}</span>
                <span class="shrink-0 font-mono text-[11px] tabular-nums text-c-secondary">
                  {{
                    item.runtime.taskPaused
                      ? '已暂停'
                      : formatHealthCountdown(item.runtime.remainingSec)
                  }}
                </span>
              </button>
            </div>
            <div
              v-else
              class="border-t border-c-border-soft pt-1.5 text-[11px] text-c-placeholder"
            >
              暂无启用中的健康提醒
            </div>
            <div class="flex items-center justify-between border-t border-c-border-soft pt-1.5 text-[11px] text-c-placeholder">
              <span>点击管理排程与锁屏策略</span>
              <span class="text-brand-400">健康管理 →</span>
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
              <span class="sb-metric-full">内存</span>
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
              <span class="sb-metric-full">显存</span>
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
              aria-label="播放队列"
            >
              <el-icon :size="12"><List /></el-icon>
            </button>
          </template>
          <MusicQueuePanel />
        </el-popover>

        <!-- 播放器条显示开关：隐藏只收起界面、播放不中断；状态栏常驻保证随时可恢复 -->
        <el-tooltip
          :content="player.barVisible ? '隐藏播放器条（播放不中断）' : '显示播放器条'"
          placement="top"
          :show-after="300"
        >
          <button
            type="button"
            class="sb-bar-toggle relative grid h-[18px] w-[18px] place-items-center rounded text-c-muted transition hover:bg-c-fill hover:text-c-strong"
            :class="{ 'is-bar-hidden': !player.barVisible }"
            :aria-label="player.barVisible ? '隐藏播放器条' : '显示播放器条'"
            :aria-pressed="player.barVisible"
            @click="player.toggleBarVisibility()"
          >
            <el-icon :size="12"><Headset /></el-icon>
            <span v-if="!player.barVisible" class="sb-bar-off" aria-hidden="true" />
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
      title="退出"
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
          <p class="m-0 text-sm leading-6 text-c-text">确定退出百里觅码工作台吗？</p>
          <div class="space-y-1">
            <el-checkbox v-model="rememberDirectQuit" :disabled="quitting" class="!h-auto">
              记住选择，下次点击直接退出
            </el-checkbox>
            <p class="m-0 pl-[22px] text-[11.5px] leading-relaxed text-c-placeholder">
              可在「基础设置 → 状态栏与任务栏」中随时恢复退出确认。
            </p>
          </div>
        </div>
      </div>
      <template #footer>
        <el-button :disabled="quitting" @click="quitDialogVisible = false">取消</el-button>
        <el-button type="danger" :loading="quitting" @click="onConfirmQuit">退出</el-button>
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

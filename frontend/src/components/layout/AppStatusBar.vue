<script setup lang="ts">
/**
 * 全局状态栏：位于 MainLayout 底部，切换任何页面都不销毁。
 *
 * 资源数值来自 Go 侧 GetResourceOverview()（后台 2 秒采样缓存），因此窗口
 * 最小化 / 隐藏到托盘回来后能立刻接上；设置也随同一次返回，设置页保存后
 * 最多 2 秒自动生效，不需要额外的事件广播。
 *
 * 浏览器预览模式（无 Wails 运行时）用样例数据渲染，方便验证布局与开关。
 *
 * 左侧还嵌了「进行中」的一格摘要（计数 + 最该关注的一条 + 倒计时），数据直接
 * 复用 todo-focus store 的 1 秒时钟，不额外轮询；点它跳到 TODO 页面。
 * 侧栏卡片负责「看全部」，状态栏负责「随时瞥一眼」，两处共用同一份 sessions。
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { Headset, List, Minus, SwitchButton, WarningFilled } from '@element-plus/icons-vue'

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
import { focusRemainText } from '@/utils/todo-focus'
import { playModeMeta } from '@/utils/musicPlayMode'
import { formatSpeed, formatTrafficBytes } from '@/utils/traffic-format'
import MusicQueuePanel from '@/components/MusicQueuePanel.vue'

const POLL_MS = 2000
const GB = 1024 ** 3

const appStore = useAppStore()
const navStore = useNavigationStore()
const tabsStore = useTabsStore()
const focusStore = useTodoFocusStore()
const healthStore = useHealthStore()
const player = useMusicPlayerStore()

const showHealthPill = computed(() => !!navStore.findByViewKey('health-overview') && !!healthStore.snapshot)
const healthNext = computed(() => healthStore.nextDue)
const healthPillHint = computed(() => {
  const s = healthStore.snapshot
  if (!s) return ''
  if (s.paused) return '健康提醒已暂停（点击打开健康提醒）'
  if (s.isIdle) return '健康提醒空闲暂停中（点击打开健康提醒）'
  if (!healthNext.value) return '健康提醒（点击管理排程）'
  return `下一项健康提醒：${healthNext.value.task.title}（点击打开健康提醒）`
})

function openHealthPage(): void {
  const node = navStore.findByViewKey('health-overview')
  if (!node) return
  tabsStore.openFromNode(node, navStore.parentOf(node.id)?.label)
}

/** 状态栏播放模式按钮的图标与文案，与播放器条、播放页共用同一映射 */
const modeMeta = computed(() => playModeMeta(player.playMode))
/** 播放模式切换的悬停说明：当前模式 + 行为，点击循环到下一种 */
const modeHint = computed(() => `播放模式：${modeMeta.value.label} · ${modeMeta.value.hint}（点击切换）`)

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

const activeTitle = computed(() => tabsStore.activeTab?.title ?? '未打开任何页面')
const settings = computed<ResourceBarSettings>(() => overview.value?.settings ?? DEFAULT_SETTINGS)
const minimizeLabel = computed(() => (overview.value?.trayAvailable ? '最小化到系统托盘' : '最小化窗口'))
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

function fmtPct(v: number): string {
  return `${Number(v ?? 0).toFixed(1)}%`
}

/** 已用 / 总量，统一按 GB 显示，状态栏高度只有 24px，格式必须紧凑 */
function fmtPair(used: number, total: number): string {
  if (!total || total <= 0) return '—'
  return `${(used / GB).toFixed(2)} / ${(total / GB).toFixed(2)} GB`
}

const cpuText = computed(() => {
  const r = res.value
  return r && r.available && !r.warming ? fmtPct(r.cpuPercent) : '—'
})
const memText = computed(() => {
  const r = res.value
  return r && r.available ? fmtPair(r.memoryBytes, r.totalMemoryBytes) : '—'
})
const vramText = computed(() => {
  const r = res.value
  return r && r.gpuAvailable && r.dedicatedTotalBytes > 0
    ? fmtPair(r.dedicatedUsedBytes, r.dedicatedTotalBytes)
    : '—'
})
const rxText = computed(() => {
  const r = res.value
  return r && r.trafficAvailable && !r.trafficWarming ? formatSpeed(r.rxBytesPerSec) : '—'
})
const txText = computed(() => {
  const r = res.value
  return r && r.trafficAvailable && !r.trafficWarming ? formatSpeed(r.txBytesPerSec) : '—'
})
const trafficHint = computed(() => {
  const r = res.value
  if (!r || !r.trafficAvailable) return '实时流量不可用（点击查看流量监听）'
  const lines = [
    r.primaryAdapter ? `活跃网卡：${r.primaryAdapter}` : `活跃网卡：${r.activeAdapters} 个`,
    `实时下载：${rxText.value} · 实时上传：${txText.value}`,
    `本次累计：↓ ${formatTrafficBytes(r.sessionRxBytes)} / ↑ ${formatTrafficBytes(r.sessionTxBytes)}`,
    '点击打开「流量监听」',
  ]
  return lines.join('\n')
})

function openTrafficPage(): void {
  const node = navStore.findByViewKey('system-traffic')
  if (!node) return
  tabsStore.openFromNode(node, navStore.parentOf(node.id)?.label)
}

// ---------------------------------------------------------------------------
// 进行中摘要：直接读 todo-focus store（侧栏卡片已经在驱动它的 1 秒时钟）
// ---------------------------------------------------------------------------
const focusCount = computed(() => focusStore.sessions.length)
/** 最该被看到的一条：已到点优先，其次最快到期 */
const focusNext = computed(() => focusStore.nextDueSession)
const focusExpired = computed(() => focusNext.value?.progress.expired ?? false)
const focusUrgent = computed(() => focusNext.value?.progress.urgent ?? false)

const focusTimeText = computed(() => {
  const s = focusNext.value
  if (!s) return ''
  return s.progress.expired ? '时间到' : focusRemainText(s.progress.remainSec)
})

/** 悬停时把全部进行中任务列出来，状态栏本身只放一条不占宽度 */
const focusHint = computed(() => {
  const list = focusStore.sessions
  if (!list.length) return ''
  const lines = list.map(
    (s) => `· ${s.task.title}  ${s.progress.expired ? '时间到' : focusRemainText(s.progress.remainSec)}`,
  )
  return `进行中 ${list.length} 个任务（点击打开 TODO）\n${lines.join('\n')}`
})

const focusDotClass = computed(() => {
  if (focusExpired.value) return 'bg-rose-400'
  if (focusUrgent.value) return 'bg-amber-400'
  return 'bg-brand-400'
})

const focusTimeClass = computed(() => {
  if (focusExpired.value) return 'text-rose-300'
  if (focusUrgent.value) return 'text-amber-400'
  return 'text-c-secondary'
})

function openTodoPage(): void {
  const node = navStore.findByViewKey('todo')
  if (!node) return
  tabsStore.openFromNode(node, navStore.parentOf(node.id)?.label)
}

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
      memoryBytes: (13.4 + Math.abs(Math.sin(t / 7)) * 2.6) * GB,
      totalMemoryBytes: 63.85 * GB,
      memoryPercent: 22.8,
      gpuAvailable: true,
      dedicatedUsedBytes: (1.55 + Math.abs(Math.sin(t / 5)) * 0.6) * GB,
      dedicatedTotalBytes: 16 * GB,
      vramPercent: 11.6,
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
    class="no-select flex h-[26px] shrink-0 items-center justify-between border-t border-c-border-soft bg-c-surface px-3 text-[11px] text-c-muted"
  >
    <div class="flex min-w-0 items-center gap-3">
      <span class="flex shrink-0 items-center gap-1.5">
        <span
          class="h-1.5 w-1.5 rounded-full"
          :class="appStore.previewMode ? 'bg-brand-400' : 'bg-emerald-500'"
        />
        {{ appStore.previewMode ? '浏览器预览模式' : 'Go 后端已连接' }}
      </span>
      <span class="hidden text-c-divider sm:inline">|</span>
      <span class="hidden truncate sm:inline">当前视图：{{ activeTitle }}</span>
      <span class="hidden text-c-divider lg:inline">|</span>
      <span class="hidden shrink-0 lg:inline">已打开 {{ tabsStore.tabs.length }} 个选项卡</span>

      <!-- 进行中摘要：计数 + 最该关注的一条 + 倒计时，点击进 TODO 页 -->
      <template v-if="focusCount">
        <span class="text-c-divider">|</span>
        <button
          type="button"
          class="flex min-w-0 items-center gap-1.5 rounded px-1 py-0.5 transition hover:bg-c-fill"
          :title="focusHint"
          @click="openTodoPage"
        >
          <span class="h-1.5 w-1.5 shrink-0 rounded-full" :class="focusDotClass" />
          <span class="shrink-0" :class="focusExpired ? 'text-rose-300' : 'text-c-muted'">
            进行中 {{ focusCount }}
          </span>
          <span v-if="focusNext" class="hidden min-w-0 max-w-[140px] truncate text-c-secondary sm:inline">
            {{ focusNext?.task.title }}
          </span>
          <span v-if="focusNext" class="shrink-0 font-mono tabular-nums" :class="focusTimeClass">
            {{ focusTimeText }}
          </span>
        </button>
      </template>

      <!-- 健康提醒迷你倒计时：模块启用时展示下一项最近提醒，点击直达健康提醒页 -->
      <template v-if="showHealthPill">
        <span class="hidden text-c-divider md:inline">|</span>
        <button
          type="button"
          class="hidden min-w-0 items-center gap-1.5 rounded px-1 py-0.5 transition hover:bg-c-fill md:flex"
          :title="healthPillHint"
          @click="openHealthPage"
        >
          <span
            class="h-1.5 w-1.5 shrink-0 rounded-full"
            :class="healthStore.snapshot?.paused ? 'bg-amber-400' : 'bg-emerald-500'"
          />
          <span class="shrink-0 text-c-muted">
            {{ healthStore.snapshot?.paused ? '健康已暂停' : healthNext ? healthNext.task.title : '健康守护' }}
          </span>
          <span
            v-if="healthNext && !healthStore.snapshot?.paused"
            class="shrink-0 font-mono tabular-nums text-c-secondary"
          >
            {{ formatHealthCountdown(healthNext.runtime.remainingSec) }}
          </span>
        </button>
      </template>
    </div>

    <div class="flex shrink-0 items-center gap-2.5">
      <template v-if="overview">
        <span v-if="settings.showCpu" class="whitespace-nowrap font-mono tabular-nums">
          <span class="text-c-placeholder">CPU</span>
          <span class="ml-1 font-medium text-brand-400">{{ cpuText }}</span>
        </span>
        <span v-if="settings.showMemory" class="whitespace-nowrap font-mono tabular-nums">
          <span class="text-c-placeholder">内存</span>
          <span class="ml-1 font-medium text-sky-300">{{ memText }}</span>
        </span>
        <span v-if="settings.showVram" class="whitespace-nowrap font-mono tabular-nums">
          <span class="text-c-placeholder">显存</span>
          <span class="ml-1 font-medium text-violet-300">{{ vramText }}</span>
        </span>
        <button
          v-if="settings.showTraffic"
          type="button"
          class="inline-flex items-center gap-1.5 whitespace-nowrap rounded px-1 py-0.5 font-mono tabular-nums transition hover:bg-c-fill"
          :title="trafficHint"
          @click="openTrafficPage"
        >
          <span class="text-c-placeholder">流量</span>
          <span class="font-medium text-emerald-400">↓{{ rxText }}</span>
          <span class="font-medium text-rose-400">↑{{ txText }}</span>
        </button>
        <span v-if="hasValues" class="text-c-divider">|</span>
      </template>

      <!-- 音乐快捷控制：模式切换 + 队列入口，与底部播放器条、播放页共用同一份 store -->
      <span class="text-c-divider" aria-hidden="true">|</span>
      <el-tooltip :content="modeHint" placement="top" :show-after="300">
        <button
          type="button"
          class="sb-music-btn relative grid h-4 w-4 place-items-center rounded text-c-muted transition hover:bg-c-fill hover:text-c-strong"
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
            class="grid h-4 w-4 place-items-center rounded text-c-muted transition hover:bg-c-fill hover:text-c-strong"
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
          class="sb-bar-toggle relative grid h-4 w-4 place-items-center rounded text-c-muted transition hover:bg-c-fill hover:text-c-strong"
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
          class="grid h-4 w-4 place-items-center rounded text-c-muted transition hover:bg-c-fill hover:text-c-strong"
          :aria-label="minimizeLabel"
          @click="onMinimize"
        >
          <el-icon :size="12"><Minus /></el-icon>
        </button>
      </el-tooltip>

      <el-tooltip :content="quitTooltip" placement="top" :show-after="300">
        <button
          type="button"
          class="grid h-4 w-4 place-items-center rounded text-c-muted transition hover:bg-c-fill hover:text-rose-400"
          :aria-label="quitTooltip"
          @click="onQuit"
        >
          <el-icon :size="12"><SwitchButton /></el-icon>
        </button>
      </el-tooltip>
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
/* 音乐模式按钮：非顺序模式用当前封面取色高亮，与播放器条、播放页保持一致 */
.sb-music-btn.is-active {
  color: var(--music-accent);
}
/* 单曲循环的「1」角标，状态栏图标仅 16px，角标需足够小 */
.sb-mode-one {
  position: absolute;
  right: 0;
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
  right: 1px;
  left: 1px;
  height: 1px;
  background: currentColor;
  transform: rotate(-45deg);
}
</style>

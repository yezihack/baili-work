<script setup lang="ts">
/**
 * 全局状态栏：位于 MainLayout 底部，切换任何页面都不销毁。
 *
 * 资源数值来自 Go 侧 GetResourceOverview()（后台 2 秒采样缓存），因此窗口
 * 最小化 / 隐藏到托盘回来后能立刻接上；设置也随同一次返回，设置页保存后
 * 最多 2 秒自动生效，不需要额外的事件广播。
 *
 * 浏览器预览模式（无 Wails 运行时）用样例数据渲染，方便验证布局与开关。
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { Minus } from '@element-plus/icons-vue'

import { fetchResourceOverview, isWailsRuntime, minimizeToTray } from '@/api/backend'
import type { ResourceBarSettings, ResourceOverview } from '@/types/settings'
import type { DashboardResources } from '@/types/dashboard'
import { useAppStore } from '@/stores/app'
import { useNavigationStore } from '@/stores/navigation'
import { useTabsStore } from '@/stores/tabs'

const POLL_MS = 2000
const GB = 1024 ** 3

const appStore = useAppStore()
const navStore = useNavigationStore()
const tabsStore = useTabsStore()

const previewMode = !isWailsRuntime()
const overview = ref<ResourceOverview | null>(null)
let timer: number | undefined
let inFlight = false

const DEFAULT_SETTINGS: ResourceBarSettings = {
  showCpu: true,
  showMemory: true,
  showVram: true,
  showMinimize: true,
  taskbarMetric: '',
}

const activeTitle = computed(() => tabsStore.activeTab?.title ?? '未打开任何页面')
const settings = computed<ResourceBarSettings>(() => overview.value?.settings ?? DEFAULT_SETTINGS)
const res = computed<DashboardResources | null>(() => overview.value?.resources ?? null)
const hasValues = computed(
  () => settings.value.showCpu || settings.value.showMemory || settings.value.showVram,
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
    },
    settings: { ...DEFAULT_SETTINGS },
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

onMounted(() => {
  void tick()
  timer = window.setInterval(() => void tick(), POLL_MS)
})
onBeforeUnmount(() => {
  if (timer) window.clearInterval(timer)
})
</script>

<template>
  <footer
    class="no-select flex h-6 shrink-0 items-center justify-between border-t border-c-border-soft bg-c-surface px-3 text-[11px] text-c-muted"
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
    </div>

    <div class="flex shrink-0 items-center gap-2.5">
      <template v-if="overview">
        <span v-if="settings.showCpu" class="whitespace-nowrap font-mono">
          <span class="text-c-placeholder">CPU</span>
          <span class="ml-1 font-semibold text-amber-400">{{ cpuText }}</span>
        </span>
        <span v-if="settings.showMemory" class="whitespace-nowrap font-mono">
          <span class="text-c-placeholder">内存</span>
          <span class="ml-1 font-semibold text-sky-300">{{ memText }}</span>
        </span>
        <span v-if="settings.showVram" class="whitespace-nowrap font-mono">
          <span class="text-c-placeholder">显存</span>
          <span class="ml-1 font-semibold text-violet-300">{{ vramText }}</span>
        </span>
        <span v-if="hasValues" class="text-c-divider">|</span>
      </template>

      <el-tooltip
        v-if="settings.showMinimize"
        content="最小化到系统托盘"
        placement="top"
        :show-after="300"
      >
        <button
          type="button"
          class="grid h-4 w-4 place-items-center rounded text-c-muted transition hover:bg-c-fill hover:text-c-strong"
          aria-label="最小化到系统托盘"
          @click="onMinimize"
        >
          <el-icon :size="12"><Minus /></el-icon>
        </button>
      </el-tooltip>

      <span class="hidden text-c-divider xl:inline">|</span>
      <span class="hidden xl:inline">导航：{{ navStore.groupCount }} 组 / {{ navStore.pageCount }} 页</span>
      <span class="hidden text-c-divider xl:inline">|</span>
      <span class="hidden xl:inline">Go {{ appStore.runtime.go }}</span>
      <span class="hidden text-c-divider xl:inline">|</span>
      <span class="hidden xl:inline">{{ appStore.runtime.platform }}</span>
      <span class="hidden text-c-divider xl:inline">|</span>
      <span class="font-mono text-c-secondary">v{{ appStore.runtime.version }}</span>
    </div>
  </footer>
</template>

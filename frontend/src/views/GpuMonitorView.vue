<script setup lang="ts">
/**
 * GPU 监控。
 *
 * 数据链路：Go 侧 internal/gpu 用 WDDM 性能计数器（GPU Engine / Adapter
 * Memory / Process Memory）采集使用率与显存，用 nvidia-smi 补温度/功耗/风扇；
 * 前端每秒轮询一次，服务端自带 800ms 节流。
 *
 * 只在打开本页面时轮询，离开即停 —— GPU 采样不该在后台常驻。
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'

import { useTabActive } from '@/composables/useTabActive'
import GpuChart from '@/components/baili-work/GpuChart.vue'
import GpuMonitorDrawer from '@/components/baili-work/GpuMonitorDrawer.vue'
import { fetchGpuSnapshot, isWailsRuntime, killGpuProcess, logger } from '@/api/backend'
import { getDateLocale, useI18n } from '@/i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { GpuChartSpec, GpuPoint, GpuProcess, GpuSnapshot } from '@/types/gpu'
import { useChartColors } from '@/utils/chartColors'

const POLL_MS = 1000

const { t } = useI18n()
const colors = useChartColors()

const snapshot = ref<GpuSnapshot | null>(null)
const error = ref('')
const previewBlocked = ref(false)
const displayError = computed(() => (previewBlocked.value ? t('tools.gpu.previewError') : error.value))
const paused = ref(false)
const keyword = ref('')
const onlyActive = ref(false)

let disposed = false
let timer: number | undefined

const device = computed(() => snapshot.value?.device ?? null)
const current = computed<GpuPoint | null>(() => snapshot.value?.current ?? null)
const history = computed<GpuPoint[]>(() => snapshot.value?.history ?? [])
const windowSec = computed(() => snapshot.value?.windowSec || 60)
const processes = computed<GpuProcess[]>(() => snapshot.value?.processes ?? [])
/** GPU 计数器是否可用：拿不到专用显存总量时，显存相关图表按「不可用」降级 */
const gpuReady = computed(() => (device.value?.dedicatedTotalBytes ?? 0) > 0)

/** 字节数转可读文案 */
function fmtBytes(v: number): string {
  if (!v || v <= 0) return '0'
  const gb = v / 1024 ** 3
  if (gb >= 1) return `${gb.toFixed(2)} GB`
  const mb = v / 1024 ** 2
  if (mb >= 1) return `${mb.toFixed(0)} MB`
  return `${Math.round(v / 1024)} KB`
}

/**
 * 判断某个指标是否真的有数据。
 *
 * 读不到的指标（无传感器的风扇、非 NVIDIA 卡的温度）会一直是 0，
 * 这时候把整张卡片隐藏，比留一条贴底的直线更诚实。
 */
function hasSignal(pick: (p: GpuPoint) => number): boolean {
  const h = history.value
  if (h.length === 0) {
    const c = current.value
    return c ? pick(c) > 0 : false
  }
  return h.some((p) => pick(p) > 0)
}

/** 按可用指标动态生成图表卡片 */
const chartSpecs = computed<GpuChartSpec[]>(() => {
  const dev = device.value
  const cur = current.value
  if (!dev || !cur) return []

  const list: GpuChartSpec[] = [
    {
      key: 'gpu',
      title: t('tools.gpu.metricUtil'),
      color: colors.value.brand,
      max: 100,
      maxLabel: '',
      valueText: `${cur.gpuPercent.toFixed(1)}%`,
      pick: (p) => p.gpuPercent,
      format: (v) => `${v.toFixed(1)}%`,
    },
    {
      key: 'dedicated',
      title: t('tools.gpu.metricDedicated'),
      color: colors.value.sky,
      max: dev.dedicatedTotalBytes,
      maxLabel: dev.dedicatedTotalBytes > 0 ? `/ ${fmtBytes(dev.dedicatedTotalBytes)}` : '',
      valueText: fmtBytes(cur.dedicatedUsedBytes),
      pick: (p) => p.dedicatedUsedBytes,
      format: fmtBytes,
    },
    {
      key: 'shared',
      title: t('tools.gpu.metricShared'),
      color: colors.value.cyan,
      max: dev.sharedTotalBytes,
      maxLabel: dev.sharedTotalBytes > 0 ? `/ ${fmtBytes(dev.sharedTotalBytes)}` : '',
      valueText: fmtBytes(cur.sharedUsedBytes),
      pick: (p) => p.sharedUsedBytes,
      format: fmtBytes,
    },
    {
      key: 'power',
      title: t('tools.gpu.metricPower'),
      color: colors.value.violet,
      max: cur.powerLimitW > 0 ? cur.powerLimitW : 0,
      maxLabel: cur.powerLimitW > 0 ? `/ ${cur.powerLimitW.toFixed(0)} W` : '',
      valueText: cur.powerW > 0 ? `${cur.powerW.toFixed(1)} W` : '—',
      pick: (p) => p.powerW,
      format: (v) => `${v.toFixed(1)} W`,
    },
    {
      key: 'temp',
      title: t('tools.gpu.metricTemp'),
      color: colors.value.rose,
      max: 100,
      maxLabel: '/ 100 °C',
      valueText: cur.tempC > 0 ? `${cur.tempC.toFixed(0)} °C` : '—',
      pick: (p) => p.tempC,
      format: (v) => `${v.toFixed(0)} °C`,
    },
    {
      key: 'fan',
      title: t('tools.gpu.metricFan'),
      color: colors.value.emerald,
      max: 100,
      maxLabel: '/ 100 %',
      valueText: `${cur.fanPercent.toFixed(0)} %`,
      pick: (p) => p.fanPercent,
      format: (v) => `${v.toFixed(0)} %`,
    },
  ]

  // 温度 / 功耗 / 风扇读不到就整张隐藏
  return list.filter((spec) => {
    if (spec.key === 'temp') return hasSignal((p) => p.tempC)
    if (spec.key === 'power') return hasSignal((p) => p.powerW)
    if (spec.key === 'fan') return hasSignal((p) => p.fanPercent)
    return true
  })
})

/** 进程过滤：关键字 + 「只看有 GPU 活动」 */
const filteredProcesses = computed<GpuProcess[]>(() => {
  const kw = keyword.value.trim().toLowerCase()
  return processes.value.filter((p) => {
    if (onlyActive.value && p.gpuPercent < 0.1) return false
    if (!kw) return true
    return p.name.toLowerCase().includes(kw) || String(p.pid).includes(kw)
  })
})

const sampledAtText = computed(() => {
  const raw = snapshot.value?.sampledAt
  if (!raw) return '—'
  const d = new Date(raw)
  if (Number.isNaN(d.getTime())) return raw
  return d.toLocaleTimeString(getDateLocale(), { hour12: false })
})

/** 进程 GPU% 的条宽：按 100% 绝对比例，绝不让 7% 看起来像 90% */
function barWidth(p: GpuProcess): string {
  // 留 3% 的可见下限，避免低占用进程完全看不见
  return `${Math.max(3, Math.min(100, p.gpuPercent)).toFixed(1)}%`
}

async function tick(): Promise<void> {
  try {
    const snap = await fetchGpuSnapshot()
    snapshot.value = snap
    error.value = ''
    if (snap.message) logger.warn('GPU 采集提示', snap.message)
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
    logger.error('采集 GPU 指标失败', error.value)
  }
}

const rootRef = ref<HTMLElement | null>(null)

/**
 * 页面当前是否真的可见。
 *
 * 内容区用 v-show 切换选项卡（组件不销毁），所以不能只依赖 onBeforeUnmount：
 * 切到别的选项卡后必须停掉轮询，否则 GPU 采集会在后台一直跑。
 * v-show 走 display:none，此时 offsetParent 为 null。
 */
const tabActive = useTabActive((active) => {
  if (disposed) return
  if (active) {
    startPolling()
  } else if (timer) {
    window.clearTimeout(timer)
    timer = undefined
  }
})

function isVisible(): boolean {
  if (!tabActive.value) return false
  if (document.visibilityState === 'hidden') return false
  return rootRef.value !== null && rootRef.value.offsetParent !== null
}

function startPolling(): void {
  if (disposed || timer) return
  if (isWailsRuntime()) {
    void loop()
  } else if (import.meta.env.DEV) {
    void startPreviewLoop()
  }
}

/**
 * 轮询主循环。
 *
 * 用 setTimeout 链而不是 setInterval：上一次请求还没回来时不会叠加新的请求，
 * 采样本身要 100-180 ms，抖动也不会堆积；标签失活时自动暂停。
 */
async function loop(): Promise<void> {
  timer = undefined
  if (disposed || !tabActive.value) return
  if (!paused.value && isVisible()) await tick()
  if (disposed || !tabActive.value) return
  timer = window.setTimeout(loop, POLL_MS)
}

function togglePause(): void {
  paused.value = !paused.value
}

/**
 * 正在结束中的进程 PID；用于按钮 loading 与禁用其它行的关闭操作，避免并发误杀。
 */
const killingPid = ref<number | null>(null)

/** 点击「关闭进程」：先二次确认，避免误杀占用 GPU 的程序。 */
async function confirmKill(p: GpuProcess): Promise<void> {
  if (killingPid.value !== null) return
  try {
    await ElMessageBox.confirm(
      t('tools.gpu.killConfirmMsg', { name: p.name, pid: p.pid }),
      t('tools.gpu.killConfirmTitle'),
      {
        type: 'warning',
        confirmButtonText: t('tools.gpu.killConfirmBtn'),
        cancelButtonText: t('common.cancel'),
        confirmButtonClass: 'el-button--danger',
      },
    )
  } catch {
    return // 用户取消
  }
  await doKill(p.pid)
}

/** 实际调用后端结束进程，并就地刷新一次快照。 */
async function doKill(pid: number): Promise<void> {
  killingPid.value = pid
  try {
    const res = await killGpuProcess(pid)
    if (res.killed) {
      ElMessage.success(t('tools.gpu.killSuccess', { pid, message: res.message }))
    } else {
      ElMessage.warning(res.message || t('tools.gpu.killNotEnded', { pid }))
    }
    // 立即拉一次，让进程表尽快反映变化（下一轮轮询也会再更新）
    await tick()
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : String(err))
  } finally {
    killingPid.value = null
  }
}

// ---------------------------------------------------------------------------
// 监控抽屉：按 PID 跟踪该进程的 GPU / 显存 / CPU / 内存趋势
// ---------------------------------------------------------------------------

const monitorOpen = ref(false)
const monitorPid = ref(0)
const monitorName = ref('')

/** 打开监控抽屉；与「关闭进程」互不影响，进程被结束后抽屉会显示「进程已退出」 */
function openMonitor(row: GpuProcess): void {
  monitorPid.value = row.pid
  monitorName.value = row.name
  monitorOpen.value = true
}

/** 浏览器预览下的数据循环，只在 DEV 分支调用 */
async function startPreviewLoop(): Promise<void> {
  const { previewGpuSnapshot } = await import('@/api/preview-gpu')
  const run = (): void => {
    timer = undefined
    if (disposed || !tabActive.value) return
    if (isVisible()) snapshot.value = previewGpuSnapshot()
    if (disposed || !tabActive.value) return
    timer = window.setTimeout(run, POLL_MS)
  }
  run()
}

// 进程表需要确定高度才能固定表头，跟随容器尺寸调整（与端口页同一套做法）
const tableWrapRef = ref<HTMLElement | null>(null)
const tableHeight = ref(240)
let observer: ResizeObserver | null = null
let heightRaf: number | null = null

function syncHeight(): void {
  if (!tableWrapRef.value) return
  tableHeight.value = Math.max(140, tableWrapRef.value.clientHeight)
}

function scheduleSyncHeight(): void {
  if (heightRaf !== null) return
  heightRaf = window.requestAnimationFrame(() => {
    heightRaf = null
    syncHeight()
  })
}

onMounted(() => {
  // DEV 预览可用 ?monitor=<pid> 直接展开监控抽屉，便于单独调试版式。
  // 生产构建的 import.meta.env.DEV 为 false，这段不会进入桌面应用产物。
  if (import.meta.env.DEV && !isWailsRuntime()) {
    const monitor = new URLSearchParams(window.location.search).get('monitor')
    if (monitor) {
      monitorPid.value = Number(monitor) || 0
      monitorName.value = `PID ${monitor}`
      monitorOpen.value = true
    }
  }

  syncHeight()
  if (typeof ResizeObserver !== 'undefined' && tableWrapRef.value) {
    observer = new ResizeObserver(scheduleSyncHeight)
    observer.observe(tableWrapRef.value)
  }
  window.addEventListener('resize', scheduleSyncHeight)

  if (isWailsRuntime() || import.meta.env.DEV) {
    startPolling()
    return
  }
  previewBlocked.value = true
})

onBeforeUnmount(() => {
  disposed = true
  if (timer) window.clearTimeout(timer)
  if (heightRaf !== null) window.cancelAnimationFrame(heightRaf)
  heightRaf = null
  observer?.disconnect()
  observer = null
  window.removeEventListener('resize', scheduleSyncHeight)
})
</script>

<template>
  <div ref="rootRef" class="flex h-full min-h-0 flex-col">
    <!-- 顶部：显卡信息 + 采样状态 -->
    <header class="shrink-0 border-b border-c-border-soft bg-c-surface px-6 py-3.5">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="min-w-0">
          <div class="flex items-center gap-2">
            <h1 class="truncate text-base font-semibold text-c-strong">
              {{ device?.name || t('tools.gpu.title') }}
            </h1>
            <el-tag v-if="device?.vendor" size="small" effect="plain" type="info">
              {{ device.vendor }}
            </el-tag>
            <el-tag v-if="paused" size="small" effect="light" type="warning">{{ t('tools.common.paused') }}</el-tag>
          </div>
          <p class="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-c-muted">
            <span>
              {{ t('tools.gpu.sampledAt') }} <span class="font-medium text-c-secondary">{{ sampledAtText }}</span>
              <template v-if="snapshot && snapshot.elapsedMs > 0">
                {{ ' ' }}{{ t('tools.ports.elapsed', { ms: snapshot.elapsedMs }) }}
              </template>
            </span>
            <span v-if="history.length">{{ t('tools.gpu.samplesCount', { count: history.length }) }}</span>
            <span>{{ t('tools.gpu.windowSec', { sec: windowSec }) }}</span>
          </p>
        </div>

        <div class="flex shrink-0 items-center gap-2">
          <el-button size="small" :type="paused ? 'primary' : 'default'" @click="togglePause">
            <el-icon class="mr-1">
              <VideoPause v-if="!paused" />
              <VideoPlay v-else />
            </el-icon>
            {{ paused ? t('tools.common.resume') : t('tools.common.pause') }}
          </el-button>
        </div>
      </div>
    </header>

    <!-- 主体 -->
    <div class="flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto px-6 py-4">
      <el-alert v-if="displayError" type="error" :closable="false" :title="displayError" />

      <!-- 图表区：按可用指标动态出卡片 -->
      <div
        v-if="chartSpecs.length"
        class="grid shrink-0 grid-cols-2 gap-3"
        :style="{
          gridAutoRows: 'minmax(112px, 1fr)',
          height: `${Math.ceil(chartSpecs.length / 2) * 118}px`,
        }"
      >
        <section
          v-for="spec in chartSpecs"
          :key="spec.key"
          class="wb-panel flex min-h-0 flex-col px-3 pb-1 pt-2.5"
        >
          <div class="flex shrink-0 items-baseline justify-between gap-2">
            <span class="text-[11.5px] font-medium tracking-wide text-c-muted">
              {{ spec.title }}
            </span>
            <span class="truncate font-mono text-[12.5px] font-semibold" :style="{ color: spec.color }">
              {{ spec.valueText }}
              <span v-if="spec.maxLabel" class="ml-0.5 text-[10.5px] font-normal text-c-placeholder">
                {{ spec.maxLabel }}
              </span>
            </span>
          </div>
          <div class="min-h-0 flex-1">
            <GpuChart
              :points="history"
              :window-sec="windowSec"
              :color="spec.color"
              :max="spec.max"
              :pick="spec.pick"
              :format="spec.format"
            />
          </div>
        </section>
      </div>

      <div v-else class="wb-panel flex h-40 items-center justify-center text-sm text-c-placeholder">
        {{ t('tools.common.waitingFirstGpu') }}
      </div>

      <!-- 进程占用 -->
      <section class="wb-panel flex min-h-[240px] flex-1 flex-col">
        <div class="flex shrink-0 flex-wrap items-center gap-2 border-b border-c-border-soft px-4 py-2.5">
          <h2 class="wb-section-title">{{ t('tools.gpu.processSection') }}</h2>
          <span class="text-[11px] text-c-placeholder">
            {{ t('tools.gpu.processCount', { filtered: filteredProcesses.length, total: processes.length }) }}
          </span>

          <div class="ml-auto flex items-center gap-2">
            <el-switch v-model="onlyActive" size="small" :active-text="t('tools.gpu.onlyActive')" />
            <el-input
              v-model="keyword"
              size="small"
              :placeholder="t('tools.gpu.searchPlaceholder')"
              clearable
              class="!w-52"
            >
              <template #prefix>
                <el-icon><Search /></el-icon>
              </template>
            </el-input>
          </div>
        </div>

        <div ref="tableWrapRef" class="min-h-0 flex-1 px-1 pb-1">
          <el-table
            :data="filteredProcesses"
            :height="tableHeight"
            size="small"
            stripe
            :empty-text="t('tools.gpu.emptyProcesses')"
            class="wb-gpu-process-table"
            @row-click="openMonitor"
          >
            <el-table-column prop="name" :label="t('tools.gpu.colProcess')" min-width="200" sortable>
              <template #default="{ row }">
                <div class="flex min-w-0 items-center gap-1.5">
                  <span class="shrink-0 text-[12.5px] text-c-text">{{ row.name }}</span>
                  <el-tag
                    v-if="monitorOpen && row.pid === monitorPid"
                    size="small"
                    effect="light"
                    type="success"
                    class="shrink-0"
                  >{{ t('tools.gpu.monitoringTag') }}</el-tag>
                </div>
              </template>
            </el-table-column>

            <el-table-column prop="pid" :label="t('tools.ports.colPid')" width="90" sortable>
              <template #default="{ row }">
                <span class="font-mono text-[12px] text-c-muted">{{ row.pid }}</span>
              </template>
            </el-table-column>

            <el-table-column prop="gpuPercent" :label="t('tools.gpu.metricUtil')" width="180" sortable>
              <template #default="{ row }">
                <div class="flex items-center gap-2">
                  <div class="h-1.5 w-24 shrink-0 overflow-hidden rounded-full bg-c-fill">
                    <div
                      class="h-full rounded-full transition-[width] duration-500"
                      :style="{ width: barWidth(row), background: colors.brand }"
                    />
                  </div>
                  <span class="w-12 shrink-0 font-mono text-[12px] text-c-secondary">
                    {{ row.gpuPercent.toFixed(1) }}%
                  </span>
                </div>
              </template>
            </el-table-column>

            <el-table-column prop="dedicatedUsedBytes" :label="t('tools.gpu.metricDedicated')" width="136" sortable>
              <template #default="{ row }">
                <span class="font-mono text-[12px] text-sky-300/90">
                  {{ fmtBytes(row.dedicatedUsedBytes) }}
                </span>
              </template>
            </el-table-column>

            <el-table-column prop="sharedUsedBytes" :label="t('tools.gpu.metricShared')" width="136" sortable>
              <template #default="{ row }">
                <span class="font-mono text-[12px] text-c-muted">
                  {{ fmtBytes(row.sharedUsedBytes) }}
                </span>
              </template>
            </el-table-column>

            <el-table-column :label="t('tools.common.actions')" width="200" fixed="right">
              <template #default="{ row }">
                <div class="flex items-center gap-1.5">
                  <el-button size="small" type="success" plain @click.stop="openMonitor(row)">
                    {{ t('tools.gpu.monitorBtn') }}
                  </el-button>
                  <el-button
                    size="small"
                    type="danger"
                    plain
                    :loading="killingPid === row.pid"
                    :disabled="killingPid !== null"
                    @click.stop="confirmKill(row)"
                  >
                    {{ t('tools.gpu.killBtn') }}
                  </el-button>
                </div>
              </template>
            </el-table-column>
          </el-table>
        </div>
      </section>
    </div>

    <!-- 监控抽屉：进度条 + 多指标折线，关闭即暂停（历史按 PID 保留到应用退出） -->
    <GpuMonitorDrawer
      :open="monitorOpen"
      :pid="monitorPid"
      :name="monitorName"
      :device="device"
      :capabilities="snapshot?.capabilities ?? null"
      :gpu-ready="gpuReady"
      @close="monitorOpen = false"
    />
  </div>
</template>

<style scoped>
/* 进程行整体可点击：点任意位置即打开该进程的监控抽屉 */
.wb-gpu-process-table :deep(.el-table__row) {
  cursor: pointer;
}
</style>

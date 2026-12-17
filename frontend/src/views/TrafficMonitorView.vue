<script setup lang="ts">
/**
 * 流量监听（系统工具 → 流量监听）。
 *
 * 数据链路：
 *   - Go 侧 internal/traffic 走 Windows 原生 iphlpapi.dll GetIfTable2Ex（64 位字节计数），
 *     默认汇总活跃物理网卡并自动剔除虚拟/VPN/回环网卡防双计；同时按需通过
 *     GetExtendedTcpTable(TCP_TABLE_OWNER_PID_ALL) 采集活跃 TCP 连接与进程归属。
 *   - 页面活跃时按 1 秒轮询（TCP 连接每 2 秒同步一次以进一步降低开销），切走标签页即停；
 *     后台状态栏 2 秒采样循环持续向同一份历史环形缓冲供数，切回页面曲线不断档。
 */
import { computed, onBeforeUnmount, onMounted, ref, shallowRef, watch } from 'vue'
import { ElMessage } from 'element-plus'

import { useTabActive } from '@/composables/useTabActive'
import TrafficChart from '@/components/baili-work/TrafficChart.vue'
import {
  fetchTrafficSnapshot,
  isWailsRuntime,
  logger,
  resetTrafficSession,
} from '@/api/backend'
import type {
  ProcessConnectionSummary,
  TrafficAdapter,
  TrafficConnection,
  TrafficPoint,
  TrafficSnapshot,
} from '@/types/traffic'
import {
  formatLinkSpeed,
  formatSessionDuration,
  formatSpeed,
  formatTrafficBytes,
} from '@/utils/traffic-format'

const POLL_MS = 1000

const WINDOW_OPTIONS = [
  { label: '60 秒', value: 60 },
  { label: '5 分钟', value: 300 },
  { label: '15 分钟', value: 900 },
] as const

const snapshot = shallowRef<TrafficSnapshot | null>(null)
const error = ref('')
const paused = ref(false)
const resetting = ref(false)
const scope = ref('physical')
const windowSec = ref(60)
const showRx = ref(true)
const showTx = ref(true)

// 下半区面板状态
const activePanel = ref<'adapters' | 'connections'>('adapters')
const showVirtualAdapters = ref(false)
const adapterKeyword = ref('')
const connGroupByProcess = ref(true)
const onlyEstablished = ref(true)
const connKeyword = ref('')

let disposed = false
let timer: number | undefined
let pollSeq = 0
let lastConns: TrafficConnection[] = []
let lastProcConns: ProcessConnectionSummary[] = []
let lastEstablished = 0
let lastTotalConn = 0

const adapters = computed<TrafficAdapter[]>(() => snapshot.value?.adapters ?? [])
const history = computed<TrafficPoint[]>(() => snapshot.value?.history ?? [])
const connections = computed<TrafficConnection[]>(() => snapshot.value?.connections ?? [])
const processConnections = computed<ProcessConnectionSummary[]>(
  () => snapshot.value?.processConnections ?? [],
)

const scopeOptions = computed(() => {
  const base = [
    { label: '活跃物理网卡汇总（自动去重）', value: 'physical', meta: '' },
    { label: '全部活跃网卡汇总（含虚拟/VPN）', value: 'all', meta: '' },
  ]
  const activeList = adapters.value
    .filter((a) => a.up || a.id === scope.value)
    .map((a) => ({
      label: a.alias || a.description || a.id,
      value: a.id,
      meta: `${a.kindLabel}${a.linkSpeedBps > 0 ? ' · ' + formatLinkSpeed(a.linkSpeedBps) : ''}`,
    }))
  return [...base, ...activeList]
})

const sampledAtText = computed(() => {
  const raw = snapshot.value?.sampledAt
  if (!raw) return '—'
  const d = new Date(raw)
  if (Number.isNaN(d.getTime())) return raw
  return d.toLocaleTimeString('zh-CN', { hour12: false })
})

const sessionDurationText = computed(() => {
  const raw = snapshot.value?.startedAt
  if (!raw) return '—'
  const start = new Date(raw).getTime()
  if (Number.isNaN(start)) return '—'
  return formatSessionDuration((Date.now() - start) / 1000)
})

const rxRatioPct = computed(() => {
  const s = snapshot.value
  if (!s) return 0
  const capBps = s.linkSpeedBps > 0 ? s.linkSpeedBps : 100_000_000
  return Math.max(0, Math.min(100, ((s.rxBytesPerSec * 8) / capBps) * 100))
})

const txRatioPct = computed(() => {
  const s = snapshot.value
  if (!s) return 0
  const capBps = s.linkSpeedBps > 0 ? s.linkSpeedBps : 100_000_000
  return Math.max(0, Math.min(100, ((s.txBytesPerSec * 8) / capBps) * 100))
})

const filteredAdapters = computed<TrafficAdapter[]>(() => {
  const kw = adapterKeyword.value.trim().toLowerCase()
  return adapters.value.filter((a) => {
    if (!showVirtualAdapters.value) {
      const keep = a.kind === 'physical' || a.included || a.id === scope.value
      if (!keep) return false
    }
    if (!kw) return true
    return (
      a.alias.toLowerCase().includes(kw) ||
      a.description.toLowerCase().includes(kw) ||
      a.mac.toLowerCase().includes(kw) ||
      a.ipv4.some((ip) => ip.includes(kw)) ||
      a.ipv6.some((ip) => ip.toLowerCase().includes(kw))
    )
  })
})

const filteredProcConns = computed<ProcessConnectionSummary[]>(() => {
  const kw = connKeyword.value.trim().toLowerCase()
  return processConnections.value.filter((p) => {
    if (onlyEstablished.value && p.established <= 0) return false
    if (!kw) return true
    return (
      p.process.toLowerCase().includes(kw) ||
      p.pids.some((pid) => String(pid).includes(kw)) ||
      p.sampleRemotes.some((r) => r.toLowerCase().includes(kw))
    )
  })
})

const filteredConns = computed<TrafficConnection[]>(() => {
  const kw = connKeyword.value.trim().toLowerCase()
  return connections.value.filter((c) => {
    if (onlyEstablished.value && c.state !== 'ESTABLISHED') return false
    if (!kw) return true
    return (
      (c.process || '').toLowerCase().includes(kw) ||
      String(c.pid).includes(kw) ||
      c.localAddr.toLowerCase().includes(kw) ||
      String(c.localPort).includes(kw) ||
      c.remoteAddr.toLowerCase().includes(kw) ||
      String(c.remotePort).includes(kw) ||
      c.state.toLowerCase().includes(kw)
    )
  })
})

function stateTagType(state: string): 'success' | 'warning' | 'info' | 'danger' {
  if (state === 'ESTABLISHED') return 'success'
  if (state === 'SYN_SENT' || state === 'SYN_RCVD') return 'warning'
  if (state === 'CLOSE_WAIT' || state === 'FIN_WAIT1' || state === 'FIN_WAIT2') return 'danger'
  return 'info'
}

function adapterKindTagType(kind: string): 'primary' | 'warning' | 'info' {
  if (kind === 'physical') return 'primary'
  if (kind === 'virtual') return 'warning'
  return 'info'
}

function fmtEndpoint(addr: string, port: number): string {
  if (!addr) return '—'
  return addr.includes(':') ? `[${addr}]:${port}` : `${addr}:${port}`
}

function selectAdapterScope(id: string): void {
  scope.value = scope.value === id ? 'physical' : id
}

async function tick(forceConnections = false): Promise<void> {
  // 活跃 TCP 连接每 2 轮（2 秒）采一次即可，避免每秒枚举进程表
  const includeConns = forceConnections || pollSeq % 2 === 0
  pollSeq++
  try {
    if (!isWailsRuntime() && import.meta.env.DEV) {
      const { previewTrafficSnapshot } = await import('@/api/preview-traffic')
      snapshot.value = previewTrafficSnapshot(scope.value, windowSec.value)
      error.value = ''
      return
    }
    const snap = await fetchTrafficSnapshot(scope.value, windowSec.value, includeConns)
    if (includeConns) {
      lastConns = snap.connections
      lastProcConns = snap.processConnections
      lastEstablished = snap.establishedCount
      lastTotalConn = snap.totalConnCount
    } else {
      // 跳过连接采样的单数轮沿用上一秒的连接表，防止界面闪烁清空
      snap.connections = lastConns
      snap.processConnections = lastProcConns
      snap.establishedCount = lastEstablished
      snap.totalConnCount = lastTotalConn
    }
    snapshot.value = snap
    error.value = ''
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
    logger.error('采集网络流量失败', error.value)
  }
}

async function onResetSession(): Promise<void> {
  resetting.value = true
  try {
    if (!isWailsRuntime() && import.meta.env.DEV) {
      const { resetPreviewTraffic } = await import('@/api/preview-traffic')
      resetPreviewTraffic()
    } else {
      await resetTrafficSession()
    }
    await tick(true)
    ElMessage.success('已重置本次流量统计与历史波形')
  } catch (err) {
    ElMessage.error('重置失败：' + (err instanceof Error ? err.message : String(err)))
  } finally {
    resetting.value = false
  }
}

function togglePause(): void {
  paused.value = !paused.value
}

// ---------------------------------------------------------------------------
// 轮询生命周期（遵循标签页失活即停纪律）
// ---------------------------------------------------------------------------

const rootRef = ref<HTMLElement | null>(null)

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
  if (isWailsRuntime() || import.meta.env.DEV) {
    void loop()
  }
}

async function loop(): Promise<void> {
  timer = undefined
  if (disposed || !tabActive.value) return
  if (!paused.value && isVisible()) await tick()
  if (disposed || !tabActive.value) return
  timer = window.setTimeout(loop, POLL_MS)
}

// 切换监听范围或时间窗口时立刻拉一帧，不等下一秒
watch([scope, windowSec], () => {
  if (!disposed && isVisible()) void tick(false)
})

// 表格高度自适应（与端口查看 / GPU 监控同一套 ResizeObserver 方案）
const tableWrapRef = ref<HTMLElement | null>(null)
const tableHeight = ref(240)
let observer: ResizeObserver | null = null
let heightRaf: number | null = null

function syncHeight(): void {
  if (!tableWrapRef.value) return
  tableHeight.value = Math.max(180, tableWrapRef.value.clientHeight)
}

function scheduleSyncHeight(): void {
  if (heightRaf !== null) return
  heightRaf = window.requestAnimationFrame(() => {
    heightRaf = null
    syncHeight()
  })
}

onMounted(() => {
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
  error.value = '当前处于浏览器预览模式，实时流量采集需要运行桌面应用。'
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
    <!-- 顶部栏：标题、监听范围、时间窗口与操作 -->
    <header class="shrink-0 border-b border-c-border-soft bg-c-surface px-6 py-3.5">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="min-w-0">
          <div class="flex flex-wrap items-center gap-2">
            <h1 class="truncate text-base font-semibold text-c-strong">流量监听</h1>
            <el-tag size="small" effect="plain" type="info">
              {{ snapshot?.scopeLabel || '活跃物理网卡汇总' }}
            </el-tag>
            <el-tag
              v-if="snapshot && snapshot.linkSpeedBps > 0"
              size="small"
              effect="plain"
              type="success"
            >
              协商速率 {{ formatLinkSpeed(snapshot.linkSpeedBps) }}
            </el-tag>
            <el-tag v-if="paused" size="small" effect="light" type="warning">已暂停</el-tag>
            <el-tag v-if="snapshot?.warming" size="small" effect="light" type="warning">
              基线建立中
            </el-tag>
          </div>
          <p class="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-c-muted">
            <span>
              采样于 <span class="font-medium text-c-secondary">{{ sampledAtText }}</span>
              <template v-if="snapshot && snapshot.elapsedMs > 0">
                （耗时 {{ snapshot.elapsedMs }} ms）
              </template>
            </span>
            <span>· 本次监听 {{ sessionDurationText }}</span>
            <span v-if="history.length">· 波形 {{ history.length }} 点</span>
            <span>· 状态栏实时流量与任务栏进度条共用本采集源</span>
          </p>
        </div>

        <div class="flex shrink-0 flex-wrap items-center gap-2">
          <el-select v-model="scope" size="small" class="!w-56" aria-label="监听网卡范围">
            <el-option
              v-for="item in scopeOptions"
              :key="item.value"
              :label="item.label"
              :value="item.value"
            >
              <div class="flex items-center justify-between gap-2">
                <span class="truncate">{{ item.label }}</span>
                <span v-if="item.meta" class="shrink-0 text-[10.5px] text-c-placeholder">
                  {{ item.meta }}
                </span>
              </div>
            </el-option>
          </el-select>

          <el-radio-group v-model="windowSec" size="small">
            <el-radio-button v-for="w in WINDOW_OPTIONS" :key="w.value" :value="w.value">
              {{ w.label }}
            </el-radio-button>
          </el-radio-group>

          <el-button size="small" :loading="resetting" @click="onResetSession">
            <el-icon class="mr-1"><RefreshLeft /></el-icon>
            重置累计
          </el-button>

          <el-button size="small" :type="paused ? 'primary' : 'default'" @click="togglePause">
            <el-icon class="mr-1">
              <VideoPause v-if="!paused" />
              <VideoPlay v-else />
            </el-icon>
            {{ paused ? '继续' : '暂停' }}
          </el-button>
        </div>
      </div>
    </header>

    <!-- 主体 -->
    <div class="flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto px-6 py-4">
      <el-alert v-if="error" type="error" :closable="false" :title="error" />
      <el-alert
        v-if="snapshot?.message && !error"
        type="info"
        :closable="false"
        :title="snapshot.message"
        class="!py-1.5"
      />

      <!-- 顶部四张 KPI 汇总卡 -->
      <div class="grid shrink-0 grid-cols-2 gap-3 lg:grid-cols-4">
        <section class="wb-panel px-4 py-3">
          <div class="flex items-center justify-between text-[11px] tracking-wide text-c-muted">
            <span>实时下载</span>
            <span class="font-mono text-[10.5px] text-c-placeholder">
              峰值 {{ snapshot ? formatSpeed(snapshot.peakRxBytesPerSec) : '—' }}
            </span>
          </div>
          <div class="mt-1 font-mono text-xl font-semibold tabular-nums text-emerald-400">
            {{ snapshot && !snapshot.warming ? formatSpeed(snapshot.rxBytesPerSec) : '—' }}
          </div>
          <div class="mt-1.5 h-1 overflow-hidden rounded-full bg-c-fill">
            <div
              class="h-full rounded-full bg-emerald-400 transition-[width] duration-300"
              :style="{ width: `${rxRatioPct.toFixed(1)}%` }"
            />
          </div>
          <div class="mt-1 text-[10.5px] text-c-placeholder">
            窗口均值 {{ snapshot ? formatSpeed(snapshot.avgRxBytesPerSec) : '—' }}
          </div>
        </section>

        <section class="wb-panel px-4 py-3">
          <div class="flex items-center justify-between text-[11px] tracking-wide text-c-muted">
            <span>实时上传</span>
            <span class="font-mono text-[10.5px] text-c-placeholder">
              峰值 {{ snapshot ? formatSpeed(snapshot.peakTxBytesPerSec) : '—' }}
            </span>
          </div>
          <div class="mt-1 font-mono text-xl font-semibold tabular-nums text-rose-400">
            {{ snapshot && !snapshot.warming ? formatSpeed(snapshot.txBytesPerSec) : '—' }}
          </div>
          <div class="mt-1.5 h-1 overflow-hidden rounded-full bg-c-fill">
            <div
              class="h-full rounded-full bg-rose-400 transition-[width] duration-300"
              :style="{ width: `${txRatioPct.toFixed(1)}%` }"
            />
          </div>
          <div class="mt-1 text-[10.5px] text-c-placeholder">
            窗口均值 {{ snapshot ? formatSpeed(snapshot.avgTxBytesPerSec) : '—' }}
          </div>
        </section>

        <section class="wb-panel px-4 py-3">
          <div class="flex items-center justify-between text-[11px] tracking-wide text-c-muted">
            <span>本次监听累计</span>
            <span class="font-mono text-[10.5px] text-c-placeholder">
              共 {{ snapshot ? formatTrafficBytes(snapshot.sessionRxBytes + snapshot.sessionTxBytes) : '—' }}
            </span>
          </div>
          <div class="mt-1.5 flex items-baseline gap-3 font-mono text-[15px] font-semibold tabular-nums">
            <span class="text-emerald-400">
              ↓ {{ snapshot ? formatTrafficBytes(snapshot.sessionRxBytes) : '—' }}
            </span>
            <span class="text-rose-400">
              ↑ {{ snapshot ? formatTrafficBytes(snapshot.sessionTxBytes) : '—' }}
            </span>
          </div>
          <div class="mt-2 text-[10.5px] text-c-placeholder">
            错误/丢包
            <span
              class="font-mono"
              :class="(snapshot?.totalErrors ?? 0) > 0 ? 'text-amber-400' : 'text-c-secondary'"
            >
              {{ snapshot?.totalErrors ?? 0 }}
            </span>
            · 活跃网卡 {{ snapshot?.activeAdapters ?? 0 }} 个
          </div>
        </section>

        <section class="wb-panel px-4 py-3">
          <div class="flex items-center justify-between text-[11px] tracking-wide text-c-muted">
            <span>带宽占用 · 活跃连接</span>
            <span class="font-mono text-[10.5px] text-c-placeholder">
              {{ snapshot && snapshot.linkSpeedBps > 0 ? formatLinkSpeed(snapshot.linkSpeedBps) : '按 100 Mbps' }}
            </span>
          </div>
          <div class="mt-1 flex items-baseline gap-2.5 font-mono tabular-nums">
            <span class="text-xl font-semibold text-sky-300">
              {{ snapshot ? `${snapshot.utilizationPercent.toFixed(1)}%` : '—' }}
            </span>
            <span class="text-xs text-c-secondary">
              ESTABLISHED <b class="text-c-strong">{{ snapshot?.establishedCount ?? 0 }}</b>
            </span>
          </div>
          <div class="mt-1.5 h-1 overflow-hidden rounded-full bg-c-fill">
            <div
              class="h-full rounded-full bg-sky-300 transition-[width] duration-300"
              :style="{ width: `${Math.min(100, snapshot?.utilizationPercent ?? 0).toFixed(1)}%` }"
            />
          </div>
          <div class="mt-1 text-[10.5px] text-c-placeholder">
            非监听 TCP 连接总计 {{ snapshot?.totalConnCount ?? 0 }} 条
          </div>
        </section>
      </div>

      <!-- 实时吞吐波形图 -->
      <section class="wb-panel flex h-[212px] shrink-0 flex-col px-4 pb-2 pt-3">
        <div class="mb-1 flex shrink-0 flex-wrap items-center justify-between gap-2">
          <div class="flex items-center gap-2">
            <h2 class="wb-section-title">实时速率波形</h2>
            <span class="text-[11px] text-c-placeholder">
              最近 {{ windowSec >= 60 ? `${windowSec / 60} 分钟` : `${windowSec} 秒` }}
            </span>
          </div>
          <div class="flex items-center gap-3 text-[11.5px]">
            <button
              type="button"
              class="inline-flex items-center gap-1.5 rounded px-1.5 py-0.5 transition hover:bg-c-fill"
              :class="{ 'opacity-40': !showRx }"
              @click="showRx = !showRx"
            >
              <span class="h-2 w-2 rounded-full bg-emerald-400" />
              <span class="text-c-secondary">下载</span>
              <span class="font-mono font-medium tabular-nums text-emerald-400">
                {{ snapshot && !snapshot.warming ? formatSpeed(snapshot.rxBytesPerSec) : '—' }}
              </span>
            </button>
            <button
              type="button"
              class="inline-flex items-center gap-1.5 rounded px-1.5 py-0.5 transition hover:bg-c-fill"
              :class="{ 'opacity-40': !showTx }"
              @click="showTx = !showTx"
            >
              <span class="h-2 w-2 rounded-full bg-rose-400" />
              <span class="text-c-secondary">上传</span>
              <span class="font-mono font-medium tabular-nums text-rose-400">
                {{ snapshot && !snapshot.warming ? formatSpeed(snapshot.txBytesPerSec) : '—' }}
              </span>
            </button>
          </div>
        </div>
        <div class="min-h-0 flex-1">
          <TrafficChart
            :points="history"
            :window-sec="windowSec"
            :show-rx="showRx"
            :show-tx="showTx"
          />
        </div>
      </section>

      <!-- 下半区：网卡明细 / 活跃 TCP 连接 -->
      <section class="wb-panel flex min-h-[260px] flex-1 flex-col">
        <div class="flex shrink-0 flex-wrap items-center gap-2 border-b border-c-border-soft px-4 py-2.5">
          <el-radio-group v-model="activePanel" size="small">
            <el-radio-button value="adapters">
              网卡流量明细（{{ filteredAdapters.length }}/{{ adapters.length }}）
            </el-radio-button>
            <el-radio-button value="connections">
              活跃 TCP 连接（{{ snapshot?.establishedCount ?? 0 }}）
            </el-radio-button>
          </el-radio-group>

          <!-- 网卡明细筛选 -->
          <template v-if="activePanel === 'adapters'">
            <div class="ml-auto flex flex-wrap items-center gap-2">
              <el-switch v-model="showVirtualAdapters" size="small" active-text="显示虚拟与回环网卡" />
              <el-input
                v-model="adapterKeyword"
                size="small"
                placeholder="搜索网卡名 / 描述 / IP"
                clearable
                class="!w-52"
              >
                <template #prefix>
                  <el-icon><Search /></el-icon>
                </template>
              </el-input>
            </div>
          </template>

          <!-- 活跃连接筛选 -->
          <template v-else>
            <div class="ml-auto flex flex-wrap items-center gap-2">
              <el-switch v-model="connGroupByProcess" size="small" active-text="按进程聚合" />
              <el-switch v-model="onlyEstablished" size="small" active-text="仅看已建立" />
              <el-input
                v-model="connKeyword"
                size="small"
                placeholder="搜索进程 / IP / 端口 / 状态"
                clearable
                class="!w-56"
              >
                <template #prefix>
                  <el-icon><Search /></el-icon>
                </template>
              </el-input>
            </div>
          </template>
        </div>

        <div ref="tableWrapRef" class="min-h-0 flex-1 px-1 pb-1">
          <!-- 网卡表格 -->
          <el-table
            v-if="activePanel === 'adapters'"
            :data="filteredAdapters"
            :height="tableHeight"
            size="small"
            stripe
            empty-text="未检测到符合条件的网络接口"
          >
            <el-table-column label="网卡" min-width="230">
              <template #default="{ row }">
                <div class="min-w-0 py-0.5">
                  <div class="flex flex-wrap items-center gap-1.5">
                    <span class="font-medium text-c-text">{{ row.alias || row.description }}</span>
                    <el-tag size="small" effect="plain" :type="adapterKindTagType(row.kind)">
                      {{ row.kindLabel }}
                    </el-tag>
                    <el-tag v-if="row.included" size="small" effect="light" type="success">
                      计入总流量
                    </el-tag>
                  </div>
                  <div v-if="row.description && row.description !== row.alias" class="truncate text-[11px] text-c-placeholder">
                    {{ row.description }}
                  </div>
                </div>
              </template>
            </el-table-column>

            <el-table-column label="状态" width="84">
              <template #default="{ row }">
                <el-tag size="small" :type="row.up ? 'success' : 'info'" effect="plain">
                  {{ row.up ? '已连接' : '未连接' }}
                </el-tag>
              </template>
            </el-table-column>

            <el-table-column label="IP 地址" min-width="145">
              <template #default="{ row }">
                <div class="font-mono text-[11.5px] text-c-secondary">
                  <div v-if="row.ipv4.length">{{ row.ipv4.join(', ') }}</div>
                  <div v-else-if="row.ipv6.length" class="truncate text-c-placeholder">
                    {{ row.ipv6[0] }}
                  </div>
                  <span v-else class="text-c-placeholder">—</span>
                </div>
              </template>
            </el-table-column>

            <el-table-column prop="linkSpeedBps" label="协商速率" width="102" sortable>
              <template #default="{ row }">
                <span class="font-mono text-[12px] text-c-secondary">
                  {{ formatLinkSpeed(row.linkSpeedBps) }}
                </span>
              </template>
            </el-table-column>

            <el-table-column prop="rxBytesPerSec" label="实时下载" width="116" sortable>
              <template #default="{ row }">
                <span class="font-mono text-[12px] font-medium tabular-nums text-emerald-400">
                  {{ formatSpeed(row.rxBytesPerSec) }}
                </span>
              </template>
            </el-table-column>

            <el-table-column prop="txBytesPerSec" label="实时上传" width="116" sortable>
              <template #default="{ row }">
                <span class="font-mono text-[12px] font-medium tabular-nums text-rose-400">
                  {{ formatSpeed(row.txBytesPerSec) }}
                </span>
              </template>
            </el-table-column>

            <el-table-column label="本次累计（下 / 上）" width="168">
              <template #default="{ row }">
                <div class="font-mono text-[11.5px] tabular-nums">
                  <span class="text-emerald-400">↓{{ formatTrafficBytes(row.sessionRxBytes) }}</span>
                  <span class="mx-1 text-c-placeholder">/</span>
                  <span class="text-rose-400">↑{{ formatTrafficBytes(row.sessionTxBytes) }}</span>
                </div>
              </template>
            </el-table-column>

            <el-table-column label="开机累计（下 / 上）" width="168">
              <template #default="{ row }">
                <div class="font-mono text-[11.5px] tabular-nums text-c-muted">
                  <span>↓{{ formatTrafficBytes(row.totalRxBytes) }}</span>
                  <span class="mx-1 text-c-placeholder">/</span>
                  <span>↑{{ formatTrafficBytes(row.totalTxBytes) }}</span>
                </div>
              </template>
            </el-table-column>

            <el-table-column label="操作" width="106" fixed="right">
              <template #default="{ row }">
                <el-button
                  size="small"
                  :type="scope === row.id ? 'primary' : 'default'"
                  plain
                  @click="selectAdapterScope(row.id)"
                >
                  {{ scope === row.id ? '恢复汇总' : '单独监听' }}
                </el-button>
              </template>
            </el-table-column>
          </el-table>

          <!-- 按进程聚合活跃连接 -->
          <el-table
            v-else-if="connGroupByProcess"
            :data="filteredProcConns"
            :height="tableHeight"
            size="small"
            stripe
            empty-text="当前没有符合条件的活跃联网进程"
          >
            <el-table-column prop="process" label="进程" min-width="180" sortable>
              <template #default="{ row }">
                <span class="font-medium text-c-text">{{ row.process }}</span>
              </template>
            </el-table-column>

            <el-table-column label="PID" width="130">
              <template #default="{ row }">
                <span class="font-mono text-[11.5px] text-c-muted">
                  {{ row.pids.slice(0, 3).join(', ') }}{{ row.pids.length > 3 ? ` 等 ${row.pids.length} 个` : '' }}
                </span>
              </template>
            </el-table-column>

            <el-table-column prop="established" label="ESTABLISHED" width="120" sortable>
              <template #default="{ row }">
                <el-tag size="small" :type="row.established > 0 ? 'success' : 'info'" effect="plain">
                  {{ row.established }}
                </el-tag>
              </template>
            </el-table-column>

            <el-table-column prop="timeWait" label="TIME_WAIT" width="104" sortable>
              <template #default="{ row }">
                <span class="font-mono text-[12px] text-c-muted">{{ row.timeWait }}</span>
              </template>
            </el-table-column>

            <el-table-column prop="closeWait" label="CLOSE_WAIT" width="110" sortable>
              <template #default="{ row }">
                <span
                  class="font-mono text-[12px]"
                  :class="row.closeWait > 0 ? 'text-amber-400' : 'text-c-muted'"
                >
                  {{ row.closeWait }}
                </span>
              </template>
            </el-table-column>

            <el-table-column prop="total" label="总连接" width="88" sortable>
              <template #default="{ row }">
                <span class="font-mono text-[12px] font-medium text-c-secondary">{{ row.total }}</span>
              </template>
            </el-table-column>

            <el-table-column label="主要远端目标" min-width="260">
              <template #default="{ row }">
                <span class="font-mono text-[11.5px] text-c-muted">
                  {{ row.sampleRemotes.length ? row.sampleRemotes.join('  ·  ') : '—' }}
                </span>
              </template>
            </el-table-column>
          </el-table>

          <!-- 逐条活跃 TCP 连接明细 -->
          <el-table
            v-else
            :data="filteredConns"
            :height="tableHeight"
            size="small"
            stripe
            empty-text="当前没有符合条件的活跃 TCP 连接"
          >
            <el-table-column prop="process" label="进程" min-width="150" sortable>
              <template #default="{ row }">
                <span class="text-[12.5px] text-c-text">{{ row.process || '（系统进程）' }}</span>
              </template>
            </el-table-column>

            <el-table-column prop="pid" label="PID" width="86" sortable>
              <template #default="{ row }">
                <span class="font-mono text-[12px] text-c-muted">{{ row.pid }}</span>
              </template>
            </el-table-column>

            <el-table-column prop="family" label="协议族" width="76">
              <template #default="{ row }">
                <span class="font-mono text-[11.5px] text-c-placeholder">{{ row.family }}</span>
              </template>
            </el-table-column>

            <el-table-column label="本地地址" min-width="180">
              <template #default="{ row }">
                <span class="font-mono text-[12px] text-c-secondary">
                  {{ fmtEndpoint(row.localAddr, row.localPort) }}
                </span>
              </template>
            </el-table-column>

            <el-table-column label="远端地址" min-width="190">
              <template #default="{ row }">
                <span class="font-mono text-[12px] text-c-text">
                  {{ fmtEndpoint(row.remoteAddr, row.remotePort) }}
                </span>
              </template>
            </el-table-column>

            <el-table-column prop="state" label="状态" width="124" sortable>
              <template #default="{ row }">
                <el-tag size="small" effect="plain" :type="stateTagType(row.state)">
                  {{ row.state }}
                </el-tag>
              </template>
            </el-table-column>
          </el-table>
        </div>
      </section>
    </div>
  </div>
</template>

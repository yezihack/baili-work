<script setup lang="ts">
/**
 * 进程资源：按软件聚合查看 CPU / 内存 / 显存占用。
 *
 * 数据链路：Go 侧 internal/processes 用 GetProcessTimes 差值算 CPU、psapi 取工作集，
 * app 层把 internal/gpu 的按 PID 显存数据按 PID 合并进来；前端每 2 秒轮询一次，
 * 服务端自带 900ms 节流与 CPU 基线管理。
 *
 * 三层表达：
 *   1. 顶部概览卡 —— 整机资源用了多少；
 *   2. 全局饼图 —— CPU / 内存 / 显存在各软件之间的分布（谁吃得多）；
 *   3. 点击软件打开抽屉 —— 该软件占整机的份额环图 + 各 PID 明细；
 *   4. 「结束」二次确认后交由 Go 侧重新枚举 PID，终止该软件及整棵子进程树。
 *
 * 轮询纪律与 GPU 监控页一致：内容区用 v-show 切换选项卡，组件不销毁，
 * 因此用 offsetParent + visibilityState 判断可见性，离开页面即停。
 */
import { computed, onBeforeUnmount, onMounted, ref, shallowRef } from 'vue'

import { ElMessage, ElMessageBox } from 'element-plus'
import { useTabActive } from '@/composables/useTabActive'
import EChart from '@/components/baili-work/EChart.vue'
import HardwareSpecPanel from '@/components/baili-work/HardwareSpecPanel.vue'
import ProcessMonitorDrawer from '@/components/baili-work/ProcessMonitorDrawer.vue'
import {
  fetchHardwareSpec,
  fetchProcessNameStatus,
  fetchProcessSnapshot,
  fillProcessNamesZh,
  isWailsRuntime,
  logger,
  terminateProcessApp,
} from '@/api/backend'
import { getDateLocale, useI18n } from '@/i18n'
import type { EChartsCoreOption } from 'echarts/core'
import type { HardwareSpec } from '@/types/hardware'
import type {
  ProcessApp,
  ProcessDetail,
  ProcessNameStatus,
  ProcessSnapshot,
  ShareItem,
  TerminateResult,
} from '@/types/processes'
import { useChartColors } from '@/utils/chartColors'

const { t, locale } = useI18n()

// ---------------------------------------------------------------------------
// 常量与工具
// ---------------------------------------------------------------------------

const POLL_MS = 2000
/** 每张全局饼图最多直接列出几个软件，其余合并成「其它软件」 */
const TOP_N = 7

const colors = useChartColors()
const PALETTE = computed(() => colors.value.palette)
const LABEL = computed(() => colors.value.label)
const TEXT = computed(() => colors.value.text)
const SHELL = computed(() => colors.value.surface)
const IDLE = computed(() => colors.value.idle)
const OTHER = computed(() => colors.value.other)
const TOOLTIP = computed(() => colors.value.tooltip)

/** ECharts 按需注册后 series 是字面量联合类型，统一用断言收口 */
type RawOption = Record<string, unknown>
function opt(o: RawOption): EChartsCoreOption {
  return o as unknown as EChartsCoreOption
}

function fmtSize(bytes: number): string {
  if (!bytes || bytes <= 0) return '—'
  if (bytes >= 1024 ** 3) return `${(bytes / 1024 ** 3).toFixed(2)} GB`
  if (bytes >= 1024 ** 2) return `${(bytes / 1024 ** 2).toFixed(0)} MB`
  return `${(bytes / 1024).toFixed(0)} KB`
}

function fmtPct(v: number, digits = 1): string {
  return `${Number(v ?? 0).toFixed(digits)}%`
}

/** 条宽按 100% 绝对比例，绝不让 3% 看起来像 30% */
function barWidth(v: number): string {
  return `${Math.max(0, Math.min(100, Number(v ?? 0))).toFixed(1)}%`
}

function shortName(s: string, n = 12): string {
  return s.length > n ? `${s.slice(0, n - 1)}…` : s
}

// ---------------------------------------------------------------------------
// 状态
// ---------------------------------------------------------------------------

// 进程快照是一个体积很大、嵌套很深的对象，且每 2 秒整体替换一次。
// 用 shallowRef 避免 Vue 每轮都递归地为整个结构建立响应式代理（几百个软件 ×
// 各自多个 PID × 十几字段，动辄上万个属性），否则主线程会被代理构建 + el-table
// 全量重渲染卡死，连纯 JS 的选项卡切换都点不动。快照本身只读不写，模板通过
// computed 读取其字段，引用变化即可正确触发更新。
const snapshot = shallowRef<ProcessSnapshot | null>(null)
/** 静态硬件规格只在挂载时读一次，不参与 2 秒轮询 */
const hardware = shallowRef<HardwareSpec | null>(null)
const error = ref('')
const previewBlocked = ref(false)
const displayError = computed(() => (previewBlocked.value ? t('tools.proc.previewError') : error.value))
const paused = ref(false)
const keyword = ref('')
const onlyGpu = ref(false)
const drawer = ref(false)
const selectedKey = ref('')
const monitorOpen = ref(false)
const monitorKey = ref('')
const monitorLabel = ref('')
/** 中文标注解析状态（内置 / 缓存 / 待补），低频拉取，不随 2 秒快照轮询 */
const nameStatus = ref<ProcessNameStatus | null>(null)
const fillingNames = ref(false)
let lastNameStatusAt = 0
/** 名称优先取实时快照，快照还没到位时退回点击时记下的标签 */
const monitorName = computed(
  () => apps.value.find((a) => a.key === monitorKey.value)?.name || monitorLabel.value || monitorKey.value,
)

let disposed = false
let timer: number | undefined

const host = computed(() => snapshot.value?.host ?? null)
const totals = computed(() => snapshot.value?.totals ?? null)
const apps = computed<ProcessApp[]>(() => snapshot.value?.apps ?? [])
const gpuReady = computed(() => !!host.value?.gpuAvailable && (host.value?.dedicatedTotalBytes ?? 0) > 0)
const selected = computed<ProcessApp | null>(
  () => apps.value.find((a) => a.key === selectedKey.value) ?? null,
)

const sampledAtText = computed(() => {
  const raw = snapshot.value?.generatedAt
  if (!raw) return '—'
  const d = new Date(raw.replace(' ', 'T'))
  if (Number.isNaN(d.getTime())) return raw
  return d.toLocaleTimeString(getDateLocale(), { hour12: false })
})

/** 表格本地过滤：关键字 + 只看占显存的软件 */
const filteredApps = computed<ProcessApp[]>(() => {
  const kw = keyword.value.trim().toLowerCase()
  return apps.value.filter((a) => {
    if (onlyGpu.value && a.dedicatedUsedBytes <= 0) return false
    if (!kw) return true
    return (
      a.name.toLowerCase().includes(kw) ||
      a.executable.toLowerCase().includes(kw) ||
      // 中文标注补齐后可以按「桌面窗口管理器」这类中文名或英文全称直接搜
      (a.nameZh ?? '').toLowerCase().includes(kw) ||
      (a.nameEn ?? '').toLowerCase().includes(kw) ||
      a.processes.some((p) => String(p.pid).includes(kw))
    )
  })
})

// ---------------------------------------------------------------------------
// 全局饼图数据
// ---------------------------------------------------------------------------

interface PieSlice extends ShareItem {
  kind?: 'other' | 'idle'
}

/** 把 Top N 之后的条目合并成「其它软件」，避免图例被几十个小扇区淹没 */
function collapse(items: PieSlice[], limit: number): PieSlice[] {
  const sorted = items.toSorted((a, b) => b.value - a.value).filter((i) => i.value > 0)
  const head = sorted.slice(0, limit)
  const rest = sorted.slice(limit).reduce((sum, i) => sum + i.value, 0)
  if (rest > 0) head.push({ name: t('tools.proc.pieOther'), value: rest, kind: 'other' })
  return head
}

/** CPU 是相对量（占全部核），没有可靠的「空闲」分母，只按软件分布切分 */
const cpuSlices = computed<PieSlice[]>(() =>
  collapse(apps.value.map((a) => ({ name: a.name, value: a.cpuPercent })), TOP_N),
)

/** 内存 / 显存有确定的总量，补一个「空闲 / 可用」扇区，整张饼就是完整资源 */
const memSlices = computed<PieSlice[]>(() => {
  const list: PieSlice[] = apps.value.map((a) => ({ name: a.name, value: a.memoryBytes }))
  const out = collapse(list, TOP_N)
  const used = list.reduce((s, i) => s + i.value, 0)
  const free = Math.max(0, (host.value?.totalMemoryBytes ?? 0) - used)
  if (free > 0) out.push({ name: t('tools.proc.pieIdle'), value: free, kind: 'idle' })
  return out
})

const vramSlices = computed<PieSlice[]>(() => {
  if (!gpuReady.value) return []
  const list: PieSlice[] = apps.value.map((a) => ({ name: a.name, value: a.dedicatedUsedBytes }))
  const out = collapse(list, TOP_N)
  const used = list.reduce((s, i) => s + i.value, 0)
  const free = Math.max(0, (host.value?.dedicatedTotalBytes ?? 0) - used)
  if (free > 0) out.push({ name: t('tools.proc.pieFreeVram'), value: free, kind: 'idle' })
  return out
})

function sliceColor(item: PieSlice, index: number): string {
  if (item.kind === 'idle') return IDLE.value
  if (item.kind === 'other') return OTHER.value
  return PALETTE.value[index % PALETTE.value.length]
}

/** 全局分布环图：深色主题 + 右侧滚动图例 + 悬停显示数值与百分比 */
function pieOption(items: PieSlice[], unit: 'pct' | 'bytes'): EChartsCoreOption | null {
  if (items.length === 0) return null
  void locale.value
  return opt({
    animationDuration: 420,
    textStyle: { fontFamily: 'inherit' },
    tooltip: {
      ...TOOLTIP.value,
      trigger: 'item',
      formatter: (p: { name: string; value: number; percent?: number }) => {
        const main = unit === 'pct' ? fmtPct(p.value) : fmtSize(p.value)
        return t('tools.proc.pieShareTip', {
          name: p.name,
          value: main,
          pct: Number(p.percent ?? 0).toFixed(1),
        })
      },
    },
    legend: {
      type: 'scroll',
      orient: 'vertical',
      right: 2,
      top: 4,
      bottom: 4,
      itemWidth: 9,
      itemHeight: 9,
      itemGap: 7,
      textStyle: { color: LABEL.value, fontSize: 10 },
      pageIconColor: LABEL.value,
      pageIconInactiveColor: colors.value.textSecondary,
      pageTextStyle: { color: LABEL.value, fontSize: 10 },
      formatter: (name: string) => shortName(name, 11),
    },
    series: [
      {
        type: 'pie',
        radius: ['46%', '72%'],
        center: ['30%', '52%'],
        avoidLabelOverlap: true,
        minAngle: 2,
        itemStyle: { borderColor: SHELL.value, borderWidth: 2 },
        label: { show: false },
        labelLine: { show: false },
        emphasis: {
          scale: true,
          scaleSize: 4,
          label: { show: true, color: TEXT.value, fontSize: 11, formatter: '{b}\n{d}%' },
        },
        data: items.map((it, i) => ({
          name: it.name,
          value: it.value,
          itemStyle: { color: sliceColor(it, i) },
        })),
      },
    ],
  })
}

const cpuPieOption = computed(() => pieOption(cpuSlices.value, 'pct'))
const memPieOption = computed(() => pieOption(memSlices.value, 'bytes'))
const vramPieOption = computed(() => pieOption(vramSlices.value, 'bytes'))

// ---------------------------------------------------------------------------
// 详情抽屉：单软件占整机资源的份额环图
// ---------------------------------------------------------------------------

/** 中心显示百分比的环图；剩余扇区表示「其余进程 / 空闲」 */
function ringOption(share: number, valueText: string, color: string): EChartsCoreOption {
  const pct = Math.max(0, Math.min(100, Number(share ?? 0)))
  const appShareLabel = t('tools.proc.ringAppShare')
  const restIdleLabel = t('tools.proc.ringRestIdle')
  return opt({
    animationDuration: 420,
    title: [
      {
        text: fmtPct(pct),
        left: 'center',
        top: '36%',
        textStyle: { color: TEXT.value, fontSize: 19, fontWeight: 600 },
      },
      {
        text: valueText,
        left: 'center',
        top: '57%',
        textStyle: { color: LABEL.value, fontSize: 10, fontWeight: 400 },
      },
    ],
    tooltip: {
      ...TOOLTIP.value,
      trigger: 'item',
      formatter: (p: { name: string; value: number }) =>
        `${p.name}<br/><b>${Number(p.value ?? 0).toFixed(1)}%</b>`,
    },
    series: [
      {
        type: 'pie',
        radius: ['64%', '82%'],
        center: ['50%', '50%'],
        label: { show: false },
        labelLine: { show: false },
        itemStyle: { borderColor: SHELL.value, borderWidth: 2 },
        data: [
          { value: pct, name: appShareLabel, itemStyle: { color } },
          { value: Math.max(0, 100 - pct), name: restIdleLabel, itemStyle: { color: IDLE.value } },
        ],
      },
    ],
  })
}

const detailRings = computed(() => {
  const a = selected.value
  if (!a) return []
  return [
    {
      key: 'cpu',
      title: t('tools.proc.ringCpuTitle'),
      option: ringOption(
        a.cpuPercent,
        t('tools.proc.ringCpuSub', { pct: fmtPct(a.cpuPercent), cores: host.value?.logicalCpus ?? 1 }),
        colors.value.brand,
      ),
    },
    {
      key: 'mem',
      title: t('tools.proc.ringMemTitle'),
      option: ringOption(a.memoryPercent, fmtSize(a.memoryBytes), colors.value.sky),
    },
    {
      key: 'vram',
      title: t('tools.gpu.metricDedicated'),
      option: ringOption(
        gpuReady.value ? a.vramPercent : 0,
        gpuReady.value ? fmtSize(a.dedicatedUsedBytes) : t('common.unavailable'),
        colors.value.violet,
      ),
    },
  ]
})

const detailProcesses = computed<ProcessDetail[]>(() => selected.value?.processes ?? [])

function openDetail(row: ProcessApp): void {
  selectedKey.value = row.key
  drawer.value = true
}

/** 「监听」从操作列进入：关掉详情抽屉，打开常驻采样的折线面板 */
function openMonitor(row: ProcessApp): void {
  drawer.value = false
  monitorKey.value = row.key
  monitorLabel.value = row.name
  monitorOpen.value = true
}

// ---------------------------------------------------------------------------
// 结束软件：前端只给软件 key，PID 由 Go 侧实时重新枚举
// ---------------------------------------------------------------------------

/** 正在结束的软件 key；同一时刻只允许一个结束操作，避免连点重复提交 */
const terminatingKey = ref('')

/** 确认弹窗用 HTML 展示 PID 清单，映像名先转义，避免把文件名当成标签解析 */
function escapeHtml(s: string): string {
  const map: Record<string, string> = {
    '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;',
  }
  return s.replace(/[&<>"']/g, (c) => map[c] ?? c)
}

function terminateLabel(row: ProcessApp): string {
  return row.nameZh ? `${row.name}【${row.nameZh}】` : row.name
}

/** 二次确认：列明范围与 PID，明确告知不可撤销 */
async function confirmTerminate(row: ProcessApp): Promise<void> {
  if (terminatingKey.value !== '') return
  // 后端还会再校验一次，这里只是别让被保护的行弹确认框
  if (row.protectedReason) {
    ElMessage.warning(t('tools.proc.protectedTip', { reason: row.protectedReason }))
    return
  }

  const pids = row.processes.map((p) => p.pid).sort((a, b) => a - b)
  const shown = pids.slice(0, 12).join(t('tools.proc.pidSep'))
  const more = pids.length > 12 ? t('tools.proc.terminateConfirmMore', { total: pids.length }) : ''
  const html = [
    `<p style="margin:0 0 8px">${t('tools.proc.terminateConfirmLead', { name: `<b>${escapeHtml(terminateLabel(row))}</b>`, exe: escapeHtml(row.executable) })}</p>`,
    `<p style="margin:0 0 8px;color:${colors.value.label}">${t('tools.proc.terminateConfirmScope', { count: `<b>${row.processCount}</b>` })}</p>`,
    `<p style="margin:0 0 8px;font-family:monospace">PID ${shown}${more}</p>`,
    `<p style="margin:0;color:${colors.value.danger}">${t('tools.proc.terminateConfirmWarn')}</p>`,
  ].join('')

  try {
    await ElMessageBox.confirm(html, t('tools.proc.terminateConfirmTitle'), {
      type: 'warning',
      dangerouslyUseHTMLString: true,
      confirmButtonText: t('tools.proc.endAppBtn'),
      cancelButtonText: t('common.cancel'),
      confirmButtonClass: 'el-button--danger',
    })
  } catch {
    return // 用户取消
  }
  await doTerminate(row)
}

async function doTerminate(row: ProcessApp): Promise<void> {
  terminatingKey.value = row.key
  try {
    let res: TerminateResult
    if (!isWailsRuntime() && import.meta.env.DEV) {
      // 浏览器预览不碰真实进程，只把该软件从假快照里移除，便于验证交互与版式
      const { previewTerminateApp } = await import('@/api/preview-processes')
      res = previewTerminateApp(row.key, row.name, row.processes)
    } else {
      res = await terminateProcessApp(row.key)
    }
    logger.info('结束软件结果', res.key, res.message)

    if (res.failed > 0) {
      ElMessage.warning(t('tools.proc.terminatePartialFail', { message: res.message }))
    } else if (res.killed > 0) {
      ElMessage.success(res.message)
    } else {
      ElMessage.info(res.message || t('tools.proc.terminateNone'))
    }

    // 抽屉正好停在这个软件上时收起，避免留下一个已退出的空详情
    if (res.killed > 0 && drawer.value && selectedKey.value === row.key) {
      drawer.value = false
    }
    await refreshNow()
  } catch (err) {
    const msg = err instanceof Error ? err.message : String(err)
    logger.error('结束软件失败', msg)
    ElMessage.error(t('tools.proc.terminateFailed', { error: msg }))
  } finally {
    terminatingKey.value = ''
  }
}

// ---------------------------------------------------------------------------
// 轮询
// ---------------------------------------------------------------------------

async function tick(): Promise<void> {
  try {
    const snap = await fetchProcessSnapshot()
    snapshot.value = snap
    error.value = ''
    if (snap.message) logger.warn('进程采集提示', snap.message)
    // 状态条不用跟着 2 秒快照刷；AI 后台补全是异步的，8 秒同步一次足够
    if (Date.now() - lastNameStatusAt > 8000) {
      lastNameStatusAt = Date.now()
      void fetchNameStatus()
    }
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
    logger.error('采集进程占用失败', error.value)
  }
}

/**
 * 读取本机静态硬件规格（CPU / 内存条 / 显卡 / 主板 BIOS）。
 * Go 侧带进程级缓存，只在挂载时调用一次；失败只记日志，页面其余部分照常工作。
 */
async function loadHardware(): Promise<void> {
  if (!isWailsRuntime() && import.meta.env.DEV) {
    hardware.value = (await import('@/api/preview-processes')).previewHardwareSpec()
    return
  }
  try {
    hardware.value = await fetchHardwareSpec()
  } catch (err) {
    logger.warn('读取硬件规格失败', err instanceof Error ? err.message : String(err))
  }
}

/** 拉取中文标注解析状态；浏览器预览模式用假状态 */
async function fetchNameStatus(): Promise<void> {
  if (!isWailsRuntime() && import.meta.env.DEV) {
    nameStatus.value = (await import('@/api/preview-processes')).previewProcessNameStatus()
    return
  }
  try {
    nameStatus.value = await fetchProcessNameStatus()
  } catch (err) {
    logger.warn('读取进程名称状态失败', err instanceof Error ? err.message : String(err))
  }
}

/** 手动重试用 AI 补全未内置的名称（配置好 AI 或上次失败后点） */
async function fillNames(): Promise<void> {
  fillingNames.value = true
  try {
    if (!isWailsRuntime() && import.meta.env.DEV) {
      nameStatus.value = (await import('@/api/preview-processes')).previewProcessNameStatus()
    } else {
      nameStatus.value = await fillProcessNamesZh()
    }
  } catch (err) {
    const msg = err instanceof Error ? err.message : String(err)
    logger.warn('AI 补全进程名称失败', msg)
    nameStatus.value = {
      ...(nameStatus.value ?? {
        aiEnabled: false, builtinCount: 0, cachedCount: 0, pendingCount: 0, message: '',
      }),
      message: t('tools.proc.fillNamesFailed', { error: msg }),
    }
  } finally {
    fillingNames.value = false
  }
}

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

/** 内容区切离时由 KeepAlive onDeactivated 暂停轮询 */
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
    startPreviewLoop()
  }
}

/** setTimeout 链：上一次请求未回来时不叠加新请求，标签失活自动暂停 */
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

async function refreshNow(): Promise<void> {
  if (!isWailsRuntime() && import.meta.env.DEV) {
    snapshot.value = (await import('@/api/preview-processes')).previewProcessSnapshot()
    return
  }
  await tick()
}

/** 浏览器预览：用伪造数据驱动界面，生产构建时整块被摇树移除 */
function startPreviewLoop(): void {
  const run = async (): Promise<void> => {
    timer = undefined
    if (disposed || !tabActive.value) return
    if (isVisible()) {
      const { previewProcessSnapshot } = await import('@/api/preview-processes')
      snapshot.value = previewProcessSnapshot()
    }
    if (disposed || !tabActive.value) return
    timer = window.setTimeout(() => void run(), POLL_MS)
  }
  void run()
}

// 表格需要确定高度才能固定表头，跟随容器尺寸调整
const tableWrapRef = ref<HTMLElement | null>(null)
const tableHeight = ref(260)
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
  void fetchNameStatus()
  void loadHardware()

  // DEV 预览可用 ?detail=<软件 key> / ?monitor=<软件 key> 直接展开抽屉，
  // 便于单独调试版式。生产构建的 import.meta.env.DEV 为 false，这段不会进入桌面应用产物。
  if (import.meta.env.DEV && !isWailsRuntime()) {
    const params = new URLSearchParams(window.location.search)
    const detail = params.get('detail')
    if (detail) {
      selectedKey.value = detail.toLowerCase()
      drawer.value = true
    }
    const monitor = params.get('monitor')
    if (monitor) {
      monitorKey.value = monitor.toLowerCase()
      monitorLabel.value = monitor
      monitorOpen.value = true
    }
    // ?keyword=<中文名> 可预填搜索框，便于单独验证中文标注的过滤与留白效果
    const kw = params.get('keyword')
    if (kw) keyword.value = kw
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
    <!-- 顶部：主机信息 + 采样状态 -->
    <header class="shrink-0 border-b border-c-border-soft bg-c-surface px-6 py-3.5">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="min-w-0">
          <div class="flex items-center gap-2">
            <h1 class="truncate text-base font-semibold text-c-strong">{{ t('tools.proc.title') }}</h1>
            <el-tag size="small" effect="plain" type="info">
              {{ t('tools.proc.logicalCoresTag', { count: host?.logicalCpus ?? '—' }) }}
            </el-tag>
            <el-tag v-if="paused" size="small" effect="light" type="warning">{{ t('tools.common.paused') }}</el-tag>
            <el-tag v-if="snapshot?.warming" size="small" effect="light" type="warning">
              {{ t('tools.proc.warmingTag') }}
            </el-tag>
          </div>
          <p class="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-c-muted">
            <span>{{ t('tools.gpu.sampledAt') }} <span class="font-medium text-c-secondary">{{ sampledAtText }}</span></span>
            <span v-if="snapshot && snapshot.elapsedMs > 0">{{ t('tools.proc.elapsedDot', { ms: snapshot.elapsedMs }) }}</span>
            <span>· {{ host?.gpuName || t('tools.proc.unknownGpu') }}</span>
            <span v-if="gpuReady">{{ t('tools.proc.dedicatedVramDot', { size: fmtSize(host?.dedicatedTotalBytes ?? 0) }) }}</span>
          </p>
        </div>

        <div class="flex shrink-0 items-center gap-2">
          <el-button size="small" @click="refreshNow">
            <el-icon class="mr-1"><Refresh /></el-icon>{{ t('common.refresh') }}
          </el-button>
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

    <div class="flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto px-6 py-4">
      <el-alert v-if="displayError" type="error" :closable="false" :title="displayError" />
      <el-alert
        v-if="snapshot?.message && !displayError"
        type="info"
        :closable="false"
        :title="snapshot.message"
        class="!py-1.5"
      />

      <!-- 本机硬件：静态规格（与下方实时读数分开） -->
      <HardwareSpecPanel :spec="hardware" :host="host" />

      <!-- 概览卡 -->
      <div class="grid shrink-0 grid-cols-2 gap-3 lg:grid-cols-4">
        <section class="wb-panel px-4 py-3">
          <div class="text-[11px] tracking-wide text-c-muted">{{ t('tools.proc.cardAppsTitle') }}</div>
          <div class="mt-1 font-mono text-xl font-semibold text-c-strong">
            {{ totals?.appCount ?? '—' }}
            <span class="ml-1 text-xs font-normal text-c-placeholder">
              {{ t('tools.proc.cardAppsProcesses', { count: totals?.processCount ?? '—' }) }}
            </span>
          </div>
          <div class="mt-1 text-[11px] text-c-placeholder">{{ t('tools.proc.cardAppsNote') }}</div>
        </section>
        <section class="wb-panel px-4 py-3">
          <div class="text-[11px] tracking-wide text-c-muted">{{ t('tools.proc.cardCpuTitle') }}</div>
          <div class="mt-1 font-mono text-xl font-semibold text-amber-400">
            {{ totals ? fmtPct(totals.cpuPercent) : '—' }}
          </div>
          <div class="mt-1 h-1 overflow-hidden rounded-full bg-c-fill">
            <div class="h-full rounded-full bg-amber-400 transition-[width] duration-500"
              :style="{ width: barWidth(totals?.cpuPercent ?? 0) }" />
          </div>
        </section>
        <section class="wb-panel px-4 py-3">
          <div class="text-[11px] tracking-wide text-c-muted">{{ t('tools.proc.cardMemTitle') }}</div>
          <div class="mt-1 font-mono text-xl font-semibold text-sky-300">
            {{ totals ? fmtSize(totals.memoryBytes) : '—' }}
            <span class="ml-1 text-xs font-normal text-c-placeholder">
              / {{ fmtSize(host?.totalMemoryBytes ?? 0) }}
            </span>
          </div>
          <div class="mt-1 h-1 overflow-hidden rounded-full bg-c-fill">
            <div class="h-full rounded-full bg-sky-300 transition-[width] duration-500"
              :style="{ width: barWidth(totals?.memoryPercent ?? 0) }" />
          </div>
        </section>
        <section class="wb-panel px-4 py-3">
          <div class="text-[11px] tracking-wide text-c-muted">{{ t('tools.proc.cardVramTitle') }}</div>
          <div class="mt-1 font-mono text-xl font-semibold text-violet-300">
            {{ gpuReady ? fmtSize(totals?.dedicatedUsedBytes ?? 0) : '—' }}
            <span v-if="gpuReady" class="ml-1 text-xs font-normal text-c-placeholder">
              / {{ fmtSize(host?.dedicatedTotalBytes ?? 0) }}
            </span>
          </div>
          <div class="mt-1 h-1 overflow-hidden rounded-full bg-c-fill">
            <div class="h-full rounded-full bg-violet-300 transition-[width] duration-500"
              :style="{ width: gpuReady ? barWidth(totals?.vramPercent ?? 0) : '0%' }" />
          </div>
        </section>
      </div>

      <!-- 全局分布饼图 -->
      <div class="grid shrink-0 grid-cols-1 gap-3 xl:grid-cols-3" style="height: 226px">
        <section class="wb-panel flex min-h-0 flex-col px-3 pb-2 pt-2.5">
          <div class="flex shrink-0 items-baseline justify-between">
            <h2 class="wb-section-title">{{ t('tools.proc.pieCpuTitle') }}</h2>
            <span class="text-[10.5px] text-c-placeholder">{{ t('tools.proc.pieCpuSub', { count: host?.logicalCpus ?? '—' }) }}</span>
          </div>
          <div class="min-h-0 flex-1">
            <EChart :option="cpuPieOption" />
          </div>
        </section>
        <section class="wb-panel flex min-h-0 flex-col px-3 pb-2 pt-2.5">
          <div class="flex shrink-0 items-baseline justify-between">
            <h2 class="wb-section-title">{{ t('tools.proc.pieMemTitle') }}</h2>
            <span class="text-[10.5px] text-c-placeholder">{{ t('tools.proc.pieMemSub') }}</span>
          </div>
          <div class="min-h-0 flex-1">
            <EChart :option="memPieOption" />
          </div>
        </section>
        <section class="wb-panel flex min-h-0 flex-col px-3 pb-2 pt-2.5">
          <div class="flex shrink-0 items-baseline justify-between">
            <h2 class="wb-section-title">{{ t('tools.proc.pieVramTitle') }}</h2>
            <span class="text-[10.5px] text-c-placeholder">{{ t('tools.proc.pieVramSub') }}</span>
          </div>
          <div class="min-h-0 flex-1">
            <EChart v-if="vramPieOption" :option="vramPieOption" />
            <div v-else class="flex h-full items-center justify-center text-xs text-c-placeholder">
              {{ t('tools.proc.pieVramUnavailable') }}
            </div>
          </div>
        </section>
      </div>

      <!-- 软件占用表 -->
      <section class="wb-panel flex min-h-[260px] flex-1 flex-col">
        <div class="flex shrink-0 flex-wrap items-center gap-2 border-b border-c-border-soft px-4 py-2.5">
          <h2 class="wb-section-title">{{ t('tools.proc.tableTitle') }}</h2>
          <span class="text-[11px] text-c-placeholder">
            {{ t('tools.proc.tableHint', { filtered: filteredApps.length, total: apps.length }) }}
          </span>
          <div class="ml-auto flex items-center gap-2">
            <el-tooltip :content="t('tools.proc.fillNamesTip')" placement="top">
              <el-button size="small" :loading="fillingNames" @click="fillNames">
                {{ t('tools.proc.fillNamesBtn') }}
              </el-button>
            </el-tooltip>
            <el-switch v-model="onlyGpu" size="small" :active-text="t('tools.proc.onlyGpu')" />
            <el-input
              v-model="keyword"
              size="small"
              :placeholder="t('tools.proc.searchPlaceholder')"
              clearable
              class="!w-52"
            >
              <template #prefix><el-icon><Search /></el-icon></template>
            </el-input>
          </div>
        </div>

        <!-- 中文标注解析状态：内置字典优先，AI 只补漏；未配置 AI 时明确说明留白原因 -->
        <div class="flex shrink-0 flex-wrap items-center gap-x-2 gap-y-0.5 border-b border-c-border-soft px-4 py-1.5 text-[10.5px]">
          <span class="shrink-0 font-medium text-c-muted">{{ t('tools.proc.zhLabelTitle') }}</span>
          <span
            class="min-w-0 truncate"
            :class="nameStatus?.aiEnabled ? 'text-emerald-400/90' : 'text-c-placeholder'"
          >
            {{ nameStatus?.message || t('tools.proc.zhLabelLoading') }}
          </span>
          <span class="ml-auto shrink-0 text-c-placeholder">
            {{
              t('tools.proc.zhLabelStats', {
                builtin: nameStatus?.builtinCount ?? '—',
                cached: nameStatus?.cachedCount ?? '—',
                pending: nameStatus?.pendingCount ?? '—',
              })
            }}
          </span>
        </div>

        <div ref="tableWrapRef" class="min-h-0 flex-1 px-1 pb-1">
          <el-table
            :data="filteredApps"
            :height="tableHeight"
            size="small"
            stripe
            highlight-current-row
            :row-class-name="() => 'wb-proc-row'"
            :default-sort="{ prop: 'cpuPercent', order: 'descending' }"
            :empty-text="t('tools.proc.emptyTable')"
            @row-click="openDetail"
          >
            <el-table-column prop="name" :label="t('tools.proc.colApp')" min-width="260" sortable>
              <template #default="{ row }">
                <div class="leading-tight">
                  <div class="flex min-w-0 items-center gap-1.5">
                    <span class="shrink-0 text-[12.5px] text-c-text">{{ row.name }}</span>
                    <!-- 中文标注：内置字典 / 本地缓存 / AI 补全；查不到就不显示，不写占位符 -->
                    <span
                      v-if="row.nameZh"
                      class="max-w-[132px] shrink truncate text-[10.5px] font-medium text-emerald-300/90"
                      :title="row.nameEn ? `${row.nameEn} · ${row.executable}` : row.executable"
                    >【{{ row.nameZh }}】</span>
                    <el-tag
                      v-if="monitorOpen && row.key === monitorKey"
                      size="small"
                      effect="light"
                      type="success"
                    >{{ t('tools.proc.monitoringTag') }}</el-tag>
                  </div>
                  <div class="mt-0.5 truncate text-[10.5px] text-c-placeholder">
                    {{ row.nameEn ? `${row.nameEn} · ` : '' }}{{ row.executable }} · {{ t('tools.proc.procCountInline', { count: row.processCount }) }}
                  </div>
                </div>
              </template>
            </el-table-column>

            <el-table-column prop="cpuPercent" :label="t('tools.proc.colCpu')" width="150" sortable>
              <template #default="{ row }">
                <div class="flex items-center gap-2">
                  <div class="h-1.5 w-16 shrink-0 overflow-hidden rounded-full bg-c-fill">
                    <div class="h-full rounded-full bg-amber-400 transition-[width] duration-500"
                      :style="{ width: barWidth(row.cpuPercent) }" />
                  </div>
                  <span class="w-12 shrink-0 font-mono text-[12px] text-c-secondary">
                    {{ fmtPct(row.cpuPercent) }}
                  </span>
                </div>
              </template>
            </el-table-column>

            <el-table-column prop="memoryBytes" :label="t('tools.proc.colMem')" width="150" sortable>
              <template #default="{ row }">
                <div class="leading-tight">
                  <div class="font-mono text-[12px] text-sky-300/90">{{ fmtSize(row.memoryBytes) }}</div>
                  <div class="text-[10.5px] text-c-placeholder">{{ t('tools.proc.hostShare', { pct: fmtPct(row.memoryPercent) }) }}</div>
                </div>
              </template>
            </el-table-column>

            <el-table-column prop="dedicatedUsedBytes" :label="t('tools.gpu.metricDedicated')" width="136" sortable>
              <template #default="{ row }">
                <span class="font-mono text-[12px] text-violet-300/90">
                  {{ gpuReady ? fmtSize(row.dedicatedUsedBytes) : '—' }}
                </span>
              </template>
            </el-table-column>

            <el-table-column prop="vramPercent" :label="t('tools.proc.colVramPct')" width="160" sortable>
              <template #default="{ row }">
                <div v-if="gpuReady" class="flex items-center gap-2">
                  <div class="h-1.5 w-14 shrink-0 overflow-hidden rounded-full bg-c-fill">
                    <div class="h-full rounded-full bg-violet-300 transition-[width] duration-500"
                      :style="{ width: barWidth(row.vramPercent) }" />
                  </div>
                  <span class="font-mono text-[12px] text-c-secondary">{{ fmtPct(row.vramPercent) }}</span>
                </div>
                <span v-else class="text-[12px] text-c-placeholder">—</span>
              </template>
            </el-table-column>

            <el-table-column prop="gpuPercent" :label="t('tools.gpu.metricUtil')" width="126" sortable>
              <template #default="{ row }">
                <span class="font-mono text-[12px] text-c-muted">
                  {{ gpuReady || host?.gpuAvailable ? fmtPct(row.gpuPercent) : '—' }}
                </span>
              </template>
            </el-table-column>

            <el-table-column prop="threadCount" :label="t('tools.proc.colThreads')" width="88" sortable>
              <template #default="{ row }">
                <span class="font-mono text-[12px] text-c-placeholder">{{ row.threadCount }}</span>
              </template>
            </el-table-column>

            <el-table-column :label="t('tools.common.actions')" width="236" fixed="right">
              <template #default="{ row }">
                <div class="flex items-center gap-1.5">
                  <el-button size="small" type="primary" plain @click.stop="openDetail(row)">
                    {{ t('tools.proc.detailBtn') }}
                  </el-button>
                  <el-button size="small" type="success" plain @click.stop="openMonitor(row)">
                    {{ t('tools.proc.monitorBtn') }}
                  </el-button>
                  <el-tooltip
                    v-if="row.protectedReason"
                    :content="t('tools.proc.protectedTip', { reason: row.protectedReason })"
                    placement="top"
                  >
                    <span><el-button size="small" type="danger" plain disabled>{{ t('tools.proc.endBtn') }}</el-button></span>
                  </el-tooltip>
                  <el-button
                    v-else
                    size="small"
                    type="danger"
                    plain
                    :loading="terminatingKey === row.key"
                    :disabled="terminatingKey !== ''"
                    @click.stop="confirmTerminate(row)"
                  >
                    {{ t('tools.proc.endBtn') }}
                  </el-button>
                </div>
              </template>
            </el-table-column>
          </el-table>
        </div>
      </section>

      <p class="shrink-0 pb-1 text-[10.5px] leading-relaxed text-c-placeholder">
        {{ t('tools.proc.footerNote') }}
      </p>
    </div>

    <!-- 详情抽屉 -->
    <el-drawer
      v-model="drawer"
      direction="rtl"
      size="72%"
      :with-header="false"
      append-to-body
      class="wb-process-drawer"
    >
      <div v-if="selected" class="flex h-full min-h-0 flex-col">
        <header class="shrink-0 border-b border-c-border-soft px-6 py-4">
          <div class="flex items-start justify-between gap-4">
            <div class="min-w-0">
              <div class="flex min-w-0 items-center gap-2">
                <h2 class="shrink-0 text-lg font-semibold text-c-strong">{{ selected.name }}</h2>
                <el-tag v-if="selected.nameZh" size="small" effect="light" type="success">
                  【{{ selected.nameZh }}】
                </el-tag>
                <el-tag size="small" effect="plain" type="info">
                  {{ t('tools.proc.procCountInline', { count: selected.processCount }) }}
                </el-tag>
              </div>
              <p class="mt-1 truncate text-xs text-c-placeholder" :title="selected.processes[0]?.executablePath">
                {{ selected.nameEn ? `${selected.nameEn} · ` : '' }}{{ selected.executable }} ·
                {{ selected.processes[0]?.executablePath || t('tools.proc.pathUnreadable') }}
              </p>
            </div>
            <div class="flex shrink-0 items-center gap-2">
              <el-tooltip
                v-if="selected.protectedReason"
                :content="t('tools.proc.protectedTip', { reason: selected.protectedReason })"
                placement="top"
              >
                <span><el-button size="small" type="danger" plain disabled>{{ t('tools.proc.endAppBtn') }}</el-button></span>
              </el-tooltip>
              <el-button
                v-else
                size="small"
                type="danger"
                plain
                :loading="terminatingKey === selected.key"
                :disabled="terminatingKey !== ''"
                @click="confirmTerminate(selected)"
              >
                {{ t('tools.proc.endAppBtn') }}
              </el-button>
              <el-button size="small" @click="drawer = false">{{ t('common.close') }}</el-button>
            </div>
          </div>
        </header>

        <div class="min-h-0 flex-1 overflow-y-auto px-6 py-4">
          <!-- 四项关键数值 -->
          <div class="grid grid-cols-2 gap-3 lg:grid-cols-4">
            <div class="wb-panel px-4 py-3">
              <div class="text-[11px] text-c-muted">{{ t('tools.gpu.drawer.cpuUsage') }}</div>
              <div class="mt-1 font-mono text-lg font-semibold text-amber-400">
                {{ fmtPct(selected.cpuPercent) }}
              </div>
            </div>
            <div class="wb-panel px-4 py-3">
              <div class="text-[11px] text-c-muted">{{ t('tools.proc.ringMemTitle') }}</div>
              <div class="mt-1 font-mono text-lg font-semibold text-sky-300">
                {{ fmtSize(selected.memoryBytes) }}
              </div>
            </div>
            <div class="wb-panel px-4 py-3">
              <div class="text-[11px] text-c-muted">{{ t('tools.gpu.metricDedicated') }}</div>
              <div class="mt-1 font-mono text-lg font-semibold text-violet-300">
                {{ gpuReady ? fmtSize(selected.dedicatedUsedBytes) : '—' }}
              </div>
            </div>
            <div class="wb-panel px-4 py-3">
              <div class="text-[11px] text-c-muted">{{ t('tools.gpu.metricUtil') }}</div>
              <div class="mt-1 font-mono text-lg font-semibold text-emerald-300">
                {{ host?.gpuAvailable ? fmtPct(selected.gpuPercent) : '—' }}
              </div>
            </div>
          </div>

          <!-- 单软件占整机份额环图 -->
          <h3 class="wb-section-title mb-2 mt-5">{{ t('tools.proc.ringSectionTitle') }}</h3>
          <div class="grid grid-cols-1 gap-3 lg:grid-cols-3" style="height: 190px">
            <section
              v-for="r in detailRings"
              :key="r.key"
              class="wb-panel flex min-h-0 flex-col px-3 pb-2 pt-2.5"
            >
              <span class="shrink-0 text-[11px] font-medium text-c-muted">{{ r.title }}</span>
              <div class="min-h-0 flex-1"><EChart :option="r.option" /></div>
            </section>
          </div>

          <!-- 各 PID 明细 -->
          <div class="mb-2 mt-5 flex items-baseline justify-between">
            <h3 class="wb-section-title">{{ t('tools.proc.pidSectionTitle') }}</h3>
            <span class="text-[10.5px] text-c-placeholder">
              {{ t('tools.proc.pidSectionSub', { count: detailProcesses.length }) }}
            </span>
          </div>
          <el-table :data="detailProcesses" size="small" stripe border :empty-text="t('tools.proc.emptyPidTable')">
            <el-table-column prop="pid" :label="t('tools.ports.colPid')" width="86" sortable>
              <template #default="{ row }">
                <span class="font-mono text-[12px] text-c-muted">{{ row.pid }}</span>
              </template>
            </el-table-column>
            <el-table-column prop="cpuPercent" :label="t('tools.proc.colCpu')" width="96" sortable>
              <template #default="{ row }">
                <span class="font-mono text-[12px] text-amber-300/90">{{ fmtPct(row.cpuPercent) }}</span>
              </template>
            </el-table-column>
            <el-table-column prop="memoryBytes" :label="t('tools.proc.colWorkingSet')" width="116" sortable>
              <template #default="{ row }">
                <span class="font-mono text-[12px] text-sky-300/90">{{ fmtSize(row.memoryBytes) }}</span>
              </template>
            </el-table-column>
            <el-table-column prop="privateBytes" :label="t('tools.proc.colPrivateBytes')" width="124" sortable>
              <template #default="{ row }">
                <span class="font-mono text-[12px] text-c-muted">{{ fmtSize(row.privateBytes) }}</span>
              </template>
            </el-table-column>
            <el-table-column prop="dedicatedUsedBytes" :label="t('tools.gpu.metricDedicated')" width="126" sortable>
              <template #default="{ row }">
                <span class="font-mono text-[12px] text-violet-300/90">
                  {{ gpuReady ? fmtSize(row.dedicatedUsedBytes) : '—' }}
                </span>
              </template>
            </el-table-column>
            <el-table-column prop="sharedUsedBytes" :label="t('tools.gpu.metricShared')" width="116" sortable>
              <template #default="{ row }">
                <span class="font-mono text-[12px] text-c-placeholder">
                  {{ gpuReady ? fmtSize(row.sharedUsedBytes) : '—' }}
                </span>
              </template>
            </el-table-column>
            <el-table-column prop="gpuPercent" :label="t('tools.proc.colGpuPct')" width="86" sortable>
              <template #default="{ row }">
                <span class="font-mono text-[12px] text-emerald-300/90">{{ fmtPct(row.gpuPercent) }}</span>
              </template>
            </el-table-column>
            <el-table-column prop="threadCount" :label="t('tools.proc.colThreads')" width="86" sortable>
              <template #default="{ row }">
                <span class="font-mono text-[12px] text-c-placeholder">{{ row.threadCount }}</span>
              </template>
            </el-table-column>
            <el-table-column prop="startedAt" :label="t('tools.proc.colStartedAt')" width="146">
              <template #default="{ row }">
                <span class="font-mono text-[11px] text-c-placeholder">{{ row.startedAt || '—' }}</span>
              </template>
            </el-table-column>
            <el-table-column :label="t('tools.proc.colStatus')" min-width="96">
              <template #default="{ row }">
                <el-tag v-if="row.restricted" size="small" effect="plain" type="warning">{{ t('tools.proc.statusRestricted') }}</el-tag>
                <span v-else class="text-[11px] text-c-placeholder">{{ t('tools.proc.statusNormal') }}</span>
              </template>
            </el-table-column>
          </el-table>
        </div>
      </div>

      <div v-else class="flex h-full items-center justify-center text-sm text-c-placeholder">
        {{ t('tools.proc.appExitedEmpty') }}
      </div>
    </el-drawer>

    <!-- 监听抽屉：后台采样 + CPU / 内存 / 显存折线，关闭即暂停（历史保留到应用退出） -->
    <ProcessMonitorDrawer
      :open="monitorOpen"
      :app-key="monitorKey"
      :app-name="monitorName"
      :gpu-ready="gpuReady"
      :host="host"
      @close="monitorOpen = false"
    />
  </div>
</template>

<style>
/* el-drawer 挂到 body 后不带 scoped 属性，这里用独特类名做全局覆盖 */
.wb-process-drawer.el-drawer {
  background: var(--c-surface);
}
.wb-process-drawer .el-drawer__body {
  padding: 0;
  overflow: hidden;
}
.wb-proc-table .wb-proc-row,
.wb-proc-row {
  cursor: pointer;
}
</style>

<script setup lang="ts">
/**
 * 设置页（系统管理 → 基础设置）。
 *
 * 负责两类可持久化配置：
 *   1. AI 大模型接入（多候选：按顺序优先，遇到限速自动切换并临时下线）
 *   2. GitHub 榜单自动更新（启动后延迟一次）
 *
 * 所有改动通过后端 SaveSettings 持久化：AI 配置（含每档密钥加密）写入本地
 * SQLite 库，榜单自动更新的延迟分钟数写入本地配置文件（configs/config.yaml）。
 */
import { computed, onActivated, onBeforeUnmount, onDeactivated, onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { ArrowDown } from '@element-plus/icons-vue'

import MusicLoginPanel from '@/components/MusicLoginPanel.vue'

import { useAppStore } from '@/stores/app'
import { useNavigationStore } from '@/stores/navigation'
import { useTabsStore } from '@/stores/tabs'

import {
  getSettings,
  saveSettings,
  testAICandidate,
  testAllAICandidates,
  fillPendingInterpretations,
  getAIModelStatus,
  clearAICooldowns,
  subscribeAIHealthStatus,
  quitApp,
} from '@/api/backend'
import {
  cancelPendingRestore,
  exportWorkbenchBackup,
  fetchBackupOverview,
  selectAndInspectBackup,
  stageWorkbenchRestore,
  subscribeAutoStartChanged,
} from '@/api/workbench'
import {
  AI_PROTOCOLS,
  AI_AUTO_CHECK_INTERVALS,
  TASKBAR_METRICS,
  TRAFFIC_BANDWIDTH_PRESETS,
  MODULE_ITEMS,
  defaultAINewsNotify,
  defaultModules,
  type AICandidate,
  type AIModelStatus,
  type AITestResult,
  type AppSettings,
  type ModuleSettings,
  type ResourceBarSettings,
} from '@/types/settings'
import { AINEWS_RESET_PROVIDERS } from '@/types/ainews'
import type { BackupInspectResult, BackupOverviewInfo } from '@/types/workbench'
import {
  extractProviderBadge,
  formatShortTime,
  isCandidateConfigured,
  maskKeyFingerprint,
  resolveCandidateHealth,
  shortModelTitle,
  summarizeAIHealth,
  type CandidateHealth,
} from '@/utils/ai-models'
import { formatNewsDateTime } from '@/utils/ainews'
import { isImeComposing } from '@/utils/ime'
import {
  SETTINGS_TABS,
  diffSettingsDirty,
  normalizeSettingsTab,
  snapshotSettingsSections,
  type SettingsSectionSnapshots,
  type SettingsTabKey,
} from '@/utils/settings-dirty'
import { formatBytesHuman } from '@/utils/workbench-handoff'

function defaultResourceBar(): ResourceBarSettings {
  return {
    showCpu: true,
    showMemory: true,
    showVram: true,
    showTraffic: true,
    showMinimize: true,
    confirmOnQuit: true,
    taskbarMetric: '',
    trafficBandwidthMbps: 0,
  }
}

const loading = ref(false)
const saving = ref(false)
const testingAll = ref(false)
const clearing = ref(false)

/**
 * AI 接入区块的折叠状态。
 *
 * 默认收起——这一块字段最多，一进设置页就铺满屏幕会挡住下方两个区块；
 * 用户手动展开/收起的选择记在 localStorage（纯前端 UI 偏好，不进后端配置）。
 */
const AI_FOLD_KEY = 'wb-settings-ai-expanded'

function readAIFolded(): boolean {
  try {
    // 只有用户主动展开过才写 '1'，读不到即视为收起
    return localStorage.getItem(AI_FOLD_KEY) !== '1'
  } catch {
    return true
  }
}

const SETTINGS_TAB_KEY = 'wb-settings-active-tab'

function readActiveTab(): SettingsTabKey {
  try {
    return normalizeSettingsTab(localStorage.getItem(SETTINGS_TAB_KEY))
  } catch {
    return 'ai'
  }
}

const activeTab = ref<SettingsTabKey>(readActiveTab())
const scrollContainerRef = ref<HTMLElement | null>(null)

function selectTab(key: SettingsTabKey): void {
  activeTab.value = key
  try {
    localStorage.setItem(SETTINGS_TAB_KEY, key)
  } catch {
    /* 隐私模式等场景忽略 */
  }
  scrollContainerRef.value?.scrollTo({ top: 0 })
}

function showSection(section: 'ai' | 'workspace' | 'automation' | 'data'): boolean {
  return activeTab.value === 'all' || activeTab.value === section
}

const aiFolded = ref(readAIFolded())
/** 在「AI 模型」专属分组内始终展开，仅在「全部」视图中允许折叠以压缩页面高度 */
const aiExpanded = computed(() => activeTab.value === 'ai' || !aiFolded.value)

function toggleAI(): void {
  aiFolded.value = !aiFolded.value
  try {
    localStorage.setItem(AI_FOLD_KEY, aiFolded.value ? '0' : '1')
  } catch {
    /* 隐私模式等场景忽略 */
  }
}

/** 各候选单独的测试进行中状态（按下标，支持同时测多个） */
const candidateTesting = reactive<Record<number, boolean>>({})
/** 各候选最近一次连通性测试结果（按下标） */
const testResults = reactive<Record<number, AITestResult>>({})
/** 后台自动可用性检查进行中标记（由后端 ai:status:updated 事件驱动） */
const autoChecking = ref(false)
/** 展开编辑态的候选下标集合（已配置模型默认收起为摘要行，点击某行展开编辑；新建空白行自动展开） */
const expandedCandidates = reactive<Record<number, boolean>>({})

const form = reactive<AppSettings>({
  ai: {
    enabled: false,
    timeoutSec: 60,
    autoCheckEnabled: true,
    autoCheckIntervalMin: 60,
    candidates: [],
  },
  autoRefreshMinutes: 0,
  autoInterpretOnFetch: false,
  autoStart: true,
  resourceBar: defaultResourceBar(),
  modules: defaultModules(),
  aiNewsNotify: defaultAINewsNotify(),
})
const autoStartSupported = ref(true)

/** 已保存基线快照：用于按分组精准显示未保存状态与模块变更提示 */
const savedSnapshot = ref<SettingsSectionSnapshots | null>(null)
const savedModules = ref<ModuleSettings | null>(null)
const dirtyState = computed(() => diffSettingsDirty(form, savedSnapshot.value))

function isTabDirty(key: SettingsTabKey): boolean {
  if (key === 'ai' || key === 'workspace' || key === 'automation') {
    return dirtyState.value.tabs[key]
  }
  return false
}

const aiNewsNotifyIntervals = [
  { label: '每 5 分钟（最密集）', value: 5 },
  { label: '每 10 分钟（推荐）', value: 10 },
  { label: '每 15 分钟', value: 15 },
  { label: '每 30 分钟', value: 30 },
  { label: '每 60 分钟', value: 60 },
]

// 备份与恢复状态
const backupOverview = ref<BackupOverviewInfo | null>(null)
const backupIncludeSecrets = ref(false)
const backupExporting = ref(false)
const backupInspecting = ref(false)
const backupStaging = ref(false)
const restoreDialogVisible = ref(false)
const inspectedBackup = ref<BackupInspectResult | null>(null)

const appStore = useAppStore()
const navStore = useNavigationStore()
const tabsStore = useTabsStore()

/** 各候选的限速冷却状态（后端进程内存，重启清空） */
const aiStatuses = ref<AIModelStatus[]>([])

// 自动更新预设：应用启动后延迟多少分钟采集一次（当天成功过就不再重复）
const refreshPresets = [
  { label: '关闭', value: 0 },
  { label: '启动后 1 分钟', value: 1 },
  { label: '启动后 3 分钟', value: 3 },
  { label: '启动后 5 分钟', value: 5 },
  { label: '启动后 10 分钟', value: 10 },
  { label: '启动后 30 分钟', value: 30 },
]

function newCandidate(): AICandidate {
  return { name: '', protocol: 'openai', baseURL: '', apiKey: '', model: '' }
}

function statusOf(i: number): AIModelStatus | undefined {
  return aiStatuses.value.find((s) => s.index === i)
}

function healthOf(i: number): CandidateHealth {
  return resolveCandidateHealth(form.ai.candidates[i], statusOf(i), testResults[i])
}

const cooldownCount = computed(() => aiStatuses.value.filter((s) => !s.available).length)

/** 诚实三态健康汇总：区分「已验证可用」「待检测」「冷却/失败」，避免未探测就误显示满格绿色 */
const aiHealth = computed(() => summarizeAIHealth(form.ai.candidates, aiStatuses.value, testResults))
const configuredCount = computed(() => aiHealth.value.total)
const verifiedCount = computed(() => aiHealth.value.verified)
const uncheckedCount = computed(() => aiHealth.value.unchecked)
const unavailableCount = computed(() => aiHealth.value.unavailable)
const latestCheckedLabel = computed(() => formatShortTime(aiHealth.value.latestCheckedAt))
const autoCheckIntervalLabel = computed(
  () =>
    AI_AUTO_CHECK_INTERVALS.find((item) => item.value === form.ai.autoCheckIntervalMin)?.label ??
    `每 ${form.ai.autoCheckIntervalMin} 分钟`,
)

// 环形图几何参数（三态：已验证=绿，冷却/失败=琥珀，待检测=中性底轨）
const donutR = 46
const donutW = 12
const donutC = 2 * Math.PI * donutR
const verifiedLen = computed(() =>
  configuredCount.value === 0 ? 0 : (verifiedCount.value / configuredCount.value) * donutC,
)
const verifiedDash = computed(() => `${verifiedLen.value} ${donutC}`)
const unavailLen = computed(() =>
  configuredCount.value === 0 ? 0 : (unavailableCount.value / configuredCount.value) * donutC,
)
const unavailDash = computed(() => `${unavailLen.value} ${donutC}`)
const unavailOffset = computed(() => -verifiedLen.value)

function isConfigured(i: number): boolean {
  return isCandidateConfigured(form.ai.candidates[i])
}

function isCandidateExpanded(i: number): boolean {
  return Boolean(expandedCandidates[i])
}

function toggleCandidateExpand(i: number): void {
  expandedCandidates[i] = !expandedCandidates[i]
}

const allCandidatesExpanded = computed(
  () =>
    form.ai.candidates.length > 0 &&
    form.ai.candidates.every((_, idx) => Boolean(expandedCandidates[idx])),
)

function toggleAllCandidatesExpanded(): void {
  const next = !allCandidatesExpanded.value
  form.ai.candidates.forEach((_, idx) => {
    expandedCandidates[idx] = next
  })
}

function resetExpandedForCandidates(): void {
  for (const k of Object.keys(expandedCandidates)) delete expandedCandidates[+k]
  // 全新空白行自动展开方便填写；已有配置默认收起为高辨识度摘要行，避免满屏雷同输入框
  form.ai.candidates.forEach((c, idx) => {
    if (!isCandidateConfigured(c)) {
      expandedCandidates[idx] = true
    }
  })
}

/** 增删 / 调整候选顺序后，旧的下标映射失效，清空逐条测试结果与进行中标记 */
function resetTestResults(): void {
  for (const k of Object.keys(testResults)) delete testResults[+k]
  for (const k of Object.keys(candidateTesting)) delete candidateTesting[+k]
}

async function refreshStatus(): Promise<void> {
  try {
    aiStatuses.value = await getAIModelStatus()
  } catch {
    aiStatuses.value = []
  }
}

async function load(): Promise<void> {
  loading.value = true
  try {
    const s = await getSettings()
    form.ai = {
      enabled: s.ai.enabled,
      timeoutSec: s.ai.timeoutSec || 60,
      autoCheckEnabled: s.ai.autoCheckEnabled ?? true,
      autoCheckIntervalMin: s.ai.autoCheckIntervalMin ?? 60,
      candidates: (s.ai.candidates ?? []).map((c) => ({ ...c })),
    }
    // 旧配置迁移后至少有一个候选；全新安装时给一行空白方便直接填写
    if (form.ai.candidates.length === 0) form.ai.candidates.push(newCandidate())
    resetExpandedForCandidates()
    form.autoRefreshMinutes = s.autoRefreshMinutes
    form.autoInterpretOnFetch = s.autoInterpretOnFetch ?? false
    form.autoStart = s.autoStart ?? true
    autoStartSupported.value = s.autoStartSupported ?? true
    // 旧版本没有该段或缺少新增字段时回退默认值，避免 reactive 表单出现 undefined 导致复选框失控
    form.resourceBar = {
      ...defaultResourceBar(),
      ...(s.resourceBar ?? {}),
      showTraffic: s.resourceBar?.showTraffic ?? true,
      confirmOnQuit: s.resourceBar?.confirmOnQuit ?? true,
      trafficBandwidthMbps: s.resourceBar?.trafficBandwidthMbps ?? 0,
    }
    form.modules = { ...defaultModules(), ...(s.modules ?? {}) }
    form.aiNewsNotify = {
      ...defaultAINewsNotify(),
      ...(s.aiNewsNotify ?? {}),
      providers: Array.isArray(s.aiNewsNotify?.providers)
        ? [...s.aiNewsNotify.providers]
        : defaultAINewsNotify().providers,
    }
    savedSnapshot.value = snapshotSettingsSections(form)
    savedModules.value = { ...form.modules }
    await Promise.all([refreshStatus(), refreshBackupOverview()])
  } catch (err) {
    ElMessage.error('读取设置失败：' + (err instanceof Error ? err.message : String(err)))
  } finally {
    loading.value = false
  }
}

function addCandidate(): void {
  const idx = form.ai.candidates.length
  form.ai.candidates.push(newCandidate())
  expandedCandidates[idx] = true
  // 下标变化后旧状态不再对应，清空避免错行标注
  aiStatuses.value = []
  resetTestResults()
}

function removeCandidate(i: number): void {
  form.ai.candidates.splice(i, 1)
  if (form.ai.candidates.length === 0) form.ai.candidates.push(newCandidate())
  resetExpandedForCandidates()
  aiStatuses.value = []
  resetTestResults()
}

function moveCandidate(i: number, delta: number): void {
  const j = i + delta
  const list = form.ai.candidates
  if (j < 0 || j >= list.length) return
  ;[list[i], list[j]] = [list[j], list[i]]
  const expI = Boolean(expandedCandidates[i])
  const expJ = Boolean(expandedCandidates[j])
  expandedCandidates[i] = expJ
  expandedCandidates[j] = expI
  aiStatuses.value = []
  resetTestResults()
}

async function onSave(): Promise<void> {
  saving.value = true
  try {
    const prevModules = savedModules.value ?? { ...form.modules }
    await saveSettings(form)
    savedSnapshot.value = snapshotSettingsSections(form)
    savedModules.value = { ...form.modules }
    await refreshStatus()

    // 模块开关即时生效：重新拉取按新开关过滤后的导航树。
    await appStore.refreshBootstrap()

    // 已打开但现已隐藏的模块标签同步关闭，避免残留入口。
    const visibleViewKeys = new Set<string>()
    for (const node of navStore.flatNodes) {
      if (node.viewKey) visibleViewKeys.add(node.viewKey)
    }
    tabsStore.closeWhere((tab) => !visibleViewKeys.has(tab.viewKey))

    const modulesChanged = MODULE_ITEMS.some((item) => prevModules[item.key] !== form.modules[item.key])
    ElMessage.success(
      modulesChanged
        ? '设置已保存；导航已即时更新，后端服务将在重启应用后按新配置加载'
        : '设置已保存',
    )
  } catch (err) {
    ElMessage.error('保存失败：' + (err instanceof Error ? err.message : String(err)))
  } finally {
    saving.value = false
  }
}

/** 测试单个候选的连通性（只测当前这一档，不论是否已保存） */
async function onTestCandidate(i: number): Promise<void> {
  if (!isConfigured(i)) {
    ElMessage.warning('请先填写该模型的 Base URL / 模型 / API Key 再测试')
    return
  }
  candidateTesting[i] = true
  try {
    const r = await testAICandidate(i, form)
    testResults[i] = r
    await refreshStatus()
    if (r.ok) {
      ElMessage.success(`「${r.name}」连接正常`)
    } else {
      ElMessage.error(`「${r.name}」连接失败：${r.message}`)
    }
  } catch (err) {
    testResults[i] = {
      index: i,
      name: form.ai.candidates[i]?.name || `模型 ${i + 1}`,
      model: '',
      ok: false,
      message: err instanceof Error ? err.message : String(err),
    }
    ElMessage.error('测试失败：' + (err instanceof Error ? err.message : String(err)))
  } finally {
    candidateTesting[i] = false
  }
}

/** 一键测试所有已配置候选的连通性，逐条回显结果 */
async function onTestAll(): Promise<void> {
  if (configuredCount.value === 0) {
    ElMessage.warning('请至少配置一个模型')
    return
  }
  testingAll.value = true
  try {
    const results = await testAllAICandidates(form)
    for (const r of results) {
      testResults[r.index] = r
    }
    const ok = results.filter((r) => r.ok).length
    const fail = results.length - ok
    if (fail === 0) {
      ElMessage.success(`全部 ${ok} 个模型连接正常`)
    } else {
      ElMessage.warning(`${ok} 个正常，${fail} 个失败；详情见各候选下方`)
    }
    await refreshStatus()
  } catch (err) {
    ElMessage.error('测试失败：' + (err instanceof Error ? err.message : String(err)))
  } finally {
    testingAll.value = false
  }
}

async function onClearCooldowns(): Promise<void> {
  clearing.value = true
  try {
    await clearAICooldowns()
    resetTestResults()
    await refreshStatus()
    ElMessage.success('已清除全部限速冷却，所有模型重新参与轮询')
  } catch (err) {
    ElMessage.error('清除失败：' + (err instanceof Error ? err.message : String(err)))
  } finally {
    clearing.value = false
  }
}

// ---------------------------------------------------------------------------
// 批量补全中文解读
// ---------------------------------------------------------------------------

/** 批量补全的仓库数（可在 UI 上调整） */
const fillLimit = ref(20)
/** 批量补全进行中 */
const filling = ref(false)

/**
 * 批量为「待写解读」的仓库生成中文解读。
 *
 * 与榜单页的逐条补全不同，这里走后端批量接口：
 * 解读写入工作台库的 repo_profiles，跨进程保留。
 */
async function onFillInterpretations(): Promise<void> {
  if (!form.ai.enabled) {
    ElMessage.warning('请先开启 AI 大模型接入')
    return
  }
  filling.value = true
  try {
    const r = await fillPendingInterpretations(fillLimit.value)
    const parts = [`共处理 ${r.total} 个仓库`]
    if (r.succeeded > 0) parts.push(`成功 ${r.succeeded} 个`)
    if (r.failed > 0) parts.push(`失败 ${r.failed} 个`)
    if (r.skipped > 0) parts.push(`跳过（无英文原文）${r.skipped} 个`)
    if (r.failed > 0) {
      const firstError = Object.values(r.errors ?? {})[0]
      ElMessage.warning({
        message: firstError ? `${parts.join('，')}；首个错误：${firstError}` : parts.join('，'),
        duration: 8000,
        showClose: true,
      })
    } else {
      ElMessage.success(parts.join('，'))
    }
    await refreshStatus()
  } catch (err) {
    ElMessage.error('批量补全失败：' + (err instanceof Error ? err.message : String(err)))
  } finally {
    filling.value = false
  }
}

// ---------------------------------------------------------------------------
// 工作台数据备份与安全恢复
// ---------------------------------------------------------------------------

async function refreshBackupOverview(): Promise<void> {
  try {
    backupOverview.value = await fetchBackupOverview()
  } catch {
    backupOverview.value = null
  }
}

async function onBackupExport(): Promise<void> {
  backupExporting.value = true
  try {
    const res = await exportWorkbenchBackup(backupIncludeSecrets.value)
    if (!res) return
    ElMessage.success(
      `备份已导出（${res.fileCount} 个文件，${formatBytesHuman(res.zipBytes)}）：${res.zipPath}`,
    )
    await refreshBackupOverview()
  } catch (err) {
    ElMessage.error('导出备份失败：' + (err instanceof Error ? err.message : String(err)))
  } finally {
    backupExporting.value = false
  }
}

async function onBackupSelectRestore(): Promise<void> {
  backupInspecting.value = true
  try {
    const inspected = await selectAndInspectBackup()
    if (!inspected) return
    inspectedBackup.value = inspected
    restoreDialogVisible.value = true
  } catch (err) {
    ElMessage.error('备份校验失败：' + (err instanceof Error ? err.message : String(err)))
  } finally {
    backupInspecting.value = false
  }
}

async function onBackupConfirmStage(): Promise<void> {
  if (!inspectedBackup.value) return
  backupStaging.value = true
  try {
    await stageWorkbenchRestore(inspectedBackup.value.zipPath)
    restoreDialogVisible.value = false
    inspectedBackup.value = null
    await refreshBackupOverview()
    ElMessage.success('备份已校验并暂存，重启应用后自动完成恢复（已自动留存恢复前安全快照）')
  } catch (err) {
    ElMessage.error('暂存恢复失败：' + (err instanceof Error ? err.message : String(err)))
  } finally {
    backupStaging.value = false
  }
}

async function onBackupCancelPending(): Promise<void> {
  try {
    await cancelPendingRestore()
    await refreshBackupOverview()
    ElMessage.success('已取消待生效的恢复任务')
  } catch (err) {
    ElMessage.error('取消失败：' + (err instanceof Error ? err.message : String(err)))
  }
}

async function onQuitToApplyRestore(): Promise<void> {
  await quitApp()
}

let shortcutBound = false

function onSaveShortcut(event: KeyboardEvent): void {
  if (isImeComposing(event)) return
  if (!(event.ctrlKey || event.metaKey) || event.altKey || event.shiftKey) return
  if (event.key.toLowerCase() !== 's') return
  if (tabsStore.activeTab?.viewKey !== 'settings') return
  if (restoreDialogVisible.value) return
  event.preventDefault()
  if (!loading.value && !saving.value) {
    void onSave()
  }
}

function bindSaveShortcut(): void {
  if (shortcutBound) return
  window.addEventListener('keydown', onSaveShortcut)
  shortcutBound = true
}

function unbindSaveShortcut(): void {
  if (!shortcutBound) return
  window.removeEventListener('keydown', onSaveShortcut)
  shortcutBound = false
}

let offAutoStartChanged: (() => void) | null = null
let offAIHealthStatus: (() => void) | null = null

onMounted(() => {
  bindSaveShortcut()
  offAIHealthStatus = subscribeAIHealthStatus((ev) => {
    autoChecking.value = Boolean(ev.checking)
    if (Array.isArray(ev.statuses) && !dirtyState.value.tabs.ai) {
      aiStatuses.value = ev.statuses
      if (!ev.checking) {
        // 后台自动探测刷新后，以最新后端状态为准清理过期的旧测试错误文本
        resetTestResults()
      }
    }
  })
  offAutoStartChanged = subscribeAutoStartChanged((enabled) => {
    const prev = form.autoStart
    form.autoStart = enabled
    if (savedSnapshot.value) {
      try {
        const base = JSON.parse(savedSnapshot.value.workspace) as Record<string, unknown>
        if (base.autoStart === prev || !dirtyState.value.tabs.workspace) {
          base.autoStart = enabled
          savedSnapshot.value = {
            ...savedSnapshot.value,
            workspace: JSON.stringify(base),
          }
        }
      } catch {
        /* 忽略非法快照 */
      }
    }
  })
  void load()
})
onActivated(() => {
  bindSaveShortcut()
  if (!loading.value && !dirtyState.value.tabs.ai) {
    void refreshStatus()
  }
})
onDeactivated(unbindSaveShortcut)
onBeforeUnmount(() => {
  unbindSaveShortcut()
  offAutoStartChanged?.()
  offAutoStartChanged = null
  offAIHealthStatus?.()
  offAIHealthStatus = null
})
</script>

<template>
  <div class="flex h-full min-h-0 flex-col overflow-hidden">
    <!-- 顶部固定栏：标题 + 分组切换，避免超长单页反复上下翻找 -->
    <header class="shrink-0 border-b border-c-border-soft bg-c-surface px-6 pb-2.5 pt-3.5">
      <div class="mx-auto max-w-3xl">
        <div class="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
          <h1 class="text-base font-semibold tracking-tight text-c-strong">基础设置</h1>
          <p class="text-[11.5px] text-c-muted">
            按分组快速定位配置，底部操作条常驻可随时保存（Ctrl+S）
          </p>
        </div>

        <nav
          class="mt-2.5 flex flex-wrap items-center gap-1"
          role="tablist"
          aria-label="设置分组"
        >
          <button
            v-for="tab in SETTINGS_TABS"
            :key="tab.key"
            type="button"
            role="tab"
            :aria-selected="activeTab === tab.key"
            class="settings-tab-btn"
            :class="{ 'is-active': activeTab === tab.key }"
            @click="selectTab(tab.key)"
          >
            <span>{{ tab.label }}</span>
            <span
              v-if="isTabDirty(tab.key)"
              class="h-1.5 w-1.5 shrink-0 rounded-full bg-amber-400"
              aria-label="有未保存更改"
            />
          </button>
        </nav>
      </div>
    </header>

    <!-- 中间独立滚动区 -->
    <div ref="scrollContainerRef" class="min-h-0 flex-1 overflow-auto">
      <div class="mx-auto max-w-3xl px-6 py-5">
        <el-skeleton v-if="loading" :rows="10" animated />

        <div v-else class="space-y-5">
          <!-- AI 接入：在「AI 模型」分组中直接展开，在「全部」视图中支持折叠收起 -->
          <section v-if="showSection('ai')" class="wb-card overflow-hidden">
            <div
              v-if="activeTab === 'all'"
              class="wb-collapse-head p-5"
              role="button"
              tabindex="0"
              :aria-expanded="!aiFolded"
              aria-controls="settings-ai-body"
              @click="toggleAI"
              @keydown.enter.prevent="toggleAI"
              @keydown.space.prevent="toggleAI"
            >
              <span class="wb-fold-chev mt-[3px]" :class="{ 'is-folded': aiFolded }" aria-hidden="true">
                <el-icon :size="12"><ArrowDown /></el-icon>
              </span>
              <div class="min-w-0 flex-1">
                <div class="flex flex-wrap items-center gap-x-2 gap-y-1">
                  <h2 class="text-sm font-semibold text-c-text">AI 大模型接入</h2>
                  <!-- 摘要只在收起态出现：展开后环形图的信息更完整，避免重复 -->
                  <template v-if="aiFolded">
                    <el-tag v-if="configuredCount === 0" size="small" type="info" effect="plain">
                      尚未配置模型
                    </el-tag>
                    <template v-else>
                      <span class="text-[11.5px] text-c-muted">
                        接入 <b class="font-semibold text-c-strong">{{ configuredCount }}</b> 个
                        <template v-if="verifiedCount > 0">
                          · 已验证 <b class="font-semibold text-emerald-400">{{ verifiedCount }}</b> 个
                        </template>
                        <template v-if="uncheckedCount > 0">
                          · 待检测 <b class="font-semibold text-c-secondary">{{ uncheckedCount }}</b> 个
                        </template>
                      </span>
                      <el-tag
                        v-if="unavailableCount > 0"
                        size="small"
                        type="warning"
                        effect="plain"
                      >
                        {{ unavailableCount }} 个冷却中
                      </el-tag>
                    </template>
                  </template>
                </div>
                <p
                  v-if="aiFolded && form.ai.enabled && configuredCount > 0 && unavailableCount === configuredCount"
                  class="mt-1 text-[11px] leading-relaxed text-amber-400"
                >
                  全部模型都在限速冷却中，展开可清除冷却或检查密钥。
                </p>
              </div>
              <!-- 开关放在折叠头内，需阻断冒泡，否则点开关会连带收起/展开 -->
              <div class="flex shrink-0 items-center gap-2" @click.stop @keydown.stop>
                <span v-if="aiFolded" class="text-[11px] text-c-placeholder">
                  {{ form.ai.enabled ? '已启用' : '已停用' }}
                </span>
                <el-switch v-model="form.ai.enabled" />
              </div>
            </div>

            <div v-else class="flex items-center justify-between gap-3 px-5 pb-3 pt-5">
              <h2 class="text-sm font-semibold text-c-text">AI 大模型接入</h2>
              <div class="flex shrink-0 items-center gap-2">
                <span class="text-[11px] text-c-placeholder">
                  {{ form.ai.enabled ? '已启用' : '已停用' }}
                </span>
                <el-switch v-model="form.ai.enabled" />
              </div>
            </div>

            <el-collapse-transition>
              <div v-show="aiExpanded" id="settings-ai-body" class="px-5 pb-5">
                <p class="text-xs text-c-placeholder">
                  开启后可使用榜单「批量补全解读」与股票 AI 投研，按列表顺序自动故障转移。单仓库的「AI 解读」按钮固定跳转 zread.ai，不受此开关影响。
                </p>

                <!-- 诚实三态健康概览：已验证（绿）/ 待检测（灰）/ 冷却失败（琥珀） -->
                <div class="mt-4 flex flex-wrap items-center gap-5 rounded-lg border border-c-border bg-c-bg p-4">
                  <div class="relative h-[108px] w-[108px] shrink-0">
                    <svg viewBox="0 0 112 112" class="h-full w-full -rotate-90">
                      <circle cx="56" cy="56" :r="donutR" fill="none" stroke="var(--c-surface-3)" :stroke-width="donutW" />
                      <circle
                        v-if="configuredCount > 0 && verifiedCount > 0"
                        cx="56" cy="56" :r="donutR" fill="none"
                        stroke="var(--c-success)" :stroke-width="donutW"
                        :stroke-dasharray="verifiedDash"
                        :stroke-linecap="verifiedCount === configuredCount ? 'butt' : 'round'"
                      />
                      <circle
                        v-if="configuredCount > 0 && unavailableCount > 0"
                        cx="56" cy="56" :r="donutR" fill="none"
                        stroke="var(--c-warning)" :stroke-width="donutW"
                        :stroke-dasharray="unavailDash"
                        :stroke-dashoffset="unavailOffset"
                        :stroke-linecap="unavailableCount === configuredCount ? 'butt' : 'round'"
                      />
                    </svg>
                    <div class="absolute inset-0 flex flex-col items-center justify-center text-center">
                      <template v-if="configuredCount === 0">
                        <span class="text-sm font-semibold text-c-muted">0</span>
                        <span class="text-[10px] text-c-placeholder">未配置</span>
                      </template>
                      <template v-else-if="verifiedCount === 0 && unavailableCount === 0">
                        <span class="text-sm font-semibold text-c-strong">待检测</span>
                        <span class="text-[10px] text-c-muted">{{ configuredCount }} 个模型</span>
                      </template>
                      <template v-else>
                        <span
                          class="font-mono text-lg font-semibold tabular-nums"
                          :class="verifiedCount > 0 ? 'text-c-strong' : 'text-amber-400'"
                        >
                          {{ verifiedCount }}/{{ configuredCount }}
                        </span>
                        <span class="text-[10px] text-c-muted">已验证</span>
                      </template>
                    </div>
                  </div>

                  <div class="min-w-0 flex-1">
                    <div class="flex flex-wrap items-center gap-x-5 gap-y-1 text-xs">
                      <div class="flex items-center gap-1.5">
                        <span class="text-c-muted">已配置</span>
                        <span class="font-mono font-semibold text-c-strong">{{ configuredCount }}</span>
                      </div>
                      <div class="flex items-center gap-1.5">
                        <span class="h-2 w-2 rounded-full bg-emerald-500" aria-hidden="true" />
                        <span class="text-c-muted">已验证</span>
                        <span class="font-mono font-semibold text-emerald-400">{{ verifiedCount }}</span>
                      </div>
                      <div v-if="uncheckedCount > 0" class="flex items-center gap-1.5">
                        <span class="h-2 w-2 rounded-full bg-c-border-strong" aria-hidden="true" />
                        <span class="text-c-muted">待检测</span>
                        <span class="font-mono font-semibold text-c-secondary">{{ uncheckedCount }}</span>
                      </div>
                      <div v-if="unavailableCount > 0" class="flex items-center gap-1.5">
                        <span class="h-2 w-2 rounded-full bg-amber-400" aria-hidden="true" />
                        <span class="text-c-muted">冷却/失败</span>
                        <span class="font-mono font-semibold text-amber-400">{{ unavailableCount }}</span>
                      </div>
                    </div>

                    <p class="mt-1.5 text-[11px] leading-relaxed text-c-placeholder">
                      <template v-if="autoChecking">
                        <span class="inline-flex items-center gap-1.5 text-brand-400">
                          <span class="h-1.5 w-1.5 animate-pulse rounded-full bg-brand-400" />
                          后台正在自动检查所有模型可用性…
                        </span>
                      </template>
                      <template v-else-if="latestCheckedLabel">
                        最近检查：<span class="font-mono text-c-secondary">{{ latestCheckedLabel }}</span>
                        <template v-if="form.ai.autoCheckEnabled">
                          · 自动检查已开启（{{ autoCheckIntervalLabel }}）
                        </template>
                        <template v-else> · 自动检查已关闭</template>
                      </template>
                      <template v-else>
                        尚未执行真实连通性探测；启动后或点击下方按钮检查后即显示实际可用数量，失败候选按 2/4/8/16/32 分钟退避冻结。
                      </template>
                    </p>

                    <div class="mt-3 flex flex-wrap items-center gap-2">
                      <el-button
                        size="small"
                        type="primary"
                        plain
                        :loading="testingAll || autoChecking"
                        @click="onTestAll"
                      >
                        {{ testingAll || autoChecking ? '检查中…' : '立即检查全部' }}
                      </el-button>
                      <el-button
                        size="small"
                        :loading="clearing"
                        :disabled="cooldownCount === 0"
                        @click="onClearCooldowns"
                      >
                        清除冷却{{ cooldownCount > 0 ? ` (${cooldownCount})` : '' }}
                      </el-button>
                      <el-button size="small" text @click="refreshStatus">刷新状态</el-button>
                    </div>
                  </div>
                </div>

                <!-- 紧凑控制条：自动检查可用性 + 全局超时 -->
                <div class="mt-3 flex flex-wrap items-center justify-between gap-x-5 gap-y-2.5 rounded-lg border border-c-border-soft bg-c-bg px-3.5 py-2.5">
                  <div class="flex flex-wrap items-center gap-2.5">
                    <el-switch v-model="form.ai.autoCheckEnabled" size="small" />
                    <span class="text-xs font-medium text-c-text">自动检查可用性</span>
                    <el-select
                      v-model="form.ai.autoCheckIntervalMin"
                      size="small"
                      :disabled="!form.ai.autoCheckEnabled"
                      class="!w-40"
                    >
                      <el-option
                        v-for="opt in AI_AUTO_CHECK_INTERVALS"
                        :key="opt.value"
                        :label="opt.label"
                        :value="opt.value"
                      />
                    </el-select>
                  </div>

                  <div class="flex items-center gap-2">
                    <span class="text-xs text-c-muted">单次超时</span>
                    <el-input-number
                      v-model="form.ai.timeoutSec"
                      size="small"
                      :min="10"
                      :max="600"
                      :step="10"
                      class="!w-28"
                    />
                    <span class="text-xs text-c-placeholder">秒</span>
                  </div>
                </div>
                <p class="mt-1.5 text-[11px] leading-relaxed text-c-placeholder">
                  开启自动检查后，应用启动约 10 秒自动探测真实连通性，定时复检会自动跳过冷却中的模型以节省额度（OpenRouter 等免费账号建议选「仅启动时检查」或 ≥60 分钟）。
                </p>

                <!-- 候选列表头：总览 + 一键展开/收起 + 添加模型 -->
                <div class="mb-2 mt-4 flex flex-wrap items-center justify-between gap-2">
                  <div class="flex items-baseline gap-2">
                    <span class="text-xs font-semibold text-c-secondary">模型候选列表</span>
                    <span class="text-[11px] text-c-placeholder">
                      按序号优先，点击条目展开编辑
                    </span>
                  </div>
                  <div class="flex items-center gap-1.5">
                    <el-button
                      v-if="form.ai.candidates.length > 1"
                      size="small"
                      text
                      @click="toggleAllCandidatesExpanded"
                    >
                      {{ allCandidatesExpanded ? '全部收起' : '全部展开' }}
                    </el-button>
                    <el-button size="small" type="primary" plain @click="addCandidate">+ 添加模型</el-button>
                  </div>
                </div>

                <!-- 高辨识度可折叠候选列表：默认紧凑摘要行，告别满屏雷同输入框 -->
                <div class="space-y-2">
                  <div
                    v-for="(c, i) in form.ai.candidates"
                    :key="i"
                    class="ai-model-row"
                    :class="[
                      `is-${healthOf(i).state}`,
                      { 'is-expanded': isCandidateExpanded(i) },
                    ]"
                  >
                    <div
                      class="ai-model-row__head"
                      role="button"
                      tabindex="0"
                      :aria-expanded="isCandidateExpanded(i)"
                      @click="toggleCandidateExpand(i)"
                      @keydown.enter.prevent="toggleCandidateExpand(i)"
                      @keydown.space.prevent="toggleCandidateExpand(i)"
                    >
                      <!-- 优先级序号徽章：#1 主用突出 -->
                      <span
                        class="ai-rank-pill"
                        :class="{ 'is-primary': i === 0 }"
                        :title="i === 0 ? '主用首选模型' : `第 ${i + 1} 顺位候选`"
                      >
                        #{{ i + 1 }}
                      </span>

                      <!-- 辨识信息主体：模型名 + 服务商色标 + 健康标签 + Key 指纹 -->
                      <div class="min-w-0 flex-1">
                        <div class="flex flex-wrap items-center gap-1.5">
                          <span class="truncate text-[13px] font-semibold text-c-strong">
                            {{ shortModelTitle(c, i) }}
                          </span>
                          <span
                            class="ai-provider-chip"
                            :class="`tone-${extractProviderBadge(c.baseURL, c.protocol).tone}`"
                          >
                            {{ extractProviderBadge(c.baseURL, c.protocol).label }}
                          </span>
                          <span
                            class="ai-status-chip"
                            :class="`is-${healthOf(i).state}`"
                          >
                            <span class="ai-status-dot" aria-hidden="true" />
                            <span>{{ healthOf(i).label }}</span>
                            <span v-if="healthOf(i).latencyText" class="font-mono opacity-80">
                              {{ healthOf(i).latencyText }}
                            </span>
                          </span>
                        </div>

                        <div class="mt-0.5 flex flex-wrap items-center gap-x-2 gap-y-0.5 font-mono text-[11px] text-c-placeholder">
                          <span v-if="c.model.trim()" class="max-w-[260px] truncate">
                            {{ c.model.trim() }}
                          </span>
                          <span v-if="c.model.trim()" class="opacity-45">·</span>
                          <span>{{ maskKeyFingerprint(c.apiKey) }}</span>
                        </div>

                        <div
                          v-if="healthOf(i).detail"
                          class="mt-1 line-clamp-1 text-[11px] leading-snug"
                          :class="healthOf(i).state === 'cooling' ? 'text-amber-400' : 'text-rose-400'"
                          :title="healthOf(i).detail"
                        >
                          {{ healthOf(i).detail }}
                        </div>
                      </div>

                      <!-- 右侧快捷操作（阻断冒泡避免误触展开） -->
                      <div class="flex shrink-0 items-center gap-0.5" @click.stop @keydown.stop>
                        <el-button
                          size="small"
                          text
                          :disabled="i === 0"
                          title="上移优先级"
                          class="!px-1.5"
                          @click="moveCandidate(i, -1)"
                        >↑</el-button>
                        <el-button
                          size="small"
                          text
                          :disabled="i === form.ai.candidates.length - 1"
                          title="下移优先级"
                          class="!px-1.5"
                          @click="moveCandidate(i, 1)"
                        >↓</el-button>
                        <el-button
                          size="small"
                          text
                          :disabled="candidateTesting[i]"
                          :loading="candidateTesting[i]"
                          class="!px-2"
                          @click="onTestCandidate(i)"
                        >测试</el-button>
                        <el-button
                          size="small"
                          text
                          type="danger"
                          class="!px-2"
                          @click="removeCandidate(i)"
                        >删除</el-button>
                        <button
                          type="button"
                          class="ai-expand-btn"
                          :class="{ 'is-open': isCandidateExpanded(i) }"
                          :aria-label="isCandidateExpanded(i) ? '收起编辑' : '展开编辑'"
                          :title="isCandidateExpanded(i) ? '收起' : '展开编辑'"
                          @click="toggleCandidateExpand(i)"
                        >
                          <el-icon :size="12"><ArrowDown /></el-icon>
                        </button>
                      </div>
                    </div>

                    <!-- 展开后的独立编辑区 -->
                    <el-collapse-transition>
                      <div v-show="isCandidateExpanded(i)" class="ai-model-row__body">
                        <div
                          v-if="healthOf(i).detail"
                          class="mb-3 rounded-md border px-2.5 py-1.5 text-[11px] leading-relaxed"
                          :class="
                            healthOf(i).state === 'cooling'
                              ? 'border-amber-500/30 bg-amber-500/10 text-amber-400'
                              : 'border-rose-500/30 bg-rose-500/10 text-rose-400'
                          "
                        >
                          {{ healthOf(i).detail }}
                        </div>

                        <el-form label-position="top" size="small" class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
                          <el-form-item label="显示名称（建议填写便于区分，如「OpenRouter-主号」）">
                            <el-input v-model="c.name" placeholder="留空默认显示模型短名" />
                          </el-form-item>
                          <el-form-item label="协议">
                            <el-select v-model="c.protocol" class="!w-full">
                              <el-option
                                v-for="p in AI_PROTOCOLS"
                                :key="p.value"
                                :label="p.label"
                                :value="p.value"
                              />
                            </el-select>
                          </el-form-item>
                          <el-form-item label="接口基址（Base URL）" class="sm:col-span-2">
                            <el-input
                              v-model="c.baseURL"
                              placeholder="留空=协议官方默认；如 https://openrouter.ai/api/v1 或本地 http://127.0.0.1:8008/v1"
                            />
                          </el-form-item>
                          <el-form-item label="模型 ID">
                            <el-input v-model="c.model" placeholder="如 openai/gpt-4o-mini 或 xxx:free" />
                          </el-form-item>
                          <el-form-item label="API Key">
                            <el-input
                              v-model="c.apiKey"
                              type="password"
                              show-password
                              placeholder="加密保存于本机 SQLite；本地模型可填任意非空字符串"
                            />
                          </el-form-item>
                        </el-form>
                      </div>
                    </el-collapse-transition>
                  </div>
                </div>

                <p class="mt-3 rounded-md border border-c-border-soft bg-c-bg px-3 py-2 text-[11px] leading-relaxed text-c-placeholder">
                  配额提示：OpenRouter 免费额度（50 次/UTC 日）按<b class="text-c-muted">账号 Key 共享</b>，同 Key 下换任意 <code>:free</code> 模型不会重置计数；建议混配不同账号 Key、Gemini 或本地模型（可借助上方「Key 尾号」快速辨别是否重复）。推理类模型建议关闭思考模式并将超时调至 180 秒以上。
                </p>

                <!-- 批量补全中文解读 -->
                <div class="mt-4 rounded-md border border-c-border bg-c-bg p-3">
                  <div class="flex items-center justify-between gap-3">
                    <div class="min-w-0">
                      <div class="text-xs font-medium text-c-secondary">批量补全中文解读</div>
                      <div class="mt-0.5 text-[11.5px] leading-relaxed text-c-placeholder">
                        为库中尚无中文解读的仓库批量生成「介绍 / 解决了什么」，写入本地数据库与解读缓存。
                      </div>
                    </div>
                    <div class="flex shrink-0 items-center gap-2">
                      <el-input-number v-model="fillLimit" :min="1" :max="200" :step="10" size="small" class="!w-28" />
                      <el-button size="small" type="warning" plain :loading="filling" @click="onFillInterpretations">
                        {{ filling ? '补全中…' : '开始补全' }}
                      </el-button>
                    </div>
                  </div>
                </div>
              </div>
            </el-collapse-transition>
        </section>

        <!-- 开机启动 -->
        <section v-if="showSection('workspace')" class="wb-card p-5">
          <div class="flex items-start justify-between gap-3">
            <div class="min-w-0">
              <h2 class="text-sm font-semibold text-c-text">开机启动</h2>
              <p class="mt-1 text-xs text-c-placeholder">
                默认开启。系统登录时自动启动百里觅码工作台，便于待办到点提醒、资源监控与每日榜单更新随时待命。
              </p>
            </div>
            <el-switch v-model="form.autoStart" :disabled="!autoStartSupported" />
          </div>

          <div class="mt-3 rounded-md border border-c-border bg-c-bg p-3 text-[11px] leading-relaxed text-c-muted">
            <div v-if="autoStartSupported">
              生效方式：写入当前用户的系统登录启动项（Windows 写入 <code>HKCU\...\Run</code>，无需管理员权限），
              并在程序移动位置后自动同步路径；也可在系统托盘右键菜单中直接快速开关。
            </div>
            <div v-else>
              当前运行环境不支持自动配置系统开机启动。
            </div>
          </div>
        </section>

        <!-- 模块插拔 -->
        <section v-if="showSection('workspace')" class="wb-card p-5">
          <h2 class="text-sm font-semibold text-c-text">模块插拔</h2>
          <p class="mt-1 text-xs text-c-placeholder">
            关闭父项后，左侧导航与所有跳转入口立即隐藏；后端服务与后台任务将在下次启动应用时不再加载，实现彻底卸载。
            「系统管理」包含本设置页，始终保留以确保可以随时恢复其他模块。
          </p>

          <div class="mt-4 grid gap-x-8 gap-y-3 sm:grid-cols-2">
            <div
              v-for="item in MODULE_ITEMS"
              :key="item.key"
              class="flex items-start justify-between gap-3"
            >
              <div class="min-w-0">
                <div class="text-[13px] font-medium text-c-text">{{ item.label }}</div>
                <div class="mt-0.5 text-[11px] leading-relaxed text-c-placeholder">
                  {{ item.description }}
                </div>
              </div>
              <el-switch v-model="form.modules[item.key]" size="small" />
            </div>
          </div>

          <div class="mt-3 rounded-md border border-c-border bg-c-bg p-3 text-[11px] leading-relaxed text-c-muted">
            提示：关闭模块不会删除本机数据；重新开启后即可再次访问。后端能力的彻底卸载在重启应用后生效。
          </div>
        </section>

        <!-- 榜单自动更新 -->
        <section v-if="showSection('automation')" class="wb-card p-5">
          <h2 class="text-sm font-semibold text-c-text">GitHub 榜单自动更新</h2>
          <p class="mt-1 text-xs text-c-placeholder">
            开启后，应用每次启动会延迟所设分钟数，在后台抓取一次榜单并写入本地数据库（与榜单页「更新数据」同一套采集逻辑）。
            同一自然日只要成功更新过一次就不再重复；失败不计数，下次启动仍会尝试。
          </p>

          <el-form label-position="top" class="mt-4">
            <el-form-item label="启动后延迟更新">
              <el-select v-model="form.autoRefreshMinutes" class="!w-64">
                <el-option
                  v-for="r in refreshPresets"
                  :key="r.value"
                  :label="r.label"
                  :value="r.value"
                />
              </el-select>
            </el-form-item>

            <el-form-item label="抓取后一次补全中文解读">
              <el-switch v-model="form.autoInterpretOnFetch" />
              <div class="mt-1 text-[11px] leading-relaxed text-c-placeholder">
                开启后，自动抓取成功即一次补完本次榜单中所有缺中文解读的仓库，不再按条数分批。
                需先在「AI 模型」中启用 AI 并配置模型；未启用、无密钥或补全失败时静默跳过，只写日志，不影响采集结果。
              </div>
            </el-form-item>
          </el-form>

          <div class="mt-2 rounded-md border border-c-border bg-c-bg p-3 text-[11.5px] leading-relaxed text-c-muted">
            <div class="mb-1 font-medium text-c-secondary">运行环境</div>
            <div>榜单数据源：工作台库（snapshots / repo_profiles）</div>
            <div class="mt-1">
              当天记忆：最近一次成功采集的日期保存在本机 SQLite，跨进程保留；手动更新与自动更新共用，
              同一自然日只采一次。只有采集成功才记，失败不会占用当天的名额。
            </div>
            <div class="mt-1 text-c-placeholder">
              采集由应用内的 Go 采集器直接完成（无需外部 Python 环境），只需本机能访问 trendshift.io；
              离线或被拦截时自动更新会失败，但不影响手动重读已有数据。
            </div>
            <div class="mt-1 text-c-placeholder">
              中文解读的补全结果会随「榜单已自动更新」提示一并展示；手动点「更新数据」不触发自动补全，
              仍可在榜单页使用「AI 补全」按钮。
            </div>
          </div>
        </section>

        <!-- 状态栏 / 任务栏 -->
        <section v-if="showSection('workspace')" class="wb-card p-5">
          <h2 class="text-sm font-semibold text-c-text">状态栏与任务栏</h2>
          <p class="mt-1 text-xs text-c-placeholder">
            选择底部状态栏常驻显示的实时资源数值（每 2 秒刷新，切换任意页面都可见），
            并可指定一项占用率显示到 Windows 任务栏按钮的进度条上。
          </p>

          <div class="mt-4">
            <div class="mb-2 text-xs text-c-secondary">状态栏显示</div>
            <div class="flex flex-wrap gap-x-6 gap-y-2">
              <el-checkbox v-model="form.resourceBar.showCpu">CPU 占用（全部核心）</el-checkbox>
              <el-checkbox v-model="form.resourceBar.showMemory">物理内存</el-checkbox>
              <el-checkbox v-model="form.resourceBar.showVram">专用显存</el-checkbox>
              <el-checkbox v-model="form.resourceBar.showTraffic">实时流量（下载/上传）</el-checkbox>
              <el-checkbox v-model="form.resourceBar.showMinimize">「最小化到托盘」按钮</el-checkbox>
            </div>
          </div>

          <div class="mt-3">
            <div class="mb-2 text-xs text-c-secondary">退出行为</div>
            <el-checkbox v-model="form.resourceBar.confirmOnQuit">
              点击状态栏退出按钮前弹窗确认（取消勾选或启用记忆模式后，点击将直接退出工作台）
            </el-checkbox>
          </div>

          <el-form label-position="top" class="mt-4 flex flex-wrap gap-x-6 gap-y-2">
            <el-form-item label="任务栏进度条显示">
              <el-select v-model="form.resourceBar.taskbarMetric" class="!w-64">
                <el-option
                  v-for="m in TASKBAR_METRICS"
                  :key="m.value"
                  :label="m.label"
                  :value="m.value"
                />
              </el-select>
            </el-form-item>

            <el-form-item
              v-if="form.resourceBar.taskbarMetric === 'traffic'"
              label="流量满格参考带宽"
            >
              <el-select v-model="form.resourceBar.trafficBandwidthMbps" class="!w-64">
                <el-option
                  v-for="b in TRAFFIC_BANDWIDTH_PRESETS"
                  :key="b.value"
                  :label="b.label"
                  :value="b.value"
                />
              </el-select>
            </el-form-item>
          </el-form>

          <div class="mt-2 rounded-md border border-c-border bg-c-bg p-3 text-[11.5px] leading-relaxed text-c-muted">
            <div class="mb-1 font-medium text-c-secondary">口径与行为</div>
            <div>
              CPU / 物理内存为当前软件汇总，专用显存取显卡全局读数，实时流量默认汇总活跃物理网卡（自动剔除虚拟/VPN/回环网卡防双计）；
              进度条按占用率着色（≥70% 黄、≥85% 红），选择流量时按「总吞吐 ÷ 参考带宽」换算进度条比例。
            </div>
            <div class="mt-1">
              选中一项后，任务栏按钮会同时显示「C 51%」「M 8.0G 22%」「G 2.2G 1%」「↓12.5M ↑420K」这样的缩写 + 数值
              （写入窗口标题，任务栏「不合并按钮」时可见），图标右下角另有半透明百分比或网速角标。
            </div>
            <div class="mt-1 text-c-placeholder">
              点击状态栏的最小化按钮或窗口右上角 X 都会隐藏到系统托盘，托盘悬浮提示与菜单概览仍每 2 秒更新数值；
              托盘右键菜单支持恢复窗口、快速前往各模块、直达基础设置、切换开机启动与外观主题、打开数据目录/日志或彻底退出。
            </div>
          </div>
        </section>

        <!-- AI 新闻额度重置桌面通知 -->
        <section v-if="showSection('automation')" class="wb-card p-5">
          <div class="flex items-start justify-between gap-3">
            <div class="min-w-0">
              <h2 class="text-sm font-semibold text-c-text">AI 新闻额度重置提醒</h2>
              <p class="mt-1 text-xs text-c-placeholder">
                后台按间隔以 ETag 条件请求检查所选产品的官方额度重置事件；仅对新增重置公告或首次确认推送桌面通知，首轮同步不会误弹历史记录。
              </p>
            </div>
            <el-switch v-model="form.aiNewsNotify.enabled" />
          </div>

          <div class="mt-4 space-y-3">
            <div>
              <div class="mb-2 text-xs text-c-secondary">关注产品</div>
              <el-checkbox-group v-model="form.aiNewsNotify.providers" class="flex flex-wrap gap-x-5 gap-y-2">
                <el-checkbox
                  v-for="p in AINEWS_RESET_PROVIDERS"
                  :key="p.key"
                  :value="p.key"
                >
                  {{ p.label }}（{{ p.accounts }}）
                </el-checkbox>
              </el-checkbox-group>
            </div>

            <el-form label-position="top">
              <el-form-item label="检查频率">
                <el-select v-model="form.aiNewsNotify.intervalMinutes" class="!w-64">
                  <el-option
                    v-for="opt in aiNewsNotifyIntervals"
                    :key="opt.value"
                    :label="opt.label"
                    :value="opt.value"
                  />
                </el-select>
              </el-form-item>
            </el-form>
          </div>

          <div class="mt-2 rounded-md border border-c-border bg-c-bg p-3 text-[11px] leading-relaxed text-c-muted">
            配额保护：默认每 10 分钟检查一次，4 个产品合计最多 24 次/小时（命中 304 不传正文），远低于 AIHOT 每小时 150 次访问上限。若关闭了「AI 新闻」模块，此轮询不会启动。
          </div>
        </section>

        <!-- 数据备份与安全恢复 -->
        <section v-if="showSection('data')" class="wb-card p-5">
          <div class="flex flex-wrap items-start justify-between gap-2">
            <div class="min-w-0">
              <h2 class="text-sm font-semibold text-c-text">工作台数据备份与恢复</h2>
              <p class="mt-1 text-xs text-c-placeholder">
                通过 SQLite 原生热快照将工作台库、配置与笔记图片打包为带 SHA-256 清单的 ZIP；恢复前自动留存安全快照，重启应用后原子替换，杜绝文件锁损坏。
              </p>
            </div>
            <el-button size="small" text @click="refreshBackupOverview">刷新统计</el-button>
          </div>

          <div
            v-if="backupOverview"
            class="mt-4 grid grid-cols-1 gap-2.5 rounded-md border border-c-border bg-c-bg p-3 text-xs sm:grid-cols-3"
          >
            <div>
              <div class="text-[11px] text-c-placeholder">工作台库</div>
              <div class="mt-0.5 font-mono font-medium text-c-strong">
                {{ formatBytesHuman(backupOverview.databaseBytes) }}
              </div>
            </div>
            <div>
              <div class="text-[11px] text-c-placeholder">笔记图片资源</div>
              <div class="mt-0.5 font-mono font-medium text-c-strong">
                {{ backupOverview.notesAssetCount }} 张 · {{ formatBytesHuman(backupOverview.notesAssetBytes) }}
              </div>
            </div>
            <div>
              <div class="text-[11px] text-c-placeholder">本地安全快照</div>
              <div class="mt-0.5 font-mono font-medium text-c-strong">
                {{ backupOverview.autoBackups.length }} 份
              </div>
            </div>
          </div>

          <!-- 待重启生效的恢复横幅 -->
          <div
            v-if="backupOverview?.pending"
            role="status"
            class="mt-3 space-y-2 rounded-md border border-amber-500/40 bg-amber-500/10 p-3 text-xs text-amber-300"
          >
            <div class="font-medium">已暂存备份恢复，重启应用后自动生效</div>
            <div class="break-all text-[11px] text-c-secondary">
              来源备份：{{ backupOverview.pending.sourceZip }}
            </div>
            <div v-if="backupOverview.pending.preRestoreBackup" class="break-all text-[11px] text-c-muted">
              恢复前安全快照：{{ backupOverview.pending.preRestoreBackup }}
            </div>
            <div class="flex flex-wrap items-center gap-2 pt-1">
              <el-button size="small" type="warning" @click="onQuitToApplyRestore">
                立即退出（重新打开即生效）
              </el-button>
              <el-button size="small" plain @click="onBackupCancelPending">
                取消本次恢复
              </el-button>
            </div>
          </div>

          <div class="mt-4 space-y-3">
            <el-checkbox v-model="backupIncludeSecrets">
              导出时同时包含加密密钥（AI API Key 与音乐凭证；仅建议用于私密换机迁移，默认不勾选）
            </el-checkbox>

            <div class="flex flex-wrap items-center gap-2.5">
              <el-button
                size="small"
                type="primary"
                plain
                :loading="backupExporting"
                @click="onBackupExport"
              >
                {{ backupExporting ? '导出中…' : '立即导出备份 (ZIP)' }}
              </el-button>
              <el-button
                size="small"
                :loading="backupInspecting"
                @click="onBackupSelectRestore"
              >
                {{ backupInspecting ? '校验中…' : '从备份包恢复…' }}
              </el-button>
            </div>
          </div>
        </section>

        <!-- 音乐凭证（扫码登录与状态展示；播放页等由后续 ticket 提供） -->
        <MusicLoginPanel v-if="showSection('data')" />
        </div>
      </div>
    </div>

    <!-- 底部常驻固定操作栏：修改任意参数后无需拉到页尾，随时一键保存或重置 -->
    <footer class="shrink-0 border-t border-c-border-soft bg-c-surface px-6 py-2.5">
      <div class="mx-auto flex max-w-3xl flex-wrap items-center justify-between gap-3">
        <div class="flex min-w-0 flex-1 items-center gap-2 text-xs">
          <template v-if="dirtyState.dirty">
            <span class="h-1.5 w-1.5 shrink-0 rounded-full bg-amber-400" aria-hidden="true" />
            <span class="truncate font-medium text-amber-400">
              有未保存的更改（{{ dirtyState.dirtyLabels.join('、') }}）
            </span>
          </template>
          <span v-else-if="activeTab === 'data'" class="truncate text-c-placeholder">
            备份导出、恢复与音乐扫码即时生效，无需点击保存。
          </span>
          <span v-else class="truncate text-c-placeholder">
            各档 API Key 已加密存入本机 SQLite，不会以明文写入配置文件。
          </span>
        </div>

        <div class="flex shrink-0 items-center gap-2.5">
          <el-button
            :disabled="loading || saving"
            :title="dirtyState.dirty ? '放弃未保存更改并重新读取' : '重新读取已保存设置'"
            @click="load"
          >
            重置
          </el-button>
          <el-button type="primary" :loading="saving" :disabled="loading" @click="onSave">
            <span>保存设置</span>
            <span class="ml-1.5 hidden font-mono text-[10.5px] opacity-80 sm:inline">Ctrl+S</span>
          </el-button>
        </div>
      </div>
    </footer>

    <!-- 恢复备份确认弹窗 -->
    <el-dialog v-model="restoreDialogVisible" title="确认从备份包恢复工作台数据" width="480px">
      <div v-if="inspectedBackup" class="space-y-2.5 text-xs leading-relaxed text-c-secondary">
        <p class="text-c-text">
          备份包已通过清单与 SHA-256 完整性校验。确认后会先自动为当前数据留存一份安全快照，然后暂存待恢复文件，<strong>下次启动应用时自动应用</strong>。
        </p>
        <div class="space-y-1 rounded-md border border-c-border bg-c-bg p-3">
          <div>备份时间：<span class="font-mono text-c-strong">{{ formatNewsDateTime(inspectedBackup.manifest.createdAt) }}</span></div>
          <div>来源版本：<span class="font-mono text-c-strong">{{ inspectedBackup.manifest.appVersion || '未知' }}</span></div>
          <div>
            文件数量：<span class="font-mono text-c-strong">{{ inspectedBackup.fileCount }}</span> 个（含笔记图片
            <span class="font-mono text-c-strong">{{ inspectedBackup.notesAssetCount }}</span> 张，共
            <span class="font-mono text-c-strong">{{ formatBytesHuman(inspectedBackup.totalBytes) }}</span>）
          </div>
          <div>
            密钥状态：
            <span :class="inspectedBackup.manifest.includesSecrets ? 'text-amber-400' : 'text-c-muted'">
              {{ inspectedBackup.manifest.includesSecrets ? '包含 AI 密钥与音乐凭证' : '不含密钥（恢复后需按需重填 API Key）' }}
            </span>
          </div>
        </div>
      </div>
      <template #footer>
        <el-button @click="restoreDialogVisible = false">取消</el-button>
        <el-button type="warning" :loading="backupStaging" @click="onBackupConfirmStage">
          {{ backupStaging ? '校验并暂存中…' : '确认暂存恢复' }}
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.settings-tab-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 28px;
  padding: 0 11px;
  border: 1px solid transparent;
  border-radius: 6px;
  background: transparent;
  color: var(--c-muted);
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
  transition: background-color 140ms ease, color 140ms ease, border-color 140ms ease;
}

.settings-tab-btn:hover {
  background: var(--c-hover);
  color: var(--c-strong);
}

.settings-tab-btn.is-active {
  border-color: var(--c-border);
  background: var(--c-elevated);
  color: var(--c-strong);
  font-weight: 600;
  box-shadow: var(--c-shadow-card);
}

.settings-tab-btn:focus-visible {
  outline: 2px solid rgb(var(--ac-brand-500));
  outline-offset: 1px;
}

/* AI 候选模型紧凑可折叠卡片：左侧状态竖条 + 服务商色标 + 展开高亮 */
.ai-model-row {
  overflow: hidden;
  border: 1px solid var(--c-border);
  border-left: 3px solid var(--c-border-strong);
  border-radius: 8px;
  background: var(--c-bg);
  transition: border-color 140ms ease, background-color 140ms ease, box-shadow 140ms ease;
}

.ai-model-row.is-verified {
  border-left-color: var(--c-success);
}

.ai-model-row.is-cooling {
  border-left-color: var(--c-warning);
}

.ai-model-row.is-failed {
  border-left-color: var(--c-danger);
}

.ai-model-row:hover {
  border-color: var(--c-border-strong);
}

.ai-model-row.is-verified:hover {
  border-left-color: var(--c-success);
}

.ai-model-row.is-cooling:hover {
  border-left-color: var(--c-warning);
}

.ai-model-row.is-failed:hover {
  border-left-color: var(--c-danger);
}

.ai-model-row.is-expanded {
  border-color: rgb(var(--ac-brand-500) / 0.42);
  box-shadow: var(--c-shadow-card);
}

.ai-model-row__head {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  cursor: pointer;
  transition: background-color 120ms ease;
}

.ai-model-row__head:hover {
  background: var(--c-hover);
}

.ai-model-row__body {
  border-top: 1px solid var(--c-border-soft);
  background: var(--c-surface-2);
  padding: 14px 16px 4px;
}

.ai-rank-pill {
  display: inline-flex;
  min-width: 28px;
  height: 22px;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  padding: 0 6px;
  border: 1px solid var(--c-border);
  border-radius: 5px;
  background: var(--c-surface-2);
  color: var(--c-muted);
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 11px;
  font-weight: 600;
}

.ai-rank-pill.is-primary {
  border-color: rgb(var(--ac-brand-500) / 0.36);
  background: rgb(var(--ac-brand-500) / 0.12);
  color: rgb(var(--ac-brand-400));
}

.ai-provider-chip {
  display: inline-flex;
  align-items: center;
  height: 19px;
  padding: 0 6px;
  border-radius: 4px;
  font-size: 10.5px;
  font-weight: 500;
  line-height: 1;
}

.ai-provider-chip.tone-indigo {
  background: rgba(79, 70, 229, 0.11);
  color: #4f46e5;
}

:global(html.dark) .ai-provider-chip.tone-indigo {
  background: rgba(129, 140, 248, 0.16);
  color: #a5b4fc;
}

.ai-provider-chip.tone-violet {
  background: rgb(var(--ac-violet-300) / 0.14);
  color: rgb(var(--ac-violet-300));
}

.ai-provider-chip.tone-sky {
  background: rgb(var(--ac-sky-300) / 0.14);
  color: rgb(var(--ac-sky-300));
}

.ai-provider-chip.tone-blue {
  background: rgba(37, 99, 235, 0.11);
  color: #2563eb;
}

:global(html.dark) .ai-provider-chip.tone-blue {
  background: rgba(96, 165, 250, 0.16);
  color: #93c5fd;
}

.ai-provider-chip.tone-amber {
  background: rgb(var(--ac-amber-500) / 0.14);
  color: rgb(var(--ac-amber-400));
}

.ai-provider-chip.tone-emerald {
  background: rgb(var(--ac-emerald-500) / 0.14);
  color: rgb(var(--ac-emerald-400));
}

.ai-provider-chip.tone-slate {
  background: var(--c-fill);
  color: var(--c-secondary);
}

.ai-status-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 19px;
  padding: 0 7px;
  border-radius: 999px;
  font-size: 10.5px;
  font-weight: 500;
  line-height: 1;
}

.ai-status-dot {
  width: 5px;
  height: 5px;
  border-radius: 999px;
  background: currentColor;
}

.ai-status-chip.is-verified {
  background: rgb(var(--ac-emerald-500) / 0.14);
  color: rgb(var(--ac-emerald-400));
}

.ai-status-chip.is-cooling {
  background: rgb(var(--ac-amber-500) / 0.15);
  color: rgb(var(--ac-amber-400));
}

.ai-status-chip.is-failed {
  background: rgb(var(--ac-rose-500) / 0.14);
  color: rgb(var(--ac-rose-400));
}

.ai-status-chip.is-unchecked,
.ai-status-chip.is-unconfigured {
  background: var(--c-fill);
  color: var(--c-muted);
}

.ai-expand-btn {
  display: inline-grid;
  width: 24px;
  height: 24px;
  margin-left: 2px;
  place-items: center;
  border-radius: 5px;
  color: var(--c-muted);
  transition: transform 160ms ease, background-color 120ms ease, color 120ms ease;
}

.ai-expand-btn:hover {
  background: var(--c-hover);
  color: var(--c-strong);
}

.ai-expand-btn.is-open {
  transform: rotate(180deg);
  color: var(--c-strong);
}
</style>

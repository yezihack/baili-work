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

import { useI18n } from '@/i18n'
import { useAppStore } from '@/stores/app'
import { useLocaleStore } from '@/stores/locale'
import { useNavigationStore } from '@/stores/navigation'
import { useTabsStore } from '@/stores/tabs'
import type { LocaleMode } from '@/utils/locale'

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
  openWorkbenchView,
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
  autoUpdate: { enabled: true },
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

const { t } = useI18n()
const localeStore = useLocaleStore()

const localeOptions = computed<Array<{ value: LocaleMode; label: string }>>(() => [
  { value: 'auto', label: `${t('locale.auto')} (${t(`locale.${localeStore.systemLocale}`)})` },
  { value: 'zh-CN', label: '简体中文' },
  { value: 'en', label: 'English' },
  { value: 'ja', label: '日本語' },
])

const aiNewsNotifyIntervals = computed(() => [
  { label: t('settings.notify.int.5'), value: 5 },
  { label: t('settings.notify.int.10'), value: 10 },
  { label: t('settings.notify.int.15'), value: 15 },
  { label: t('settings.notify.int.30'), value: 30 },
  { label: t('settings.notify.int.60'), value: 60 },
])

const localizedProtocols = computed(() =>
  AI_PROTOCOLS.map((p) => ({
    ...p,
    label: p.value === 'openai' ? t('settings.ai.protoOpenAI') : p.label,
  })),
)

const localizedModules = computed(() =>
  MODULE_ITEMS.map((item) => ({
    ...item,
    label: t(`settings.mod.${item.key}.label`),
    description: t(`settings.mod.${item.key}.desc`),
  })),
)

const localizedTaskbarMetrics = computed(() =>
  TASKBAR_METRICS.map((m) => ({
    ...m,
    label: t(`settings.taskbar.${m.value || 'none'}`),
  })),
)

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
const refreshPresets = computed(() => [
  { label: t('settings.trend.preset.0'), value: 0 },
  { label: t('settings.trend.preset.1'), value: 1 },
  { label: t('settings.trend.preset.3'), value: 3 },
  { label: t('settings.trend.preset.5'), value: 5 },
  { label: t('settings.trend.preset.10'), value: 10 },
  { label: t('settings.trend.preset.30'), value: 30 },
])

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
    form.autoUpdate = { enabled: s.autoUpdate?.enabled ?? true }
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
    ElMessage.error(
      t('settings.msg.loadFailed', { error: err instanceof Error ? err.message : String(err) }),
    )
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
    ElMessage.success(modulesChanged ? t('settings.msg.savedModules') : t('settings.msg.saved'))
  } catch (err) {
    ElMessage.error(
      t('settings.msg.saveFailed', { error: err instanceof Error ? err.message : String(err) }),
    )
  } finally {
    saving.value = false
  }
}

/** 测试单个候选的连通性（只测当前这一档，不论是否已保存） */
async function onTestCandidate(i: number): Promise<void> {
  if (!isConfigured(i)) {
    ElMessage.warning(t('settings.msg.fillBeforeTest'))
    return
  }
  candidateTesting[i] = true
  try {
    const r = await testAICandidate(i, form)
    testResults[i] = r
    await refreshStatus()
    if (r.ok) {
      ElMessage.success(t('settings.msg.candOk', { name: r.name }))
    } else {
      ElMessage.error(t('settings.msg.candFail', { name: r.name, msg: r.message }))
    }
  } catch (err) {
    testResults[i] = {
      index: i,
      name: form.ai.candidates[i]?.name || t('settings.ai.candidate', { n: i + 1 }),
      model: '',
      ok: false,
      message: err instanceof Error ? err.message : String(err),
    }
    ElMessage.error(
      t('settings.msg.testFailed', { error: err instanceof Error ? err.message : String(err) }),
    )
  } finally {
    candidateTesting[i] = false
  }
}

/** 一键测试所有已配置候选的连通性，逐条回显结果 */
async function onTestAll(): Promise<void> {
  if (configuredCount.value === 0) {
    ElMessage.warning(t('settings.msg.needOneModel'))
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
      ElMessage.success(t('settings.msg.allOk', { ok }))
    } else {
      ElMessage.warning(t('settings.msg.partialFail', { ok, fail }))
    }
    await refreshStatus()
  } catch (err) {
    ElMessage.error(
      t('settings.msg.testFailed', { error: err instanceof Error ? err.message : String(err) }),
    )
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
    ElMessage.success(t('settings.msg.cooldownCleared'))
  } catch (err) {
    ElMessage.error(
      t('settings.msg.clearFailed', { error: err instanceof Error ? err.message : String(err) }),
    )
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
    ElMessage.warning(t('settings.msg.enableAiFirst'))
    return
  }
  filling.value = true
  try {
    const r = await fillPendingInterpretations(fillLimit.value)
    const parts = [t('settings.msg.fillTotal', { n: r.total })]
    if (r.succeeded > 0) parts.push(t('settings.msg.fillOk', { n: r.succeeded }))
    if (r.failed > 0) parts.push(t('settings.msg.fillFail', { n: r.failed }))
    if (r.skipped > 0) parts.push(t('settings.msg.fillSkip', { n: r.skipped }))
    const summary = parts.join(', ')
    if (r.failed > 0) {
      const firstError = Object.values(r.errors ?? {})[0]
      ElMessage.warning({
        message: firstError ? t('settings.msg.fillFirstErr', { summary, err: firstError }) : summary,
        duration: 8000,
        showClose: true,
      })
    } else {
      ElMessage.success(summary)
    }
    await refreshStatus()
  } catch (err) {
    ElMessage.error(
      t('settings.msg.fillFailed', { error: err instanceof Error ? err.message : String(err) }),
    )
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
      t('settings.msg.backupExported', {
        files: res.fileCount,
        size: formatBytesHuman(res.zipBytes),
        path: res.zipPath,
      }),
    )
    await refreshBackupOverview()
  } catch (err) {
    ElMessage.error(
      t('settings.msg.backupExportFailed', { error: err instanceof Error ? err.message : String(err) }),
    )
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
    ElMessage.error(
      t('settings.msg.backupInspectFailed', { error: err instanceof Error ? err.message : String(err) }),
    )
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
    ElMessage.success(t('settings.msg.backupStaged'))
  } catch (err) {
    ElMessage.error(
      t('settings.msg.backupStageFailed', { error: err instanceof Error ? err.message : String(err) }),
    )
  } finally {
    backupStaging.value = false
  }
}

async function onBackupCancelPending(): Promise<void> {
  try {
    await cancelPendingRestore()
    await refreshBackupOverview()
    ElMessage.success(t('settings.msg.backupCancelled'))
  } catch (err) {
    ElMessage.error(
      t('settings.msg.backupCancelFailed', { error: err instanceof Error ? err.message : String(err) }),
    )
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
          <h1 class="text-base font-semibold tracking-tight text-c-strong">{{ t('settings.title') }}</h1>
          <p class="text-[11.5px] text-c-muted">
            {{ t('settings.headerHint') }}
          </p>
        </div>

        <nav
          class="mt-2.5 flex flex-wrap items-center gap-1"
          role="tablist"
          :aria-label="t('settings.tabGroupAria')"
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
            <span>{{ t(`settings.tab.${tab.key}`) }}</span>
            <span
              v-if="isTabDirty(tab.key)"
              class="h-1.5 w-1.5 shrink-0 rounded-full bg-amber-400"
              :aria-label="t('settings.dirtyDotAria')"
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
                  <h2 class="text-sm font-semibold text-c-text">{{ t('settings.ai.title') }}</h2>
                  <!-- 摘要只在收起态出现：展开后环形图的信息更完整，避免重复 -->
                  <template v-if="aiFolded">
                    <el-tag v-if="configuredCount === 0" size="small" type="info" effect="plain">
                      {{ t('settings.ai.notConfigured') }}
                    </el-tag>
                    <template v-else>
                      <span class="text-[11.5px] text-c-muted">
                        {{ t('settings.ai.summaryPrefix') }} <b class="font-semibold text-c-strong">{{ configuredCount }}</b> {{ t('settings.ai.summaryUnit') }}
                        <template v-if="verifiedCount > 0">
                          · {{ t('settings.ai.verified') }} <b class="font-semibold text-emerald-400">{{ verifiedCount }}</b> {{ t('settings.ai.summaryUnit') }}
                        </template>
                        <template v-if="uncheckedCount > 0">
                          · {{ t('settings.ai.unchecked') }} <b class="font-semibold text-c-secondary">{{ uncheckedCount }}</b> {{ t('settings.ai.summaryUnit') }}
                        </template>
                      </span>
                      <el-tag
                        v-if="unavailableCount > 0"
                        size="small"
                        type="warning"
                        effect="plain"
                      >
                        {{ t('settings.ai.coolingTag', { count: unavailableCount }) }}
                      </el-tag>
                    </template>
                  </template>
                </div>
                <p
                  v-if="aiFolded && form.ai.enabled && configuredCount > 0 && unavailableCount === configuredCount"
                  class="mt-1 text-[11px] leading-relaxed text-amber-400"
                >
                  {{ t('settings.ai.allCoolingWarn') }}
                </p>
              </div>
              <!-- 开关放在折叠头内，需阻断冒泡，否则点开关会连带收起/展开 -->
              <div class="flex shrink-0 items-center gap-2" @click.stop @keydown.stop>
                <span v-if="aiFolded" class="text-[11px] text-c-placeholder">
                  {{ form.ai.enabled ? t('common.enabled') : t('common.disabled') }}
                </span>
                <el-switch v-model="form.ai.enabled" />
              </div>
            </div>

            <div v-else class="flex items-center justify-between gap-3 px-5 pb-3 pt-5">
              <h2 class="text-sm font-semibold text-c-text">{{ t('settings.ai.title') }}</h2>
              <div class="flex shrink-0 items-center gap-2">
                <span class="text-[11px] text-c-placeholder">
                  {{ form.ai.enabled ? t('common.enabled') : t('common.disabled') }}
                </span>
                <el-switch v-model="form.ai.enabled" />
              </div>
            </div>

            <el-collapse-transition>
              <div v-show="aiExpanded" id="settings-ai-body" class="px-5 pb-5">
                <p class="text-xs text-c-placeholder">
                  {{ t('settings.ai.desc') }}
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
                        <span class="text-[10px] text-c-placeholder">{{ t('settings.ai.unconfiguredShort') }}</span>
                      </template>
                      <template v-else-if="verifiedCount === 0 && unavailableCount === 0">
                        <span class="text-sm font-semibold text-c-strong">{{ t('settings.ai.unchecked') }}</span>
                        <span class="text-[10px] text-c-muted">{{ t('settings.ai.countVal', { count: configuredCount }) }}</span>
                      </template>
                      <template v-else>
                        <span
                          class="font-mono text-lg font-semibold tabular-nums"
                          :class="verifiedCount > 0 ? 'text-c-strong' : 'text-amber-400'"
                        >
                          {{ verifiedCount }}/{{ configuredCount }}
                        </span>
                        <span class="text-[10px] text-c-muted">{{ t('settings.ai.verified') }}</span>
                      </template>
                    </div>
                  </div>

                  <div class="min-w-0 flex-1">
                    <div class="flex flex-wrap items-center gap-x-5 gap-y-1 text-xs">
                      <div class="flex items-center gap-1.5">
                        <span class="text-c-muted">{{ t('settings.ai.configuredLabel') }}</span>
                        <span class="font-mono font-semibold text-c-strong">{{ configuredCount }}</span>
                      </div>
                      <div class="flex items-center gap-1.5">
                        <span class="h-2 w-2 rounded-full bg-emerald-500" aria-hidden="true" />
                        <span class="text-c-muted">{{ t('settings.ai.verified') }}</span>
                        <span class="font-mono font-semibold text-emerald-400">{{ verifiedCount }}</span>
                      </div>
                      <div v-if="uncheckedCount > 0" class="flex items-center gap-1.5">
                        <span class="h-2 w-2 rounded-full bg-c-border-strong" aria-hidden="true" />
                        <span class="text-c-muted">{{ t('settings.ai.unchecked') }}</span>
                        <span class="font-mono font-semibold text-c-secondary">{{ uncheckedCount }}</span>
                      </div>
                      <div v-if="unavailableCount > 0" class="flex items-center gap-1.5">
                        <span class="h-2 w-2 rounded-full bg-amber-400" aria-hidden="true" />
                        <span class="text-c-muted">{{ t('settings.ai.coolingLabel') }}</span>
                        <span class="font-mono font-semibold text-amber-400">{{ unavailableCount }}</span>
                      </div>
                    </div>

                    <p class="mt-1.5 text-[11px] leading-relaxed text-c-placeholder">
                      <template v-if="autoChecking">
                        <span class="inline-flex items-center gap-1.5 text-brand-400">
                          <span class="h-1.5 w-1.5 animate-pulse rounded-full bg-brand-400" />
                          {{ t('settings.ai.autoCheckingNow') }}
                        </span>
                      </template>
                      <template v-else-if="latestCheckedLabel">
                        {{ t('settings.ai.lastChecked') }}<span class="font-mono text-c-secondary">{{ latestCheckedLabel }}</span>
                        <template v-if="form.ai.autoCheckEnabled">
                          · {{ t('settings.ai.autoCheckOn', { interval: autoCheckIntervalLabel }) }}
                        </template>
                        <template v-else> · {{ t('settings.ai.autoCheckOff') }}</template>
                      </template>
                      <template v-else>
                        {{ t('settings.ai.donutNote') }}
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
                        {{ testingAll || autoChecking ? t('settings.ai.testingAll') : t('settings.ai.testAll') }}
                      </el-button>
                      <el-button
                        size="small"
                        :loading="clearing"
                        :disabled="cooldownCount === 0"
                        @click="onClearCooldowns"
                      >
                        {{ t('settings.ai.clearCooldown') }}{{ cooldownCount > 0 ? ` (${cooldownCount})` : '' }}
                      </el-button>
                      <el-button size="small" text @click="refreshStatus">{{ t('common.refresh') }}</el-button>
                    </div>
                  </div>
                </div>

                <!-- 紧凑控制条：自动检查可用性 + 全局超时 -->
                <div class="mt-3 flex flex-wrap items-center justify-between gap-x-5 gap-y-2.5 rounded-lg border border-c-border-soft bg-c-bg px-3.5 py-2.5">
                  <div class="flex flex-wrap items-center gap-2.5">
                    <el-switch v-model="form.ai.autoCheckEnabled" size="small" />
                    <span class="text-xs font-medium text-c-text">{{ t('settings.ai.autoCheckLabel') }}</span>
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
                    <span class="text-xs text-c-muted">{{ t('settings.ai.timeoutLabel') }}</span>
                    <el-input-number
                      v-model="form.ai.timeoutSec"
                      size="small"
                      :min="10"
                      :max="600"
                      :step="10"
                      class="!w-28"
                    />
                  </div>
                </div>
                <p class="mt-1.5 text-[11px] leading-relaxed text-c-placeholder">
                  {{ t('settings.ai.autoCheckNote') }}
                </p>

                <!-- 候选列表头：总览 + 一键展开/收起 + 添加模型 -->
                <div class="mb-2 mt-4 flex flex-wrap items-center justify-between gap-2">
                  <div class="flex items-baseline gap-2">
                    <span class="text-xs font-semibold text-c-secondary">{{ t('settings.ai.candidateListTitle') }}</span>
                    <span class="text-[11px] text-c-placeholder">
                      {{ t('settings.ai.orderTip') }}
                    </span>
                  </div>
                  <div class="flex items-center gap-1.5">
                    <el-button
                      v-if="form.ai.candidates.length > 1"
                      size="small"
                      text
                      @click="toggleAllCandidatesExpanded"
                    >
                      {{ allCandidatesExpanded ? t('common.collapse') : t('common.expand') }}
                    </el-button>
                    <el-button size="small" type="primary" plain @click="addCandidate">{{ t('settings.ai.addCandidate') }}</el-button>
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
                        :title="t('settings.ai.candidate', { n: i + 1 })"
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
                          class="!px-1.5"
                          @click="moveCandidate(i, -1)"
                        >↑</el-button>
                        <el-button
                          size="small"
                          text
                          :disabled="i === form.ai.candidates.length - 1"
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
                        >{{ t('settings.ai.testConn') }}</el-button>
                        <el-button
                          size="small"
                          text
                          type="danger"
                          class="!px-2"
                          @click="removeCandidate(i)"
                        >{{ t('common.delete') }}</el-button>
                        <button
                          type="button"
                          class="ai-expand-btn"
                          :class="{ 'is-open': isCandidateExpanded(i) }"
                          :aria-label="isCandidateExpanded(i) ? t('common.collapse') : t('common.expand')"
                          :title="isCandidateExpanded(i) ? t('common.collapse') : t('common.expand')"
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
                          <el-form-item :label="t('settings.ai.fieldName')">
                            <el-input v-model="c.name" :placeholder="t('settings.ai.fieldNamePh')" />
                          </el-form-item>
                          <el-form-item :label="t('settings.ai.fieldProto')">
                            <el-select v-model="c.protocol" class="!w-full">
                              <el-option
                                v-for="p in localizedProtocols"
                                :key="p.value"
                                :label="p.label"
                                :value="p.value"
                              />
                            </el-select>
                          </el-form-item>
                          <el-form-item :label="t('settings.ai.fieldBaseURL')" class="sm:col-span-2">
                            <el-input
                              v-model="c.baseURL"
                              :placeholder="t('settings.ai.fieldBaseURLPh')"
                            />
                          </el-form-item>
                          <el-form-item :label="t('settings.ai.fieldModel')">
                            <el-input v-model="c.model" :placeholder="t('settings.ai.fieldModelPh')" />
                          </el-form-item>
                          <el-form-item :label="t('settings.ai.fieldApiKey')">
                            <el-input
                              v-model="c.apiKey"
                              type="password"
                              show-password
                              :placeholder="t('settings.ai.fieldApiKeyPh')"
                            />
                          </el-form-item>
                        </el-form>
                      </div>
                    </el-collapse-transition>
                  </div>
                </div>

                <p class="mt-3 rounded-md border border-c-border-soft bg-c-bg px-3 py-2 text-[11px] leading-relaxed text-c-placeholder">
                  {{ t('settings.ai.openrouterNote') }}
                </p>

                <!-- 批量补全中文解读 -->
                <div class="mt-4 rounded-md border border-c-border bg-c-bg p-3">
                  <div class="flex items-center justify-between gap-3">
                    <div class="min-w-0">
                      <div class="text-xs font-medium text-c-secondary">{{ t('settings.ai.batchTitle') }}</div>
                      <div class="mt-0.5 text-[11.5px] leading-relaxed text-c-placeholder">
                        {{ t('settings.ai.batchDesc') }}
                      </div>
                    </div>
                    <div class="flex shrink-0 items-center gap-2">
                      <el-input-number v-model="fillLimit" :min="1" :max="200" :step="10" size="small" class="!w-28" />
                      <el-button size="small" type="warning" plain :loading="filling" @click="onFillInterpretations">
                        {{ filling ? t('settings.ai.filling') : t('settings.ai.fillStart') }}
                      </el-button>
                    </div>
                  </div>
                </div>
              </div>
            </el-collapse-transition>
          </section>

          <!-- 界面语言（跟随系统 / 简体中文 / English / 日本語，即时生效） -->
          <section v-if="showSection('workspace')" class="wb-card p-5">
            <div class="flex flex-wrap items-start justify-between gap-3">
              <div class="min-w-0 flex-1">
                <h2 class="text-sm font-semibold text-c-text">{{ t('settings.lang.title') }}</h2>
                <p class="mt-1 text-xs text-c-placeholder">
                  {{ t('settings.lang.desc') }}
                </p>
              </div>
              <el-radio-group
                :model-value="localeStore.mode"
                size="small"
                @update:model-value="(v: string | number | boolean | undefined) => localeStore.setMode(v as LocaleMode)"
              >
                <el-radio-button
                  v-for="opt in localeOptions"
                  :key="opt.value"
                  :value="opt.value"
                >
                  {{ opt.label }}
                </el-radio-button>
              </el-radio-group>
            </div>
            <p class="mt-3 text-[11px] text-c-muted">
              {{ t('settings.lang.systemNote', { lang: t(`locale.${localeStore.systemLocale}`) }) }}
            </p>
          </section>

          <!-- 开机启动 -->
          <section v-if="showSection('workspace')" class="wb-card p-5">
            <div class="flex items-start justify-between gap-3">
              <div class="min-w-0">
                <h2 class="text-sm font-semibold text-c-text">{{ t('settings.autoStart.title') }}</h2>
                <p class="mt-1 text-xs text-c-placeholder">
                  {{ t('settings.autoStart.desc') }}
                </p>
              </div>
              <el-switch v-model="form.autoStart" :disabled="!autoStartSupported" />
            </div>

            <div class="mt-3 rounded-md border border-c-border bg-c-bg p-3 text-[11px] leading-relaxed text-c-muted">
              <div v-if="autoStartSupported">
                {{ t('settings.autoStart.supportedNote') }}
              </div>
              <div v-else>
                {{ t('settings.autoStart.unsupportedNote') }}
              </div>
            </div>
          </section>

          <!-- 应用更新 -->
          <section v-if="showSection('workspace')" class="wb-card p-5">
            <div class="flex items-start justify-between gap-3">
              <div class="min-w-0">
                <h2 class="text-sm font-semibold text-c-text">{{ t('settings.update.title') }}</h2>
                <p class="mt-1 text-xs text-c-placeholder">
                  {{ t('settings.update.desc') }}
                </p>
              </div>
              <el-switch v-model="form.autoUpdate.enabled" />
            </div>

            <div class="mt-3 rounded-md border border-c-border bg-c-bg p-3 text-[11px] leading-relaxed text-c-muted">
              {{ t('settings.update.note') }}
              <el-button class="ml-1" link type="primary" size="small" @click="openWorkbenchView('about')">
                {{ t('settings.update.openAbout') }}
              </el-button>
            </div>
          </section>

          <!-- 模块插拔 -->
        <section v-if="showSection('workspace')" class="wb-card p-5">
          <h2 class="text-sm font-semibold text-c-text">{{ t('settings.modules.title') }}</h2>
          <p class="mt-1 text-xs text-c-placeholder">
            {{ t('settings.modules.desc') }}
          </p>

          <div class="mt-4 grid gap-x-8 gap-y-3 sm:grid-cols-2">
            <div
              v-for="item in localizedModules"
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
            {{ t('settings.modules.hint') }}
          </div>
        </section>

        <!-- 榜单自动更新 -->
        <section v-if="showSection('automation')" class="wb-card p-5">
          <h2 class="text-sm font-semibold text-c-text">{{ t('settings.trend.title') }}</h2>
          <p class="mt-1 text-xs text-c-placeholder">
            {{ t('settings.trend.desc') }}
          </p>

          <el-form label-position="top" class="mt-4">
            <el-form-item :label="t('settings.trend.delayLabel')">
              <el-select v-model="form.autoRefreshMinutes" class="!w-64">
                <el-option
                  v-for="r in refreshPresets"
                  :key="r.value"
                  :label="r.label"
                  :value="r.value"
                />
              </el-select>
            </el-form-item>

            <el-form-item :label="t('settings.trend.autoInterpretLabel')">
              <el-switch v-model="form.autoInterpretOnFetch" />
              <div class="mt-1 text-[11px] leading-relaxed text-c-placeholder">
                {{ t('settings.trend.autoInterpretDesc') }}
              </div>
            </el-form-item>
          </el-form>

          <div class="mt-2 rounded-md border border-c-border bg-c-bg p-3 text-[11.5px] leading-relaxed text-c-muted">
            <div class="mb-1 font-medium text-c-secondary">{{ t('settings.trend.envTitle') }}</div>
            <div>{{ t('settings.trend.envSource') }}</div>
            <div class="mt-1">{{ t('settings.trend.envMemory') }}</div>
            <div class="mt-1 text-c-placeholder">{{ t('settings.trend.envCollector') }}</div>
          </div>
        </section>

        <!-- 状态栏 / 任务栏 -->
        <section v-if="showSection('workspace')" class="wb-card p-5">
          <h2 class="text-sm font-semibold text-c-text">{{ t('settings.resBar.title') }}</h2>
          <p class="mt-1 text-xs text-c-placeholder">
            {{ t('settings.resBar.desc') }}
          </p>

          <div class="mt-4">
            <div class="mb-2 text-xs text-c-secondary">{{ t('settings.resBar.showLabel') }}</div>
            <div class="flex flex-wrap gap-x-6 gap-y-2">
              <el-checkbox v-model="form.resourceBar.showCpu">{{ t('settings.resBar.cpu') }}</el-checkbox>
              <el-checkbox v-model="form.resourceBar.showMemory">{{ t('settings.resBar.mem') }}</el-checkbox>
              <el-checkbox v-model="form.resourceBar.showVram">{{ t('settings.resBar.vram') }}</el-checkbox>
              <el-checkbox v-model="form.resourceBar.showTraffic">{{ t('settings.resBar.traffic') }}</el-checkbox>
              <el-checkbox v-model="form.resourceBar.showMinimize">{{ t('settings.resBar.minimize') }}</el-checkbox>
            </div>
          </div>

          <div class="mt-3">
            <div class="mb-2 text-xs text-c-secondary">{{ t('settings.resBar.quitLabel') }}</div>
            <el-checkbox v-model="form.resourceBar.confirmOnQuit">
              {{ t('settings.resBar.confirmOnQuit') }}
            </el-checkbox>
          </div>

          <el-form label-position="top" class="mt-4 flex flex-wrap gap-x-6 gap-y-2">
            <el-form-item :label="t('settings.resBar.taskbarLabel')">
              <el-select v-model="form.resourceBar.taskbarMetric" class="!w-64">
                <el-option
                  v-for="m in localizedTaskbarMetrics"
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
            <div class="mb-1 font-medium text-c-secondary">{{ t('settings.resBar.noteTitle') }}</div>
            <div>{{ t('settings.resBar.note1') }}</div>
            <div class="mt-1 text-c-placeholder">{{ t('settings.resBar.note2') }}</div>
          </div>
        </section>

        <!-- AI 新闻额度重置桌面通知 -->
        <section v-if="showSection('automation')" class="wb-card p-5">
          <div class="flex items-start justify-between gap-3">
            <div class="min-w-0">
              <h2 class="text-sm font-semibold text-c-text">{{ t('settings.notify.title') }}</h2>
              <p class="mt-1 text-xs text-c-placeholder">
                {{ t('settings.notify.desc') }}
              </p>
            </div>
            <el-switch v-model="form.aiNewsNotify.enabled" />
          </div>

          <div class="mt-4 space-y-3">
            <div>
              <div class="mb-2 text-xs text-c-secondary">{{ t('settings.notify.providers') }}</div>
              <el-checkbox-group v-model="form.aiNewsNotify.providers" class="flex flex-wrap gap-x-5 gap-y-2">
                <el-checkbox
                  v-for="p in AINEWS_RESET_PROVIDERS"
                  :key="p.key"
                  :value="p.key"
                >
                  {{ p.label }} ({{ p.accounts }})
                </el-checkbox>
              </el-checkbox-group>
            </div>

            <el-form label-position="top">
              <el-form-item :label="t('settings.notify.interval')">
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
            {{ t('settings.notify.quotaNote') }}
          </div>
        </section>

        <!-- 数据备份与安全恢复 -->
        <section v-if="showSection('data')" class="wb-card p-5">
          <div class="flex flex-wrap items-start justify-between gap-2">
            <div class="min-w-0">
              <h2 class="text-sm font-semibold text-c-text">{{ t('settings.backup.title') }}</h2>
              <p class="mt-1 text-xs text-c-placeholder">
                {{ t('settings.backup.desc') }}
              </p>
            </div>
            <el-button size="small" text @click="refreshBackupOverview">{{ t('settings.backup.refreshStats') }}</el-button>
          </div>

          <div
            v-if="backupOverview"
            class="mt-4 grid grid-cols-1 gap-2.5 rounded-md border border-c-border bg-c-bg p-3 text-xs sm:grid-cols-3"
          >
            <div>
              <div class="text-[11px] text-c-placeholder">{{ t('settings.backup.dbLabel') }}</div>
              <div class="mt-0.5 font-mono font-medium text-c-strong">
                {{ formatBytesHuman(backupOverview.databaseBytes) }}
              </div>
            </div>
            <div>
              <div class="text-[11px] text-c-placeholder">{{ t('settings.backup.assetsLabel') }}</div>
              <div class="mt-0.5 font-mono font-medium text-c-strong">
                {{ t('settings.backup.assetsCount', { count: backupOverview.notesAssetCount, size: formatBytesHuman(backupOverview.notesAssetBytes) }) }}
              </div>
            </div>
            <div>
              <div class="text-[11px] text-c-placeholder">{{ t('settings.backup.snapshotsLabel') }}</div>
              <div class="mt-0.5 font-mono font-medium text-c-strong">
                {{ t('settings.backup.snapshotsCount', { count: backupOverview.autoBackups.length }) }}
              </div>
            </div>
          </div>

          <!-- 待重启生效的恢复横幅 -->
          <div
            v-if="backupOverview?.pending"
            role="status"
            class="mt-3 space-y-2 rounded-md border border-amber-500/40 bg-amber-500/10 p-3 text-xs text-amber-300"
          >
            <div class="font-medium">{{ t('settings.backup.pendingTitle') }}</div>
            <div class="break-all text-[11px] text-c-secondary">
              {{ t('settings.backup.pendingSource', { path: backupOverview.pending.sourceZip }) }}
            </div>
            <div v-if="backupOverview.pending.preRestoreBackup" class="break-all text-[11px] text-c-muted">
              {{ t('settings.backup.pendingPre', { path: backupOverview.pending.preRestoreBackup }) }}
            </div>
            <div class="flex flex-wrap items-center gap-2 pt-1">
              <el-button size="small" type="warning" @click="onQuitToApplyRestore">
                {{ t('settings.backup.quitApply') }}
              </el-button>
              <el-button size="small" plain @click="onBackupCancelPending">
                {{ t('settings.backup.cancelPending') }}
              </el-button>
            </div>
          </div>

          <div class="mt-4 space-y-3">
            <el-checkbox v-model="backupIncludeSecrets">
              {{ t('settings.backup.includeSecrets') }}
            </el-checkbox>

            <div class="flex flex-wrap items-center gap-2.5">
              <el-button
                size="small"
                type="primary"
                plain
                :loading="backupExporting"
                @click="onBackupExport"
              >
                {{ backupExporting ? t('settings.backup.exporting') : t('settings.backup.exportBtn') }}
              </el-button>
              <el-button
                size="small"
                :loading="backupInspecting"
                @click="onBackupSelectRestore"
              >
                {{ backupInspecting ? t('settings.backup.inspecting') : t('settings.backup.restoreBtn') }}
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
              {{ t('settings.footer.dirty', { labels: dirtyState.dirtyLabels.join('、') }) }}
            </span>
          </template>
          <span v-else-if="activeTab === 'data'" class="truncate text-c-placeholder">
            {{ t('settings.footer.dataInstant') }}
          </span>
          <span v-else class="truncate text-c-placeholder">
            {{ t('settings.saveFooterNote') }}
          </span>
        </div>

        <div class="flex shrink-0 items-center gap-2.5">
          <el-button
            :disabled="loading || saving"
            @click="load"
          >
            {{ t('common.reset') }}
          </el-button>
          <el-button type="primary" :loading="saving" :disabled="loading" @click="onSave">
            <span>{{ t('settings.saveBtn') }}</span>
            <span class="ml-1.5 hidden font-mono text-[10.5px] opacity-80 sm:inline">Ctrl+S</span>
          </el-button>
        </div>
      </div>
    </footer>

    <!-- 恢复备份确认弹窗 -->
    <el-dialog v-model="restoreDialogVisible" :title="t('settings.backup.dialogTitle')" width="480px">
      <div v-if="inspectedBackup" class="space-y-2.5 text-xs leading-relaxed text-c-secondary">
        <p class="text-c-text">
          {{ t('settings.backup.dialogDesc') }}
        </p>
        <div class="space-y-1 rounded-md border border-c-border bg-c-bg p-3">
          <div>{{ t('settings.backup.time') }}<span class="font-mono text-c-strong">{{ formatNewsDateTime(inspectedBackup.manifest.createdAt) }}</span></div>
          <div>{{ t('settings.backup.version') }}<span class="font-mono text-c-strong">{{ inspectedBackup.manifest.appVersion || t('common.unknown') }}</span></div>
          <div>
            {{ t('settings.backup.files') }}<span class="font-mono text-c-strong">{{
              t('settings.backup.filesVal', {
                files: inspectedBackup.fileCount,
                assets: inspectedBackup.notesAssetCount,
                size: formatBytesHuman(inspectedBackup.totalBytes),
              })
            }}</span>
          </div>
          <div>
            {{ t('settings.backup.secrets') }}
            <span :class="inspectedBackup.manifest.includesSecrets ? 'text-amber-400' : 'text-c-muted'">
              {{ inspectedBackup.manifest.includesSecrets ? t('settings.backup.secretsYes') : t('settings.backup.secretsNo') }}
            </span>
          </div>
        </div>
      </div>
      <template #footer>
        <el-button @click="restoreDialogVisible = false">{{ t('common.cancel') }}</el-button>
        <el-button type="warning" :loading="backupStaging" @click="onBackupConfirmStage">
          {{ backupStaging ? t('settings.backup.staging') : t('settings.backup.confirmStage') }}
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

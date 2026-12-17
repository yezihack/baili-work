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
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { ArrowDown } from '@element-plus/icons-vue'

import MusicLoginPanel from '@/components/MusicLoginPanel.vue'

import { getDateLocale, useI18n } from '@/i18n'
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
  quitApp,
} from '@/api/backend'
import {
  cancelPendingRestore,
  exportWorkbenchBackup,
  fetchBackupOverview,
  selectAndInspectBackup,
  stageWorkbenchRestore,
} from '@/api/workbench'
import {
  AI_PROTOCOLS,
  TASKBAR_METRICS,
  MODULE_ITEMS,
  defaultAINewsNotify,
  defaultModules,
  type AICandidate,
  type AIModelStatus,
  type AITestResult,
  type AppSettings,
  type ResourceBarSettings,
} from '@/types/settings'
import { AINEWS_RESET_PROVIDERS } from '@/types/ainews'
import type { BackupInspectResult, BackupOverviewInfo } from '@/types/workbench'
import { formatNewsDateTime } from '@/utils/ainews'
import { formatBytesHuman } from '@/utils/workbench-handoff'

function defaultResourceBar(): ResourceBarSettings {
  return {
    showCpu: true,
    showMemory: true,
    showVram: true,
    showMinimize: true,
    taskbarMetric: '',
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

const aiFolded = ref(readAIFolded())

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

const form = reactive<AppSettings>({
  ai: {
    enabled: false,
    timeoutSec: 60,
    candidates: [],
  },
  autoRefreshMinutes: 0,
  autoInterpretOnFetch: false,
  resourceBar: defaultResourceBar(),
  modules: defaultModules(),
  aiNewsNotify: defaultAINewsNotify(),
})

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

function isCooling(i: number): boolean {
  const s = statusOf(i)
  return !!s && !s.available
}

function coolingUntil(i: number): string {
  const s = statusOf(i)
  if (!s?.cooldownUntil) return ''
  const d = new Date(s.cooldownUntil)
  if (Number.isNaN(d.getTime())) return s.cooldownUntil
  return d.toLocaleString(getDateLocale(), {
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  })
}

function coolingReason(i: number): string {
  return statusOf(i)?.reason ?? ''
}

const cooldownCount = computed(() => aiStatuses.value.filter((s) => !s.available).length)

/** 已配置（非空）的候选数——即「接入了多少个模型」 */
const configuredCount = computed(() =>
  form.ai.candidates.filter((c) => c.model.trim() || c.baseURL.trim() || c.apiKey.trim()).length,
)

/** 当前可用（未处于限速冷却 / 测试失败冻结）的已配置候选数 */
const availableCount = computed(() => {
  let n = 0
  form.ai.candidates.forEach((c, i) => {
    const configured = c.model.trim() || c.baseURL.trim() || c.apiKey.trim()
    if (!configured) return
    const st = statusOf(i)
    if (!st || st.available) n++
  })
  return n
})

// 环形图几何参数
const donutR = 52
const donutW = 14
const donutC = 2 * Math.PI * donutR
const availLen = computed(() =>
  configuredCount.value === 0 ? 0 : (availableCount.value / configuredCount.value) * donutC,
)
const availDash = computed(() => `${availLen.value} ${donutC}`)
const unavailLen = computed(() => donutC - availLen.value)
const unavailDash = computed(() => `${unavailLen.value} ${donutC}`)

function isConfigured(i: number): boolean {
  const c = form.ai.candidates[i]
  return !!(c && (c.model.trim() || c.baseURL.trim() || c.apiKey.trim()))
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
      candidates: (s.ai.candidates ?? []).map((c) => ({ ...c })),
    }
    // 旧配置迁移后至少有一个候选；全新安装时给一行空白方便直接填写
    if (form.ai.candidates.length === 0) form.ai.candidates.push(newCandidate())
    form.autoRefreshMinutes = s.autoRefreshMinutes
    form.autoInterpretOnFetch = s.autoInterpretOnFetch ?? false
    // 旧版本没有该段时回退默认值，避免 reactive 表单出现 undefined 导致复选框失控
    form.resourceBar = { ...defaultResourceBar(), ...(s.resourceBar ?? {}) }
    form.modules = { ...defaultModules(), ...(s.modules ?? {}) }
    form.aiNewsNotify = {
      ...defaultAINewsNotify(),
      ...(s.aiNewsNotify ?? {}),
      providers: Array.isArray(s.aiNewsNotify?.providers)
        ? [...s.aiNewsNotify.providers]
        : defaultAINewsNotify().providers,
    }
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
  form.ai.candidates.push(newCandidate())
  // 下标变化后旧状态不再对应，清空避免错行标注
  aiStatuses.value = []
  resetTestResults()
}

function removeCandidate(i: number): void {
  form.ai.candidates.splice(i, 1)
  if (form.ai.candidates.length === 0) form.ai.candidates.push(newCandidate())
  aiStatuses.value = []
  resetTestResults()
}

function moveCandidate(i: number, delta: number): void {
  const j = i + delta
  const list = form.ai.candidates
  if (j < 0 || j >= list.length) return
  ;[list[i], list[j]] = [list[j], list[i]]
  aiStatuses.value = []
  resetTestResults()
}

async function onSave(): Promise<void> {
  saving.value = true
  try {
    const beforeModules = { ...form.modules }
    await saveSettings(form)
    await refreshStatus()

    // 模块开关即时生效：重新拉取按新开关过滤后的导航树。
    await appStore.refreshBootstrap()

    // 已打开但现已隐藏的模块标签同步关闭，避免残留入口。
    const visibleViewKeys = new Set<string>()
    for (const node of navStore.flatNodes) {
      if (node.viewKey) visibleViewKeys.add(node.viewKey)
    }
    tabsStore.closeWhere((tab) => !visibleViewKeys.has(tab.viewKey))

    const modulesChanged = MODULE_ITEMS.some((item) => beforeModules[item.key] !== form.modules[item.key])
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

onMounted(load)
</script>

<template>
  <div class="h-full min-h-0 overflow-auto">
    <div class="mx-auto max-w-3xl px-6 py-6">
      <h1 class="text-lg font-semibold text-c-strong">{{ t('settings.title') }}</h1>
      <p class="mt-1 text-xs text-c-muted">
        {{ t('settings.subtitle') }}
      </p>

      <el-skeleton v-if="loading" :rows="10" animated />

      <div v-else class="mt-5 space-y-5">
        <!-- 界面语言（跟随系统 / 简体中文 / English / 日本語，即时生效） -->
        <section class="wb-card p-5">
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

        <!-- AI 接入：可折叠区块，收起时只留一行摘要（开关仍可用，便于快速启停） -->
        <section class="wb-card overflow-hidden">
          <div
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
                      {{ t('settings.ai.summaryPrefix') }} <b class="font-semibold text-c-strong">{{ configuredCount }}</b> {{ t('settings.ai.summaryUnit') }} · {{ t('settings.ai.summaryAvail') }}
                      <b class="font-semibold text-emerald-400">{{ availableCount }}</b> {{ t('settings.ai.summaryUnit') }}
                    </span>
                    <el-tag
                      v-if="configuredCount - availableCount > 0"
                      size="small"
                      type="warning"
                      effect="plain"
                    >
                      {{ t('settings.ai.coolingTag', { count: configuredCount - availableCount }) }}
                    </el-tag>
                  </template>
                </template>
              </div>
              <p
                v-if="aiFolded && form.ai.enabled && configuredCount > 0 && availableCount === 0"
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

          <el-collapse-transition>
            <div v-show="!aiFolded" id="settings-ai-body" class="px-5 pb-5">
              <p class="text-xs text-c-placeholder">
                {{ t('settings.ai.desc') }}
              </p>

              <!-- 概览：接入 / 可用 环形图 + 一键测试所有模型 -->
              <div class="mt-4 flex flex-wrap items-center gap-5 rounded-md border border-c-border bg-c-bg p-4">
                <div class="relative h-[120px] w-[120px] shrink-0">
                  <svg viewBox="0 0 120 120" class="h-full w-full -rotate-90">
                    <circle cx="60" cy="60" :r="donutR" fill="none" stroke="var(--c-surface-3)" :stroke-width="donutW" />
                    <circle
                      v-if="configuredCount > 0"
                      cx="60" cy="60" :r="donutR" fill="none"
                      stroke="var(--c-success)" :stroke-width="donutW" :stroke-dasharray="availDash"
                      :stroke-linecap="availableCount === configuredCount ? 'butt' : 'round'"
                    />
                    <circle
                      v-if="configuredCount > 0 && availableCount < configuredCount"
                      cx="60" cy="60" :r="donutR" fill="none"
                      stroke="var(--c-warning)" :stroke-width="donutW" :stroke-dasharray="unavailDash"
                      :stroke-dashoffset="availLen" stroke-linecap="round"
                    />
                  </svg>
                  <div class="absolute inset-0 flex flex-col items-center justify-center">
                    <span class="text-lg font-semibold text-c-strong">{{ availableCount }}/{{ configuredCount }}</span>
                    <span class="text-[10px] text-c-muted">{{ t('settings.ai.donutAvail') }}</span>
                  </div>
                </div>
                <div class="min-w-0 flex-1">
                  <div class="flex flex-wrap items-center gap-x-6 gap-y-1 text-xs">
                    <div><span class="text-c-muted">{{ t('settings.ai.configuredLabel') }}</span><span class="font-medium text-c-text">{{ t('settings.ai.countVal', { count: configuredCount }) }}</span></div>
                    <div><span class="text-c-muted">{{ t('settings.ai.availableLabel') }}</span><span class="font-medium text-emerald-400">{{ t('settings.ai.countVal', { count: availableCount }) }}</span></div>
                    <div v-if="configuredCount - availableCount > 0">
                      <span class="text-c-muted">{{ t('settings.ai.coolingLabel') }}</span><span class="font-medium text-amber-400">{{ t('settings.ai.countVal', { count: configuredCount - availableCount }) }}</span>
                    </div>
                  </div>
                  <p class="mt-1 text-[11px] leading-relaxed text-c-placeholder">
                    {{ t('settings.ai.donutNote') }}
                  </p>
                  <div class="mt-3">
                    <el-button size="small" type="primary" plain :loading="testingAll" @click="onTestAll">
                      {{ testingAll ? t('settings.ai.testingAll') : t('settings.ai.testAll') }}
                    </el-button>
                  </div>
                </div>
              </div>

              <div class="mt-4 grid grid-cols-1 gap-4 sm:grid-cols-2">
                <el-form label-position="top">
                  <el-form-item :label="t('settings.ai.timeoutLabel')">
                    <el-input-number v-model="form.ai.timeoutSec" :min="10" :max="600" :step="10" />
                  </el-form-item>
                </el-form>
                <el-form label-position="top">
                  <el-form-item :label="t('settings.ai.cooldownLabel')">
                    <div class="flex flex-wrap items-center gap-2">
                      <el-button size="small" :loading="clearing" @click="onClearCooldowns">{{ t('settings.ai.clearCooldown') }}</el-button>
                      <el-button size="small" text @click="refreshStatus">{{ t('common.refresh') }}</el-button>
                      <span class="text-xs text-c-placeholder">
                        {{ cooldownCount > 0 ? t('settings.ai.coolingCount', { count: cooldownCount }) : t('settings.ai.allReady') }}
                      </span>
                    </div>
                  </el-form-item>
                </el-form>
              </div>

              <!-- 候选列表：按顺序优先，429 时自动切换 -->
              <div class="mt-2 space-y-3">
                <div
                  v-for="(c, i) in form.ai.candidates"
                  :key="i"
                  class="rounded-md border border-c-border bg-c-bg p-3"
                >
                  <div class="mb-2 flex items-center justify-between gap-2">
                    <div class="flex min-w-0 flex-wrap items-center gap-2">
                      <span class="shrink-0 text-xs font-medium text-c-secondary">{{ t('settings.ai.candidate', { n: i + 1 }) }}</span>
                      <span class="max-w-[180px] truncate font-mono text-[11px] text-c-placeholder">
                        {{ c.name || c.model || t('settings.ai.unnamed') }}
                      </span>
                      <el-tag v-if="isCooling(i)" size="small" type="warning" effect="dark">
                        {{ t('settings.ai.pausedUntil', { time: coolingUntil(i) }) }}
                      </el-tag>
                      <el-tag v-else size="small" type="success" effect="plain">{{ t('common.available') }}</el-tag>
                    </div>
                    <div class="flex shrink-0 items-center gap-1">
                      <el-button size="small" text :disabled="i === 0" @click="moveCandidate(i, -1)">↑</el-button>
                      <el-button
                        size="small"
                        text
                        :disabled="i === form.ai.candidates.length - 1"
                        @click="moveCandidate(i, 1)"
                      >↓</el-button>
                      <el-button
                        size="small"
                        text
                        :disabled="candidateTesting[i]"
                        :loading="candidateTesting[i]"
                        @click="onTestCandidate(i)"
                      >{{ t('settings.ai.testConn') }}</el-button>
                      <el-button size="small" text type="danger" @click="removeCandidate(i)">{{ t('common.delete') }}</el-button>
                    </div>
                  </div>
                  <div v-if="isCooling(i)" class="mb-2 text-[11px] leading-relaxed text-amber-400">
                    {{ t('settings.ai.coolingReason', { reason: coolingReason(i), time: coolingUntil(i) }) }}
                  </div>

                  <div
                    v-if="testResults[i]"
                    class="mb-2 text-[11px] leading-relaxed"
                    :class="testResults[i].ok ? 'text-emerald-400' : 'text-rose-400'"
                  >
                    <template v-if="testResults[i].ok">{{ t('settings.ai.testOk') }}</template>
                    <template v-else>{{ t('settings.ai.testFail', { msg: testResults[i].message }) }}</template>
                  </div>

                  <el-form label-position="top" class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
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
              </div>

              <div class="mt-3 flex flex-wrap items-center gap-3">
                <el-button size="small" @click="addCandidate">{{ t('settings.ai.addCandidate') }}</el-button>
                <span class="text-xs text-c-placeholder">{{ t('settings.ai.orderTip') }}</span>
              </div>

              <p class="mt-2 text-[11px] leading-relaxed text-c-placeholder">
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

        <!-- 模块插拔 -->
        <section class="wb-card p-5">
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
        <section class="wb-card p-5">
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
        <section class="wb-card p-5">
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
              <el-checkbox v-model="form.resourceBar.showMinimize">{{ t('settings.resBar.minimize') }}</el-checkbox>
            </div>
          </div>

          <el-form label-position="top" class="mt-4">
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
          </el-form>

          <div class="mt-2 rounded-md border border-c-border bg-c-bg p-3 text-[11.5px] leading-relaxed text-c-muted">
            <div class="mb-1 font-medium text-c-secondary">{{ t('settings.resBar.noteTitle') }}</div>
            <div>{{ t('settings.resBar.note1') }}</div>
            <div class="mt-1 text-c-placeholder">{{ t('settings.resBar.note2') }}</div>
          </div>
        </section>

        <!-- AI 新闻额度重置桌面通知 -->
        <section class="wb-card p-5">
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
        <section class="wb-card p-5">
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
        <MusicLoginPanel />

        <!-- 保存 -->
        <div class="flex items-center gap-3">
          <el-button type="primary" :loading="saving" @click="onSave">{{ t('settings.saveBtn') }}</el-button>
          <el-button @click="load">{{ t('common.reset') }}</el-button>
          <span class="text-xs text-c-placeholder">
            {{ t('settings.saveFooterNote') }}
          </span>
        </div>
      </div>
    </div>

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

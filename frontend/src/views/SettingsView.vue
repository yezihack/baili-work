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

function isCooling(i: number): boolean {
  const s = statusOf(i)
  return !!s && !s.available
}

function coolingUntil(i: number): string {
  const s = statusOf(i)
  if (!s?.cooldownUntil) return ''
  const d = new Date(s.cooldownUntil)
  if (Number.isNaN(d.getTime())) return s.cooldownUntil
  return d.toLocaleString('zh-CN', {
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
    ElMessage.error('读取设置失败：' + (err instanceof Error ? err.message : String(err)))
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

onMounted(load)
</script>

<template>
  <div class="h-full min-h-0 overflow-auto">
    <div class="mx-auto max-w-3xl px-6 py-6">
      <h1 class="text-lg font-semibold text-c-strong">基础设置</h1>
      <p class="mt-1 text-xs text-c-muted">
        配置 AI 大模型接入与 GitHub 榜单自动更新。AI 配置（含每档密钥）加密后存入本机 SQLite，其他设置写入本地配置文件。
      </p>

      <el-skeleton v-if="loading" :rows="10" animated />

      <div v-else class="mt-5 space-y-5">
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
                <h2 class="text-sm font-semibold text-c-text">AI 大模型接入</h2>
                <!-- 摘要只在收起态出现：展开后环形图的信息更完整，避免重复 -->
                <template v-if="aiFolded">
                  <el-tag v-if="configuredCount === 0" size="small" type="info" effect="plain">
                    尚未配置模型
                  </el-tag>
                  <template v-else>
                    <span class="text-[11.5px] text-c-muted">
                      接入 <b class="font-semibold text-c-strong">{{ configuredCount }}</b> 个 · 可用
                      <b class="font-semibold text-emerald-400">{{ availableCount }}</b> 个
                    </span>
                    <el-tag
                      v-if="configuredCount - availableCount > 0"
                      size="small"
                      type="warning"
                      effect="plain"
                    >
                      {{ configuredCount - availableCount }} 个冷却中
                    </el-tag>
                  </template>
                </template>
              </div>
              <p
                v-if="aiFolded && form.ai.enabled && configuredCount > 0 && availableCount === 0"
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

          <el-collapse-transition>
            <div v-show="!aiFolded" id="settings-ai-body" class="px-5 pb-5">
              <p class="text-xs text-c-placeholder">
                开启后可使用榜单的「批量补全解读」，调用你配置的服务生成中文解说并缓存到本地。
                单仓库的「AI 解读」按钮固定跳转 zread.ai，不受此开关影响。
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
                    <span class="text-[10px] text-c-muted">可用</span>
                  </div>
                </div>
                <div class="min-w-0 flex-1">
                  <div class="flex flex-wrap items-center gap-x-6 gap-y-1 text-xs">
                    <div><span class="text-c-muted">接入模型：</span><span class="font-medium text-c-text">{{ configuredCount }} 个</span></div>
                    <div><span class="text-c-muted">当前可用：</span><span class="font-medium text-emerald-400">{{ availableCount }} 个</span></div>
                    <div v-if="configuredCount - availableCount > 0">
                      <span class="text-c-muted">冷却中：</span><span class="font-medium text-amber-400">{{ configuredCount - availableCount }} 个</span>
                    </div>
                  </div>
                  <p class="mt-1 text-[11px] leading-relaxed text-c-placeholder">
                    「可用」按限速冷却与测试失败冻结状态实时统计（无需联网）；测试失败的候选按 2/4/8/16/32 分钟退避冻结，应用会自动改用其它可用模型。
                  </p>
                  <div class="mt-3">
                    <el-button size="small" type="primary" plain :loading="testingAll" @click="onTestAll">
                      {{ testingAll ? '测试中…' : '一键测试所有模型连通性' }}
                    </el-button>
                  </div>
                </div>
              </div>

              <div class="mt-4 grid grid-cols-1 gap-4 sm:grid-cols-2">
                <el-form label-position="top">
                  <el-form-item label="超时（秒，所有模型共用）">
                    <el-input-number v-model="form.ai.timeoutSec" :min="10" :max="600" :step="10" />
                  </el-form-item>
                </el-form>
                <el-form label-position="top">
                  <el-form-item label="限速冷却状态">
                    <div class="flex flex-wrap items-center gap-2">
                      <el-button size="small" :loading="clearing" @click="onClearCooldowns">清除冷却</el-button>
                      <el-button size="small" text @click="refreshStatus">刷新</el-button>
                      <span class="text-xs text-c-placeholder">
                        {{ cooldownCount > 0 ? `${cooldownCount} 个模型冷却中` : '全部可用' }}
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
                      <span class="shrink-0 text-xs font-medium text-c-secondary">候选 {{ i + 1 }}</span>
                      <span class="max-w-[180px] truncate font-mono text-[11px] text-c-placeholder">
                        {{ c.name || c.model || '未命名' }}
                      </span>
                      <el-tag v-if="isCooling(i)" size="small" type="warning" effect="dark">
                        暂停使用至 {{ coolingUntil(i) }}
                      </el-tag>
                      <el-tag v-else size="small" type="success" effect="plain">可用</el-tag>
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
                      >测试连接</el-button>
                      <el-button size="small" text type="danger" @click="removeCandidate(i)">删除</el-button>
                    </div>
                  </div>
                  <div v-if="isCooling(i)" class="mb-2 text-[11px] leading-relaxed text-amber-400">
                    {{ coolingReason(i) }} —— 已暂时跳过，{{ coolingUntil(i) }} 自动恢复；批量补全会直接使用其它可用模型。
                  </div>

                  <div
                    v-if="testResults[i]"
                    class="mb-2 text-[11px] leading-relaxed"
                    :class="testResults[i].ok ? 'text-emerald-400' : 'text-rose-400'"
                  >
                    <template v-if="testResults[i].ok">✓ 连接正常</template>
                    <template v-else>✗ 连接失败：{{ testResults[i].message }}</template>
                  </div>

                  <el-form label-position="top" class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
                    <el-form-item label="名称（可选）">
                      <el-input v-model="c.name" placeholder="用于状态标注，留空显示模型 ID" />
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
                    <el-form-item label="模型">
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
              </div>

              <div class="mt-3 flex flex-wrap items-center gap-3">
                <el-button size="small" @click="addCandidate">+ 添加模型</el-button>
                <span class="text-xs text-c-placeholder">候选按列表顺序优先，遇到 429 自动切换并临时下线。</span>
              </div>

              <p class="mt-2 text-[11px] leading-relaxed text-c-placeholder">
                说明：OpenRouter 免费额度（50 次/UTC 日、20 次/分钟）是<b class="text-c-muted">整个账号共享</b>的，
                同一个 Key 下换任何 <code>:free</code> 模型都不会重置计数。要真正绕过日限，请把不同账号或供应商
                （如另一个 OpenRouter Key、Gemini、本地 llama.cpp）分别加为候选；服务端返回的
                <code>X-RateLimit-Reset</code> 会决定该候选暂停到何时，账号级日限会一次性冷却同一 Key 下的所有模型。
                推理类模型建议关闭思考模式并把超时调到 180 秒以上。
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

        <!-- 模块插拔 -->
        <section class="wb-card p-5">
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
        <section class="wb-card p-5">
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
                需先在上方启用 AI 并配置模型；未启用、无密钥或补全失败时静默跳过，只写日志，不影响采集结果。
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
        <section class="wb-card p-5">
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
              <el-checkbox v-model="form.resourceBar.showMinimize">「最小化到托盘」按钮</el-checkbox>
            </div>
          </div>

          <el-form label-position="top" class="mt-4">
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
          </el-form>

          <div class="mt-2 rounded-md border border-c-border bg-c-bg p-3 text-[11.5px] leading-relaxed text-c-muted">
            <div class="mb-1 font-medium text-c-secondary">口径与行为</div>
            <div>
              三项数值与仪表盘卡片完全一致：CPU / 物理内存为当前软件汇总，专用显存取显卡全局读数；
              进度条按占用率着色（≥70% 黄、≥85% 红）。
            </div>
            <div class="mt-1">
              选中一项后，任务栏按钮会同时显示「C 51%」「M 8.0G 22%」「G 2.2G 1%」这样的缩写 + 数值 +
              百分比（写入窗口标题，任务栏「不合并按钮」时可见），图标右下角另有半透明百分比角标。
            </div>
            <div class="mt-1 text-c-placeholder">
              点击状态栏的最小化按钮或窗口右上角 X 都会隐藏到系统托盘，托盘悬浮提示仍每 2 秒更新数值；
              托盘菜单可恢复窗口或彻底退出。窗口隐藏期间任务栏按钮不可见，恢复后进度条立即重新出现。
            </div>
          </div>
        </section>

        <!-- AI 新闻额度重置桌面通知 -->
        <section class="wb-card p-5">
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
        <section class="wb-card p-5">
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
        <MusicLoginPanel />

        <!-- 保存 -->
        <div class="flex items-center gap-3">
          <el-button type="primary" :loading="saving" @click="onSave">保存设置</el-button>
          <el-button @click="load">重置</el-button>
          <span class="text-xs text-c-placeholder">
            各档 API Key 已加密存入本机 SQLite，不会以明文写入配置文件。
          </span>
        </div>
      </div>
    </div>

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

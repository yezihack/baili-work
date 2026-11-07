<script setup lang="ts">
/**
 * 设置页（系统管理 → 基础设置）。
 *
 * 负责两类可持久化配置：
 *   1. AI 大模型接入（多候选：按顺序优先，遇到限速自动切换并临时下线）
 *   2. GitHub 榜单自动更新间隔
 *
 * 所有改动通过后端 SaveSettings 持久化：AI 配置（含每档密钥加密）写入本地
 * SQLite 库，榜单自动更新间隔写入本地配置文件（configs/config.yaml）。
 */
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'

import {
  getSettings,
  saveSettings,
  testAISettings,
  fillPendingInterpretations,
  getAIModelStatus,
  clearAICooldowns,
} from '@/api/backend'
import { AI_PROTOCOLS, type AICandidate, type AIModelStatus, type AppSettings } from '@/types/settings'

const loading = ref(false)
const saving = ref(false)
const testing = ref(false)
const clearing = ref(false)

const form = reactive<AppSettings>({
  ai: {
    enabled: false,
    timeoutSec: 60,
    candidates: [],
  },
  autoRefreshMinutes: 0,
  snapshotPath: '',
})

/** 各候选的限速冷却状态（后端进程内存，重启清空） */
const aiStatuses = ref<AIModelStatus[]>([])

// 自动更新预设（分钟）
const refreshPresets = [
  { label: '关闭', value: 0 },
  { label: '每 30 分钟', value: 30 },
  { label: '每小时', value: 60 },
  { label: '每 3 小时', value: 180 },
  { label: '每 6 小时', value: 360 },
  { label: '每 12 小时', value: 720 },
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
    form.snapshotPath = s.snapshotPath
    await refreshStatus()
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
}

function removeCandidate(i: number): void {
  form.ai.candidates.splice(i, 1)
  if (form.ai.candidates.length === 0) form.ai.candidates.push(newCandidate())
  aiStatuses.value = []
}

function moveCandidate(i: number, delta: number): void {
  const j = i + delta
  const list = form.ai.candidates
  if (j < 0 || j >= list.length) return
  ;[list[i], list[j]] = [list[j], list[i]]
  aiStatuses.value = []
}

async function onSave(): Promise<void> {
  if (!form.ai.candidates.some((c) => c.model.trim() || c.baseURL.trim() || c.apiKey.trim())) {
    ElMessage.warning('请至少配置一个模型')
    return
  }
  saving.value = true
  try {
    await saveSettings(form)
    await refreshStatus()
    ElMessage.success('设置已保存')
  } catch (err) {
    ElMessage.error('保存失败：' + (err instanceof Error ? err.message : String(err)))
  } finally {
    saving.value = false
  }
}

/** 测试连通性：按候选顺序发一个最小请求；若第一个被限速会自动切换，返回实际使用的模型名 */
async function onTest(): Promise<void> {
  if (!form.ai.candidates.some((c) => c.apiKey.trim())) {
    ElMessage.warning('请至少为一个模型填写 API Key')
    return
  }
  testing.value = true
  try {
    const reply = await testAISettings(form)
    ElMessage.success('连接正常：' + reply.slice(0, 60))
  } catch (err) {
    ElMessage.error('连接失败：' + (err instanceof Error ? err.message : String(err)))
  } finally {
    testing.value = false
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
 * 解读同时写入 DuckDB 的 repo_profiles 与本地解读缓存，跨进程保留。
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

onMounted(load)
</script>

<template>
  <div class="h-full min-h-0 overflow-auto">
    <div class="mx-auto max-w-3xl px-6 py-6">
      <h1 class="text-lg font-semibold text-slate-100">基础设置</h1>
      <p class="mt-1 text-xs text-slate-400">
        配置 AI 大模型接入与 GitHub 榜单自动更新。AI 配置（含每档密钥）加密后存入本机 SQLite，其他设置写入本地配置文件。
      </p>

      <el-skeleton v-if="loading" :rows="10" animated />

      <div v-else class="mt-5 space-y-5">
        <!-- AI 接入 -->
        <section class="wb-card p-5">
          <div class="flex items-center justify-between">
            <h2 class="text-sm font-semibold text-slate-200">AI 大模型接入</h2>
            <el-switch v-model="form.ai.enabled" />
          </div>
          <p class="mt-1 text-xs text-slate-500">
            开启后可使用榜单的「批量补全解读」，调用你配置的服务生成中文解说并缓存到本地。
            单仓库的「AI 解读」按钮固定跳转 zread.ai，不受此开关影响。
          </p>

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
                  <span class="text-xs text-slate-500">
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
              class="rounded-md border border-white/10 bg-shell-950 p-3"
            >
              <div class="mb-2 flex items-center justify-between gap-2">
                <div class="flex min-w-0 flex-wrap items-center gap-2">
                  <span class="shrink-0 text-xs font-medium text-slate-300">候选 {{ i + 1 }}</span>
                  <span class="max-w-[180px] truncate font-mono text-[11px] text-slate-500">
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
                  <el-button size="small" text type="danger" @click="removeCandidate(i)">删除</el-button>
                </div>
              </div>
              <div v-if="isCooling(i)" class="mb-2 text-[11px] leading-relaxed text-amber-400">
                {{ coolingReason(i) }} —— 已暂时跳过，{{ coolingUntil(i) }} 自动恢复；批量补全会直接使用其它可用模型。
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
            <el-button size="small" :loading="testing" @click="onTest">测试连接</el-button>
            <span class="text-xs text-slate-500">按列表顺序优先，遇到 429 自动切换并临时下线。</span>
          </div>

          <p class="mt-2 text-[11px] leading-relaxed text-slate-500">
            说明：OpenRouter 免费额度（50 次/UTC 日、20 次/分钟）是<b class="text-slate-400">整个账号共享</b>的，
            同一个 Key 下换任何 <code>:free</code> 模型都不会重置计数。要真正绕过日限，请把不同账号或供应商
            （如另一个 OpenRouter Key、Gemini、本地 llama.cpp）分别加为候选；服务端返回的
            <code>X-RateLimit-Reset</code> 会决定该候选暂停到何时，账号级日限会一次性冷却同一 Key 下的所有模型。
            推理类模型建议关闭思考模式并把超时调到 180 秒以上。
          </p>

          <!-- 批量补全中文解读 -->
          <div class="mt-4 rounded-md border border-white/10 bg-shell-950 p-3">
            <div class="flex items-center justify-between gap-3">
              <div class="min-w-0">
                <div class="text-xs font-medium text-slate-300">批量补全中文解读</div>
                <div class="mt-0.5 text-[11.5px] leading-relaxed text-slate-500">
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
        </section>

        <!-- 榜单自动更新 -->
        <section class="wb-card p-5">
          <h2 class="text-sm font-semibold text-slate-200">GitHub 榜单自动更新</h2>
          <p class="mt-1 text-xs text-slate-500">
            开启后，应用会按间隔在后台自动抓取榜单并写入本地数据库（「自身更新」）；也可在榜单页手动点「更新数据」。
          </p>

          <el-form label-position="top" class="mt-4">
            <el-form-item label="自动采集间隔">
              <el-select v-model="form.autoRefreshMinutes" class="!w-64">
                <el-option
                  v-for="r in refreshPresets"
                  :key="r.value"
                  :label="r.label"
                  :value="r.value"
                />
              </el-select>
            </el-form-item>
          </el-form>

          <div class="mt-2 rounded-md border border-white/10 bg-shell-950 p-3 text-[11.5px] leading-relaxed text-slate-400">
            <div class="mb-1 font-medium text-slate-300">运行环境</div>
            <div>快照路径：<span class="font-mono text-slate-300">{{ form.snapshotPath || '—' }}</span></div>
            <div class="mt-1 text-slate-500">
              采集由应用内的 Go 采集器直接完成（无需外部 Python 环境），只需本机能访问 trendshift.io；
              离线或被拦截时自动更新会失败，但不影响手动重读已有数据。
            </div>
          </div>
        </section>

        <!-- 保存 -->
        <div class="flex items-center gap-3">
          <el-button type="primary" :loading="saving" @click="onSave">保存设置</el-button>
          <el-button @click="load">重置</el-button>
          <span class="text-xs text-slate-500">
            各档 API Key 已加密存入本机 SQLite，不会以明文写入配置文件。
          </span>
        </div>
      </div>
    </div>
  </div>
</template>

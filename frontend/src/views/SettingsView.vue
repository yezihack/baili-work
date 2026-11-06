<script setup lang="ts">
/**
 * 设置页（系统管理 → 基础设置）。
 *
 * 负责两类可持久化配置：
 *   1. AI 大模型接入（多协议：OpenAI 兼容 / Anthropic / Gemini）
 *   2. GitHub 榜单自动更新间隔
 *
 * 所有改动通过后端 SaveSettings 持久化：AI 配置（含密钥加密）写入本地 SQLite 库，
 * 榜单自动更新间隔写入本地配置文件（configs/config.yaml）。
 */
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'

import { getSettings, saveSettings, testAISettings, fillPendingInterpretations } from '@/api/backend'
import { AI_PROTOCOLS, type AppSettings } from '@/types/settings'

const loading = ref(false)
const saving = ref(false)
const testing = ref(false)

const form = reactive<AppSettings>({
  ai: {
    enabled: false,
    protocol: 'openai',
    baseURL: '',
    apiKey: '',
    model: '',
    timeoutSec: 60,
  },
  autoRefreshMinutes: 0,
  snapshotPath: '',
})

// 自动更新预设（分钟）
const refreshPresets = [
  { label: '关闭', value: 0 },
  { label: '每 30 分钟', value: 30 },
  { label: '每小时', value: 60 },
  { label: '每 3 小时', value: 180 },
  { label: '每 6 小时', value: 360 },
  { label: '每 12 小时', value: 720 },
]

const protocolHint = ref('')
function onProtocolChange(): void {
  const p = AI_PROTOCOLS.find((x) => x.value === form.ai.protocol)
  protocolHint.value = p?.hint ?? ''
}

async function load(): Promise<void> {
  loading.value = true
  try {
    const s = await getSettings()
    form.ai = { ...s.ai }
    form.autoRefreshMinutes = s.autoRefreshMinutes
    form.snapshotPath = s.snapshotPath
    onProtocolChange()
  } catch (err) {
    ElMessage.error('读取设置失败：' + (err instanceof Error ? err.message : String(err)))
  } finally {
    loading.value = false
  }
}

async function onSave(): Promise<void> {
  saving.value = true
  try {
    await saveSettings(form)
    ElMessage.success('设置已保存')
  } catch (err) {
    ElMessage.error('保存失败：' + (err instanceof Error ? err.message : String(err)))
  } finally {
    saving.value = false
  }
}

/** 测试 AI 连通性：用当前表单值发一个最小请求，验证密钥与地址（无需先保存） */
async function onTest(): Promise<void> {
  if (!form.ai.apiKey) {
    ElMessage.warning('请先填写 API Key')
    return
  }
  testing.value = true
  try {
    const reply = await testAISettings(form)
    ElMessage.success('连接正常，模型回复：' + reply.slice(0, 30))
  } catch (err) {
    ElMessage.error('连接失败：' + (err instanceof Error ? err.message : String(err)))
  } finally {
    testing.value = false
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
        配置 AI 大模型接入与 GitHub 榜单自动更新。AI 配置（含密钥）加密后存入本机 SQLite，其他设置写入本地配置文件。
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

          <el-form label-position="top" class="mt-4">
            <el-form-item label="协议">
              <el-select v-model="form.ai.protocol" class="!w-64" @change="onProtocolChange">
                <el-option
                  v-for="p in AI_PROTOCOLS"
                  :key="p.value"
                  :label="p.label"
                  :value="p.value"
                />
              </el-select>
              <span class="ml-3 text-xs text-slate-500">{{ protocolHint }}</span>
            </el-form-item>

            <el-form-item label="接口基址（Base URL）">
              <el-input
                v-model="form.ai.baseURL"
                placeholder="留空=协议官方默认；国内厂商填各自网关，如 https://api.deepseek.com/v1"
                class="!w-full"
              />
            </el-form-item>

            <el-form-item label="API Key">
              <el-input
                v-model="form.ai.apiKey"
                type="password"
                show-password
                placeholder="加密保存于本机 SQLite，无需担心明文泄露"
                class="!w-full"
              />
            </el-form-item>

            <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
              <el-form-item label="模型">
                <el-input v-model="form.ai.model" placeholder="留空=协议默认模型" />
              </el-form-item>
              <el-form-item label="超时（秒）">
                <el-input-number v-model="form.ai.timeoutSec" :min="10" :max="600" :step="10" />
              </el-form-item>
            </div>

            <div class="mt-2 flex items-center gap-3">
              <el-button size="small" :loading="testing" @click="onTest">测试连接</el-button>
              <span class="text-xs text-slate-500">发送一个最小请求验证密钥与地址是否可用。</span>
            </div>
            <p class="mt-2 text-[11px] leading-relaxed text-slate-500">
              使用本地模型（llama.cpp / LM Studio 等）时，请确认服务已启动且端口与「接口基址」一致；
              推理类模型建议关闭思考模式并把超时调到 180 秒以上，否则容易超时或只返回思考过程、没有正文。
            </p>
          </el-form>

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
            API Key 已加密存入本机 SQLite，不会以明文写入配置文件。
          </span>
        </div>
      </div>
    </div>
  </div>
</template>

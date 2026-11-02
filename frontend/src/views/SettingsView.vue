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

import { getSettings, saveSettings, testAISettings } from '@/api/backend'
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
    maxTokens: 1024,
    timeoutSec: 60,
  },
  autoRefreshMinutes: 0,
  snapshotPath: '',
  scriptPath: '',
  pythonBin: 'python',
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
    form.scriptPath = s.scriptPath
    form.pythonBin = s.pythonBin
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
            开启后，榜单中每个仓库将显示「AI 解读」入口，调用你配置的服务生成中文解说。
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

            <div class="grid grid-cols-1 gap-4 sm:grid-cols-3">
              <el-form-item label="模型">
                <el-input v-model="form.ai.model" placeholder="留空=协议默认模型" />
              </el-form-item>
              <el-form-item label="最大 Token">
                <el-input-number v-model="form.ai.maxTokens" :min="128" :max="8192" :step="256" />
              </el-form-item>
              <el-form-item label="超时（秒）">
                <el-input-number v-model="form.ai.timeoutSec" :min="10" :max="600" :step="10" />
              </el-form-item>
            </div>

            <div class="mt-2 flex items-center gap-3">
              <el-button size="small" :loading="testing" @click="onTest">测试连接</el-button>
              <span class="text-xs text-slate-500">发送一个最小请求验证密钥与地址是否可用。</span>
            </div>
          </el-form>
        </section>

        <!-- 榜单自动更新 -->
        <section class="wb-card p-5">
          <h2 class="text-sm font-semibold text-slate-200">GitHub 榜单自动更新</h2>
          <p class="mt-1 text-xs text-slate-500">
            开启后，应用会按间隔在后台运行采集脚本更新榜单（「自身更新」）；也可在榜单页手动点「更新数据」。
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
            <div>采集脚本：<span class="font-mono text-slate-300">{{ form.scriptPath || '（按快照路径自动推导）' }}</span></div>
            <div>Python：<span class="font-mono text-slate-300">{{ form.pythonBin }}</span></div>
            <div class="mt-1 text-slate-500">
              采集脚本需本机安装 Python 及 duckdb（<span class="font-mono">pip install duckdb</span>），
              且能访问网络；离线或被拦截时自动更新会失败，但不影响手动重读已有数据。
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

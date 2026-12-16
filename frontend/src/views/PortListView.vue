<script setup lang="ts">
/**
 * 本机监听端口查看。
 *
 * 数据由 Go 侧 internal/ports 通过 Windows 原生 API 实时采集，
 * 每次刷新都是一次真实采集，不做缓存。
 *
 * 过滤与查询全部在本地完成：记录量在百条量级，来回打后端不划算。
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'

import { fetchListeningPorts, isWailsRuntime, logger } from '@/api/backend'
import {
  SCOPE_ALL,
  SCOPE_INTERFACE,
  SCOPE_LOOPBACK,
  type PortEntry,
  type PortSnapshot,
  type ProtoFilter,
  type ScopeFilter,
} from '@/types/ports'

const loading = ref(false)
const error = ref('')
const snapshot = ref<PortSnapshot | null>(null)

// 筛选状态
const keyword = ref('')
const protoFilter = ref<ProtoFilter>('')
const scopeFilter = ref<ScopeFilter>('')

const entries = computed<PortEntry[]>(() => snapshot.value?.entries ?? [])
const summary = computed(() => snapshot.value?.summary ?? null)

/** 本地过滤：协议、暴露范围、关键字三重条件 */
const filtered = computed<PortEntry[]>(() => {
  const kw = keyword.value.trim().toLowerCase()
  return entries.value.filter((e) => {
    if (protoFilter.value && e.protocol !== protoFilter.value) return false
    if (scopeFilter.value && e.scope !== scopeFilter.value) return false
    if (!kw) return true
    return (
      String(e.port).includes(kw) ||
      String(e.pid).includes(kw) ||
      e.address.toLowerCase().includes(kw) ||
      e.local.toLowerCase().includes(kw) ||
      e.process.toLowerCase().includes(kw) ||
      e.path.toLowerCase().includes(kw)
    )
  })
})

const scanning = computed(() => loading.value)

const scannedAtText = computed(() => {
  const raw = summary.value?.scannedAt
  if (!raw) return '—'
  const d = new Date(raw)
  if (Number.isNaN(d.getTime())) return raw
  return d.toLocaleString('zh-CN', { hour12: false })
})

const protoOptions: { label: string; value: ProtoFilter }[] = [
  { label: '全部协议', value: '' },
  { label: 'TCP', value: 'TCP' },
  { label: 'UDP', value: 'UDP' },
]

const scopeOptions: { label: string; value: ScopeFilter }[] = [
  { label: '全部范围', value: '' },
  { label: '对外暴露', value: SCOPE_ALL },
  { label: '仅本机', value: SCOPE_LOOPBACK },
  { label: '指定网卡', value: SCOPE_INTERFACE },
]

/** 暴露范围对应的标签样式：对外暴露用醒目的红，其余弱化 */
function scopeTagType(scope: string): 'danger' | 'warning' | 'info' {
  if (scope === SCOPE_ALL) return 'danger'
  if (scope === SCOPE_INTERFACE) return 'warning'
  return 'info'
}

/** 进程展示：拿不到名字时退化为 PID 提示 */
function processText(row: PortEntry): string {
  return row.process || '（系统进程）'
}

async function load(): Promise<void> {
  if (!isWailsRuntime()) {
    error.value = '当前处于浏览器预览模式，端口采集需要运行桌面应用。'
    return
  }
  loading.value = true
  error.value = ''
  try {
    snapshot.value = await fetchListeningPorts()
    const msg = summary.value?.message
    if (msg) logger.warn('端口采集存在提示', msg)
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
    snapshot.value = null
    logger.error('采集监听端口失败', error.value)
  } finally {
    loading.value = false
  }
}

// el-table 需要一个确定高度才能固定表头，这里跟随容器尺寸调整。
const wrapRef = ref<HTMLElement | null>(null)
const tableHeight = ref(420)
let observer: ResizeObserver | null = null
let heightRaf: number | null = null

function syncHeight(): void {
  if (!wrapRef.value) return
  tableHeight.value = Math.max(240, wrapRef.value.clientHeight)
}

function scheduleSyncHeight(): void {
  if (heightRaf !== null) return
  heightRaf = window.requestAnimationFrame(() => {
    heightRaf = null
    syncHeight()
  })
}

onMounted(() => {
  void load()
  syncHeight()
  if (typeof ResizeObserver !== 'undefined' && wrapRef.value) {
    observer = new ResizeObserver(scheduleSyncHeight)
    observer.observe(wrapRef.value)
  }
  window.addEventListener('resize', scheduleSyncHeight)
})

onBeforeUnmount(() => {
  if (heightRaf !== null) window.cancelAnimationFrame(heightRaf)
  heightRaf = null
  observer?.disconnect()
  observer = null
  window.removeEventListener('resize', scheduleSyncHeight)
})
</script>

<template>
  <div class="flex h-full min-h-0 flex-col">
    <!-- 顶部：汇总 + 筛选 -->
    <header class="shrink-0 border-b border-c-border-soft bg-c-surface px-6 py-4">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div class="min-w-0">
          <div class="flex items-center gap-2">
            <h1 class="text-base font-semibold text-c-strong">本机监听端口</h1>
            <el-tag v-if="summary && summary.exposed > 0" size="small" type="danger" effect="light">
              {{ summary.exposed }} 个对外暴露
            </el-tag>
            <el-tag v-else-if="summary" size="small" type="success" effect="plain">
              无对外暴露
            </el-tag>
          </div>
          <p class="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-c-muted">
            <span>
              采集于
              <span class="font-medium text-c-secondary">{{ scannedAtText }}</span>
              <template v-if="summary">（耗时 {{ summary.elapsedMs }} ms）</template>
            </span>
            <span v-if="summary">
              TCP {{ summary.tcp }} · UDP {{ summary.udp }} · 仅本机 {{ summary.loopbackOnly }}
            </span>
            <span v-if="summary && summary.restricted > 0">
              {{ summary.restricted }} 条路径受限
            </span>
          </p>
        </div>

        <div class="flex shrink-0 items-center gap-2">
          <el-button size="small" :loading="scanning" @click="load">
            <el-icon class="mr-1"><Refresh /></el-icon>
            重新采集
          </el-button>
        </div>
      </div>

      <!-- 筛选栏 -->
      <div class="mt-3 flex flex-wrap items-center gap-2">
        <el-input
          v-model="keyword"
          size="small"
          placeholder="搜索端口 / 进程名 / 路径 / 地址"
          clearable
          class="!w-72"
        >
          <template #prefix>
            <el-icon><Search /></el-icon>
          </template>
        </el-input>

        <el-select v-model="protoFilter" size="small" class="!w-32">
          <el-option v-for="opt in protoOptions" :key="opt.value" :label="opt.label" :value="opt.value" />
        </el-select>

        <el-select v-model="scopeFilter" size="small" class="!w-32">
          <el-option v-for="opt in scopeOptions" :key="opt.value" :label="opt.label" :value="opt.value" />
        </el-select>

        <span class="ml-auto text-xs text-c-placeholder">
          显示 {{ filtered.length }} / {{ entries.length }} 条
        </span>
      </div>

      <el-alert
        v-if="summary?.message"
        class="mt-3"
        type="warning"
        :closable="false"
        :title="summary.message"
      />
      <el-alert
        v-else
        class="mt-3"
        type="info"
        :closable="false"
        title="绑定在 0.0.0.0 / :: 上的端口表示局域网内任意主机都能尝试连接；绑定回环地址的则只有本机可访问。"
      />
    </header>

    <!-- 主体：端口表格 -->
    <div class="min-h-0 flex-1 px-6 py-4">
      <el-alert v-if="error" class="mb-3" type="error" :closable="false" :title="error">
        <el-button size="small" @click="load">重试</el-button>
      </el-alert>

      <div ref="wrapRef" class="h-full min-h-0">
        <el-table
          v-loading="scanning"
          :data="filtered"
          :height="tableHeight"
          size="small"
          border
          stripe
          :default-sort="{ prop: 'port', order: 'ascending' }"
          empty-text="没有符合条件的端口"
        >
          <el-table-column prop="port" label="端口" width="96" sortable>
            <template #default="{ row }">
              <span
                class="font-mono text-[13px]"
                :class="row.scope === SCOPE_ALL ? 'font-semibold text-rose-400' : 'text-c-text'"
              >
                {{ row.port }}
              </span>
            </template>
          </el-table-column>

          <el-table-column prop="protocol" label="协议" width="86">
            <template #default="{ row }">
              <el-tag size="small" effect="plain" :type="row.protocol === 'TCP' ? 'primary' : 'info'">
                {{ row.protocol }}
              </el-tag>
            </template>
          </el-table-column>

          <el-table-column prop="address" label="监听地址" min-width="170">
            <template #default="{ row }">
              <div class="flex items-center gap-1.5">
                <span class="font-mono text-[12.5px] text-c-secondary">{{ row.address }}</span>
                <span class="shrink-0 text-[10.5px] text-c-placeholder">{{ row.family }}</span>
              </div>
            </template>
          </el-table-column>

          <el-table-column prop="scopeLabel" label="暴露范围" width="110">
            <template #default="{ row }">
              <el-tag size="small" effect="light" :type="scopeTagType(row.scope)">
                {{ row.scopeLabel }}
              </el-tag>
            </template>
          </el-table-column>

          <el-table-column prop="process" label="进程" min-width="150" sortable>
            <template #default="{ row }">
              <span class="text-[12.5px] text-c-text">{{ processText(row) }}</span>
            </template>
          </el-table-column>

          <el-table-column prop="pid" label="PID" width="86" sortable>
            <template #default="{ row }">
              <span class="font-mono text-[12.5px] text-c-muted">{{ row.pid }}</span>
            </template>
          </el-table-column>

          <el-table-column label="可执行文件路径" min-width="300">
            <template #default="{ row }">
              <span v-if="row.path" class="font-mono text-[11.5px] break-all text-c-secondary">
                {{ row.path }}
              </span>
              <span v-else class="text-[11.5px] text-c-placeholder">
                受限（系统进程或权限不足）
              </span>
            </template>
          </el-table-column>
        </el-table>
      </div>
    </div>
  </div>
</template>

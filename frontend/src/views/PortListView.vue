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
import { getDateLocale, useI18n } from '@/i18n'
import {
  SCOPE_ALL,
  SCOPE_INTERFACE,
  SCOPE_LOOPBACK,
  type PortEntry,
  type PortSnapshot,
  type ProtoFilter,
  type ScopeFilter,
} from '@/types/ports'

const { t } = useI18n()

const loading = ref(false)
const error = ref('')
const previewBlocked = ref(false)
const snapshot = ref<PortSnapshot | null>(null)
const displayError = computed(() => (previewBlocked.value ? t('tools.ports.previewError') : error.value))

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
  return d.toLocaleString(getDateLocale(), { hour12: false })
})

const protoOptions = computed<{ label: string; value: ProtoFilter }[]>(() => [
  { label: t('tools.ports.protoAll'), value: '' },
  { label: 'TCP', value: 'TCP' },
  { label: 'UDP', value: 'UDP' },
])

const scopeOptions = computed<{ label: string; value: ScopeFilter }[]>(() => [
  { label: t('tools.ports.scopeFilterAll'), value: '' },
  { label: t('tools.ports.scopeAll'), value: SCOPE_ALL },
  { label: t('tools.ports.scopeLoopback'), value: SCOPE_LOOPBACK },
  { label: t('tools.ports.scopeInterface'), value: SCOPE_INTERFACE },
])

/** 暴露范围对应的标签样式：对外暴露用醒目的红，其余弱化 */
function scopeTagType(scope: string): 'danger' | 'warning' | 'info' {
  if (scope === SCOPE_ALL) return 'danger'
  if (scope === SCOPE_INTERFACE) return 'warning'
  return 'info'
}

function scopeText(row: PortEntry): string {
  if (row.scope === SCOPE_ALL) return t('tools.ports.scopeAll')
  if (row.scope === SCOPE_LOOPBACK) return t('tools.ports.scopeLoopback')
  if (row.scope === SCOPE_INTERFACE) return t('tools.ports.scopeInterface')
  return row.scopeLabel || row.scope
}

/** 进程展示：拿不到名字时退化为 PID 提示 */
function processText(row: PortEntry): string {
  return row.process || t('tools.ports.systemProcess')
}

async function load(): Promise<void> {
  if (!isWailsRuntime()) {
    previewBlocked.value = true
    error.value = ''
    return
  }
  previewBlocked.value = false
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
            <h1 class="text-base font-semibold text-c-strong">{{ t('tools.ports.title') }}</h1>
            <el-tag v-if="summary && summary.exposed > 0" size="small" type="danger" effect="light">
              {{ t('tools.ports.exposedBadge', { count: summary.exposed }) }}
            </el-tag>
            <el-tag v-else-if="summary" size="small" type="success" effect="plain">
              {{ t('tools.ports.noneExposed') }}
            </el-tag>
          </div>
          <p class="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-c-muted">
            <span>
              {{ t('tools.ports.scannedAt') }}
              <span class="font-medium text-c-secondary">{{ scannedAtText }}</span>
              <template v-if="summary"> {{ t('tools.ports.elapsed', { ms: summary.elapsedMs }) }}</template>
            </span>
            <span v-if="summary">
              {{ t('tools.ports.protoSummary', { tcp: summary.tcp, udp: summary.udp, loopback: summary.loopbackOnly }) }}
            </span>
            <span v-if="summary && summary.restricted > 0">
              {{ t('tools.ports.restrictedCount', { count: summary.restricted }) }}
            </span>
          </p>
        </div>

        <div class="flex shrink-0 items-center gap-2">
          <el-button size="small" :loading="scanning" @click="load">
            <el-icon class="mr-1"><Refresh /></el-icon>
            {{ t('tools.ports.rescan') }}
          </el-button>
        </div>
      </div>

      <!-- 筛选栏 -->
      <div class="mt-3 flex flex-wrap items-center gap-2">
        <el-input
          v-model="keyword"
          size="small"
          :placeholder="t('tools.ports.searchPlaceholder')"
          clearable
          class="!w-72"
        >
          <template #prefix>
            <el-icon><Search /></el-icon>
          </template>
        </el-input>

        <el-select v-model="protoFilter" size="small" class="!w-36">
          <el-option v-for="opt in protoOptions" :key="opt.value" :label="opt.label" :value="opt.value" />
        </el-select>

        <el-select v-model="scopeFilter" size="small" class="!w-36">
          <el-option v-for="opt in scopeOptions" :key="opt.value" :label="opt.label" :value="opt.value" />
        </el-select>

        <span class="ml-auto text-xs text-c-placeholder">
          {{ t('tools.ports.showingCount', { filtered: filtered.length, total: entries.length }) }}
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
        :title="t('tools.ports.scopeExplain')"
      />
    </header>

    <!-- 主体：端口表格 -->
    <div class="min-h-0 flex-1 px-6 py-4">
      <el-alert v-if="displayError" class="mb-3" type="error" :closable="false" :title="displayError">
        <el-button size="small" @click="load">{{ t('common.retry') }}</el-button>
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
          :empty-text="t('tools.ports.empty')"
        >
          <el-table-column prop="port" :label="t('tools.ports.colPort')" width="96" sortable>
            <template #default="{ row }">
              <span
                class="font-mono text-[13px]"
                :class="row.scope === SCOPE_ALL ? 'font-semibold text-rose-400' : 'text-c-text'"
              >
                {{ row.port }}
              </span>
            </template>
          </el-table-column>

          <el-table-column prop="protocol" :label="t('tools.ports.colProtocol')" width="86">
            <template #default="{ row }">
              <el-tag size="small" effect="plain" :type="row.protocol === 'TCP' ? 'primary' : 'info'">
                {{ row.protocol }}
              </el-tag>
            </template>
          </el-table-column>

          <el-table-column prop="address" :label="t('tools.ports.colAddress')" min-width="170">
            <template #default="{ row }">
              <div class="flex items-center gap-1.5">
                <span class="font-mono text-[12.5px] text-c-secondary">{{ row.address }}</span>
                <span class="shrink-0 text-[10.5px] text-c-placeholder">{{ row.family }}</span>
              </div>
            </template>
          </el-table-column>

          <el-table-column prop="scopeLabel" :label="t('tools.ports.colScope')" width="116">
            <template #default="{ row }">
              <el-tag size="small" effect="light" :type="scopeTagType(row.scope)">
                {{ scopeText(row) }}
              </el-tag>
            </template>
          </el-table-column>

          <el-table-column prop="process" :label="t('tools.ports.colProcess')" min-width="150" sortable>
            <template #default="{ row }">
              <span class="text-[12.5px] text-c-text">{{ processText(row) }}</span>
            </template>
          </el-table-column>

          <el-table-column prop="pid" :label="t('tools.ports.colPid')" width="86" sortable>
            <template #default="{ row }">
              <span class="font-mono text-[12.5px] text-c-muted">{{ row.pid }}</span>
            </template>
          </el-table-column>

          <el-table-column :label="t('tools.ports.colExePath')" min-width="300">
            <template #default="{ row }">
              <span v-if="row.path" class="font-mono text-[11.5px] break-all text-c-secondary">
                {{ row.path }}
              </span>
              <span v-else class="text-[11.5px] text-c-placeholder">
                {{ t('tools.ports.pathRestricted') }}
              </span>
            </template>
          </el-table-column>
        </el-table>
      </div>
    </div>
  </div>
</template>

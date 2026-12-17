<script setup lang="ts">
/**
 * 本机硬件规格条 + 规格详情抽屉（挂在「进程资源」页顶部）。
 *
 * 这里展示的是「静态身份」，与下方每 2 秒刷新的资源读数分开表达：
 * 一行三栏只放最常被问到的信息（CPU 型号与核心数、内存代数/容量/频率、
 * 显卡型号与显存），点击「规格详情」再展开主板、BIOS、逐根内存条等完整清单。
 *
 * 颜色沿用进程资源页的语义分工：CPU=琥珀、内存=天蓝、显卡=紫罗兰，
 * 且全部走主题令牌（c-* / 主题感知的 accentScale），明暗主题都能读。
 */
import { computed, ref } from 'vue'

import { ArrowRight, Close, Cpu, Grid, Monitor, Platform } from '@element-plus/icons-vue'
import { useI18n } from '@/i18n'
import type { HardwareMemoryModule, HardwareSpec } from '@/types/hardware'
import type { ProcessHost } from '@/types/processes'

const { t } = useI18n()

const props = defineProps<{
  spec: HardwareSpec | null
  host: ProcessHost | null
}>()

const drawerOpen = ref(false)

function fmtSize(bytes: number): string {
  if (!bytes || bytes <= 0) return '—'
  if (bytes >= 1024 ** 3) return `${(bytes / 1024 ** 3).toFixed(2)} GB`
  if (bytes >= 1024 ** 2) return `${(bytes / 1024 ** 2).toFixed(0)} MB`
  return `${(bytes / 1024).toFixed(0)} KB`
}

/** 型号里的 (R)/(TM) 等商标符号在概览里只是噪音，详情里保留原文 */
function cleanModel(raw: string): string {
  return raw.replace(/\s*\((?:R|TM|C)\)/gi, '').replace(/\s+/g, ' ').trim()
}

function archLabel(arch: string): string {
  if (arch === 'amd64') return 'x86-64 (amd64)'
  if (arch === '386') return 'x86 (32-bit)'
  if (arch === 'arm64') return 'ARM64'
  return arch || '—'
}

function moduleSpeed(m: HardwareMemoryModule): number {
  return m.configuredMTs > 0 ? m.configuredMTs : m.speedMTs
}

function moduleLabel(m: HardwareMemoryModule): string {
  const speed = moduleSpeed(m)
  return `${m.type || t('tools.hw.genUnknown')}${speed > 0 ? `-${speed}` : ''}${m.typeInferred ? t('tools.hw.inferred') : ''}`
}

/** SMBIOS 常把厂商写成 JEDEC 十六进制 ID（如 0x0B92），标清楚避免被当成型号 */
function moduleVendorText(m: HardwareMemoryModule): string {
  const raw = (m.manufacturer || '').trim()
  const vendor = /^0x[0-9a-f]{4}$/i.test(raw) ? t('tools.hw.vendorId', { id: raw }) : raw
  return [vendor, (m.partNumber || '').trim()].filter(Boolean).join(' · ') || t('tools.hw.vendorUnknown')
}

const cpu = computed(() => props.spec?.cpu ?? null)
const mem = computed(() => props.spec?.memory ?? null)
const gpu = computed(() => props.spec?.gpu ?? null)
const sys = computed(() => props.spec?.system ?? null)

const cpuTitle = computed(() => cleanModel(cpu.value?.model ?? '') || t('tools.hw.unknownModel'))
const logicalCores = computed(
  () => cpu.value?.logicalCores || props.host?.logicalCpus || 0,
)
const coreText = computed(() => {
  if (!logicalCores.value) return '—'
  return cpu.value?.physicalCores
    ? t('tools.hw.coresThreads', { cores: cpu.value.physicalCores, threads: logicalCores.value })
    : t('tools.proc.logicalCoresTag', { count: logicalCores.value })
})
const clockText = computed(() =>
  cpu.value?.nominalMHz ? `${(cpu.value.nominalMHz / 1000).toFixed(2)} GHz` : '',
)
const cpuSub = computed(
  () => [coreText.value, clockText.value, cpu.value?.vendor].filter(Boolean).join(' · ') || '—',
)

const memBytes = computed(
  () => mem.value?.installedBytes || mem.value?.totalBytes || props.host?.totalMemoryBytes || 0,
)
const memTitle = computed(() => {
  const speed = mem.value?.speedMTs ?? 0
  return `${fmtSize(memBytes.value)}${mem.value?.type ? ` ${mem.value.type}` : ''}${speed > 0 ? `-${speed}` : ''}`
})
const memSub = computed(() => {
  const parts: string[] = []
  const modules = mem.value?.modules ?? []
  if (modules.length > 0) {
    const caps = new Set(modules.map((m) => fmtSize(m.capacityBytes)))
    parts.push(
      caps.size === 1
        ? `${modules.length} × ${[...caps][0]}`
        : t('tools.hw.memModulesCount', { count: modules.length }),
    )
  }
  if (mem.value?.slotsTotal) {
    parts.push(t('tools.hw.slotsUsed', { used: mem.value.slotsUsed, total: mem.value.slotsTotal }))
  }
  if (!parts.length) parts.push(t('tools.hw.memSpecUnknown'))
  return parts.join(' · ')
})

const gpuTitle = computed(() => gpu.value?.name || props.host?.gpuName || t('tools.proc.unknownGpu'))
const gpuVram = computed(
  () => gpu.value?.dedicatedTotalBytes || props.host?.dedicatedTotalBytes || 0,
)
const gpuSub = computed(() => {
  const parts: string[] = []
  if (gpuVram.value) parts.push(t('tools.hw.gpuVramLabel', { size: fmtSize(gpuVram.value) }))
  if (gpu.value?.vendor) parts.push(gpu.value.vendor)
  return parts.join(' · ') || t('tools.hw.vramUnknown')
})

const cells = computed(() => [
  {
    key: 'cpu',
    label: t('tools.hw.cpu'),
    icon: Cpu,
    accent: 'text-amber-400',
    title: cpuTitle.value,
    sub: cpuSub.value,
    tooltip: cpu.value?.model || cpuTitle.value,
  },
  {
    key: 'memory',
    label: t('tools.hw.memory'),
    icon: Grid,
    accent: 'text-sky-300',
    title: memTitle.value,
    sub: memSub.value,
    tooltip: `${memTitle.value} · ${memSub.value}`,
  },
  {
    key: 'gpu',
    label: t('tools.hw.gpu'),
    icon: Monitor,
    accent: 'text-violet-300',
    title: gpuTitle.value,
    sub: gpuSub.value,
    tooltip: `${gpuTitle.value} · ${gpuSub.value}`,
  },
])

type Row = { label: string; value: string; mono?: boolean }
const DASH = '—'

const cpuRows = computed<Row[]>(() => [
  { label: t('tools.hw.rowModel'), value: cpu.value?.model || DASH },
  { label: t('tools.hw.rowVendor'), value: cpu.value?.vendor || DASH },
  { label: t('tools.hw.rowCoresThreads'), value: coreText.value, mono: true },
  { label: t('tools.hw.rowBaseClock'), value: clockText.value || DASH, mono: true },
  { label: t('tools.hw.rowArch'), value: archLabel(cpu.value?.architecture ?? ''), mono: true },
])

const memRows = computed<Row[]>(() => [
  { label: t('tools.hw.rowGen'), value: mem.value?.type || DASH },
  { label: t('tools.hw.rowSpeed'), value: mem.value?.speedMTs ? `${mem.value.speedMTs} MT/s` : DASH, mono: true },
  { label: t('tools.hw.rowInstalled'), value: fmtSize(mem.value?.installedBytes ?? 0), mono: true },
  { label: t('tools.hw.rowOsVisible'), value: fmtSize(mem.value?.totalBytes || props.host?.totalMemoryBytes || 0), mono: true },
  {
    label: t('tools.hw.rowSlots'),
    value: mem.value?.slotsTotal ? `${mem.value.slotsUsed} / ${mem.value.slotsTotal}` : DASH,
    mono: true,
  },
])

const gpuRows = computed<Row[]>(() => [
  { label: t('tools.hw.rowName'), value: gpuTitle.value },
  { label: t('tools.hw.rowVendor'), value: gpu.value?.vendor || DASH },
  { label: t('tools.hw.rowDedicatedVram'), value: fmtSize(gpuVram.value), mono: true },
  { label: t('tools.hw.rowSharedVramCap'), value: fmtSize(gpu.value?.sharedTotalBytes || 0), mono: true },
])

const sysRows = computed<Row[]>(() => [
  { label: t('tools.hw.rowOs'), value: sys.value?.os || DASH },
  { label: t('tools.hw.rowBoardVendor'), value: sys.value?.boardVendor || DASH },
  { label: t('tools.hw.rowBoardModel'), value: sys.value?.boardModel || DASH },
  { label: t('tools.hw.rowBiosVendor'), value: sys.value?.biosVendor || DASH },
  { label: t('tools.hw.rowBiosVersion'), value: sys.value?.biosVersion || DASH, mono: true },
])
</script>

<template>
  <!-- 概览条：静态硬件身份，与下方实时资源读数分区表达 -->
  <section class="wb-hardware-strip wb-panel flex shrink-0 flex-col gap-2 px-3 py-2.5 lg:flex-row lg:items-center lg:gap-0">
    <div v-if="!spec" class="flex min-w-0 flex-1 items-center gap-2 px-2 py-1 text-xs text-c-muted">
      <el-icon :size="16"><Platform /></el-icon>
      {{ t('tools.hw.loading') }}
    </div>

    <div
      v-else
      class="flex min-w-0 flex-1 flex-col divide-y divide-c-border-soft lg:flex-row lg:divide-x lg:divide-y-0"
    >
      <div
        v-for="cell in cells"
        :key="cell.key"
        class="flex min-w-0 flex-1 items-center gap-2.5 px-2 py-1 lg:py-0"
      >
        <div
          class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-c-fill"
          :class="cell.accent"
        >
          <el-icon :size="17"><component :is="cell.icon" /></el-icon>
        </div>
        <div class="min-w-0 flex-1">
          <div class="wb-label leading-none">{{ cell.label }}</div>
          <div class="mt-1 truncate text-[12.5px] font-semibold text-c-strong" :title="cell.tooltip">
            {{ cell.title }}
          </div>
          <div class="mt-0.5 truncate text-[11px] text-c-muted" :title="cell.sub">{{ cell.sub }}</div>
        </div>
      </div>
    </div>

    <div class="flex shrink-0 items-center justify-between gap-2 lg:ml-3 lg:justify-end">
      <span class="text-[10px] text-c-placeholder lg:hidden">{{ t('tools.hw.stripCaption') }}</span>
      <button
        type="button"
        class="flex items-center gap-1 rounded-lg border border-c-border-soft px-2.5 py-1.5 text-[11px] text-c-secondary transition-colors hover:bg-c-hover"
        :disabled="!spec"
        :class="{ 'opacity-50': !spec }"
        @click="drawerOpen = true"
      >
        {{ t('tools.hw.detailsBtn') }}
        <el-icon :size="12"><ArrowRight /></el-icon>
      </button>
    </div>
  </section>

  <!-- 完整规格：不与实时读数抢空间，按需展开 -->
  <el-drawer
    v-model="drawerOpen"
    direction="rtl"
    size="540px"
    :with-header="false"
    append-to-body
    class="wb-hardware-drawer"
  >
    <div class="flex h-full min-h-0 flex-col">
      <header class="flex shrink-0 items-start justify-between gap-4 border-b border-c-border-soft px-6 py-4">
        <div class="min-w-0">
          <h2 class="flex items-center gap-2 text-lg font-semibold text-c-strong">
            <el-icon :size="18" class="text-c-secondary"><Platform /></el-icon>
            {{ t('tools.hw.drawerTitle') }}
          </h2>
          <p class="mt-1 text-xs text-c-muted">{{ t('tools.hw.drawerSubtitle') }}</p>
        </div>
        <el-button size="small" @click="drawerOpen = false">
          <el-icon class="mr-1"><Close /></el-icon>{{ t('common.close') }}
        </el-button>
      </header>

      <div class="min-h-0 flex-1 space-y-3 overflow-y-auto px-5 py-4">
        <el-alert
          v-if="spec?.message"
          type="warning"
          :closable="false"
          :title="spec.message"
          class="!py-1.5"
        />

        <!-- 处理器 -->
        <section class="wb-panel px-4 py-3.5">
          <div class="flex items-center gap-2">
            <el-icon :size="16" class="text-amber-400"><Cpu /></el-icon>
            <h3 class="wb-section-title">{{ t('tools.hw.cpu') }}</h3>
            <span class="ml-auto truncate text-[11px] text-c-placeholder" :title="coreText">
              {{ coreText }}
            </span>
          </div>
          <dl class="mt-3 grid grid-cols-[112px_minmax(0,1fr)] gap-x-3 gap-y-2 text-xs">
            <template v-for="row in cpuRows" :key="row.label">
              <dt class="text-c-muted">{{ row.label }}</dt>
              <dd class="min-w-0 break-words text-c-secondary" :class="{ 'font-mono': row.mono }">
                {{ row.value }}
              </dd>
            </template>
          </dl>
        </section>

        <!-- 内存 -->
        <section class="wb-panel px-4 py-3.5">
          <div class="flex items-center gap-2">
            <el-icon :size="16" class="text-sky-300"><Grid /></el-icon>
            <h3 class="wb-section-title">{{ t('tools.hw.memory') }}</h3>
            <span class="ml-auto truncate text-[11px] text-c-placeholder" :title="memTitle">
              {{ memTitle }}
            </span>
          </div>
          <dl class="mt-3 grid grid-cols-[112px_minmax(0,1fr)] gap-x-3 gap-y-2 text-xs">
            <template v-for="row in memRows" :key="row.label">
              <dt class="text-c-muted">{{ row.label }}</dt>
              <dd class="min-w-0 break-words text-c-secondary" :class="{ 'font-mono': row.mono }">
                {{ row.value }}
              </dd>
            </template>
          </dl>

          <div v-if="mem?.modules?.length" class="mt-3 border-t border-c-border-soft pt-3">
            <div class="mb-2 flex items-baseline justify-between">
              <span class="text-[11px] font-medium text-c-muted">{{ t('tools.hw.dimmList') }}</span>
              <span class="text-[10.5px] text-c-placeholder">{{ t('tools.hw.dimmCount', { count: mem.modules.length }) }}</span>
            </div>
            <div class="space-y-1.5">
              <div
                v-for="(m, i) in mem.modules"
                :key="`${m.slot}-${i}`"
                class="flex items-center gap-2 rounded-lg bg-c-fill-faint px-2.5 py-2"
              >
                <span class="w-6 shrink-0 font-mono text-[11px] text-c-placeholder">#{{ i + 1 }}</span>
                <div class="min-w-0 flex-1">
                  <div class="truncate text-xs font-medium text-c-strong" :title="m.slot">
                    {{ m.slot || t('tools.hw.unnamedSlot') }}
                  </div>
                  <div
                    class="truncate text-[10.5px] text-c-muted"
                    :title="moduleVendorText(m)"
                  >
                    {{ moduleVendorText(m) }}
                  </div>
                </div>
                <div class="shrink-0 text-right">
                  <div class="font-mono text-xs font-semibold text-sky-300">
                    {{ fmtSize(m.capacityBytes) }}
                  </div>
                  <div class="text-[10.5px] text-c-muted">{{ moduleLabel(m) }}</div>
                </div>
              </div>
            </div>
          </div>
        </section>

        <!-- 显卡 -->
        <section class="wb-panel px-4 py-3.5">
          <div class="flex items-center gap-2">
            <el-icon :size="16" class="text-violet-300"><Monitor /></el-icon>
            <h3 class="wb-section-title">{{ t('tools.hw.gpu') }}</h3>
            <span class="ml-auto truncate text-[11px] text-c-placeholder" :title="gpuSub">
              {{ t('tools.hw.gpuVramHeader', { size: fmtSize(gpuVram) }) }}
            </span>
          </div>
          <dl class="mt-3 grid grid-cols-[112px_minmax(0,1fr)] gap-x-3 gap-y-2 text-xs">
            <template v-for="row in gpuRows" :key="row.label">
              <dt class="text-c-muted">{{ row.label }}</dt>
              <dd class="min-w-0 break-words text-c-secondary" :class="{ 'font-mono': row.mono }">
                {{ row.value }}
              </dd>
            </template>
          </dl>
        </section>

        <!-- 主板 / BIOS / 系统 -->
        <section class="wb-panel px-4 py-3.5">
          <div class="flex items-center gap-2">
            <el-icon :size="16" class="text-emerald-300"><Platform /></el-icon>
            <h3 class="wb-section-title">{{ t('tools.hw.boardAndSys') }}</h3>
          </div>
          <dl class="mt-3 grid grid-cols-[112px_minmax(0,1fr)] gap-x-3 gap-y-2 text-xs">
            <template v-for="row in sysRows" :key="row.label">
              <dt class="text-c-muted">{{ row.label }}</dt>
              <dd class="min-w-0 break-words text-c-secondary" :class="{ 'font-mono': row.mono }">
                {{ row.value }}
              </dd>
            </template>
          </dl>
        </section>

        <p class="pb-2 text-[10.5px] leading-relaxed text-c-placeholder">
          {{ t('tools.hw.sourceNote') }}
        </p>
      </div>
    </div>
  </el-drawer>
</template>

<style>
/* el-drawer 挂到 body 后不带 scoped 属性，用独立类名做全局覆盖 */
.wb-hardware-drawer.el-drawer {
  background: var(--c-surface);
}
.wb-hardware-drawer .el-drawer__body {
  padding: 0;
  overflow: hidden;
}
</style>

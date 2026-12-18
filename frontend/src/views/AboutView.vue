<script setup lang="ts">
/**
 * 关于页（系统管理 → 关于）。
 *
 * 定位是「产品名片 + 排障入口」，而不是开发文档：
 *   1. 上半部分回答「这是什么软件、哪个版本、什么环境」；
 *   2. 中间给出程序、工作台库、日志、配置文件的确切落点，可一键复制或定位，
 *      用户反馈问题时不必再来回确认路径；
 *   3. 底部列出所依赖的开源组件与许可，符合分发软件的合规要求。
 *
 * 信息来自后端 GetAppInfo（internal/app/app_info.go）；浏览器预览下走
 * api/preview.ts 的演示数据，保证脱离 Wails 也能完整渲染。
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { CopyDocument, Document, FolderOpened, Reading } from '@element-plus/icons-vue'

import logoUrl from '@/assets/images/bl-work-mark.svg'
import {
  checkForUpdate,
  copyText,
  downloadUpdate,
  fetchAppInfo,
  fetchUpdateStatus,
  installUpdate,
  openAppPath,
  openExternal,
  openUpdateAsset,
  subscribeAppUpdateStatus,
} from '@/api/backend'
import { localizedAppTitle, useI18n } from '@/i18n'
import { useAppStore } from '@/stores/app'
import { getManualUrl, WORKBENCH_REPO_URL } from '@/utils/links'
import type { AppInfo, AppPathKey } from '@/types/baili-work'
import { emptyUpdateStatus, type UpdateStatus } from '@/types/update'
import type { TabItem } from '@/types/tab'

defineProps<{ tab?: TabItem }>()

const appStore = useAppStore()
const { t, locale } = useI18n()

const manualUrl = computed(() => getManualUrl(locale.value))

const info = ref<AppInfo | null>(null)
const loading = ref(true)
const disclaimerOpen = ref(false)
const updateStatus = ref<UpdateStatus>(emptyUpdateStatus())
let offUpdateStatus: (() => void) | null = null

const updateBusy = computed(() =>
  ['checking', 'downloading', 'installing'].includes(updateStatus.value.state),
)
const canDownload = computed(() => updateStatus.value.state === 'available')
const canInstall = computed(
  () => updateStatus.value.state === 'downloaded' && !!updateStatus.value.downloadPath,
)
const updateStateLabel = computed(() => t(`about.update.state.${updateStatus.value.state}`))
const updatePercent = computed(() => Math.round(updateStatus.value.percent))
const publishedText = computed(() => {
  const raw = updateStatus.value.publishedAt
  if (!raw) return '-'
  const d = new Date(raw)
  return Number.isNaN(d.getTime()) ? raw : d.toLocaleString()
})

/** 作者与个人 IP 信息（与根目录 NOTICE / DISCLAIMER.md 保持一致）。 */
const AUTHOR_NAME = '百里觅码'
const AUTHOR_HANDLE = 'yezihack'
const AUTHOR_HOMEPAGE = 'https://7778880.xyz'
const AUTHOR_EMAIL = 'findhtop@163.com'
const REPO_URL = WORKBENCH_REPO_URL

/**
 * 延伸链接（个人主页 / 源码仓库 / 问题反馈 / 许可与免责原文）。
 *
 * 统一走系统浏览器打开，不依赖应用内嵌窗口；数组为空时整组按钮不渲染。
 */
const LINKS = computed<{ label: string; url: string }[]>(() => [
  { label: t('about.homepage'), url: AUTHOR_HOMEPAGE },
  { label: t('about.githubRepo'), url: REPO_URL },
  { label: t('about.feedback'), url: `${REPO_URL}/issues` },
  { label: t('about.thirdPartyNotices'), url: `${REPO_URL}/blob/main/THIRD_PARTY_NOTICES.md` },
])

interface DisclaimerClause {
  id: string
  title: string
  summary: string
  detail: string
}

/** 离线内置完整免责声明（与仓库根目录 DISCLAIMER.md 同步，按当前语言实时切换）。 */
const DISCLAIMER_CLAUSES = computed<DisclaimerClause[]>(() =>
  [
    'as-is',
    'third-party',
    'finance',
    'ai',
    'system-ops',
    'health',
    'music',
    'privacy',
    'ip-takedown',
  ].map((id) => ({
    id,
    title: t(`about.disclaimer.${id}.title`),
    summary: t(`about.disclaimer.${id}.summary`),
    detail: t(`about.disclaimer.${id}.detail`),
  })),
)

/** 主要开源依赖与许可，按「运行时 → 桌面框架 → 界面 → 数据与系统」排列。 */
const COMPONENTS = computed<{ name: string; license: string }[]>(() => [
  { name: 'Go', license: 'BSD-3-Clause' },
  { name: 'Wails v2', license: 'MIT' },
  { name: 'Vue 3', license: 'MIT' },
  { name: 'Element Plus', license: 'MIT' },
  { name: 'Pinia', license: 'MIT' },
  { name: 'TailwindCSS', license: 'MIT' },
  { name: 'Apache ECharts', license: 'Apache-2.0' },
  { name: 'markdown-it', license: 'MIT' },
  { name: 'lunar-javascript', license: 'MIT' },
  { name: 'modernc.org/sqlite', license: 'BSD-3-Clause' },
  { name: 'Cobra', license: 'Apache-2.0' },
  { name: 'Viper', license: 'MIT' },
  { name: 'zerolog', license: 'MIT' },
  { name: 'samber/lo', license: 'MIT' },
  { name: 'getlantern/systray', license: 'Apache-2.0' },
  { name: 'yaml.v3', license: 'MIT / Apache-2.0' },
  { name: 'chaunsin/netease-cloud-music', license: `MIT (${t('about.oss.licensePersonal')})` },
])

interface AttributionItem {
  name: string
  /** 仅供模板决定标签配色，展示文案走 category。 */
  categoryKind: 'reference' | 'data'
  category: string
  module: string
  note: string
  url?: string
}

/** 灵感借鉴项目与外部公开数据来源声明，明示版权归属与使用边界。 */
const ATTRIBUTIONS = computed<AttributionItem[]>(() =>
  (
    [
      { slug: 'health-reminder', categoryKind: 'reference', url: 'https://github.com/kaima2022/Health-reminder' },
      { slug: 'aihot', categoryKind: 'data', url: 'https://aihot.news/' },
      { slug: 'trendshift', categoryKind: 'data', url: 'https://trendshift.io/' },
      { slug: 'zread', categoryKind: 'data', url: 'https://zread.ai/' },
      { slug: 'poetry', categoryKind: 'data', url: 'https://github.com/palemoky/chinese-poetry-api' },
      { slug: 'github-api', categoryKind: 'data', url: 'https://api.github.com/' },
      { slug: 'finance', categoryKind: 'data', url: undefined },
      { slug: 'netease-music', categoryKind: 'data', url: 'https://github.com/chaunsin/netease-cloud-music' },
      { slug: 'ip-geo', categoryKind: 'data', url: 'https://ipwho.is/' },
    ] as const
  ).map(({ slug, categoryKind, url }) => ({
    name: t(`about.attr.${slug}.name`),
    categoryKind,
    category:
      categoryKind === 'reference'
        ? t('about.attr.category.reference')
        : t('about.attr.category.data'),
    module: t(`about.attr.${slug}.module`),
    note: t(`about.attr.${slug}.note`),
    url,
  })),
)

const appTitle = computed(() => localizedAppTitle(info.value?.appTitle || appStore.runtime.appTitle))

const version = computed(() => info.value?.version || appStore.runtime.version || '-')

const isDebugBuild = computed(() => info.value?.debug ?? appStore.runtime.debug)

const commitText = computed(() => {
  const raw = (info.value?.commit || appStore.runtime.commit || '').trim()
  if (!raw || raw === 'dev' || raw === 'unknown') return raw || '-'
  return raw.length > 7 ? raw.slice(0, 7) : raw
})

const buildTimeText = computed(() => {
  const raw = (info.value?.buildTime || '').trim()
  if (!raw || raw === 'unknown') return t('about.localDevBuild')
  const d = new Date(raw)
  if (Number.isNaN(d.getTime())) return raw
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
})

const envRows = computed(() => [
  { label: t('about.env.version'), value: version.value.startsWith('v') ? version.value : `v${version.value}` },
  { label: t('about.env.commit'), value: commitText.value },
  { label: t('about.env.buildTime'), value: buildTimeText.value },
  { label: t('about.env.go'), value: info.value?.goVersion || '-' },
  { label: t('about.env.os'), value: info.value?.osVersion || '-' },
  { label: t('about.env.arch'), value: info.value?.arch || '-' },
  {
    label: t('about.env.mode'),
    value: appStore.previewMode
      ? t('about.env.modePreview')
      : isDebugBuild.value
        ? t('about.env.modeDebug')
        : t('about.env.modeRelease'),
  },
])

const fileRows = computed<{ key: AppPathKey; label: string; hint: string; path: string }[]>(() => [
  {
    key: 'executable',
    label: t('about.files.exe'),
    hint: t('about.files.exeHint'),
    path: info.value?.executablePath || '',
  },
  {
    key: 'database',
    label: t('about.files.db'),
    hint: t('about.files.dbHint'),
    path: info.value?.databasePath || '',
  },
  {
    key: 'log',
    label: t('about.files.log'),
    hint: t('about.files.logHint'),
    path: info.value?.logPath || '',
  },
  {
    key: 'config',
    label: t('about.files.cfg'),
    hint: info.value?.configPath ? t('about.files.cfgLoaded') : t('about.files.cfgDefault'),
    path: info.value?.configPath || '',
  },
])

onMounted(async () => {
  offUpdateStatus = subscribeAppUpdateStatus((ev) => {
    updateStatus.value = ev
  })
  try {
    updateStatus.value = await fetchUpdateStatus()
  } catch {
    // 更新状态属于附加信息，取不到时保留 idle，不影响关于页主体。
  }
  try {
    info.value = await fetchAppInfo()
  } catch (e) {
    // 关于页属于只读信息页，取不到就降级为 bootstrap 里的基础信息，
    // 不弹错误打断用户。
    ElMessage.warning(e instanceof Error ? e.message : String(e))
  } finally {
    loading.value = false
  }
})

onBeforeUnmount(() => {
  offUpdateStatus?.()
  offUpdateStatus = null
})

function updateError(e: unknown): void {
  ElMessage.error(e instanceof Error ? e.message : String(e))
}

async function onCheckUpdate(): Promise<void> {
  try {
    updateStatus.value = await checkForUpdate()
  } catch (e) {
    updateError(e)
  }
}

async function onDownloadUpdate(): Promise<void> {
  try {
    updateStatus.value = await downloadUpdate()
  } catch (e) {
    updateError(e)
  }
}

async function onInstallUpdate(): Promise<void> {
  try {
    const result = await installUpdate()
    if (result.message) {
      if (result.manualInstall) ElMessage.warning(result.message)
      else ElMessage.success(result.message)
    }
    if (result.manualInstall || !result.restarting) {
      updateStatus.value = await fetchUpdateStatus()
    }
  } catch (e) {
    updateError(e)
  }
}

async function onOpenUpdateAsset(): Promise<void> {
  try {
    await openUpdateAsset()
  } catch (e) {
    updateError(e)
  }
}

function buildDiagnostics(): string {
  const i = info.value
  if (!i) return ''
  return [
    t('about.diagTitle', { title: appTitle.value }),
    `${t('about.env.appId')}: ${i.appName}`,
    `${t('about.env.version')}: v${i.version}`,
    `${t('about.env.commit')}: ${i.commit || '-'}`,
    `${t('about.env.buildTime')}: ${i.buildTime || '-'}`,
    `${t('about.env.go')}: ${i.goVersion || '-'}`,
    `${t('about.env.os')}: ${i.osVersion || '-'}`,
    `${t('about.env.arch')}: ${i.arch || '-'}`,
    `${t('about.env.mode')}: ${i.debug ? t('about.env.modeDebug') : t('about.env.modeRelease')}`,
    `${t('about.files.exe')}: ${i.executablePath || '-'}`,
    `${t('about.files.db')}: ${i.databasePath || '-'}`,
    `${t('about.files.log')}: ${i.logPath || '-'}`,
    `${t('about.files.cfg')}: ${i.configPath || t('about.files.cfgDefault')}`,
  ].join('\n')
}

async function onCopy(text: string, tip = t('common.copied')): Promise<void> {
  if (!text) return
  try {
    await copyText(text)
    ElMessage.success(tip)
  } catch (e) {
    ElMessage.error(
      t('common.operationFailed', {
        action: t('common.copyFailed'),
        error: e instanceof Error ? e.message : String(e),
      }),
    )
  }
}

async function onCopyAll(): Promise<void> {
  await onCopy(buildDiagnostics(), t('about.diagCopied'))
}

/** 交给系统文件管理器定位；目标不存在时后端会退回父目录或返回原因。 */
async function onReveal(key: AppPathKey): Promise<void> {
  try {
    await openAppPath(key)
  } catch (e) {
    ElMessage.warning(e instanceof Error ? e.message : String(e))
  }
}

/** 外部链接统一走系统浏览器，不在应用内开新窗口。 */
function openLink(url: string): void {
  void openExternal(url)
}
</script>

<template>
  <div class="h-full min-h-0 overflow-auto">
    <div class="mx-auto max-w-3xl px-6 py-6">
      <el-skeleton v-if="loading" :rows="8" animated />

      <div v-else class="space-y-5">
        <!-- 产品标识：logo + 名称 + 版本 + 个人 IP 名片 -->
        <section class="wb-card p-6">
          <div class="flex items-start gap-4">
            <img :src="logoUrl" :alt="t('about.logoAlt')" class="h-14 w-14 shrink-0 rounded-xl ring-1 ring-c-border-soft" />
            <div class="min-w-0 flex-1">
              <div class="flex flex-wrap items-center gap-x-2.5 gap-y-1.5">
                <h1 class="font-display text-xl font-semibold tracking-tight text-c-strong">
                  {{ appTitle }}
                </h1>
                <span
                  class="rounded-md border border-c-border bg-c-bg px-1.5 py-0.5 font-mono text-[11px] text-c-secondary"
                >
                  v{{ version }}
                </span>
                <span
                  class="rounded-md border border-brand-500/35 bg-brand-500/10 px-1.5 py-0.5 font-mono text-[10.5px] text-brand-300"
                >
                  Apache-2.0
                </span>
                <el-tag v-if="isDebugBuild" size="small" type="warning" effect="plain">
                  {{ t('about.debugTag') }}
                </el-tag>
              </div>
              <p class="mt-2 text-xs leading-relaxed text-c-secondary">
                {{ t('about.tagline') }}
              </p>
              <div class="mt-2.5 flex flex-wrap items-center gap-x-3 gap-y-1 text-[11.5px] text-c-muted">
                <span>
                  {{ t('about.authorLabel') }}<strong class="font-medium text-c-text">{{ AUTHOR_NAME }}</strong>
                  <span class="ml-1 font-mono text-[11px] text-c-placeholder">({{ AUTHOR_HANDLE }})</span>
                </span>
                <span class="text-c-border-strong" aria-hidden="true">·</span>
                <button
                  type="button"
                  class="text-brand-400 underline decoration-brand-500/40 underline-offset-2 transition-colors hover:text-brand-300"
                  @click="openLink(AUTHOR_HOMEPAGE)"
                >
                  7778880.xyz
                </button>
                <span class="text-c-border-strong" aria-hidden="true">·</span>
                <button
                  type="button"
                  class="font-mono text-[11px] text-c-secondary underline decoration-c-border underline-offset-2 transition-colors hover:text-c-strong"
                  :title="t('about.copyEmailTip')"
                  @click="onCopy(AUTHOR_EMAIL, t('about.emailCopied'))"
                >
                  {{ AUTHOR_EMAIL }}
                </button>
              </div>
              <div class="mt-4 flex flex-wrap items-center gap-2">
                <el-button
                  size="small"
                  type="primary"
                  :icon="Reading"
                  @click="openLink(manualUrl)"
                >
                  {{ t('about.userManual') }}
                </el-button>
                <el-button size="small" type="primary" plain :icon="CopyDocument" @click="onCopyAll">
                  {{ t('about.copyDiag') }}
                </el-button>
                <el-button size="small" plain :icon="Document" @click="disclaimerOpen = true">
                  {{ t('about.disclaimer.title') }}
                </el-button>
                <el-button
                  v-for="link in LINKS"
                  :key="link.url"
                  size="small"
                  text
                  @click="openLink(link.url)"
                >
                  {{ link.label }}
                </el-button>
              </div>
            </div>
          </div>
        </section>

        <!-- 应用更新：检查 / 下载 / 校验 / 确认安装 -->
        <section class="wb-card overflow-hidden">
          <header class="flex flex-wrap items-center justify-between gap-2 border-b border-c-border-soft px-5 py-3">
            <h2 class="wb-section-title">{{ t('about.update.title') }}</h2>
            <el-tag size="small" effect="plain" type="info">{{ updateStateLabel }}</el-tag>
          </header>
          <div class="space-y-3 px-5 py-4">
            <div class="grid gap-2 text-xs sm:grid-cols-2">
              <div>
                <span class="text-c-muted">{{ t('about.update.current') }}：</span>
                <span class="font-mono text-c-text">v{{ updateStatus.currentVersion || version }}</span>
              </div>
              <div>
                <span class="text-c-muted">{{ t('about.update.latest') }}：</span>
                <span class="font-mono text-c-text">
                  {{ updateStatus.latestVersion ? `v${updateStatus.latestVersion}` : '-' }}
                </span>
              </div>
              <div>
                <span class="text-c-muted">{{ t('about.update.published') }}：</span>
                <span class="text-c-text">{{ publishedText }}</span>
              </div>
              <div>
                <span class="text-c-muted">{{ t('about.update.asset') }}：</span>
                <span class="break-all font-mono text-c-text">{{ updateStatus.assetName || '-' }}</span>
              </div>
            </div>

            <p v-if="updateStatus.message" class="text-xs leading-relaxed text-c-secondary">
              {{ updateStatus.message }}
            </p>

            <el-progress
              v-if="updateStatus.state === 'downloading'"
              :percentage="updatePercent"
              :stroke-width="8"
            />

            <pre
              v-if="updateStatus.releaseNotes"
              class="max-h-36 overflow-auto whitespace-pre-wrap rounded-md border border-c-border bg-c-bg p-3 text-[11px] leading-relaxed text-c-secondary"
            >{{ updateStatus.releaseNotes }}</pre>

            <div
              v-if="updateStatus.manualInstall && updateStatus.downloadPath"
              class="rounded-md border border-amber-500/40 bg-amber-500/10 p-3 text-[11px] leading-relaxed text-amber-200"
            >
              <div class="break-all font-mono">{{ updateStatus.downloadPath }}</div>
              <el-button class="mt-2" size="small" @click="onOpenUpdateAsset">
                {{ t('about.update.openAsset') }}
              </el-button>
            </div>

            <div class="flex flex-wrap items-center gap-2">
              <el-button size="small" :loading="updateStatus.state === 'checking'" @click="onCheckUpdate">
                {{ t('about.update.checkBtn') }}
              </el-button>
              <el-button
                v-if="canDownload"
                size="small"
                type="primary"
                @click="onDownloadUpdate"
              >
                {{ t('about.update.downloadBtn') }}
              </el-button>
              <el-button
                v-if="canInstall"
                size="small"
                type="primary"
                @click="onInstallUpdate"
              >
                {{ t('about.update.installBtn') }}
              </el-button>
              <el-button
                v-if="updateStatus.downloadPath && !canInstall"
                size="small"
                plain
                @click="onOpenUpdateAsset"
              >
                {{ t('about.update.openAsset') }}
              </el-button>
              <el-button
                v-if="updateStatus.releaseURL"
                size="small"
                text
                @click="openLink(updateStatus.releaseURL)"
              >
                {{ t('about.update.releasePage') }}
              </el-button>
            </div>
          </div>
        </section>

        <!-- 运行环境 -->
        <section class="wb-card overflow-hidden">
          <header class="flex items-baseline justify-between border-b border-c-border-soft px-5 py-3">
            <h2 class="wb-section-title">{{ t('about.env.title') }}</h2>
            <span class="text-[11px] text-c-muted">{{ t('about.env.sub') }}</span>
          </header>
          <dl>
            <div
              v-for="row in envRows"
              :key="row.label"
              class="flex items-baseline gap-4 border-b border-c-border-soft px-5 py-2.5 last:border-b-0"
            >
              <dt class="w-28 shrink-0 text-[11.5px] text-c-muted">{{ row.label }}</dt>
              <dd class="min-w-0 flex-1 font-mono text-xs text-c-text">{{ row.value }}</dd>
            </div>
          </dl>
        </section>

        <!-- 数据与文件：可复制、可定位 -->
        <section class="wb-card overflow-hidden">
          <header class="flex items-baseline justify-between border-b border-c-border-soft px-5 py-3">
            <h2 class="wb-section-title">{{ t('about.files.title') }}</h2>
            <span class="text-[11px] text-c-muted">{{ t('about.files.sub') }}</span>
          </header>
          <dl>
            <div
              v-for="row in fileRows"
              :key="row.key"
              class="flex items-start gap-3 border-b border-c-border-soft px-5 py-3 last:border-b-0"
            >
              <dt class="w-28 shrink-0 pt-0.5 text-[11.5px] text-c-muted">{{ row.label }}</dt>
              <dd class="min-w-0 flex-1">
                <p
                  class="break-all font-mono text-[12px] leading-relaxed"
                  :class="row.path ? 'text-c-text' : 'text-c-placeholder'"
                >
                  {{ row.path || '—' }}
                </p>
                <p class="mt-0.5 text-[11px] leading-relaxed text-c-muted">{{ row.hint }}</p>
              </dd>
              <div class="flex shrink-0 items-center">
                <el-button
                  size="small"
                  text
                  :icon="CopyDocument"
                  :disabled="!row.path"
                  :title="t('about.files.copyTip')"
                  @click="onCopy(row.path, t('about.files.copiedPath', { label: row.label }))"
                />
                <el-button
                  size="small"
                  text
                  :icon="FolderOpened"
                  :disabled="!row.path"
                  :title="t('about.files.revealTip')"
                  @click="onReveal(row.key)"
                />
              </div>
            </div>
          </dl>
        </section>

        <!-- 免责声明：应用内随时可查，与 GitHub 仓库 DISCLAIMER.md 保持一致 -->
        <section class="wb-card overflow-hidden">
          <header class="flex flex-wrap items-center justify-between gap-2 border-b border-c-border-soft px-5 py-3">
            <div>
              <h2 class="wb-section-title">{{ t('about.disclaimer.title') }}</h2>
              <p class="mt-0.5 text-[11px] text-c-muted">{{ t('about.disclaimer.sub') }}</p>
            </div>
            <div class="flex items-center gap-1">
              <el-button size="small" text type="primary" @click="disclaimerOpen = true">
                {{ t('about.disclaimer.readFull') }}
              </el-button>
              <el-button
                size="small"
                text
                @click="openLink(`${REPO_URL}/blob/main/DISCLAIMER.md`)"
              >
                {{ t('about.disclaimer.githubOriginal') }}
              </el-button>
            </div>
          </header>
          <ul class="divide-y divide-c-border-soft">
            <li
              v-for="clause in DISCLAIMER_CLAUSES"
              :key="clause.id"
              class="px-5 py-2.5"
            >
              <p class="text-xs font-medium text-c-strong">{{ clause.title }}</p>
              <p class="mt-0.5 text-[11px] leading-relaxed text-c-muted">{{ clause.summary }}</p>
            </li>
          </ul>
          <div class="flex flex-wrap items-center justify-between gap-2 border-t border-c-border-soft bg-c-bg/50 px-5 py-2.5 text-[11px] text-c-muted">
            <span>
              {{ t('about.disclaimer.contactLabel') }}
              <button
                type="button"
                class="font-mono text-c-text underline decoration-c-border underline-offset-2 hover:text-brand-400"
                @click="onCopy(AUTHOR_EMAIL, t('about.emailCopied'))"
              >
                {{ AUTHOR_EMAIL }}
              </button>
            </span>
            <button
              type="button"
              class="text-brand-400 hover:underline"
              @click="openLink(`${REPO_URL}/issues`)"
            >
              {{ t('about.disclaimer.gotoIssues') }}
            </button>
          </div>
        </section>

        <!-- 参考借鉴与数据来源 -->
        <section class="wb-card overflow-hidden">
          <header class="flex items-baseline justify-between border-b border-c-border-soft px-5 py-3">
            <h2 class="wb-section-title">{{ t('about.attr.title') }}</h2>
            <span class="text-[11px] text-c-muted">{{ t('about.attr.sub') }}</span>
          </header>
          <ul class="divide-y divide-c-border-soft">
            <li
              v-for="item in ATTRIBUTIONS"
              :key="item.name"
              class="flex items-start justify-between gap-3 px-5 py-2.5"
            >
              <div class="min-w-0 flex-1">
                <div class="flex flex-wrap items-center gap-1.5">
                  <span
                    class="rounded border px-1.5 py-0.5 text-[10px] font-medium"
                    :class="
                      item.categoryKind === 'reference'
                        ? 'border-brand-500/35 bg-brand-500/10 text-brand-300'
                        : 'border-c-border bg-c-bg text-c-muted'
                    "
                  >
                    {{ item.category }}
                  </span>
                  <button
                    v-if="item.url"
                    type="button"
                    class="text-left text-xs font-medium text-c-strong underline decoration-c-border underline-offset-2 transition-colors hover:text-brand-400"
                    @click="openLink(item.url)"
                  >
                    {{ item.name }}
                  </button>
                  <span v-else class="text-xs font-medium text-c-strong">{{ item.name }}</span>
                  <span class="text-[11px] text-c-placeholder">· {{ item.module }}</span>
                </div>
                <p class="mt-0.5 text-[11px] leading-relaxed text-c-muted">{{ item.note }}</p>
              </div>
            </li>
          </ul>
        </section>

        <!-- 开源组件与许可 -->
        <section class="wb-card overflow-hidden">
          <header class="flex items-baseline justify-between border-b border-c-border-soft px-5 py-3">
            <h2 class="wb-section-title">{{ t('about.oss.title') }}</h2>
            <span class="text-[11px] text-c-muted">{{ t('about.oss.sub') }}</span>
          </header>
          <ul class="flex flex-wrap gap-1.5 p-4">
            <li
              v-for="c in COMPONENTS"
              :key="c.name"
              class="flex items-baseline gap-1.5 rounded-md border border-c-border-soft bg-c-bg px-2 py-1"
            >
              <span class="text-[11.5px] text-c-text">{{ c.name }}</span>
              <span class="font-mono text-[10.5px] text-c-muted">{{ c.license }}</span>
            </li>
          </ul>
          <p class="border-t border-c-border-soft px-5 py-2.5 text-[11px] leading-relaxed text-c-muted">
            {{ t('about.oss.notePre') }}
            <a
              :href="`${REPO_URL}/blob/main/NOTICE`"
              class="underline decoration-c-border hover:text-c-text"
              @click.prevent="openLink(`${REPO_URL}/blob/main/NOTICE`)"
            >NOTICE</a>
            {{ t('about.oss.noteJoin') }}
            <a
              :href="`${REPO_URL}/blob/main/THIRD_PARTY_NOTICES.md`"
              class="underline decoration-c-border hover:text-c-text"
              @click.prevent="openLink(`${REPO_URL}/blob/main/THIRD_PARTY_NOTICES.md`)"
            >THIRD_PARTY_NOTICES.md</a>{{ t('about.oss.notePost') }}
          </p>
        </section>

        <footer class="pb-2 text-center text-[11px] leading-relaxed text-c-muted">
          <p>{{ t('about.footer.build', { title: appTitle, version, commit: commitText }) }}</p>
          <p class="mt-0.5">
            © 2026 {{ AUTHOR_NAME }} ({{ AUTHOR_HANDLE }}) ·
            <a
              :href="AUTHOR_HOMEPAGE"
              class="underline decoration-c-border hover:text-c-text"
              @click.prevent="openLink(AUTHOR_HOMEPAGE)"
            >7778880.xyz</a>
            · {{ t('about.footer.licensePre') }}
            <a
              href="https://www.apache.org/licenses/LICENSE-2.0"
              class="underline decoration-c-border hover:text-c-text"
              @click.prevent="openLink('https://www.apache.org/licenses/LICENSE-2.0')"
            >Apache-2.0</a>
            {{ t('about.footer.licensePost') }}
          </p>
        </footer>
      </div>
    </div>

    <!-- 完整免责声明弹窗：便于离线完整逐条查阅 -->
    <el-dialog
      v-model="disclaimerOpen"
      :title="t('about.disclaimer.dialogTitle')"
      width="680px"
      align-center
      append-to-body
    >
      <div class="max-h-[64vh] space-y-4 overflow-y-auto pr-1 text-xs leading-relaxed text-c-secondary">
        <p class="rounded-lg border border-c-border-soft bg-c-bg px-3.5 py-2.5 text-[11.5px] text-c-muted">
          {{ t('about.disclaimer.dialogIntroPre') }}<strong class="text-c-strong">{{ t('about.disclaimer.dialogIntroApp') }}</strong>{{ t('about.disclaimer.dialogIntroPost') }}
        </p>

        <section
          v-for="clause in DISCLAIMER_CLAUSES"
          :key="clause.id"
          class="space-y-1"
        >
          <h3 class="text-[13px] font-semibold text-c-strong">{{ clause.title }}</h3>
          <p class="text-xs leading-relaxed text-c-secondary">{{ clause.detail }}</p>
        </section>

        <div class="rounded-lg border border-c-border-soft bg-c-bg px-3.5 py-2.5 text-[11.5px] text-c-muted">
          <p>
            {{ t('about.disclaimer.dialogAuthor') }}<strong class="text-c-text">{{ AUTHOR_NAME }} ({{ AUTHOR_HANDLE }})</strong>
            · {{ t('about.disclaimer.dialogHomepage') }}
            <button
              type="button"
              class="text-brand-400 underline underline-offset-2"
              @click="openLink(AUTHOR_HOMEPAGE)"
            >
              7778880.xyz
            </button>
            · {{ t('about.disclaimer.dialogEmail') }}
            <button
              type="button"
              class="font-mono text-c-text underline underline-offset-2"
              @click="onCopy(AUTHOR_EMAIL, t('about.emailCopied'))"
            >
              {{ AUTHOR_EMAIL }}
            </button>
          </p>
        </div>
      </div>
      <template #footer>
        <div class="flex flex-wrap items-center justify-between gap-2">
          <el-button
            size="small"
            text
            @click="openLink(`${REPO_URL}/blob/main/DISCLAIMER.md`)"
          >
            {{ t('about.disclaimer.viewOnGithub') }}
          </el-button>
          <el-button size="small" type="primary" @click="disclaimerOpen = false">
            {{ t('about.disclaimer.understood') }}
          </el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

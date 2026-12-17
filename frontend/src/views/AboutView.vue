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
import { computed, onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { CopyDocument, FolderOpened } from '@element-plus/icons-vue'

import logoUrl from '@/assets/images/bl-work-mark.svg'
import { copyText, fetchAppInfo, openAppPath, openExternal } from '@/api/backend'
import { localizedAppTitle, useI18n } from '@/i18n'
import { useAppStore } from '@/stores/app'
import type { AppInfo, AppPathKey } from '@/types/baili-work'
import type { TabItem } from '@/types/tab'

defineProps<{ tab?: TabItem }>()

const appStore = useAppStore()
const { t } = useI18n()

const info = ref<AppInfo | null>(null)
const loading = ref(true)

const LINKS = computed<{ label: string; url: string }[]>(() => [
  { label: t('about.githubRepo'), url: 'https://github.com/yezihack/baili-work' },
  { label: t('about.feedback'), url: 'https://github.com/yezihack/baili-work/issues' },
])

/** 主要开源依赖与许可，按「运行时 → 桌面框架 → 界面 → 数据」排列。 */
const COMPONENTS: { name: string; license: string }[] = [
  { name: 'Go', license: 'BSD-3-Clause' },
  { name: 'Wails v2', license: 'MIT' },
  { name: 'Vue 3', license: 'MIT' },
  { name: 'Element Plus', license: 'MIT' },
  { name: 'Pinia', license: 'MIT' },
  { name: 'TailwindCSS', license: 'MIT' },
  { name: 'ECharts', license: 'Apache-2.0' },
  { name: 'SQLite', license: 'BSD-3-Clause' },
  { name: 'Cobra', license: 'Apache-2.0' },
  { name: 'Viper', license: 'MIT' },
  { name: 'zerolog', license: 'MIT' },
]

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
        <!-- 产品标识：logo + 名称 + 版本 + 一句话定位 -->
        <section class="wb-card p-6">
          <div class="flex items-start gap-4">
            <img :src="logoUrl" alt="" class="h-14 w-14 shrink-0 rounded-xl" />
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
                <el-tag v-if="isDebugBuild" size="small" type="warning" effect="plain">
                  {{ t('about.debugTag') }}
                </el-tag>
              </div>
              <p class="mt-2 text-xs leading-relaxed text-c-secondary">
                {{ t('about.tagline') }}
              </p>
              <div class="mt-4 flex flex-wrap items-center gap-2">
                <el-button size="small" type="primary" plain :icon="CopyDocument" @click="onCopyAll">
                  {{ t('about.copyDiag') }}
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
        </section>

        <footer class="pb-2 text-center text-[11px] leading-relaxed text-c-muted">
          <p>{{ t('about.footer.build', { title: appTitle, version, commit: commitText }) }}</p>
          <p class="mt-0.5">
            {{ t('about.footer.licensePre') }}
            <a
              href="https://opensource.org/license/mit"
              class="underline decoration-c-border hover:text-c-text"
              @click.prevent="openLink('https://opensource.org/license/mit')"
            >MIT</a>
            {{ t('about.footer.licensePost') }}
          </p>
        </footer>
      </div>
    </div>
  </div>
</template>

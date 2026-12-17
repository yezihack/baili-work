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
import { useAppStore } from '@/stores/app'
import type { AppInfo, AppPathKey } from '@/types/baili-work'
import type { TabItem } from '@/types/tab'

defineProps<{ tab?: TabItem }>()

const appStore = useAppStore()

const info = ref<AppInfo | null>(null)
const loading = ref(true)

/**
 * 延伸链接（源码仓库 / 问题反馈）。
 *
 * 统一走系统浏览器打开，不依赖应用内嵌窗口；数组为空时整组按钮不渲染。
 */
const LINKS: { label: string; url: string }[] = [
  { label: 'GitHub 仓库', url: 'https://github.com/yezihack/baili-work' },
  { label: '问题反馈', url: 'https://github.com/yezihack/baili-work/issues' },
]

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

const appTitle = computed(() => info.value?.appTitle || appStore.runtime.appTitle || '百里觅码工作台')

const version = computed(() => info.value?.version || appStore.runtime.version || '-')

/** 调试构建单独标记，避免排查时把开发版当成用户正式版。 */
const isDebugBuild = computed(() => info.value?.debug ?? appStore.runtime.debug)

/**
 * 构建提交显示短哈希。
 *
 * 未注入时后端给 "dev"，长哈希对用户没有意义，只取前 7 位即可与提交记录对上。
 */
const commitText = computed(() => {
  const raw = (info.value?.commit || appStore.runtime.commit || '').trim()
  if (!raw || raw === 'dev' || raw === 'unknown') return raw || '-'
  return raw.length > 7 ? raw.slice(0, 7) : raw
})

/**
 * 构建时间本地化。
 *
 * 后端未注入 ldflags 时给的是 "unknown"，此时如实说明是本地开发构建，
 * 而不是显示一个看起来像错误的时间。
 */
const buildTimeText = computed(() => {
  const raw = (info.value?.buildTime || '').trim()
  if (!raw || raw === 'unknown') return '未记录（本地开发构建）'
  const d = new Date(raw)
  if (Number.isNaN(d.getTime())) return raw
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
})

/** 运行环境：回答「跑的是哪个版本、在什么系统上」。 */
const envRows = computed(() => [
  { label: '版本号', value: version.value.startsWith('v') ? version.value : `v${version.value}` },
  { label: '构建提交', value: commitText.value },
  { label: '构建时间', value: buildTimeText.value },
  { label: 'Go 运行时', value: info.value?.goVersion || '-' },
  { label: '操作系统', value: info.value?.osVersion || '-' },
  { label: '系统架构', value: info.value?.arch || '-' },
  {
    label: '运行模式',
    value: appStore.previewMode
      ? '浏览器预览（未连接后端）'
      : isDebugBuild.value
        ? '调试模式（输出 debug 级日志）'
        : '正式模式',
  },
])

/** 数据与文件：每条都对应一个可复制的绝对路径。 */
const fileRows = computed<{ key: AppPathKey; label: string; hint: string; path: string }[]>(() => [
  {
    key: 'executable',
    label: '应用程序',
    hint: '当前运行的二进制文件',
    path: info.value?.executablePath || '',
  },
  {
    key: 'database',
    label: '工作台库',
    hint: '设置与密钥、任务、收藏、榜单快照同库存放',
    path: info.value?.databasePath || '',
  },
  {
    key: 'log',
    label: '运行日志',
    hint: '同目录 crash.log 记录启动阶段的致命错误',
    path: info.value?.logPath || '',
  },
  {
    key: 'config',
    label: '配置文件',
    hint: info.value?.configPath ? '启动时实际加载的配置文件' : '未使用配置文件，全部采用内置默认值',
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

/** 汇总一段可直接贴进问题反馈的纯文本诊断信息。 */
function buildDiagnostics(): string {
  const i = info.value
  if (!i) return ''
  return [
    `${i.appTitle} 诊断信息`,
    `应用标识：${i.appName}`,
    `版本号：v${i.version}`,
    `构建提交：${i.commit || '-'}`,
    `构建时间：${i.buildTime || '-'}`,
    `Go 运行时：${i.goVersion || '-'}`,
    `操作系统：${i.osVersion || '-'}`,
    `系统架构：${i.arch || '-'}`,
    `运行模式：${i.debug ? '调试模式' : '正式模式'}`,
    `程序路径：${i.executablePath || '-'}`,
    `工作台库：${i.databasePath || '-'}`,
    `运行日志：${i.logPath || '-'}`,
    `配置文件：${i.configPath || '未使用（内置默认值）'}`,
  ].join('\n')
}

async function onCopy(text: string, tip = '已复制'): Promise<void> {
  if (!text) return
  try {
    await copyText(text)
    ElMessage.success(tip)
  } catch (e) {
    ElMessage.error(`复制失败：${e instanceof Error ? e.message : String(e)}`)
  }
}

async function onCopyAll(): Promise<void> {
  await onCopy(buildDiagnostics(), '诊断信息已复制')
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
            <img :src="logoUrl" alt="百里觅码工作台" class="h-14 w-14 shrink-0 rounded-xl ring-1 ring-c-border-soft" />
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
                  调试构建
                </el-tag>
              </div>
              <p class="mt-2 text-xs leading-relaxed text-c-secondary">
                本地优先的开发工作台：把 GitHub 榜单洞察、任务与专注计时、进程 / 端口 / GPU
                监控收在一处。所有数据都存放在本机，不上传任何服务器。
              </p>
              <div class="mt-4 flex flex-wrap items-center gap-2">
                <el-button size="small" type="primary" plain :icon="CopyDocument" @click="onCopyAll">
                  复制诊断信息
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
            <h2 class="wb-section-title">运行环境</h2>
            <span class="text-[11px] text-c-muted">核对版本与兼容性</span>
          </header>
          <dl>
            <div
              v-for="row in envRows"
              :key="row.label"
              class="flex items-baseline gap-4 border-b border-c-border-soft px-5 py-2.5 last:border-b-0"
            >
              <dt class="w-24 shrink-0 text-[11.5px] text-c-muted">{{ row.label }}</dt>
              <dd class="min-w-0 flex-1 font-mono text-xs text-c-text">{{ row.value }}</dd>
            </div>
          </dl>
        </section>

        <!-- 数据与文件：可复制、可定位 -->
        <section class="wb-card overflow-hidden">
          <header class="flex items-baseline justify-between border-b border-c-border-soft px-5 py-3">
            <h2 class="wb-section-title">数据与文件</h2>
            <span class="text-[11px] text-c-muted">反馈问题时可直接附上路径</span>
          </header>
          <dl>
            <div
              v-for="row in fileRows"
              :key="row.key"
              class="flex items-start gap-3 border-b border-c-border-soft px-5 py-3 last:border-b-0"
            >
              <dt class="w-24 shrink-0 pt-0.5 text-[11.5px] text-c-muted">{{ row.label }}</dt>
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
                  title="复制路径"
                  @click="onCopy(row.path, `${row.label}路径已复制`)"
                />
                <el-button
                  size="small"
                  text
                  :icon="FolderOpened"
                  :disabled="!row.path"
                  title="在资源管理器中定位"
                  @click="onReveal(row.key)"
                />
              </div>
            </div>
          </dl>
        </section>

        <!-- 开源组件与许可 -->
        <section class="wb-card overflow-hidden">
          <header class="flex items-baseline justify-between border-b border-c-border-soft px-5 py-3">
            <h2 class="wb-section-title">开源组件</h2>
            <span class="text-[11px] text-c-muted">本软件基于以下开源项目构建</span>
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
          <p>{{ appTitle }} · v{{ version }} · 构建 {{ commitText }}</p>
          <p class="mt-0.5">
            © 2026 yezihack · 本项目以
            <a
              href="https://opensource.org/license/mit"
              class="underline decoration-c-border hover:text-c-text"
              @click.prevent="openLink('https://opensource.org/license/mit')"
            >MIT</a>
            许可开源
          </p>
        </footer>
      </div>
    </div>
  </div>
</template>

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
import { CopyDocument, Document, FolderOpened, Reading } from '@element-plus/icons-vue'

import logoUrl from '@/assets/images/bl-work-mark.svg'
import { copyText, fetchAppInfo, openAppPath, openExternal } from '@/api/backend'
import { localizedAppTitle, useI18n } from '@/i18n'
import { useAppStore } from '@/stores/app'
import { WORKBENCH_MANUAL_URL, WORKBENCH_REPO_URL } from '@/utils/links'
import type { AppInfo, AppPathKey } from '@/types/baili-work'
import type { TabItem } from '@/types/tab'

defineProps<{ tab?: TabItem }>()

const appStore = useAppStore()
const { t } = useI18n()

const info = ref<AppInfo | null>(null)
const loading = ref(true)
const disclaimerOpen = ref(false)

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

/** 离线内置完整免责声明（与仓库根目录 DISCLAIMER.md 同步）。 */
const DISCLAIMER_CLAUSES: DisclaimerClause[] = [
  {
    id: 'as-is',
    title: '1. 软件性质与「按现状提供」',
    summary: '免费开源软件，按现状（AS IS）提供，不作明示或暗示担保，使用风险由使用者自担。',
    detail:
      '本软件由百里觅码（yezihack）个人发起并以 Apache License 2.0 开源提供，按「现状（AS IS）」及「可用（AS AVAILABLE）」状态免费分发。作者不对本软件的完整性、准确性、稳定性、持续可用性、无错误运行或对任何特定用途的适用性作任何明示或暗示的担保。在适用法律允许的最大范围内，因使用或无法使用本软件所导致的任何直接、间接、附带、特殊或后果性损失，作者均不承担任何法律责任。',
  },
  {
    id: 'third-party',
    title: '2. 第三方数据来源与接口合规责任',
    summary: '开源协议仅覆盖自研源码，不替代任何第三方接口授权；严禁违反上游条款商用或再分发。',
    detail:
      '本软件部分功能在用户本机运行时按需直连公开网络接口或第三方服务（含 AIHOT、TrendShift、zread.ai、诗泉古诗词 API、GitHub REST API、东方财富/天天基金/新浪财经/腾讯财经、网易云音乐及 IP 定位服务等）。本软件不托管、不镜像、不保证任何第三方数据的真实性或持续可用性，相关著作权归原提供方所有。Apache-2.0 仅适用于本仓库自研源码，不代表获得第三方服务商业授权；因违反第三方条款、超出频控或对外商用再分发引发的限流、封号及法律纠纷均由使用者自行承担。',
  },
  {
    id: 'finance',
    title: '3. 金融行情与 AI 投研非投资建议',
    summary: '行情、指标及 AI 投研分析可能存在延迟或幻觉，仅供参考，绝不构成任何投资建议。',
    detail:
      '本软件「投资管理」与「股票市场」模块展示的指数、个股行情、基金净值、资金流向、公告快讯、技术指标及 AI 生成的分析报告与多空辩论内容，可能因网络、接口变动、缓存或大模型局限性存在延迟、偏差、缺失或幻觉，仅供个人学习与信息整理参考，绝对不构成任何证券买卖建议、投资咨询或收益承诺。市场有风险，投资需谨慎，依据本软件信息作出的任何投资决策及盈亏均由使用者自行承担。',
  },
  {
    id: 'ai',
    title: '4. AI 生成内容与自有密钥责任',
    summary: 'AI 响应来自用户自配模型服务，请自行甄别内容准确性并妥善保管 API Key 与额度。',
    detail:
      '本软件内置的 AI 能力仅作为本地协议客户端，实际推理结果由用户自行配置的第三方或本地大模型服务生成。作者不对模型输出内容的准确性、合法性或合规性负责。请妥善保管自行配置的 API Key、账号与调用额度，并遵守对应模型服务商的使用规范与所在地法律法规。',
  },
  {
    id: 'system-ops',
    title: '5. 系统级高权限功能使用风险',
    summary: '健康管理严格锁屏（全局键盘钩子）与结束进程属系统级操作，请在非关键场景谨慎使用。',
    detail:
      '开启健康管理严格模式时，本软件会通过操作系统原生接口（如 Windows 全局低级键盘钩子 WH_KEYBOARD_LL 与全屏遮罩）辅助中断操作以保护健康，请勿在关键生产作业或紧急事务期间开启；如遇异常可通过系统安全快捷键（如 Ctrl + Alt + Del）恢复控制。系统工具中的结束进程功能可能导致目标程序未保存数据丢失或系统不稳定，请在执行前自行核实目标进程。',
  },
  {
    id: 'health',
    title: '6. 健康提醒非医疗建议',
    summary: '久坐、饮水、护眼提醒仅作日常办公作息辅助，不构成任何医学诊断或治疗指导。',
    detail:
      '本软件「健康管理」模块提供的久坐、饮水、护眼等定时提醒及统计数据，仅作为日常办公作息辅助工具，不构成任何医学建议、诊断或治疗指导。如有眼部、颈椎或其他健康问题，请及时咨询专业医疗机构。',
  },
  {
    id: 'music',
    title: '7. 音乐模块与版权声明',
    summary: '仅供个人学习研究与本人账号在线播放，不提供离线下载、不绕过付费或版权限制。',
    detail:
      '本软件「音乐」模块仅作为个人学习研究与技术验证用途，支持用户在自主扫码登录本人账号后进行在线播放与局域网 DLNA 投屏。本软件不提供音频离线下载、不绕过付费/VIP 版权限制、不存储或分发任何受版权保护的音视频内容。所有音乐、歌词与封面版权均归原权利人及对应平台所有，严禁用于任何商业用途或侵权行为。',
  },
  {
    id: 'privacy',
    title: '8. 本地数据安全与隐私责任',
    summary: '所有个人数据仅存本机 ~/.bailiwork/，不设云端服务器；请做好设备防护与定期备份。',
    detail:
      '本软件遵循本地优先原则，不设自有云端服务器，不收集、追踪或上传您的个人待办、笔记、投资记录、加密密钥或登录凭证，所有数据仅保存在本机用户目录（~/.bailiwork/）。请妥善保护本机设备安全，定期使用内置热备份功能并安全保管备份文件；因设备遗失、恶意软件、误操作、硬件故障或备份外泄造成的损毁或泄露，作者不承担责任。',
  },
  {
    id: 'ip-takedown',
    title: '9. 品牌标识保护与侵权反馈通道',
    summary: '「百里觅码」「Bailiwork」及原创图标归作者所有；侵权反馈请联系 findhtop@163.com。',
    detail:
      '「百里觅码」「百里觅码工作台」「Bailiwork」及本软件原创品牌图标归作者百里觅码（yezihack）所有。基于 Apache-2.0 二次分发须保留 NOTICE 归属声明，且不得冒充官方发布或误导用户。如任何权利人认为本软件的代码、界面、文档或外部接口调用侵犯了您的合法权益，请发送邮件至 findhtop@163.com 或提交 GitHub Issue，作者将在核实后第一时间更正、致谢或下线相关模块。',
  },
]

/** 主要开源依赖与许可，按「运行时 → 桌面框架 → 界面 → 数据与系统」排列。 */
const COMPONENTS: { name: string; license: string }[] = [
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
  { name: 'chaunsin/netease-cloud-music', license: 'MIT (仅个人学习)' },
]

interface AttributionItem {
  name: string
  category: '借鉴参考' | '数据来源'
  module: string
  note: string
  url?: string
}

/** 灵感借鉴项目与外部公开数据来源声明，明示版权归属与使用边界。 */
const ATTRIBUTIONS: AttributionItem[] = [
  {
    name: 'Health Reminder',
    category: '借鉴参考',
    module: '健康管理',
    note: 'MIT (© 2025 健康办公助手项目组) · 产品理念与交互设计参考，Go / Vue 独立实现',
    url: 'https://github.com/kaima2022/Health-reminder',
  },
  {
    name: 'AIHOT',
    category: '数据来源',
    module: 'AI 新闻',
    note: '公开只读 API · 个人/公益/内部非商业免费，对外商用须书面授权',
    url: 'https://aihot.news/',
  },
  {
    name: 'TrendShift',
    category: '数据来源',
    module: 'GitHub 榜单',
    note: '榜单排名与分析归 TrendShift 所有 · 仅限本机浏览，禁止公开再分发',
    url: 'https://trendshift.io/',
  },
  {
    name: 'zread.ai',
    category: '数据来源',
    module: '仓库解读',
    note: '按需实时速览与原站跳转 · 不落库、不用于模型训练',
    url: 'https://zread.ai/',
  },
  {
    name: '诗泉 (chinese-poetry-api)',
    category: '数据来源',
    module: '每日诗词',
    note: '低频调用公开随机诗词接口 (poetry.palemoky.com) · 未嵌入服务端源码',
    url: 'https://github.com/palemoky/chinese-poetry-api',
  },
  {
    name: 'GitHub REST API',
    category: '数据来源',
    module: '仓库收藏',
    note: '按地址收藏时的公开元数据兜底 · 遵循 GitHub 服务条款',
    url: 'https://api.github.com/',
  },
  {
    name: '东方财富 / 天天基金 / 新浪财经 / 腾讯财经',
    category: '数据来源',
    module: '投资与股市',
    note: '公开行情与财经快讯 · 版权归各数据源方，仅供参考、不构成投资建议',
  },
  {
    name: '网易云音乐 (via chaunsin/netease-cloud-music)',
    category: '数据来源',
    module: '音乐模块',
    note: '仅本人扫码在线播放 · 上游库声明仅供个人学习，严禁商业用途',
    url: 'https://github.com/chaunsin/netease-cloud-music',
  },
  {
    name: 'ipwho.is / ipapi.co + NOAA 太阳算法',
    category: '数据来源',
    module: '自动主题',
    note: '粗略经纬度定位与公有领域日出日落公式 · 仅本机缓存',
    url: 'https://ipwho.is/',
  },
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
        <!-- 产品标识：logo + 名称 + 版本 + 个人 IP 名片 -->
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
                  作者：<strong class="font-medium text-c-text">{{ AUTHOR_NAME }}</strong>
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
                  title="点击复制联系邮箱"
                  @click="onCopy(AUTHOR_EMAIL, '联系邮箱已复制')"
                >
                  {{ AUTHOR_EMAIL }}
                </button>
              </div>
              <div class="mt-4 flex flex-wrap items-center gap-2">
                <el-button
                  size="small"
                  type="primary"
                  :icon="Reading"
                  @click="openLink(WORKBENCH_MANUAL_URL)"
                >
                  {{ t('about.userManual') }}
                </el-button>
                <el-button size="small" type="primary" plain :icon="CopyDocument" @click="onCopyAll">
                  {{ t('about.copyDiag') }}
                </el-button>
                <el-button size="small" plain :icon="Document" @click="disclaimerOpen = true">
                  免责声明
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

        <!-- 免责声明：应用内随时可查，与 GitHub 仓库 DISCLAIMER.md 保持一致 -->
        <section class="wb-card overflow-hidden">
          <header class="flex flex-wrap items-center justify-between gap-2 border-b border-c-border-soft px-5 py-3">
            <div>
              <h2 class="wb-section-title">免责声明</h2>
              <p class="mt-0.5 text-[11px] text-c-muted">
                继续使用本软件即视为您已阅读并同意以下条款
              </p>
            </div>
            <div class="flex items-center gap-1">
              <el-button size="small" text type="primary" @click="disclaimerOpen = true">
                阅读完整全文
              </el-button>
              <el-button
                size="small"
                text
                @click="openLink(`${REPO_URL}/blob/main/DISCLAIMER.md`)"
              >
                GitHub 原文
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
              侵权反馈与合规联系：
              <button
                type="button"
                class="font-mono text-c-text underline decoration-c-border underline-offset-2 hover:text-brand-400"
                @click="onCopy(AUTHOR_EMAIL, '联系邮箱已复制')"
              >
                {{ AUTHOR_EMAIL }}
              </button>
            </span>
            <button
              type="button"
              class="text-brand-400 hover:underline"
              @click="openLink(`${REPO_URL}/issues`)"
            >
              前往 GitHub Issues
            </button>
          </div>
        </section>

        <!-- 参考借鉴与数据来源 -->
        <section class="wb-card overflow-hidden">
          <header class="flex items-baseline justify-between border-b border-c-border-soft px-5 py-3">
            <h2 class="wb-section-title">参考借鉴与数据来源</h2>
            <span class="text-[11px] text-c-muted">第三方内容与服务受各自条款约束</span>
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
                      item.category === '借鉴参考'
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
            包含 Apache ECharts（© The Apache Software Foundation）及 yaml.v3（© Canonical Ltd.）等遵循
            Apache-2.0 许可的组件；本项目归属声明与完整第三方许可详见仓库根目录
            <a
              :href="`${REPO_URL}/blob/main/NOTICE`"
              class="underline decoration-c-border hover:text-c-text"
              @click.prevent="openLink(`${REPO_URL}/blob/main/NOTICE`)"
            >NOTICE</a>
            与
            <a
              :href="`${REPO_URL}/blob/main/THIRD_PARTY_NOTICES.md`"
              class="underline decoration-c-border hover:text-c-text"
              @click.prevent="openLink(`${REPO_URL}/blob/main/THIRD_PARTY_NOTICES.md`)"
            >THIRD_PARTY_NOTICES.md</a>。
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
      title="百里觅码工作台（Bailiwork）免责声明"
      width="680px"
      align-center
      append-to-body
    >
      <div class="max-h-[64vh] space-y-4 overflow-y-auto pr-1 text-xs leading-relaxed text-c-secondary">
        <p class="rounded-lg border border-c-border-soft bg-c-bg px-3.5 py-2.5 text-[11.5px] text-c-muted">
          欢迎使用 <strong class="text-c-strong">百里觅码工作台（Bailiwork）</strong>。在下载、安装、编译、运行或基于本软件进行二次开发前，请仔细阅读以下条款；继续使用即视为您理解并同意接受全部内容。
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
            作者：<strong class="text-c-text">{{ AUTHOR_NAME }} ({{ AUTHOR_HANDLE }})</strong>
            · 主页：
            <button
              type="button"
              class="text-brand-400 underline underline-offset-2"
              @click="openLink(AUTHOR_HOMEPAGE)"
            >
              7778880.xyz
            </button>
            · 联系邮箱：
            <button
              type="button"
              class="font-mono text-c-text underline underline-offset-2"
              @click="onCopy(AUTHOR_EMAIL, '联系邮箱已复制')"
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
            在 GitHub 查看 DISCLAIMER.md
          </el-button>
          <el-button size="small" type="primary" @click="disclaimerOpen = false">
            我已了解
          </el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

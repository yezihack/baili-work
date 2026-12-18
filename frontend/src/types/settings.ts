/**
 * 设置页数据类型。
 *
 * 与 Go 侧 internal/app 的 AppSettings / AISettings、internal/trendshift 的
 * UpdateResult 一一对应，由 wailsjs 生成的 models 桶之外的本地镜像，
 * 保持与项目现有 trendshift.ts 同构（前端不直接依赖生成桶，避免耦合）。
 */

import type { AINewsNotifySettings } from './workbench'

/**
 * 单个 AI 模型候选：一档完整的接入配置。
 * 每项可指向不同账号 / 供应商，才能真正绕过 OpenRouter 免费额度的账号级日限。
 */
export interface AICandidate {
  /** 显示名（可选，留空时显示模型 ID） */
  name: string
  /** 协议：openai / anthropic / gemini */
  protocol: string
  /** 接口基址（国内兼容厂商填各自网关） */
  baseURL: string
  /** 鉴权密钥（加密存本机 SQLite，勿提交到版本库） */
  apiKey: string
  /** 模型标识 */
  model: string
}

/** AI 接入配置（与 Go 侧 app.AISettings 对应） */
export interface AISettings {
  enabled: boolean
  /** 单次请求超时（秒），所有候选共用 */
  timeoutSec: number
  /** 是否在启动后及定时自动探测模型真实可用性 */
  autoCheckEnabled: boolean
  /** 自动检查间隔（分钟）：0 表示仅启动时检查一次 */
  autoCheckIntervalMin: number
  /** 按列表顺序优先；遇到 429 限速自动切换下一个并把当前项临时下线 */
  candidates: AICandidate[]
}

/** 自动检查可用性频率预设 */
export const AI_AUTO_CHECK_INTERVALS = [
  { label: '仅启动时检查', value: 0 },
  { label: '每 15 分钟', value: 15 },
  { label: '每 30 分钟', value: 30 },
  { label: '每 60 分钟（推荐）', value: 60 },
  { label: '每 3 小时', value: 180 },
  { label: '每 6 小时', value: 360 },
] as const

/** 单个候选的连通性测试结果（设置页逐条测试 / 一键测试全部共用） */
export interface AITestResult {
  /** 候选在列表中的原始下标，便于前端对回到对应行 */
  index: number
  /** 候选名（留空时为模型 ID） */
  name: string
  /** 模型标识 */
  model: string
  /** 连通是否正常 */
  ok: boolean
  /** 正常时为回复摘要；失败时为错误原因 */
  message: string
  /** 探测耗时（毫秒） */
  latencyMs?: number
}

/** 候选模型当前的可用 / 冷却与探测状态（后端进程内存，重启应用后清空） */
export interface AIModelStatus {
  index: number
  name: string
  model: string
  /** 是否可参与轮询；false 表示处于限速或测试失败冻结期 */
  available: boolean
  /** 本进程内是否已执行过真实连通性探测 */
  checked?: boolean
  /** 最近一次探测时间（RFC3339），空串表示尚未探测 */
  lastCheckedAt?: string
  /** 最近一次探测耗时（毫秒） */
  lastLatencyMs?: number
  /** 冷却截止时间（RFC3339），可用时为空串 */
  cooldownUntil: string
  /** 冷却原因，如「账号级日/分钟配额」 */
  reason: string
}

/** 后端广播的 AI 可用性检查状态事件（ai:status:updated） */
export interface AIHealthEvent {
  checking: boolean
  checkedAt: string
  statuses: AIModelStatus[]
}

/**
 * 状态栏 / 任务栏资源显示偏好（与 app.ResourceBarSettings 对应）。
 * taskbarMetric：'' 不显示 | 'cpu' | 'memory' | 'vram' | 'traffic'。
 */
export interface ResourceBarSettings {
  showCpu: boolean
  showMemory: boolean
  showVram: boolean
  /** 状态栏是否显示实时下载/上传流量 */
  showTraffic: boolean
  /** 状态栏是否显示「最小化到托盘」按钮 */
  showMinimize: boolean
  /** 点击状态栏退出按钮前是否弹窗确认（false 表示记忆模式，下次直接退出） */
  confirmOnQuit: boolean
  taskbarMetric: string
  /** 任务栏流量进度条参考带宽（Mbps），0 表示自动按活跃物理网卡协商速率 */
  trafficBandwidthMbps?: number
}

/** 状态栏一次拉取的内容：实时数值 + 当前设置 + 原生能力可用性 */
export interface ResourceOverview {
  resources: import('./dashboard').DashboardResources
  settings: ResourceBarSettings
  taskbarAvailable: boolean
  trayAvailable: boolean
}

/** 任务栏进度条可选项 */
export const TASKBAR_METRICS = [
  { label: '不显示', value: '' },
  { label: 'CPU 占用', value: 'cpu' },
  { label: '物理内存', value: 'memory' },
  { label: '专用显存', value: 'vram' },
  { label: '实时流量', value: 'traffic' },
] as const

/** 任务栏流量进度条的满格参考带宽预设（0 表示自动按活跃网卡协商速率） */
export const TRAFFIC_BANDWIDTH_PRESETS = [
  { label: '自动（按活跃网卡速率）', value: 0 },
  { label: '100 Mbps（百兆宽带）', value: 100 },
  { label: '300 Mbps（三百兆宽带）', value: 300 },
  { label: '500 Mbps（五百兆宽带）', value: 500 },
  { label: '1000 Mbps（千兆宽带）', value: 1000 },
  { label: '2500 Mbps（2.5G 宽带）', value: 2500 },
] as const

/** 可插拔模块开关（与 Go 侧 modules.Config 字段一一对应） */
export interface ModuleSettings {
  todo: boolean
  invest: boolean
  music: boolean
  notes: boolean
  trendshift: boolean
  ainews: boolean
  health: boolean
  tools: boolean
}

/** 设置页可插拔模块展示项；system 不在列表内——设置页自身不允许隐藏 */
export const MODULE_ITEMS: ReadonlyArray<{
  key: keyof ModuleSettings
  label: string
  description: string
}> = [
  { key: 'todo', label: 'TODO', description: '任务、打卡、日历、统计与修行' },
  { key: 'invest', label: '投资管理', description: '持仓管理与股票市场' },
  { key: 'music', label: '音乐', description: '发现、播放、搜索、歌单与红心' },
  { key: 'notes', label: '笔记', description: '全部笔记与回收站' },
  { key: 'trendshift', label: 'GitHub 榜单', description: '榜单浏览、收藏与中文解读' },
  { key: 'ainews', label: 'AI 新闻', description: '最新资讯、热点事件、周期简报与额度重置' },
  { key: 'health', label: '健康管理', description: '久坐、喝水、护眼排程与多屏强制锁屏休息' },
  { key: 'tools', label: '系统工具', description: '端口、GPU、进程与流量监听' },
]

export function defaultModules(): ModuleSettings {
  return {
    todo: true,
    invest: true,
    music: true,
    notes: true,
    trendshift: true,
    ainews: true,
    health: true,
    tools: true,
  }
}

export function defaultAINewsNotify(): AINewsNotifySettings {
  return {
    enabled: false,
    intervalMinutes: 10,
    providers: ['codex', 'antigravity', 'claude'],
  }
}

/** 应用自动检查新版本开关（与 app.AutoUpdateSettings 对应） */
export interface AutoUpdateSettings {
  enabled: boolean
}

/** 设置页整体配置 */
export interface AppSettings {
  ai: AISettings
  /** 应用启动后延迟采集榜单的分钟数，<=0 关闭；同一自然日仅成功更新一次（含手动更新） */
  autoRefreshMinutes: number
  /** 抓取成功后是否一次补全本次榜单里所有缺中文解读的仓库；失败静默跳过只写日志 */
  autoInterpretOnFetch: boolean
  /** 系统登录时是否自动启动百里觅码工作台（默认开启） */
  autoStart: boolean
  /** 当前运行平台是否支持配置开机启动（只读能力标记） */
  autoStartSupported?: boolean
  /** 是否自动检查 GitHub 新版本（默认开启） */
  autoUpdate: AutoUpdateSettings
  /** 状态栏 / 任务栏资源显示偏好 */
  resourceBar: ResourceBarSettings
  /** 可插拔模块开关；关闭后导航即时隐藏，后端服务在重启时不再加载 */
  modules: ModuleSettings
  /** AI 新闻额度重置桌面通知配置 */
  aiNewsNotify: AINewsNotifySettings
}

/** 一次「更新数据」的结果（与 trendshift.UpdateResult 对应） */
export interface UpdateResult {
  success: boolean
  /** 采集过程摘要 */
  output: string
  /** 失败信息 */
  error: string
  /** 更新后元信息 */
  meta: import('./trendshift').TrendMeta
}

/** 批量补全中文解读的结果（与 app.FillInterpretResult 对应） */
export interface FillInterpretResult {
  /** 本次处理的仓库数 */
  total: number
  /** 成功写入解读的仓库数 */
  succeeded: number
  /** 失败的仓库数 */
  failed: number
  /** 因缺少原文而跳过的仓库数 */
  skipped: number
  /** 各仓库的失败原因 */
  errors: Record<string, string>
}

/** AI 协议可选项 */
export const AI_PROTOCOLS: { label: string; value: string; hint: string }[] = [
  {
    label: 'OpenAI 兼容',
    value: 'openai',
    hint: '覆盖 OpenAI 及 DeepSeek、通义千问、智谱、Kimi 等国内兼容厂商',
  },
  { label: 'Anthropic', value: 'anthropic', hint: 'Claude 系列模型（/v1/messages）' },
  { label: 'Gemini', value: 'gemini', hint: 'Google Gemini（generateContent）' },
]

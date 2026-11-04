/**
 * 设置页数据类型。
 *
 * 与 Go 侧 internal/app 的 AppSettings / AISettings、internal/trendshift 的
 * UpdateResult 一一对应，由 wailsjs 生成的 models 桶之外的本地镜像，
 * 保持与项目现有 trendshift.ts 同构（前端不直接依赖生成桶，避免耦合）。
 */

/** AI 接入配置（与 config.AI 对应） */
export interface AISettings {
  enabled: boolean
  /** 协议：openai / anthropic / gemini */
  protocol: string
  /** 接口基址（国内兼容厂商填各自网关） */
  baseURL: string
  /** 鉴权密钥（明文存本地，勿提交到版本库） */
  apiKey: string
  /** 模型标识 */
  model: string
  maxTokens: number
  timeoutSec: number
}

/** 设置页整体配置 */
export interface AppSettings {
  ai: AISettings
  /** 榜单自动采集间隔（分钟），<=0 关闭 */
  autoRefreshMinutes: number
  /** 快照文件路径 */
  snapshotPath: string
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

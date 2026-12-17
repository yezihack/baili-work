/**
 * AI 模型候选卡片展示与真实可用性三态汇总（纯函数，便于单测）。
 *
 * 解决两个痛点：
 *   1. 多候选列表形态高度雷同：按协议/域名/密钥尾号提取高辨识度摘要，便于快速扫视区分；
 *   2. 诚实展示三态健康度：区分「已验证可用」「待检测」「冷却/失败」，不再把未探测的模型误报为满格绿色可用。
 */

/** 判断单个候选是否至少填写了模型、地址或密钥之一 */
export function isCandidateConfigured(c) {
  if (!c || typeof c !== 'object') return false
  return Boolean(
    String(c.model ?? '').trim() ||
      String(c.baseURL ?? '').trim() ||
      String(c.apiKey ?? '').trim(),
  )
}

/**
 * 提取候选卡片主标题：优先用户自定义名称，其次取模型 ID 斜杠后最易识别的段。
 */
export function shortModelTitle(c, index) {
  const name = String(c?.name ?? '').trim()
  if (name) return name
  const model = String(c?.model ?? '').trim()
  if (model) {
    const parts = model.split('/').filter(Boolean)
    return parts.length > 1 ? parts[parts.length - 1] : model
  }
  return `未命名模型 #${index + 1}`
}

/**
 * 提取服务商 / 网关标识及色系令牌，让不同平台（OpenRouter / Gemini / Anthropic / 本地等）一眼可辨。
 */
export function extractProviderBadge(baseURL, protocol) {
  const raw = String(baseURL ?? '').trim()
  const proto = String(protocol ?? 'openai').trim().toLowerCase()
  let host = ''
  if (raw) {
    try {
      const parsed = new URL(/^https?:\/\//i.test(raw) ? raw : `https://${raw}`)
      host = parsed.hostname.toLowerCase()
    } catch {
      host = raw.toLowerCase()
    }
  }

  if (host.includes('openrouter.ai')) return { label: 'OpenRouter', tone: 'indigo' }
  if (host === '127.0.0.1' || host === 'localhost' || host === '::1' || host.endsWith('.local')) {
    return { label: '本地模型', tone: 'violet' }
  }
  if (host.includes('deepseek.com')) return { label: 'DeepSeek', tone: 'sky' }
  if (host.includes('anthropic.com') || (!host && proto === 'anthropic')) {
    return { label: 'Anthropic', tone: 'amber' }
  }
  if (host.includes('googleapis.com') || (!host && proto === 'gemini')) {
    return { label: 'Gemini', tone: 'sky' }
  }
  if (host.includes('openai.com') || (!host && proto === 'openai')) {
    return { label: 'OpenAI', tone: 'emerald' }
  }
  if (host.includes('dashscope')) return { label: '通义千问', tone: 'blue' }
  if (host.includes('bigmodel.cn')) return { label: '智谱 AI', tone: 'blue' }
  if (host.includes('moonshot.cn')) return { label: 'Kimi', tone: 'slate' }
  if (host.includes('siliconflow')) return { label: '硅基流动', tone: 'indigo' }
  if (host) return { label: host.replace(/^api\./, ''), tone: 'slate' }
  return { label: proto.toUpperCase() || 'AI', tone: 'slate' }
}

/**
 * 生成不泄露明文的 API Key 尾号指纹，便于一眼辨别多档 OpenRouter 候选是否共用同一账号 Key。
 */
export function maskKeyFingerprint(apiKey) {
  const key = String(apiKey ?? '').trim()
  if (!key) return '未填密钥'
  if (key.length <= 6) return '已填密钥'
  return `Key ···${key.slice(-4)}`
}

/**
 * 格式化耗时（毫秒 → 紧凑易读文本）。
 */
export function formatLatencyMs(ms) {
  const n = Number(ms)
  if (!Number.isFinite(n) || n <= 0) return ''
  if (n < 1000) return `${Math.round(n)}ms`
  return `${(n / 1000).toFixed(1)}s`
}

/**
 * 格式化冷却截止或探测时间戳为本地 HH:mm（跨日补 MM-DD）。
 */
export function formatShortTime(iso) {
  const raw = String(iso ?? '').trim()
  if (!raw) return ''
  const d = new Date(raw)
  if (Number.isNaN(d.getTime())) return raw
  const now = new Date()
  const sameDay =
    d.getFullYear() === now.getFullYear() &&
    d.getMonth() === now.getMonth() &&
    d.getDate() === now.getDate()
  const hh = String(d.getHours()).padStart(2, '0')
  const mm = String(d.getMinutes()).padStart(2, '0')
  if (sameDay) return `${hh}:${mm}`
  const mo = String(d.getMonth() + 1).padStart(2, '0')
  const da = String(d.getDate()).padStart(2, '0')
  return `${mo}-${da} ${hh}:${mm}`
}

/**
 * 计算单个候选的诚实健康态：
 *   - unconfigured: 空白占位行
 *   - cooling: 后端处于限速或测试失败冻结期
 *   - failed: 刚执行前端单条测试失败
 *   - verified: 已通过连通性探测且当前未冷却
 *   - unchecked: 已配置但本进程尚未执行真实连通性探测
 */
export function resolveCandidateHealth(candidate, status, testResult) {
  if (!isCandidateConfigured(candidate)) {
    return { state: 'unconfigured', label: '未配置', detail: '', latencyText: '' }
  }
  if (status && !status.available) {
    const until = formatShortTime(status.cooldownUntil)
    return {
      state: 'cooling',
      label: until ? `冷却至 ${until}` : '冷却中',
      detail: String(status.reason || testResult?.message || '').trim(),
      latencyText: formatLatencyMs(status.lastLatencyMs ?? testResult?.latencyMs),
    }
  }
  if (testResult && !testResult.ok) {
    return {
      state: 'failed',
      label: '连接失败',
      detail: String(testResult.message || '').trim(),
      latencyText: formatLatencyMs(testResult.latencyMs),
    }
  }
  if (testResult?.ok || (status && status.available && status.checked)) {
    return {
      state: 'verified',
      label: '已验证',
      detail: '',
      latencyText: formatLatencyMs(testResult?.latencyMs ?? status?.lastLatencyMs),
    }
  }
  return {
    state: 'unchecked',
    label: '待检测',
    detail: '',
    latencyText: '',
  }
}

/**
 * 汇总全部已配置候选的三态健康度（驱动顶部环形图与概览数字）。
 */
export function summarizeAIHealth(candidates, statuses, testResults = {}) {
  const list = Array.isArray(candidates) ? candidates : []
  const statusMap = new Map()
  for (const st of Array.isArray(statuses) ? statuses : []) {
    if (st && typeof st.index === 'number') statusMap.set(st.index, st)
  }

  let total = 0
  let verified = 0
  let unchecked = 0
  let unavailable = 0
  let latestMs = 0
  let latestCheckedAt = ''

  list.forEach((c, idx) => {
    if (!isCandidateConfigured(c)) return
    total++
    const st = statusMap.get(idx)
    const tr = testResults?.[idx]
    const health = resolveCandidateHealth(c, st, tr)
    if (health.state === 'verified') verified++
    else if (health.state === 'cooling' || health.state === 'failed') unavailable++
    else unchecked++

    if (st?.lastCheckedAt) {
      const ts = Date.parse(st.lastCheckedAt)
      if (!Number.isNaN(ts) && ts > latestMs) {
        latestMs = ts
        latestCheckedAt = st.lastCheckedAt
      }
    }
  })

  return {
    total,
    verified,
    unchecked,
    unavailable,
    latestCheckedAt,
  }
}

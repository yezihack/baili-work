/**
 * 基础设置页分组与未保存变更检测（纯函数，便于单测）。
 *
 * 将设置页拆分为 4 个业务分组 + 1 个「全部」视图，并基于已保存基线快照
 * 按分组精确比对当前表单是否存在未保存更改，驱动顶部页签红点/黄点与底部固定保存条。
 */

export const SETTINGS_TABS = [
  { key: 'ai', label: 'AI 模型' },
  { key: 'workspace', label: '模块与界面' },
  { key: 'automation', label: '榜单与提醒' },
  { key: 'data', label: '备份与音乐' },
  { key: 'all', label: '全部' },
]

export const DEFAULT_SETTINGS_TAB = 'ai'

const VALID_TAB_KEYS = new Set(SETTINGS_TABS.map((t) => t.key))

/**
 * 校验并规范化设置分组键；非法值回退默认分组。
 */
export function normalizeSettingsTab(raw) {
  const key = String(raw || '').trim()
  return VALID_TAB_KEYS.has(key) ? key : DEFAULT_SETTINGS_TAB
}

function normalizeCandidate(c) {
  return {
    name: String(c?.name ?? ''),
    protocol: String(c?.protocol ?? 'openai'),
    baseURL: String(c?.baseURL ?? ''),
    apiKey: String(c?.apiKey ?? ''),
    model: String(c?.model ?? ''),
  }
}

function normalizeModules(mods) {
  const src = mods && typeof mods === 'object' ? mods : {}
  const keys = Object.keys(src).sort()
  const out = {}
  for (const k of keys) {
    out[k] = Boolean(src[k])
  }
  return out
}

function normalizeResourceBar(bar) {
  const src = bar && typeof bar === 'object' ? bar : {}
  return {
    showCpu: Boolean(src.showCpu),
    showMemory: Boolean(src.showMemory),
    showVram: Boolean(src.showVram),
    showTraffic: Boolean(src.showTraffic),
    showMinimize: Boolean(src.showMinimize),
    confirmOnQuit: src.confirmOnQuit === undefined ? true : Boolean(src.confirmOnQuit),
    taskbarMetric: String(src.taskbarMetric ?? ''),
    trafficBandwidthMbps: Number(src.trafficBandwidthMbps ?? 0),
  }
}

function normalizeAutoUpdate(update) {
  const src = update && typeof update === 'object' ? update : {}
  return { enabled: src.enabled === undefined ? true : Boolean(src.enabled) }
}

function normalizeAINewsNotify(notify) {
  const src = notify && typeof notify === 'object' ? notify : {}
  const providers = Array.isArray(src.providers)
    ? [...new Set(src.providers.map((p) => String(p)))].sort()
    : []
  return {
    enabled: Boolean(src.enabled),
    intervalMinutes: Number(src.intervalMinutes ?? 0),
    providers,
  }
}

/**
 * 生成按分组切分的规范化快照字符串，屏蔽数组勾选顺序等无关差异。
 */
export function snapshotSettingsSections(settings) {
  const ai = settings?.ai ?? {}
  const candidates = Array.isArray(ai.candidates) ? ai.candidates.map(normalizeCandidate) : []
  return {
    ai: JSON.stringify({
      enabled: Boolean(ai.enabled),
      timeoutSec: Number(ai.timeoutSec ?? 60),
      autoCheckEnabled: Boolean(ai.autoCheckEnabled),
      autoCheckIntervalMin: Number(ai.autoCheckIntervalMin ?? 60),
      candidates,
    }),
    workspace: JSON.stringify({
      autoStart: settings?.autoStart === undefined ? true : Boolean(settings.autoStart),
      autoUpdate: normalizeAutoUpdate(settings?.autoUpdate),
      modules: normalizeModules(settings?.modules),
      resourceBar: normalizeResourceBar(settings?.resourceBar),
    }),
    automation: JSON.stringify({
      autoRefreshMinutes: Number(settings?.autoRefreshMinutes ?? 0),
      autoInterpretOnFetch: Boolean(settings?.autoInterpretOnFetch),
      aiNewsNotify: normalizeAINewsNotify(settings?.aiNewsNotify),
    }),
  }
}

/**
 * 对比当前表单与已保存快照，返回整体与各分组的未保存变更标记。
 */
export function diffSettingsDirty(current, savedSnapshot) {
  if (!savedSnapshot) {
    return {
      dirty: false,
      tabs: { ai: false, workspace: false, automation: false },
      dirtyLabels: [],
    }
  }
  const now = snapshotSettingsSections(current)
  const tabs = {
    ai: now.ai !== savedSnapshot.ai,
    workspace: now.workspace !== savedSnapshot.workspace,
    automation: now.automation !== savedSnapshot.automation,
  }
  const dirtyLabels = SETTINGS_TABS
    .filter((t) => t.key === 'ai' || t.key === 'workspace' || t.key === 'automation')
    .filter((t) => tabs[t.key])
    .map((t) => t.label)
  return {
    dirty: dirtyLabels.length > 0,
    tabs,
    dirtyLabels,
  }
}

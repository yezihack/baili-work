/**
 * 后端调用统一入口。
 *
 * 所有与 Go 侧的交互都必须经过 Wails 自动生成的绑定（wailsjs/go/...），
 * 禁止使用 fetch / axios 直接请求本地服务。
 * 绑定由以下命令生成（wails dev / wails build 亦会自动执行）：
 *
 *   wails generate module
 */
import {
  GetAppInfo,
  GetBootstrap,
  GetUpdateStatus,
  CheckForUpdate,
  DownloadUpdate,
  InstallUpdate,
  OpenUpdateAsset,
  GetProcessMonitor,
  GetProcessSnapshot,
  GetTrendAtlas,
  GetTrendCalendar,
  GetTrendRepoDetail,
  GetTrendShiftMeta,
  GetZreadBrief,
  ListListeningPorts,
  ListTrendRepos,
  LogMessage,
  OpenAppPath,
  OpenExternalLink,
  RefreshTrendData,
  UpdateTrendData,
  AIInterpretRepo,
  FillPendingInterpretations,
  FillProcessNamesZh,
  GetProcessNameStatus,
  GetSettings,
  GetAIModelStatus,
  ClearAICooldowns,
  SaveSettings,
  ResetProcessMonitor,
  SetProcessMonitor,
  StopProcessMonitor,
  TerminateProcessApp,
  TestAICandidate,
  TestAllAICandidates,
  GetDashboard,
  GetDashboardPoem,
  GetGpuSnapshot,
  GetHardwareSpec,
  GetGpuMonitor,
  SetGpuMonitor,
  StopGpuMonitor,
  ResetGpuMonitor,
  GetTrafficSnapshot,
  ResetTrafficSession,
  GetResourceOverview,
  MinimizeToTray,
  SetConfirmOnQuit,
  Quit as QuitApp,
  KillGpuProcess,
  ListFavorites,
  AddFavorite,
  AddFavoriteByRef,
  RemoveFavorite,
  SetFavoriteNote,
  GetTheme as GetThemeRaw,
  SetTheme as SetThemeRaw,
  GetAutoTheme as GetAutoThemeRaw,
  GetLocale as GetLocaleRaw,
  GetSystemLocale as GetSystemLocaleRaw,
  SetLocale as SetLocaleRaw,
  MusicDiscover,
  MusicQRStart,
  MusicQRCheck,
  MusicLoginState,
  MusicClearCredential,
  MusicSearch,
  MusicPlay,
  MusicLikedList,
  MusicLikeState,
  MusicLikeSet,
  MusicAudioProxyBase,
  MusicPlaylists,
  MusicPlaylistDetail,
  MusicPlayAll,
  MusicLyrics as GoMusicLyrics,
  MusicDLNADevices,
  MusicDLNACast,
  MusicDLNAControl,
  MusicDLNASetVolume,
  MusicDLNASeek,
  MusicDLNAStatus as GoMusicDLNAStatus,
  MusicDLNADisconnect,
  NoteList,
  NoteGet,
  NoteCreate,
  NoteUpdate,
  NoteDelete,
  NoteRestore,
  NotePurge,
  NoteSaveAsset,
  NoteAssetURLPrefix,
} from '../../wailsjs/go/app/App'

import { ClipboardSetText, EventsOn } from '../../wailsjs/runtime/runtime'

import { PREVIEW_APP_INFO } from '@/api/preview'
import { previewNotesService } from '@/api/preview-notes'
import { t } from '@/i18n'

import type {
  MusicDiscoveryResult,
  MusicQRSession,
  MusicQRProgress,
  MusicCredentialState,
  MusicSearchResult,
  MusicPlayback,
  MusicPlaylistsResult,
  MusicPlaylistDetailResult,
  MusicPlayAllResult,
  MusicLyrics,
  MusicLikedListResult,
  MusicLikeStateResult,
  MusicLikeResult,
  MusicDLNADevice,
  MusicDLNADevicesResult,
  MusicDLNAResult,
  MusicDLNAStatus,
} from '@/types/music'

import type {
  AppInfo,
  AppPathKey,
  Bootstrap,
  MenuNode,
  RuntimeInfo,
  UIPreferences,
} from '@/types/baili-work'

import type {
  TrendAtlas,
  TrendCalendarDay,
  TrendListOptions,
  TrendListResult,
  TrendMeta,
  TrendRepoDetail,
  ZreadBrief,
} from '@/types/trendshift'

import type { PortSnapshot } from '@/types/ports'

import type { GpuMonitorData, GpuMonitorState, GpuSnapshot, KillResult } from '@/types/gpu'

import type { TrafficSnapshot } from '@/types/traffic'

import type { HardwareSpec } from '@/types/hardware'

import type {
  ProcessMonitorData,
  ProcessMonitorState,
  ProcessNameStatus,
  ProcessSnapshot,
  TerminateResult,
} from '@/types/processes'

import type { AIHealthEvent, AIModelStatus, AITestResult, AppSettings, FillInterpretResult, ResourceOverview, UpdateResult } from '@/types/settings'

import { emptyUpdateStatus, type UpdateInstallResult, type UpdateStatus } from '@/types/update'

import type { Dashboard, DashboardPoem } from '@/types/dashboard'

import type { AIInterpretResult } from '@/types/trendshift'

import type { AddFavoriteByRefResult, Favorite, FavoriteInput } from '@/types/favorites'

import type { Note, NoteListOptions, NoteSummary } from '@/types/notes'

/** Wails 运行时是否可用（浏览器里直接跑 npm run dev 时为 false） */
export function isWailsRuntime(): boolean {
  if (typeof window === 'undefined') return false
  const w = window as unknown as Record<string, unknown>
  return typeof w.go !== 'undefined' || typeof w.runtime !== 'undefined'
}

/** 读取启动引导数据 */
export async function fetchBootstrap(): Promise<Bootstrap> {
  const raw = await GetBootstrap()
  return raw as unknown as Bootstrap
}

/** 将前端日志转发到 Go 侧统一日志流 */
function logToBackend(level: 'debug' | 'info' | 'warn' | 'error', message: string): void {
  try {
    void LogMessage(level, message)
  } catch {
    // 浏览器预览环境下忽略
  }
}

/** 结构化日志，等价于 Go 侧的 zerolog 调用 */
export const logger = {
  debug: (msg: string, ...args: unknown[]) => emit('debug', msg, args),
  info: (msg: string, ...args: unknown[]) => emit('info', msg, args),
  warn: (msg: string, ...args: unknown[]) => emit('warn', msg, args),
  error: (msg: string, ...args: unknown[]) => emit('error', msg, args),
}

function emit(level: 'debug' | 'info' | 'warn' | 'error', msg: string, args: unknown[]): void {
  const text = args.length > 0 ? `${msg} ${JSON.stringify(args)}` : msg
  // eslint-disable-next-line no-console
  console[level === 'debug' ? 'log' : level](`[baili-work] ${text}`)
  logToBackend(level, text)
}

export type { Bootstrap, MenuNode, RuntimeInfo, UIPreferences }

// ---------------------------------------------------------------------------
// TrendShift 榜单
// ---------------------------------------------------------------------------

/** 读取 TrendShift 数据元信息（数据日期、时效性、榜单清单） */
export async function fetchTrendMeta(): Promise<TrendMeta> {
  const raw = await GetTrendShiftMeta()
  return raw as unknown as TrendMeta
}

/**
 * 按条件查询某个榜单的仓库列表。
 *
 * opt.date 传 YYYY-MM-DD 时查看该日历史快照；留空则看最新一天。
 * 所有数据（含历史）都来自工作台库。
 */
export async function fetchTrendList(opt: TrendListOptions): Promise<TrendListResult> {
  const raw = await ListTrendRepos(
    opt.source ?? '',
    opt.date ?? '',
    opt.keyword ?? '',
    opt.sortBy ?? 'rank',
    opt.order ?? 'asc',
    opt.onlyNew ?? false,
  )
  return raw as unknown as TrendListResult
}

/**
 * 读取某榜每天的快照情况（升序），用于日历区分「有榜单 / 无数据」的日期。
 *
 * 日期与条数来自工作台库的 snapshots 表，返回完整历史。
 */
export async function fetchTrendCalendar(source: string): Promise<TrendCalendarDay[]> {
  const raw = await GetTrendCalendar(source)
  return (raw ?? []) as unknown as TrendCalendarDay[]
}

/** 读取工作台库中全部仓库的主题星图数据 */
export async function fetchTrendAtlas(): Promise<TrendAtlas> {
  const raw = await GetTrendAtlas()
  return raw as unknown as TrendAtlas
}

/** 读取某仓库的跨榜单详情 */
export async function fetchTrendRepoDetail(repo: string): Promise<TrendRepoDetail> {
  const raw = await GetTrendRepoDetail(repo)
  return raw as unknown as TrendRepoDetail
}

/** 按需抓取 zread.ai 概览页的重点信息（失败时返回空内容，不外抛给界面） */
export async function fetchZreadBrief(repo: string): Promise<ZreadBrief> {
  const raw = await GetZreadBrief(repo)
  return raw as unknown as ZreadBrief
}

/** 重新加载本地快照文件（对应采集脚本重新生成 JSON 之后） */
export async function refreshTrendData(): Promise<TrendMeta> {
  const raw = await RefreshTrendData()
  return raw as unknown as TrendMeta
}

/**
 * 更新 GitHub 榜单数据：后端 Go 采集器抓取 trendshift.io 并写入本地数据库。
 *
 * 这是「点击更新 / 自动更新」的核心调用；返回采集摘要与最新元信息，
 * 失败时通过 result.error / result.success 表达，不抛异常（便于前端展示日志）。
 */
export async function updateTrendData(): Promise<UpdateResult> {
  const raw = await UpdateTrendData()
  return raw as unknown as UpdateResult
}

/**
 * 批量为待补写的仓库生成中文解读（AI 能力需在设置中启用并配置）。
 *
 * limit 为本次最多处理的仓库数；单个仓库失败不影响其余仓库。
 */
export async function fillPendingInterpretations(limit: number): Promise<FillInterpretResult> {
  const raw = await FillPendingInterpretations(limit)
  return raw as unknown as FillInterpretResult
}

/** 用系统默认浏览器打开链接（浏览器预览模式降级为新标签页打开） */
export async function openExternal(url: string): Promise<void> {
  if (!isWailsRuntime()) {
    window.open(url, '_blank', 'noopener,noreferrer')
    return
  }
  await OpenExternalLink(url)
}

// ---------------------------------------------------------------------------
// AI 大模型接入
// ---------------------------------------------------------------------------

/** 对榜单中的仓库生成中文解读（AI 能力需在设置中启用并配置） */
export async function aiInterpretRepo(
  repo: string,
  language: string,
  description: string,
  stars: number,
): Promise<AIInterpretResult> {
  const raw = await AIInterpretRepo(repo, language, description, stars)
  return raw as unknown as AIInterpretResult
}

/**
 * 测试单个候选的连通性（按当前表单值，不依赖是否已保存）。
 *
 * 只测 index 指定的那一档，便于在「保存设置」之前单独验证某一档密钥与地址；
 * 返回的 AITestResult 里带 ok 与 message（失败原因）。
 */
export async function testAICandidate(index: number, s: AppSettings): Promise<AITestResult> {
  return (await TestAICandidate(index, s as never)) as unknown as AITestResult
}

/**
 * 并行测试所有已配置候选的连通性，逐条返回结果（index 对应候选行，空行被跳过）。
 *
 * 用于设置页「一键测试所有模型连通性」：一次拿到全部模型的可用情况，无需逐个点。
 */
export async function testAllAICandidates(s: AppSettings): Promise<AITestResult[]> {
  return (await TestAllAICandidates(s as never)) as unknown as AITestResult[]
}

const PREVIEW_CONFIRM_ON_QUIT_KEY = 'wb-preview-confirm-on-quit'

/** 浏览器预览模式下读取「退出前弹窗确认」偏好（桌面端走 Go SQLite） */
export function readPreviewConfirmOnQuit(): boolean {
  try {
    return localStorage.getItem(PREVIEW_CONFIRM_ON_QUIT_KEY) !== '0'
  } catch {
    return true
  }
}

function writePreviewConfirmOnQuit(confirm: boolean): void {
  try {
    localStorage.setItem(PREVIEW_CONFIRM_ON_QUIT_KEY, confirm ? '1' : '0')
  } catch {
    /* 隐私模式忽略 */
  }
}

function previewUpdateStatus(): UpdateStatus {
  const status = emptyUpdateStatus(PREVIEW_APP_INFO.version)
  status.state = 'error'
  status.message = t('update.previewUnsupported')
  return status
}

/** 读取当前设置（AI 配置 + 榜单自动更新 + 路径信息） */
export async function getSettings(): Promise<AppSettings> {
  if (!isWailsRuntime()) {
    return {
      ai: { enabled: false, timeoutSec: 60, autoCheckEnabled: true, autoCheckIntervalMin: 60, candidates: [] },
      autoRefreshMinutes: 0,
      autoInterpretOnFetch: false,
      autoStart: true,
      autoStartSupported: true,
      autoUpdate: { enabled: true },
      resourceBar: {
        showCpu: true,
        showMemory: true,
        showVram: true,
        showTraffic: true,
        showMinimize: true,
        confirmOnQuit: readPreviewConfirmOnQuit(),
        taskbarMetric: '',
        trafficBandwidthMbps: 0,
      },
      modules: { todo: true, invest: true, music: true, notes: true, trendshift: true, ainews: true, health: true, tools: true },
      aiNewsNotify: { enabled: false, intervalMinutes: 10, providers: ['codex', 'antigravity', 'claude'] },
    }
  }
  const raw = await GetSettings()
  return raw as unknown as AppSettings
}

/** 持久化设置（AI 配置 + 启动后延迟更新） */
export async function saveSettings(s: AppSettings): Promise<void> {
  if (!isWailsRuntime()) {
    writePreviewConfirmOnQuit(s.resourceBar.confirmOnQuit)
    return
  }
  await SaveSettings(s as never)
}

/** 读取各候选模型的限速冷却状态（设置页「可用 / 冷却至…」标注） */
export async function getAIModelStatus(): Promise<AIModelStatus[]> {
  if (!isWailsRuntime()) return []
  const raw = await GetAIModelStatus()
  return (raw ?? []) as unknown as AIModelStatus[]
}

/** 手动解除全部模型的限速冷却，立刻重新参与轮询 */
export async function clearAICooldowns(): Promise<void> {
  await ClearAICooldowns()
}

/** 订阅后端 AI 模型可用性自动检查状态推送（ai:status:updated） */
export function subscribeAIHealthStatus(handler: (ev: AIHealthEvent) => void): () => void {
  if (!isWailsRuntime()) return () => {}
  return EventsOn('ai:status:updated', (payload: unknown) => {
    if (payload && typeof payload === 'object') {
      handler(payload as AIHealthEvent)
    }
  })
}

/** 读取最近一次应用更新检查/下载/安装状态 */
export async function fetchUpdateStatus(): Promise<UpdateStatus> {
  if (!isWailsRuntime()) return previewUpdateStatus()
  const raw = await GetUpdateStatus()
  return raw as unknown as UpdateStatus
}

/** 手动检查 GitHub 最新稳定版 */
export async function checkForUpdate(): Promise<UpdateStatus> {
  if (!isWailsRuntime()) return previewUpdateStatus()
  const raw = await CheckForUpdate()
  return raw as unknown as UpdateStatus
}

/** 下载与当前平台匹配的更新包，并通过 SHA256SUMS.txt 校验 */
export async function downloadUpdate(): Promise<UpdateStatus> {
  if (!isWailsRuntime()) return previewUpdateStatus()
  const raw = await DownloadUpdate()
  return raw as unknown as UpdateStatus
}

/** 安装已校验的更新包；成功后由后端拉起新版本并退出当前进程 */
export async function installUpdate(): Promise<UpdateInstallResult> {
  if (!isWailsRuntime()) {
    return { started: false, restarting: false, manualInstall: false, path: '', message: t('update.previewUnsupported') }
  }
  const raw = await InstallUpdate()
  return raw as unknown as UpdateInstallResult
}

/** 在文件管理器中定位已下载的更新包或手动安装目录 */
export async function openUpdateAsset(): Promise<void> {
  if (!isWailsRuntime()) return
  await OpenUpdateAsset()
}

/** 订阅应用更新状态推送（app:update:status） */
export function subscribeAppUpdateStatus(handler: (ev: UpdateStatus) => void): () => void {
  if (!isWailsRuntime()) return () => {}
  return EventsOn('app:update:status', (payload: unknown) => {
    if (payload && typeof payload === 'object') {
      handler(payload as UpdateStatus)
    }
  })
}

/** 读取发现音乐：热门推荐、个性化推荐、每日推荐与榜单。 */
export async function musicDiscover(): Promise<MusicDiscoveryResult> {
  return (await MusicDiscover()) as unknown as MusicDiscoveryResult
}

/** 发起音乐模块扫码登录，返回二维码与倒计时。 */
export async function musicQRStart(): Promise<MusicQRSession> {
  return (await MusicQRStart()) as unknown as MusicQRSession
}

/** 查询扫码状态（801 等待扫码 / 802 待确认 / 803 成功 / 800 过期）。 */
export async function musicQRCheck(key: string): Promise<MusicQRProgress> {
  return (await MusicQRCheck(key)) as unknown as MusicQRProgress
}

/** 查询音乐凭证登录状态，凭证失效时给出可理解原因。 */
export async function musicLoginState(): Promise<MusicCredentialState> {
  if (!isWailsRuntime()) {
    return {
      logged_in: false,
      reason: 'logged_out',
      message: t('common.previewUnsupported'),
      nickname: '',
      user_id: '',
    }
  }
  return (await MusicLoginState()) as unknown as MusicCredentialState
}

/** 清除本机音乐凭证（重新登录入口），不影响 AI 密钥。 */
export async function musicClearCredential(): Promise<void> {
  await MusicClearCredential()
}

/** 按关键词搜索曲目、歌单与歌手，失败原因由 reason/message 给出可理解文案。 */
export async function musicSearch(keyword: string): Promise<MusicSearchResult> {
  return (await MusicSearch(keyword)) as unknown as MusicSearchResult
}

/** 解析曲目播放地址，真实音频流由本地转发端点提供。 */
export async function musicPlay(trackID: string): Promise<MusicPlayback> {
  return (await MusicPlay(trackID)) as unknown as MusicPlayback
}

/** 读取「我喜欢的音乐」本地红心曲目列表，按红心时间倒序，不依赖网络。 */
export async function musicLikedList(): Promise<MusicLikedListResult> {
  return (await MusicLikedList()) as unknown as MusicLikedListResult
}

/** 读取本地已红心的曲目标识集合，供页面一次性初始化红心按钮状态。 */
export async function musicLikeState(): Promise<MusicLikeStateResult> {
  return (await MusicLikeState()) as unknown as MusicLikeStateResult
}

/**
 * 红心或取消红心一首曲目：先存本地，再尽力同步云端。
 * 云端失败时本地仍成功，failed 原因见 cloud_message。
 */
export async function musicLikeSet(track: {
  id: string
  title?: string
  artist?: string
  album?: string
  cover_url?: string
  duration_ms?: number
}, like: boolean): Promise<MusicLikeResult> {
  return (await MusicLikeSet(
    track.id,
    track.title || '',
    track.artist || '',
    track.album || '',
    track.cover_url || '',
    track.duration_ms || 0,
    like,
  )) as unknown as MusicLikeResult
}

/** 本地音频转发基址（形如 http://127.0.0.1:PORT），未启动时为空串。 */
export async function musicAudioProxyBase(): Promise<string> {
  return (await MusicAudioProxyBase()) as string
}

/** 读取账号下「我创建的 / 我收藏的」歌单列表。 */
export async function musicPlaylists(kind: string): Promise<MusicPlaylistsResult> {
  return (await MusicPlaylists(kind)) as unknown as MusicPlaylistsResult
}

/** 读取歌单详情与有序曲目列表。 */
export async function musicPlaylistDetail(playlistID: string): Promise<MusicPlaylistDetailResult> {
  return (await MusicPlaylistDetail(playlistID)) as unknown as MusicPlaylistDetailResult
}

/** 播放整张歌单：曲目按云端顺序下发，由前端填入本地播放队列。 */
export async function musicPlayAll(playlistID: string): Promise<MusicPlayAllResult> {
  return (await MusicPlayAll(playlistID)) as unknown as MusicPlayAllResult
}

/** 读取当前曲目的逐字歌词；无歌词或加载失败由 reason/message 给出空状态文案。 */
export async function musicLyrics(trackID: string): Promise<MusicLyrics> {
  return (await GoMusicLyrics(trackID)) as unknown as MusicLyrics
}

// ---------------------------------------------------------------------------
// DLNA 投屏
// ---------------------------------------------------------------------------

/** 搜索局域网内的 DLNA 渲染设备（小爱音箱等）。 */
export async function musicDLNADevices(): Promise<MusicDLNADevicesResult> {
  const raw = await MusicDLNADevices()
  return {
    ...(raw as unknown as MusicDLNADevicesResult),
    devices: (raw?.devices ?? []) as unknown as MusicDLNADevice[],
  }
}

/** 把曲目投到指定设备并开始播放。 */
export async function musicDLNACast(deviceID: string, trackID: string): Promise<MusicDLNAResult> {
  return (await MusicDLNACast(deviceID, trackID)) as unknown as MusicDLNAResult
}

/** 遥控音箱：播放 / 暂停 / 停止。 */
export async function musicDLNAControl(action: 'play' | 'pause' | 'stop'): Promise<MusicDLNAResult> {
  return (await MusicDLNAControl(action)) as unknown as MusicDLNAResult
}

/** 设置音箱音量（0-100）。 */
export async function musicDLNASetVolume(volume: number): Promise<MusicDLNAResult> {
  return (await MusicDLNASetVolume(volume)) as unknown as MusicDLNAResult
}

/** 跳转播放进度（秒）。 */
export async function musicDLNASeek(seconds: number): Promise<MusicDLNAResult> {
  return (await MusicDLNASeek(seconds)) as unknown as MusicDLNAResult
}

/** 读取当前投屏会话状态。 */
export async function musicDLNAStatus(): Promise<MusicDLNAStatus> {
  return (await GoMusicDLNAStatus()) as unknown as MusicDLNAStatus
}

/** 结束投屏。 */
export async function musicDLNADisconnect(): Promise<MusicDLNAResult> {
  return (await MusicDLNADisconnect()) as unknown as MusicDLNAResult
}

/**
 * 订阅「榜单已更新」后台事件（自动采集完成时触发）。
 *
 * 返回取消订阅函数。事件载荷平铺最新元信息字段，并在配置开启时附带
 * autoInterpret（本次自动补全中文解读的条数摘要）。
 */
export function onTrendUpdated(cb: (meta: TrendMeta) => void): () => void {
  return EventsOn('trend:updated', (meta: TrendMeta) => cb(meta))
}

/**
 * 订阅「更新数据」实时日志（后端采集脚本每输出一行触发一次）。
 *
 * 供「更新数据」期间展示进度；返回取消订阅函数。
 */
export function onTrendUpdateLog(cb: (line: string) => void): () => void {
  return EventsOn('trend:update:log', (line: string) => cb(line))
}

// ---------------------------------------------------------------------------
// 监听端口
// ---------------------------------------------------------------------------

/**
 * 采集本机当前所有监听端口。
 *
 * 每次调用都在 Go 侧实时采集，不缓存，因此刷新就是重新取一次。
 */
export async function fetchListeningPorts(): Promise<PortSnapshot> {
  const raw = await ListListeningPorts()
  return raw as unknown as PortSnapshot
}

// ---------------------------------------------------------------------------
// GPU 监控
// ---------------------------------------------------------------------------

/**
 * 采集一次 GPU 指标与进程占用。
 *
 * 采样在 Go 侧完成（WDDM 性能计数器 + nvidia-smi），服务端带 800ms 节流，
 * 所以这里按 1 秒轮询不会放大开销。返回的 history 是最近若干采样点，
 * 前端按每个点的 time 映射到 windowSec 秒窗口上绘制。
 */
export async function fetchGpuSnapshot(): Promise<GpuSnapshot> {
  const raw = await GetGpuSnapshot()
  return raw as unknown as GpuSnapshot
}

/**
 * 结束占用 GPU 的指定进程（按 PID）。
 *
 * 后端已对系统关键进程与工作台自身做防护，返回结构化结果（成功/失败/被拒绝），
 * 不抛异常，便于前端直接按 KillResult.message 展示。
 */
export async function killGpuProcess(pid: number): Promise<KillResult> {
  const raw = await KillGpuProcess(pid)
  return raw as unknown as KillResult
}

/**
 * 启动或重新配置某个进程的 GPU 监控。
 *
 * 采样在 Go 侧后台 goroutine 里跑，切走选项卡 / 隐藏窗口时曲线不断档；
 * 同一 PID 重复调用（改间隔或区间）保留已采到的历史，换 PID 则归档旧会话。
 */
export async function setGpuMonitor(
  pid: number,
  intervalMs: number,
  windowSec: number,
): Promise<GpuMonitorState> {
  const raw = await SetGpuMonitor(pid, intervalMs, windowSec)
  return raw as unknown as GpuMonitorState
}

/** 增量拉取 GPU 监控数据：只返回 since（Unix 毫秒）之后的采样点 */
export async function fetchGpuMonitor(since: number): Promise<GpuMonitorData> {
  const raw = await GetGpuMonitor(since)
  return raw as unknown as GpuMonitorData
}

/** 暂停后台采样（关闭监控抽屉时调用）；历史按 PID 保留到应用退出 */
export async function stopGpuMonitor(): Promise<GpuMonitorState> {
  const raw = await StopGpuMonitor()
  return raw as unknown as GpuMonitorState
}

/** 清空指定进程的监控历史（「重新采样」）；后台采样不停，下一帧即新曲线起点 */
export async function resetGpuMonitor(pid: number): Promise<GpuMonitorState> {
  const raw = await ResetGpuMonitor(pid)
  return raw as unknown as GpuMonitorState
}

// ---------------------------------------------------------------------------
// 进程资源
// ---------------------------------------------------------------------------

/**
 * 读取本机静态硬件规格（CPU 型号与核心拓扑、内存条 DDR 代数/频率/容量、显卡、主板 BIOS）。
 *
 * Go 侧进程生命周期内只采一次并缓存，与 2 秒的进程快照轮询完全解耦；
 * 前端在「进程资源」页挂载时调用一次即可，不要放进轮询循环。
 */
export async function fetchHardwareSpec(): Promise<HardwareSpec> {
  const raw = await GetHardwareSpec()
  return raw as unknown as HardwareSpec
}

/**
 * 拉取按软件聚合的进程占用快照。
 *
 * Go 侧按 900ms 节流，并用两轮 GetProcessTimes 差值算 CPU；前端按 2 秒轮询，
 * 切走标签页即停。GPU 计数器不可用时显存列会降级为 0，由 host.gpuAvailable
 * 决定前端显示「—」。
 */
export async function fetchProcessSnapshot(): Promise<ProcessSnapshot> {
  const raw = await GetProcessSnapshot()
  return raw as unknown as ProcessSnapshot
}

/**
 * 读取进程中文标注的解析状态。
 *
 * 标注本身随快照一起返回（AppRow.nameZh / nameEn），这里只取「内置 / 缓存 / 待补」
 * 计数与状态文案，供页面顶部状态条展示，调用频率远低于快照轮询。
 */
export async function fetchProcessNameStatus(): Promise<ProcessNameStatus> {
  const raw = await GetProcessNameStatus()
  return raw as unknown as ProcessNameStatus
}

/**
 * 手动重试用 AI 补全未内置的名称。
 *
 * 用于设置页刚配好 AI、或上次补全失败后立刻重试；后端会清掉失败冷却。
 * 未配置 AI 时不发任何请求，直接返回原因。
 */
export async function fillProcessNamesZh(): Promise<ProcessNameStatus> {
  const raw = await FillProcessNamesZh()
  return raw as unknown as ProcessNameStatus
}

/**
 * 启动 / 重配进程监听（Go 侧后台采样，切走标签页也不会断档）。
 * 同一软件重复调用会保留已采到的历史；换软件重新开始。
 */
export async function setProcessMonitor(
  key: string,
  intervalMs: number,
  windowSec: number,
): Promise<ProcessMonitorState> {
  const raw = await SetProcessMonitor(key, intervalMs, windowSec)
  return raw as unknown as ProcessMonitorState
}

/** 增量拉取监听数据：since 为已收到的最后一个点的 Unix 毫秒时间戳 */
export async function fetchProcessMonitor(since: number): Promise<ProcessMonitorData> {
  const raw = await GetProcessMonitor(since)
  return raw as unknown as ProcessMonitorData
}

/** 暂停后台采样（关闭监听抽屉时调用）；历史按软件 key 保留到应用退出 */
export async function stopProcessMonitor(): Promise<ProcessMonitorState> {
  const raw = await StopProcessMonitor()
  return raw as unknown as ProcessMonitorState
}

/** 清空指定软件的监听历史（「重新采样」）；后台采样不停，下一帧即新曲线起点 */
export async function resetProcessMonitor(key: string): Promise<ProcessMonitorState> {
  const raw = await ResetProcessMonitor(key)
  return raw as unknown as ProcessMonitorState
}

// ---------------------------------------------------------------------------
// 流量监听
// ---------------------------------------------------------------------------

/**
 * 拉取本机实时流量快照（下载/上传速率、历史曲线、网卡明细与可选的活跃 TCP 连接）。
 * Go 侧带 800ms 节流，与状态栏 2 秒采样共用同一份基线与历史，切走标签页即停轮询。
 */
export async function fetchTrafficSnapshot(
  scope = 'physical',
  windowSec = 60,
  includeConnections = true,
): Promise<TrafficSnapshot> {
  const raw = await GetTrafficSnapshot(scope, windowSec, includeConnections)
  return raw as unknown as TrafficSnapshot
}

/** 重置本次流量监听会话的累计流量、峰值与历史曲线（保留当前基线，避免重置瞬间跳变） */
export async function resetTrafficSession(): Promise<void> {
  await ResetTrafficSession()
}

/**
 * 结束某个软件下的全部同名 PID 及其派生的子进程树。
 *
 * 只传软件 key，PID 由 Go 侧实时重新枚举，避免用 2 秒前的快照误杀被复用的 PID；
 * 系统关键进程与工作台自身由后端拒绝。返回结构化结果而非抛异常，便于前端
 * 展示「成功 / 跳过 / 失败」的数量并刷新列表。
 */
export async function terminateProcessApp(key: string): Promise<TerminateResult> {
  const raw = await TerminateProcessApp(key)
  return raw as unknown as TerminateResult
}

// ---------------------------------------------------------------------------
// 仪表盘
// ---------------------------------------------------------------------------

/**
 * 一次拉取系统运行、榜单、端口、GPU 的聚合统计。
 *
 * Go 侧 GetDashboard 不返回 error：任一模块采集失败只会在对应 Available /
 * Message 与顶层 Warnings 中降级，因此这里始终能拿到一份可渲染的数据。
 */
export async function fetchDashboard(): Promise<Dashboard> {
  const raw = await GetDashboard()
  return raw as unknown as Dashboard
}

/**
 * 取一首随机诗词：只应在进页与用户点「换一首」时调用。
 *
 * Go 侧失败不外抛异常，而是以 available=false + message 降级；
 * 这里的类型转换仅用于对齐本地镜像类型。
 */
export async function fetchDashboardPoem(): Promise<DashboardPoem> {
  return (await GetDashboardPoem()) as unknown as DashboardPoem
}

// ---------------------------------------------------------------------------
// 状态栏资源概览 / 窗口控制
// ---------------------------------------------------------------------------

/**
 * 状态栏每 2 秒拉一次。数值来自 Go 侧后台采样缓存，本调用不会触发进程枚举；
 * 设置一起返回，设置页保存后状态栏最多 2 秒自动生效。
 */
export async function fetchResourceOverview(): Promise<ResourceOverview> {
  const raw = await GetResourceOverview()
  return raw as unknown as ResourceOverview
}

/** 隐藏主窗口到系统托盘（托盘菜单「显示主窗口」可恢复） */
export async function minimizeToTray(): Promise<void> {
  await MinimizeToTray()
}

/** 更新并持久化「状态栏退出按钮是否二次确认」偏好 */
export async function setConfirmOnQuit(confirm: boolean): Promise<void> {
  if (!isWailsRuntime()) {
    writePreviewConfirmOnQuit(confirm)
    return
  }
  await SetConfirmOnQuit(confirm)
}

/** 完全退出应用（标记强制退出后关闭进程，触发正常 Shutdown 清理） */
export async function quitApp(): Promise<void> {
  await QuitApp()
}

// ---------------------------------------------------------------------------
// 仓库收藏
// ---------------------------------------------------------------------------

/** 拉取全部收藏（按收藏时间倒序） */
export async function listFavorites(): Promise<Favorite[]> {
  const raw = await ListFavorites()
  return (raw ?? []) as unknown as Favorite[]
}

/** 新增/更新一条收藏（幂等） */
export async function addFavorite(input: FavoriteInput): Promise<void> {
  await AddFavorite(input as never)
}

/**
 * 按仓库地址添加收藏：接受完整 GitHub URL 或 owner/name。
 * 后端负责解析、补全元数据与生成中文解读，返回每一步的结果供提示。
 */
export async function addFavoriteByRef(ref: string): Promise<AddFavoriteByRefResult> {
  return (await AddFavoriteByRef(ref)) as unknown as AddFavoriteByRefResult
}

/** 移除一条收藏（幂等） */
export async function removeFavorite(repo: string): Promise<void> {
  await RemoveFavorite(repo)
}

/** 更新某收藏的用户备注 */
export async function setFavoriteNote(repo: string, note: string): Promise<void> {
  await SetFavoriteNote(repo, note)
}

// ---------------------------------------------------------------------------
// 笔记
// ---------------------------------------------------------------------------

/** 拉取笔记列表；includeDeleted=true 时返回回收站内容。 */
export async function noteList(opt: NoteListOptions = {}): Promise<NoteSummary[]> {
  if (!isWailsRuntime()) return previewNotesService.list(opt)
  const raw = await NoteList(opt.query ?? '', opt.tag ?? '', opt.includeDeleted ?? false)
  return (raw ?? []) as unknown as NoteSummary[]
}

/** 读取一篇笔记完整正文。 */
export async function noteGet(id: number): Promise<Note> {
  if (!isWailsRuntime()) return previewNotesService.get(id)
  return (await NoteGet(id)) as unknown as Note
}

/** 新建笔记；标题留空时后端回退为「无标题笔记」。 */
export async function noteCreate(title = ''): Promise<Note> {
  if (!isWailsRuntime()) return previewNotesService.create(title)
  return (await NoteCreate(title)) as unknown as Note
}

/** 保存笔记标题、正文与标签。 */
export async function noteUpdate(id: number, title: string, body: string, tags: string[]): Promise<void> {
  if (!isWailsRuntime()) {
    previewNotesService.update(id, title, body, tags)
    return
  }
  await NoteUpdate(id, title, body, JSON.stringify(tags))
}

/** 软删除到回收站。 */
export async function noteDelete(id: number): Promise<void> {
  if (!isWailsRuntime()) {
    previewNotesService.remove(id)
    return
  }
  await NoteDelete(id)
}

/** 从回收站恢复。 */
export async function noteRestore(id: number): Promise<void> {
  if (!isWailsRuntime()) {
    previewNotesService.restore(id)
    return
  }
  await NoteRestore(id)
}

/** 彻底删除（图片资源保留）。 */
export async function notePurge(id: number): Promise<void> {
  if (!isWailsRuntime()) {
    previewNotesService.purge(id)
    return
  }
  await NotePurge(id)
}

/**
 * 保存粘贴/拖入的图片，返回正文可用的 assets/ 相对引用。
 * dataBase64 为不含 data URL 前缀的纯 base64。
 */
export async function noteSaveAsset(dataBase64: string, ext: string): Promise<string> {
  if (!isWailsRuntime()) return previewNotesService.saveAsset(dataBase64, ext)
  return (await NoteSaveAsset(dataBase64, ext)) as string
}

/** WebView 内访问笔记图片的路由前缀。 */
export async function noteAssetURLPrefix(): Promise<string> {
  if (!isWailsRuntime()) return '/__notes_assets/'
  return (await NoteAssetURLPrefix()) as string
}

// ---------------------------------------------------------------------------
// 主题（暗 / 白 / 自动）
// ---------------------------------------------------------------------------

/** 读取已持久化的主题模式：'dark' | 'light' | 'auto'（旧值 system 已由后端映射为 auto） */
export async function GetTheme(): Promise<string> {
  return (await GetThemeRaw()) as string
}

/** 切换并持久化主题模式，同时令原生窗口标题栏/边框跟随 */
export async function SetTheme(theme: string): Promise<void> {
  await SetThemeRaw(theme)
}

/** 「自动」主题按日出日落解析出的昼夜结果与当地日出/日落时间 */
export interface AutoThemeInfo {
  dark: boolean
  sunrise: string
  sunset: string
  latitude: number
  longitude: number
  source: string
}

/** 读取后端按经纬度与当前时刻算出的自动主题状态 */
export async function GetAutoTheme(): Promise<AutoThemeInfo> {
  return (await GetAutoThemeRaw()) as AutoThemeInfo
}

// ---------------------------------------------------------------------------
// 界面语言（跟随系统 / 中 / 英 / 日）
// ---------------------------------------------------------------------------

/** 读取已持久化的界面语言模式：'auto' | 'zh-CN' | 'en' | 'ja' */
export async function GetLocale(): Promise<string> {
  return (await GetLocaleRaw()) as string
}

/** 读取由操作系统探测到的系统显示语言（'zh-CN' | 'en' | 'ja' 或空串） */
export async function GetSystemLocale(): Promise<string> {
  return (await GetSystemLocaleRaw()) as string
}

/** 切换并持久化界面语言模式，同时更新原生窗口标题与系统托盘文案 */
export async function SetLocale(locale: string): Promise<void> {
  await SetLocaleRaw(locale)
}

// ---------------------------------------------------------------------------
// 关于 / 应用信息
// ---------------------------------------------------------------------------

/**
 * 读取「关于」页的应用信息：版本、构建时间、系统版本，以及二进制、
 * 工作台库、日志、配置文件的确切落点。
 *
 * 浏览器预览下没有 Go 后端，返回结构一致的演示数据，
 * 让关于页脱离 Wails 也能完整渲染（用于界面调试与截图）。
 */
export async function fetchAppInfo(): Promise<AppInfo> {
  if (!isWailsRuntime()) return PREVIEW_APP_INFO
  const raw = await GetAppInfo()
  return raw as unknown as AppInfo
}

/**
 * 在系统文件管理器中定位「关于」页展示的某个路径。
 *
 * 只传 key，路径由后端按白名单重新解析，前端不回传路径字符串——
 * 即使渲染层被注入，也打不开磁盘上的任意目录。
 */
export async function openAppPath(key: AppPathKey): Promise<void> {
  await OpenAppPath(key)
}

/**
 * 复制文本到系统剪贴板。
 *
 * Wails 运行时走 runtime.ClipboardSetText（不依赖浏览器剪贴板权限）；
 * 浏览器预览退回 navigator.clipboard。
 */
export async function copyText(text: string): Promise<void> {
  if (isWailsRuntime()) {
    await ClipboardSetText(text)
    return
  }
  await navigator.clipboard.writeText(text)
}


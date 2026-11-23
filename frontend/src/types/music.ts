/**
 * 音乐模块登录相关类型。
 *
 * 字段与 Go 绑定边界保持一致（snake_case）。这里只承载登录状态与二维码，
 * 音乐凭证原文（Cookie 等）永远不会出现在前端类型中。
 */

/** 扫码登录状态码，与曲库服务协议一致。 */
export const MUSIC_QR_STATUS = {
  EXPIRED: 800,
  WAITING_SCAN: 801,
  WAITING_CONFIRM: 802,
  SUCCESS: 803,
} as const

/** 扫码登录会话。 */
export interface MusicQRSession {
  key: string
  qr_url: string
  /** 可直接显示的 PNG data URL */
  qr_image: string
  expires_in: number
  status: number
  message: string
}

/** 扫码轮询结果。 */
export interface MusicQRProgress {
  key: string
  status: number
  message: string
  logged_in: boolean
}

/** 音乐凭证登录状态。reason: logged_out / logged_in / credential_invalid / unavailable。 */
export interface MusicCredentialState {
  logged_in: boolean
  reason: string
  message: string
  nickname: string
  user_id: string
}

/** 曲目：字段与 Go 绑定边界一致（snake_case）。 */
export interface MusicTrack {
  id: string
  title: string
  artist: string
  album: string
  cover_url: string
  /** 时长，毫秒 */
  duration_ms: number
}

/** 歌手：字段与 Go 绑定边界一致（snake_case）。 */
export interface MusicArtist {
  id: string
  name: string
  cover_url: string
}

/** 搜索结果，分曲目、歌单与歌手三类。 */
export interface MusicSearchResult {
  tracks: MusicTrack[]
  playlists: MusicPlaylist[]
  artists: MusicArtist[]
  reason: string
  message: string
}

/** 播放解析结果。reason: ok / logged_out / credential_invalid / unavailable / track_unavailable。 */
export interface MusicPlayback {
  track_id: string
  duration_ms: number
  reason: string
  message: string
}

/** 搜索与播放的原因码，与 Go 侧保持一致。 */
export const MUSIC_REASON = {
  OK: 'ok',
  EMPTY: 'empty',
  LOGGED_OUT: 'logged_out',
  CREDENTIAL_INVALID: 'credential_invalid',
  UNAVAILABLE: 'unavailable',
  TRACK_UNAVAILABLE: 'track_unavailable',
  PLAYLIST_UNAVAILABLE: 'playlist_unavailable',
} as const

/** 需要展示错误卡片与恢复动作的原因码（凭证失效 / 未登录 / 不可用 / 歌单不可用）。 */
export function isMusicErrorReason(reason: string): boolean {
  return (
    reason === MUSIC_REASON.UNAVAILABLE ||
    reason === MUSIC_REASON.CREDENTIAL_INVALID ||
    reason === MUSIC_REASON.LOGGED_OUT ||
    reason === MUSIC_REASON.PLAYLIST_UNAVAILABLE
  )
}

/** 凭证失效或接口不可用：组件用警示图标提示，区别于「尚未登录」。 */
export function isMusicProblemReason(reason: string): boolean {
  return reason === MUSIC_REASON.CREDENTIAL_INVALID || reason === MUSIC_REASON.UNAVAILABLE
}

/** 需要引导用户去扫码登录的原因码。 */
export function needsMusicLogin(reason: string): boolean {
  return reason === MUSIC_REASON.CREDENTIAL_INVALID || reason === MUSIC_REASON.LOGGED_OUT
}

// ---------------------------------------------------------------------------
// 歌单浏览与批量播放（ticket 03）
//
// 歌单是曲库服务侧的账号云端数据，播放队列是本会话的本地状态；两者类型分开，
// 不要混用。字段与 Go 绑定边界一致（snake_case）。
// ---------------------------------------------------------------------------

/** 歌单归属：我创建的 / 我收藏的。 */
export const MUSIC_PLAYLIST_KIND = {
  CREATED: 'created',
  COLLECTED: 'collected',
} as const

/** 歌单卡片。 */
export interface MusicPlaylist {
  id: string
  name: string
  cover_url: string
  track_count: number
  /** created / collected */
  ownership: string
}

/** 歌单列表结果。reason 还可能是 playlist_unavailable。 */
export interface MusicPlaylistsResult {
  playlists: MusicPlaylist[]
  reason: string
  message: string
}

/** 歌单详情结果：tracks 按云端顺序排列，供「播放全部」填入播放队列。 */
export interface MusicPlaylistDetailResult {
  playlist: MusicPlaylist
  tracks: MusicTrack[]
  reason: string
  message: string
}

/** 批量播放结果：tracks 交给前端填队列，first 是首曲播放解析（不含真实地址）。 */
export interface MusicPlayAllResult {
  playlist_id: string
  tracks: MusicTrack[]
  first: MusicPlayback
  reason: string
  message: string
}

/**
 * 逐字歌词（ticket 04）。字段与 Go 绑定边界一致（snake_case）。
 * 时间轴单位均为毫秒，与播放器 currentTime（秒）按 1000 换算。
 */

/** 一个字/词及其时间区间。 */
export interface MusicLyricWord {
  text: string
  start_ms: number
  end_ms: number
}

/** 一行歌词，带整行时间轴与行内字级时间轴。 */
export interface MusicLyricLine {
  start_ms: number
  end_ms: number
  /** 整行纯文本，普通歌词视图读取此字段降级展示 */
  text: string
  words: MusicLyricWord[]
}

/** 逐字歌词读取结果。reason: ok / empty / logged_out / credential_invalid / unavailable。 */
export interface MusicLyrics {
  track_id: string
  lines: MusicLyricLine[]
  reason: string
  message: string
}

// ---------------------------------------------------------------------------
// 曲目红心 /「我喜欢的音乐」
//
// 术语见 GLOSSARY.md：本项目的「收藏」专指仓库收藏；音乐侧曲目红心称「喜欢」。
// 本地红心为准、云端同步尽力而为：red 心状态先落工作台库，云端失败不影响本地。
// 字段与 Go 绑定边界一致（snake_case）。
// ---------------------------------------------------------------------------

/** 本地红心曲目。曲目快照来自红心当时抓拍，不回查曲库，离线也能展示。 */
export interface MusicLikedTrack {
  track_id: string
  title: string
  artist: string
  album: string
  cover_url: string
  /** 时长，毫秒 */
  duration_ms: number
  /** 红心时间，unix 秒 */
  created_at: number
}

/** 红心列表结果。reason: ok / empty / unavailable。 */
export interface MusicLikedListResult {
  tracks: MusicLikedTrack[]
  reason: string
  message: string
}

/** 批量红心状态结果：ids 为已红心曲目标识集合。 */
export interface MusicLikeStateResult {
  ids: string[]
  reason: string
  message: string
}

/** 单次红心动作结果。liked 为本地最终状态；cloud_synced 表示是否同步到云端账号。 */
export interface MusicLikeResult {
  track_id: string
  liked: boolean
  cloud_synced: boolean
  reason: string
  message: string
  /** 云端同步失败时的提示（未登录 / 接口失效），本地结果不受影响 */
  cloud_message: string
}

// ---------------------------------------------------------------------------
// DLNA 投屏（小爱音箱等 MediaRenderer）
//
// 工作台作为 UPnP 控制点：音箱主动拉取本地转发端点的音频流。这里只承载
// 设备视图与遥控结果，真正的播放地址与凭证永远不会下发到前端。
// ---------------------------------------------------------------------------

/** 局域网内发现的 DLNA 渲染设备。 */
export interface MusicDLNADevice {
  id: string
  name: string
  host: string
}

/** 设备搜索结果。reason: ok / empty / unavailable。 */
export interface MusicDLNADevicesResult {
  devices: MusicDLNADevice[]
  reason: string
  message: string
}

/**
 * 投屏控制结果。
 * reason: ok / empty / no_devices / not_casting / device_not_found /
 * logged_out / credential_invalid / track_unavailable / unavailable。
 */
export interface MusicDLNAResult {
  ok: boolean
  reason: string
  message: string
  device_id: string
  device_name: string
  track_id: string
  /** 音箱当前音量，0-100 */
  volume: number
  /** PLAYING / PAUSED / STOPPED 等设备上报状态 */
  transport_state: string
  /** 设备上报的播放位置，单位秒 */
  position_sec: number
}

/** 当前投屏会话状态，供播放器条同步进度与音量。 */
export interface MusicDLNAStatus {
  active: boolean
  device_id: string
  device_name: string
  track_id: string
  volume: number
  transport_state: string
  position_sec: number
}

/** 投屏遥控动作。 */
export type MusicDLNAControlAction = 'play' | 'pause' | 'stop'

// ---------------------------------------------------------------------------
// 发现音乐
//
// 热门推荐、个性化推荐、每日推荐与榜单一次返回。歌单卡片复用歌单详情入口
// 播放，每日推荐曲目直接填入本地播放队列；数据不落入工作台库（见 ADR-0003）。
// ---------------------------------------------------------------------------

/** 发现页歌单/榜单卡片。 */
export interface MusicDiscoveryPlaylist {
  id: string
  name: string
  cover_url: string
  track_count: number
  play_count: number
  update_frequency: string
  description: string
}

/** 发现页数据。reason 与搜索/歌单共用同一套原因码。 */
export interface MusicDiscoveryResult {
  hot_playlists: MusicDiscoveryPlaylist[]
  personal_playlists: MusicDiscoveryPlaylist[]
  daily_tracks: MusicTrack[]
  charts: MusicDiscoveryPlaylist[]
  reason: string
  message: string
}

// ---------------------------------------------------------------------------
// 播放模式与记忆设置
//
// 播放模式决定「一首播完后如何继续」以及上一首/下一首的取曲方式，是本地偏好，
// 随播放器一起持久化在浏览器本地存储，不随账号同步、也不改动播放队列内容。
// ---------------------------------------------------------------------------

/** 播放模式：顺序播放 / 循环播放 / 随机播放 / 单曲循环。取值会写入本地存储，勿随意更改。 */
export type PlayMode = 'sequence' | 'repeat-all' | 'shuffle' | 'repeat-one'

/** 模式切换按钮的循环顺序：顺序 → 循环 → 随机 → 单曲循环。 */
export const PLAY_MODE_ORDER: PlayMode[] = ['sequence', 'repeat-all', 'shuffle', 'repeat-one']

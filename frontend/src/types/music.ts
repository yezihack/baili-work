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

/** 搜索结果。reason: ok / empty / logged_out / credential_invalid / unavailable。 */
export interface MusicSearchResult {
  tracks: MusicTrack[]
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
} as const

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

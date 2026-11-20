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

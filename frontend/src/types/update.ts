/** 应用自更新状态机（与 internal/app/selfupdate.go 的常量一致） */
export type UpdateState =
  | 'idle'
  | 'checking'
  | 'available'
  | 'latest'
  | 'downloading'
  | 'downloaded'
  | 'installing'
  | 'error'

/** 一次检查/下载/安装后的完整状态，也是 app:update:status 事件载荷 */
export interface UpdateStatus {
  state: UpdateState
  message: string
  currentVersion: string
  latestVersion: string
  releaseName: string
  releaseNotes: string
  releaseURL: string
  publishedAt: string
  assetName: string
  assetURL: string
  assetSize: number
  downloadedBytes: number
  percent: number
  downloadPath: string
  manualInstall: boolean
  /** 是否值得弹全局通知：后台发现新版本时每个版本只提醒一次 */
  notify: boolean
  updatedAt: string
}

/** 安装操作结果 */
export interface UpdateInstallResult {
  started: boolean
  restarting: boolean
  manualInstall: boolean
  path: string
  message: string
}

export function emptyUpdateStatus(currentVersion = ''): UpdateStatus {
  return {
    state: 'idle',
    message: '',
    currentVersion,
    latestVersion: '',
    releaseName: '',
    releaseNotes: '',
    releaseURL: '',
    publishedAt: '',
    assetName: '',
    assetURL: '',
    assetSize: 0,
    downloadedBytes: 0,
    percent: 0,
    downloadPath: '',
    manualInstall: false,
    notify: false,
    updatedAt: '',
  }
}

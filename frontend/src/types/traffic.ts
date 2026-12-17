/**
 * 实时流量监听数据类型。
 *
 * 与 Go 侧 internal/traffic 的结构一一对应，沿用本地镜像类型惯例。
 */

export type TrafficScope = 'physical' | 'all' | string
export type AdapterKind = 'physical' | 'virtual' | 'loopback'

/** 单个时刻的速率采样点 */
export interface TrafficPoint {
  /** Unix 毫秒时间戳 */
  time: number
  /** 下载速率（B/s） */
  rxBytesPerSec: number
  /** 上传速率（B/s） */
  txBytesPerSec: number
}

/** 单个网卡的实时与累计流量 */
export interface TrafficAdapter {
  id: string
  index: number
  alias: string
  description: string
  kind: AdapterKind | string
  kindLabel: string
  up: boolean
  /** 是否计入默认「活跃物理网卡汇总」 */
  included: boolean
  mac: string
  ipv4: string[]
  ipv6: string[]
  /** 协商链路速率（bit/s），未知时为 0 */
  linkSpeedBps: number
  mtu: number
  rxBytesPerSec: number
  txBytesPerSec: number
  sessionRxBytes: number
  sessionTxBytes: number
  totalRxBytes: number
  totalTxBytes: number
  inErrors: number
  outErrors: number
  inDiscards: number
  outDiscards: number
}

/** 单条活跃 TCP 连接（不含 LISTEN） */
export interface TrafficConnection {
  protocol: string
  family: string
  localAddr: string
  localPort: number
  remoteAddr: string
  remotePort: number
  state: string
  pid: number
  process: string
}

/** 按进程聚合的活跃 TCP 连接摘要 */
export interface ProcessConnectionSummary {
  key: string
  process: string
  pids: number[]
  total: number
  established: number
  timeWait: number
  closeWait: number
  sampleRemotes: string[]
}

/** 流量监听页一次拉取的完整快照 */
export interface TrafficSnapshot {
  available: boolean
  warming: boolean
  message: string
  scope: string
  scopeLabel: string
  sampledAt: string
  startedAt: string
  elapsedMs: number
  rxBytesPerSec: number
  txBytesPerSec: number
  peakRxBytesPerSec: number
  peakTxBytesPerSec: number
  avgRxBytesPerSec: number
  avgTxBytesPerSec: number
  sessionRxBytes: number
  sessionTxBytes: number
  linkSpeedBps: number
  utilizationPercent: number
  totalErrors: number
  activeAdapters: number
  history: TrafficPoint[]
  adapters: TrafficAdapter[]
  connections: TrafficConnection[]
  processConnections: ProcessConnectionSummary[]
  establishedCount: number
  totalConnCount: number
}

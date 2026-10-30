/**
 * 监听端口相关类型定义。
 *
 * 与 Go 侧 internal/ports 的 Entry / Summary / Snapshot 一一对应。
 * 采集由 Windows 原生 API 完成，前端只负责展示与本地过滤。
 */

/** 暴露范围取值 */
export const SCOPE_ALL = 'all'
export const SCOPE_LOOPBACK = 'loopback'
export const SCOPE_INTERFACE = 'interface'

/** 一条监听端口记录 */
export interface PortEntry {
  /** 协议：TCP / UDP */
  protocol: string
  /** 地址族：IPv4 / IPv6 */
  family: string
  /** 监听地址，如 0.0.0.0、127.0.0.1、:: */
  address: string
  /** 端口号 */
  port: number
  /** 地址与端口的拼接形式 */
  local: string
  /** 暴露范围：all / loopback / interface */
  scope: string
  /** 暴露范围中文说明 */
  scopeLabel: string
  /** 占用进程 ID */
  pid: number
  /** 进程名 */
  process: string
  /** 可执行文件完整路径，可能为空 */
  path: string
  /** 路径是否因权限或进程性质不可得 */
  restricted: boolean
}

/** 采集汇总 */
export interface PortSummary {
  total: number
  tcp: number
  udp: number
  exposed: number
  loopbackOnly: number
  restricted: number
  /** 采集时刻，RFC3339 */
  scannedAt: string
  /** 采集耗时（毫秒） */
  elapsedMs: number
  /** 非致命提示，如平台不支持 */
  message: string
}

/** 一次采集的完整结果 */
export interface PortSnapshot {
  entries: PortEntry[]
  summary: PortSummary
}

/** 协议筛选值，空串表示不筛选 */
export type ProtoFilter = '' | 'TCP' | 'UDP'

/** 暴露范围筛选值，空串表示不筛选 */
export type ScopeFilter = '' | 'all' | 'loopback' | 'interface'

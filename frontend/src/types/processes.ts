/**
 * 进程资源页类型定义。
 *
 * 与 Go 侧 internal/processes 的 Host / AppRow / ProcessDetail / Totals / Snapshot
 * 一一对应；显存相关字段来自 internal/gpu 的按 PID 计数器，由 app 层注入合并。
 *
 * 口径说明：
 *   - cpuPercent 以全部逻辑核为分母（8 核机器单线程跑满 = 12.5%），同任务管理器；
 *   - memoryBytes 是工作集，privateBytes 是私有提交；
 *   - dedicatedUsedBytes 是专用显存，vramPercent = 专用显存 / 显卡专用显存总量；
 *   - gpuPercent 是 GPU 引擎利用率，与显存容量占用是两回事。
 */

/** 本机资源总量，占比计算的分母 */
export interface ProcessHost {
  totalMemoryBytes: number
  logicalCpus: number
  gpuName: string
  /** false 时显存相关列应显示「—」，不要拿 0 冒充读数 */
  gpuAvailable: boolean
  /** 专用显存总量；0 表示拿不到上限，此时占比不可用 */
  dedicatedTotalBytes: number
  sharedTotalBytes: number
}

/** 一个软件下单个 PID 的占用明细 */
export interface ProcessDetail {
  pid: number
  name: string
  executablePath: string
  parentPid: number
  threadCount: number
  startedAt: string
  cpuPercent: number
  memoryBytes: number
  privateBytes: number
  gpuPercent: number
  dedicatedUsedBytes: number
  sharedUsedBytes: number
  /** 权限不足，部分字段读不到 */
  restricted: boolean
}

/** 按映像名聚合后的一行「软件」 */
export interface ProcessApp {
  key: string
  name: string
  executable: string
  processCount: number
  cpuPercent: number
  memoryBytes: number
  privateBytes: number
  memoryPercent: number
  dedicatedUsedBytes: number
  sharedUsedBytes: number
  vramPercent: number
  gpuPercent: number
  threadCount: number
  processes: ProcessDetail[]
}

/** 全局汇总 */
export interface ProcessTotals {
  processCount: number
  appCount: number
  cpuPercent: number
  memoryBytes: number
  memoryPercent: number
  dedicatedUsedBytes: number
  vramPercent: number
}

/** 一次快照 */
export interface ProcessSnapshot {
  generatedAt: string
  host: ProcessHost
  totals: ProcessTotals
  apps: ProcessApp[]
  available: boolean
  message: string
  /** 正在建立 CPU 基线，本轮 CPU 列暂不可用 */
  warming: boolean
  elapsedMs: number
}

/** 饼图 / 环图的一条数据 */
export interface ShareItem {
  name: string
  value: number
}

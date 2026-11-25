/**
 * 进程资源页类型定义。
 *
 * 与 Go 侧 internal/processes 的 Host / AppRow / ProcessDetail / Totals / Snapshot
 * 一一对应；显存相关字段来自 internal/gpu 的按 PID 计数器，由 app 层注入合并。
 *
 * 口径说明：
 *   - cpuPercent 以全部逻辑核为分母（8 核机器单线程跑满 = 12.5%），同任务管理器；
 *   - memoryBytes 是工作集，privateBytes 是私有提交；
 *   - dedicatedUsedBytes 是专用显存的物理驻留量（Local Usage，非提交/预留量），
 *     vramPercent = 该值 / 显卡专用显存总量并封顶 100%；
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
  /** 中文标注（内置字典 / 本地缓存 / AI 补全），查不到时为空字符串，界面留白 */
  nameZh: string
  /** 英文全称，仅内置字典提供，用于 tooltip 补充；可能为空 */
  nameEn: string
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
  /**
   * 非空表示该软件是系统关键进程或工作台自身，禁止结束。
   * 由后端 Snapshot 统一填充（前端不自带名单），「结束」按钮据此禁用。
   */
  protectedReason: string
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

// ---------------------------------------------------------------------------
// 进程监听（后台按间隔采样，前端增量拉取画折线）
// ---------------------------------------------------------------------------

/** 一个采样点。ts 为 Unix 毫秒；同时带软件级与整机级读数，切换监控对象无需重新取数 */
export interface ProcessMonitorPoint {
  ts: number
  cpuPercent: number
  memoryBytes: number
  dedicatedUsedBytes: number
  totalCpuPercent: number
  totalMemoryBytes: number
  totalDedicatedBytes: number
  /** false 表示该轮软件已退出，折线应断开而不是画成 0 */
  present: boolean
}

export interface ProcessMonitorState {
  active: boolean
  key: string
  name: string
  /** Unix 毫秒 */
  startedAt: number
  intervalMs: number
  windowSec: number
  pointCount: number
  lastSampleAt: number
  message: string
}

/** GetProcessMonitor(since) 的返回：只带增量点，避免每秒回传整段历史 */
export interface ProcessMonitorData {
  state: ProcessMonitorState
  points: ProcessMonitorPoint[]
}

// ---------------------------------------------------------------------------
// 进程名称中文标注
// ---------------------------------------------------------------------------

/** GetProcessNameStatus / FillProcessNamesZh 的返回 */
export interface ProcessNameStatus {
  aiEnabled: boolean
  /** 内置字典条目数 */
  builtinCount: number
  /** AI 已补全并缓存的条目数 */
  cachedCount: number
  /** 后台待补队列长度 */
  pendingCount: number
  /** 面向用户的状态说明（含 AI 未配置 / 补全失败的原因） */
  message: string
}

// ---------------------------------------------------------------------------
// 结束软件（同名 PID + 子进程树）
// ---------------------------------------------------------------------------

/** 单个 PID 的终止结果 */
export interface TerminateItem {
  pid: number
  name: string
  parentPid: number
  /** 距离软件主进程的层数：0 为同名主进程，>0 为派生子进程 */
  depth: number
  /** killed / skipped / failed / gone */
  status: string
  message: string
}

/** TerminateProcessApp 的返回：不抛异常，逐 PID 结果都在这里 */
export interface TerminateResult {
  key: string
  name: string
  /** 纳入终止范围的 PID 总数（含被保护而跳过的） */
  requested: number
  killed: number
  skipped: number
  failed: number
  /** 执行时已退出的进程数，不计入成功或失败 */
  gone: number
  items: TerminateItem[]
  message: string
}

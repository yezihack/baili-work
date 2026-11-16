/**
 * GPU 监控相关类型定义。
 *
 * 与 Go 侧 internal/gpu 的 Device / Point / ProcessUsage / Snapshot 一一对应。
 * 采集全部在 Go 侧完成（WDDM 性能计数器 + nvidia-smi），
 * 前端只负责按时间戳绘制曲线与展示进程表。
 */

/** 显卡基本信息 */
export interface GpuDevice {
  name: string
  vendor: string
  /** 专用显存上限（字节），取不到时为 0 */
  dedicatedTotalBytes: number
  /** 共享显存上限（字节，物理内存的一半） */
  sharedTotalBytes: number
  /** 显存上限来源：nvml / registry / unknown，便于排查 */
  source: string
}

/** 单个采样点 */
export interface GpuPoint {
  /** Unix 毫秒时间戳 */
  time: number
  gpuPercent: number
  dedicatedUsedBytes: number
  sharedUsedBytes: number
  powerW: number
  powerLimitW: number
  tempC: number
  fanPercent: number
}

/** 单个进程的 GPU 占用 */
export interface GpuProcess {
  pid: number
  name: string
  gpuPercent: number
  dedicatedUsedBytes: number
  sharedUsedBytes: number
}

/** 本机可采集的指标 */
export interface GpuCapabilities {
  temperature: boolean
  power: boolean
  fan: boolean
}

/** 结束进程的结果，后端 KillGpuProcess 返回 */
export interface KillResult {
  /** 被操作的进程 ID */
  pid: number
  /** 是否成功结束（进程不存在时也是 false，但语义上等同于已关闭） */
  killed: boolean
  /** 可读结果文案：成功、被拒绝或失败原因 */
  message: string
}

/** 一次查询的完整结果 */
export interface GpuSnapshot {
  device: GpuDevice
  current: GpuPoint
  /** 最近若干采样点（可能包含上一段会话的旧点） */
  history: GpuPoint[]
  processes: GpuProcess[]
  capabilities: GpuCapabilities
  /** 图表窗口长度（秒） */
  windowSec: number
  /** 采样时刻，RFC3339 */
  sampledAt: string
  /** 本次真实采集耗时（毫秒），命中服务端节流时为 0 */
  elapsedMs: number
  /** 非致命提示 */
  message: string
}

/** 图表卡片定义 */
export interface GpuChartSpec {
  key: string
  title: string
  /** 曲线颜色（已按深色主题调过饱和度） */
  color: string
  /** y 轴上限，0 表示按数据自适应 */
  max: number
  /** y 轴上限文案，如「/ 16 GB」 */
  maxLabel: string
  /** 当前值文案 */
  valueText: string
  /** 从采样点取值 */
  pick: (p: GpuPoint) => number
  /** 悬停提示里的数值格式 */
  format: (v: number) => string
}

/**
 * GPU 进程监控的一个采样点。
 *
 * 同时带「整卡」与「目标进程」两套读数：整卡口径的功耗 / 温度 / 风扇在进程
 * 视角下没有对应物，只能整卡读；前端切换监控对象时不需要重新向后端要数据。
 * present=false 表示该轮没找到这个 PID（已退出），进程级折线应断开而不是画 0。
 */
export interface GpuMonitorPoint {
  /** Unix 毫秒时间戳 */
  ts: number
  gpuPercent: number
  dedicatedUsedBytes: number
  sharedUsedBytes: number
  powerW: number
  powerLimitW: number
  tempC: number
  fanPercent: number
  procGpuPercent: number
  procDedicatedBytes: number
  procSharedBytes: number
  procCpuPercent: number
  procMemoryBytes: number
  present: boolean
}

/** 监控运行状态与仪表盘分母 */
export interface GpuMonitorState {
  active: boolean
  pid: number
  name: string
  startedAt: number
  intervalMs: number
  windowSec: number
  pointCount: number
  lastSampleAt: number
  message: string
  deviceName: string
  dedicatedTotalBytes: number
  sharedTotalBytes: number
  totalMemoryBytes: number
  logicalCpus: number
  capabilities: GpuCapabilities
}

/** 增量拉取结果 */
export interface GpuMonitorData {
  state: GpuMonitorState
  points: GpuMonitorPoint[]
}

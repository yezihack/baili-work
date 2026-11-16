/**
 * 仪表盘数据类型。
 *
 * 与 Go 侧 internal/app/dashboard.go 的 Dashboard 结构一一对应，
 * 沿用项目惯例：业务代码使用本地镜像类型，不直接依赖 wailsjs 生成桶。
 */

/** 通用「名称 -> 数值」条目，供柱状/饼图直接使用 */
export interface DashboardCount {
  name: string
  value: number
}

/**
 * KPI 卡片的数值补间描述。
 *
 * 仪表盘读数大多是「数字 + 单位」的混排字符串（2时3分 / 50.5% / 1,842），
 * 直接对字符串补间没有意义，所以拆成「原始数值 + 格式化函数」两步：
 * 补间作用在数字上，展示交给 format。补间本身按两位小数推进，
 * 所以整数读数要在 format 里自己取整（Math.round / Math.floor），
 * 否则滚动过程中会漏出小数尾巴。
 */
export interface DashboardKpiRoll {
  to: number
  format: (n: number) => string
}

/** 本地数据文件体积与修改时间 */
export interface DashboardFile {
  name: string
  path: string
  bytes: number
  modifiedAt: string
  exists: boolean
}

/** 应用运行状况 */
export interface DashboardSystem {
  uptimeSec: number
  startedAt: string
  version: string
  commit: string
  buildTime: string
  goVersion: string
  platform: string
  debug: boolean
  goroutines: number
  heapAllocMB: number
  autoRefreshOn: boolean
  autoRefreshMinutes: number
  groups: number
  pages: number
  files: DashboardFile[]
}

/** 单个榜单条目规模 */
export interface DashboardBoard {
  source: string
  label: string
  count: number
  latestDate: string
  snapshotDays: number
}

/** 星标 TopN 仓库 */
export interface DashboardRepo {
  repo: string
  stars: number
  language: string
}

/** 榜单统计 */
export interface DashboardTrend {
  available: boolean
  loadError: string
  totalRepos: number
  totalRows: number
  snapshotDays: number
  latestDate: string
  oldestDate: string
  generatedAt: string
  staleDays: number
  isStale: boolean
  profiledZh: number
  newCount: number
  boards: DashboardBoard[]
  languages: DashboardCount[]
  starBuckets: DashboardCount[]
  licenses: DashboardCount[]
  tags: DashboardCount[]
  daily: DashboardCount[]
  topRepos: DashboardRepo[]
}

/** 监听端口统计。total 是记录数，uniquePorts 才是去重后的端口数 */
export interface DashboardPorts {
  available: boolean
  message: string
  total: number
  uniquePorts: number
  tcp: number
  udp: number
  exposed: number
  loopbackOnly: number
  restricted: number
  processes: number
  scannedAt: string
  elapsedMs: number
  protocol: DashboardCount[]
  ranges: DashboardCount[]
  families: DashboardCount[]
  scopes: DashboardCount[]
  topProcesses: DashboardCount[]
}

/** GPU 历史曲线采样点 */
export interface DashboardGPUPoint {
  time: number
  gpuPercent: number
  dedicatedMB: number
  powerW: number
  tempC: number
  fanPercent: number
}

/** GPU 实时指标。hasTemp/hasPower/hasFan 为 false 时数值 0 表示不可用 */
export interface DashboardGPU {
  available: boolean
  message: string
  deviceName: string
  vendor: string
  source: string
  gpuPercent: number
  dedicatedUsedMB: number
  dedicatedTotalMB: number
  sharedUsedMB: number
  sharedTotalMB: number
  tempC: number
  powerW: number
  powerLimitW: number
  fanPercent: number
  hasTemp: boolean
  hasPower: boolean
  hasFan: boolean
  windowSec: number
  sampledAt: string
  history: DashboardGPUPoint[]
  /** 进程按专用显存占用排序，value 单位为 MB */
  processes: DashboardCount[]
}

/**
 * 整机资源概览，与「进程资源」页顶部三张汇总卡同口径。
 *
 * CPU / 内存是当前枚举到的所有软件之和（CPU 以全部逻辑核为分母，内存是工作集）；
 * 专用显存取 GPU Adapter Memory 的全局读数。gpuAvailable=false 或
 * dedicatedTotalBytes=0 时显存卡必须显示「—」，不要拿 0 冒充读数。
 * warming=true 表示正在建立 CPU 采样基线，本轮 cpuPercent 不可用。
 */
export interface DashboardResources {
  available: boolean
  message: string
  warming: boolean
  generatedAt: string
  cpuPercent: number
  logicalCpus: number
  appCount: number
  processCount: number
  memoryBytes: number
  totalMemoryBytes: number
  memoryPercent: number
  gpuAvailable: boolean
  dedicatedUsedBytes: number
  dedicatedTotalBytes: number
  vramPercent: number
}

/**
 * 工作台自身（Baili-work）及其 WebView2 子进程树的实时占用。
 *
 * 进程级指标是整棵进程树之和——Wails 的界面渲染跑在 msedgewebview2.exe
 * 子进程里，只算主进程会得到「显存 0」这类假读数；goroutines / heapAllocMB /
 * gomaxprocs 来自 Go 运行时，与进程树无关。
 * available=false 时其余读数一律不可信，卡片必须显示「—」。
 */
export interface DashboardSelf {
  available: boolean
  message: string
  /** 进程展示名，与构建产物同名（Baili-work） */
  name: string
  pid: number
  /** 树内进程数（含根进程与 WebView2 子进程） */
  processCount: number
  threadCount: number
  cpuPercent: number
  memoryBytes: number
  privateBytes: number
  memoryPercent: number
  totalMemoryBytes: number
  gpuAvailable: boolean
  gpuPercent: number
  dedicatedUsedBytes: number
  dedicatedTotalBytes: number
  vramPercent: number
  goroutines: number
  gomaxprocs: number
  heapAllocMB: number
  uptimeSec: number
  /** 进程侧正在建立 CPU 基线，本轮 cpuPercent 不可用 */
  warming: boolean
}

/** 一次拉取的全部仪表盘数据 */
export interface Dashboard {
  generatedAt: string
  system: DashboardSystem
  trend: DashboardTrend
  ports: DashboardPorts
  gpu: DashboardGPU
  resources: DashboardResources
  self: DashboardSelf
  warnings: string[]
}

/**
 * 浏览器预览用的进程占用数据。
 *
 * 真实采集全部在 Go 侧（GetProcessTimes / psapi / WDDM 计数器），这份伪造数据
 * 只服务于「直接在浏览器里 npm run dev 调界面」的场景。调用方用
 * import.meta.env.DEV 守卫 + 动态 import，生产构建时整块会被摇树移除。
 */
import type { HardwareSpec } from '@/types/hardware'
import type {
  ProcessApp,
  ProcessDetail,
  ProcessMonitorPoint,
  ProcessMonitorState,
  ProcessNameStatus,
  ProcessSnapshot,
  ProcessTotals,
  TerminateItem,
  TerminateResult,
} from '@/types/processes'

const GB = 1024 ** 3
const MB = 1024 ** 2

const TOTAL_MEM = 32 * GB
const VRAM_TOTAL = 16 * GB

/**
 * 浏览器预览可用 ?exited=1 模拟「软件已退出」：最近 10 分钟的点软件级读数全 0、
 * present=false，与 Go 侧 sampleMonitor 找不到软件时的行为一致，便于验证
 * 卡片归零 / 折线断开 / 区间峰值保留。仅 DEV 动态 import 时生效。
 */
const SIM_EXIT = typeof window !== 'undefined'
  && new URLSearchParams(window.location.search).get('exited') === '1'

interface Seed {
  name: string
  count: number
  pid: number
  /** 该软件合计 CPU%（占全部逻辑核） */
  cpu: number
  /** 该软件合计工作集 MB */
  memMB: number
  /** 专用显存 MB；0 表示不占 GPU */
  vramMB: number
  /** GPU 引擎利用率合计 */
  gpu: number
  path: string
  restricted?: boolean
}

const SEEDS: Seed[] = [
  { name: 'msedge.exe', count: 9, pid: 5200, cpu: 18.4, memMB: 2450, vramMB: 720, gpu: 6.2, path: 'C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe' },
  { name: 'Code.exe', count: 6, pid: 14700, cpu: 12.1, memMB: 1860, vramMB: 430, gpu: 3.1, path: 'D:\\Program Files\\Microsoft VS Code\\Code.exe' },
  { name: 'llama.exe', count: 1, pid: 8808, cpu: 9.6, memMB: 9840, vramMB: 5120, gpu: 24.8, path: 'C:\\Users\\htop\\.local\\bin\\llama.exe' },
  { name: 'baili-work.exe', count: 2, pid: 23100, cpu: 5.3, memMB: 410, vramMB: 210, gpu: 1.4, path: 'G:\\AIDevlop\\agent-vibercoding\\work-platform\\build\\bin\\baili-work.exe' },
  { name: 'chrome.exe', count: 7, pid: 3300, cpu: 4.8, memMB: 1620, vramMB: 380, gpu: 2.2, path: 'C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe' },
  { name: 'dwm.exe', count: 1, pid: 1760, cpu: 3.2, memMB: 320, vramMB: 1136, gpu: 4.6, path: 'C:\\Windows\\System32\\dwm.exe' },
  { name: 'WeChat.exe', count: 4, pid: 9100, cpu: 2.4, memMB: 890, vramMB: 160, gpu: 0.8, path: 'D:\\Program Files\\Tencent\\WeChat\\WeChat.exe' },
  { name: 'WindowsTerminal.exe', count: 3, pid: 31780, cpu: 1.6, memMB: 280, vramMB: 96, gpu: 0.4, path: 'C:\\Program Files\\WindowsApps\\Microsoft.WindowsTerminal\\WindowsTerminal.exe' },
  { name: 'explorer.exe', count: 1, pid: 4932, cpu: 1.1, memMB: 240, vramMB: 168, gpu: 0.6, path: 'C:\\Windows\\explorer.exe' },
  { name: 'nvcontainer.exe', count: 3, pid: 12400, cpu: 0.9, memMB: 180, vramMB: 0, gpu: 0, path: 'C:\\Program Files\\NVIDIA Corporation\\NvContainer\\nvcontainer.exe' },
  { name: 'SearchIndexer.exe', count: 1, pid: 6620, cpu: 0.8, memMB: 310, vramMB: 0, gpu: 0, path: 'C:\\Windows\\System32\\SearchIndexer.exe' },
  { name: 'svchost.exe', count: 14, pid: 900, cpu: 1.9, memMB: 780, vramMB: 0, gpu: 0, path: 'C:\\Windows\\System32\\svchost.exe' },
  { name: 'MsMpEng.exe', count: 1, pid: 4400, cpu: 1.4, memMB: 420, vramMB: 0, gpu: 0, path: 'C:\\Program Files\\Windows Defender\\MsMpEng.exe' },
  { name: 'audiodg.exe', count: 1, pid: 13020, cpu: 0.5, memMB: 60, vramMB: 0, gpu: 0, path: 'C:\\Windows\\System32\\audiodg.exe' },
  { name: 'csrss.exe', count: 2, pid: 700, cpu: 0.3, memMB: 40, vramMB: 0, gpu: 0, path: 'C:\\Windows\\System32\\csrss.exe' },
  { name: 'System', count: 1, pid: 4, cpu: 0.6, memMB: 0, vramMB: 0, gpu: 0, path: '', restricted: true },
  // 两个「陌生」软件故意不给名称，用来预览「未配置 AI → 中文标注留白」的效果
  { name: 'acme-helper.exe', count: 1, pid: 40200, cpu: 0.4, memMB: 96, vramMB: 0, gpu: 0, path: 'C:\\Program Files\\Acme\\acme-helper.exe' },
  { name: 'mysteryd.exe', count: 1, pid: 40310, cpu: 0.2, memMB: 48, vramMB: 0, gpu: 0, path: 'C:\\Program Files\\Mystery\\mysteryd.exe' },
]

/** 模拟 Go 侧内置字典；未列出的映像名在预览里留空（等价于 AI 未配置） */
const PREVIEW_NAMES: Record<string, { zh: string; en: string }> = {
  'msedge.exe': { zh: '微软 Edge 浏览器', en: 'Microsoft Edge' },
  'code.exe': { zh: 'VS Code 编辑器', en: 'Visual Studio Code' },
  'llama.exe': { zh: 'llama.cpp 本地推理服务', en: 'llama.cpp Server' },
  'baili-work.exe': { zh: '百里觅码工作台', en: 'Bailiwork' },
  'chrome.exe': { zh: '谷歌浏览器', en: 'Google Chrome' },
  'dwm.exe': { zh: '桌面窗口管理器', en: 'Desktop Window Manager' },
  'wechat.exe': { zh: '微信', en: 'WeChat' },
  'windowsterminal.exe': { zh: 'Windows 终端', en: 'Windows Terminal' },
  'explorer.exe': { zh: 'Windows 资源管理器', en: 'Windows Explorer' },
  'nvcontainer.exe': { zh: 'NVIDIA 容器服务', en: 'NVIDIA Container' },
  'searchindexer.exe': { zh: 'Windows 搜索索引器', en: 'Microsoft Windows Search Indexer' },
  'svchost.exe': { zh: 'Windows 服务宿主', en: 'Service Host' },
  'msmpeng.exe': { zh: 'Microsoft Defender 反恶意软件服务', en: 'Microsoft Defender Antimalware Service' },
  'audiodg.exe': { zh: '音频设备图形隔离', en: 'Windows Audio Device Graph Isolation' },
  'csrss.exe': { zh: '客户端服务器运行时', en: 'Client Server Runtime Process' },
  'system': { zh: '系统', en: 'System' },
}

/**
 * 预览数据里对应的系统关键进程 / 工作台自身。
 * 真实环境由 Go 侧 Snapshot.protectedReason 下发，这里只是让浏览器预览的
 * 「结束」按钮禁用状态与桌面版一致。
 */
const PREVIEW_GUARD: Record<string, string> = {
  'baili-work.exe': '不能结束工作台自身进程',
  'dwm.exe': '系统关键进程（桌面窗口管理器），已拒绝结束',
  'explorer.exe': '系统关键进程（Windows 资源管理器），已拒绝结束',
  'svchost.exe': '系统关键进程（系统服务宿主进程），已拒绝结束',
  'csrss.exe': '系统关键进程（Windows 客户端/服务器运行时），已拒绝结束',
  'system': '系统关键进程（系统内核进程），已拒绝结束',
  'audiodg.exe': '系统关键进程（Windows 音频设备图形隔离），已拒绝结束',
  'msmpeng.exe': '系统关键进程（Windows Defender 防病毒），已拒绝结束',
}

/** 预览模式下被「结束」的软件，用于让列表像真机一样刷新后消失 */
const terminatedKeys = new Set<string>()

/** 与预览快照配套的中文标注状态（预览模式统一假装未配置 AI） */
export function previewProcessNameStatus(): ProcessNameStatus {
  return {
    aiEnabled: false,
    builtinCount: Object.keys(PREVIEW_NAMES).length,
    cachedCount: 0,
    pendingCount: 2,
    message: '未配置或未启用 AI，未内置的名称留空（浏览器预览数据）',
  }
}

/** 以绝对时间为自变量的平滑波，保证每秒刷新时数值是连续滚动而非整体乱跳 */
function wave(t: number, seed: number): number {
  const x = t / 1000
  return (
    Math.sin(x * 0.9 + seed) +
    Math.sin(x * 2.1 + seed * 1.7) * 0.5 +
    Math.sin(x * 0.31 + seed * 0.6) * 0.7
  ) / 2.2
}

function round1(v: number): number {
  return Math.round(Math.max(0, v) * 10) / 10
}

function buildApps(now: number): ProcessApp[] {
  const apps: ProcessApp[] = SEEDS.map((seed, i) => {
    const w = 1 + wave(now, i * 1.31) * 0.12
    const processes: ProcessDetail[] = []
    for (let k = 0; k < seed.count; k++) {
      const pW = 1 + wave(now, i * 2.17 + k * 0.83) * 0.18
      // 显存集中在主进程，其余子进程只分到少量，贴近真实的浏览器渲染进程
      const vramShare = seed.vramMB > 0 ? (k === 0 ? 0.62 : 0.38 / Math.max(1, seed.count - 1)) : 0
      processes.push({
        pid: seed.pid + k * 37,
        name: seed.name,
        executablePath: seed.path,
        parentPid: k === 0 ? 4 : seed.pid,
        threadCount: Math.max(1, Math.round((12 + i * 3 + k * 5) * pW)),
        startedAt: new Date(now - (3600 + i * 611 + k * 97) * 1000).toLocaleString('zh-CN', { hour12: false }),
        cpuPercent: seed.restricted ? 0 : round1((seed.cpu / seed.count) * w * pW),
        memoryBytes: Math.round((seed.memMB * MB / seed.count) * w * pW),
        privateBytes: Math.round((seed.memMB * MB / seed.count) * 0.72 * w * pW),
        gpuPercent: round1((seed.gpu / seed.count) * w * pW),
        dedicatedUsedBytes: Math.round(seed.vramMB * MB * vramShare * w),
        sharedUsedBytes: Math.round(seed.vramMB * MB * vramShare * 0.04),
        restricted: !!seed.restricted,
      })
    }
    // 明细按 CPU 降序，与后端聚合口径一致
    processes.sort((a, b) => b.cpuPercent - a.cpuPercent || b.memoryBytes - a.memoryBytes || a.pid - b.pid)

    const cpuPercent = round1(processes.reduce((s, p) => s + p.cpuPercent, 0))
    const memoryBytes = processes.reduce((s, p) => s + p.memoryBytes, 0)
    const privateBytes = processes.reduce((s, p) => s + p.privateBytes, 0)
    const dedicatedUsedBytes = processes.reduce((s, p) => s + p.dedicatedUsedBytes, 0)
    const sharedUsedBytes = processes.reduce((s, p) => s + p.sharedUsedBytes, 0)
    const nameInfo = PREVIEW_NAMES[seed.name.toLowerCase()]
    return {
      key: seed.name.toLowerCase(),
      name: seed.name.replace(/\.exe$/i, ''),
      executable: seed.name,
      nameZh: nameInfo?.zh ?? '',
      nameEn: nameInfo?.en ?? '',
      processCount: processes.length,
      cpuPercent,
      memoryBytes,
      privateBytes,
      memoryPercent: round1((memoryBytes / TOTAL_MEM) * 100),
      dedicatedUsedBytes,
      sharedUsedBytes,
      vramPercent: round1((dedicatedUsedBytes / VRAM_TOTAL) * 100),
      gpuPercent: round1(processes.reduce((s, p) => s + p.gpuPercent, 0)),
      threadCount: processes.reduce((s, p) => s + p.threadCount, 0),
      processes,
      protectedReason: PREVIEW_GUARD[seed.name.toLowerCase()] ?? '',
    }
  })
  return apps
    .filter((a) => !terminatedKeys.has(a.key))
    .sort((a, b) => b.cpuPercent - a.cpuPercent || b.memoryBytes - a.memoryBytes || a.name.localeCompare(b.name))
}

/**
 * 浏览器预览下的「结束软件」：不碰真实进程，只把该软件从假快照里移除，
 * 让确认弹窗、结果反馈与列表刷新都能在纯前端环境里验证。
 */
export function previewTerminateApp(
  key: string,
  name: string,
  processes: ProcessDetail[],
): TerminateResult {
  terminatedKeys.add(key.toLowerCase())
  const items: TerminateItem[] = processes.map((p) => ({
    pid: p.pid,
    name: p.name,
    parentPid: p.parentPid,
    depth: 0,
    status: 'killed',
    message: '已结束（浏览器预览模拟）',
  }))
  return {
    key,
    name,
    requested: items.length,
    killed: items.length,
    skipped: 0,
    failed: 0,
    gone: 0,
    items,
    message: `预览模拟：已结束 ${items.length} 个进程（未操作真实进程）`,
  }
}

// ---------------------------------------------------------------------------
// 监听折线的假数据流
// ---------------------------------------------------------------------------

/**
 * 监听窗口是「小时级」，不能用主表格那种秒级振荡（会画成一片噪声）。
 * 这里用小时为自变量的慢波：一小时里只有几段平缓起伏，再叠一点点秒级抖动，
 * 形状更接近参考图里那种「基本平稳、偶有台阶」的真实资源曲线。
 */
function monitorWave(ts: number, seed: number): number {
  const h = ts / 3_600_000
  return (
    Math.sin(h * 2.1 + seed) +
    Math.sin(h * 5.3 + seed * 1.7) * 0.35 +
    Math.sin(h * 0.8 + seed * 0.6) * 0.6
  ) / 1.95
}

/**
 * 按绝对时间生成一条确定性曲线：同一时间戳多次调用结果一致，
 * 因此「先补满整个窗口 + 每秒追加一个点」时曲线连续滚动，不会整体乱跳。
 * 整机内存加了一道每小时 :22 的回落台阶，用来验证峰值标注与悬停读数。
 */
export function previewMonitorPoint(key: string, ts: number): ProcessMonitorPoint {
  const idx = SEEDS.findIndex((s) => s.name.toLowerCase() === key.toLowerCase())
  const i = idx >= 0 ? idx : 0
  const seed = SEEDS[i]
  const slow = monitorWave(ts, i * 1.31)
  // 抖动也用「分钟」尺度：秒级正弦在 1 小时 / 3600 点上会糊成一条噪带
  const jitter =
    Math.sin((ts / 60000) * 0.7 + i) * 0.012 +
    Math.sin((ts / 60000) * 1.9 + i * 2) * 0.008
  const spike = Math.max(0, Math.sin((ts / 3_600_000) * 6.8 + i) * 3 - 2.55)

  const hourStart = Math.floor(ts / 3_600_000) * 3_600_000
  const drop = ts >= hourStart + 22 * 60_000 ? 1.6 : 0
  const exited = SIM_EXIT && ts > Date.now() - 600_000

  return {
    ts,
    cpuPercent: exited ? 0 : Math.max(0, seed.cpu * (1 + slow * 0.22 + spike * 0.5 + jitter * 2)),
    memoryBytes: exited ? 0 : Math.max(0, seed.memMB * MB * (1 + slow * 0.012 + spike * 0.01 + jitter * 0.15)),
    dedicatedUsedBytes: exited ? 0 : Math.max(0, seed.vramMB * MB * (1 + slow * 0.008 + spike * 0.006 + jitter * 0.1)),
    // 整机汇总口径与软件是否退出无关，退出后仍持续采样
    totalCpuPercent: Math.min(100, Math.max(0, 28 + slow * 9 + spike * 5 + jitter * 100)),
    totalMemoryBytes: Math.max(0, (27.4 + slow * 0.22 - drop + spike * 0.18 + jitter * 2) * GB),
    totalDedicatedBytes: Math.max(0, (4.62 + slow * 0.08 + spike * 0.05 + jitter * 0.8) * GB),
    present: !exited,
  }
}

/** 一次补满整个有效区间，便于浏览器预览时立刻看到完整折线 */
export function previewMonitorHistory(
  key: string,
  intervalMs: number,
  windowSec: number,
  now = Date.now(),
): ProcessMonitorPoint[] {
  const count = Math.min(20000, Math.max(1, Math.floor((windowSec * 1000) / intervalMs)))
  const out: ProcessMonitorPoint[] = new Array(count)
  for (let i = 0; i < count; i++) {
    out[i] = previewMonitorPoint(key, now - (count - 1 - i) * intervalMs)
  }
  return out
}

/** 浏览器预览下的监听状态（没有 Go 后台采样，前端自己按间隔补点） */
export function previewMonitorState(
  key: string,
  name: string,
  intervalMs: number,
  windowSec: number,
  pointCount: number,
  now = Date.now(),
): ProcessMonitorState {
  return {
    active: true,
    key,
    name,
    startedAt: now - pointCount * intervalMs,
    intervalMs,
    windowSec,
    pointCount,
    lastSampleAt: now,
    message: '浏览器预览数据，非真实采集',
  }
}

/** 构造一份完整的预览快照 */
export function previewProcessSnapshot(now = Date.now()): ProcessSnapshot {
  const apps = buildApps(now)
  const memoryBytes = apps.reduce((s, a) => s + a.memoryBytes, 0)
  const dedicatedUsedBytes = Math.round((4.62 + wave(now, 3.3) * 0.15) * GB)
  const totals: ProcessTotals = {
    processCount: apps.reduce((s, a) => s + a.processCount, 0),
    appCount: apps.length,
    cpuPercent: round1(Math.min(100, apps.reduce((s, a) => s + a.cpuPercent, 0))),
    memoryBytes,
    memoryPercent: round1((memoryBytes / TOTAL_MEM) * 100),
    dedicatedUsedBytes,
    vramPercent: round1((dedicatedUsedBytes / VRAM_TOTAL) * 100),
  }
  return {
    generatedAt: new Date(now).toLocaleString('zh-CN', { hour12: false }),
    host: {
      totalMemoryBytes: TOTAL_MEM,
      logicalCpus: 16,
      gpuName: 'NVIDIA GeForce RTX 4060 Ti（预览数据）',
      gpuAvailable: true,
      dedicatedTotalBytes: VRAM_TOTAL,
      sharedTotalBytes: 16 * GB,
    },
    totals,
    apps,
    available: true,
    message: '浏览器预览数据，非真实采集',
    warming: false,
    elapsedMs: 14,
  }
}

/** 浏览器预览用的静态硬件规格，口径与上面的 host 假数据保持一致 */
export function previewHardwareSpec(): HardwareSpec {
  return {
    available: true,
    message: '浏览器预览数据，非真实采集',
    cpu: {
      model: 'AMD Ryzen 7 7700X 8-Core Processor',
      vendor: 'AMD',
      physicalCores: 8,
      logicalCores: 16,
      nominalMHz: 4500,
      architecture: 'amd64',
    },
    memory: {
      totalBytes: TOTAL_MEM,
      installedBytes: TOTAL_MEM,
      type: 'DDR5',
      speedMTs: 5600,
      slotsUsed: 2,
      slotsTotal: 4,
      modules: [
        {
          slot: 'Controller0-DIMMA2',
          bank: 'BANK 0',
          manufacturer: 'Kingston',
          partNumber: 'KF556C40-16',
          capacityBytes: 16 * GB,
          type: 'DDR5',
          typeInferred: false,
          speedMTs: 5600,
          configuredMTs: 5600,
        },
        {
          slot: 'Controller1-DIMMB2',
          bank: 'BANK 0',
          manufacturer: 'Kingston',
          partNumber: 'KF556C40-16',
          capacityBytes: 16 * GB,
          type: 'DDR5',
          typeInferred: false,
          speedMTs: 5600,
          configuredMTs: 5600,
        },
      ],
    },
    gpu: {
      name: 'NVIDIA GeForce RTX 4060 Ti',
      vendor: 'NVIDIA',
      dedicatedTotalBytes: VRAM_TOTAL,
      sharedTotalBytes: 16 * GB,
    },
    system: {
      os: 'Windows 11 专业版 23H2 (22631.3737)',
      boardVendor: 'Micro-Star International Co., Ltd.',
      boardModel: 'PRO B650M-A WIFI (MS-7D77)',
      biosVendor: 'American Megatrends International, LLC.',
      biosVersion: '1.20',
    },
  }
}

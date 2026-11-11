/**
 * 浏览器预览用的进程占用数据。
 *
 * 真实采集全部在 Go 侧（GetProcessTimes / psapi / WDDM 计数器），这份伪造数据
 * 只服务于「直接在浏览器里 npm run dev 调界面」的场景。调用方用
 * import.meta.env.DEV 守卫 + 动态 import，生产构建时整块会被摇树移除。
 */
import type {
  ProcessApp,
  ProcessDetail,
  ProcessSnapshot,
  ProcessTotals,
} from '@/types/processes'

const GB = 1024 ** 3
const MB = 1024 ** 2

const TOTAL_MEM = 32 * GB
const VRAM_TOTAL = 16 * GB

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
  { name: 'workbench.exe', count: 2, pid: 23100, cpu: 5.3, memMB: 410, vramMB: 210, gpu: 1.4, path: 'G:\\AIDevlop\\agent-vibercoding\\work-platform\\build\\bin\\workbench.exe' },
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
]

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
    return {
      key: seed.name.toLowerCase(),
      name: seed.name.replace(/\.exe$/i, ''),
      executable: seed.name,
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
    }
  })
  return apps.sort((a, b) => b.cpuPercent - a.cpuPercent || b.memoryBytes - a.memoryBytes || a.name.localeCompare(b.name))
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

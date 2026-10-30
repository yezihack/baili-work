/**
 * 浏览器预览用的 GPU 采样数据。
 *
 * 真实采集全部在 Go 侧完成（WDDM 性能计数器 + nvidia-smi），
 * 这份伪造数据只服务于「直接在浏览器里 npm run dev 调界面」的场景。
 *
 * 为什么单独成文件：调用方用 `import.meta.env.DEV` 守卫 + 动态 import，
 * 生产构建时整块会被摇树移除，最终包里不含这些假数据。
 */
import type { GpuPoint, GpuProcess, GpuSnapshot } from '@/types/gpu'

const GB = 1024 ** 3
const MB = 1024 ** 2

const DEDICATED_TOTAL = 16 * GB
const SHARED_TOTAL = 31.93 * GB

/**
 * 平滑伪随机波。
 *
 * 以绝对时间戳为自变量，同一个时刻永远得到同一个值 ——
 * 这样每秒重绘时整条曲线是稳定滚动的，而不是整体抖动。
 */
function wave(t: number, seed: number): number {
  const x = t / 1000
  return (
    Math.sin(x * 1.1 + seed) +
    Math.sin(x * 2.3 + seed * 1.9) * 0.55 +
    Math.sin(x * 0.37 + seed * 0.7) * 0.8
  ) / 2.35
}

/** 生成某个时刻的采样点 */
function pointAt(t: number): GpuPoint {
  const gpu = Math.max(0.3, 22 + wave(t, 0.5) * 17 + Math.max(0, Math.sin(t / 9000)) * 20)
  return {
    time: t,
    gpuPercent: Number(gpu.toFixed(1)),
    dedicatedUsedBytes: Math.round((3.3 + wave(t, 2.1) * 0.18) * GB),
    sharedUsedBytes: Math.round((180 + wave(t, 3.4) * 45) * MB),
    powerW: Number((16 + gpu * 0.95).toFixed(1)),
    powerLimitW: 165,
    tempC: Number((39 + gpu * 0.16).toFixed(0)),
    fanPercent: Number(Math.min(100, 28 + gpu * 0.75).toFixed(0)),
  }
}

const PROCESS_SEEDS: { name: string; pid: number; base: number; dedMB: number; shrMB: number }[] = [
  { name: 'msedgewebview2.exe', pid: 25312, base: 9.7, dedMB: 89, shrMB: 8 },
  { name: 'msedgewebview2.exe', pid: 29040, base: 5.6, dedMB: 52, shrMB: 4 },
  { name: 'Code.exe', pid: 14708, base: 3.2, dedMB: 214, shrMB: 26 },
  { name: 'dwm.exe', pid: 1760, base: 1.1, dedMB: 1136, shrMB: 4 },
  { name: 'WindowsTerminal.exe', pid: 31780, base: 0.3, dedMB: 39, shrMB: 2 },
  { name: 'msedge.exe', pid: 5824, base: 0.2, dedMB: 580, shrMB: 23 },
  { name: 'explorer.exe', pid: 4932, base: 0.1, dedMB: 168, shrMB: 11 },
  { name: 'nvidia-smi.exe', pid: 10240, base: 0.05, dedMB: 2, shrMB: 0 },
]

/** 生成某个时刻的进程占用列表 */
function processesAt(t: number): GpuProcess[] {
  return PROCESS_SEEDS.map((s, i) => ({
    pid: s.pid,
    name: s.name,
    gpuPercent: Number(Math.max(0, s.base + wave(t, i * 1.37) * s.base * 0.45).toFixed(1)),
    dedicatedUsedBytes: Math.round(s.dedMB * MB * (1 + wave(t, i * 2.1) * 0.03)),
    sharedUsedBytes: Math.round(s.shrMB * MB * (1 + wave(t, i * 3.1) * 0.08)),
  })).sort((a, b) => b.gpuPercent - a.gpuPercent)
}

/** 构造一份完整的预览快照 */
export function previewGpuSnapshot(now = Date.now(), spanSec = 90): GpuSnapshot {
  const history: GpuPoint[] = []
  for (let i = spanSec; i >= 0; i--) {
    history.push(pointAt(now - i * 1000))
  }
  const current = history[history.length - 1]

  return {
    device: {
      name: 'NVIDIA GeForce RTX 4060 Ti（预览数据）',
      vendor: 'NVIDIA',
      dedicatedTotalBytes: DEDICATED_TOTAL,
      sharedTotalBytes: SHARED_TOTAL,
      source: 'preview',
    },
    current,
    history,
    processes: processesAt(now),
    capabilities: { temperature: true, power: true, fan: true },
    windowSec: 60,
    sampledAt: new Date(now).toISOString(),
    elapsedMs: 96,
    message: '',
  }
}

/**
 * 浏览器预览用的仪表盘样例数据。
 *
 * 仅在「未运行在 Wails 运行时 + DEV 构建」下被 HomeView 动态 import，
 * 生产构建时这段会被 Vite 摇树移除，不进入桌面应用产物。
 */
import type { Dashboard, DashboardCount, DashboardGPUPoint } from '@/types/dashboard'

function isoDate(d: Date): string {
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${y}-${m}-${day}`
}

function n(name: string, value: number): DashboardCount {
  return { name, value }
}

/** 生成最近 30 天的「每日上榜条目数」，带一点周期性和抖动，便于看趋势 */
function makeDaily(): DashboardCount[] {
  const out: DashboardCount[] = []
  const today = new Date()
  for (let i = 29; i >= 0; i--) {
    const d = new Date(today)
    d.setDate(today.getDate() - i)
    const wave = Math.sin((29 - i) / 4.2) * 26
    const weekly = d.getDay() === 0 || d.getDay() === 6 ? -32 : 0
    const v = Math.max(40, Math.round(148 + wave + weekly + ((29 - i) * 7) % 17))
    out.push(n(isoDate(d), v))
  }
  return out
}

/** 生成最近 60 秒的 GPU 采样，折线图才有内容 */
function makeHistory(): DashboardGPUPoint[] {
  const now = Date.now()
  const out: DashboardGPUPoint[] = []
  for (let i = 59; i >= 0; i--) {
    const t = now - i * 1000
    const phase = (59 - i) / 7
    const gpu = Math.max(3, Math.min(96, 38 + Math.sin(phase) * 24 + Math.sin(phase * 2.7) * 11))
    out.push({
      time: t,
      gpuPercent: Number(gpu.toFixed(1)),
      dedicatedMB: 2450 + Math.sin(phase * 0.8) * 620 + gpu * 9,
      powerW: 42 + gpu * 1.35,
      tempC: 48 + gpu * 0.22,
      fanPercent: 34 + gpu * 0.32,
    })
  }
  return out
}

export function previewDashboard(): Dashboard {
  const now = new Date()
  const daily = makeDaily()
  const history = makeHistory()
  const last = history[history.length - 1]
  const GB = 1024 ** 3
  const MB = 1024 ** 2

  return {
    generatedAt: now.toLocaleString('zh-CN', { hour12: false }),
    warnings: [],
    system: {
      uptimeSec: 2 * 3600 + 3 * 60 + 4,
      startedAt: new Date(now.getTime() - (2 * 3600 + 3 * 60 + 4) * 1000).toLocaleString('zh-CN', {
        hour12: false,
      }),
      version: '0.9.0-preview',
      commit: '37c11d4',
      buildTime: '2026-11-05 14:02:11',
      goVersion: 'go1.25.3',
      platform: 'windows/amd64',
      debug: false,
      goroutines: 34,
      heapAllocMB: 62.4,
      autoRefreshOn: true,
      autoRefreshMinutes: 30,
      groups: 5,
      pages: 13,
      files: [
        { name: '工作台库（业务数据 + 榜单数据）', path: 'C:\\Users\\demo\\data\\workbench.db', bytes: 4 * 1024 * 1024, modifiedAt: '2026-11-05 15:41:02', exists: true },
        { name: '运行日志', path: 'C:\\Users\\demo\\AppData\\Local\\workbench\\logs\\workbench.log', bytes: 734 * 1024, modifiedAt: '2026-11-05 15:42:10', exists: true },
      ],
    },
    trend: {
      available: true,
      loadError: '',
      totalRepos: 1842,
      totalRows: 27316,
      snapshotDays: 146,
      latestDate: daily[daily.length - 1].name,
      oldestDate: '2026-06-12',
      generatedAt: '2026-11-05 15:38:20',
      staleDays: 0,
      isStale: false,
      profiledZh: 913,
      newCount: 37,
      boards: [
        { source: 'daily', label: '今日榜单', count: 25, latestDate: daily[daily.length - 1].name, snapshotDays: 146 },
        { source: 'weekly', label: '本周榜单', count: 25, latestDate: daily[daily.length - 1].name, snapshotDays: 146 },
        { source: 'monthly', label: '本月榜单', count: 25, latestDate: daily[daily.length - 1].name, snapshotDays: 146 },
        { source: 'yearly', label: '年度榜单', count: 25, latestDate: daily[daily.length - 1].name, snapshotDays: 146 },
        { source: 'live-mentions', label: '实时热议', count: 25, latestDate: daily[daily.length - 1].name, snapshotDays: 146 },
        { source: 'github-trending', label: 'GitHub 趋势', count: 25, latestDate: daily[daily.length - 1].name, snapshotDays: 146 },
      ],
      languages: [n('TypeScript', 62), n('Python', 48), n('Rust', 29), n('Go', 24), n('JavaScript', 19), n('C++', 12), n('Java', 9), n('Swift', 7), n('未知', 24)],
      starBuckets: [n('< 1k', 12), n('1k–5k', 38), n('5k–10k', 41), n('10k–50k', 47), n('≥ 50k', 12)],
      licenses: [n('MIT', 78), n('Apache-2.0', 34), n('GPL-3.0', 12), n('BSD-3-Clause', 9), n('未知', 17)],
      tags: [n('AI', 41), n('LLM', 32), n('Agent', 26), n('Developer Tools', 19), n('CLI', 15), n('Web', 13), n('Database', 9), n('Other', 7)],
      daily,
      topRepos: [
        { repo: 'openai/openai-python', stars: 128400, language: 'Python' },
        { repo: 'langchain-ai/langchain', stars: 96200, language: 'Python' },
        { repo: 'vitejs/vite', stars: 72100, language: 'TypeScript' },
        { repo: 'rust-lang/rust', stars: 99800, language: 'Rust' },
        { repo: 'ollama/ollama', stars: 88400, language: 'Go' },
        { repo: 'microsoft/vscode', stars: 171200, language: 'TypeScript' },
        { repo: 'huggingface/transformers', stars: 143000, language: 'Python' },
        { repo: 'vuejs/core', stars: 48900, language: 'TypeScript' },
        { repo: 'denoland/deno', stars: 98600, language: 'Rust' },
        { repo: 'tailwindlabs/tailwindcss', stars: 86700, language: 'TypeScript' },
      ],
    },
    ports: {
      available: true,
      message: '',
      total: 46,
      uniquePorts: 33,
      tcp: 29,
      udp: 17,
      exposed: 11,
      loopbackOnly: 24,
      restricted: 3,
      processes: 12,
      scannedAt: now.toLocaleString('zh-CN', { hour12: false }),
      elapsedMs: 128,
      protocol: [n('TCP', 29), n('UDP', 17)],
      ranges: [n('熟知端口 <1024', 6), n('注册端口 1024–49151', 14), n('动态端口 ≥49152', 26)],
      families: [n('IPv4', 31), n('IPv6', 15)],
      scopes: [n('仅本机', 24), n('局域网', 11), n('公网暴露', 8), n('受限', 3)],
      topProcesses: [n('llama.exe', 6), n('node.exe', 5), n('Baili-work.exe', 4), n('chrome.exe', 4), n('postgres.exe', 3), n('redis-server.exe', 2), n('python.exe', 2), n('其它', 6)],
    },
    gpu: {
      available: true,
      message: '',
      deviceName: 'NVIDIA GeForce RTX 4070 Laptop GPU',
      vendor: 'NVIDIA',
      source: 'PDH + nvidia-smi',
      gpuPercent: last.gpuPercent,
      dedicatedUsedMB: last.dedicatedMB,
      dedicatedTotalMB: 8192,
      sharedUsedMB: 1840,
      sharedTotalMB: 16384,
      tempC: last.tempC,
      powerW: last.powerW,
      powerLimitW: 115,
      fanPercent: last.fanPercent,
      hasTemp: true,
      hasPower: true,
      hasFan: true,
      windowSec: 60,
      sampledAt: new Date(last.time).toLocaleString('zh-CN', { hour12: false }),
      history,
      processes: [n('llama.exe', 4120), n('Baili-work.exe', 386), n('chrome.exe', 214), n('msedge.exe', 132), n('desktop', 64)],
    },
    // 与「进程资源」页顶部汇总卡同口径的样例值（CPU 10.1% / 14.74 GB / 1.85 GB）
    resources: {
      available: true,
      message: '',
      warming: false,
      generatedAt: now.toLocaleString('zh-CN', { hour12: false }),
      cpuPercent: 10.1,
      logicalCpus: 16,
      appCount: 42,
      processCount: 128,
      memoryBytes: 14.74 * GB,
      totalMemoryBytes: 63.85 * GB,
      memoryPercent: 23.1,
      gpuAvailable: true,
      dedicatedUsedBytes: 1.85 * GB,
      dedicatedTotalBytes: 16 * GB,
      vramPercent: 11.6,
    },
    // 工作台自身：主进程 + 若干 WebView2 子进程的合计，量级参考真实读数
    self: {
      available: true,
      message: '',
      name: 'Baili-work',
      pid: 12840,
      processCount: 6,
      threadCount: 88,
      cpuPercent: 1.8,
      memoryBytes: 412 * MB,
      privateBytes: 356 * MB,
      memoryPercent: 0.6,
      totalMemoryBytes: 63.85 * GB,
      gpuAvailable: true,
      gpuPercent: 1.2,
      dedicatedUsedBytes: 386 * MB,
      dedicatedTotalBytes: 8 * GB,
      vramPercent: 4.7,
      goroutines: 96,
      gomaxprocs: 16,
      heapAllocMB: 18.4,
      uptimeSec: 7420,
      warming: false,
    },
  }
}

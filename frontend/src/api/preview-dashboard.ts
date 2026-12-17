/**
 * 浏览器预览用的仪表盘样例数据。
 *
 * 仅在「未运行在 Wails 运行时 + DEV 构建」下被 HomeView 动态 import，
 * 生产构建时这段会被 Vite 摇树移除，不进入桌面应用产物。
 */
import type { Dashboard, DashboardCount, DashboardPoem } from '@/types/dashboard'
import { formatClockTime } from '@/utils/dashboard-clock'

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

/** 预览用诗词样例；每次「换一首」轮换，便于检查长诗与短诗两种版式 */
const PREVIEW_POEMS: DashboardPoem[] = [
  {
    available: true,
    message: '',
    title: '感皇恩',
    author: '李纲',
    dynasty: '宋',
    type: '宋词',
    content: [
      '九日菊花迟，茱萸却早。',
      '嫩蕊浓香自妍好。',
      '一簪华发，只恐西风吹帽。',
      '细看还遍插，人忘老。',
      '千古此时，清欢多少。',
      '铁马台空但荒草。',
      '旅愁如海，须把金尊销了。',
      '暮天秋影碧，云如扫。',
    ],
    fetchedAt: '',
  },
  {
    available: true,
    message: '',
    title: '静夜思',
    author: '李白',
    dynasty: '唐',
    type: '唐诗',
    content: ['床前明月光，疑是地上霜。', '举头望明月，低头思故乡。'],
    fetchedAt: '',
  },
  {
    available: true,
    message: '',
    title: '天净沙·秋思',
    author: '马致远',
    dynasty: '元',
    type: '元曲',
    content: ['枯藤老树昏鸦，', '小桥流水人家，', '古道西风瘦马。', '夕阳西下，', '断肠人在天涯。'],
    fetchedAt: '',
  },
  {
    available: true,
    message: '',
    title: '累字戏作解愁吟简旧同僚',
    author: '宋伯仁',
    dynasty: '宋',
    type: '宋诗',
    content: [
      '愁。',
      '知不。',
      '空白头。',
      '心事惊秋。',
      '归兴满沧洲。',
      '貂蝉虽出兜鍪。',
      '功名有愧黑貂裘。',
      '夷齐与盗跖总荒丘。',
      '无非蘧蘧栩栩梦庄周。',
      '空教笑倒江上烟雨汀鸥。',
      '一琴一剑一童一鹤一茶瓯。',
      '自不须苦苦高卧元龙百尺楼。',
      '著眼看翻云覆雨处豪杰总成羞。',
      '牙旗金甲蹇驴破帽穷通一任前修。',
      '五湖千万顷明月则尽可棹歌横钓舟。',
    ],
    fetchedAt: '',
  },
]

let previewPoemIndex = 0

/** 浏览器预览下的随机诗词替身，生产构建会被摇树移除 */
export function previewPoem(): DashboardPoem {
  const poem = PREVIEW_POEMS[previewPoemIndex % PREVIEW_POEMS.length]
  previewPoemIndex++
  return { ...poem, fetchedAt: new Date().toLocaleString('zh-CN', { hour12: false }) }
}

export function previewDashboard(): Dashboard {
  const now = new Date()
  const daily = makeDaily()

  return {
    generatedAt: formatClockTime(now.getTime()),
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
        { name: '工作台库（业务数据 + 榜单数据）', path: 'C:\\Users\\demo\\data\\baili-work.db', bytes: 4 * 1024 * 1024, modifiedAt: '2026-11-05 15:41:02', exists: true },
        { name: '运行日志', path: 'C:\\Users\\demo\\AppData\\Local\\baili-work\\logs\\baili-work.log', bytes: 734 * 1024, modifiedAt: '2026-11-05 15:42:10', exists: true },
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
      languages: [n('TypeScript', 62), n('Python', 48), n('Rust', 29), n('Go', 24), n('JavaScript', 19), n('C++', 12), n('Java', 9), n('Swift', 7), n('未知', 24)],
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
      topProcesses: [n('llama.exe', 6), n('node.exe', 5), n('bailiwork.exe', 4), n('chrome.exe', 4), n('postgres.exe', 3), n('redis-server.exe', 2), n('python.exe', 2), n('其它', 6)],
    },
    gpu: {
      available: true,
      message: '',
      deviceName: 'NVIDIA GeForce RTX 4070 Laptop GPU',
      vendor: 'NVIDIA',
      source: 'PDH + nvidia-smi',
      gpuPercent: 38.6,
      dedicatedUsedMB: 2450,
      dedicatedTotalMB: 8192,
      sharedUsedMB: 1840,
      sharedTotalMB: 16384,
      tempC: 56.2,
      powerW: 94,
      powerLimitW: 115,
      fanPercent: 46,
      hasTemp: true,
      hasPower: true,
      hasFan: true,
      sampledAt: now.toLocaleString('zh-CN', { hour12: false }),
    },
    self: {
      available: true,
      message: '',
      name: 'bailiwork',
      pid: 12840,
      processCount: 6,
      threadCount: 88,
    },
  }
}

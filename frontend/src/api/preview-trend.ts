/**
 * 浏览器预览用的榜单样例数据。
 *
 * 仅在「未运行在 Wails 运行时 + DEV 构建」下被榜单视图动态 import，
 * 生产构建时这段会被 Vite 摇树移除，不进入桌面应用产物。
 *
 * 六个榜单（今日 / 周 / 月 / 年 / 实时提及 / GitHub 趋势）与收藏共用一份
 * 仓库池，按 source 改变排序口径与专有字段，方便单独调某一个榜单的界面。
 */
import type {
  TrendAtlas,
  TrendAtlasRepo,
  TrendCalendarDay,
  TrendItem,
  TrendListOptions,
  TrendListResult,
  TrendMeta,
} from '@/types/trendshift'
import { SOURCE_LABELS } from '@/types/trendshift'
import type { Favorite } from '@/types/favorites'

function isoDate(d: Date): string {
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${y}-${m}-${day}`
}

function shift(days: number): string {
  const d = new Date()
  d.setDate(d.getDate() + days)
  return isoDate(d)
}

interface Seed {
  repo: string
  language: string
  stars: number
  forks: number
  /** 该榜区间内的涨星数 */
  gained: number
  description: string
  description_zh: string
  problem: string
  tags: string[]
  contributors: number
  license: string
}

const SEEDS: Seed[] = [
  {
    repo: 'openai/codex-cli',
    language: 'Rust',
    stars: 48210,
    forks: 3120,
    gained: 3860,
    description: 'Lightweight coding agent that runs in your terminal.',
    description_zh: '在终端里运行的轻量编码代理，直接读写仓库、跑测试并提交补丁，无需打开编辑器。',
    problem: '把「描述需求 → 改代码 → 验证」整条链路收进命令行，省掉在编辑器、终端、浏览器之间来回切换。',
    tags: ['agent', 'cli', 'rust', 'codegen'],
    contributors: 214,
    license: 'Apache-2.0',
  },
  {
    repo: 'modelcontextprotocol/servers',
    language: 'TypeScript',
    stars: 36190,
    forks: 2740,
    gained: 2940,
    description: 'Reference servers for the Model Context Protocol.',
    description_zh: 'MCP 官方参考实现集合，把文件系统、数据库、浏览器等能力包装成模型可直接调用的工具。',
    problem: '统一「模型如何接外部系统」这一层协议，免得每个应用各写一套私有插件接口。',
    tags: ['mcp', 'protocol', 'tools'],
    contributors: 168,
    license: 'MIT',
  },
  {
    repo: 'ggml-org/llama.cpp',
    language: 'C++',
    stars: 74120,
    forks: 11080,
    gained: 2410,
    description: 'LLM inference in C/C++ with minimal dependencies.',
    description_zh: '纯 C/C++ 的大模型推理实现，量化后在普通 PC 甚至手机上就能跑，不依赖任何深度学习框架。',
    problem: '让本地推理摆脱 GPU 与庞大框架的绑定，一台没有独显的机器也能跑 7B 级模型。',
    tags: ['llm', 'inference', 'quantization'],
    contributors: 1420,
    license: 'MIT',
  },
  {
    repo: 'astral-sh/uv',
    language: 'Rust',
    stars: 41880,
    forks: 1190,
    gained: 1980,
    description: 'An extremely fast Python package and project manager.',
    description_zh: '用 Rust 重写的 Python 包与项目管理器，装依赖的速度比 pip 快一到两个数量级，并统一了虚拟环境与锁文件。',
    problem: '解决 pip / poetry / venv 三套工具各管一段、装包慢、锁文件口径不一致的老问题。',
    tags: ['python', 'packaging', 'performance'],
    contributors: 336,
    license: 'Apache-2.0',
  },
  {
    repo: 'zed-industries/zed',
    language: 'Rust',
    stars: 52410,
    forks: 3410,
    gained: 1640,
    description: 'High-performance, multiplayer code editor.',
    description_zh: 'GPU 加速的多人协作编辑器，打开大文件与跨机同步编辑都在毫秒级响应。',
    problem: '把「实时协作」做成编辑器原生能力，而不是靠外挂插件与屏幕共享。',
    tags: ['editor', 'collaboration', 'gpu'],
    contributors: 512,
    license: 'GPL-3.0',
  },
  {
    repo: 'n8n-io/n8n',
    language: 'TypeScript',
    stars: 118640,
    forks: 36240,
    gained: 1420,
    description: 'Fair-code workflow automation with native AI capabilities.',
    description_zh: '可视化工作流自动化平台，节点式编排 HTTP、数据库与 AI 调用，可自托管。',
    problem: '让非工程角色也能把多个 SaaS 串成自动流程，同时数据留在自己服务器上。',
    tags: ['automation', 'workflow', 'self-hosted'],
    contributors: 640,
    license: 'Sustainable Use',
  },
  {
    repo: 'microsoft/markitdown',
    language: 'Python',
    stars: 62340,
    forks: 4120,
    gained: 1180,
    description: 'Convert files and Office documents to Markdown for LLM pipelines.',
    description_zh: '把 PDF、Word、Excel、PPT 统一转成 Markdown，方便直接喂给大模型做检索与摘要。',
    problem: '解决文档格式各异、解析脚本各写一遍的问题，把「非结构化文档」压成模型友好的纯文本。',
    tags: ['markdown', 'parser', 'rag'],
    contributors: 88,
    license: 'MIT',
  },
  {
    repo: 'vercel/ai',
    language: 'TypeScript',
    stars: 21460,
    forks: 2180,
    gained: 980,
    description: 'Build AI-powered applications with React, Svelte, Vue.',
    description_zh: '面向前端的 AI 应用 SDK，把流式输出、工具调用与多模型切换封装成一套统一接口。',
    problem: '前端接入大模型时不必为每个厂商写适配层，流式渲染与中断也由 SDK 统一处理。',
    tags: ['sdk', 'streaming', 'llm'],
    contributors: 296,
    license: 'Apache-2.0',
  },
  {
    repo: 'tldraw/tldraw',
    language: 'TypeScript',
    stars: 39120,
    forks: 2410,
    gained: 860,
    description: 'Infinite canvas SDK for building whiteboards.',
    description_zh: '无限画布 SDK，把白板、批注、协作光标做成可嵌入的组件，适合做设计评审与流程图工具。',
    problem: '免去从零实现画布缩放、命中检测与协同同步，几天内就能做出可用的白板。',
    tags: ['canvas', 'whiteboard', 'sdk'],
    contributors: 92,
    license: 'Apache-2.0',
  },
  {
    repo: 'harry0703/MoneyPrinterTurbo',
    language: 'Python',
    stars: 32840,
    forks: 4820,
    gained: 780,
    description: 'Generate short videos with one click using AI LLMs.',
    description_zh: '一句主题自动生成短视频：写文案、配画面、合成语音、加字幕一条龙。',
    problem: '把短视频制作里最耗时的文案与素材检索环节自动化，批量出片。',
    tags: ['video', 'tts', 'automation'],
    contributors: 46,
    license: 'MIT',
  },
  {
    repo: 'anthropics/claude-code',
    language: 'TypeScript',
    stars: 28940,
    forks: 1620,
    gained: 640,
    description: 'Agentic coding tool that lives in your terminal.',
    description_zh: '常驻终端的编码代理，理解整个仓库结构后按自然语言指令完成多文件改动。',
    problem: '让「跨文件重构」这种需要全局上下文的任务不再靠人工逐个定位。',
    tags: ['agent', 'cli', 'refactor'],
    contributors: 24,
    license: 'Proprietary',
  },
  {
    repo: 'oven-sh/bun',
    language: 'Zig',
    stars: 76120,
    forks: 2940,
    gained: 520,
    description: 'Incredibly fast JavaScript runtime, bundler, test runner.',
    description_zh: '一体化 JS 运行时：内置打包器、测试框架与包管理器，启动速度明显快于 Node。',
    problem: '把 node + npm + vite + jest 的工具链收敛成一个二进制，减少配置与启动开销。',
    tags: ['runtime', 'bundler', 'zig'],
    contributors: 420,
    license: 'MIT',
  },
  {
    repo: 'supabase/supabase',
    language: 'TypeScript',
    stars: 84210,
    forks: 8620,
    gained: 460,
    description: 'The Postgres development platform.',
    description_zh: '以 Postgres 为核心的后端平台，鉴权、存储、实时订阅、边缘函数都在一套控制台里。',
    problem: '替代「数据库 + 自建鉴权 + 对象存储」的组合拳，减少后端基建的拼装成本。',
    tags: ['postgres', 'backend', 'auth'],
    contributors: 780,
    license: 'Apache-2.0',
  },
  {
    repo: 'shadcn-ui/ui',
    language: 'TypeScript',
    stars: 91340,
    forks: 5240,
    gained: 380,
    description: 'Beautifully designed components that you can copy and paste.',
    description_zh: '不发布 npm 包的组件集：源码直接拷进项目，样式与行为都能按需改。',
    problem: '绕开组件库「升级即破坏」的死结，把组件所有权交还给使用者。',
    tags: ['ui', 'react', 'tailwind'],
    contributors: 320,
    license: 'MIT',
  },
  {
    repo: 'denoland/deno',
    language: 'Rust',
    stars: 101480,
    forks: 5480,
    gained: 320,
    description: 'A modern runtime for JavaScript and TypeScript.',
    description_zh: '默认安全模型的 JS/TS 运行时，权限显式授予，内置格式化、测试与依赖锁定。',
    problem: '把「安全的依赖执行」做进运行时，免去额外沙箱与权限配置。',
    tags: ['runtime', 'security', 'typescript'],
    contributors: 620,
    license: 'MIT',
  },
  {
    repo: 'langgenius/dify',
    language: 'TypeScript',
    stars: 68240,
    forks: 9940,
    gained: 260,
    description: 'Production-ready platform for agentic workflow development.',
    description_zh: '面向生产的智能体工作流平台，可视化编排检索、工具调用与多轮对话，可直接接私有知识库。',
    problem: '把 RAG 与 Agent 编排里重复造轮子的部分标准化，缩短从原型到上线的距离。',
    tags: ['rag', 'agent', 'workflow'],
    contributors: 540,
    license: 'Apache-2.0',
  },
]

const BOARD_URL: Record<string, string> = {
  daily: 'https://trendshift.io/',
  weekly: 'https://trendshift.io/weekly',
  monthly: 'https://trendshift.io/monthly',
  yearly: 'https://trendshift.io/yearly',
  'live-mentions': 'https://trendshift.io/live',
  'github-trending': 'https://github.com/trending',
}

/** 各榜区间口径不同，涨星与排序按 source 缩放，读数才不虚假 */
const GAIN_SCALE: Record<string, number> = {
  daily: 1,
  weekly: 3.4,
  monthly: 8.2,
  yearly: 26,
  'live-mentions': 0.6,
  'github-trending': 1.6,
}

function buildItems(source: string): TrendItem[] {
  const scale = GAIN_SCALE[source] ?? 1
  const list = SEEDS.map((s, i) => {
    const gained = Math.round(s.gained * scale)
    const prevRank = i === 1 || i === 5 ? 0 : Math.max(1, i + 1 + ((i * 3) % 5) - 2)
    const rank = i + 1
    return {
      rank,
      repo: s.repo,
      repo_url: `https://github.com/${s.repo}`,
      stars: s.stars,
      forks: s.forks,
      stars_gained: gained,
      score: Math.round(gained * 1.7 + s.forks / 40),
      language: s.language,
      description: s.description,
      description_zh: s.description_zh,
      problem_solved_zh: s.problem,
      tags: s.tags,
      period_label: source === 'daily' ? '24 小时' : source === 'weekly' ? '7 天' : source === 'monthly' ? '30 天' : source === 'yearly' ? '12 个月' : '',
      repo_created_at: `20${18 + (i % 7)}-0${1 + (i % 9)}-1${i % 9}`,
      mention_platforms:
        source === 'live-mentions'
          ? [['Hacker News', 'Reddit', 'X'], ['Reddit', 'Lobsters'], ['X', 'Hacker News'], ['Hacker News']][i % 4]
          : [],
      like_count: source === 'live-mentions' ? Math.round(gained / 3.1) : 0,
      bookmark_count: source === 'live-mentions' ? Math.round(gained / 5.4) : 0,
      best_ranking: source === 'github-trending' ? Math.max(1, (i % 6) + 1) : 0,
      featured_count: source === 'github-trending' ? 18 - i : 0,
      contributors: s.contributors,
      license_name: s.license,
      is_new: prevRank === 0,
      times_listed: prevRank === 0 ? 1 : 3 + ((i * 5) % 17),
      first_seen_date: shift(-Math.round(4 + i * 1.7) * (source === 'yearly' ? 26 : 1)),
      last_seen_date: shift(prevRank === 0 ? 0 : -1),
      prev_rank: prevRank,
      rank_change: prevRank === 0 ? 0 : prevRank - rank,
    } satisfies TrendItem
  })
  // 榜单口径：按区间涨星排序（与真实读层一致），实时提及按 like_count
  const key = source === 'live-mentions' ? 'like_count' : 'stars_gained'
  return list
    .sort((a, b) => (b[key] as number) - (a[key] as number))
    .map((it, i) => ({ ...it, rank: i + 1 }))
}

export function previewTrendMeta(): TrendMeta {
  const boards = Object.keys(SOURCE_LABELS).map((source) => ({
    source,
    label: SOURCE_LABELS[source],
    url: BOARD_URL[source] ?? '',
    count: SEEDS.length,
    latest_date: shift(0),
    snapshot_days: 46,
    has_history: true,
  }))
  return {
    snapshot_path: '~/.bailiwork/baili-work.db',
    generated_at: `${shift(0)} 08:12:40`,
    latest_date: shift(0),
    oldest_date: shift(-45),
    snapshot_days: 46,
    stale_days: 0,
    is_stale: false,
    has_history: true,
    total_repos: 1842,
    total_rows: 12764,
    profiled_zh: 1643,
    load_error: '',
    refresh_at: `${shift(0)} 08:12:40`,
    boards,
  }
}

export function previewTrendList(opt: TrendListOptions): TrendListResult {
  const source = opt.source || 'daily'
  let items = buildItems(source)

  const kw = (opt.keyword || '').trim().toLowerCase()
  if (kw) {
    items = items.filter((it) =>
      [it.repo, it.description, it.description_zh, it.problem_solved_zh, it.language, ...it.tags]
        .some((v) => v && String(v).toLowerCase().includes(kw)),
    )
  }
  if (opt.onlyNew) items = items.filter((it) => it.is_new)

  const sortBy = opt.sortBy || 'rank'
  const dir = opt.order === 'desc' ? -1 : 1
  items = items.toSorted((a, b) => {
    const av = a[sortBy as keyof TrendItem]
    const bv = b[sortBy as keyof TrendItem]
    if (typeof av === 'number' && typeof bv === 'number') return (av - bv) * dir
    return String(av).localeCompare(String(bv)) * dir
  })

  return {
    source,
    label: SOURCE_LABELS[source] ?? '榜单',
    latest_date: shift(0),
    date: opt.date || shift(0),
    is_historical: !!opt.date && opt.date !== shift(0),
    snapshot_days: 46,
    has_history: true,
    new_count: items.filter((it) => it.is_new).length,
    total: items.length,
    items,
  }
}

/** 最近 46 天里约七成日期有快照，方便看日历着色与分档 */
export function previewTrendCalendar(_source: string): TrendCalendarDay[] {
  const out: TrendCalendarDay[] = []
  for (let i = 45; i >= 0; i -= 1) {
    const d = new Date()
    d.setDate(d.getDate() - i)
    const wd = d.getDay()
    if (wd === 0 && i % 3 === 0) continue
    if (wd === 6 && i % 4 === 0) continue
    const base = i > 20 ? 14 : 18
    out.push({
      date: isoDate(d),
      count: base + ((i * 7) % 5) - (wd === 0 || wd === 6 ? 3 : 0),
    })
  }
  return out
}

export function previewFavorites(): Favorite[] {
  return SEEDS.slice(0, 6).map((s, i) => ({
    repo: s.repo,
    source: ['daily', 'weekly', 'monthly', 'github-trending', 'weekly', 'yearly'][i % 6],
    repo_url: `https://github.com/${s.repo}`,
    language: s.language,
    description: s.description,
    description_zh: s.description_zh,
    problem_solved_zh: s.problem,
    tags: s.tags,
    stars: s.stars,
    forks: s.forks,
    score: Math.round(s.gained * 1.7),
    note: ['先看 CLI 的权限模型怎么设计', '', '本地部署试试，注意显存占用', '', '组件风格可以参考', ''][i % 6],
    created_at: Math.floor(Date.now() / 1000) - (i + 1) * 86400 * 3,
  }))
}

/** 预览用主题定义，顺序与 Go 侧 internal/trendshift/atlas.go 保持一致。 */
const ATLAS_PREVIEW_TOPICS = [
  { key: 'multimodal', label: '多模态创作', description: '图像、视频、语音、音乐与视觉生成相关项目', tags: ['ai video generation', 'text to speech', 'ai image generation'], words: ['video', 'image', 'audio', 'speech', 'voice'] },
  { key: 'llm', label: '模型与基建', description: '大模型推理、RAG、评测、向量库与本地部署', tags: ['rag', 'llm gateway', 'local llm'], words: ['llm', 'rag', 'vector', 'inference', '大模型'] },
  { key: 'skills', label: '技能与资源', description: 'Agent Skill、精选清单、教程与学习资料', tags: ['ai skills', 'curated list', 'learning resources'], words: ['skill', 'awesome', 'tutorial', 'curated', '技能'] },
  { key: 'coding', label: 'AI 编程', description: '编码助手、代码审查与开发工作流工具', tags: ['ai coding assistant'], words: ['copilot', 'coding assistant', 'claude code', 'code review'] },
  { key: 'agent', label: 'AI 智能体', description: 'Agent 框架、MCP、记忆与自动化编排', tags: ['ai agent', 'mcp', 'ai workflow'], words: ['agent', 'mcp', 'workflow', '智能体'] },
  { key: 'automation', label: '爬虫与自动化', description: '网页抓取、浏览器自动化、下载与代理', tags: ['web scraping', 'browser automation'], words: ['scrap', 'crawl', 'browser', 'downloader'] },
  { key: 'engineering', label: '工程与 Web', description: 'UI 组件、自托管服务、运维与基础设施', tags: ['ui components', 'self-hosted'], words: ['dashboard', 'monitoring', 'component', 'self-hosted'] },
  { key: 'game', label: '游戏与模拟', description: '游戏引擎、模拟器与机器人项目', tags: ['game engine', 'emulator'], words: ['game', 'emulator', 'simulator'] },
]

/** 浏览器预览用星图数据：把样例仓库池按主题分组，生产构建不会打包这段。 */
export function previewTrendAtlas(): TrendAtlas {
  const seen = new Set<string>()
  const repos: TrendAtlasRepo[] = []
  for (const source of Object.keys(SOURCE_LABELS)) {
    for (const item of buildItems(source)) {
      if (seen.has(item.repo)) continue
      seen.add(item.repo)
      const text = `${item.repo} ${item.description} ${item.description_zh} ${item.problem_solved_zh}`.toLowerCase()
      const topic = ATLAS_PREVIEW_TOPICS.find(
        (t) => t.tags.some((tag) => item.tags.some((it) => it.toLowerCase() === tag)) || t.words.some((w) => text.includes(w)),
      )?.key ?? 'other'
      repos.push({
        repo: item.repo,
        repo_url: item.repo_url,
        stars: item.stars,
        language: item.language,
        topic,
        description: item.description,
        description_zh: `${item.description_zh}${item.problem_solved_zh ? '；' + item.problem_solved_zh : ''}`,
        tags: item.tags,
        sources: [source],
        best_rank: item.rank,
        times_listed: item.times_listed,
        first_seen_at: item.first_seen_date,
        last_seen_at: item.last_seen_date,
      })
    }
  }
  repos.sort((a, b) => b.stars - a.stars)
  const topics = [...ATLAS_PREVIEW_TOPICS.map(({ key, label, description }) => ({ key, label, description })), { key: 'other', label: '其他', description: '暂未归入上述主题的项目' }]
    .map((t) => ({ ...t, count: repos.filter((r) => r.topic === t.key).length }))
  return {
    generated_at: `${shift(0)} 08:12:40`,
    latest_date: shift(0),
    total: repos.length,
    topics,
    repos,
  }
}

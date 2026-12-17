/**
 * 浏览器预览（npm run dev，非 Wails 运行时）下的笔记样例数据与内存服务。
 *
 * 与 internal/note/service.go 接口语义保持一致：支持检索、标签过滤、新建、保存、
 * 软删除进回收站、恢复、彻底删除与粘贴图片预览（data URL 兜底）。
 */
import type { Note, NoteListOptions, NoteSummary } from '@/types/notes'

const DAY = 86400
const nowSec = (): number => Math.floor(Date.now() / 1000)

function makeExcerpt(body: string): string {
  const lines = body.replace(/\r/g, '').split('\n')
  const parts: string[] = []
  for (const raw of lines) {
    const line = raw.trim()
    if (!line || line.startsWith('```') || line.startsWith('![')) continue
    const clean = line
      .replace(/^[#>*\-+\s]+/, '')
      .replace(/^\[!(NOTE|TIP|IMPORTANT|WARNING)\]\s*/i, '')
      .replace(/\[[ xX]\]\s*/, '')
      .trim()
    if (!clean) continue
    parts.push(clean)
    if (parts.join(' ').length >= 110) break
  }
  const merged = parts.join(' ')
  return merged.length > 110 ? `${merged.slice(0, 110)}…` : merged
}

let seq = 100
let store: Note[] = [
  {
    id: 1,
    title: '工作台笔记体验升级方案',
    tags: ['设计', '架构', '工作台'],
    createdAt: nowSec() - 3 * 3600,
    updatedAt: nowSec() - 18 * 60,
    deletedAt: 0,
    body: `# 目标与原则

> [!NOTE]
> 保持 Markdown 纯文本落盘与可移植性（ADR-0007），同时提供接近 Notion 的沉浸写作、斜杠命令与清爽文档阅读质感。

## 本期清单

- [x] 取消表单式标题输入框，改用无边框大字号文档纸面
- [x] 新增 \`/\` 斜杠命令面板与选中文字浮出格式条
- [ ] 阅读与分屏视图支持直接勾选待办复选框
- [ ] 左侧页面树按今天 / 近 7 天 / 近 30 天 / 更早自动分层

## 常用键盘快捷键

| 操作 | 快捷键 | 说明 |
| --- | --- | --- |
| 斜杠命令 | \`/\` | 行首或空格后输入快速插入块 |
| 粗体 / 斜体 | \`Ctrl+B\` / \`Ctrl+I\` | 包裹或取消选中文本格式 |
| 行内代码 | \`Ctrl+E\` | 快速标记代码片段 |
| 立即保存 | \`Ctrl+S\` | 触发即时落盘 |

## 代码块示例

\`\`\`ts
export function toggleChecklist(body: string, line: number): string {
  return body.replace(/^(- \\[)([ x])(\\])/m, (_, a, m, b) => \`\${a}\${m === ' ' ? 'x' : ' '}\${b}\`)
}
\`\`\`

### 下一步关注

> [!TIP]
> 随时可在右上角切换「编辑 / 分屏 / 阅读」三种视角，并可开启「宽屏」或「目录」侧栏。
`,
  },
  {
    id: 2,
    title: '本地大模型部署踩坑记录（MiniMax / Qwen）',
    tags: ['AI', '部署'],
    createdAt: nowSec() - 2 * DAY,
    updatedAt: nowSec() - 4 * 3600,
    deletedAt: 0,
    body: `## 显存与量化配置

> [!WARNING]
> 16GB 显存下同时开 KV Cache 与上下文 32K 容易触发 OOM，建议优先开启 Q4_K_M 并限制 batch size。

- 检查 CUDA 驱动版本与运行时是否匹配
- 预留 1.5 GB 显存给桌面合成器与浏览器 WebView2

\`\`\`bash
llama-server -m model-Q4_K_M.gguf --ctx-size 16384 --flash-attn on
\`\`\`
`,
  },
  {
    id: 3,
    title: '周会纪要 · 性能与交互节奏复盘',
    tags: ['会议', '复盘'],
    createdAt: nowSec() - 5 * DAY,
    updatedAt: nowSec() - 3 * DAY,
    deletedAt: 0,
    body: `## 结论摘要

1. 仪表盘首屏信息密度已稳定，重点模块无需额外弹窗。
2. 列表页统一避免大面积毛玻璃，改用清晰的表面明度层级。

## 行动项

- [x] 验证 Windows WebView2 容器查询兼容性
- [ ] 整理新功能快捷键提示卡
`,
  },
  {
    id: 4,
    title: '《设计心理学》核心摘录',
    tags: ['阅读', '想法'],
    createdAt: nowSec() - 22 * DAY,
    updatedAt: nowSec() - 15 * DAY,
    deletedAt: 0,
    body: `## 可供性（Affordance）与意符（Signifier）

好的界面不需要长篇说明书：元素本身的形态、层级与反馈就会自然告诉用户「这里可以点、这里正在响应」。

> 清晰的空间分区比堆叠更多按钮更能降低认知负荷。
`,
  },
  {
    id: 5,
    title: '早期架构草稿（归档参考）',
    tags: ['架构'],
    createdAt: nowSec() - 48 * DAY,
    updatedAt: nowSec() - 42 * DAY,
    deletedAt: 0,
    body: `## SQLite 共享连接约定

所有业务模块共用同一工作台库连接，避免多库锁竞争与路径分散。
`,
  },
]

const assetDataUrls = new Map<string, string>()

function toSummary(n: Note): NoteSummary {
  return {
    id: n.id,
    title: n.title,
    tags: [...n.tags],
    excerpt: makeExcerpt(n.body),
    createdAt: n.createdAt,
    updatedAt: n.updatedAt,
    deletedAt: n.deletedAt,
  }
}

export const previewNotesService = {
  list(opt: NoteListOptions = {}): NoteSummary[] {
    const includeDeleted = Boolean(opt.includeDeleted)
    const query = (opt.query ?? '').trim().toLowerCase()
    const tag = (opt.tag ?? '').trim()
    return store
      .filter((n) => (includeDeleted ? n.deletedAt > 0 : n.deletedAt === 0))
      .filter((n) => !tag || n.tags.includes(tag))
      .filter((n) => !query || n.title.toLowerCase().includes(query) || n.body.toLowerCase().includes(query))
      .sort((a, b) => b.updatedAt - a.updatedAt)
      .map(toSummary)
  },

  get(id: number): Note {
    const found = store.find((n) => n.id === id && n.deletedAt === 0)
    if (!found) throw new Error('笔记不存在')
    return { ...found, tags: [...found.tags] }
  },

  create(title = ''): Note {
    const now = nowSec()
    const created: Note = {
      id: ++seq,
      title: title.trim() || '无标题笔记',
      body: '',
      tags: [],
      createdAt: now,
      updatedAt: now,
      deletedAt: 0,
    }
    store.unshift(created)
    return { ...created, tags: [] }
  },

  update(id: number, title: string, body: string, tags: string[]): void {
    const found = store.find((n) => n.id === id && n.deletedAt === 0)
    if (!found) throw new Error('笔记不存在')
    found.title = title.trim() || '无标题笔记'
    found.body = body
    found.tags = Array.from(new Set(tags.map((t) => t.trim()).filter(Boolean)))
    found.updatedAt = nowSec()
  },

  remove(id: number): void {
    const found = store.find((n) => n.id === id && n.deletedAt === 0)
    if (found) {
      const now = nowSec()
      found.deletedAt = now
      found.updatedAt = now
    }
  },

  restore(id: number): void {
    const found = store.find((n) => n.id === id && n.deletedAt > 0)
    if (!found) throw new Error('笔记不存在')
    found.deletedAt = 0
    found.updatedAt = nowSec()
  },

  purge(id: number): void {
    const before = store.length
    store = store.filter((n) => n.id !== id)
    if (store.length === before) throw new Error('笔记不存在')
  },

  saveAsset(dataBase64: string, ext: string): string {
    const cleanExt = ext.toLowerCase().replace(/^\./, '') || 'png'
    const ref = `assets/preview-${Date.now().toString(16)}.${cleanExt}`
    const mime = cleanExt === 'jpg' || cleanExt === 'jpeg' ? 'image/jpeg' : `image/${cleanExt}`
    assetDataUrls.set(ref, `data:${mime};base64,${dataBase64}`)
    return ref
  },

  resolvePreviewAssets(html: string): string {
    let out = html
    for (const [ref, dataUrl] of assetDataUrls.entries()) {
      out = out.replaceAll(ref, dataUrl)
    }
    return out
  },
}

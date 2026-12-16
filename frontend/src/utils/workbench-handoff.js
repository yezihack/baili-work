/**
 * 工作台跨模块流转与命令面板纯工具函数（供前端视图与 Node 单测共用）。
 */

import { categoryMeta, safeNewsUrl } from './ainews.js'

/**
 * 将单条 AI 资讯格式化为新建笔记所需的标题、Markdown 正文与标签。
 */
export function buildNoteFromAINews(item) {
  const title = (item?.title || '').trim() || 'AI 资讯摘录'
  const cat = categoryMeta(item?.category).label
  const tags = ['AI新闻']
  if (cat && cat !== '未分类') tags.push(cat)

  const lines = []
  const meta = []
  if (item?.source?.name) meta.push(`来源：${item.source.name}`)
  if (item?.publishedAt || item?.discoveredAt) meta.push(`时间：${item.publishedAt || item.discoveredAt}`)
  if (meta.length) lines.push(`> ${meta.join(' · ')}`)

  if (item?.summary) {
    lines.push('', '## 摘要', '', item.summary.trim())
  }
  if (item?.reason) {
    lines.push('', '## 推荐理由', '', item.reason.trim())
  }

  const orig = safeNewsUrl(item?.links?.original)
  const aihot = safeNewsUrl(item?.links?.aihot)
  if (orig || aihot) {
    lines.push('', '## 参考链接', '')
    if (orig) lines.push(`- 原文：${orig}`)
    if (aihot) lines.push(`- AIHOT：${aihot}`)
  }

  return { title, body: lines.join('\n').trim(), tags }
}

/**
 * 将 AI 热点事件（含可选 AI 综述）格式化为 Markdown 笔记。
 */
export function buildNoteFromAIStory(story) {
  const title = (story?.title || '').trim() || 'AI 热点事件'
  const tags = ['AI新闻', '热点事件']
  const lines = []
  if (story?.sourceCount || story?.reportCount) {
    lines.push(`> 覆盖信源：${story.sourceCount || 0} 家 · 报道数：${story.reportCount || 0} 篇`)
  }
  if (story?.digest) {
    lines.push('', '## AI 事件综述', '', story.digest.trim())
  }
  const aihot = safeNewsUrl(story?.links?.aihot || story?.links?.story)
  const orig = safeNewsUrl(story?.links?.original)
  if (orig || aihot) {
    lines.push('', '## 参考链接', '')
    if (orig) lines.push(`- 原文：${orig}`)
    if (aihot) lines.push(`- AIHOT 专题：${aihot}`)
  }
  return { title, body: lines.join('\n').trim(), tags }
}

/**
 * 将 GitHub 榜单仓库条目格式化为 Markdown 笔记。
 */
export function buildNoteFromTrendRepo(item) {
  const repo = (item?.repo || '').trim() || 'GitHub 项目'
  const tags = ['GitHub']
  if (item?.language) tags.push(String(item.language).trim())

  const url = safeNewsUrl(item?.repo_url) || (item?.repo ? `https://github.com/${item.repo}` : '')
  const lines = []
  const meta = []
  if (item?.language) meta.push(`语言：${item.language}`)
  if (item?.stars) meta.push(`Stars：${Number(item.stars).toLocaleString('en-US')}`)
  if (meta.length) lines.push(`> ${meta.join(' · ')}`)

  const desc = (item?.description_zh || item?.description || '').trim()
  if (desc) {
    lines.push('', '## 项目简介', '', desc)
  }
  if (item?.problem_solved_zh) {
    lines.push('', '## 解决了什么', '', String(item.problem_solved_zh).trim())
  }
  if (url) {
    lines.push('', '## 仓库地址', '', `- ${url}`)
  }

  return { title: repo, body: lines.join('\n').trim(), tags }
}

/**
 * 为 AI 资讯或 GitHub 仓库构造待办标题与备注。
 */
export function buildTodoFromLink(prefix, rawTitle, summary, url) {
  const cleanTitle = (rawTitle || '').trim()
  const baseTitle = cleanTitle ? `${prefix}${cleanTitle}` : prefix.trim()
  const title = baseTitle.length > 80 ? `${baseTitle.slice(0, 79)}…` : baseTitle

  const noteParts = []
  if (summary && summary.trim()) noteParts.push(summary.trim())
  const safe = safeNewsUrl(url)
  if (safe) noteParts.push(`链接：${safe}`)
  return { title, note: noteParts.join('\n\n') }
}

/**
 * 解析命令面板中的快速待办指令，如 "todo 买咖啡" 或 "待办：复盘日报"。
 * 命中时返回待办标题，否则返回空串。
 */
export function parseQuickTodoCommand(raw) {
  const s = typeof raw === 'string' ? raw.trim() : ''
  const m = s.match(/^(?:todo|待办)(?:\s*[:：]\s*|\s+)(.+)$/i)
  return m ? m[1].trim() : ''
}

/**
 * 格式化字节体积为人类可读文本（B / KB / MB / GB）。
 */
export function formatBytesHuman(bytes) {
  const n = Number(bytes || 0)
  if (!Number.isFinite(n) || n <= 0) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB']
  let val = n
  let idx = 0
  while (val >= 1024 && idx < units.length - 1) {
    val /= 1024
    idx++
  }
  return idx === 0 ? `${Math.round(val)} B` : `${val.toFixed(val >= 100 ? 0 : 1)} ${units[idx]}`
}

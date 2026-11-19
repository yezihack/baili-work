/**
 * 快速录入的自然语言解析（纯前端规则，不依赖 AI，浏览器预览模式同样可用）。
 *
 * 解析三类片段，解析成功就从标题里摘掉，交给后端对应字段落库：
 *   - 日期 / 时间 → unix 秒 dueAt（只给日期默认 9:00，与「提前 10 分钟提醒」配套）
 *   - #标签      → 标签数组（随标题一起存，见 utils/todo-tags）
 *   - !优先级    → 1 次要 / 2 一般 / 3 重要（!、!!、!!! 或 !次要/!一般/!重要、!低/!中/!高、!1..!3）
 *
 * 解析不出来的内容一律原样留在标题里，不会悄悄丢用户输入。
 */
import type { TodoPriority } from '@/types/todo'

import { extractTags, stripTags } from '@/utils/todo-tags'

export interface ParsedQuickAdd {
  /** 去掉日期时间 / 标签 / 优先级片段后的标题 */
  title: string
  /** 截止时刻（unix 秒）；0 表示没解析出日期或时间 */
  dueAt: number
  /** 给输入框下方看的解析预览，如「明天 15:00」 */
  hint: string
  /** 解析出的标签（不含 #） */
  tags: string[]
  /** 解析出的优先级；null 表示没说，由调用方决定默认值 */
  priority: TodoPriority | null
}

/** 优先级记号的字面量映射：! 越多越高，也支持中文与数字写法 */
const PRIORITY_TOKENS: Record<string, TodoPriority> = {
  '!': 1,
  '!!': 2,
  '!!!': 3,
  '!次要': 1,
  '!一般': 2,
  '!重要': 3,
  '!低': 1,
  '!中': 2,
  '!高': 3,
  '!1': 1,
  '!2': 2,
  '!3': 3,
}

interface PriorityMatch {
  level: TodoPriority
  raw: string
}

/** 只认「独立成词」的感叹号记号，避免吃掉「完成!」这种正常标点 */
function extractPriority(text: string): PriorityMatch | null {
  const m = /(^|\s)(!{1,3}|!\s?(?:次要|一般|重要|低|中|高|[1-3]))(?=\s|$)/u.exec(text)
  if (!m) return null
  const token = m[2].replace(/\s+/g, '')
  const level = PRIORITY_TOKENS[token]
  return level ? { level, raw: m[2] } : null
}

interface TimeMatch {
  hour: number
  minute: number
  raw: string
}

interface DateMatch {
  label: string
  raw: string
  /** 相对今天的天数 */
  dayOffset?: number
  /** 目标周几（0=周日） */
  weekday?: number
  nextWeek?: boolean
  /** 绝对日期 */
  year?: number
  month?: number
  day?: number
}

const WEEKDAY: Record<string, number> = {
  一: 1, 二: 2, 三: 3, 四: 4, 五: 5, 六: 6, 日: 0, 天: 0,
  '1': 1, '2': 2, '3': 3, '4': 4, '5': 5, '6': 6, '7': 0,
}

function pad(n: number): string {
  return String(n).padStart(2, '0')
}

function extractTime(text: string): TimeMatch | null {
  const colon = /(\d{1,2})\s*[:：]\s*(\d{2})/.exec(text)
  if (colon) {
    const hour = Number(colon[1])
    const minute = Number(colon[2])
    if (hour < 24 && minute < 60) {
      return { hour, minute, raw: colon[0] }
    }
  }
  const chinese = /(上午|下午|晚上|中午|早上|早晨|凌晨)?\s*(\d{1,2})\s*点\s*(半|\d{1,2}\s*分?)?/.exec(text)
  if (chinese) {
    const period = chinese[1] ?? ''
    let hour = Number(chinese[2])
    const tail = chinese[3] ?? ''
    let minute = 0
    if (tail.includes('半')) {
      minute = 30
    } else {
      const mins = /\d{1,2}/.exec(tail)
      if (mins) minute = Number(mins[0])
    }
    if ((period === '下午' || period === '晚上' || period === '中午') && hour < 12) {
      hour += 12
    }
    if (hour < 24 && minute < 60) {
      return { hour, minute, raw: chinese[0] }
    }
  }
  return null
}

function extractDate(text: string): DateMatch | null {
  const absolute = /(\d{4})\s*[-/.]\s*(\d{1,2})\s*[-/.]\s*(\d{1,2})/.exec(text)
  if (absolute) {
    return {
      label: `${absolute[2]}月${absolute[3]}日`,
      raw: absolute[0],
      year: Number(absolute[1]),
      month: Number(absolute[2]),
      day: Number(absolute[3]),
    }
  }
  const monthDay = /(\d{1,2})\s*月\s*(\d{1,2})\s*[日号]/.exec(text)
  if (monthDay) {
    return {
      label: `${monthDay[1]}月${monthDay[2]}日`,
      raw: monthDay[0],
      month: Number(monthDay[1]),
      day: Number(monthDay[2]),
    }
  }
  const slash = /(\d{1,2})\s*[/]\s*(\d{1,2})/.exec(text)
  if (slash) {
    return {
      label: `${slash[1]}月${slash[2]}日`,
      raw: slash[0],
      month: Number(slash[1]),
      day: Number(slash[2]),
    }
  }
  const relative = /(大后天|后天|明天|明日|今天|今日)/.exec(text)
  if (relative) {
    const offsets: Record<string, number> = { 今天: 0, 今日: 0, 明天: 1, 明日: 1, 后天: 2, 大后天: 3 }
    return { label: relative[1], raw: relative[0], dayOffset: offsets[relative[1]] ?? 0 }
  }
  const daysLater = /(\d+)\s*天[后之]?后/.exec(text)
  if (daysLater) {
    return { label: `${daysLater[1]}天后`, raw: daysLater[0], dayOffset: Number(daysLater[1]) }
  }
  const weekday = /(下|本|这)?\s*(?:周|星期)\s*([一二三四五六日天1-7])/.exec(text)
  if (weekday) {
    const target = WEEKDAY[weekday[2]]
    if (target !== undefined) {
      return {
        label: `${weekday[1] ?? ''}周${weekday[2]}`,
        raw: weekday[0],
        weekday: target,
        nextWeek: weekday[1] === '下',
      }
    }
  }
  return null
}

function buildDue(
  now: Date,
  date: DateMatch | null,
  time: TimeMatch | null,
): Date | null {
  // 只给日期没给时刻时，落在当天 23:59:59（自然日语义，与行内「今天/明天」档位一致）；
  // 明确给了时刻（如「下午3点」）才用该时刻。这样「明天」和快捷档位是同一口径，
  // 不再出现 NLP 落 9:00、行内落 23:59 的两种解释。
  const hasTime = time !== null
  const hour = time?.hour ?? 23
  const minute = time?.minute ?? 59
  const second = hasTime ? 0 : 59

  if (!date) {
    // 只给了时刻没给日期：取今天该时刻，已过则顺延到明天
    if (!time) return null
    const d = new Date(now.getFullYear(), now.getMonth(), now.getDate(), hour, minute, 0, 0)
    if (d.getTime() <= now.getTime()) d.setDate(d.getDate() + 1)
    return d
  }

  if (date.year !== undefined && date.month !== undefined && date.day !== undefined) {
    return new Date(date.year, date.month - 1, date.day, hour, minute, second, 0)
  }
  if (date.month !== undefined && date.day !== undefined) {
    let year = now.getFullYear()
    let d = new Date(year, date.month - 1, date.day, hour, minute, second, 0)
    // 「11月20日」若已过去，按明年理解
    if (d.getTime() < new Date(year, now.getMonth(), now.getDate(), 0, 0, 0, 0).getTime()) {
      year += 1
      d = new Date(year, date.month - 1, date.day, hour, minute, second, 0)
    }
    return d
  }
  if (date.dayOffset !== undefined) {
    const d = new Date(now.getFullYear(), now.getMonth(), now.getDate(), hour, minute, second, 0)
    d.setDate(d.getDate() + date.dayOffset)
    return d
  }
  if (date.weekday !== undefined) {
    const d = new Date(now.getFullYear(), now.getMonth(), now.getDate(), hour, minute, second, 0)
    let delta = (date.weekday - d.getDay() + 7) % 7
    if (date.nextWeek) {
      delta += 7
    } else if (delta === 0 && d.getTime() <= now.getTime()) {
      delta = 7
    }
    d.setDate(d.getDate() + delta)
    return d
  }
  return null
}

/** 解析快速录入文本；解析失败的部分原样留在标题里。 */
export function parseQuickAdd(input: string, now: Date = new Date()): ParsedQuickAdd {
  let text = input.trim()

  const priorityMatch = extractPriority(text)
  if (priorityMatch) text = text.replace(priorityMatch.raw, ' ')

  const tags = extractTags(text)
  if (tags.length) text = stripTags(text)

  const time = extractTime(text)
  if (time) text = text.replace(time.raw, ' ')
  const date = extractDate(text)
  if (date) text = text.replace(date.raw, ' ')

  const due = buildDue(now, date, time)
  const title = text.replace(/\s+/g, ' ').trim()
  const base: ParsedQuickAdd = {
    title,
    dueAt: 0,
    hint: '',
    tags,
    priority: priorityMatch?.level ?? null,
  }
  if (!due) return base

  const dayLabel = date?.label ?? (time ? '下一个该时刻' : '')
  return {
    ...base,
    dueAt: Math.floor(due.getTime() / 1000),
    hint: `${dayLabel} ${pad(due.getHours())}:${pad(due.getMinutes())}`.trim(),
  }
}

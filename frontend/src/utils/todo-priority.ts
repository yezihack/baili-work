/**
 * TODO 优先级展示元数据。
 *
 * 三档按重要性命名，颜色沿用项目强调色的 CSS 变量（--ac-*），
 * 明暗主题下自动切换深浅，卡片的底色/边框/文字都走同一色系。
 *
 *   重要（3）紫 —— 最高，必须优先推进
 *   一般（2）金 —— 次之，排期推进
 *   次要（1）青 —— 日常累积（新增任务默认落在这里）
 *
 * 注意：Tailwind 需要能在源码里看到完整类名，所以这里全部写成字面量，
 * 不要用字符串拼接拼出类名，否则会被 purge 掉。
 */
import { t } from '@/i18n'
import type { TodoPriority } from '@/types/todo'

export interface TodoPriorityMeta {
  /** 数值（1..3） */
  value: TodoPriority
  /** 档位名（重要 / 一般 / 次要） */
  label: string
  /** 优先级档位 */
  rank: string
  /** 一句话说明 */
  hint: string
  /** 强调文字色 */
  text: string
  /** 圆点 / 色条 */
  dot: string
  /** 左侧色条 */
  bar: string
  /** 卡片底 + 边框 + hover */
  card: string
  /** 卡片 hover 时的描边强化 */
  cardHover: string
  /** 列头 / 面板的淡色底 */
  header: string
  /** 选中态（切换器） */
  active: string
  /** 未选中态 */
  idle: string
}

type PriorityStyle = Omit<TodoPriorityMeta, 'label' | 'rank' | 'hint'>

/** 从高到低排列，看板列顺序即此顺序 */
const PRIORITY_STYLES: readonly PriorityStyle[] = [
  {
    value: 3,
    text: 'text-violet-300',
    dot: 'bg-violet-300',
    bar: 'bg-violet-300/70',
    card: 'border-violet-300/25 bg-violet-300/[0.06]',
    cardHover: 'hover:border-violet-300/45 hover:bg-violet-300/[0.11]',
    header: 'bg-violet-300/[0.07]',
    active: 'bg-violet-300/20 text-violet-300 ring-1 ring-violet-300/45',
    idle: 'text-c-placeholder hover:bg-c-fill hover:text-c-secondary',
  },
  {
    value: 2,
    text: 'text-amber-300',
    dot: 'bg-amber-300',
    bar: 'bg-amber-300/70',
    card: 'border-amber-300/25 bg-amber-300/[0.06]',
    cardHover: 'hover:border-amber-300/45 hover:bg-amber-300/[0.11]',
    header: 'bg-amber-300/[0.07]',
    active: 'bg-amber-300/20 text-amber-300 ring-1 ring-amber-300/45',
    idle: 'text-c-placeholder hover:bg-c-fill hover:text-c-secondary',
  },
  {
    value: 1,
    text: 'text-emerald-300',
    dot: 'bg-emerald-300',
    bar: 'bg-emerald-300/70',
    card: 'border-emerald-300/25 bg-emerald-300/[0.06]',
    cardHover: 'hover:border-emerald-300/45 hover:bg-emerald-300/[0.11]',
    header: 'bg-emerald-300/[0.07]',
    active: 'bg-emerald-300/20 text-emerald-300 ring-1 ring-emerald-300/45',
    idle: 'text-c-placeholder hover:bg-c-fill hover:text-c-secondary',
  },
]

function localizePriority(style: PriorityStyle): TodoPriorityMeta {
  return {
    ...style,
    label: t(`todo.priority.${style.value}.label`),
    rank: t(`todo.priority.${style.value}.rank`),
    hint: t(`todo.priority.${style.value}.hint`),
  }
}

/** 兼容旧引用：通过 getter 实时返回当前语言文案 */
export const TODO_PRIORITIES: TodoPriorityMeta[] = PRIORITY_STYLES.map((style) => ({
  ...style,
  get label() {
    return t(`todo.priority.${style.value}.label`)
  },
  get rank() {
    return t(`todo.priority.${style.value}.rank`)
  },
  get hint() {
    return t(`todo.priority.${style.value}.hint`)
  },
}))

/** 响应式获取按高到低排序的优先级元数据列表 */
export function getTodoPriorities(): TodoPriorityMeta[] {
  return PRIORITY_STYLES.map(localizePriority)
}

/** 新增任务的默认优先级（与后端 default 一致） */
export const DEFAULT_PRIORITY: TodoPriority = 1

/** 按数值取元数据；越界/缺失一律回落到最低优先级，保证卡片一定有配色 */
export function priorityMeta(value: number | undefined | null): TodoPriorityMeta {
  const style =
    PRIORITY_STYLES.find((p) => p.value === value) ?? PRIORITY_STYLES[PRIORITY_STYLES.length - 1]
  return localizePriority(style)
}

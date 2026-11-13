import { computed, type ComputedRef } from 'vue'

import { useThemeStore } from '@/stores/theme'

/**
 * 图表（ECharts / Canvas）配色。
 *
 * 图表画在 canvas 上，读不到 CSS 变量，因此这里按明暗两套字面量各维护一份，
 * 并由主题 store 的 resolved 驱动切换。暗色值与改造前完全一致（观感不变），
 * 亮色值取深一档，保证白底上的坐标轴、标签、提示框都有足够对比度。
 */
export interface ChartColors {
  /** 分类色板：品牌琥珀 / 天蓝 / 青 / 紫 / 玫红 / 翠绿 … */
  palette: string[]
  /** 系列色（具名） */
  brand: string
  sky: string
  cyan: string
  violet: string
  rose: string
  emerald: string
  amber: string
  blue: string
  purple: string
  pink: string
  green: string
  yellow: string
  orange: string
  danger: string
  /** 轴标签 / 次要文字 */
  label: string
  /** 主要文字 */
  text: string
  /** 强调文字 */
  strong: string
  /** 次级标题文字 */
  textSecondary: string
  /** 坐标轴线 */
  axis: string
  /** 分割线 */
  split: string
  /** 坐标轴阴影块 */
  axisShadow: string
  /** 明显分割线 */
  splitStrong: string
  /** 淡边框 */
  borderSoft: string
  /** 网格线（自绘 canvas） */
  grid: string
  /** 明显网格线（自绘 canvas） */
  gridStrong: string
  /** 淡标签（自绘 canvas） */
  labelFaint: string
  /** 卡片底色（饼图描边用，模拟「切片间隙」） */
  surface: string
  /** 次级底色（图表所在面板） */
  surface2: string
  /** 空闲 / 未使用占比 */
  idle: string
  /** 空闲（更深一档） */
  idleDeep: string
  /** 空闲（浅一档） */
  idleSoft: string
  /** 其它分类 */
  other: string
  /** 日历热力图色阶 */
  heat: string[]
  tooltip: {
    backgroundColor: string
    borderColor: string
    borderWidth: number
    padding: [number, number]
    textStyle: { color: string; fontSize: number }
    extraCssText: string
  }
}

const DARK: ChartColors = {
  palette: [
    '#f5a524', '#7dd3fc', '#67e8f9', '#a78bfa', '#fb7185',
    '#34d399', '#f9b75c', '#60a5fa', '#c084fc', '#f472b6',
    '#4ade80', '#fbbf24',
  ],
  brand: '#f5a524',
  sky: '#7dd3fc',
  cyan: '#67e8f9',
  violet: '#a78bfa',
  rose: '#fb7185',
  emerald: '#34d399',
  amber: '#f9b75c',
  blue: '#60a5fa',
  purple: '#c084fc',
  pink: '#f472b6',
  green: '#4ade80',
  yellow: '#fbbf24',
  orange: '#fb923c',
  danger: '#f87171',
  label: '#94a3b8',
  text: '#e2e8f0',
  strong: '#f1f5f9',
  textSecondary: '#c2ccd9',
  axis: 'rgba(255,255,255,0.10)',
  split: 'rgba(255,255,255,0.06)',
  axisShadow: 'rgba(255,255,255,0.04)',
  splitStrong: 'rgba(255,255,255,0.28)',
  borderSoft: 'rgba(255,255,255,0.05)',
  grid: 'rgba(255,255,255,0.055)',
  gridStrong: 'rgba(255,255,255,0.22)',
  labelFaint: 'rgba(148,163,184,0.55)',
  surface: '#0c1018',
  surface2: '#111722',
  idle: '#2a3648',
  idleDeep: '#243044',
  idleSoft: '#1c2533',
  other: '#64748b',
  heat: ['#141b26', '#3d2c14', '#7c4a12', '#c47f16', '#f5a524', '#fde3bf'],
  tooltip: {
    backgroundColor: '#161e2b',
    borderColor: 'rgba(255,255,255,0.14)',
    borderWidth: 1,
    padding: [8, 10],
    textStyle: { color: '#e2e8f0', fontSize: 11 },
    extraCssText: 'box-shadow:0 10px 30px rgba(0,0,0,.55);border-radius:8px;',
  },
}

const LIGHT: ChartColors = {
  palette: [
    '#d97706', '#0284c7', '#0891b2', '#7c3aed', '#e11d48',
    '#059669', '#ca8a04', '#2563eb', '#9333ea', '#db2777',
    '#16a34a', '#ca8a04',
  ],
  brand: '#d97706',
  sky: '#0284c7',
  cyan: '#0891b2',
  violet: '#7c3aed',
  rose: '#e11d48',
  emerald: '#059669',
  amber: '#ca8a04',
  blue: '#2563eb',
  purple: '#9333ea',
  pink: '#db2777',
  green: '#16a34a',
  yellow: '#ca8a04',
  orange: '#ea580c',
  danger: '#dc2626',
  label: '#5b6b7e',
  text: '#1e293b',
  strong: '#0f172a',
  textSecondary: '#334155',
  axis: 'rgba(15,23,42,0.14)',
  split: 'rgba(15,23,42,0.08)',
  axisShadow: 'rgba(15,23,42,0.05)',
  splitStrong: 'rgba(15,23,42,0.22)',
  borderSoft: 'rgba(15,23,42,0.08)',
  grid: 'rgba(15,23,42,0.07)',
  gridStrong: 'rgba(15,23,42,0.16)',
  labelFaint: 'rgba(91,107,126,0.7)',
  surface: '#ffffff',
  surface2: '#f8fafc',
  idle: '#e2e8f0',
  idleDeep: '#cbd5e1',
  idleSoft: '#dbe3ec',
  other: '#94a3b8',
  heat: ['#f1f5f9', '#fde68a', '#fbbf24', '#f59e0b', '#d97706', '#b45309'],
  tooltip: {
    backgroundColor: '#ffffff',
    borderColor: 'rgba(15,23,42,0.14)',
    borderWidth: 1,
    padding: [8, 10],
    textStyle: { color: '#1e293b', fontSize: 11 },
    extraCssText: 'box-shadow:0 10px 30px rgba(15,23,42,.14);border-radius:8px;',
  },
}

/**
 * 当前主题下的图表配色（响应式）。在组件里调用即可，
 * 主题切换后依赖它的 computed 会重新计算，EChart 随之重绘。
 */
export function useChartColors(): ComputedRef<ChartColors> {
  const theme = useThemeStore()
  return computed(() => (theme.resolved === 'dark' ? DARK : LIGHT))
}

/**
 * 给颜色加透明度。ECharts 的渐变需要 rgba，
 * 而主题色板给的是十六进制，故统一在此转换。
 */
export function withAlpha(color: string, alpha: number): string {
  const h = color.replace('#', '')
  const full = h.length === 3 ? h.replace(/(.)/g, '$1$1') : h
  const n = Number.parseInt(full, 16)
  return `rgba(${(n >> 16) & 255},${(n >> 8) & 255},${n & 255},${alpha})`
}

import { computed, type ComputedRef } from 'vue'

import { useThemeStore } from '@/stores/theme'

/**
 * 图表（ECharts / Canvas）精密工坊配色：与中性炭灰 / 纯白纸感 + 克制琥珀金令牌一一对齐。
 */
export interface ChartColors {
  palette: string[]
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
  label: string
  text: string
  strong: string
  textSecondary: string
  axis: string
  split: string
  axisShadow: string
  splitStrong: string
  borderSoft: string
  grid: string
  gridStrong: string
  labelFaint: string
  surface: string
  surface2: string
  idle: string
  idleDeep: string
  idleSoft: string
  other: string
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
    '#f0a32a', '#60a5fa', '#38bdf8', '#a78bfa', '#f0556b',
    '#34d399', '#f7b95c', '#818cf8', '#c084fc', '#f472b6',
    '#4ade80', '#fbbf24',
  ],
  brand: '#f0a32a',
  sky: '#7dd3fc',
  cyan: '#67e8f9',
  violet: '#a78bfa',
  rose: '#f0556b',
  emerald: '#34d399',
  amber: '#f7b95c',
  blue: '#60a5fa',
  purple: '#c084fc',
  pink: '#f472b6',
  green: '#4ade80',
  yellow: '#fbbf24',
  orange: '#fb923c',
  danger: '#f0556b',
  label: '#828a99',
  text: '#e4e6eb',
  strong: '#f5f6f8',
  textSecondary: '#b6bcc8',
  axis: 'rgba(255,255,255,0.09)',
  split: 'rgba(255,255,255,0.055)',
  axisShadow: 'rgba(255,255,255,0.035)',
  splitStrong: 'rgba(255,255,255,0.22)',
  borderSoft: 'rgba(255,255,255,0.06)',
  grid: 'rgba(255,255,255,0.05)',
  gridStrong: 'rgba(255,255,255,0.20)',
  labelFaint: 'rgba(130,138,153,0.58)',
  surface: '#111216',
  surface2: '#16181d',
  idle: '#282d37',
  idleDeep: '#21252e',
  idleSoft: '#1c1f26',
  other: '#5c6370',
  heat: ['#181b21', '#3d2c14', '#7a4b13', '#bc7a19', '#f0a32a', '#fde3bf'],
  tooltip: {
    backgroundColor: '#21252e',
    borderColor: 'rgba(255,255,255,0.14)',
    borderWidth: 1,
    padding: [8, 10],
    textStyle: { color: '#e4e6eb', fontSize: 11 },
    extraCssText: 'box-shadow:0 12px 32px rgba(0,0,0,.55);border-radius:8px;',
  },
}

const LIGHT: ChartColors = {
  palette: [
    '#d97706', '#0284c7', '#0891b2', '#7c3aed', '#dc2626',
    '#15803d', '#c27803', '#2563eb', '#9333ea', '#db2777',
    '#16a34a', '#b45309',
  ],
  brand: '#d97706',
  sky: '#0284c7',
  cyan: '#0891b2',
  violet: '#7c3aed',
  rose: '#dc2626',
  emerald: '#15803d',
  amber: '#c27803',
  blue: '#2563eb',
  purple: '#9333ea',
  pink: '#db2777',
  green: '#16a34a',
  yellow: '#b45309',
  orange: '#ea580c',
  danger: '#dc2626',
  label: '#697385',
  text: '#1f2329',
  strong: '#0d1015',
  textSecondary: '#47505e',
  axis: 'rgba(17,24,39,0.11)',
  split: 'rgba(17,24,39,0.065)',
  axisShadow: 'rgba(17,24,39,0.04)',
  splitStrong: 'rgba(17,24,39,0.20)',
  borderSoft: 'rgba(17,24,39,0.07)',
  grid: 'rgba(17,24,39,0.06)',
  gridStrong: 'rgba(17,24,39,0.16)',
  labelFaint: 'rgba(105,115,133,0.68)',
  surface: '#fbfbfc',
  surface2: '#ffffff',
  idle: '#e5e7eb',
  idleDeep: '#d1d5db',
  idleSoft: '#f1f2f5',
  other: '#97a0b0',
  heat: ['#f1f2f5', '#fde68a', '#fbbf24', '#f59e0b', '#d97706', '#b45309'],
  tooltip: {
    backgroundColor: '#ffffff',
    borderColor: 'rgba(17,24,39,0.12)',
    borderWidth: 1,
    padding: [8, 10],
    textStyle: { color: '#1f2329', fontSize: 11 },
    extraCssText: 'box-shadow:0 8px 24px rgba(15,23,42,.12);border-radius:8px;',
  },
}

export function useChartColors(): ComputedRef<ChartColors> {
  const theme = useThemeStore()
  return computed(() => (theme.resolved === 'dark' ? DARK : LIGHT))
}

export function withAlpha(color: string, alpha: number): string {
  const h = color.replace('#', '')
  const full = h.length === 3 ? h.replace(/(.)/g, '$1$1') : h
  const n = Number.parseInt(full, 16)
  return `rgba(${(n >> 16) & 255},${(n >> 8) & 255},${n & 255},${alpha})`
}

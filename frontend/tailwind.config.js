/** @type {import('tailwindcss').Config} */

const accentScale = (prefix, shades) =>
  Object.fromEntries(shades.map((s) => [s, `rgb(var(--ac-${prefix}-${s}) / <alpha-value>)`]))

export default {
  content: ['./index.html', './src/**/*.{vue,js,ts,jsx,tsx}'],
  darkMode: 'class',
  theme: {
    extend: {
      colors: {
        brand: {
          ...accentScale('brand', [50, 100, 200, 300, 400, 500]),
          600: '#c27803',
          700: '#9a5b08',
          800: '#78450a',
          900: '#5e360a',
        },
        amber: accentScale('amber', [300, 400, 500]),
        rose: accentScale('rose', [300, 400, 500]),
        emerald: accentScale('emerald', [300, 400, 500]),
        sky: accentScale('sky', [300]),
        violet: accentScale('violet', [300]),
        // 兼容旧类名：中性炭灰层级
        shell: {
          950: '#0c0d10',
          900: '#111216',
          850: '#16181d',
          800: '#1c1f26',
          700: '#21252e',
          600: '#2a303c',
        },
        // 主题语义令牌（全站统一使用 c-*）
        c: {
          bg: 'var(--c-bg)',
          surface: 'var(--c-surface)',
          'surface-2': 'var(--c-surface-2)',
          'surface-3': 'var(--c-surface-3)',
          elevated: 'var(--c-elevated)',
          border: 'var(--c-border)',
          'border-soft': 'var(--c-border-soft)',
          'border-strong': 'var(--c-border-strong)',
          text: 'var(--c-text)',
          strong: 'var(--c-strong)',
          secondary: 'var(--c-secondary)',
          muted: 'var(--c-muted)',
          placeholder: 'var(--c-placeholder)',
          divider: 'var(--c-divider)',
          fill: 'var(--c-fill)',
          'fill-faint': 'var(--c-fill-faint)',
          hover: 'var(--c-hover)',
          success: 'var(--c-success)',
          danger: 'var(--c-danger)',
          warning: 'var(--c-warning)',
        },
      },
      fontFamily: {
        display: [
          'Segoe UI Variable',
          'Segoe UI',
          'PingFang SC',
          'Microsoft YaHei UI',
          'Hiragino Sans GB',
          'system-ui',
          '-apple-system',
          'sans-serif',
        ],
        sans: [
          'Segoe UI Variable',
          'Segoe UI',
          'PingFang SC',
          'Microsoft YaHei UI',
          'Hiragino Sans GB',
          'system-ui',
          '-apple-system',
          'sans-serif',
        ],
        mono: [
          'Cascadia Mono',
          'JetBrains Mono',
          'SFMono-Regular',
          'Consolas',
          'Liberation Mono',
          'ui-monospace',
          'monospace',
        ],
      },
      boxShadow: {
        card: 'var(--c-shadow-card)',
        panel: 'var(--c-shadow-panel)',
        glow: 'var(--c-shadow-glow)',
      },
    },
  },
  plugins: [],
}

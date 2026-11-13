/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{vue,js,ts,jsx,tsx}'],
  darkMode: 'class',
  theme: {
    extend: {
      colors: {
        // 琥珀信号色（品牌强调色）：用于激活态 / 关键指标 / 焦点
        brand: {
          50: '#fef3e2',
          100: '#fde3bf',
          200: '#fbce8e',
          300: '#f9b75c',
          400: '#f7a83a',
          500: '#f5a524',
          600: '#db8c13',
          700: '#b3700f',
          800: '#8a560e',
          900: '#6d440d',
        },
        // 深色外壳 / 面板（冷调炭灰，分层用）；仅作强调色保留，主题令牌统一走 c-*
        shell: {
          950: '#0a0d13',
          900: '#0c1018',
          850: '#111722',
          800: '#161e2b',
          700: '#1c2533',
          600: '#243044',
        },
        // 主题语义令牌：映射 index.css 中的 CSS 变量，明暗双调色板由 :root / html.dark 注入。
        // 全站界面一律使用 c-*，不再写死 bg-shell-* / text-slate-* / border-white-*。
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
        },
      },
      fontFamily: {
        display: ['Sora', 'Manrope', 'system-ui', 'sans-serif'],
        sans: [
          'Manrope',
          'system-ui',
          '-apple-system',
          'Segoe UI',
          'Microsoft YaHei',
          'PingFang SC',
          'Hiragino Sans GB',
          'sans-serif',
        ],
        mono: ['JetBrains Mono', 'Cascadia Code', 'Consolas', 'ui-monospace', 'monospace'],
      },
      boxShadow: {
        card: '0 1px 0 0 rgba(255,255,255,0.04) inset, 0 12px 32px -18px rgba(0,0,0,0.75)',
        panel: '0 1px 0 0 rgba(255,255,255,0.05) inset, 0 20px 56px -28px rgba(0,0,0,0.85)',
        glow: '0 0 0 1px rgba(245,165,36,0.35), 0 0 26px -6px rgba(245,165,36,0.5)',
      },
    },
  },
  plugins: [],
}

/** @type {import('tailwindcss').Config} */

// 强调色走 CSS 变量（RGB 三元组 + <alpha-value>，透明度修饰符照常可用）：
// 亮色主题在 index.css :root 里取深一档值保证白底对比度，暗色在 html.dark 还原原值。
const accentScale = (prefix, shades) =>
  Object.fromEntries(shades.map((s) => [s, `rgb(var(--ac-${prefix}-${s}) / <alpha-value>)`]))

export default {
  content: ['./index.html', './src/**/*.{vue,js,ts,jsx,tsx}'],
  darkMode: 'class',
  theme: {
    extend: {
      colors: {
        // 琥珀信号色（品牌强调色）：用于激活态 / 关键指标 / 焦点
        brand: {
          ...accentScale('brand', [50, 100, 200, 300, 400, 500]),
          600: '#db8c13',
          700: '#b3700f',
          800: '#8a560e',
          900: '#6d440d',
        },
        // 亮底上需要加深显示的默认调色板色（仅覆盖组件实际用到的档位）
        amber: accentScale('amber', [300, 400, 500]),
        rose: accentScale('rose', [300, 400, 500]),
        emerald: accentScale('emerald', [300, 400, 500]),
        sky: accentScale('sky', [300]),
        violet: accentScale('violet', [300]),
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
          // 语义状态色：金额增减、状态点等用它，避免页面写死调色板档位
          success: 'var(--c-success)',
          danger: 'var(--c-danger)',
          warning: 'var(--c-warning)',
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

import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'
import { fileURLToPath } from 'node:url'
import { dirname, resolve } from 'node:path'

const ROOT = resolve(dirname(fileURLToPath(import.meta.url)), '..')
const readSrc = (rel) => readFileSync(resolve(ROOT, rel), 'utf8')

test('StockScreenerTab column width budget fits 1440x900 without clipping actions column', () => {
  const src = readSrc('src/components/stock/StockScreenerTab.vue')
  const block = src.match(/const\s+TABLE_COL_WIDTHS\s*=\s*\{([\s\S]*?)\}\s*as\s*const/)
  assert.ok(block, 'StockScreenerTab.vue must define TABLE_COL_WIDTHS budget')

  const widths = [...block[1].matchAll(/:\s*(\d+)/g)].map((m) => Number(m[1]))
  assert.ok(widths.length >= 10, `expected >=10 table columns, got ${widths.length}`)

  const totalWidth = widths.reduce((sum, w) => sum + w, 0)
  assert.ok(
    totalWidth <= 1060,
    `screener column widths total ${totalWidth}px exceeds 1060px budget (clips rightmost 操作 column at 1440x900)`,
  )
  assert.match(
    src,
    /label="操作"[^>]*fixed="right"/,
    '操作 column must pin fixed="right" so AI 研报 / 持仓 buttons remain visible on narrower viewports',
  )
})

test('StockBarometerTab sentiment gauge hides colliding arc axisLabels and renders separate scale strip', () => {
  const src = readSrc('src/components/stock/StockBarometerTab.vue')
  assert.match(
    src,
    /axisLabel:\s*\{\s*show:\s*false\s*\}/,
    'sentiment gauge must disable inner ECharts axisLabel to avoid colliding with the colored arc',
  )
  assert.match(
    src,
    /class="gauge-scale"/,
    'sentiment gauge must render dedicated HTML .gauge-scale labels outside the arc',
  )
})

test('StockMarketView removes top padding in detail mode so StockDetailDesk sticky bar pins flush', () => {
  const src = readSrc('src/views/StockMarketView.vue')
  assert.match(
    src,
    /class="stock-market-page"\s+:class="\{\s*'is-detail':\s*Boolean\(activeStockCode\)\s*\}"/,
    'StockMarketView root scroll container must toggle .is-detail when activeStockCode is set',
  )
  assert.match(
    src,
    /\.stock-market-page\.is-detail\s*\{[^}]*padding-top:\s*0\s*;/,
    '.stock-market-page.is-detail must zero padding-top to prevent content peeking above sticky bar',
  )
})

test('Stock market workspace components remain free of heavy backdrop-filter blur', () => {
  const files = [
    'src/views/StockMarketView.vue',
    'src/components/stock/StockBarometerTab.vue',
    'src/components/stock/StockSectorsTab.vue',
    'src/components/stock/StockNewsTab.vue',
    'src/components/stock/StockScreenerTab.vue',
    'src/components/stock/StockAIHistoryTab.vue',
  ]
  for (const rel of files) {
    const src = readSrc(rel)
    assert.doesNotMatch(src, /backdrop-filter:\s*blur\(/i, `${rel} must not use backdrop-filter: blur(...)`)
  }
})

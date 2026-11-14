// 局部截图：看清 KPI / 资源条 / 分区切换的细节
import { chromium } from 'playwright-core'

const exe = 'C:/Users/htop/AppData/Local/ms-playwright/chromium-1169/chrome-win/chrome.exe'
const theme = process.argv[2] || 'dark'
const browser = await chromium.launch({
  executablePath: exe,
  headless: true,
  args: ['--use-angle=swiftshader', '--enable-unsafe-swiftshader', '--no-sandbox'],
})
const ctx = await browser.newContext({
  viewport: { width: 1560, height: 1000 },
  deviceScaleFactor: 3,
  colorScheme: theme,
})
const page = await ctx.newPage()
await page.addInitScript((t) => {
  localStorage.setItem('workbench.theme', t)
  localStorage.setItem('theme', t)
}, theme)
await page.goto('http://localhost:34118/?view=home&tab=overview', { waitUntil: 'networkidle' })
await page.waitForTimeout(3000)

const out = `../dash-shots/zoom-${theme}`
await page.locator('.kpi').first().locator('..').screenshot({ path: `${out}-kpi.png` })
await page.locator('.rise').first().screenshot({ path: `${out}-meters.png` })
await page.locator('.chart-card').first().screenshot({ path: `${out}-card.png` })
console.log('done')
await browser.close()

// 交互验证：hover / 切换 / 轮询刷新
import { chromium } from 'playwright-core'

const exe = 'C:/Users/htop/AppData/Local/ms-playwright/chromium-1169/chrome-win/chrome.exe'
const browser = await chromium.launch({
  executablePath: exe,
  headless: true,
  args: ['--use-angle=swiftshader', '--enable-unsafe-swiftshader', '--no-sandbox'],
})
const ctx = await browser.newContext({ viewport: { width: 1560, height: 1000 }, deviceScaleFactor: 2 })
const page = await ctx.newPage()
const errs = []
page.on('pageerror', (e) => errs.push('pageerror: ' + e.message))
page.on('console', (m) => m.type() === 'error' && errs.push('console: ' + m.text()))

await page.goto('http://localhost:34118/?view=home&tab=overview', { waitUntil: 'networkidle' })
await page.waitForTimeout(2500)

const kpi = page.locator('.kpi').first()
const card = page.locator('.chart-card').first()

// 1) KPI hover：边框应变化
const b0 = await kpi.evaluate((el) => getComputedStyle(el).borderColor)
await kpi.hover()
await page.waitForTimeout(400)
const b1 = await kpi.evaluate((el) => getComputedStyle(el).borderColor)

// 2) 图表卡 hover：应抬起 1px
const t0 = await card.evaluate((el) => getComputedStyle(el).transform)
await card.hover()
await page.waitForTimeout(420)
const t1 = await card.evaluate((el) => getComputedStyle(el).transform)

// 3) 分区切换：指示片滑动 + 卡片重建入场
const ind0 = await page.locator('.indicator').evaluate((el) => getComputedStyle(el).transform)
await page.getByRole('button', { name: /榜单/ }).click()
await page.waitForTimeout(700)
const ind1 = await page.locator('.indicator').evaluate((el) => getComputedStyle(el).transform)
const cards = await page.locator('.chart-card').count()

// 4) 数字滚动在轮询里不报错：等一轮 10s 轮询
await page.waitForTimeout(11000)
const kpiText = await kpi.innerText()

// 5) 指示灯状态
const dotState = await page.locator('.live-dot').getAttribute('data-state')

console.log(
  JSON.stringify(
    {
      kpiBorder: [b0, b1, b0 !== b1 ? 'CHANGED' : 'same'],
      cardTransform: [t0, t1, t0 !== t1 ? 'LIFTED' : 'same'],
      indicator: [ind0, ind1, ind0 !== ind1 ? 'SLID' : 'same'],
      chartsAfterSwitch: cards,
      kpiText: kpiText.replace(/\n/g, ' | '),
      dotState,
      errors: errs,
    },
    null,
    2,
  ),
)
await browser.close()

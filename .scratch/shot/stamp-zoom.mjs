import { chromium } from 'playwright-core'
const exe = 'C:/Users/htop/AppData/Local/ms-playwright/chromium-1169/chrome-win/chrome.exe'
const browser = await chromium.launch({ executablePath: exe, headless: true,
  args: ['--use-angle=swiftshader', '--enable-unsafe-swiftshader', '--no-sandbox', '--hide-scrollbars'] })
const ctx = await browser.newContext({ viewport: { width: 1200, height: 700 }, deviceScaleFactor: 4 })
const page = await ctx.newPage()
await page.addInitScript(() => localStorage.setItem('workbench.theme', 'dark'))
await page.goto('http://localhost:34118/?view=trend-daily', { waitUntil: 'networkidle' })
await page.waitForTimeout(1500)
const el = page.locator('.fav-stamp').first()
const box = await el.boundingBox()
await page.screenshot({ path: '../dash-shots/stamp-zoom.png',
  clip: { x: box.x - 30, y: box.y - 14, width: 160, height: 60 } })
console.log(JSON.stringify(box))
await browser.close()

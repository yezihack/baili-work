// 细节状态截图：node states.mjs
import { chromium } from 'playwright-core'
import fs from 'node:fs'

const exe = 'C:/Users/htop/AppData/Local/ms-playwright/chromium-1169/chrome-win/chrome.exe'
if (!fs.existsSync(exe)) throw new Error('no chrome')
const base = 'http://localhost:34118'
const theme = process.argv[2] || 'dark'

const browser = await chromium.launch({
  executablePath: exe,
  headless: true,
  args: ['--use-angle=swiftshader', '--enable-unsafe-swiftshader', '--no-sandbox', '--hide-scrollbars'],
})
const ctx = await browser.newContext({ viewport: { width: 1560, height: 1000 }, deviceScaleFactor: 2, colorScheme: theme })
const page = await ctx.newPage()
await page.addInitScript((t) => localStorage.setItem('workbench.theme', t), theme)

// 1) 空态
await page.goto(`${base}/?view=trend-daily`, { waitUntil: 'networkidle' })
await page.waitForTimeout(1400)
await page.locator('header input').first().fill('zzz-没有这个仓库')
await page.waitForTimeout(700)
await page.screenshot({ path: `../dash-shots/state-empty-${theme}.png` })

// 2) hover 行
await page.locator('header input').first().fill('')
await page.waitForTimeout(700)
const row = page.locator('.trow').nth(1)
await row.hover()
await page.waitForTimeout(320)
const box = await row.boundingBox()
await page.screenshot({
  path: `../dash-shots/state-hover-${theme}.png`,
  clip: { x: box.x - 6, y: box.y - 6, width: box.width + 12, height: box.height + 12 },
})

// 3) 日历（亮/暗）
await page.getByRole('button', { name: /历史日历/ }).click()
await page.waitForTimeout(600)
await page.locator('.el-dialog').first().screenshot({ path: `../dash-shots/state-cal-${theme}.png` })

console.log('done', theme)
await browser.close()

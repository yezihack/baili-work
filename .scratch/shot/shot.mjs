// 截图脚本：node shot.mjs <url> <outfile> [width] [height] [theme] [waitMs]
import { chromium } from 'playwright-core'
import fs from 'node:fs'

const [, , url, out, w = '1560', h = '1000', theme = 'dark', waitMs = '2500'] = process.argv
const exe = 'C:/Users/htop/AppData/Local/ms-playwright/chromium-1169/chrome-win/chrome.exe'
if (!fs.existsSync(exe)) throw new Error('no chrome: ' + exe)

const browser = await chromium.launch({
  executablePath: exe,
  headless: true,
  args: ['--use-angle=swiftshader', '--enable-unsafe-swiftshader', '--no-sandbox', '--hide-scrollbars'],
})
const ctx = await browser.newContext({
  viewport: { width: Number(w), height: Number(h) },
  deviceScaleFactor: 2,
  colorScheme: theme === 'dark' ? 'dark' : 'light',
})
const page = await ctx.newPage()
const errs = []
page.on('pageerror', (e) => errs.push('pageerror: ' + e.message))
page.on('console', (m) => {
  if (m.type() === 'error') errs.push('console: ' + m.text())
})
await page.addInitScript((t) => {
  localStorage.setItem('workbench.theme', t)
  localStorage.setItem('theme', t)
}, theme)
await page.goto(url, { waitUntil: 'networkidle' })
await page.waitForTimeout(Number(waitMs))
await page.screenshot({ path: out })
console.log('saved', out, 'errors:', errs.length ? errs.slice(0, 8) : 'none')
await browser.close()

// 局部放大截图：node zoom2.mjs <url> <out> [selector] [theme]
import { chromium } from 'playwright-core'
import fs from 'node:fs'

const [, , url, out, selector = '.trow', theme = 'dark'] = process.argv
const exe = 'C:/Users/htop/AppData/Local/ms-playwright/chromium-1169/chrome-win/chrome.exe'
if (!fs.existsSync(exe)) throw new Error('no chrome')

const browser = await chromium.launch({
  executablePath: exe,
  headless: true,
  args: ['--use-angle=swiftshader', '--enable-unsafe-swiftshader', '--no-sandbox', '--hide-scrollbars'],
})
const ctx = await browser.newContext({
  viewport: { width: 1560, height: 1000 },
  deviceScaleFactor: 2,
  colorScheme: theme,
})
const page = await ctx.newPage()
await page.addInitScript((t) => localStorage.setItem('workbench.theme', t), theme)
await page.goto(url, { waitUntil: 'networkidle' })
await page.waitForTimeout(2200)
const el = page.locator(selector).first()
await el.hover()
await page.waitForTimeout(320)
const box = await el.boundingBox()
if (!box) throw new Error('no box')
await page.screenshot({
  path: out,
  clip: {
    x: Math.max(0, box.x - 8),
    y: Math.max(0, box.y - 8),
    width: Math.min(1560 - box.x, box.width + 16),
    height: Math.min(320, box.height + 16),
  },
})
console.log('saved', out, JSON.stringify(box))
await browser.close()

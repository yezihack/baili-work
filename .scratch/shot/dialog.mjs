// 打开历史日历弹窗并截图：node dialog.mjs <url> <out> [theme]
import { chromium } from 'playwright-core'
import fs from 'node:fs'

const [, , url, out, theme = 'dark'] = process.argv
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
const errs = []
page.on('pageerror', (e) => errs.push('pageerror: ' + e.message))
page.on('console', (m) => m.type() === 'error' && errs.push('console: ' + m.text()))
await page.addInitScript((t) => localStorage.setItem('workbench.theme', t), theme)
await page.goto(url, { waitUntil: 'networkidle' })
await page.waitForTimeout(1800)
await page.getByRole('button', { name: /历史日历/ }).first().click()
await page.waitForTimeout(700)
const dlg = page.locator('.el-dialog').first()
await dlg.screenshot({ path: out })
console.log('saved', out, 'errors:', errs.length ? errs.slice(0, 5) : 'none')
await browser.close()

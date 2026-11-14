// 交互验证：node verify-trend.mjs
import { chromium } from 'playwright-core'
import fs from 'node:fs'

const exe = 'C:/Users/htop/AppData/Local/ms-playwright/chromium-1169/chrome-win/chrome.exe'
if (!fs.existsSync(exe)) throw new Error('no chrome')
const base = 'http://localhost:34118'
const out = []

const browser = await chromium.launch({
  executablePath: exe,
  headless: true,
  args: ['--use-angle=swiftshader', '--enable-unsafe-swiftshader', '--no-sandbox', '--hide-scrollbars'],
})
const ctx = await browser.newContext({ viewport: { width: 1560, height: 1000 }, deviceScaleFactor: 2 })
const page = await ctx.newPage()
const errs = []
page.on('pageerror', (e) => errs.push('pageerror: ' + e.message))
page.on('console', (m) => m.type() === 'error' && errs.push('console: ' + m.text()))
await page.addInitScript(() => localStorage.setItem('workbench.theme', 'dark'))

await page.goto(`${base}/?view=trend-daily`, { waitUntil: 'networkidle' })
await page.waitForTimeout(1500)

// 1) 行数与前三条名次
const rows = page.locator('.trow')
out.push(`rows=${await rows.count()}`)

// 2) hover：操作区与竖标
const first = rows.first()
const actions = first.locator('.actions')
out.push(`actions-before=${await actions.evaluate((el) => getComputedStyle(el).opacity)}`)
await first.hover()
await page.waitForTimeout(260)
out.push(`actions-after=${await actions.evaluate((el) => getComputedStyle(el).opacity)}`)
out.push(`rail-h=${await first.locator('.rail').evaluate((el) => getComputedStyle(el).height)}`)

// 3) 只看首次上榜
const before = await rows.count()
await page.getByRole('button', { name: /只看首次上榜/ }).click()
await page.waitForTimeout(600)
const afterNew = await rows.count()
out.push(`onlyNew ${before} -> ${afterNew}`)
await page.getByRole('button', { name: /只看首次上榜/ }).click()
await page.waitForTimeout(400)

// 4) 排序方向
const firstRepo = () => page.locator('.trow .repo').first().innerText()
const a = await firstRepo()
await page.getByRole('button', { name: /升序|降序/ }).click()
await page.waitForTimeout(600)
const b = await firstRepo()
out.push(`order ${a} -> ${b} sorted=${a !== b}`)
await page.getByRole('button', { name: /升序|降序/ }).click()
await page.waitForTimeout(400)

// 5) 收藏：散花 + 方印
const unfav = page.locator('.trow').nth(3)
await unfav.hover()
await unfav.locator('.act').first().click()
await page.waitForTimeout(500)
out.push(`stamp-appeared=${await page.locator('.trow .fav-stamp').count()}`)
out.push(`petals=${await page.locator('body > div[style*="position: fixed"]').count()}`)

// 6) 日历：选一个历史日期
await page.getByRole('button', { name: /历史日历/ }).click()
await page.waitForTimeout(500)
const cells = page.locator('.cal-day')
const n = await cells.count()
await cells.nth(Math.max(0, n - 6)).click()
await page.waitForTimeout(800)
const histFlag = await page.locator('.hist-flag').count()
const backBtn = await page.getByRole('button', { name: '返回最新' }).count()
out.push(`calendar-days=${n} hist-view=${histFlag > 0} back-btn=${backBtn > 0}`)

// 7) 收藏页：切片筛选 + 备注编辑
await page.goto(`${base}/?view=trend-favorites`, { waitUntil: 'networkidle' })
await page.waitForTimeout(1200)
const frows = page.locator('.frow')
out.push(`fav-rows=${await frows.count()}`)
await page.locator('.chip', { hasText: '周榜' }).first().click()
await page.waitForTimeout(400)
out.push(`fav-filtered=${await frows.count()}`)
await page.locator('.chip', { hasText: '全部' }).first().click()
await page.waitForTimeout(300)
await frows.nth(1).hover()
await frows.nth(1).locator('.chip-ghost').click()
await page.waitForTimeout(300)
await frows.nth(1).locator('textarea').fill('验证一下备注能不能保存')
await frows.nth(1).getByRole('button', { name: '保存' }).click()
await page.waitForTimeout(500)
out.push(`note-saved=${(await frows.nth(1).innerText()).includes('验证一下备注能不能保存')}`)

console.log(out.join('\n'))
console.log('errors:', errs.length ? errs.slice(0, 6) : 'none')
await page.screenshot({ path: '../dash-shots/verify-fav.png' })
await browser.close()

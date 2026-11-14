// 收藏图标高倍特写：node icon-zoom.mjs [dark|light]
import { chromium } from 'playwright-core'

const exe = 'C:/Users/htop/AppData/Local/ms-playwright/chromium-1169/chrome-win/chrome.exe'
const theme = process.argv[2] || 'dark'
const browser = await chromium.launch({
  executablePath: exe,
  headless: true,
  args: ['--use-angle=swiftshader', '--enable-unsafe-swiftshader', '--no-sandbox', '--hide-scrollbars'],
})
const ctx = await browser.newContext({
  viewport: { width: 1560, height: 1000 },
  deviceScaleFactor: 6,
  colorScheme: theme,
})
const page = await ctx.newPage()
await page.addInitScript((t) => localStorage.setItem('workbench.theme', t), theme)
await page.goto('http://localhost:34118/?view=trend-daily', { waitUntil: 'networkidle' })
await page.waitForTimeout(1500)

const clipBtn = async (btn, name, padX = 26, padY = 22, w = 116, h = 66) => {
  await btn.scrollIntoViewIfNeeded()
  const b = await btn.boundingBox()
  await page.screenshot({
    path: `../dash-shots/${name}-${theme}.png`,
    clip: { x: b.x - padX, y: b.y - padY, width: w, height: h },
  })
}

const favRow = page.locator('.trow').filter({ has: page.locator('.act-on') }).first()
const plainRow = page.locator('.trow').filter({ hasNot: page.locator('.act-on') }).first()

// 1) 非 hover：已收藏的星标应该常显，另外两枚隐藏
await page.mouse.move(20, 20)
await page.waitForTimeout(300)
await clipBtn(favRow.locator('.act').first(), 'icon-idle-on')

// 2) 已收藏行 hover：三枚图标同线重
await favRow.hover()
await page.waitForTimeout(350)
await clipBtn(favRow.locator('.act').first(), 'icon-fav-on')

// 3) 未收藏行 hover
await plainRow.hover()
await page.waitForTimeout(350)
await clipBtn(plainRow.locator('.act').first(), 'icon-fav-off')

// 4) 标题行：确认小方印已移除
const repo = page.locator('.trow .repo').first()
await repo.scrollIntoViewIfNeeded()
const rb = await repo.boundingBox()
await page.screenshot({
  path: `../dash-shots/icon-title-${theme}.png`,
  clip: { x: rb.x - 12, y: rb.y - 14, width: 470, height: 56 },
})

// 5) 收藏页 header（页面铭牌）
await page.goto('http://localhost:34118/?view=trend-favorites', { waitUntil: 'networkidle' })
await page.waitForTimeout(1300)
const head = page.locator('header').filter({ hasText: 'Collection' }).first()
const hb = await head.boundingBox()
await page.screenshot({
  path: `../dash-shots/icon-favhead-${theme}.png`,
  clip: { x: hb.x, y: hb.y, width: 620, height: Math.min(140, hb.height) },
})

// 6) 收藏页一行：星标读数 + 操作区
const frow = page.locator('.frow').first()
await frow.hover()
await page.waitForTimeout(320)
const fb = await frow.boundingBox()
await page.screenshot({
  path: `../dash-shots/icon-frow-${theme}.png`,
  clip: { x: fb.x, y: fb.y, width: 620, height: 92 },
})

console.log('done', theme)
await browser.close()

// 收藏图标交互验证：node verify-icon.mjs
import { chromium } from 'playwright-core'

const exe = 'C:/Users/htop/AppData/Local/ms-playwright/chromium-1169/chrome-win/chrome.exe'
const browser = await chromium.launch({
  executablePath: exe,
  headless: true,
  args: ['--use-angle=swiftshader', '--enable-unsafe-swiftshader', '--no-sandbox', '--hide-scrollbars'],
})
const base = 'http://localhost:34118'
const errors = []

const openPage = async (theme) => {
  const ctx = await browser.newContext({ viewport: { width: 1560, height: 1000 }, colorScheme: theme })
  const page = await ctx.newPage()
  await page.addInitScript((t) => localStorage.setItem('workbench.theme', t), theme)
  page.on('console', (m) => { if (m.type() === 'error') errors.push(`[${theme}] ${m.text()}`) })
  page.on('pageerror', (e) => errors.push(`[${theme}] ${String(e)}`))
  return { ctx, page }
}

const { ctx, page } = await openPage('dark')
await page.goto(`${base}/?view=trend-daily`, { waitUntil: 'networkidle' })
await page.waitForTimeout(1400)

const css = (loc, prop) => loc.evaluate((el, p) => getComputedStyle(el)[p], prop)

// 1) 非 hover 时已收藏星标常显、另外两枚隐藏
await page.mouse.move(10, 10)
await page.waitForTimeout(300)
const favRow = page.locator('.trow').filter({ has: page.locator('.act-on') }).first()
console.log('idle  已收藏按钮 opacity =', await css(favRow.locator('.act').first(), 'opacity'))
console.log('idle  AI 按钮    opacity =', await css(favRow.locator('.act').nth(1), 'opacity'))
console.log('idle  实心星     opacity =', await css(favRow.locator('.star-core'), 'opacity'))

// 2) 三枚图标线重一致
console.log('ico   stroke-width =', await css(favRow.locator('.ico').first(), 'strokeWidth'))
console.log('star  outline width =', await css(favRow.locator('.star-outline'), 'strokeWidth'))

// 3) 点未收藏行 → 收藏（检查光晕与实心星）
//    注意：filter({hasNot:'.act-on'}) 是动态 locator，行一旦变成已收藏就不再匹配，
//    必须先记下仓库名，之后用稳定的 hasText 定位同一行。
const plainRow = page.locator('.trow').filter({ hasNot: page.locator('.act-on') }).first()
const repoName = (await plainRow.locator('.repo').textContent()).trim()
const target = page.locator('.trow').filter({ hasText: repoName }).first()
await plainRow.hover()
await target.locator('.act').first().click()
await page.waitForTimeout(80)
console.log('click → act-on =', await target.locator('.act-on').count(),
  ' halo =', await page.locator('.halo').count(),
  ' core opacity =', await css(target.locator('.star-core'), 'opacity'),
  ' just-on =', await target.locator('.just-on').count())

// 4) 再点 → 取消；光晕 340ms 后应自行退场
await target.locator('.act').first().click()
await page.waitForTimeout(420)
console.log('again → act-on =', await target.locator('.act-on').count(),
  ' core opacity =', await css(target.locator('.star-core'), 'opacity'),
  ' halo =', await page.locator('.halo').count())

// 5) 收藏页：页面铭牌 + 星标读数 + 细线操作图标
await page.goto(`${base}/?view=trend-favorites`, { waitUntil: 'networkidle' })
await page.waitForTimeout(1200)
const stamp = page.locator('header .fav-stamp').first()
console.log('stamp count =', await page.locator('header .fav-stamp').count(),
  ' border =', await css(stamp, 'borderTopColor'),
  ' text =', (await stamp.textContent()).trim())
console.log('frow 星标读数 =', await page.locator('.frow .stars .fav-icon').count(),
  ' ico stroke-width =', await css(page.locator('.frow .ico').first(), 'strokeWidth'))
await ctx.close()

// 6) 亮色下印章颜色必须随主题变化（之前是硬编码、明暗一模一样）
const l = await openPage('light')
await l.page.goto(`${base}/?view=trend-favorites`, { waitUntil: 'networkidle' })
await l.page.waitForTimeout(1100)
console.log('light stamp border =', await css(l.page.locator('header .fav-stamp').first(), 'borderTopColor'))
await l.ctx.close()

console.log('console errors =', errors.length, errors.slice(0, 5))
await browser.close()

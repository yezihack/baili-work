// 打开三个 TODO 页面并截图（暗色 + 亮色），顺带抓一帧看板卡片进出场中间态
import { spawn } from 'node:child_process'
import { writeFileSync } from 'node:fs'

const EDGE = 'C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe'
const URL = 'http://localhost:34115/'
const PORT = 9337
const OUT = 'G:/AIDevlop/agent-vibercoding/work-platform/.scratch/todo-fx/'
const sleep = (ms) => new Promise((r) => setTimeout(r, ms))

const edge = spawn(EDGE, [
  '--headless=new', `--remote-debugging-port=${PORT}`,
  '--window-size=1360,900', '--hide-scrollbars', '--force-device-scale-factor=1',
  '--no-first-run', '--no-default-browser-check',
  `--user-data-dir=${OUT}profile`,
  'about:blank',
], { stdio: 'ignore' })

let target
for (let i = 0; i < 60; i++) {
  try {
    const res = await fetch(`http://127.0.0.1:${PORT}/json/new?${encodeURIComponent(URL)}`, { method: 'PUT' })
    if (res.ok) { target = await res.json(); break }
  } catch { /* wait */ }
  await sleep(200)
}
if (!target) { console.error('no target'); edge.kill(); process.exit(1) }

const ws = new WebSocket(target.webSocketDebuggerUrl)
const pending = new Map()
let seq = 0
ws.onmessage = (ev) => {
  const m = JSON.parse(ev.data)
  if (m.id && pending.has(m.id)) { pending.get(m.id)(m); pending.delete(m.id) }
}
await new Promise((r) => (ws.onopen = r))
const send = (method, params = {}) => new Promise((resolve) => {
  const id = ++seq
  pending.set(id, resolve)
  ws.send(JSON.stringify({ id, method, params }))
})
const evaluate = async (e) => {
  const r = await send('Runtime.evaluate', { expression: e, returnByValue: true, awaitPromise: true })
  if (r.result?.exceptionDetails) return 'ERR ' + r.result.exceptionDetails.text
  return r.result?.result?.value
}
const shot = async (name) => {
  const r = await send('Page.captureScreenshot', { format: 'png', fromSurface: true })
  if (r.result?.data) { writeFileSync(OUT + name + '.png', Buffer.from(r.result.data, 'base64')); console.log('saved', name) }
  else console.log('fail', name)
}

/** 点侧边栏 / 标签里文字匹配的元素 */
const clickText = (text) => evaluate(`(() => {
  const els = [...document.querySelectorAll('button, a, [role="button"], li, span')]
  const hit = els.find(el => el.textContent.trim() === ${JSON.stringify(text)} && el.offsetParent !== null)
  if (!hit) return 'miss'
  hit.click()
  return 'ok:' + hit.tagName
})()`)

await send('Page.enable'); await send('Runtime.enable')
for (let i = 0; i < 100; i++) {
  if ((await evaluate(`!!document.querySelector('[title="暗色"]')`)) === true) break
  await sleep(200)
}
await sleep(800)

// 固定暗色，避免受系统主题影响
await evaluate(`document.querySelector('[title="暗色"]').click()`)
await sleep(900)

console.log('nav:', await evaluate(`[...document.querySelectorAll('.wb-sidebar *')].filter(e=>e.children.length===0&&e.textContent.trim()).slice(0,40).map(e=>e.textContent.trim()).join('|')`))
console.log('统计:', await clickText('统计'))
await sleep(1200); await shot('stats-dark')
console.log('任务列表:', await clickText('任务列表'))
await sleep(1200); await shot('board-dark')
// 抓一帧卡片进出场：勾掉第一张卡
console.log('toggle:', await evaluate(`(() => {
  const b = document.querySelector('.board-card button[title="标记完成"]')
  if (!b) return 'miss'
  b.click(); return 'ok'
})()`))
await sleep(90); await shot('board-mid-toggle')
await sleep(900); await shot('board-after-toggle')
console.log('新增:', await clickText('新增'))
await sleep(1200); await shot('add-dark')
// 亮色版
await evaluate(`document.querySelector('[title="白色"]').click()`)
await sleep(900); await shot('add-light')
await clickText('统计'); await sleep(1200); await shot('stats-light')
await clickText('任务列表'); await sleep(1200); await shot('board-light')

ws.close(); edge.kill(); process.exit(0)

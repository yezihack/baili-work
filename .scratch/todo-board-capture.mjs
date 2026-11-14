// 看板页专项：进入页面、拖拽悬停态、卡片进出场中间帧、亮暗两版
import { spawn } from 'node:child_process'
import { writeFileSync } from 'node:fs'

const EDGE = 'C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe'
const URL = 'http://localhost:34115/'
const PORT = 9338
const OUT = 'G:/AIDevlop/agent-vibercoding/work-platform/.scratch/todo-fx/'
const sleep = (ms) => new Promise((r) => setTimeout(r, ms))

const edge = spawn(EDGE, [
  '--headless=new', `--remote-debugging-port=${PORT}`,
  '--window-size=1360,900', '--hide-scrollbars', '--force-device-scale-factor=1',
  '--no-first-run', '--no-default-browser-check',
  `--user-data-dir=${OUT}profile2`,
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
  if (r.result?.exceptionDetails) return 'ERR ' + r.result.exceptionDetails.text + ' ' + JSON.stringify(r.result.exceptionDetails.exception?.description || '').slice(0, 300)
  return r.result?.result?.value
}
const shot = async (name) => {
  const r = await send('Page.captureScreenshot', { format: 'png', fromSurface: true })
  if (r.result?.data) { writeFileSync(OUT + name + '.png', Buffer.from(r.result.data, 'base64')); console.log('saved', name) }
  else console.log('fail', name)
}

await send('Page.enable'); await send('Runtime.enable')
for (let i = 0; i < 100; i++) {
  if ((await evaluate(`!!document.querySelector('[title="暗色"]')`)) === true) break
  await sleep(200)
}
await sleep(700)
await evaluate(`document.querySelector('[title="暗色"]').click()`)
await sleep(900)

// 点侧边栏「任务列表」：找包含该文案、且在侧栏内的可点元素
console.log('nav:', await evaluate(`(() => {
  const side = document.querySelector('.wb-sidebar')
  if (!side) return 'no sidebar'
  const labels = [...side.querySelectorAll('div,span')].filter(el => el.textContent.trim() === '任务列表')
  if (!labels.length) return 'miss'
  const label = labels[labels.length - 1]
  const row = label.closest('.el-tree-node__content') || label
  row.click()
  return 'ok:' + row.className.slice(0, 30)
})()`))
await sleep(1300)
await shot('board-dark')

// 拖拽悬停态：对第二列派发 dragover
console.log('dragover:', await evaluate(`(() => {
  const cols = document.querySelectorAll('.board-col')
  if (cols.length < 2) return 'miss'
  cols[1].dispatchEvent(new DragEvent('dragover', { bubbles: true, cancelable: true }))
  return 'ok'
})()`))
await sleep(260); await shot('board-dragover')
await evaluate(`document.querySelectorAll('.board-col')[1].dispatchEvent(new DragEvent('dragleave', { bubbles: true }))`)

// 卡片进出场：勾掉第一张未完成卡，90ms 后抓帧
console.log('toggle:', await evaluate(`(() => {
  const b = document.querySelector('.board-card button[title="标记完成"]')
  if (!b) return 'miss'
  b.click(); return 'ok'
})()`))
await sleep(80); await shot('board-mid-1')
await sleep(120); await shot('board-mid-2')
await sleep(900); await shot('board-after')

await evaluate(`document.querySelector('[title="白色"]').click()`)
await sleep(900); await shot('board-light')

ws.close(); edge.kill(); process.exit(0)

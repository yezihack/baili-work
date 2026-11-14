// 抓 4 帧（亮色基准 + 斜扫三个进度）用于展示
import { spawn } from 'node:child_process'
import { writeFileSync } from 'node:fs'

const EDGE = 'C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe'
const URL = 'http://localhost:34115/'
const PORT = 9336
const OUT = 'G:/AIDevlop/agent-vibercoding/work-platform/.scratch/wipe/'
const sleep = (ms) => new Promise((r) => setTimeout(r, ms))

const edge = spawn(EDGE, [
  '--headless=new', `--remote-debugging-port=${PORT}`,
  '--window-size=1100,700', '--hide-scrollbars', '--force-device-scale-factor=1',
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
const evaluate = async (e) => (await send('Runtime.evaluate', { expression: e, returnByValue: true, awaitPromise: true })).result?.result?.value
const shot = async (name) => {
  const r = await send('Page.captureScreenshot', { format: 'png', fromSurface: true })
  if (r.result?.data) { writeFileSync(OUT + name + '.png', Buffer.from(r.result.data, 'base64')); console.log('saved', name) }
}

await send('Page.enable'); await send('Runtime.enable')
for (let i = 0; i < 100; i++) {
  if ((await evaluate(`!!document.querySelector('[title="白色"]')`)) === true) break
  await sleep(200)
}
await sleep(700)

await evaluate(`document.querySelector('[title="白色"]').click()`)
await sleep(900)
await shot('t0-light')
await evaluate(`document.querySelector('[title="暗色"]').click()`)
await sleep(110); await shot('t1')
await sleep(110); await shot('t2')
await sleep(160); await shot('t3')
ws.close(); edge.kill(); process.exit(0)

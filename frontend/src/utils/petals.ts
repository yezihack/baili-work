/**
 * 收藏成功的散花特效（花瓣 + 彩色纸屑）。
 *
 * 纯 Canvas 2D 实现，不引入第三方依赖：全屏只挂一个 pointer-events:none 的透明
 * 画布，动画结束自动移除；连续多次调用会叠加到同一画布上，不会泄漏 DOM / rAF。
 * 坐标取自视口（getBoundingClientRect / clientX），适配 Wails 内嵌 WebView。
 *
 * 注意：事件的 currentTarget 在 await 之后会被浏览器清空，因此必须在事件处理器
 * 的同步阶段用 petalOrigin() 取出坐标，异步成功后再调 burstPetals()。
 */

interface Petal {
  x: number
  y: number
  vx: number
  vy: number
  size: number
  rotation: number
  spin: number
  flip: number
  flipSpeed: number
  color: string
  shape: 'petal' | 'chip'
  age: number
  life: number
}

/** 暗色界面上足够醒目的暖色 / 糖果色 */
const COLORS = [
  '#fbbf24', '#fde68a', '#fb923c', '#fb7185',
  '#f472b6', '#c084fc', '#a5b4fc', '#67e8f9',
  '#6ee7b7',
]

let canvas: HTMLCanvasElement | null = null
let ctx: CanvasRenderingContext2D | null = null
let particles: Petal[] = []
let rafId = 0
let lastFrame = 0
let resizeHandler: (() => void) | null = null

function syncSize(): void {
  if (!canvas || !ctx) return
  const dpr = Math.min(window.devicePixelRatio || 1, 2)
  const w = window.innerWidth
  const h = window.innerHeight
  canvas.width = Math.round(w * dpr)
  canvas.height = Math.round(h * dpr)
  canvas.style.width = `${w}px`
  canvas.style.height = `${h}px`
  // 之后每帧都以 CSS 像素为单位绘制
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0)
}

function ensureCanvas(): CanvasRenderingContext2D | null {
  if (typeof document === 'undefined') return null
  if (ctx && canvas) return ctx

  const el = document.createElement('canvas')
  el.setAttribute('aria-hidden', 'true')
  el.style.position = 'fixed'
  el.style.left = '0'
  el.style.top = '0'
  el.style.pointerEvents = 'none'
  el.style.zIndex = '9999'
  document.body.appendChild(el)

  const c = el.getContext('2d')
  if (!c) {
    el.remove()
    return null
  }
  canvas = el
  ctx = c
  resizeHandler = () => syncSize()
  window.addEventListener('resize', resizeHandler)
  syncSize()
  return ctx
}

function teardown(): void {
  if (rafId) cancelAnimationFrame(rafId)
  if (resizeHandler) window.removeEventListener('resize', resizeHandler)
  canvas?.remove()
  canvas = null
  ctx = null
  particles = []
  rafId = 0
  lastFrame = 0
  resizeHandler = null
}

function drawPetal(c: CanvasRenderingContext2D, p: Petal, fade: number): void {
  c.save()
  c.globalAlpha = Math.max(0, Math.min(1, fade))
  c.translate(p.x, p.y)
  c.rotate(p.rotation)
  c.fillStyle = p.color
  if (p.shape === 'petal') {
    // 用 x 轴缩放模拟花瓣翻转
    const s = p.size
    c.scale(Math.max(0.22, Math.abs(Math.cos(p.flip))), 1)
    c.beginPath()
    c.moveTo(0, 0)
    c.bezierCurveTo(s * 0.55, -s * 0.7, s * 1.5, -s * 0.45, s * 1.5, s * 0.12)
    c.bezierCurveTo(s * 1.5, s * 0.8, s * 0.5, s * 0.95, 0, 0)
    c.fill()
  } else {
    c.fillRect(-p.size * 0.32, -p.size * 0.7, p.size * 0.64, p.size * 1.4)
  }
  c.restore()
}

function tick(ts: number): void {
  rafId = 0
  const c = ctx
  if (!c) {
    teardown()
    return
  }
  // 以 60fps 为基准归一化，掉帧时不让粒子瞬移
  const dt = lastFrame ? Math.min((ts - lastFrame) / 16.667, 3) : 1
  lastFrame = ts
  c.clearRect(0, 0, window.innerWidth, window.innerHeight)

  const next: Petal[] = []
  for (const p of particles) {
    p.age += dt
    if (p.age >= p.life) continue
    const drag = Math.pow(0.985, dt)
    p.vx *= drag
    p.vy = p.vy * drag + 0.15 * dt
    p.x += p.vx * dt
    p.y += p.vy * dt
    p.rotation += p.spin * dt
    p.flip += p.flipSpeed * dt
    const fade = (p.life - p.age) / (p.life * 0.42)
    drawPetal(c, p, fade)
    next.push(p)
  }
  particles = next

  if (particles.length > 0) rafId = requestAnimationFrame(tick)
  else teardown()
}

/** 在视口坐标 (x, y) 处爆开一簇花瓣，约 1~1.5 秒后自动消失 */
export function burstPetals(x: number, y: number, count = 26): void {
  if (typeof window === 'undefined') return
  if (window.matchMedia?.('(prefers-reduced-motion: reduce)').matches) return
  if (!ensureCanvas()) return

  const total = Math.max(1, Math.min(count, 80))
  for (let i = 0; i < total; i += 1) {
    // 以正上方为中心的扇形喷射
    const angle = -Math.PI / 2 + (Math.random() - 0.5) * Math.PI * 1.25
    const speed = 2.2 + Math.random() * 5.2
    particles.push({
      x,
      y,
      vx: Math.cos(angle) * speed,
      vy: Math.sin(angle) * speed - 0.6,
      size: 4 + Math.random() * 5,
      rotation: Math.random() * Math.PI * 2,
      spin: (Math.random() - 0.5) * 0.28,
      flip: Math.random() * Math.PI * 2,
      flipSpeed: 0.09 + Math.random() * 0.12,
      color: COLORS[Math.floor(Math.random() * COLORS.length)],
      shape: Math.random() < 0.72 ? 'petal' : 'chip',
      age: 0,
      life: 58 + Math.random() * 32,
    })
  }
  if (!rafId) {
    lastFrame = 0
    rafId = requestAnimationFrame(tick)
  }
}

/**
 * 从点击事件里取出按钮中心的视口坐标。
 * 必须在事件处理器的同步阶段调用（await 之后 currentTarget 会失效）。
 */
export function petalOrigin(ev: MouseEvent): { x: number; y: number } {
  const current = ev.currentTarget as HTMLElement | null
  const target = ev.target as HTMLElement | null
  const fallback = target?.closest?.('button') ?? null
  const el = current?.getBoundingClientRect ? current : fallback
  if (el) {
    const r = el.getBoundingClientRect()
    if (r.width > 0 && r.height > 0) {
      return { x: r.left + r.width / 2, y: r.top + r.height / 2 }
    }
  }
  const x = ev.clientX || 0
  const y = ev.clientY || 0
  if (x === 0 && y === 0) {
    return { x: window.innerWidth / 2, y: window.innerHeight / 2 }
  }
  return { x, y }
}

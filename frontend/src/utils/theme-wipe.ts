/**
 * 主题切换的「斜扫」过渡：整页快照沿对角线方向被新主题擦除。
 *
 * 原理（View Transitions API）：切换瞬间浏览器先把当前整页拍成快照 old，等
 * <html>.dark 落定后再拍一张 new，两张快照上下叠放。这里只关掉默认的交叉淡入，
 * 给 new 加一段 clip-path 动画——从一个页面角以 45° 斜边推进到盖满全屏，于是
 * 观感就是「深色（或亮色）从一角斜着扫过去」，文字、卡片、图表随边缘一起替换，
 * 而不是整页闪一下。
 *
 * 几何：起点取「离被点按钮最近的页面角」。以该角为直角顶点、沿两条页面边各拉
 * 一条长 W+H 的腿围成三角形；进程 p 时两腿缩到 p 倍，斜边恒为 45°，终点刚好
 * 越过对角顶点，最后一帧铺满整屏。
 *
 * 降级：浏览器不支持（老版本 WebView2）或系统开启「减弱动态效果」时直接落主题。
 */

/** 斜扫时长（ms）：与 styles/index.css 里 theme-wipe 动画的兜底值保持一致 */
const WIPE_MS = 620

/** CSS 变量名，供 :root 注入几何参数 */
const VARS = [
  '--wipe-ms',
  '--wipe-x',
  '--wipe-y',
  '--wipe-ax',
  '--wipe-ay',
  '--wipe-bx',
  '--wipe-by',
] as const

/** 起点：鼠标事件 / 元素 / 视口坐标；缺省落在主题按钮所在的右上角 */
export type ThemeOrigin = MouseEvent | Element | { x: number; y: number } | null | undefined

/** 连续点击时的代号：只有最新一段过渡结束后才清变量，避免把新过渡的几何参数擦掉 */
let generation = 0

interface WipeGeometry {
  /** 直角顶点（页面角） */
  x: number
  y: number
  /** 沿页面横边向内的腿向量 */
  ax: number
  ay: number
  /** 沿页面纵边向内的腿向量 */
  bx: number
  by: number
}

interface ViewTransitionLike {
  finished: Promise<void>
  skipTransition?: () => void
}

function centerOf(el: Element): { x: number; y: number } {
  const rect = el.getBoundingClientRect()
  return { x: rect.left + rect.width / 2, y: rect.top + rect.height / 2 }
}

function originPoint(origin: ThemeOrigin): { x: number; y: number } {
  if (origin instanceof MouseEvent) {
    // currentTarget 比 clientX/clientY 更贴近「按钮」，也避开子元素（图标）偏移
    const el = origin.currentTarget
    return el instanceof Element ? centerOf(el) : { x: origin.clientX, y: origin.clientY }
  }
  if (origin instanceof Element) return centerOf(origin)
  if (origin) return origin
  return { x: window.innerWidth, y: 0 }
}

function geometry(point: { x: number; y: number }): WipeGeometry {
  const w = window.innerWidth
  const h = window.innerHeight
  const x = point.x < w / 2 ? 0 : w
  const y = point.y < h / 2 ? 0 : h
  // +2% 余量：腿长正好等于 W+H 时斜边会正切对角顶点，边缘一两个像素可能被裁掉
  const leg = (w + h) * 1.02
  return {
    x,
    y,
    ax: x === 0 ? leg : -leg,
    ay: 0,
    bx: 0,
    by: y === 0 ? leg : -leg,
  }
}

/**
 * 带斜扫动画地执行一次 DOM 更新（更新里只改主题类，务必保持同步）。
 * @param update 同步落主题的回调，由 View Transitions 在快照之间调用
 * @param origin 动画起点来源，缺省按右上角算
 */
export function wipeTheme(update: () => void, origin?: ThemeOrigin): void {
  const doc = document as unknown as {
    startViewTransition?: (callback: () => void) => ViewTransitionLike
  }
  const reducedMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches
  if (reducedMotion || typeof doc.startViewTransition !== 'function') {
    update()
    return
  }

  const g = geometry(originPoint(origin))
  const root = document.documentElement
  const set = (name: string, value: string): void => root.style.setProperty(name, value)
  set('--wipe-ms', `${WIPE_MS}ms`)
  set('--wipe-x', `${g.x}px`)
  set('--wipe-y', `${g.y}px`)
  set('--wipe-ax', `${g.ax}px`)
  set('--wipe-ay', `${g.ay}px`)
  set('--wipe-bx', `${g.bx}px`)
  set('--wipe-by', `${g.by}px`)

  const clear = (): void => {
    for (const name of VARS) root.style.removeProperty(name)
  }

  const mine = ++generation
  try {
    const transition = doc.startViewTransition.call(document, update)
    // 连点第二次时上一段过渡会被跳过，finished 以 reject 结束，属正常流程
    void transition.finished
      .catch(() => {
        /* 跳过/中断：无需处理 */
      })
      .finally(() => {
        // 中途又起了一段新过渡就交给它收尾，别把它的 --wipe-* 一起清掉
        if (mine === generation) clear()
      })
  } catch {
    // startViewTransition 本身抛错（例如文档不可见）时兜底为瞬切
    clear()
    update()
  }
}

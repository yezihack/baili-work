/**
 * 数值补间：把「数字突变」变成「数字滚动」，只做计数动画，不引入动画库。
 *
 * 触发时机完全由数据变化决定（不主动播放），符合「只响应用户操作」的原则：
 * 用户勾选任务 → 计数变化 → 数字滚动一下。
 *
 * 缓动取 easeOutQuart，起步快、尾巴收敛，视觉上接近 spring 而不回弹。
 */
import { onBeforeUnmount, ref, watch, type Ref } from 'vue'

function easeOutQuart(t: number): number {
  return 1 - Math.pow(1 - t, 4)
}

/** 按精度收敛，精度 0 时取整（仪表盘的百分比 / GB 需要保留小数） */
function quantize(v: number, precision: number): number {
  if (precision <= 0) return Math.round(v)
  return Number(v.toFixed(precision))
}

/**
 * 跟随 source 的变化做补间，返回用于展示的 ref。
 * @param source 目标值
 * @param duration 过渡时长（ms），建议 320–480
 * @param precision 小数位数，0 表示取整
 */
export function useCountUp(source: Ref<number>, duration = 420, precision = 0): Ref<number> {
  const shown = ref(source.value)
  let raf = 0
  let settle = 0

  watch(source, (to) => {
    const from = shown.value
    if (from === to) return
    if (typeof requestAnimationFrame !== 'function') {
      shown.value = to
      return
    }
    cancelAnimationFrame(raf)
    // 兜底：窗口隐藏 / 掉帧导致 rAF 停摆时，也要在时长后落到终值，不能卡在中间数
    window.clearTimeout(settle)
    settle = window.setTimeout(() => (shown.value = to), duration + 80)
    const start = performance.now()
    const step = (now: number): void => {
      // rAF 的时间戳理论上单调递增，但虚拟时间 / 时钟漂移下可能早于 start，
      // 夹紧到 [0,1] 才不会算出负的进度、把数字甩到负数去
      const p = Math.max(0, Math.min(1, (now - start) / duration))
      if (p >= 1) {
        shown.value = to
        return
      }
      shown.value = quantize(from + (to - from) * easeOutQuart(p), precision)
      raf = requestAnimationFrame(step)
    }
    raf = requestAnimationFrame(step)
  })

  onBeforeUnmount(() => {
    cancelAnimationFrame(raf)
    window.clearTimeout(settle)
  })
  return shown
}

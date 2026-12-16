/**
 * IME 输入法组合态守卫工具（遵循 Modern Web Guidance `ime-safe-enter-submit`）。
 *
 * 在中文 / 日文 / 韩文输入法拼写阶段按 Enter 确认候选词时，Chromium / Edge 会报告
 * `isComposing === true` 或 `keyCode === 229`。所有自定义 Enter 监听必须用此守卫，
 * 避免选词确认误触发提交或跳转。
 */

export function isImeComposing(event) {
  if (!event) return false
  return Boolean(event.isComposing || event.keyCode === 229)
}

export function isPlainEnter(event) {
  if (!event) return false
  if (event.key !== 'Enter') return false
  if (event.shiftKey || event.ctrlKey || event.metaKey || event.altKey) return false
  return !isImeComposing(event)
}

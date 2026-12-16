/**
 * 全站桌面快捷键解析器（纯函数，便于单测）。
 * 支持 Ctrl/Cmd + K / W / B / , / 1..9 / Tab / Shift+Tab。
 */

import { isImeComposing } from './ime.js'

export function isEditableTarget(target) {
  if (!target || typeof target !== 'object') return false
  const tag = String(target.tagName || '').toUpperCase()
  if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT') return true
  return Boolean(target.isContentEditable)
}

/**
 * 解析全局键盘事件，返回语义动作对象或 null。
 * 注意：Ctrl+K、Ctrl+B、Ctrl+W、Ctrl+, 在输入框中也可触发（符合桌面工作台直觉），
 * Ctrl+1~9 在可编辑输入框内默认放行，避免影响浏览器/编辑器组合输入。
 */
export function resolveGlobalShortcut(event) {
  if (!event || isImeComposing(event)) return null
  const mod = Boolean(event.ctrlKey || event.metaKey)
  if (!mod || event.altKey) return null

  const key = String(event.key || '')
  const lower = key.toLowerCase()

  if (lower === 'k' && !event.shiftKey) return { type: 'command-palette' }
  if (lower === 'w' && !event.shiftKey) return { type: 'close-tab' }
  if (lower === 'b' && !event.shiftKey) return { type: 'toggle-sidebar' }
  if (key === ',' && !event.shiftKey) return { type: 'open-settings' }

  if (key === 'Tab') {
    return { type: event.shiftKey ? 'prev-tab' : 'next-tab' }
  }

  if (!event.shiftKey && /^[1-9]$/.test(key) && !isEditableTarget(event.target)) {
    return { type: 'goto-tab', index: Number(key) - 1 }
  }

  return null
}

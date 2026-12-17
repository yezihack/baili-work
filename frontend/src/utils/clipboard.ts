/**
 * 往系统剪贴板写一段文本。
 *
 * 两条通道，按可靠性与副作用排序：
 *  1. 异步 Clipboard API —— WebView2 里应用跑在 localhost（安全上下文），可用；
 *     但它要求文档获得焦点，窗口失焦或被策略拦截时会抛 NotAllowedError；
 *  2. 临时 textarea + execCommand('copy') —— 老内核与失焦场景的兜底，
 *     在用户点击手势的同步调用栈里始终有效。
 *
 * 两条都失败才抛错，让调用方自己决定是提示还是静默。
 */
import { t } from '@/i18n'

export async function copyText(text: string): Promise<void> {
  if (!text) throw new Error(t('clipboard.empty'))

  const clip = navigator.clipboard
  if (clip?.writeText) {
    try {
      await clip.writeText(text)
      return
    } catch {
      // 落到下面的兜底通道，不在这里提示失败
    }
  }

  fallbackCopy(text)
}

/** 兜底：造一个不可见的 textarea 选中后复制，用完即删 */
function fallbackCopy(text: string): void {
  const ta = document.createElement('textarea')
  ta.value = text
  ta.setAttribute('readonly', '')
  // 固定定位 + 零不透明：插入瞬间不会让页面跳动，也不会闪出一帧输入框
  ta.style.position = 'fixed'
  ta.style.top = '0'
  ta.style.left = '0'
  ta.style.width = '1px'
  ta.style.height = '1px'
  ta.style.padding = '0'
  ta.style.border = 'none'
  ta.style.opacity = '0'
  ta.style.pointerEvents = 'none'
  document.body.appendChild(ta)

  // 记下用户原本的选区：复制不该顺手清掉他在别处选中的文字
  const sel = document.getSelection()
  const prev = sel && sel.rangeCount > 0 ? sel.getRangeAt(0).cloneRange() : null

  ta.select()
  ta.setSelectionRange(0, text.length)

  let ok = false
  try {
    ok = document.execCommand('copy')
  } catch {
    ok = false
  }

  ta.remove()
  if (prev && sel) {
    sel.removeAllRanges()
    sel.addRange(prev)
  }

  if (!ok) throw new Error(t('clipboard.denied'))
}

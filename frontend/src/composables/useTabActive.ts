import { onActivated, onBeforeUnmount, onDeactivated, onMounted, ref, type Ref } from 'vue'

/**
 * 视图活跃态感知：结合 KeepAlive 激活/失活与页面可见性，
 * 供轮询视图与 ECharts 在后台标签页或窗口隐藏时自动暂停重算/请求。
 */
export function useTabActive(onChange?: (active: boolean) => void): Ref<boolean> {
  const keepAliveActive = ref(true)
  const docVisible = ref(typeof document === 'undefined' ? true : document.visibilityState !== 'hidden')
  const isActive = ref(keepAliveActive.value && docVisible.value)

  function sync(): void {
    const next = keepAliveActive.value && docVisible.value
    if (next !== isActive.value) {
      isActive.value = next
      onChange?.(next)
    }
  }

  function onVisibilityChange(): void {
    docVisible.value = document.visibilityState !== 'hidden'
    sync()
  }

  onMounted(() => {
    document.addEventListener('visibilitychange', onVisibilityChange)
    keepAliveActive.value = true
    sync()
  })

  onActivated(() => {
    keepAliveActive.value = true
    sync()
  })

  onDeactivated(() => {
    keepAliveActive.value = false
    sync()
  })

  onBeforeUnmount(() => {
    document.removeEventListener('visibilitychange', onVisibilityChange)
    keepAliveActive.value = false
    isActive.value = false
  })

  return isActive
}

/**
 * 共享时钟：倒计时需要随时间自己走字，但所有卡片/节点共用一个定时器，
 * 避免每个组件各开一个 setInterval。
 */
import { getCurrentScope, onScopeDispose, ref, type Ref } from 'vue'

const sharedNow = ref(Date.now())
let ticker: ReturnType<typeof setInterval> | null = null
let users = 0

/**
 * 拿到每 30 秒（默认）跳一次的共享时间戳；组件卸载时自动退订，
 * 最后一个订阅者退出时清掉定时器。
 */
export function useNowTick(intervalMs = 30_000): Ref<number> {
  users++
  if (!ticker) {
    sharedNow.value = Date.now()
    ticker = setInterval(() => {
      sharedNow.value = Date.now()
    }, intervalMs)
  }
  if (getCurrentScope()) {
    onScopeDispose(() => {
      users = Math.max(0, users - 1)
      if (users === 0 && ticker) {
        clearInterval(ticker)
        ticker = null
      }
    })
  }
  return sharedNow
}

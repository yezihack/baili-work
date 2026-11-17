/**
 * 榜单 / 收藏视图的展示模式（列表 / 卡片）。
 *
 * 这是纯展示偏好，与业务数据无关，因此独立成一个模块级状态：
 *  - 模块级 ref 让所有榜单标签页与收藏页共享同一份状态，
 *    在任一页切换，其余已打开的标签页即时同步；
 *  - 同步写入 localStorage，重启应用后保留用户选择；
 *  - 存储被禁用（隐私模式等）时静默降级，仅影响持久化，不影响本次切换。
 */
import { ref, watch } from 'vue'

export type TrendViewMode = 'list' | 'card'

const STORAGE_KEY = 'bailiwork.trend.view-mode'

function readInitial(): TrendViewMode {
  try {
    return localStorage.getItem(STORAGE_KEY) === 'card' ? 'card' : 'list'
  } catch {
    return 'list'
  }
}

/** 所有榜单视图与收藏页共享的展示模式 */
export const trendViewMode = ref<TrendViewMode>(readInitial())

watch(trendViewMode, (mode) => {
  try {
    localStorage.setItem(STORAGE_KEY, mode)
  } catch {
    // 忽略：持久化失败不影响当前会话的切换
  }
})

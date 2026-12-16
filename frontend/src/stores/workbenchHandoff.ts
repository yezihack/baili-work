import { defineStore } from 'pinia'
import { ref } from 'vue'

/**
 * 跨模块一次性交接与全局命令面板状态。
 *
 * 沿用 investHandoff 的一次性消费模式：目标页面读取后立即清空，
 * 避免切换回页面时重复触发跳转或检索。
 */
export const useWorkbenchHandoffStore = defineStore('workbenchHandoff', () => {
  /** 跳转到笔记页后自动打开并定位的笔记 ID */
  const pendingNoteId = ref<number>(0)
  /** 跳转到「最新 AI 资讯」页后自动带入搜索的关键词 */
  const pendingNewsQuery = ref<string>('')
  /** 全局命令面板开关信号（单调递增，便于任意位置触发打开） */
  const paletteRequestSeq = ref<number>(0)

  function setPendingNoteId(id: number): void {
    pendingNoteId.value = id > 0 ? id : 0
  }

  function takePendingNoteId(): number {
    const id = pendingNoteId.value
    pendingNoteId.value = 0
    return id
  }

  function setPendingNewsQuery(q: string): void {
    pendingNewsQuery.value = q.trim()
  }

  function takePendingNewsQuery(): string {
    const q = pendingNewsQuery.value
    pendingNewsQuery.value = ''
    return q
  }

  function requestOpenPalette(): void {
    paletteRequestSeq.value++
  }

  return {
    pendingNoteId,
    pendingNewsQuery,
    paletteRequestSeq,
    setPendingNoteId,
    takePendingNoteId,
    setPendingNewsQuery,
    takePendingNewsQuery,
    requestOpenPalette,
  }
})

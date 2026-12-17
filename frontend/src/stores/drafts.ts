import { defineStore } from 'pinia'
import { ref } from 'vue'

export interface NoteDraftSnapshot {
  selectedId: number
  title: string
  body: string
  tagsText: string
  keyword: string
  activeTag: string
  dirty: boolean
}

export interface TodoFilterSnapshot {
  viewMode: 'list' | 'board'
  statusTab: string
  ageFilter?: 'all' | 'recent' | 'd3' | 'd7' | 'm1'
  archiveTab?: 'done' | 'frozen' | 'dropped' | 'failed' | null
  keyword: string
  selectedTag: string
  composerDraft: string
}

/**
 * 视图草稿与筛选快照 Store：
 * 配合 LRU <KeepAlive :max="6"> 使用。当久未访问的标签被淘汰卸载后，
 * 笔记未保存草稿、TODO 录入输入与筛选条件不会丢失，再次切回时无缝恢复。
 */
export const useDraftsStore = defineStore('drafts', () => {
  const noteDraft = ref<NoteDraftSnapshot | null>(null)
  const todoFilter = ref<TodoFilterSnapshot | null>(null)
  const stockMarketFilter = ref<{
    exchange: string
    board: string
    industry: string
    keyword: string
    onlyWatched: boolean
  } | null>(null)

  function saveNoteDraft(snapshot: NoteDraftSnapshot | null): void {
    noteDraft.value = snapshot
  }

  function saveTodoFilter(snapshot: TodoFilterSnapshot): void {
    todoFilter.value = snapshot
  }

  function saveStockMarketFilter(snapshot: {
    exchange: string
    board: string
    industry: string
    keyword: string
    onlyWatched: boolean
  }): void {
    stockMarketFilter.value = snapshot
  }

  return {
    noteDraft,
    todoFilter,
    stockMarketFilter,
    saveNoteDraft,
    saveTodoFilter,
    saveStockMarketFilter,
  }
})

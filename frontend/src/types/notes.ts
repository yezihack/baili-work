/** 一篇笔记的领域模型（与 internal/note.Note 对齐）。 */
export interface Note {
  id: number
  title: string
  body: string
  tags: string[]
  createdAt: number
  updatedAt: number
  deletedAt: number
}

/** 笔记列表项：只带摘要，不加载整篇正文。 */
export interface NoteSummary {
  id: number
  title: string
  tags: string[]
  excerpt: string
  createdAt: number
  updatedAt: number
  deletedAt: number
}

/** 列表筛选选项。 */
export interface NoteListOptions {
  query?: string
  tag?: string
  includeDeleted?: boolean
}

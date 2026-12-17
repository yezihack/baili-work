export interface PoemExcerpt {
  /** 选中经典句在原 content 数组中的下标（升序，1 或 2 项） */
  indices: number[]
  /** 选中的 1–2 句诗文本 */
  lines: string[]
  /** 全诗有效行数 */
  totalLines: number
  /** 是否还有更多诗句可供点击展开 */
  hasMore: boolean
}

/** 从全诗正文数组中挑选 1–2 句最具代表性的经典句用于默认展示 */
export declare function selectPoemExcerpt(content: string[] | null | undefined): PoemExcerpt

export type BadgeCategoryKey = 'todo' | 'checkin' | 'health'

export interface BadgeCatalogEntry {
  id: string
  name: string
  category: BadgeCategoryKey
  description: string
  icon: string
  unit: string
  target: number
  metric: string
  step: number
}

export const BADGE_CATEGORY_TODO: BadgeCategoryKey
export const BADGE_CATEGORY_CHECKIN: BadgeCategoryKey
export const BADGE_CATEGORY_HEALTH: BadgeCategoryKey
export const BADGE_CATALOG: BadgeCatalogEntry[]
export const BADGE_TOTAL: number
export const BADGE_GROUPS: Array<{ key: BadgeCategoryKey; label: string }>

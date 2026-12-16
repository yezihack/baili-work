export interface CommandPaletteItem {
  id: string
  title: string
  subtitle?: string
  group: string
  icon?: string
  shortcut?: string
  badge?: string
  keywords?: string
  isOpen?: boolean
  priority?: number
  run: () => void | Promise<void>
}

export function aliasesForView(viewKey: string): string
export function rankCommandItems<T extends Pick<CommandPaletteItem, 'title' | 'subtitle' | 'group' | 'keywords' | 'isOpen' | 'priority'>>(
  items: T[],
  rawQuery: string,
): T[]

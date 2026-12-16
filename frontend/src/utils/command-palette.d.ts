export interface CommandPaletteItem {
  id: string
  title: string
  subtitle?: string
  group: string
  icon?: string
  shortcut?: string
  keywords?: string
  isOpen?: boolean
  priority?: number
  run: () => void
}

export function aliasesForView(viewKey: string): string
export function rankCommandItems<T extends Pick<CommandPaletteItem, 'title' | 'subtitle' | 'group' | 'keywords' | 'isOpen' | 'priority'>>(
  items: T[],
  rawQuery: string,
): T[]

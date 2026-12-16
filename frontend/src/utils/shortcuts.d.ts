export type GlobalShortcutAction =
  | { type: 'command-palette' }
  | { type: 'close-tab' }
  | { type: 'toggle-sidebar' }
  | { type: 'open-settings' }
  | { type: 'next-tab' }
  | { type: 'prev-tab' }
  | { type: 'goto-tab'; index: number }

export function isEditableTarget(target: EventTarget | null | undefined): boolean
export function resolveGlobalShortcut(event: KeyboardEvent | Record<string, unknown>): GlobalShortcutAction | null

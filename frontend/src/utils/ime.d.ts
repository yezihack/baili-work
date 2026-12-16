export function isImeComposing(event: { isComposing?: boolean; keyCode?: number } | null | undefined): boolean
export function isPlainEnter(
  event:
    | {
        key?: string
        shiftKey?: boolean
        ctrlKey?: boolean
        metaKey?: boolean
        altKey?: boolean
        isComposing?: boolean
        keyCode?: number
      }
    | null
    | undefined,
): boolean

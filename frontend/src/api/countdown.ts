/**
 * 独立倒计时数据层：Wails 运行时走后端 Go 绑定，浏览器预览走 preview-countdown。
 * 写操作统一由后端广播 countdown:updated 后按需刷新。
 */
import {
  CountdownAdd as GoCountdownAdd,
  CountdownArchive as GoCountdownArchive,
  CountdownDashboard as GoCountdownDashboard,
  CountdownDelete as GoCountdownDelete,
  CountdownList as GoCountdownList,
  CountdownOccurrences as GoCountdownOccurrences,
  CountdownPreview as GoCountdownPreview,
  CountdownSetPinned as GoCountdownSetPinned,
  CountdownUnarchive as GoCountdownUnarchive,
  CountdownUpdate as GoCountdownUpdate,
} from '../../wailsjs/go/app/App'
import { countdown as GoModels } from '../../wailsjs/go/models'
import { EventsOn } from '../../wailsjs/runtime/runtime'
import { isWailsRuntime } from '@/api/backend'
import { previewCountdownService } from '@/api/preview-countdown'
import type {
  CountdownCalendarOccurrence,
  CountdownDetail,
  CountdownInput,
  CountdownPreviewOccurrence,
  CountdownReminderEvent,
} from '@/types/countdown'

export interface CountdownEventHandlers {
  onUpdated?: () => void
  onRemind?: (ev: CountdownReminderEvent) => void
}

const previewUpdatedHandlers = new Set<() => void>()

function emitPreviewUpdated(): void {
  if (isWailsRuntime()) return
  previewUpdatedHandlers.forEach((fn) => fn())
}

function toGoInput(input: CountdownInput): GoModels.Input {
  return GoModels.Input.createFrom(input)
}

export function subscribeCountdownEvents(handlers: CountdownEventHandlers): () => void {
  const offs: Array<() => void> = []
  if (isWailsRuntime()) {
    if (handlers.onUpdated) {
      offs.push(EventsOn('countdown:updated', handlers.onUpdated))
    }
    if (handlers.onRemind) {
      offs.push(
        EventsOn('countdown:remind', (payload: unknown) => {
          if (payload && typeof payload === 'object') {
            handlers.onRemind?.(payload as CountdownReminderEvent)
          }
        }),
      )
    }
  } else if (handlers.onUpdated) {
    previewUpdatedHandlers.add(handlers.onUpdated)
    offs.push(() => previewUpdatedHandlers.delete(handlers.onUpdated!))
  }
  return () => {
    offs.forEach((fn) => fn())
  }
}

export async function loadCountdowns(includeArchived = false): Promise<CountdownDetail[]> {
  if (isWailsRuntime()) {
    return (await GoCountdownList(includeArchived)) as unknown as CountdownDetail[]
  }
  return previewCountdownService.list(includeArchived)
}

export async function loadDashboardCountdowns(): Promise<CountdownDetail[]> {
  if (isWailsRuntime()) {
    return (await GoCountdownDashboard()) as unknown as CountdownDetail[]
  }
  return previewCountdownService.dashboard()
}

export async function loadCountdownOccurrences(
  startDate: string,
  endDate: string,
): Promise<CountdownCalendarOccurrence[]> {
  if (isWailsRuntime()) {
    return (await GoCountdownOccurrences(startDate, endDate)) as unknown as CountdownCalendarOccurrence[]
  }
  return previewCountdownService.occurrences(startDate, endDate)
}

export async function previewCountdownInput(
  input: CountdownInput,
): Promise<CountdownPreviewOccurrence[]> {
  if (isWailsRuntime()) {
    return (await GoCountdownPreview(toGoInput(input))) as unknown as CountdownPreviewOccurrence[]
  }
  return previewCountdownService.preview(input)
}

export async function addCountdown(input: CountdownInput): Promise<CountdownDetail> {
  if (isWailsRuntime()) {
    return (await GoCountdownAdd(toGoInput(input))) as unknown as CountdownDetail
  }
  const res = previewCountdownService.add(input)
  emitPreviewUpdated()
  return res
}

export async function updateCountdown(id: number, input: CountdownInput): Promise<CountdownDetail> {
  if (isWailsRuntime()) {
    return (await GoCountdownUpdate(id, toGoInput(input))) as unknown as CountdownDetail
  }
  const res = previewCountdownService.update(id, input)
  emitPreviewUpdated()
  return res
}

export async function deleteCountdown(id: number): Promise<void> {
  if (isWailsRuntime()) {
    await GoCountdownDelete(id)
    return
  }
  previewCountdownService.remove(id)
  emitPreviewUpdated()
}

export async function setCountdownPinned(id: number, pinned: boolean): Promise<void> {
  if (isWailsRuntime()) {
    await GoCountdownSetPinned(id, pinned)
    return
  }
  previewCountdownService.setPinned(id, pinned)
  emitPreviewUpdated()
}

export async function archiveCountdown(id: number): Promise<void> {
  if (isWailsRuntime()) {
    await GoCountdownArchive(id)
    return
  }
  previewCountdownService.archive(id)
  emitPreviewUpdated()
}

export async function unarchiveCountdown(id: number): Promise<void> {
  if (isWailsRuntime()) {
    await GoCountdownUnarchive(id)
    return
  }
  previewCountdownService.unarchive(id)
  emitPreviewUpdated()
}

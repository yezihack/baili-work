/**
 * 独立打卡的数据层：Wails 运行时走后端，浏览器预览走 preview-checkin。
 * 前端不直接 fetch/axios；写操作由后端广播 checkin:updated 后统一重拉。
 */
import {
  CheckinDo as GoCheckinDo,
  CheckinGoalAdd as GoCheckinGoalAdd,
  CheckinGoalArchive as GoCheckinGoalArchive,
  CheckinGoalList as GoCheckinGoalList,
  CheckinGoalRenew as GoCheckinGoalRenew,
  CheckinGoalUnarchive as GoCheckinGoalUnarchive,
  CheckinHeatmap as GoCheckinHeatmap,
  CheckinUndo as GoCheckinUndo,
} from '../../wailsjs/go/app/App'
import { EventsOn } from '../../wailsjs/runtime/runtime'
import { isWailsRuntime } from '@/api/backend'
import { previewCheckinService } from '@/api/preview-checkin'
import type {
  CheckinGoal,
  CheckinGoalDetail,
  CheckinHeatmap,
  CheckinRecord,
} from '@/types/checkin'

type CheckinHandler = () => void
const previewHandlers = new Set<CheckinHandler>()

function emitLocalIfPreview(): void {
  if (isWailsRuntime()) return
  previewHandlers.forEach((h) => h())
}

export function subscribeCheckinEvents(handler: CheckinHandler): () => void {
  if (isWailsRuntime()) {
    return EventsOn('checkin:updated', handler)
  }
  previewHandlers.add(handler)
  return () => previewHandlers.delete(handler)
}

export async function addCheckinGoal(title: string, durationDays: number): Promise<CheckinGoal> {
  if (isWailsRuntime()) {
    return (await GoCheckinGoalAdd(title, durationDays)) as unknown as CheckinGoal
  }
  const goal = previewCheckinService.add(title, durationDays)
  emitLocalIfPreview()
  return goal
}

export async function loadCheckinGoals(includeArchived = false): Promise<CheckinGoalDetail[]> {
  if (isWailsRuntime()) {
    return (await GoCheckinGoalList(includeArchived)) as unknown as CheckinGoalDetail[]
  }
  return previewCheckinService.list(includeArchived)
}

export async function renewCheckinGoal(id: number): Promise<void> {
  if (isWailsRuntime()) {
    await GoCheckinGoalRenew(id)
    return
  }
  previewCheckinService.renew(id)
  emitLocalIfPreview()
}

export async function archiveCheckinGoal(id: number): Promise<void> {
  if (isWailsRuntime()) {
    await GoCheckinGoalArchive(id)
    return
  }
  previewCheckinService.archive(id)
  emitLocalIfPreview()
}

export async function unarchiveCheckinGoal(id: number): Promise<void> {
  if (isWailsRuntime()) {
    await GoCheckinGoalUnarchive(id)
    return
  }
  previewCheckinService.unarchive(id)
  emitLocalIfPreview()
}

/** day 为空表示今天；填过去日期即补签 */
export async function doCheckin(goalId: number, day = ''): Promise<CheckinRecord> {
  if (isWailsRuntime()) {
    return (await GoCheckinDo(goalId, day)) as unknown as CheckinRecord
  }
  const record = previewCheckinService.checkin(goalId, day)
  emitLocalIfPreview()
  return record
}

export async function undoCheckinRecord(recordId: number): Promise<void> {
  if (isWailsRuntime()) {
    await GoCheckinUndo(recordId)
    return
  }
  previewCheckinService.undo(recordId)
  emitLocalIfPreview()
}

export async function loadCheckinHeatmap(): Promise<CheckinHeatmap> {
  if (isWailsRuntime()) {
    return (await GoCheckinHeatmap()) as unknown as CheckinHeatmap
  }
  return previewCheckinService.heatmap()
}

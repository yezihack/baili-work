/**
 * 工作台粘合层与备份恢复 API 封装（统一走 Wails 自动生成的 Go 绑定）。
 */
import { h } from 'vue'
import { ElMessage, ElNotification } from 'element-plus'

import {
  BackupCancelPending,
  BackupExport,
  BackupOverview,
  BackupSelectAndInspect,
  BackupStageRestore,
  WorkbenchSearch,
} from '../../wailsjs/go/app/App'
import { EventsOn } from '../../wailsjs/runtime/runtime'
import { isWailsRuntime, noteCreate, noteUpdate } from '@/api/backend'
import { addTask, setTaskNote } from '@/api/todo'
import { t } from '@/i18n'
import { useNavigationStore } from '@/stores/navigation'
import { useTabsStore } from '@/stores/tabs'
import { useWorkbenchHandoffStore } from '@/stores/workbenchHandoff'
import type {
  AINewsResetAlert,
  BackupExportResult,
  BackupInspectResult,
  BackupOverviewInfo,
  BackupPendingInfo,
  WorkbenchSearchResult,
} from '@/types/workbench'
import type { NoteDraftPayload, TodoDraftPayload } from '@/utils/workbench-handoff'

export async function searchWorkbench(
  query: string,
  limitPerKind = 5,
): Promise<WorkbenchSearchResult> {
  const q = query.trim()
  if (!q || !isWailsRuntime()) {
    return { query: q, hits: [] }
  }
  const raw = await WorkbenchSearch(q, limitPerKind)
  return raw as unknown as WorkbenchSearchResult
}

export async function fetchBackupOverview(): Promise<BackupOverviewInfo> {
  if (!isWailsRuntime()) {
    return {
      userDir: '~/.bailiwork',
      databaseBytes: 0,
      notesAssetCount: 0,
      notesAssetBytes: 0,
      hasConfigFile: false,
      pending: null,
      autoBackups: [],
    }
  }
  const raw = await BackupOverview()
  return raw as unknown as BackupOverviewInfo
}

export async function exportWorkbenchBackup(
  includeSecrets: boolean,
): Promise<BackupExportResult | null> {
  if (!isWailsRuntime()) {
    throw new Error(t('common.previewUnsupported'))
  }
  const raw = await BackupExport(includeSecrets)
  return (raw as unknown as BackupExportResult | null) ?? null
}

export async function selectAndInspectBackup(): Promise<BackupInspectResult | null> {
  if (!isWailsRuntime()) {
    throw new Error(t('common.previewUnsupported'))
  }
  const raw = await BackupSelectAndInspect()
  return (raw as unknown as BackupInspectResult | null) ?? null
}

export async function stageWorkbenchRestore(zipPath: string): Promise<BackupPendingInfo> {
  if (!isWailsRuntime()) {
    throw new Error(t('common.previewUnsupported'))
  }
  const raw = await BackupStageRestore(zipPath)
  return raw as unknown as BackupPendingInfo
}

export async function cancelPendingRestore(): Promise<void> {
  if (!isWailsRuntime()) return
  await BackupCancelPending()
}

export function subscribeAINewsResetAlert(handler: (alert: AINewsResetAlert) => void): () => void {
  if (!isWailsRuntime()) return () => {}
  return EventsOn('ainews:reset:alert', (payload: unknown) => {
    if (payload && typeof payload === 'object') {
      handler(payload as AINewsResetAlert)
    }
  })
}

/** 订阅系统托盘右键菜单触发的页面跳转事件（由 Go 侧 tray:navigate 广播）。 */
export function subscribeTrayNavigate(handler: (viewKey: string) => void): () => void {
  if (!isWailsRuntime()) return () => {}
  return EventsOn('tray:navigate', (payload: unknown) => {
    if (typeof payload === 'string' && payload.trim()) {
      handler(payload.trim())
    }
  })
}

/** 订阅系统托盘右键菜单触发的主题切换事件（由 Go 侧 tray:theme 广播）。 */
export function subscribeTrayTheme(handler: (theme: string) => void): () => void {
  if (!isWailsRuntime()) return () => {}
  return EventsOn('tray:theme', (payload: unknown) => {
    if (typeof payload === 'string' && payload.trim()) {
      handler(payload.trim())
    }
  })
}

/** 订阅开机启动开关变化事件（如在系统托盘直接勾选/取消），保持设置页实时同步。 */
export function subscribeAutoStartChanged(handler: (enabled: boolean) => void): () => void {
  if (!isWailsRuntime()) return () => {}
  return EventsOn('settings:autostart:changed', (payload: unknown) => {
    if (typeof payload === 'boolean') {
      handler(payload)
    }
  })
}

/** 按 viewKey 打开指定工作台页面（受导航树与模块插拔开关约束）。 */
export function openWorkbenchView(viewKey: string): boolean {
  const navStore = useNavigationStore()
  const tabsStore = useTabsStore()
  const node = navStore.findByViewKey(viewKey)
  if (!node) return false
  tabsStore.openFromNode(node, navStore.parentOf(node.id)?.label)
  navStore.setCurrentByViewKey(viewKey)
  return true
}

/**
 * 静默将外部条目转存为笔记，并弹出带「立即查看」入口的通知，不打断当前阅读。
 */
export async function saveDraftAsNote(draft: NoteDraftPayload): Promise<number> {
  const created = await noteCreate(draft.title)
  await noteUpdate(created.id, draft.title, draft.body, draft.tags)

  const handoff = useWorkbenchHandoffStore()
  ElNotification({
    title: t('workbench.savedAsNote', { title: '' }).replace(/[：:]\s*$/, ''),
    type: 'success',
    duration: 4500,
    message: h('div', { class: 'flex items-center justify-between gap-3 text-xs' }, [
      h('span', { class: 'truncate' }, draft.title),
      h(
        'button',
        {
          type: 'button',
          class: 'shrink-0 font-medium text-brand-400 hover:underline',
          onClick: () => {
            handoff.setPendingNoteId(created.id)
            openWorkbenchView('notes')
          },
        },
        t('common.view'),
      ),
    ]),
  })
  return created.id
}

/**
 * 静默将外部条目加入 TODO（并写入摘要/链接备注），弹出带「去待办」入口的通知。
 */
export async function saveDraftAsTodo(draft: TodoDraftPayload): Promise<number> {
  const task = await addTask(draft.title, 0, 0)
  if (draft.note) {
    await setTaskNote(task.id, draft.note)
  }

  ElNotification({
    title: t('workbench.savedAsTodo', { title: '' }).replace(/[：:]\s*$/, ''),
    type: 'success',
    duration: 4500,
    message: h('div', { class: 'flex items-center justify-between gap-3 text-xs' }, [
      h('span', { class: 'truncate' }, draft.title),
      h(
        'button',
        {
          type: 'button',
          class: 'shrink-0 font-medium text-brand-400 hover:underline',
          onClick: () => {
            openWorkbenchView('todo')
          },
        },
        t('common.view'),
      ),
    ]),
  })
  return task.id
}

/** 快捷保存反馈（无跳转按钮的轻提示） */
export function notifyActionError(prefix: string, err: unknown): void {
  ElMessage.error(
    t('workbench.actionFailed', {
      action: prefix,
      error: err instanceof Error ? err.message : String(err),
    }),
  )
}

/**
 * 工作台全局检索、AI 额度重置提醒、数据备份与恢复的数据类型。
 */

export type WorkbenchHitKind = 'note' | 'todo' | 'favorite' | 'holding'

export interface WorkbenchSearchHit {
  kind: WorkbenchHitKind
  id: string
  title: string
  subtitle: string
  viewKey: string
  extra?: string
}

export interface WorkbenchSearchResult {
  query: string
  hits: WorkbenchSearchHit[]
}

export interface AINewsNotifySettings {
  enabled: boolean
  intervalMinutes: number
  providers: string[]
}

export interface AINewsResetAlert {
  provider: string
  providerName: string
  eventId: string
  title: string
  displayLabel: string
  status: string
  scope: string
  url: string
}

export interface BackupFileEntry {
  path: string
  size: number
  sha256: string
}

export interface BackupManifest {
  schemaVersion: number
  appVersion: string
  createdAt: string
  includesSecrets: boolean
  files: BackupFileEntry[]
}

export interface BackupLocalRecord {
  name: string
  path: string
  bytes: number
  modifiedAt: string
}

export interface BackupPendingInfo {
  sourceZip: string
  preRestoreBackup: string
  stagedAt: string
  manifest: BackupManifest
}

export interface BackupOverviewInfo {
  userDir: string
  databaseBytes: number
  notesAssetCount: number
  notesAssetBytes: number
  hasConfigFile: boolean
  pending?: BackupPendingInfo | null
  autoBackups: BackupLocalRecord[]
}

export interface BackupExportResult {
  zipPath: string
  fileCount: number
  totalBytes: number
  zipBytes: number
  notesAssetCount: number
  includesSecrets: boolean
  createdAt: string
}

export interface BackupInspectResult {
  zipPath: string
  manifest: BackupManifest
  fileCount: number
  totalBytes: number
  notesAssetCount: number
}

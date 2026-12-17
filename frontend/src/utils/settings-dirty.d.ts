import type { AppSettings } from '@/types/settings'

export type SettingsTabKey = 'ai' | 'workspace' | 'automation' | 'data' | 'all'

export interface SettingsTabMeta {
  key: SettingsTabKey
  label: string
}

export interface SettingsSectionSnapshots {
  ai: string
  workspace: string
  automation: string
}

export interface SettingsDirtyState {
  dirty: boolean
  tabs: {
    ai: boolean
    workspace: boolean
    automation: boolean
  }
  dirtyLabels: string[]
}

export const SETTINGS_TABS: SettingsTabMeta[]
export const DEFAULT_SETTINGS_TAB: SettingsTabKey

export function normalizeSettingsTab(raw: unknown): SettingsTabKey
export function snapshotSettingsSections(settings: AppSettings): SettingsSectionSnapshots
export function diffSettingsDirty(
  current: AppSettings,
  savedSnapshot: SettingsSectionSnapshots | null,
): SettingsDirtyState

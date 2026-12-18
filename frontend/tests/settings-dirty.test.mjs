import test from 'node:test'
import assert from 'node:assert/strict'

import {
  DEFAULT_SETTINGS_TAB,
  SETTINGS_TABS,
  diffSettingsDirty,
  normalizeSettingsTab,
  snapshotSettingsSections,
} from '../src/utils/settings-dirty.js'

function sampleSettings() {
  return {
    ai: {
      enabled: true,
      timeoutSec: 60,
      candidates: [
        { name: 'Primary', protocol: 'openai', baseURL: 'https://api.example.com/v1', apiKey: 'sk-1', model: 'gpt-4o-mini' },
      ],
    },
    autoRefreshMinutes: 5,
    autoInterpretOnFetch: false,
    autoStart: true,
    autoUpdate: { enabled: true },
    resourceBar: {
      showCpu: true,
      showMemory: true,
      showVram: true,
      showTraffic: true,
      showMinimize: true,
      confirmOnQuit: true,
      taskbarMetric: 'vram',
      trafficBandwidthMbps: 0,
    },
    modules: {
      ainews: true,
      trendshift: true,
      todo: true,
      notes: true,
      invest: true,
      music: true,
      tools: true,
    },
    aiNewsNotify: {
      enabled: true,
      intervalMinutes: 10,
      providers: ['codex', 'claude'],
    },
  }
}

test('normalizeSettingsTab accepts known keys and falls back to default', () => {
  for (const t of SETTINGS_TABS) {
    assert.equal(normalizeSettingsTab(t.key), t.key)
  }
  assert.equal(normalizeSettingsTab('unknown'), DEFAULT_SETTINGS_TAB)
  assert.equal(normalizeSettingsTab(''), DEFAULT_SETTINGS_TAB)
  assert.equal(normalizeSettingsTab(null), DEFAULT_SETTINGS_TAB)
})

test('diffSettingsDirty reports clean when unchanged or provider checkbox order differs', () => {
  const base = sampleSettings()
  const snap = snapshotSettingsSections(base)

  const same = sampleSettings()
  same.aiNewsNotify.providers = ['claude', 'codex']
  const res = diffSettingsDirty(same, snap)

  assert.equal(res.dirty, false)
  assert.deepEqual(res.tabs, { ai: false, workspace: false, automation: false })
  assert.deepEqual(res.dirtyLabels, [])
})

test('diffSettingsDirty isolates dirty flags per section tab', () => {
  const base = sampleSettings()
  const snap = snapshotSettingsSections(base)

  const edited = sampleSettings()
  edited.resourceBar.showCpu = false
  edited.autoRefreshMinutes = 10

  const res = diffSettingsDirty(edited, snap)
  assert.equal(res.dirty, true)
  assert.deepEqual(res.tabs, { ai: false, workspace: true, automation: true })
  assert.deepEqual(res.dirtyLabels, ['模块与界面', '榜单与提醒'])
})

test('diffSettingsDirty detects AI candidate additions and edits', () => {
  const base = sampleSettings()
  const snap = snapshotSettingsSections(base)

  const edited = sampleSettings()
  edited.ai.candidates.push({ name: '', protocol: 'openai', baseURL: '', apiKey: '', model: '' })

  const res = diffSettingsDirty(edited, snap)
  assert.equal(res.dirty, true)
  assert.equal(res.tabs.ai, true)
  assert.equal(res.tabs.workspace, false)
  assert.equal(res.tabs.automation, false)
  assert.deepEqual(res.dirtyLabels, ['AI 模型'])
})

test('diffSettingsDirty returns clean when baseline snapshot is not yet loaded', () => {
  const res = diffSettingsDirty(sampleSettings(), null)
  assert.equal(res.dirty, false)
  assert.deepEqual(res.dirtyLabels, [])
})

test('diffSettingsDirty detects AI autoCheckEnabled and autoCheckIntervalMin changes', () => {
  const base = sampleSettings()
  base.ai.autoCheckEnabled = true
  base.ai.autoCheckIntervalMin = 60
  const snap = snapshotSettingsSections(base)

  const toggled = sampleSettings()
  toggled.ai.autoCheckEnabled = false
  toggled.ai.autoCheckIntervalMin = 60
  assert.equal(diffSettingsDirty(toggled, snap).tabs.ai, true)

  const changedInterval = sampleSettings()
  changedInterval.ai.autoCheckEnabled = true
  changedInterval.ai.autoCheckIntervalMin = 30
  assert.equal(diffSettingsDirty(changedInterval, snap).tabs.ai, true)
})

test('diffSettingsDirty detects showTraffic and trafficBandwidthMbps changes', () => {
  const base = sampleSettings()
  const snap = snapshotSettingsSections(base)

  const editedToggle = sampleSettings()
  editedToggle.resourceBar.showTraffic = false
  assert.equal(diffSettingsDirty(editedToggle, snap).tabs.workspace, true)

  const editedBw = sampleSettings()
  editedBw.resourceBar.taskbarMetric = 'traffic'
  editedBw.resourceBar.trafficBandwidthMbps = 300
  assert.equal(diffSettingsDirty(editedBw, snap).tabs.workspace, true)
})

test('diffSettingsDirty detects confirmOnQuit changes under workspace tab', () => {
  const base = sampleSettings()
  const snap = snapshotSettingsSections(base)

  const edited = sampleSettings()
  edited.resourceBar.confirmOnQuit = false
  const res = diffSettingsDirty(edited, snap)
  assert.equal(res.dirty, true)
  assert.equal(res.tabs.workspace, true)
  assert.deepEqual(res.dirtyLabels, ['模块与界面'])
})

test('diffSettingsDirty detects autoStart changes under workspace tab', () => {
  const base = sampleSettings()
  const snap = snapshotSettingsSections(base)

  const edited = sampleSettings()
  edited.autoStart = false
  const res = diffSettingsDirty(edited, snap)
  assert.equal(res.dirty, true)
  assert.equal(res.tabs.workspace, true)
  assert.deepEqual(res.dirtyLabels, ['模块与界面'])
})

test('diffSettingsDirty detects autoUpdate changes under workspace tab', () => {
  const base = sampleSettings()
  const snap = snapshotSettingsSections(base)

  const edited = sampleSettings()
  edited.autoUpdate.enabled = false
  const res = diffSettingsDirty(edited, snap)
  assert.equal(res.dirty, true)
  assert.equal(res.tabs.workspace, true)
  assert.deepEqual(res.dirtyLabels, ['模块与界面'])
})

import assert from 'node:assert/strict'
import test from 'node:test'

import {
  LOCALE_MODES,
  SUPPORTED_LOCALES,
  browserLanguageCandidates,
  dateLocaleFor,
  detectSystemLocale,
  formatMessage,
  matchSupportedLocale,
  normalizeLocaleMode,
  resolveLocale,
} from '../src/utils/locale.js'
import { fmtUptime, snapshotFreshness } from '../src/utils/dashboard-clock.js'

test('matchSupportedLocale maps BCP-47 and POSIX locale variants to zh-CN / en / ja', () => {
  assert.deepEqual(SUPPORTED_LOCALES, ['zh-CN', 'en', 'ja'])
  assert.deepEqual(LOCALE_MODES, ['auto', 'zh-CN', 'en', 'ja'])

  assert.equal(matchSupportedLocale('zh'), 'zh-CN')
  assert.equal(matchSupportedLocale('zh-CN'), 'zh-CN')
  assert.equal(matchSupportedLocale('zh_CN.UTF-8'), 'zh-CN')
  assert.equal(matchSupportedLocale('zh-Hant-TW'), 'zh-CN')
  assert.equal(matchSupportedLocale('ja'), 'ja')
  assert.equal(matchSupportedLocale('ja-JP'), 'ja')
  assert.equal(matchSupportedLocale('ja_JP.UTF-8'), 'ja')
  assert.equal(matchSupportedLocale('en'), 'en')
  assert.equal(matchSupportedLocale('en-US'), 'en')
  assert.equal(matchSupportedLocale('en_GB@euro'), 'en')

  assert.equal(matchSupportedLocale('fr-FR'), null)
  assert.equal(matchSupportedLocale('C.UTF-8'), null)
  assert.equal(matchSupportedLocale('POSIX'), null)
  assert.equal(matchSupportedLocale(''), null)
  assert.equal(matchSupportedLocale(null), null)
})

test('normalizeLocaleMode preserves auto and valid locales, defaults invalid values to auto', () => {
  assert.equal(normalizeLocaleMode('auto'), 'auto')
  assert.equal(normalizeLocaleMode('system'), 'auto')
  assert.equal(normalizeLocaleMode(''), 'auto')
  assert.equal(normalizeLocaleMode('zh-CN'), 'zh-CN')
  assert.equal(normalizeLocaleMode('zh_TW'), 'zh-CN')
  assert.equal(normalizeLocaleMode('en-US'), 'en')
  assert.equal(normalizeLocaleMode('ja-JP'), 'ja')
  assert.equal(normalizeLocaleMode('fr-FR'), 'auto')
})

test('detectSystemLocale prioritizes ordered candidates and falls back to en for unsupported OS locales', () => {
  assert.equal(detectSystemLocale(['ja-JP', 'en-US']), 'ja')
  assert.equal(detectSystemLocale(['zh-CN', 'en-US']), 'zh-CN')
  assert.equal(detectSystemLocale(['en-GB', 'zh-CN']), 'en')
  assert.equal(detectSystemLocale(['fr-FR', 'ja-JP']), 'ja')
  assert.equal(detectSystemLocale(['de-DE', 'fr-FR']), 'en')
  assert.equal(detectSystemLocale(['C.UTF-8', 'POSIX']), 'en')
  assert.equal(detectSystemLocale([]), 'en')
})

test('resolveLocale respects manual selection over system locale', () => {
  assert.equal(resolveLocale('auto', 'ja-JP'), 'ja')
  assert.equal(resolveLocale('auto', 'zh-CN'), 'zh-CN')
  assert.equal(resolveLocale('en', 'zh-CN'), 'en')
  assert.equal(resolveLocale('ja', 'en-US'), 'ja')
  assert.equal(resolveLocale('zh-CN', 'ja-JP'), 'zh-CN')
})

test('browserLanguageCandidates extracts navigator.languages and navigator.language', () => {
  assert.deepEqual(
    browserLanguageCandidates({ languages: ['ja-JP', 'en-US'], language: 'ja-JP' }),
    ['ja-JP', 'en-US'],
  )
  assert.deepEqual(browserLanguageCandidates({ languages: [], language: 'zh-CN' }), ['zh-CN'])
  assert.deepEqual(browserLanguageCandidates(null), [])
})

test('dateLocaleFor and formatMessage interpolate parameters cleanly', () => {
  assert.equal(dateLocaleFor('zh-CN'), 'zh-CN')
  assert.equal(dateLocaleFor('en'), 'en-US')
  assert.equal(dateLocaleFor('ja'), 'ja-JP')
  assert.equal(formatMessage('Hello {name}, {count} items', { name: 'Baili', count: 3 }), 'Hello Baili, 3 items')
  assert.equal(formatMessage('Keep {missing} intact', {}), 'Keep {missing} intact')
})

test('dashboard clock helpers localize uptime and freshness for en and ja', () => {
  assert.equal(fmtUptime(90061, 'en'), '1d 1h')
  assert.equal(fmtUptime(90061, 'ja'), '1日1時間')
  assert.deepEqual(snapshotFreshness('2026-12-17', '2026-12-17', 'en'), { label: 'Updated today', stale: false })
  assert.deepEqual(snapshotFreshness('2026-12-16', '2026-12-17', 'ja'), { label: '昨日', stale: true })
  assert.deepEqual(snapshotFreshness('2026-12-14', '2026-12-17', 'en'), { label: '3d behind', stale: true })
})

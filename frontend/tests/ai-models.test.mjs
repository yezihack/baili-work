import test from 'node:test'
import assert from 'node:assert/strict'

import {
  extractProviderBadge,
  formatLatencyMs,
  isCandidateConfigured,
  maskKeyFingerprint,
  resolveCandidateHealth,
  shortModelTitle,
  summarizeAIHealth,
} from '../src/utils/ai-models.js'

test('extractProviderBadge identifies major providers and localhost', () => {
  assert.deepEqual(extractProviderBadge('https://openrouter.ai/api/v1', 'openai'), {
    label: 'OpenRouter',
    tone: 'indigo',
  })
  assert.deepEqual(extractProviderBadge('http://127.0.0.1:8008/v1', 'openai'), {
    label: '本地模型',
    tone: 'violet',
  })
  assert.deepEqual(extractProviderBadge('', 'gemini'), {
    label: 'Gemini',
    tone: 'sky',
  })
  assert.deepEqual(extractProviderBadge('', 'anthropic'), {
    label: 'Anthropic',
    tone: 'amber',
  })
  assert.deepEqual(extractProviderBadge('https://api.custom-ai.dev/v1', 'openai'), {
    label: 'custom-ai.dev',
    tone: 'slate',
  })
})

test('shortModelTitle and maskKeyFingerprint produce distinct compact labels', () => {
  assert.equal(
    shortModelTitle({ name: '', model: 'recursive/flint-v1.0:free' }, 0),
    'flint-v1.0:free',
  )
  assert.equal(
    shortModelTitle({ name: '主力 OpenRouter', model: 'recursive/flint-v1.0:free' }, 0),
    '主力 OpenRouter',
  )
  assert.equal(shortModelTitle({ name: '', model: '' }, 2), '未命名模型 #3')

  assert.equal(maskKeyFingerprint(''), '未填密钥')
  assert.equal(maskKeyFingerprint('short'), '已填密钥')
  assert.equal(maskKeyFingerprint('sk-or-v1-abcdef1234'), 'Key ···1234')
  assert.equal(formatLatencyMs(420), '420ms')
  assert.equal(formatLatencyMs(1850), '1.9s')
})

test('resolveCandidateHealth never paints unchecked models as verified', () => {
  const c = { name: '', protocol: 'openai', baseURL: 'https://openrouter.ai/api/v1', apiKey: 'sk-12345678', model: 'm1' }
  assert.equal(isCandidateConfigured(c), true)

  const unchecked = resolveCandidateHealth(c, {
    index: 0,
    name: 'm1',
    model: 'm1',
    available: true,
    checked: false,
    cooldownUntil: '',
    reason: '',
  })
  assert.equal(unchecked.state, 'unchecked')
  assert.equal(unchecked.label, '待检测')

  const verified = resolveCandidateHealth(c, {
    index: 0,
    name: 'm1',
    model: 'm1',
    available: true,
    checked: true,
    lastLatencyMs: 312,
    cooldownUntil: '',
    reason: '',
  })
  assert.equal(verified.state, 'verified')
  assert.equal(verified.latencyText, '312ms')

  const cooling = resolveCandidateHealth(c, {
    index: 0,
    name: 'm1',
    model: 'm1',
    available: false,
    checked: true,
    cooldownUntil: '2026-12-17T03:00:00Z',
    reason: '429 rate limited',
  })
  assert.equal(cooling.state, 'cooling')
  assert.equal(cooling.detail, '429 rate limited')
})

test('summarizeAIHealth tallies verified, unchecked, and unavailable accurately', () => {
  const candidates = [
    { name: 'A', protocol: 'openai', baseURL: 'https://openrouter.ai/api/v1', apiKey: 'k1', model: 'm1' },
    { name: 'B', protocol: 'openai', baseURL: 'https://openrouter.ai/api/v1', apiKey: 'k2', model: 'm2' },
    { name: 'C', protocol: 'openai', baseURL: 'https://openrouter.ai/api/v1', apiKey: 'k3', model: 'm3' },
    { name: '', protocol: 'openai', baseURL: '', apiKey: '', model: '' },
  ]
  const statuses = [
    { index: 0, name: 'A', model: 'm1', available: true, checked: true, lastCheckedAt: '2026-12-17T02:10:00Z', cooldownUntil: '', reason: '' },
    { index: 1, name: 'B', model: 'm2', available: true, checked: false, cooldownUntil: '', reason: '' },
    { index: 2, name: 'C', model: 'm3', available: false, checked: true, lastCheckedAt: '2026-12-17T02:12:00Z', cooldownUntil: '2026-12-17T02:20:00Z', reason: 'timeout' },
  ]

  const sum = summarizeAIHealth(candidates, statuses, {})
  assert.equal(sum.total, 3)
  assert.equal(sum.verified, 1)
  assert.equal(sum.unchecked, 1)
  assert.equal(sum.unavailable, 1)
  assert.equal(sum.latestCheckedAt, '2026-12-17T02:12:00Z')
})

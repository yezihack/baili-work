import assert from 'node:assert/strict'
import test from 'node:test'

import { isImeComposing, isPlainEnter } from '../src/utils/ime.js'

test('isImeComposing detects native isComposing and Safari/CJK keyCode 229', () => {
  assert.equal(isImeComposing({ isComposing: true, keyCode: 13 }), true)
  assert.equal(isImeComposing({ isComposing: false, keyCode: 229 }), true)
  assert.equal(isImeComposing({ isComposing: false, keyCode: 13 }), false)
  assert.equal(isImeComposing(null), false)
})

test('isPlainEnter allows bare non-composing Enter and blocks IME or modifier Enter', () => {
  assert.equal(isPlainEnter({ key: 'Enter', isComposing: false, keyCode: 13 }), true)
  assert.equal(isPlainEnter({ key: 'Enter', isComposing: true, keyCode: 13 }), false)
  assert.equal(isPlainEnter({ key: 'Enter', isComposing: false, keyCode: 229 }), false)
  assert.equal(isPlainEnter({ key: 'Enter', shiftKey: true }), false)
  assert.equal(isPlainEnter({ key: 'Enter', ctrlKey: true }), false)
  assert.equal(isPlainEnter({ key: 'Escape' }), false)
})

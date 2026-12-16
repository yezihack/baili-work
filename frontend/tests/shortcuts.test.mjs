import assert from 'node:assert/strict'
import test from 'node:test'

import { resolveGlobalShortcut } from '../src/utils/shortcuts.js'

test('resolveGlobalShortcut parses Ctrl/Cmd navigation shortcuts safely', () => {
  assert.deepEqual(resolveGlobalShortcut({ ctrlKey: true, key: 'k' }), { type: 'command-palette' })
  assert.deepEqual(resolveGlobalShortcut({ metaKey: true, key: 'K' }), { type: 'command-palette' })
  assert.deepEqual(resolveGlobalShortcut({ ctrlKey: true, key: 'w' }), { type: 'close-tab' })
  assert.deepEqual(resolveGlobalShortcut({ ctrlKey: true, key: 'b' }), { type: 'toggle-sidebar' })
  assert.deepEqual(resolveGlobalShortcut({ ctrlKey: true, key: ',' }), { type: 'open-settings' })
  assert.deepEqual(resolveGlobalShortcut({ ctrlKey: true, key: 'Tab' }), { type: 'next-tab' })
  assert.deepEqual(resolveGlobalShortcut({ ctrlKey: true, shiftKey: true, key: 'Tab' }), { type: 'prev-tab' })
  assert.deepEqual(resolveGlobalShortcut({ ctrlKey: true, key: '3' }), { type: 'goto-tab', index: 2 })
})

test('resolveGlobalShortcut ignores IME composition and protects editable fields on Ctrl+1..9', () => {
  assert.equal(resolveGlobalShortcut({ ctrlKey: true, key: 'k', isComposing: true }), null)
  assert.equal(resolveGlobalShortcut({ ctrlKey: true, key: 'k', keyCode: 229 }), null)
  assert.equal(resolveGlobalShortcut({ ctrlKey: true, key: '2', target: { tagName: 'INPUT' } }), null)
  assert.deepEqual(resolveGlobalShortcut({ ctrlKey: true, key: 'k', target: { tagName: 'INPUT' } }), {
    type: 'command-palette',
  })
})

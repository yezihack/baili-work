import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const ROOT = resolve(dirname(fileURLToPath(import.meta.url)), '..')
const readSrc = (rel) => readFileSync(resolve(ROOT, rel), 'utf8')

test('TodoView uses full-width three-zone spatial layout without 920px center cage', () => {
  const src = readSrc('src/views/TodoView.vue')
  assert.doesNotMatch(
    src,
    /max-w-\[920px\]/,
    'TodoView.vue must not constrain the workspace inside the legacy 920px centered column',
  )
  assert.match(src, /<TodoRail\b/, 'TodoView.vue must mount the left spatial TodoRail')
  assert.match(src, /<TodoAgeTierSection\b/, 'TodoView.vue must render stratified TodoAgeTierSection blocks')
  assert.match(src, /@container\s+todo-workspace/, 'TodoView.vue must adapt left rail via CSS container query')
  assert.match(src, /@container\s+todo-main/, 'TodoView.vue must adapt dual-column split via CSS container query')
})

test('TodoRail avoids unscoped .todo-rail class collision with TodoNode priority bar', () => {
  const railSrc = readSrc('src/components/todo/TodoRail.vue')
  assert.doesNotMatch(
    railSrc,
    /class="[^"]*\btodo-rail\b[^"]*"/,
    'TodoRail.vue must not use .todo-rail (collides with unscoped .todo-rail priority stripe in TodoNode.vue)',
  )
  assert.match(railSrc, /class="todo-nav-rail"/, 'TodoRail.vue root must use .todo-nav-rail')
})

test('New TODO spatial components stay free of heavy backdrop-filter blur', () => {
  for (const rel of [
    'src/views/TodoView.vue',
    'src/components/todo/TodoRail.vue',
    'src/components/todo/TodoAgeTierSection.vue',
    'src/components/todo/TodoNode.vue',
  ]) {
    const src = readSrc(rel)
    assert.doesNotMatch(src, /backdrop-filter:\s*blur\(/i, `${rel} must not use backdrop-filter: blur(...)`)
  }
})

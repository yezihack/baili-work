import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const ROOT = resolve(dirname(fileURLToPath(import.meta.url)), '..')
const readSrc = (rel) => readFileSync(resolve(ROOT, rel), 'utf8')

test('NotesView adopts Notion-style flush workspace components instead of legacy boxed form inputs', () => {
  const src = readSrc('src/views/NotesView.vue')
  assert.match(src, /<NotesSidebar\b/, 'NotesView.vue must mount NotesSidebar')
  assert.match(src, /<NoteTagBar\b/, 'NotesView.vue must mount inline Notion NoteTagBar')
  assert.match(src, /<NoteSlashMenu\b/, 'NotesView.vue must mount / slash command menu')
  assert.match(src, /<NoteBubbleToolbar\b/, 'NotesView.vue must mount floating selection bubble toolbar')
  assert.match(src, /<NoteOutlineRail\b/, 'NotesView.vue must mount right NoteOutlineRail')
  assert.match(src, /@container\s+notes-workspace/, 'NotesView.vue must adapt layout via container query')
  assert.doesNotMatch(
    src,
    /<el-input[^>]*notes-title-input/,
    'NotesView.vue must use borderless paper title textarea instead of boxed el-input',
  )
})

test('Notion-style Notes components remain free of heavy backdrop-filter blur', () => {
  for (const rel of [
    'src/views/NotesView.vue',
    'src/components/notes/NotesSidebar.vue',
    'src/components/notes/NoteTagBar.vue',
    'src/components/notes/NoteSlashMenu.vue',
    'src/components/notes/NoteBubbleToolbar.vue',
    'src/components/notes/NoteOutlineRail.vue',
  ]) {
    const src = readSrc(rel)
    assert.doesNotMatch(src, /backdrop-filter:\s*blur\(/i, `${rel} must not use backdrop-filter: blur(...)`)
  }
})

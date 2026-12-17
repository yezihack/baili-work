import assert from 'node:assert/strict'
import { readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import test from 'node:test'

import ts from 'typescript'

const LOCALES_DIR = new URL('../src/i18n/locales/', import.meta.url)
const SRC_DIR = new URL('../src/', import.meta.url)
const REQUIRED_LOCALES = ['zh-CN', 'en', 'ja']

function loadLocaleModules() {
  const files = readdirSync(LOCALES_DIR)
    .filter((f) => f.endsWith('.ts'))
    .sort()

  const modules = []
  for (const file of files) {
    const fileUrl = new URL(file, LOCALES_DIR)
    const source = readFileSync(fileUrl, 'utf8')
    const sf = ts.createSourceFile(file, source, ts.ScriptTarget.ESNext, true)
    const entries = new Map()

    const visit = (node) => {
      if (
        ts.isVariableDeclaration(node) &&
        node.initializer &&
        ts.isObjectLiteralExpression(node.initializer)
      ) {
        for (const prop of node.initializer.properties) {
          if (!ts.isPropertyAssignment(prop)) continue
          const key = ts.isStringLiteral(prop.name)
            ? prop.name.text
            : ts.isIdentifier(prop.name)
              ? prop.name.text
              : null
          if (!key || !ts.isObjectLiteralExpression(prop.initializer)) continue
          const valueMap = {}
          for (const locProp of prop.initializer.properties) {
            if (!ts.isPropertyAssignment(locProp)) continue
            const locKey = ts.isStringLiteral(locProp.name)
              ? locProp.name.text
              : ts.isIdentifier(locProp.name)
                ? locProp.name.text
                : null
            if (!locKey) continue
            if (ts.isStringLiteral(locProp.initializer) || ts.isNoSubstitutionTemplateLiteral(locProp.initializer)) {
              valueMap[locKey] = locProp.initializer.text
            }
          }
          assert.equal(entries.has(key), false, `duplicate key "${key}" inside ${file}`)
          entries.set(key, valueMap)
        }
      }
      ts.forEachChild(node, visit)
    }
    visit(sf)
    modules.push({ file, entries })
  }
  return modules
}

function extractPlaceholders(str) {
  return Array.from(str.matchAll(/\{([a-zA-Z0-9_]+)\}/g), (m) => m[1]).sort()
}

function walkSourceFiles(dirUrl, out = []) {
  for (const entry of readdirSync(dirUrl, { withFileTypes: true })) {
    const next = new URL(entry.name + (entry.isDirectory() ? '/' : ''), dirUrl)
    if (entry.isDirectory()) {
      if (entry.name === 'locales') continue
      walkSourceFiles(next, out)
    } else if (/\.(vue|ts|js)$/.test(entry.name)) {
      out.push(next)
    }
  }
  return out
}

test('every i18n locale module has unique keys, non-empty zh-CN/en/ja entries, and matching placeholders', () => {
  const modules = loadLocaleModules()
  assert.ok(modules.length >= 10, `expected at least 10 locale modules, found ${modules.length}`)

  const globalKeys = new Map()
  for (const { file, entries } of modules) {
    assert.ok(entries.size > 0, `locale module ${file} should not be empty`)
    for (const [key, val] of entries) {
      assert.equal(
        globalKeys.has(key),
        false,
        `duplicate i18n key "${key}" in ${file} (already defined in ${globalKeys.get(key)})`,
      )
      globalKeys.set(key, file)

      for (const loc of REQUIRED_LOCALES) {
        assert.equal(
          typeof val[loc],
          'string',
          `key "${key}" in ${file} is missing "${loc}" translation`,
        )
        // Only intentional empty unit strings like 'settings.ai.summaryUnit' may be empty in English
        if (key !== 'settings.ai.summaryUnit') {
          assert.ok(
            val[loc].trim().length > 0,
            `key "${key}" in ${file} has empty "${loc}" translation`,
          )
        }
      }

      const zhPh = extractPlaceholders(val['zh-CN'])
      const enPh = extractPlaceholders(val.en)
      const jaPh = extractPlaceholders(val.ja)
      assert.deepEqual(enPh, zhPh, `placeholder mismatch (en vs zh-CN) for "${key}" in ${file}`)
      assert.deepEqual(jaPh, zhPh, `placeholder mismatch (ja vs zh-CN) for "${key}" in ${file}`)
    }
  }
})

test('every static t(...) call across frontend/src resolves to a registered i18n key', () => {
  const modules = loadLocaleModules()
  const knownKeys = new Set()
  for (const { entries } of modules) {
    for (const key of entries.keys()) knownKeys.add(key)
  }

  const missing = []
  for (const fileUrl of walkSourceFiles(SRC_DIR)) {
    const content = readFileSync(fileUrl, 'utf8')
    for (const match of content.matchAll(/(?:^|[^\w.$])\$?t\(\s*['"]([a-zA-Z0-9_.-]+)['"]\s*[,)]/g)) {
      const key = match[1]
      if (!knownKeys.has(key)) {
        missing.push(`${fileUrl.pathname}: ${key}`)
      }
    }
  }
  assert.deepEqual(missing, [], `unresolved t(...) keys:\n${missing.join('\n')}`)
})

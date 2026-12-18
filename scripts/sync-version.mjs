#!/usr/bin/env node
// 版本号统一同步：以 frontend/package.json 的 version 为唯一事实来源，
// 同步到软件与文档各处。用法：
//   node scripts/sync-version.mjs          同步所有位置
//   node scripts/sync-version.mjs 0.2.0    先改源版本再同步所有位置
//   node scripts/sync-version.mjs --check  仅校验一致性，不写入（供 check-conventions 调用）
import { readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'

const ROOT = process.cwd()
const args = process.argv.slice(2)
const checkOnly = args.includes('--check')
const setValueArg = args.find((a) => /^\d+\.\d+\.\d+([-.\w]+)?$/.test(a))

const read = (p) => readFileSync(join(ROOT, p), 'utf8')
const write = (p, s) => writeFileSync(join(ROOT, p), s)
const VERSION_RE = /\d+\.\d+\.\d+([-.\w]+)?/

// 1. 确定权威版本：显式参数优先，否则读 frontend/package.json。
const sourcePath = 'frontend/package.json'
let source = read(sourcePath)
if (setValueArg) {
  source = source.replace(/("version"\s*:\s*)"[^"]+"/, `$1"${setValueArg}"`)
  write(sourcePath, source)
}
const version = source.match(/"version"\s*:\s*"([^"]+)"/)[1]

// 2. 每个目标：路径 + 特定的替换规则（只替换版本字段，不动其他同名数字）。
const targets = [
  {
    path: 'internal/version/version.go',
    apply: (s) => s
      .replace(/(Version\s*=\s*")[^"]+(")/, `$1${version}$2`)
      .replace(/(internal\/version\.Version=)[^\s"]+("?)/, `$1${version}$2`),
  },
  {
    path: 'wails.json',
    apply: (s) => s.replace(/("productVersion"\s*:\s*")[^"]+(")/, `$1${version}$2`),
  },
  {
    path: 'manual/package.json',
    apply: (s) => s.replace(/("version"\s*:\s*")[^"]+(")/, `$1${version}$2`),
  },
  {
    // 仅改 PREVIEW_APP_INFO 块里的展示版本，不动 PREVIEW_BOOTSTRAP 的 'preview'。
    path: 'frontend/src/api/preview.ts',
    apply: (s) => s.replace(
      /(PREVIEW_APP_INFO[\s\S]*?version:\s*')[^']+(')/,
      `$1${version}$2`,
    ),
  },
]

// 3. 校验或写入。
const problems = []
for (const target of targets) {
  const before = read(target.path)
  const after = target.apply(before)
  if (checkOnly) {
    // preview.ts 有两处 version 字段：'preview'（演示运行时）和展示版本。
    // 只校验展示版本那一处，用是否包含目标版本判断即可。
    if (!after.includes(version) || after !== before) {
      problems.push(target.path)
    }
  } else if (after !== before) {
    write(target.path, after)
  }
}

if (checkOnly) {
  if (problems.length) {
    console.error(`sync-version: ${problems.length} file(s) out of sync with frontend/package.json (${version}):`)
    for (const p of problems) console.error(`  - ${p}`)
    process.exit(1)
  }
  console.log(`sync-version: OK (${version})`)
} else {
  console.log(`sync-version: synced ${version} to ${targets.length + 1} files`)
}

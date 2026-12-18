#!/usr/bin/env node
/**
 * 生成 sha256sum 风格的校验清单。
 *
 * 用法：
 *   node scripts/generate-sha256.mjs <输出文件> <文件或目录...>
 *
 * 目录参数只读取其直接子文件；已有的 SHA256SUMS*.txt 会被跳过，避免清单
 * 把自身或上一轮产物再次计入。条目按文件名排序，保证重复构建结果稳定。
 */
import { createHash } from 'node:crypto'
import { createReadStream } from 'node:fs'
import { readdir, stat, writeFile } from 'node:fs/promises'
import { basename, join, resolve } from 'node:path'

const [outputArg, ...inputs] = process.argv.slice(2)

if (!outputArg || inputs.length === 0) {
  console.error('用法: node scripts/generate-sha256.mjs <输出文件> <文件或目录...>')
  process.exit(1)
}

const outputPath = resolve(outputArg)
const checksumName = /^SHA256SUMS(?:-.*)?\.txt$/i
const collected = new Map()

for (const input of inputs) {
  const target = resolve(input)
  const info = await stat(target)
  if (info.isDirectory()) {
    for (const name of (await readdir(target)).sort()) {
      if (checksumName.test(name)) continue
      const filePath = join(target, name)
      if ((await stat(filePath)).isFile()) collected.set(name, filePath)
    }
  } else if (info.isFile()) {
    collected.set(basename(target), target)
  }
}

const entries = [...collected.entries()].sort(([a], [b]) => a.localeCompare(b))
const lines = []
for (const [name, filePath] of entries) {
  const hash = createHash('sha256')
  for await (const chunk of createReadStream(filePath)) hash.update(chunk)
  lines.push(`${hash.digest('hex')}  ${name}`)
}

await writeFile(outputPath, lines.length > 0 ? `${lines.join('\n')}\n` : '', 'utf8')
console.log(`已生成 ${outputPath}（${lines.length} 个文件）`)

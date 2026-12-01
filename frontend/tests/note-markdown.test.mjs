import test from 'node:test'
import assert from 'node:assert/strict'

import {
  parseToc,
  rewriteAssetUrls,
  extractAssetRefs,
  isSafeExternalUrl,
} from '../src/utils/note-markdown.js'

test('目录只取 h1-h3 并清理行内标记', () => {
  const toc = parseToc('# 标题\n## **粗体** 小节\n#### 四级不收\n正文')
  assert.deepEqual(toc, [
    { level: 1, text: '标题', line: 0 },
    { level: 2, text: '粗体 小节', line: 1 },
  ])
})

test('目录跳过围栏代码块内的井号行', () => {
  const body = '# 真实标题\n\n```go\n# 这不是标题\n// # 也不是\n```\n\n## 另一个标题\n'
  const toc = parseToc(body)
  assert.equal(toc.length, 2)
  assert.equal(toc[0].text, '真实标题')
  assert.equal(toc[1].text, '另一个标题')
})

test('波浪线围栏同样跳过', () => {
  const toc = parseToc('~~~python\n# 注释\n~~~\n# 真标题')
  assert.deepEqual(toc, [{ level: 1, text: '真标题', line: 3 }])
})

test('图片引用改写为本地路由前缀', () => {
  const html = '<p><img src="assets/abc.png" alt="x"></p>'
  assert.equal(
    rewriteAssetUrls(html, '/__notes_assets/'),
    '<p><img src="/__notes_assets/abc.png" alt="x"></p>',
  )
  assert.equal(rewriteAssetUrls('', '/x/'), '')
})

test('提取图片引用并去重', () => {
  const body = '![a](assets/a.png) ![b](assets/b.jpg) ![c](assets/a.png) ![外链](https://x/y.png)'
  assert.deepEqual(extractAssetRefs(body), ['a.png', 'b.jpg'])
})

test('预览链接只放行 http/https，阻止脚本与本地协议', () => {
  assert.equal(isSafeExternalUrl('https://github.com/yezihack/llama-tune-skill'), true)
  assert.equal(isSafeExternalUrl('http://example.com/a?b=1#c'), true)
  assert.equal(isSafeExternalUrl('javascript:alert(1)'), false)
  assert.equal(isSafeExternalUrl('data:text/html;base64,AAA'), false)
  assert.equal(isSafeExternalUrl('file:///C:/secret'), false)
  assert.equal(isSafeExternalUrl('/__notes_assets/a.png'), false)
  assert.equal(isSafeExternalUrl(''), false)
})

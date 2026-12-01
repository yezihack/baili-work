import test from 'node:test'
import assert from 'node:assert/strict'

import {
  parseToc,
  rewriteAssetUrls,
  extractAssetRefs,
  isSafeExternalUrl,
  continueMarkdownList,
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

test('有序列表回车顺延序号，保留分隔符', () => {
  const body = '1. 打开链接\n2. 安装指导、 使用命令行与 workbuddy 安装。'
  const result = continueMarkdownList(body, body.length, body.length)
  assert.deepEqual(result, {
    value: `${body}\n3. `,
    selectionStart: body.length + 4,
    selectionEnd: body.length + 4,
  })
  assert.deepEqual(
    continueMarkdownList('1) 第一项', '1) 第一项'.length, '1) 第一项'.length),
    {
      value: '1) 第一项\n2) ',
      selectionStart: '1) 第一项\n2) '.length,
      selectionEnd: '1) 第一项\n2) '.length,
    },
  )
})

test('空列表项回车退出列表，清掉标记保留缩进', () => {
  const body = '1. 第一项\n  -   '
  const result = continueMarkdownList(body, body.length, body.length)
  assert.deepEqual(result, {
    value: '1. 第一项\n  ',
    selectionStart: '1. 第一项\n'.length + 2,
    selectionEnd: '1. 第一项\n'.length + 2,
  })
  assert.deepEqual(continueMarkdownList('3.', 2, 2), {
    value: '',
    selectionStart: 0,
    selectionEnd: 0,
  })
})

test('光标在列表项文字中间回车时拆分并继承标记', () => {
  assert.deepEqual(continueMarkdownList('1. abcdef', 5, 5), {
    value: '1. ab\n2. cdef',
    selectionStart: '1. ab\n2. '.length,
    selectionEnd: '1. ab\n2. '.length,
  })
})

test('无序列表回车沿用原符号与缩进', () => {
  const body = '  * item'
  const result = continueMarkdownList(body, body.length, body.length)
  assert.deepEqual(result, {
    value: '  * item\n  * ',
    selectionStart: '  * item\n  * '.length,
    selectionEnd: '  * item\n  * '.length,
  })
})

test('非列表行、有选区或光标在标记内时不接管回车', () => {
  assert.equal(continueMarkdownList('普通正文', 4, 4), null)
  assert.equal(continueMarkdownList('1. 一项', 0, 3), null)
  assert.equal(continueMarkdownList('1. 一项', 1, 1), null)
  assert.equal(continueMarkdownList('', 0, 0), null)
})

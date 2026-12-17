import test from 'node:test'
import assert from 'node:assert/strict'

import {
  parseToc,
  rewriteAssetUrls,
  extractAssetRefs,
  isSafeExternalUrl,
  continueMarkdownList,
  toggleMarkdownTaskLine,
  wrapSelection,
  toggleLinePrefix,
  indentLines,
  detectSlashCommand,
  enhanceRenderedMarkdown,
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

test('待办清单回车自动续写未勾选复选框，空项回车退出', () => {
  const line = '- [x] 完成方案评审'
  assert.deepEqual(continueMarkdownList(line, line.length, line.length), {
    value: `${line}\n- [ ] `,
    selectionStart: line.length + 7,
    selectionEnd: line.length + 7,
  })
  const emptyTask = '  - [ ] '
  assert.deepEqual(continueMarkdownList(emptyTask, emptyTask.length, emptyTask.length), {
    value: '  ',
    selectionStart: 2,
    selectionEnd: 2,
  })
})

test('toggleMarkdownTaskLine 精准翻转指定行复选框且保留换行风格', () => {
  const src = '# 清单\n- [ ] 第一项\n- [x] 第二项'
  assert.equal(toggleMarkdownTaskLine(src, 1), '# 清单\n- [x] 第一项\n- [x] 第二项')
  assert.equal(toggleMarkdownTaskLine(src, 2), '# 清单\n- [ ] 第一项\n- [ ] 第二项')
  assert.equal(toggleMarkdownTaskLine(src, 0), src)
  assert.equal(toggleMarkdownTaskLine(src, 99), src)
})

test('wrapSelection 包裹与再次调用剥离行内格式', () => {
  const wrapped = wrapSelection('hello world', 6, 11, '**', '**')
  assert.deepEqual(wrapped, { value: 'hello **world**', selectionStart: 8, selectionEnd: 13 })

  const unwrapped = wrapSelection(wrapped.value, wrapped.selectionStart, wrapped.selectionEnd, '**', '**')
  assert.deepEqual(unwrapped, { value: 'hello world', selectionStart: 6, selectionEnd: 11 })
})

test('toggleLinePrefix 切换标题与引用前缀，标题级别互斥替换', () => {
  assert.equal(toggleLinePrefix('正文行', 0, 3, '## ').value, '## 正文行')
  assert.equal(toggleLinePrefix('# 旧标题', 0, 5, '## ').value, '## 旧标题')
  assert.equal(toggleLinePrefix('## 标题', 0, 5, '## ').value, '标题')
  assert.equal(toggleLinePrefix('第一行\n第二行', 0, 7, '> ').value, '> 第一行\n> 第二行')
})

test('indentLines 支持单行与多行 Tab 缩进及 Shift+Tab 反缩进', () => {
  const ind = indentLines('a\nb', 0, 3, false)
  assert.equal(ind.value, '  a\n  b')
  const out = indentLines(ind.value, 0, ind.value.length, true)
  assert.equal(out.value, 'a\nb')
})

test('detectSlashCommand 仅在行首或空白后触发，不误判 URL 或路径', () => {
  assert.deepEqual(detectSlashCommand('/h2', 3), { start: 0, end: 3, query: 'h2' })
  assert.deepEqual(detectSlashCommand('前文 /todo', 8), { start: 3, end: 8, query: 'todo' })
  assert.equal(detectSlashCommand('https://example.com/a', 21), null)
  assert.equal(detectSlashCommand('foo/bar', 7), null)
})

test('enhanceRenderedMarkdown 升级复选框与 Notion Callout 卡片', () => {
  const html =
    '<ul><li data-source-line="2">[ ] 待办项</li><li data-source-line="3">[x] 已完成</li></ul>' +
    '<blockquote><p>[!TIP]<br>快捷键提示</p></blockquote>'
  const out = enhanceRenderedMarkdown(html, { tip: '建议' })
  assert.match(out, /class="notion-task-item"/)
  assert.match(out, /data-task-line="2"[^>]*aria-checked="false"/)
  assert.match(out, /data-task-line="3"[^>]*aria-checked="true"/)
  assert.match(out, /class="notion-callout is-tip"/)
  assert.match(out, /<div class="notion-callout__title">建议<\/div>/)

  // 刚通过 /callout 插入尚未写正文时也能立即呈现 Callout 卡片
  const emptyCallout = enhanceRenderedMarkdown('<blockquote><p>[!NOTE]</p></blockquote>', { note: '提示' })
  assert.match(emptyCallout, /class="notion-callout is-note"/)
  assert.match(emptyCallout, /<div class="notion-callout__title">提示<\/div>/)
})

import type { MessageDict } from '../types'

/**
 * 笔记模块词典：全部笔记（NotesView）与回收站（NotesTrashView）。
 */
export const notesMessages: MessageDict = {
  // 通用与笔记列表
  'notes.untitled': { 'zh-CN': '无标题笔记', en: 'Untitled Note', ja: '無題のノート' },
  'notes.emptyExcerpt': { 'zh-CN': '（空笔记）', en: '(Empty note)', ja: '（空のノート）' },
  'notes.sidebar.searchPlaceholder': {
    'zh-CN': '搜索标题或正文',
    en: 'Search title or body',
    ja: 'タイトル・本文を検索',
  },
  'notes.sidebar.new': { 'zh-CN': '新建', en: 'New', ja: '新規' },
  'notes.sidebar.collapseTip': { 'zh-CN': '收起侧栏', en: 'Collapse sidebar', ja: 'サイドバーを折りたたむ' },
  'notes.sidebar.pinTip': { 'zh-CN': '固定展开侧栏', en: 'Pin sidebar open', ja: 'サイドバーを固定表示' },
  'notes.sidebar.expandTip': { 'zh-CN': '展开笔记列表', en: 'Expand notes list', ja: 'ノート一覧を展開' },
  'notes.sidebar.empty': {
    'zh-CN': '暂无笔记，点「新建」开始记录',
    en: 'No notes yet. Click "New" to start writing.',
    ja: 'ノートがありません。「新規」を押して書き始めましょう。',
  },

  // 编辑器
  'notes.save.saving': { 'zh-CN': '保存中…', en: 'Saving…', ja: '保存中…' },
  'notes.save.saved': { 'zh-CN': '已保存', en: 'Saved', ja: '保存済み' },
  'notes.save.error': { 'zh-CN': '保存失败', en: 'Save failed', ja: '保存失敗' },
  'notes.save.ready': { 'zh-CN': '就绪', en: 'Ready', ja: '準備完了' },
  'notes.editor.exportMd': { 'zh-CN': '导出 .md', en: 'Export .md', ja: '.md 出力' },
  'notes.editor.hidePreview': { 'zh-CN': '隐藏预览', en: 'Hide Preview', ja: 'プレビューを隠す' },
  'notes.editor.showPreview': { 'zh-CN': '显示预览', en: 'Show Preview', ja: 'プレビューを表示' },
  'notes.editor.tagsLabel': { 'zh-CN': '标签', en: 'Tags', ja: 'タグ' },
  'notes.editor.tagsPlaceholder': {
    'zh-CN': '用逗号分隔，例如：想法, 代码',
    en: 'Comma-separated, e.g. ideas, code',
    ja: 'カンマ区切り（例：アイデア, コード）',
  },
  'notes.editor.bodyPlaceholder': {
    'zh-CN': '# 从这里开始写 Markdown…\n\n粘贴或拖入图片即可插入笔记。',
    en: '# Start writing Markdown here…\n\nPaste or drop an image to insert it into the note.',
    ja: '# ここから Markdown を書き始めましょう…\n\n画像を貼り付け・ドラッグして挿入できます。',
  },
  'notes.editor.insertImage': { 'zh-CN': '插入图片', en: 'Insert Image', ja: '画像を挿入' },
  'notes.editor.imageAlt': { 'zh-CN': '图片', en: 'image', ja: '画像' },
  'notes.editor.pasteHint': {
    'zh-CN': '截图可直接 Ctrl+V 粘贴 · 单张 ≤ {mb} MB',
    en: 'Paste screenshots directly with Ctrl+V · Max {mb} MB each',
    ja: 'スクリーンショットは Ctrl+V で直接貼付可能 · 1枚最大 {mb} MB',
  },
  'notes.editor.selectOrCreate': {
    'zh-CN': '选择左侧笔记，或新建一篇开始记录',
    en: 'Select a note on the left, or create a new one to start writing',
    ja: '左からノートを選ぶか、新規作成して書き始めましょう',
  },
  'notes.editor.previewModeHint': {
    'zh-CN': '浏览器预览模式：后端接口不可用，界面仅用于样式调试',
    en: 'Browser preview mode: backend APIs unavailable, UI shown for layout testing only',
    ja: 'ブラウザプレビューモード：バックエンドAPIは利用不可（UI確認用）',
  },

  // 预览与大纲
  'notes.preview.outline': { 'zh-CN': '大纲', en: 'Outline', ja: 'アウトライン' },
  'notes.preview.backTop': { 'zh-CN': '回到顶部', en: 'Top', ja: '先頭へ' },
  'notes.preview.tocEmpty': {
    'zh-CN': '用 # 写标题，这里会自动生成目录',
    en: 'Use # headings to generate a table of contents automatically',
    ja: '# で見出しを書くと目次が自動生成されます',
  },
  'notes.preview.assetCount': {
    'zh-CN': '共 {count} 张本地图片',
    en: '{count} local image(s)',
    ja: 'ローカル画像 {count}枚',
  },

  // Notion 风格工作台：侧栏时间分组、顶部模式栏、属性区、斜杠命令与浮出格式条
  'notes.nav.root': { 'zh-CN': '笔记', en: 'Notes', ja: 'ノート' },
  'notes.nav.trashShortcut': { 'zh-CN': '回收站', en: 'Trash', ja: 'ゴミ箱' },
  'notes.nav.count': { 'zh-CN': '{count} 篇笔记', en: '{count} notes', ja: '{count} 件のノート' },
  'notes.nav.allTags': { 'zh-CN': '全部', en: 'All', ja: 'すべて' },
  'notes.group.today': { 'zh-CN': '今天', en: 'Today', ja: '今日' },
  'notes.group.week': { 'zh-CN': '近 7 天', en: 'Last 7 Days', ja: '直近7日' },
  'notes.group.month': { 'zh-CN': '近 30 天', en: 'Last 30 Days', ja: '直近30日' },
  'notes.group.earlier': { 'zh-CN': '更早', en: 'Earlier', ja: 'それ以前' },

  'notes.mode.edit': { 'zh-CN': '编辑', en: 'Write', ja: '編集' },
  'notes.mode.split': { 'zh-CN': '分屏', en: 'Split', ja: '分割' },
  'notes.mode.read': { 'zh-CN': '阅读', en: 'Read', ja: '閲覧' },
  'notes.mode.editTip': { 'zh-CN': '专注写作模式（支持 / 斜杠命令与选中浮出工具条）', en: 'Focused writing mode (/ slash menu & selection toolbar)', ja: '集中編集モード（/ コマンド・選択ツールバー対応）' },
  'notes.mode.splitTip': { 'zh-CN': '左右分屏：左侧写作，右侧实时 Notion 风格渲染', en: 'Side-by-side writing and live Notion-style preview', ja: '左右分割：編集とリアルタイムプレビュー' },
  'notes.mode.readTip': { 'zh-CN': '沉浸阅读模式（可直接勾选待办与复制代码块）', en: 'Clean reading mode (interactive checklists & code copy)', ja: '閲覧モード（チェックボックス操作・コードコピー対応）' },

  'notes.topbar.fullWidth': { 'zh-CN': '宽屏', en: 'Full width', ja: '全幅' },
  'notes.topbar.fullWidthTip': { 'zh-CN': '切换居中阅读纸面 / 铺满宽屏', en: 'Toggle centered reading width vs full width', ja: '中央揃え / 全幅表示を切替' },
  'notes.topbar.outline': { 'zh-CN': '目录', en: 'Outline', ja: '目次' },
  'notes.topbar.outlineTip': { 'zh-CN': '显示或隐藏右侧文档大纲', en: 'Toggle right document outline rail', ja: '右側の目次サイドバーを切替' },
  'notes.topbar.moveToTrash': { 'zh-CN': '移入回收站', en: 'Move to Trash', ja: 'ゴミ箱へ移動' },

  'notes.prop.tags': { 'zh-CN': '标签', en: 'Tags', ja: 'タグ' },
  'notes.prop.addTag': { 'zh-CN': '添加标签', en: 'Add tag', ja: 'タグを追加' },
  'notes.prop.tagInputPlaceholder': { 'zh-CN': '输入标签后回车', en: 'Type tag, press Enter', ja: 'タグを入力してEnter' },
  'notes.prop.removeTag': { 'zh-CN': '移除标签 {tag}', en: 'Remove tag {tag}', ja: 'タグ {tag} を削除' },
  'notes.prop.updatedAt': { 'zh-CN': '更新于 {time}', en: 'Updated {time}', ja: '更新 {time}' },
  'notes.prop.words': { 'zh-CN': '{count} 字', en: '{count} words', ja: '{count} 文字' },
  'notes.prop.readMin': { 'zh-CN': '约 {min} 分钟阅读', en: '~{min} min read', ja: '約 {min} 分' },
  'notes.prop.images': { 'zh-CN': '{count} 张图片', en: '{count} images', ja: '画像 {count}枚' },

  'notes.editor.slashHint': {
    'zh-CN': '输入 / 呼出块命令 · 选中文字浮出格式条 · Ctrl+V 粘贴图片（≤ {mb} MB）',
    en: 'Type / for block commands · Select text to format · Ctrl+V pastes images (≤ {mb} MB)',
    ja: '/ でブロック挿入 · 選択で書式バー表示 · Ctrl+V で画像貼付（≤ {mb} MB）',
  },
  'notes.editor.readClickHint': {
    'zh-CN': '双击正文或切回「编辑」继续写作',
    en: 'Double-click content or switch to Write to edit',
    ja: '本文をダブルクリックまたは「編集」で編集',
  },
  'notes.editor.titlePlaceholder': { 'zh-CN': '无标题笔记', en: 'Untitled Note', ja: '無題のノート' },
  'notes.editor.bodyPrompt': {
    'zh-CN': '输入正文，或按 / 插入标题、待办清单、提示框、代码块与表格…',
    en: 'Start writing, or type / to insert headings, checklists, callouts, code blocks, or tables…',
    ja: '本文を入力、または / で見出し・チェックリスト・コールアウト・コード・表を挿入…',
  },

  'notes.slash.heading': { 'zh-CN': '插入内容块', en: 'Insert Block', ja: 'ブロックを挿入' },
  'notes.slash.empty': { 'zh-CN': '没有匹配的命令', en: 'No matching commands', ja: '一致するコマンドがありません' },
  'notes.slash.h1.label': { 'zh-CN': '一级标题', en: 'Heading 1', ja: '見出し 1' },
  'notes.slash.h1.desc': { 'zh-CN': '大号章节主标题', en: 'Large section title', ja: '大見出し' },
  'notes.slash.h2.label': { 'zh-CN': '二级标题', en: 'Heading 2', ja: '見出し 2' },
  'notes.slash.h2.desc': { 'zh-CN': '中号小节标题', en: 'Medium section heading', ja: '中見出し' },
  'notes.slash.h3.label': { 'zh-CN': '三级标题', en: 'Heading 3', ja: '見出し 3' },
  'notes.slash.h3.desc': { 'zh-CN': '小号段落标题', en: 'Small subsection heading', ja: '小見出し' },
  'notes.slash.todo.label': { 'zh-CN': '待办清单', en: 'To-do List', ja: 'チェックリスト' },
  'notes.slash.todo.desc': { 'zh-CN': '可交互勾选的复选框列表', en: 'Interactive checkable task items', ja: 'クリックで完了切替できるリスト' },
  'notes.slash.bullet.label': { 'zh-CN': '无序列表', en: 'Bulleted List', ja: '箇条書き' },
  'notes.slash.bullet.desc': { 'zh-CN': '简洁项目符号清单', en: 'Simple bulleted list', ja: 'シンプルな箇条書きリスト' },
  'notes.slash.ordered.label': { 'zh-CN': '有序列表', en: 'Numbered List', ja: '番号付きリスト' },
  'notes.slash.ordered.desc': { 'zh-CN': '自动递增编号步骤', en: 'Auto-incrementing numbered steps', ja: '番号が自動で増える手順リスト' },
  'notes.slash.callout.label': { 'zh-CN': '提示框 Callout', en: 'Callout', ja: 'コールアウト' },
  'notes.slash.callout.desc': { 'zh-CN': 'Notion 风格醒目重点卡片', en: 'Highlighted Notion-style callout box', ja: 'Notion風の強調カード' },
  'notes.slash.quote.label': { 'zh-CN': '引用块', en: 'Quote', ja: '引用' },
  'notes.slash.quote.desc': { 'zh-CN': '摘录原文或金句', en: 'Capture a quotation or excerpt', ja: '引用文や抜粋を記録' },
  'notes.slash.code.label': { 'zh-CN': '代码块', en: 'Code Block', ja: 'コードブロック' },
  'notes.slash.code.desc': { 'zh-CN': '带语言标签与一键复制', en: 'Fenced code block with copy button', ja: 'コピーボタン付きコード欄' },
  'notes.slash.table.label': { 'zh-CN': '表格', en: 'Table', ja: 'テーブル' },
  'notes.slash.table.desc': { 'zh-CN': '插入结构化对比表格', en: 'Insert a clean Markdown table', ja: 'Markdown 表を挿入' },
  'notes.slash.divider.label': { 'zh-CN': '分割线', en: 'Divider', ja: '区切り線' },
  'notes.slash.divider.desc': { 'zh-CN': '用细线分隔不同段落', en: 'Separate sections with a hairline rule', ja: 'セクションを区切る水平線' },
  'notes.slash.image.label': { 'zh-CN': '插入图片', en: 'Image', ja: '画像' },
  'notes.slash.image.desc': { 'zh-CN': '从本地选择并保存为笔记图片', en: 'Pick a local image as a note asset', ja: 'ローカル画像をノートに挿入' },

  'notes.bubble.bold': { 'zh-CN': '粗体 (Ctrl+B)', en: 'Bold (Ctrl+B)', ja: '太字 (Ctrl+B)' },
  'notes.bubble.italic': { 'zh-CN': '斜体 (Ctrl+I)', en: 'Italic (Ctrl+I)', ja: '斜体 (Ctrl+I)' },
  'notes.bubble.strike': { 'zh-CN': '删除线', en: 'Strikethrough', ja: '取り消し線' },
  'notes.bubble.code': { 'zh-CN': '行内代码 (Ctrl+E)', en: 'Inline code (Ctrl+E)', ja: 'インラインコード (Ctrl+E)' },
  'notes.bubble.link': { 'zh-CN': '链接 (Ctrl+K)', en: 'Link (Ctrl+K)', ja: 'リンク (Ctrl+K)' },
  'notes.bubble.heading': { 'zh-CN': '切换二级标题', en: 'Toggle Heading 2', ja: '見出し2を切替' },
  'notes.bubble.quote': { 'zh-CN': '切换引用', en: 'Toggle Quote', ja: '引用を切替' },

  'notes.callout.note': { 'zh-CN': '提示', en: 'Note', ja: 'メモ' },
  'notes.callout.tip': { 'zh-CN': '建议', en: 'Tip', ja: 'ヒント' },
  'notes.callout.important': { 'zh-CN': '重点', en: 'Important', ja: '重要' },
  'notes.callout.warning': { 'zh-CN': '注意', en: 'Warning', ja: '注意' },

  'notes.code.copy': { 'zh-CN': '复制', en: 'Copy', ja: 'コピー' },
  'notes.code.copied': { 'zh-CN': '已复制', en: 'Copied', ja: 'コピー済み' },

  'notes.empty.welcome': { 'zh-CN': '从一个干净的页面开始', en: 'Start from a clean page', ja: 'まっさらなページから始めよう' },
  'notes.empty.desc': {
    'zh-CN': '纯 Markdown 落盘、图片独立托管，支持 / 斜杠命令与分屏实时阅读。',
    en: 'Plain Markdown storage with local image assets, / slash commands, and live split reading.',
    ja: '純粋な Markdown 保存・ローカル画像管理・/ コマンド・リアルタイム分割表示に対応。',
  },
  'notes.tpl.blank': { 'zh-CN': '空白笔记', en: 'Blank Note', ja: '白紙ノート' },
  'notes.tpl.blankDesc': { 'zh-CN': '直接自由记录想法', en: 'Capture thoughts freely', ja: '自由にメモを書く' },
  'notes.tpl.meeting': { 'zh-CN': '会议纪要', en: 'Meeting Notes', ja: '議事録' },
  'notes.tpl.meetingDesc': { 'zh-CN': '议题、结论与行动清单', en: 'Agenda, decisions & action items', ja: '議題・決定事項・アクション' },
  'notes.tpl.tech': { 'zh-CN': '技术方案', en: 'Tech Spec', ja: '技術設計メモ' },
  'notes.tpl.techDesc': { 'zh-CN': '背景、方案对比与代码片段', en: 'Context, trade-offs & snippets', ja: '背景・設計比較・コード' },
  'notes.tpl.reading': { 'zh-CN': '读书摘录', en: 'Reading Notes', ja: '読書ノート' },
  'notes.tpl.readingDesc': { 'zh-CN': '核心观点、引用与个人反思', en: 'Key ideas, quotes & reflections', ja: '要点・引用・感想' },

  // 提示消息
  'notes.toast.movedToTrash': { 'zh-CN': '已移入回收站', en: 'Moved to Trash', ja: 'ゴミ箱に移動しました' },
  'notes.toast.imageInserted': { 'zh-CN': '图片已插入', en: 'Image inserted', ja: '画像を挿入しました' },
  'notes.err.loadList': {
    'zh-CN': '读取笔记列表失败：{error}',
    en: 'Failed to load notes list: {error}',
    ja: 'ノート一覧の読み込みに失敗しました：{error}',
  },
  'notes.err.loadNote': {
    'zh-CN': '读取笔记失败：{error}',
    en: 'Failed to load note: {error}',
    ja: 'ノートの読み込みに失敗しました：{error}',
  },
  'notes.err.create': {
    'zh-CN': '新建笔记失败：{error}',
    en: 'Failed to create note: {error}',
    ja: 'ノートの作成に失敗しました：{error}',
  },
  'notes.err.save': {
    'zh-CN': '保存笔记失败：{error}',
    en: 'Failed to save note: {error}',
    ja: 'ノートの保存に失敗しました：{error}',
  },
  'notes.err.delete': {
    'zh-CN': '删除失败：{error}',
    en: 'Delete failed: {error}',
    ja: '削除に失敗しました：{error}',
  },
  'notes.err.openLink': {
    'zh-CN': '打开链接失败：{error}',
    en: 'Failed to open link: {error}',
    ja: 'リンクを開けませんでした：{error}',
  },
  'notes.err.imageTooLarge': {
    'zh-CN': '图片超过 {mb} MB 上限',
    en: 'Image exceeds the {mb} MB size limit',
    ja: '画像サイズが上限の {mb} MB を超えています',
  },
  'notes.err.saveImage': {
    'zh-CN': '保存图片失败：{error}',
    en: 'Failed to save image: {error}',
    ja: '画像の保存に失敗しました：{error}',
  },

  // 回收站（NotesTrashView）
  'notes.trash.title': { 'zh-CN': '回收站', en: 'Trash', ja: 'ゴミ箱' },
  'notes.trash.hint': {
    'zh-CN': '已删除的笔记可恢复；彻底删除不可撤销，图片资源不清理。',
    en: 'Deleted notes can be restored; permanent deletion cannot be undone and keeps image assets.',
    ja: '削除済みノートは復元できます。完全削除は取り消せず、画像リソースは保持されます。',
  },
  'notes.trash.selectAll': { 'zh-CN': '全选', en: 'Select All', ja: 'すべて選択' },
  'notes.trash.count': {
    'zh-CN': '共 {total} 篇 · 已选 {selected} 篇',
    en: '{total} total · {selected} selected',
    ja: '計 {total}件 · 選択中 {selected}件',
  },
  'notes.trash.purgeSelected': { 'zh-CN': '删除所选', en: 'Delete Selected', ja: '選択を削除' },
  'notes.trash.purgeAll': { 'zh-CN': '一键清空', en: 'Empty Trash', ja: 'ゴミ箱を空にする' },
  'notes.trash.selectAria': { 'zh-CN': '选择笔记', en: 'Select note', ja: 'ノートを選択' },
  'notes.trash.deletedAt': { 'zh-CN': '删除于 {time}', en: 'Deleted {time}', ja: '{time} に削除' },
  'notes.trash.purge': { 'zh-CN': '彻底删除', en: 'Delete Permanently', ja: '完全に削除' },
  'notes.trash.empty': { 'zh-CN': '回收站是空的', en: 'Trash is empty', ja: 'ゴミ箱は空です' },

  'notes.trash.confirmTitle': { 'zh-CN': '彻底删除', en: 'Delete Permanently', ja: '完全削除' },
  'notes.trash.confirmSingle': {
    'zh-CN': '「{title}」将被彻底删除，无法恢复。图片资源仍会保留。',
    en: '"{title}" will be permanently deleted and cannot be recovered. Image assets will be kept.',
    ja: '「{title}」を完全に削除します（復元不可）。画像リソースは保持されます。',
  },
  'notes.trash.confirmSelected': {
    'zh-CN': '选中的 {count} 篇笔记将被彻底删除，无法恢复。图片资源仍会保留。',
    en: '{count} selected note(s) will be permanently deleted and cannot be recovered. Image assets will be kept.',
    ja: '選択した {count}件のノートを完全に削除します（復元不可）。画像リソースは保持されます。',
  },
  'notes.trash.confirmAll': {
    'zh-CN': '回收站内全部 {count} 篇笔记将被彻底删除，无法恢复。图片资源仍会保留。',
    en: 'All {count} note(s) in Trash will be permanently deleted and cannot be recovered. Image assets will be kept.',
    ja: 'ゴミ箱内の全 {count}件のノートを完全に削除します（復元不可）。画像リソースは保持されます。',
  },
  'notes.trash.toastRestored': { 'zh-CN': '笔记已恢复', en: 'Note restored', ja: 'ノートを復元しました' },
  'notes.trash.toastPurgedSingle': { 'zh-CN': '已彻底删除', en: 'Permanently deleted', ja: '完全に削除しました' },
  'notes.trash.toastPurgedSelected': {
    'zh-CN': '已彻底删除 {count} 篇笔记',
    en: 'Permanently deleted {count} note(s)',
    ja: '{count}件のノートを完全に削除しました',
  },
  'notes.trash.toastEmptied': {
    'zh-CN': '已清空回收站（{count} 篇）',
    en: 'Emptied Trash ({count} note(s))',
    ja: 'ゴミ箱を空にしました（{count}件）',
  },
  'notes.trash.toastPartial': {
    'zh-CN': '已彻底删除 {succeeded} 篇，{failed} 篇失败',
    en: 'Permanently deleted {succeeded}; {failed} failed',
    ja: '{succeeded}件を完全削除、{failed}件が失敗しました',
  },
  'notes.trash.errLoad': {
    'zh-CN': '读取回收站失败：{error}',
    en: 'Failed to load Trash: {error}',
    ja: 'ゴミ箱の読み込みに失敗しました：{error}',
  },
  'notes.trash.errRestore': {
    'zh-CN': '恢复失败：{error}',
    en: 'Failed to restore note: {error}',
    ja: '復元に失敗しました：{error}',
  },
}

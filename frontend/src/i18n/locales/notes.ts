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

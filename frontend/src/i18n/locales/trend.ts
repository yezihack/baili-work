import type { MessageDict } from '../types'

/**
 * GitHub 榜单（TrendListView / TrendAtlasView / TrendFavoritesView）、
 * 榜单组件（TrendRow / TrendCard / TrendViewSwitch / CopyRepoButton / FavStamp / TrendCalendar）
 * 与剪贴板工具（clipboard.ts）三语词典。
 */
export const trendMessages: MessageDict = {
  // 剪贴板错误提示（utils/clipboard.ts）
  'clipboard.empty': {
    'zh-CN': '没有可复制的内容',
    en: 'Nothing to copy',
    ja: 'コピーする内容がありません',
  },
  'clipboard.denied': {
    'zh-CN': '当前环境不允许写入剪贴板',
    en: 'Clipboard access is not permitted in this environment',
    ja: '現在の環境ではクリップボードへの書き込みが許可されていません',
  },

  // 榜单名称映射（source → 展示名）
  'trend.board.daily': { 'zh-CN': '今日榜', en: 'Daily', ja: 'デイリー' },
  'trend.board.weekly': { 'zh-CN': '周榜', en: 'Weekly', ja: 'ウィークリー' },
  'trend.board.monthly': { 'zh-CN': '月榜', en: 'Monthly', ja: 'マンスリー' },
  'trend.board.yearly': { 'zh-CN': '年榜', en: 'Yearly', ja: '年間' },
  'trend.board.live-mentions': { 'zh-CN': '实时提及', en: 'Live Mentions', ja: 'リアルタイム言及' },
  'trend.board.github-trending': { 'zh-CN': 'GitHub 趋势', en: 'GitHub Trending', ja: 'GitHub トレンド' },
  'trend.board.manual': { 'zh-CN': '手动添加', en: 'Manual', ja: '手動追加' },
  'trend.board.fallback': { 'zh-CN': '榜单', en: 'Board', ja: 'ランキング' },
  'trend.board.unknown': { 'zh-CN': '未知榜单', en: 'Unknown Board', ja: '不明なボード' },

  // 复制仓库地址按钮（CopyRepoButton.vue）
  'trend.copy.label': {
    'zh-CN': '复制仓库地址',
    en: 'Copy repository URL',
    ja: 'リポジトリURLをコピー',
  },
  'trend.copy.success': {
    'zh-CN': '已复制仓库地址',
    en: 'Repository URL copied',
    ja: 'リポジトリURLをコピーしました',
  },
  'trend.copy.copiedTip': {
    'zh-CN': '已复制到剪贴板',
    en: 'Copied to clipboard',
    ja: 'クリップボードにコピー済み',
  },
  'trend.copy.tip': {
    'zh-CN': '复制仓库地址 · {url}',
    en: 'Copy repository URL · {url}',
    ja: 'リポジトリURLをコピー · {url}',
  },

  // 列表 / 卡片切换（TrendViewSwitch.vue）
  'trend.viewSwitch.aria': { 'zh-CN': '展示模式', en: 'Display mode', ja: '表示モード' },
  'trend.viewSwitch.list': { 'zh-CN': '列表模式', en: 'List view', ja: 'リスト表示' },
  'trend.viewSwitch.card': { 'zh-CN': '卡片模式', en: 'Card view', ja: 'カード表示' },

  // 通用收藏状态与方印（FavStamp / TrendCard / TrendRow / TrendAtlasView）
  'trend.fav.add': { 'zh-CN': '收藏', en: 'Favorite', ja: 'お気に入り' },
  'trend.fav.saved': { 'zh-CN': '已收藏', en: 'Saved', ja: '登録済み' },
  'trend.fav.remove': { 'zh-CN': '取消收藏', en: 'Remove from favorites', ja: 'お気に入りを解除' },
  'trend.fav.stamp': { 'zh-CN': '已收藏', en: 'SAVED', ja: '保存済' },
  'trend.fav.stampShort': { 'zh-CN': '收藏', en: 'FAV', ja: '保存' },

  // 涨星与名次变化（TrendRow / TrendCard）
  'trend.gain.mention': { 'zh-CN': '讨论热度', en: 'Buzz', ja: '話題度' },
  'trend.gain.stars': { 'zh-CN': '本榜涨星', en: 'Stars Gained', ja: 'スター増' },
  'trend.delta.new': { 'zh-CN': '首次出现在该榜', en: 'First time on this board', ja: 'このボードに初登場' },
  'trend.delta.up': {
    'zh-CN': '较上次上升 {count} 名',
    en: 'Up {count} rank(s) from last snapshot',
    ja: '前回より {count} 位上昇',
  },
  'trend.delta.down': {
    'zh-CN': '较上次下降 {count} 名',
    en: 'Down {count} rank(s) from last snapshot',
    ja: '前回より {count} 位下降',
  },
  'trend.delta.flat': { 'zh-CN': '名次持平', en: 'Rank unchanged', ja: '順位変動なし' },
  'trend.card.gainTip': { 'zh-CN': '{label} {value}', en: '{label} {value}', ja: '{label} {value}' },

  // 榜单行（TrendRow.vue）
  'trend.meta.forks': { 'zh-CN': 'Fork {count}', en: 'Forks {count}', ja: 'Fork {count}' },
  'trend.meta.contributors': {
    'zh-CN': '贡献者 {count}',
    en: '{count} contributors',
    ja: 'コントリビューター {count}',
  },
  'trend.meta.bestRank': { 'zh-CN': '最佳 #{rank}', en: 'Best #{rank}', ja: '最高 #{rank}' },
  'trend.meta.featured': { 'zh-CN': '入选 {count} 次', en: 'Featured {count}×', ja: '掲載 {count}回' },
  'trend.meta.score': { 'zh-CN': 'Score {score}', en: 'Score {score}', ja: 'Score {score}' },
  'trend.meta.timesListed': {
    'zh-CN': '累计上榜 {count} 次',
    en: 'Listed {count}×',
    ja: '累計 {count}回ランクイン',
  },
  'trend.meta.firstListed': { 'zh-CN': '首次上榜', en: 'First appearance', ja: '初ランクイン' },
  'trend.row.aiTip': {
    'zh-CN': '在 zread.ai 查看 AI 解读',
    en: 'View AI summary on zread.ai',
    ja: 'zread.ai で AI 解説を見る',
  },
  'trend.row.toNote': { 'zh-CN': '转存为笔记', en: 'Save as note', ja: 'ノートに保存' },
  'trend.row.toNoteAria': {
    'zh-CN': '转存为笔记：{repo}',
    en: 'Save as note: {repo}',
    ja: 'ノートに保存：{repo}',
  },
  'trend.row.toTodo': { 'zh-CN': '加入待办', en: 'Add to tasks', ja: 'タスクに追加' },
  'trend.row.toTodoAria': {
    'zh-CN': '加入待办：{repo}',
    en: 'Add to tasks: {repo}',
    ja: 'タスクに追加：{repo}',
  },
  'trend.row.openRepoTip': {
    'zh-CN': '在浏览器打开仓库',
    en: 'Open repository in browser',
    ja: 'ブラウザでリポジトリを開く',
  },
  'trend.row.problemSolved': {
    'zh-CN': '解决了什么',
    en: 'What It Solves',
    ja: '解決する課題',
  },
  'trend.row.gainTip': {
    'zh-CN': '{label} {value}（榜首 {max}）',
    en: '{label} {value} (Top: {max})',
    ja: '{label} {value}（トップ {max}）',
  },

  // 历史榜单日历组件（TrendCalendar.vue）
  'trend.cal.wd.mon': { 'zh-CN': '一', en: 'Mon', ja: '月' },
  'trend.cal.wd.tue': { 'zh-CN': '二', en: 'Tue', ja: '火' },
  'trend.cal.wd.wed': { 'zh-CN': '三', en: 'Wed', ja: '水' },
  'trend.cal.wd.thu': { 'zh-CN': '四', en: 'Thu', ja: '木' },
  'trend.cal.wd.fri': { 'zh-CN': '五', en: 'Fri', ja: '金' },
  'trend.cal.wd.sat': { 'zh-CN': '六', en: 'Sat', ja: '土' },
  'trend.cal.wd.sun': { 'zh-CN': '日', en: 'Sun', ja: '日' },
  'trend.cal.prevMonth': { 'zh-CN': '上个月', en: 'Previous month', ja: '前の月' },
  'trend.cal.nextMonth': { 'zh-CN': '下个月', en: 'Next month', ja: '次の月' },
  'trend.cal.monthSummary': {
    'zh-CN': '本月 {month} / 共 {total} 天',
    en: '{month} this month / {total} total',
    ja: '今月 {month}日 / 計 {total}日',
  },
  'trend.cal.latestMonth': { 'zh-CN': '回到最新月', en: 'Latest month', ja: '最新月へ' },
  'trend.cal.cellWithData': {
    'zh-CN': '{date} · {count} 条（点击查看）',
    en: '{date} · {count} items (click to view)',
    ja: '{date} · {count}件（クリックして表示）',
  },
  'trend.cal.cellEmpty': {
    'zh-CN': '{date} · 无快照',
    en: '{date} · No snapshot',
    ja: '{date} · スナップショットなし',
  },
  'trend.cal.legendDensity': { 'zh-CN': '条目少 → 多', en: 'Fewer → More', ja: '件数 少 → 多' },
  'trend.cal.legendEmpty': { 'zh-CN': '无快照', en: 'No snapshot', ja: 'スナップショットなし' },
  'trend.cal.legendLatest': { 'zh-CN': '最新一天', en: 'Latest day', ja: '最新日' },
  'trend.cal.legendViewing': { 'zh-CN': '当前查看', en: 'Viewing', ja: '表示中' },
  'trend.cal.singleDayTip': {
    'zh-CN': '当前只有 1 天快照。历史榜单需要连续采集多天，日历上才会出现更多可选日期。',
    en: 'Only 1 snapshot day is recorded so far. Collect boards over multiple days to unlock historical calendar dates.',
    ja: '現在スナップショットは1日分のみです。複数日にわたり収集するとカレンダーから履歴を選択できます。',
  },

  // 榜单主视图（TrendListView.vue）
  'trend.handoff.todoPrefix': { 'zh-CN': '调研项目：', en: 'Explore repo: ', ja: 'リポジトリ調査：' },
  'trend.msg.toNoteFailed': { 'zh-CN': '转存笔记失败', en: 'Failed to save as note', ja: 'ノート保存に失敗' },
  'trend.msg.toTodoFailed': { 'zh-CN': '加入待办失败', en: 'Failed to add task', ja: 'タスク追加に失敗' },
  'trend.msg.previewError': {
    'zh-CN': '浏览器预览模式下无法读取榜单数据，请运行桌面应用。',
    en: 'Board data is unavailable in browser preview mode. Please run the desktop app.',
    ja: 'ブラウザプレビューではランキングデータを取得できません。デスクトップ版を実行してください。',
  },
  'trend.msg.favAdded': { 'zh-CN': '已收藏 {repo}', en: 'Saved {repo} to favorites', ja: '{repo} をお気に入りに追加しました' },
  'trend.msg.favFailed': { 'zh-CN': '收藏操作失败', en: 'Favorite action failed', ja: 'お気に入り操作に失敗しました' },
  'trend.msg.updated': { 'zh-CN': '榜单数据已更新', en: 'Board data updated', ja: 'ランキングデータを更新しました' },
  'trend.msg.updatePartial': {
    'zh-CN': '更新未完全成功，详见弹窗',
    en: 'Update finished with issues — see dialog for details',
    ja: '更新が完全には完了しませんでした。詳細はダイアログを確認してください',
  },
  'trend.msg.updateFailed': {
    'zh-CN': '更新请求失败：{error}',
    en: 'Update request failed: {error}',
    ja: '更新リクエストに失敗しました：{error}',
  },
  'trend.msg.invalidRepo': {
    'zh-CN': '仓库名无效，无法打开 zread.ai：{repo}',
    en: 'Invalid repository name, cannot open zread.ai: {repo}',
    ja: 'リポジトリ名が無効のため zread.ai を開けません：{repo}',
  },
  'trend.msg.openZreadFailed': {
    'zh-CN': '打开 zread.ai 失败',
    en: 'Failed to open zread.ai',
    ja: 'zread.ai を開けませんでした',
  },
  'trend.msg.autoUpdated': {
    'zh-CN': '榜单已自动更新',
    en: 'Boards updated automatically',
    ja: 'ランキングが自動更新されました',
  },
  'trend.msg.autoUpdatedAi': {
    'zh-CN': '已自动补全 {succeeded} 条中文解读',
    en: 'Auto-filled {succeeded} AI summaries',
    ja: '{succeeded}件の AI 解説を自動補完しました',
  },
  'trend.msg.autoUpdatedAiWithFail': {
    'zh-CN': '已自动补全 {succeeded} 条中文解读，{failed} 条失败',
    en: 'Auto-filled {succeeded} AI summaries ({failed} failed)',
    ja: '{succeeded}件の AI 解説を自動補完しました（{failed}件失敗）',
  },

  'trend.sort.rank': { 'zh-CN': '名次', en: 'Rank', ja: '順位' },
  'trend.sort.starsGained': { 'zh-CN': '涨星数', en: 'Stars Gained', ja: 'スター増' },
  'trend.sort.stars': { 'zh-CN': '总星数', en: 'Total Stars', ja: '総スター' },
  'trend.sort.timesListed': { 'zh-CN': '上榜次数', en: 'Appearances', ja: 'ランクイン回数' },
  'trend.sort.repo': { 'zh-CN': '仓库名', en: 'Repository', ja: 'リポジトリ名' },
  'trend.sort.language': { 'zh-CN': '语言', en: 'Language', ja: '言語' },
  'trend.sort.asc': { 'zh-CN': '升序', en: 'Asc', ja: '昇順' },
  'trend.sort.desc': { 'zh-CN': '降序', en: 'Desc', ja: '降順' },
  'trend.sort.ascTip': {
    'zh-CN': '当前升序，点击切换降序',
    en: 'Ascending — click for descending',
    ja: '昇順（クリックして降順に切替）',
  },
  'trend.sort.descTip': {
    'zh-CN': '当前降序，点击切换升序',
    en: 'Descending — click for ascending',
    ja: '降順（クリックして昇順に切替）',
  },

  'trend.stale.loading': { 'zh-CN': '读取中', en: 'Loading', ja: '読み込み中' },
  'trend.stale.error': { 'zh-CN': '数据未加载', en: 'Not loaded', ja: '未読み込み' },
  'trend.stale.behind': { 'zh-CN': '滞后 {days} 天', en: '{days}d behind', ja: '{days}日遅れ' },
  'trend.stale.fresh': { 'zh-CN': '数据最新', en: 'Up to date', ja: '最新' },

  'trend.header.newCount': { 'zh-CN': '{count} 个新上榜', en: '{count} new', ja: '新規 {count}件' },
  'trend.header.historicalFlag': { 'zh-CN': '历史快照', en: 'Historical', ja: '履歴スナップショット' },
  'trend.metric.snapshot': { 'zh-CN': '快照', en: 'Snapshot', ja: 'スナップショット' },
  'trend.metric.history': { 'zh-CN': '历史', en: 'History', ja: '履歴' },
  'trend.metric.days': { 'zh-CN': '{count} 天', en: '{count} days', ja: '{count}日' },
  'trend.metric.repos': { 'zh-CN': '仓库', en: 'Repos', ja: 'リポジトリ' },
  'trend.metric.summaries': { 'zh-CN': '中文解读', en: 'AI Summaries', ja: 'AI解説' },

  'trend.step.prev': {
    'zh-CN': '上一份快照 {date}（←）',
    en: 'Previous snapshot {date} (←)',
    ja: '前のスナップショット {date}（←）',
  },
  'trend.step.earliest': {
    'zh-CN': '已经是最早一份快照',
    en: 'Already at the earliest snapshot',
    ja: '最古のスナップショットです',
  },
  'trend.step.next': {
    'zh-CN': '下一份快照 {date}（→）',
    en: 'Next snapshot {date} (→)',
    ja: '次のスナップショット {date}（→）',
  },
  'trend.step.latest': {
    'zh-CN': '已经是最新一份快照',
    en: 'Already at the latest snapshot',
    ja: '最新のスナップショットです',
  },

  'trend.action.backToLatest': { 'zh-CN': '返回最新', en: 'Latest', ja: '最新へ戻る' },
  'trend.action.historyShort': { 'zh-CN': '历史', en: 'History', ja: '履歴' },
  'trend.action.calendar': { 'zh-CN': '历史日历', en: 'Calendar', ja: '履歴カレンダー' },
  'trend.action.reloadLocal': { 'zh-CN': '重读本地', en: 'Reload Local', ja: 'ローカル再読込' },
  'trend.action.batchTip': {
    'zh-CN': '用已接入的 AI 为缺中文解读的仓库批量生成「介绍 / 解决了什么」，并缓存到本地',
    en: 'Use configured AI models to batch-generate summaries and "What It Solves" notes and cache them locally',
    ja: '設定済みAIモデルで未解説リポジトリの概要と「解決する課題」を一括生成しローカルにキャッシュします',
  },
  'trend.action.batchRunning': {
    'zh-CN': '补全中 {done}/{total}',
    en: 'Filling {done}/{total}',
    ja: '補完中 {done}/{total}',
  },
  'trend.action.batchCount': { 'zh-CN': 'AI 补全 {count}', en: 'AI Fill {count}', ja: 'AI補完 {count}' },
  'trend.action.batch': { 'zh-CN': 'AI 补全', en: 'AI Fill', ja: 'AI補完' },
  'trend.action.sourceSite': { 'zh-CN': '源站', en: 'Source', ja: '元サイト' },
  'trend.action.updating': { 'zh-CN': '更新中…', en: 'Updating…', ja: '更新中…' },
  'trend.action.updateData': { 'zh-CN': '更新数据', en: 'Update Data', ja: 'データ更新' },

  'trend.search.placeholder': {
    'zh-CN': '搜索仓库 / 描述 / 中文解读',
    en: 'Search repos, descriptions, summaries',
    ja: 'リポジトリ・概要・解説を検索',
  },
  'trend.filter.onlyNew': { 'zh-CN': '只看首次上榜', en: 'New Only', ja: '初登場のみ' },
  'trend.toolbar.totalCount': { 'zh-CN': '共 {count} 条', en: '{count} items', ja: '計 {count}件' },

  'trend.hint.historical': {
    'zh-CN': '正在查看 {date} 的历史榜单：名次变化与「新上榜」均以该日之前的快照计算。',
    en: 'Viewing historical snapshot from {date}: rank deltas and "NEW" badges are calculated against prior snapshots.',
    ja: '{date} の履歴ランキングを表示中：順位変動と「NEW」はそれ以前のスナップショットを基準に算出されています。',
  },
  'trend.hint.singleDay': {
    'zh-CN': '历史数据仅 1 天，全部条目暂时都会显示为「新上榜」——连续采集多天后即可在日历上回看。',
    en: 'Only 1 day of history is recorded, so all items are marked "NEW" for now. Collect over multiple days to track changes.',
    ja: '履歴データが1日分のみのため全件が「NEW」表示になります。複数日収集するとカレンダーで推移を確認できます。',
  },

  'trend.batch.allDone': {
    'zh-CN': '当前榜单的中文解读已全部生成',
    en: 'All repositories on this board already have AI summaries',
    ja: 'このボードのリポジトリ解説はすべて生成済みです',
  },
  'trend.batch.stopped': {
    'zh-CN': '已停止，完成 {done}/{total}',
    en: 'Stopped — completed {done}/{total}',
    ja: '停止しました（完了 {done}/{total}）',
  },
  'trend.batch.abortedSummary': {
    'zh-CN': '连续 {limit} 条失败，已自动停止；完成 {done}/{total}，{failed} 条失败，详见上方错误提示',
    en: 'Auto-stopped after {limit} consecutive failures; completed {done}/{total} ({failed} failed). See error banner above.',
    ja: '{limit}件連続失敗のため自動停止しました（完了 {done}/{total}、失敗 {failed}件）。上のエラーをご確認ください。',
  },
  'trend.batch.failedSummary': {
    'zh-CN': '完成 {done}/{total}，{failed} 条失败，详见上方错误提示',
    en: 'Completed {done}/{total} ({failed} failed). See error banner above.',
    ja: '完了 {done}/{total}（失敗 {failed}件）。上のエラーをご確認ください。',
  },
  'trend.batch.completed': {
    'zh-CN': '全部完成，共 {total} 条',
    en: 'All done ({total} items)',
    ja: 'すべて完了しました（計 {total}件）',
  },
  'trend.batch.stop': { 'zh-CN': '停止', en: 'Stop', ja: '停止' },
  'trend.batch.runningHint': {
    'zh-CN': '{repo} · 每条几秒到几十秒，生成结果缓存到本地、刷新不丢',
    en: '{repo} · Each repo takes a few seconds; results are cached locally',
    ja: '{repo} · 1件あたり数秒〜数十秒かかります。結果はローカルにキャッシュされます',
  },
  'trend.batch.errorTitle': { 'zh-CN': 'AI 补全解读失败', en: 'AI Batch Fill Failed', ja: 'AI 一括解説に失敗しました' },
  'trend.batch.errorHelp': {
    'zh-CN': '常见原因：AI 服务地址未启动或端口写错、API Key 无效、模型只输出思考过程没有正文、请求超时。请到「系统管理 → 设置」用「测试连接」验证后重试。',
    en: 'Common causes: AI endpoint not running or wrong port, invalid API key, model returned only reasoning text, or timeout. Verify via "System → General Settings → Test" and retry.',
    ja: '主な原因：AIエンドポイント未起動／ポート誤り、APIキー無効、思考テキストのみ出力、タイムアウト。「システム管理 → 基本設定」の「接続テスト」で確認後にお試しください。',
  },

  'trend.empty.noMatch': { 'zh-CN': '没有符合条件的仓库', en: 'No matching repositories', ja: '条件に一致するリポジトリがありません' },
  'trend.empty.noData': { 'zh-CN': '这一天没有采集到榜单条目', en: 'No board items collected for this date', ja: 'この日のランキングデータはありません' },
  'trend.empty.noMatchHint': {
    'zh-CN': '试试换个关键词，或关掉「只看首次上榜」',
    en: 'Try a different keyword or turn off "New Only"',
    ja: '別のキーワードを試すか「初登場のみ」をオフにしてください',
  },
  'trend.empty.noDataHint': {
    'zh-CN': '点右上角「更新数据」采集一次，或换一天查看历史快照',
    en: 'Click "Update Data" at top-right to fetch, or pick another snapshot date',
    ja: '右上の「データ更新」で取得するか、別の日付のスナップショットを選択してください',
  },
  'trend.empty.clearFilters': { 'zh-CN': '清空筛选条件', en: 'Clear Filters', ja: '絞り込みをクリア' },

  'trend.calDialog.title': { 'zh-CN': '历史榜单日历', en: 'Board Snapshot Calendar', ja: '履歴ランキングカレンダー' },
  'trend.calDialog.desc': {
    'zh-CN': '点选有快照的日期查看当天「{board}」的完整排名；灰格没有快照，不可选。可翻月回看。',
    en: 'Select a highlighted date to view the full "{board}" snapshot for that day; grey cells have no snapshot.',
    ja: '色付きの日付を選ぶと「{board}」の当時の順位を表示します。グレーの日付にはスナップショットがありません。',
  },
  'trend.calDialog.loadError': {
    'zh-CN': '读取日历失败：{error}',
    en: 'Failed to load calendar: {error}',
    ja: 'カレンダーの読み込みに失敗しました：{error}',
  },

  'trend.updateDialog.title': { 'zh-CN': '更新数据', en: 'Update Board Data', ja: 'データ更新' },
  'trend.updateDialog.success': { 'zh-CN': '采集成功，快照已刷新', en: 'Collection succeeded — snapshots refreshed', ja: '収集に成功し、スナップショットを更新しました' },
  'trend.updateDialog.failed': { 'zh-CN': '更新未完成', en: 'Update incomplete', ja: '更新が未完了です' },
  'trend.updateDialog.outputLabel': { 'zh-CN': '采集脚本输出', en: 'Collector Output', ja: 'コレクター出力' },
  'trend.updateDialog.noOutput': { 'zh-CN': '（无输出）', en: '(No output)', ja: '（出力なし）' },
  'trend.updateDialog.closeCountdown': { 'zh-CN': '关闭 ({seconds}s)', en: 'Close ({seconds}s)', ja: '閉じる ({seconds}s)' },

  // 仓库星图（TrendAtlasView.vue）
  'trend.atlas.title': { 'zh-CN': '仓库星图', en: 'Repo Atlas', ja: 'リポジトリ星図' },
  'trend.atlas.subtitle': {
    'zh-CN': '工作台库里出现过的全部仓库 · 跨榜单跨快照按仓库名去重 · 按主题聚成星座',
    en: 'All repositories ever indexed in Baili-work DB · deduplicated across boards & snapshots · clustered by topic',
    ja: 'ワークベンチDBに収録された全リポジトリを重複排除し、テーマ別の星座として可視化',
  },
  'trend.atlas.statTotal': { 'zh-CN': '收录 {count} 个仓库', en: '{count} repos indexed', ja: '収録 {count}件' },
  'trend.atlas.statLatest': { 'zh-CN': '数据截至 {date}', en: 'Updated {date}', ja: '最新 {date}' },
  'trend.atlas.reloadTip': { 'zh-CN': '重新读取工作台库', en: 'Reload from Baili-work DB', ja: 'ワークベンチDBから再読込' },
  'trend.atlas.loadError': {
    'zh-CN': '读取工作台库中的仓库失败：{error}',
    en: 'Failed to load repositories from Baili-work DB: {error}',
    ja: 'ワークベンチDBからのリポジトリ読み込みに失敗しました：{error}',
  },
  'trend.atlas.detailError': {
    'zh-CN': '读取仓库详情失败：{error}',
    en: 'Failed to load repository details: {error}',
    ja: 'リポジトリ詳細の読み込みに失敗しました：{error}',
  },
  'trend.atlas.aiError': {
    'zh-CN': 'AI 补充解读失败：{error}',
    en: 'AI summary generation failed: {error}',
    ja: 'AI 解説の補完に失敗しました：{error}',
  },
  'trend.atlas.favError': {
    'zh-CN': '切换收藏失败：{error}',
    en: 'Failed to toggle favorite: {error}',
    ja: 'お気に入りの切替に失敗しました：{error}',
  },
  'trend.atlas.searchPlaceholder': {
    'zh-CN': '搜仓库名、语言或简介',
    en: 'Search repo, language, or summary',
    ja: 'リポジトリ名・言語・概要を検索',
  },
  'trend.atlas.loading': { 'zh-CN': '正在读取工作台库…', en: 'Loading Baili-work DB…', ja: 'ワークベンチDBを読み込み中…' },
  'trend.atlas.emptyFiltered': { 'zh-CN': '当前筛选条件下没有仓库', en: 'No repositories match the current filter', ja: '現在の条件に一致するリポジトリがありません' },
  'trend.atlas.emptyAll': { 'zh-CN': '暂无榜单数据', en: 'No board data yet', ja: 'ランキングデータがありません' },
  'trend.atlas.refreshing': { 'zh-CN': '刷新中…', en: 'Refreshing…', ja: '更新中…' },
  'trend.atlas.noDesc': { 'zh-CN': '暂无简介', en: 'No description', ja: '概要なし' },
  'trend.atlas.listSep': { 'zh-CN': '、', en: ', ', ja: '・' },
  'trend.atlas.tip.hub': {
    'zh-CN': '{count} 个仓库 · 点击只看这一主题',
    en: '{count} repos · click to focus this topic',
    ja: '{count}件のリポジトリ · クリックしてこのテーマに絞込',
  },
  'trend.atlas.tip.topic': { 'zh-CN': '主题：{topic}', en: 'Topic: {topic}', ja: 'テーマ：{topic}' },
  'trend.atlas.tip.stats': {
    'zh-CN': '★ {stars} · 上榜 {times} 次 · {sources}',
    en: '★ {stars} · Listed {times}× · {sources}',
    ja: '★ {stars} · ランクイン {times}回 · {sources}',
  },
  'trend.atlas.tip.clickDetail': { 'zh-CN': '点击查看详情', en: 'Click to inspect details', ja: 'クリックして詳細を表示' },
  'trend.atlas.foot.link': { 'zh-CN': '连线：仓库 → 所属主题', en: 'Lines: Repo → Topic', ja: '線：リポジトリ → テーマ' },
  'trend.atlas.foot.size': { 'zh-CN': '节点越大 stars 越多', en: 'Larger node = more stars', ja: 'ノードの大きさ＝スター数' },
  'trend.atlas.foot.interact': {
    'zh-CN': '滚轮缩放 · 拖拽平移 · 点中心只看该主题',
    en: 'Scroll to zoom · drag to pan · click hub to filter topic',
    ja: 'ホイールで拡大縮小 · ドラッグで移動 · 中心クリックでテーマ絞込',
  },
  'trend.atlas.rail.eyebrow': { 'zh-CN': '当前主题', en: 'Active Topic', ja: '選択中のテーマ' },
  'trend.atlas.rail.limitHint': {
    'zh-CN': '列表仅显示前 {limit} 条，星图包含全部 {total} 个节点',
    en: 'List shows top {limit}; constellation renders all {total} nodes',
    ja: 'リストは上位 {limit}件を表示（星図には全 {total}ノードを表示）',
  },

  // 仓库星图主题（与 Go internal/trendshift/atlas.go 键一致）
  'trend.atlas.topic.all.desc': {
    'zh-CN': '工作台库里出现过的所有仓库',
    en: 'Every repository recorded in Baili-work DB',
    ja: 'ワークベンチDBに記録されたすべてのリポジトリ',
  },
  'trend.atlas.topic.multimodal.label': { 'zh-CN': '多模态创作', en: 'Multimodal', ja: 'マルチモーダル' },
  'trend.atlas.topic.multimodal.desc': {
    'zh-CN': '图像、视频、语音、音乐与视觉生成相关项目',
    en: 'Image, video, speech, music, and visual generation projects',
    ja: '画像・動画・音声・音楽・ビジュアル生成関連のプロジェクト',
  },
  'trend.atlas.topic.llm.label': { 'zh-CN': '模型与基建', en: 'LLM & Infra', ja: 'LLM・基盤' },
  'trend.atlas.topic.llm.desc': {
    'zh-CN': '大模型推理、RAG、评测、向量库与本地部署',
    en: 'LLM inference, RAG, evaluation, vector DBs, and local deployment',
    ja: 'LLM推論・RAG・評価・ベクトルDB・ローカル実行基盤',
  },
  'trend.atlas.topic.skills.label': { 'zh-CN': '技能与资源', en: 'Skills & Lists', ja: 'スキル・資料' },
  'trend.atlas.topic.skills.desc': {
    'zh-CN': 'Agent Skill、精选清单、教程与学习资料',
    en: 'Agent skills, curated awesome lists, tutorials, and learning resources',
    ja: 'エージェントスキル・厳選リスト・チュートリアル・学習資料',
  },
  'trend.atlas.topic.coding.label': { 'zh-CN': 'AI 编程', en: 'AI Coding', ja: 'AIコーディング' },
  'trend.atlas.topic.coding.desc': {
    'zh-CN': '编码助手、代码审查与开发工作流工具',
    en: 'Coding assistants, code review, and developer workflow tools',
    ja: 'コーディング支援・コードレビュー・開発ワークフローツール',
  },
  'trend.atlas.topic.agent.label': { 'zh-CN': 'AI 智能体', en: 'AI Agents', ja: 'AIエージェント' },
  'trend.atlas.topic.agent.desc': {
    'zh-CN': 'Agent 框架、MCP、记忆与自动化编排',
    en: 'Agent frameworks, MCP, memory, and workflow orchestration',
    ja: 'エージェントフレームワーク・MCP・メモリ・自律オーケストレーション',
  },
  'trend.atlas.topic.automation.label': { 'zh-CN': '爬虫与自动化', en: 'Automation', ja: '自動化・収集' },
  'trend.atlas.topic.automation.desc': {
    'zh-CN': '网页抓取、浏览器自动化、下载与代理',
    en: 'Web scraping, browser automation, downloaders, and proxies',
    ja: 'スクレイピング・ブラウザ自動化・ダウンローダー・プロキシ',
  },
  'trend.atlas.topic.engineering.label': { 'zh-CN': '工程与 Web', en: 'Engineering & Web', ja: '開発・Web' },
  'trend.atlas.topic.engineering.desc': {
    'zh-CN': 'UI 组件、自托管服务、运维与基础设施',
    en: 'UI components, self-hosted services, DevOps, and infrastructure',
    ja: 'UIコンポーネント・セルフホスト・運用・インフラ基盤',
  },
  'trend.atlas.topic.game.label': { 'zh-CN': '游戏与模拟', en: 'Games & Sim', ja: 'ゲーム・模擬' },
  'trend.atlas.topic.game.desc': {
    'zh-CN': '游戏引擎、模拟器与机器人项目',
    en: 'Game engines, emulators, simulators, and robotics',
    ja: 'ゲームエンジン・エミュレーター・シミュレーター・ロボティクス',
  },
  'trend.atlas.topic.other.label': { 'zh-CN': '其他', en: 'Other', ja: 'その他' },
  'trend.atlas.topic.other.desc': {
    'zh-CN': '暂未归入上述主题的项目，多为工具、库与专业领域应用',
    en: 'General utilities, libraries, and domain-specific projects',
    ja: '上記テーマ以外のツール・ライブラリ・専門分野アプリ',
  },

  // 仓库星图详情抽屉
  'trend.atlas.drawer.eyebrow': { 'zh-CN': '仓库详情', en: 'Repository Details', ja: 'リポジトリ詳細' },
  'trend.atlas.drawer.zreadTip': {
    'zh-CN': '在 zread.ai 阅读完整解读',
    en: 'Read full guide on zread.ai',
    ja: 'zread.ai で全文解説を読む',
  },
  'trend.atlas.drawer.favAddTip': { 'zh-CN': '收藏这个仓库', en: 'Save this repository', ja: 'このリポジトリをお気に入り登録' },
  'trend.atlas.drawer.openGithubTip': {
    'zh-CN': '在浏览器打开 GitHub 仓库',
    en: 'Open GitHub repository in browser',
    ja: 'ブラウザで GitHub リポジトリを開く',
  },
  'trend.atlas.drawer.timesListed': {
    'zh-CN': '上榜 {count} 次',
    en: 'Listed {count}×',
    ja: 'ランクイン {count}回',
  },
  'trend.atlas.drawer.aiFilling': { 'zh-CN': 'AI 补写中…', en: 'Generating AI summary…', ja: 'AI 解説生成中…' },
  'trend.atlas.drawer.aiFill': { 'zh-CN': 'AI 补充解读', en: 'Generate AI Summary', ja: 'AI 解説を補完' },
  'trend.atlas.drawer.loadingRecords': { 'zh-CN': '读取跨榜记录…', en: 'Loading board history…', ja: 'ランキング履歴を読み込み中…' },
  'trend.atlas.drawer.sectionZh': { 'zh-CN': '中文解读', en: 'AI Summary', ja: 'AI 解説' },
  'trend.atlas.drawer.sectionZread': { 'zh-CN': 'Zread 速览', en: 'Zread Brief', ja: 'Zread 概要' },
  'trend.atlas.drawer.readFull': { 'zh-CN': '阅读全文 →', en: 'Read full →', ja: '全文を読む →' },
  'trend.atlas.drawer.zreadLoading': {
    'zh-CN': '正在读取 zread.ai 要点…',
    en: 'Loading highlights from zread.ai…',
    ja: 'zread.ai の要点を読み込み中…',
  },
  'trend.atlas.drawer.zreadHighlights': { 'zh-CN': '核心亮点', en: 'Key Highlights', ja: '主な特徴' },
  'trend.atlas.drawer.zreadLatest': { 'zh-CN': '最新进展', en: 'Latest Updates', ja: '最新動向' },
  'trend.atlas.drawer.sectionOrig': { 'zh-CN': '原简介', en: 'Original Description', ja: '元の説明' },
  'trend.atlas.drawer.sectionTags': { 'zh-CN': '标签', en: 'Tags', ja: 'タグ' },
  'trend.atlas.drawer.sectionRecords': { 'zh-CN': '上榜记录', en: 'Board Appearances', ja: 'ランクイン履歴' },
  'trend.atlas.drawer.rank': { 'zh-CN': '第 {rank} 名', en: 'Rank #{rank}', ja: '{rank}位' },

  // 收藏视图（TrendFavoritesView.vue）
  'trend.fav.eyebrow': { 'zh-CN': 'Collection', en: 'Collection', ja: 'Collection' },
  'trend.fav.subtitle': {
    'zh-CN': '本机保存 · 不随榜单更新丢失',
    en: 'Stored locally · preserved across board updates',
    ja: 'ローカル保存 · ランキング更新でも保持',
  },
  'trend.fav.title': { 'zh-CN': '收藏', en: 'Favorites', ja: 'お気に入り' },
  'trend.fav.repoCount': { 'zh-CN': '{count} 个仓库', en: '{count} repos', ja: '{count}件' },
  'trend.fav.statSources': { 'zh-CN': '覆盖榜单', en: 'Boards', ja: '対象ボード' },
  'trend.fav.statNoted': { 'zh-CN': '写过备注', en: 'With Notes', ja: 'メモ付き' },
  'trend.fav.statLatest': { 'zh-CN': '最近收藏', en: 'Last Saved', ja: '最新登録' },
  'trend.fav.addRepo': { 'zh-CN': '添加仓库', en: 'Add Repo', ja: 'リポジトリ追加' },
  'trend.fav.searchPlaceholder': {
    'zh-CN': '搜索仓库 / 简介 / 备注 / 标签',
    en: 'Search repo, summary, note, or tag',
    ja: 'リポジトリ・概要・メモ・タグを検索',
  },
  'trend.fav.sortLabel': { 'zh-CN': '排序', en: 'Sort', ja: '並び替え' },
  'trend.fav.sort.time': { 'zh-CN': '收藏时间', en: 'Saved Date', ja: '登録日時' },
  'trend.fav.sort.stars': { 'zh-CN': '星标', en: 'Stars', ja: 'スター数' },
  'trend.fav.sort.name': { 'zh-CN': '名称', en: 'Name', ja: '名前' },
  'trend.fav.emptyNone': { 'zh-CN': '还没有收藏任何仓库', en: 'No favorite repositories yet', ja: 'お気に入りリポジトリはまだありません' },
  'trend.fav.emptyNoMatch': { 'zh-CN': '没有匹配的收藏', en: 'No matching favorites', ja: '一致するお気に入りがありません' },
  'trend.fav.emptyNoneHint': {
    'zh-CN': '在任意榜单的仓库行右侧点星标，就会收进这里；备注可以写「为什么留着它」。',
    en: 'Click the star icon on any board item to save it here, and add notes on why you kept it.',
    ja: '各ランキングの星アイコンをクリックして追加できます。メモに「残した理由」を記録できます。',
  },
  'trend.fav.emptyNoMatchHint': {
    'zh-CN': '换个关键词，或把来源切片切回「全部」',
    en: 'Try a different keyword or switch the source filter back to "All"',
    ja: '別のキーワードを試すか、ソース絞り込みを「すべて」に戻してください',
  },
  'trend.fav.savedAt': { 'zh-CN': '收藏于 {date}', en: 'Saved {date}', ja: '登録日 {date}' },
  'trend.fav.notePlaceholder': {
    'zh-CN': '写点备注，比如为什么收藏、后续打算怎么用…',
    en: 'Add a note — why you saved it, how you plan to use it…',
    ja: 'メモを入力（保存した理由や活用予定など）…',
  },
  'trend.fav.noteLabel': { 'zh-CN': '备注', en: 'Note', ja: 'メモ' },
  'trend.fav.noteAdd': { 'zh-CN': '添加', en: 'Add', ja: '追加' },
  'trend.fav.noteEmpty': { 'zh-CN': '还没有备注', en: 'No note yet', ja: 'メモはまだありません' },
  'trend.fav.openTip': { 'zh-CN': '在浏览器打开', en: 'Open in browser', ja: 'ブラウザで開く' },
  'trend.fav.removeConfirm': {
    'zh-CN': '确定移除这条收藏？',
    en: 'Remove this favorite?',
    ja: 'このお気に入りを削除しますか？',
  },
  'trend.fav.removeConfirmBtn': { 'zh-CN': '移除', en: 'Remove', ja: '削除' },
  'trend.fav.removeTip': { 'zh-CN': '移除收藏', en: 'Remove favorite', ja: 'お気に入りを削除' },
  'trend.fav.previewError': {
    'zh-CN': '浏览器预览模式下无法读取收藏，请运行桌面应用。',
    en: 'Favorites are unavailable in browser preview mode. Please run the desktop app.',
    ja: 'ブラウザプレビューではお気に入りを取得できません。デスクトップ版を実行してください。',
  },
  'trend.fav.msg.inputRequired': {
    'zh-CN': '请输入仓库地址，例如 owner/name',
    en: 'Please enter a repository URL or owner/name',
    ja: 'リポジトリURLまたは owner/name を入力してください',
  },
  'trend.fav.msg.invalidRef': {
    'zh-CN': '地址格式不正确，应为 owner/name 或 GitHub 链接',
    en: 'Invalid format. Expected owner/name or a GitHub URL',
    ja: '形式が正しくありません。owner/name または GitHub URL を入力してください',
  },
  'trend.fav.msg.previewAdded': {
    'zh-CN': '已添加 {repo}（预览模式，未持久化）',
    en: 'Added {repo} (preview mode, not persisted)',
    ja: '{repo} を追加しました（プレビューモード・未保存）',
  },
  'trend.fav.msg.added': {
    'zh-CN': '已添加收藏 {repo}',
    en: 'Added {repo} to favorites',
    ja: '{repo} をお気に入りに追加しました',
  },
  'trend.fav.msg.addFailed': { 'zh-CN': '添加收藏失败', en: 'Failed to add favorite', ja: 'お気に入りの追加に失敗しました' },
  'trend.fav.msg.openFailed': { 'zh-CN': '打开链接失败', en: 'Failed to open link', ja: 'リンクを開けませんでした' },
  'trend.fav.msg.removed': {
    'zh-CN': '已移除收藏 {repo}',
    en: 'Removed {repo} from favorites',
    ja: '{repo} をお気に入りから削除しました',
  },
  'trend.fav.msg.removeFailed': { 'zh-CN': '移除收藏失败', en: 'Failed to remove favorite', ja: 'お気に入りの削除に失敗しました' },
  'trend.fav.msg.noteSaved': { 'zh-CN': '备注已保存', en: 'Note saved', ja: 'メモを保存しました' },
  'trend.fav.msg.noteSaveFailed': { 'zh-CN': '保存备注失败', en: 'Failed to save note', ja: 'メモの保存に失敗しました' },

  'trend.fav.dialog.title': { 'zh-CN': '添加仓库到收藏', en: 'Add Repository to Favorites', ja: 'お気に入りにリポジトリを追加' },
  'trend.fav.dialog.leadPre': {
    'zh-CN': '粘贴 GitHub 仓库地址，或直接输入',
    en: 'Paste a GitHub repository URL or enter',
    ja: 'GitHub リポジトリURLを貼り付けるか、',
  },
  'trend.fav.dialog.leadPost': {
    'zh-CN': '。会自动补全信息并生成中文解读。',
    en: ' directly. Metadata and AI summaries will be fetched automatically.',
    ja: ' を直接入力してください。メタデータとAI解説を自動取得します。',
  },
  'trend.fav.dialog.placeholder': {
    'zh-CN': 'https://github.com/owner/name  或  owner/name',
    en: 'https://github.com/owner/name  or  owner/name',
    ja: 'https://github.com/owner/name  または  owner/name',
  },
  'trend.fav.dialog.examplesLabel': { 'zh-CN': '支持：', en: 'Examples: ', ja: '入力例：' },
  'trend.fav.dialog.adding': { 'zh-CN': '添加中…', en: 'Adding…', ja: '追加中…' },
  'trend.fav.dialog.submit': { 'zh-CN': '添加收藏', en: 'Add Favorite', ja: 'お気に入りに追加' },
}

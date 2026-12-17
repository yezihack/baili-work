import type { MessageDict } from '../types'

/**
 * TODO 模块词典：任务（TodoView / 组件）、打卡（CheckinView）、日历（TodoCalendarView）、
 * 统计（TodoStatsView）与修行（TodoGameView）。
 */
export const todoMessages: MessageDict = {
  // ---------------------------------------------------------------------------
  // 优先级 / 通用时间 / 截止档位 / 时长
  // ---------------------------------------------------------------------------
  'todo.priority.3.label': { 'zh-CN': '重要', en: 'High', ja: '重要' },
  'todo.priority.3.rank': { 'zh-CN': '最高', en: 'Top', ja: '最優先' },
  'todo.priority.3.hint': {
    'zh-CN': '关键任务，优先推进',
    en: 'Critical tasks, tackle first',
    ja: '重要なタスク・最優先で進める',
  },
  'todo.priority.2.label': { 'zh-CN': '一般', en: 'Medium', ja: '通常' },
  'todo.priority.2.rank': { 'zh-CN': '中', en: 'Mid', ja: '中' },
  'todo.priority.2.hint': {
    'zh-CN': '按计划排期推进',
    en: 'Scheduled work on plan',
    ja: '計画に沿って進めるタスク',
  },
  'todo.priority.1.label': { 'zh-CN': '次要', en: 'Low', ja: '低' },
  'todo.priority.1.rank': { 'zh-CN': '低', en: 'Low', ja: '低' },
  'todo.priority.1.hint': {
    'zh-CN': '日常杂事，随手清理',
    en: 'Routine chores, clear anytime',
    ja: '日常の雑務・手が空いた時に処理',
  },

  'todo.date.today': { 'zh-CN': '今天', en: 'Today', ja: '今日' },
  'todo.due.preset.today': { 'zh-CN': '今天', en: 'Today', ja: '今日' },
  'todo.due.preset.tomorrow': { 'zh-CN': '明天', en: 'Tomorrow', ja: '明日' },
  'todo.due.preset.dayAfter': { 'zh-CN': '后天', en: 'In 2 days', ja: '明後日' },

  'todo.duration.sec': { 'zh-CN': '{s} 秒', en: '{s}s', ja: '{s}秒' },
  'todo.duration.min': { 'zh-CN': '{m} 分钟', en: '{m} min', ja: '{m}分' },
  'todo.duration.hour': { 'zh-CN': '{h} 小时', en: '{h} hr', ja: '{h}時間' },
  'todo.duration.hourMin': { 'zh-CN': '{h} 小时 {m} 分', en: '{h}h {m}m', ja: '{h}時間{m}分' },

  'todo.focus.extend.30m': { 'zh-CN': '30 分钟', en: '30m', ja: '30分' },
  'todo.focus.extend.1h': { 'zh-CN': '1 小时', en: '1h', ja: '1時間' },
  'todo.focus.extend.2h': { 'zh-CN': '2 小时', en: '2h', ja: '2時間' },
  'todo.focus.extend.4h': { 'zh-CN': '4 小时', en: '4h', ja: '4時間' },
  'todo.focus.extend.8h': { 'zh-CN': '8 小时', en: '8h', ja: '8時間' },
  'todo.focus.extend.16h': { 'zh-CN': '16 小时', en: '16h', ja: '16時間' },
  'todo.focus.extend.24h': { 'zh-CN': '24 小时', en: '24h', ja: '24時間' },
  'todo.focus.extend.48h': { 'zh-CN': '48 小时', en: '48h', ja: '48時間' },

  // ---------------------------------------------------------------------------
  // 快速录入条（TodoComposer）
  // ---------------------------------------------------------------------------
  'todo.composer.placeholder': {
    'zh-CN': '明天下午3点交周报 #工作 !重要，回车即可添加',
    en: 'Submit report 2026-05-01 15:00 #work !!!, press Enter to add',
    ja: '明日15:00 週報提出 #仕事 !!!（Enterで追加）',
  },
  'todo.composer.add': { 'zh-CN': '添加', en: 'Add', ja: '追加' },
  'todo.composer.saveAs': {
    'zh-CN': '保存为「{title}」',
    en: 'Save as "{title}"',
    ja: '「{title}」として保存',
  },
  'todo.composer.syntaxHint': {
    'zh-CN': '支持「明天 / 下周三 / 11月20日 / 下午3点」+ #标签 + !重要 · !一般 · !次要',
    en: 'Supports date/time (e.g. 11/20 15:00) + #tag + !!! / !! / !',
    ja: '日付・時刻（例：11/20 15:00）+ #タグ + !!! / !! / ! に対応',
  },

  // ---------------------------------------------------------------------------
  // 左侧进行中卡片（TodoFocusCard）与到点弹窗（TodoFocusPrompt）
  // ---------------------------------------------------------------------------
  'todo.focus.dockAria': { 'zh-CN': '进行中的任务', en: 'Focusing tasks', ja: '集中中のタスク' },
  'todo.focus.label': { 'zh-CN': '进行中', en: 'Focusing', ja: '集中中' },
  'todo.focus.openTodoTip': { 'zh-CN': '打开 TODO 页面', en: 'Open Tasks page', ja: 'タスク画面を開く' },
  'todo.focus.viewAll': { 'zh-CN': '全部', en: 'All', ja: 'すべて' },
  'todo.focus.rowTitleTip': {
    'zh-CN': '{title} · 点击查看任务',
    en: '{title} · Click to view tasks',
    ja: '{title} · クリックしてタスクを見る',
  },
  'todo.focus.plan': { 'zh-CN': '计划 {span}', en: 'Plan {span}', ja: '予定 {span}' },
  'todo.focus.expiredPending': {
    'zh-CN': '计划时间已用完，待确认',
    en: 'Planned time is up, awaiting action',
    ja: '予定時間が終了しました（確認待ち）',
  },
  'todo.focus.remain': { 'zh-CN': '剩余 {time}', en: '{time} left', ja: '残り {time}' },
  'todo.focus.timeUp': { 'zh-CN': '时间到', en: "Time's up", ja: '時間終了' },
  'todo.focus.markDone': { 'zh-CN': '标记完成', en: 'Mark Done', ja: '完了にする' },
  'todo.focus.extend10m': { 'zh-CN': '追加 10 分钟', en: 'Extend 10 min', ja: '10分延長' },
  'todo.focus.pauseTimer': { 'zh-CN': '暂停计时', en: 'Pause timer', ja: 'タイマー一時停止' },
  'todo.focus.markFailedTip': {
    'zh-CN': '标记失败（不计入完成度，可恢复）',
    en: 'Mark as Failed (excluded from completion rate, restorable)',
    ja: '失敗にする（完了率対象外・復元可能）',
  },
  'todo.focus.showTop3': { 'zh-CN': '只看前 3 条', en: 'Show top 3', ja: '上位3件のみ表示' },
  'todo.focus.expandAll': {
    'zh-CN': '展开全部 {count} 条',
    en: 'Show all {count}',
    ja: '全{count}件を表示',
  },

  'todo.prompt.aria': { 'zh-CN': '任务时间到', en: "Task time's up", ja: 'タスクの時間終了' },
  'todo.prompt.eyebrow': { 'zh-CN': '进行中 · 时间到', en: "FOCUSING · TIME'S UP", ja: '集中中 · 時間終了' },
  'todo.prompt.summary': {
    'zh-CN': '计划 {plan} · 已用 {elapsed}',
    en: 'Planned {plan} · Elapsed {elapsed}',
    ja: '予定 {plan} · 経過 {elapsed}',
  },
  'todo.prompt.later': { 'zh-CN': '稍后再说', en: 'Decide Later', ja: '後で決める' },
  'todo.prompt.desc': {
    'zh-CN': '计划时间已经用完，这条任务完成了吗？没完成可以追加时间接着做，或者标记为失败。',
    en: 'Planned time is up. Did you finish this task? You can extend the timer to keep going or mark it as Failed.',
    ja: '予定時間が終了しました。タスクは完了しましたか？未完了の場合は時間を延長するか、失敗として記録できます。',
  },
  'todo.prompt.extendLabel': { 'zh-CN': '追加时长', en: 'Extend Duration', ja: '延長時間' },
  'todo.prompt.extendAction': { 'zh-CN': '追加 {duration}', en: 'Extend by {duration}', ja: '{duration} 延長する' },
  'todo.prompt.markFailed': { 'zh-CN': '标记失败', en: 'Mark Failed', ja: '失敗にする' },

  // ---------------------------------------------------------------------------
  // 任务节点（TodoNode）
  // ---------------------------------------------------------------------------
  'todo.status.frozen': { 'zh-CN': '已冻结', en: 'Frozen', ja: '凍結' },
  'todo.status.failed': { 'zh-CN': '已失败', en: 'Failed', ja: '失敗' },
  'todo.status.dropped': { 'zh-CN': '已放弃', en: 'Abandoned', ja: '中止' },

  'todo.node.rewardShort': {
    'zh-CN': '{stone} 灵石 · {cultivation} 修为',
    en: '{stone} Stones · {cultivation} Cult.',
    ja: '{stone} 霊石 · {cultivation} 修為',
  },
  'todo.node.earnPrefix': { 'zh-CN': '可得 {reward}', en: '+{reward}', ja: '獲得 {reward}' },
  'todo.node.rewardHintWithDue': {
    'zh-CN': '优先级 {priority}（{label}）完成后可得 {stone} 灵石 + {cultivation} 修为；准时完成灵石 ×1.2，即 {onTimeStone} 灵石 + {onTimeCultivation} 修为。同一任务同一自然日只发一次，撤销完成不回收。',
    en: 'Priority {priority} ({label}) grants {stone} Spirit Stones + {cultivation} Cultivation on completion; on-time bonus ×1.2 Spirit Stones ({onTimeStone} + {onTimeCultivation}). Granted once per task per day; undoing does not claw back.',
    ja: '優先度 {priority}（{label}）完了で {stone} 霊石 + {cultivation} 修為を獲得。期限内完了で霊石 ×1.2（{onTimeStone} 霊石 + {onTimeCultivation} 修為）。同一タスクは1日1回まで付与され、完了取消でも回収されません。',
  },
  'todo.node.rewardHintNoDue': {
    'zh-CN': '优先级 {priority}（{label}）完成后可得 {stone} 灵石 + {cultivation} 修为；没有截止时间，不享准时加成。同一任务同一自然日只发一次，撤销完成不回收。',
    en: 'Priority {priority} ({label}) grants {stone} Spirit Stones + {cultivation} Cultivation on completion; no due date, so no on-time bonus. Granted once per task per day; undoing does not claw back.',
    ja: '優先度 {priority}（{label}）完了で {stone} 霊石 + {cultivation} 修為を獲得。期限未設定のため期限内ボーナス対象外。同一タスクは1日1回まで付与され、完了取消でも回収されません。',
  },
  'todo.node.copyPathHint': {
    'zh-CN': '复制任务名称：{path}',
    en: 'Copy task path: {path}',
    ja: 'タスク名をコピー：{path}',
  },
  'todo.node.copiedPath': { 'zh-CN': '已复制任务名称', en: 'Task name copied', ja: 'タスク名をコピーしました' },
  'todo.node.dropInside': { 'zh-CN': '成为子任务', en: 'Make subtask', ja: 'サブタスクにする' },
  'todo.node.checkClosedTip': {
    'zh-CN': '{status}，先恢复再勾选',
    en: '{status} — restore before checking',
    ja: '{status}のため、復元してから完了にしてください',
  },
  'todo.node.markUndone': { 'zh-CN': '标记为未完成', en: 'Mark as incomplete', ja: '未完了に戻す' },
  'todo.node.markDone': { 'zh-CN': '标记为完成', en: 'Mark as done', ja: '完了にする' },
  'todo.node.dblClickRename': { 'zh-CN': '双击可改名', en: 'Double-click to rename', ja: 'ダブルクリックで名称変更' },
  'todo.node.dueTip': { 'zh-CN': '截止 {due}', en: 'Due {due}', ja: '期限 {due}' },
  'todo.node.addSubTip': {
    'zh-CN': '添加子任务（鼠标悬停此任务时按回车也可）',
    en: 'Add subtask (or press Enter while hovering)',
    ja: 'サブタスクを追加（ホバー中にEnterでも可）',
  },
  'todo.node.focusingPillTip': {
    'zh-CN': '进行中 · {state} · 点击暂停',
    en: 'Focusing · {state} · Click to pause',
    ja: '集中中 · {state} · クリックで一時停止',
  },
  'todo.node.focusExpired': { 'zh-CN': '计划时间已到', en: "Planned time's up", ja: '予定時間終了' },
  'todo.node.focusExpiredShort': { 'zh-CN': '已到点', en: "Time's up", ja: '時間終了' },
  'todo.node.startFocusTip': {
    'zh-CN': '开始计时：进入「进行中」，按到截止的剩余时间倒计时',
    en: 'Start focus timer: counts down to due date or default span',
    ja: 'タイマー開始：期限までの残り時間で集中カウントダウンを開始',
  },
  'todo.node.start': { 'zh-CN': '开始', en: 'Start', ja: '開始' },
  'todo.node.collapseDetails': { 'zh-CN': '收起详情', en: 'Collapse details', ja: '詳細を折りたたむ' },
  'todo.node.expandDetails': {
    'zh-CN': '展开详情：备注 / 子任务 / 截止 / 优先级',
    en: 'Expand details: notes / subtasks / due / priority',
    ja: '詳細を展開：メモ / サブタスク / 期限 / 優先度',
  },
  'todo.node.details': { 'zh-CN': '详情', en: 'Details', ja: '詳細' },
  'todo.node.setPriorityTip': {
    'zh-CN': '设为{label} · {hint}',
    en: 'Set {label} · {hint}',
    ja: '{label}に設定 · {hint}',
  },
  'todo.node.subCount': { 'zh-CN': '{count} 子项', en: '{count} sub', ja: '子 {count}件' },
  'todo.node.elapsedTip': {
    'zh-CN': '创建于 {created}，历经 {elapsed}',
    en: 'Created {created} · Elapsed {elapsed}',
    ja: '作成 {created} · 経過 {elapsed}',
  },
  'todo.node.elapsedFullTip': {
    'zh-CN': '创建于 {created}，{until} {elapsed}',
    en: 'Created {created} · {until} {elapsed}',
    ja: '作成 {created} · {until} {elapsed}',
  },
  'todo.node.untilEnd': { 'zh-CN': '至此', en: 'Duration', ja: '終了まで' },
  'todo.node.untilNow': { 'zh-CN': '至今', en: 'Elapsed', ja: '現在まで' },
  'todo.node.elapsedShort': { 'zh-CN': '历经 {val}', en: 'Age {val}', ja: '経過 {val}' },
  'todo.node.focusTip': {
    'zh-CN': '累计专注 {focus}（含当前进行中会话）',
    en: 'Total focus {focus} (including active session)',
    ja: '累計集中 {focus}（進行中セッション含む）',
  },
  'todo.node.focusShort': { 'zh-CN': '专注 {val}', en: 'Focus {val}', ja: '集中 {val}' },
  'todo.node.filterByTag': { 'zh-CN': '按标签筛选 #{tag}', en: 'Filter by #{tag}', ja: 'タグ #{tag} で絞り込み' },
  'todo.node.closedAtTip': { 'zh-CN': '{status}于 {time}', en: '{status} {time}', ja: '{time} に{status}' },
  'todo.node.dueEditTip': {
    'zh-CN': '截止 {due} · 点击修改',
    en: 'Due {due} · Click to edit',
    ja: '期限 {due} · クリックして変更',
  },
  'todo.node.dueSetTip': { 'zh-CN': '点击设置截止时间', en: 'Click to set due date', ja: 'クリックして期限を設定' },
  'todo.node.setDue': { 'zh-CN': '设截止', en: 'Due date', ja: '期限設定' },
  'todo.node.doneAt': { 'zh-CN': '完成于 {time}', en: 'Done {time}', ja: '{time} 完了' },
  'todo.node.duePresetTip': {
    'zh-CN': '截止到{label} 23:59',
    en: 'Due {label} at 23:59',
    ja: '{label} 23:59 期限',
  },
  'todo.node.pickDate': { 'zh-CN': '选择日期', en: 'Pick date', ja: '日付を選択' },
  'todo.node.pickDateCurrentTip': {
    'zh-CN': '当前截止 {due} · 点开日历改选',
    en: 'Currently due {due} · Open calendar to change',
    ja: '現在の期限 {due} · カレンダーで変更',
  },
  'todo.node.pickDateTip': {
    'zh-CN': '点开日历挑具体某天',
    en: 'Open calendar to pick a specific date',
    ja: 'カレンダーから日付を選択',
  },
  'todo.node.clearDue': { 'zh-CN': '没有日期', en: 'No date', ja: '期限なし' },
  'todo.node.clearDueTip': { 'zh-CN': '清除截止日期', en: 'Clear due date', ja: '期限をクリア' },
  'todo.node.noDueTip': { 'zh-CN': '当前没有截止日期', en: 'No due date set', ja: '現在期限は未設定です' },
  'todo.node.prevMonth': { 'zh-CN': '上个月', en: 'Previous month', ja: '前月' },
  'todo.node.nextMonth': { 'zh-CN': '下个月', en: 'Next month', ja: '翌月' },
  'todo.node.subPlaceholder': {
    'zh-CN': '子任务标题，回车添加',
    en: 'Subtask title, press Enter to add',
    ja: 'サブタスク名（Enterで追加）',
  },
  'todo.node.notePlaceholder': {
    'zh-CN': '写点备注…（最多 32K 字）',
    en: 'Add notes… (up to 32K chars)',
    ja: 'メモを入力…（最大32K文字）',
  },
  'todo.node.noteCount': {
    'zh-CN': '{count} / {max} 字',
    en: '{count} / {max} chars',
    ja: '{count} / {max} 文字',
  },
  'todo.node.noteOverLimit': { 'zh-CN': ' · 已超限', en: ' · Over limit', ja: ' · 上限超過' },
  'todo.node.editNote': { 'zh-CN': '编辑备注', en: 'Edit note', ja: 'メモを編集' },
  'todo.node.addNote': { 'zh-CN': '添加备注', en: 'Add note', ja: 'メモを追加' },
  'todo.node.freezeTip': {
    'zh-CN': '冻结（挂起封存，不计入完成度，可恢复）',
    en: 'Freeze (archive on hold, excluded from completion rate, restorable)',
    ja: '凍結（一時保留アーカイブ・完了率対象外・復元可能）',
  },
  'todo.node.dropTip': {
    'zh-CN': '放弃（中途不做了，不计入完成度，可恢复）',
    en: 'Abandon (archive as dropped, excluded from completion rate, restorable)',
    ja: '中止（途中で中止しアーカイブ・完了率対象外・復元可能）',
  },
  'todo.node.restoreTip': {
    'zh-CN': '恢复为待办（同状态的子任务一并恢复）',
    en: 'Restore to active (matching subtasks also restored)',
    ja: '未完了に戻す（同じ状態のサブタスクも復元）',
  },
  'todo.node.deleteTip': {
    'zh-CN': '删除任务及其子任务',
    en: 'Delete task and subtasks',
    ja: 'タスクとサブタスクを削除',
  },
  'todo.node.doneSubHideTip': {
    'zh-CN': '收起已完成子任务',
    en: 'Collapse completed subtasks',
    ja: '完了済みサブタスクを折りたたむ',
  },
  'todo.node.doneSubShowTip': {
    'zh-CN': '展开查看已完成子任务，点勾选可恢复为待办',
    en: 'Expand completed subtasks; uncheck to restore',
    ja: '完了済みサブタスクを展開（チェック解除で未完了に戻す）',
  },
  'todo.node.doneSubTitle': { 'zh-CN': '已完成子任务', en: 'Completed subtasks', ja: '完了済みサブタスク' },

  'todo.weekShort.sun': { 'zh-CN': '日', en: 'Su', ja: '日' },
  'todo.weekShort.mon': { 'zh-CN': '一', en: 'Mo', ja: '月' },
  'todo.weekShort.tue': { 'zh-CN': '二', en: 'Tu', ja: '火' },
  'todo.weekShort.wed': { 'zh-CN': '三', en: 'We', ja: '水' },
  'todo.weekShort.thu': { 'zh-CN': '四', en: 'Th', ja: '木' },
  'todo.weekShort.fri': { 'zh-CN': '五', en: 'Fr', ja: '金' },
  'todo.weekShort.sat': { 'zh-CN': '六', en: 'Sa', ja: '土' },

  // ---------------------------------------------------------------------------
  // 任务主视图（TodoView）
  // ---------------------------------------------------------------------------
  'todo.view.title': { 'zh-CN': '任务', en: 'Tasks', ja: 'タスク' },
  'todo.view.subtitle': {
    'zh-CN': '自然语言录入 · 悬停任务回车加子任务 · 悬停空白处回车聚焦录入',
    en: 'Natural input · Enter on hovered task adds subtask · Enter elsewhere focuses input',
    ja: '自然入力 · タスク上でEnterで子追加 · 空白でEnterで入力フォーカス',
  },
  'todo.view.switchAria': { 'zh-CN': '任务视图', en: 'Task view mode', ja: 'タスク表示切替' },
  'todo.view.list': { 'zh-CN': '列表', en: 'List', ja: 'リスト' },
  'todo.view.listTip': {
    'zh-CN': '列表视图：分区 / 排序 / 标签 / 树形任务',
    en: 'List view: buckets, sorting, tags, and task tree',
    ja: 'リスト表示：区分・並び替え・タグ・ツリー構造',
  },
  'todo.view.board': { 'zh-CN': '看板', en: 'Board', ja: 'ボード' },
  'todo.view.boardTip': {
    'zh-CN': '看板视图：按优先级分列，拖动卡片切换档位',
    en: 'Board view: columns by priority, drag cards to reprioritize',
    ja: 'ボード表示：優先度別の列表示・ドラッグで優先度変更',
  },
  'todo.stat.unfinished': { 'zh-CN': '未完成', en: 'Pending', ja: '未完了' },
  'todo.stat.today': { 'zh-CN': '今日', en: 'Today', ja: '今日' },
  'todo.stat.running': { 'zh-CN': '进行中', en: 'Focusing', ja: '集中中' },
  'todo.stat.done': { 'zh-CN': '已完成', en: 'Done', ja: '完了' },

  'todo.bucket.all': { 'zh-CN': '全部', en: 'All', ja: 'すべて' },
  'todo.bucket.today': { 'zh-CN': '今天', en: 'Today', ja: '今日' },
  'todo.bucket.soon': { 'zh-CN': '即将', en: 'Upcoming', ja: '近日' },
  'todo.bucket.overdue': { 'zh-CN': '逾期', en: 'Overdue', ja: '期限超過' },
  'todo.bucket.none': { 'zh-CN': '无日期', en: 'No Date', ja: '期限なし' },

  'todo.sort.title': { 'zh-CN': '排序方式', en: 'Sort order', ja: '並び替え' },
  'todo.sort.manual': { 'zh-CN': '手动排序', en: 'Manual', ja: '手動' },
  'todo.sort.due': { 'zh-CN': '按截止', en: 'By Due Date', ja: '期限順' },
  'todo.sort.created': { 'zh-CN': '按创建', en: 'By Created', ja: '作成順' },
  'todo.sort.name': { 'zh-CN': '按标题', en: 'By Title', ja: 'タイトル順' },

  'todo.reminder.prefix': { 'zh-CN': '待办提醒 ·', en: 'Reminder ·', ja: 'リマインダー ·' },
  'todo.reminder.overdue': { 'zh-CN': '已逾期', en: 'Overdue', ja: '期限超過' },
  'todo.reminder.dueSoon': { 'zh-CN': '即将到期', en: 'Due soon', ja: 'まもなく期限' },
  'todo.reminder.toast': { 'zh-CN': '{state}：{title}', en: '{state}: {title}', ja: '{state}：{title}' },

  'todo.board.toolbarHint': {
    'zh-CN': '按优先级分列 · 拖动卡片切换档位 · 列头「+」快速新增',
    en: 'Grouped by priority · Drag cards across columns · Click "+" to quick-add',
    ja: '優先度別表示 · カードをドラッグで変更 · 列の「+」でクイック追加',
  },
  'todo.board.hideDone': { 'zh-CN': '隐藏已完成', en: 'Hide Done', ja: '完了を隠す' },
  'todo.board.showDone': { 'zh-CN': '显示已完成', en: 'Show Done', ja: '完了を表示' },
  'todo.board.addToColTip': {
    'zh-CN': '添加{label}任务：预填优先级并聚焦录入条',
    en: 'Add {label} priority task: prefill priority and focus composer',
    ja: '{label}優先度のタスクを追加：優先度をセットして入力欄へフォーカス',
  },
  'todo.board.colEmpty': {
    'zh-CN': '这一优先级还没有任务',
    en: 'No tasks at this priority yet',
    ja: 'この優先度のタスクはありません',
  },

  'todo.search.placeholder': { 'zh-CN': '搜索标题 / 备注', en: 'Search title / note', ja: 'タイトル・メモを検索' },
  'todo.tags.label': { 'zh-CN': '标签', en: 'Tags', ja: 'タグ' },
  'todo.tags.clear': { 'zh-CN': '清除筛选', en: 'Clear filter', ja: '絞り込み解除' },

  'todo.empty.title': { 'zh-CN': '还没有任务', en: 'No tasks yet', ja: 'タスクはまだありません' },
  'todo.empty.guide': {
    'zh-CN': '在上方输入「明天下午3点交周报 #工作 !重要」，回车即可添加',
    en: 'Type something like "Submit report 15:00 #work !!!" above and press Enter',
    ja: '上の入力欄に「明日15:00 週報提出 #仕事 !!!」と入力し、Enterで追加できます',
  },
  'todo.empty.bucket': {
    'zh-CN': '这个分区没有待办',
    en: 'No tasks in this bucket',
    ja: 'この区分に未完了タスクはありません',
  },
  'todo.empty.onlyClosed': {
    'zh-CN': '没有在办任务，已冻结 / 已放弃 / 已失败的分组在下方',
    en: 'No active tasks. Frozen / Abandoned / Failed sections are below.',
    ja: '進行中のタスクはありません。凍結・中止・失敗のセクションは下部にあります。',
  },
  'todo.empty.filtered': {
    'zh-CN': '当前筛选下没有待办',
    en: 'No tasks match current filter',
    ja: '現在の条件に一致するタスクはありません',
  },

  'todo.section.done': { 'zh-CN': '已完成', en: 'Completed', ja: '完了済み' },
  'todo.section.doneTip': {
    'zh-CN': '仅列出已完成的根任务，子任务随父任务折叠',
    en: 'Completed root tasks only; subtasks stay collapsed under parents',
    ja: '完了済みの親タスクのみ表示（サブタスクは親に格納）',
  },
  'todo.section.frozen': { 'zh-CN': '已冻结', en: 'Frozen', ja: '凍結' },
  'todo.section.frozenTip': {
    'zh-CN': '挂起封存的任务，不计入完成度，可随时恢复',
    en: 'Archived on hold, excluded from completion rate, restorable anytime',
    ja: '保留アーカイブ済みのタスク（完了率対象外・いつでも復元可能）',
  },
  'todo.section.dropped': { 'zh-CN': '已放弃', en: 'Abandoned', ja: '中止' },
  'todo.section.droppedTip': {
    'zh-CN': '中途不做了的任务，不计入完成度，可随时恢复',
    en: 'Archived as abandoned, excluded from completion rate, restorable anytime',
    ja: '途中で中止したアーカイブ済みタスク（完了率対象外・いつでも復元可能）',
  },
  'todo.section.failed': { 'zh-CN': '已失败', en: 'Failed', ja: '失敗' },
  'todo.section.failedTip': {
    'zh-CN': '计时到点仍未完成、被判定失败的任务，不计入完成度，可随时恢复',
    en: 'Tasks marked failed after timer expiry, excluded from completion rate, restorable anytime',
    ja: '時間切れで未完了となり失敗と判定されたタスク（完了率対象外・復元可能）',
  },

  // ---------------------------------------------------------------------------
  // 时间分层 & 三区空间布局（左侧导航栏 / 近期主区 / 右侧沉淀区）
  // ---------------------------------------------------------------------------
  'todo.age.all': { 'zh-CN': '全部时段', en: 'All Ages', ja: '全期間' },
  'todo.age.recent': { 'zh-CN': '最近 3 天', en: 'Last 3 Days', ja: '直近 3 日' },
  'todo.age.recentRange': { 'zh-CN': '3 天内', en: '< 3d', ja: '3日以内' },
  'todo.age.recentHint': {
    'zh-CN': '近期活跃与正在专注的任务',
    en: 'Fresh and actively focusing tasks',
    ja: '直近アクティブ・集中中のタスク',
  },
  'todo.age.d3': { 'zh-CN': '3 天前', en: '3+ Days Ago', ja: '3日前〜' },
  'todo.age.d3Range': { 'zh-CN': '3–7 天', en: '3–7d', ja: '3〜7日' },
  'todo.age.d3Hint': {
    'zh-CN': '本周内未推进，适合尽快排期',
    en: 'Untouched for 3–7 days — schedule soon',
    ja: '3〜7日間未更新・早めに予定調整',
  },
  'todo.age.d7': { 'zh-CN': '7 天前', en: '7+ Days Ago', ja: '7日前〜' },
  'todo.age.d7Range': { 'zh-CN': '7–30 天', en: '7–30d', ja: '7〜30日' },
  'todo.age.d7Hint': {
    'zh-CN': '搁置超过一周，建议复盘或设截止',
    en: 'Idle over a week — review or set a due date',
    ja: '1週間以上滞留・見直しまたは期限設定を推奨',
  },
  'todo.age.m1': { 'zh-CN': '1 个月前', en: '1+ Month Ago', ja: '1か月前〜' },
  'todo.age.m1Range': { 'zh-CN': '30 天以上', en: '30d+', ja: '30日以上' },
  'todo.age.m1Hint': {
    'zh-CN': '长期未动，可点击复盘、冻结封存或放弃',
    en: 'Dormant 30d+ — review, freeze, or abandon',
    ja: '30日以上未更新・見直し、凍結または中止を検討',
  },
  'todo.age.idleDays': {
    'zh-CN': '{days} 天未动',
    en: 'Idle {days}d',
    ja: '{days}日未更新',
  },
  'todo.age.overdueBadge': {
    'zh-CN': '{count} 逾期',
    en: '{count} overdue',
    ja: '{count} 期限超過',
  },
  'todo.age.freezeTierBtn': {
    'zh-CN': '一键冻结',
    en: 'Freeze All',
    ja: '一括凍結',
  },
  'todo.age.freezeTierTip': {
    'zh-CN': '将该层久置任务批量冻结封存，不计入完成度且可随时恢复',
    en: 'Freeze all dormant tasks in this tier (excluded from completion rate, restorable anytime)',
    ja: 'この層の滞留タスクをまとめて凍結（完了率対象外・いつでも復元可能）',
  },
  'todo.age.freezeTierTitle': {
    'zh-CN': '批量冻结久置任务',
    en: 'Freeze Dormant Tasks',
    ja: '滞留タスクを一括凍結',
  },
  'todo.age.freezeTierConfirm': {
    'zh-CN': '确定将「1 个月前」的 {count} 项任务批量冻结封存吗？不计入完成度，随时可在左侧「已冻结」中恢复。',
    en: 'Freeze all {count} task(s) idle for over a month? They are excluded from completion rate and can be restored from "Frozen" anytime.',
    ja: '1か月以上未更新の {count} 件をまとめて凍結しますか？完了率には含まれず、左欄の「凍結」からいつでも復元できます。',
  },
  'todo.age.freezeTierDone': {
    'zh-CN': '已冻结 {count} 项久置任务，可在左侧「已冻结」随时恢复',
    en: 'Froze {count} dormant task(s) — restorable anytime from Frozen',
    ja: '{count} 件の滞留タスクを凍結しました（「凍結」から復元可能）',
  },

  'todo.rail.schedule': { 'zh-CN': '排期视图', en: 'Schedule', ja: 'スケジュール' },
  'todo.rail.horizon': { 'zh-CN': '时间分层', en: 'Time Layers', ja: '時間階層' },
  'todo.rail.archive': { 'zh-CN': '归档与历史', en: 'Archive', ja: 'アーカイブ' },
  'todo.rail.collapse': { 'zh-CN': '收起筛选侧栏', en: 'Collapse filter rail', ja: 'フィルター欄を閉じる' },
  'todo.rail.expand': { 'zh-CN': '展开筛选侧栏', en: 'Expand filter rail', ja: 'フィルター欄を開く' },
  'todo.rail.freshnessBarTip': {
    'zh-CN': '待办新鲜度分布：近 3 天 {recent} · 3–7 天 {d3} · 7–30 天 {d7} · 1 个月前 {m1}',
    en: 'Freshness mix: <3d {recent} · 3–7d {d3} · 7–30d {d7} · 30d+ {m1}',
    ja: '滞留鮮度：直近3日 {recent} · 3–7日 {d3} · 7–30日 {d7} · 30日+ {m1}',
  },

  'todo.workspace.activeStageTitle': { 'zh-CN': '近期活跃', en: 'Active Focus', ja: '直近フォーカス' },
  'todo.workspace.dormantShelfTitle': { 'zh-CN': '久置沉淀', en: 'Aging Backlog', ja: '滞留タスク' },
  'todo.workspace.dormantShelfSub': {
    'zh-CN': '超过 3 天未动 · 按时间分层收纳',
    en: 'Idle 3d+ · organized by age',
    ja: '3日以上未更新 · 経過日数別に整理',
  },
  'todo.workspace.recentEmptyTitle': {
    'zh-CN': '近 3 天暂无待办',
    en: 'No tasks from the last 3 days',
    ja: '直近3日のタスクはありません',
  },
  'todo.workspace.recentEmptyWithDormant': {
    'zh-CN': '右侧沉淀区还有 {count} 项较早任务，点「开始」可立即唤回推进',
    en: '{count} older task(s) wait in the Aging Backlog on the right — click Start to pull one back',
    ja: '右側の滞留欄に {count} 件の過去タスクがあります。「開始」ですぐ進行中にできます',
  },
  'todo.workspace.dormantEmpty': {
    'zh-CN': '所有待办都在近 3 天内活跃，暂无积压',
    en: 'All active tasks are fresh within 3 days',
    ja: 'すべてのタスクが直近3日以内でフレッシュです',
  },
  'todo.workspace.expandAll': { 'zh-CN': '全部展开', en: 'Expand all', ja: 'すべて展開' },
  'todo.workspace.collapseAll': { 'zh-CN': '全部收起', en: 'Collapse all', ja: 'すべて折畳' },
  'todo.workspace.stratifyOn': { 'zh-CN': '时间分层', en: 'Time Layers', ja: '時間階層' },
  'todo.workspace.stratifyTip': {
    'zh-CN': '按活跃时间分层显示（最近 3 天 / 3 天前 / 7 天前 / 1 个月前）；关闭则平铺',
    en: 'Group tasks by idle age (3d / 7d / 30d+); turn off for flat list',
    ja: '経過日数別に階層表示（3日 / 7日 / 1か月+）。オフでフラット一覧',
  },
  'todo.workspace.layoutSplit': { 'zh-CN': '左右分栏', en: 'Split View', ja: '左右分割' },
  'todo.workspace.layoutStack': { 'zh-CN': '单栏分层', en: 'Stacked', ja: '1列階層' },
  'todo.workspace.layoutToggleTip': {
    'zh-CN': '宽屏下切换「左右分栏（近期 | 沉淀）」或「单栏垂直分层」',
    en: 'Switch between wide Split View (Active | Aging) and Stacked layers',
    ja: 'ワイド画面で「左右分割（直近｜滞留）」と「1列階層」を切替',
  },
  'todo.workspace.backToActive': { 'zh-CN': '返回待办', en: 'Back to Active', ja: '未完了へ戻る' },
  'todo.workspace.clearFilters': { 'zh-CN': '重置筛选', en: 'Reset filters', ja: '絞り込み解除' },
  'todo.workspace.archiveEmpty': {
    'zh-CN': '当前条件下没有「{label}」记录',
    en: 'No "{label}" tasks match the current filter',
    ja: '現在の条件に一致する「{label}」タスクはありません',
  },
  'todo.workspace.flatListTitle': { 'zh-CN': '全部待办（平铺）', en: 'All Active (Flat)', ja: '未完了タスク（一覧）' },
  'todo.workspace.singleTierHint': {
    'zh-CN': '正聚焦该时段 · 点右侧可恢复全部时段',
    en: 'Focused on this tier · click reset to view all horizons',
    ja: 'この期間に絞り込み中 · リセットで全期間表示へ',
  },

  'todo.footer.board': {
    'zh-CN': '拖动卡片到其它列即可改优先级 · 点卡片「详情」展开备注 / 子任务',
    en: 'Drag cards between columns to change priority · Click "Details" to expand notes & subtasks',
    ja: '別列へドラッグで優先度変更 · 「詳細」からメモやサブタスクを展開',
  },
  'todo.footer.listDraggable': {
    'zh-CN': '拖动到目标的上 / 中 / 下三段：插到前面 / 成为子任务 / 插到后面',
    en: 'Drop on top / middle / bottom of a task to insert before, nest as subtask, or insert after',
    ja: 'タスクの上・中・下へドロップ：前に挿入 / サブタスク化 / 後に挿入',
  },
  'todo.footer.listLocked': {
    'zh-CN': '切到「手动排序」并清空搜索与标签筛选后可拖拽',
    en: 'Switch to "Manual" sort and clear search/tag filters to drag-reorder',
    ja: '「手動」並び替えにし、検索とタグ絞り込みを解除するとドラッグできます',
  },
  'todo.footer.counts': {
    'zh-CN': '{roots} 根 · {total} 项',
    en: '{roots} root · {total} total',
    ja: '親 {roots} · 計 {total}件',
  },

  'todo.confirm.deleteTitle': { 'zh-CN': '删除任务', en: 'Delete Task', ja: 'タスクを削除' },
  'todo.confirm.deleteMsg': {
    'zh-CN': '确定删除该任务及其全部子任务吗？此操作不可撤销。',
    en: 'Delete this task and all its subtasks? This cannot be undone.',
    ja: 'このタスクとすべてのサブタスクを削除しますか？この操作は取り消せません。',
  },
  'todo.toast.focusStarted': {
    'zh-CN': '已开始计时 · 计划 {span}，到点会提醒你是否完成',
    en: 'Focus started · Planned {span}. You will be prompted when time is up.',
    ja: '集中タイマー開始 · 予定 {span}。終了時に完了確認が表示されます。',
  },
  'todo.toast.noSelfNest': {
    'zh-CN': '不能把任务拖进它自己的子任务里',
    en: 'Cannot drag a task into its own subtask',
    ja: 'タスクを自身のサブタスク内に移動することはできません',
  },
  'todo.err.add': { 'zh-CN': '新增失败', en: 'Failed to add task', ja: 'タスクの追加に失敗しました' },
  'todo.err.addSub': { 'zh-CN': '新增子任务失败', en: 'Failed to add subtask', ja: 'サブタスクの追加に失敗しました' },
  'todo.err.action': { 'zh-CN': '操作失败', en: 'Action failed', ja: '操作に失敗しました' },
  'todo.err.status': { 'zh-CN': '状态变更失败', en: 'Failed to update status', ja: 'ステータスの変更に失敗しました' },
  'todo.err.restore': { 'zh-CN': '恢复失败', en: 'Failed to restore task', ja: '復元に失敗しました' },
  'todo.err.delete': { 'zh-CN': '删除失败', en: 'Failed to delete task', ja: '削除に失敗しました' },
  'todo.err.note': { 'zh-CN': '保存备注失败', en: 'Failed to save note', ja: 'メモの保存に失敗しました' },
  'todo.err.rename': { 'zh-CN': '重命名失败', en: 'Failed to rename task', ja: '名前の変更に失敗しました' },
  'todo.err.due': { 'zh-CN': '设置截止日期失败', en: 'Failed to set due date', ja: '期限の設定に失敗しました' },
  'todo.err.priority': { 'zh-CN': '调整优先级失败', en: 'Failed to change priority', ja: '優先度の変更に失敗しました' },
  'todo.err.startFocus': { 'zh-CN': '开始计时失败', en: 'Failed to start focus timer', ja: 'タイマー開始に失敗しました' },
  'todo.err.stopFocus': { 'zh-CN': '暂停计时失败', en: 'Failed to pause focus timer', ja: 'タイマー一時停止に失敗しました' },
  'todo.err.search': { 'zh-CN': '搜索失败', en: 'Search failed', ja: '検索に失敗しました' },
  'todo.err.reorder': { 'zh-CN': '调整顺序失败', en: 'Failed to reorder tasks', ja: '並び替えに失敗しました' },

  // ---------------------------------------------------------------------------
  // 独立打卡（CheckinView）
  // ---------------------------------------------------------------------------
  'checkin.title': { 'zh-CN': '打卡', en: 'Check-in', ja: 'チェックイン' },
  'checkin.subtitle': {
    'zh-CN': '独立习惯打卡 · 每日固定 {stone} 灵石 + {cultivation} 修为，达成阶段另有发放',
    en: 'Independent habit check-ins · Fixed +{stone} Spirit Stones +{cultivation} Cultivation daily, plus milestone credits',
    ja: '独立した習慣チェックイン · 毎日固定 {stone} 霊石 + {cultivation} 修為、段階達成で追加付与',
  },
  'checkin.showArchived': { 'zh-CN': '显示已归档', en: 'Show Archived', ja: 'アーカイブ済みを表示' },
  'checkin.composer.title': { 'zh-CN': '新增打卡目标', en: 'New Check-in Goal', ja: '新しい習慣目標' },
  'checkin.composer.placeholder': {
    'zh-CN': '打卡名称，例如：每天读书 30 分钟',
    en: 'Goal title, e.g. Read 30 min every day',
    ja: '習慣目標名（例：毎日30分読書する）',
  },
  'checkin.composer.durationTitle': { 'zh-CN': '时限', en: 'Duration', ja: '目標期間' },
  'checkin.composer.d3': { 'zh-CN': '3 天', en: '3 days', ja: '3日間' },
  'checkin.composer.d7': { 'zh-CN': '7 天', en: '7 days', ja: '7日間' },
  'checkin.composer.d30': { 'zh-CN': '1 个月', en: '1 month', ja: '1か月' },
  'checkin.composer.custom': { 'zh-CN': '自定义', en: 'Custom', ja: 'カスタム' },
  'checkin.composer.customTitle': {
    'zh-CN': '自定义天数（1–3650）',
    en: 'Custom days (1–3650)',
    ja: 'カスタム日数（1〜3650）',
  },
  'checkin.empty.title': { 'zh-CN': '还没有打卡目标', en: 'No check-in goals yet', ja: '習慣目標はまだありません' },
  'checkin.empty.guide': {
    'zh-CN': '在上面输入名称并选好时限，回车即可创建',
    en: 'Enter a title and choose a duration above, then press Enter',
    ja: '上に目標名を入力して期間を選び、Enterで作成できます',
  },

  'checkin.status.archived': { 'zh-CN': '已归档', en: 'Archived', ja: 'アーカイブ済み' },
  'checkin.status.expired': { 'zh-CN': '已到期', en: 'Ended', ja: '期間終了' },
  'checkin.status.doneToday': { 'zh-CN': '今日已打卡', en: 'Checked Today', ja: '本日完了' },
  'checkin.status.active': { 'zh-CN': '进行中', en: 'Active', ja: '進行中' },

  'checkin.stage.streak3': { 'zh-CN': '连续 3 天', en: '3d streak', ja: '3日連続' },
  'checkin.stage.milestone': { 'zh-CN': '连续 7 天 / 半程', en: '7d / Halfway', ja: '7日連続 / 中間' },
  'checkin.stage.completion': { 'zh-CN': '完成', en: 'Complete', ja: '完了' },
  'checkin.stageItem': {
    'zh-CN': '{label} +{stone}/{cultivation}',
    en: '{label} +{stone}/{cultivation}',
    ja: '{label} +{stone}/{cultivation}',
  },

  'checkin.card.totalDays': { 'zh-CN': '共 {days} 天', en: '{days} days', ja: '全{days}日' },
  'checkin.card.renewed': { 'zh-CN': '· 已续期 {count} 次', en: '· Renewed {count}×', ja: '· 更新{count}回' },
  'checkin.card.remainingPrefix': { 'zh-CN': '剩余', en: 'Left', ja: '残り' },
  'checkin.card.remainingUnit': { 'zh-CN': '天', en: 'd', ja: '日' },
  'checkin.card.dayIndex': { 'zh-CN': '· 第 {day} 天', en: '· Day {day}', ja: '· {day}日目' },
  'checkin.card.streakPrefix': { 'zh-CN': '连续', en: 'Streak', ja: '連続' },
  'checkin.card.bestStreak': { 'zh-CN': '· 最长 {best}', en: '· Best {best}', ja: '· 最長 {best}' },
  'checkin.card.baseCredit': {
    'zh-CN': '基础 +{stone} 灵石 + {cultivation} 修为',
    en: 'Base +{stone} Stones + {cultivation} Cult.',
    ja: '基本 +{stone} 霊石 + {cultivation} 修為',
  },
  'checkin.card.stages': { 'zh-CN': '阶段：{summary}', en: 'Milestones: {summary}', ja: '段階：{summary}' },
  'checkin.card.checkinToday': { 'zh-CN': '今日打卡', en: 'Check In', ja: '今日チェックイン' },
  'checkin.card.doneTodayHint': {
    'zh-CN': '今天已完成，明天继续',
    en: 'Done for today — see you tomorrow',
    ja: '本日は完了しました。明日も続けましょう',
  },
  'checkin.card.unavailableHint': {
    'zh-CN': '暂不可打卡',
    en: 'Check-in unavailable',
    ja: 'チェックイン不可',
  },
  'checkin.card.backfill': { 'zh-CN': '补签', en: 'Backfill', ja: '補完' },
  'checkin.card.renew': { 'zh-CN': '续期', en: 'Renew', ja: '期間更新' },
  'checkin.card.confirmBackfill': { 'zh-CN': '确认补签', en: 'Confirm Backfill', ja: '補完を確定' },
  'checkin.todayShort': { 'zh-CN': '今', en: 'Today', ja: '今' },
  'checkin.day.checkedTip': {
    'zh-CN': '{day} 已打卡，点击撤销',
    en: '{day} checked in — click to undo',
    ja: '{day} チェックイン済み（クリックで取消）',
  },
  'checkin.day.uncheckedTip': {
    'zh-CN': '{day} 未打卡，点击补签',
    en: '{day} missed — click to backfill',
    ja: '{day} 未記録（クリックで補完）',
  },

  'checkin.heat.title': { 'zh-CN': '打卡贡献热力图', en: 'Check-in Heatmap', ja: 'チェックイン年間ヒートマップ' },
  'checkin.heat.subtitle': {
    'zh-CN': '近一年 · 共 {total} 次打卡 · 每个格子表示当天所有打卡目标的次数',
    en: 'Past year · {total} check-ins total · Each cell shows total check-ins across all goals',
    ja: '過去1年 · 計 {total} 回のチェックイン · 各マスはその日の全目標合計回数',
  },
  'checkin.heat.tooltip': {
    'zh-CN': '{date}：打卡 {count} 次',
    en: '{date}: {count} check-in(s)',
    ja: '{date}：{count} 回チェックイン',
  },
  'checkin.heat.less': { 'zh-CN': '少', en: 'Less', ja: '少' },
  'checkin.heat.more': { 'zh-CN': '多', en: 'More', ja: '多' },
  'checkin.heat.empty': { 'zh-CN': '暂无打卡记录', en: 'No check-in records yet', ja: 'チェックイン記録がありません' },

  'checkin.toast.nameRequired': { 'zh-CN': '请输入打卡名称', en: 'Please enter a goal title', ja: '習慣目標名を入力してください' },
  'checkin.toast.created': { 'zh-CN': '已创建「{name}」打卡', en: 'Created check-in goal "{name}"', ja: '習慣目標「{name}」を作成しました' },
  'checkin.toast.backfillOk': {
    'zh-CN': '补签成功 · +{stone} 灵石 +{cultivation} 修为',
    en: 'Backfill recorded · +{stone} Spirit Stones +{cultivation} Cultivation',
    ja: '補完しました · +{stone} 霊石 +{cultivation} 修為',
  },
  'checkin.toast.checkinOk': {
    'zh-CN': '打卡成功 · +{stone} 灵石 +{cultivation} 修为',
    en: 'Checked in · +{stone} Spirit Stones +{cultivation} Cultivation',
    ja: 'チェックイン完了 · +{stone} 霊石 +{cultivation} 修為',
  },
  'checkin.confirm.undoTitle': { 'zh-CN': '撤销打卡', en: 'Undo Check-in', ja: 'チェックインを取り消す' },
  'checkin.confirm.undoMsg': {
    'zh-CN': '撤销 {day} 的打卡将冲回 {stone} 灵石与 {cultivation} 修为，确定继续？',
    en: 'Undoing check-in on {day} will reverse {stone} Spirit Stones and {cultivation} Cultivation. Continue?',
    ja: '{day} のチェックインを取り消すと {stone} 霊石と {cultivation} 修為が取消仕訳されます。続行しますか？',
  },
  'checkin.confirm.undoBtn': { 'zh-CN': '撤销', en: 'Undo', ja: '取り消す' },
  'checkin.toast.undone': {
    'zh-CN': '已撤销打卡并冲正奖励',
    en: 'Check-in undone and credits reversed',
    ja: 'チェックインを取り消し、付与分を取消仕訳しました',
  },
  'checkin.toast.renewed': { 'zh-CN': '已续期 {days} 天', en: 'Renewed for {days} days', ja: '{days}日間更新しました' },
  'checkin.toast.restored': { 'zh-CN': '打卡已恢复', en: 'Check-in goal restored', ja: '習慣目標を復元しました' },
  'checkin.toast.archived': { 'zh-CN': '打卡已归档', en: 'Check-in goal archived', ja: '習慣目標をアーカイブしました' },

  // ---------------------------------------------------------------------------
  // 日历概览（TodoCalendarView）
  // ---------------------------------------------------------------------------
  'todoCal.title': { 'zh-CN': '日历概览', en: 'Calendar Overview', ja: 'カレンダー概要' },
  'todoCal.subtitle': {
    'zh-CN': '按截止日期铺到月历上 · 没有设置日期的任务不在此显示 · 点任务块即标记完成',
    en: 'Tasks arranged by due date · Undated tasks are hidden · Click a task chip to toggle completion',
    ja: '期限付きタスクを月間カレンダーに配置 · 期限なしタスクは非表示 · クリックで完了切替',
  },
  'todoCal.summary.month': { 'zh-CN': '本月', en: 'Month', ja: '今月' },
  'todoCal.summary.today': { 'zh-CN': '今天', en: 'Today', ja: '今日' },
  'todoCal.summary.overdue': { 'zh-CN': '逾期', en: 'Overdue', ja: '期限超過' },
  'todoCal.prevMonthTip': { 'zh-CN': '上个月（←）', en: 'Previous month (←)', ja: '前月（←）' },
  'todoCal.nextMonthTip': { 'zh-CN': '下个月（→）', en: 'Next month (→)', ja: '翌月（→）' },
  'todoCal.todayBtn': { 'zh-CN': '今天', en: 'Today', ja: '今日' },
  'todoCal.todayTip': { 'zh-CN': '回到本月（t）', en: 'Jump to current month (t)', ja: '今月へ戻る（t）' },
  'todoCal.hideDoneTip': { 'zh-CN': '隐藏已完成的任务', en: 'Hide completed tasks', ja: '完了済みタスクを非表示' },
  'todoCal.showDoneTip': { 'zh-CN': '显示已完成的任务', en: 'Show completed tasks', ja: '完了済みタスクを表示' },
  'todoCal.includingDone': { 'zh-CN': '已含完成', en: 'Including Done', ja: '完了を含む' },
  'todoCal.pendingOnly': { 'zh-CN': '只看未完成', en: 'Pending Only', ja: '未完了のみ' },
  'todoCal.undatedHidden': {
    'zh-CN': '{count} 项无日期未在此页显示',
    en: '{count} undated task(s) hidden',
    ja: '期限なし {count}件は非表示',
  },
  'todoCal.week.mon': { 'zh-CN': '周一', en: 'Mon', ja: '月' },
  'todoCal.week.tue': { 'zh-CN': '周二', en: 'Tue', ja: '火' },
  'todoCal.week.wed': { 'zh-CN': '周三', en: 'Wed', ja: '水' },
  'todoCal.week.thu': { 'zh-CN': '周四', en: 'Thu', ja: '木' },
  'todoCal.week.fri': { 'zh-CN': '周五', en: 'Fri', ja: '金' },
  'todoCal.week.sat': { 'zh-CN': '周六', en: 'Sat', ja: '土' },
  'todoCal.week.sun': { 'zh-CN': '周日', en: 'Sun', ja: '日' },
  'todoCal.pendingCountTip': { 'zh-CN': '{count} 项未完成', en: '{count} pending', ja: '未完了 {count}件' },
  'todoCal.itemTipDone': {
    'zh-CN': '{priority} · 截止 {due} · 已完成',
    en: '{priority} · Due {due} · Completed',
    ja: '{priority} · 期限 {due} · 完了済み',
  },
  'todoCal.itemTipTodo': {
    'zh-CN': '{priority} · 截止 {due} · 点击标记完成',
    en: '{priority} · Due {due} · Click to complete',
    ja: '{priority} · 期限 {due} · クリックで完了',
  },
  'todoCal.footerGuide': {
    'zh-CN': '周一起始 · ←/→ 翻月 · t 回到今天 · 点任务块切换完成',
    en: 'Starts Monday · ←/→ switch months · t for today · Click task to toggle',
    ja: '月曜始まり · ←/→ 月移動 · t 今日へ戻る · タスクをクリックで完了切替',
  },
  'todoCal.datedCount': { 'zh-CN': '{count} 项有日期', en: '{count} dated', ja: '期限付き {count}件' },

  // ---------------------------------------------------------------------------
  // 统计页（TodoStatsView）
  // ---------------------------------------------------------------------------
  'todoStats.title': { 'zh-CN': '统计', en: 'Analytics', ja: '統計' },
  'todoStats.subtitle': {
    'zh-CN': '结构 · 节奏 · 健康度：完成率、守约率、积压新鲜度、新建与完成对比、优先级与截止分布、近一年完成热力。',
    en: 'Structure · Pace · Health: completion rate, on-time rate, backlog freshness, created vs done, priority & due distribution, annual heatmap.',
    ja: '構成・ペース・健全性：完了率、期限遵守率、滞留鮮度、作成vs完了推移、優先度・期限分布、年間完了ヒートマップ。',
  },
  'todoStats.unit.min': { 'zh-CN': '{v} 分', en: '{v} min', ja: '{v}分' },
  'todoStats.unit.hour': { 'zh-CN': '{v} 小时', en: '{v} hr', ja: '{v}時間' },
  'todoStats.unit.day': { 'zh-CN': '{v} 天', en: '{v} d', ja: '{v}日' },

  'todoStats.kpi.total': { 'zh-CN': '总任务', en: 'Total Tasks', ja: '総タスク' },
  'todoStats.kpi.totalHint': {
    'zh-CN': '已完成 {done} · 完成率 {rate}%',
    en: '{done} done · {rate}% rate',
    ja: '完了 {done} · 完了率 {rate}%',
  },
  'todoStats.kpi.unfinished': { 'zh-CN': '未完成', en: 'Pending', ja: '未完了' },
  'todoStats.kpi.unfinishedHint': {
    'zh-CN': '进行中 {running} · 已逾期 {overdue}',
    en: '{running} focusing · {overdue} overdue',
    ja: '集中中 {running} · 期限超過 {overdue}',
  },
  'todoStats.kpi.archived': { 'zh-CN': '封存', en: 'Archived', ja: 'アーカイブ' },
  'todoStats.kpi.archivedHint': {
    'zh-CN': '放弃 {dropped} · 冻结 {frozen}',
    en: 'Abandoned {dropped} · Frozen {frozen}',
    ja: '中止 {dropped} · 凍結 {frozen}',
  },
  'todoStats.kpi.week': { 'zh-CN': '近 7 天完成', en: 'Done (7d)', ja: '直近7日完了' },
  'todoStats.kpi.weekNoCreated': {
    'zh-CN': '新建 0 · 全在还历史账',
    en: '0 created · clearing backlog',
    ja: '新規 0 · 滞留タスクを消化中',
  },
  'todoStats.kpi.weekTakeRate': {
    'zh-CN': '新建 {created} · 承接 {rate}%',
    en: '{created} created · {rate}% throughput',
    ja: '新規 {created} · 消化率 {rate}%',
  },
  'todoStats.kpi.streak': { 'zh-CN': '连续完成', en: 'Completion Streak', ja: '連続達成' },
  'todoStats.kpi.streakHint': {
    'zh-CN': '最长 {best} 天 · 近 30 天活跃 {active} 天',
    en: 'Best {best}d · Active {active}d / 30d',
    ja: '最長 {best}日 · 直近30日稼働 {active}日',
  },
  'todoStats.kpi.yesterday': { 'zh-CN': '昨日完成', en: 'Done Yesterday', ja: '昨日の完了' },
  'todoStats.kpi.yesterdayHint': {
    'zh-CN': '新建 {created} · 14 天峰值 {peak}',
    en: '{created} created · 14d peak {peak}',
    ja: '新規 {created} · 14日最高 {peak}',
  },

  'todoStats.gauge.completion': { 'zh-CN': '完成率', en: 'Completion Rate', ja: '完了率' },
  'todoStats.gauge.completionHint': {
    'zh-CN': '已完成 ÷ 在办任务（不含放弃/冻结/失败）',
    en: 'Done ÷ Active scope (excludes Abandoned/Frozen/Failed)',
    ja: '完了 ÷ 対象タスク（中止・凍結・失敗を除く）',
  },
  'todoStats.gauge.onTime': { 'zh-CN': '守约率', en: 'On-Time Rate', ja: '期限遵守率' },
  'todoStats.gauge.onTimeHint': {
    'zh-CN': '设了截止日期的已完成任务中，按时完成的比例',
    en: 'Share of dated completed tasks finished before deadline',
    ja: '期限付き完了タスクのうち、期限内に完了した割合',
  },
  'todoStats.gauge.freshTitle': { 'zh-CN': '积压新鲜度', en: 'Backlog Freshness', ja: '滞留鮮度' },
  'todoStats.gauge.freshLabel': { 'zh-CN': '新鲜度', en: 'Freshness', ja: '鮮度' },
  'todoStats.gauge.freshHint': {
    'zh-CN': '未完成里挂起不超过 30 天的占比，越低说明陈账越多',
    en: 'Share of pending tasks younger than 30 days (lower = older backlog)',
    ja: '未完了のうち作成から30日以内の割合（低いほど長期滞留が多い）',
  },

  'todoStats.trend.title': { 'zh-CN': '近 14 天 · 新建 vs 完成', en: 'Last 14 Days · Created vs Done', ja: '直近14日 · 作成 vs 完了' },
  'todoStats.trend.done': { 'zh-CN': '完成', en: 'Done', ja: '完了' },
  'todoStats.trend.created': { 'zh-CN': '新建', en: 'Created', ja: '作成' },
  'todoStats.trend.cycleHint': {
    'zh-CN': '平均周转 {avg} · 中位 {median} · 单日峰值 {peak}{peakAt}',
    en: 'Avg cycle {avg} · Median {median} · Daily peak {peak}{peakAt}',
    ja: '平均所要 {avg} · 中央値 {median} · 1日最高 {peak}{peakAt}',
  },
  'todoStats.trend.peakAt': { 'zh-CN': '（{date}）', en: ' ({date})', ja: '（{date}）' },

  'todoStats.backlog.title': { 'zh-CN': '近 14 天 · 累计积压', en: 'Last 14 Days · Net Backlog', ja: '直近14日 · 累積滞留' },
  'todoStats.backlog.hint': {
    'zh-CN': '以 14 天前为 0 累加「新建 − 完成」，向上代表积压在变多',
    en: 'Cumulative (Created − Done) starting from 0 fourteen days ago; upward means growing backlog',
    ja: '14日前を0とした「作成 − 完了」の累積。上向きは滞留増加を示します',
  },
  'todoStats.backlog.tooltip': {
    'zh-CN': '{date}<br/>当日净增 {net}<br/>累计 {acc}',
    en: '{date}<br/>Daily net {net}<br/>Cumulative {acc}',
    ja: '{date}<br/>当日純増 {net}<br/>累積 {acc}',
  },

  'todoStats.status.title': { 'zh-CN': '任务状态构成', en: 'Task Status Breakdown', ja: 'タスク状態の内訳' },
  'todoStats.status.hint': {
    'zh-CN': '全部任务按状态拆分，进行中是未完成里已开表的部分',
    en: 'All tasks grouped by status; Focusing is the timed subset of Pending',
    ja: '全タスクの状態別内訳（集中中は未完了のうちタイマー稼働分）',
  },
  'todoStats.status.allTasks': { 'zh-CN': '全部任务', en: 'All Tasks', ja: '全タスク' },
  'todoStats.status.done': { 'zh-CN': '已完成', en: 'Done', ja: '完了' },
  'todoStats.status.running': { 'zh-CN': '进行中', en: 'Focusing', ja: '集中中' },
  'todoStats.status.todo': { 'zh-CN': '待办', en: 'Pending', ja: '未完了' },
  'todoStats.status.dropped': { 'zh-CN': '已放弃', en: 'Abandoned', ja: '中止' },
  'todoStats.status.frozen': { 'zh-CN': '已冻结', en: 'Frozen', ja: '凍結' },
  'todoStats.status.failed': { 'zh-CN': '已失败', en: 'Failed', ja: '失敗' },
  'todoStats.pieTooltip': { 'zh-CN': '{b}：{c} 个（{d}%）', en: '{b}: {c} ({d}%)', ja: '{b}：{c}件（{d}%）' },

  'todoStats.priority.title': { 'zh-CN': '优先级分布 · 完成进度', en: 'Priority Breakdown · Progress', ja: '優先度別分布・進捗' },
  'todoStats.priority.hint': {
    'zh-CN': '每档里已完成与待办的比例，看哪一档在堆积',
    en: 'Completed vs pending per priority level to spot bottlenecks',
    ja: '優先度ごとの完了と未完了の比率を確認',
  },

  'todoStats.due.title': {
    'zh-CN': '截止健康度 · 逾期 {count} 个',
    en: 'Due Health · {count} Overdue',
    ja: '期限健全性 · 超過 {count}件',
  },
  'todoStats.due.hint': {
    'zh-CN': '未完成任务的截止距离，逾期越多说明计划在失真',
    en: 'Time remaining to deadline for pending tasks',
    ja: '未完了タスクの期限までの余裕分布',
  },
  'todoStats.due.tooltip': {
    'zh-CN': '{label}：{count} 个（{pct}% 的未完成）',
    en: '{label}: {count} ({pct}% of pending)',
    ja: '{label}：{count}件（未完了の {pct}%）',
  },
  'todoStats.dueKey.overdue': { 'zh-CN': '已逾期', en: 'Overdue', ja: '期限超過' },
  'todoStats.dueKey.today': { 'zh-CN': '今天', en: 'Today', ja: '今日' },
  'todoStats.dueKey.d3': { 'zh-CN': '3 天内', en: '≤3d', ja: '3日以内' },
  'todoStats.dueKey.d7': { 'zh-CN': '7 天内', en: '≤7d', ja: '7日以内' },
  'todoStats.dueKey.later': { 'zh-CN': '更远', en: 'Later', ja: 'それ以降' },
  'todoStats.dueKey.none': { 'zh-CN': '无日期', en: 'No Date', ja: '期限なし' },

  'todoStats.age.title': {
    'zh-CN': '挂起时长 · 平均 {days} 天',
    en: 'Pending Age · Avg {days}d',
    ja: '滞留期間 · 平均 {days}日',
  },
  'todoStats.age.hint': {
    'zh-CN': '未完成任务按挂起天数分布，越靠外圈说明拖得越久',
    en: 'Pending tasks by age; outer slices represent older tasks',
    ja: '未完了タスクの滞留日数分布（外側ほど長期滞留）',
  },
  'todoStats.age.d3': { 'zh-CN': '3天内', en: '≤3d', ja: '3日以内' },
  'todoStats.age.d4_7': { 'zh-CN': '4–7天', en: '4–7d', ja: '4〜7日' },
  'todoStats.age.d8_30': { 'zh-CN': '8–30天', en: '8–30d', ja: '8〜30日' },
  'todoStats.age.gt30': { 'zh-CN': '30天以上', en: '>30d', ja: '30日超' },

  'todoStats.heat.title': { 'zh-CN': '近一年 · 完成热力', en: 'Past Year · Completion Heatmap', ja: '過去1年 · 完了ヒートマップ' },
  'todoStats.heat.hint': {
    'zh-CN': '每格一天，越亮当天完成越多；深色空格代表那天没有完成任何任务',
    en: 'One cell per day; brighter means more completions, empty means none',
    ja: '1マス1日。明るいほど完了数が多く、暗いマスは完了なし',
  },
  'todoStats.heat.tooltip': {
    'zh-CN': '{date}：完成 {count} 个',
    en: '{date}: {count} completed',
    ja: '{date}：{count}件完了',
  },

  // ---------------------------------------------------------------------------
  // 修行页（TodoGameView）
  // ---------------------------------------------------------------------------
  'game.title': { 'zh-CN': '修行', en: 'Cultivation', ja: '修行' },
  'game.subtitle': {
    'zh-CN': '完成任务积累灵石与修为，境界随修为提升；灵石可兑换奖励，兑现后落一笔流水。',
    en: 'Earn Spirit Stones and Cultivation by completing tasks, advance Realms, and redeem rewards with full ledger tracking.',
    ja: 'タスク達成で霊石と修為を貯めて境界を上げ、霊石でご褒美を交換して帳簿で記録します。',
  },
  'game.resetBtn': { 'zh-CN': '重置进度', en: 'Reset Progress', ja: '進捗をリセット' },
  'game.listSep': { 'zh-CN': '、', en: ', ', ja: '、' },

  // 境界（按 realmIndex 0..4）
  'game.realm.0': { 'zh-CN': '练气', en: 'Qi Refining', ja: '練気' },
  'game.realm.1': { 'zh-CN': '筑基', en: 'Foundation', ja: '築基' },
  'game.realm.2': { 'zh-CN': '结丹', en: 'Core Formation', ja: '結丹' },
  'game.realm.3': { 'zh-CN': '元婴', en: 'Nascent Soul', ja: '元嬰' },
  'game.realm.4': { 'zh-CN': '化神', en: 'Spirit Severing', ja: '化神' },

  'game.hero.realm': { 'zh-CN': '当前境界', en: 'Current Realm', ja: '現在の境界' },
  'game.hero.maxRealm': {
    'zh-CN': '已登顶，修为只进不退',
    en: 'Peak Realm reached — Cultivation never decreases',
    ja: '最高境界に到達・修為は減少せず蓄積します',
  },
  'game.hero.nextRealm': {
    'zh-CN': '距下一境界还需 {need} 修为',
    en: '{need} Cultivation to next Realm',
    ja: '次の境界まで残り {need} 修為',
  },
  'game.hero.stone': { 'zh-CN': '灵石余额', en: 'Spirit Stones', ja: '霊石残高' },
  'game.hero.stoneDesc': { 'zh-CN': '可消费，用于兑换奖励', en: 'Spendable on rewards', ja: 'ご褒美の交換に使用可能' },
  'game.hero.cultivation': { 'zh-CN': '修为', en: 'Cultivation', ja: '修為' },
  'game.hero.cultivationDesc': {
    'zh-CN': '只增不减，决定境界',
    en: 'Lifetime growth, determines Realm',
    ja: '累積成長値・境界を決定',
  },
  'game.hero.streak': { 'zh-CN': '连续完成', en: 'Completion Streak', ja: '連続達成' },
  'game.hero.streakUnit': { 'zh-CN': '天', en: 'd', ja: '日' },
  'game.hero.streakDesc': {
    'zh-CN': '最佳 {best} 天 · 放弃/冻结/失败会中断',
    en: 'Best {best}d · Broken by Abandon/Freeze/Fail',
    ja: '最長 {best}日 · 中止/凍結/失敗でリセット',
  },

  // 徽章墙
  'game.badges.title': { 'zh-CN': '徽章墙', en: 'Badge Wall', ja: 'バッジウォール' },
  'game.badges.hint': {
    'zh-CN': '已获得 {earned} / {total} · 任务与打卡成就，获得后不回收',
    en: 'Earned {earned} / {total} · Task & check-in honors, permanently kept',
    ja: '獲得済み {earned} / {total} · タスクとチェックインの実績（永久保持）',
  },
  'game.badges.viewAria': { 'zh-CN': '徽章视图', en: 'Badge view mode', ja: 'バッジ表示切替' },
  'game.badges.listTip': {
    'zh-CN': '列表视图：紧凑排列，一屏看全',
    en: 'List view: compact overview',
    ja: 'リスト表示：コンパクトに一覧表示',
  },
  'game.badges.cardTip': {
    'zh-CN': '卡片视图：一枚徽章一张卡，展示达成进度',
    en: 'Card view: individual cards with progress bars',
    ja: 'カード表示：各バッジの達成進捗を大きく表示',
  },
  'game.badges.earned': { 'zh-CN': '已获得', en: 'Earned', ja: '獲得済み' },
  'game.badges.earnedOn': { 'zh-CN': '达成于 {day}', en: 'Earned {day}', ja: '{day} 達成' },
  'game.badges.progress': {
    'zh-CN': '{progress} / {target} {unit}',
    en: '{progress} / {target} {unit}',
    ja: '{progress} / {target} {unit}',
  },
  'game.badgeGroup.todo': { 'zh-CN': '任务', en: 'Tasks', ja: 'タスク' },
  'game.badgeGroup.checkin': { 'zh-CN': '打卡', en: 'Check-in', ja: 'チェックイン' },
  'game.toast.newBadges': {
    'zh-CN': '获得新徽章：{names}',
    en: 'New badge earned: {names}',
    ja: '新しいバッジを獲得：{names}',
  },

  // 16 枚徽章（与 badge-rules.js / Go catalog ID 一一对应）
  'game.badge.todo-first-done.name': { 'zh-CN': '初露锋芒', en: 'First Spark', ja: '初陣の輝き' },
  'game.badge.todo-first-done.desc': { 'zh-CN': '完成第一个任务', en: 'Complete your first task', ja: '最初のタスクを完了する' },
  'game.badge.todo-first-done.unit': { 'zh-CN': '个任务', en: 'task', ja: '件' },
  'game.badge.todo-first-done.icon': { 'zh-CN': '一', en: '1st', ja: '一' },

  'game.badge.todo-fifty-done.name': { 'zh-CN': '百战之姿', en: 'Seasoned Finisher', ja: '百戦錬磨' },
  'game.badge.todo-fifty-done.desc': { 'zh-CN': '累计完成 50 个任务', en: 'Complete 50 tasks in total', ja: '累計50件のタスクを完了する' },
  'game.badge.todo-fifty-done.unit': { 'zh-CN': '个任务', en: 'tasks', ja: '件' },
  'game.badge.todo-fifty-done.icon': { 'zh-CN': '百', en: '50', ja: '百' },

  'game.badge.todo-important-ten.name': { 'zh-CN': '迎难而上', en: 'Heavy Lifter', ja: '難関突破' },
  'game.badge.todo-important-ten.desc': { 'zh-CN': '完成 10 个重要任务', en: 'Complete 10 High-priority tasks', ja: '重要タスクを10件完了する' },
  'game.badge.todo-important-ten.unit': { 'zh-CN': '个任务', en: 'tasks', ja: '件' },
  'game.badge.todo-important-ten.icon': { 'zh-CN': '艰', en: 'H10', ja: '難' },

  'game.badge.todo-on-time-ten.name': { 'zh-CN': '惜时如金', en: 'Right on Cue', ja: '時間厳守' },
  'game.badge.todo-on-time-ten.desc': { 'zh-CN': '准时完成 10 个任务', en: 'Complete 10 tasks on time', ja: '期限内にタスクを10件完了する' },
  'game.badge.todo-on-time-ten.unit': { 'zh-CN': '个任务', en: 'tasks', ja: '件' },
  'game.badge.todo-on-time-ten.icon': { 'zh-CN': '时', en: 'OT', ja: '時' },

  'game.badge.todo-focus-day.name': { 'zh-CN': '聚沙成塔', en: 'Deep Focus Day', ja: '塵積成山' },
  'game.badge.todo-focus-day.desc': { 'zh-CN': '累计专注 24 小时', en: 'Accumulate 24 hours of focus', ja: '累計24時間集中する' },
  'game.badge.todo-focus-day.unit': { 'zh-CN': '小时', en: 'hrs', ja: '時間' },
  'game.badge.todo-focus-day.icon': { 'zh-CN': '专', en: '24h', ja: '専' },

  'game.badge.todo-streak-seven.name': { 'zh-CN': '连战连捷', en: 'Seven-Day Surge', ja: '破竹の勢い' },
  'game.badge.todo-streak-seven.desc': { 'zh-CN': '连续完成 7 天', en: 'Maintain a 7-day completion streak', ja: '7日連続でタスクを完了する' },
  'game.badge.todo-streak-seven.unit': { 'zh-CN': '天', en: 'days', ja: '日' },
  'game.badge.todo-streak-seven.icon': { 'zh-CN': '连', en: '7d', ja: '連' },

  'game.badge.checkin-first.name': { 'zh-CN': '迈出第一步', en: 'First Step', ja: '最初の一歩' },
  'game.badge.checkin-first.desc': { 'zh-CN': '完成首次打卡', en: 'Log your first check-in', ja: '初めてのチェックインを完了する' },
  'game.badge.checkin-first.unit': { 'zh-CN': '次打卡', en: 'check-in', ja: '回' },
  'game.badge.checkin-first.icon': { 'zh-CN': '始', en: 'S1', ja: '始' },

  'game.badge.checkin-streak-seven.name': { 'zh-CN': '七日不辍', en: 'Week Unbroken', ja: '七日継続' },
  'game.badge.checkin-streak-seven.desc': { 'zh-CN': '单个目标连续打卡 7 天', en: '7-day check-in streak on one goal', ja: '1つの習慣目標で7日連続チェックイン' },
  'game.badge.checkin-streak-seven.unit': { 'zh-CN': '天', en: 'days', ja: '日' },
  'game.badge.checkin-streak-seven.icon': { 'zh-CN': '七', en: '7d', ja: '七' },

  'game.badge.checkin-streak-thirty.name': { 'zh-CN': '月度坚守', en: 'Thirty-Day Steadfast', ja: '一か月継続' },
  'game.badge.checkin-streak-thirty.desc': { 'zh-CN': '单个目标连续打卡 30 天', en: '30-day check-in streak on one goal', ja: '1つの習慣目標で30日連続チェックイン' },
  'game.badge.checkin-streak-thirty.unit': { 'zh-CN': '天', en: 'days', ja: '日' },
  'game.badge.checkin-streak-thirty.icon': { 'zh-CN': '月', en: '30d', ja: '月' },

  'game.badge.checkin-backfill-ten.name': { 'zh-CN': '拾遗补缺', en: 'Gap Mender', ja: '拾遺補欠' },
  'game.badge.checkin-backfill-ten.desc': { 'zh-CN': '累计补签 10 次', en: 'Record 10 check-in backfills', ja: '累計10回チェックインを補完する' },
  'game.badge.checkin-backfill-ten.unit': { 'zh-CN': '次', en: 'times', ja: '回' },
  'game.badge.checkin-backfill-ten.icon': { 'zh-CN': '补', en: 'BF', ja: '補' },

  'game.badge.checkin-three-goals.name': { 'zh-CN': '三线并进', en: 'Triple Track', ja: '三線並行' },
  'game.badge.checkin-three-goals.desc': { 'zh-CN': '同一天为 3 个目标打卡', en: 'Check in on 3 goals in one day', ja: '同じ日に3つの習慣目標をチェックイン' },
  'game.badge.checkin-three-goals.unit': { 'zh-CN': '个目标', en: 'goals', ja: '目標' },
  'game.badge.checkin-three-goals.icon': { 'zh-CN': '三', en: '3×', ja: '三' },

  'game.badge.checkin-goal-complete.name': { 'zh-CN': '圆满收官', en: 'Full Circle', ja: '完全達成' },
  'game.badge.checkin-goal-complete.desc': { 'zh-CN': '某个目标在时限内打满天数', en: 'Complete every day of a check-in goal', ja: '目標期間内の全日程をチェックイン達成' },
  'game.badge.checkin-goal-complete.unit': { 'zh-CN': '个目标', en: 'goal', ja: '目標' },
  'game.badge.checkin-goal-complete.icon': { 'zh-CN': '圆', en: 'OK', ja: '満' },

  'game.badge.checkin-renew-one.name': { 'zh-CN': '再启新程', en: 'New Chapter', ja: '再出発' },
  'game.badge.checkin-renew-one.desc': { 'zh-CN': '累计续期打卡目标 1 次', en: 'Renew a check-in goal 1 time', ja: '習慣目標を累計1回更新する' },
  'game.badge.checkin-renew-one.unit': { 'zh-CN': '次续期', en: 'renewal', ja: '回' },
  'game.badge.checkin-renew-one.icon': { 'zh-CN': '续', en: 'R1', ja: '続' },

  'game.badge.checkin-renew-three.name': { 'zh-CN': '三度扬帆', en: 'Third Voyage', ja: '三度の出航' },
  'game.badge.checkin-renew-three.desc': { 'zh-CN': '累计续期打卡目标 3 次', en: 'Renew check-in goals 3 times', ja: '習慣目標を累計3回更新する' },
  'game.badge.checkin-renew-three.unit': { 'zh-CN': '次续期', en: 'renewals', ja: '回' },
  'game.badge.checkin-renew-three.icon': { 'zh-CN': '帆', en: 'R3', ja: '帆' },

  'game.badge.checkin-renew-five.name': { 'zh-CN': '五轮不倦', en: 'Five Cycles Strong', ja: '五輪不倦' },
  'game.badge.checkin-renew-five.desc': { 'zh-CN': '累计续期打卡目标 5 次', en: 'Renew check-in goals 5 times', ja: '習慣目標を累計5回更新する' },
  'game.badge.checkin-renew-five.unit': { 'zh-CN': '次续期', en: 'renewals', ja: '回' },
  'game.badge.checkin-renew-five.icon': { 'zh-CN': '轮', en: 'R5', ja: '輪' },

  'game.badge.checkin-renew-ten.name': { 'zh-CN': '十期恒心', en: 'Tenfold Devotion', ja: '十期恒心' },
  'game.badge.checkin-renew-ten.desc': { 'zh-CN': '累计续期打卡目标 10 次', en: 'Renew check-in goals 10 times', ja: '習慣目標を累計10回更新する' },
  'game.badge.checkin-renew-ten.unit': { 'zh-CN': '次续期', en: 'renewals', ja: '回' },
  'game.badge.checkin-renew-ten.icon': { 'zh-CN': '恒', en: 'R10', ja: '恒' },

  // 规则卡
  'game.rules.title': { 'zh-CN': '奖励规则', en: 'Credit Rules', ja: '付与ルール' },
  'game.rules.hint': {
    'zh-CN': '一个任务发多少取决于优先级；灵石可花，修为只增',
    en: 'Task credits scale by priority; Spirit Stones are spendable, Cultivation only grows',
    ja: 'タスクの付与量は優先度で決まります。霊石は消費可能、修為は増加のみ',
  },
  'game.rules.tier': {
    'zh-CN': '优先级 {priority} · {label}',
    en: 'Priority {priority} · {label}',
    ja: '優先度 {priority} · {label}',
  },
  'game.rules.stoneUnit': { 'zh-CN': '灵石', en: 'Spirit Stones', ja: '霊石' },
  'game.rules.cultivationUnit': { 'zh-CN': '修为', en: 'Cultivation', ja: '修為' },
  'game.rules.bulletOnTime': {
    'zh-CN': '· 准时完成：灵石 ×1.2、修为不变；按勾选完成时刻与截止时间比较。',
    en: '· On-time bonus: Spirit Stones ×1.2, Cultivation unchanged; compared against due timestamp.',
    ja: '· 期限内完了：霊石 ×1.2、修為は不変（完了時刻と期限を比較）。',
  },
  'game.rules.bulletFocus': {
    'zh-CN': '· 专注：跨会话累计每满 24 小时 +1 灵石 +1 修为，按任务与开始时刻去重。',
    en: '· Focus: +1 Spirit Stone +1 Cultivation per cumulative 24h across sessions, deduplicated per session.',
    ja: '· 集中：セッション累計24時間ごとに +1 霊石 +1 修為（セッション単位で重複防止）。',
  },
  'game.rules.bulletStarter': {
    'zh-CN': '· 起步 {stone} 灵石 / 0 修为；同一任务同一自然日只发一次，撤销完成不回收。',
    en: '· Starter: {stone} Spirit Stones / 0 Cultivation; granted once per task per day, undoing does not claw back.',
    ja: '· 初期値 {stone} 霊石 / 0 修為。同一タスクは1日1回まで付与され、完了取消でも回収されません。',
  },
  'game.rules.bulletRealm': {
    'zh-CN': '· 境界：{ladder}（修为，门槛按 ×4 → ×8 → ×16 递增）。放弃/冻结/失败只中断连续完成，已得奖励不扣回。',
    en: '· Realms: {ladder} (Cultivation, thresholds scale ×4 → ×8 → ×16). Abandon/Freeze/Fail breaks streak only; credits are never clawed back.',
    ja: '· 境界：{ladder}（修為、必要量は ×4 → ×8 → ×16 で増加）。中止・凍結・失敗は連続記録のみ中断し、獲得分は没収されません。',
  },

  // 奖励商店与兑换记录
  'game.shop.title': { 'zh-CN': '奖励商店', en: 'Reward Shop', ja: 'ご褒美ショップ' },
  'game.shop.hint': {
    'zh-CN': '用灵石兑换想要的奖励；先待兑现，享受后标记兑现',
    en: 'Redeem rewards with Spirit Stones, then mark fulfilled once enjoyed',
    ja: '霊石でご褒美を交換し、楽しんだら履行済みにチェックします',
  },
  'game.shop.addBtn': { 'zh-CN': '新增奖励', en: 'Add Reward', ja: 'ご褒美を追加' },
  'game.shop.empty': {
    'zh-CN': '还没有奖励，先新增一个想兑换的吧',
    en: 'No rewards yet — add something you want to redeem',
    ja: 'ご褒美がまだありません。交換したいものを追加しましょう',
  },
  'game.shop.cost': { 'zh-CN': '{cost} 灵石', en: '{cost} Spirit Stones', ja: '{cost} 霊石' },
  'game.shop.preset': { 'zh-CN': ' · 预置', en: ' · Preset', ja: ' · プリセット' },
  'game.shop.redeem': { 'zh-CN': '兑换', en: 'Redeem', ja: '交換' },
  'game.shop.shortfall': { 'zh-CN': '还差 {n}', en: 'Need {n} more', ja: 'あと {n}' },

  'game.redemptions.title': { 'zh-CN': '兑换记录', en: 'Redemptions', ja: '交換履歴' },
  'game.redemptions.pendingHint': { 'zh-CN': '{count} 项待兑现', en: '{count} pending fulfillment', ja: '未履行 {count}件' },
  'game.redemptions.emptyHint': { 'zh-CN': '兑换后在这里标记兑现', en: 'Mark redeemed rewards as fulfilled here', ja: '交換後にここで履行済みにできます' },
  'game.redemptions.meta': {
    'zh-CN': '{cost} 灵石 · {day} {time} 兑换',
    en: '{cost} Spirit Stones · Redeemed {day} {time}',
    ja: '{cost} 霊石 · {day} {time} 交換',
  },
  'game.redemptions.fulfill': { 'zh-CN': '标记已兑现', en: 'Mark Fulfilled', ja: '履行済みにする' },
  'game.redemptions.fulfilled': { 'zh-CN': '已兑现', en: 'Fulfilled', ja: '履行済み' },

  // 流水账
  'game.ledger.title': { 'zh-CN': '灵石流水', en: 'Ledger', ja: '帳簿' },
  'game.ledger.hint': {
    'zh-CN': '灵石与修为的每一笔变动，按时间倒序；除主动重置外流水只增不改',
    en: 'Immutable chronological record of every Spirit Stone & Cultivation change (cleared only on Reset)',
    ja: '霊石と修為のすべての変動履歴（新しい順・リセット以外の変更不可）',
  },
  'game.reason.task_done': { 'zh-CN': '完成任务', en: 'Task Completed', ja: 'タスク完了' },
  'game.reason.task_done_reversal': { 'zh-CN': '重复奖励冲正', en: 'Duplicate Credit Reversal', ja: '重複付与の取消仕訳' },
  'game.reason.checkin': { 'zh-CN': '打卡发放', en: 'Check-in Credit', ja: 'チェックイン付与' },
  'game.reason.checkin_reversal': { 'zh-CN': '打卡撤销冲正', en: 'Check-in Reversal', ja: 'チェックイン取消仕訳' },
  'game.reason.focus': { 'zh-CN': '专注奖励', en: 'Focus Credit', ja: '集中付与' },
  'game.reason.starter': { 'zh-CN': '起步灵石', en: 'Starter Spirit Stones', ja: '初期霊石' },
  'game.reason.redeem': { 'zh-CN': '兑换奖励', en: 'Reward Redeemed', ja: 'ご褒美交換' },
  'game.ref.todo': { 'zh-CN': '任务 #{id}', en: 'Task #{id}', ja: 'タスク #{id}' },
  'game.ref.redemptionTitle': { 'zh-CN': '兑换「{title}」', en: 'Redemption "{title}"', ja: '交換「{title}」' },
  'game.ref.redemptionId': { 'zh-CN': '兑换 #{id}', en: 'Redemption #{id}', ja: '交換 #{id}' },
  'game.ref.reward': { 'zh-CN': '奖励 #{id}', en: 'Reward #{id}', ja: 'ご褒美 #{id}' },
  'game.ref.system': { 'zh-CN': '系统', en: 'System', ja: 'システム' },

  // 奖励表单与确认弹窗
  'game.icon.coffee': { 'zh-CN': '休息', en: 'Break', ja: '休憩' },
  'game.icon.video': { 'zh-CN': '影音', en: 'Media', ja: '動画・音楽' },
  'game.icon.food': { 'zh-CN': '美食', en: 'Food', ja: 'グルメ' },
  'game.icon.sunrise': { 'zh-CN': '自由时间', en: 'Free Time', ja: '自由時間' },
  'game.icon.gift': { 'zh-CN': '礼物', en: 'Gift', ja: 'ギフト' },
  'game.icon.star': { 'zh-CN': '特别奖励', en: 'Special', ja: '特別' },

  'game.dialog.createTitle': { 'zh-CN': '新增奖励', en: 'Add Reward', ja: 'ご褒美を追加' },
  'game.dialog.editTitle': { 'zh-CN': '编辑奖励', en: 'Edit Reward', ja: 'ご褒美を編集' },
  'game.dialog.name': { 'zh-CN': '名称', en: 'Name', ja: '名前' },
  'game.dialog.namePlaceholder': {
    'zh-CN': '例如：看一部电影',
    en: 'e.g. Watch a movie',
    ja: '例：映画を1本観る',
  },
  'game.dialog.cost': { 'zh-CN': '灵石', en: 'Spirit Stones', ja: '霊石' },
  'game.dialog.icon': { 'zh-CN': '图标', en: 'Icon', ja: 'アイコン' },

  'game.toast.redeemed': {
    'zh-CN': '已兑换「{title}」，享受后记得标记兑现',
    en: 'Redeemed "{title}". Remember to mark it fulfilled once enjoyed.',
    ja: '「{title}」を交換しました。楽しんだら履行済みにチェックしてください。',
  },
  'game.toast.fulfilled': { 'zh-CN': '已标记兑现', en: 'Marked as fulfilled', ja: '履行済みにしました' },
  'game.confirm.resetTitle': { 'zh-CN': '重置修行进度', en: 'Reset Cultivation Progress', ja: '修行進捗をリセット' },
  'game.confirm.resetMsg': {
    'zh-CN': '将清空灵石、修为、全部流水与兑换记录，并重新发放 {stone} 灵石；连续完成从今天重新计算。奖励商店与 TODO 任务不会删除，此操作不可撤销。',
    en: 'This clears Spirit Stones, Cultivation, all ledger entries, and redemptions, then grants {stone} starter Spirit Stones. Streaks restart today. Rewards and TODO tasks are preserved. This cannot be undone.',
    ja: '霊石・修為・全帳簿・交換履歴を消去し、初期霊石 {stone} を再付与します。連続記録は今日から再計算されます。ご褒美とTODOタスクは残ります。この操作は取り消せません。',
  },
  'game.confirm.resetBtn': { 'zh-CN': '确认重置', en: 'Confirm Reset', ja: 'リセット実行' },
  'game.toast.resetDone': { 'zh-CN': '修行进度已重置', en: 'Cultivation progress reset', ja: '修行進捗をリセットしました' },
  'game.toast.nameRequired': { 'zh-CN': '请填写奖励名称', en: 'Please enter a reward name', ja: 'ご褒美の名前を入力してください' },
  'game.toast.costPositive': {
    'zh-CN': '灵石代价必须大于 0',
    en: 'Spirit Stone cost must be greater than 0',
    ja: '霊石コストは1以上にしてください',
  },
  'game.toast.rewardAdded': { 'zh-CN': '奖励已添加', en: 'Reward added', ja: 'ご褒美を追加しました' },
  'game.toast.rewardUpdated': { 'zh-CN': '奖励已更新', en: 'Reward updated', ja: 'ご褒美を更新しました' },
  'game.confirm.archiveTitle': { 'zh-CN': '归档奖励', en: 'Archive Reward', ja: 'ご褒美をアーカイブ' },
  'game.confirm.archiveMsg': {
    'zh-CN': '归档后「{title}」不再出现在商店，历史兑换记录仍然保留。',
    en: '"{title}" will be hidden from the shop, while past redemption records remain intact.',
    ja: '「{title}」はショップに表示されなくなりますが、過去の交換履歴は保持されます。',
  },
  'game.toast.archived': { 'zh-CN': '已归档', en: 'Archived', ja: 'アーカイブしました' },

  // ---------------------------------------------------------------------------
  // TODO · 倒计时（CountdownView / CountdownEditorDialog / 日历叠加）
  // ---------------------------------------------------------------------------
  'countdown.title': { 'zh-CN': '倒计时', en: 'Countdowns', ja: 'カウントダウン' },
  'countdown.subtitle': {
    'zh-CN': '日程、纪念日、生日与倒数日 · 支持公历与农历、自定义重复、多档提醒及仪表盘临期上墙',
    en: 'Schedules, anniversaries, birthdays & countdowns · Solar/Lunar calendars, custom recurrence, multi-reminders & dashboard spotlight',
    ja: '予定・記念日・誕生日・カウントダウン · 新暦／旧暦・カスタム繰り返し・複数リマインダー・ダッシュボード表示',
  },
  'countdown.newBtn': { 'zh-CN': '新建倒计时', en: 'New Countdown', ja: '新規作成' },
  'countdown.summary.today': { 'zh-CN': '今天', en: 'Today', ja: '今日' },
  'countdown.summary.soon': { 'zh-CN': '7 天内', en: 'Within 7d', ja: '7日以内' },
  'countdown.summary.pinned': { 'zh-CN': '已置顶', en: 'Pinned', ja: '固定' },
  'countdown.summary.total': { 'zh-CN': '全部', en: 'Total', ja: '合計' },

  'countdown.category.all': { 'zh-CN': '全部', en: 'All', ja: 'すべて' },
  'countdown.category.schedule': { 'zh-CN': '日程', en: 'Schedule', ja: '予定' },
  'countdown.category.anniversary': { 'zh-CN': '纪念日', en: 'Anniversary', ja: '記念日' },
  'countdown.category.birthday': { 'zh-CN': '生日', en: 'Birthday', ja: '誕生日' },
  'countdown.category.countdown': { 'zh-CN': '倒数日', en: 'Countdown', ja: 'カウントダウン' },

  'countdown.calendar.solar': { 'zh-CN': '公历', en: 'Solar', ja: '新暦' },
  'countdown.calendar.lunar': { 'zh-CN': '农历', en: 'Lunar', ja: '旧暦' },

  'countdown.searchPlaceholder': {
    'zh-CN': '搜索标题或备注…',
    en: 'Search title or note…',
    ja: 'タイトル・メモを検索…',
  },
  'countdown.sort.nearest': { 'zh-CN': '最近优先', en: 'Nearest First', ja: '近い順' },
  'countdown.sort.created': { 'zh-CN': '最新创建', en: 'Newest First', ja: '作成日順' },
  'countdown.sort.category': { 'zh-CN': '按类别', en: 'By Category', ja: 'カテゴリ順' },
  'countdown.showArchived': { 'zh-CN': '显示已归档', en: 'Show Archived', ja: 'アーカイブ表示' },
  'countdown.empty': {
    'zh-CN': '暂无倒计时，点击右上角「新建倒计时」添加生日、纪念日或重要日程',
    en: 'No countdowns yet. Click "New Countdown" above to track birthdays, anniversaries, or key dates.',
    ja: 'カウントダウンはまだありません。右上の「新規作成」から誕生日や予定を登録できます。',
  },
  'countdown.emptyFiltered': {
    'zh-CN': '当前筛选条件下没有匹配的倒计时',
    en: 'No countdowns match the current filter.',
    ja: '現在の絞り込み条件に一致する項目はありません。',
  },

  'countdown.section.active': { 'zh-CN': '进行中与正数日', en: 'Active & Count-up', ja: '進行中・経過日数' },
  'countdown.section.closed': { 'zh-CN': '已结束与归档', en: 'Finished & Archived', ja: '終了・アーカイブ' },

  'countdown.daysLeft.today': { 'zh-CN': '今天', en: 'Today', ja: '今日' },
  'countdown.daysLeft.inDays': { 'zh-CN': '还有 {days} 天', en: 'In {days}d', ja: 'あと {days} 日' },
  'countdown.daysLeft.tomorrow': { 'zh-CN': '明天', en: 'Tomorrow', ja: '明日' },
  'countdown.daysLeft.unitDay': { 'zh-CN': '天', en: 'd', ja: '日' },
  'countdown.daysLeft.prefix': { 'zh-CN': '还有', en: 'In', ja: 'あと' },
  'countdown.countup.prefix': { 'zh-CN': '已过去', en: 'Since', ja: '経過' },
  'countdown.countup.days': { 'zh-CN': '已过去 {days} 天', en: '{days}d ago', ja: '{days}日経過' },
  'countdown.state.finished': { 'zh-CN': '已结束', en: 'Finished', ja: '終了' },
  'countdown.state.archived': { 'zh-CN': '已归档', en: 'Archived', ja: 'アーカイブ済' },
  'countdown.allDayBadge': { 'zh-CN': '全天', en: 'All day', ja: '終日' },
  'countdown.ageBadge': { 'zh-CN': '满 {n} 岁', en: 'Turns {n}', ja: '{n} 歳' },
  'countdown.anniversaryBadge': { 'zh-CN': '第 {n} 周年', en: 'Year {n}', ja: '{n} 周年' },
  'countdown.countProgress': { 'zh-CN': '第 {cur}/{total} 次', en: '#{cur}/{total}', ja: '{cur}/{total} 回目' },

  'countdown.action.pin': { 'zh-CN': '置顶到仪表盘', en: 'Pin to Dashboard', ja: 'ダッシュボードに固定' },
  'countdown.action.unpin': { 'zh-CN': '取消置顶', en: 'Unpin from Dashboard', ja: '固定を解除' },
  'countdown.action.deleteTitle': { 'zh-CN': '删除倒计时', en: 'Delete Countdown', ja: 'カウントダウンを削除' },
  'countdown.action.deleteConfirm': {
    'zh-CN': '确认删除「{title}」？此操作不可撤销。',
    en: 'Delete "{title}"? This action cannot be undone.',
    ja: '「{title}」を削除しますか？この操作は取り消せません。',
  },

  'countdown.repeat.none': { 'zh-CN': '不重复', en: 'No repeat', ja: '繰り返しなし' },
  'countdown.repeat.daily': { 'zh-CN': '每天', en: 'Daily', ja: '毎日' },
  'countdown.repeat.weekdays': { 'zh-CN': '周一至周五', en: 'Mon–Fri', ja: '平日（月〜金）' },
  'countdown.repeat.monthly': { 'zh-CN': '每月', en: 'Monthly', ja: '毎月' },
  'countdown.repeat.yearly': { 'zh-CN': '每年', en: 'Yearly', ja: '毎年' },
  'countdown.repeat.custom': { 'zh-CN': '自定义', en: 'Custom', ja: 'カスタム' },
  'countdown.repeat.everyNDay': { 'zh-CN': '每 {n} 天', en: 'Every {n}d', ja: '{n}日ごと' },
  'countdown.repeat.everyNWeek': { 'zh-CN': '每 {n} 周 · {days}', en: 'Every {n}w · {days}', ja: '{n}週ごと · {days}' },
  'countdown.repeat.everyNMonthDays': { 'zh-CN': '每 {n} 月 · {days}', en: 'Every {n}mo · {days}', ja: '{n}か月ごと · {days}' },
  'countdown.repeat.everyNMonthNth': { 'zh-CN': '每 {n} 月 · {nth}{wd}', en: 'Every {n}mo · {nth} {wd}', ja: '{n}か月ごと · {nth}{wd}' },
  'countdown.repeat.everyNYearMonths': { 'zh-CN': '每 {n} 年 · {months}', en: 'Every {n}yr · {months}', ja: '{n}年ごと · {months}' },
  'countdown.repeat.everyNYearNth': { 'zh-CN': '每 {n} 年 · {months} {nth}{wd}', en: 'Every {n}yr · {months} {nth} {wd}', ja: '{n}年ごと · {months} {nth}{wd}' },
  'countdown.repeat.endNever': { 'zh-CN': '永不结束', en: 'Never ends', ja: '終了なし' },
  'countdown.repeat.endUntil': { 'zh-CN': '至 {date}', en: 'Until {date}', ja: '{date} まで' },
  'countdown.repeat.endCount': { 'zh-CN': '共 {count} 次', en: '{count} times', ja: '計 {count} 回' },

  'countdown.freq.day': { 'zh-CN': '天', en: 'Day', ja: '日' },
  'countdown.freq.week': { 'zh-CN': '周', en: 'Week', ja: '週' },
  'countdown.freq.month': { 'zh-CN': '月', en: 'Month', ja: '月' },
  'countdown.freq.year': { 'zh-CN': '年', en: 'Year', ja: '年' },

  'countdown.nth.1': { 'zh-CN': '第 1 个', en: '1st', ja: '第1' },
  'countdown.nth.2': { 'zh-CN': '第 2 个', en: '2nd', ja: '第2' },
  'countdown.nth.3': { 'zh-CN': '第 3 个', en: '3rd', ja: '第3' },
  'countdown.nth.4': { 'zh-CN': '第 4 个', en: '4th', ja: '第4' },
  'countdown.nth.-1': { 'zh-CN': '最后一个', en: 'Last', ja: '最終' },

  'countdown.wd.1': { 'zh-CN': '周一', en: 'Mon', ja: '月' },
  'countdown.wd.2': { 'zh-CN': '周二', en: 'Tue', ja: '火' },
  'countdown.wd.3': { 'zh-CN': '周三', en: 'Wed', ja: '水' },
  'countdown.wd.4': { 'zh-CN': '周四', en: 'Thu', ja: '木' },
  'countdown.wd.5': { 'zh-CN': '周五', en: 'Fri', ja: '金' },
  'countdown.wd.6': { 'zh-CN': '周六', en: 'Sat', ja: '土' },
  'countdown.wd.7': { 'zh-CN': '周日', en: 'Sun', ja: '日' },

  'countdown.rem.none': { 'zh-CN': '无提醒', en: 'No reminders', ja: '通知なし' },
  'countdown.rem.at_start': { 'zh-CN': '开始时', en: 'At start', ja: '開始時' },
  'countdown.rem.5m': { 'zh-CN': '提前 5 分钟', en: '5 min before', ja: '5分前' },
  'countdown.rem.10m': { 'zh-CN': '提前 10 分钟', en: '10 min before', ja: '10分前' },
  'countdown.rem.15m': { 'zh-CN': '提前 15 分钟', en: '15 min before', ja: '15分前' },
  'countdown.rem.30m': { 'zh-CN': '提前 30 分钟', en: '30 min before', ja: '30分前' },
  'countdown.rem.1h': { 'zh-CN': '提前 1 小时', en: '1 hour before', ja: '1時間前' },
  'countdown.rem.1d': { 'zh-CN': '提前 1 天', en: '1 day before', ja: '1日前' },
  'countdown.rem.2d': { 'zh-CN': '提前 2 天', en: '2 days before', ja: '2日前' },
  'countdown.rem.1w': { 'zh-CN': '提前 1 周', en: '1 week before', ja: '1週間前' },
  'countdown.rem.custom.minute': { 'zh-CN': '提前 {n} 分钟', en: '{n} min before', ja: '{n}分前' },
  'countdown.rem.custom.hour': { 'zh-CN': '提前 {n} 小时', en: '{n} hr before', ja: '{n}時間前' },
  'countdown.rem.custom.day': { 'zh-CN': '提前 {n} 天', en: '{n} days before', ja: '{n}日前' },
  'countdown.rem.custom.week': { 'zh-CN': '提前 {n} 周', en: '{n} weeks before', ja: '{n}週間前' },
  'countdown.rem.unit.minute': { 'zh-CN': '分钟', en: 'min', ja: '分' },
  'countdown.rem.unit.hour': { 'zh-CN': '小时', en: 'hour(s)', ja: '時間' },
  'countdown.rem.unit.day': { 'zh-CN': '天', en: 'day(s)', ja: '日' },
  'countdown.rem.unit.week': { 'zh-CN': '周', en: 'week(s)', ja: '週間' },

  // 编辑对话框
  'countdown.dialog.createTitle': { 'zh-CN': '新建倒计时', en: 'New Countdown', ja: 'カウントダウンを作成' },
  'countdown.dialog.editTitle': { 'zh-CN': '编辑倒计时', en: 'Edit Countdown', ja: 'カウントダウンを編集' },
  'countdown.form.category': { 'zh-CN': '类别', en: 'Category', ja: 'カテゴリ' },
  'countdown.form.title': { 'zh-CN': '标题', en: 'Title', ja: 'タイトル' },
  'countdown.form.titlePlaceholder': {
    'zh-CN': '例如：妈妈生日、结婚纪念日、项目里程碑…',
    en: 'e.g. Mom Birthday, Anniversary, Release Launch…',
    ja: '例：母の誕生日、記念日、リリース予定…',
  },
  'countdown.form.calendar': { 'zh-CN': '历法与日期', en: 'Calendar & Date', ja: '暦と日付' },
  'countdown.form.allDay': { 'zh-CN': '全天', en: 'All day', ja: '終日' },
  'countdown.form.specificTime': { 'zh-CN': '具体时刻', en: 'Specific time', ja: '時刻指定' },
  'countdown.form.allDayHint': {
    'zh-CN': '全天事件提醒按当天 09:00 为基准触发',
    en: 'All-day reminders trigger relative to 09:00 local time',
    ja: '終日イベントの通知は当日 09:00 を基準に送信されます',
  },
  'countdown.form.lunarPreview': { 'zh-CN': '对应农历：{lunar}', en: 'Lunar: {lunar}', ja: '旧暦：{lunar}' },
  'countdown.form.solarPreview': { 'zh-CN': '对应公历：{solar}', en: 'Solar: {solar}', ja: '新暦：{solar}' },
  'countdown.form.lunarYear': { 'zh-CN': '{y} 年', en: '{y}', ja: '{y}年' },
  'countdown.form.lunarLeapHint': {
    'zh-CN': '闰月日在无该闰月的年份自动按平月对应日计算；三十遇小月回退廿九',
    en: 'Leap lunar dates fall back to the regular month in non-leap years; day 30 clamps to 29 in short months',
    ja: '閏月がない年は平月の同日に換算され、小月の30日は29日に調整されます',
  },
  'countdown.form.repeat': { 'zh-CN': '重复', en: 'Repeat', ja: '繰り返し' },
  'countdown.form.intervalPrefix': { 'zh-CN': '每', en: 'Every', ja: '間隔' },
  'countdown.form.weekdays': { 'zh-CN': '重复星期', en: 'Days of week', ja: '曜日' },
  'countdown.form.monthMode.byDay': { 'zh-CN': '按日期（可多选）', en: 'By day(s)', ja: '日付指定（複数可）' },
  'countdown.form.monthMode.byNth': { 'zh-CN': '按星期（第几个周几）', en: 'By nth weekday', ja: '第N曜日' },
  'countdown.form.yearMode.byDate': { 'zh-CN': '按月份日期', en: 'By month & day', ja: '月日指定' },
  'countdown.form.yearMode.byNth': { 'zh-CN': '按月份第几个周几', en: 'By month & nth weekday', ja: '指定月の第N曜日' },
  'countdown.form.lunarNthDisabled': {
    'zh-CN': '农历模式按日期推算，不支持按星期位置',
    en: 'Nth-weekday mode is only available for solar calendar',
    ja: '第N曜日指定は新暦のみ対応しています',
  },
  'countdown.form.months': { 'zh-CN': '月份', en: 'Months', ja: '月' },
  'countdown.form.monthUnit': { 'zh-CN': '{m}月', en: 'M{m}', ja: '{m}月' },
  'countdown.form.dayUnit': { 'zh-CN': '{d}日', en: '{d}', ja: '{d}日' },
  'countdown.form.endRepeat': { 'zh-CN': '结束重复', en: 'Ends', ja: '終了条件' },
  'countdown.form.endNever': { 'zh-CN': '永不', en: 'Never', ja: 'なし' },
  'countdown.form.endUntil': { 'zh-CN': '截止日期', en: 'On date', ja: '終了日' },
  'countdown.form.endCount': { 'zh-CN': '按次数（1~99）', en: 'After count (1–99)', ja: '回数指定（1〜99）' },
  'countdown.form.endCountHint': {
    'zh-CN': '含首次发生本身',
    en: 'Includes first occurrence',
    ja: '初回を含む合計回数',
  },
  'countdown.form.previewTitle': { 'zh-CN': '接下来触发预览', en: 'Upcoming occurrences preview', ja: '今後の発生プレビュー' },
  'countdown.form.previewEmpty': { 'zh-CN': '无后续触发（单次过去日期或已达上限）', en: 'No future occurrences', ja: '今後の発生予定はありません' },
  'countdown.form.reminders': { 'zh-CN': '提醒设置', en: 'Reminders', ja: 'リマインダー' },
  'countdown.form.remindersLimit': { 'zh-CN': '最多 5 条，已选 {count}/5', en: 'Up to 5 ({count}/5)', ja: '最大5件（{count}/5）' },
  'countdown.form.customReminderPrefix': { 'zh-CN': '自定义提前', en: 'Custom before', ja: 'カスタム（前）' },
  'countdown.form.addReminder': { 'zh-CN': '添加提醒', en: 'Add', ja: '追加' },
  'countdown.form.pinToDashboard': { 'zh-CN': '置顶到仪表盘', en: 'Pin to Dashboard', ja: 'ダッシュボードに固定' },
  'countdown.form.pinHint': {
    'zh-CN': '7 天内或已进入提醒窗口的条目会自动上仪表盘；置顶后无论剩余多久都保持展示',
    en: 'Items within 7 days or in their reminder window appear automatically; pinning keeps it always visible',
    ja: '7日以内または通知期間中の項目は自動表示されます。固定すると常に表示されます',
  },
  'countdown.form.note': { 'zh-CN': '备注', en: 'Note', ja: 'メモ' },
  'countdown.form.notePlaceholder': {
    'zh-CN': '可选备注（礼物想法、会议议程、注意事项…）',
    en: 'Optional note (gift ideas, agenda, checklist…)',
    ja: '任意のメモ（プレゼント案・議題など）',
  },

  'countdown.toast.added': { 'zh-CN': '已新建倒计时', en: 'Countdown created', ja: 'カウントダウンを作成しました' },
  'countdown.toast.updated': { 'zh-CN': '倒计时已更新', en: 'Countdown updated', ja: 'カウントダウンを更新しました' },
  'countdown.toast.deleted': { 'zh-CN': '已删除倒计时', en: 'Countdown deleted', ja: 'カウントダウンを削除しました' },
  'countdown.toast.archived': { 'zh-CN': '已归档', en: 'Archived', ja: 'アーカイブしました' },
  'countdown.toast.unarchived': { 'zh-CN': '已恢复', en: 'Restored', ja: '復元しました' },
  'countdown.toast.pinned': { 'zh-CN': '已置顶到仪表盘', en: 'Pinned to Dashboard', ja: 'ダッシュボードに固定しました' },
  'countdown.toast.unpinned': { 'zh-CN': '已取消置顶', en: 'Unpinned', ja: '固定を解除しました' },
  'countdown.toast.titleRequired': { 'zh-CN': '请填写倒计时标题', en: 'Please enter a title', ja: 'タイトルを入力してください' },
  'countdown.toast.maxReminders': { 'zh-CN': '最多只能设置 5 条提醒', en: 'Up to 5 reminders allowed', ja: 'リマインダーは最大5件までです' },
  'countdown.toast.reminderExists': { 'zh-CN': '已有相同时长的提醒', en: 'Reminder with the same lead time already exists', ja: '同じ時間の通知がすでに登録されています' },

  // TODO 日历页叠加倒计时
  'todoCal.showCountdowns': { 'zh-CN': '含倒计时', en: 'Countdowns', ja: 'カウントダウン' },
  'todoCal.showCountdownsTip': {
    'zh-CN': '在月历格中叠加显示倒计时节点（日程/纪念日/生日/倒数日）',
    en: 'Overlay countdown occurrences (schedules, anniversaries, birthdays) on the calendar',
    ja: 'カレンダーにカウントダウン（予定・記念日・誕生日）を重ねて表示',
  },
  'todoCal.countdownTip': {
    'zh-CN': '[{category}] {title} · {date}（点击前往倒计时页）',
    en: '[{category}] {title} · {date} (click to open Countdowns)',
    ja: '[{category}] {title} · {date}（クリックしてカウントダウンを開く）',
  },
}

import type { MessageDict } from '../types'

/**
 * 投资管理（InvestLedgerView）与股票市场（StockMarketView）词典。
 * 术语严格对齐 GLOSSARY.md（投资管理/持仓管理、股票市场、交易所、市场板块、行业、关注清单、份额口径）。
 */
export const investMessages: MessageDict = {
  // ---------------------------------------------------------------------------
  // 投资管理（InvestLedgerView + api/investLedger.ts）
  // ---------------------------------------------------------------------------
  'invest.title': { 'zh-CN': '投资管理', en: 'Investment', ja: '投資管理' },
  'invest.subtitle': {
    'zh-CN': '跨平台记录基金 / 股票持仓，自动补昨日收益，沉淀历史分析与 AI 报告。',
    en: 'Track fund and stock holdings across platforms, auto-fill daily returns, and build historical analysis & AI reports.',
    ja: '複数プラットフォームの投信・株式保有を記録し、前日損益の自動更新・履歴分析・AIレポートを蓄積します。',
  },
  'invest.action.refreshDaily': { 'zh-CN': '刷新昨日收益', en: 'Refresh Daily Profit', ja: '前日損益を更新' },
  'invest.action.addHolding': { 'zh-CN': '新增持仓', en: 'Add Holding', ja: '保有資産を追加' },
  'invest.action.detail': { 'zh-CN': '详情', en: 'Details', ja: '詳細' },

  // 资产类型
  'invest.assetType.index': { 'zh-CN': '指数', en: 'Index', ja: 'インデックス' },
  'invest.assetType.bond': { 'zh-CN': '债券', en: 'Bond', ja: '債券' },
  'invest.assetType.money': { 'zh-CN': '货币', en: 'Money Market', ja: 'マネー・MMF' },
  'invest.assetType.fof': { 'zh-CN': 'FOF', en: 'FOF', ja: 'FOF' },
  'invest.assetType.qdii': { 'zh-CN': 'QDII', en: 'QDII', ja: 'QDII' },
  'invest.assetType.stock': { 'zh-CN': '股票', en: 'Stock', ja: '株式' },
  'invest.assetType.mixed': { 'zh-CN': '混合', en: 'Mixed', ja: 'バランス' },
  'invest.assetType.other': { 'zh-CN': '其他', en: 'Other', ja: 'その他' },

  // 平台预置展示名
  'invest.platform.tiantian': { 'zh-CN': '天天基金', en: 'Tiantian Fund', ja: '天天基金' },
  'invest.platform.alipay': { 'zh-CN': '支付宝', en: 'Alipay', ja: 'Alipay' },
  'invest.platform.ths': { 'zh-CN': '同花顺', en: 'Tonghuashun', ja: '同花順' },
  'invest.platform.qieman': { 'zh-CN': '且慢', en: 'Qieman', ja: '且慢' },
  'invest.platform.bank': { 'zh-CN': '银行', en: 'Bank', ja: '銀行' },
  'invest.platform.broker': { 'zh-CN': '券商', en: 'Broker', ja: '証券会社' },
  'invest.platform.other': { 'zh-CN': '其他', en: 'Other', ja: 'その他' },

  // KPI 卡片
  'invest.kpi.principal': { 'zh-CN': '总本金', en: 'Total Principal', ja: '総元本' },
  'invest.kpi.holdingsCount': { 'zh-CN': '{count} 笔持仓', en: '{count} holdings', ja: '{count} 件の保有' },
  'invest.kpi.currentBalance': { 'zh-CN': '当前余额', en: 'Current Balance', ja: '現在残高' },
  'invest.kpi.latestSnapshotBasis': { 'zh-CN': '以最新快照为准', en: 'Based on latest snapshot', ja: '最新スナップショット基準' },
  'invest.kpi.totalProfit': { 'zh-CN': '累计收益', en: 'Total Profit', ja: '累計損益' },
  'invest.kpi.dailyProfit': { 'zh-CN': '昨日收益', en: "Yesterday's Profit", ja: '前日損益' },
  'invest.kpi.noSnapshot': { 'zh-CN': '暂无快照', en: 'No snapshots', ja: 'スナップショットなし' },
  'invest.kpi.viewCumulativeTip': { 'zh-CN': '查看累计收益曲线', en: 'View cumulative profit curve', ja: '累計損益の推移を表示' },
  'invest.kpi.viewDailyTip': { 'zh-CN': '查看每日收益', en: 'View daily profit', ja: '日次損益を表示' },

  // 图表
  'invest.chart.allocationTitle': { 'zh-CN': '资产类型分布', en: 'Asset Allocation', ja: '資産クラス配分' },
  'invest.chart.allocationTip': {
    'zh-CN': '{name}<br/>{value} 元 ({pct}%)',
    en: '{name}<br/>¥{value} ({pct}%)',
    ja: '{name}<br/>¥{value} ({pct}%)',
  },
  'invest.chart.cumulative30Title': { 'zh-CN': '近 30 日累计收益', en: '30-Day Cumulative Profit', ja: '直近30日 累計損益' },
  'invest.chart.daily30Title': { 'zh-CN': '近 30 日每日收益', en: '30-Day Daily Profit', ja: '直近30日 日次損益' },
  'invest.chart.switchHint': { 'zh-CN': '点击上方收益卡片切换', en: 'Click profit cards above to switch', ja: '上の損益カードで切替' },
  'invest.chart.dailyProfit': { 'zh-CN': '每日收益', en: 'Daily Profit', ja: '日次損益' },
  'invest.chart.balance': { 'zh-CN': '余额', en: 'Balance', ja: '残高' },

  // 持仓明细表
  'invest.table.title': { 'zh-CN': '持仓明细', en: 'Holdings', ja: '保有資産一覧' },
  'invest.table.hint': {
    'zh-CN': '点击任意一行查看历史、分析与报告',
    en: 'Click any row for history, analysis, and reports',
    ja: '行をクリックして履歴・分析・レポートを表示',
  },
  'invest.col.platform': { 'zh-CN': '平台', en: 'Platform', ja: 'プラットフォーム' },
  'invest.col.asset': { 'zh-CN': '标的', en: 'Asset', ja: '銘柄' },
  'invest.col.buyDate': { 'zh-CN': '买入日', en: 'Buy Date', ja: '購入日' },
  'invest.col.principal': { 'zh-CN': '本金', en: 'Principal', ja: '元本' },
  'invest.col.currentBalance': { 'zh-CN': '当前余额', en: 'Current Balance', ja: '現在残高' },
  'invest.col.dailyProfit': { 'zh-CN': '昨日收益', en: "Yesterday's Profit", ja: '前日損益' },
  'invest.col.totalProfit': { 'zh-CN': '累计收益', en: 'Total Profit', ja: '累計損益' },
  'invest.col.annualized': { 'zh-CN': '年化', en: 'Annualized', ja: '年率' },
  'invest.col.actions': { 'zh-CN': '操作', en: 'Actions', ja: '操作' },

  // 空状态
  'invest.empty.noHoldingsShort': { 'zh-CN': '暂无持仓', en: 'No holdings yet', ja: '保有資産なし' },
  'invest.empty.noProfitHistory': { 'zh-CN': '暂无历史收益', en: 'No profit history yet', ja: '損益履歴なし' },
  'invest.empty.noHoldings': {
    'zh-CN': '还没有持仓，点右上角「新增持仓」开始记录',
    en: 'No holdings yet. Click "Add Holding" at top-right to start.',
    ja: '保有資産がありません。右上の「保有資産を追加」から記録を始めましょう。',
  },
  'invest.empty.noSnapshots': { 'zh-CN': '暂无历史快照', en: 'No snapshots yet', ja: '履歴スナップショットなし' },
  'invest.empty.noReports': {
    'zh-CN': '还没有报告，点上方按钮生成',
    en: 'No reports yet. Use the buttons above to generate one.',
    ja: 'レポートがありません。上のボタンから生成してください。',
  },

  // 刷新昨日收益弹窗
  'invest.refresh.updated': {
    'zh-CN': '已补齐 {count} 条昨日收益（最新 {date}）',
    en: 'Updated {count} daily profit record(s) (latest: {date})',
    ja: '前日損益を {count} 件更新しました（最新 {date}）',
  },
  'invest.refresh.upToDate': {
    'zh-CN': '暂无新增数据，历史快照已是最新',
    en: 'No new data; historical snapshots are already up to date',
    ja: '新規データはありません。履歴スナップショットは最新です',
  },
  'invest.refresh.resultTitle': { 'zh-CN': '刷新结果', en: 'Refresh Result', ja: '更新結果' },
  'invest.refresh.ack': { 'zh-CN': '知道了', en: 'Got it', ja: '確認' },

  // 新增 / 编辑表单
  'invest.form.addTitle': { 'zh-CN': '新增持仓', en: 'Add Holding', ja: '保有資産を追加' },
  'invest.form.editTitle': { 'zh-CN': '编辑持仓', en: 'Edit Holding', ja: '保有資産を編集' },
  'invest.form.entryMode': { 'zh-CN': '录入方式', en: 'Entry Mode', ja: '入力方式' },
  'invest.form.modeDirect': { 'zh-CN': '按初始金额', en: 'By Initial Principal', ja: '元本から入力' },
  'invest.form.modeCost': { 'zh-CN': '按成本反推', en: 'Derive from Cost', ja: '取得原価から逆算' },
  'invest.form.platformPh': { 'zh-CN': '选择或输入平台', en: 'Select or enter platform', ja: 'プラットフォームを選択または入力' },
  'invest.form.code': { 'zh-CN': '代码', en: 'Code', ja: 'コード' },
  'invest.form.codePh': { 'zh-CN': '输入 6 位代码自动识别名称', en: 'Enter 6-digit code to auto-fill', ja: '6桁コードで銘柄名を自動取得' },
  'invest.form.lookup': { 'zh-CN': '查询', en: 'Lookup', ja: '検索' },
  'invest.form.name': { 'zh-CN': '名称', en: 'Name', ja: '名称' },
  'invest.form.namePh': { 'zh-CN': '自动识别，也可手动修改', en: 'Auto-filled, or edit manually', ja: '自動取得（手動編集も可）' },
  'invest.form.assetType': { 'zh-CN': '类型', en: 'Asset Type', ja: '種別' },
  'invest.form.assetTypePh': { 'zh-CN': '选择类型', en: 'Select asset type', ja: '種別を選択' },
  'invest.form.initialPrincipal': { 'zh-CN': '初始金额', en: 'Initial Principal', ja: '初期元本' },
  'invest.form.currentNav': { 'zh-CN': '当前净值', en: 'Current NAV', ja: '現在基準価額' },
  'invest.form.note': { 'zh-CN': '备注', en: 'Note', ja: 'メモ' },
  'invest.form.notePh': { 'zh-CN': '可选：买入理由、平台活动等', en: 'Optional: thesis, platform promo, etc.', ja: '任意：購入理由・キャンペーンなど' },
  'invest.form.rulePlatform': { 'zh-CN': '请选择或填写平台', en: 'Please select or enter a platform', ja: 'プラットフォームを選択または入力してください' },
  'invest.form.ruleCode': { 'zh-CN': '请输入基金 / 股票代码', en: 'Please enter a fund or stock code', ja: '投信・株式コードを入力してください' },
  'invest.form.ruleName': { 'zh-CN': '请输入名称', en: 'Please enter a name', ja: '名称を入力してください' },
  'invest.form.ruleBuyDate': { 'zh-CN': '请选择首次购买日期', en: 'Please select the initial buy date', ja: '初回購入日を選択してください' },
  'invest.form.rulePrincipal': { 'zh-CN': '本金必须大于 0', en: 'Principal must be greater than 0', ja: '元本は 0 より大きい値を入力してください' },

  // 代码识别
  'invest.lookup.invalidCode': {
    'zh-CN': '请输入 6 位基金代码，或 sh/sz/bj + 6 位股票代码',
    en: 'Enter a 6-digit fund code, or sh/sz/bj + 6-digit stock code',
    ja: '6桁の投信コード、または sh/sz/bj + 6桁の株式コードを入力してください',
  },
  'invest.lookup.loading': { 'zh-CN': '正在识别代码…', en: 'Looking up code…', ja: 'コードを照会中…' },
  'invest.lookup.foundHint': { 'zh-CN': '已识别 · {name}', en: 'Matched · {name}', ja: '取得済み · {name}' },
  'invest.lookup.foundToast': { 'zh-CN': '已识别：{name}', en: 'Matched: {name}', ja: '銘柄を取得しました：{name}' },
  'invest.lookup.notFound': { 'zh-CN': '未识别，可手动填写名称', en: 'Not found; enter name manually', ja: '見つかりません。名称を手動入力してください' },

  // 成本反推
  'invest.derive.title': { 'zh-CN': '成本反推', en: 'Derive from Cost Basis', ja: '取得原価から逆算' },
  'invest.derive.hint': {
    'zh-CN': '只记得持有成本单价与收益？再填一项即可反推本金',
    en: 'Know your avg cost & profit? Add one more field to derive principal',
    ja: '平均取得単価と損益から、もう1項目入力して元本を逆算します',
  },
  'invest.derive.costPrice': { 'zh-CN': '成本单价', en: 'Avg Cost', ja: '平均取得単価' },
  'invest.derive.holdingProfit': { 'zh-CN': '持有收益', en: 'Holding Profit', ja: '保有損益' },
  'invest.derive.basis': { 'zh-CN': '反推依据', en: 'Known Value', ja: '逆算基準' },
  'invest.derive.basisBalance': { 'zh-CN': '当前市值', en: 'Market Value', ja: '評価額' },
  'invest.derive.basisShares': { 'zh-CN': '持有份额', en: 'Shares', ja: '保有口数' },
  'invest.derive.basisNav': { 'zh-CN': '当前净值', en: 'Current NAV', ja: '現在基準価額' },
  'invest.derive.outPrincipal': { 'zh-CN': '反推本金', en: 'Derived Principal', ja: '逆算元本' },
  'invest.derive.outShares': { 'zh-CN': '份额', en: 'Shares', ja: '口数' },
  'invest.derive.errCostPrice': { 'zh-CN': '持有成本单价必须大于 0', en: 'Average cost must be greater than 0', ja: '平均取得単価は 0 より大きくしてください' },
  'invest.derive.errShares': { 'zh-CN': '持有份额必须大于 0', en: 'Shares must be greater than 0', ja: '保有口数は 0 より大きくしてください' },
  'invest.derive.errBalanceSign': {
    'zh-CN': '当前市值必须大于 0，请检查持有收益的符号',
    en: 'Market value must be > 0; check the sign of holding profit',
    ja: '評価額は 0 より大きくなる必要があります。保有損益の符号を確認してください',
  },
  'invest.derive.errBalance': { 'zh-CN': '当前市值必须大于 0', en: 'Market value must be greater than 0', ja: '評価額は 0 より大きくしてください' },
  'invest.derive.errPrincipalSign': {
    'zh-CN': '反推本金必须大于 0，请检查持有收益是否填反',
    en: 'Derived principal must be > 0; check whether profit sign is inverted',
    ja: '逆算元本が 0 以下になります。保有損益の符号を確認してください',
  },
  'invest.derive.errNav': { 'zh-CN': '当前净值必须大于 0', en: 'Current NAV must be greater than 0', ja: '現在基準価額は 0 より大きくしてください' },
  'invest.derive.errNavEqualsCost': {
    'zh-CN': '当前净值与成本单价相同，无法据此反推，请改用份额或当前市值',
    en: 'Current NAV equals avg cost; use shares or market value instead',
    ja: '現在基準価額と平均取得単価が同じため逆算できません。口数または評価額を使用してください',
  },
  'invest.derive.errSharesNegative': {
    'zh-CN': '份额反推为负，请确认收益方向与净值相对成本的高低一致',
    en: 'Derived shares are negative; check profit sign against NAV vs. avg cost',
    ja: '逆算口数が負になります。損益の符号と基準価額・取得単価の大小関係を確認してください',
  },
  'invest.derive.errInvalid': { 'zh-CN': '反推结果无效，请检查输入', en: 'Invalid derivation result; please check your inputs', ja: '逆算結果が無効です。入力内容を確認してください' },
  'invest.derive.errIncomplete': {
    'zh-CN': '请先完整填写反推所需数据',
    en: 'Please complete the required fields for cost derivation',
    ja: '逆算に必要な項目をすべて入力してください',
  },

  // 保存 / 归档反馈
  'invest.toast.updated': { 'zh-CN': '持仓已更新', en: 'Holding updated', ja: '保有資産を更新しました' },
  'invest.toast.added': { 'zh-CN': '持仓已添加', en: 'Holding added', ja: '保有資産を追加しました' },
  'invest.archive.confirmMsg': {
    'zh-CN': '确定归档「{name}」吗？历史数据会保留，但不再显示在持仓中。',
    en: 'Archive "{name}"? Historical data is kept, but it will be hidden from active holdings.',
    ja: '「{name}」をアーカイブしますか？履歴データは保持されますが、保有資産一覧には表示されなくなります。',
  },
  'invest.archive.confirmTitle': { 'zh-CN': '归档持仓', en: 'Archive Holding', ja: '保有資産をアーカイブ' },

  // 份额口径（GLOSSARY.md）
  'invest.shareBasis.label': { 'zh-CN': '份额口径', en: 'Share Basis', ja: '口数基準' },
  'invest.shareBasis.nav': { 'zh-CN': '净值口径', en: 'NAV Basis', ja: '基準価額基準' },
  'invest.shareBasis.cost': { 'zh-CN': '成本口径', en: 'Cost Basis', ja: '取得原価基準' },

  // 持仓详情抽屉
  'invest.detail.title': { 'zh-CN': '持仓详情', en: 'Holding Details', ja: '保有資産の詳細' },
  'invest.detail.shares': { 'zh-CN': '持有份额', en: 'Shares', ja: '保有口数' },
  'invest.detail.costBasisTip': {
    'zh-CN': '份额口径：成本口径（刷新时锁定份额）',
    en: 'Share Basis: Cost Basis (shares locked on refresh)',
    ja: '口数基準：取得原価基準（更新時に口数を固定）',
  },
  'invest.detail.navBasisTip': {
    'zh-CN': '份额口径：净值口径',
    en: 'Share Basis: NAV Basis',
    ja: '口数基準：基準価額基準',
  },
  'invest.detail.profitRate': { 'zh-CN': '收益率', en: 'Return Rate', ja: '収益率' },
  'invest.detail.annualizedRate': { 'zh-CN': '年化收益', en: 'Annualized Return', ja: '年率リターン' },
  'invest.detail.holdingDays': { 'zh-CN': '持有天数', en: 'Holding Days', ja: '保有日数' },
  'invest.detail.daysValue': { 'zh-CN': '{days} 天', en: '{days} d', ja: '{days} 日' },
  'invest.detail.trendTitle': { 'zh-CN': '余额 / 累计收益走势', en: 'Balance & Cumulative Profit', ja: '残高・累計損益の推移' },

  // 历史数据分析
  'invest.analysis.title': { 'zh-CN': '历史数据分析', en: 'Historical Analysis', ja: '履歴データ分析' },
  'invest.analysis.sampleRange': { 'zh-CN': '样本区间', en: 'Sample Range', ja: '対象期間' },
  'invest.analysis.volatility': { 'zh-CN': '年化波动率', en: 'Annualized Volatility', ja: '年率ボラティリティ' },
  'invest.analysis.maxDrawdown': { 'zh-CN': '最大回撤', en: 'Max Drawdown', ja: '最大ドローダウン' },
  'invest.analysis.winRate': { 'zh-CN': '上涨日占比', en: 'Win Rate', ja: '上昇日比率' },
  'invest.analysis.recent30': { 'zh-CN': '近 30 交易日', en: 'Last 30 Trading Days', ja: '直近30営業日' },
  'invest.analysis.bestWorstDay': { 'zh-CN': '最佳 / 最差单日', en: 'Best / Worst Day', ja: '最良 / 最悪の日次' },

  // 报告中心
  'invest.report.centerTitle': { 'zh-CN': '报告中心', en: 'Report Center', ja: 'レポートセンター' },
  'invest.report.focusPh': {
    'zh-CN': '可选：本次分析关注点，如「回撤原因」「是否适合长期持有」',
    en: 'Optional focus, e.g. "drawdown drivers" or "long-term suitability"',
    ja: '任意：分析の注目点（例：「下落要因」「長期保有の適性」）',
  },
  'invest.report.generating': { 'zh-CN': '生成中…', en: 'Generating…', ja: '生成中…' },
  'invest.report.generateData': { 'zh-CN': '生成数据报告', en: 'Generate Data Report', ja: 'データレポート生成' },
  'invest.report.analyzing': { 'zh-CN': '分析中…', en: 'Analyzing…', ja: '分析中…' },
  'invest.report.generateAi': { 'zh-CN': 'AI 深度分析', en: 'AI Deep Analysis', ja: 'AI詳細分析' },
  'invest.report.aiStarted': {
    'zh-CN': 'AI 深度分析已开始，模型返回通常需要几十秒，请留意按钮状态。',
    en: 'AI deep analysis started. Model response usually takes 20–60s; watch the button status.',
    ja: 'AI詳細分析を開始しました。応答には数十秒かかる場合があります。',
  },
  'invest.report.aiDone': { 'zh-CN': 'AI 深度分析已生成', en: 'AI deep analysis generated', ja: 'AI詳細分析レポートを生成しました' },
  'invest.report.dataDone': { 'zh-CN': '数据报告已生成', en: 'Data report generated', ja: 'データレポートを生成しました' },
  'invest.report.aiFailed': {
    'zh-CN': 'AI 深度分析失败：{error}',
    en: 'AI deep analysis failed: {error}',
    ja: 'AI詳細分析に失敗しました：{error}',
  },
  'invest.report.aiProgress': {
    'zh-CN': 'AI 正在分析持仓数据，最长约 60 秒；期间请勿重复点击。',
    en: 'AI is analyzing your holding data (up to ~60s). Please do not click again.',
    ja: 'AIが保有データを分析中です（最大約60秒）。重複クリックしないでください。',
  },
  'invest.report.dataProgress': { 'zh-CN': '正在生成数据报告…', en: 'Generating data report…', ja: 'データレポートを生成中…' },
  'invest.report.kindAi': { 'zh-CN': 'AI 深度分析', en: 'AI Deep Analysis', ja: 'AI詳細分析' },
  'invest.report.kindData': { 'zh-CN': '数据报告', en: 'Data Report', ja: 'データレポート' },
  'invest.report.download': { 'zh-CN': '下载', en: 'Download', ja: 'ダウンロード' },
  'invest.report.downloadMd': { 'zh-CN': '下载 Markdown', en: 'Download Markdown', ja: 'Markdownをダウンロード' },
  'invest.report.deleteConfirmMsg': {
    'zh-CN': '删除报告「{title}」？',
    en: 'Delete report "{title}"?',
    ja: 'レポート「{title}」を削除しますか？',
  },
  'invest.report.deleteConfirmTitle': { 'zh-CN': '删除报告', en: 'Delete Report', ja: 'レポートを削除' },
  'invest.report.viewerTitle': { 'zh-CN': '报告', en: 'Report', ja: 'レポート' },
  'invest.report.modePreview': { 'zh-CN': '预览', en: 'Preview', ja: 'プレビュー' },
  'invest.report.modeSource': { 'zh-CN': '源码', en: 'Source', ja: 'ソース' },

  // 历史快照与补录
  'invest.snapshot.addBtn': { 'zh-CN': '补录快照', en: 'Add Snapshot', ja: 'スナップショット追加' },
  'invest.snapshot.tableTitle': { 'zh-CN': '历史快照', en: 'Historical Snapshots', ja: '履歴スナップショット' },
  'invest.snapshot.dialogTitle': { 'zh-CN': '补录某日余额', en: 'Log Historical Balance', ja: '特定日の残高を記録' },
  'invest.snapshot.colDate': { 'zh-CN': '日期', en: 'Date', ja: '日付' },
  'invest.snapshot.colBalance': { 'zh-CN': '余额', en: 'Balance', ja: '残高' },
  'invest.snapshot.colNav': { 'zh-CN': '净值', en: 'NAV', ja: '基準価額' },
  'invest.snapshot.colDailyProfit': { 'zh-CN': '当日收益', en: 'Daily Profit', ja: '当日損益' },
  'invest.snapshot.colSource': { 'zh-CN': '来源', en: 'Source', ja: '取得元' },
  'invest.snapshot.sourceAuto': { 'zh-CN': '自动', en: 'Auto', ja: '自動' },
  'invest.snapshot.sourceManual': { 'zh-CN': '人工', en: 'Manual', ja: '手動' },
  'invest.snapshot.saveAndRecalc': { 'zh-CN': '保存并重算', en: 'Save & Recalculate', ja: '保存して再計算' },
  'invest.snapshot.saved': {
    'zh-CN': '快照已保存，收益已重算',
    en: 'Snapshot saved and returns recalculated',
    ja: 'スナップショットを保存し、損益を再計算しました',
  },

  // 投资管理预览模式文案（api/investLedger.ts）
  'invest.action.researchDesk': { 'zh-CN': '研究台', en: 'Research', ja: '分析台' },
  'invest.preview.obsSnapshots': {
    'zh-CN': '共 {total} 个历史快照，上涨日 {upDays} 天。',
    en: '{total} historical snapshot(s) with {upDays} positive day(s).',
    ja: '履歴スナップショット全 {total} 件、上昇日 {upDays} 日。',
  },
  'invest.preview.obsNote': {
    'zh-CN': '预览模式仅做本地演示，完整分析请在桌面端运行。',
    en: 'Preview mode is for local demo only. Run the desktop app for full analysis.',
    ja: 'プレビューモードはローカルデモ専用です。完全な分析はデスクトップ版をご利用ください。',
  },
  'invest.preview.fundKind': { 'zh-CN': '基金', en: 'Fund', ja: '投信' },
  'invest.preview.lookupName': {
    'zh-CN': '{kind} {code}（预览）',
    en: '{kind} {code} (Preview)',
    ja: '{kind} {code}（プレビュー）',
  },
  'invest.preview.refreshUnsupported': {
    'zh-CN': '浏览器预览模式不抓取行情，请在桌面端使用刷新。',
    en: 'Browser preview mode does not fetch quotes. Use Refresh in the desktop app.',
    ja: 'ブラウザプレビューでは相場データを取得しません。デスクトップ版で更新してください。',
  },
  'invest.preview.holdingNotFound': { 'zh-CN': '持仓不存在', en: 'Holding not found', ja: '保有資産が見つかりません' },
  'invest.preview.reportTitleAi': {
    'zh-CN': '{name} AI 分析（预览）',
    en: '{name} AI Analysis (Preview)',
    ja: '{name} AI分析（プレビュー）',
  },
  'invest.preview.reportTitleData': {
    'zh-CN': '{name} 数据分析（预览）',
    en: '{name} Data Analysis (Preview)',
    ja: '{name} データ分析（プレビュー）',
  },
  'invest.preview.reportBody': {
    'zh-CN': '# {name}\n\n预览模式仅生成本地演示报告：\n\n- 本金 {principal}\n- 当前余额 {balance}\n- 累计收益 {profit}\n',
    en: '# {name}\n\nPreview mode generates a local demo report only:\n\n- Principal: {principal}\n- Current Balance: {balance}\n- Total Profit: {profit}\n',
    ja: '# {name}\n\nプレビューモードではローカルデモレポートのみ生成されます：\n\n- 元本：{principal}\n- 現在残高：{balance}\n- 累計損益：{profit}\n',
  },
  'invest.preview.reportFocusLine': {
    'zh-CN': '- 关注点：{focus}\n',
    en: '- Focus: {focus}\n',
    ja: '- 注目点：{focus}\n',
  },

  // ---------------------------------------------------------------------------
  // 股票市场（StockMarketView + api/stockMarket.ts）
  // ---------------------------------------------------------------------------
  'stock.title': { 'zh-CN': '股票市场', en: 'Stock Market', ja: '株式市場' },
  'stock.intel.subtitle': {
    'zh-CN': '股市晴雨表 · 板块资金流 · 7×24 快讯与政策解读 · 全市场选股 · AI 深度投研 ｜ 仅供参考，不构成投资建议',
    en: 'Market Barometer · Sector Flows · 24/7 News & Policy · Full-Market Screener · AI Research | Informational only, not investment advice',
    ja: '市場バロメーター・セクター資金流・24時間速報＆政策解説・銘柄スクリーナー・AI分析｜参考情報のみ（投資助言ではありません）',
  },
  'stock.intel.sessionLive': { 'zh-CN': '交易中', en: 'Market Open', ja: '取引中' },
  'stock.intel.sessionClosed': { 'zh-CN': '已休市', en: 'Closed', ja: '休場中' },
  'stock.intel.sessionLiveTip': {
    'zh-CN': 'A 股交易时段（09:15–15:05）',
    en: 'A-share trading hours (09:15–15:05 CST)',
    ja: 'A株取引時間（09:15–15:05 CST）',
  },
  'stock.intel.sessionClosedTip': {
    'zh-CN': '当前为非交易时段，自动轮询已暂停',
    en: 'Outside trading hours; auto-polling paused',
    ja: '取引時間外のため自動更新を一時停止中',
  },
  'stock.intel.autoRefresh': { 'zh-CN': '盘中自动刷新', en: 'Auto Refresh', ja: '場中自動更新' },
  'stock.intel.autoRefreshTip': {
    'zh-CN': '开启后仅在交易时段且本标签活跃时每 60 秒自动刷新动态行情',
    en: 'Refreshes live quotes every 60s during trading hours while this tab is active',
    ja: '有効時は取引時間中かつ本タブ表示中のみ60秒ごとに自動更新します',
  },
  'stock.intel.refreshDynamic': { 'zh-CN': '刷新动态', en: 'Refresh Live', ja: '最新取得' },
  'stock.intel.refreshFull': { 'zh-CN': '更新全量清单', en: 'Sync Full List', ja: '全銘柄同期' },
  'stock.intel.bgSyncBanner': {
    'zh-CN': '正在后台静默补齐今日全市场股票清单，晴雨表与快讯可正常浏览…',
    en: 'Syncing today’s full A-share catalog in the background; barometer and news remain usable…',
    ja: '本日の全銘柄リストをバックグラウンド同期中です（バロメーター・速報は閲覧可能）…',
  },
  'stock.tab.barometer': { 'zh-CN': '股市晴雨表', en: 'Barometer', ja: '市場概況' },
  'stock.tab.sectors': { 'zh-CN': '板块轮动', en: 'Sectors', ja: 'セクター' },
  'stock.tab.news': { 'zh-CN': '快讯与政策', en: 'News & Policy', ja: '速報・政策' },
  'stock.tab.screener': { 'zh-CN': '全市场选股', en: 'Screener', ja: '銘柄検索' },
  'stock.tab.ai-history': { 'zh-CN': 'AI 研报库', en: 'AI Reports', ja: 'AIレポート' },
  'stock.subtitle': {
    'zh-CN': '上交所 · 深交所 · 北交所全部在市 A 股，按交易所、市场板块与行业分类，点击即可浏览。',
    en: 'All listed A-shares across SSE, SZSE, and BSE — filter by exchange, market segment, and industry.',
    ja: '上海・深セン・北京取引所の全上場A株を取引所・市場区分・業種別にクリックで閲覧できます。',
  },
  'stock.view.ariaLabel': { 'zh-CN': '浏览视图', en: 'Display mode', ja: '表示切替' },
  'stock.view.list': { 'zh-CN': '清单', en: 'List', ja: 'リスト' },
  'stock.view.atlas': { 'zh-CN': '行业图谱', en: 'Industry Atlas', ja: '業種マップ' },
  'stock.action.refresh': { 'zh-CN': '刷新股票清单', en: 'Refresh Stock List', ja: '銘柄一覧を更新' },
  'stock.action.firstLoad': { 'zh-CN': '首次加载', en: 'Initial Load', ja: '初回読み込み' },
  'stock.action.syncData': { 'zh-CN': '同步数据', en: 'Sync Data', ja: 'データを同期' },
  'stock.action.addHolding': { 'zh-CN': '加入持仓', en: 'Add to Holdings', ja: '保有資産に追加' },
  'stock.action.watch': { 'zh-CN': '加入关注', en: 'Add to Watchlist', ja: 'ウォッチリストに追加' },
  'stock.action.unwatch': { 'zh-CN': '取消关注', en: 'Remove from Watchlist', ja: 'ウォッチリストから解除' },

  // 交易所（GLOSSARY.md）
  'stock.exchange.all': { 'zh-CN': '全部', en: 'All', ja: 'すべて' },
  'stock.exchange.sh': { 'zh-CN': '上交所', en: 'SSE', ja: '上海' },
  'stock.exchange.sz': { 'zh-CN': '深交所', en: 'SZSE', ja: '深セン' },
  'stock.exchange.bj': { 'zh-CN': '北交所', en: 'BSE', ja: '北京' },
  'stock.exchange.unit': { 'zh-CN': '只股票', en: 'stocks', ja: '銘柄' },

  // 市场板块（GLOSSARY.md）
  'stock.board.all': { 'zh-CN': '全部板块', en: 'All Segments', ja: '全市場区分' },
  'stock.board.sh-main': { 'zh-CN': '上交所主板', en: 'SSE Main Board', ja: '上海メインボード' },
  'stock.board.star': { 'zh-CN': '科创板', en: 'STAR Market', ja: '科創板' },
  'stock.board.sz-main': { 'zh-CN': '深交所主板', en: 'SZSE Main Board', ja: '深センメインボード' },
  'stock.board.chinext': { 'zh-CN': '创业板', en: 'ChiNext', ja: '創業板' },
  'stock.board.bse': { 'zh-CN': '北交所', en: 'BSE', ja: '北京証取' },

  // 行业
  'stock.industry.unknown': { 'zh-CN': '未分类', en: 'Unclassified', ja: '未分類' },

  // 市值档
  'stock.cap.all': { 'zh-CN': '全部市值', en: 'All Caps', ja: '全時価総額' },
  'stock.cap.micro': { 'zh-CN': '微盘', en: 'Micro', ja: '超小型' },
  'stock.cap.small': { 'zh-CN': '小盘', en: 'Small', ja: '小型' },
  'stock.cap.mid': { 'zh-CN': '中盘', en: 'Mid', ja: '中型' },
  'stock.cap.large': { 'zh-CN': '大盘', en: 'Large', ja: '大型' },

  // 涨跌档
  'stock.move.all': { 'zh-CN': '全部涨跌', en: 'All Moves', ja: '全騰落' },
  'stock.move.limit-up': { 'zh-CN': '涨停', en: 'Limit Up', ja: 'ストップ高' },
  'stock.move.big-up': { 'zh-CN': '大涨', en: 'Surge', ja: '急騰' },
  'stock.move.up': { 'zh-CN': '上涨', en: 'Up', ja: '上昇' },
  'stock.move.flat': { 'zh-CN': '平盘', en: 'Flat', ja: '横ばい' },
  'stock.move.down': { 'zh-CN': '下跌', en: 'Down', ja: '下落' },
  'stock.move.big-down': { 'zh-CN': '大跌', en: 'Drop', ja: '急落' },
  'stock.move.limit-down': { 'zh-CN': '跌停', en: 'Limit Down', ja: 'ストップ安' },

  // 排序
  'stock.sort.code': { 'zh-CN': '代码升序', en: 'Code (Asc)', ja: 'コード順' },
  'stock.sort.name': { 'zh-CN': '名称升序', en: 'Name (A–Z)', ja: '銘柄名順' },
  'stock.sort.industry': { 'zh-CN': '行业升序', en: 'Industry (A–Z)', ja: '業種順' },
  'stock.sort.change-desc': { 'zh-CN': '涨幅优先', en: 'Top Gainers', ja: '値上がり率順' },
  'stock.sort.change-asc': { 'zh-CN': '跌幅优先', en: 'Top Losers', ja: '値下がり率順' },
  'stock.sort.price-desc': { 'zh-CN': '价格优先', en: 'Highest Price', ja: '株価高い順' },
  'stock.sort.market-cap-desc': { 'zh-CN': '市值优先', en: 'Market Cap', ja: '時価総額順' },
  'stock.sort.amount-desc': { 'zh-CN': '成交额榜', en: 'Turnover Value', ja: '売買代金順' },
  'stock.sort.turnover-desc': { 'zh-CN': '换手榜', en: 'Turnover Rate', ja: '売買回転率順' },
  'stock.sort.listed-desc': { 'zh-CN': '新股榜', en: 'Newest Listings', ja: '新規上場順' },

  // 提示与缓存
  'stock.alert.stale': {
    'zh-CN': '行情时间不是当日，当前排行与分类基于上次缓存；请点击「刷新股票清单」补齐。',
    en: 'Quotes are not from today; rankings and filters reflect the last cached snapshot. Click "Refresh Stock List" to update.',
    ja: '相場データが当日分ではありません。現在の順位・分類は前回キャッシュに基づいています。「銘柄一覧を更新」で最新化してください。',
  },
  'stock.alert.fieldsMissing': {
    'zh-CN': '当前缓存由旧版本生成，行业 / 市值 / PE 等扩展字段尚未补齐，因此显示为「—」。请点击「刷新股票清单」更新（不会自动联网）。',
    en: 'Cached by an older version without industry, market cap, or P/E fields (shown as "—"). Click "Refresh Stock List" to update (no automatic network calls).',
    ja: '旧バージョンのキャッシュのため、業種・時価総額・PER等が未取得（「—」表示）です。「銘柄一覧を更新」で更新してください（自動通信は行いません）。',
  },
  'stock.cache.notLoaded': { 'zh-CN': '尚未加载', en: 'Not loaded', ja: '未読み込み' },
  'stock.cache.time': { 'zh-CN': '行情时间：{time}', en: 'Quote time: {time}', ja: '相場日時：{time}' },
  'stock.cache.hint': {
    'zh-CN': '检索与排序只读取本地缓存；关注清单只存代码，不缓存价格。',
    en: 'Search and sorting read local cache only; Watchlist stores codes only, not prices.',
    ja: '検索・並び替えはローカルキャッシュのみ使用します。ウォッチリストはコードのみ保存し価格はキャッシュしません。',
  },
  'stock.refresh.done': {
    'zh-CN': '已更新 {count} 只股票（{time}）',
    en: 'Updated {count} stocks ({time})',
    ja: '{count} 銘柄を更新しました（{time}）',
  },
  'stock.toast.prefilled': {
    'zh-CN': '已预填「{name}」，请在持仓表单确认本金等信息',
    en: 'Pre-filled "{name}". Confirm principal and details in the Holdings form.',
    ja: '「{name}」を事前入力しました。保有資産フォームで元本等を確認してください。',
  },

  // 筛选栏
  'stock.filter.allIndustries': { 'zh-CN': '全部行业', en: 'All Industries', ja: '全業種' },
  'stock.filter.industry': { 'zh-CN': '行业', en: 'Industry', ja: '業種' },
  'stock.filter.board': { 'zh-CN': '市场板块', en: 'Market Segment', ja: '市場区分' },
  'stock.filter.searchPh': { 'zh-CN': '搜索代码 / 名称 / 行业', en: 'Search code / name / industry', ja: 'コード / 銘柄名 / 業種を検索' },
  'stock.filter.sort': { 'zh-CN': '排序方式', en: 'Sort by', ja: '並び替え' },
  'stock.filter.cap': { 'zh-CN': '市值', en: 'Cap', ja: '時価総額' },
  'stock.filter.move': { 'zh-CN': '涨跌', en: 'Move', ja: '騰落' },
  'stock.filter.onlyWatched': { 'zh-CN': '只看关注', en: 'Watchlist Only', ja: 'ウォッチのみ' },

  // 清单视图与表格
  'stock.list.countHint': {
    'zh-CN': '共 {total} 只 · 点击任意行查看详情',
    en: '{total} stocks · click any row for details',
    ja: '全 {total} 銘柄 · 行をクリックして詳細を表示',
  },
  'stock.list.legendHint': {
    'zh-CN': '涨红跌绿 · 星标加入关注清单',
    en: 'Red = Up, Green = Down · Star to add to Watchlist',
    ja: '赤＝上昇・緑＝下落 · 星アイコンでウォッチリスト登録',
  },
  'stock.col.code': { 'zh-CN': '代码', en: 'Code', ja: 'コード' },
  'stock.col.name': { 'zh-CN': '名称', en: 'Name', ja: '銘柄名' },
  'stock.col.industry': { 'zh-CN': '行业', en: 'Industry', ja: '業種' },
  'stock.col.board': { 'zh-CN': '板块', en: 'Segment', ja: '市場区分' },
  'stock.col.price': { 'zh-CN': '最新价', en: 'Price', ja: '現在値' },
  'stock.col.changePct': { 'zh-CN': '涨跌幅', en: 'Change %', ja: '騰落率' },
  'stock.col.marketCap': { 'zh-CN': '总市值', en: 'Market Cap', ja: '時価総額' },
  'stock.col.turnover': { 'zh-CN': '换手', en: 'Turnover', ja: '回転率' },
  'stock.col.watch': { 'zh-CN': '关注', en: 'Watch', ja: '注目' },
  'stock.col.actions': { 'zh-CN': '操作', en: 'Actions', ja: '操作' },
  'stock.empty.noCache': {
    'zh-CN': '股票清单尚未加载，点击右上角「刷新股票清单」首次拉取。',
    en: 'Stock list not loaded yet. Click "Refresh Stock List" at top-right to fetch.',
    ja: '銘柄一覧がまだ読み込まれていません。右上の「銘柄一覧を更新」から初回取得してください。',
  },

  // 行业图谱
  'stock.atlas.overview': { 'zh-CN': '行业总览', en: 'All Industries', ja: '業種一覧' },
  'stock.atlas.stocksHint': {
    'zh-CN': '显示 {count} 只 · 点击方块查看详情',
    en: 'Showing {count} stocks · click a tile for details',
    ja: '{count} 銘柄を表示中 · タイルをクリックして詳細へ',
  },
  'stock.atlas.industriesHint': {
    'zh-CN': '显示 {count} 个行业 · 点击行业下钻',
    en: 'Showing {count} industries · click to drill down',
    ja: '{count} 業種を表示中 · 業種をクリックして展開',
  },
  'stock.atlas.empty': {
    'zh-CN': '当前筛选条件下没有可展示的股票',
    en: 'No stocks match the current filters',
    ja: '現在の絞り込み条件に一致する銘柄がありません',
  },
  'stock.atlas.legendStock': {
    'zh-CN': '方块大小 = 总市值 · 颜色深浅 = 涨跌幅',
    en: 'Tile size = Market Cap · Intensity = Change %',
    ja: 'タイル面積 = 時価総額 · 色の濃淡 = 騰落率',
  },
  'stock.atlas.legendIndustry': {
    'zh-CN': '方块大小 = 股票数 · 颜色深浅 = 涨跌幅',
    en: 'Tile size = Stock Count · Intensity = Change %',
    ja: 'タイル面積 = 銘柄数 · 色の濃淡 = 騰落率',
  },
  'stock.atlas.stockTip': {
    'zh-CN': '{name}（{code}）<br/>总市值 {marketCap}<br/>涨跌 {change}',
    en: '{name} ({code})<br/>Market Cap {marketCap}<br/>Change {change}',
    ja: '{name}（{code}）<br/>時価総額 {marketCap}<br/>騰落率 {change}',
  },
  'stock.atlas.industryTip': {
    'zh-CN': '{name}<br/>{count} 只股票<br/>平均涨跌 {change}',
    en: '{name}<br/>{count} stocks<br/>Avg Change {change}',
    ja: '{name}<br/>{count} 銘柄<br/>平均騰落率 {change}',
  },

  // 股票详情抽屉
  'stock.detail.title': { 'zh-CN': '股票详情', en: 'Stock Details', ja: '銘柄詳細' },
  'stock.detail.marketCap': { 'zh-CN': '总市值', en: 'Market Cap', ja: '時価総額' },
  'stock.detail.pe': { 'zh-CN': '市盈率', en: 'P/E Ratio', ja: 'PER' },
  'stock.detail.pb': { 'zh-CN': '市净率', en: 'P/B Ratio', ja: 'PBR' },
  'stock.detail.amount': { 'zh-CN': '成交额', en: 'Turnover Value', ja: '売買代金' },
  'stock.detail.turnover': { 'zh-CN': '换手率', en: 'Turnover Rate', ja: '売買回転率' },
  'stock.detail.listedDate': { 'zh-CN': '上市日期', en: 'Listed Date', ja: '上場日' },
  'stock.detail.fieldsMissingNote': {
    'zh-CN': '当前缓存缺少行业 / 市值等扩展字段，可点「同步数据」拉取最新清单后查看。',
    en: 'Current cache lacks industry, market cap, and valuation fields. Click "Sync Data" to fetch the latest list.',
    ja: '現在のキャッシュには業種・時価総額等の拡張項目が不足しています。「データを同期」で最新一覧を取得してください。',
  },
  'stock.detail.disclaimer': {
    'zh-CN': '行情来自本地缓存快照，仅作浏览参考，不构成投资建议。',
    en: 'Quotes come from local cached snapshots for reference only and do not constitute investment advice.',
    ja: '相場データはローカルキャッシュに基づく参考情報であり、投資助言ではありません。',
  },

  // 大数单位
  'stock.unit.trillion': { 'zh-CN': '{n} 万亿', en: '{n}T', ja: '{n} 兆' },
  'stock.unit.billion': { 'zh-CN': '{n} 十亿', en: '{n}B', ja: '{n} 十億' },
  'stock.unit.million': { 'zh-CN': '{n} 百万', en: '{n}M', ja: '{n} 百万' },
  'stock.unit.thousand': { 'zh-CN': '{n} 千', en: '{n}K', ja: '{n} 千' },
  'stock.unit.hundredMillion': { 'zh-CN': '{n} 亿', en: '{n}00M', ja: '{n} 億' },
  'stock.unit.tenThousand': { 'zh-CN': '{n} 万', en: '{n}0K', ja: '{n} 万' },

  // 股票市场预览模式文案（api/stockMarket.ts）
  'stock.preview.notFound': {
    'zh-CN': '预览数据中没有股票 {code}',
    en: 'Stock {code} not found in preview data',
    ja: 'プレビューデータに銘柄 {code} が見つかりません',
  },
  'stock.preview.refreshNotice': {
    'zh-CN': '浏览器预览模式不抓取行情，仅展示内置样例。',
    en: 'Browser preview mode does not fetch quotes; showing built-in sample data.',
    ja: 'ブラウザプレビューでは相場データを取得せず、内蔵サンプルのみ表示します。',
  },
}

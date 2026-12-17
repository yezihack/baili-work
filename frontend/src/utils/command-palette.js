/**
 * 全局命令面板（Ctrl+K）的纯过滤与排序逻辑。
 * 支持中英日三语子串、分组名、viewKey 与常用英文/拼音别名检索，优先命中标题与已开标签。
 */

const VIEW_ALIASES = {
  home: 'dashboard overview yibiaopan 首页 概览 仪表盘 ダッシュボード ホーム',
  todo: 'task kanban board renwu 待办 任务 看板 タスク カンバン',
  'todo-checkin': 'habit checkin daka 习惯 打卡 チェックイン 習慣',
  'todo-countdown': 'countdown daojishi shengri jinianri richeng daoshuri 倒计时 倒数日 生日 纪念日 日程 农历 birthday anniversary schedule カウントダウン 誕生日 記念日',
  'todo-calendar': 'calendar rili 月历 日历 カレンダー',
  'todo-stats': 'stats analytics tongji 统计 統計 分析',
  'todo-game': 'cultivation realm game xiuxing 修行 灵石 修为 境界 徽章 霊石 バッジ',
  'health-overview': 'health rest eye water posture jiankang 护眼 喝水 久坐 休息 健康管理 ヘルスケア 休憩',
  'health-stats': 'health stats analytics jiankang tongji 健康 统计 趋势 ヘルス統計',
  'health-settings': 'health settings lock sound jiankang shezhi 健康 设置 锁屏 提示音 ヘルス設定',
  'invest-ledger': 'investment portfolio ledger chicang 投资 持仓 基金 收益 保有資産 投資管理',
  'invest-market': 'stock market ashare gupiao 股票 市场 行情 株式市場',
  'trend-daily': 'github trend daily jinri 日榜 今日榜 デイリー',
  'trend-weekly': 'github trend weekly zhoubang 周榜 ウィークリー',
  'trend-monthly': 'github trend monthly yuebang 月榜 マンスリー',
  'trend-yearly': 'github trend yearly nianbang 年榜 年間',
  'trend-live-mentions': 'mentions live shishi 实时提及 リアルタイム',
  'trend-github-trending': 'trending github 趋势 历史榜 开源榜单 トレンド',
  'trend-atlas': 'atlas constellation xingtu 星图 仓库星図 星図',
  'trend-favorites': 'favorites bookmark shoucang 收藏 お気に入り',
  'music-discover': 'music discover faxian 发现音乐 音楽 発見',
  'music-player': 'music player lyrics bofang 播放 歌词 プレーヤー 歌詞',
  'music-search': 'music search sousuo 搜歌 搜索 検索',
  'music-playlists': 'music playlist gedan 歌单 プレイリスト',
  'music-liked': 'music liked xihuan 红心 喜欢 我喜欢的音乐 我的喜欢 お気に入りの曲',
  notes: 'notes markdown biji 笔记 文档 ノート',
  'notes-trash': 'trash recycle huishouzhan 回收站 ゴミ箱',
  'ainews-feed': 'ai news feed aihot zixun 资讯 新闻 动态 最新記事 AIニュース',
  'ainews-hot': 'ai news hot redian 热点 事件 综述 注目の話題',
  'ainews-reports': 'ai news report daily weekly monthly jianbao 简报 日报 周报 月报 定期レポート',
  'ainews-resets': 'ai news reset quota codex claude antigravity grok chongzhi 额度 重置 クォータリセット',
  'system-ports': 'ports listen duankou 端口 ポート',
  'system-gpu': 'gpu vram monitor xianka 显存 显卡 GPUモニター',
  'system-processes': 'process cpu memory jincheng 进程 内存 プロセス メモリ',
  'system-traffic': 'traffic network bandwidth net liuliang wangluo 流量 网速 带宽 上传 下载 ネットワーク 通信量',
  settings: 'settings config preferences language shezhi 设置 语言 密钥 模块 基本設定 言語',
  about: 'about version guanyu 关于 版本 免责 声明 协议 许可 版权 disclaimer license notice このアプリについて',
}

export function aliasesForView(viewKey) {
  return VIEW_ALIASES[viewKey] || ''
}

export function rankCommandItems(items, rawQuery) {
  const query = String(rawQuery || '').trim().toLowerCase()
  if (!query) return items.slice()
  const tokens = query.split(/\s+/).filter(Boolean)

  const scored = []
  for (const item of items) {
    const title = String(item.title || '').toLowerCase()
    const subtitle = String(item.subtitle || '').toLowerCase()
    const group = String(item.group || '').toLowerCase()
    const keywords = String(item.keywords || '').toLowerCase()
    const haystack = `${title} ${subtitle} ${group} ${keywords}`

    let allMatch = true
    let score = 0
    for (const tok of tokens) {
      if (!haystack.includes(tok)) {
        allMatch = false
        break
      }
      if (title === tok) score += 120
      else if (title.startsWith(tok)) score += 80
      else if (title.includes(tok)) score += 50
      else if (group.includes(tok)) score += 30
      else if (keywords.includes(tok)) score += 20
      else score += 10
    }
    if (!allMatch) continue
    if (item.isOpen) score += 12
    if (item.priority) score += item.priority
    scored.push({ item, score })
  }

  return scored
    .toSorted((a, b) => b.score - a.score || a.item.title.localeCompare(b.item.title, 'zh-CN'))
    .map((entry) => entry.item)
}

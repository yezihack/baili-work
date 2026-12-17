/**
 * 全局命令面板（Ctrl+K）的纯过滤与排序逻辑。
 * 支持中英文子串、分组名、viewKey 与常用英文/拼音别名检索，优先命中标题与已开标签。
 */

const VIEW_ALIASES = {
  home: 'dashboard overview yibiaopan 首页 概览',
  todo: 'task kanban board renwu 待办 看板',
  'todo-checkin': 'habit checkin daka 习惯',
  'todo-calendar': 'calendar rili 月历',
  'todo-stats': 'stats analytics tongji 统计',
  'todo-game': 'cultivation realm game xiuxing 灵石 修为 境界 徽章',
  'invest-ledger': 'investment portfolio ledger chicang 持仓 基金 收益',
  'invest-market': 'stock market ashare gupiao 股票 市场 行情',
  'trend-daily': 'github trend daily jinri 日榜',
  'trend-weekly': 'github trend weekly zhoubang 周榜',
  'trend-monthly': 'github trend monthly yuebang 月榜',
  'trend-yearly': 'github trend yearly nianbang 年榜',
  'trend-live-mentions': 'mentions live shishi 实时提及',
  'trend-github-trending': 'trending github 趋势 历史榜 开源榜单',
  'trend-atlas': 'atlas constellation xingtu 星图',
  'trend-favorites': 'favorites bookmark shoucang 收藏',
  'music-discover': 'music discover faxian 发现音乐',
  'music-player': 'music player lyrics bofang 歌词',
  'music-search': 'music search sousuo 搜歌',
  'music-playlists': 'music playlist gedan 歌单',
  'music-liked': 'music liked xihuan 红心 我喜欢的音乐 我的喜欢',
  notes: 'notes markdown biji 笔记 文档',
  'notes-trash': 'trash recycle huishouzhan 回收站',
  'ainews-feed': 'ai news feed aihot zixun 资讯 新闻 动态',
  'ainews-hot': 'ai news hot redian 热点 事件 综述',
  'ainews-reports': 'ai news report daily weekly monthly jianbao 简报 日报 周报 月报',
  'ainews-resets': 'ai news reset quota codex claude antigravity grok chongzhi 额度 重置',
  'system-ports': 'ports listen duankou 端口',
  'system-gpu': 'gpu vram monitor xianka 显存 显卡',
  'system-processes': 'process cpu memory jincheng 进程 内存',
  'system-traffic': 'traffic network bandwidth net liuliang wangluo 流量 网速 带宽 上传 下载',
  settings: 'settings config preferences shezhi 设置 密钥 模块',
  about: 'about version guanyu 关于 版本 免责 声明 协议 许可 版权 disclaimer license notice',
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

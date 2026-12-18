import { defineConfig } from 'vitepress'

function normalizeBase(raw?: string): string {
  if (!raw || raw === '/') return '/'
  const withLead = raw.startsWith('/') ? raw : `/${raw}`
  return withLead.endsWith('/') ? withLead : `${withLead}/`
}

const base = normalizeBase(process.env.DOCS_BASE ?? '/baili-work/')

/** 单个语言所需的全部界面文案；各语言链接由 prefix 统一生成，避免结构漂移。 */
interface LocaleDict {
  label: string
  lang: string
  title: string
  description: string
  siteTitle: string
  navQuickStart: string
  navFeatures: string
  navShortcuts: string
  navData: string
  navDownload: string
  grpStart: string
  grpModules: string
  grpData: string
  itGettingStarted: string
  itShortcuts: string
  itDashboard: string
  itTodo: string
  itNotes: string
  itAiNews: string
  itGithubTrends: string
  itInvestment: string
  itHealth: string
  itMusic: string
  itSystemTools: string
  itSystemManagement: string
  itDataPrivacy: string
  itFaq: string
  searchButton: string
  searchButtonAria: string
  searchNoResults: string
  searchReset: string
  searchSelect: string
  searchNavigate: string
  searchClose: string
  outlineLabel: string
  docPrev: string
  docNext: string
  lastUpdatedText: string
  darkModeLabel: string
  lightModeTitle: string
  darkModeTitle: string
  sidebarMenu: string
  returnToTop: string
  editLinkText: string
  footerMessage: string
  footerCopyright: string
}

const zh: LocaleDict = {
  label: '简体中文',
  lang: 'zh-CN',
  title: '百里觅码工作台',
  description:
    '百里觅码工作台（Bailiwork）官方使用手册 —— 本地优先的全栈桌面工作台，覆盖 AI 新闻、GitHub 榜单、TODO 与修行、Markdown 笔记、投资管理与股票投研、健康管理与强制休息、音乐投屏、流量监听与系统监控。',
  siteTitle: '百里觅码工作台',
  navQuickStart: '快速上手',
  navFeatures: '核心功能',
  navShortcuts: '命令与快捷键',
  navData: '数据与排障',
  navDownload: '下载发布版',
  grpStart: '起步与全局效率',
  grpModules: '核心功能模块',
  grpData: '数据、配置与排障',
  itGettingStarted: '安装与快速上手',
  itShortcuts: '全局命令面板与快捷键',
  itDashboard: '首页仪表盘',
  itTodo: 'TODO 与修行体系',
  itNotes: 'Markdown 笔记',
  itAiNews: 'AI 新闻与额度重置',
  itGithubTrends: 'GitHub 榜单（TrendShift）',
  itInvestment: '投资管理与股票市场',
  itHealth: '健康管理与强制休息',
  itMusic: '音乐模块与 DLNA 投屏',
  itSystemTools: '系统工具与流量监控',
  itSystemManagement: '系统管理、备份与关于',
  itDataPrivacy: '本地数据目录与隐私安全',
  itFaq: '常见问题与排障指南',
  searchButton: '搜索手册',
  searchButtonAria: '搜索使用手册',
  searchNoResults: '未找到相关内容',
  searchReset: '清空搜索条件',
  searchSelect: '选择',
  searchNavigate: '切换',
  searchClose: '关闭',
  outlineLabel: '本页目录',
  docPrev: '上一篇',
  docNext: '下一篇',
  lastUpdatedText: '最近更新',
  darkModeLabel: '外观切换',
  lightModeTitle: '切换到亮色模式',
  darkModeTitle: '切换到暗色模式',
  sidebarMenu: '菜单',
  returnToTop: '回到顶部',
  editLinkText: '在 GitHub 上改进此页',
  footerMessage: '基于 Apache-2.0 许可开源 · 本地优先，个人数据仅存本机',
  footerCopyright: 'Copyright © 2026 百里觅码 (yezihack) · 百里觅码工作台（Bailiwork）',
}

const en: LocaleDict = {
  label: 'English',
  lang: 'en',
  title: 'Baili Workbench Manual',
  description:
    'Official user manual for Baili Workbench — a local-first, full-stack desktop workbench covering AI news, GitHub trends, TODO & cultivation, Markdown notes, investing & stock research, health management & forced breaks, music casting, traffic monitoring and system monitoring.',
  siteTitle: 'Baili Workbench',
  navQuickStart: 'Getting Started',
  navFeatures: 'Features',
  navShortcuts: 'Shortcuts & Commands',
  navData: 'Data & Troubleshooting',
  navDownload: 'Download',
  grpStart: 'Getting Started & Global Efficiency',
  grpModules: 'Core Feature Modules',
  grpData: 'Data, Settings & Troubleshooting',
  itGettingStarted: 'Installation & Quick Start',
  itShortcuts: 'Command Palette & Shortcuts',
  itDashboard: 'Home Dashboard',
  itTodo: 'TODO & Cultivation',
  itNotes: 'Markdown Notes',
  itAiNews: 'AI News & Quota Resets',
  itGithubTrends: 'GitHub Trends (TrendShift)',
  itInvestment: 'Investing & Stock Market',
  itHealth: 'Health Management & Forced Breaks',
  itMusic: 'Music & DLNA Casting',
  itSystemTools: 'System Tools & Traffic Monitor',
  itSystemManagement: 'System Management, Backup & About',
  itDataPrivacy: 'Local Data & Privacy',
  itFaq: 'FAQ & Troubleshooting',
  searchButton: 'Search manual',
  searchButtonAria: 'Search the user manual',
  searchNoResults: 'No results found',
  searchReset: 'Clear search',
  searchSelect: 'Select',
  searchNavigate: 'Navigate',
  searchClose: 'Close',
  outlineLabel: 'On this page',
  docPrev: 'Previous',
  docNext: 'Next',
  lastUpdatedText: 'Last updated',
  darkModeLabel: 'Appearance',
  lightModeTitle: 'Switch to light mode',
  darkModeTitle: 'Switch to dark mode',
  sidebarMenu: 'Menu',
  returnToTop: 'Back to top',
  editLinkText: 'Edit this page on GitHub',
  footerMessage: 'Open source under Apache-2.0 · Local-first, personal data stays on your device',
  footerCopyright: 'Copyright © 2026 Baili (yezihack) · Baili Workbench',
}

const ja: LocaleDict = {
  label: '日本語',
  lang: 'ja',
  title: '百里ワークベンチ 使用マニュアル',
  description:
    '百里ワークベンチ（Bailiwork）公式使用マニュアル。ローカルファーストのデスクトップワークベンチで、AIニュース、GitHubランキング、TODOと修練、Markdownノート、投資管理と株分析、健康管理と強制休憩、音楽キャスト、通信量・システム監視をまとめて管理できます。個人データはすべて本機に保存されます。',
  siteTitle: '百里ワークベンチ',
  navQuickStart: 'はじめに',
  navFeatures: '主な機能',
  navShortcuts: 'ショートカットとコマンド',
  navData: 'データとトラブルシューティング',
  navDownload: 'ダウンロード',
  grpStart: '導入と全体操作',
  grpModules: '主要機能モジュール',
  grpData: 'データ・設定・トラブルシューティング',
  itGettingStarted: 'インストールとクイックスタート',
  itShortcuts: 'コマンドパレットとショートカット',
  itDashboard: 'ホームダッシュボード',
  itTodo: 'TODOと修練システム',
  itNotes: 'Markdownノート',
  itAiNews: 'AIニュースとクォータリセット',
  itGithubTrends: 'GitHubランキング（TrendShift）',
  itInvestment: '投資管理と株式市場',
  itHealth: '健康管理と強制休憩',
  itMusic: '音楽モジュールとDLNAキャスト',
  itSystemTools: 'システムツールと通信量監視',
  itSystemManagement: 'システム管理・バックアップ・概要',
  itDataPrivacy: 'ローカルデータとプライバシー',
  itFaq: 'よくある質問とトラブルシューティング',
  searchButton: 'マニュアルを検索',
  searchButtonAria: '使用マニュアルを検索',
  searchNoResults: '結果が見つかりません',
  searchReset: '検索条件をクリア',
  searchSelect: '選択',
  searchNavigate: '移動',
  searchClose: '閉じる',
  outlineLabel: 'このページの内容',
  docPrev: '前へ',
  docNext: '次へ',
  lastUpdatedText: '最終更新',
  darkModeLabel: '外観',
  lightModeTitle: 'ライトモードに切り替え',
  darkModeTitle: 'ダークモードに切り替え',
  sidebarMenu: 'メニュー',
  returnToTop: 'トップへ戻る',
  editLinkText: 'GitHubでこのページを編集',
  footerMessage:
    'Apache-2.0ライセンスでオープンソース · ローカルファースト、個人データは本機にのみ保存',
  footerCopyright: 'Copyright © 2026 百里 (yezihack) · 百里ワークベンチ（Bailiwork）',
}

function buildThemeConfig(prefix: string, d: LocaleDict) {
  const link = (path: string) => `${prefix}${path}`
  return {
    logo: '/logo.svg',
    siteTitle: d.siteTitle,

    nav: [
      { text: d.navQuickStart, link: link('/guide/getting-started') },
      { text: d.navFeatures, link: link('/modules/dashboard') },
      { text: d.navShortcuts, link: link('/guide/shortcuts-and-command-palette') },
      { text: d.navData, link: link('/reference/data-and-privacy') },
      {
        text: d.navDownload,
        link: 'https://github.com/yezihack/baili-work/releases',
      },
    ],

    sidebar: [
      {
        text: d.grpStart,
        collapsed: false,
        items: [
          { text: d.itGettingStarted, link: link('/guide/getting-started') },
          { text: d.itShortcuts, link: link('/guide/shortcuts-and-command-palette') },
        ],
      },
      {
        text: d.grpModules,
        collapsed: false,
        items: [
          { text: d.itDashboard, link: link('/modules/dashboard') },
          { text: d.itTodo, link: link('/modules/todo') },
          { text: d.itNotes, link: link('/modules/notes') },
          { text: d.itAiNews, link: link('/modules/ai-news') },
          { text: d.itGithubTrends, link: link('/modules/github-trends') },
          { text: d.itInvestment, link: link('/modules/investment') },
          { text: d.itHealth, link: link('/modules/health') },
          { text: d.itMusic, link: link('/modules/music') },
          { text: d.itSystemTools, link: link('/modules/system-tools') },
          { text: d.itSystemManagement, link: link('/modules/system-management') },
        ],
      },
      {
        text: d.grpData,
        collapsed: false,
        items: [
          { text: d.itDataPrivacy, link: link('/reference/data-and-privacy') },
          { text: d.itFaq, link: link('/reference/faq') },
        ],
      },
    ],

    search: {
      provider: 'local' as const,
      options: {
        translations: {
          button: {
            buttonText: d.searchButton,
            buttonAriaLabel: d.searchButtonAria,
          },
          modal: {
            noResultsText: d.searchNoResults,
            resetButtonTitle: d.searchReset,
            footer: {
              selectText: d.searchSelect,
              navigateText: d.searchNavigate,
              closeText: d.searchClose,
            },
          },
        },
      },
    },

    outline: {
      level: [2, 3] as [number, number],
      label: d.outlineLabel,
    },

    docFooter: {
      prev: d.docPrev,
      next: d.docNext,
    },

    lastUpdated: {
      text: d.lastUpdatedText,
    },

    darkModeSwitchLabel: d.darkModeLabel,
    lightModeSwitchTitle: d.lightModeTitle,
    darkModeSwitchTitle: d.darkModeTitle,
    sidebarMenuLabel: d.sidebarMenu,
    returnToTopLabel: d.returnToTop,

    socialLinks: [{ icon: 'github' as const, link: 'https://github.com/yezihack/baili-work' }],

    editLink: {
      pattern: 'https://github.com/yezihack/baili-work/edit/main/manual/:path',
      text: d.editLinkText,
    },

    footer: {
      message: d.footerMessage,
      copyright: d.footerCopyright,
    },
  }
}

function localeEntry(d: LocaleDict, prefix: string) {
  return {
    label: d.label,
    lang: d.lang,
    title: d.title,
    description: d.description,
    themeConfig: buildThemeConfig(prefix, d),
  }
}

export default defineConfig({
  base,
  cleanUrls: true,
  lastUpdated: true,

  head: [
    ['link', { rel: 'icon', type: 'image/svg+xml', href: `${base}logo.svg` }],
    ['meta', { name: 'theme-color', content: '#d97706' }],
  ],

  // 中文保留在站点根路径；英文与日文位于 /en/、/ja/。
  // VitePress 据此自动生成导航栏语言切换下拉框。
  locales: {
    root: localeEntry(zh, ''),
    en: localeEntry(en, '/en'),
    ja: localeEntry(ja, '/ja'),
  },
})

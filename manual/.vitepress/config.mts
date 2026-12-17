import { defineConfig } from 'vitepress'

function normalizeBase(raw?: string): string {
  if (!raw || raw === '/') return '/'
  const withLead = raw.startsWith('/') ? raw : `/${raw}`
  return withLead.endsWith('/') ? withLead : `${withLead}/`
}

const base = normalizeBase(process.env.DOCS_BASE ?? '/baili-work/')

export default defineConfig({
  base,
  lang: 'zh-CN',
  title: '百里觅码工作台',
  description: '百里觅码工作台（Bailiwork）官方使用手册 —— 本地优先的全栈桌面工作台，覆盖 AI 新闻、GitHub 榜单、TODO 与修行、Markdown 笔记、投资管理与股票投研、健康管理与强制休息、音乐投屏、流量监听与系统监控。',
  cleanUrls: true,
  lastUpdated: true,

  head: [
    ['link', { rel: 'icon', type: 'image/svg+xml', href: `${base}logo.svg` }],
    ['meta', { name: 'theme-color', content: '#d97706' }],
  ],

  themeConfig: {
    logo: '/logo.svg',
    siteTitle: '百里觅码工作台',

    nav: [
      { text: '快速上手', link: '/guide/getting-started' },
      { text: '核心功能', link: '/modules/dashboard' },
      { text: '命令与快捷键', link: '/guide/shortcuts-and-command-palette' },
      { text: '数据与排障', link: '/reference/data-and-privacy' },
      {
        text: '下载发布版',
        link: 'https://github.com/yezihack/baili-work/releases',
      },
    ],

    sidebar: [
      {
        text: '起步与全局效率',
        collapsed: false,
        items: [
          { text: '安装与快速上手', link: '/guide/getting-started' },
          { text: '全局命令面板与快捷键', link: '/guide/shortcuts-and-command-palette' },
        ],
      },
      {
        text: '核心功能模块',
        collapsed: false,
        items: [
          { text: '首页仪表盘', link: '/modules/dashboard' },
          { text: 'TODO 与修行体系', link: '/modules/todo' },
          { text: 'Markdown 笔记', link: '/modules/notes' },
          { text: 'AI 新闻与额度重置', link: '/modules/ai-news' },
          { text: 'GitHub 榜单（TrendShift）', link: '/modules/github-trends' },
          { text: '投资管理与股票市场', link: '/modules/investment' },
          { text: '健康管理与强制休息', link: '/modules/health' },
          { text: '音乐模块与 DLNA 投屏', link: '/modules/music' },
          { text: '系统工具与流量监控', link: '/modules/system-tools' },
          { text: '系统管理、备份与关于', link: '/modules/system-management' },
        ],
      },
      {
        text: '数据、配置与排障',
        collapsed: false,
        items: [
          { text: '本地数据目录与隐私安全', link: '/reference/data-and-privacy' },
          { text: '常见问题与排障指南', link: '/reference/faq' },
        ],
      },
    ],

    search: {
      provider: 'local',
      options: {
        translations: {
          button: {
            buttonText: '搜索手册',
            buttonAriaLabel: '搜索使用手册',
          },
          modal: {
            noResultsText: '未找到相关内容',
            resetButtonTitle: '清空搜索条件',
            footer: {
              selectText: '选择',
              navigateText: '切换',
              closeText: '关闭',
            },
          },
        },
      },
    },

    outline: {
      level: [2, 3],
      label: '本页目录',
    },

    docFooter: {
      prev: '上一篇',
      next: '下一篇',
    },

    lastUpdated: {
      text: '最近更新',
    },

    darkModeSwitchLabel: '外观切换',
    lightModeSwitchTitle: '切换到亮色模式',
    darkModeSwitchTitle: '切换到暗色模式',
    sidebarMenuLabel: '菜单',
    returnToTopLabel: '回到顶部',

    socialLinks: [
      { icon: 'github', link: 'https://github.com/yezihack/baili-work' },
    ],

    editLink: {
      pattern: 'https://github.com/yezihack/baili-work/edit/main/manual/:path',
      text: '在 GitHub 上改进此页',
    },

    footer: {
      message: '基于 Apache-2.0 许可开源 · 本地优先，个人数据仅存本机',
      copyright: 'Copyright © 2026 百里觅码 (yezihack) · 百里觅码工作台（Bailiwork）',
    },
  },
})

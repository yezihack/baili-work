/**
 * 浏览器预览降级数据。
 *
 * 仅在「未运行在 Wails 运行时中」时使用（例如直接在浏览器里执行 npm run dev
 * 调试界面样式）。真正运行时一律以 Go 侧 internal/navigation 返回的导航树为准，
 * 本文件不参与正常业务流程。
 */
import type { Bootstrap, MenuNode } from '@/types/workbench'

export const PREVIEW_MENU: MenuNode[] = [
  {
    id: 'group.overview',
    label: '概览',
    icon: 'Odometer',
    kind: 'group',
    children: [
      {
        id: 'page.home',
        label: '工作台首页',
        icon: 'HomeFilled',
        kind: 'page',
        viewKey: 'home',
        description: '欢迎页，展示应用信息与框架能力概览。',
      },
      {
        id: 'page.status',
        label: '运行状态',
        icon: 'Monitor',
        kind: 'page',
        viewKey: 'status',
        description: '运行状态面板占位页。',
      },
    ],
  },
  {
    id: 'group.demo',
    label: '扩展示例',
    icon: 'Grid',
    kind: 'group',
    children: [
      {
        id: 'page.demo',
        label: '功能占位',
        icon: 'MagicStick',
        kind: 'page',
        viewKey: 'demo',
        description: '演示「新增页面只需注册一个视图组件」。',
      },
      {
        id: 'page.blank',
        label: '空白页',
        icon: 'Document',
        kind: 'page',
        viewKey: 'blank',
        description: '空白页占位。',
      },
    ],
  },
  {
    id: 'group.tools',
    label: '系统工具',
    icon: 'Tools',
    kind: 'group',
    children: [
      {
        id: 'page.tool.ports',
        label: '端口查看',
        icon: 'Connection',
        kind: 'page',
        viewKey: 'system-ports',
        description: '列出本机所有处于监听状态的 TCP/UDP 端口。',
      },
      {
        id: 'page.tool.gpu',
        label: 'GPU 监控',
        icon: 'Cpu',
        kind: 'page',
        viewKey: 'system-gpu',
        description: '实时查看显卡使用率、显存、功耗温度曲线与进程占用。',
      },
    ],
  },
  {
    id: 'group.system',
    label: '系统管理',
    icon: 'Setting',
    kind: 'group',
    children: [
      {
        id: 'page.settings',
        label: '基础设置',
        icon: 'Tools',
        kind: 'page',
        viewKey: 'settings',
        description: '配置项编辑占位页。',
      },
      {
        id: 'page.about',
        label: '关于',
        icon: 'InfoFilled',
        kind: 'page',
        viewKey: 'about',
        description: '应用版本与构建信息。',
      },
    ],
  },
]

export const PREVIEW_BOOTSTRAP: Bootstrap = {
  runtime: {
    appName: 'workbench',
    appTitle: '百里觅码工作台',
    version: 'preview',
    commit: 'browser',
    go: '-',
    platform: 'browser',
    debug: true,
  },
  preferences: {
    sidebarWidth: 248,
    sidebarCollapsed: false,
    homeViewKey: 'home',
  },
  menu: PREVIEW_MENU,
}

/**
 * 与 Go 侧 internal/ 领域模型对应的类型定义。
 * 结构调整时需同步更新此处与 Go 结构体的 json tag。
 */

/** 导航节点类型 */
export type NodeKind = 'group' | 'page'

/** 导航树节点（对应 internal/navigation.Node） */
export interface MenuNode {
  id: string
  label: string
  icon?: string
  kind: NodeKind
  viewKey?: string
  badge?: string
  disabled?: boolean
  description?: string
  children?: MenuNode[]
}

/** 页面描述（对应 internal/navigation.PageDescriptor） */
export interface PageDescriptor {
  id: string
  label: string
  icon?: string
  viewKey: string
  groupLabel?: string
  description?: string
}

/** 应用运行信息（对应 internal/app.RuntimeInfo） */
export interface RuntimeInfo {
  appName: string
  appTitle: string
  version: string
  commit: string
  go: string
  platform: string
  debug: boolean
}

/** 「关于」页可定位的路径类型（对应 internal/app.OpenAppPath 的白名单） */
export type AppPathKey = 'database' | 'log' | 'config' | 'executable'

/** 「关于」页应用信息（对应 internal/app.AppInfo） */
export interface AppInfo {
  appName: string
  appTitle: string
  version: string
  commit: string
  buildTime: string
  goVersion: string
  /** 操作系统版本，例如 "Windows 11 专业版 24H2 (26100.2314)" */
  osVersion: string
  /** 处理器架构，例如 "amd64" */
  arch: string
  debug: boolean
  /** 当前运行的二进制绝对路径 */
  executablePath: string
  /** 工作台库（业务数据 + 榜单数据）绝对路径 */
  databasePath: string
  /** 运行日志文件绝对路径 */
  logPath: string
  /** 实际加载的配置文件；空串表示全部使用内置默认值 */
  configPath: string
}

/** 界面偏好（对应 internal/app.UIPreferences） */
export interface UIPreferences {
  sidebarWidth: number
  sidebarCollapsed: boolean
  homeViewKey: string
  /** 主题模式：'dark' | 'light' | 'auto'（旧值 system 由后端映射为 auto） */
  theme: string
}

/** 启动引导数据（对应 internal/app.Bootstrap） */
export interface Bootstrap {
  runtime: RuntimeInfo
  preferences: UIPreferences
  menu: MenuNode[]
}

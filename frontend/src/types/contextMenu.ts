/** 右键菜单项定义（选项卡栏、导航树等通用） */
export interface ContextMenuItem {
  /** 唯一键，选中时回传给调用方 */
  key: string
  label: string
  /** Element Plus 图标组件名 */
  icon?: string
  /** 快捷键提示文案 */
  shortcut?: string
  disabled?: boolean
  /** 是否在上方显示分割线 */
  divided?: boolean
  /** 危险操作（红色） */
  danger?: boolean
}

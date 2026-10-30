/**
 * 选项卡（工作区）数据结构。
 * 一个选项卡对应导航树中的一个页面节点。
 */
export interface TabItem {
  /** 唯一键，默认取 viewKey */
  key: string
  /** 选项卡标题 */
  title: string
  /** 图标组件名（Element Plus 图标） */
  icon?: string
  /** 前端视图注册键 */
  viewKey: string
  /** 是否可关闭（首页等固定页不可关闭） */
  closable: boolean
  /** 是否固定（固定页始终排在最左侧，且不参与批量关闭） */
  pinned: boolean
  /** 所属分组名称，用于悬浮提示 */
  groupLabel?: string
  /** 页面说明文案 */
  description?: string
}

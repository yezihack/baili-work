/**
 * 工作台外部固定链接（文档、源码仓库与反馈入口）。
 *
 * 集中在一处维护，供关于页、状态栏、全局命令面板复用，
 * 避免仓库或 GitHub Pages 地址改动时漏改某处。
 */
import type { SupportedLocale } from './locale'

export const WORKBENCH_MANUAL_URL = 'https://yezihack.github.io/baili-work/'

/**
 * 按界面语言返回手册地址：中文位于站点根，英文/日文分别位于 /en/、/ja/。
 * 手册内部仍可通过导航栏语言下拉框自由切换。
 */
export function getManualUrl(locale?: SupportedLocale): string {
  const segment = locale === 'en' ? 'en/' : locale === 'ja' ? 'ja/' : ''
  return `${WORKBENCH_MANUAL_URL}${segment}`
}
export const WORKBENCH_REPO_URL = 'https://github.com/yezihack/baili-work'
export const WORKBENCH_ISSUES_URL = 'https://github.com/yezihack/baili-work/issues'

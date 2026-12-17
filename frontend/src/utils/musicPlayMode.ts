/**
 * 播放模式的展示元数据：图标、文案与提示。
 *
 * 单一映射供状态栏播放条与播放页共用，避免两处各写一套图标/文案而漂移。
 * 模式取值本身定义在 types/music.ts（PlayMode），这里只负责「怎么呈现」。
 */
import type { Component } from 'vue'
import { MagicStick, Refresh, RefreshRight, Sort } from '@element-plus/icons-vue'

import { t } from '@/i18n'
import type { PlayMode } from '@/types/music'

export interface PlayModeMeta {
  value: PlayMode
  /** 简短名称，用于按钮 aria-label 与提示标题 */
  label: string
  /** 一句话说明该模式的行为，用于 tooltip */
  hint: string
  icon: Component
}

interface PlayModeDef {
  value: PlayMode
  labelKey: string
  hintKey: string
  icon: Component
}

const MODE_DEFS: PlayModeDef[] = [
  {
    value: 'sequence',
    labelKey: 'music.mode.sequence',
    hintKey: 'music.mode.sequenceHint',
    icon: Sort,
  },
  {
    value: 'repeat-all',
    labelKey: 'music.mode.repeatAll',
    hintKey: 'music.mode.repeatAllHint',
    icon: RefreshRight,
  },
  {
    value: 'shuffle',
    labelKey: 'music.mode.shuffle',
    hintKey: 'music.mode.shuffleHint',
    icon: MagicStick,
  },
  {
    value: 'repeat-one',
    labelKey: 'music.mode.repeatOne',
    hintKey: 'music.mode.repeatOneHint',
    icon: Refresh,
  },
]

export const PLAY_MODES: PlayModeMeta[] = MODE_DEFS.map((def) => ({
  value: def.value,
  icon: def.icon,
  get label(): string {
    return t(def.labelKey)
  },
  get hint(): string {
    return t(def.hintKey)
  },
}))

/** 按模式取展示元数据（实时响应当前语言）；未知取值回退到顺序播放，界面不会出现空图标。 */
export function playModeMeta(mode: PlayMode): PlayModeMeta {
  const def = MODE_DEFS.find((m) => m.value === mode) ?? MODE_DEFS[0]
  return {
    value: def.value,
    label: t(def.labelKey),
    hint: t(def.hintKey),
    icon: def.icon,
  }
}

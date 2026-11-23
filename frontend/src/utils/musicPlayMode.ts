/**
 * 播放模式的展示元数据：图标、文案与提示。
 *
 * 单一映射供状态栏播放条与播放页共用，避免两处各写一套图标/文案而漂移。
 * 模式取值本身定义在 types/music.ts（PlayMode），这里只负责「怎么呈现」。
 */
import type { Component } from 'vue'
import { MagicStick, Refresh, RefreshRight, Sort } from '@element-plus/icons-vue'

import type { PlayMode } from '@/types/music'

export interface PlayModeMeta {
  value: PlayMode
  /** 简短名称，用于按钮 aria-label 与提示标题 */
  label: string
  /** 一句话说明该模式的行为，用于 tooltip */
  hint: string
  icon: Component
}

export const PLAY_MODES: PlayModeMeta[] = [
  {
    value: 'sequence',
    label: '顺序播放',
    hint: '按队列顺序依次播放，播完最后一首停止',
    icon: Sort,
  },
  {
    value: 'repeat-all',
    label: '循环播放',
    hint: '按队列顺序循环，播完最后一首后从第一首重新开始',
    icon: RefreshRight,
  },
  {
    value: 'shuffle',
    label: '随机播放',
    hint: '随机挑选队列中的曲目，「上一首」回到真正听过的曲目',
    icon: MagicStick,
  },
  {
    value: 'repeat-one',
    label: '单曲循环',
    hint: '重复播放当前曲目，手动切歌仍然有效',
    icon: Refresh,
  },
]

/** 按模式取展示元数据；未知取值回退到顺序播放，界面不会出现空图标。 */
export function playModeMeta(mode: PlayMode): PlayModeMeta {
  return PLAY_MODES.find((m) => m.value === mode) ?? PLAY_MODES[0]
}

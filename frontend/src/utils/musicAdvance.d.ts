/**
 * 播放模式推进规则：选出播完当前曲目后的下一首索引。
 * -1 表示没有下一首（空队列 / 顺序播放已到队尾）。
 */
export declare function pickNextIndexForMode(
  mode: 'sequence' | 'repeat-all' | 'shuffle' | 'repeat-one',
  currentIndex: number,
  total: number,
  random?: () => number,
): number

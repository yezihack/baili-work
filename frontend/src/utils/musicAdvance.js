/**
 * 播放模式推进规则的纯函数（与 Pinia store 解耦，便于 node:test 直接断言）。
 *
 * 口径：一首曲目播完后「下一首选谁」只由播放模式、当前曲目在会话列表中的位置和
 * 会话长度决定；不修改队列内容，也不触碰音频元素。随机模式通过注入 random 便于测试。
 */

/**
 * 选出播完当前曲目后的下一首索引。
 *
 * @param {'sequence'|'repeat-all'|'shuffle'|'repeat-one'} mode 播放模式
 * @param {number} currentIndex 当前曲目在会话列表中的位置；-1 表示不在列表内
 * @param {number} total 会话曲目数
 * @param {() => number} [random] 随机源，默认 Math.random（仅 shuffle 使用）
 * @returns {number} 下一首索引；-1 表示没有下一首（空队列 / 顺序播放已到队尾）
 */
export function pickNextIndexForMode(mode, currentIndex, total, random = Math.random) {
  if (!Number.isInteger(total) || total <= 0) return -1

  // 随机：只有一首时只能重播自身（否则会走到队尾停止并误报「都无法播放」）。
  if (mode === 'shuffle' && total === 1) return 0

  // 随机：队列内随机挑一首，尽量避开当前曲目。
  if (mode === 'shuffle' && total > 1) {
    let index = Math.floor(random() * total)
    for (let attempt = 0; attempt < 8 && index === currentIndex; attempt++) {
      index = Math.floor(random() * total)
    }
    if (index === currentIndex) index = (index + 1) % total
    return index
  }

  // 循环播放：到队尾回到第一首；单曲队列则重播自身。
  // currentIndex 为 -1（当前曲目不在会话列表）时 (-1 + 1) % total 正好落到 0。
  if (mode === 'repeat-all') return (currentIndex + 1) % total

  // 顺序播放 / 单曲循环：按会话顺序前进；单曲循环的重播在 onEnded 里单独处理，
  // 手动点「下一首」仍按序推进。到队尾返回 -1 表示停止。
  return currentIndex >= 0 && currentIndex < total - 1 ? currentIndex + 1 : -1
}

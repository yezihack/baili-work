/**
 * 点击曲目入队的纯函数规则（与 Pinia store 解耦，便于 node:test 直接断言）。
 *
 * 口径：从曲库（搜索 / 发现 / 歌单详情 / 我喜欢的音乐）点击一首曲目时，
 * 定位「当前正在播放的曲目」在队列中的位置，把新曲目插到它后面；
 * 当前曲目不在队列（含空队列）则追加到末尾；曲目已在队列则不重复插入。
 *
 * 返回新数组、不修改入参——调用方据此替换 queue / sessionTracks。
 */

/**
 * 把 track 插入 list 中 currentID 之后。
 * @param {{id: string}[]} list 目标队列（播放队列或会话顺序）
 * @param {{id: string} | null | undefined} track 待插入曲目
 * @param {string | null | undefined} currentID 当前正在播放的曲目 id
 * @returns {{id: string}[]} 插入后的新数组；无需插入时返回原数组
 */
export function insertAfterCurrent(list, track, currentID) {
  if (!track || !track.id) return list
  if (list.some((item) => item.id === track.id)) return list
  const next = [...list]
  const at = currentID ? next.findIndex((item) => item.id === currentID) : -1
  next.splice(at >= 0 ? at + 1 : next.length, 0, track)
  return next
}

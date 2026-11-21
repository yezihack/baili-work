/**
 * 点击曲目入队：定位当前曲目在队列中的位置，把新曲目插到它后面；
 * 当前曲目不在队列（含空队列）则追加末尾；已在队列则不重复插入。
 * 返回新数组，不修改入参。
 */
export function insertAfterCurrent<T extends { id: string }>(
  list: T[],
  track: T | null | undefined,
  currentID: string | null | undefined,
): T[]

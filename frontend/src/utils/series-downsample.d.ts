/**
 * 折线图降采样：保留首末点、每桶极值、null 断点首尾。
 * 返回原数组元素的子集；短序列或 maxPoints<=0 时原样返回。
 */
export function downsampleSeries<T>(
  list: readonly T[],
  valueAt: (item: T) => number | null,
  maxPoints: number,
): readonly T[]

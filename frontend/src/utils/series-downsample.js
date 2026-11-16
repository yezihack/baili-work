/**
 * 折线图降采样：把长序列压到有限的绘制点，同时保留三样不能丢的东西。
 *
 * 1. 首点与末点——X 轴范围取自末点，丢了曲线会缩短；
 * 2. 每桶的最小/最大值——峰值标注画在真实峰值坐标上，丢峰会让标注悬空；
 * 3. null 断点的首尾——`connectNulls: false` 下，null 代表「软件已退出」，
 *    丢掉断点会把退出前后的两段曲线连成一条，读数是错的。
 *
 * 用 .js + .d.ts 而非 .ts：Node 原生测试（node --test tests/*.test.mjs）不引 TS
 * 转译器，直接 import 源文件；.d.ts 给 vue-tsc 提供类型。
 *
 * 复杂度 O(n)，n 为原始点数；返回值是原数组元素的子集（不改元素、不复制短序列）。
 */

/**
 * @template T
 * @param {readonly T[]} list 按时间升序排列的点
 * @param {(item: T) => number | null} valueAt 取绘制值；返回 null 表示该点断开
 * @param {number} maxPoints 期望的最大绘制点数；<=0 或序列已足够短时原样返回
 * @returns {readonly T[]}
 */
export function downsampleSeries(list, valueAt, maxPoints) {
  const n = list.length
  if (!Number.isFinite(maxPoints) || maxPoints <= 0 || n <= maxPoints) return list

  const values = new Array(n)
  for (let i = 0; i < n; i++) values[i] = valueAt(list[i])

  // 把序列切成「有效值段」与「null 段」交替的连续区间。
  const runs = []
  let i = 0
  while (i < n) {
    const gap = values[i] === null
    const start = i
    while (i < n && (values[i] === null) === gap) i++
    runs.push({ start, end: i - 1, gap })
  }

  const gaps = runs.filter((r) => r.gap)
  const valuesRuns = runs.filter((r) => !r.gap)
  const totalLen = valuesRuns.reduce((sum, r) => sum + (r.end - r.start + 1), 0)
  // 每个 null 段固定留首尾 2 点；余下预算按长度分给有效值段，段至少留首尾 2 点。
  const valueBudget = Math.max(valuesRuns.length * 2, maxPoints - gaps.length * 2)

  const kept = []
  for (const run of runs) {
    if (run.gap) {
      kept.push(list[run.start])
      if (run.end > run.start) kept.push(list[run.end])
      continue
    }

    const len = run.end - run.start + 1
    const share = totalLen > 0 ? Math.max(2, Math.round((valueBudget * len) / totalLen)) : 2
    const keepExtremes = share >= 4
    const bucketCount = Math.max(1, Math.floor(share / (keepExtremes ? 4 : 2)))
    const bucketSize = Math.ceil(len / bucketCount)

    for (let b = run.start; b <= run.end; b += bucketSize) {
      const e = Math.min(b + bucketSize - 1, run.end)
      const picked = [b]
      if (e > b) picked.push(e)
      if (keepExtremes) {
        let minIdx = b
        let maxIdx = b
        for (let k = b + 1; k <= e; k++) {
          if (values[k] < values[minIdx]) minIdx = k
          if (values[k] > values[maxIdx]) maxIdx = k
        }
        if (minIdx > b && minIdx < e) picked.push(minIdx)
        if (maxIdx > b && maxIdx < e && maxIdx !== minIdx) picked.push(maxIdx)
      }
      // min/max 可能落在桶中间，必须按原序输出，否则 time 轴折线会来回穿插。
      picked.sort((a, bIdx) => a - bIdx)
      for (const idx of picked) kept.push(list[idx])
    }
  }

  // end 取自序列末点，必须保留；不重复推已经保留的同一个元素。
  if (!kept.length || kept[kept.length - 1] !== list[n - 1]) kept.push(list[n - 1])
  return kept
}

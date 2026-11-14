import { dueCountdown, formatDueAt } from '../frontend/src/utils/time.ts'

const now = new Date('2026-11-13T16:00:00+08:00').getTime()
const cases: Array<[string, number]> = [
  ['30 秒后', now + 30_000],
  ['20 分钟后', now + 20 * 60_000],
  ['2.25 小时后', now + 2.25 * 3_600_000],
  ['9 小时后', now + 9 * 3_600_000],
  ['2 天 5 小时后', now + (2 * 24 + 5) * 3_600_000],
  ['11 天后', now + 11 * 86_400_000],
  ['80 天后', now + 80 * 86_400_000],
  ['400 天后', now + 400 * 86_400_000],
  ['刚过 30 秒', now - 30_000],
  ['过 25 分钟', now - 25 * 60_000],
  ['过 3 小时', now - 3 * 3_600_000],
  ['过 2 天 3 小时', now - (2 * 24 + 3) * 3_600_000],
  ['过 45 天', now - 45 * 86_400_000],
]
for (const [label, ts] of cases) {
  const c = dueCountdown(Math.floor(ts / 1000), now)
  console.log(label.padEnd(16), '→', c?.text.padEnd(16), c?.tone, '|', formatDueAt(Math.floor(ts / 1000)))
}
console.log('未设截止 →', dueCountdown(0, now))

/**
 * 倒计时纯逻辑与农历辅助模块（供组件、浏览器预览与 Node 单测共用）。
 *
 * 与 Go 后端 internal/countdown 保持严格一致的契约口径（ADR-0010）：
 *   - 类别：schedule / anniversary / birthday / countdown
 *   - 农历 1900~2100（基于与 lunar-go 同源的 lunar-javascript）
 *   - 闰月日无闰年回退平月，平月不因闰月多触发一次，小月/平年缺日回退月末
 *   - 提醒上限 5 条并按提前秒数去重
 */
import { Lunar, LunarYear, Solar } from 'lunar-javascript'

export const COUNTDOWN_CATEGORIES = ['schedule', 'anniversary', 'birthday', 'countdown']
export const MAX_REMINDERS = 5
export const MIN_LUNAR_YEAR = 1900
export const MAX_LUNAR_YEAR = 2100
export const DASHBOARD_SOON_DAYS = 7

export const LUNAR_MONTH_NAMES = [
  '正月', '二月', '三月', '四月', '五月', '六月',
  '七月', '八月', '九月', '十月', '冬月', '腊月',
]

export const LUNAR_DAY_NAMES = [
  '初一', '初二', '初三', '初四', '初五', '初六', '初七', '初八', '初九', '初十',
  '十一', '十二', '十三', '十四', '十五', '十六', '十七', '十八', '十九', '二十',
  '廿一', '廿二', '廿三', '廿四', '廿五', '廿六', '廿七', '廿八', '廿九', '三十',
]

export const REMINDER_PRESETS = [
  { preset: 'at_start', value: 0, unit: 'minute' },
  { preset: '5m', value: 5, unit: 'minute' },
  { preset: '10m', value: 10, unit: 'minute' },
  { preset: '15m', value: 15, unit: 'minute' },
  { preset: '30m', value: 30, unit: 'minute' },
  { preset: '1h', value: 1, unit: 'hour' },
  { preset: '1d', value: 1, unit: 'day' },
  { preset: '2d', value: 2, unit: 'day' },
  { preset: '1w', value: 1, unit: 'week' },
]

export function defaultCategorySettings(category) {
  switch (category) {
    case 'schedule':
      return { allDay: false, timeOfDay: '09:00', repeatMode: 'none' }
    case 'birthday':
      return { allDay: true, timeOfDay: '', repeatMode: 'yearly' }
    case 'anniversary':
      return { allDay: true, timeOfDay: '', repeatMode: 'none' }
    default:
      return { allDay: true, timeOfDay: '', repeatMode: 'none' }
  }
}

export function reminderOffsetSec(rem) {
  if (!rem || !rem.value || rem.value <= 0) return 0
  const v = Math.floor(Number(rem.value))
  switch (rem.unit) {
    case 'minute':
      return v * 60
    case 'hour':
      return v * 3600
    case 'day':
      return v * 86400
    case 'week':
      return v * 7 * 86400
    default:
      return 0
  }
}

export function canonicalReminderPreset(value, unit) {
  if (value === 0) return 'at_start'
  if (unit === 'minute' && value === 5) return '5m'
  if (unit === 'minute' && value === 10) return '10m'
  if (unit === 'minute' && value === 15) return '15m'
  if (unit === 'minute' && value === 30) return '30m'
  if ((unit === 'hour' && value === 1) || (unit === 'minute' && value === 60)) return '1h'
  if ((unit === 'day' && value === 1) || (unit === 'hour' && value === 24)) return '1d'
  if ((unit === 'day' && value === 2) || (unit === 'hour' && value === 48)) return '2d'
  if ((unit === 'week' && value === 1) || (unit === 'day' && value === 7)) return '1w'
  return 'custom'
}

export function dedupeAndSortReminders(list) {
  const bySec = new Map()
  for (const r of list || []) {
    const val = r.preset === 'at_start' ? 0 : Math.max(0, Math.floor(Number(r.value) || 0))
    const unit = r.preset === 'at_start' ? 'minute' : (r.unit || 'minute')
    const normalized = {
      preset: r.preset && r.preset !== 'custom' ? r.preset : canonicalReminderPreset(val, unit),
      value: val,
      unit,
    }
    const sec = reminderOffsetSec(normalized)
    if (!bySec.has(sec)) {
      bySec.set(sec, normalized)
    }
  }
  return Array.from(bySec.entries())
    .sort((a, b) => a[0] - b[0])
    .slice(0, MAX_REMINDERS)
    .map(([, r]) => r)
}

export function getLunarLeapMonth(year) {
  if (year < MIN_LUNAR_YEAR || year > MAX_LUNAR_YEAR) return 0
  return LunarYear.fromYear(year).getLeapMonth()
}

export function getLunarMonthOptions(year) {
  const leap = getLunarLeapMonth(year)
  const options = []
  for (let m = 1; m <= 12; m++) {
    options.push({
      key: `${m}-0`,
      month: m,
      isLeap: false,
      label: LUNAR_MONTH_NAMES[m - 1],
    })
    if (leap === m) {
      options.push({
        key: `${m}-1`,
        month: m,
        isLeap: true,
        label: `闰${LUNAR_MONTH_NAMES[m - 1]}`,
      })
    }
  }
  return options
}

export function getLunarMonthDayCount(year, month, isLeap = false) {
  if (year < MIN_LUNAR_YEAR || year > MAX_LUNAR_YEAR || month < 1 || month > 12) return 29
  const ly = LunarYear.fromYear(year)
  const signed = isLeap && ly.getLeapMonth() === month ? -month : month
  const lm = ly.getMonth(signed)
  return lm ? lm.getDayCount() : 29
}

export function getLunarDayOptions(year, month, isLeap = false) {
  const count = getLunarMonthDayCount(year, month, isLeap)
  return LUNAR_DAY_NAMES.slice(0, count).map((label, idx) => ({
    day: idx + 1,
    label,
  }))
}

export function pad2(n) {
  return String(n).padStart(2, '0')
}

export function formatYmd(y, m, d) {
  return `${y}-${pad2(m)}-${pad2(d)}`
}

export function lunarToSolarParts(year, month, day, isLeap = false) {
  const ly = LunarYear.fromYear(year)
  const signed = isLeap && ly.getLeapMonth() === month ? -month : month
  const lm = ly.getMonth(signed)
  const maxD = lm ? lm.getDayCount() : 29
  const clampedDay = Math.min(Math.max(1, day), maxD)
  const l = Lunar.fromYmd(year, signed, clampedDay)
  const s = l.getSolar()
  return {
    year: s.getYear(),
    month: s.getMonth(),
    day: s.getDay(),
    ymd: formatYmd(s.getYear(), s.getMonth(), s.getDay()),
    lunarShort: `${l.getMonthInChinese()}月${l.getDayInChinese()}`,
    lunarFull: `${l.getYearInChinese()}年${l.getMonthInChinese()}月${l.getDayInChinese()}`,
  }
}

export function solarToLunarParts(year, month, day) {
  const l = Solar.fromYmd(year, month, day).getLunar()
  const rawM = l.getMonth()
  const isLeap = rawM < 0
  return {
    year: l.getYear(),
    month: Math.abs(rawM),
    day: l.getDay(),
    isLeap,
    lunarShort: `${l.getMonthInChinese()}月${l.getDayInChinese()}`,
    lunarFull: `${l.getYearInChinese()}年${l.getMonthInChinese()}月${l.getDayInChinese()}`,
  }
}

// ---------------------------------------------------------------------------
// 重复展开与运行态计算（供浏览器预览模式与单测使用，与 Go 领域层口径对齐）
// ---------------------------------------------------------------------------

function daysInSolarMonth(year, month) {
  return new Date(Date.UTC(year, month, 0)).getUTCDate()
}

function cmpYmd(a, b) {
  if (a.y !== b.y) return a.y - b.y
  if (a.m !== b.m) return a.m - b.m
  return a.d - b.d
}

function addDaysYmd(c, n) {
  const dt = new Date(Date.UTC(c.y, c.m - 1, c.d + n))
  return { y: dt.getUTCFullYear(), m: dt.getUTCMonth() + 1, d: dt.getUTCDate() }
}

function daysBetweenYmd(a, b) {
  const ta = Date.UTC(a.y, a.m - 1, a.d)
  const tb = Date.UTC(b.y, b.m - 1, b.d)
  return Math.round((tb - ta) / 86400000)
}

function weekdayIsoYmd(c) {
  const w = new Date(Date.UTC(c.y, c.m - 1, c.d)).getUTCDay()
  return w === 0 ? 7 : w
}

function parseYmd(str) {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(String(str || '').trim())
  if (!m) return null
  return { y: Number(m[1]), m: Number(m[2]), d: Number(m[3]) }
}

function nthWeekdayInSolarMonth(year, month, nth, weekday) {
  const maxD = daysInSolarMonth(year, month)
  if (nth > 0) {
    const firstW = weekdayIsoYmd({ y: year, m: month, d: 1 })
    const day = 1 + ((weekday - firstW + 7) % 7) + (nth - 1) * 7
    if (day > maxD) return null
    return { y: year, m: month, d: day }
  }
  const lastW = weekdayIsoYmd({ y: year, m: month, d: maxD })
  const day = maxD - ((lastW - weekday + 7) % 7)
  if (day < 1) return null
  return { y: year, m: month, d: day }
}

function occurrenceAtUnix(item, d) {
  let hh = 9
  let mm = 0
  if (!item.allDay && item.timeOfDay) {
    const [h, m] = item.timeOfDay.split(':').map(Number)
    if (Number.isFinite(h) && Number.isFinite(m)) {
      hh = h
      mm = m
    }
  }
  return Math.floor(new Date(d.y, d.m - 1, d.d, hh, mm, 0, 0).getTime() / 1000)
}

function resolveAnchorSolar(item) {
  if (item.calendarType === 'lunar') {
    const p = lunarToSolarParts(item.targetYear, item.targetMonth, item.targetDay, item.targetLeap)
    return { y: p.year, m: p.month, d: p.day }
  }
  return { y: item.targetYear, m: item.targetMonth, d: item.targetDay }
}

function effectiveRuleOf(item) {
  const r = item.recurrence || { mode: 'none' }
  switch (r.mode) {
    case 'none':
    case '':
      return null
    case 'daily':
      return { freq: 'day', interval: 1 }
    case 'weekdays':
      return { freq: 'week', interval: 1, weekdays: [1, 2, 3, 4, 5] }
    case 'monthly':
      return { freq: 'month', interval: 1, monthMode: 'by_day', monthDays: [item.targetDay] }
    case 'yearly':
      return { freq: 'year', interval: 1, yearMode: 'by_date', yearMonths: [item.targetMonth] }
    case 'custom':
      return {
        freq: r.freq || 'day',
        interval: Math.max(1, r.interval || 1),
        weekdays: r.weekdays,
        monthMode: r.monthMode || 'by_day',
        monthDays: r.monthDays,
        yearMode: r.yearMode || 'by_date',
        yearMonths: r.yearMonths,
        nthWeek: r.nthWeek || 1,
        nthWeekday: r.nthWeekday || 1,
      }
    default:
      return null
  }
}

export function generatePreviewOccurrences(item, windowStart, windowEnd, minAtUnix = 0, limit = 0) {
  const anchor = resolveAnchorSolar(item)
  const er = effectiveRuleOf(item)

  const makeOcc = (d, lunarYear, lunarShort, index) => {
    let lYear = lunarYear
    let lShort = lunarShort
    if (!lShort && d.y >= MIN_LUNAR_YEAR && d.y <= MAX_LUNAR_YEAR) {
      const info = solarToLunarParts(d.y, d.m, d.d)
      lShort = info.lunarShort
      if (!lYear) lYear = info.year
    }
    let cycleNumber = 0
    if (item.category === 'birthday' || item.category === 'anniversary') {
      if (item.calendarType === 'lunar' && lYear > item.targetYear) {
        cycleNumber = lYear - item.targetYear
      } else if (item.calendarType === 'solar' && d.y > item.targetYear) {
        cycleNumber = d.y - item.targetYear
      }
    }
    return {
      date: d,
      solarDate: formatYmd(d.y, d.m, d.d),
      timeOfDay: item.allDay ? '' : (item.timeOfDay || ''),
      lunarLabel: lShort || '',
      cycleNumber,
      index,
      at: occurrenceAtUnix(item, d),
    }
  }

  if (!er) {
    if (cmpYmd(anchor, windowStart) < 0) return []
    if (windowEnd && cmpYmd(anchor, windowEnd) > 0) return []
    const occ = makeOcc(anchor, item.targetYear, '', 1)
    if (minAtUnix > 0 && occ.at < minAtUnix) return []
    return [occ]
  }

  const rec = item.recurrence || {}
  const maxYear = item.calendarType === 'lunar' ? MAX_LUNAR_YEAR : 2199
  let hardEnd = { y: maxYear, m: 12, d: 31 }
  if (rec.endType === 'until' && rec.endUntil) {
    const u = parseYmd(rec.endUntil)
    if (u && cmpYmd(u, hardEnd) < 0) hardEnd = u
  }
  if (windowEnd && cmpYmd(windowEnd, hardEnd) < 0) hardEnd = windowEnd
  if (cmpYmd(hardEnd, anchor) < 0 || cmpYmd(hardEnd, windowStart) < 0) return []

  const trackCount = rec.endType === 'count'
  const maxCount = trackCount ? Number(rec.endCount || 0) : 0
  if (trackCount && maxCount <= 0) return []

  const out = []
  let emitted = 0

  const accept = (d, lunarYear = 0, lunarShort = '') => {
    if (cmpYmd(d, anchor) < 0) return false
    if (cmpYmd(d, hardEnd) > 0) return true
    if (trackCount) {
      emitted++
      if (emitted > maxCount) return true
    }
    if (cmpYmd(d, windowStart) < 0) {
      return trackCount && emitted >= maxCount
    }
    const occ = makeOcc(d, lunarYear, lunarShort, trackCount ? emitted : 0)
    if (minAtUnix > 0 && occ.at < minAtUnix) {
      return trackCount && emitted >= maxCount
    }
    out.push(occ)
    if (limit > 0 && out.length >= limit) return true
    if (trackCount && emitted >= maxCount) return true
    return false
  }

  if (er.freq === 'day') {
    let k = 0
    if (!trackCount && cmpYmd(windowStart, anchor) > 0) {
      const diff = daysBetweenYmd(anchor, windowStart)
      k = Math.max(0, Math.floor(diff / er.interval) - 1)
    }
    for (; ; k++) {
      if (accept(addDaysYmd(anchor, k * er.interval))) break
    }
  } else if (er.freq === 'week') {
    const weekdays = (er.weekdays && er.weekdays.length ? [...er.weekdays].sort((a, b) => a - b) : [weekdayIsoYmd(anchor)])
    const anchorMon = addDaysYmd(anchor, -(weekdayIsoYmd(anchor) - 1))
    let w = 0
    if (!trackCount && cmpYmd(windowStart, anchor) > 0) {
      const winMon = addDaysYmd(windowStart, -(weekdayIsoYmd(windowStart) - 1))
      const wDiff = Math.floor(daysBetweenYmd(anchorMon, winMon) / 7)
      w = Math.max(0, Math.floor(wDiff / er.interval) - 1)
    }
    for (; ; w++) {
      const weekMon = addDaysYmd(anchorMon, w * er.interval * 7)
      if (cmpYmd(weekMon, hardEnd) > 0) break
      let stop = false
      for (const wd of weekdays) {
        if (accept(addDaysYmd(weekMon, wd - 1))) {
          stop = true
          break
        }
      }
      if (stop) break
    }
  } else if (er.freq === 'month') {
    if (item.calendarType === 'lunar') {
      const monthDays = (er.monthDays && er.monthDays.length ? [...er.monthDays].sort((a, b) => a - b) : [item.targetDay])
      const baseIdx = (item.targetYear - MIN_LUNAR_YEAR) * 12 + (item.targetMonth - 1)
      let k = 0
      if (!trackCount && cmpYmd(windowStart, anchor) > 0 && windowStart.y <= MAX_LUNAR_YEAR) {
        const winL = solarToLunarParts(windowStart.y, windowStart.m, windowStart.d)
        const winIdx = (winL.year - MIN_LUNAR_YEAR) * 12 + (winL.month - 1)
        k = Math.max(0, Math.floor((winIdx - baseIdx) / er.interval) - 2)
      }
      for (; ; k++) {
        const mIdx = baseIdx + k * er.interval
        const ly = MIN_LUNAR_YEAR + Math.floor(mIdx / 12)
        const lm = (mIdx % 12) + 1
        if (ly > MAX_LUNAR_YEAR) break
        const firstP = lunarToSolarParts(ly, lm, 1, false)
        if (cmpYmd({ y: firstP.year, m: firstP.month, d: firstP.day }, hardEnd) > 0) break
        const seen = new Set()
        let stop = false
        for (const day of monthDays) {
          const preferLeap = Boolean(item.targetLeap && ly === item.targetYear && lm === item.targetMonth)
          const p = lunarToSolarParts(ly, lm, day, preferLeap)
          if (seen.has(p.ymd)) continue
          seen.add(p.ymd)
          if (accept({ y: p.year, m: p.month, d: p.day }, ly, p.lunarShort)) {
            stop = true
            break
          }
        }
        if (stop) break
      }
    } else {
      const baseIdx = anchor.y * 12 + (anchor.m - 1)
      let k = 0
      if (!trackCount && cmpYmd(windowStart, anchor) > 0) {
        const winIdx = windowStart.y * 12 + (windowStart.m - 1)
        k = Math.max(0, Math.floor((winIdx - baseIdx) / er.interval) - 1)
      }
      for (; ; k++) {
        const mIdx = baseIdx + k * er.interval
        const y = Math.floor(mIdx / 12)
        const m = (mIdx % 12) + 1
        if (y > 2199 || cmpYmd({ y, m, d: 1 }, hardEnd) > 0) break
        let stop = false
        if (er.monthMode === 'by_nth_weekday') {
          const d = nthWeekdayInSolarMonth(y, m, er.nthWeek, er.nthWeekday)
          if (d && accept(d)) stop = true
        } else {
          const days = (er.monthDays && er.monthDays.length ? [...er.monthDays].sort((a, b) => a - b) : [item.targetDay])
          const maxD = daysInSolarMonth(y, m)
          const seen = new Set()
          for (const rawD of days) {
            const clamped = Math.min(rawD, maxD)
            if (seen.has(clamped)) continue
            seen.add(clamped)
            if (accept({ y, m, d: clamped })) {
              stop = true
              break
            }
          }
        }
        if (stop) break
      }
    }
  } else if (er.freq === 'year') {
    if (item.calendarType === 'lunar') {
      let k = 0
      if (!trackCount && cmpYmd(windowStart, anchor) > 0 && windowStart.y <= MAX_LUNAR_YEAR) {
        const winL = solarToLunarParts(windowStart.y, windowStart.m, windowStart.d)
        k = Math.max(0, Math.floor((winL.year - item.targetYear) / er.interval) - 2)
      }
      for (; ; k++) {
        const ly = item.targetYear + k * er.interval
        if (ly > MAX_LUNAR_YEAR) break
        const p = lunarToSolarParts(ly, item.targetMonth, item.targetDay, Boolean(item.targetLeap))
        if (accept({ y: p.year, m: p.month, d: p.day }, ly, p.lunarShort)) break
      }
    } else {
      const months = (er.yearMonths && er.yearMonths.length ? [...er.yearMonths].sort((a, b) => a - b) : [item.targetMonth])
      let k = 0
      if (!trackCount && cmpYmd(windowStart, anchor) > 0) {
        k = Math.max(0, Math.floor((windowStart.y - item.targetYear) / er.interval) - 1)
      }
      for (; ; k++) {
        const y = item.targetYear + k * er.interval
        if (y > 2199 || cmpYmd({ y, m: 1, d: 1 }, hardEnd) > 0) break
        let stop = false
        for (const m of months) {
          let d
          if (er.yearMode === 'by_nth_weekday') {
            d = nthWeekdayInSolarMonth(y, m, er.nthWeek, er.nthWeekday)
          } else {
            d = { y, m, d: Math.min(item.targetDay, daysInSolarMonth(y, m)) }
          }
          if (d && accept(d)) {
            stop = true
            break
          }
        }
        if (stop) break
      }
    }
  }

  return out
}

export function evaluateCountdownLocal(item, nowDate = new Date()) {
  const today = { y: nowDate.getFullYear(), m: nowDate.getMonth() + 1, d: nowDate.getDate() }
  const nowUnix = Math.floor(nowDate.getTime() / 1000)
  const anchor = resolveAnchorSolar(item)
  const startLunar = solarToLunarParts(anchor.y, anchor.m, anchor.d)

  const base = {
    ...item,
    startSolarDate: formatYmd(anchor.y, anchor.m, anchor.d),
    startLunarLabel: startLunar.lunarFull,
    nextOccurrenceAt: 0,
    nextSolarDate: formatYmd(anchor.y, anchor.m, anchor.d),
    nextLunarLabel: startLunar.lunarShort,
    daysRemaining: 0,
    elapsedDays: 0,
    state: 'finished',
    cycleNumber: 0,
    occurrenceIndex: 0,
    dashboardEligible: false,
    dashboardReason: '',
    earliestReminderAt: 0,
  }

  const minAt = item.allDay ? 0 : nowUnix
  const nexts = generatePreviewOccurrences(item, today, null, minAt, 1)

  if (item.archivedAt > 0) {
    base.state = 'archived'
    if (nexts.length > 0) {
      const n = nexts[0]
      base.nextOccurrenceAt = n.at
      base.nextSolarDate = n.solarDate
      base.nextLunarLabel = n.lunarLabel
      base.daysRemaining = daysBetweenYmd(today, n.date)
      base.cycleNumber = n.cycleNumber
      base.occurrenceIndex = n.index
    } else if (
      (item.recurrence?.mode ?? 'none') === 'none' &&
      (item.category === 'anniversary' || item.category === 'countdown') &&
      cmpYmd(anchor, today) < 0
    ) {
      const elapsed = daysBetweenYmd(anchor, today)
      base.elapsedDays = elapsed
      base.daysRemaining = -elapsed
    }
    return base
  }

  if (nexts.length > 0) {
    const n = nexts[0]
    const diff = daysBetweenYmd(today, n.date)
    base.nextOccurrenceAt = n.at
    base.nextSolarDate = n.solarDate
    base.nextLunarLabel = n.lunarLabel
    base.daysRemaining = diff
    base.cycleNumber = n.cycleNumber
    base.occurrenceIndex = n.index
    base.state = diff === 0 ? 'today' : 'upcoming'

    const rems = item.reminders || []
    let maxOff = 0
    for (const r of rems) {
      maxOff = Math.max(maxOff, reminderOffsetSec(r))
    }
    if (rems.length > 0) {
      base.earliestReminderAt = n.at - maxOff
    }
    if (diff === 0) {
      base.dashboardEligible = true
      base.dashboardReason = 'today'
    } else if (diff <= DASHBOARD_SOON_DAYS) {
      base.dashboardEligible = true
      base.dashboardReason = 'soon'
    } else if (rems.length > 0 && nowUnix >= base.earliestReminderAt) {
      base.dashboardEligible = true
      base.dashboardReason = 'reminder'
    } else if (item.pinned) {
      base.dashboardEligible = true
      base.dashboardReason = 'pinned'
    }
    return base
  }

  if (
    (item.recurrence?.mode ?? 'none') === 'none' &&
    (item.category === 'anniversary' || item.category === 'countdown') &&
    cmpYmd(anchor, today) < 0
  ) {
    const elapsed = daysBetweenYmd(anchor, today)
    base.state = 'countup'
    base.elapsedDays = elapsed
    base.daysRemaining = -elapsed
    if (item.pinned) {
      base.dashboardEligible = true
      base.dashboardReason = 'pinned'
    }
    return base
  }

  base.state = 'finished'
  return base
}

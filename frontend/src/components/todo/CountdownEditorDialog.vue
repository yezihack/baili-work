<script setup lang="ts">
/**
 * 新建 / 编辑倒计时弹窗。
 *
 * 支持：
 *   - 四类（日程 / 纪念日 / 生日 / 倒数日）及智能默认值联动（编辑态不覆盖用户配置）
 *   - 公历与农历（1900~2100 动态闰月与 29/30 天大小月联动 + 实时公农历双向预览）
 *   - 全天（09:00 提醒基准）与具体时刻切换
 *   - 标准日历级重复：不重复 / 每天 / 周一至周五 / 每月 / 每年 / 自定义（天/周/月/年）+ 永不/截止日/次数(1~99)
 *   - 最多 5 条提醒叠加（9 档预设 + 自定义提前 N 分钟/小时/天/周）
 *   - 实时预览接下来 3 次触发日期
 */
import { computed, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { Bell, Close, Plus } from '@element-plus/icons-vue'

import { previewCountdownInput } from '@/api/countdown'
import { useI18n } from '@/i18n'
import type {
  CountdownCalendarType,
  CountdownCategory,
  CountdownCustomFreq,
  CountdownDetail,
  CountdownEndType,
  CountdownInput,
  CountdownMonthRuleMode,
  CountdownPreviewOccurrence,
  CountdownRecurrenceRule,
  CountdownReminder,
  CountdownReminderUnit,
  CountdownRepeatMode,
  CountdownYearRuleMode,
} from '@/types/countdown'
import {
  COUNTDOWN_CATEGORIES,
  MAX_LUNAR_YEAR,
  MAX_REMINDERS,
  MIN_LUNAR_YEAR,
  LUNAR_DAY_NAMES,
  REMINDER_PRESETS,
  canonicalReminderPreset,
  dedupeAndSortReminders,
  defaultCategorySettings,
  formatYmd,
  getLunarDayOptions,
  getLunarMonthOptions,
  lunarToSolarParts,
  reminderOffsetSec,
  solarToLunarParts,
} from '@/utils/countdown-rules'
import {
  formatReminderText,
  nthWeekLabel,
  weekdayShortLabel,
} from '@/utils/countdown-format'

const props = defineProps<{
  visible: boolean
  editing: CountdownDetail | null
  saving: boolean
}>()

const emit = defineEmits<{
  (e: 'update:visible', val: boolean): void
  (e: 'submit', payload: CountdownInput): void
}>()

const { t } = useI18n()

// ---------------------------------------------------------------------------
// 表单状态
// ---------------------------------------------------------------------------

const category = ref<CountdownCategory>('birthday')
const title = ref('')
const note = ref('')
const pinned = ref(false)
const calendarType = ref<CountdownCalendarType>('solar')
const allDay = ref(true)
const timeOfDay = ref('09:00')

// 公历 YYYY-MM-DD
const solarDateStr = ref('')

// 农历年/月(含闰)/日
const lunarYear = ref(new Date().getFullYear())
const lunarMonthKey = ref('1-0') // "${month}-${isLeap ? 1 : 0}"
const lunarDay = ref(1)

// 重复规则
const repeatMode = ref<CountdownRepeatMode>('yearly')
const customFreq = ref<CountdownCustomFreq>('week')
const customInterval = ref(1)
const customWeekdays = ref<number[]>([1])
const customMonthMode = ref<CountdownMonthRuleMode>('by_day')
const customMonthDays = ref<number[]>([1])
const customYearMode = ref<CountdownYearRuleMode>('by_date')
const customYearMonths = ref<number[]>([1])
const customNthWeek = ref(1)
const customNthWeekday = ref(1)
const endType = ref<CountdownEndType>('never')
const endUntil = ref('')
const endCount = ref(10)

// 提醒
const reminders = ref<CountdownReminder[]>([])
const customRemVal = ref(3)
const customRemUnit = ref<CountdownReminderUnit>('day')

// 实时触发预览
const previewList = ref<CountdownPreviewOccurrence[]>([])
const previewError = ref('')
let previewSeq = 0

const isEdit = computed(() => Boolean(props.editing))

const lunarYears = Array.from(
  { length: MAX_LUNAR_YEAR - MIN_LUNAR_YEAR + 1 },
  (_, i) => MIN_LUNAR_YEAR + i,
)

const lunarMonthOptions = computed(() => getLunarMonthOptions(lunarYear.value))

const parsedLunarMonth = computed(() => {
  const [mStr, leapStr] = lunarMonthKey.value.split('-')
  return { month: Number(mStr) || 1, isLeap: leapStr === '1' }
})

const lunarDayOptions = computed(() =>
  getLunarDayOptions(lunarYear.value, parsedLunarMonth.value.month, parsedLunarMonth.value.isLeap),
)

// 农历年份改变时：若原选闰月在新的一年不存在则回退到平月；日期超过新月天数则钳制
watch(lunarYear, () => {
  const opts = lunarMonthOptions.value
  if (!opts.some((o) => o.key === lunarMonthKey.value)) {
    lunarMonthKey.value = `${parsedLunarMonth.value.month}-0`
  }
  const maxD = lunarDayOptions.value.length
  if (lunarDay.value > maxD) lunarDay.value = maxD
})

watch(lunarMonthKey, () => {
  const maxD = lunarDayOptions.value.length
  if (lunarDay.value > maxD) lunarDay.value = maxD
})

// 切换到农历时：强制取消农历不支持的 by_nth_weekday
watch(calendarType, (nextCal) => {
  if (nextCal === 'lunar') {
    if (customMonthMode.value === 'by_nth_weekday') customMonthMode.value = 'by_day'
    if (customYearMode.value === 'by_nth_weekday') customYearMode.value = 'by_date'
    // 同步当前公历日到农历选择器
    const parts = parseSolarStr(solarDateStr.value)
    if (parts && parts.y >= MIN_LUNAR_YEAR && parts.y <= MAX_LUNAR_YEAR) {
      const l = solarToLunarParts(parts.y, parts.m, parts.d)
      lunarYear.value = l.year
      lunarMonthKey.value = `${l.month}-${l.isLeap ? 1 : 0}`
      lunarDay.value = l.day
    }
  } else {
    // 同步当前农历日到公历选择器
    const s = lunarToSolarParts(
      lunarYear.value,
      parsedLunarMonth.value.month,
      lunarDay.value,
      parsedLunarMonth.value.isLeap,
    )
    solarDateStr.value = s.ymd
  }
})

function parseSolarStr(str: string): { y: number; m: number; d: number } | null {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(String(str || '').trim())
  if (!m) return null
  return { y: Number(m[1]), m: Number(m[2]), d: Number(m[3]) }
}

/** 公历选择时的实时农历预览 */
const solarToLunarPreview = computed(() => {
  const p = parseSolarStr(solarDateStr.value)
  if (!p || p.y < MIN_LUNAR_YEAR || p.y > MAX_LUNAR_YEAR) return ''
  return solarToLunarParts(p.y, p.m, p.d).lunarFull
})

/** 农历选择时的实时公历预览 */
const lunarToSolarPreview = computed(() => {
  const s = lunarToSolarParts(
    lunarYear.value,
    parsedLunarMonth.value.month,
    lunarDay.value,
    parsedLunarMonth.value.isLeap,
  )
  return s.ymd
})

function resetForm(editing: CountdownDetail | null): void {
  const now = new Date()
  const todayYmd = formatYmd(now.getFullYear(), now.getMonth() + 1, now.getDate())
  const todayLunar = solarToLunarParts(now.getFullYear(), now.getMonth() + 1, now.getDate())

  if (!editing) {
    category.value = 'birthday'
    const def = defaultCategorySettings('birthday')
    title.value = ''
    note.value = ''
    pinned.value = false
    calendarType.value = 'solar'
    allDay.value = def.allDay
    timeOfDay.value = def.timeOfDay || '09:00'
    solarDateStr.value = todayYmd
    lunarYear.value = todayLunar.year
    lunarMonthKey.value = `${todayLunar.month}-${todayLunar.isLeap ? 1 : 0}`
    lunarDay.value = todayLunar.day

    repeatMode.value = def.repeatMode
    customFreq.value = 'week'
    customInterval.value = 1
    const isoW = now.getDay() === 0 ? 7 : now.getDay()
    customWeekdays.value = [isoW]
    customMonthMode.value = 'by_day'
    customMonthDays.value = [now.getDate()]
    customYearMode.value = 'by_date'
    customYearMonths.value = [now.getMonth() + 1]
    customNthWeek.value = 1
    customNthWeekday.value = isoW
    endType.value = 'never'
    endUntil.value = formatYmd(now.getFullYear() + 1, now.getMonth() + 1, now.getDate())
    endCount.value = 10
    reminders.value = [
      { preset: 'at_start', value: 0, unit: 'minute' },
      { preset: '1d', value: 1, unit: 'day' },
    ]
    return
  }

  category.value = editing.category
  title.value = editing.title
  note.value = editing.note || ''
  pinned.value = Boolean(editing.pinned)
  calendarType.value = editing.calendarType
  allDay.value = Boolean(editing.allDay)
  timeOfDay.value = editing.timeOfDay || '09:00'

  if (editing.calendarType === 'lunar') {
    lunarYear.value = editing.targetYear
    lunarMonthKey.value = `${editing.targetMonth}-${editing.targetLeap ? 1 : 0}`
    lunarDay.value = editing.targetDay
    solarDateStr.value = editing.startSolarDate || todayYmd
  } else {
    solarDateStr.value = formatYmd(editing.targetYear, editing.targetMonth, editing.targetDay)
    const l = solarToLunarParts(editing.targetYear, editing.targetMonth, editing.targetDay)
    lunarYear.value = l.year
    lunarMonthKey.value = `${l.month}-${l.isLeap ? 1 : 0}`
    lunarDay.value = l.day
  }

  const r = editing.recurrence || { mode: 'none' }
  repeatMode.value = r.mode || 'none'
  customFreq.value = r.freq || 'week'
  customInterval.value = Math.max(1, r.interval || 1)
  customWeekdays.value = r.weekdays?.length ? [...r.weekdays] : [1]
  customMonthMode.value = r.monthMode || 'by_day'
  customMonthDays.value = r.monthDays?.length ? [...r.monthDays] : [editing.targetDay]
  customYearMode.value = r.yearMode || 'by_date'
  customYearMonths.value = r.yearMonths?.length ? [...r.yearMonths] : [editing.targetMonth]
  customNthWeek.value = r.nthWeek || 1
  customNthWeekday.value = r.nthWeekday || 1
  endType.value = r.endType || 'never'
  endUntil.value = r.endUntil || formatYmd(now.getFullYear() + 1, now.getMonth() + 1, now.getDate())
  endCount.value = r.endCount || 10
  reminders.value = dedupeAndSortReminders(editing.reminders || [])
}

watch(
  () => [props.visible, props.editing] as const,
  ([vis]) => {
    if (vis) {
      resetForm(props.editing)
      void refreshPreview()
    }
  },
  { immediate: true },
)

function onPickCategory(cat: CountdownCategory): void {
  category.value = cat
  // 仅新建态联动类别默认（编辑已有条目时保留用户原配置）
  if (!isEdit.value) {
    const def = defaultCategorySettings(cat)
    allDay.value = def.allDay
    if (!def.allDay && !timeOfDay.value) timeOfDay.value = def.timeOfDay
    repeatMode.value = def.repeatMode
  }
}

function toggleInList(list: number[], val: number): number[] {
  if (list.includes(val)) {
    if (list.length <= 1) return list // 至少保留 1 项
    return list.filter((x) => x !== val)
  }
  return [...list, val].sort((a, b) => a - b)
}

function toggleWeekday(wd: number): void {
  customWeekdays.value = toggleInList(customWeekdays.value, wd)
}

function toggleMonthDay(d: number): void {
  customMonthDays.value = toggleInList(customMonthDays.value, d)
}

function toggleYearMonth(m: number): void {
  customYearMonths.value = toggleInList(customYearMonths.value, m)
}

function hasReminderSec(sec: number): boolean {
  return reminders.value.some((r) => reminderOffsetSec(r) === sec)
}

function togglePresetReminder(p: { preset: string; value: number; unit: CountdownReminderUnit }): void {
  const sec = reminderOffsetSec(p)
  if (hasReminderSec(sec)) {
    reminders.value = reminders.value.filter((r) => reminderOffsetSec(r) !== sec)
    return
  }
  if (reminders.value.length >= MAX_REMINDERS) {
    ElMessage.warning(t('countdown.toast.maxReminders'))
    return
  }
  reminders.value = dedupeAndSortReminders([...reminders.value, { ...p }])
}

function addCustomReminder(): void {
  const val = Math.max(1, Math.floor(Number(customRemVal.value) || 1))
  const unit = customRemUnit.value
  const candidate: CountdownReminder = {
    preset: canonicalReminderPreset(val, unit),
    value: val,
    unit,
  }
  const sec = reminderOffsetSec(candidate)
  if (hasReminderSec(sec)) {
    ElMessage.info(t('countdown.toast.reminderExists'))
    return
  }
  if (reminders.value.length >= MAX_REMINDERS) {
    ElMessage.warning(t('countdown.toast.maxReminders'))
    return
  }
  reminders.value = dedupeAndSortReminders([...reminders.value, candidate])
}

function removeReminder(idx: number): void {
  reminders.value = reminders.value.filter((_, i) => i !== idx)
}

function buildPayload(): CountdownInput | null {
  let targetYear: number
  let targetMonth: number
  let targetDay: number
  let targetLeap = false

  if (calendarType.value === 'solar') {
    const p = parseSolarStr(solarDateStr.value)
    if (!p) return null
    targetYear = p.y
    targetMonth = p.m
    targetDay = p.d
  } else {
    targetYear = lunarYear.value
    targetMonth = parsedLunarMonth.value.month
    targetDay = lunarDay.value
    targetLeap = parsedLunarMonth.value.isLeap
  }

  const recurrence: CountdownRecurrenceRule = {
    mode: repeatMode.value,
    endType: repeatMode.value === 'none' ? 'never' : endType.value,
  }
  if (repeatMode.value !== 'none') {
    if (endType.value === 'until') recurrence.endUntil = endUntil.value
    if (endType.value === 'count') recurrence.endCount = Math.min(99, Math.max(1, Math.floor(endCount.value || 1)))
  }
  if (repeatMode.value === 'custom') {
    recurrence.freq = customFreq.value
    recurrence.interval = Math.min(99, Math.max(1, Math.floor(customInterval.value || 1)))
    if (customFreq.value === 'week') {
      recurrence.weekdays = [...customWeekdays.value].sort((a, b) => a - b)
    } else if (customFreq.value === 'month') {
      recurrence.monthMode = calendarType.value === 'lunar' ? 'by_day' : customMonthMode.value
      if (recurrence.monthMode === 'by_day') {
        const maxD = calendarType.value === 'lunar' ? 30 : 31
        recurrence.monthDays = customMonthDays.value.filter((d) => d >= 1 && d <= maxD)
        if (!recurrence.monthDays.length) recurrence.monthDays = [Math.min(targetDay, maxD)]
      } else {
        recurrence.nthWeek = customNthWeek.value
        recurrence.nthWeekday = customNthWeekday.value
      }
    } else if (customFreq.value === 'year') {
      recurrence.yearMode = calendarType.value === 'lunar' ? 'by_date' : customYearMode.value
      recurrence.yearMonths = calendarType.value === 'lunar'
        ? [targetMonth]
        : [...customYearMonths.value].sort((a, b) => a - b)
      if (recurrence.yearMode === 'by_nth_weekday') {
        recurrence.nthWeek = customNthWeek.value
        recurrence.nthWeekday = customNthWeekday.value
      }
    }
  }

  return {
    title: title.value.trim() || 'preview',
    category: category.value,
    calendarType: calendarType.value,
    allDay: allDay.value,
    targetYear,
    targetMonth,
    targetDay,
    targetLeap,
    timeOfDay: allDay.value ? '' : (timeOfDay.value || '09:00'),
    recurrence,
    reminders: dedupeAndSortReminders(reminders.value),
    pinned: pinned.value,
    note: note.value.trim(),
  }
}

async function refreshPreview(): Promise<void> {
  if (!props.visible) return
  const payload = buildPayload()
  if (!payload) {
    previewList.value = []
    return
  }
  const seq = ++previewSeq
  try {
    const list = await previewCountdownInput(payload)
    if (seq !== previewSeq) return
    previewList.value = list
    previewError.value = ''
  } catch (err) {
    if (seq !== previewSeq) return
    previewList.value = []
    previewError.value = err instanceof Error ? err.message : String(err)
  }
}

watch(
  [
    category,
    calendarType,
    allDay,
    timeOfDay,
    solarDateStr,
    lunarYear,
    lunarMonthKey,
    lunarDay,
    repeatMode,
    customFreq,
    customInterval,
    customWeekdays,
    customMonthMode,
    customMonthDays,
    customYearMode,
    customYearMonths,
    customNthWeek,
    customNthWeekday,
    endType,
    endUntil,
    endCount,
  ],
  () => {
    void refreshPreview()
  },
  { deep: true },
)

function onSubmit(): void {
  if (!title.value.trim()) {
    ElMessage.warning(t('countdown.toast.titleRequired'))
    return
  }
  const payload = buildPayload()
  if (!payload) return
  payload.title = title.value.trim()
  emit('submit', payload)
}

const dayChoices = computed(() =>
  Array.from({ length: calendarType.value === 'lunar' ? 30 : 31 }, (_, i) => i + 1),
)
const monthChoices = Array.from({ length: 12 }, (_, i) => i + 1)
const weekdayChoices = [1, 2, 3, 4, 5, 6, 7]
const nthChoices = [1, 2, 3, 4, -1]
const repeatModes: CountdownRepeatMode[] = ['none', 'daily', 'weekdays', 'monthly', 'yearly', 'custom']
const customFreqs: CountdownCustomFreq[] = ['day', 'week', 'month', 'year']
const reminderUnits: CountdownReminderUnit[] = ['minute', 'hour', 'day', 'week']
</script>

<template>
  <el-dialog
    :model-value="visible"
    :title="isEdit ? t('countdown.dialog.editTitle') : t('countdown.dialog.createTitle')"
    width="620px"
    top="5vh"
    :close-on-click-modal="false"
    destroy-on-close
    @update:model-value="emit('update:visible', $event)"
  >
    <div class="cd-form space-y-4">
      <!-- 1. 类别与标题 -->
      <section class="space-y-2.5">
        <div>
          <label class="cd-label">{{ t('countdown.form.category') }}</label>
          <div class="mt-1.5 grid grid-cols-4 gap-1.5">
            <button
              v-for="cat in COUNTDOWN_CATEGORIES"
              :key="cat"
              type="button"
              class="cd-seg-btn"
              :class="[`is-${cat}`, category === cat ? 'is-active' : '']"
              @click="onPickCategory(cat)"
            >
              <span class="cd-seg-dot" />
              <span>{{ t(`countdown.category.${cat}`) }}</span>
            </button>
          </div>
        </div>

        <div>
          <label class="cd-label">{{ t('countdown.form.title') }}</label>
          <el-input
            v-model="title"
            class="mt-1"
            :maxlength="120"
            :placeholder="t('countdown.form.titlePlaceholder')"
            clearable
          />
        </div>
      </section>

      <!-- 2. 历法与日期时间 -->
      <section class="cd-box space-y-2.5">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <label class="cd-label">{{ t('countdown.form.calendar') }}</label>
          <div class="flex items-center gap-2">
            <div class="cd-pill-group">
              <button
                type="button"
                class="cd-pill"
                :class="calendarType === 'solar' ? 'is-on' : ''"
                @click="calendarType = 'solar'"
              >
                {{ t('countdown.calendar.solar') }}
              </button>
              <button
                type="button"
                class="cd-pill"
                :class="calendarType === 'lunar' ? 'is-on' : ''"
                @click="calendarType = 'lunar'"
              >
                {{ t('countdown.calendar.lunar') }}
              </button>
            </div>

            <div class="cd-pill-group">
              <button
                type="button"
                class="cd-pill"
                :class="allDay ? 'is-on' : ''"
                @click="allDay = true"
              >
                {{ t('countdown.form.allDay') }}
              </button>
              <button
                type="button"
                class="cd-pill"
                :class="!allDay ? 'is-on' : ''"
                @click="allDay = false"
              >
                {{ t('countdown.form.specificTime') }}
              </button>
            </div>
          </div>
        </div>

        <!-- 公历日期选择器 -->
        <div v-if="calendarType === 'solar'" class="flex flex-wrap items-center gap-2">
          <input
            v-model="solarDateStr"
            type="date"
            min="1900-01-01"
            max="2199-12-31"
            class="cd-native-input"
          />
          <input
            v-if="!allDay"
            v-model="timeOfDay"
            type="time"
            class="cd-native-input w-28"
          />
          <span v-if="solarToLunarPreview" class="text-[11px] text-c-muted">
            {{ t('countdown.form.lunarPreview', { lunar: solarToLunarPreview }) }}
          </span>
        </div>

        <!-- 农历年月日（含动态闰月与大小月）选择器 -->
        <div v-else class="space-y-1.5">
          <div class="flex flex-wrap items-center gap-2">
            <el-select v-model="lunarYear" size="small" filterable style="width: 112px">
              <el-option
                v-for="y in lunarYears"
                :key="y"
                :value="y"
                :label="t('countdown.form.lunarYear', { y })"
              />
            </el-select>
            <el-select v-model="lunarMonthKey" size="small" style="width: 112px">
              <el-option
                v-for="m in lunarMonthOptions"
                :key="m.key"
                :value="m.key"
                :label="m.label"
              />
            </el-select>
            <el-select v-model="lunarDay" size="small" style="width: 96px">
              <el-option
                v-for="d in lunarDayOptions"
                :key="d.day"
                :value="d.day"
                :label="d.label"
              />
            </el-select>
            <input
              v-if="!allDay"
              v-model="timeOfDay"
              type="time"
              class="cd-native-input w-28"
            />
          </div>
          <p class="text-[11px] text-c-muted">
            {{ t('countdown.form.solarPreview', { solar: lunarToSolarPreview }) }}
            <span class="mx-1.5 text-c-divider">·</span>
            <span class="text-c-placeholder">{{ t('countdown.form.lunarLeapHint') }}</span>
          </p>
        </div>

        <p v-if="allDay" class="text-[10.5px] text-c-placeholder">
          {{ t('countdown.form.allDayHint') }}
        </p>
      </section>

      <!-- 3. 重复规则与结束条件 -->
      <section class="cd-box space-y-2.5">
        <label class="cd-label">{{ t('countdown.form.repeat') }}</label>
        <div class="flex flex-wrap gap-1.5">
          <button
            v-for="m in repeatModes"
            :key="m"
            type="button"
            class="cd-chip"
            :class="repeatMode === m ? 'is-on' : ''"
            @click="repeatMode = m"
          >
            {{ t(`countdown.repeat.${m}`) }}
          </button>
        </div>

        <!-- 自定义重复细粒度面板 -->
        <div v-if="repeatMode === 'custom'" class="cd-subbox space-y-2.5">
          <div class="flex flex-wrap items-center gap-2">
            <span class="text-xs text-c-secondary">{{ t('countdown.form.intervalPrefix') }}</span>
            <el-input-number v-model="customInterval" :min="1" :max="99" size="small" style="width: 96px" />
            <div class="cd-pill-group">
              <button
                v-for="f in customFreqs"
                :key="f"
                type="button"
                class="cd-pill"
                :class="customFreq === f ? 'is-on' : ''"
                @click="customFreq = f"
              >
                {{ t(`countdown.freq.${f}`) }}
              </button>
            </div>
          </div>

          <!-- 自定义·周：多选星期 -->
          <div v-if="customFreq === 'week'" class="space-y-1.5">
            <span class="text-[11px] text-c-muted">{{ t('countdown.form.weekdays') }}</span>
            <div class="grid grid-cols-7 gap-1">
              <button
                v-for="wd in weekdayChoices"
                :key="wd"
                type="button"
                class="cd-mini-btn"
                :class="customWeekdays.includes(wd) ? 'is-on' : ''"
                @click="toggleWeekday(wd)"
              >
                {{ weekdayShortLabel(wd) }}
              </button>
            </div>
          </div>

          <!-- 自定义·月：按日期多选 或 按第几个周几 -->
          <div v-if="customFreq === 'month'" class="space-y-2">
            <div class="flex flex-wrap items-center gap-2">
              <button
                type="button"
                class="cd-chip"
                :class="customMonthMode === 'by_day' ? 'is-on' : ''"
                @click="customMonthMode = 'by_day'"
              >
                {{ t('countdown.form.monthMode.byDay') }}
              </button>
              <button
                type="button"
                class="cd-chip"
                :class="customMonthMode === 'by_nth_weekday' ? 'is-on' : ''"
                :disabled="calendarType === 'lunar'"
                @click="customMonthMode = 'by_nth_weekday'"
              >
                {{ t('countdown.form.monthMode.byNth') }}
              </button>
              <span v-if="calendarType === 'lunar'" class="text-[10.5px] text-c-placeholder">
                {{ t('countdown.form.lunarNthDisabled') }}
              </span>
            </div>

            <div v-if="customMonthMode === 'by_day'" class="grid grid-cols-7 gap-1 sm:grid-cols-10">
              <button
                v-for="d in dayChoices"
                :key="d"
                type="button"
                class="cd-mini-btn"
                :class="customMonthDays.includes(d) ? 'is-on' : ''"
                @click="toggleMonthDay(d)"
              >
                {{ calendarType === 'lunar' ? LUNAR_DAY_NAMES[d - 1] : d }}
              </button>
            </div>

            <div v-else class="flex flex-wrap items-center gap-2">
              <el-select v-model="customNthWeek" size="small" style="width: 112px">
                <el-option v-for="n in nthChoices" :key="n" :value="n" :label="nthWeekLabel(n)" />
              </el-select>
              <el-select v-model="customNthWeekday" size="small" style="width: 100px">
                <el-option v-for="wd in weekdayChoices" :key="wd" :value="wd" :label="weekdayShortLabel(wd)" />
              </el-select>
            </div>
          </div>

          <!-- 自定义·年：按多月日期 或 按多月第几个周几 -->
          <div v-if="customFreq === 'year'" class="space-y-2">
            <div class="flex flex-wrap items-center gap-2">
              <button
                type="button"
                class="cd-chip"
                :class="customYearMode === 'by_date' ? 'is-on' : ''"
                @click="customYearMode = 'by_date'"
              >
                {{ t('countdown.form.yearMode.byDate') }}
              </button>
              <button
                type="button"
                class="cd-chip"
                :class="customYearMode === 'by_nth_weekday' ? 'is-on' : ''"
                :disabled="calendarType === 'lunar'"
                @click="customYearMode = 'by_nth_weekday'"
              >
                {{ t('countdown.form.yearMode.byNth') }}
              </button>
              <span v-if="calendarType === 'lunar'" class="text-[10.5px] text-c-placeholder">
                {{ t('countdown.form.lunarNthDisabled') }}
              </span>
            </div>

            <div v-if="calendarType === 'solar'" class="space-y-1">
              <span class="text-[11px] text-c-muted">{{ t('countdown.form.months') }}</span>
              <div class="grid grid-cols-6 gap-1">
                <button
                  v-for="m in monthChoices"
                  :key="m"
                  type="button"
                  class="cd-mini-btn"
                  :class="customYearMonths.includes(m) ? 'is-on' : ''"
                  @click="toggleYearMonth(m)"
                >
                  {{ t('countdown.form.monthUnit', { m }) }}
                </button>
              </div>
            </div>

            <div v-if="customYearMode === 'by_nth_weekday' && calendarType === 'solar'" class="flex flex-wrap items-center gap-2">
              <el-select v-model="customNthWeek" size="small" style="width: 112px">
                <el-option v-for="n in nthChoices" :key="n" :value="n" :label="nthWeekLabel(n)" />
              </el-select>
              <el-select v-model="customNthWeekday" size="small" style="width: 100px">
                <el-option v-for="wd in weekdayChoices" :key="wd" :value="wd" :label="weekdayShortLabel(wd)" />
              </el-select>
            </div>
          </div>
        </div>

        <!-- 结束重复 -->
        <div v-if="repeatMode !== 'none'" class="flex flex-wrap items-center gap-2 border-t border-c-border-soft pt-2.5">
          <span class="text-[11px] text-c-muted">{{ t('countdown.form.endRepeat') }}</span>
          <div class="cd-pill-group">
            <button type="button" class="cd-pill" :class="endType === 'never' ? 'is-on' : ''" @click="endType = 'never'">
              {{ t('countdown.form.endNever') }}
            </button>
            <button type="button" class="cd-pill" :class="endType === 'until' ? 'is-on' : ''" @click="endType = 'until'">
              {{ t('countdown.form.endUntil') }}
            </button>
            <button type="button" class="cd-pill" :class="endType === 'count' ? 'is-on' : ''" @click="endType = 'count'">
              {{ t('countdown.form.endCount') }}
            </button>
          </div>

          <input
            v-if="endType === 'until'"
            v-model="endUntil"
            type="date"
            min="1900-01-01"
            max="2199-12-31"
            class="cd-native-input"
          />
          <template v-else-if="endType === 'count'">
            <el-input-number v-model="endCount" :min="1" :max="99" size="small" style="width: 96px" />
            <span class="text-[10.5px] text-c-placeholder">{{ t('countdown.form.endCountHint') }}</span>
          </template>
        </div>

        <!-- 未来 3 次触发日期预览 -->
        <div class="rounded-md bg-c-fill-faint px-2.5 py-2 text-[11px]">
          <div class="flex items-center justify-between text-c-muted">
            <span>{{ t('countdown.form.previewTitle') }}</span>
            <span v-if="previewError" class="text-c-danger">{{ previewError }}</span>
          </div>
          <div v-if="previewList.length" class="mt-1.5 flex flex-wrap gap-1.5">
            <span
              v-for="(p, idx) in previewList"
              :key="`${p.solarDate}-${idx}`"
              class="inline-flex items-center gap-1 rounded border border-c-border-soft bg-c-surface-2 px-2 py-0.5 font-mono text-[10.5px] text-c-secondary"
            >
              <span>{{ p.solarDate }}{{ p.timeOfDay ? ` ${p.timeOfDay}` : '' }}</span>
              <span v-if="p.lunarLabel" class="font-sans text-c-placeholder">({{ p.lunarLabel }})</span>
            </span>
          </div>
          <p v-else-if="!previewError" class="mt-1 text-c-placeholder">{{ t('countdown.form.previewEmpty') }}</p>
        </div>
      </section>

      <!-- 4. 提醒设置（最多 5 条叠加） -->
      <section class="cd-box space-y-2.5">
        <div class="flex items-center justify-between gap-2">
          <label class="cd-label flex items-center gap-1">
            <el-icon :size="12"><Bell /></el-icon>
            <span>{{ t('countdown.form.reminders') }}</span>
          </label>
          <span class="font-mono text-[10.5px] text-c-placeholder">
            {{ t('countdown.form.remindersLimit', { count: reminders.length }) }}
          </span>
        </div>

        <!-- 已选提醒标签 -->
        <div v-if="reminders.length" class="flex flex-wrap gap-1.5">
          <span
            v-for="(rem, idx) in reminders"
            :key="`${rem.preset}-${rem.value}-${rem.unit}-${idx}`"
            class="cd-rem-tag"
          >
            <span>{{ formatReminderText(rem) }}</span>
            <button type="button" class="cd-rem-remove" @click="removeReminder(idx)">
              <el-icon :size="10"><Close /></el-icon>
            </button>
          </span>
        </div>

        <!-- 预设快选 -->
        <div class="flex flex-wrap gap-1.5">
          <button
            v-for="p in REMINDER_PRESETS"
            :key="p.preset"
            type="button"
            class="cd-chip"
            :class="hasReminderSec(reminderOffsetSec(p)) ? 'is-on' : ''"
            @click="togglePresetReminder(p)"
          >
            {{ formatReminderText(p) }}
          </button>
        </div>

        <!-- 自定义提前提醒 -->
        <div class="flex flex-wrap items-center gap-2 border-t border-c-border-soft pt-2">
          <span class="text-[11px] text-c-muted">{{ t('countdown.form.customReminderPrefix') }}</span>
          <el-input-number v-model="customRemVal" :min="1" :max="365" size="small" style="width: 92px" />
          <el-select v-model="customRemUnit" size="small" style="width: 96px">
            <el-option
              v-for="u in reminderUnits"
              :key="u"
              :value="u"
              :label="t(`countdown.rem.unit.${u}`)"
            />
          </el-select>
          <el-button size="small" :disabled="reminders.length >= MAX_REMINDERS" @click="addCustomReminder">
            <el-icon class="mr-0.5"><Plus /></el-icon>
            {{ t('countdown.form.addReminder') }}
          </el-button>
        </div>
      </section>

      <!-- 5. 仪表盘置顶与备注 -->
      <section class="cd-box space-y-2.5">
        <div class="flex items-start justify-between gap-3">
          <div>
            <p class="cd-label">{{ t('countdown.form.pinToDashboard') }}</p>
            <p class="mt-0.5 text-[10.5px] text-c-placeholder">{{ t('countdown.form.pinHint') }}</p>
          </div>
          <el-switch v-model="pinned" size="small" />
        </div>

        <div>
          <label class="cd-label">{{ t('countdown.form.note') }}</label>
          <el-input
            v-model="note"
            class="mt-1"
            type="textarea"
            :rows="2"
            :maxlength="4000"
            :placeholder="t('countdown.form.notePlaceholder')"
          />
        </div>
      </section>
    </div>

    <template #footer>
      <div class="flex justify-end gap-2">
        <el-button @click="emit('update:visible', false)">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="saving" @click="onSubmit">
          {{ isEdit ? t('common.save') : t('common.create') }}
        </el-button>
      </div>
    </template>
  </el-dialog>
</template>

<style scoped>
.cd-form {
  max-height: 70vh;
  overflow-y: auto;
  padding-right: 4px;
  scrollbar-width: thin;
}

.cd-label {
  display: block;
  font-size: 11.5px;
  font-weight: 500;
  color: var(--c-secondary);
}

.cd-box {
  border-radius: 9px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface);
  padding: 10px 12px;
}

.cd-subbox {
  border-radius: 7px;
  border: 1px dashed var(--c-border);
  background: var(--c-surface-2);
  padding: 9px 10px;
}

.cd-seg-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  height: 32px;
  border-radius: 7px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface);
  color: var(--c-secondary);
  font-size: 12px;
  transition: background-color 140ms ease, border-color 140ms ease, color 140ms ease;
}

.cd-seg-btn:hover {
  background: var(--c-hover);
  color: var(--c-strong);
}

.cd-seg-dot {
  width: 6px;
  height: 6px;
  border-radius: 9999px;
}

.cd-seg-btn.is-schedule .cd-seg-dot { background: rgb(var(--ac-emerald-400)); }
.cd-seg-btn.is-anniversary .cd-seg-dot { background: rgb(var(--ac-amber-400)); }
.cd-seg-btn.is-birthday .cd-seg-dot { background: rgb(var(--ac-rose-400)); }
.cd-seg-btn.is-countdown .cd-seg-dot { background: rgb(var(--ac-sky-300)); }

.cd-seg-btn.is-active {
  border-color: rgb(var(--ac-brand-400) / 0.55);
  background: rgb(var(--ac-brand-400) / 0.12);
  color: var(--c-strong);
  font-weight: 500;
}

.cd-pill-group {
  display: inline-flex;
  border-radius: 7px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-fill-faint);
  padding: 2px;
  gap: 2px;
}

.cd-pill {
  border-radius: 5px;
  padding: 2px 9px;
  font-size: 11px;
  line-height: 18px;
  color: var(--c-muted);
  transition: background-color 120ms ease, color 120ms ease;
}

.cd-pill:hover {
  color: var(--c-strong);
}

.cd-pill.is-on {
  background: var(--c-surface-2);
  color: var(--c-strong);
  font-weight: 500;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.08);
}

.cd-native-input {
  height: 28px;
  border-radius: 6px;
  border: 1px solid var(--c-border);
  background: var(--c-surface-2);
  padding: 0 8px;
  color: var(--c-text);
  font-family: ui-monospace, monospace;
  font-size: 12px;
}

.cd-native-input:focus {
  outline: none;
  border-color: rgb(var(--ac-brand-400));
}

.cd-chip {
  border-radius: 9999px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-fill-faint);
  padding: 2px 10px;
  font-size: 11px;
  line-height: 18px;
  color: var(--c-secondary);
  transition: background-color 140ms ease, border-color 140ms ease, color 140ms ease;
}

.cd-chip:hover:not(:disabled) {
  border-color: var(--c-border-strong);
  background: var(--c-fill);
  color: var(--c-strong);
}

.cd-chip:disabled {
  opacity: 0.42;
  cursor: not-allowed;
}

.cd-chip.is-on {
  border-color: rgb(var(--ac-brand-400) / 0.55);
  background: rgb(var(--ac-brand-400) / 0.14);
  color: rgb(var(--ac-brand-300));
  font-weight: 500;
}

.cd-mini-btn {
  height: 26px;
  border-radius: 5px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface);
  color: var(--c-secondary);
  font-size: 10.5px;
  transition: background-color 120ms ease, border-color 120ms ease, color 120ms ease;
}

.cd-mini-btn:hover {
  background: var(--c-fill);
  color: var(--c-strong);
}

.cd-mini-btn.is-on {
  border-color: rgb(var(--ac-brand-400) / 0.6);
  background: rgb(var(--ac-brand-400) / 0.16);
  color: rgb(var(--ac-brand-300));
  font-weight: 600;
}

.cd-rem-tag {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  border-radius: 9999px;
  border: 1px solid rgb(var(--ac-brand-400) / 0.45);
  background: rgb(var(--ac-brand-400) / 0.12);
  padding: 2px 8px;
  font-size: 11px;
  color: rgb(var(--ac-brand-300));
}

.cd-rem-remove {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 9999px;
  width: 14px;
  height: 14px;
  color: inherit;
  opacity: 0.75;
}

.cd-rem-remove:hover {
  opacity: 1;
  background: rgb(var(--ac-brand-400) / 0.22);
}
</style>

<script setup lang="ts">
/**
 * 任务下方的独立打卡卡片。
 *
 * 打卡与「完成任务」完全独立：开启周期后每天最多一次，可补签过去的自然日，
 * 撤销时后端按原流水冲正灵石与修为。连续天数只用于奖励递增，不写回任务状态。
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Calendar, CircleCheck, Plus, RefreshLeft } from '@element-plus/icons-vue'
import {
  checkinTask,
  clearCheckinPlan,
  loadCheckinDetail,
  setCheckinPlan,
  subscribeTodoEvents,
  undoCheckin,
} from '@/api/todo'
import { checkinRewardText } from '@/utils/game-rules'
import type { TodoCheckinDetail, TodoCheckinRecord } from '@/types/todo'

const props = defineProps<{
  taskId: number
  priority: number
  depth?: number
}>()

const detail = ref<TodoCheckinDetail | null>(null)
const busy = ref(false)
const period = ref(7)
const showBackfill = ref(false)
const backfillDay = ref('')
const today = ref('')
let unsubscribe: (() => void) | null = null

function ymd(d: Date): string {
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

function shiftDay(day: string, offset: number): string {
  const d = new Date(`${day}T00:00:00`)
  d.setDate(d.getDate() + offset)
  return ymd(d)
}

async function load(): Promise<void> {
  today.value = ymd(new Date())
  detail.value = await loadCheckinDetail(props.taskId)
}

onMounted(async () => {
  await load()
  unsubscribe = subscribeTodoEvents({ onUpdated: () => void load() })
})

onBeforeUnmount(() => {
  unsubscribe?.()
  unsubscribe = null
})

const periodOptions = [
  { value: 7, label: '7 天' },
  { value: 30, label: '30 天' },
  { value: 0, label: '无限制' },
]

const plan = computed(() => detail.value?.plan ?? null)
const nextStreak = computed(() => detail.value?.nextAward.streak ?? 1)
const nextReward = computed(() => checkinRewardText(props.priority, nextStreak.value))
const canCheckinToday = computed(
  () => !!plan.value && !detail.value?.checkedToday && detail.value?.remainingDays !== 0,
)
const periodText = computed(() => {
  const p = plan.value
  if (!p) return ''
  if (!p.periodDays) return `无限制 · 自 ${p.startDay} 起`
  return `${p.startDay} → ${p.endDay} · 剩 ${detail.value?.remainingDays ?? 0} 天`
})

/** 最近 7 天：已打卡可点撤销，未打卡的过去日期可直接补签 */
const recentDays = computed(() => {
  if (!detail.value || !plan.value) return []
  const byDay = new Map(detail.value.records.map((r) => [r.day, r]))
  const out: Array<{ day: string; label: string; record?: TodoCheckinRecord; enabled: boolean }> = []
  for (let offset = -6; offset <= 0; offset += 1) {
    const day = shiftDay(today.value, offset)
    const record = byDay.get(day)
    const inPlan =
      day >= plan.value.startDay && (!plan.value.endDay || day <= plan.value.endDay)
    out.push({
      day,
      label: offset === 0 ? '今' : `${Number(day.slice(8))}`,
      record,
      enabled: inPlan && (!!record || day < today.value),
    })
  }
  return out
})

const backfillMin = computed(() => plan.value?.startDay ?? '')
const backfillMax = computed(() => (today.value ? shiftDay(today.value, -1) : ''))

async function openPlan(): Promise<void> {
  busy.value = true
  try {
    await setCheckinPlan(props.taskId, period.value)
    await load()
    ElMessage.success('打卡周期已开启')
  } finally {
    busy.value = false
  }
}

async function closePlan(): Promise<void> {
  try {
    await ElMessageBox.confirm('关闭后历史与热力图会保留，但无法继续打卡。确定关闭打卡周期？', '关闭打卡', {
      confirmButtonText: '关闭',
      cancelButtonText: '取消',
      type: 'warning',
    })
  } catch {
    return
  }
  busy.value = true
  try {
    await clearCheckinPlan(props.taskId)
    await load()
  } finally {
    busy.value = false
  }
}

async function doCheckin(day = ''): Promise<void> {
  busy.value = true
  try {
    const record = await checkinTask(props.taskId, day)
    ElMessage.success(`打卡成功 · +${record.stone} 灵石 +${record.cultivation} 修为`)
    if (day) {
      showBackfill.value = false
      backfillDay.value = ''
    }
    await load()
  } finally {
    busy.value = false
  }
}

async function doUndo(record: TodoCheckinRecord): Promise<void> {
  try {
    await ElMessageBox.confirm(
      `撤销 ${record.day} 的打卡将冲回 ${record.stone} 灵石与 ${record.cultivation} 修为，确定继续？`,
      '撤销打卡',
      { confirmButtonText: '撤销', cancelButtonText: '取消', type: 'warning' },
    )
  } catch {
    return
  }
  busy.value = true
  try {
    await undoCheckin(record.id)
    await load()
    ElMessage.success('已撤销打卡并冲正奖励')
  } finally {
    busy.value = false
  }
}

function onRecentClick(item: { day: string; record?: TodoCheckinRecord; enabled: boolean }): void {
  if (!item.enabled || busy.value) return
  if (item.record) void doUndo(item.record)
  else void doCheckin(item.day)
}
</script>

<template>
  <div class="todo-checkin" :style="{ marginLeft: `${Math.min(depth ?? 0, 3) * 12}px` }">
    <!-- 未开启：选周期后开启 -->
    <div v-if="!plan" class="checkin-setup">
      <span class="checkin-tag"><el-icon :size="11"><Calendar /></el-icon>打卡</span>
      <select v-model.number="period" class="checkin-select" title="打卡周期">
        <option v-for="opt in periodOptions" :key="opt.value" :value="opt.value">{{ opt.label }}</option>
      </select>
      <button type="button" class="checkin-btn is-primary" :disabled="busy" @click="openPlan">
        <el-icon :size="11"><Plus /></el-icon>开启
      </button>
      <span class="checkin-hint">每天独立打卡，连续可得递增灵石与修为</span>
    </div>

    <!-- 已开启：状态 + 今日打卡 -->
    <template v-else>
      <div class="checkin-head">
        <span class="checkin-tag"><el-icon :size="11"><Calendar /></el-icon>打卡</span>
        <span class="checkin-period" :title="periodText">{{ periodText }}</span>
        <span v-if="detail?.remainingDays === 0" class="checkin-expired">已到期</span>
        <button type="button" class="checkin-link" :disabled="busy" title="关闭打卡周期" @click="closePlan">
          关闭
        </button>
      </div>

      <div class="checkin-body">
        <div class="checkin-streak">
          <span class="checkin-streak-num font-mono tabular-nums">{{ detail?.currentStreak ?? 0 }}</span>
          <span class="checkin-streak-label">连续 · 最长 {{ detail?.bestStreak ?? 0 }}</span>
        </div>
        <div class="checkin-award">
          <span class="checkin-award-label">下次可得</span>
          <span class="checkin-award-value">{{ nextReward }}</span>
        </div>
        <button
          v-if="canCheckinToday"
          type="button"
          class="checkin-btn is-primary"
          :disabled="busy"
          @click="doCheckin()"
        >
          <el-icon :size="11"><CircleCheck /></el-icon>今日打卡
        </button>
        <span v-else class="checkin-done">今日已打卡</span>
        <button
          type="button"
          class="checkin-btn"
          :disabled="busy || detail?.remainingDays === 0"
          title="补签过去的自然日"
          @click="showBackfill = !showBackfill"
        >
          补签
        </button>
      </div>

      <div v-if="showBackfill" class="checkin-backfill">
        <input v-model="backfillDay" type="date" class="checkin-date" :min="backfillMin" :max="backfillMax" />
        <button
          type="button"
          class="checkin-btn is-primary"
          :disabled="busy || !backfillDay"
          @click="doCheckin(backfillDay)"
        >
          确认补签
        </button>
      </div>

      <div class="checkin-recent">
        <button
          v-for="item in recentDays"
          :key="item.day"
          type="button"
          class="checkin-day"
          :class="{ 'is-on': !!item.record, 'is-muted': !item.enabled }"
          :disabled="!item.enabled || busy"
          :title="item.record ? `${item.day} 已打卡，点击撤销` : `${item.day} 未打卡，点击补签`"
          @click="onRecentClick(item)"
        >
          {{ item.label }}
        </button>
        <span v-if="detail?.records.length" class="checkin-recent-tip">
          <el-icon :size="10"><RefreshLeft /></el-icon>点格子可撤销 / 补签
        </span>
      </div>
    </template>
  </div>
</template>

<style scoped>
.todo-checkin {
  margin-top: 4px;
  padding: 7px 10px 8px;
  border: 1px solid var(--c-border-soft);
  border-radius: 10px;
  background: var(--c-surface-2);
  color: var(--c-secondary);
  font-size: 11px;
}
.checkin-setup,
.checkin-head,
.checkin-body,
.checkin-backfill,
.checkin-recent {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.checkin-tag {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: var(--c-strong);
  font-weight: 600;
}
.checkin-select,
.checkin-date {
  height: 22px;
  padding: 0 6px;
  border: 1px solid var(--c-border-soft);
  border-radius: 6px;
  background: var(--c-surface);
  color: var(--c-strong);
  font-size: 10.5px;
  outline: none;
}
.checkin-date {
  color-scheme: inherit;
}
.checkin-btn,
.checkin-link {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  height: 22px;
  padding: 0 8px;
  border: 1px solid var(--c-border-soft);
  border-radius: 6px;
  background: var(--c-surface);
  color: var(--c-secondary);
  font-size: 10.5px;
  cursor: pointer;
  transition: background 160ms ease, color 160ms ease;
}
.checkin-btn:hover:not(:disabled),
.checkin-link:hover:not(:disabled) {
  background: var(--c-fill);
  color: var(--c-strong);
}
.checkin-btn.is-primary {
  background: var(--c-strong);
  border-color: var(--c-strong);
  color: var(--c-bg);
}
.checkin-btn.is-primary:hover:not(:disabled) {
  opacity: 0.86;
  color: var(--c-bg);
}
.checkin-btn:disabled,
.checkin-link:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}
.checkin-link {
  height: 20px;
  padding: 0 4px;
  margin-left: auto;
  border-color: transparent;
  background: transparent;
}
.checkin-hint,
.checkin-recent-tip {
  color: var(--c-placeholder);
  font-size: 10px;
}
.checkin-period {
  overflow: hidden;
  max-width: 260px;
  color: var(--c-muted);
  font-size: 10px;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.checkin-expired {
  padding: 0 5px;
  border-radius: 4px;
  background: var(--c-fill-faint);
  color: var(--c-muted);
  font-size: 10px;
}
.checkin-body {
  margin-top: 6px;
}
.checkin-streak {
  display: inline-flex;
  align-items: baseline;
  gap: 4px;
}
.checkin-streak-num {
  color: var(--c-strong);
  font-size: 16px;
  font-weight: 650;
  line-height: 1;
}
.checkin-streak-label,
.checkin-award-label {
  color: var(--c-placeholder);
  font-size: 10px;
}
.checkin-award {
  display: inline-flex;
  align-items: baseline;
  gap: 4px;
}
.checkin-award-value {
  color: var(--c-strong);
  font-size: 10.5px;
}
.checkin-done {
  color: var(--c-placeholder);
  font-size: 10.5px;
}
.checkin-recent {
  margin-top: 6px;
  gap: 4px;
}
.checkin-day {
  min-width: 24px;
  height: 20px;
  padding: 0 4px;
  border: 1px solid var(--c-border-soft);
  border-radius: 5px;
  background: var(--c-surface);
  color: var(--c-muted);
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 9.5px;
  cursor: pointer;
}
.checkin-day.is-on {
  background: rgb(var(--ac-brand-400) / 0.26);
  border-color: rgb(var(--ac-brand-400) / 0.45);
  color: var(--c-strong);
}
.checkin-day.is-muted {
  opacity: 0.35;
  cursor: not-allowed;
}
</style>

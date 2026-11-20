<script setup lang="ts">
/**
 * 资源对照组：同一指标下「整机」与「工作台自身」各一块 StageGauge。
 *
 * 拆成组件是为了避免 HomeView 里再出现一段几乎相同的 DOM——原页面
 * 「整机资源三卡」与「工作台自身占用三卡」结构逐行雷同，改一处要同步两处。
 * 这里用一个 v-for 就把三组（CPU / 工作集 / 专用显存）收口。
 */
import StageGauge from './StageGauge.vue'

/** 与 HomeView 的 GaugeSpec 结构兼容（结构化类型，无需跨文件 import） */
interface GaugeLike {
  value: number
  max: number
  format: (v: number) => string
  sub?: string
  tickFormat?: (v: number) => string
  tickCount?: number
  zones?: { upTo: number; color: string }[]
  accent?: string
}

const props = defineProps<{
  title: string
  whole: GaugeLike | null
  self: GaugeLike | null
  wholeReady: boolean
  selfReady: boolean
  note?: string
  wholeLabel?: string
  selfLabel?: string
  wholeHint?: string
  selfHint?: string
}>()
</script>

<template>
  <section class="rise wb-panel px-4 pb-3 pt-3">
    <div class="flex items-baseline justify-between gap-2">
      <h3 class="wb-section-title">{{ title }}</h3>
      <span v-if="note" class="shrink-0 text-[10px] text-c-placeholder" :title="note">{{ note }}</span>
    </div>

    <div class="mt-2 grid grid-cols-2 gap-2.5">
      <div class="min-w-0 rounded-lg bg-c-fill-faint px-1.5 py-1.5">
        <div class="mb-0.5 truncate text-center text-[10px] text-c-muted">
          {{ wholeLabel ?? '整机' }}
          <span v-if="wholeHint" class="ml-0.5 text-c-placeholder">· {{ wholeHint }}</span>
        </div>
        <div class="h-[128px]">
          <StageGauge v-if="whole && wholeReady" v-bind="whole" compact />
          <div v-else class="flex h-full items-center justify-center text-[11px] text-c-placeholder">—</div>
        </div>
      </div>

      <div class="min-w-0 rounded-lg bg-c-fill-faint px-1.5 py-1.5">
        <div class="mb-0.5 truncate text-center text-[10px] text-c-muted">
          {{ selfLabel ?? '工作台自身' }}
          <span v-if="selfHint" class="ml-0.5 text-c-placeholder">· {{ selfHint }}</span>
        </div>
        <div class="h-[128px]">
          <StageGauge v-if="self && selfReady" v-bind="self" compact />
          <div v-else class="flex h-full items-center justify-center text-[11px] text-c-placeholder">—</div>
        </div>
      </div>
    </div>
  </section>
</template>

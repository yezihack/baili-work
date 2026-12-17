<script setup lang="ts">
/**
 * 分区筛选标签（全部 / 今天 / 即将 / 逾期 / 无日期）。
 *
 * 选中态不是给按钮换底色，而是一块与容器同高的指示片在按钮之间滑动——
 * 位移与宽度都走 spring 缓动，切换时视觉上「滑过去」而不是「闪一下」。
 * 位置靠测量真实 DOM 得到，所以文字长度、计数变化都不会错位。
 */
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'

import type { TodoFilterTab } from '@/types/todo'

const props = defineProps<{ modelValue: string; tabs: TodoFilterTab[] }>()
const emit = defineEmits<{ (e: 'update:modelValue', value: string): void }>()

const wrapEl = ref<HTMLElement | null>(null)
const indicator = ref({ left: 0, width: 0 })
const ready = ref(false)
const btnEls: HTMLElement[] = []

function setBtn(el: unknown, index: number): void {
  if (el instanceof HTMLElement) btnEls[index] = el
}

function measure(): void {
  const wrap = wrapEl.value
  if (!wrap) return
  const index = props.tabs.findIndex((t) => t.key === props.modelValue)
  const el = btnEls[index]
  if (!el) return
  indicator.value = { left: el.offsetLeft, width: el.offsetWidth }
}

watch(
  () => [props.modelValue, props.tabs.map((t) => `${t.key}:${t.label}:${t.count}`).join('|')],
  () => void nextTick(measure),
)

let observer: ResizeObserver | undefined
onMounted(() => {
  void nextTick(() => {
    measure()
    // 首帧不播动画，避免进页面时指示片从左侧「飞」过来
    requestAnimationFrame(() => (ready.value = true))
  })
  if (typeof ResizeObserver !== 'undefined' && wrapEl.value) {
    observer = new ResizeObserver(() => measure())
    observer.observe(wrapEl.value)
  }
})
onBeforeUnmount(() => observer?.disconnect())
</script>

<template>
  <div ref="wrapEl" class="relative flex items-center gap-0.5 rounded-lg bg-c-fill-faint p-0.5">
    <span
      class="pointer-events-none absolute inset-y-0.5 rounded-md bg-c-surface-3 ring-1 ring-c-border-strong/50"
      :class="ready ? 'indicator' : ''"
      :style="{ transform: `translateX(${indicator.left}px)`, width: `${indicator.width}px` }"
    />
    <button
      v-for="(tab, i) in tabs"
      :key="tab.key"
      :ref="(el) => setBtn(el, i)"
      type="button"
      class="relative z-10 flex items-center gap-1 rounded-md px-2 py-[3px] text-[11px] transition-colors duration-150"
      :class="
        modelValue === tab.key
          ? 'text-c-strong'
          : 'text-c-placeholder hover:text-c-secondary'
      "
      @click="emit('update:modelValue', tab.key)"
    >
      {{ tab.label }}
      <span class="font-mono text-[10px] tabular-nums opacity-60">{{ tab.count }}</span>
    </button>
  </div>
</template>

<style scoped>
.indicator {
  transition:
    transform 200ms cubic-bezier(0.16, 1, 0.3, 1),
    width 200ms cubic-bezier(0.16, 1, 0.3, 1);
}
</style>

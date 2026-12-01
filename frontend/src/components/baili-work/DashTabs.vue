<script setup lang="ts">
/**
 * 仪表盘分区切换（总览 / 榜单 / 端口 / GPU）
 *
 * 选中态不是换底色，而是一块与容器内沿同高的指示片在按钮之间滑过去——
 * 与 TODO 的过滤标签同一套语言，切换时有连贯感而不是「闪一下」。
 * 位置靠测量真实 DOM 得到，中文字宽变化也不会错位。
 */
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'

const props = defineProps<{
  modelValue: string
  tabs: readonly { key: string; label: string; icon: string }[]
}>()
const emit = defineEmits<{ (e: 'update:modelValue', value: string): void }>()

const wrapEl = ref<HTMLElement | null>(null)
const indicator = ref({ left: 0, width: 0 })
const ready = ref(false)
const btnEls: HTMLElement[] = []

function setBtn(el: unknown, index: number): void {
  if (el instanceof HTMLElement) btnEls[index] = el
}

function measure(): void {
  const index = props.tabs.findIndex((t) => t.key === props.modelValue)
  const el = btnEls[index]
  if (!el) return
  indicator.value = { left: el.offsetLeft, width: el.offsetWidth }
}

watch(
  () => props.modelValue,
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
  <div
    ref="wrapEl"
    class="relative flex items-center gap-0.5 rounded-xl border border-c-border-soft bg-c-surface p-1 shadow-[inset_0_1px_0_rgba(255,255,255,0.04)]"
  >
    <span
      class="pointer-events-none absolute inset-y-1 rounded-lg bg-c-surface-3 ring-1 ring-inset ring-c-border-strong/40"
      :class="ready ? 'indicator' : ''"
      :style="{ transform: `translateX(${indicator.left}px)`, width: `${indicator.width}px` }"
    >
      <!-- 指示片顶沿的极细高光：让它看起来是「浮」起来的实体，而不是涂色块 -->
      <span class="absolute inset-x-2 top-0 h-px bg-white/10" />
    </span>

    <button
      v-for="(t, i) in tabs"
      :key="t.key"
      :ref="(el) => setBtn(el, i)"
      type="button"
      class="relative z-10 flex items-center rounded-lg px-3 py-1.5 text-xs transition-colors duration-150 focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-c-border-strong"
      :class="modelValue === t.key ? 'text-c-strong' : 'text-c-muted hover:text-c-secondary'"
      @click="emit('update:modelValue', t.key)"
    >
      <el-icon
        class="mr-1.5 text-[12px] transition-opacity duration-150"
        :class="modelValue === t.key ? 'opacity-90' : 'opacity-50'"
      >
        <component :is="t.icon" />
      </el-icon>
      {{ t.label }}
    </button>

    <div class="ml-auto flex items-center gap-2 pr-2">
      <slot name="trailing" />
    </div>
  </div>
</template>

<style scoped>
.indicator {
  transition:
    transform 260ms cubic-bezier(0.16, 1, 0.3, 1),
    width 260ms cubic-bezier(0.16, 1, 0.3, 1);
}
</style>

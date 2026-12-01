<script setup lang="ts">
/**
 * 仪表条（MeterBar）
 *
 * 仪表盘上「CPU / 内存 / 显存」三类占用的读数条。刻意不做粗胖的彩色胶囊，
 * 而是仪器面板的逻辑：细条 + 25/50/75 三道刻痕 + 右端点光点，
 * 让读数看起来是「被测量出来的」而不是「被画上去的」。
 *
 * 静默微动：只有在读数真的变化时才扫过一道高光，首帧与轮询无变化都不动，
 * 避免每 10 秒抢一次视线。
 */
import { computed, onMounted, ref, watch } from 'vue'

const props = withDefaults(
  defineProps<{
    /** 0–100 的占用百分比 */
    percent: number
    /** 条体本色（hex），与图表调色板同源 */
    color: string
    /** 无有效读数：条置灰、光点隐藏 */
    ready?: boolean
  }>(),
  { ready: true },
)

/** 夹紧到 [0,100]，同时挡掉 NaN */
const pct = computed(() => {
  const v = Number(props.percent)
  if (!Number.isFinite(v)) return 0
  return Math.max(0, Math.min(100, v))
})

const width = computed(() => (props.ready ? `${pct.value}%` : '0%'))

/** 左端半透明 → 右端全色，让条的「能量方向」朝右，读数越大越亮 */
const fill = computed(
  () => `linear-gradient(90deg, ${alpha(props.color, 0.34)} 0%, ${alpha(props.color, 0.62)} 55%, ${props.color} 100%)`,
)

const glow = computed(() => `0 0 10px ${alpha(props.color, 0.75)}, 0 0 2px ${alpha(props.color, 0.9)}`)

function alpha(hex: string, a: number): string {
  const h = hex.replace('#', '')
  const full = h.length === 3 ? h.replace(/(.)/g, '$1$1') : h
  const n = Number.parseInt(full, 16)
  if (!Number.isFinite(n)) return hex
  return `rgba(${(n >> 16) & 255},${(n >> 8) & 255},${n & 255},${a})`
}

// ---- 变化扫光 -------------------------------------------------------------
// 首帧不扫（进页面的入场已经够热闹），只有后续轮询读数变化才扫一次。

const scanKey = ref(0)
let primed = false

onMounted(() => {
  // 首轮数据到达时 percent 从 0 跳到真实值，这一下不扫
  requestAnimationFrame(() => (primed = true))
})

watch(pct, (to, from) => {
  if (!primed) return
  if (!props.ready || to === from) return
  scanKey.value += 1
})
</script>

<template>
  <div class="relative">
    <div class="relative h-[6px] w-full overflow-hidden rounded-full bg-c-fill">
      <!-- 刻痕：25 / 50 / 75，用面板底色切断填充，形成分段读数 -->
      <span class="absolute inset-y-0 left-1/4 z-10 w-px bg-c-surface/80" />
      <span class="absolute inset-y-0 left-1/2 z-10 w-px bg-c-surface/80" />
      <span class="absolute inset-y-0 left-3/4 z-10 w-px bg-c-surface/80" />

      <div
        class="meter-fill h-full rounded-full"
        :style="{ width, background: ready ? fill : 'transparent' }"
      />

      <span v-if="scanKey" :key="scanKey" class="meter-scan" :style="{ background: alpha(color, 0.55) }" />
    </div>

    <!-- 端点光点：放在裁切层之外，量程跑满时不会被切掉 -->
    <span
      v-if="ready && pct > 0.4"
      class="meter-tip"
      :style="{ left: width, background: color, boxShadow: glow }"
    />
  </div>
</template>

<style scoped>
.meter-fill {
  transition: width 780ms cubic-bezier(0.16, 1, 0.3, 1);
}

.meter-tip {
  position: absolute;
  top: 50%;
  width: 6px;
  height: 6px;
  margin-left: -3px;
  border-radius: 9999px;
  transform: translateY(-50%);
  transition:
    left 780ms cubic-bezier(0.16, 1, 0.3, 1),
    opacity 240ms ease;
  pointer-events: none;
}

/* 读数变化时扫过的一道高光：只闪一次，不循环 */
.meter-scan {
  position: absolute;
  inset: 0 auto 0 0;
  width: 26%;
  filter: blur(3px);
  animation: meter-scan 720ms cubic-bezier(0.16, 1, 0.3, 1) forwards;
  pointer-events: none;
}

@keyframes meter-scan {
  from {
    transform: translateX(-40%);
    opacity: 0;
  }

  30% {
    opacity: 0.9;
  }

  to {
    transform: translateX(360%);
    opacity: 0;
  }
}
</style>

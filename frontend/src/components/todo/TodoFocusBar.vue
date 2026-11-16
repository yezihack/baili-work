<script setup lang="ts">
/**
 * 进行中任务的进度条（纯展示）。
 *
 * 视觉规则：
 *   - 底色是极淡的填充（c-fill），进度段是品牌色渐变，末端有一颗带光晕的「头」；
 *   - 一条高光每隔 2.2 秒从左往右扫一遍，让静止的进度条也有呼吸感；
 *   - 最后 20%（urgent）转琥珀色并略快呼吸，到点（expired）转玫红并整体脉冲，提示「该表态了」；
 *   - 每秒的宽度跳变用 transform/width 的过渡补平，看起来是连续推进而不是一格一格跳。
 *
 * 数字与文案都由调用方给，组件只负责「怎么好看」。
 */
import { computed } from 'vue'

const props = withDefaults(
  defineProps<{
    /** 0..100 */
    percent: number
    /** 高度：sm 用于任务行内嵌，md 用于卡片主进度条 */
    size?: 'sm' | 'md' | 'lg'
    /** 到点后停在满格但改为警示色 */
    expired?: boolean
    /** 最后 20% 的告急态 */
    urgent?: boolean
    /** 暂停 / 非进行中的历史进度（淡出处理） */
    muted?: boolean
  }>(),
  { size: 'md', expired: false, urgent: false, muted: false },
)

const width = computed(() => `${Math.min(100, Math.max(0, props.percent))}%`)
const tone = computed(() => {
  if (props.expired) return 'expired'
  if (props.urgent) return 'urgent'
  return 'normal'
})
</script>

<template>
  <div
    class="focus-bar"
    :class="[`is-${size}`, `is-${tone}`, muted ? 'is-muted' : '']"
    role="progressbar"
    :aria-valuenow="Math.round(percent)"
    aria-valuemin="0"
    aria-valuemax="100"
  >
    <div class="focus-bar__fill" :style="{ width }">
      <span class="focus-bar__shine" aria-hidden="true" />
      <span class="focus-bar__head" aria-hidden="true" />
    </div>
  </div>
</template>

<style scoped>
.focus-bar {
  position: relative;
  width: 100%;
  overflow: hidden;
  border-radius: 999px;
  background: var(--c-fill);
  box-shadow: inset 0 0 0 1px var(--c-border-soft);
}

.is-sm {
  height: 3px;
}
.is-md {
  height: 6px;
}
.is-lg {
  height: 8px;
}

.focus-bar__fill {
  position: relative;
  height: 100%;
  border-radius: 999px;
  background: linear-gradient(
    90deg,
    rgb(var(--ac-brand-500) / 0.85),
    rgb(var(--ac-brand-400)),
    rgb(var(--ac-brand-300))
  );
  box-shadow: 0 0 12px -4px rgb(var(--ac-brand-400) / 0.85);
  /* 每秒 tick 一次宽度：用 1s 线性过渡把跳变补成连续推进 */
  transition:
    width 1000ms linear,
    background-color 240ms ease,
    box-shadow 240ms ease;
  will-change: width;
}

/* 高光扫过：静止时也有「还在跑」的感觉 */
.focus-bar__shine {
  position: absolute;
  inset: 0;
  border-radius: inherit;
  background: linear-gradient(
    90deg,
    transparent 0%,
    rgb(255 255 255 / 0.55) 45%,
    rgb(255 255 255 / 0.9) 50%,
    rgb(255 255 255 / 0.55) 55%,
    transparent 100%
  );
  background-size: 42% 100%;
  background-repeat: no-repeat;
  animation: focus-shine 2.2s cubic-bezier(0.45, 0, 0.55, 1) infinite;
  opacity: 0.55;
  mix-blend-mode: screen;
  pointer-events: none;
}

/* 末端光点：进度推进时有一点「牵引」感 */
.focus-bar__head {
  position: absolute;
  right: -1px;
  top: 50%;
  height: calc(100% + 6px);
  width: 3px;
  border-radius: 999px;
  transform: translateY(-50%);
  background: rgb(var(--ac-brand-300));
  box-shadow:
    0 0 8px 2px rgb(var(--ac-brand-300) / 0.75),
    0 0 18px 4px rgb(var(--ac-brand-400) / 0.45);
  animation: focus-head 2.2s cubic-bezier(0.45, 0, 0.55, 1) infinite;
}

@keyframes focus-shine {
  0% {
    background-position: -60% 0;
  }
  100% {
    background-position: 160% 0;
  }
}

@keyframes focus-head {
  0%,
  100% {
    opacity: 0.55;
    transform: translateY(-50%) scaleY(0.8);
  }
  50% {
    opacity: 1;
    transform: translateY(-50%) scaleY(1);
  }
}

/* ----- 告急：最后 20% ----- */
.is-urgent .focus-bar__fill {
  background: linear-gradient(
    90deg,
    rgb(var(--ac-amber-500) / 0.85),
    rgb(var(--ac-amber-400)),
    rgb(var(--ac-amber-300))
  );
  box-shadow: 0 0 14px -4px rgb(var(--ac-amber-400) / 0.9);
}
.is-urgent .focus-bar__head {
  background: rgb(var(--ac-amber-300));
  box-shadow:
    0 0 8px 2px rgb(var(--ac-amber-300) / 0.8),
    0 0 18px 4px rgb(var(--ac-amber-400) / 0.5);
  animation-duration: 1.4s;
}
.is-urgent .focus-bar__shine {
  animation-duration: 1.6s;
}

/* ----- 到点：满格 + 整体脉冲 ----- */
.is-expired .focus-bar__fill {
  background: linear-gradient(
    90deg,
    rgb(var(--ac-rose-500) / 0.9),
    rgb(var(--ac-rose-400)),
    rgb(var(--ac-rose-300))
  );
  box-shadow: 0 0 16px -3px rgb(var(--ac-rose-400) / 0.9);
  animation: focus-pulse 1.6s ease-in-out infinite;
}
.is-expired .focus-bar__head {
  background: rgb(var(--ac-rose-300));
  box-shadow:
    0 0 8px 2px rgb(var(--ac-rose-300) / 0.85),
    0 0 20px 6px rgb(var(--ac-rose-400) / 0.55);
}
.is-expired .focus-bar__shine {
  opacity: 0.3;
}

@keyframes focus-pulse {
  0%,
  100% {
    filter: brightness(1);
  }
  50% {
    filter: brightness(1.22);
  }
}

/* ----- 停表 / 只读态：不做动画，只留一道静态进度 ----- */
.is-muted .focus-bar__fill {
  background: rgb(var(--ac-brand-400) / 0.35);
  box-shadow: none;
}
.is-muted .focus-bar__shine,
.is-muted .focus-bar__head {
  display: none;
}

@media (prefers-reduced-motion: reduce) {
  .focus-bar__fill,
  .focus-bar__shine,
  .focus-bar__head,
  .is-expired .focus-bar__fill {
    animation: none;
    transition: width 400ms ease;
  }
  .focus-bar__shine {
    display: none;
  }
}
</style>

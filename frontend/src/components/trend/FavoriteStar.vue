<script setup lang="ts">
/**
 * 收藏星标。
 *
 * 之前用的是 Element Plus 的 Star：收藏与未收藏都是同一个空心轮廓，只换颜色，
 * 且与旁边的魔法棒、外链箭头线重不一致——三个图标像从三套图标库拼出来的。
 *
 * 这里重画成一条精确五角星路径（24 网格，外半径 9.3、内半径 3.72，
 * 顶点正朝上），两态共用完全相同的几何：
 *   - 未收藏：1.5 细描边空心，中性色；
 *   - 已收藏：同一颗星从中心涨成实心，圆角描边把尖角收住，染品牌琥珀。
 * 填充由 scale(.55) 长到 1，整颗星再极轻地弹一下，同时散开一圈 300ms 的光晕——
 * 让「收藏」这个动作有落点，但不抢行内已有的花瓣特效。
 *
 * 纯展示：pointer-events:none，点击一律交给外层 button。
 */
import { nextTick, onBeforeUnmount, ref, watch } from 'vue'

/**
 * 圆角五角星：中心 (12,12)，外半径 9、内半径 3.85，顶点正朝上。
 *
 * 十个角各沿相邻边退 0.95 后用一段二次贝塞尔切圆，所以尖角是「收」住的，
 * 不是靠 stroke-linejoin 在栅格化时碰运气磨圆——15px 下也立得住。
 */
const STAR_PATH =
  'M12.34 3.89 L13.92 8.00 Q14.26 8.89 15.21 8.94 L19.61 9.17 Q20.56 9.22 19.82 9.82 ' +
  'L16.40 12.59 Q15.66 13.19 15.91 14.11 L17.04 18.36 Q17.29 19.28 16.49 18.76 ' +
  'L12.80 16.37 Q12.00 15.85 11.20 16.37 L7.51 18.76 Q6.71 19.28 6.96 18.36 ' +
  'L8.09 14.11 Q8.34 13.19 7.60 12.59 L4.18 9.82 Q3.44 9.22 4.39 9.17 ' +
  'L8.79 8.94 Q9.74 8.89 10.08 8.00 L11.66 3.89 Q12.00 3.00 12.34 3.89 Z'

const props = withDefaults(
  defineProps<{
    on: boolean
    size?: number
    /** accent = 已收藏的琥珀；neutral = 只当「星」这个符号用（如星标计数） */
    tone?: 'accent' | 'neutral'
  }>(),
  { size: 16, tone: 'accent' },
)

/**
 * 每次 false → true 都重播一次轻弹与光晕。
 * 先同步落 false、等 nextTick 真正渲染掉旧 class，再置 true，动画才会重新触发；
 * pulse 作为光晕节点的 key，保证连续快速切换时节点确实被重建。
 * 不用 rAF：标签页隐藏时 rAF 停摆，动效会一直卡在「未播完」的状态。
 */
const justOn = ref(false)
const pulse = ref(0)
let timer: number | undefined

watch(
  () => props.on,
  async (v, prev) => {
    if (!v || prev) return
    justOn.value = false
    await nextTick()
    pulse.value++
    justOn.value = true
    window.clearTimeout(timer)
    timer = window.setTimeout(() => (justOn.value = false), 340)
  },
)

onBeforeUnmount(() => window.clearTimeout(timer))
</script>

<template>
  <span
    class="fav-icon"
    :class="[on ? 'is-on' : '', justOn ? 'just-on' : '', tone === 'neutral' ? 'is-neutral' : '']"
    :style="`--sz:${size}px`"
    aria-hidden="true"
  >
    <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
      <path class="star-outline" :d="STAR_PATH" />
      <path class="star-core" :d="STAR_PATH" />
    </svg>
    <i v-if="justOn" :key="pulse" class="halo" />
  </span>
</template>

<style scoped>
.fav-icon {
  position: relative;
  display: inline-grid;
  place-items: center;
  width: var(--sz);
  height: var(--sz);
  /* 未收藏时继承按钮色，hover 跟着一起变亮；已收藏才锁成琥珀 */
  pointer-events: none;
  user-select: none;
  transition: color 180ms ease;
}

.is-on {
  color: rgb(var(--ac-brand-400));
}

.is-neutral.is-on {
  color: var(--c-placeholder);
}

svg {
  width: 100%;
  height: 100%;
  overflow: visible;
  transform-origin: center;
  transition: transform 160ms cubic-bezier(0.16, 1, 0.3, 1);
}

.fav-icon:active svg {
  transform: scale(0.88);
}

.star-outline,
.star-core {
  stroke: currentColor;
  stroke-linejoin: round;
  stroke-linecap: round;
  transform-box: view-box;
  transform-origin: 12px 12px;
}

/* 空心轮廓：1.5 与操作区另外两枚图标严格同线重 */
.star-outline {
  fill: none;
  stroke-width: 1.5;
  opacity: 1;
  transition: opacity 160ms ease;
}

.is-on .star-outline {
  opacity: 0;
}

/* 实心星：描边比轮廓细一档，让尖角被圆化、边缘不发毛 */
.star-core {
  fill: currentColor;
  stroke-width: 1;
  opacity: 0;
  transform: scale(0.55);
  transition:
    opacity 180ms ease,
    transform 280ms cubic-bezier(0.16, 1, 0.3, 1);
}

.is-on .star-core {
  opacity: 0.94;
  transform: none;
}

/* 切换为「已收藏」时整颗星极轻地弹一下；取消收藏不播 */
.just-on svg {
  animation: star-pop 300ms cubic-bezier(0.16, 1, 0.3, 1);
}

@keyframes star-pop {
  0% {
    transform: scale(0.82);
  }

  55% {
    transform: scale(1.14);
  }

  100% {
    transform: scale(1);
  }
}

/* 一圈极淡的光晕，只在刚收藏时散开一次 */
.halo {
  position: absolute;
  inset: -3px;
  border: 1px solid currentColor;
  border-radius: 50%;
  opacity: 0;
  animation: halo-out 340ms cubic-bezier(0.16, 1, 0.3, 1) forwards;
}

@keyframes halo-out {
  0% {
    opacity: 0.42;
    transform: scale(0.42);
  }

  100% {
    opacity: 0;
    transform: scale(1.55);
  }
}

@media (prefers-reduced-motion: reduce) {
  .fav-icon,
  svg,
  .star-outline,
  .star-core {
    transition: none;
  }

  .just-on svg,
  .halo {
    animation: none;
  }
}
</style>

<script setup lang="ts">
/**
 * 投屏图标：三条同心圆弧 + 实心三角形（尖朝上），AirPlay/投屏的通用符号。
 *
 * Element Plus 的 Monitor 是显示器造型，与投屏语义不符，故手绘 SVG。
 * 全部用 currentColor 填充/描边，随按钮的 hover、投屏中高亮状态自然变色；
 * 纯展示、pointer-events:none，点击交给外层按钮。
 */
withDefaults(defineProps<{ size?: number }>(), { size: 18 })
</script>

<template>
  <span class="cast-icon" :style="`--sz:${size}px`" aria-hidden="true">
    <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
      <!-- 三条同心圆弧，圆心在底部中央 (12,17)，只画上半圈 -->
      <path d="M4.2 12.6 A8.4 8.4 0 0 1 19.8 12.6" />
      <path d="M6.9 14 A5.7 5.7 0 0 1 17.1 14" />
      <path d="M9.6 15.4 A3 3 0 0 1 14.4 15.4" />
      <!-- 实心三角形，尖朝上位于圆弧下方 -->
      <path class="cast-triangle" d="M12 13.2 L5.8 21.6 H18.2 Z" />
    </svg>
  </span>
</template>

<style scoped>
.cast-icon {
  display: inline-grid;
  width: var(--sz);
  height: var(--sz);
  place-items: center;
  pointer-events: none;
  user-select: none;
}
svg {
  width: 100%;
  height: 100%;
  overflow: visible;
}
svg path {
  stroke: currentColor;
  stroke-width: 1.7;
  stroke-linecap: round;
}
.cast-triangle {
  fill: currentColor;
  stroke-width: 1.2;
  stroke-linejoin: round;
}
</style>

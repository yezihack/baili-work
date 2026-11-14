<script setup lang="ts">
import { computed } from 'vue'

/**
 * 「已收藏」方形印章。
 *
 * 放在仓库卡片标题行的末尾，是参与布局的行内元素（不是绝对定位浮层），
 * 因此内容会自动为它让位，不会像斜贴条那样盖住仓库名。
 * 视觉上是一枚微倾的小方印：双线边框 + 半透明印色 + 盖章式入场动画。
 * 纯装饰，pointer-events:none 不拦截点击；读屏由星标按钮的 title 承担状态说明。
 *
 * size：边长（px）。收藏页用默认 42；榜单行内空间紧，用 30 的小印。
 */
const props = withDefaults(defineProps<{ label?: string; size?: number }>(), {
  label: '已收藏',
  size: 42,
})

/**
 * 小尺寸时线宽与字号同比收细。
 *
 * 印面边长的一半要留给三个字，字号按 0.3 边长取（26px → 7.8px），
 * 再夹到 7.5~11 之间，避免 21px 那种小印把「已收藏」挤成一团墨。
 */
const stampStyle = computed(() => {
  const s = props.size
  const font = Math.min(11, Math.max(8, s * 0.32))
  return [
    `width:${s}px`,
    `height:${s}px`,
    `font-size:${font}px`,
    `border-width:${s <= 32 ? 1.5 : 2}px`,
    `outline-offset:${s <= 32 ? -4 : -5}px`,
  ].join(';')
})

/**
 * 小印只盖两个字。
 *
 * 26px 的印面塞不下「已收藏」三个字（7.8px 的汉字会糊成一团墨），
 * 去掉「已」只留「收藏」，每个字 9px 才立得住——真印也更常见两个字。
 */
const shownText = computed(() => (props.size <= 32 ? props.label.replace(/^已/, '') : props.label))
</script>

<template>
  <span class="fav-stamp" :style="stampStyle" aria-hidden="true">{{ shownText }}</span>
</template>

<style scoped>
.fav-stamp {
  display: inline-flex;
  flex: none;
  align-items: center;
  justify-content: center;
  box-sizing: border-box;
  width: 42px;
  height: 42px;
  transform: rotate(-8deg);
  border: 2px solid rgba(239, 159, 39, 0.78);
  outline: 1px solid rgba(239, 159, 39, 0.38);
  outline-offset: -5px;
  border-radius: 3px;
  background: rgba(239, 159, 39, 0.1);
  color: rgb(var(--ac-brand-400));
  font-size: 11px;
  line-height: 1.15;
  font-weight: 500;
  letter-spacing: 0;
  text-align: center;
  white-space: nowrap;
  pointer-events: none;
  user-select: none;
  animation: fav-stamp-in 180ms ease-out both;
}

/* 像盖章一样由大压到正常 */
@keyframes fav-stamp-in {
  from {
    opacity: 0;
    transform: rotate(-8deg) scale(1.3);
  }
  to {
    opacity: 1;
    transform: rotate(-8deg) scale(1);
  }
}

@media (prefers-reduced-motion: reduce) {
  .fav-stamp {
    animation: none;
  }
}
</style>

<script setup lang="ts">
/**
 * 「已收藏」胶带贴条。
 *
 * 斜 45° 贴在仓库卡片左上角，半透明琥珀色 + 虚线撕边，模拟和纸胶带。
 * 使用约定：挂在卡片内部，卡片需要 relative + overflow-hidden 才能裁掉贴条伸出角外的部分。
 * 纯装饰，pointer-events:none 不拦截卡片上任何点击；读屏由星标按钮的 title 承担状态说明。
 */
withDefaults(defineProps<{ label?: string }>(), { label: '已收藏' })
</script>

<template>
  <span class="fav-tape" aria-hidden="true">{{ label }}</span>
</template>

<style scoped>
.fav-tape {
  position: absolute;
  top: 12px;
  left: -26px;
  z-index: 2;
  display: block;
  width: 112px;
  padding: 3px 0;
  transform: rotate(-45deg);
  background: rgba(239, 159, 39, 0.34);
  border-top: 1px dashed rgba(250, 238, 218, 0.5);
  border-bottom: 1px dashed rgba(250, 238, 218, 0.5);
  color: #faeecf;
  font-size: 11px;
  line-height: 16px;
  font-weight: 500;
  letter-spacing: 1px;
  text-align: center;
  white-space: nowrap;
  pointer-events: none;
  user-select: none;
  text-shadow: 0 1px 2px rgba(0, 0, 0, 0.65);
  animation: fav-tape-in 200ms ease-out both;
}

@keyframes fav-tape-in {
  from {
    opacity: 0;
    transform: rotate(-45deg) scale(0.88);
  }
  to {
    opacity: 1;
    transform: rotate(-45deg) scale(1);
  }
}

@media (prefers-reduced-motion: reduce) {
  .fav-tape {
    animation: none;
  }
}
</style>

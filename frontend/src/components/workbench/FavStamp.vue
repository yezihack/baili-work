<script setup lang="ts">
/**
 * 「已收藏」方形印章。
 *
 * 放在仓库卡片标题行的末尾，是参与布局的行内元素（不是绝对定位浮层），
 * 因此内容会自动为它让位，不会像斜贴条那样盖住仓库名。
 * 视觉上是一枚微倾的小方印：双线边框 + 半透明印色 + 盖章式入场动画。
 * 纯装饰，pointer-events:none 不拦截点击；读屏由星标按钮的 title 承担状态说明。
 */
withDefaults(defineProps<{ label?: string }>(), { label: '已收藏' })
</script>

<template>
  <span class="fav-stamp" aria-hidden="true">{{ label }}</span>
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

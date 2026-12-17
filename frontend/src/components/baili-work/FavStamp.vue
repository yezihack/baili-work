<script setup lang="ts">
/**
 * 「收藏」方形印章 —— 收藏页的页面铭牌。
 *
 * 之前它也被缩到 26px 塞进榜单行的标题里，结果双线描边在小印面糊成毛边、
 * 硬编码的橙色在明暗两套主题下长得一模一样（都不跟令牌走），而且和同一行的
 * 星标重复表达同一个状态。现在只保留大尺寸用法：放在收藏页标题旁，作为这一页
 * 的身份标记；行内的收藏状态统一交给 FavoriteStar。
 *
 * 视觉上是一枚微倾的小方印：外描边 + 内细框 + 极淡印泥底色。
 * 纯装饰，pointer-events:none 不拦截点击；状态说明由星标按钮的 title 承担。
 */
import { computed } from 'vue'

import { useI18n } from '@/i18n'

const { t } = useI18n()

const props = withDefaults(defineProps<{ label?: string; size?: number }>(), {
  label: undefined,
  size: 38,
})

/** 小印面装不下完整标签时自动用短版；自定义 label 保持原有裁剪规则 */
const shownText = computed(() => {
  if (props.label !== undefined) {
    return props.size <= 32 ? props.label.replace(/^已/, '') : props.label
  }
  return props.size <= 32 ? t('trend.fav.stampShort') : t('trend.fav.stamp')
})

/** 字号按边长同比取，夹在 9~12 之间，保证任何尺寸下笔画都立得住 */
const stampStyle = computed(() => {
  const s = props.size
  const font = Math.min(12, Math.max(9, s * 0.32))
  return [`width:${s}px`, `height:${s}px`, `font-size:${font}px`].join(';')
})
</script>

<template>
  <span
    class="fav-stamp"
    :class="size <= 32 ? 'is-small' : ''"
    :style="stampStyle"
    aria-hidden="true"
  >
    {{ shownText }}
  </span>
</template>

<style scoped>
.fav-stamp {
  position: relative;
  display: inline-flex;
  flex: none;
  align-items: center;
  justify-content: center;
  box-sizing: border-box;
  width: 38px;
  height: 38px;
  transform: rotate(-7deg);
  /* 用 400 而非 500：400 在亮色是深橙、暗色是亮橙，两种底色下都立得住 */
  border: 1.5px solid rgb(var(--ac-brand-400) / 0.7);
  border-radius: 2px;
  background: rgb(var(--ac-brand-500) / 0.06);
  color: rgb(var(--ac-brand-300));
  font-weight: 600;
  line-height: 1;
  letter-spacing: 0.04em;
  text-align: center;
  white-space: nowrap;
  pointer-events: none;
  user-select: none;
  animation: fav-stamp-in 240ms cubic-bezier(0.16, 1, 0.3, 1) both;
}

/* 内细框用 ::before 而不是 outline：小尺寸能直接关掉，
   也不会像 outline-offset 那样在圆角处留下一圈毛边 */
.fav-stamp::before {
  content: '';
  position: absolute;
  inset: 3px;
  border: 1px solid rgb(var(--ac-brand-400) / 0.32);
  border-radius: 1px;
}

.is-small::before {
  display: none;
}

@keyframes fav-stamp-in {
  from {
    opacity: 0;
    transform: rotate(-7deg) scale(1.18);
  }

  to {
    opacity: 1;
    transform: rotate(-7deg) scale(1);
  }
}

@media (prefers-reduced-motion: reduce) {
  .fav-stamp {
    animation: none;
  }
}
</style>

<script setup lang="ts">
/**
 * 仓库地址复制按钮。
 *
 * 形态取向：贴在仓库名右侧的一枚小图标，而不是操作区里的第 N 个按钮——
 * 「复制地址」是读仓库名时顺手做的事，离名字越近越顺手。
 *
 *  - 常态近乎隐形（opacity 0），由所在行 hover / focus-within 唤醒，
 *    避免每行标题旁都挂一枚常亮的按钮；
 *  - 点击后图标原地换成对勾并保持 1.4s，「复制成功」这件事发生在指针所在处，
 *    比只在右上角飘一条全局提示更容易被看见；
 *  - 图标沿用操作区的 24 网格与 1.5 线重，端点圆角，与全套自绘图标同源。
 */
import { computed, onUnmounted, ref } from 'vue'
import { ElMessage } from 'element-plus'

import { useI18n } from '@/i18n'
import { copyText } from '@/utils/clipboard'

const { t } = useI18n()

const props = withDefaults(
  defineProps<{
    /** 要复制的完整地址；空串表示该行没有可用地址，按钮不渲染 */
    url: string
    /** 图标边长（px），默认与仓库名字号相称 */
    size?: number
  }>(),
  { size: 13 },
)

const copied = ref(false)
let timer: ReturnType<typeof setTimeout> | null = null

const visible = computed(() => props.url.trim().length > 0)

const label = computed(() => (copied.value ? t('common.copied') : t('trend.copy.label')))

/** 复制成功后保持对勾的时长 */
const KEEP_MS = 1400

async function onCopy(ev: MouseEvent): Promise<void> {
  // 整行里还有「点名字打开浏览器」这类行为，复制不该顺带触发它们
  ev.stopPropagation()
  ev.preventDefault()
  if (!visible.value) return
  try {
    await copyText(props.url)
    copied.value = true
    if (timer) clearTimeout(timer)
    timer = setTimeout(() => {
      copied.value = false
      timer = null
    }, KEEP_MS)
    ElMessage.success(t('trend.copy.success'))
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : t('common.copyFailed'))
  }
}

onUnmounted(() => {
  if (timer) {
    clearTimeout(timer)
    timer = null
  }
})
</script>

<template>
  <button
    v-if="visible"
    type="button"
    class="copybtn"
    :class="copied ? 'is-copied' : ''"
    :title="copied ? t('trend.copy.copiedTip') : t('trend.copy.tip', { url })"
    :aria-label="label"
    @click="onCopy"
  >
    <!-- 对勾：复制成功的就地回执 -->
    <svg
      v-if="copied"
      class="cico check"
      :style="{ width: `${size}px`, height: `${size}px` }"
      viewBox="0 0 24 24"
      aria-hidden="true"
    >
      <path d="M5.6 12.6 L9.9 16.9 L18.4 8.4" />
    </svg>
    <!-- 双页叠放：与常见「复制」符号一致，13px 下仍能读出两层 -->
    <svg
      v-else
      class="cico"
      :style="{ width: `${size}px`, height: `${size}px` }"
      viewBox="0 0 24 24"
      aria-hidden="true"
    >
      <rect x="8.4" y="8.4" width="11.4" height="11.4" rx="2.2" />
      <path d="M15.8 8.4 V6.4 A2 2 0 0 0 13.8 4.4 H6.6 A2.2 2.2 0 0 0 4.4 6.6 V13.8 A2 2 0 0 0 6.4 15.8 H8.4" />
    </svg>
  </button>
</template>

<style scoped>
.copybtn {
  display: grid;
  place-items: center;
  height: 18px;
  width: 18px;
  flex: none;
  border-radius: 4px;
  color: var(--c-placeholder);
  /* 常态隐形：由所在行的 hover / focus-within 唤醒（见榜单行与收藏行的样式） */
  opacity: 0;
  transition:
    opacity 160ms ease,
    color 140ms ease,
    background-color 140ms ease;
}

.copybtn:hover,
.copybtn:focus-visible {
  background: var(--c-hover);
  color: var(--c-text);
  opacity: 1;
}

.copybtn.is-copied {
  color: rgb(var(--ac-emerald-400));
  opacity: 1;
}

.cico {
  fill: none;
  stroke: currentColor;
  stroke-width: 1.5;
  stroke-linecap: round;
  stroke-linejoin: round;
}

/* 换成对勾时给一点回弹，确认感来自动作而不是文字 */
.check {
  animation: copy-pop 260ms cubic-bezier(0.16, 1, 0.3, 1);
}

@keyframes copy-pop {
  from {
    transform: scale(0.55);
    opacity: 0.2;
  }

  to {
    transform: scale(1);
    opacity: 1;
  }
}

@media (prefers-reduced-motion: reduce) {
  .check {
    animation: none;
  }
}
</style>

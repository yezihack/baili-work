<script setup lang="ts">
/**
 * Notion 风格选中文字浮出格式条（Bubble Toolbar）。
 * 在编辑器里拖选文本时轻柔浮出，不占用固定顶部工具栏空间。
 */
import { useI18n } from '@/i18n'

export type NoteBubbleAction = 'bold' | 'italic' | 'strike' | 'code' | 'link' | 'heading' | 'quote'

defineProps<{
  top: number
  left: number
}>()

const emit = defineEmits<{
  (e: 'action', type: NoteBubbleAction): void
}>()

const { t } = useI18n()
</script>

<template>
  <div
    class="n-bubble"
    role="toolbar"
    :style="{ top: `${top}px`, left: `${left}px` }"
    @mousedown.prevent
  >
    <button
      type="button"
      class="n-bubble__btn font-bold"
      :title="t('notes.bubble.bold')"
      @click="emit('action', 'bold')"
    >
      B
    </button>
    <button
      type="button"
      class="n-bubble__btn italic"
      :title="t('notes.bubble.italic')"
      @click="emit('action', 'italic')"
    >
      I
    </button>
    <button
      type="button"
      class="n-bubble__btn line-through"
      :title="t('notes.bubble.strike')"
      @click="emit('action', 'strike')"
    >
      S
    </button>
    <button
      type="button"
      class="n-bubble__btn font-mono text-[11px]"
      :title="t('notes.bubble.code')"
      @click="emit('action', 'code')"
    >
      &lt;/&gt;
    </button>
    <span class="n-bubble__sep" aria-hidden="true" />
    <button
      type="button"
      class="n-bubble__btn text-[11px]"
      :title="t('notes.bubble.link')"
      @click="emit('action', 'link')"
    >
      🔗
    </button>
    <button
      type="button"
      class="n-bubble__btn text-[11px] font-semibold"
      :title="t('notes.bubble.heading')"
      @click="emit('action', 'heading')"
    >
      H2
    </button>
    <button
      type="button"
      class="n-bubble__btn text-[12px]"
      :title="t('notes.bubble.quote')"
      @click="emit('action', 'quote')"
    >
      ❝
    </button>
  </div>
</template>

<style scoped>
.n-bubble {
  position: fixed;
  z-index: 55;
  display: inline-flex;
  align-items: center;
  gap: 2px;
  transform: translateX(-50%);
  border-radius: 8px;
  border: 1px solid var(--c-border-strong);
  background: var(--c-elevated);
  padding: 3px 4px;
  box-shadow: var(--c-shadow-panel);
  animation: n-bubble-in 110ms cubic-bezier(0.16, 1, 0.3, 1) both;
}

.n-bubble__btn {
  display: inline-flex;
  height: 24px;
  min-width: 26px;
  align-items: center;
  justify-content: center;
  border: 0;
  border-radius: 5px;
  background: transparent;
  padding: 0 5px;
  font-size: 12px;
  color: var(--c-secondary);
  cursor: pointer;
  transition: background-color 110ms ease, color 110ms ease;
}
.n-bubble__btn:hover {
  background: var(--c-hover);
  color: var(--c-strong);
}

.n-bubble__sep {
  height: 14px;
  width: 1px;
  margin: 0 2px;
  background: var(--c-border-soft);
}

@keyframes n-bubble-in {
  from {
    opacity: 0;
    transform: translate(-50%, 4px) scale(0.97);
  }
  to {
    opacity: 1;
    transform: translateX(-50%);
  }
}
</style>

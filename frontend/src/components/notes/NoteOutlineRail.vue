<script setup lang="ts">
/**
 * Notion 风格右侧浮动目录栏（Table of Contents Rail）。
 * 独立于正文阅读区之外，充分利用宽屏右侧留白，不压迫正文阅读宽度。
 */
import { ArrowUp } from '@element-plus/icons-vue'
import { ElIcon } from 'element-plus'
import { useI18n } from '@/i18n'
import type { NoteTocItem } from '@/utils/note-markdown'

defineProps<{
  items: NoteTocItem[]
  assetCount: number
}>()

const emit = defineEmits<{
  (e: 'jump', line: number): void
  (e: 'scroll-top'): void
}>()

const { t } = useI18n()
</script>

<template>
  <aside class="n-outline" :aria-label="t('notes.preview.outline')">
    <header class="n-outline__head">
      <span class="n-outline__eyebrow">{{ t('notes.preview.outline') }}</span>
      <button
        type="button"
        class="n-outline__top"
        :title="t('notes.preview.backTop')"
        @click="emit('scroll-top')"
      >
        <el-icon :size="11"><ArrowUp /></el-icon>
      </button>
    </header>

    <nav class="n-outline__list">
      <button
        v-for="(item, idx) in items"
        :key="`${item.line}-${idx}`"
        type="button"
        class="n-outline__item"
        :class="`is-h${item.level}`"
        :title="item.text"
        @click="emit('jump', item.line)"
      >
        {{ item.text }}
      </button>

      <p v-if="!items.length" class="n-outline__empty">{{ t('notes.preview.tocEmpty') }}</p>
    </nav>

    <footer v-if="assetCount > 0" class="n-outline__foot">
      {{ t('notes.preview.assetCount', { count: assetCount }) }}
    </footer>
  </aside>
</template>

<style scoped>
.n-outline {
  display: flex;
  width: 212px;
  flex-shrink: 0;
  flex-direction: column;
  min-height: 0;
  border-left: 1px solid var(--c-border-soft);
  background: var(--c-surface);
}

.n-outline__head {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: space-between;
  padding: 12px 14px 8px;
}

.n-outline__eyebrow {
  font-size: 10px;
  font-weight: 600;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: var(--c-placeholder);
}

.n-outline__top {
  display: inline-flex;
  height: 22px;
  width: 22px;
  align-items: center;
  justify-content: center;
  border: 0;
  border-radius: 5px;
  background: transparent;
  color: var(--c-placeholder);
  cursor: pointer;
  transition: background-color 140ms ease, color 140ms ease;
}
.n-outline__top:hover {
  background: var(--c-hover);
  color: var(--c-strong);
}

.n-outline__list {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  padding: 2px 10px 14px;
}

.n-outline__item {
  display: block;
  width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  border: 0;
  border-left: 2px solid transparent;
  border-radius: 0 6px 6px 0;
  background: transparent;
  padding: 4px 8px;
  font-size: 12px;
  line-height: 1.45;
  color: var(--c-secondary);
  text-align: left;
  cursor: pointer;
  transition: background-color 130ms ease, color 130ms ease, border-color 130ms ease;
}
.n-outline__item:hover {
  border-left-color: rgb(var(--ac-brand-400) / 0.7);
  background: var(--c-hover);
  color: var(--c-strong);
}
.n-outline__item.is-h1 {
  font-weight: 600;
  color: var(--c-strong);
}
.n-outline__item.is-h2 {
  padding-left: 16px;
}
.n-outline__item.is-h3 {
  padding-left: 26px;
  font-size: 11.5px;
  color: var(--c-muted);
}

.n-outline__empty {
  padding: 8px 6px;
  font-size: 11px;
  line-height: 1.5;
  color: var(--c-placeholder);
}

.n-outline__foot {
  flex-shrink: 0;
  border-top: 1px solid var(--c-border-soft);
  padding: 8px 14px;
  font-size: 11px;
  color: var(--c-placeholder);
}
</style>

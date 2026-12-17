<script setup lang="ts">
/**
 * Notion 风格 `/` 斜杠块命令面板。
 * 悬浮在编辑光标附近，支持 ↑/↓/Enter/Esc 键盘操作与点选插入。
 */
import { useI18n } from '@/i18n'

export interface NoteSlashCommand {
  id: string
  glyph: string
  label: string
  description: string
  syntax: string
  keywords: string[]
}

defineProps<{
  commands: NoteSlashCommand[]
  activeIndex: number
  top: number
  left: number
}>()

const emit = defineEmits<{
  (e: 'select', command: NoteSlashCommand): void
  (e: 'hover', index: number): void
}>()

const { t } = useI18n()
</script>

<template>
  <div
    class="n-slash-menu"
    role="listbox"
    :aria-label="t('notes.slash.heading')"
    :style="{ top: `${top}px`, left: `${left}px` }"
    @mousedown.prevent
  >
    <div class="n-slash-menu__head">{{ t('notes.slash.heading') }}</div>

    <div v-if="commands.length" class="n-slash-menu__list">
      <button
        v-for="(cmd, idx) in commands"
        :key="cmd.id"
        type="button"
        role="option"
        :aria-selected="idx === activeIndex"
        class="n-slash-item"
        :class="{ 'is-active': idx === activeIndex }"
        @mouseenter="emit('hover', idx)"
        @click="emit('select', cmd)"
      >
        <span class="n-slash-item__glyph">{{ cmd.glyph }}</span>
        <span class="min-w-0 flex-1">
          <span class="n-slash-item__label">{{ cmd.label }}</span>
          <span class="n-slash-item__desc">{{ cmd.description }}</span>
        </span>
        <span class="n-slash-item__syntax">{{ cmd.syntax }}</span>
      </button>
    </div>

    <div v-else class="n-slash-menu__empty">{{ t('notes.slash.empty') }}</div>
  </div>
</template>

<style scoped>
.n-slash-menu {
  position: fixed;
  z-index: 60;
  width: 286px;
  max-height: 310px;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  border-radius: 10px;
  border: 1px solid var(--c-border-strong);
  background: var(--c-elevated);
  box-shadow: var(--c-shadow-panel);
  animation: n-pop-in 120ms cubic-bezier(0.16, 1, 0.3, 1) both;
}

.n-slash-menu__head {
  flex-shrink: 0;
  border-bottom: 1px solid var(--c-border-soft);
  padding: 6px 10px;
  font-size: 10px;
  font-weight: 600;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: var(--c-placeholder);
}

.n-slash-menu__list {
  flex: 1;
  overflow-y: auto;
  padding: 4px;
}

.n-slash-item {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 9px;
  border: 0;
  border-radius: 7px;
  background: transparent;
  padding: 6px 8px;
  text-align: left;
  cursor: pointer;
  transition: background-color 110ms ease;
}
.n-slash-item.is-active {
  background: var(--c-hover);
}

.n-slash-item__glyph {
  display: inline-flex;
  height: 28px;
  width: 28px;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  border-radius: 6px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface);
  font-family: var(--wb-mono, ui-monospace, monospace);
  font-size: 11px;
  font-weight: 600;
  color: var(--c-strong);
}

.n-slash-item__label {
  display: block;
  font-size: 12.5px;
  font-weight: 500;
  line-height: 1.3;
  color: var(--c-strong);
}
.n-slash-item__desc {
  display: block;
  margin-top: 1px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 10.5px;
  color: var(--c-muted);
}

.n-slash-item__syntax {
  flex-shrink: 0;
  border-radius: 4px;
  background: var(--c-fill-faint);
  padding: 1px 5px;
  font-family: var(--wb-mono, ui-monospace, monospace);
  font-size: 10px;
  color: var(--c-placeholder);
}

.n-slash-menu__empty {
  padding: 18px 12px;
  text-align: center;
  font-size: 12px;
  color: var(--c-placeholder);
}

@keyframes n-pop-in {
  from {
    opacity: 0;
    transform: translateY(-4px) scale(0.985);
  }
  to {
    opacity: 1;
    transform: none;
  }
}
</style>

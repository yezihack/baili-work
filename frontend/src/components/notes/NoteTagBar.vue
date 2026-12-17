<script setup lang="ts">
/**
 * Notion 风格内联属性标签条：
 * 取代死板的逗号分隔表单输入框，直接呈现柔和分色胶囊，
 * 点「+ 添加标签」原地输入并支持已有标签补全，Backspace 回退删最后一个标签。
 */
import { computed, nextTick, ref } from 'vue'
import { Plus } from '@element-plus/icons-vue'
import { ElIcon } from 'element-plus'
import { useI18n } from '@/i18n'
import { isImeComposing } from '@/utils/ime'
import { noteTagTone } from '@/utils/note-helpers'

const props = defineProps<{
  tags: string[]
  suggestions: string[]
}>()

const emit = defineEmits<{
  (e: 'update:tags', next: string[]): void
}>()

const { t } = useI18n()

const adding = ref(false)
const draft = ref('')
const inputEl = ref<HTMLInputElement | null>(null)

const availableSuggestions = computed(() => {
  const existing = new Set(props.tags)
  const q = draft.value.trim().toLowerCase()
  return props.suggestions
    .filter((tag) => !existing.has(tag))
    .filter((tag) => !q || tag.toLowerCase().includes(q))
    .slice(0, 6)
})

function openInput(): void {
  adding.value = true
  draft.value = ''
  void nextTick(() => inputEl.value?.focus())
}

function addTag(raw: string): void {
  const pieces = raw
    .split(/[,，]/)
    .map((s) => s.trim())
    .filter(Boolean)
  if (!pieces.length) return
  const next = Array.from(new Set([...props.tags, ...pieces]))
  emit('update:tags', next)
  draft.value = ''
}

function removeTag(tag: string): void {
  emit(
    'update:tags',
    props.tags.filter((item) => item !== tag),
  )
}

function onKeydown(event: KeyboardEvent): void {
  if (isImeComposing(event)) return
  if (event.key === 'Enter') {
    event.preventDefault()
    if (draft.value.trim()) addTag(draft.value)
    adding.value = false
    draft.value = ''
  } else if (event.key === ',' || event.key === '，') {
    event.preventDefault()
    addTag(draft.value)
  } else if (event.key === 'Escape') {
    adding.value = false
    draft.value = ''
  } else if (event.key === 'Backspace' && draft.value === '' && props.tags.length > 0) {
    removeTag(props.tags[props.tags.length - 1])
  }
}

function onBlur(): void {
  if (draft.value.trim()) addTag(draft.value)
  // 留一点时间让下拉建议按钮的 mousedown 触发
  window.setTimeout(() => {
    adding.value = false
    draft.value = ''
  }, 120)
}
</script>

<template>
  <div class="n-tag-bar">
    <span class="n-tag-bar__label">{{ t('notes.prop.tags') }}</span>

    <div class="n-tag-bar__pills">
      <span
        v-for="tag in tags"
        :key="tag"
        class="n-prop-tag"
        :class="`is-${noteTagTone(tag)}`"
      >
        <span>{{ tag }}</span>
        <button
          type="button"
          class="n-prop-tag__x"
          :aria-label="t('notes.prop.removeTag', { tag })"
          @click="removeTag(tag)"
        >
          ×
        </button>
      </span>

      <div v-if="adding" class="n-tag-input-wrap">
        <input
          ref="inputEl"
          v-model="draft"
          type="text"
          spellcheck="false"
          class="n-tag-input"
          :placeholder="t('notes.prop.tagInputPlaceholder')"
          @keydown="onKeydown"
          @blur="onBlur"
        />
        <div v-if="availableSuggestions.length" class="n-tag-suggest">
          <button
            v-for="sug in availableSuggestions"
            :key="sug"
            type="button"
            class="n-tag-suggest__item"
            @mousedown.prevent="addTag(sug)"
          >
            <span class="n-prop-tag" :class="`is-${noteTagTone(sug)}`">{{ sug }}</span>
          </button>
        </div>
      </div>

      <button v-else type="button" class="n-tag-add-btn" @click="openInput">
        <el-icon :size="10.5"><Plus /></el-icon>
        <span>{{ t('notes.prop.addTag') }}</span>
      </button>
    </div>
  </div>
</template>

<style scoped>
.n-tag-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.n-tag-bar__label {
  min-width: 44px;
  font-size: 12px;
  color: var(--c-placeholder);
  user-select: none;
}

.n-tag-bar__pills {
  display: flex;
  min-width: 0;
  flex: 1;
  flex-wrap: wrap;
  align-items: center;
  gap: 5px;
}

.n-prop-tag {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  border-radius: 5px;
  padding: 1px 7px;
  font-size: 11.5px;
  line-height: 19px;
  background: var(--c-fill);
  color: var(--c-secondary);
}
.n-prop-tag.is-amber { background: rgb(var(--ac-amber-400) / 0.14); color: rgb(var(--ac-amber-300)); }
.n-prop-tag.is-sky { background: rgb(var(--ac-sky-300) / 0.14); color: rgb(var(--ac-sky-300)); }
.n-prop-tag.is-emerald { background: rgb(var(--ac-emerald-400) / 0.14); color: rgb(var(--ac-emerald-300)); }
.n-prop-tag.is-violet { background: rgb(var(--ac-violet-300) / 0.14); color: rgb(var(--ac-violet-300)); }
.n-prop-tag.is-rose { background: rgb(var(--ac-rose-400) / 0.14); color: rgb(var(--ac-rose-300)); }

.n-prop-tag__x {
  border: 0;
  background: transparent;
  padding: 0 1px;
  font-size: 12px;
  line-height: 1;
  color: inherit;
  opacity: 0.45;
  cursor: pointer;
  transition: opacity 120ms ease;
}
.n-prop-tag:hover .n-prop-tag__x {
  opacity: 0.9;
}

.n-tag-add-btn {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  border: 1px dashed transparent;
  border-radius: 5px;
  background: transparent;
  padding: 1px 6px;
  font-size: 11.5px;
  line-height: 19px;
  color: var(--c-placeholder);
  cursor: pointer;
  transition: background-color 140ms ease, color 140ms ease, border-color 140ms ease;
}
.n-tag-add-btn:hover {
  border-color: var(--c-border);
  background: var(--c-fill-faint);
  color: var(--c-secondary);
}

.n-tag-input-wrap {
  position: relative;
}

.n-tag-input {
  width: 132px;
  border: 1px solid rgb(var(--ac-brand-400) / 0.55);
  border-radius: 5px;
  background: var(--c-surface-2);
  padding: 1px 7px;
  font-size: 11.5px;
  line-height: 19px;
  color: var(--c-strong);
  outline: none;
}

.n-tag-suggest {
  position: absolute;
  left: 0;
  top: calc(100% + 4px);
  z-index: 30;
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 150px;
  border-radius: 8px;
  border: 1px solid var(--c-border-strong);
  background: var(--c-elevated);
  padding: 4px;
  box-shadow: var(--c-shadow-panel);
}

.n-tag-suggest__item {
  display: flex;
  width: 100%;
  align-items: center;
  border: 0;
  border-radius: 5px;
  background: transparent;
  padding: 4px 6px;
  text-align: left;
  cursor: pointer;
}
.n-tag-suggest__item:hover {
  background: var(--c-hover);
}
</style>

<script setup lang="ts">
/**
 * Notion 风格左侧笔记侧栏：
 *   - 顶部紧凑搜索框 + 新建页面按钮 + 收起开关；
 *   - 柔和分色标签快筛条；
 *   - 按更新时间自动分层（今天 / 近 7 天 / 近 30 天 / 更早）的页面列表，
 *     悬浮显示快速移入回收站图标，默认保持极简干净；
 *   - 底部固定入口：篇数统计 + 直达「回收站」。
 */
import { computed } from 'vue'
import { Delete, Document, DocumentAdd, Fold, Search } from '@element-plus/icons-vue'
import { ElIcon } from 'element-plus'
import { useI18n } from '@/i18n'
import type { NoteSummary } from '@/types/notes'
import { groupNotesByTime, noteTagTone } from '@/utils/note-helpers'
import { relativeTime } from '@/utils/time'

const props = defineProps<{
  items: NoteSummary[]
  selectedId: number
  keyword: string
  activeTag: string
  allTags: string[]
}>()

const emit = defineEmits<{
  (e: 'update:keyword', value: string): void
  (e: 'update:activeTag', value: string): void
  (e: 'select', id: number): void
  (e: 'create'): void
  (e: 'delete', id: number): void
  (e: 'collapse'): void
  (e: 'open-trash'): void
}>()

const { t } = useI18n()

const groupedNotes = computed(() => groupNotesByTime(props.items))

function groupLabel(key: 'today' | 'week' | 'month' | 'earlier'): string {
  return t(`notes.group.${key}`)
}
</script>

<template>
  <aside class="n-sidebar" :aria-label="t('notes.nav.root')">
    <!-- 顶部栏：搜索 + 新建 + 折叠 -->
    <div class="n-sidebar__top">
      <label class="n-sidebar__search">
        <el-icon :size="12" class="shrink-0 text-c-placeholder"><Search /></el-icon>
        <input
          :value="keyword"
          type="text"
          spellcheck="false"
          :placeholder="t('notes.sidebar.searchPlaceholder')"
          class="n-sidebar__search-input"
          @input="emit('update:keyword', ($event.target as HTMLInputElement).value)"
          @keydown.esc="emit('update:keyword', '')"
        />
        <button
          v-if="keyword"
          type="button"
          class="n-sidebar__clear"
          :aria-label="t('common.clear')"
          @click="emit('update:keyword', '')"
        >
          ×
        </button>
      </label>

      <button
        type="button"
        class="n-sidebar__icon-btn is-primary"
        :title="t('notes.sidebar.new')"
        :aria-label="t('notes.sidebar.new')"
        @click="emit('create')"
      >
        <el-icon :size="13"><DocumentAdd /></el-icon>
      </button>

      <button
        type="button"
        class="n-sidebar__icon-btn"
        :title="t('notes.sidebar.collapseTip')"
        :aria-label="t('notes.sidebar.collapseTip')"
        @click="emit('collapse')"
      >
        <el-icon :size="13"><Fold /></el-icon>
      </button>
    </div>

    <!-- 标签快筛条 -->
    <div v-if="allTags.length" class="n-sidebar__tags">
      <button
        type="button"
        class="n-tag-filter"
        :class="activeTag === '' ? 'is-on' : ''"
        @click="emit('update:activeTag', '')"
      >
        {{ t('notes.nav.allTags') }}
      </button>
      <button
        v-for="tag in allTags"
        :key="tag"
        type="button"
        class="n-tag-filter"
        :class="[`is-${noteTagTone(tag)}`, activeTag === tag ? 'is-on' : '']"
        @click="emit('update:activeTag', activeTag === tag ? '' : tag)"
      >
        <span class="n-tag-filter__dot" aria-hidden="true" />
        <span>{{ tag }}</span>
      </button>
    </div>

    <!-- 按时间分层的页面列表 -->
    <div class="n-sidebar__list">
      <template v-if="groupedNotes.length">
        <section v-for="group in groupedNotes" :key="group.key" class="n-sidebar__group">
          <header class="n-sidebar__group-head">
            <span>{{ groupLabel(group.key) }}</span>
            <span class="font-mono text-[10px] tabular-nums opacity-70">{{ group.items.length }}</span>
          </header>

          <div class="space-y-0.5">
            <div
              v-for="item in group.items"
              :key="item.id"
              class="n-page-row group"
              :class="{ 'is-active': item.id === selectedId }"
              role="button"
              tabindex="0"
              @click="emit('select', item.id)"
              @keydown.enter.prevent="emit('select', item.id)"
            >
              <div class="n-page-row__top">
                <el-icon :size="13" class="n-page-row__icon"><Document /></el-icon>
                <span class="n-page-row__title">{{ item.title || t('notes.untitled') }}</span>
                <button
                  type="button"
                  class="n-page-row__del"
                  :title="t('notes.topbar.moveToTrash')"
                  :aria-label="t('notes.topbar.moveToTrash')"
                  @click.stop="emit('delete', item.id)"
                >
                  <el-icon :size="11.5"><Delete /></el-icon>
                </button>
              </div>
              <p v-if="item.excerpt" class="n-page-row__excerpt">{{ item.excerpt }}</p>
              <div class="n-page-row__meta">
                <div v-if="item.tags.length" class="flex min-w-0 flex-wrap items-center gap-1">
                  <span
                    v-for="tag in item.tags.slice(0, 3)"
                    :key="tag"
                    class="n-mini-tag"
                    :class="`is-${noteTagTone(tag)}`"
                  >
                    {{ tag }}
                  </span>
                </div>
                <span class="n-page-row__time">{{ relativeTime(item.updatedAt) }}</span>
              </div>
            </div>
          </div>
        </section>
      </template>

      <div v-else class="n-sidebar__empty">
        <p>{{ t('notes.sidebar.empty') }}</p>
      </div>
    </div>

    <!-- 底部栏：篇数 + 回收站快捷入口 -->
    <footer class="n-sidebar__foot">
      <span class="font-mono text-[10.5px] tabular-nums text-c-placeholder">
        {{ t('notes.nav.count', { count: items.length }) }}
      </span>
      <button type="button" class="n-sidebar__trash" @click="emit('open-trash')">
        <el-icon :size="12"><Delete /></el-icon>
        <span>{{ t('notes.nav.trashShortcut') }}</span>
      </button>
    </footer>
  </aside>
</template>

<style scoped>
.n-sidebar {
  display: flex;
  width: 256px;
  flex-shrink: 0;
  flex-direction: column;
  min-height: 0;
  border-right: 1px solid var(--c-border-soft);
  background: var(--c-surface);
}

.n-sidebar__top {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  gap: 5px;
  padding: 10px 10px 8px;
}

.n-sidebar__search {
  display: flex;
  min-width: 0;
  flex: 1;
  align-items: center;
  gap: 6px;
  height: 28px;
  border-radius: 7px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface-2);
  padding: 0 7px;
  transition: border-color 140ms ease;
}
.n-sidebar__search:focus-within {
  border-color: rgb(var(--ac-brand-400) / 0.55);
}

.n-sidebar__search-input {
  min-width: 0;
  flex: 1;
  border: 0;
  background: transparent;
  font-size: 12px;
  color: var(--c-strong);
  outline: none;
}
.n-sidebar__search-input::placeholder {
  color: var(--c-placeholder);
}

.n-sidebar__clear {
  flex-shrink: 0;
  border: 0;
  background: transparent;
  padding: 0 2px;
  font-size: 13px;
  line-height: 1;
  color: var(--c-placeholder);
  cursor: pointer;
}
.n-sidebar__clear:hover {
  color: var(--c-strong);
}

.n-sidebar__icon-btn {
  display: inline-flex;
  height: 28px;
  width: 28px;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  border-radius: 7px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface-2);
  color: var(--c-secondary);
  cursor: pointer;
  transition: background-color 140ms ease, border-color 140ms ease, color 140ms ease;
}
.n-sidebar__icon-btn:hover {
  border-color: var(--c-border-strong);
  background: var(--c-hover);
  color: var(--c-strong);
}
.n-sidebar__icon-btn.is-primary {
  border-color: rgb(var(--ac-brand-400) / 0.35);
  background: rgb(var(--ac-brand-400) / 0.11);
  color: rgb(var(--ac-brand-300));
}
.n-sidebar__icon-btn.is-primary:hover {
  border-color: rgb(var(--ac-brand-400) / 0.55);
  background: rgb(var(--ac-brand-400) / 0.2);
}

.n-sidebar__tags {
  display: flex;
  flex-shrink: 0;
  flex-wrap: wrap;
  gap: 4px;
  border-bottom: 1px solid var(--c-border-soft);
  padding: 0 10px 9px;
}

.n-tag-filter {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  border-radius: 999px;
  border: 1px solid transparent;
  background: var(--c-fill-faint);
  padding: 1px 7px;
  font-size: 10.5px;
  line-height: 17px;
  color: var(--c-secondary);
  cursor: pointer;
  transition: background-color 140ms ease, border-color 140ms ease, color 140ms ease;
}
.n-tag-filter:hover {
  background: var(--c-fill);
  color: var(--c-strong);
}
.n-tag-filter.is-on {
  border-color: rgb(var(--ac-brand-400) / 0.45);
  background: rgb(var(--ac-brand-400) / 0.14);
  color: var(--c-strong);
  font-weight: 500;
}
.n-tag-filter__dot {
  height: 5px;
  width: 5px;
  border-radius: 999px;
  background: var(--c-muted);
}
.n-tag-filter.is-amber .n-tag-filter__dot { background: rgb(var(--ac-amber-400)); }
.n-tag-filter.is-sky .n-tag-filter__dot { background: rgb(var(--ac-sky-300)); }
.n-tag-filter.is-emerald .n-tag-filter__dot { background: rgb(var(--ac-emerald-400)); }
.n-tag-filter.is-violet .n-tag-filter__dot { background: rgb(var(--ac-violet-300)); }
.n-tag-filter.is-rose .n-tag-filter__dot { background: rgb(var(--ac-rose-400)); }

.n-sidebar__list {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  padding: 8px 8px 14px;
}

.n-sidebar__group + .n-sidebar__group {
  margin-top: 12px;
}

.n-sidebar__group-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 8px 4px;
  font-size: 10px;
  font-weight: 600;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: var(--c-placeholder);
}

.n-page-row {
  position: relative;
  border-radius: 8px;
  border: 1px solid transparent;
  padding: 7px 8px;
  cursor: pointer;
  content-visibility: auto;
  contain-intrinsic-size: auto none auto 66px;
  transition: background-color 140ms ease, border-color 140ms ease;
}
.n-page-row:hover {
  background: var(--c-hover);
}
.n-page-row.is-active {
  border-color: var(--c-border);
  background: var(--c-surface-2);
  box-shadow: var(--c-shadow-card);
}
.n-page-row.is-active::before {
  content: '';
  position: absolute;
  left: 0;
  top: 8px;
  bottom: 8px;
  width: 2.5px;
  border-radius: 99px;
  background: rgb(var(--ac-brand-400));
}

.n-page-row__top {
  display: flex;
  align-items: center;
  gap: 6px;
}
.n-page-row__icon {
  flex-shrink: 0;
  color: var(--c-placeholder);
}
.n-page-row.is-active .n-page-row__icon {
  color: rgb(var(--ac-brand-400));
}
.n-page-row__title {
  min-width: 0;
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 12.5px;
  font-weight: 500;
  color: var(--c-strong);
}

.n-page-row__del {
  display: inline-flex;
  height: 20px;
  width: 20px;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  border: 0;
  border-radius: 5px;
  background: transparent;
  color: var(--c-placeholder);
  opacity: 0;
  cursor: pointer;
  transition: opacity 140ms ease, background-color 140ms ease, color 140ms ease;
}
.n-page-row:hover .n-page-row__del,
.n-page-row:focus-within .n-page-row__del {
  opacity: 1;
}
.n-page-row__del:hover {
  background: rgb(var(--ac-rose-400) / 0.14);
  color: rgb(var(--ac-rose-300));
}

.n-page-row__excerpt {
  margin: 3px 0 0 19px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 11px;
  line-height: 1.4;
  color: var(--c-muted);
}

.n-page-row__meta {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  margin: 5px 0 0 19px;
}

.n-mini-tag {
  border-radius: 4px;
  padding: 0 5px;
  font-size: 10px;
  line-height: 15px;
  background: var(--c-fill);
  color: var(--c-secondary);
}
.n-mini-tag.is-amber { background: rgb(var(--ac-amber-400) / 0.13); color: rgb(var(--ac-amber-300)); }
.n-mini-tag.is-sky { background: rgb(var(--ac-sky-300) / 0.13); color: rgb(var(--ac-sky-300)); }
.n-mini-tag.is-emerald { background: rgb(var(--ac-emerald-400) / 0.13); color: rgb(var(--ac-emerald-300)); }
.n-mini-tag.is-violet { background: rgb(var(--ac-violet-300) / 0.13); color: rgb(var(--ac-violet-300)); }
.n-mini-tag.is-rose { background: rgb(var(--ac-rose-400) / 0.13); color: rgb(var(--ac-rose-300)); }

.n-page-row__time {
  margin-left: auto;
  flex-shrink: 0;
  font-size: 10px;
  color: var(--c-placeholder);
}

.n-sidebar__empty {
  padding: 28px 12px;
  text-align: center;
  font-size: 12px;
  color: var(--c-placeholder);
}

.n-sidebar__foot {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: space-between;
  border-top: 1px solid var(--c-border-soft);
  padding: 8px 12px;
}

.n-sidebar__trash {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  border: 0;
  border-radius: 6px;
  background: transparent;
  padding: 3px 7px;
  font-size: 11px;
  color: var(--c-muted);
  cursor: pointer;
  transition: background-color 140ms ease, color 140ms ease;
}
.n-sidebar__trash:hover {
  background: var(--c-hover);
  color: var(--c-strong);
}
</style>

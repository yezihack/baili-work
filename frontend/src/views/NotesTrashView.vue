<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { RefreshRight, Delete, Refresh, DeleteFilled } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'

import { noteList, notePurge, noteRestore } from '@/api/backend'
import { getDateLocale, useI18n } from '@/i18n'
import type { NoteSummary } from '@/types/notes'

const { t } = useI18n()

const list = ref<NoteSummary[]>([])
const loading = ref(false)
const busy = ref(false)
const selectedIds = ref<number[]>([])

const allSelected = computed(
  () => list.value.length > 0 && selectedIds.value.length === list.value.length,
)
const someSelected = computed(
  () => selectedIds.value.length > 0 && !allSelected.value,
)

async function load(): Promise<void> {
  loading.value = true
  try {
    list.value = await noteList({ includeDeleted: true })
    const valid = new Set(list.value.map((item) => item.id))
    selectedIds.value = selectedIds.value.filter((id) => valid.has(id))
  } catch (err) {
    ElMessage.error(
      t('notes.trash.errLoad', { error: err instanceof Error ? err.message : String(err) }),
    )
  } finally {
    loading.value = false
  }
}

function toggleAll(checked: boolean): void {
  selectedIds.value = checked ? list.value.map((item) => item.id) : []
}

async function restore(item: NoteSummary): Promise<void> {
  try {
    await noteRestore(item.id)
    ElMessage.success(t('notes.trash.toastRestored'))
    await load()
  } catch (err) {
    ElMessage.error(
      t('notes.trash.errRestore', { error: err instanceof Error ? err.message : String(err) }),
    )
  }
}

async function purgeIds(ids: number[], successText: string): Promise<void> {
  if (!ids.length) return
  busy.value = true
  const succeeded: number[] = []
  const failed: number[] = []
  try {
    for (const id of ids) {
      try {
        await notePurge(id)
        succeeded.push(id)
      } catch {
        failed.push(id)
      }
    }
    if (succeeded.length) {
      selectedIds.value = selectedIds.value.filter((id) => !succeeded.includes(id))
      await load()
    }
    if (!failed.length) {
      ElMessage.success(successText)
    } else {
      ElMessage.warning(
        t('notes.trash.toastPartial', { succeeded: succeeded.length, failed: failed.length }),
      )
    }
  } finally {
    busy.value = false
  }
}

async function confirmPurge(ids: number[], message: string, successText: string): Promise<void> {
  if (!ids.length) return
  try {
    await ElMessageBox.confirm(message, t('notes.trash.confirmTitle'), {
      type: 'warning',
      confirmButtonText: t('notes.trash.purge'),
      cancelButtonText: t('common.cancel'),
    })
  } catch {
    // 用户取消
    return
  }
  await purgeIds(ids, successText)
}

function purge(item: NoteSummary): void {
  void confirmPurge(
    [item.id],
    t('notes.trash.confirmSingle', { title: item.title || t('notes.untitled') }),
    t('notes.trash.toastPurgedSingle'),
  )
}

function purgeSelected(): void {
  const count = selectedIds.value.length
  void confirmPurge(
    [...selectedIds.value],
    t('notes.trash.confirmSelected', { count }),
    t('notes.trash.toastPurgedSelected', { count }),
  )
}

function purgeAll(): void {
  const count = list.value.length
  void confirmPurge(
    list.value.map((item) => item.id),
    t('notes.trash.confirmAll', { count }),
    t('notes.trash.toastEmptied', { count }),
  )
}

onMounted(load)
</script>

<template>
  <div class="notes-trash">
    <div class="trash-head">
      <div>
        <h2>{{ t('notes.trash.title') }}</h2>
        <p class="trash-hint">{{ t('notes.trash.hint') }}</p>
      </div>
      <el-button :icon="Refresh" :loading="loading" @click="load">{{ t('common.refresh') }}</el-button>
    </div>

    <div v-if="list.length" class="trash-toolbar">
      <el-checkbox
        :model-value="allSelected"
        :indeterminate="someSelected"
        :disabled="busy"
        @change="toggleAll"
      >{{ t('notes.trash.selectAll') }}</el-checkbox>
      <span class="trash-count">{{ t('notes.trash.count', { total: list.length, selected: selectedIds.length }) }}</span>
      <div class="trash-toolbar-actions">
        <el-button
          type="danger"
          plain
          :icon="DeleteFilled"
          :loading="busy"
          :disabled="!selectedIds.length"
          @click="purgeSelected"
        >{{ t('notes.trash.purgeSelected') }}</el-button>
        <el-button
          type="danger"
          :icon="Delete"
          :loading="busy"
          @click="purgeAll"
        >{{ t('notes.trash.purgeAll') }}</el-button>
      </div>
    </div>

    <el-checkbox-group v-if="list.length" v-model="selectedIds" class="trash-list">
      <div v-for="item in list" :key="item.id" class="trash-item">
        <el-checkbox :value="item.id" class="trash-select" :aria-label="t('notes.trash.selectAria')" />
        <div class="trash-item-main">
          <div class="trash-item-title">{{ item.title || t('notes.untitled') }}</div>
          <div class="trash-item-excerpt">{{ item.excerpt || t('notes.emptyExcerpt') }}</div>
          <div class="trash-item-meta">
            <span v-for="tag in item.tags" :key="tag" class="trash-tag">{{ tag }}</span>
            <span>{{ t('notes.trash.deletedAt', { time: new Date(item.deletedAt * 1000).toLocaleString(getDateLocale()) }) }}</span>
          </div>
        </div>
        <div class="trash-actions">
          <el-button size="small" type="primary" plain :icon="RefreshRight" @click="restore(item)">{{ t('common.restore') }}</el-button>
          <el-button size="small" type="danger" plain :icon="Delete" :disabled="busy" @click="purge(item)">{{ t('notes.trash.purge') }}</el-button>
        </div>
      </div>
    </el-checkbox-group>
    <el-empty v-else :description="t('notes.trash.empty')" />
  </div>
</template>

<style scoped>
.notes-trash { height: 100%; overflow-y: auto; padding: 24px 30px 40px; box-sizing: border-box; }
.trash-head { display: flex; align-items: flex-start; justify-content: space-between; gap: 16px; margin-bottom: 12px; }
.trash-head h2 { margin: 0 0 6px; font-size: 18px; font-weight: 600; color: var(--c-strong); }
.trash-hint { margin: 0; font-size: 12px; color: var(--c-muted); }
.trash-toolbar {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 10px 14px;
  margin-bottom: 10px;
  border: 1px solid var(--c-border);
  border-radius: 10px;
  background: var(--c-surface-2);
  box-shadow: var(--c-shadow-card);
}
.trash-count { font-size: 12px; color: var(--c-muted); font-variant-numeric: tabular-nums; }
.trash-toolbar-actions { display: flex; gap: 8px; margin-left: auto; }
.trash-list { display: flex; flex-direction: column; gap: 8px; }
.trash-item {
  display: flex;
  align-items: center;
  gap: 12px;
  width: 100%;
  padding: 13px 16px;
  border: 1px solid var(--c-border);
  border-radius: 10px;
  background: var(--c-surface-2);
  box-shadow: var(--c-shadow-card);
  box-sizing: border-box;
  content-visibility: auto;
  contain-intrinsic-size: auto none auto 76px;
}
.trash-select { flex-shrink: 0; }
.trash-item-main { min-width: 0; flex: 1; }
.trash-item-title { font-size: 14px; line-height: 1.4; font-weight: 500; color: var(--c-strong); margin-bottom: 4px; }
.trash-item-excerpt { font-size: 12px; color: var(--c-muted); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.trash-item-meta { display: flex; gap: 8px; align-items: center; margin-top: 6px; font-size: 11px; color: var(--c-muted); }
.trash-tag { color: var(--el-color-primary); }
.trash-actions { display: flex; gap: 8px; flex-shrink: 0; }
</style>

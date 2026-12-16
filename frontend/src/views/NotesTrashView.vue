<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { RefreshRight, Delete, Refresh, DeleteFilled } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'

import { noteList, notePurge, noteRestore } from '@/api/backend'
import type { NoteSummary } from '@/types/notes'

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
    ElMessage.error(`读取回收站失败：${err instanceof Error ? err.message : String(err)}`)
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
    ElMessage.success('笔记已恢复')
    await load()
  } catch (err) {
    ElMessage.error(`恢复失败：${err instanceof Error ? err.message : String(err)}`)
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
      ElMessage.warning(`已彻底删除 ${succeeded.length} 篇，${failed.length} 篇失败`)
    }
  } finally {
    busy.value = false
  }
}

async function confirmPurge(ids: number[], message: string, successText: string): Promise<void> {
  if (!ids.length) return
  try {
    await ElMessageBox.confirm(message, '彻底删除', {
      type: 'warning',
      confirmButtonText: '彻底删除',
      cancelButtonText: '取消',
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
    `「${item.title || '无标题笔记'}」将被彻底删除，无法恢复。图片资源仍会保留。`,
    '已彻底删除',
  )
}

function purgeSelected(): void {
  void confirmPurge(
    [...selectedIds.value],
    `选中的 ${selectedIds.value.length} 篇笔记将被彻底删除，无法恢复。图片资源仍会保留。`,
    `已彻底删除 ${selectedIds.value.length} 篇笔记`,
  )
}

function purgeAll(): void {
  void confirmPurge(
    list.value.map((item) => item.id),
    `回收站内全部 ${list.value.length} 篇笔记将被彻底删除，无法恢复。图片资源仍会保留。`,
    `已清空回收站（${list.value.length} 篇）`,
  )
}

onMounted(load)
</script>

<template>
  <div class="notes-trash">
    <div class="trash-head">
      <div>
        <h2>回收站</h2>
        <p class="trash-hint">已删除的笔记可恢复；彻底删除不可撤销，图片资源不清理。</p>
      </div>
      <el-button :icon="Refresh" :loading="loading" @click="load">刷新</el-button>
    </div>

    <div v-if="list.length" class="trash-toolbar">
      <el-checkbox
        :model-value="allSelected"
        :indeterminate="someSelected"
        :disabled="busy"
        @change="toggleAll"
      >全选</el-checkbox>
      <span class="trash-count">共 {{ list.length }} 篇 · 已选 {{ selectedIds.length }} 篇</span>
      <div class="trash-toolbar-actions">
        <el-button
          type="danger"
          plain
          :icon="DeleteFilled"
          :loading="busy"
          :disabled="!selectedIds.length"
          @click="purgeSelected"
        >删除所选</el-button>
        <el-button
          type="danger"
          :icon="Delete"
          :loading="busy"
          @click="purgeAll"
        >一键清空</el-button>
      </div>
    </div>

    <el-checkbox-group v-if="list.length" v-model="selectedIds" class="trash-list">
      <div v-for="item in list" :key="item.id" class="trash-item">
        <el-checkbox :value="item.id" class="trash-select" aria-label="选择笔记" />
        <div class="trash-item-main">
          <div class="trash-item-title">{{ item.title || '无标题笔记' }}</div>
          <div class="trash-item-excerpt">{{ item.excerpt || '（空笔记）' }}</div>
          <div class="trash-item-meta">
            <span v-for="tag in item.tags" :key="tag" class="trash-tag">{{ tag }}</span>
            <span>删除于 {{ new Date(item.deletedAt * 1000).toLocaleString() }}</span>
          </div>
        </div>
        <div class="trash-actions">
          <el-button size="small" type="primary" plain :icon="RefreshRight" @click="restore(item)">恢复</el-button>
          <el-button size="small" type="danger" plain :icon="Delete" :disabled="busy" @click="purge(item)">彻底删除</el-button>
        </div>
      </div>
    </el-checkbox-group>
    <el-empty v-else description="回收站是空的" />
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
.trash-item-title { font-weight: 500; margin-bottom: 4px; }
.trash-item-excerpt { font-size: 12px; color: var(--c-muted); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.trash-item-meta { display: flex; gap: 8px; align-items: center; margin-top: 6px; font-size: 11px; color: var(--c-muted); }
.trash-tag { color: var(--el-color-primary); }
.trash-actions { display: flex; gap: 8px; flex-shrink: 0; }
</style>

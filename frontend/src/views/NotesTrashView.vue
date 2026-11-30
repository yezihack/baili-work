<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { RefreshRight, Delete, Refresh } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'

import { noteList, notePurge, noteRestore } from '@/api/backend'
import type { NoteSummary } from '@/types/notes'

const list = ref<NoteSummary[]>([])
const loading = ref(false)

async function load(): Promise<void> {
  loading.value = true
  try {
    list.value = await noteList({ includeDeleted: true })
  } catch (err) {
    ElMessage.error(`读取回收站失败：${err instanceof Error ? err.message : String(err)}`)
  } finally {
    loading.value = false
  }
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

async function purge(item: NoteSummary): Promise<void> {
  try {
    await ElMessageBox.confirm(
      `「${item.title || '无标题笔记'}」将被彻底删除，无法恢复。图片资源仍会保留。`,
      '彻底删除',
      { type: 'warning', confirmButtonText: '彻底删除', cancelButtonText: '取消' },
    )
    await notePurge(item.id)
    ElMessage.success('已彻底删除')
    await load()
  } catch {
    // 用户取消
  }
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

    <div v-if="list.length" class="trash-list">
      <div v-for="item in list" :key="item.id" class="trash-item">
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
          <el-button size="small" type="danger" plain :icon="Delete" @click="purge(item)">彻底删除</el-button>
        </div>
      </div>
    </div>
    <el-empty v-else description="回收站是空的" />
  </div>
</template>

<style scoped>
.notes-trash { height: 100%; overflow-y: auto; padding: 24px 30px 40px; box-sizing: border-box; }
.trash-head { display: flex; align-items: flex-start; justify-content: space-between; gap: 16px; margin-bottom: 18px; }
.trash-head h2 { margin: 0 0 6px; font-size: 18px; font-weight: 600; color: var(--c-strong); }
.trash-hint { margin: 0; font-size: 12px; color: var(--c-muted); }
.trash-list { display: flex; flex-direction: column; gap: 10px; }
.trash-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 14px 16px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 12px;
  background: var(--el-bg-color);
}
.trash-item-main { min-width: 0; }
.trash-item-title { font-weight: 500; margin-bottom: 4px; }
.trash-item-excerpt { font-size: 12px; color: var(--c-muted); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.trash-item-meta { display: flex; gap: 8px; align-items: center; margin-top: 6px; font-size: 11px; color: var(--c-muted); }
.trash-tag { color: var(--el-color-primary); }
.trash-actions { display: flex; gap: 8px; flex-shrink: 0; }
</style>

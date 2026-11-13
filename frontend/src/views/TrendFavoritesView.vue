<script setup lang="ts">
/**
 * 收藏视图。
 *
 * 展示用户从任意榜单「收藏」的仓库，纯快照数据（收藏时由后端抓拍），不回查榜单实时数据。
 * 每张卡片显示：地址（可点击打开）、详细（简介 + 语言 + 星标 + 标签）、解决了什么，
 * 以及来源榜单、收藏时间、可编辑备注；支持搜索、打开链接、移除。
 * 本页条目全部来自收藏表，标题行末尾常显「已收藏」方形印章。
 */
import { computed, onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'

import {
  listFavorites,
  removeFavorite,
  setFavoriteNote,
  openExternal,
  logger,
} from '@/api/backend'
import { SOURCE_LABELS, type Favorite } from '@/types/favorites'
import FavStamp from '@/components/workbench/FavStamp.vue'
import type { TabItem } from '@/types/tab'

const props = defineProps<{ tab?: TabItem }>()

const loading = ref(false)
const error = ref('')
const items = ref<Favorite[]>([])
const keyword = ref('')

// 备注编辑态：同一时刻只编辑一条
const editingRepo = ref('')
const draftNote = ref('')
const savingNote = ref(false)

const filtered = computed<Favorite[]>(() => {
  const kw = keyword.value.trim().toLowerCase()
  if (!kw) return items.value
  return items.value.filter((it) =>
    [it.repo, it.description, it.description_zh, it.problem_solved_zh, it.note, it.language, ...(it.tags || [])]
      .some((v) => v && String(v).toLowerCase().includes(kw)),
  )
})

async function load(): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    items.value = await listFavorites()
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
    items.value = []
    logger.error('读取收藏失败', error.value)
  } finally {
    loading.value = false
  }
}

function onOpen(f: Favorite): void {
  const url = f.repo_url || `https://github.com/${f.repo}`
  void openExternal(url).catch((err) => {
    ElMessage.error(err instanceof Error ? err.message : '打开链接失败')
  })
}

async function onRemove(f: Favorite): Promise<void> {
  try {
    await removeFavorite(f.repo)
    items.value = items.value.filter((it) => it.repo !== f.repo)
    ElMessage.success(`已移除收藏 ${f.repo}`)
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : '移除收藏失败')
  }
}

function startEdit(f: Favorite): void {
  editingRepo.value = f.repo
  draftNote.value = f.note
}

function cancelEdit(): void {
  editingRepo.value = ''
  draftNote.value = ''
}

async function saveNote(f: Favorite): Promise<void> {
  savingNote.value = true
  try {
    await setFavoriteNote(f.repo, draftNote.value)
    f.note = draftNote.value
    ElMessage.success('备注已保存')
    cancelEdit()
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : '保存备注失败')
  } finally {
    savingNote.value = false
  }
}

/** 千分位 */
function fmt(v: number): string {
  if (!v) return '—'
  return v.toLocaleString('en-US')
}

/** unix 秒 → YYYY-MM-DD HH:mm */
function fmtDate(ts: number): string {
  if (!ts) return '—'
  const d = new Date(ts * 1000)
  const p = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}`
}

function sourceLabel(s: string): string {
  return SOURCE_LABELS[s] || s || '未知榜单'
}

onMounted(() => {
  void load()
})
</script>

<template>
  <div class="flex h-full min-h-0 flex-col">
    <!-- 顶部：标题 + 搜索 + 刷新 -->
    <header class="shrink-0 border-b border-c-border-soft bg-c-surface px-6 py-4">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div class="min-w-0">
          <h1 class="text-base font-semibold text-c-strong">收藏</h1>
          <p class="mt-1 text-xs text-c-muted">
            从任意榜单一键收藏的仓库，数据保存在本机，不随榜单更新而丢失。
          </p>
        </div>
        <div class="flex shrink-0 items-center gap-2">
          <el-input
            v-model="keyword"
            size="small"
            placeholder="搜索仓库 / 简介 / 备注 / 标签"
            clearable
            class="!w-64"
          >
            <template #prefix>
              <el-icon><Search /></el-icon>
            </template>
          </el-input>
          <el-button size="small" :loading="loading" @click="load">
            <el-icon class="mr-1"><Refresh /></el-icon>
            刷新
          </el-button>
        </div>
      </div>
    </header>

    <!-- 主体：收藏列表 -->
    <div class="min-h-0 flex-1 overflow-auto px-6 py-4">
      <el-skeleton v-if="loading && items.length === 0" :rows="6" animated />

      <el-empty
        v-else-if="error"
        :description="error"
      >
        <el-button size="small" @click="load">重试</el-button>
      </el-empty>

      <el-empty v-else-if="filtered.length === 0" :description="items.length === 0 ? '还没有收藏任何仓库，去榜单里点星标收藏吧' : '没有匹配的收藏'" />

      <div v-else class="space-y-2">
        <article
          v-for="f in filtered"
          :key="f.repo"
          class="wb-card p-3.5 transition hover:border-brand-500/40"
        >
          <div class="flex items-start gap-3">
            <!-- 主体 -->
            <div class="min-w-0 flex-1">
              <!-- 标题行 -->
              <div class="flex flex-wrap items-center gap-2">
                <button
                  type="button"
                  class="truncate text-[13.5px] font-medium text-brand-400 hover:text-brand-300 hover:underline"
                  :title="f.repo_url"
                  @click="onOpen(f)"
                >
                  {{ f.repo }}
                </button>

                <el-tag size="small" effect="plain" type="warning">
                  {{ sourceLabel(f.source) }}
                </el-tag>

                <el-tag v-if="f.language" size="small" effect="plain" type="info">
                  {{ f.language }}
                </el-tag>

                <span class="text-xs text-c-muted">
                  总星标
                  <span class="font-mono font-medium text-c-text">{{ fmt(f.stars) }}</span>
                </span>

                <!-- 已收藏：标题行末尾的方形印章，参与布局、不遮挡仓库名 -->
                <FavStamp />
              </div>

              <!-- 地址 -->
              <div class="mt-1.5 flex items-center gap-1 text-xs text-c-placeholder">
                <el-icon class="shrink-0"><Link /></el-icon>
                <span class="truncate">{{ f.repo_url || ('https://github.com/' + f.repo) }}</span>
              </div>

              <!-- 详细：中文/英文简介 -->
              <p v-if="f.description_zh" class="mt-2 text-[13px] leading-relaxed text-c-secondary">
                {{ f.description_zh }}
              </p>
              <p v-else-if="f.description" class="mt-2 text-[13px] leading-relaxed text-c-placeholder">
                {{ f.description }}
              </p>

              <!-- 解决了什么 -->
              <div
                v-if="f.problem_solved_zh"
                class="mt-2 rounded-md border-l-2 border-brand-500/40 bg-brand-500/10 px-2.5 py-1.5"
              >
                <span class="text-[11px] font-medium text-brand-300">解决了什么</span>
                <p class="mt-0.5 text-[12.5px] leading-relaxed text-c-secondary">
                  {{ f.problem_solved_zh }}
                </p>
              </div>

              <!-- 标签 + 统计 -->
              <div class="mt-2 flex flex-wrap items-center gap-1.5">
                <el-tag
                  v-for="tag in f.tags"
                  :key="tag"
                  size="small"
                  effect="plain"
                  class="!text-[10.5px]"
                >
                  {{ tag }}
                </el-tag>
                <span v-if="f.forks" class="text-[11px] text-c-placeholder">
                  Fork {{ fmt(f.forks) }}
                </span>
                <span class="ml-auto text-[11px] text-c-placeholder">
                  收藏于 {{ fmtDate(f.created_at) }}
                </span>
              </div>

              <!-- 备注：可编辑 -->
              <div class="mt-2 border-t border-c-border-soft pt-2">
                <div v-if="editingRepo === f.repo" class="flex flex-col gap-2">
                  <el-input
                    v-model="draftNote"
                    type="textarea"
                    :rows="2"
                    size="small"
                    placeholder="写点备注，比如为什么收藏、后续打算怎么用…"
                    maxlength="500"
                    show-word-limit
                  />
                  <div class="flex items-center gap-2">
                    <el-button size="small" type="primary" :loading="savingNote" @click="saveNote(f)">保存</el-button>
                    <el-button size="small" text @click="cancelEdit">取消</el-button>
                  </div>
                </div>
                <div v-else class="flex items-start justify-between gap-3">
                  <p class="min-w-0 flex-1 text-[12px] leading-relaxed text-c-muted">
                    <span class="text-[11px] font-medium text-c-placeholder">备注：</span>
                    {{ f.note || '（暂无备注）' }}
                  </p>
                  <el-button size="small" text type="primary" class="shrink-0" @click="startEdit(f)">编辑</el-button>
                </div>
              </div>
            </div>

            <!-- 操作 -->
            <div class="flex shrink-0 flex-col items-end gap-2">
              <el-button size="small" type="primary" plain @click="onOpen(f)">
                <el-icon class="mr-1"><TopRight /></el-icon>
                打开链接
              </el-button>
              <el-popconfirm
                title="确定移除这条收藏？"
                confirm-button-text="移除"
                cancel-button-text="取消"
                @confirm="onRemove(f)"
              >
                <template #reference>
                  <el-button size="small" text type="danger">移除</el-button>
                </template>
              </el-popconfirm>
            </div>
          </div>
        </article>
      </div>
    </div>
  </div>
</template>

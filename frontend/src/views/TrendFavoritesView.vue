<script setup lang="ts">
/**
 * 收藏视图。
 *
 * 展示用户从任意榜单「收藏」的仓库，纯快照数据（收藏时由后端抓拍），不回查榜单实时数据。
 * 每张卡片显示：地址（可点击打开）、详细（简介 + 语言 + 星标 + 标签）、解决了什么，
 * 以及来源榜单、收藏时间、可编辑备注；支持搜索、打开链接、移除。
 *
 * 版式与榜单页同一套语言：顶部是「台账读数」（收藏数 / 覆盖榜单数 / 最近收藏时间），
 * 中间一条工具条（搜索 / 来源切片 / 排序），下面是细线行。
 * 行内不再重复榜单页的排名与涨星读数——收藏页关心的是「我为什么留着它」，
 * 所以把「解决了什么 + 备注」放在视觉重心上，来源与时间退成小字。
 */
import { computed, onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'

import {
  isWailsRuntime,
  listFavorites,
  addFavoriteByRef,
  removeFavorite,
  setFavoriteNote,
  openExternal,
  logger,
} from '@/api/backend'
import { getDateLocale, useI18n } from '@/i18n'
import type { AddFavoriteByRefResult, Favorite } from '@/types/favorites'
import type { TabItem } from '@/types/tab'
import FavStamp from '@/components/baili-work/FavStamp.vue'
import FavoriteStar from '@/components/trend/FavoriteStar.vue'
import CopyRepoButton from '@/components/trend/CopyRepoButton.vue'
import TrendViewSwitch from '@/components/trend/TrendViewSwitch.vue'
import { trendViewMode } from '@/utils/trend-view-mode'

defineProps<{ tab?: TabItem }>()

const { t, locale } = useI18n()

const KNOWN_SOURCES = new Set([
  'daily',
  'weekly',
  'monthly',
  'yearly',
  'live-mentions',
  'github-trending',
  'manual',
])

const sortOptions = computed(
  () =>
    [
      ['time', t('trend.fav.sort.time')],
      ['stars', t('trend.fav.sort.stars')],
      ['name', t('trend.fav.sort.name')],
    ] as const,
)

function descFor(f: Favorite): { text: string; fallback: boolean } {
  if (locale.value === 'zh-CN') {
    return f.description_zh
      ? { text: f.description_zh, fallback: false }
      : { text: f.description, fallback: true }
  }
  return f.description
    ? { text: f.description, fallback: false }
    : { text: f.description_zh, fallback: true }
}

/** 浏览器预览模式（脱离 Wails 单独调界面）：数据来自 api/preview-trend.ts */
const previewMode = !isWailsRuntime()

const loading = ref(false)
const error = ref('')
const items = ref<Favorite[]>([])
const keyword = ref('')
/** 来源筛选：'' = 全部 */
const sourceFilter = ref('')
/** 排序：时间 / 星标 / 名称 */
const sortBy = ref<'time' | 'stars' | 'name'>('time')

// 备注编辑态：同一时刻只编辑一条
const editingRepo = ref('')
const draftNote = ref('')
const savingNote = ref(false)

// 「添加仓库」对话框
const addDialogOpen = ref(false)
const addRefInput = ref('')
const addingRef = ref(false)
/** 上一次添加的结果提示，留在对话框里避免成功后一闪而过 */
const addResult = ref<AddFavoriteByRefResult | null>(null)

const filtered = computed<Favorite[]>(() => {
  const kw = keyword.value.trim().toLowerCase()
  const src = sourceFilter.value
  let list = items.value
  if (src) list = list.filter((it) => it.source === src)
  if (kw) {
    list = list.filter((it) =>
      [it.repo, it.description, it.description_zh, it.problem_solved_zh, it.note, it.language, ...(it.tags || [])]
        .some((v) => v && String(v).toLowerCase().includes(kw)),
    )
  }
  const by = sortBy.value
  return list.toSorted((a, b) => {
    if (by === 'stars') return b.stars - a.stars
    if (by === 'name') return a.repo.localeCompare(b.repo, getDateLocale())
    return b.created_at - a.created_at
  })
})

/** 各来源的实际收藏数，用于切片上的角标；只显示有条目的来源 */
const sourceChips = computed(() => {
  const map = new Map<string, number>()
  for (const it of items.value) map.set(it.source, (map.get(it.source) ?? 0) + 1)
  return [...map.entries()].map(([key, count]) => ({
    key,
    label: sourceLabel(key),
    count,
  }))
})

/** 台账读数 */
const stat = computed(() => {
  const list = items.value
  const sources = new Set(list.map((it) => it.source))
  const latest = list.reduce((max, it) => (it.created_at > max ? it.created_at : max), 0)
  return {
    total: list.length,
    sources: sources.size,
    latest: latest ? fmtDate(latest).slice(0, 10) : '—',
    noted: list.filter((it) => it.note).length,
  }
})

async function load(): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    if (previewMode) {
      if (!import.meta.env.DEV) throw new Error(t('trend.fav.previewError'))
      const mod = await import('@/api/preview-trend')
      items.value = mod.previewFavorites()
    } else {
      items.value = await listFavorites()
    }
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
    items.value = []
    logger.error('读取收藏失败', error.value)
  } finally {
    loading.value = false
  }
}

/** 打开「添加仓库」对话框，复位上一轮输入与结果 */
function openAddDialog(): void {
  addRefInput.value = ''
  addResult.value = null
  addDialogOpen.value = true
}

/**
 * 提交仓库地址。接受完整 URL 或 owner/name，由后端解析并补全信息。
 * 预览模式（脱离 Wails）下做纯本地模拟：按输入拼一条收藏加入当前列表，
 * 不落库，方便单独调界面。
 */
async function submitAddRef(): Promise<void> {
  const raw = addRefInput.value.trim()
  if (!raw) {
    ElMessage.warning(t('trend.fav.msg.inputRequired'))
    return
  }
  addingRef.value = true
  try {
    if (previewMode) {
      const repo = raw
        .replace(/^https?:\/\/(www\.)?github\.com\//i, '')
        .replace(/\/.*$/, '')
        .replace(/\.git$/i, '')
        .split('/')
        .slice(0, 2)
        .join('/')
      if (repo.split('/').length !== 2 || !repo.trim()) {
        ElMessage.error(t('trend.fav.msg.invalidRef'))
        return
      }
      if (!items.value.some((it) => it.repo === repo)) {
        items.value = [
          {
            repo,
            source: 'manual',
            repo_url: `https://github.com/${repo}`,
            language: '',
            description: '',
            description_zh: '',
            problem_solved_zh: '',
            tags: [],
            stars: 0,
            forks: 0,
            score: 0,
            note: '',
            created_at: Math.floor(Date.now() / 1000),
          },
          ...items.value,
        ]
      }
      ElMessage.success(t('trend.fav.msg.previewAdded', { repo }))
      addDialogOpen.value = false
      return
    }
    const res = await addFavoriteByRef(raw)
    addResult.value = res
    await load()
    ElMessage.success(t('trend.fav.msg.added', { repo: res.repo }))
    // 解读生成失败不关闭对话框，让用户看到提示并可稍后手动重试。
    if (!res.interpret_ok) return
    addDialogOpen.value = false
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : t('trend.fav.msg.addFailed'))
  } finally {
    addingRef.value = false
  }
}

function onOpen(f: Favorite): void {
  const url = f.repo_url || `https://github.com/${f.repo}`
  void openExternal(url).catch((err) => {
    ElMessage.error(err instanceof Error ? err.message : t('trend.fav.msg.openFailed'))
  })
}

async function onRemove(f: Favorite): Promise<void> {
  try {
    if (!previewMode) await removeFavorite(f.repo)
    items.value = items.value.filter((it) => it.repo !== f.repo)
    ElMessage.success(t('trend.fav.msg.removed', { repo: f.repo }))
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : t('trend.fav.msg.removeFailed'))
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
    if (!previewMode) await setFavoriteNote(f.repo, draftNote.value)
    f.note = draftNote.value
    ElMessage.success(t('trend.fav.msg.noteSaved'))
    cancelEdit()
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : t('trend.fav.msg.noteSaveFailed'))
  } finally {
    savingNote.value = false
  }
}

/** 千分位 */
function fmt(v: number): string {
  if (!v) return '—'
  return v.toLocaleString(getDateLocale())
}

/** unix 秒 → YYYY-MM-DD HH:mm */
function fmtDate(ts: number): string {
  if (!ts) return '—'
  const d = new Date(ts * 1000)
  const p = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}`
}

function sourceLabel(s: string): string {
  if (KNOWN_SOURCES.has(s)) return t(`trend.board.${s}`)
  return s || t('trend.board.unknown')
}

onMounted(() => {
  void load()
})
</script>

<template>
  <div class="flex h-full min-h-0 flex-col">
    <!-- 顶部：台账读数 + 搜索 -->
    <header class="shrink-0 border-b border-c-border-soft bg-c-surface px-6 pb-3 pt-4">
      <div class="flex flex-wrap items-start justify-between gap-x-6 gap-y-3">
        <div class="min-w-0">
          <div class="flex items-center gap-2">
            <span class="wb-eyebrow">{{ t('trend.fav.eyebrow') }}</span>
            <span class="h-2.5 w-px bg-c-border" aria-hidden="true" />
            <span class="text-[10.5px] text-c-muted">{{ t('trend.fav.subtitle') }}</span>
          </div>

          <h1 class="mt-1.5 flex items-baseline gap-2.5">
            <span class="font-display text-[19px] font-semibold leading-tight tracking-[-0.01em] text-c-strong">
              {{ t('trend.fav.title') }}
            </span>
            <span class="font-mono text-[11.5px] tabular-nums text-c-placeholder">
              {{ t('trend.fav.repoCount', { count: stat.total }) }}
            </span>
            <!-- 一枚页面铭牌：方印留在收藏页做身份标记，不再缩进行里和星标打架 -->
            <FavStamp :size="30" class="ml-0.5 self-center" />
          </h1>

          <dl class="mt-2 flex flex-wrap items-baseline gap-x-5 gap-y-1">
            <div class="flex items-baseline gap-1.5">
              <dt class="text-[10px] uppercase tracking-[0.12em] text-c-placeholder">{{ t('trend.fav.statSources') }}</dt>
              <dd class="font-mono text-[11.5px] tabular-nums text-c-secondary">{{ stat.sources }}</dd>
            </div>
            <div class="flex items-baseline gap-1.5">
              <dt class="text-[10px] uppercase tracking-[0.12em] text-c-placeholder">{{ t('trend.fav.statNoted') }}</dt>
              <dd class="font-mono text-[11.5px] tabular-nums text-c-secondary">{{ stat.noted }}</dd>
            </div>
            <div class="flex items-baseline gap-1.5">
              <dt class="text-[10px] uppercase tracking-[0.12em] text-c-placeholder">{{ t('trend.fav.statLatest') }}</dt>
              <dd class="font-mono text-[11.5px] tabular-nums text-c-secondary">{{ stat.latest }}</dd>
            </div>
          </dl>
        </div>

        <div class="flex shrink-0 items-center gap-1.5">
          <el-button size="small" type="primary" plain @click="openAddDialog">
            <el-icon class="mr-1"><Plus /></el-icon>
            {{ t('trend.fav.addRepo') }}
          </el-button>
          <el-input
            v-model="keyword"
            size="small"
            :placeholder="t('trend.fav.searchPlaceholder')"
            clearable
            class="!w-60"
          >
            <template #prefix>
              <el-icon><Search /></el-icon>
            </template>
          </el-input>
          <el-button size="small" text :loading="loading" @click="load">
            <el-icon class="mr-1"><Refresh /></el-icon>
            {{ t('common.refresh') }}
          </el-button>
        </div>
      </div>

      <!-- 工具条：来源切片 + 排序 -->
      <div class="mt-3 flex flex-wrap items-center gap-1.5 border-t border-c-border-soft pt-3">
        <button
          type="button"
          class="chip"
          :class="sourceFilter === '' ? 'chip-on' : ''"
          @click="sourceFilter = ''"
        >
          {{ t('common.all') }}
          <span class="chip-count">{{ stat.total }}</span>
        </button>
        <button
          v-for="c in sourceChips"
          :key="c.key"
          type="button"
          class="chip"
          :class="sourceFilter === c.key ? 'chip-on' : ''"
          @click="sourceFilter = sourceFilter === c.key ? '' : c.key"
        >
          {{ c.label }}
          <span class="chip-count">{{ c.count }}</span>
        </button>

        <span class="ml-auto flex items-center gap-1">
          <span class="text-[10.5px] text-c-placeholder">{{ t('trend.fav.sortLabel') }}</span>
          <button
            v-for="opt in sortOptions"
            :key="opt[0]"
            type="button"
            class="chip chip-sort"
            :class="sortBy === opt[0] ? 'chip-on' : ''"
            @click="sortBy = opt[0]"
          >
            {{ opt[1] }}
          </button>
        </span>

        <span class="mx-0.5 h-4 w-px bg-c-border" aria-hidden="true" />
        <TrendViewSwitch />
      </div>
    </header>

    <!-- 主体：收藏列表 -->
    <div class="min-h-0 flex-1 overflow-auto px-6 py-4">
      <div v-if="loading && items.length === 0" class="space-y-1.5">
        <div v-for="k in 4" :key="k" class="skeleton-row">
          <div class="min-w-0 flex-1 space-y-2">
            <div class="sk-line w-1/3" />
            <div class="sk-line w-4/5" />
            <div class="sk-line w-2/3" />
          </div>
        </div>
      </div>

      <div v-else-if="error" class="empty">
        <p class="text-[12.5px] text-c-secondary">{{ error }}</p>
        <button type="button" class="chip mt-3" @click="load">{{ t('common.retry') }}</button>
      </div>

      <div v-else-if="filtered.length === 0" class="empty">
        <p class="text-[12.5px] text-c-secondary">
          {{ items.length === 0 ? t('trend.fav.emptyNone') : t('trend.fav.emptyNoMatch') }}
        </p>
        <p class="mt-1 text-[11px] text-c-placeholder">
          {{ items.length === 0 ? t('trend.fav.emptyNoneHint') : t('trend.fav.emptyNoMatchHint') }}
        </p>
      </div>

      <!-- 列表模式：细线行 -->
      <div v-else-if="trendViewMode === 'list'" class="space-y-1.5">
        <article v-for="f in filtered" :key="f.repo" class="frow group relative">
          <span class="rail" aria-hidden="true" />

          <div class="flex items-start gap-4 px-3.5 py-3">
            <div class="min-w-0 flex-1">
              <!-- 标题行 -->
              <div class="flex flex-wrap items-center gap-x-2 gap-y-1">
                <button type="button" class="repo" :title="f.repo_url" @click="onOpen(f)">
                  {{ f.repo }}
                </button>

                <!-- 与榜单页同一处手势：仓库名右侧，hover / 聚焦才现身 -->
                <CopyRepoButton
                  class="repocopy -ml-1"
                  :url="f.repo_url || `https://github.com/${f.repo}`"
                />

                <span class="source">{{ sourceLabel(f.source) }}</span>

                <span v-if="f.language" class="lang">{{ f.language }}</span>

                <span class="stars font-mono text-[10.5px] text-c-placeholder">
                  <FavoriteStar :on="true" :size="11" tone="neutral" />
                  {{ fmt(f.stars) }}
                </span>
                <span v-if="f.forks" class="font-mono text-[10.5px] text-c-placeholder">
                  {{ t('trend.meta.forks', { count: fmt(f.forks) }) }}
                </span>

              </div>

              <!-- 简介 -->
              <p v-if="descFor(f).text" class="desc" :class="descFor(f).fallback ? 'desc-en' : ''">
                {{ descFor(f).text }}
              </p>

              <!-- 解决了什么：与榜单页同一种发丝分隔写法 -->
              <div v-if="f.problem_solved_zh" class="problem">
                <span class="problem-label">{{ t('trend.row.problemSolved') }}</span>
                <p class="problem-text">{{ f.problem_solved_zh }}</p>
              </div>

              <!-- 标签 + 收藏时间 -->
              <div class="mt-2 flex flex-wrap items-center gap-x-3 gap-y-1.5">
                <span v-for="tag in f.tags" :key="tag" class="tag">#{{ tag }}</span>
                <span class="ml-auto font-mono text-[10px] text-c-placeholder">
                  {{ t('trend.fav.savedAt', { date: fmtDate(f.created_at) }) }}
                </span>
              </div>

              <!-- 备注 -->
              <div class="note">
                <template v-if="editingRepo === f.repo">
                  <el-input
                    v-model="draftNote"
                    type="textarea"
                    :rows="2"
                    size="small"
                    :placeholder="t('trend.fav.notePlaceholder')"
                    maxlength="500"
                    show-word-limit
                  />
                  <div class="mt-2 flex items-center gap-1.5">
                    <button type="button" class="chip chip-on" :disabled="savingNote" @click="saveNote(f)">
                      {{ savingNote ? t('common.saving') : t('common.save') }}
                    </button>
                    <button type="button" class="chip" @click="cancelEdit">{{ t('common.cancel') }}</button>
                  </div>
                </template>
                <template v-else>
                  <div class="flex items-baseline justify-between gap-2">
                    <span class="note-label">{{ t('trend.fav.noteLabel') }}</span>
                    <button type="button" class="chip chip-ghost" @click="startEdit(f)">
                      {{ f.note ? t('common.edit') : t('trend.fav.noteAdd') }}
                    </button>
                  </div>
                  <p class="note-text" :class="f.note ? '' : 'note-empty'">
                    {{ f.note || t('trend.fav.noteEmpty') }}
                  </p>
                </template>
              </div>
            </div>

            <!-- 操作：hover 才现身，避免每行都是按钮墙 -->
            <div class="actions flex shrink-0 flex-col items-end gap-1">
              <button
                type="button"
                class="act"
                :title="t('trend.fav.openTip')"
                :aria-label="t('trend.fav.openTip')"
                @click="onOpen(f)"
              >
                <svg class="ico" viewBox="0 0 24 24" aria-hidden="true">
                  <path d="M7.5 16.5 L16.5 7.5 M9.2 7.5 H16.5 V14.8" />
                </svg>
              </button>
              <el-popconfirm
                :title="t('trend.fav.removeConfirm')"
                :confirm-button-text="t('trend.fav.removeConfirmBtn')"
                :cancel-button-text="t('common.cancel')"
                @confirm="onRemove(f)"
              >
                <template #reference>
                  <button
                    type="button"
                    class="act act-danger"
                    :title="t('trend.fav.removeTip')"
                    :aria-label="t('trend.fav.removeTip')"
                  >
                    <svg class="ico" viewBox="0 0 24 24" aria-hidden="true">
                      <path d="M5 7 H19 M9.2 7 V5.4 H14.8 V7 M6.6 7 L7.4 19 H16.6 L17.4 7" />
                      <path d="M10.5 10.6 V15.8 M13.5 10.6 V15.8" />
                    </svg>
                  </button>
                </template>
              </el-popconfirm>
            </div>
          </div>
        </article>
      </div>

      <!-- 卡片模式：一行多张、按容器宽度自动换行的流体网格 -->
      <div v-else class="card-grid">
        <article v-for="f in filtered" :key="f.repo" class="fcard group relative flex flex-col">
          <span class="rail" aria-hidden="true" />

          <!-- 头部：来源 + 仓库名 + 收藏星标 -->
          <div class="px-3.5 pb-2 pt-3">
            <div class="flex items-center gap-1.5">
              <span class="source">{{ sourceLabel(f.source) }}</span>
              <span v-if="f.language" class="lang">{{ f.language }}</span>
              <span class="ml-auto stars font-mono text-[10.5px] text-c-placeholder">
                <FavoriteStar :on="true" :size="11" tone="neutral" />
                {{ fmt(f.stars) }}
              </span>
            </div>
            <button type="button" class="repo mt-1.5" :title="f.repo_url" @click="onOpen(f)">
              {{ f.repo }}
            </button>
            <CopyRepoButton
              class="repocopy mt-1"
              :url="f.repo_url || `https://github.com/${f.repo}`"
            />
          </div>

          <!-- 简介 -->
          <div class="min-h-[38px] px-3.5">
            <p v-if="descFor(f).text" class="desc" :class="descFor(f).fallback ? 'desc-en' : ''">
              {{ descFor(f).text }}
            </p>
          </div>

          <!-- 解决了什么 -->
          <div v-if="f.problem_solved_zh" class="problem mx-3.5">
            <span class="problem-label">{{ t('trend.row.problemSolved') }}</span>
            <p class="problem-text">{{ f.problem_solved_zh }}</p>
          </div>

          <!-- 标签 + 收藏时间 -->
          <div class="mt-2 flex flex-wrap items-center gap-x-2 gap-y-1 px-3.5">
            <span v-for="tag in f.tags" :key="tag" class="tag">#{{ tag }}</span>
            <span class="ml-auto font-mono text-[9.5px] text-c-placeholder">
              {{ fmtDate(f.created_at) }}
            </span>
          </div>

          <!-- 备注（收藏页核心信息） -->
          <div class="note mx-3.5 mt-2">
            <template v-if="editingRepo === f.repo">
              <el-input
                v-model="draftNote"
                type="textarea"
                :rows="2"
                size="small"
                :placeholder="t('trend.fav.notePlaceholder')"
                maxlength="500"
                show-word-limit
              />
              <div class="mt-1.5 flex items-center gap-1.5">
                <button type="button" class="chip chip-on" :disabled="savingNote" @click="saveNote(f)">
                  {{ savingNote ? t('common.saving') : t('common.save') }}
                </button>
                <button type="button" class="chip" @click="cancelEdit">{{ t('common.cancel') }}</button>
              </div>
            </template>
            <template v-else>
              <div class="flex items-baseline justify-between gap-2">
                <span class="note-label">{{ t('trend.fav.noteLabel') }}</span>
                <button type="button" class="chip chip-ghost" @click="startEdit(f)">
                  {{ f.note ? t('common.edit') : t('trend.fav.noteAdd') }}
                </button>
              </div>
              <p class="note-text" :class="f.note ? '' : 'note-empty'">
                {{ f.note || t('trend.fav.noteEmpty') }}
              </p>
            </template>
          </div>

          <!-- 底部操作：打开 + 移除，常显（卡片无 hover 整行抬升的暗示） -->
          <div class="fcard-actions mt-auto flex items-center gap-1 px-3.5 pb-3 pt-2.5">
            <button type="button" class="chip w-full" @click="onOpen(f)">
              <el-icon class="mr-1"><Link /></el-icon>
              {{ t('common.open') }}
            </button>
            <el-popconfirm
              :title="t('trend.fav.removeConfirm')"
              :confirm-button-text="t('trend.fav.removeConfirmBtn')"
              :cancel-button-text="t('common.cancel')"
              @confirm="onRemove(f)"
            >
              <template #reference>
                <button
                  type="button"
                  class="act act-danger"
                  :title="t('trend.fav.removeTip')"
                  :aria-label="t('trend.fav.removeTip')"
                >
                  <svg class="ico" viewBox="0 0 24 24" aria-hidden="true">
                    <path d="M5 7 H19 M9.2 7 V5.4 H14.8 V7 M6.6 7 L7.4 19 H16.6 L17.4 7" />
                    <path d="M10.5 10.6 V15.8 M13.5 10.6 V15.8" />
                  </svg>
                </button>
              </template>
            </el-popconfirm>
          </div>
        </article>
      </div>
    </div>

    <!-- 添加仓库对话框 -->
    <el-dialog
      v-model="addDialogOpen"
      :title="t('trend.fav.dialog.title')"
      width="min(92vw, 520px)"
      align-center
      :close-on-click-modal="false"
      @keyup.enter="submitAddRef"
    >
      <div class="add-dialog">
        <p class="add-lead">
          {{ t('trend.fav.dialog.leadPre') }} <code>owner/name</code>{{ t('trend.fav.dialog.leadPost') }}
        </p>
        <el-input
          v-model="addRefInput"
          size="large"
          :placeholder="t('trend.fav.dialog.placeholder')"
          clearable
          autofocus
          :disabled="addingRef"
        >
          <template #prefix>
            <el-icon><Link /></el-icon>
          </template>
        </el-input>
        <div class="add-examples">
          {{ t('trend.fav.dialog.examplesLabel') }}
          <code>https://github.com/anefzaoui/misterdownloadmanager/</code>
          <span class="add-sep">·</span>
          <code>anefzaoui/misterdownloadmanager</code>
        </div>

        <!-- 结果与提示：解读未就绪时留在此处，便于稍后手动重试 -->
        <div v-if="addResult" class="add-result" :class="addResult.interpret_ok ? 'add-result-ok' : 'add-result-warn'">
          <p class="add-result-repo">{{ addResult.repo }}</p>
          <p class="add-result-msg">{{ addResult.message }}</p>
        </div>
      </div>

      <template #footer>
        <el-button size="small" :disabled="addingRef" @click="addDialogOpen = false">
          {{ addResult && !addResult.interpret_ok ? t('common.close') : t('common.cancel') }}
        </el-button>
        <el-button size="small" type="primary" :loading="addingRef" @click="submitAddRef">
          {{ addingRef ? t('trend.fav.dialog.adding') : t('trend.fav.dialog.submit') }}
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
/* 行：与榜单页一致的细线 + 竖标语言，去掉排名与读数带 */
.frow {
  position: relative;
  border: 1px solid var(--c-border-soft);
  border-radius: 10px;
  background: var(--c-surface);
  transition:
    border-color 180ms ease,
    background-color 180ms ease;
}

.frow:hover {
  border-color: var(--c-border);
  background: var(--c-surface-2);
}

.rail {
  position: absolute;
  left: -1px;
  top: 50%;
  width: 2px;
  height: 18px;
  border-radius: 0 2px 2px 0;
  background: rgb(var(--ac-brand-500) / 0.55);
  transform: translateY(-50%);
  transition: height 220ms cubic-bezier(0.16, 1, 0.3, 1);
}

.frow:hover .rail {
  height: calc(100% - 14px);
}

/* 卡片模式的流体网格：固定最小列宽、按容器宽度自动换行，无需断点 */
.card-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(100%, 288px), 1fr));
  gap: 10px;
  align-items: stretch;
}

.fcard {
  border: 1px solid var(--c-border-soft);
  border-radius: 10px;
  background: var(--c-surface);
  animation: fcard-in 360ms cubic-bezier(0.16, 1, 0.3, 1) backwards;
  transition:
    border-color 180ms ease,
    background-color 180ms ease,
    box-shadow 180ms ease;
}

.fcard:hover {
  border-color: var(--c-border);
  background: var(--c-surface-2);
  box-shadow: 0 4px 18px -10px rgb(0 0 0 / 0.35);
}

@keyframes fcard-in {
  from {
    opacity: 0;
    transform: translateY(6px);
  }

  to {
    opacity: 1;
    transform: none;
  }
}

/* 卡片里复制按钮的唤醒规则（列表里由 .frow:hover 负责） */
.fcard:hover .repocopy,
.fcard:focus-within .repocopy {
  opacity: 1;
}

.fcard-actions {
  border-top: 1px solid var(--c-border-soft);
}

@media (prefers-reduced-motion: reduce) {
  .fcard {
    animation: none;
  }
}

.repo {
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-family:
    'JetBrains Mono', 'Cascadia Code', Consolas, ui-monospace, monospace;
  font-size: 13px;
  font-weight: 500;
  letter-spacing: -0.01em;
  color: var(--c-strong);
  transition: color 150ms ease;
}

.repo:hover {
  color: rgb(var(--ac-brand-300));
  text-decoration: underline;
  text-underline-offset: 3px;
  text-decoration-color: rgb(var(--ac-brand-500) / 0.5);
}

/* 复制按钮：常态隐形，与榜单页同一套唤醒规则 */
.frow:hover .repocopy,
.frow:focus-within .repocopy {
  opacity: 1;
}

.source {
  border: 1px solid rgb(var(--ac-amber-500) / 0.3);
  border-radius: 3px;
  padding: 0 5px;
  font-size: 9.5px;
  line-height: 15px;
  color: rgb(var(--ac-amber-300) / 0.95);
}

.lang {
  border: 1px solid var(--c-border-soft);
  border-radius: 3px;
  padding: 0 5px;
  font-size: 10px;
  line-height: 15px;
  color: var(--c-muted);
}

.desc {
  margin-top: 6px;
  font-size: 13px;
  line-height: 1.62;
  color: var(--c-secondary);
  text-wrap: pretty;
}

.desc-en {
  color: var(--c-placeholder);
}

.problem {
  margin-top: 8px;
  padding-top: 7px;
  border-top: 1px solid var(--c-border-soft);
}

.problem-label {
  font-size: 9.5px;
  font-weight: 600;
  letter-spacing: 0.12em;
  text-transform: uppercase;
  color: rgb(var(--ac-brand-400) / 0.85);
}

.problem-text {
  margin-top: 2px;
  font-size: 12.5px;
  line-height: 1.6;
  color: var(--c-muted);
  text-wrap: pretty;
}

.tag {
  border-radius: 3px;
  background: var(--c-fill-faint);
  padding: 1px 5px;
  font-family:
    'JetBrains Mono', 'Cascadia Code', Consolas, ui-monospace, monospace;
  font-size: 9.5px;
  color: var(--c-placeholder);
}

/* 备注：不套卡片，只用一条发丝线和大一号的字重表达「这是我的笔记」 */
.note {
  margin-top: 8px;
  padding-top: 7px;
  border-top: 1px solid var(--c-border-soft);
}

.note-label {
  font-size: 9.5px;
  font-weight: 600;
  letter-spacing: 0.12em;
  text-transform: uppercase;
  color: var(--c-placeholder);
}

.note-text {
  margin-top: 2px;
  font-size: 12.5px;
  line-height: 1.6;
  color: var(--c-secondary);
  text-wrap: pretty;
}

.note-empty {
  color: var(--c-placeholder);
  opacity: 0.8;
}

/* 工具条切片 */
.chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 22px;
  border: 1px solid var(--c-border-soft);
  border-radius: 999px;
  padding: 0 9px;
  font-size: 11px;
  line-height: 1;
  color: var(--c-muted);
  background: transparent;
  transition:
    color 140ms ease,
    border-color 140ms ease,
    background-color 140ms ease;
}

.chip:hover {
  border-color: var(--c-border);
  background: var(--c-hover);
  color: var(--c-text);
}

.chip-on {
  border-color: rgb(var(--ac-brand-500) / 0.4);
  background: rgb(var(--ac-brand-500) / 0.12);
  color: rgb(var(--ac-brand-300));
}

.chip-count {
  font-family:
    'JetBrains Mono', 'Cascadia Code', Consolas, ui-monospace, monospace;
  font-size: 9.5px;
  opacity: 0.75;
}

.chip-sort {
  border-radius: 6px;
}

.chip-ghost {
  height: 18px;
  padding: 0 6px;
  border-color: transparent;
  font-size: 10px;
  opacity: 0.55;
}


.frow:hover .chip-ghost,
.frow:focus-within .chip-ghost {
  opacity: 1;
}

/* 星标读数：用与收藏按钮同源的实心小星，替掉字体里形状不定的 ★ 字符 */
.stars {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

/* 操作按钮 */
.actions {
  opacity: 0;
  transition: opacity 160ms ease;
}

.frow:hover .actions,
.frow:focus-within .actions {
  opacity: 1;
}

.act {
  display: grid;
  place-items: center;
  height: 24px;
  width: 24px;
  border-radius: 5px;
  color: var(--c-placeholder);
  transition:
    color 140ms ease,
    background-color 140ms ease;
}

/* 与榜单行操作区同一网格、同一线重 */
.ico {
  width: 15px;
  height: 15px;
  fill: none;
  stroke: currentColor;
  stroke-width: 1.5;
  stroke-linecap: round;
  stroke-linejoin: round;
}

.act:hover {
  background: var(--c-hover);
  color: var(--c-text);
}

.act-danger:hover {
  background: rgb(var(--ac-rose-500) / 0.12);
  color: rgb(var(--ac-rose-400));
}

/* 空态 / 骨架 */
.empty {
  display: flex;
  max-width: 560px;
  margin: 0 auto;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 56px 24px;
  border: 1px dashed var(--c-border-soft);
  border-radius: 10px;
  text-align: center;
}

.skeleton-row {
  display: flex;
  gap: 16px;
  border: 1px solid var(--c-border-soft);
  border-radius: 10px;
  padding: 14px;
}

.sk-line {
  height: 10px;
  border-radius: 4px;
  background: linear-gradient(
    90deg,
    var(--c-fill-faint) 25%,
    var(--c-fill) 37%,
    var(--c-fill-faint) 63%
  );
  background-size: 400% 100%;
  animation: sk 1.6s ease infinite;
}

@keyframes sk {
  0% {
    background-position: 100% 50%;
  }

  100% {
    background-position: 0 50%;
  }
}

@media (prefers-reduced-motion: reduce) {
  .sk-line {
    animation: none;
  }
}

/* 添加仓库对话框 */
.add-lead {
  margin-bottom: 12px;
  font-size: 12.5px;
  line-height: 1.6;
  color: var(--c-secondary);
}

.add-dialog code {
  border: 1px solid var(--c-border-soft);
  border-radius: 3px;
  background: var(--c-fill-faint);
  padding: 1px 4px;
  font-family: 'JetBrains Mono', 'Cascadia Code', Consolas, ui-monospace, monospace;
  font-size: 11px;
  color: var(--c-muted);
}

.add-examples {
  margin-top: 10px;
  font-size: 11px;
  line-height: 1.8;
  color: var(--c-placeholder);
}

.add-sep {
  margin: 0 4px;
  opacity: 0.5;
}

.add-result {
  margin-top: 14px;
  border: 1px solid var(--c-border-soft);
  border-left-width: 2px;
  border-radius: 6px;
  padding: 9px 11px;
  background: var(--c-fill-faint);
}

.add-result-ok {
  border-left-color: rgb(var(--ac-brand-500) / 0.7);
}

.add-result-warn {
  border-left-color: rgb(var(--ac-amber-500) / 0.7);
}

.add-result-repo {
  font-family: 'JetBrains Mono', 'Cascadia Code', Consolas, ui-monospace, monospace;
  font-size: 12px;
  font-weight: 500;
  color: var(--c-strong);
}

.add-result-msg {
  margin-top: 3px;
  font-size: 11px;
  line-height: 1.6;
  color: var(--c-muted);
}
</style>

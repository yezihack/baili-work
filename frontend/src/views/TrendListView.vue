<script setup lang="ts">
/**
 * TrendShift 榜单视图。
 *
 * 六个榜单共用本组件，靠 viewKey 解析出 source 区分。
 * 数据来自 Go 侧 internal/trendshift（读 JSON 快照），
 * 历史上下文（是否首次上榜 / 名次变化）由 Python 侧预计算。
 *
 * 本视图新增能力：
 *   - 「更新数据」：后端运行采集脚本 run_sync.py 重新采集并刷新（点击更新）；
 *   - 后台自动采集完成时会收到 trend:updated 事件并自动刷新（自身更新）；
 *   - 每条仓库的「AI 解读」：调用已配置的 AI 生成中文解说。
 */
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'

import {
  fetchTrendList,
  fetchTrendMeta,
  logger,
  openExternal,
  refreshTrendData,
  updateTrendData,
  aiInterpretRepo,
  getSettings,
  onTrendUpdated,
} from '@/api/backend'
import { VIEW_TO_SOURCE, type TrendItem, type TrendListResult, type TrendMeta } from '@/types/trendshift'
import type { TabItem } from '@/types/tab'
import type { UpdateResult } from '@/types/settings'

const props = defineProps<{ tab?: TabItem }>()

const viewKey = computed(() => props.tab?.viewKey ?? '')
const source = computed(() => VIEW_TO_SOURCE[viewKey.value] ?? 'daily')

const loading = ref(false)
const refreshing = ref(false)
const updating = ref(false)
const error = ref('')
const meta = ref<TrendMeta | null>(null)
const result = ref<TrendListResult | null>(null)

// AI 是否启用（决定「AI 解读」入口是否展示）
const aiEnabled = ref(false)

// 「更新数据」结果弹窗
const updateDialog = ref(false)
const updateResult = ref<UpdateResult | null>(null)

// 「AI 解读」对话框
const aiDialog = ref(false)
const aiLoading = ref(false)
const aiTarget = ref<TrendItem | null>(null)
const aiText = ref('')
const aiError = ref('')

// 筛选状态
const keyword = ref('')
const sortBy = ref('rank')
const order = ref<'asc' | 'desc'>('asc')
const onlyNew = ref(false)

const activeBoard = computed(() =>
  meta.value?.boards.find((b) => b.source === source.value) ?? null,
)

const items = computed<TrendItem[]>(() => result.value?.items ?? [])
const newCount = computed(() => result.value?.new_count ?? 0)

const sortOptions = [
  { label: '名次', value: 'rank' },
  { label: '涨星数', value: 'stars_gained' },
  { label: '总星数', value: 'stars' },
  { label: '上榜次数', value: 'times_listed' },
  { label: '仓库名', value: 'repo' },
  { label: '语言', value: 'language' },
]

async function loadMeta(): Promise<void> {
  try {
    meta.value = await fetchTrendMeta()
  } catch (err) {
    logger.warn('读取 TrendShift 元信息失败', String(err))
  }
}

async function loadList(): Promise<void> {
  if (!source.value) return
  loading.value = true
  error.value = ''
  try {
    result.value = await fetchTrendList({
      source: source.value,
      keyword: keyword.value,
      sortBy: sortBy.value,
      order: order.value,
      onlyNew: onlyNew.value,
    })
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
    result.value = null
    logger.error('查询榜单失败', source.value, error.value)
  } finally {
    loading.value = false
  }
}

/** 「更新数据」：后端运行采集脚本并重新加载快照 */
async function onUpdate(): Promise<void> {
  updating.value = true
  updateResult.value = null
  try {
    const res = await updateTrendData()
    updateResult.value = res
    updateDialog.value = true
    if (res.success) {
      meta.value = res.meta
      await loadList()
      ElMessage.success('榜单数据已更新')
    } else {
      ElMessage.warning('更新未完全成功，详见弹窗')
    }
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
    ElMessage.error('更新请求失败：' + error.value)
  } finally {
    updating.value = false
  }
}

/** 仅重新读取本地快照（不做采集） */
async function onRefresh(): Promise<void> {
  refreshing.value = true
  try {
    meta.value = await refreshTrendData()
    await loadList()
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
  } finally {
    refreshing.value = false
  }
}

function onOpenRepo(item: TrendItem): void {
  void openExternal(item.repo_url || `https://github.com/${item.repo}`)
}

function onOpenBoard(): void {
  const url = activeBoard.value?.url
  if (url) void openExternal(url)
}

/** 打开「AI 解读」对话框并请求解读 */
async function onAIInterpret(item: TrendItem): Promise<void> {
  aiTarget.value = item
  aiDialog.value = true
  aiLoading.value = true
  aiText.value = ''
  aiError.value = ''
  try {
    const text = await aiInterpretRepo(item.repo, item.language, item.description, item.stars)
    aiText.value = text
  } catch (err) {
    aiError.value = err instanceof Error ? err.message : String(err)
  } finally {
    aiLoading.value = false
  }
}

/** 后台自动采集完成时触发：刷新元信息与列表 */
function handleTrendUpdated(m: TrendMeta): void {
  meta.value = m
  void loadList()
  ElMessage.info('榜单已自动更新')
}

let offTrendUpdated: (() => void) | null = null

/** 名次变化 → 展示文案与颜色（沿用中国习惯：涨红跌绿） */
function rankChangeText(item: TrendItem): string {
  if (item.is_new || !item.prev_rank) return '新上榜'
  if (item.rank_change > 0) return `↑ ${item.rank_change}`
  if (item.rank_change < 0) return `↓ ${Math.abs(item.rank_change)}`
  return '持平'
}

function rankChangeClass(item: TrendItem): string {
  if (item.is_new || !item.prev_rank) return 'text-brand-300 bg-brand-500/15 border-brand-500/30'
  if (item.rank_change > 0) return 'text-rose-400 bg-rose-500/10 border-rose-500/30'
  if (item.rank_change < 0) return 'text-emerald-400 bg-emerald-500/10 border-emerald-500/30'
  return 'text-slate-400 bg-white/5 border-white/10'
}

/** 千分位 */
function fmt(v: number): string {
  if (!v) return '—'
  return v.toLocaleString('en-US')
}

/** 涨星数简写：13046 → 13.0k */
function fmtGain(v: number): string {
  if (!v) return '—'
  if (v >= 1000) return `${(v / 1000).toFixed(1)}k`
  return String(v)
}

/** 元信息条上的时效提示 */
const staleText = computed(() => {
  const m = meta.value
  if (!m) return ''
  if (m.load_error) return '数据未加载'
  if (!m.latest_date) return '暂无数据'
  if (m.is_stale) return `数据滞后 ${m.stale_days} 天`
  return '数据最新'
})

const staleType = computed<'success' | 'warning' | 'info' | 'danger'>(() => {
  const m = meta.value
  if (!m || m.load_error) return 'danger'
  if (m.is_stale) return 'warning'
  return 'success'
})

/** 历史是否可用：只有积累两天以上才能算「昨天是否出现」 */
const historyHint = computed(() => {
  const m = meta.value
  if (!m) return ''
  if (m.load_error) return m.load_error
  if (!m.has_history) {
    return '历史数据仅 1 天，全部条目暂时都会显示为「新上榜」——明天起才具备昨日对比能力。'
  }
  return `已积累 ${m.snapshot_days} 天快照，可对比昨日名次变化。`
})

watch([source, sortBy, order, onlyNew], () => {
  void loadList()
})

watch(keyword, () => {
  void loadList()
})

onMounted(() => {
  void loadMeta()
  void loadList()
  // 读取 AI 启用状态（决定入口展示），失败不影响榜单本身
  void getSettings()
    .then((s) => {
      aiEnabled.value = s.ai.enabled
    })
    .catch(() => {
      aiEnabled.value = false
    })
  // 订阅后台自动更新事件
  offTrendUpdated = onTrendUpdated(handleTrendUpdated)
})

onUnmounted(() => {
  offTrendUpdated?.()
})
</script>

<template>
  <div class="flex h-full min-h-0 flex-col">
    <!-- 顶部：榜单标题 + 时效 + 筛选 -->
    <header class="shrink-0 border-b border-white/[0.07] bg-shell-900 px-6 py-4">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div class="min-w-0">
          <div class="flex items-center gap-2">
            <h1 class="text-base font-semibold text-slate-100">
              {{ result?.label || activeBoard?.label || '榜单' }}
            </h1>
            <el-tag v-if="newCount > 0" size="small" type="warning" effect="plain">
              {{ newCount }} 个新上榜
            </el-tag>
          </div>
          <p class="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-slate-400">
            <span>数据截至 <span class="font-medium text-slate-300">{{ meta?.latest_date || '—' }}</span></span>
            <span v-if="meta">
              共 {{ meta.total_repos }} 个仓库 · {{ meta.total_rows }} 条记录 · 快照 {{ meta.snapshot_days }} 天
            </span>
            <span v-if="meta && meta.profiled_zh">
              已生成 {{ meta.profiled_zh }} 条中文解读
            </span>
          </p>
        </div>

        <div class="flex shrink-0 items-center gap-2">
          <el-tag :type="staleType" size="small" effect="light">{{ staleText }}</el-tag>
          <el-button size="small" :loading="updating" @click="onUpdate">
            <el-icon class="mr-1"><Refresh /></el-icon>
            {{ updating ? '更新中…' : '更新数据' }}
          </el-button>
          <el-button size="small" :loading="refreshing" @click="onRefresh">重读本地</el-button>
          <el-button v-if="activeBoard" size="small" type="primary" plain @click="onOpenBoard">
            打开源站
          </el-button>
        </div>
      </div>

      <!-- 筛选栏 -->
      <div class="mt-3 flex flex-wrap items-center gap-2">
        <el-input
          v-model="keyword"
          size="small"
          placeholder="搜索仓库 / 描述 / 中文解读"
          clearable
          class="!w-64"
        >
          <template #prefix>
            <el-icon><Search /></el-icon>
          </template>
        </el-input>

        <el-select v-model="sortBy" size="small" class="!w-32">
          <el-option v-for="opt in sortOptions" :key="opt.value" :label="opt.label" :value="opt.value" />
        </el-select>

        <el-radio-group v-model="order" size="small">
          <el-radio-button value="asc">升序</el-radio-button>
          <el-radio-button value="desc">降序</el-radio-button>
        </el-radio-group>

        <el-checkbox v-model="onlyNew" size="small">只看首次上榜</el-checkbox>

        <span class="ml-auto text-xs text-slate-500">
          共 {{ result?.total ?? 0 }} 条
        </span>
      </div>

      <el-alert
        v-if="historyHint"
        class="mt-3"
        :type="meta?.has_history ? 'success' : 'warning'"
        :closable="false"
        :title="historyHint"
      />
    </header>

    <!-- 主体：仓库列表 -->
    <div class="min-h-0 flex-1 overflow-auto px-6 py-4">
      <el-skeleton v-if="loading && items.length === 0" :rows="6" animated />

      <el-empty
        v-else-if="error"
        :description="error"
      >
        <el-button size="small" @click="loadList">重试</el-button>
      </el-empty>

      <el-empty v-else-if="items.length === 0" description="没有符合条件的仓库" />

      <div v-else class="space-y-2">
        <article
          v-for="item in items"
          :key="`${item.repo}-${item.rank}`"
          class="wb-card p-3.5 transition hover:border-brand-500/40"
        >
          <div class="flex items-start gap-3">
            <!-- 名次 -->
            <div
              class="grid h-9 w-9 shrink-0 place-items-center rounded-md text-sm font-semibold"
              :class="item.rank <= 3 ? 'bg-brand-500 text-shell-950' : 'bg-white/5 text-slate-300'"
            >
              {{ item.rank }}
            </div>

            <!-- 主体 -->
            <div class="min-w-0 flex-1">
              <!-- 标题行 -->
              <div class="flex flex-wrap items-center gap-2">
                <button
                  type="button"
                  class="truncate text-[13.5px] font-medium text-brand-400 hover:text-brand-300 hover:underline"
                  :title="item.repo_url"
                  @click="onOpenRepo(item)"
                >
                  {{ item.repo }}
                </button>

                <span
                  class="shrink-0 rounded border px-1.5 py-0.5 text-[10.5px] font-medium"
                  :class="rankChangeClass(item)"
                >
                  {{ rankChangeText(item) }}
                </span>

                <el-tag v-if="item.language" size="small" effect="plain" type="info">
                  {{ item.language }}
                </el-tag>

                <span v-if="item.period_label" class="text-[11px] text-slate-500">
                  {{ item.period_label }}
                </span>

                <el-button
                  v-if="aiEnabled"
                  size="small"
                  text
                  class="!ml-1 !px-1.5 !text-brand-300"
                  @click="onAIInterpret(item)"
                >
                  <el-icon class="mr-0.5"><MagicStick /></el-icon>
                  AI 解读
                </el-button>
              </div>

              <!-- 数值行 -->
              <div class="mt-1.5 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-slate-400">
                <span>
                  总星标
                  <span class="font-mono font-medium text-slate-200">{{ fmt(item.stars) }}</span>
                </span>
                <span>
                  本榜涨星
                  <span class="font-mono font-medium text-rose-400">{{ fmtGain(item.stars_gained) }}</span>
                </span>
                <span v-if="item.forks">
                  Fork
                  <span class="font-mono text-slate-300">{{ fmt(item.forks) }}</span>
                </span>
                <span v-if="item.score">
                  Score
                  <span class="font-mono text-slate-300">{{ fmt(item.score) }}</span>
                </span>
                <span v-if="item.contributors">
                  贡献者
                  <span class="font-mono text-slate-300">{{ item.contributors }}</span>
                </span>
                <span v-if="item.license_name">
                  {{ item.license_name }}
                </span>
              </div>

              <!-- 中文解读 -->
              <p v-if="item.description_zh" class="mt-2 text-[13px] leading-relaxed text-slate-300">
                {{ item.description_zh }}
              </p>
              <p v-else-if="item.description" class="mt-2 text-[13px] leading-relaxed text-slate-500">
                {{ item.description }}
              </p>

              <!-- 解决了什么问题 -->
              <div
                v-if="item.problem_solved_zh"
                class="mt-2 rounded-md border-l-2 border-brand-500/40 bg-brand-500/10 px-2.5 py-1.5"
              >
                <span class="text-[11px] font-medium text-brand-300">解决了什么</span>
                <p class="mt-0.5 text-[12.5px] leading-relaxed text-slate-300">
                  {{ item.problem_solved_zh }}
                </p>
              </div>

              <!-- 标签 + 历史 -->
              <div class="mt-2 flex flex-wrap items-center gap-1.5">
                <el-tag
                  v-for="tag in item.tags"
                  :key="tag"
                  size="small"
                  effect="plain"
                  class="!text-[10.5px]"
                >
                  {{ tag }}
                </el-tag>

                <span class="ml-auto text-[11px] text-slate-500">
                  <template v-if="item.times_listed > 1">
                    累计上榜 {{ item.times_listed }} 次 · 上次 {{ item.last_seen_date }}
                  </template>
                  <template v-else> 首次出现在 {{ item.first_seen_date || meta?.latest_date }} </template>
                </span>
              </div>
            </div>
          </div>
        </article>
      </div>
    </div>

    <!-- 更新结果弹窗 -->
    <el-dialog
      v-model="updateDialog"
      title="更新数据"
      width="640px"
      align-center
      class="wb-dialog"
    >
      <div v-if="updateResult">
        <el-alert
          :type="updateResult.success ? 'success' : 'error'"
          :closable="false"
          :title="updateResult.success ? '采集成功，快照已刷新' : '更新未完成'"
        />
        <p v-if="updateResult.error" class="mt-2 text-xs text-rose-400">{{ updateResult.error }}</p>
        <div class="mt-3">
          <div class="mb-1 text-[11px] font-medium uppercase tracking-wide text-slate-500">
            采集脚本输出
          </div>
          <pre
            class="max-h-64 overflow-auto rounded-md border border-white/10 bg-shell-950 p-3 font-mono text-[11.5px] leading-relaxed text-slate-300 whitespace-pre-wrap"
          >{{ updateResult.output || '（无输出）' }}</pre>
        </div>
      </div>
      <template #footer>
        <el-button size="small" @click="updateDialog = false">关闭</el-button>
      </template>
    </el-dialog>

    <!-- AI 解读弹窗 -->
    <el-dialog
      v-model="aiDialog"
      title="AI 解读"
      width="600px"
      align-center
      class="wb-dialog"
    >
      <div v-if="aiTarget" class="mb-2 text-sm text-slate-400">
        仓库：<span class="font-medium text-brand-300">{{ aiTarget.repo }}</span>
        <span v-if="aiTarget.language" class="ml-2 text-slate-500">{{ aiTarget.language }}</span>
      </div>

      <el-skeleton v-if="aiLoading" :rows="5" animated />
      <el-alert
        v-else-if="aiError"
        type="error"
        :closable="false"
        :title="aiError"
      />
      <div
        v-else
        class="rounded-md border border-white/10 bg-shell-950 p-3.5 text-[13.5px] leading-relaxed text-slate-200 whitespace-pre-wrap"
      >
        {{ aiText }}
      </div>
      <template #footer>
        <el-button size="small" @click="aiDialog = false">关闭</el-button>
      </template>
    </el-dialog>
  </div>
</template>

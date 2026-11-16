<script setup lang="ts">
/**
 * GitHub 榜单 · 仓库星图。
 *
 * 回答的问题不是「今天谁涨得快」，而是「工作台库里到底收了哪些仓库」。
 * 数据来自后端 GetTrendAtlas：跨六个榜单、跨全部快照按 repo 去重，
 * 每个仓库取最近一次快照的状态，再按标签/描述归入主题。
 *
 * 展示取舍：
 *   - 节点 = 仓库，大小随 stars（对数），颜色随主题；连线指向所属主题的中心节点；
 *   - 用确定性的「星系排布」而非力模拟：近千个节点也能瞬间出图、可缩放拖拽；
 *   - 切主题时只重排该主题的节点，右侧列表与星图始终指向同一份筛选结果；
 *   - 点节点开详情抽屉，复用已有的跨榜详情接口。
 */
import { computed, onMounted, ref } from 'vue'
import type { EChartsCoreOption } from 'echarts/core'
import { ElMessage } from 'element-plus'
import { Refresh, Search, Link as LinkIcon } from '@element-plus/icons-vue'

import EChart from '@/components/workbench/EChart.vue'
import {
  aiInterpretRepo,
  fetchTrendAtlas,
  fetchTrendRepoDetail,
  isWailsRuntime,
  logger,
  openExternal,
} from '@/api/backend'
import { SOURCE_LABELS } from '@/types/trendshift'
import type { TrendAtlas, TrendAtlasRepo, TrendRepoDetail } from '@/types/trendshift'
import { useChartColors, withAlpha } from '@/utils/chartColors'

/** 浏览器预览模式（脱离 Wails 单独调界面）：数据来自 api/preview-trend.ts */
const previewMode = !isWailsRuntime()

interface TopicTab {
  key: string
  label: string
  description: string
  count: number
}

interface GraphNode {
  id: string
  name: string
  x: number
  y: number
  value: number
  symbolSize: number
  itemStyle: Record<string, unknown>
  label?: Record<string, unknown>
  z?: number
  kind: 'hub' | 'repo'
  topicKey: string
  /** 中心节点的中文名与仓库数，供 tooltip 用 */
  hubLabel?: string
  count?: number
  repo?: TrendAtlasRepo
  showLabel?: boolean
}

interface GraphLink {
  source: string
  target: string
  lineStyle: Record<string, unknown>
}

const GOLDEN_ANGLE = Math.PI * (3 - Math.sqrt(5))
const LIST_LIMIT = 40

const atlas = ref<TrendAtlas | null>(null)
const loading = ref(false)
const error = ref('')
const activeTopic = ref('all')
const keyword = ref('')
const drawerOpen = ref(false)
const selectedRepo = ref<TrendAtlasRepo | null>(null)
const detail = ref<TrendRepoDetail | null>(null)
const detailLoading = ref(false)
const interpreting = ref(false)

const colors = useChartColors()

async function load(): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    if (previewMode && import.meta.env.DEV) {
      atlas.value = (await import('@/api/preview-trend')).previewTrendAtlas()
    } else {
      atlas.value = await fetchTrendAtlas()
    }
  } catch (err) {
    error.value = `读取工作台库中的仓库失败：${String(err)}`
    logger.warn('读取仓库星图失败', String(err))
  } finally {
    loading.value = false
  }
}

onMounted(load)

const tabs = computed<TopicTab[]>(() => {
  const all: TopicTab = {
    key: 'all',
    label: '全部',
    description: '工作台库里出现过的所有仓库',
    count: atlas.value?.total ?? 0,
  }
  return [all, ...(atlas.value?.topics ?? []).filter((t) => t.count > 0)]
})

const activeTab = computed(() => tabs.value.find((t) => t.key === activeTopic.value) ?? tabs.value[0])

const filtered = computed<TrendAtlasRepo[]>(() => {
  const kw = keyword.value.trim().toLowerCase()
  return (atlas.value?.repos ?? []).filter((repo) => {
    if (activeTopic.value !== 'all' && repo.topic !== activeTopic.value) return false
    if (!kw) return true
    return [repo.repo, repo.description, repo.description_zh, repo.language, ...repo.tags]
      .join(' ')
      .toLowerCase()
      .includes(kw)
  })
})

function topicColor(key: string): string {
  const palette = colors.value.palette
  const idx = atlas.value?.topics.findIndex((t) => t.key === key) ?? -1
  return palette[(idx < 0 ? palette.length - 1 : idx) % palette.length]
}

function topicLabel(key: string): string {
  return atlas.value?.topics.find((t) => t.key === key)?.label ?? key
}

function formatStars(stars: number): string {
  if (stars >= 10000) return `${(stars / 10000).toFixed(1)}万`
  if (stars >= 1000) return `${(stars / 1000).toFixed(1)}k`
  return String(stars)
}

function shortName(repo: string): string {
  const parts = repo.split('/')
  return parts[parts.length - 1] ?? repo
}

function escapeHtml(text: string): string {
  return text.replace(/[&<>"']/g, (ch) => {
    const map: Record<string, string> = { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }
    return map[ch] ?? ch
  })
}

/** 确定性星系排布：主题中心围成一圈，仓库沿黄金角螺旋散在其周围。 */
function buildGraph(list: TrendAtlasRepo[], topicKey: string): { nodes: GraphNode[]; links: GraphLink[] } {
  const nodes: GraphNode[] = []
  const links: GraphLink[] = []
  const groups = new Map<string, TrendAtlasRepo[]>()
  for (const repo of list) {
    const group = groups.get(repo.topic) ?? []
    group.push(repo)
    groups.set(repo.topic, group)
  }
  const keys = [...groups.keys()]

  keys.forEach((key, groupIndex) => {
    const repos = groups.get(key) ?? []
    const color = topicColor(key)
    const hubAngle = topicKey === 'all' ? (groupIndex / Math.max(keys.length, 1)) * Math.PI * 2 - Math.PI / 2 : 0
    const hubX = Math.cos(hubAngle) * (topicKey === 'all' ? 560 : 0)
    const hubY = Math.sin(hubAngle) * (topicKey === 'all' ? 430 : 0)

    nodes.push({
      id: `hub:${key}`,
      name: topicLabel(key),
      x: hubX,
      y: hubY,
      value: repos.length,
      symbolSize: topicKey === 'all' ? 34 : 44,
      kind: 'hub',
      z: 10,
      label: {
        color: colors.value.strong,
        fontSize: 12,
        fontWeight: 'bold',
        position: 'bottom',
        distance: 9,
        backgroundColor: withAlpha(colors.value.surface, 0.92),
        padding: [2, 5],
        borderRadius: 4,
      },
      topicKey: key,
      hubLabel: topicLabel(key),
      count: repos.length,
      showLabel: true,
      itemStyle: {
        color,
        borderColor: colors.value.surface,
        borderWidth: 3,
        shadowBlur: 16,
        shadowColor: withAlpha(color, 0.5),
      },
    })

    repos.forEach((repo, i) => {
      const angle = i * GOLDEN_ANGLE
      const radius = (topicKey === 'all' ? 110 : 108) + (topicKey === 'all' ? 9 : 16) * Math.sqrt(i)
      const nodeId = `repo:${repo.repo}`
      nodes.push({
        id: nodeId,
        name: shortName(repo.repo),
        x: hubX + Math.cos(angle) * radius,
        y: hubY + Math.sin(angle) * radius,
        value: repo.stars,
        symbolSize: Math.min(26, 7 + Math.log10(Math.max(1, repo.stars)) * 3.2),
        kind: 'repo',
        topicKey: key,
        repo,
        // 只给头部节点常驻标签，其余靠悬停/点击显示，近千节点时不会糊成一片
        showLabel: i < (topicKey === 'all' ? 2 : 10) || repo.stars >= 100000,
        itemStyle: {
          color: withAlpha(color, 0.78),
          borderColor: color,
          borderWidth: 0.6,
        },
      })
      links.push({
        source: `hub:${key}`,
        target: nodeId,
        lineStyle: { color: withAlpha(color, topicKey === 'all' ? 0.2 : 0.28), width: 0.7 },
      })
    })
  })

  return { nodes, links }
}

const option = computed<EChartsCoreOption | null>(() => {
  const list = filtered.value
  if (!atlas.value || list.length === 0) return null
  const { nodes, links } = buildGraph(list, activeTopic.value)
  const paletteColors = colors.value
  return {
    animation: list.length <= 250,
    animationDuration: 320,
    tooltip: {
      ...paletteColors.tooltip,
      trigger: 'item',
      confine: true,
      formatter: (params: unknown) => {
        const p = params as { dataType?: string; data?: GraphNode }
        if (p.dataType !== 'node' || !p.data) return ''
        if (p.data.kind === 'hub') {
          return `<b>${escapeHtml(p.data.hubLabel ?? '')}</b><br/>${p.data.count ?? 0} 个仓库 · 点击只看这一主题`
        }
        const repo = p.data.repo
        if (!repo) return ''
        const intro = repo.description_zh || repo.description || '暂无简介'
        const langs = repo.language ? ` · ${escapeHtml(repo.language)}` : ''
        const sourceLabels = repo.sources.map((s) => SOURCE_LABELS[s] ?? s).join('、')
        return [
          `<b>${escapeHtml(repo.repo)}</b>`,
          `主题：${escapeHtml(topicLabel(repo.topic))}${langs}`,
          `★ ${formatStars(repo.stars)} · 上榜 ${repo.times_listed} 次 · ${escapeHtml(sourceLabels)}`,
          `<span style="opacity:.8">${escapeHtml(intro.slice(0, 110))}</span>`,
          '<span style="opacity:.55">点击查看详情</span>',
        ].join('<br/>')
      },
    },
    series: [
      {
        type: 'graph',
        layout: 'none',
        roam: true,
        draggable: true,
        scaleLimit: { min: 0.25, max: 6 },
        zoom: activeTopic.value === 'all' ? 0.82 : 1,
        data: nodes,
        links,
        edgeSymbol: ['none', 'none'],
        lineStyle: { color: paletteColors.borderSoft, width: 0.7, opacity: 0.5 },
        label: {
          show: true,
          color: paletteColors.label,
          fontSize: 10,
          formatter: (params: unknown) => {
            const node = (params as { data?: GraphNode }).data
            if (!node?.showLabel) return ''
            return node.kind === 'hub' ? node.name : node.name
          },
        },
        emphasis: {
          focus: 'adjacency',
          scale: 1.25,
          label: {
            show: true,
            color: paletteColors.strong,
            fontSize: 12,
            fontWeight: 'bold',
            formatter: (params: unknown) => {
              const node = (params as { data?: GraphNode }).data
              return node?.kind === 'hub' ? node.name : shortName(node?.repo?.repo ?? node?.name ?? '')
            },
          },
        },
      },
    ],
  }
})

function onChartClick(params: unknown): void {
  const p = params as { dataType?: string; data?: GraphNode }
  if (p.dataType !== 'node' || !p.data) return
  if (p.data.kind === 'hub') {
    activeTopic.value = p.data.topicKey
    return
  }
  if (p.data.repo) void openRepo(p.data.repo)
}

async function openRepo(repo: TrendAtlasRepo): Promise<void> {
  selectedRepo.value = repo
  drawerOpen.value = true
  detail.value = null
  if (previewMode) {
    detail.value = {
      repo: repo.repo,
      repo_url: repo.repo_url,
      description_zh: repo.description_zh,
      problem_solved_zh: '',
      description: repo.description,
      language: repo.language,
      tags: repo.tags,
      records: [],
    }
    return
  }
  detailLoading.value = true
  try {
    const loaded = await fetchTrendRepoDetail(repo.repo)
    detail.value = loaded
    // 库里确实没有中文解读时，用已配置的 AI 现场补写并持久化到 repo_profiles；
    // 未配置/失败只记日志，仍保留原简介，不让抽屉打不开。
    if (!loaded.description_zh && (loaded.description || repo.description)) {
      await fillInterpretation(true)
    }
  } catch (err) {
    ElMessage.error(`读取仓库详情失败：${String(err)}`)
  } finally {
    detailLoading.value = false
  }
}

/** 缺中文解读时调用 AI 生成并写回工作台库；silent 用于进入抽屉时的自动补写。 */
async function fillInterpretation(silent = false): Promise<void> {
  const repo = selectedRepo.value
  if (!repo || interpreting.value || previewMode) return
  interpreting.value = true
  try {
    const current = detail.value
    const result = await aiInterpretRepo(
      repo.repo,
      current?.language || repo.language,
      current?.description || repo.description,
      repo.stars,
    )
    const text = [result.description_zh, result.problem_solved_zh].filter(Boolean).join('；')
    if (text) {
      if (detail.value) detail.value = { ...detail.value, description_zh: text, problem_solved_zh: '' }
      repo.description_zh = text
    }
  } catch (err) {
    if (!silent) ElMessage.warning(`AI 补充解读失败：${String(err)}`)
    logger.warn('AI 补充解读失败', String(err))
  } finally {
    interpreting.value = false
  }
}

function openRepoLink(): void {
  const url = detail.value?.repo_url || selectedRepo.value?.repo_url
  if (url) void openExternal(url)
}
</script>

<template>
  <div class="flex h-full min-h-0 flex-col" data-atlas-scope>
    <header class="shrink-0 border-b border-c-border-soft bg-c-surface px-6 py-3.5">
      <div class="flex items-center justify-between gap-3">
        <div>
          <p class="wb-eyebrow">GitHub 榜单</p>
          <h1 class="mt-0.5 font-display text-lg font-semibold text-c-strong">仓库星图</h1>
          <p class="mt-0.5 text-[11px] text-c-placeholder">
            工作台库里出现过的全部仓库 · 跨榜单跨快照按仓库名去重 · 按主题聚成星座
          </p>
        </div>
        <div class="flex items-center gap-3 text-[11px] text-c-placeholder">
          <span v-if="atlas">
            收录 <strong class="font-mono text-c-strong">{{ atlas.total }}</strong> 个仓库
            <span class="mx-1.5 text-c-divider">|</span>
            数据截至 <strong class="font-mono text-c-secondary">{{ atlas.latest_date || '—' }}</strong>
          </span>
          <button type="button" class="atlas-icon-btn" title="重新读取工作台库" :disabled="loading" @click="load">
            <el-icon :size="12" :class="loading ? 'animate-spin' : ''"><Refresh /></el-icon>
          </button>
        </div>
      </div>
    </header>

    <el-alert v-if="error" type="error" :closable="false" :title="error" class="m-4 mb-0" />

    <div class="flex min-h-0 flex-1 gap-3 px-5 py-4">
      <section class="wb-panel atlas-stage relative flex min-w-0 flex-1 flex-col overflow-hidden">
        <!-- 主题切换 + 搜索 -->
        <div class="atlas-toolbar">
          <div class="atlas-tabs">
            <button
              v-for="tab in tabs"
              :key="tab.key"
              type="button"
              class="atlas-tab"
              :class="activeTopic === tab.key ? 'is-on' : ''"
              :title="tab.description"
              @click="activeTopic = tab.key"
            >
              <span class="atlas-dot" :style="{ background: tab.key === 'all' ? 'var(--c-text)' : topicColor(tab.key) }" />
              {{ tab.label }}
              <span class="atlas-tab__count">{{ tab.count }}</span>
            </button>
          </div>
          <label class="atlas-search">
            <el-icon :size="13"><Search /></el-icon>
            <input v-model="keyword" type="search" placeholder="搜仓库名、语言或简介" />
          </label>
        </div>

        <!-- 星图画布 -->
        <div class="atlas-canvas">
          <EChart v-if="option" :option="option" @chart-click="onChartClick" />
          <div v-else-if="loading" class="atlas-hint">正在读取工作台库…</div>
          <div v-else class="atlas-hint">
            {{ atlas ? '当前筛选条件下没有仓库' : '暂无榜单数据' }}
          </div>
          <div v-if="loading && atlas" class="atlas-loading">刷新中…</div>
        </div>

        <!-- 底部提示：让「连线」与「节点大小」的含义一眼可读 -->
        <div class="atlas-foot">
          <span>连线：仓库 → 所属主题</span>
          <span class="text-c-divider">|</span>
          <span>节点越大 stars 越多</span>
          <span class="text-c-divider">|</span>
          <span>滚轮缩放 · 拖拽平移 · 点中心只看该主题</span>
          <span class="ml-auto font-mono">{{ filtered.length }} / {{ atlas?.total ?? 0 }}</span>
        </div>
      </section>

      <!-- 右侧列表：星图看分布，列表负责精确查找 -->
      <aside class="wb-panel atlas-rail hidden xl:flex">
        <div class="atlas-rail__head">
          <p class="wb-eyebrow">当前主题</p>
          <h2 class="mt-0.5 text-sm font-semibold text-c-strong">{{ activeTab?.label }}</h2>
          <p class="mt-1 text-[11px] leading-relaxed text-c-muted">{{ activeTab?.description }}</p>
        </div>
        <div class="atlas-rail__list">
          <button
            v-for="repo in filtered.slice(0, LIST_LIMIT)"
            :key="repo.repo"
            type="button"
            class="atlas-repo"
            :class="selectedRepo?.repo === repo.repo ? 'is-on' : ''"
            @click="openRepo(repo)"
          >
            <span class="atlas-repo__dot" :style="{ background: topicColor(repo.topic) }" />
            <span class="min-w-0 flex-1">
              <span class="block truncate text-[12px] font-medium text-c-strong">{{ shortName(repo.repo) }}</span>
              <span class="block truncate text-[10px] text-c-muted">{{ repo.repo }}</span>
            </span>
            <span class="shrink-0 font-mono text-[10px] text-c-secondary">★ {{ formatStars(repo.stars) }}</span>
          </button>
          <p v-if="filtered.length > LIST_LIMIT" class="px-2 py-3 text-center text-[10px] text-c-placeholder">
            列表仅显示前 {{ LIST_LIMIT }} 条，星图包含全部 {{ filtered.length }} 个节点
          </p>
        </div>
      </aside>
    </div>

    <!-- 仓库详情抽屉 -->
    <el-drawer v-model="drawerOpen" size="440px" :with-header="false" append-to-body>
      <div v-if="selectedRepo" class="flex h-full flex-col">
        <div class="shrink-0 border-b border-c-border-soft px-5 py-4">
          <div class="flex items-start justify-between gap-3">
            <div class="min-w-0">
              <p class="wb-eyebrow">仓库详情</p>
              <h2 class="mt-1 break-all text-base font-semibold text-c-strong">{{ selectedRepo.repo }}</h2>
            </div>
            <button type="button" class="atlas-icon-btn" title="在浏览器打开仓库" @click="openRepoLink">
              <el-icon :size="13"><LinkIcon /></el-icon>
            </button>
          </div>
          <div class="mt-3 flex flex-wrap items-center gap-2 text-[11px]">
            <span class="atlas-badge" :style="{ color: topicColor(selectedRepo.topic) }">
              {{ topicLabel(selectedRepo.topic) }}
            </span>
            <span class="atlas-badge">★ {{ formatStars(selectedRepo.stars) }}</span>
            <span v-if="selectedRepo.language" class="atlas-badge">{{ selectedRepo.language }}</span>
            <span class="atlas-badge">上榜 {{ selectedRepo.times_listed }} 次</span>
            <button
              v-if="!detailLoading && !selectedRepo.description_zh && !previewMode"
              type="button"
              class="atlas-badge atlas-badge--action"
              :disabled="interpreting"
              @click="fillInterpretation()"
            >
              {{ interpreting ? 'AI 补写中…' : 'AI 补充解读' }}
            </button>
          </div>
        </div>

        <div class="atlas-detail">
          <div v-if="detailLoading" class="py-8 text-center text-xs text-c-muted">读取跨榜记录…</div>
          <template v-else-if="detail">
            <section v-if="detail.description_zh" class="atlas-detail__section">
              <h3>中文解读</h3>
              <p class="whitespace-pre-wrap leading-relaxed text-c-secondary">{{ detail.description_zh }}</p>
            </section>
            <section v-if="detail.description" class="atlas-detail__section">
              <h3>原简介</h3>
              <p class="leading-relaxed text-c-secondary">{{ detail.description }}</p>
            </section>
            <section v-if="detail.tags?.length" class="atlas-detail__section">
              <h3>标签</h3>
              <div class="flex flex-wrap gap-1.5">
                <span v-for="tag in detail.tags" :key="tag" class="atlas-badge">{{ tag }}</span>
              </div>
            </section>
            <section v-if="detail.records?.length" class="atlas-detail__section">
              <h3>上榜记录</h3>
              <div class="atlas-record" v-for="rec in detail.records" :key="`${rec.source}-${rec.last_seen_date}`">
                <span class="font-medium text-c-strong">{{ SOURCE_LABELS[rec.source] ?? rec.source }}</span>
                <span class="text-c-muted">第 {{ rec.rank || '—' }} 名</span>
                <span class="ml-auto font-mono text-c-secondary">★ {{ formatStars(rec.stars) }}</span>
                <span class="text-c-placeholder">{{ rec.last_seen_date }}</span>
              </div>
            </section>
          </template>
        </div>
      </div>
    </el-drawer>
  </div>
</template>

<style scoped>
.atlas-stage {
  background: var(--c-surface);
}

.atlas-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  border-bottom: 1px solid var(--c-border-soft);
}

.atlas-tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
  min-width: 0;
}

.atlas-tab {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 5px 9px;
  border: 1px solid transparent;
  border-radius: 999px;
  color: var(--c-secondary);
  font-size: 11px;
  line-height: 1;
  transition: background-color 160ms ease, color 160ms ease, border-color 160ms ease;
}

.atlas-tab:hover {
  background: var(--c-hover);
  color: var(--c-strong);
}

.atlas-tab.is-on {
  border-color: var(--c-border-soft);
  background: var(--c-fill);
  color: var(--c-strong);
}

.atlas-dot,
.atlas-repo__dot {
  width: 6px;
  height: 6px;
  flex: none;
  border-radius: 50%;
}

.atlas-tab__count {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 10px;
  opacity: 0.65;
}

.atlas-search {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  margin-left: auto;
  padding: 5px 9px;
  border: 1px solid var(--c-border-soft);
  border-radius: 6px;
  color: var(--c-muted);
  background: var(--c-surface-2);
}

.atlas-search input {
  width: 170px;
  border: 0;
  outline: 0;
  background: transparent;
  color: var(--c-text);
  font-size: 11px;
}

.atlas-search input::placeholder {
  color: var(--c-placeholder);
}

.atlas-canvas {
  position: relative;
  min-height: 0;
  flex: 1;
}

.atlas-hint,
.atlas-loading {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--c-placeholder);
  font-size: 12px;
}

.atlas-loading {
  align-items: flex-start;
  padding-top: 12px;
  pointer-events: none;
}

.atlas-foot {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 7px;
  padding: 7px 12px;
  border-top: 1px solid var(--c-border-soft);
  color: var(--c-placeholder);
  font-size: 10px;
}

.atlas-icon-btn {
  display: inline-flex;
  width: 26px;
  height: 26px;
  align-items: center;
  justify-content: center;
  border: 1px solid var(--c-border-soft);
  border-radius: 6px;
  color: var(--c-secondary);
  background: var(--c-surface-2);
  transition: background-color 150ms ease, color 150ms ease;
}

.atlas-icon-btn:hover:not(:disabled) {
  background: var(--c-hover);
  color: var(--c-strong);
}

.atlas-icon-btn:disabled {
  opacity: 0.5;
}

.atlas-rail {
  width: 270px;
  flex: none;
  flex-direction: column;
  overflow: hidden;
  background: var(--c-surface);
}

.atlas-rail__head {
  padding: 14px 14px 12px;
  border-bottom: 1px solid var(--c-border-soft);
}

.atlas-rail__list {
  min-height: 0;
  flex: 1;
  overflow-y: auto;
  padding: 6px;
}

.atlas-repo {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 8px;
  padding: 7px 8px;
  border-radius: 6px;
  text-align: left;
  transition: background-color 150ms ease;
}

.atlas-repo:hover,
.atlas-repo.is-on {
  background: var(--c-hover);
}

.atlas-badge {
  display: inline-flex;
  align-items: center;
  padding: 3px 7px;
  border: 1px solid var(--c-border-soft);
  border-radius: 999px;
  color: var(--c-secondary);
  font-size: 10px;
  line-height: 1;
}

.atlas-badge--action {
  color: rgb(var(--ac-brand-400));
  cursor: pointer;
  transition: background-color 150ms ease;
}

.atlas-badge--action:hover:not(:disabled) {
  background: var(--c-hover);
}

.atlas-badge--action:disabled {
  opacity: 0.6;
  cursor: default;
}

.atlas-detail {
  min-height: 0;
  flex: 1;
  overflow-y: auto;
  padding: 14px 20px 28px;
}

.atlas-detail__section {
  margin-bottom: 20px;
}

.atlas-detail__section h3 {
  margin-bottom: 8px;
  color: var(--c-placeholder);
  font-size: 10px;
  font-weight: 600;
  letter-spacing: 0.08em;
}

.atlas-detail__section p {
  font-size: 12px;
}

.atlas-record {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  padding: 7px 0;
  border-bottom: 1px solid var(--c-border-soft);
  font-size: 11px;
}
</style>

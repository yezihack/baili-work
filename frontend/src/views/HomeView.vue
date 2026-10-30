<script setup lang="ts">
import { useAppStore } from '@/stores/app'
import { useNavigationStore } from '@/stores/navigation'
import { useTabsStore } from '@/stores/tabs'
import type { TabItem } from '@/types/tab'

defineProps<{ tab?: TabItem }>()

const appStore = useAppStore()
const navStore = useNavigationStore()
const tabsStore = useTabsStore()

const capabilities = [
  {
    icon: 'Grid',
    title: '树形导航',
    desc: '左侧两级树（分组 / 页面），支持搜索过滤、折叠、点击加载内容。',
  },
  {
    icon: 'Files',
    title: '多选项卡',
    desc: '右侧浏览器式选项卡，支持切换、中键关闭、拖拽排序与自动滚动定位。',
  },
  {
    icon: 'Menu',
    title: '右键菜单',
    desc: '关闭当前 / 关闭其他 / 关闭所有 / 关闭左侧 / 关闭右侧。',
  },
  {
    icon: 'Connection',
    title: '前后端直连',
    desc: '通过 Wails 生成的 TS 绑定调用 Go 方法，无需 HTTP 服务。',
  },
]

const steps = [
  '在 frontend/src/views 下新建页面组件',
  '在 frontend/src/views/registry.ts 中登记 viewKey',
  '在 Go 侧 internal/navigation/defaults.go 增加同 viewKey 的页面节点',
  '重启（或 wails dev 热重载）后即可在左侧导航看到新页面',
]

function openFirstPage(): void {
  const node = navStore.firstPage
  if (node) tabsStore.openFromNode(node)
}
</script>

<template>
  <div class="mx-auto max-w-5xl px-8 py-7">
    <!-- 欢迎区 -->
    <section class="wb-card p-6">
      <div class="flex items-start justify-between gap-6">
        <div>
          <p class="wb-eyebrow mb-2">Workbench Overview</p>
          <h1 class="font-display text-xl font-semibold text-slate-100">
            {{ appStore.appTitle }}
          </h1>
          <p class="mt-2 max-w-2xl text-sm leading-relaxed text-slate-400">
            当前为可运行的基础框架，已搭好
            <span class="font-medium text-slate-200">左侧树形导航 + 右侧多选项卡</span>
            的后台骨架。业务功能可直接在此结构上逐步扩展，无需改动框架代码。
          </p>
          <div class="mt-4 flex flex-wrap items-center gap-2">
            <span
              v-for="t in ['Go + Wails v2', 'Vue 3 + TypeScript', 'Element Plus', 'Pinia', 'TailwindCSS']"
              :key="t"
              class="rounded-md border border-white/10 bg-white/5 px-2 py-0.5 text-[11px] text-slate-300"
            >
              {{ t }}
            </span>
          </div>
        </div>

        <div class="hidden shrink-0 flex-col items-end gap-2 text-right sm:flex">
          <div class="font-mono text-[11px] text-slate-500">version {{ appStore.versionText }}</div>
          <div class="font-mono text-[11px] text-slate-500">go {{ appStore.runtime.go }}</div>
          <div class="font-mono text-[11px] text-slate-500">{{ appStore.runtime.platform }}</div>
          <el-button v-if="navStore.firstPage" size="small" type="primary" @click="openFirstPage">
            打开首个页面
          </el-button>
        </div>
      </div>
    </section>

    <!-- 框架能力 -->
    <section class="mt-6">
      <h2 class="wb-section-title mb-3">框架能力</h2>
      <div class="grid gap-3 sm:grid-cols-2">
        <div
          v-for="item in capabilities"
          :key="item.title"
          class="wb-card flex gap-3 p-4 transition hover:border-brand-500/40"
        >
          <div
            class="grid h-9 w-9 shrink-0 place-items-center rounded-md bg-brand-500/15 text-brand-400 ring-1 ring-inset ring-brand-500/20"
          >
            <el-icon :size="18"><component :is="item.icon" /></el-icon>
          </div>
          <div class="min-w-0">
            <div class="text-[13px] font-medium text-slate-100">{{ item.title }}</div>
            <p class="mt-1 text-xs leading-relaxed text-slate-400">{{ item.desc }}</p>
          </div>
        </div>
      </div>
    </section>

    <!-- 扩展指引 -->
    <section class="mt-6 grid gap-3 lg:grid-cols-[1.2fr_1fr]">
      <div class="wb-card p-5">
        <h2 class="wb-section-title mb-3">新增一个页面</h2>
        <ol class="space-y-2">
          <li
            v-for="(step, index) in steps"
            :key="index"
            class="flex items-start gap-2 text-xs leading-relaxed text-slate-400"
          >
            <span
              class="mt-0.5 grid h-4 w-4 shrink-0 place-items-center rounded-full bg-brand-500/20 text-[10px] font-semibold text-brand-300"
            >
              {{ index + 1 }}
            </span>
            <span>{{ step }}</span>
          </li>
        </ol>
      </div>

      <div class="wb-card p-5">
        <h2 class="wb-section-title mb-3">当前状态</h2>
        <dl class="space-y-2 text-xs">
          <div class="flex items-center justify-between">
            <dt class="text-slate-400">导航分组</dt>
            <dd class="font-mono text-slate-200">{{ navStore.groupCount }}</dd>
          </div>
          <div class="flex items-center justify-between">
            <dt class="text-slate-400">可打开页面</dt>
            <dd class="font-mono text-slate-200">{{ navStore.pageCount }}</dd>
          </div>
          <div class="flex items-center justify-between">
            <dt class="text-slate-400">已打开选项卡</dt>
            <dd class="font-mono text-slate-200">{{ tabsStore.tabs.length }}</dd>
          </div>
          <div class="flex items-center justify-between gap-3">
            <dt class="text-slate-400">数据来源</dt>
            <dd class="text-right text-slate-200">
              {{ appStore.previewMode ? '浏览器预览数据' : 'Go 后端 GetBootstrap' }}
            </dd>
          </div>
        </dl>
      </div>
    </section>
  </div>
</template>

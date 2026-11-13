<script setup lang="ts">
import type { TabItem } from '@/types/tab'

/**
 * 通用占位页。
 * 任何未在 views/registry.ts 中登记的 viewKey 都会落到这里，保证不会白屏。
 */
defineProps<{ tab?: TabItem }>()
</script>

<template>
  <div class="mx-auto max-w-3xl px-8 py-7">
    <header class="flex items-start gap-4">
      <div
        class="grid h-11 w-11 shrink-0 place-items-center rounded-lg bg-brand-500/15 text-brand-400 ring-1 ring-inset ring-brand-500/20"
      >
        <el-icon :size="22"><component :is="tab?.icon || 'Document'" /></el-icon>
      </div>
      <div class="min-w-0">
        <h1 class="font-display text-lg font-semibold text-c-strong">
          {{ tab?.title || '未命名页面' }}
        </h1>
        <p class="mt-1 flex flex-wrap items-center gap-2 text-[11px] text-c-muted">
          <span v-if="tab?.groupLabel">分组：{{ tab.groupLabel }}</span>
          <span class="font-mono">viewKey: {{ tab?.viewKey }}</span>
        </p>
      </div>
    </header>

    <p class="mt-4 text-sm leading-relaxed text-c-muted">
      {{ tab?.description || '这是一个占位页面。' }}
    </p>

    <el-alert
      class="mt-5"
      type="warning"
      :closable="false"
      show-icon
      title="该页面尚未实现"
      description="在 frontend/src/views 下创建组件，并在 views/registry.ts 中按 viewKey 登记即可替换本占位页。"
    />

    <!-- 骨架占位，用于预览真实页面的排版节奏 -->
    <div class="mt-6 space-y-3">
      <div class="h-24 animate-pulse rounded-lg border border-c-border bg-c-fill-faint" />
      <div class="grid gap-3 sm:grid-cols-3">
        <div
          v-for="i in 3"
          :key="i"
          class="h-20 animate-pulse rounded-lg border border-c-border bg-c-fill-faint"
        />
      </div>
      <div class="h-40 animate-pulse rounded-lg border border-c-border bg-c-fill-faint" />
    </div>
  </div>
</template>

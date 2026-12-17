<script setup lang="ts">
/**
 * 列表 / 卡片展示模式切换控件。
 *
 * 直接读写共享的 trendViewMode：
 *  - 所有榜单标签页与收藏页共用同一状态，切一处、处处同步；
 *  - 外观是一枚紧凑的分段控件，两个图标 = 列表 / 卡片，
 *    当前态用品牌色点亮，与工具条里的 .tb 按钮同一套令牌。
 */
import { useI18n } from '@/i18n'
import { trendViewMode } from '@/utils/trend-view-mode'

const { t } = useI18n()
</script>

<template>
  <div class="view-switch" role="group" :aria-label="t('trend.viewSwitch.aria')">
    <button
      type="button"
      class="vs-btn"
      :class="trendViewMode === 'list' ? 'vs-on' : ''"
      :aria-pressed="trendViewMode === 'list'"
      :title="t('trend.viewSwitch.list')"
      :aria-label="t('trend.viewSwitch.list')"
      @click="trendViewMode = 'list'"
    >
      <el-icon><List /></el-icon>
    </button>
    <button
      type="button"
      class="vs-btn"
      :class="trendViewMode === 'card' ? 'vs-on' : ''"
      :aria-pressed="trendViewMode === 'card'"
      :title="t('trend.viewSwitch.card')"
      :aria-label="t('trend.viewSwitch.card')"
      @click="trendViewMode = 'card'"
    >
      <el-icon><Grid /></el-icon>
    </button>
  </div>
</template>

<style scoped>
.view-switch {
  display: inline-flex;
  align-items: center;
  gap: 1px;
  height: 24px;
  border: 1px solid var(--c-border-soft);
  border-radius: 6px;
  padding: 1px;
  background: var(--c-fill-faint);
}

.vs-btn {
  display: grid;
  place-items: center;
  height: 20px;
  width: 24px;
  border-radius: 4px;
  color: var(--c-placeholder);
  transition:
    color 140ms ease,
    background-color 140ms ease,
    box-shadow 140ms ease;
}

.vs-btn:hover {
  color: var(--c-text);
}

.vs-btn .el-icon {
  font-size: 13px;
}

.vs-on,
.vs-on:hover {
  color: rgb(var(--ac-brand-300));
  background: var(--c-surface);
  box-shadow: 0 1px 3px rgb(0 0 0 / 0.18);
}
</style>

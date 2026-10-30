<script setup lang="ts">
import { useAppStore } from '@/stores/app'
import type { TabItem } from '@/types/tab'

defineProps<{ tab?: TabItem }>()

const appStore = useAppStore()

const rows = [
  { label: '应用名称', value: () => appStore.runtime.appName },
  { label: '窗口标题', value: () => appStore.runtime.appTitle },
  { label: '版本号', value: () => appStore.runtime.version },
  { label: '构建提交', value: () => appStore.runtime.commit },
  { label: 'Go 版本', value: () => appStore.runtime.go },
  { label: '运行平台', value: () => appStore.runtime.platform },
  { label: '调试模式', value: () => (appStore.runtime.debug ? '已开启' : '关闭') },
  {
    label: '数据来源',
    value: () => (appStore.previewMode ? '浏览器预览数据（未连接后端）' : 'Go 后端 GetBootstrap'),
  },
]
</script>

<template>
  <div class="mx-auto max-w-3xl px-8 py-7">
    <header class="mb-5">
      <h1 class="font-display text-lg font-semibold text-slate-100">关于</h1>
      <p class="mt-1 text-xs text-slate-400">
        以下信息由 Go 侧 internal/version 与 internal/app 提供，用于验证前后端通道已打通。
      </p>
    </header>

    <div class="overflow-hidden rounded-lg border border-white/10">
      <table class="w-full border-collapse text-sm">
        <tbody>
          <tr
            v-for="(row, index) in rows"
            :key="row.label"
            :class="index % 2 === 0 ? 'bg-shell-850' : 'bg-shell-900'"
          >
            <th
              class="w-40 border-b border-white/[0.06] px-4 py-2.5 text-left text-xs font-medium text-slate-400"
            >
              {{ row.label }}
            </th>
            <td class="border-b border-white/[0.06] px-4 py-2.5 font-mono text-xs text-slate-200">
              {{ row.value() }}
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <el-alert
      class="mt-5"
      type="info"
      :closable="false"
      show-icon
      title="下一步"
      description="在 internal/app/app.go 中追加导出方法即可新增前端可调用的 Go API；修改后运行 wails generate module 重新生成 TS 绑定。"
    />
  </div>
</template>

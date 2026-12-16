<script setup lang="ts">
import zhCn from 'element-plus/es/locale/lang/zh-cn'

import MainLayout from '@/layouts/MainLayout.vue'
import { useAppStore } from '@/stores/app'

const appStore = useAppStore()
</script>

<template>
  <el-config-provider :locale="zhCn">
    <MainLayout v-if="appStore.ready" />
    <div v-else class="grid h-full w-full place-items-center bg-c-bg text-c-placeholder">
      <el-icon class="is-loading" :size="20"><Loading /></el-icon>
    </div>
  </el-config-provider>
</template>

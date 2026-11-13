<script setup lang="ts">
import MainLayout from '@/layouts/MainLayout.vue'
import { useAppStore } from '@/stores/app'

const appStore = useAppStore()
</script>

<template>
  <MainLayout v-if="appStore.ready" />
  <div v-else class="grid h-full w-full place-items-center bg-c-surface text-c-placeholder">
    <el-icon class="is-loading" :size="22"><Loading /></el-icon>
  </div>
</template>

<script setup lang="ts">
import MainLayout from '@/layouts/MainLayout.vue'
import { useAppStore } from '@/stores/app'
import { useLocaleStore } from '@/stores/locale'

const appStore = useAppStore()
const localeStore = useLocaleStore()
</script>

<template>
  <el-config-provider :locale="localeStore.elLocale">
    <MainLayout v-if="appStore.ready" />
    <div v-else class="grid h-full w-full place-items-center bg-c-bg text-c-placeholder">
      <el-icon class="is-loading" :size="20"><Loading /></el-icon>
    </div>
  </el-config-provider>
</template>

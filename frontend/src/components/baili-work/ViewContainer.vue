<script setup lang="ts">
import { computed, defineComponent, h, ref, watch, type Component, type PropType } from 'vue'

import { useTabsStore } from '@/stores/tabs'
import type { TabItem } from '@/types/tab'
import { DEFAULT_KEEP_ALIVE_MAX, pruneTabCache, touchTabCache } from '@/utils/tab-cache'
import { resolveView } from '@/views/registry'
import EmptyWorkspace from '@/views/EmptyWorkspace.vue'

/**
 * 内容区容器（LRU <KeepAlive :max="6">）：
 * - 为每个已开 tab 生成以 tab.key 命名的轻量宿主包装组件，既隔离同组件多实例（如六大榜单），
 *   又让 Vue KeepAlive 按 tab.key 精确执行 LRU 缓存与关页销毁。
 * - 超出 6 个活跃页时淘汰最久未用页以压住 WebView2 内存工作集；
 *   隐藏页触发 onDeactivated，自动暂停轮询与不可见图表重绘。
 */
const tabsStore = useTabsStore()
const cachedKeys = ref<string[]>([])
const hostCache = new Map<string, Component>()

function getHost(tab: TabItem): Component {
  const id = `${tab.key}::${tab.viewKey}`
  let comp = hostCache.get(id)
  if (!comp) {
    const ViewComp = resolveView(tab.viewKey)
    comp = defineComponent({
      name: tab.key,
      props: {
        tab: { type: Object as PropType<TabItem>, required: true },
      },
      setup(props) {
        return () =>
          h('div', { class: 'h-full w-full overflow-auto' }, [h(ViewComp, { tab: props.tab })])
      },
    })
    hostCache.set(id, comp)
  }
  return comp
}

watch(
  () => tabsStore.activeKey,
  (key) => {
    if (!key) return
    cachedKeys.value = touchTabCache(cachedKeys.value, key, DEFAULT_KEEP_ALIVE_MAX)
  },
  { immediate: true },
)

watch(
  () => tabsStore.tabs.map((t) => t.key),
  (openKeys) => {
    const openSet = new Set(openKeys)
    cachedKeys.value = pruneTabCache(cachedKeys.value, openKeys, tabsStore.activeKey, DEFAULT_KEEP_ALIVE_MAX)
    for (const id of hostCache.keys()) {
      const tabKey = id.split('::')[0] ?? ''
      if (!openSet.has(tabKey)) {
        hostCache.delete(id)
      }
    }
  },
  { immediate: true },
)

const activeTab = computed(() => tabsStore.activeTab)
const activeHost = computed(() => (activeTab.value ? getHost(activeTab.value) : null))
const showEmpty = computed(() => tabsStore.tabs.length === 0)
</script>

<template>
  <main class="wb-app-bg relative min-h-0 flex-1 overflow-hidden">
    <KeepAlive :include="cachedKeys" :max="DEFAULT_KEEP_ALIVE_MAX">
      <component
        :is="activeHost"
        v-if="activeTab && activeHost"
        :key="activeTab.key"
        :tab="activeTab"
      />
    </KeepAlive>

    <EmptyWorkspace v-if="showEmpty" />
  </main>
</template>

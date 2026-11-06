<script setup lang="ts">
/**
 * TODO · 新增页。
 *
 * 页面中部是醒目的任务新增输入区，下方是可无限层级的树形任务列表
 * （支持子任务、级联勾选、人性化相对时间）。统计已拆到独立的「统计」页
 * （TodoStatsView.vue），本页只负责任务的增删改查。
 *
 * 数据全部走 api/todo（Wails 运行时走 Go 后端，浏览器预览走本地 mock）。
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { ElButton, ElIcon, ElInput, ElMessage, ElMessageBox } from 'element-plus'
import { Plus, Refresh, List, ArrowRight } from '@element-plus/icons-vue'
import TodoNode from '@/components/todo/TodoNode.vue'
import { addTask, buildTree, deleteTask, loadTasks, setTaskNote, toggleTask } from '@/api/todo'
import type { TodoTaskNode } from '@/types/todo'

const tasks = ref<TodoTaskNode[]>([])
const newTitle = ref('')
const loading = ref(false)
const error = ref('')

// 已完成区块默认折叠
const showDone = ref(false)

/** 递归剔除已完成的子孙节点（未完成区不展示任何已完成项） */
function pruneDone(node: TodoTaskNode): TodoTaskNode {
  return { ...node, children: node.children.filter((c) => !c.done).map(pruneDone) }
}

/** 未完成任务（已完成根任务移入下方折叠区） */
const activeTasks = computed(() => tasks.value.filter((n) => !n.done).map(pruneDone))

/** 已完成的根任务（整棵子树一并折叠展示） */
const doneTasks = computed(() => tasks.value.filter((n) => n.done))

async function refresh(): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    tasks.value = buildTree(await loadTasks())
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
  } finally {
    loading.value = false
  }
}

async function addRoot(): Promise<void> {
  const title = newTitle.value.trim()
  if (!title) return
  try {
    await addTask(title, 0)
    newTitle.value = ''
    await refresh()
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : '新增失败')
  }
}

async function onAddSub(payload: { parentId: number; title: string }): Promise<void> {
  try {
    await addTask(payload.title, payload.parentId)
    await refresh()
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : '新增子任务失败')
  }
}

async function onToggle(id: number): Promise<void> {
  try {
    await toggleTask(id)
    await refresh()
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : '操作失败')
  }
}

async function onRemove(id: number): Promise<void> {
  try {
    await ElMessageBox.confirm('确定删除该任务及其全部子任务吗？此操作不可撤销。', '删除任务', {
      type: 'warning',
      confirmButtonText: '删除',
      cancelButtonText: '取消',
      confirmButtonClass: 'el-button--danger',
    })
  } catch {
    return
  }
  try {
    await deleteTask(id)
    await refresh()
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : '删除失败')
  }
}

async function onNote(payload: { id: number; note: string }): Promise<void> {
  try {
    await setTaskNote(payload.id, payload.note)
    await refresh()
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : '保存备注失败')
  }
}

// 切回可见时刷新一次（内容区用 v-show 切换，组件不销毁）
let timer: number | undefined
function isVisible(): boolean {
  return document.visibilityState !== 'hidden'
}
function loop(): void {
  if (isVisible()) void refresh()
  timer = window.setTimeout(loop, 15000)
}

onMounted(() => {
  void refresh()
  timer = window.setTimeout(loop, 15000)
})
onBeforeUnmount(() => {
  if (timer) window.clearTimeout(timer)
})
</script>

<template>
  <div class="flex h-full min-h-0 flex-col">
    <!-- 顶栏 -->
    <header class="shrink-0 border-b border-white/[0.07] bg-shell-900 px-6 py-3.5">
      <div class="flex items-center justify-between gap-3">
        <div>
          <p class="wb-eyebrow">TODO</p>
          <h1 class="mt-0.5 font-display text-lg font-semibold text-slate-100">新增</h1>
          <p class="mt-0.5 text-[11px] text-slate-500">记录任务与子任务，勾选会级联完成其全部子任务。</p>
        </div>
        <el-button size="small" :loading="loading" @click="refresh">
          <el-icon class="mr-1"><Refresh /></el-icon>
          刷新
        </el-button>
      </div>
    </header>

    <el-alert v-if="error" type="error" :closable="false" :title="error" class="m-4 mb-0" />

    <div class="flex min-h-0 flex-1 flex-col overflow-hidden px-6 py-4">
      <div class="mx-auto flex min-h-0 w-full max-w-[880px] flex-1 flex-col gap-4">
        <!-- 新增区（页面中部） -->
        <div class="wb-panel relative shrink-0 overflow-hidden px-5 py-5">
          <div
            class="pointer-events-none absolute -right-16 -top-20 h-48 w-48 rounded-full bg-brand-500/20 blur-3xl"
          />
          <p class="wb-label mb-2">新增任务</p>
          <div class="flex items-center gap-2.5">
            <el-input
              v-model="newTitle"
              size="large"
              placeholder="想记下点什么？回车即可添加…"
              class="todo-add-input flex-1"
              @keyup.enter="addRoot"
            >
              <template #prefix>
                <el-icon class="text-slate-500"><Plus /></el-icon>
              </template>
            </el-input>
            <el-button type="primary" size="large" :disabled="!newTitle.trim()" @click="addRoot">
              添加
            </el-button>
          </div>
          <p class="mt-2 text-[11px] text-slate-500">
            回车快速添加 · 在任务上悬停可加子任务 · 完成情况请到「统计」页查看
          </p>
        </div>

        <!-- 任务树 -->
        <div class="wb-panel flex min-h-0 flex-1 flex-col">
          <div class="flex shrink-0 items-center justify-between border-b border-white/[0.06] px-4 py-2.5">
            <h2 class="wb-section-title">任务列表</h2>
            <span class="text-[11px] text-slate-500">{{ tasks.length }} 个根任务</span>
          </div>
          <div class="min-h-0 flex-1 overflow-y-auto px-2.5 py-2">
            <div v-if="loading && tasks.length === 0" class="py-10 text-center text-sm text-slate-500">
              加载中…
            </div>
            <div v-else-if="tasks.length === 0" class="flex flex-col items-center gap-2 py-14 text-center">
              <el-icon :size="30" class="text-slate-600"><List /></el-icon>
              <p class="text-sm text-slate-400">还没有任务，先在上方添加一条吧</p>
            </div>
            <div v-else class="space-y-0.5">
              <div v-if="activeTasks.length === 0" class="py-10 text-center text-sm text-slate-500">
                🎉 全部任务已完成
              </div>
              <TodoNode
                v-for="node in activeTasks"
                :key="node.id"
                :node="node"
                :depth="0"
                @toggle="onToggle"
                @add="onAddSub"
                @remove="onRemove"
                @note="onNote"
              />
            </div>

            <!-- 已完成（默认折叠） -->
            <div v-if="doneTasks.length" class="mt-1.5 border-t border-white/[0.06] pt-1.5">
              <button
                type="button"
                class="flex w-full items-center gap-1.5 rounded-lg px-2.5 py-1.5 text-[11px] text-slate-500 transition-colors hover:text-slate-300"
                @click="showDone = !showDone"
              >
                <el-icon
                  :size="12"
                  class="transition-transform duration-200"
                  :class="showDone ? 'rotate-90' : ''"
                >
                  <ArrowRight />
                </el-icon>
                已完成（{{ doneTasks.length }}）
              </button>
              <div v-if="showDone" class="space-y-0.5 opacity-70">
                <TodoNode
                  v-for="node in doneTasks"
                  :key="node.id"
                  :node="node"
                  :depth="0"
                  @toggle="onToggle"
                  @add="onAddSub"
                  @remove="onRemove"
                  @note="onNote"
                />
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
/* 新增输入框聚焦时的品牌辉光 */
.todo-add-input :deep(.el-input__wrapper) {
  background: rgba(255, 255, 255, 0.04);
  box-shadow: inset 0 0 0 1px rgba(255, 255, 255, 0.08);
  transition: box-shadow 0.2s ease;
}
.todo-add-input :deep(.el-input__wrapper.is-focus) {
  box-shadow:
    inset 0 0 0 1px rgba(245, 165, 36, 0.6),
    0 0 0 3px rgba(245, 165, 36, 0.12);
}
</style>

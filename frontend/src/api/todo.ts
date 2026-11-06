/**
 * TODO 数据层：统一封装「Wails 运行时走后端 / 浏览器预览走本地 mock」两条路径。
 *
 * 视图层只依赖本文件，不直接接触 wailsjs 绑定或 mock 实现，便于在两种环境下
 * 都能完整演示新增 / 勾选 / 删除 / 统计。
 */
import {
  TodoAdd,
  TodoDelete,
  TodoList,
  TodoSetNote as GoTodoSetNote,
  TodoStats as GoTodoStats,
  TodoToggleDone,
} from '../../wailsjs/go/app/App'
import { isWailsRuntime } from '@/api/backend'
import { previewTodoService } from '@/api/preview-todo'
import type { TodoStats, TodoTask, TodoTaskNode } from '@/types/todo'

/** 拉取全部任务（扁平列表，前端再组装成树） */
export async function loadTasks(): Promise<TodoTask[]> {
  if (isWailsRuntime()) {
    return (await TodoList()) as unknown as TodoTask[]
  }
  return previewTodoService.list()
}

/** 新增任务；parentId<=0 表示根任务 */
export async function addTask(title: string, parentId = 0): Promise<TodoTask> {
  if (isWailsRuntime()) {
    return (await TodoAdd(title, parentId)) as unknown as TodoTask
  }
  return previewTodoService.add(title, parentId)
}

/** 切换完成状态（后端会级联子孙） */
export async function toggleTask(id: number): Promise<void> {
  if (isWailsRuntime()) {
    await TodoToggleDone(id)
    return
  }
  previewTodoService.toggle(id)
}

/** 删除任务及其全部子孙 */
export async function deleteTask(id: number): Promise<void> {
  if (isWailsRuntime()) {
    await TodoDelete(id)
    return
  }
  previewTodoService.remove(id)
}

/** 更新任务备注（最多 32K 字） */
export async function setTaskNote(id: number, note: string): Promise<void> {
  if (isWailsRuntime()) {
    await GoTodoSetNote(id, note)
    return
  }
  previewTodoService.setNote(id, note)
}

/** 拉取统计 */
export async function loadStats(): Promise<TodoStats> {
  if (isWailsRuntime()) {
    return (await GoTodoStats()) as unknown as TodoStats
  }
  return previewTodoService.stats()
}

/** 把扁平任务列表组装成树，并按创建时间倒序（最新在前） */
export function buildTree(tasks: TodoTask[]): TodoTaskNode[] {
  const map = new Map<number, TodoTaskNode>()
  tasks.forEach((t) => map.set(t.id, { ...t, children: [] }))

  const roots: TodoTaskNode[] = []
  map.forEach((node) => {
    if (node.parentId && map.has(node.parentId)) {
      map.get(node.parentId)!.children.push(node)
    } else {
      roots.push(node)
    }
  })

  const sortRec = (arr: TodoTaskNode[]): void => {
    // 按时间倒序：最新创建的任务排在最前
    arr.sort((a, b) => b.createdAt - a.createdAt || b.orderNo - a.orderNo)
    arr.forEach((n) => sortRec(n.children))
  }
  sortRec(roots)
  return roots
}

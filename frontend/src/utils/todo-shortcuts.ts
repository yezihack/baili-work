/**
 * 任务行内联操作的跨层级通信契约。
 *
 * TodoNode 是递归组件，祖先链之外的「回车加子任务」请求无法用 ref 逐层传递，
 * 因此由 TodoView provide 一个请求信号，所有层级的 TodoNode inject 后各自比对 id。
 */
import type { InjectionKey, Ref } from 'vue'

/** 一次「展开某任务加子任务输入框」的请求；seq 保证同一任务连续请求也能触发 */
export interface TodoAddSubRequest {
  id: number
  seq: number
}

/** TodoView 提供的请求信号 */
export const TODO_ADD_SUB_KEY: InjectionKey<Ref<TodoAddSubRequest | null>> = Symbol('todo-add-sub')

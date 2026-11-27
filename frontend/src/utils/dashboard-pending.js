/**
 * 仪表盘任务 / 打卡卡片的纯筛选与排序口径。
 *
 * 用 .js + .d.ts 实现，便于 node:test 直接覆盖；卡片组件与测试共用同一份规则。
 * 不改动入参，返回新数组。
 */

/** 未完成任务：status=todo（含子任务），重要优先 → 临期优先 → 最新在前，无截止排同档末尾 */
export function pendingTodos(tasks) {
  return tasks
    .filter((task) => task.status === 'todo')
    .slice()
    .sort((a, b) => {
      if (a.priority !== b.priority) return b.priority - a.priority
      const ad = a.dueAt || Number.MAX_SAFE_INTEGER
      const bd = b.dueAt || Number.MAX_SAFE_INTEGER
      if (ad !== bd) return ad - bd
      return b.createdAt - a.createdAt || b.id - a.id
    })
}

/** 今日待打卡：未归档、未到期、今日未打卡；最紧急（剩余天数最少）在前 */
export function pendingCheckins(goals) {
  return goals
    .filter((goal) => !goal.goal.archivedAt && goal.remainingDays > 0 && !goal.checkedToday)
    .slice()
    .sort(
      (a, b) =>
        a.remainingDays - b.remainingDays ||
        a.goal.title.localeCompare(b.goal.title, 'zh-CN') ||
        a.goal.id - b.goal.id,
    )
}

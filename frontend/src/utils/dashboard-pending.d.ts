import type { CheckinGoalDetail } from '@/types/checkin'
import type { TodoTask } from '@/types/todo'

/** 未完成任务：status=todo（含子任务），重要优先 → 临期优先 → 最新在前 */
export declare function pendingTodos(tasks: TodoTask[]): TodoTask[]

/** 今日待打卡：未归档、未到期、今日未打卡，剩余天数少的在前 */
export declare function pendingCheckins(goals: CheckinGoalDetail[]): CheckinGoalDetail[]

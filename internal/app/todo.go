package app

import (
	"errors"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"workbench/internal/todo"
)

// errTodoUnavailable TODO 服务未就绪（库打开失败）时统一返回的错误。
var errTodoUnavailable = errors.New("TODO 服务未就绪（本地数据库不可用）")

// TodoReminder 一条到点提醒的事件载荷（todo:remind）。
type TodoReminder struct {
	ID      int64  `json:"id"`
	Title   string `json:"title"`
	DueAt   int64  `json:"dueAt"`
	Overdue bool   `json:"overdue"`
}

// emitTodoUpdated 在任何写操作成功后广播一次，让两个 TODO 页面按需重拉，
// 取代原来各页面 15 秒一次的全量轮询。Startup 之前 ctx 为空，静默跳过。
func (a *App) emitTodoUpdated() {
	if a.ctx != nil {
		wailsruntime.EventsEmit(a.ctx, "todo:updated")
	}
}

// TodoAdd 新增一条 TODO。parentID<=0 表示根任务；dueAt 为截止时刻（unix 秒），<=0 表示无。
func (a *App) TodoAdd(title string, parentID int64, dueAt int64) (todo.Task, error) {
	if a.todo == nil {
		return todo.Task{}, errTodoUnavailable
	}
	t, err := a.todo.Add(title, parentID, dueAt)
	if err != nil {
		a.log.Warn().Err(err).Msg("新增 TODO 失败")
		return todo.Task{}, err
	}
	a.log.Debug().Int64("id", t.ID).Int64("parent", t.ParentID).Int64("due", t.DueAt).Msg("新增 TODO")
	a.emitTodoUpdated()
	return t, nil
}

// TodoAddWithPriority 新增一条 TODO 并直接指定优先级（境界 1..3），
// 供「任务列表」看板在对应列内新增，避免建完再改产生两次刷新。
func (a *App) TodoAddWithPriority(title string, parentID int64, priority int64, dueAt int64) (todo.Task, error) {
	if a.todo == nil {
		return todo.Task{}, errTodoUnavailable
	}
	t, err := a.todo.AddWithPriority(title, parentID, priority, dueAt)
	if err != nil {
		a.log.Warn().Err(err).Msg("新增 TODO 失败")
		return todo.Task{}, err
	}
	a.log.Debug().Int64("id", t.ID).Int("priority", t.Priority).Msg("新增 TODO（指定境界）")
	a.emitTodoUpdated()
	return t, nil
}

// TodoSetPriority 设置任务优先级（境界）：1 练气期 / 2 结丹期 / 3 元婴期。
func (a *App) TodoSetPriority(id int64, priority int64) error {
	if a.todo == nil {
		return errTodoUnavailable
	}
	if err := a.todo.SetPriority(id, int(priority)); err != nil {
		a.log.Warn().Err(err).Int64("id", id).Msg("更新 TODO 优先级失败")
		return err
	}
	a.emitTodoUpdated()
	return nil
}

// TodoList 返回全部任务（扁平列表），由前端组装成树。
func (a *App) TodoList() ([]todo.Task, error) {
	if a.todo == nil {
		return nil, errTodoUnavailable
	}
	return a.todo.List()
}

// TodoSearch 带条件的列表查询：按标题/备注模糊匹配，可只取未完成任务。
// 领域层对应 List(ListOptions)；前端用它拿到匹配 ID 集合，再在完整树上保留祖先链。
func (a *App) TodoSearch(keyword string, undoneOnly bool) ([]todo.Task, error) {
	if a.todo == nil {
		return nil, errTodoUnavailable
	}
	return a.todo.List(todo.ListOptions{Search: keyword, UndoneOnly: undoneOnly})
}

// TodoToggleDone 切换某任务的完成状态（级联子孙）。
func (a *App) TodoToggleDone(id int64) error {
	if a.todo == nil {
		return errTodoUnavailable
	}
	if err := a.todo.ToggleDone(id); err != nil {
		a.log.Warn().Err(err).Int64("id", id).Msg("切换 TODO 状态失败")
		return err
	}
	a.emitTodoUpdated()
	return nil
}

// TodoDelete 删除某任务及其全部子孙。
func (a *App) TodoDelete(id int64) error {
	if a.todo == nil {
		return errTodoUnavailable
	}
	if err := a.todo.Delete(id); err != nil {
		a.log.Warn().Err(err).Int64("id", id).Msg("删除 TODO 失败")
		return err
	}
	a.emitTodoUpdated()
	return nil
}

// TodoStats 返回 TODO 的聚合统计。
func (a *App) TodoStats() (todo.Stats, error) {
	if a.todo == nil {
		return todo.Stats{}, errTodoUnavailable
	}
	return a.todo.Stats()
}

// TodoSetNote 更新某任务的备注（最多 32K 字）。
func (a *App) TodoSetNote(id int64, note string) error {
	if a.todo == nil {
		return errTodoUnavailable
	}
	if err := a.todo.SetNote(id, note); err != nil {
		a.log.Warn().Err(err).Int64("id", id).Msg("更新 TODO 备注失败")
		return err
	}
	a.emitTodoUpdated()
	return nil
}

// TodoSetTitle 重命名任务。
func (a *App) TodoSetTitle(id int64, title string) error {
	if a.todo == nil {
		return errTodoUnavailable
	}
	if err := a.todo.SetTitle(id, title); err != nil {
		a.log.Warn().Err(err).Int64("id", id).Msg("重命名 TODO 失败")
		return err
	}
	a.emitTodoUpdated()
	return nil
}

// TodoSetDueAt 设置或清除截止时刻（0 表示清除）。
func (a *App) TodoSetDueAt(id int64, dueAt int64) error {
	if a.todo == nil {
		return errTodoUnavailable
	}
	if err := a.todo.SetDueAt(id, dueAt); err != nil {
		a.log.Warn().Err(err).Int64("id", id).Msg("更新 TODO 截止日期失败")
		return err
	}
	a.emitTodoUpdated()
	return nil
}

// TodoSetStatus 切换任务状态：todo / done / dropped / frozen，并按约定级联子任务。
// 前端「放弃」「冻结」按钮走这里；「恢复」用 TodoRestore。
func (a *App) TodoSetStatus(id int64, status string) error {
	if a.todo == nil {
		return errTodoUnavailable
	}
	if err := a.todo.SetStatus(id, status); err != nil {
		a.log.Warn().Err(err).Int64("id", id).Str("status", status).Msg("更新 TODO 状态失败")
		return err
	}
	a.emitTodoUpdated()
	return nil
}

// TodoRestore 把已放弃 / 已冻结的任务恢复为待办（同状态的子任务一并恢复）。
func (a *App) TodoRestore(id int64) error {
	if a.todo == nil {
		return errTodoUnavailable
	}
	if err := a.todo.Restore(id); err != nil {
		a.log.Warn().Err(err).Int64("id", id).Msg("恢复 TODO 失败")
		return err
	}
	a.emitTodoUpdated()
	return nil
}

// TodoReorder 批量应用拖拽结果（同层改序 / 跨层改父），领域层在事务里校验并落库。
func (a *App) TodoReorder(items []todo.ReorderItem) error {
	if a.todo == nil {
		return errTodoUnavailable
	}
	if err := a.todo.Reorder(items); err != nil {
		a.log.Warn().Err(err).Int("count", len(items)).Msg("调整 TODO 顺序失败")
		return err
	}
	a.emitTodoUpdated()
	return nil
}

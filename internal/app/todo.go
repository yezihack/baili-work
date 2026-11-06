package app

import (
	"errors"

	"workbench/internal/todo"
)

// errTodoUnavailable TODO 服务未就绪（库打开失败）时统一返回的错误。
var errTodoUnavailable = errors.New("TODO 服务未就绪（本地数据库不可用）")

// TodoAdd 新增一条 TODO。parentID<=0 表示根任务；返回新建的任务。
func (a *App) TodoAdd(title string, parentID int64) (todo.Task, error) {
	if a.todo == nil {
		return todo.Task{}, errTodoUnavailable
	}
	t, err := a.todo.Add(title, parentID)
	if err != nil {
		a.log.Warn().Err(err).Msg("新增 TODO 失败")
		return todo.Task{}, err
	}
	a.log.Debug().Int64("id", t.ID).Int64("parent", t.ParentID).Msg("新增 TODO")
	return t, nil
}

// TodoList 返回全部任务（扁平列表），由前端组装成树。
func (a *App) TodoList() ([]todo.Task, error) {
	if a.todo == nil {
		return nil, errTodoUnavailable
	}
	return a.todo.List()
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
	return nil
}

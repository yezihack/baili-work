package app

import (
	"fmt"

	"github.com/yezihack/baili-work/internal/note"
)

// ---------------------------------------------------------------------------
// 笔记 API
// ---------------------------------------------------------------------------
// 笔记与 TODO / 打卡 / 修行零耦合：写笔记不产生灵石修为、不授徽章，
// 也不改写任务/收藏/持仓的既有备注。服务未就绪时统一给出明确错误。

func (a *App) noteService() (*note.Service, error) {
	if a.noteSvc == nil {
		return nil, fmt.Errorf("笔记库未就绪，请检查工作台库路径权限")
	}
	return a.noteSvc, nil
}

// NoteList 返回笔记列表。includeDeleted=true 时只读回收站。
func (a *App) NoteList(query string, tag string, includeDeleted bool) ([]note.Summary, error) {
	svc, err := a.noteService()
	if err != nil {
		return nil, err
	}
	list, err := svc.List(note.ListOptions{Query: query, Tag: tag, IncludeDeleted: includeDeleted})
	if err != nil {
		a.log.Warn().Err(err).Msg("读取笔记列表失败")
		return nil, err
	}
	return list, nil
}

// NoteGet 读取一篇笔记（含完整 Markdown 正文）。
func (a *App) NoteGet(id int64) (*note.Note, error) {
	svc, err := a.noteService()
	if err != nil {
		return nil, err
	}
	n, err := svc.Get(id)
	if err != nil {
		return nil, err
	}
	return n, nil
}

// NoteCreate 新建一篇笔记，返回新建记录。
func (a *App) NoteCreate(title string) (*note.Note, error) {
	svc, err := a.noteService()
	if err != nil {
		return nil, err
	}
	n, err := svc.Create(title)
	if err != nil {
		a.log.Warn().Err(err).Msg("新建笔记失败")
		return nil, err
	}
	return n, nil
}

// NoteUpdate 保存笔记标题、正文与标签（tagsJSON 为 JSON 字符串数组）。
func (a *App) NoteUpdate(id int64, title string, body string, tagsJSON string) error {
	svc, err := a.noteService()
	if err != nil {
		return err
	}
	if err := svc.Update(id, title, body, tagsJSON); err != nil {
		a.log.Warn().Err(err).Int64("id", id).Msg("保存笔记失败")
		return err
	}
	return nil
}

// NoteDelete 把笔记移入回收站（软删除）。
func (a *App) NoteDelete(id int64) error {
	svc, err := a.noteService()
	if err != nil {
		return err
	}
	return svc.SoftDelete(id)
}

// NoteRestore 从回收站恢复笔记。
func (a *App) NoteRestore(id int64) error {
	svc, err := a.noteService()
	if err != nil {
		return err
	}
	return svc.Restore(id)
}

// NotePurge 彻底删除笔记（图片资源保留）。
func (a *App) NotePurge(id int64) error {
	svc, err := a.noteService()
	if err != nil {
		return err
	}
	return svc.Purge(id)
}

// NoteSaveAsset 保存一张粘贴/拖入的图片，返回正文可用的 assets/ 相对引用。
func (a *App) NoteSaveAsset(dataBase64 string, ext string) (string, error) {
	svc, err := a.noteService()
	if err != nil {
		return "", err
	}
	ref, err := svc.SaveAsset(dataBase64, ext)
	if err != nil {
		a.log.Warn().Err(err).Msg("保存笔记图片失败")
	}
	return ref, err
}

// NoteAssetURLPrefix 返回 WebView 内访问笔记图片的路由前缀。
func (a *App) NoteAssetURLPrefix() string {
	return note.AssetURLPrefix
}

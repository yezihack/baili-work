package app

import (
	"path/filepath"
	"testing"

	"github.com/rs/zerolog"

	"github.com/yezihack/baili-work/internal/config"
	"github.com/yezihack/baili-work/internal/favorites"
	"github.com/yezihack/baili-work/internal/modules"
	"github.com/yezihack/baili-work/internal/note"
	"github.com/yezihack/baili-work/internal/store"
	"github.com/yezihack/baili-work/internal/todo"
)

func TestWorkbenchSearchAggregatesAndRespectsModuleSwitches(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "search.db"), store.DefaultKeyProvider)
	if err != nil {
		t.Fatalf("打开测试库失败: %v", err)
	}
	defer func() { _ = st.Close() }()

	noteSvc, err := note.NewWithDB(st.DB(), filepath.Join(dir, "assets"))
	if err != nil {
		t.Fatal(err)
	}
	todoSvc, err := todo.NewWithDB(st.DB())
	if err != nil {
		t.Fatal(err)
	}
	favSvc, err := favorites.NewWithDB(st.DB())
	if err != nil {
		t.Fatal(err)
	}

	n, err := noteSvc.Create("DeepSeek V4 笔记")
	if err != nil {
		t.Fatal(err)
	}
	if err := noteSvc.Update(n.ID, n.Title, "记录并行工具调用评测", `["AI新闻"]`); err != nil {
		t.Fatal(err)
	}
	if _, err := todoSvc.Add("试用 DeepSeek API", 0, 0); err != nil {
		t.Fatal(err)
	}
	if err := favSvc.Add(favorites.Input{
		Repo:          "deepseek-ai/DeepSeek-V4",
		RepoURL:       "https://github.com/deepseek-ai/DeepSeek-V4",
		DescriptionZh: "开源大模型仓库",
	}); err != nil {
		t.Fatal(err)
	}

	a := &App{
		cfg:     config.Default(),
		log:     zerolog.Nop(),
		store:   st,
		noteSvc: noteSvc,
		todo:    todoSvc,
		fav:     favSvc,
		modules: modules.Default(),
	}

	// 空关键词直接返回空集
	if res := a.WorkbenchSearch("   ", 5); len(res.Hits) != 0 {
		t.Fatalf("空词不应返回命中: %+v", res)
	}

	// 全部模块启用时应同时命中 3 类
	res := a.WorkbenchSearch("deepseek", 5)
	if len(res.Hits) != 3 {
		t.Fatalf("期望命中 3 条（note/todo/favorite），实际 %d: %+v", len(res.Hits), res.Hits)
	}

	// 关闭笔记模块后，不再返回笔记命中
	a.modules.Notes = false
	res2 := a.WorkbenchSearch("deepseek", 5)
	for _, h := range res2.Hits {
		if h.Kind == "note" {
			t.Fatalf("关闭笔记模块后不应再搜到笔记: %+v", res2.Hits)
		}
	}
	if len(res2.Hits) != 2 {
		t.Fatalf("关闭笔记后应剩 2 条，实际 %d", len(res2.Hits))
	}
}

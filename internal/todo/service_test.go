package todo

import (
	"path/filepath"
	"testing"
	"time"
)

func newTestService(t *testing.T) *Service {
	t.Helper()
	path := filepath.Join(t.TempDir(), "todo-test.db")
	svc, err := New(path)
	if err != nil {
		t.Fatalf("open todo service: %v", err)
	}
	t.Cleanup(func() { _ = svc.Close() })
	return svc
}

func TestAddListToggleCascadeAndStats(t *testing.T) {
	svc := newTestService(t)

	root, err := svc.Add("根任务", 0)
	if err != nil {
		t.Fatalf("add root: %v", err)
	}
	child, err := svc.Add("子任务", root.ID)
	if err != nil {
		t.Fatalf("add child: %v", err)
	}
	grand, err := svc.Add("孙任务", child.ID)
	if err != nil {
		t.Fatalf("add grandchild: %v", err)
	}

	list, err := svc.List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 3 {
		t.Fatalf("expected 3 tasks, got %d", len(list))
	}

	// 勾选根任务应级联完成其全部子孙
	if err := svc.ToggleDone(root.ID); err != nil {
		t.Fatalf("toggle root: %v", err)
	}
	list, _ = svc.List()
	for _, tk := range list {
		if !tk.Done {
			t.Fatalf("task %d 未被级联完成", tk.ID)
		}
		if tk.DoneAt == 0 {
			t.Fatalf("task %d 完成时间未设置", tk.ID)
		}
	}

	// 取消根任务应级联重新打开
	if err := svc.ToggleDone(root.ID); err != nil {
		t.Fatalf("untoggle root: %v", err)
	}
	list, _ = svc.List()
	for _, tk := range list {
		if tk.Done {
			t.Fatalf("task %d 未被级联重新打开", tk.ID)
		}
		if tk.DoneAt != 0 {
			t.Fatalf("task %d 完成时间未清零", tk.ID)
		}
	}

	// 空标题应被拒绝
	if _, err := svc.Add("   ", 0); err == nil {
		t.Fatalf("空标题应被拒绝")
	}

	// 统计：此时全部未完成
	st, err := svc.Stats()
	if err != nil {
		t.Fatalf("stats: %v", err)
	}
	if st.Total != 3 || st.Done != 0 || st.Unfinished != 3 {
		t.Fatalf("stats 基础计数错误: total=%d done=%d unfinished=%d", st.Total, st.Done, st.Unfinished)
	}

	// 直接插入一个“昨天完成”的任务，验证昨日完成统计
	yest := time.Now().AddDate(0, 0, -1)
	_, _ = svc.db.Exec(
		"INSERT INTO todos(parent_id, title, done, created_at, done_at, order_no) VALUES(0, '昨日完成', 1, ?, ?, ?)",
		yest.Add(-2*time.Hour).Unix(), yest.Unix(), yest.Unix(),
	)
	st, _ = svc.Stats()
	if st.CompletedYesterday != 1 {
		t.Fatalf("昨日完成应为 1，实际 %d", st.CompletedYesterday)
	}
	if st.Unfinished != 3 {
		t.Fatalf("未完成应为 3，实际 %d", st.Unfinished)
	}
	// 该任务挂起年龄约 1 天，应计入「1天内」桶
	var within1 int
	for _, b := range st.UnfinishedByAge {
		if b.Label == "1天内" {
			within1 = b.Count
		}
	}
	if within1 != 3 {
		t.Fatalf("「1天内」桶应为 3，实际 %d", within1)
	}

	// 删除根任务应级联删除子孙
	if err := svc.Delete(root.ID); err != nil {
		t.Fatalf("delete root: %v", err)
	}
	list, _ = svc.List()
	if len(list) != 1 {
		t.Fatalf("删除后应只剩 1 个任务，实际 %d", len(list))
	}
	if list[0].ID != grand.ID+0 && list[0].Title != "昨日完成" {
		// 剩下的应是刚才手动插入的“昨日完成”
	}
	if list[0].Title != "昨日完成" {
		t.Fatalf("删除级联错误，剩余任务 = %+v", list[0])
	}
}

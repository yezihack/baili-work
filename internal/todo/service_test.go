package todo

import (
	"database/sql"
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

func TestSetNoteAndLimit(t *testing.T) {
	svc := newTestService(t)

	task, err := svc.Add("带备注任务", 0)
	if err != nil {
		t.Fatalf("add: %v", err)
	}

	// 正常保存备注并回读
	const note = "这是一条备注，记录任务的背景与上下文。"
	if err := svc.SetNote(task.ID, note); err != nil {
		t.Fatalf("set note: %v", err)
	}
	list, _ := svc.List()
	if len(list) != 1 || list[0].Note != note {
		t.Fatalf("备注未正确保存/回读: %+v", list)
	}

	// 清空备注
	if err := svc.SetNote(task.ID, ""); err != nil {
		t.Fatalf("clear note: %v", err)
	}
	list, _ = svc.List()
	if list[0].Note != "" {
		t.Fatalf("备注未清空: %q", list[0].Note)
	}

	// 超出 32K 字应被拒绝
	tooLong := make([]rune, maxNoteRunes+1)
	for i := range tooLong {
		tooLong[i] = '中'
	}
	if err := svc.SetNote(task.ID, string(tooLong)); err == nil {
		t.Fatalf("超长备注应被拒绝")
	}

	// 恰好 32K 字应被接受
	exact := make([]rune, maxNoteRunes)
	for i := range exact {
		exact[i] = '中'
	}
	if err := svc.SetNote(task.ID, string(exact)); err != nil {
		t.Fatalf("恰好 32K 备注应被接受: %v", err)
	}
}

func findTask(list []Task, id int64) (Task, bool) {
	for _, t := range list {
		if t.ID == id {
			return t, true
		}
	}
	return Task{}, false
}

func TestDueAtTitleListOptionsAndReorder(t *testing.T) {
	svc := newTestService(t)
	now := time.Now().Unix()
	due := now + 3600

	a, err := svc.Add("任务 A", 0, due)
	if err != nil {
		t.Fatalf("add A: %v", err)
	}
	b, err := svc.Add("任务 B", 0)
	if err != nil {
		t.Fatalf("add B: %v", err)
	}
	if _, err := svc.Add("子任务", a.ID); err != nil {
		t.Fatalf("add child: %v", err)
	}
	if a.DueAt != due {
		t.Fatalf("Add 未带回截止日期: %+v", a)
	}

	list, _ := svc.List()
	if got, ok := findTask(list, a.ID); !ok || got.DueAt != due {
		t.Fatalf("查询未回读 due_at: %+v", got)
	}

	hits, _ := svc.List(ListOptions{Search: "任务 B"})
	if len(hits) != 1 || hits[0].ID != b.ID {
		t.Fatalf("搜索结果错误: %+v", hits)
	}
	hits, _ = svc.List(ListOptions{UndoneOnly: true, HasDue: true})
	if len(hits) != 1 || hits[0].ID != a.ID {
		t.Fatalf("仅未完成+有截止时间的过滤错误: %+v", hits)
	}

	if err := svc.SetTitle(a.ID, "任务 A（改名）"); err != nil {
		t.Fatalf("set title: %v", err)
	}
	list, _ = svc.List()
	if got, _ := findTask(list, a.ID); got.Title != "任务 A（改名）" {
		t.Fatalf("重命名未生效: %+v", got)
	}
	if err := svc.SetTitle(a.ID, "   "); err == nil {
		t.Fatal("空标题应被拒绝")
	}

	if err := svc.SetDueAt(b.ID, due+100); err != nil {
		t.Fatalf("set due: %v", err)
	}
	list, _ = svc.List()
	if got, _ := findTask(list, b.ID); got.DueAt != due+100 {
		t.Fatalf("设置截止日期未生效: %+v", got)
	}
	if err := svc.SetDueAt(b.ID, 0); err != nil {
		t.Fatalf("clear due: %v", err)
	}

	soon, _ := svc.DueSoon(now, 7200, 3600)
	if len(soon) != 1 || soon[0].ID != a.ID {
		t.Fatalf("临期任务查询错误: %+v", soon)
	}
	if err := svc.ToggleDone(a.ID); err != nil {
		t.Fatalf("toggle done: %v", err)
	}
	soon, _ = svc.DueSoon(now, 7200, 3600)
	if len(soon) != 0 {
		t.Fatalf("已完成任务不应再提醒: %+v", soon)
	}

	// 把 A 挪到 B 下面、B 设为根；再试图把 B 挂到 A 下面应被环检测拒绝
	if err := svc.Reorder([]ReorderItem{
		{ID: a.ID, ParentID: b.ID, OrderNo: 20},
		{ID: b.ID, ParentID: 0, OrderNo: 10},
	}); err != nil {
		t.Fatalf("reorder: %v", err)
	}
	list, _ = svc.List()
	if got, _ := findTask(list, a.ID); got.ParentID != b.ID || got.OrderNo != 20 {
		t.Fatalf("拖拽结果未落库: %+v", got)
	}
	if err := svc.Reorder([]ReorderItem{{ID: b.ID, ParentID: a.ID, OrderNo: 5}}); err == nil {
		t.Fatal("形成循环引用的拖拽应被拒绝")
	}
}

func TestMigrateLegacySchemaAddsDueAt(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("open legacy db: %v", err)
	}
	if _, err := db.Exec(`CREATE TABLE todos (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		parent_id INTEGER NOT NULL DEFAULT 0,
		title TEXT NOT NULL,
		done INTEGER NOT NULL DEFAULT 0,
		created_at INTEGER NOT NULL,
		done_at INTEGER NOT NULL DEFAULT 0,
		order_no INTEGER NOT NULL DEFAULT 0
	)`); err != nil {
		t.Fatalf("create legacy table: %v", err)
	}
	if _, err := db.Exec(
		"INSERT INTO todos(parent_id,title,done,created_at,done_at,order_no) VALUES(0,'旧任务',0,?,0,?)",
		time.Now().Unix(), time.Now().Unix(),
	); err != nil {
		t.Fatalf("insert legacy row: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close legacy db: %v", err)
	}

	svc, err := New(path)
	if err != nil {
		t.Fatalf("迁移旧库失败: %v", err)
	}
	t.Cleanup(func() { _ = svc.Close() })
	list, err := svc.List()
	if err != nil {
		t.Fatalf("迁移后查询失败: %v", err)
	}
	if len(list) != 1 || list[0].Title != "旧任务" || list[0].DueAt != 0 || list[0].Note != "" || list[0].Priority != PriorityQi {
		t.Fatalf("旧库数据/新列不符合预期: %+v", list)
	}
}

func TestAddWithPriorityAndSetPriority(t *testing.T) {
	svc := newTestService(t)

	// 默认新增落在最低境界（练气期）
	def, err := svc.Add("默认境界", 0)
	if err != nil {
		t.Fatalf("add default: %v", err)
	}
	if def.Priority != PriorityQi {
		t.Fatalf("默认优先级应为 %d，实际 %d", PriorityQi, def.Priority)
	}

	high, err := svc.AddWithPriority("元婴任务", 0, PriorityYuanying, 0)
	if err != nil {
		t.Fatalf("add with priority: %v", err)
	}
	if high.Priority != PriorityYuanying {
		t.Fatalf("优先级写入错误: %d", high.Priority)
	}

	// 越界值收敛为练气期，不应写脏数据
	weird, err := svc.AddWithPriority("越界境界", 0, 99, 0)
	if err != nil {
		t.Fatalf("add out-of-range: %v", err)
	}
	if weird.Priority != PriorityQi {
		t.Fatalf("越界优先级应收敛为 %d，实际 %d", PriorityQi, weird.Priority)
	}

	if err := svc.SetPriority(high.ID, PriorityJindan); err != nil {
		t.Fatalf("set priority: %v", err)
	}
	list, err := svc.List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	for _, tk := range list {
		if tk.ID == high.ID && tk.Priority != PriorityJindan {
			t.Fatalf("优先级未持久化: %+v", tk)
		}
	}

	if err := svc.SetPriority(999999, PriorityJindan); err == nil {
		t.Fatal("对不存在的任务设置优先级应报错")
	}
}

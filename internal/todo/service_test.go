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

	// 直接插入一个“昨天完成”的任务，验证昨日完成统计。
	// status 必须一并写入：统计口径以 status 为准，done 只是兼容镜像。
	yest := time.Now().AddDate(0, 0, -1)
	_, _ = svc.db.Exec(
		"INSERT INTO todos(parent_id, title, done, status, created_at, done_at, order_no) VALUES(0, '昨日完成', 1, 'done', ?, ?, ?)",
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

func TestMigrateLegacySchemaAddsNewColumns(t *testing.T) {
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
	// 一条未完成 + 一条已完成，用于验证 status 列的默认值与回填
	if _, err := db.Exec(
		"INSERT INTO todos(parent_id,title,done,created_at,done_at,order_no) VALUES(0,'旧任务',0,?,0,?)",
		time.Now().Unix(), time.Now().Unix(),
	); err != nil {
		t.Fatalf("insert legacy row: %v", err)
	}
	if _, err := db.Exec(
		"INSERT INTO todos(parent_id,title,done,created_at,done_at,order_no) VALUES(0,'旧完成任务',1,?,?,?)",
		time.Now().Unix(), time.Now().Unix(), time.Now().Unix(),
	); err != nil {
		t.Fatalf("insert legacy done row: %v", err)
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
	if len(list) != 2 {
		t.Fatalf("迁移后应有 2 条任务，实际 %d", len(list))
	}
	byTitle := map[string]Task{}
	for _, tk := range list {
		byTitle[tk.Title] = tk
	}
	pending, ok := byTitle["旧任务"]
	if !ok || pending.DueAt != 0 || pending.Note != "" || pending.Priority != PriorityMinor {
		t.Fatalf("旧库数据/新列不符合预期: %+v", pending)
	}
	if pending.Status != StatusTodo || pending.Done || pending.DroppedAt != 0 || pending.FrozenAt != 0 {
		t.Fatalf("旧任务状态应为 todo: %+v", pending)
	}
	finished, ok := byTitle["旧完成任务"]
	if !ok || finished.Status != StatusDone || !finished.Done {
		t.Fatalf("done=1 的旧数据应回填为 status=done: %+v", finished)
	}

	// 回填后统计口径应立即生效：「总任务」含 todo+done，已完成计 1
	st, err := svc.Stats()
	if err != nil {
		t.Fatalf("stats: %v", err)
	}
	if st.Total != 2 || st.Done != 1 || st.Unfinished != 1 {
		t.Fatalf("迁移后统计口径错误: total=%d done=%d unfinished=%d", st.Total, st.Done, st.Unfinished)
	}
}

func TestAddWithPriorityAndSetPriority(t *testing.T) {
	svc := newTestService(t)

	// 默认新增落在最低优先级（次要）
	def, err := svc.Add("默认优先级", 0)
	if err != nil {
		t.Fatalf("add default: %v", err)
	}
	if def.Priority != PriorityMinor {
		t.Fatalf("默认优先级应为 %d，实际 %d", PriorityMinor, def.Priority)
	}

	high, err := svc.AddWithPriority("重要任务", 0, PriorityImportant, 0)
	if err != nil {
		t.Fatalf("add with priority: %v", err)
	}
	if high.Priority != PriorityImportant {
		t.Fatalf("优先级写入错误: %d", high.Priority)
	}

	// 越界值收敛为次要，不应写脏数据
	weird, err := svc.AddWithPriority("越界优先级", 0, 99, 0)
	if err != nil {
		t.Fatalf("add out-of-range: %v", err)
	}
	if weird.Priority != PriorityMinor {
		t.Fatalf("越界优先级应收敛为 %d，实际 %d", PriorityMinor, weird.Priority)
	}

	if err := svc.SetPriority(high.ID, PriorityNormal); err != nil {
		t.Fatalf("set priority: %v", err)
	}
	list, err := svc.List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	for _, tk := range list {
		if tk.ID == high.ID && tk.Priority != PriorityNormal {
			t.Fatalf("优先级未持久化: %+v", tk)
		}
	}

	if err := svc.SetPriority(999999, PriorityNormal); err == nil {
		t.Fatal("对不存在的任务设置优先级应报错")
	}
}

func TestSetStatusCascadeAndRestore(t *testing.T) {
	svc := newTestService(t)

	root, err := svc.Add("父任务", 0)
	if err != nil {
		t.Fatalf("add root: %v", err)
	}
	pending, err := svc.Add("在办子任务", root.ID)
	if err != nil {
		t.Fatalf("add pending child: %v", err)
	}
	doneChild, err := svc.Add("已完成子任务", root.ID)
	if err != nil {
		t.Fatalf("add done child: %v", err)
	}
	if err := svc.ToggleDone(doneChild.ID); err != nil {
		t.Fatalf("toggle done child: %v", err)
	}

	statusByID := func() map[int64]Task {
		t.Helper()
		list, err := svc.List()
		if err != nil {
			t.Fatalf("list: %v", err)
		}
		out := make(map[int64]Task, len(list))
		for _, tk := range list {
			out[tk.ID] = tk
		}
		return out
	}

	// 冻结父任务：在办子孙跟随，已完成子孙保持完成
	if err := svc.SetStatus(root.ID, StatusFrozen); err != nil {
		t.Fatalf("freeze root: %v", err)
	}
	m := statusByID()
	if m[root.ID].Status != StatusFrozen || m[root.ID].FrozenAt == 0 {
		t.Fatalf("父任务未冻结: %+v", m[root.ID])
	}
	if m[pending.ID].Status != StatusFrozen {
		t.Fatalf("在办子任务应随父冻结: %+v", m[pending.ID])
	}
	if m[doneChild.ID].Status != StatusDone || !m[doneChild.ID].Done {
		t.Fatalf("已完成子任务不应被冻结: %+v", m[doneChild.ID])
	}

	// 恢复父任务：同状态的子孙一并恢复，已完成的不动
	if err := svc.Restore(root.ID); err != nil {
		t.Fatalf("restore root: %v", err)
	}
	m = statusByID()
	if m[root.ID].Status != StatusTodo || m[root.ID].FrozenAt != 0 {
		t.Fatalf("父任务未恢复: %+v", m[root.ID])
	}
	if m[pending.ID].Status != StatusTodo {
		t.Fatalf("子任务未随父恢复: %+v", m[pending.ID])
	}
	if m[doneChild.ID].Status != StatusDone {
		t.Fatalf("已完成子任务不应被恢复成待办: %+v", m[doneChild.ID])
	}

	// 独立放弃的子任务，在父任务冻结/恢复时不被打扰
	root2, _ := svc.Add("父任务2", 0)
	childA, _ := svc.Add("子A", root2.ID)
	childB, _ := svc.Add("子B", root2.ID)
	if err := svc.SetStatus(childB.ID, StatusDropped); err != nil {
		t.Fatalf("drop childB: %v", err)
	}
	if err := svc.SetStatus(root2.ID, StatusFrozen); err != nil {
		t.Fatalf("freeze root2: %v", err)
	}
	if err := svc.Restore(root2.ID); err != nil {
		t.Fatalf("restore root2: %v", err)
	}
	m = statusByID()
	if m[childA.ID].Status != StatusTodo {
		t.Fatalf("子A 应随父恢复为待办: %+v", m[childA.ID])
	}
	if m[childB.ID].Status != StatusDropped {
		t.Fatalf("独立放弃的子B 不应被父恢复带走: %+v", m[childB.ID])
	}

	// 非法状态与不存在的任务都应报错
	if err := svc.SetStatus(root.ID, "wat"); err == nil {
		t.Fatal("非法状态应被拒绝")
	}
	if err := svc.SetStatus(999999, StatusFrozen); err == nil {
		t.Fatal("对不存在的任务改状态应报错")
	}
}

func TestStatsExcludeClosedStatuses(t *testing.T) {
	svc := newTestService(t)

	if _, err := svc.Add("待办A", 0); err != nil {
		t.Fatalf("add: %v", err)
	}
	doneTask, err := svc.Add("已完成B", 0)
	if err != nil {
		t.Fatalf("add: %v", err)
	}
	if err := svc.ToggleDone(doneTask.ID); err != nil {
		t.Fatalf("toggle: %v", err)
	}
	dropped, err := svc.Add("放弃C", 0)
	if err != nil {
		t.Fatalf("add: %v", err)
	}
	if err := svc.SetStatus(dropped.ID, StatusDropped); err != nil {
		t.Fatalf("drop: %v", err)
	}
	frozen, err := svc.Add("冻结D", 0)
	if err != nil {
		t.Fatalf("add: %v", err)
	}
	if err := svc.SetStatus(frozen.ID, StatusFrozen); err != nil {
		t.Fatalf("freeze: %v", err)
	}

	st, err := svc.Stats()
	if err != nil {
		t.Fatalf("stats: %v", err)
	}
	if st.Total != 2 || st.Done != 1 || st.Unfinished != 1 {
		t.Fatalf("完成度口径错误（应只含 todo+done）: total=%d done=%d unfinished=%d", st.Total, st.Done, st.Unfinished)
	}
	if st.Dropped != 1 || st.Frozen != 1 {
		t.Fatalf("封存计数错误: dropped=%d frozen=%d", st.Dropped, st.Frozen)
	}
	// 挂起天数分桶只统计在办任务，封存任务不应出现
	var bucketed int
	for _, b := range st.UnfinishedByAge {
		bucketed += b.Count
	}
	if bucketed != 1 {
		t.Fatalf("挂起分桶应只含 1 条在办任务，实际 %d", bucketed)
	}
}

func TestDueSoonSkipsClosedStatuses(t *testing.T) {
	svc := newTestService(t)
	now := time.Now().Unix()
	due := now - 30

	pending, err := svc.Add("在办到期", 0, due)
	if err != nil {
		t.Fatalf("add: %v", err)
	}
	frozen, err := svc.Add("冻结到期", 0, due)
	if err != nil {
		t.Fatalf("add: %v", err)
	}
	if err := svc.SetStatus(frozen.ID, StatusFrozen); err != nil {
		t.Fatalf("freeze: %v", err)
	}
	dropped, err := svc.Add("放弃到期", 0, due)
	if err != nil {
		t.Fatalf("add: %v", err)
	}
	if err := svc.SetStatus(dropped.ID, StatusDropped); err != nil {
		t.Fatalf("drop: %v", err)
	}

	dueSoon, err := svc.DueSoon(now, 60, 3600)
	if err != nil {
		t.Fatalf("due soon: %v", err)
	}
	if len(dueSoon) != 1 || dueSoon[0].ID != pending.ID {
		t.Fatalf("提醒应只覆盖在办任务，实际 %+v", dueSoon)
	}
}

// TestStatsDerivedMetrics 覆盖统计页新增的派生指标：连续天数、周转时长、
// 守约率、优先级分布、截止健康度与热力图范围。所有样本都用 SQL 直接插入，
// 便于精确控制时间戳。
func TestStatsDerivedMetrics(t *testing.T) {
	svc := newTestService(t)

	now := time.Now()
	today0 := startOfDay(now, time.Local)
	tomorrow0 := today0.AddDate(0, 0, 1)
	// 「今天到期」取 now 与明日零点中点，无论当前几点都落在 [now, 明日零点)
	todayDue := (now.Unix() + tomorrow0.Unix()) / 2

	insert := func(title, status string, priority int, created, doneAt, dueAt int64) {
		t.Helper()
		if _, err := svc.db.Exec(
			`INSERT INTO todos(parent_id, title, done, status, created_at, done_at, order_no, priority, due_at)
			 VALUES(0, ?, ?, ?, ?, ?, ?, ?, ?)`,
			title, boolToInt(status == StatusDone), status, created, doneAt, created, priority, dueAt,
		); err != nil {
			t.Fatalf("插入样本 %s 失败: %v", title, err)
		}
	}

	// 已完成：今天 2h / 昨天 3h / 前天 5h / 十天前 1h（最后一条打断连续段）
	insert("今日完成", StatusDone, 3, now.Unix()-7200, now.Unix(), now.Unix()+3600)
	insert("昨日完成", StatusDone, 1, today0.AddDate(0, 0, -1).Unix()-3*3600,
		today0.AddDate(0, 0, -1).Unix(), 0)
	insert("前日完成", StatusDone, 2, today0.AddDate(0, 0, -2).Unix()-5*3600,
		today0.AddDate(0, 0, -2).Unix(), today0.AddDate(0, 0, -2).Unix()-3600) // 逾期完成
	insert("十天前完成", StatusDone, 1, today0.AddDate(0, 0, -10).Unix()-3600,
		today0.AddDate(0, 0, -10).Unix(), 0)

	// 未完成：一条逾期、一条今天到期、一条无期限
	insert("逾期未完成", StatusTodo, 1, now.Unix()-4*86400, 0, now.Unix()-3600)
	insert("今日到期", StatusTodo, 1, now.Unix()-86400, 0, todayDue)
	insert("无期限", StatusTodo, 3, now.Unix()-86400, 0, 0)

	st, err := svc.Stats()
	if err != nil {
		t.Fatalf("stats: %v", err)
	}

	if st.Total != 7 || st.Done != 4 || st.Unfinished != 3 {
		t.Fatalf("基础计数错误: total=%d done=%d unfinished=%d", st.Total, st.Done, st.Unfinished)
	}

	// 连续完成天数：今天、昨天、前天三段连续，十天前单独一天
	if st.CurrentStreak != 3 {
		t.Fatalf("当前连续天数应为 3，实际 %d", st.CurrentStreak)
	}
	if st.BestStreak != 3 {
		t.Fatalf("最长连续天数应为 3，实际 %d", st.BestStreak)
	}
	if st.ActiveDays30 != 4 {
		t.Fatalf("近 30 天活跃天数应为 4，实际 %d", st.ActiveDays30)
	}

	// 周转时长：2h / 3h / 5h / 1h → 均值 2.75，中位数 2.5
	if diff := st.AvgCycleHours - 2.75; diff > 0.01 || diff < -0.01 {
		t.Fatalf("平均周转应为 2.75 小时，实际 %.3f", st.AvgCycleHours)
	}
	if diff := st.MedianCycleHours - 2.5; diff > 0.01 || diff < -0.01 {
		t.Fatalf("中位周转应为 2.5 小时，实际 %.3f", st.MedianCycleHours)
	}

	// 守约率：只有「今日完成」「前日完成」设了截止，前者按时、后者逾期
	if st.DueDone != 2 || st.OnTimeDone != 1 {
		t.Fatalf("守约样本错误: dueDone=%d onTimeDone=%d", st.DueDone, st.OnTimeDone)
	}
	if diff := st.OnTimeRate - 0.5; diff > 0.001 || diff < -0.001 {
		t.Fatalf("守约率应为 0.5，实际 %.3f", st.OnTimeRate)
	}

	// 优先级分布：次要 4（昨日 + 十天前完成，加两条 todo）/ 一般 1 done /
	// 重要 2（今日完成 + 无期限 todo）
	wantPrio := map[int][3]int{1: {4, 2, 2}, 2: {1, 1, 0}, 3: {2, 1, 1}}
	if len(st.ByPriority) != 3 {
		t.Fatalf("优先级分组应固定 3 档，实际 %d", len(st.ByPriority))
	}
	for _, b := range st.ByPriority {
		want := wantPrio[b.Priority]
		if b.Total != want[0] || b.Done != want[1] || b.Todo != want[2] {
			t.Fatalf("优先级 %d 分布错误: %+v，期望 total=%d done=%d todo=%d",
				b.Priority, b, want[0], want[1], want[2])
		}
	}

	// 截止健康度：逾期 1 / 今天 1 / 无期限 1，其余为 0
	wantDue := map[string]int{"overdue": 1, "today": 1, "d3": 0, "d7": 0, "later": 0, "none": 1}
	if len(st.DueHealth) != 6 {
		t.Fatalf("截止健康度应固定 6 档，实际 %d", len(st.DueHealth))
	}
	for _, b := range st.DueHealth {
		if b.Count != wantDue[b.Key] {
			t.Fatalf("截止健康度 %s 应为 %d，实际 %d", b.Key, wantDue[b.Key], b.Count)
		}
	}
	if st.OverdueUnfinished != 1 {
		t.Fatalf("逾期未完成应为 1，实际 %d", st.OverdueUnfinished)
	}

	// 趋势序列与热力图范围：14 天两条序列；热力图一年（53 周 × 7 天）且从周一开始
	if len(st.DailyCompleted) != 14 || len(st.DailyCreated) != 14 {
		t.Fatalf("趋势序列应为 14 天: completed=%d created=%d",
			len(st.DailyCompleted), len(st.DailyCreated))
	}
	if len(st.Heatmap) != 371 {
		t.Fatalf("热力图应为 371 天（53 周），实际 %d", len(st.Heatmap))
	}
	start, err := time.ParseInLocation("2006-01-02", st.HeatStart, time.Local)
	if err != nil {
		t.Fatalf("解析热力图起始日失败: %v", err)
	}
	if start.Weekday() != time.Monday {
		t.Fatalf("热力图应从周一开始，实际 %s", start.Weekday())
	}
	if last := st.Heatmap[len(st.Heatmap)-1].Date; last != st.HeatEnd {
		t.Fatalf("热力图最后一天应为 %s，实际 %s", st.HeatEnd, last)
	}
	todayKey := now.Format("2006-01-02")
	for _, cell := range st.Heatmap {
		if cell.Date == todayKey {
			if cell.Count < 1 {
				t.Fatalf("今天 %s 的热力值应 ≥1，实际 %d", todayKey, cell.Count)
			}
			return
		}
	}
	t.Fatalf("热力图缺少今天 %s 的格子", todayKey)
}

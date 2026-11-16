package todo

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

// maxNoteRunes 备注字数上限（32K 字）。
const maxNoteRunes = 32 * 1024

// schema 建表语句。done 用 INTEGER（0/1）便于统计；status 是状态真相源，
// done 为兼容镜像（旧版本 exe 回滚时仍能正确读取）。时间戳均为 unix 秒。
const schemaSQL = `
CREATE TABLE IF NOT EXISTS todos (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    parent_id  INTEGER NOT NULL DEFAULT 0,
    title      TEXT    NOT NULL,
    done       INTEGER NOT NULL DEFAULT 0,
    status     TEXT    NOT NULL DEFAULT 'todo',
    created_at INTEGER NOT NULL,
    done_at    INTEGER NOT NULL DEFAULT 0,
    order_no   INTEGER NOT NULL DEFAULT 0,
    note       TEXT    NOT NULL DEFAULT '',
    due_at     INTEGER NOT NULL DEFAULT 0,
    priority   INTEGER NOT NULL DEFAULT 1,
    dropped_at INTEGER NOT NULL DEFAULT 0,
    frozen_at  INTEGER NOT NULL DEFAULT 0,
    failed_at  INTEGER NOT NULL DEFAULT 0,
    started_at INTEGER NOT NULL DEFAULT 0,
    focus_sec  INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_todos_parent ON todos(parent_id);
`

// Service 封装 TODO 的 SQLite 存储与全部读写逻辑。
//
// 工作台库模式下通过 NewWithDB 复用 store 的共享连接（ownsDB=false，不负责关闭）；
// New(path) 仅供单测 / 独立使用，此时 Service 拥有并关闭自己的连接。
type Service struct {
	db     *sql.DB
	ownsDB bool
}

// New 打开（必要时创建）位于 path 的 SQLite 库并初始化表结构。
// 仅用于单测或独立运行；应用装配请用 NewWithDB 复用工作台库连接。
func New(path string) (*Service, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("打开 TODO 库 %s 失败: %w", path, err)
	}
	s, err := newWithDB(db, true)
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

// NewWithDB 复用已有的共享连接（工作台库 data/workbench.db），只初始化 TODO 表结构，
// 不接管连接生命周期；关闭由 store.Store.Close 统一负责。
func NewWithDB(db *sql.DB) (*Service, error) {
	if db == nil {
		return nil, errors.New("共享数据库连接不能为空")
	}
	return newWithDB(db, false)
}

func newWithDB(db *sql.DB, owns bool) (*Service, error) {
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("连接 TODO 库失败: %w", err)
	}
	if _, err := db.Exec(schemaSQL); err != nil {
		return nil, fmt.Errorf("初始化 TODO 表失败: %w", err)
	}
	// 兼容旧库：逐列尝试追加，列已存在时忽略 SQLite 的 duplicate column 错误。
	// 存量数据 due_at 保持 0（无截止日期）、priority 保持 1（练气期）、
	// status 先按默认 todo，随后由 done 列回填，不影响原有行为。
	for _, migration := range []string{
		"ALTER TABLE todos ADD COLUMN note TEXT NOT NULL DEFAULT ''",
		"ALTER TABLE todos ADD COLUMN due_at INTEGER NOT NULL DEFAULT 0",
		"ALTER TABLE todos ADD COLUMN priority INTEGER NOT NULL DEFAULT 1",
		"ALTER TABLE todos ADD COLUMN status TEXT NOT NULL DEFAULT 'todo'",
		"ALTER TABLE todos ADD COLUMN dropped_at INTEGER NOT NULL DEFAULT 0",
		"ALTER TABLE todos ADD COLUMN frozen_at INTEGER NOT NULL DEFAULT 0",
		// 进行中计时：failed_at 记失败时刻，started_at/focus_sec 描述当前会话。
		"ALTER TABLE todos ADD COLUMN failed_at INTEGER NOT NULL DEFAULT 0",
		"ALTER TABLE todos ADD COLUMN started_at INTEGER NOT NULL DEFAULT 0",
		"ALTER TABLE todos ADD COLUMN focus_sec INTEGER NOT NULL DEFAULT 0",
	} {
		if _, err := db.Exec(migration); err != nil {
			if !strings.Contains(err.Error(), "duplicate column") {
				return nil, fmt.Errorf("迁移 TODO 表失败（%s）: %w", migration, err)
			}
		}
	}
	// 旧数据回填：done=1 的存量任务补成 status='done'，避免它们掉出完成度统计。
	// 幂等：已是 done 的行不会被再次改写。
	if _, err := db.Exec("UPDATE todos SET status = 'done' WHERE done = 1 AND status = 'todo'"); err != nil {
		return nil, fmt.Errorf("回填 TODO 状态失败: %w", err)
	}
	// 旧库创建时建表语句还没有这些索引，这里补建（幂等）。
	for _, idx := range []string{
		"CREATE INDEX IF NOT EXISTS idx_todos_due ON todos(due_at)",
		"CREATE INDEX IF NOT EXISTS idx_todos_status ON todos(status)",
	} {
		if _, err := db.Exec(idx); err != nil {
			return nil, fmt.Errorf("创建 TODO 索引失败（%s）: %w", idx, err)
		}
	}
	return &Service{db: db, ownsDB: owns}, nil
}

// Close 关闭数据库连接。共享连接（NewWithDB）由 store 统一关闭，这里是空操作。
func (s *Service) Close() error {
	if s.db == nil || !s.ownsDB {
		return nil
	}
	return s.db.Close()
}

// Add 新增一条任务。parentID<=0 视为根任务；可选 dueAt 为截止时刻（unix 秒，<=0 表示无）。
// 优先级默认「练气期」，需要指定境界请用 AddWithPriority。
//
// dueAt 用可变参数是为了保持既有调用点 svc.Add(title, parent) 不变，
// 同时让「快速录入 + 自然语言解析」能一次把解析出的截止日期写入同一条记录。
func (s *Service) Add(title string, parentID int64, dueAt ...int64) (Task, error) {
	var due int64
	if len(dueAt) > 0 {
		due = dueAt[0]
	}
	return s.add(title, parentID, due, PriorityQi)
}

// AddWithPriority 新增一条任务并直接指定优先级（境界），供「任务列表」看板分列新增使用，
// 避免「先建任务、再改优先级」产生两次写库与两次刷新。
func (s *Service) AddWithPriority(title string, parentID, priority, dueAt int64) (Task, error) {
	return s.add(title, parentID, dueAt, int64(normalizePriority(int(priority))))
}

func (s *Service) add(title string, parentID, due, priority int64) (Task, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Task{}, errors.New("任务标题不能为空")
	}
	if len([]rune(title)) > 500 {
		title = string([]rune(title)[:500])
	}
	if parentID < 0 {
		parentID = 0
	}
	if due < 0 {
		due = 0
	}
	now := time.Now().Unix()
	res, err := s.db.Exec(
		"INSERT INTO todos(parent_id, title, done, status, created_at, done_at, order_no, note, due_at, priority) VALUES(?, ?, 0, ?, ?, 0, ?, '', ?, ?)",
		parentID, title, StatusTodo, now, now, due, priority,
	)
	if err != nil {
		return Task{}, fmt.Errorf("写入任务失败: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Task{}, fmt.Errorf("读取新任务 ID 失败: %w", err)
	}
	return Task{
		ID:        id,
		ParentID:  parentID,
		Title:     title,
		Done:      false,
		Status:    StatusTodo,
		CreatedAt: now,
		DoneAt:    0,
		OrderNo:   now,
		Note:      "",
		DueAt:     due,
		Priority:  int(priority),
	}, nil
}

// List 返回扁平化的任务列表，由前端组装成树。
//
// opts 传零值时不过滤（树形渲染必须拿到全量，否则父节点会丢失）；
// 搜索与到点提醒调度通过 ListOptions 走带条件的查询，避免为了几条结果扫全表再在内存里筛。
// order_no 越大越靠前，默认取创建时刻，因此旧数据自然是「最新在前」。
func (s *Service) List(opts ...ListOptions) ([]Task, error) {
	q := ListOptions{}
	if len(opts) > 0 {
		q = opts[0]
	}

	var where []string
	var args []any
	if q.Search != "" {
		where = append(where, "(title LIKE ? OR note LIKE ?)")
		like := "%" + q.Search + "%"
		args = append(args, like, like)
	}
	// 语义按 status 判定：UndoneOnly 只取「在办」，放弃 / 冻结不会混进待办列表
	// （到点提醒同样走这里，因此封存任务天然静音）。
	if q.UndoneOnly {
		where = append(where, "status = 'todo'")
	}
	if q.DoneOnly {
		where = append(where, "status = 'done'")
	}
	if q.HasDue {
		where = append(where, "due_at > 0")
	}
	if q.DueBefore > 0 {
		where = append(where, "due_at < ?")
		args = append(args, q.DueBefore)
	}
	if q.DueAfter > 0 {
		where = append(where, "due_at > ?")
		args = append(args, q.DueAfter)
	}
	// 「进行中」= 仍在办（todo）且已经点过开始计时，见 Task.StartedAt 的说明。
	if q.RunningOnly {
		where = append(where, "status = 'todo' AND started_at > 0")
	}

	query := "SELECT id, parent_id, title, done, created_at, done_at, order_no, note, due_at, priority, status, dropped_at, frozen_at, failed_at, started_at, focus_sec FROM todos"
	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}
	query += " ORDER BY parent_id, order_no DESC, created_at DESC"

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("查询任务列表失败: %w", err)
	}
	defer rows.Close()

	out := make([]Task, 0, 32)
	for rows.Next() {
		var t Task
		var done int
		if err := rows.Scan(&t.ID, &t.ParentID, &t.Title, &done, &t.CreatedAt, &t.DoneAt, &t.OrderNo, &t.Note, &t.DueAt, &t.Priority, &t.Status, &t.DroppedAt, &t.FrozenAt, &t.FailedAt, &t.StartedAt, &t.FocusSec); err != nil {
			return nil, fmt.Errorf("读取任务行失败: %w", err)
		}
		// 以 status 为准做归一化：空值兜底 todo；done 列残留的 1（迁移前旧数据）补成 done，
		// 保证前端拿到的 done 与 status 永远自洽。
		if t.Status == "" {
			t.Status = StatusTodo
		}
		if done != 0 && t.Status == StatusTodo {
			t.Status = StatusDone
		}
		t.Done = t.Status == StatusDone
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历任务失败: %w", err)
	}
	return out, nil
}

// SetNote 更新某任务的备注（不影响其它字段）。备注最多 32K 字，超出将被拒绝。
// id 不存在时返回错误。
func (s *Service) SetNote(id int64, note string) error {
	if len([]rune(note)) > maxNoteRunes {
		return fmt.Errorf("备注字数超限（最多 %d 字，当前 %d 字）", maxNoteRunes, len([]rune(note)))
	}
	res, err := s.db.Exec("UPDATE todos SET note = ? WHERE id = ?", note, id)
	if err != nil {
		return fmt.Errorf("更新备注失败: %w", err)
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return fmt.Errorf("任务 %d 不存在", id)
	}
	return nil
}

// SetTitle 重命名任务。空标题拒绝、超长截断，规则与 Add 保持一致。
func (s *Service) SetTitle(id int64, title string) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return errors.New("任务标题不能为空")
	}
	if len([]rune(title)) > 500 {
		title = string([]rune(title)[:500])
	}
	res, err := s.db.Exec("UPDATE todos SET title = ? WHERE id = ?", title, id)
	if err != nil {
		return fmt.Errorf("重命名任务失败: %w", err)
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return fmt.Errorf("任务 %d 不存在", id)
	}
	return nil
}

// SetDueAt 设置或清除截止时刻（0 表示清除）。负数按 0 处理。
func (s *Service) SetDueAt(id int64, dueAt int64) error {
	if dueAt < 0 {
		dueAt = 0
	}
	res, err := s.db.Exec("UPDATE todos SET due_at = ? WHERE id = ?", dueAt, id)
	if err != nil {
		return fmt.Errorf("更新截止日期失败: %w", err)
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return fmt.Errorf("任务 %d 不存在", id)
	}
	return nil
}

// SetPriority 设置任务优先级（境界）：1 练气期 / 2 结丹期 / 3 元婴期。
// 越界值按练气期处理，避免脏数据让看板丢卡片。
func (s *Service) SetPriority(id int64, priority int) error {
	p := normalizePriority(priority)
	res, err := s.db.Exec("UPDATE todos SET priority = ? WHERE id = ?", p, id)
	if err != nil {
		return fmt.Errorf("更新优先级失败: %w", err)
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return fmt.Errorf("任务 %d 不存在", id)
	}
	return nil
}

// normalizePriority 把任意整数收敛到 1..3；非法规格按默认境界（练气期）处理。
func normalizePriority(p int) int {
	if p < PriorityQi || p > PriorityYuanying {
		return PriorityQi
	}
	return p
}

// Reorder 批量应用拖拽结果：一次事务内更新 parent_id 与 order_no。
//
// 前端提交的是受影响兄弟组的全量顺序。这里先校验所有 ID 存在、父节点存在，
// 再按「新的」父子关系逐个向上遍历检测环，避免把父任务拖进自己的子孙里
// 导致树渲染死循环。校验通过才进事务，不会留下半套排序。
func (s *Service) Reorder(items []ReorderItem) error {
	if len(items) == 0 {
		return nil
	}
	rows, err := s.db.Query("SELECT id, parent_id FROM todos")
	if err != nil {
		return fmt.Errorf("读取任务层级失败: %w", err)
	}
	parentOf := make(map[int64]int64)
	for rows.Next() {
		var id, p int64
		if err := rows.Scan(&id, &p); err != nil {
			rows.Close()
			return fmt.Errorf("读取任务层级失败: %w", err)
		}
		parentOf[id] = p
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return fmt.Errorf("遍历任务层级失败: %w", err)
	}
	rows.Close()

	for _, it := range items {
		if _, ok := parentOf[it.ID]; !ok {
			return fmt.Errorf("任务 %d 不存在", it.ID)
		}
		if it.ParentID < 0 {
			return fmt.Errorf("任务 %d 的父 ID 不能为负", it.ID)
		}
		if it.ParentID != 0 {
			if _, ok := parentOf[it.ParentID]; !ok {
				return fmt.Errorf("父任务 %d 不存在", it.ParentID)
			}
		}
	}
	for _, it := range items {
		parentOf[it.ID] = it.ParentID
	}
	for _, it := range items {
		seen := map[int64]bool{it.ID: true}
		for p := parentOf[it.ID]; p != 0; p = parentOf[p] {
			if seen[p] {
				return fmt.Errorf("拖拽会形成循环引用（任务 %d）", it.ID)
			}
			seen[p] = true
		}
	}

	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("开启拖拽事务失败: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	stmt, err := tx.Prepare("UPDATE todos SET parent_id = ?, order_no = ? WHERE id = ?")
	if err != nil {
		return fmt.Errorf("准备拖拽更新失败: %w", err)
	}
	for _, it := range items {
		if _, err := stmt.Exec(it.ParentID, it.OrderNo, it.ID); err != nil {
			stmt.Close()
			return fmt.Errorf("更新任务 %d 位置失败: %w", it.ID, err)
		}
	}
	if err := stmt.Close(); err != nil {
		return fmt.Errorf("关闭拖拽语句失败: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("提交拖拽结果失败: %w", err)
	}
	return nil
}

// DueSoon 返回需要提醒的任务：未完成、设了截止日期，且已到期或将在 leadSec 内到期。
// staleSec 限制最多回溯多久，避免很久以前的逾期任务在每次启动后反复弹通知。
func (s *Service) DueSoon(now, leadSec, staleSec int64) ([]Task, error) {
	return s.List(ListOptions{
		UndoneOnly: true,
		HasDue:     true,
		DueBefore:  now + leadSec,
		DueAfter:   now - staleSec,
	})
}

// ToggleDone 切换某任务的完成状态，并级联到其全部子孙任务。
//
// 勾选完成时：该任务及其所有子孙一并标记完成，done_at 取当前时刻；
// 取消完成时：该任务及其所有子孙一并重新打开（done_at 清零）。
// 已完成判定以 status 为准；封存（放弃 / 冻结）也走同一套级联逻辑。
func (s *Service) ToggleDone(id int64) error {
	cur, err := s.statusOf(id)
	if err != nil {
		return err
	}
	if cur == StatusDone {
		return s.setStatusCascade(id, StatusTodo, cur)
	}
	return s.setStatusCascade(id, StatusDone, cur)
}

// SetStatus 把任务切到指定状态（放弃 / 冻结 / 标记完成 / 标记失败），并按约定级联子孙。
//
// 级联规则：
//   - 切到 dropped / frozen / failed：自身无条件切换；子孙里仍在办（status=todo）的跟随同状态，
//     已完成的子孙保持完成不动；
//   - 切到 done：整棵子树置为完成，与勾选完成的既有行为一致；
//   - 从 done 回到 todo（取消完成）：整棵子树重新打开；
//   - 从 dropped / frozen / failed 恢复为 todo：自身恢复；子孙里「状态与自身原状态相同」的一并恢复，
//     即只回滚当初被级联带走的那批，独立处于另一封存状态的子任务不受影响。
//
// 任何状态切换都会清掉「进行中」会话（started_at/focus_sec 归零）：任务一旦离场，
// 倒计时就该停，不该在完成/失败之后继续走字。
func (s *Service) SetStatus(id int64, status string) error {
	if !IsValidStatus(status) {
		return fmt.Errorf("未知的任务状态：%s", status)
	}
	cur, err := s.statusOf(id)
	if err != nil {
		return err
	}
	return s.setStatusCascade(id, status, cur)
}

// Restore 把封存任务恢复为待办，是 SetStatus(id, StatusTodo) 的语义化封装。
func (s *Service) Restore(id int64) error {
	return s.SetStatus(id, StatusTodo)
}

// statusOf 读取任务当前状态；空值兜底 todo（兼容迁移前的行）。
func (s *Service) statusOf(id int64) (string, error) {
	var status string
	if err := s.db.QueryRow("SELECT status FROM todos WHERE id = ?", id).Scan(&status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", fmt.Errorf("任务 %d 不存在", id)
		}
		return "", fmt.Errorf("读取任务状态失败: %w", err)
	}
	if status == "" {
		status = StatusTodo
	}
	return status, nil
}

// setStatusCascade 在单个事务里完成「自身 + 受影响子孙」的状态切换，
// 并同步 done 兼容镜像列与三个时间戳，避免出现 status 与 done 打架的半套状态。
func (s *Service) setStatusCascade(id int64, target, from string) error {
	now := time.Now().Unix()

	// 只有目标状态对应的时刻非零，其余一律清零，语义上等价于「离开旧状态」。
	var doneAt, droppedAt, frozenAt, failedAt int64
	switch target {
	case StatusDone:
		doneAt = now
	case StatusDropped:
		droppedAt = now
	case StatusFrozen:
		frozenAt = now
	case StatusFailed:
		failedAt = now
	}

	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("开启状态变更事务失败: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// 自身：无条件切到目标状态；离开「在办」时顺手停表（恢复为待办则保留进行中会话）
	selfSQL := "UPDATE todos SET status = ?, done = ?, done_at = ?, dropped_at = ?, frozen_at = ?, failed_at = ?"
	if target != StatusTodo {
		selfSQL += ", started_at = 0, focus_sec = 0"
	}
	selfSQL += " WHERE id = ?"
	if _, err := tx.Exec(
		selfSQL,
		target, boolToInt(target == StatusDone), doneAt, droppedAt, frozenAt, failedAt, id,
	); err != nil {
		return fmt.Errorf("更新任务 %d 状态失败: %w", id, err)
	}

	// 子孙：决定谁能被一起带走
	var cond string
	var condArg any
	switch {
	case IsClosedStatus(target):
		// 只带走仍在办的子孙，已完成的保持完成
		cond = "status = 'todo'"
	case target == StatusDone:
		// 勾选完成：整棵子树一起完成（保持既有行为）
		cond = "1 = 1"
	default: // target == StatusTodo
		switch from {
		case StatusDone:
			// 取消完成：整棵子树重新打开（保持既有行为）
			cond = "1 = 1"
		case StatusDropped, StatusFrozen, StatusFailed:
			// 恢复封存：只回滚与自身原状态相同的子孙，独立处于另一封存状态的不受影响
			cond = "status = ?"
			condArg = from
		default:
			// 本就是待办，无需动子孙
			cond = "1 = 0"
		}
	}

	if cond != "1 = 0" {
		q := `
			WITH RECURSIVE sub(id) AS (
				SELECT id FROM todos WHERE parent_id = ?
				UNION ALL
				SELECT t.id FROM todos t JOIN sub ON t.parent_id = sub.id
			)
			UPDATE todos SET status = ?, done = ?, done_at = ?, dropped_at = ?, frozen_at = ?, failed_at = ?, started_at = 0, focus_sec = 0
			WHERE id IN (SELECT id FROM sub) AND ` + cond
		args := []any{id, target, boolToInt(target == StatusDone), doneAt, droppedAt, frozenAt, failedAt}
		if condArg != nil {
			args = append(args, condArg)
		}
		if _, err := tx.Exec(q, args...); err != nil {
			return fmt.Errorf("级联更新任务 %d 的子孙状态失败: %w", id, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("提交任务状态变更失败: %w", err)
	}
	return nil
}

// Delete 删除某任务及其全部子孙（级联）。
func (s *Service) Delete(id int64) error {
	_, err := s.db.Exec(`
		WITH RECURSIVE sub(id) AS (
			VALUES(?)
			UNION ALL
			SELECT t.id FROM todos t JOIN sub ON t.parent_id = sub.id
		)
		DELETE FROM todos WHERE id IN (SELECT id FROM sub)
	`, id)
	if err != nil {
		return fmt.Errorf("删除任务失败: %w", err)
	}
	return nil
}

// Stats 计算全部统计指标。
//
// 关键口径：
//   - 「昨天完成」以本地时区的自然日边界为准（done_at 落在昨天 00:00 ~ 今天 00:00）；
//   - 「未完成按挂起天数」按 (现在 - 创建时刻) 计算 age，再分桶；
//   - 「N 天内未完成」指未完成且 age ≤ N 天。
func (s *Service) Stats() (Stats, error) {
	now := time.Now()
	loc := now.Location()
	today0 := startOfDay(now, loc)
	yest0 := today0.AddDate(0, 0, -1)
	week0 := today0.AddDate(0, 0, -7)
	days14Start := today0.AddDate(0, 0, -13)

	// 口径：Total 只含 todo + done（在办），放弃 / 冻结 / 失败单列，不进完成度分母。
	var total, done, unfinished, dropped, frozen, failed, running int
	if err := s.db.QueryRow(`
		SELECT
			COALESCE(SUM(CASE WHEN status IN ('todo','done') THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'done'    THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'todo'    THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'dropped' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'frozen'  THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'failed'  THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'todo' AND started_at > 0 THEN 1 ELSE 0 END), 0)
		FROM todos
	`).Scan(&total, &done, &unfinished, &dropped, &frozen, &failed, &running); err != nil {
		return Stats{}, fmt.Errorf("统计总数失败: %w", err)
	}

	var completedYesterday, completedLast7, createdLast7 int
	if err := s.db.QueryRow(
		"SELECT COUNT(*) FROM todos WHERE status='done' AND done_at >= ? AND done_at < ?",
		yest0.Unix(), today0.Unix(),
	).Scan(&completedYesterday); err != nil {
		return Stats{}, fmt.Errorf("统计昨日完成失败: %w", err)
	}
	if err := s.db.QueryRow(
		"SELECT COUNT(*) FROM todos WHERE status='done' AND done_at >= ?", week0.Unix(),
	).Scan(&completedLast7); err != nil {
		return Stats{}, fmt.Errorf("统计近7天完成失败: %w", err)
	}
	if err := s.db.QueryRow(
		"SELECT COUNT(*) FROM todos WHERE created_at >= ?", week0.Unix(),
	).Scan(&createdLast7); err != nil {
		return Stats{}, fmt.Errorf("统计近7天新建失败: %w", err)
	}

	// 拉取全部在办任务（status=todo），在内存里算年龄分桶与各个时间窗；
	// 放弃 / 冻结的长期任务不会污染「挂起天数」。
	rows, err := s.db.Query("SELECT created_at FROM todos WHERE status = 'todo'")
	if err != nil {
		return Stats{}, fmt.Errorf("查询未完成任务失败: %w", err)
	}
	nowSec := now.Unix()
	buckets := []AgeBucket{
		{Label: "1天内", Count: 0},
		{Label: "1–3天", Count: 0},
		{Label: "3–7天", Count: 0},
		{Label: "7–30天", Count: 0},
		{Label: "30天以上", Count: 0},
	}
	var within3, within7, within30 int
	for rows.Next() {
		var created int64
		if err := rows.Scan(&created); err != nil {
			rows.Close()
			return Stats{}, fmt.Errorf("读取未完成任务失败: %w", err)
		}
		ageDays := float64(nowSec-created) / 86400.0
		switch {
		case ageDays < 1:
			buckets[0].Count++
		case ageDays < 3:
			buckets[1].Count++
		case ageDays < 7:
			buckets[2].Count++
		case ageDays < 30:
			buckets[3].Count++
		default:
			buckets[4].Count++
		}
		if ageDays <= 3 {
			within3++
		}
		if ageDays <= 7 {
			within7++
		}
		if ageDays <= 30 {
			within30++
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return Stats{}, fmt.Errorf("遍历未完成任务失败: %w", err)
	}

	// 近 14 天每日完成数：一次查出后按本地日聚合
	doneRows, err := s.db.Query(
		"SELECT done_at FROM todos WHERE status='done' AND done_at >= ?", days14Start.Unix(),
	)
	if err != nil {
		return Stats{}, fmt.Errorf("查询完成记录失败: %w", err)
	}
	dailyMap := map[string]int{}
	for doneRows.Next() {
		var ts int64
		if err := doneRows.Scan(&ts); err != nil {
			doneRows.Close()
			return Stats{}, fmt.Errorf("读取完成记录失败: %w", err)
		}
		key := time.Unix(ts, 0).In(loc).Format("01-02")
		dailyMap[key]++
	}
	doneRows.Close()
	if err := doneRows.Err(); err != nil {
		return Stats{}, fmt.Errorf("遍历完成记录失败: %w", err)
	}

	daily := make([]DailyCount, 0, 14)
	for i := 0; i < 14; i++ {
		d := days14Start.AddDate(0, 0, i)
		daily = append(daily, DailyCount{Date: d.Format("01-02"), Count: dailyMap[d.Format("01-02")]})
	}

	return Stats{
		Total:               total,
		Done:                done,
		Unfinished:          unfinished,
		Dropped:             dropped,
		Frozen:              frozen,
		Failed:              failed,
		Running:             running,
		CompletedYesterday:  completedYesterday,
		CompletedLast7Days:  completedLast7,
		CreatedLast7Days:    createdLast7,
		UnfinishedByAge:     buckets,
		UnfinishedWithin3d:  within3,
		UnfinishedWithin7d:  within7,
		UnfinishedWithin30d: within30,
		DailyCompleted:      daily,
	}, nil
}

// startOfDay 返回 t 所在本地时区的当天 00:00:00。
func startOfDay(t time.Time, loc *time.Location) time.Time {
	y, m, d := t.In(loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, loc)
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

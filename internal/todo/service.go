package todo

import (
	"database/sql"
	"errors"
	"fmt"
	"sort"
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
    focus_sec  INTEGER NOT NULL DEFAULT 0,
    focus_total_sec INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_todos_parent ON todos(parent_id);
`

// focusAccrualExpr 在 SET 子句里把本次会话的实际用时累加到 focus_total_sec。
// 占位参数为「当前时刻」（unix 秒）；没有会话或已超过计划时长时计 0，
// 与 StopFocus / 游戏化结算的口径一致。
const focusAccrualExpr = `focus_total_sec + CASE WHEN started_at > 0 AND focus_sec > 0 THEN MIN(MAX(? - started_at, 0), focus_sec) ELSE 0 END`

// Service 封装 TODO 的 SQLite 存储与全部读写逻辑。
//
// 工作台库模式下通过 NewWithDB 复用 store 的共享连接（ownsDB=false，不负责关闭）；
// New(path) 仅供单测 / 独立使用，此时 Service 拥有并关闭自己的连接。
type Service struct {
	db     *sql.DB
	ownsDB bool

	// awardSink 可选的游戏化记账器；nil 时所有挂接点无副作用。
	awardSink AwardSink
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

// NewWithDB 复用已有的共享连接（工作台库 ~/.bailiwork/baili-work.db），只初始化 TODO 表结构，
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
	// 存量数据 due_at 保持 0（无截止日期）、priority 保持 1（次要）、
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
		"ALTER TABLE todos ADD COLUMN focus_total_sec INTEGER NOT NULL DEFAULT 0",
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
	// 历史专注累计：游戏表里的 accrued_sec 是「总专注 % 24h」的余数，整块部分无法反推，
	// 这里尽量恢复；游戏表不存在（游戏化未初始化）时静默跳过。
	if err := backfillFocusTotalSec(db); err != nil {
		return nil, err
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

// backfillFocusTotalSec 从游戏专注进度表回填历史专注秒数。
//
// game_focus_progress.accrued_sec 是跨会话总时长对 FocusBlockSec（24 小时）取模后的余数，
// 已发奖的整块部分无法从流水反推，因此这里只能尽量恢复；新会话的累计由 focus_total_sec
// 自己维护，不再依赖游戏表。回填只写当前累计为 0 的任务，重复执行幂等。
func backfillFocusTotalSec(db *sql.DB) error {
	var name string
	err := db.QueryRow(
		"SELECT name FROM sqlite_master WHERE type = 'table' AND name = 'game_focus_progress'",
	).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("检查专注进度表失败: %w", err)
	}
	_, err = db.Exec(`
		UPDATE todos
		SET focus_total_sec = (
			SELECT COALESCE(g.accrued_sec, 0)
			FROM game_focus_progress g WHERE g.task_id = todos.id
		)
		WHERE focus_total_sec = 0
		  AND EXISTS (SELECT 1 FROM game_focus_progress g WHERE g.task_id = todos.id)
		  AND COALESCE((SELECT accrued_sec FROM game_focus_progress g WHERE g.task_id = todos.id), 0) > 0`)
	if err != nil {
		return fmt.Errorf("回填历史专注时长失败: %w", err)
	}
	return nil
}

// Close 关闭数据库连接。共享连接（NewWithDB）由 store 统一关闭，这里是空操作。
func (s *Service) Close() error {
	if s.db == nil || !s.ownsDB {
		return nil
	}
	return s.db.Close()
}

// Add 新增一条任务。parentID<=0 视为根任务；可选 dueAt 为截止时刻（unix 秒，<=0 表示无）。
// 优先级默认「次要」，需要指定优先级请用 AddWithPriority。
//
// dueAt 用可变参数是为了保持既有调用点 svc.Add(title, parent) 不变，
// 同时让「快速录入 + 自然语言解析」能一次把解析出的截止日期写入同一条记录。
func (s *Service) Add(title string, parentID int64, dueAt ...int64) (Task, error) {
	var due int64
	if len(dueAt) > 0 {
		due = dueAt[0]
	}
	return s.add(title, parentID, due, PriorityMinor)
}

// AddWithPriority 新增一条任务并直接指定优先级，供「任务列表」看板分列新增使用，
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

	query := "SELECT id, parent_id, title, done, created_at, done_at, order_no, note, due_at, priority, status, dropped_at, frozen_at, failed_at, started_at, focus_sec, focus_total_sec FROM todos"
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
		if err := rows.Scan(&t.ID, &t.ParentID, &t.Title, &done, &t.CreatedAt, &t.DoneAt, &t.OrderNo, &t.Note, &t.DueAt, &t.Priority, &t.Status, &t.DroppedAt, &t.FrozenAt, &t.FailedAt, &t.StartedAt, &t.FocusSec, &t.FocusTotalSec); err != nil {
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

// SetPriority 设置任务优先级：1 次要 / 2 一般 / 3 重要。
// 越界值按次要处理，避免脏数据让看板丢卡片。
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

// normalizePriority 把任意整数收敛到 1..3；非法规格按默认优先级（次要）处理。
func normalizePriority(p int) int {
	if p < PriorityMinor || p > PriorityImportant {
		return PriorityMinor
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

// cascadeCondition 返回子孙级联更新的 SQL 条件、占位参数、以及是否有子孙受影响。
// 集中在此，避免「condition 字符串 + 哨兵」散落多处、改规则时要同步多处。
func cascadeCondition(target, from string) (cond string, condArg any, affectsDescendants bool) {
	switch {
	case IsClosedStatus(target):
		// 只带走仍在办的子孙，已完成的保持完成
		return "status = 'todo'", nil, true
	case target == StatusDone:
		// 勾选完成：整棵子树一起完成
		return "1 = 1", nil, true
	default: // target == StatusTodo
		switch from {
		case StatusDone:
			return "1 = 1", nil, true
		case StatusDropped, StatusFrozen, StatusFailed:
			return "status = ?", from, true
		default:
			// 本就是待办，无需动子孙
			return "", nil, false
		}
	}
}

// subTreeCTE 递归取 id 的全部子孙（不含自身）。采集与级联更新共用，避免重复。
const subTreeCTE = `
	WITH RECURSIVE sub(id) AS (
		SELECT id FROM todos WHERE parent_id = ?
		UNION ALL
		SELECT t.id FROM todos t JOIN sub ON t.parent_id = sub.id
	)`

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

	// 子孙影响范围：决定哪些子孙会被一起带走（采集与更新共用同一条件）。
	cond, condArg, affectsDescendants := cascadeCondition(target, from)

	// 记账采集（仅完成方向）：在 UPDATE 前记录本次「从非 done → done」的任务。
	// 批量 UPDATE 会把本已 done 的子孙一并重写 done_at，但那些不算新完成、不重复发奖。
	var newlyDone []Task
	if target == StatusDone && s.awardSink != nil {
		var err error
		newlyDone, err = s.tasksBecomingDone(tx, id)
		if err != nil {
			return err
		}
	}
	// 离开在办时，采集本将被清空会话的任务，用于结算专注（顺序在 UPDATE 前）。
	var settling []Task
	if target != StatusTodo && s.awardSink != nil {
		var err error
		settling, err = s.tasksWithSession(tx, id, cond, condArg)
		if err != nil {
			return err
		}
	}
	// 进入封存态时，采集本次将被封存的任务（自身 + cond 命中的子孙）。
	// 同态重复（已是 dropped 再设 dropped）不算「进入」，不重复上报。
	var closed []Task
	if IsClosedStatus(target) && from != target && s.awardSink != nil {
		var err error
		closed, err = s.tasksAffected(tx, id, cond, condArg)
		if err != nil {
			return err
		}
	}

	// 自身：无条件切到目标状态；离开「在办」时停表并把本次会话用时计入累计
	// （恢复为待办则保留进行中会话，不结算）。
	selfSQL := "UPDATE todos SET status = ?, done = ?, done_at = ?, dropped_at = ?, frozen_at = ?, failed_at = ?"
	selfArgs := []any{target, boolToInt(target == StatusDone), doneAt, droppedAt, frozenAt, failedAt}
	if target != StatusTodo {
		selfSQL += ", focus_total_sec = " + focusAccrualExpr + ", started_at = 0, focus_sec = 0"
		selfArgs = append(selfArgs, now)
	}
	selfSQL += " WHERE id = ?"
	selfArgs = append(selfArgs, id)
	if _, err := tx.Exec(selfSQL, selfArgs...); err != nil {
		return fmt.Errorf("更新任务 %d 状态失败: %w", id, err)
	}

	if affectsDescendants {
		descSQL := "UPDATE todos SET status = ?, done = ?, done_at = ?, dropped_at = ?, frozen_at = ?, failed_at = ?"
		descArgs := []any{id, target, boolToInt(target == StatusDone), doneAt, droppedAt, frozenAt, failedAt}
		if target != StatusTodo {
			descSQL += ", focus_total_sec = " + focusAccrualExpr + ", started_at = 0, focus_sec = 0"
			descArgs = append(descArgs, now)
		}
		q := subTreeCTE + descSQL + " WHERE id IN (SELECT id FROM sub) AND " + cond
		if condArg != nil {
			descArgs = append(descArgs, condArg)
		}
		if _, err := tx.Exec(q, descArgs...); err != nil {
			return fmt.Errorf("级联更新任务 %d 的子孙状态失败: %w", id, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("提交任务状态变更失败: %w", err)
	}

	// 事务提交后再通知，记账失败不影响已提交的任务状态。
	// 先结算专注（发生在离开在办的时刻），再上报完成。
	for _, task := range settling {
		accrued := now - task.StartedAt
		if accrued > task.FocusSec {
			accrued = task.FocusSec
		}
		if accrued > 0 {
			_ = s.awardSink.OnFocusSettled(task, accrued)
		}
	}
	if len(newlyDone) > 0 {
		// 采集发生在 UPDATE 前，DoneAt 此时还是 0；补成语义上的本次完成时刻。
		for i := range newlyDone {
			newlyDone[i].DoneAt = now
		}
		_ = s.awardSink.OnTaskDone(newlyDone, now)
	}
	if len(closed) > 0 {
		_ = s.awardSink.OnStatusClosed(closed)
	}
	return nil
}

// tasksAffected 查出本次状态变更会影响的任务（自身 + cond 命中的子孙）。
func (s *Service) tasksAffected(tx *sql.Tx, id int64, cond string, condArg any) ([]Task, error) {
	q := subTreeCTE + `
		SELECT id, parent_id, title, status, created_at, done_at, order_no, note, due_at, priority
		FROM todos WHERE id = ? OR (id IN (SELECT id FROM sub) AND (` + cond + `))`
	args := []any{id, id}
	if condArg != nil {
		args = append(args, condArg)
	}
	rows, err := tx.Query(q, args...)
	if err != nil {
		return nil, fmt.Errorf("查询受影响任务失败: %w", err)
	}
	defer rows.Close()

	out := make([]Task, 0)
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.ParentID, &t.Title, &t.Status, &t.CreatedAt, &t.DoneAt,
			&t.OrderNo, &t.Note, &t.DueAt, &t.Priority); err != nil {
			return nil, fmt.Errorf("扫描受影响任务失败: %w", err)
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历受影响任务失败: %w", err)
	}
	return out, nil
}

// tasksWithSession 查出本次状态变更会影响、且带有进行中会话的任务。
// cond/condArg 与级联 UPDATE 使用同一条件，确保采集范围与清空范围一致。
func (s *Service) tasksWithSession(tx *sql.Tx, id int64, cond string, condArg any) ([]Task, error) {
	// 自身无条件纳入；子孙按 cond 过滤。下方用 OR 实现，两个 ? 依次是 CTE 起点与自身 ID。
	q := subTreeCTE + `
		SELECT id, parent_id, title, status, created_at, done_at, order_no, note, due_at, priority, started_at, focus_sec
		FROM todos WHERE started_at > 0 AND focus_sec > 0
		  AND (id = ? OR (id IN (SELECT id FROM sub) AND (` + cond + `)))`
	args := []any{id, id}
	if condArg != nil {
		args = append(args, condArg)
	}

	rows, err := tx.Query(q, args...)
	if err != nil {
		return nil, fmt.Errorf("查询进行中会话失败: %w", err)
	}
	defer rows.Close()

	out := make([]Task, 0)
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.ParentID, &t.Title, &t.Status, &t.CreatedAt, &t.DoneAt,
			&t.OrderNo, &t.Note, &t.DueAt, &t.Priority, &t.StartedAt, &t.FocusSec); err != nil {
			return nil, fmt.Errorf("扫描进行中会话失败: %w", err)
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历进行中会话失败: %w", err)
	}
	return out, nil
}

// tasksBecomingDone 在更新前查出本次将变为 done 的任务（自身 + 全部子孙中尚未完成的）。
func (s *Service) tasksBecomingDone(tx *sql.Tx, id int64) ([]Task, error) {
	rows, err := tx.Query(`
		WITH RECURSIVE sub(id) AS (
			VALUES(?)
			UNION ALL
			SELECT t.id FROM todos t JOIN sub ON t.parent_id = sub.id
		)
		SELECT id, parent_id, title, status, created_at, done_at, order_no, note, due_at, priority
		FROM todos WHERE id IN (SELECT id FROM sub) AND status <> 'done'
		ORDER BY id`, id)
	if err != nil {
		return nil, fmt.Errorf("查询待完成任务失败: %w", err)
	}
	defer rows.Close()

	out := make([]Task, 0)
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.ParentID, &t.Title, &t.Status, &t.CreatedAt, &t.DoneAt,
			&t.OrderNo, &t.Note, &t.DueAt, &t.Priority); err != nil {
			return nil, fmt.Errorf("扫描待完成任务失败: %w", err)
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历待完成任务失败: %w", err)
	}
	return out, nil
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
//   - 「昨天完成 / 昨天新建」以本地时区的自然日边界为准（落在昨天 00:00 ~ 今天 00:00）；
//   - 「未完成按挂起天数」按 (现在 - 创建时刻) 计算 age，再分桶；
//   - 「N 天内未完成」指未完成且 age ≤ N 天；
//   - 连续完成天数按「有完成记录的自然日」衡量；今天还没完成不算断档，从昨天往前数；
//   - 守约率只统计「设了截止日期且已完成」的任务，没设截止的不参与，避免虚高；
//   - 周转时长只统计 done_at > created_at 的任务，异常数据（时钟回拨）不会拉低均值。
//
// 实现上一次性把统计要用的六列扫进内存再算：todos 是个人量级的小表，
// 单次扫描比七八条聚合 SQL 更好读，也更容易保证各指标口径一致。
func (s *Service) Stats() (Stats, error) {
	now := time.Now()
	loc := now.Location()
	today0 := startOfDay(now, loc)
	tomorrow0 := today0.AddDate(0, 0, 1)
	yest0 := today0.AddDate(0, 0, -1)
	week0 := today0.AddDate(0, 0, -7)
	prev0 := today0.AddDate(0, 0, -14)
	days14Start := today0.AddDate(0, 0, -13)
	nowSec := now.Unix()

	// 热力图范围：本周一往前 52 周 → 本周日（一年 53 列，与 GitHub 贡献图同构）。
	// ECharts calendar 按整周渲染，补齐首尾整周可以避免最后一行只画几个格子。
	weekdayOffset := (int(today0.Weekday()) + 6) % 7 // 周一 = 0
	monday := today0.AddDate(0, 0, -weekdayOffset)
	heatStart := monday.AddDate(0, 0, -7*52)
	heatEnd := monday.AddDate(0, 0, 6)

	rows, err := s.db.Query(
		"SELECT created_at, done_at, status, priority, due_at, started_at FROM todos",
	)
	if err != nil {
		return Stats{}, fmt.Errorf("查询统计样本失败: %w", err)
	}
	defer rows.Close()

	buckets := []AgeBucket{
		{Label: "1天内"},
		{Label: "1–3天"},
		{Label: "3–7天"},
		{Label: "7–30天"},
		{Label: "30天以上"},
	}
	dueBuckets := []DueBucket{
		{Key: "overdue", Label: "已逾期"},
		{Key: "today", Label: "今天"},
		{Key: "d3", Label: "3天内"},
		{Key: "d7", Label: "7天内"},
		{Key: "later", Label: "更远"},
		{Key: "none", Label: "无期限"},
	}
	prioTotal := map[int]int{}
	prioDone := map[int]int{}
	doneDays := map[int64]bool{}
	dailyDone := map[int64]int{}
	dailyCreated := map[int64]int{}
	heatDone := map[int64]int{}
	var cycles []float64

	var total, done, unfinished, dropped, frozen, failed, running int
	var completedYesterday, createdYesterday int
	var completedLast7, completedPrev7, createdLast7 int
	var within3, within7, within30, overdueUnfinished int
	var ageSum float64
	var dueDone, onTimeDone int

	for rows.Next() {
		var created, doneAt, dueAt, startedAt int64
		var status string
		var priority int
		if err := rows.Scan(&created, &doneAt, &status, &priority, &dueAt, &startedAt); err != nil {
			return Stats{}, fmt.Errorf("读取统计样本失败: %w", err)
		}

		// 新建口径：任何状态都算，反映「进来多少活」。
		if created >= yest0.Unix() && created < today0.Unix() {
			createdYesterday++
		}
		if created >= week0.Unix() {
			createdLast7++
		}
		if created >= days14Start.Unix() && created < tomorrow0.Unix() {
			dailyCreated[localDayStart(created, loc)]++
		}

		switch status {
		case StatusDone:
			total++
			done++
			prioTotal[priority]++
			prioDone[priority]++
			if doneAt > 0 {
				day := localDayStart(doneAt, loc)
				doneDays[day] = true
				if doneAt >= yest0.Unix() && doneAt < today0.Unix() {
					completedYesterday++
				}
				switch {
				case doneAt >= week0.Unix():
					completedLast7++
				case doneAt >= prev0.Unix():
					completedPrev7++
				}
				if doneAt >= days14Start.Unix() && doneAt < tomorrow0.Unix() {
					dailyDone[day]++
				}
				if doneAt >= heatStart.Unix() && doneAt <= heatEnd.AddDate(0, 0, 1).Unix() {
					heatDone[day]++
				}
				if doneAt > created {
					cycles = append(cycles, float64(doneAt-created)/3600.0)
				}
				if dueAt > 0 {
					dueDone++
					if doneAt <= dueAt {
						onTimeDone++
					}
				}
			}

		case StatusTodo:
			total++
			unfinished++
			prioTotal[priority]++
			if startedAt > 0 {
				running++
			}

			ageDays := float64(nowSec-created) / 86400.0
			ageSum += ageDays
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

			// 截止健康度：已逾期 / 今天 / 3天内 / 7天内 / 更远 / 无期限
			switch {
			case dueAt <= 0:
				dueBuckets[5].Count++
			case dueAt < nowSec:
				dueBuckets[0].Count++
				overdueUnfinished++
			case dueAt < tomorrow0.Unix():
				dueBuckets[1].Count++
			case float64(dueAt-nowSec)/86400.0 <= 3:
				dueBuckets[2].Count++
			case float64(dueAt-nowSec)/86400.0 <= 7:
				dueBuckets[3].Count++
			default:
				dueBuckets[4].Count++
			}

		case StatusDropped:
			dropped++
		case StatusFrozen:
			frozen++
		case StatusFailed:
			failed++
		}
	}
	if err := rows.Err(); err != nil {
		return Stats{}, fmt.Errorf("遍历统计样本失败: %w", err)
	}

	// 近 14 天：完成 / 新建两条序列，日期标签仍用 MM-DD
	dailyCompleted := make([]DailyCount, 0, 14)
	dailyCreatedList := make([]DailyCount, 0, 14)
	for i := 0; i < 14; i++ {
		d := days14Start.AddDate(0, 0, i)
		key := startOfDay(d, loc).Unix()
		label := d.Format("01-02")
		dailyCompleted = append(dailyCompleted, DailyCount{Date: label, Count: dailyDone[key]})
		dailyCreatedList = append(dailyCreatedList, DailyCount{Date: label, Count: dailyCreated[key]})
	}

	heat := make([]HeatCell, 0, 84)
	for d := heatStart; !d.After(heatEnd); d = d.AddDate(0, 0, 1) {
		heat = append(heat, HeatCell{Date: d.Format("2006-01-02"), Count: heatDone[d.Unix()]})
	}

	byPriority := make([]PriorityBucket, 0, 3)
	for p := PriorityMinor; p <= PriorityImportant; p++ {
		byPriority = append(byPriority, PriorityBucket{
			Priority: p,
			Total:    prioTotal[p],
			Done:     prioDone[p],
			Todo:     prioTotal[p] - prioDone[p],
		})
	}

	// 近 30 天活跃天数（有完成记录的天数），用来衡量「是不是一阵一阵地做」
	active30 := 0
	for d := today0.AddDate(0, 0, -29); !d.After(today0); d = d.AddDate(0, 0, 1) {
		if doneDays[d.Unix()] {
			active30++
		}
	}

	avgAge := 0.0
	if unfinished > 0 {
		avgAge = ageSum / float64(unfinished)
	}
	avgCycle, medianCycle := cycleSummary(cycles)
	onTimeRate := 0.0
	if dueDone > 0 {
		onTimeRate = float64(onTimeDone) / float64(dueDone)
	}
	currentStreak, bestStreak := streakOf(doneDays, today0)

	return Stats{
		Total:               total,
		Done:                done,
		Unfinished:          unfinished,
		Dropped:             dropped,
		Frozen:              frozen,
		Failed:              failed,
		Running:             running,
		CompletedYesterday:  completedYesterday,
		CreatedYesterday:    createdYesterday,
		CompletedLast7Days:  completedLast7,
		CompletedPrev7Days:  completedPrev7,
		CreatedLast7Days:    createdLast7,
		UnfinishedByAge:     buckets,
		UnfinishedWithin3d:  within3,
		UnfinishedWithin7d:  within7,
		UnfinishedWithin30d: within30,
		AvgAgeDays:          avgAge,
		DailyCompleted:      dailyCompleted,
		DailyCreated:        dailyCreatedList,
		Heatmap:             heat,
		HeatStart:           heatStart.Format("2006-01-02"),
		HeatEnd:             heatEnd.Format("2006-01-02"),
		ByPriority:          byPriority,
		DueHealth:           dueBuckets,
		OverdueUnfinished:   overdueUnfinished,
		CurrentStreak:       currentStreak,
		BestStreak:          bestStreak,
		ActiveDays30:        active30,
		AvgCycleHours:       avgCycle,
		MedianCycleHours:    medianCycle,
		DueDone:             dueDone,
		OnTimeDone:          onTimeDone,
		OnTimeRate:          onTimeRate,
	}, nil
}

// localDayStart 返回 ts 所在本地自然日的 00:00（unix 秒），用于按天聚合。
func localDayStart(ts int64, loc *time.Location) int64 {
	return startOfDay(time.Unix(ts, 0), loc).Unix()
}

// cycleSummary 返回耗时（小时）的均值与中位数；样本为空时都为 0。
func cycleSummary(hours []float64) (avg, median float64) {
	if len(hours) == 0 {
		return 0, 0
	}
	var sum float64
	for _, h := range hours {
		sum += h
	}
	avg = sum / float64(len(hours))
	sort.Float64s(hours)
	mid := len(hours) / 2
	if len(hours)%2 == 1 {
		return avg, hours[mid]
	}
	return avg, (hours[mid-1] + hours[mid]) / 2
}

// streakOf 从「有完成记录的自然日」集合算出当前连续天数与历史最长连续天数。
// 今天还没完成不算断档：从昨天往前数，避免早上刚打开统计页就看到 0 天。
func streakOf(days map[int64]bool, today time.Time) (current, best int) {
	if len(days) == 0 {
		return 0, 0
	}
	keys := make([]int64, 0, len(days))
	for k := range days {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })

	run := 1
	best = 1
	for i := 1; i < len(keys); i++ {
		prev := time.Unix(keys[i-1], 0)
		if prev.AddDate(0, 0, 1).Unix() == keys[i] {
			run++
			if run > best {
				best = run
			}
		} else {
			run = 1
		}
	}

	cursor := today
	if !days[cursor.Unix()] {
		cursor = cursor.AddDate(0, 0, -1)
	}
	for days[cursor.Unix()] {
		current++
		cursor = cursor.AddDate(0, 0, -1)
	}
	return current, best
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

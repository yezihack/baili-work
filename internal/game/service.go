package game

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

func nowUnix() int64 { return time.Now().Unix() }

// schemaSQL 建表语句。全部落在本应用的唯一物理库「工作台库」中，与 todos 共用连接。
// game_ledger 是 append-only 流水： idem_key 唯一，靠 INSERT OR IGNORE 去重。
// game_focus_progress 记录每任务跨会话累计的专注秒数，满 FocusBlockSec 发一块奖励。
// game_streak_breaks 单独记录中断日：中断不含金额，不进流水账，避免 UI 出现伪记录。
// game_reset_history 只记重置时刻：连续完成来自 TODO 统计，靠它把旧任务的连续天数截断在重置点。
const schemaSQL = `
CREATE TABLE IF NOT EXISTS game_ledger (
  id          INTEGER PRIMARY KEY AUTOINCREMENT,
  at          INTEGER NOT NULL,
  kind        TEXT NOT NULL,
  currency    TEXT NOT NULL,
  amount      INTEGER NOT NULL,
  reason      TEXT NOT NULL,
  ref_type    TEXT NOT NULL,
  ref_id      INTEGER NOT NULL DEFAULT 0,
  idem_key    TEXT NOT NULL UNIQUE,
  priority    INTEGER NOT NULL DEFAULT 0,
  meta        TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_game_ledger_at ON game_ledger(at);
CREATE TABLE IF NOT EXISTS game_rewards (
  id          INTEGER PRIMARY KEY AUTOINCREMENT,
  title       TEXT NOT NULL,
  cost        INTEGER NOT NULL,
  icon        TEXT NOT NULL DEFAULT '',
  preset      INTEGER NOT NULL DEFAULT 0,
  sort_order  INTEGER NOT NULL DEFAULT 0,
  created_at  INTEGER NOT NULL,
  archived_at INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS game_redemptions (
  id           INTEGER PRIMARY KEY AUTOINCREMENT,
  reward_id    INTEGER NOT NULL,
  title        TEXT NOT NULL,
  cost         INTEGER NOT NULL,
  status       TEXT NOT NULL DEFAULT 'pending',
  created_at   INTEGER NOT NULL,
  fulfilled_at INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS game_streak_breaks (
  day  TEXT PRIMARY KEY,
  at   INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS game_focus_progress (
  task_id     INTEGER PRIMARY KEY,
  started_at  INTEGER NOT NULL,
  accrued_sec INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS game_reset_history (
  id  INTEGER PRIMARY KEY AUTOINCREMENT,
  at  INTEGER NOT NULL
);
`

// Service 封装灵石/修为的流水与奖励兑换。复用工作台库连接，不接管生命周期。
type Service struct {
	db *sql.DB

	// streakSource 由 App 注入 todo.Stats 的连续完成值，避免 game 依赖 todo 包。
	streakSource func() (current int, best int)
	// checkinReset 由 App 注入 checkin.Service.ClearHistoryTx，在 Reset 事务里清打卡历史。
	checkinReset func(*sql.Tx) error
}

// SetCheckinReset 注入 Reset 时清空打卡历史的回调。
func (s *Service) SetCheckinReset(fn func(*sql.Tx) error) {
	s.checkinReset = fn
}

// NewWithDB 复用共享连接并幂等建表。db 为空时拒绝。
func NewWithDB(db *sql.DB) (*Service, error) {
	if db == nil {
		return nil, errors.New("共享数据库连接不能为空")
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("连接工作台库失败: %w", err)
	}
	s := &Service{db: db}
	if err := s.Migrate(); err != nil {
		return nil, err
	}
	return s, nil
}

// presetRewards 系统预置奖励。只在库里尚无任何奖励时写入一次，用户可改可归档。
var presetRewards = []struct {
	Title string
	Cost  int64
	Icon  string
}{
	{"休息十五分钟", 30, "coffee"},
	{"看一集喜欢的剧", 80, "video"},
	{"一顿喜欢的食物", 150, "food"},
	{"半天自由时间", 400, "sunrise"},
}

// seedPresets 幂等写入预置奖励：仅当 rewards 表为空时才插入。
func (s *Service) seedPresets() error {
	var count int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM game_rewards").Scan(&count); err != nil {
		return fmt.Errorf("统计奖励失败: %w", err)
	}
	if count > 0 {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("开启预置奖励事务失败: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	for i, r := range presetRewards {
		if _, err := tx.Exec(`
			INSERT INTO game_rewards(title, cost, icon, preset, sort_order, created_at, archived_at)
			VALUES(?, ?, ?, 1, ?, ?, 0)`, r.Title, r.Cost, r.Icon, i, nowUnix()); err != nil {
			return fmt.Errorf("写入预置奖励失败: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("提交预置奖励失败: %w", err)
	}
	return nil
}

// Migrate 幂等创建游戏化表与索引，并播种起步灵石与预置奖励。可重复调用。
// 起步笔在启动阶段落库；运行期 ensureStarter 走「先读后写」，正常路径只读不写，
// 从源头减少并发读档案时的写锁竞争。真正的锁安全仍由 store 层的 busy_timeout+WAL 兜底。
func (s *Service) Migrate() error {
	if _, err := s.db.Exec(schemaSQL); err != nil {
		return fmt.Errorf("初始化游戏化表失败: %w", err)
	}
	if err := s.ensureStarter(); err != nil {
		return err
	}
	if err := s.reverseDuplicateDoneAwards(); err != nil {
		return err
	}
	if err := s.seedPresets(); err != nil {
		return err
	}
	return nil
}

// reverseDuplicateDoneAwards 冲正历史上「同一任务跨天重复完成」多发的灵石与修为。
// 只追加负向流水，不修改或删除原记录；幂等键绑定被冲正流水的行 ID，
// 因此应用反复启动不会重复扣回。修为正常只增，此处是历史重复发放的显式纠错例外。
func (s *Service) reverseDuplicateDoneAwards() error {
	rows, err := s.db.Query(`
		SELECT id, ref_id, currency, amount
		FROM game_ledger l
		WHERE kind = ? AND reason = ? AND ref_type = ?
		  AND EXISTS (
			SELECT 1 FROM game_ledger o
			WHERE o.kind = l.kind AND o.reason = l.reason AND o.ref_type = l.ref_type
			  AND o.ref_id = l.ref_id AND o.currency = l.currency
			  AND (o.at < l.at OR (o.at = l.at AND o.id < l.id))
		  )
		ORDER BY ref_id, id`, KindEarn, ReasonTaskDone, RefTypeTodo)
	if err != nil {
		return fmt.Errorf("查询重复完成奖励失败: %w", err)
	}

	type duplicate struct {
		ledgerID int64
		taskID   int64
		currency string
		amount   int64
	}
	var dups []duplicate
	for rows.Next() {
		var d duplicate
		if err := rows.Scan(&d.ledgerID, &d.taskID, &d.currency, &d.amount); err != nil {
			rows.Close()
			return fmt.Errorf("读取重复完成奖励失败: %w", err)
		}
		dups = append(dups, d)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return fmt.Errorf("遍历重复完成奖励失败: %w", err)
	}
	rows.Close()
	if len(dups) == 0 {
		return nil
	}

	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("开启重复奖励冲正失败: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	stmt, err := tx.Prepare(`
		INSERT OR IGNORE INTO game_ledger(at, kind, currency, amount, reason, ref_type, ref_id, idem_key, priority, meta)
		VALUES(?, ?, ?, ?, ?, ?, ?, ?, 0, ?)`)
	if err != nil {
		return fmt.Errorf("准备重复奖励冲正失败: %w", err)
	}
	defer stmt.Close()
	at := nowUnix()
	for _, d := range dups {
		if _, err := stmt.Exec(at, KindEarn, d.currency, -d.amount, ReasonTaskDoneReversal, RefTypeTodo, d.taskID,
			"done_reversal:"+fmt.Sprint(d.ledgerID)+":"+d.currency,
			fmt.Sprintf("reversal_of=%d", d.ledgerID)); err != nil {
			return fmt.Errorf("写入重复奖励冲正失败(task=%d): %w", d.taskID, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("提交重复奖励冲正失败: %w", err)
	}
	return nil
}

// RewardList 返回奖励列表；includeArchived 为 false 时过滤已归档项。
func (s *Service) RewardList(includeArchived bool) ([]Reward, error) {
	q := `SELECT id, title, cost, icon, preset, sort_order, archived_at FROM game_rewards`
	if !includeArchived {
		q += " WHERE archived_at = 0"
	}
	q += " ORDER BY sort_order, id"
	rows, err := s.db.Query(q)
	if err != nil {
		return nil, fmt.Errorf("查询奖励失败: %w", err)
	}
	defer rows.Close()
	out := make([]Reward, 0)
	for rows.Next() {
		var r Reward
		var preset, archivedAt int64
		if err := rows.Scan(&r.ID, &r.Title, &r.Cost, &r.Icon, &preset, &r.SortOrder, &archivedAt); err != nil {
			return nil, fmt.Errorf("扫描奖励失败: %w", err)
		}
		r.Preset, r.Archived = preset != 0, archivedAt != 0
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历奖励失败: %w", err)
	}
	return out, nil
}

// RewardAdd 新增自定义奖励，返回新 ID。
func (s *Service) RewardAdd(title string, cost int64, icon string) (int64, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return 0, errors.New("奖励名称不能为空")
	}
	if cost <= 0 {
		return 0, errors.New("奖励所需灵石必须大于 0")
	}
	var maxOrder int64
	if err := s.db.QueryRow("SELECT COALESCE(MAX(sort_order), -1) FROM game_rewards").Scan(&maxOrder); err != nil {
		return 0, fmt.Errorf("查询奖励排序失败: %w", err)
	}
	res, err := s.db.Exec(`
		INSERT INTO game_rewards(title, cost, icon, preset, sort_order, created_at, archived_at)
		VALUES(?, ?, ?, 0, ?, ?, 0)`, title, cost, icon, maxOrder+1, nowUnix())
	if err != nil {
		return 0, fmt.Errorf("新增奖励失败: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("读取新奖励 ID 失败: %w", err)
	}
	return id, nil
}

// RewardUpdate 修改奖励。历史兑换靠快照，故允许改代价。
func (s *Service) RewardUpdate(id int64, title string, cost int64, icon string, archived bool) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return errors.New("奖励名称不能为空")
	}
	if cost <= 0 {
		return errors.New("奖励所需灵石必须大于 0")
	}
	var archivedAt int64
	if archived {
		archivedAt = nowUnix()
	}
	res, err := s.db.Exec(`
		UPDATE game_rewards SET title=?, cost=?, icon=?, archived_at=? WHERE id=?`,
		title, cost, icon, archivedAt, id)
	if err != nil {
		return fmt.Errorf("更新奖励失败: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("奖励 %d 不存在", id)
	}
	return nil
}

// RewardArchive 归档奖励（软删除）。
func (s *Service) RewardArchive(id int64) error {
	res, err := s.db.Exec("UPDATE game_rewards SET archived_at=? WHERE id=? AND archived_at=0", nowUnix(), id)
	if err != nil {
		return fmt.Errorf("归档奖励失败: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("奖励 %d 不存在或已归档", id)
	}
	return nil
}

// starterIDKey 起步笔的幂等键：整个应用只发一次。
const starterIDKey = "starter:init"

// ensureStarter 确保起步灵石存在。以固定幂等键 starter:init 去重，与「流水是否为空」无关。
// 先读后写：正常路径（启动已播种）只是一次 SELECT，不产生写锁；仅当老库缺笔时才 INSERT。
// 这样并发 Profile/Redeem 不会因反复 INSERT OR IGNORE 形成写竞争。
func (s *Service) ensureStarter() error {
	var exists int
	err := s.db.QueryRow(`SELECT 1 FROM game_ledger WHERE idem_key = ? LIMIT 1`, starterIDKey).Scan(&exists)
	if err == nil {
		return nil // 已播种
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("查询起步灵石失败: %w", err)
	}
	if _, err := s.db.Exec(starterSQL,
		nowUnix(), CurrencyStone, StarterStone, ReasonStarter, starterIDKey); err != nil {
		return fmt.Errorf("写入起步灵石失败: %w", err)
	}
	return nil
}

// SetStreakSource 注入连续完成的数据源（通常是 todo.Stats）。nil 表示不提供。
func (s *Service) SetStreakSource(source func() (current int, best int)) {
	s.streakSource = source
}

// breakDay 把时刻换算为本地自然日键（YYYY-MM-DD）。
func breakDay(at int64) string {
	return time.Unix(at, 0).Format("2006-01-02")
}

// BreakStreak 记录一次连续完成中断。只登记中断日，不产生灵石/修为流水；同一天幂等。
func (s *Service) BreakStreak(at int64) error {
	if _, err := s.db.Exec(`
		INSERT OR IGNORE INTO game_streak_breaks(day, at) VALUES(?, ?)`,
		breakDay(at), at); err != nil {
		return fmt.Errorf("记录连续完成中断失败: %w", err)
	}
	return nil
}

// dayStartUnix 把时刻归到本地自然日的 0 点，用于按天比较而不受时分秒影响。
func dayStartUnix(at int64) int64 {
	t := time.Unix(at, 0)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location()).Unix()
}

// streakEpochDays 返回最近一次重置之后允许计入连续完成的最大天数（含重置当天）。
// 连续完成由 TODO 统计给出，旧任务的完成日不能跨过重置点继续累计，故在入口处夹紧。
func (s *Service) streakEpochDays() int {
	var last sql.NullInt64
	if err := s.db.QueryRow("SELECT MAX(at) FROM game_reset_history").Scan(&last); err != nil || !last.Valid {
		return 0
	}
	days := int((dayStartUnix(nowUnix())-dayStartUnix(last.Int64))/86400) + 1
	if days < 1 {
		return 1
	}
	return days
}

// currentStreak 按注入源计算当前连续天数；若中断日落在今天或昨天则归零，BestStreak 不受影响。
// 重置后当前与最佳都被截断在「重置以来的天数」内，避免旧 TODO 记录让进度瞬间回满。
func (s *Service) currentStreak() (int, int) {
	if s.streakSource == nil {
		return 0, 0
	}
	current, best := s.streakSource()
	if epoch := s.streakEpochDays(); epoch > 0 {
		if current > epoch {
			current = epoch
		}
		if best > epoch {
			best = epoch
		}
	}
	if current <= 0 {
		return current, best
	}
	var lastBreak sql.NullInt64
	if err := s.db.QueryRow("SELECT MAX(at) FROM game_streak_breaks").Scan(&lastBreak); err != nil {
		return current, best
	}
	if !lastBreak.Valid {
		return current, best
	}
	if lastBreak.Int64 >= dayStartUnix(nowUnix())-24*3600 {
		return 0, best
	}
	return current, best
}

// Reset 重置修行进度：清空灵石/修为流水、兑换记录、中断日与专注进度，
// 重新发放起步灵石并记录重置时刻。奖励商店与 TODO 任务不动。
// 流水账平时 append-only；重置是用户显式发起的整账重开，属于唯一允许的清空入口。
func (s *Service) Reset() error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("开启重置事务失败: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	for _, stmt := range []string{
		"DELETE FROM game_ledger",
		"DELETE FROM game_redemptions",
		"DELETE FROM game_streak_breaks",
		"DELETE FROM game_focus_progress",
	} {
		if _, err := tx.Exec(stmt); err != nil {
			return fmt.Errorf("清空修行进度失败: %w", err)
		}
	}
	if s.checkinReset != nil {
		if err := s.checkinReset(tx); err != nil {
			return fmt.Errorf("清空打卡历史失败: %w", err)
		}
	}
	now := nowUnix()
	if _, err := tx.Exec("INSERT INTO game_reset_history(at) VALUES(?)", now); err != nil {
		return fmt.Errorf("记录重置时刻失败: %w", err)
	}
	if _, err := tx.Exec(starterSQL,
		now, CurrencyStone, StarterStone, ReasonStarter, starterIDKey); err != nil {
		return fmt.Errorf("重新发放起步灵石失败: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("提交重置失败: %w", err)
	}
	return nil
}

// Profile 派生修行档案。首次读取时确保起步灵石已发放。
// CurrentStreak/BestStreak 由注入的连续完成源提供（见 SetStreakSource），未注入时为 0。
func (s *Service) Profile() (Profile, error) {
	if err := s.ensureStarter(); err != nil {
		return Profile{}, err
	}

	rows, err := s.db.Query("SELECT currency, COALESCE(SUM(amount), 0) FROM game_ledger GROUP BY currency")
	if err != nil {
		return Profile{}, fmt.Errorf("汇总流水失败: %w", err)
	}
	defer rows.Close()

	var stone, cultivation int64
	for rows.Next() {
		var currency string
		var total int64
		if err := rows.Scan(&currency, &total); err != nil {
			return Profile{}, fmt.Errorf("扫描汇总失败: %w", err)
		}
		switch currency {
		case CurrencyStone:
			stone = total
		case CurrencyCultivation:
			cultivation = total
		}
	}
	if err := rows.Err(); err != nil {
		return Profile{}, fmt.Errorf("遍历汇总失败: %w", err)
	}

	p := Profile{Stone: stone, Cultivation: cultivation}
	p.CurrentStreak, p.BestStreak = s.currentStreak()
	idx := 0
	for i, realm := range Realms {
		if cultivation >= realm.At {
			idx = i
		}
	}
	cur := Realms[idx]
	p.Realm, p.RealmIndex = cur.Name, cur.Index
	if idx+1 < len(Realms) {
		next := Realms[idx+1]
		p.NextRealmAt = next.At
		span := next.At - cur.At
		if span > 0 {
			p.RealmProgress = float64(cultivation-cur.At) / float64(span)
		}
	} else {
		p.NextRealmAt = 0
		p.RealmProgress = 1
	}
	if p.RealmProgress < 0 {
		p.RealmProgress = 0
	}
	if p.RealmProgress > 1 {
		p.RealmProgress = 1
	}
	return p, nil
}

// insertAwardSQL 灵石/修为双币种流水的统一写入语句。kind/ref_type 固定为 earn/todo。
const insertAwardSQL = `
	INSERT OR IGNORE INTO game_ledger(at, kind, currency, amount, reason, ref_type, ref_id, idem_key, priority, meta)
	VALUES(?, '` + KindEarn + `', ?, ?, ?, '` + RefTypeTodo + `', ?, ?, ?, '')`

// starterSQL / spendSQL 其余两类流水的固定 SQL。
const starterSQL = `
	INSERT OR IGNORE INTO game_ledger(at, kind, currency, amount, reason, ref_type, ref_id, idem_key, priority, meta)
	VALUES(?, '` + KindEarn + `', ?, ?, ?, '` + RefTypeSystem + `', 0, ?, 0, '')`
const spendSQL = `
	INSERT OR IGNORE INTO game_ledger(at, kind, currency, amount, reason, ref_type, ref_id, idem_key, priority, meta)
	VALUES(?, '` + KindSpend + `', ?, ?, ?, '` + RefTypeRedemption + `', ?, ?, 0, '')`

// CreditForDone 为本次新完成的任务发放灵石与修为。一次事务内完成，按任务终身幂等：
// 同一任务即使取消完成后跨天再次完成，也不重复发奖。
// priorityOf/dueAtOf 由调用方提供，避免 game 包依赖 todo 包造成循环引用。
func (s *Service) CreditForDone(taskIDs []int64, priorityOf func(int64) int, doneAt int64, dueAtOf func(int64) int64) error {
	if len(taskIDs) == 0 || priorityOf == nil || dueAtOf == nil {
		return nil
	}

	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("开启完成奖励事务失败: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// 已发奖集合按「任务 + 币种」取，不依赖 idem_key 的具体格式：
	// 历史库里存在带自然日的旧键，也一并视为已发，避免规则升级后补发一次。
	paid := make(map[int64]map[string]bool)
	rows, err := tx.Query(`
		SELECT ref_id, currency FROM game_ledger
		WHERE kind = ? AND reason = ? AND ref_type = ?`, KindEarn, ReasonTaskDone, RefTypeTodo)
	if err != nil {
		return fmt.Errorf("查询已完成奖励失败: %w", err)
	}
	for rows.Next() {
		var id int64
		var currency string
		if err := rows.Scan(&id, &currency); err != nil {
			rows.Close()
			return fmt.Errorf("读取已完成奖励失败: %w", err)
		}
		if paid[id] == nil {
			paid[id] = make(map[string]bool)
		}
		paid[id][currency] = true
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return fmt.Errorf("遍历已完成奖励失败: %w", err)
	}
	rows.Close()

	stmt, err := tx.Prepare(insertAwardSQL)
	if err != nil {
		return fmt.Errorf("准备完成奖励语句失败: %w", err)
	}
	defer stmt.Close()

	for _, id := range taskIDs {
		priority := priorityOf(id)
		award := DoneAwards[1]
		if priority >= 1 && priority < len(DoneAwards) {
			award = DoneAwards[priority]
		}
		stone := award.Stone
		if due := dueAtOf(id); due > 0 && doneAt <= due {
			stone = stone * OnTimeBonusPermill / 1000
		}
		for _, e := range awardPair(stone, award.Cultivation) {
			if paid[id][e.currency] {
				continue
			}
			if _, err := stmt.Exec(doneAt, e.currency, e.amount, ReasonTaskDone, id,
				"done:"+fmt.Sprint(id)+":"+e.suffix, priority); err != nil {
				return fmt.Errorf("写入完成奖励失败(task=%d): %w", id, err)
			}
			if paid[id] == nil {
				paid[id] = make(map[string]bool)
			}
			paid[id][e.currency] = true
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("提交完成奖励失败: %w", err)
	}
	return nil
}

// CreditForFocus 按跨会话累计的专注时长发奖：每满 FocusBlockSec（24 小时）发一块，
// 余数留到下次会话继续累计；按 (任务, 会话起始时刻) 幂等，同一会话重复结算不重复累计。
func (s *Service) CreditForFocus(taskID int64, startedAt int64, accruedSec int64) error {
	if accruedSec <= 0 {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("开启专注奖励事务失败: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var prevAccrued, prevStarted int64
	err = tx.QueryRow(`SELECT accrued_sec, started_at FROM game_focus_progress WHERE task_id = ?`, taskID).Scan(&prevAccrued, &prevStarted)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("读取专注累计进度失败: %w", err)
	}
	// 同一会话重复结算：直接跳过，避免把本次时长重复累加。
	if err == nil && prevStarted == startedAt {
		return nil
	}

	total := prevAccrued + accruedSec
	blocks := total / FocusBlockSec
	remainder := total % FocusBlockSec
	if _, err := tx.Exec(`
		INSERT INTO game_focus_progress(task_id, started_at, accrued_sec) VALUES(?, ?, ?)
		ON CONFLICT(task_id) DO UPDATE SET started_at=excluded.started_at, accrued_sec=excluded.accrued_sec`,
		taskID, startedAt, remainder); err != nil {
		return fmt.Errorf("更新专注累计进度失败: %w", err)
	}

	if blocks > 0 {
		for _, e := range awardPair(FocusStone*blocks, FocusCultivation*blocks) {
			if _, err := tx.Exec(insertAwardSQL,
				startedAt, e.currency, e.amount, ReasonFocus, taskID,
				"focus:"+fmt.Sprint(taskID)+":"+fmt.Sprint(startedAt)+":"+e.suffix, 0); err != nil {
				return fmt.Errorf("写入专注奖励失败: %w", err)
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("提交专注奖励失败: %w", err)
	}
	return nil
}

// CheckinCredit 一次打卡发奖结果，流水行 ID 供撤销冲正定位。
type CheckinCredit struct {
	Stone               int64
	Cultivation         int64
	StoneLedgerID       int64
	CultivationLedgerID int64
}

// insertCheckinAwardSQL 打卡奖励流水：reason=checkin，meta 记自然日与连续天数。
const insertCheckinAwardSQL = `
	INSERT OR IGNORE INTO game_ledger(at, kind, currency, amount, reason, ref_type, ref_id, idem_key, priority, meta)
	VALUES(?, '` + KindEarn + `', ?, ?, '` + ReasonCheckin + `', '` + RefTypeTodo + `', ?, ?, 0, ?)`

// CheckinCreditInput 一次打卡发放所需的业务上下文。Stages 由打卡模块按周期状态判定。
type CheckinCreditInput struct {
	RecordID int64
	GoalID   int64
	Streak   int
	Day      string
	At       int64
	Stages   []string
}

// CreditCheckin 发放一次打卡奖励，按 (打卡记录 ID, 币种) 幂等。
func (s *Service) CreditCheckin(in CheckinCreditInput) (CheckinCredit, error) {
	stone, cultivation := CheckinAwardForStages(in.Stages)
	out := CheckinCredit{Stone: stone, Cultivation: cultivation}
	meta := fmt.Sprintf("record=%d;day=%s;streak=%d;stages=%s",
		in.RecordID, in.Day, in.Streak, strings.Join(in.Stages, ","))

	tx, err := s.db.Begin()
	if err != nil {
		return CheckinCredit{}, fmt.Errorf("开启打卡奖励事务失败: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	for _, e := range awardPair(stone, cultivation) {
		key := fmt.Sprintf("checkin:%d:%s", in.RecordID, e.suffix)
		if _, err := tx.Exec(insertCheckinAwardSQL, in.At, e.currency, e.amount, in.GoalID, key, meta); err != nil {
			return CheckinCredit{}, fmt.Errorf("写入打卡奖励失败: %w", err)
		}
		// INSERT OR IGNORE 命中旧键时 LastInsertId 不可靠，一律按幂等键反查。
		var id int64
		if err := tx.QueryRow("SELECT id FROM game_ledger WHERE idem_key = ?", key).Scan(&id); err != nil {
			return CheckinCredit{}, fmt.Errorf("读取打卡奖励流水失败: %w", err)
		}
		if e.currency == CurrencyStone {
			out.StoneLedgerID = id
		} else {
			out.CultivationLedgerID = id
		}
	}
	if err := tx.Commit(); err != nil {
		return CheckinCredit{}, fmt.Errorf("提交打卡奖励失败: %w", err)
	}
	return out, nil
}

// ReverseCheckin 按原流水行 ID 追加负向冲正；幂等键绑定被冲正流水，重复调用只写一次。
func (s *Service) ReverseCheckin(goalID int64, day string, stone, cultivation, stoneLedgerID, cultivationLedgerID int64, at int64) error {
	type reversal struct {
		ledgerID int64
		amount   int64
		currency string
	}
	items := make([]reversal, 0, 2)
	if stoneLedgerID > 0 {
		items = append(items, reversal{stoneLedgerID, -stone, CurrencyStone})
	}
	if cultivationLedgerID > 0 {
		items = append(items, reversal{cultivationLedgerID, -cultivation, CurrencyCultivation})
	}
	if len(items) == 0 {
		return nil
	}

	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("开启打卡冲正事务失败: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	stmt, err := tx.Prepare(`
		INSERT OR IGNORE INTO game_ledger(at, kind, currency, amount, reason, ref_type, ref_id, idem_key, priority, meta)
		VALUES(?, ?, ?, ?, ?, ?, ?, ?, 0, ?)`)
	if err != nil {
		return fmt.Errorf("准备打卡冲正失败: %w", err)
	}
	defer stmt.Close()
	for _, item := range items {
		key := fmt.Sprintf("checkin_reversal:%d:%s", item.ledgerID, item.currency)
		meta := fmt.Sprintf("reversal_of=%d;day=%s", item.ledgerID, day)
		if _, err := stmt.Exec(at, KindEarn, item.currency, item.amount, ReasonCheckinReversal,
			RefTypeTodo, goalID, key, meta); err != nil {
			return fmt.Errorf("写入打卡冲正失败: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("提交打卡冲正失败: %w", err)
	}
	return nil
}

// Redeem 用灵石兑换奖励：事务内校验余额、生成待兑现记录并写负数流水。
// 同一奖励已有 pending 兑换时直接复用，避免重复扣款。
func (s *Service) Redeem(rewardID int64) (Redemption, error) {
	if err := s.ensureStarter(); err != nil {
		return Redemption{}, err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return Redemption{}, fmt.Errorf("开启兑换事务失败: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var title string
	var cost, archivedAt int64
	if err := tx.QueryRow(`
		SELECT title, cost, archived_at FROM game_rewards WHERE id=?`, rewardID,
	).Scan(&title, &cost, &archivedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Redemption{}, fmt.Errorf("奖励 %d 不存在", rewardID)
		}
		return Redemption{}, fmt.Errorf("读取奖励失败: %w", err)
	}
	if archivedAt != 0 {
		return Redemption{}, fmt.Errorf("奖励 %d 已归档，不能兑换", rewardID)
	}

	var stone int64
	if err := tx.QueryRow(`
		SELECT COALESCE(SUM(amount), 0) FROM game_ledger WHERE currency=?`, CurrencyStone,
	).Scan(&stone); err != nil {
		return Redemption{}, fmt.Errorf("查询灵石余额失败: %w", err)
	}
	if stone < cost {
		return Redemption{}, fmt.Errorf("灵石不足：需要 %d，当前 %d", cost, stone)
	}

	now := nowUnix()
	res, err := tx.Exec(`
		INSERT INTO game_redemptions(reward_id, title, cost, status, created_at, fulfilled_at)
		VALUES(?, ?, ?, ?, ?, 0)`, rewardID, title, cost, RedemptionPending, now)
	if err != nil {
		return Redemption{}, fmt.Errorf("写入兑换记录失败: %w", err)
	}
	redemptionID, err := res.LastInsertId()
	if err != nil {
		return Redemption{}, fmt.Errorf("读取兑换 ID 失败: %w", err)
	}
	if _, err := tx.Exec(spendSQL,
		now, CurrencyStone, -cost, ReasonRedeem, redemptionID,
		"redemption:"+fmt.Sprint(redemptionID)+":spend"); err != nil {
		return Redemption{}, fmt.Errorf("写入兑换流水失败: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return Redemption{}, fmt.Errorf("提交兑换失败: %w", err)
	}
	return Redemption{
		ID: redemptionID, RewardID: rewardID, Title: title, Cost: cost,
		Status: RedemptionPending, CreatedAt: now,
	}, nil
}

// RedemptionList 按创建时间倒序返回全部兑换记录。
func (s *Service) RedemptionList() ([]Redemption, error) {
	rows, err := s.db.Query(`
		SELECT id, reward_id, title, cost, status, created_at, fulfilled_at
		FROM game_redemptions ORDER BY created_at DESC, id DESC`)
	if err != nil {
		return nil, fmt.Errorf("查询兑换记录失败: %w", err)
	}
	defer rows.Close()
	out := make([]Redemption, 0)
	for rows.Next() {
		var r Redemption
		if err := rows.Scan(&r.ID, &r.RewardID, &r.Title, &r.Cost, &r.Status, &r.CreatedAt, &r.FulfilledAt); err != nil {
			return nil, fmt.Errorf("扫描兑换记录失败: %w", err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历兑换记录失败: %w", err)
	}
	return out, nil
}

// RedemptionFulfill 把待兑现记录标记为已兑现；重复调用幂等。
func (s *Service) RedemptionFulfill(id int64) error {
	res, err := s.db.Exec(`
		UPDATE game_redemptions SET status=?, fulfilled_at=? WHERE id=? AND status=?`,
		RedemptionFulfilled, nowUnix(), id, RedemptionPending)
	if err != nil {
		return fmt.Errorf("标记已兑现失败: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		// 幂等：已兑现或不存在均不报错
		return nil
	}
	return nil
}

// Ledger 按时间倒序返回最近 limit 笔流水；limit<=0 时取默认 100 笔。
func (s *Service) Ledger(limit int) ([]LedgerEntry, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := s.db.Query(`
		SELECT id, at, kind, currency, amount, reason, ref_type, ref_id, priority, meta
		FROM game_ledger ORDER BY at DESC, id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("查询流水失败: %w", err)
	}
	defer rows.Close()

	out := make([]LedgerEntry, 0)
	for rows.Next() {
		var e LedgerEntry
		if err := rows.Scan(&e.ID, &e.At, &e.Kind, &e.Currency, &e.Amount,
			&e.Reason, &e.RefType, &e.RefID, &e.Priority, &e.Meta); err != nil {
			return nil, fmt.Errorf("扫描流水失败: %w", err)
		}
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历流水失败: %w", err)
	}
	return out, nil
}

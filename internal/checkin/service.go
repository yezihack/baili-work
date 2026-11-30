package checkin

import (
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

var (
	// ErrGoalNotFound 打卡目标不存在。
	ErrGoalNotFound = errors.New("打卡目标不存在")
	// ErrGoalArchived 目标已归档，不能继续打卡。
	ErrGoalArchived = errors.New("打卡目标已归档")
	// ErrDuplicate 同一目标同一自然日已有打卡记录。
	ErrDuplicate = errors.New("该自然日已经打卡")
	// ErrOutOfRange 打卡日期不在时限内或晚于今天。
	ErrOutOfRange = errors.New("打卡日期不在当前时限内")
)

// schemaSQL 独立落两张表，与 todos 没有任何外键或字段耦合。
const schemaSQL = `
CREATE TABLE IF NOT EXISTS checkin_goals (
  id            INTEGER PRIMARY KEY AUTOINCREMENT,
  title         TEXT    NOT NULL,
  duration_days INTEGER NOT NULL,
  start_day     TEXT    NOT NULL,
  end_day       TEXT    NOT NULL,
  created_at    INTEGER NOT NULL,
  archived_at   INTEGER NOT NULL DEFAULT 0,
  renew_count   INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS checkin_records (
  id                    INTEGER PRIMARY KEY AUTOINCREMENT,
  goal_id               INTEGER NOT NULL,
  day                   TEXT    NOT NULL,
  day_start             INTEGER NOT NULL,
  at                    INTEGER NOT NULL,
  backfill              INTEGER NOT NULL DEFAULT 0,
  streak                INTEGER NOT NULL DEFAULT 1,
  stone                 INTEGER NOT NULL DEFAULT 0,
  cultivation           INTEGER NOT NULL DEFAULT 0,
  stone_ledger_id       INTEGER NOT NULL DEFAULT 0,
  cultivation_ledger_id INTEGER NOT NULL DEFAULT 0,
  UNIQUE(goal_id, day)
);
CREATE TABLE IF NOT EXISTS checkin_goal_progress (
  goal_id              INTEGER PRIMARY KEY,
  streak3_record_id    INTEGER NOT NULL DEFAULT 0,
  milestone_record_id  INTEGER NOT NULL DEFAULT 0,
  completion_record_id INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_checkin_records_day ON checkin_records(day);
CREATE INDEX IF NOT EXISTS idx_checkin_records_goal ON checkin_records(goal_id);
`

// Service 封装打卡目标的 SQLite 读写。复用工作台库共享连接，不接管生命周期。
type Service struct {
	db   *sql.DB
	mu   sync.Mutex
	sink AwardSink
}

// goalProgress 一个打卡目标当前周期的阶段达成状态。
// 记录 ID 表示由哪次打卡触发；legacyAwardedRecordID 表示升级前已达成但不补发。
type goalProgress struct {
	Streak3    int64
	Milestone  int64
	Completion int64
}

// NewWithDB 幂等建表并返回打卡服务。
func NewWithDB(db *sql.DB) (*Service, error) {
	if db == nil {
		return nil, errors.New("共享数据库连接不能为空")
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("连接工作台库失败: %w", err)
	}
	if _, err := db.Exec(schemaSQL); err != nil {
		return nil, fmt.Errorf("初始化打卡表失败: %w", err)
	}
	// 兼容旧库：续期次数列不存在时补上，已有则忽略 duplicate column 错误。
	// 存量目标按 0 次计，历史续期无法追溯，不影响后续累计。
	if _, err := db.Exec("ALTER TABLE checkin_goals ADD COLUMN renew_count INTEGER NOT NULL DEFAULT 0"); err != nil {
		if !strings.Contains(err.Error(), "duplicate column") {
			return nil, fmt.Errorf("迁移打卡续期次数失败: %w", err)
		}
	}
	s := &Service{db: db}
	if err := s.seedGoalProgress(); err != nil {
		return nil, err
	}
	return s, nil
}

// SetAwardSink 注入记账器；nil 时只记历史不发奖（测试可用）。
func (s *Service) SetAwardSink(sink AwardSink) { s.sink = sink }

// seedGoalProgress 按升级前已有记录初始化阶段状态：已达成标 -1（不补发），未达成为 0。
func (s *Service) seedGoalProgress() error {
	rows, err := s.db.Query("SELECT id FROM checkin_goals")
	if err != nil {
		return fmt.Errorf("读取打卡目标失败: %w", err)
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return fmt.Errorf("扫描打卡目标失败: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return fmt.Errorf("遍历打卡目标失败: %w", err)
	}
	rows.Close()

	legacyFlag := func(ok bool) int64 {
		if ok {
			return legacyAwardedRecordID
		}
		return 0
	}
	for _, id := range ids {
		g, err := s.goal(id)
		if err != nil {
			return err
		}
		days, err := s.daysOf(id)
		if err != nil {
			return err
		}
		_, best := streaks(days, g.EndDay)
		milestone := best >= 7
		half := (g.DurationDays + 1) / 2
		if !milestone {
			for day := range days {
				if goalDayIndex(g, day) >= half {
					milestone = true
					break
				}
			}
		}
		if _, err := s.db.Exec(`
			INSERT OR IGNORE INTO checkin_goal_progress
				(goal_id, streak3_record_id, milestone_record_id, completion_record_id)
			VALUES(?, ?, ?, ?)`,
			id, legacyFlag(best >= 3), legacyFlag(milestone), legacyFlag(allDaysCovered(g, days))); err != nil {
			return fmt.Errorf("初始化打卡阶段状态失败: %w", err)
		}
	}
	return nil
}

func (s *Service) progress(goalID int64) (goalProgress, error) {
	var p goalProgress
	err := s.db.QueryRow(`
		SELECT streak3_record_id, milestone_record_id, completion_record_id
		FROM checkin_goal_progress WHERE goal_id = ?`, goalID).Scan(&p.Streak3, &p.Milestone, &p.Completion)
	if errors.Is(err, sql.ErrNoRows) {
		return goalProgress{}, nil
	}
	if err != nil {
		return goalProgress{}, fmt.Errorf("读取打卡阶段状态失败: %w", err)
	}
	return p, nil
}

func (s *Service) saveProgress(goalID int64, p goalProgress) error {
	_, err := s.db.Exec(`
		INSERT INTO checkin_goal_progress
			(goal_id, streak3_record_id, milestone_record_id, completion_record_id)
		VALUES(?, ?, ?, ?)
		ON CONFLICT(goal_id) DO UPDATE SET
			streak3_record_id = excluded.streak3_record_id,
			milestone_record_id = excluded.milestone_record_id,
			completion_record_id = excluded.completion_record_id`,
		goalID, p.Streak3, p.Milestone, p.Completion)
	if err != nil {
		return fmt.Errorf("保存打卡阶段状态失败: %w", err)
	}
	return nil
}

func (s *Service) resetProgressForRecord(goalID, recordID int64) error {
	_, err := s.db.Exec(`
		UPDATE checkin_goal_progress SET
			streak3_record_id = CASE WHEN streak3_record_id = ? THEN 0 ELSE streak3_record_id END,
			milestone_record_id = CASE WHEN milestone_record_id = ? THEN 0 ELSE milestone_record_id END,
			completion_record_id = CASE WHEN completion_record_id = ? THEN 0 ELSE completion_record_id END
		WHERE goal_id = ?`, recordID, recordID, recordID, goalID)
	if err != nil {
		return fmt.Errorf("重置打卡阶段状态失败: %w", err)
	}
	return nil
}

func goalDayIndex(g Goal, day string) int {
	start, errStart := parseDay(g.StartDay)
	target, errTarget := parseDay(day)
	if errStart != nil || errTarget != nil {
		return 0
	}
	return int(target.Sub(start).Hours()/24) + 1
}

func allDaysCovered(g Goal, days map[string]bool) bool {
	start, errStart := parseDay(g.StartDay)
	end, errEnd := parseDay(g.EndDay)
	if errStart != nil || errEnd != nil || len(days) == 0 {
		return false
	}
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		if !days[d.Format(dateLayout)] {
			return false
		}
	}
	return true
}

// Add 新建一个打卡目标。时限按自然日计，支持自定义（1..3650 天）。
func (s *Service) Add(title string, durationDays int) (Goal, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Goal{}, errors.New("打卡名称不能为空")
	}
	if len([]rune(title)) > 80 {
		title = string([]rune(title)[:80])
	}
	if durationDays < MinDurationDays {
		durationDays = MinDurationDays
	}
	if durationDays > MaxDurationDays {
		durationDays = MaxDurationDays
	}
	now := time.Now()
	start := startOfDay(now, time.Local)
	goal := Goal{
		Title:        title,
		DurationDays: durationDays,
		StartDay:     start.Format(dateLayout),
		EndDay:       start.AddDate(0, 0, durationDays-1).Format(dateLayout),
		CreatedAt:    now.Unix(),
	}
	res, err := s.db.Exec(`
		INSERT INTO checkin_goals(title, duration_days, start_day, end_day, created_at, archived_at, renew_count)
		VALUES(?, ?, ?, ?, ?, 0, 0)`,
		goal.Title, goal.DurationDays, goal.StartDay, goal.EndDay, goal.CreatedAt)
	if err != nil {
		return Goal{}, fmt.Errorf("写入打卡目标失败: %w", err)
	}
	goal.ID, err = res.LastInsertId()
	if err != nil {
		return Goal{}, fmt.Errorf("读取打卡目标 ID 失败: %w", err)
	}
	return goal, nil
}

// List 返回打卡目标及其卡片状态。includeArchived=false 时过滤已归档目标。
func (s *Service) List(includeArchived bool) ([]GoalDetail, error) {
	q := `SELECT id, title, duration_days, start_day, end_day, created_at, archived_at, renew_count FROM checkin_goals`
	if !includeArchived {
		q += " WHERE archived_at = 0"
	}
	q += " ORDER BY archived_at, id DESC"
	rows, err := s.db.Query(q)
	if err != nil {
		return nil, fmt.Errorf("查询打卡目标失败: %w", err)
	}
	var goals []Goal
	for rows.Next() {
		var g Goal
		if err := rows.Scan(&g.ID, &g.Title, &g.DurationDays, &g.StartDay, &g.EndDay, &g.CreatedAt, &g.ArchivedAt, &g.RenewCount); err != nil {
			rows.Close()
			return nil, fmt.Errorf("读取打卡目标失败: %w", err)
		}
		goals = append(goals, g)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("遍历打卡目标失败: %w", err)
	}
	rows.Close()

	byGoal, err := s.allRecords()
	if err != nil {
		return nil, err
	}
	out := make([]GoalDetail, 0, len(goals))
	for _, g := range goals {
		out = append(out, buildDetail(g, byGoal[g.ID]))
	}
	return out, nil
}

// Detail 返回单个目标的完整状态。
func (s *Service) Detail(goalID int64) (GoalDetail, error) {
	g, err := s.goal(goalID)
	if err != nil {
		return GoalDetail{}, err
	}
	recs, err := s.recordsOf(goalID)
	if err != nil {
		return GoalDetail{}, err
	}
	return buildDetail(g, recs), nil
}

// Renew 以今天为起点续期，时限长度不变；历史打卡保留，可继续累计连续天数。
// 每次续期把目标累计次数 +1；该计数不受游戏重置影响。
func (s *Service) Renew(goalID int64) error {
	g, err := s.goal(goalID)
	if err != nil {
		return err
	}
	start := startOfDay(time.Now(), time.Local)
	end := start.AddDate(0, 0, g.DurationDays-1)
	_, err = s.db.Exec(`
		UPDATE checkin_goals SET start_day = ?, end_day = ?, archived_at = 0, renew_count = renew_count + 1 WHERE id = ?`,
		start.Format(dateLayout), end.Format(dateLayout), goalID)
	if err != nil {
		return fmt.Errorf("续期打卡目标失败: %w", err)
	}
	if _, err := s.db.Exec("DELETE FROM checkin_goal_progress WHERE goal_id = ?", goalID); err != nil {
		return fmt.Errorf("重置打卡阶段状态失败: %w", err)
	}
	return nil
}

// Archive 归档目标：不再出现在默认列表，历史与热力图保留，可撤销归档。
func (s *Service) Archive(goalID int64) error {
	if _, err := s.goal(goalID); err != nil {
		return err
	}
	_, err := s.db.Exec("UPDATE checkin_goals SET archived_at = ? WHERE id = ?", time.Now().Unix(), goalID)
	if err != nil {
		return fmt.Errorf("归档打卡目标失败: %w", err)
	}
	return nil
}

// Unarchive 恢复已归档目标。
func (s *Service) Unarchive(goalID int64) error {
	if _, err := s.goal(goalID); err != nil {
		return err
	}
	_, err := s.db.Exec("UPDATE checkin_goals SET archived_at = 0 WHERE id = ?", goalID)
	if err != nil {
		return fmt.Errorf("恢复打卡目标失败: %w", err)
	}
	return nil
}

// Checkin 在 day（YYYY-MM-DD，空串为今天）打卡；不允许提前打卡或超出时限。
func (s *Service) Checkin(goalID int64, day string) (Record, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	g, err := s.goal(goalID)
	if err != nil {
		return Record{}, err
	}
	if g.Archived() {
		return Record{}, ErrGoalArchived
	}
	target, err := parseDay(day)
	if err != nil {
		return Record{}, err
	}
	day = target.Format(dateLayout)
	today := time.Now().Format(dateLayout)
	if day > today || day < g.StartDay || day > g.EndDay {
		return Record{}, ErrOutOfRange
	}
	var exists int
	if err := s.db.QueryRow("SELECT 1 FROM checkin_records WHERE goal_id = ? AND day = ?", goalID, day).Scan(&exists); err == nil {
		return Record{}, ErrDuplicate
	} else if err != sql.ErrNoRows {
		return Record{}, fmt.Errorf("查询打卡记录失败: %w", err)
	}

	days, err := s.daysOf(goalID)
	if err != nil {
		return Record{}, err
	}
	// 目标自然日尚未落库，先数它前一天的连续段再加 1。
	streak := streakEndingAt(days, shiftDay(day, -1)) + 1
	days[day] = true
	before, err := s.progress(goalID)
	if err != nil {
		return Record{}, err
	}
	after := before
	stages := []string{StageBase}
	if before.Streak3 == 0 && streak >= 3 {
		stages = append(stages, StageStreak3)
		after.Streak3 = 0 // 落库前填记录 ID
	}
	if before.Milestone == 0 && (streak >= 7 || goalDayIndex(g, day) >= (g.DurationDays+1)/2) {
		stages = append(stages, StageMilestone)
		after.Milestone = 0
	}
	if before.Completion == 0 && allDaysCovered(g, days) {
		stages = append(stages, StageCompletion)
		after.Completion = 0
	}
	at := time.Now().Unix()

	record := Record{GoalID: goalID, Day: day, At: at, Backfill: day < today, Streak: streak}
	res, err := s.db.Exec(`
		INSERT INTO checkin_records(goal_id, day, day_start, at, backfill, streak)
		VALUES(?, ?, ?, ?, ?, ?)`,
		goalID, day, target.Unix(), at, boolToInt(record.Backfill), streak)
	if err != nil {
		return Record{}, fmt.Errorf("写入打卡记录失败: %w", err)
	}
	record.ID, err = res.LastInsertId()
	if err != nil {
		return Record{}, fmt.Errorf("读取打卡记录 ID 失败: %w", err)
	}
	if len(stages) > 1 {
		if streak >= 3 && before.Streak3 == 0 {
			after.Streak3 = record.ID
		}
		if (streak >= 7 || goalDayIndex(g, day) >= (g.DurationDays+1)/2) && before.Milestone == 0 {
			after.Milestone = record.ID
		}
		if allDaysCovered(g, days) && before.Completion == 0 {
			after.Completion = record.ID
		}
	}

	if s.sink != nil {
		credit, err := s.sink.Credit(AwardContext{
			RecordID: record.ID, GoalID: goalID, Streak: streak, Day: day, At: at, Stages: stages,
		})
		if err != nil {
			_, _ = s.db.Exec("DELETE FROM checkin_records WHERE id = ?", record.ID)
			return Record{}, err
		}
		record.Stone, record.Cultivation = credit.Stone, credit.Cultivation
		record.StoneLedgerID, record.CultivationLedgerID = credit.StoneLedgerID, credit.CultivationLedgerID
		if _, err := s.db.Exec(`
			UPDATE checkin_records SET stone = ?, cultivation = ?, stone_ledger_id = ?, cultivation_ledger_id = ?
			WHERE id = ?`, record.Stone, record.Cultivation, record.StoneLedgerID, record.CultivationLedgerID, record.ID); err != nil {
			return Record{}, fmt.Errorf("回写打卡奖励失败: %w", err)
		}
		if len(stages) > 1 {
			if err := s.saveProgress(goalID, after); err != nil {
				_ = s.sink.Reverse(record, time.Now().Unix())
				_, _ = s.db.Exec("DELETE FROM checkin_records WHERE id = ?", record.ID)
				return Record{}, err
			}
		}
	}
	return record, nil
}

// Undo 撤销一次打卡：先冲正，再删记录。撤销后同一天可重新打卡并拿到新流水。
func (s *Service) Undo(recordID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	r, err := s.record(recordID)
	if err != nil {
		return err
	}
	if s.sink != nil && (r.StoneLedgerID > 0 || r.CultivationLedgerID > 0) {
		if err := s.sink.Reverse(r, time.Now().Unix()); err != nil {
			return err
		}
	}
	if err := s.resetProgressForRecord(r.GoalID, recordID); err != nil {
		return err
	}
	if _, err := s.db.Exec("DELETE FROM checkin_records WHERE id = ?", recordID); err != nil {
		return fmt.Errorf("删除打卡记录失败: %w", err)
	}
	return nil
}

// Heatmap 聚合所有打卡目标的年度贡献次数，与 GitHub 贡献图形态一致。
func (s *Service) Heatmap() (Heatmap, error) {
	start, end := heatWindow(time.Now())
	rows, err := s.db.Query(`
		SELECT day, COUNT(*) FROM checkin_records WHERE day >= ? AND day <= ? GROUP BY day`,
		start.Format(dateLayout), end.Format(dateLayout))
	if err != nil {
		return Heatmap{}, fmt.Errorf("查询打卡热力图失败: %w", err)
	}
	defer rows.Close()
	counts := make(map[string]int)
	total := 0
	for rows.Next() {
		var day string
		var count int
		if err := rows.Scan(&day, &count); err != nil {
			return Heatmap{}, fmt.Errorf("读取打卡热力图失败: %w", err)
		}
		counts[day] = count
		total += count
	}
	if err := rows.Err(); err != nil {
		return Heatmap{}, fmt.Errorf("遍历打卡热力图失败: %w", err)
	}
	cells := make([]HeatCell, 0, 371)
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		key := d.Format(dateLayout)
		cells = append(cells, HeatCell{Date: key, Count: counts[key]})
	}
	return Heatmap{
		Heatmap:   cells,
		HeatStart: start.Format(dateLayout),
		HeatEnd:   end.Format(dateLayout),
		Total:     total,
	}, nil
}

// ClearHistoryTx 由 game.Reset 在同一事务调用：清空打卡记录，并把所有目标的起点挪到今天。
func (s *Service) ClearHistoryTx(tx *sql.Tx) error {
	if _, err := tx.Exec("DELETE FROM checkin_records"); err != nil {
		return fmt.Errorf("清空打卡历史失败: %w", err)
	}
	if _, err := tx.Exec("DELETE FROM checkin_goal_progress"); err != nil {
		return fmt.Errorf("清空打卡阶段状态失败: %w", err)
	}
	today := startOfDay(time.Now(), time.Local)
	rows, err := tx.Query("SELECT id, duration_days FROM checkin_goals")
	if err != nil {
		return fmt.Errorf("读取打卡目标失败: %w", err)
	}
	type renewal struct {
		id   int64
		days int
	}
	var renewals []renewal
	for rows.Next() {
		var r renewal
		if err := rows.Scan(&r.id, &r.days); err != nil {
			rows.Close()
			return fmt.Errorf("扫描打卡目标失败: %w", err)
		}
		renewals = append(renewals, r)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return fmt.Errorf("遍历打卡目标失败: %w", err)
	}
	rows.Close()
	for _, r := range renewals {
		end := today.AddDate(0, 0, r.days-1).Format(dateLayout)
		if _, err := tx.Exec("UPDATE checkin_goals SET start_day = ?, end_day = ? WHERE id = ?",
			today.Format(dateLayout), end, r.id); err != nil {
			return fmt.Errorf("重置打卡起点失败: %w", err)
		}
	}
	return nil
}

func (s *Service) goal(id int64) (Goal, error) {
	var g Goal
	err := s.db.QueryRow(`
		SELECT id, title, duration_days, start_day, end_day, created_at, archived_at, renew_count
		FROM checkin_goals WHERE id = ?`, id).Scan(
		&g.ID, &g.Title, &g.DurationDays, &g.StartDay, &g.EndDay, &g.CreatedAt, &g.ArchivedAt, &g.RenewCount)
	if errors.Is(err, sql.ErrNoRows) {
		return Goal{}, ErrGoalNotFound
	}
	if err != nil {
		return Goal{}, fmt.Errorf("读取打卡目标失败: %w", err)
	}
	return g, nil
}

func (s *Service) record(id int64) (Record, error) {
	var r Record
	var backfill int
	err := s.db.QueryRow(`
		SELECT id, goal_id, day, at, backfill, streak, stone, cultivation, stone_ledger_id, cultivation_ledger_id
		FROM checkin_records WHERE id = ?`, id).Scan(
		&r.ID, &r.GoalID, &r.Day, &r.At, &backfill, &r.Streak,
		&r.Stone, &r.Cultivation, &r.StoneLedgerID, &r.CultivationLedgerID)
	if errors.Is(err, sql.ErrNoRows) {
		return Record{}, fmt.Errorf("打卡记录 %d 不存在", id)
	}
	if err != nil {
		return Record{}, fmt.Errorf("读取打卡记录失败: %w", err)
	}
	r.Backfill = backfill != 0
	return r, nil
}

func (s *Service) allRecords() (map[int64][]Record, error) {
	rows, err := s.db.Query(`
		SELECT id, goal_id, day, at, backfill, streak, stone, cultivation, stone_ledger_id, cultivation_ledger_id
		FROM checkin_records ORDER BY day DESC, id DESC`)
	if err != nil {
		return nil, fmt.Errorf("查询打卡历史失败: %w", err)
	}
	defer rows.Close()
	out := make(map[int64][]Record)
	for rows.Next() {
		r, err := scanRecord(rows)
		if err != nil {
			return nil, err
		}
		out[r.GoalID] = append(out[r.GoalID], r)
	}
	return out, rows.Err()
}

func (s *Service) recordsOf(goalID int64) ([]Record, error) {
	rows, err := s.db.Query(`
		SELECT id, goal_id, day, at, backfill, streak, stone, cultivation, stone_ledger_id, cultivation_ledger_id
		FROM checkin_records WHERE goal_id = ? ORDER BY day DESC, id DESC LIMIT 60`, goalID)
	if err != nil {
		return nil, fmt.Errorf("查询打卡历史失败: %w", err)
	}
	defer rows.Close()
	var out []Record
	for rows.Next() {
		r, err := scanRecord(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

type rowScanner interface{ Scan(dest ...any) error }

func scanRecord(rows rowScanner) (Record, error) {
	var r Record
	var backfill int
	if err := rows.Scan(&r.ID, &r.GoalID, &r.Day, &r.At, &backfill, &r.Streak,
		&r.Stone, &r.Cultivation, &r.StoneLedgerID, &r.CultivationLedgerID); err != nil {
		return Record{}, fmt.Errorf("读取打卡记录失败: %w", err)
	}
	r.Backfill = backfill != 0
	return r, nil
}

func (s *Service) daysOf(goalID int64) (map[string]bool, error) {
	rows, err := s.db.Query("SELECT day FROM checkin_records WHERE goal_id = ?", goalID)
	if err != nil {
		return nil, fmt.Errorf("读取打卡日期失败: %w", err)
	}
	defer rows.Close()
	days := make(map[string]bool)
	for rows.Next() {
		var day string
		if err := rows.Scan(&day); err != nil {
			return nil, fmt.Errorf("扫描打卡日期失败: %w", err)
		}
		days[day] = true
	}
	return days, rows.Err()
}

func buildDetail(g Goal, records []Record) GoalDetail {
	if records == nil {
		records = []Record{}
	}
	today := startOfDay(time.Now(), time.Local)
	start, errStart := parseDay(g.StartDay)
	end, errEnd := parseDay(g.EndDay)
	remaining := 0
	elapsed := g.DurationDays
	if errStart == nil && errEnd == nil {
		for d := today; !d.After(end); d = d.AddDate(0, 0, 1) {
			remaining++
		}
		elapsed = 0
		for d := start; !d.After(today) && !d.After(end); d = d.AddDate(0, 0, 1) {
			elapsed++
		}
		if today.Before(start) {
			elapsed = 0
		}
	}
	progress := 0.0
	if g.DurationDays > 0 {
		progress = float64(elapsed) / float64(g.DurationDays)
	}
	if progress < 0 {
		progress = 0
	}
	if progress > 1 {
		progress = 1
	}

	days := make(map[string]bool, len(records))
	for _, r := range records {
		days[r.Day] = true
	}
	current, best := streaks(days, today.Format(dateLayout))
	out := GoalDetail{
		Goal:          g,
		Records:       records,
		CurrentStreak: current,
		BestStreak:    best,
		CheckedToday:  days[today.Format(dateLayout)],
		NextAward:     AwardPreview{Streak: current + 1},
		RemainingDays: remaining,
		ElapsedDays:   elapsed,
		Progress:      progress,
	}
	return out
}

func parseDay(day string) (time.Time, error) {
	if strings.TrimSpace(day) == "" {
		return startOfDay(time.Now(), time.Local), nil
	}
	t, err := time.ParseInLocation(dateLayout, day, time.Local)
	if err != nil || t.Format(dateLayout) != day {
		return time.Time{}, errors.New("日期格式应为 YYYY-MM-DD")
	}
	return t, nil
}

func shiftDay(day string, offset int) string {
	t, err := time.ParseInLocation(dateLayout, day, time.Local)
	if err != nil {
		return day
	}
	return t.AddDate(0, 0, offset).Format(dateLayout)
}

func streakEndingAt(days map[string]bool, end string) int {
	t, err := time.ParseInLocation(dateLayout, end, time.Local)
	if err != nil {
		return 0
	}
	count := 0
	for {
		if !days[t.Format(dateLayout)] {
			break
		}
		count++
		t = t.AddDate(0, 0, -1)
	}
	return count
}

func streaks(days map[string]bool, today string) (current, best int) {
	if len(days) == 0 {
		return 0, 0
	}
	keys := make([]string, 0, len(days))
	for k := range days {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	run := 0
	for i, k := range keys {
		if i > 0 && shiftDay(keys[i-1], 1) == k {
			run++
		} else {
			run = 1
		}
		if run > best {
			best = run
		}
	}
	cursor := today
	if !days[cursor] {
		cursor = shiftDay(today, -1)
	}
	return streakEndingAt(days, cursor), best
}

func heatWindow(now time.Time) (time.Time, time.Time) {
	today := startOfDay(now, time.Local)
	offset := (int(today.Weekday()) + 6) % 7
	monday := today.AddDate(0, 0, -offset)
	return monday.AddDate(0, 0, -7*52), monday.AddDate(0, 0, 6)
}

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

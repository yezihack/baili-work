package todo

import (
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

// 打卡是任务下独立的行为：一个任务可开启一个打卡周期，每个自然日最多打卡一次。
// 打卡与「完成任务」互不触发；连续打卡按自然日累计，补签可以回填缺失的一天。
//
// 奖励由 game 包发放，todo 只持有窄接口 CheckinAwardSink；撤销打卡时按原流水的
// 行 ID 追加负向冲正流水，不修改历史流水（见 docs/adr/0004-checkin.md）。
const (
	// CheckinPeriodUnlimited 表示打卡周期无时间限制。
	CheckinPeriodUnlimited = 0
	// maxCheckinPeriodDays 周期上限（十年），防止误填超大整数把日期运算推爆。
	maxCheckinPeriodDays = 3650
	checkinDateLayout    = "2006-01-02"
)

var (
	// ErrNoCheckinPlan 任务尚未开启打卡周期。
	ErrNoCheckinPlan = errors.New("请先为该任务开启打卡周期")
	// ErrCheckinDuplicate 同一任务同一自然日已有打卡记录。
	ErrCheckinDuplicate = errors.New("该自然日已经打卡")
	// ErrCheckinOutOfRange 打卡日期不在周期范围内或晚于今天。
	ErrCheckinOutOfRange = errors.New("打卡日期不在当前周期范围内")
)

// checkinSchemaSQL 与 todo_checkin_plans / todo_checkins 一起落在工作台库。
// 计划与历史分开存：Reset 只清历史、把计划起点挪到今天，保留用户配置。
const checkinSchemaSQL = `
CREATE TABLE IF NOT EXISTS todo_checkin_plans (
  task_id     INTEGER PRIMARY KEY,
  period_days INTEGER NOT NULL DEFAULT 0,
  start_day   TEXT    NOT NULL,
  created_at  INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS todo_checkins (
  id                     INTEGER PRIMARY KEY AUTOINCREMENT,
  task_id                INTEGER NOT NULL,
  day                    TEXT    NOT NULL,
  day_start              INTEGER NOT NULL,
  at                     INTEGER NOT NULL,
  backfill               INTEGER NOT NULL DEFAULT 0,
  streak                 INTEGER NOT NULL DEFAULT 1,
  stone                  INTEGER NOT NULL DEFAULT 0,
  cultivation            INTEGER NOT NULL DEFAULT 0,
  stone_ledger_id        INTEGER NOT NULL DEFAULT 0,
  cultivation_ledger_id  INTEGER NOT NULL DEFAULT 0,
  UNIQUE(task_id, day)
);
CREATE INDEX IF NOT EXISTS idx_todo_checkins_day ON todo_checkins(day);
CREATE INDEX IF NOT EXISTS idx_todo_checkins_task ON todo_checkins(task_id);
`

// CheckinPlan 单个任务的打卡周期。PeriodDays=0 表示无时间限制，EndDay 为空。
type CheckinPlan struct {
	TaskID     int64  `json:"taskId"`
	PeriodDays int    `json:"periodDays"`
	StartDay   string `json:"startDay"`
	EndDay     string `json:"endDay"`
	CreatedAt  int64  `json:"createdAt"`
}

// CheckinRecord 一个自然日的打卡记录。Stone / Cultivation 是当时实际发放量，
// 撤销时原样冲正；Streak 是打卡当天的连续天数快照，补签不回溯改写旧记录。
type CheckinRecord struct {
	ID                  int64  `json:"id"`
	TaskID              int64  `json:"taskId"`
	Day                 string `json:"day"`
	At                  int64  `json:"at"`
	Backfill            bool   `json:"backfill"`
	Streak              int    `json:"streak"`
	Stone               int64  `json:"stone"`
	Cultivation         int64  `json:"cultivation"`
	StoneLedgerID       int64  `json:"stoneLedgerId"`
	CultivationLedgerID int64  `json:"cultivationLedgerId"`
}

// CheckinCredit 一次打卡的记账结果，含两条流水的行 ID，供撤销时冲正定位。
type CheckinCredit struct {
	Stone               int64
	Cultivation         int64
	StoneLedgerID       int64
	CultivationLedgerID int64
}

// CheckinAwardPreview 下一次打卡预计可得的奖励。
type CheckinAwardPreview struct {
	Streak      int   `json:"streak"`
	Stone       int64 `json:"stone"`
	Cultivation int64 `json:"cultivation"`
}

// CheckinDetail 任务打卡卡片的完整状态。
type CheckinDetail struct {
	Plan          *CheckinPlan        `json:"plan"`
	Records       []CheckinRecord     `json:"records"`
	CurrentStreak int                 `json:"currentStreak"`
	BestStreak    int                 `json:"bestStreak"`
	CheckedToday  bool                `json:"checkedToday"`
	NextAward     CheckinAwardPreview `json:"nextAward"`
	// RemainingDays 为周期剩余天数；无时间限制时为 -1，已到期为 0。
	RemainingDays int `json:"remainingDays"`
}

// CheckinHeatmap 全部任务的打卡贡献热力图（近 53 周，按周对齐）。
type CheckinHeatmap struct {
	Heatmap   []HeatCell `json:"heatmap"`
	HeatStart string     `json:"heatStart"`
	HeatEnd   string     `json:"heatEnd"`
	Total     int        `json:"total"`
}

// CheckinAwardSink 把打卡事件翻译成灵石/修为流水。由 app 层装配，todo 不依赖 game。
type CheckinAwardSink interface {
	// PreviewCheckin 按优先级与连续天数给出本次奖励预告，不写库。
	PreviewCheckin(priority, streak int) (stone, cultivation int64)
	// CreditCheckin 发放一次打卡奖励，返回金额与对应流水行 ID。
	// recordID 是本条打卡记录的唯一 ID：撤销后重新打卡会拿到新 ID 与新流水，
	// 不会命中已被冲正过的旧幂等键。
	CreditCheckin(recordID, taskID int64, priority, streak int, day string, at int64) (CheckinCredit, error)
	// ReverseCheckin 按原流水行 ID 追加负向冲正流水；无流水的记录直接跳过。
	ReverseCheckin(record CheckinRecord, at int64) error
}

// initCheckinSchema 幂等建打卡表。挂在 todo.Service 初始化链路上。
func initCheckinSchema(db *sql.DB) error {
	if _, err := db.Exec(checkinSchemaSQL); err != nil {
		return fmt.Errorf("初始化打卡表失败: %w", err)
	}
	return nil
}

// SetCheckinAwardSink 注入打卡记账器；nil 时打卡只记录历史，不发奖（单测可用）。
func (s *Service) SetCheckinAwardSink(sink CheckinAwardSink) {
	s.checkinSink = sink
}

// SetCheckinPlan 开启或重置任务的打卡周期。periodDays<=0 表示无时间限制；
// 正数按自然日计，超过上限时夹紧。重新设置会把起点挪到今天，历史照常保留。
func (s *Service) SetCheckinPlan(taskID int64, periodDays int) error {
	if taskID <= 0 {
		return errors.New("任务 ID 无效")
	}
	if periodDays < 0 {
		periodDays = CheckinPeriodUnlimited
	}
	if periodDays > maxCheckinPeriodDays {
		periodDays = maxCheckinPeriodDays
	}
	if !s.taskExists(taskID) {
		return fmt.Errorf("任务 %d 不存在", taskID)
	}
	now := time.Now()
	_, err := s.db.Exec(`
		INSERT INTO todo_checkin_plans(task_id, period_days, start_day, created_at)
		VALUES(?, ?, ?, ?)
		ON CONFLICT(task_id) DO UPDATE SET
		  period_days=excluded.period_days,
		  start_day=excluded.start_day,
		  created_at=excluded.created_at`,
		taskID, periodDays, now.Format(checkinDateLayout), now.Unix())
	if err != nil {
		return fmt.Errorf("设置打卡周期失败: %w", err)
	}
	return nil
}

// ClearCheckinPlan 关闭任务的打卡周期，历史记录保留供热力图与流水追溯。
func (s *Service) ClearCheckinPlan(taskID int64) error {
	_, err := s.db.Exec("DELETE FROM todo_checkin_plans WHERE task_id = ?", taskID)
	if err != nil {
		return fmt.Errorf("关闭打卡周期失败: %w", err)
	}
	return nil
}

// Checkin 在指定自然日打卡；day 为空表示今天。只补过去、不允许预打未来的日期。
func (s *Service) Checkin(taskID int64, day string) (CheckinRecord, error) {
	s.checkinMu.Lock()
	defer s.checkinMu.Unlock()

	plan, err := s.checkinPlan(taskID)
	if err != nil {
		return CheckinRecord{}, err
	}
	if plan == nil {
		return CheckinRecord{}, ErrNoCheckinPlan
	}
	target, err := parseCheckinDay(day)
	if err != nil {
		return CheckinRecord{}, err
	}
	day = target.Format(checkinDateLayout)
	today := time.Now().Format(checkinDateLayout)
	if err := validateCheckinDay(plan, day, today); err != nil {
		return CheckinRecord{}, err
	}

	var exists int
	if err := s.db.QueryRow("SELECT 1 FROM todo_checkins WHERE task_id = ? AND day = ?", taskID, day).Scan(&exists); err == nil {
		return CheckinRecord{}, ErrCheckinDuplicate
	} else if err != sql.ErrNoRows {
		return CheckinRecord{}, fmt.Errorf("查询打卡记录失败: %w", err)
	}

	var priority int
	if err := s.db.QueryRow("SELECT priority FROM todos WHERE id = ?", taskID).Scan(&priority); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return CheckinRecord{}, fmt.Errorf("任务 %d 不存在", taskID)
		}
		return CheckinRecord{}, fmt.Errorf("读取任务优先级失败: %w", err)
	}

	days, err := s.checkinDays(taskID)
	if err != nil {
		return CheckinRecord{}, err
	}
	// 目标自然日还没落库，先数它前一天的连续段再加 1；
	// 补签填平缺口后，后续日期的连续数自然跟着增长。
	streak := streakEndingAt(days, shiftCheckinDay(day, -1)) + 1
	at := time.Now().Unix()

	// 先落一条零金额记录拿到稳定 ID，再用该 ID 作发奖幂等键；
	// 撤销后重新打卡会生成新 ID，不会命中旧流水上已冲正过的幂等键。
	record := CheckinRecord{
		TaskID:   taskID,
		Day:      day,
		At:       at,
		Backfill: day < today,
		Streak:   streak,
	}
	res, err := s.db.Exec(`
		INSERT INTO todo_checkins(task_id, day, day_start, at, backfill, streak)
		VALUES(?, ?, ?, ?, ?, ?)`,
		taskID, day, target.Unix(), at, boolToInt(record.Backfill), streak)
	if err != nil {
		return CheckinRecord{}, fmt.Errorf("写入打卡记录失败: %w", err)
	}
	record.ID, err = res.LastInsertId()
	if err != nil {
		return CheckinRecord{}, fmt.Errorf("读取打卡记录 ID 失败: %w", err)
	}

	if s.checkinSink != nil {
		credit, err := s.checkinSink.CreditCheckin(record.ID, taskID, priority, streak, day, at)
		if err != nil {
			// 记账失败不留半条记录，用户可稍后重试同一自然日。
			_, _ = s.db.Exec("DELETE FROM todo_checkins WHERE id = ?", record.ID)
			return CheckinRecord{}, err
		}
		record.Stone = credit.Stone
		record.Cultivation = credit.Cultivation
		record.StoneLedgerID = credit.StoneLedgerID
		record.CultivationLedgerID = credit.CultivationLedgerID
		if _, err := s.db.Exec(`
			UPDATE todo_checkins SET stone = ?, cultivation = ?, stone_ledger_id = ?, cultivation_ledger_id = ?
			WHERE id = ?`, record.Stone, record.Cultivation, record.StoneLedgerID, record.CultivationLedgerID, record.ID); err != nil {
			return CheckinRecord{}, fmt.Errorf("回写打卡奖励失败: %w", err)
		}
	}
	return record, nil
}

// UndoCheckin 撤销一次打卡：先按原流水冲正，再删除记录，两者都幂等。
func (s *Service) UndoCheckin(recordID int64) error {
	s.checkinMu.Lock()
	defer s.checkinMu.Unlock()

	var r CheckinRecord
	var backfill int
	err := s.db.QueryRow(`
		SELECT id, task_id, day, at, backfill, streak, stone, cultivation, stone_ledger_id, cultivation_ledger_id
		FROM todo_checkins WHERE id = ?`, recordID).Scan(
		&r.ID, &r.TaskID, &r.Day, &r.At, &backfill, &r.Streak,
		&r.Stone, &r.Cultivation, &r.StoneLedgerID, &r.CultivationLedgerID)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("打卡记录 %d 不存在", recordID)
	}
	if err != nil {
		return fmt.Errorf("查询打卡记录失败: %w", err)
	}
	r.Backfill = backfill != 0

	if s.checkinSink != nil && (r.StoneLedgerID > 0 || r.CultivationLedgerID > 0) {
		if err := s.checkinSink.ReverseCheckin(r, time.Now().Unix()); err != nil {
			return err
		}
	}
	if _, err := s.db.Exec("DELETE FROM todo_checkins WHERE id = ?", recordID); err != nil {
		return fmt.Errorf("删除打卡记录失败: %w", err)
	}
	return nil
}

// CheckinDetail 返回任务打卡卡片所需的全部状态。
func (s *Service) CheckinDetail(taskID int64) (CheckinDetail, error) {
	s.checkinMu.Lock()
	defer s.checkinMu.Unlock()

	plan, err := s.checkinPlan(taskID)
	if err != nil {
		return CheckinDetail{}, err
	}
	out := CheckinDetail{Plan: plan, Records: []CheckinRecord{}}
	if plan != nil {
		if plan.PeriodDays == CheckinPeriodUnlimited {
			out.RemainingDays = -1
		} else {
			end, _ := time.ParseInLocation(checkinDateLayout, plan.EndDay, time.Local)
			today := startOfDay(time.Now(), time.Local)
			remaining := 0
			for d := today; !d.After(end); d = d.AddDate(0, 0, 1) {
				remaining++
			}
			out.RemainingDays = remaining
		}
	}

	rows, err := s.db.Query(`
		SELECT id, task_id, day, at, backfill, streak, stone, cultivation, stone_ledger_id, cultivation_ledger_id
		FROM todo_checkins WHERE task_id = ? ORDER BY day DESC, id DESC LIMIT 60`, taskID)
	if err != nil {
		return CheckinDetail{}, fmt.Errorf("查询打卡历史失败: %w", err)
	}
	defer rows.Close()
	days := make(map[string]bool)
	for rows.Next() {
		var r CheckinRecord
		var backfill int
		if err := rows.Scan(&r.ID, &r.TaskID, &r.Day, &r.At, &backfill, &r.Streak,
			&r.Stone, &r.Cultivation, &r.StoneLedgerID, &r.CultivationLedgerID); err != nil {
			return CheckinDetail{}, fmt.Errorf("读取打卡记录失败: %w", err)
		}
		r.Backfill = backfill != 0
		out.Records = append(out.Records, r)
		days[r.Day] = true
	}
	if err := rows.Err(); err != nil {
		return CheckinDetail{}, fmt.Errorf("遍历打卡历史失败: %w", err)
	}

	today := time.Now().Format(checkinDateLayout)
	out.CheckedToday = days[today]
	out.CurrentStreak, out.BestStreak = checkinStreaks(days, today)
	out.NextAward.Streak = out.CurrentStreak + 1
	if s.checkinSink != nil {
		priority := PriorityMinor
		if err := s.db.QueryRow("SELECT priority FROM todos WHERE id = ?", taskID).Scan(&priority); err == nil {
			out.NextAward.Stone, out.NextAward.Cultivation = s.checkinSink.PreviewCheckin(priority, out.NextAward.Streak)
		}
	}
	return out, nil
}

// CheckinHeatmap 聚合全部任务的打卡次数，生成与 TODO 完成热力图同口径的年度格子。
func (s *Service) CheckinHeatmap() (CheckinHeatmap, error) {
	start, end := heatWindow(time.Now())
	rows, err := s.db.Query(`
		SELECT day, COUNT(*) FROM todo_checkins WHERE day >= ? AND day <= ? GROUP BY day`,
		start.Format(checkinDateLayout), end.Format(checkinDateLayout))
	if err != nil {
		return CheckinHeatmap{}, fmt.Errorf("查询打卡热力图失败: %w", err)
	}
	defer rows.Close()
	counts := make(map[string]int)
	total := 0
	for rows.Next() {
		var day string
		var count int
		if err := rows.Scan(&day, &count); err != nil {
			return CheckinHeatmap{}, fmt.Errorf("读取打卡热力图失败: %w", err)
		}
		counts[day] = count
		total += count
	}
	if err := rows.Err(); err != nil {
		return CheckinHeatmap{}, fmt.Errorf("遍历打卡热力图失败: %w", err)
	}

	heat := make([]HeatCell, 0, 372)
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		key := d.Format(checkinDateLayout)
		heat = append(heat, HeatCell{Date: key, Count: counts[key]})
	}
	return CheckinHeatmap{
		Heatmap:   heat,
		HeatStart: start.Format(checkinDateLayout),
		HeatEnd:   end.Format(checkinDateLayout),
		Total:     total,
	}, nil
}

// ClearCheckinsTx 由 game.Reset 在同一事务里调用：清空打卡历史并把计划起点挪到今天。
// 任务与打卡周期配置保留，重置后可以立刻开启新一轮连续打卡。
func (s *Service) ClearCheckinsTx(tx *sql.Tx) error {
	if _, err := tx.Exec("DELETE FROM todo_checkins"); err != nil {
		return fmt.Errorf("清空打卡历史失败: %w", err)
	}
	today := time.Now().Format(checkinDateLayout)
	if _, err := tx.Exec("UPDATE todo_checkin_plans SET start_day = ?", today); err != nil {
		return fmt.Errorf("重置打卡周期起点失败: %w", err)
	}
	return nil
}

// deleteCheckinsForTasksTx 删除任务子树对应的打卡计划与历史（Delete 的事务内调用）。
func deleteCheckinsForTasksTx(tx *sql.Tx, rootID int64) error {
	const cte = `WITH RECURSIVE sub(id) AS (
		VALUES(?) UNION ALL SELECT t.id FROM todos t JOIN sub ON t.parent_id = sub.id
	)`
	if _, err := tx.Exec(cte+" DELETE FROM todo_checkins WHERE task_id IN (SELECT id FROM sub)", rootID); err != nil {
		return fmt.Errorf("删除任务打卡历史失败: %w", err)
	}
	if _, err := tx.Exec(cte+" DELETE FROM todo_checkin_plans WHERE task_id IN (SELECT id FROM sub)", rootID); err != nil {
		return fmt.Errorf("删除任务打卡周期失败: %w", err)
	}
	return nil
}

func (s *Service) taskExists(id int64) bool {
	var one int
	return s.db.QueryRow("SELECT 1 FROM todos WHERE id = ?", id).Scan(&one) == nil
}

func (s *Service) checkinPlan(taskID int64) (*CheckinPlan, error) {
	var p CheckinPlan
	err := s.db.QueryRow(`
		SELECT task_id, period_days, start_day, created_at FROM todo_checkin_plans WHERE task_id = ?`, taskID,
	).Scan(&p.TaskID, &p.PeriodDays, &p.StartDay, &p.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("读取打卡周期失败: %w", err)
	}
	if p.PeriodDays > 0 {
		start, err := time.ParseInLocation(checkinDateLayout, p.StartDay, time.Local)
		if err != nil {
			return nil, fmt.Errorf("打卡周期起点格式错误: %w", err)
		}
		p.EndDay = start.AddDate(0, 0, p.PeriodDays-1).Format(checkinDateLayout)
	}
	return &p, nil
}

func (s *Service) checkinDays(taskID int64) (map[string]bool, error) {
	rows, err := s.db.Query("SELECT day FROM todo_checkins WHERE task_id = ?", taskID)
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

func parseCheckinDay(day string) (time.Time, error) {
	if strings.TrimSpace(day) == "" {
		return time.Now(), nil
	}
	t, err := time.ParseInLocation(checkinDateLayout, day, time.Local)
	if err != nil || t.Format(checkinDateLayout) != day {
		return time.Time{}, errors.New("日期格式应为 YYYY-MM-DD")
	}
	return t, nil
}

func validateCheckinDay(plan *CheckinPlan, day, today string) error {
	if day > today {
		return ErrCheckinOutOfRange
	}
	if day < plan.StartDay {
		return ErrCheckinOutOfRange
	}
	if plan.EndDay != "" && day > plan.EndDay {
		return ErrCheckinOutOfRange
	}
	return nil
}

// streakEndingAt 从 end 往前数连续自然日。补签填平缺口后，end 当天的连续数会随之增长；
// 已发放的旧记录不会被回溯改写，避免擅自调整历史流水。
func streakEndingAt(days map[string]bool, end string) int {
	t, err := time.ParseInLocation(checkinDateLayout, end, time.Local)
	if err != nil {
		return 0
	}
	count := 0
	for {
		key := t.Format(checkinDateLayout)
		if !days[key] {
			break
		}
		count++
		t = t.AddDate(0, 0, -1)
	}
	return count
}

// checkinStreaks 计算当前连续与历史最长连续；今天未打卡时从昨天起算。
func checkinStreaks(days map[string]bool, today string) (current, best int) {
	if len(days) == 0 {
		return 0, 0
	}
	keys := make([]string, 0, len(days))
	for k := range days {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	run := 0
	prev := ""
	for _, k := range keys {
		if prev != "" && adjacentDay(prev, k) {
			run++
		} else {
			run = 1
		}
		if run > best {
			best = run
		}
		prev = k
	}
	t, _ := time.ParseInLocation(checkinDateLayout, today, time.Local)
	if !days[today] {
		t = t.AddDate(0, 0, -1)
	}
	current = streakEndingAt(days, t.Format(checkinDateLayout))
	return current, best
}

func shiftCheckinDay(day string, offset int) string {
	t, err := time.ParseInLocation(checkinDateLayout, day, time.Local)
	if err != nil {
		return day
	}
	return t.AddDate(0, 0, offset).Format(checkinDateLayout)
}

func adjacentDay(a, b string) bool {
	ta, errA := time.ParseInLocation(checkinDateLayout, a, time.Local)
	tb, errB := time.ParseInLocation(checkinDateLayout, b, time.Local)
	return errA == nil && errB == nil && ta.AddDate(0, 0, 1).Equal(tb)
}

// heatWindow 与本任务完成热力图同口径：本周一往前 52 周到本周日。
func heatWindow(now time.Time) (time.Time, time.Time) {
	loc := now.Location()
	today := startOfDay(now, loc)
	offset := (int(today.Weekday()) + 6) % 7
	monday := today.AddDate(0, 0, -offset)
	return monday.AddDate(0, 0, -7*52), monday.AddDate(0, 0, 6)
}

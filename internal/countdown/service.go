package countdown

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

const schema = `
CREATE TABLE IF NOT EXISTS countdowns (
	id               INTEGER PRIMARY KEY AUTOINCREMENT,
	title            TEXT    NOT NULL,
	category         TEXT    NOT NULL,
	calendar_type    TEXT    NOT NULL,
	all_day          INTEGER NOT NULL DEFAULT 1,
	target_year      INTEGER NOT NULL,
	target_month     INTEGER NOT NULL,
	target_day       INTEGER NOT NULL,
	target_leap      INTEGER NOT NULL DEFAULT 0,
	time_of_day      TEXT    NOT NULL DEFAULT '',
	start_solar_date TEXT    NOT NULL,
	recurrence_json  TEXT    NOT NULL,
	reminders_json   TEXT    NOT NULL,
	pinned           INTEGER NOT NULL DEFAULT 0,
	note             TEXT    NOT NULL DEFAULT '',
	created_at       INTEGER NOT NULL,
	updated_at       INTEGER NOT NULL,
	archived_at      INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_countdowns_active
	ON countdowns (archived_at, pinned, start_solar_date);

CREATE TABLE IF NOT EXISTS countdown_reminder_logs (
	countdown_id  INTEGER NOT NULL,
	occurrence_at INTEGER NOT NULL,
	offset_sec    INTEGER NOT NULL,
	fired_at      INTEGER NOT NULL,
	PRIMARY KEY (countdown_id, occurrence_at, offset_sec)
);
`

// Service 倒计时持久化与查询服务；生产路径通过 NewWithDB 复用工作台库共享连接。
type Service struct {
	db     *sql.DB
	ownsDB bool
	nowFn  func() time.Time
	mu     sync.Mutex
}

// New 打开独立 SQLite 文件（仅供单测使用）。
func New(path string) (*Service, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("打开倒计时库失败: %w", err)
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`PRAGMA busy_timeout = 5000`); err != nil {
		db.Close()
		return nil, fmt.Errorf("设置 busy_timeout 失败: %w", err)
	}
	svc, err := NewWithDB(db)
	if err != nil {
		db.Close()
		return nil, err
	}
	svc.ownsDB = true
	return svc, nil
}

// NewWithDB 在共享工作台库连接上初始化倒计时表并返回服务。
func NewWithDB(db *sql.DB) (*Service, error) {
	if db == nil {
		return nil, fmt.Errorf("工作台库连接为空")
	}
	if _, err := db.Exec(schema); err != nil {
		return nil, fmt.Errorf("初始化倒计时表结构失败: %w", err)
	}
	return &Service{
		db:    db,
		nowFn: time.Now,
	}, nil
}

// Close 仅当 Service 持有独立连接时关闭底层 DB；工作台库共享连接由 store.Close 统一关闭。
func (s *Service) Close() error {
	if s.ownsDB && s.db != nil {
		return s.db.Close()
	}
	return nil
}

func (s *Service) now() time.Time {
	if s.nowFn != nil {
		return s.nowFn()
	}
	return time.Now()
}

// Add 创建一条倒计时并返回计算后的详情。
func (s *Service) Add(in Input) (Detail, error) {
	c, err := ValidateAndNormalize(in)
	if err != nil {
		return Detail{}, err
	}
	recJSON, err := json.Marshal(c.Recurrence)
	if err != nil {
		return Detail{}, fmt.Errorf("序列化重复规则失败: %w", err)
	}
	remJSON, err := json.Marshal(c.Reminders)
	if err != nil {
		return Detail{}, fmt.Errorf("序列化提醒设置失败: %w", err)
	}

	now := s.now()
	nowUnix := now.Unix()
	res, err := s.db.Exec(`
		INSERT INTO countdowns (
			title, category, calendar_type, all_day,
			target_year, target_month, target_day, target_leap,
			time_of_day, start_solar_date,
			recurrence_json, reminders_json,
			pinned, note, created_at, updated_at, archived_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0)
	`,
		c.Title, string(c.Category), string(c.CalendarType), boolToInt(c.AllDay),
		c.TargetYear, c.TargetMonth, c.TargetDay, boolToInt(c.TargetLeap),
		c.TimeOfDay, c.StartSolarDate,
		string(recJSON), string(remJSON),
		boolToInt(c.Pinned), c.Note, nowUnix, nowUnix,
	)
	if err != nil {
		return Detail{}, fmt.Errorf("保存倒计时失败: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Detail{}, fmt.Errorf("读取倒计时 ID 失败: %w", err)
	}
	c.ID = id
	c.CreatedAt = nowUnix
	c.UpdatedAt = nowUnix
	return Evaluate(c, now), nil
}

// Update 更新指定倒计时并清理其未发生/近期的旧提醒去重记录，避免修改时间后漏提醒。
func (s *Service) Update(id int64, in Input) (Detail, error) {
	if id <= 0 {
		return Detail{}, fmt.Errorf("倒计时 ID 无效")
	}
	c, err := ValidateAndNormalize(in)
	if err != nil {
		return Detail{}, err
	}
	recJSON, err := json.Marshal(c.Recurrence)
	if err != nil {
		return Detail{}, fmt.Errorf("序列化重复规则失败: %w", err)
	}
	remJSON, err := json.Marshal(c.Reminders)
	if err != nil {
		return Detail{}, fmt.Errorf("序列化提醒设置失败: %w", err)
	}

	now := s.now()
	nowUnix := now.Unix()

	tx, err := s.db.Begin()
	if err != nil {
		return Detail{}, err
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.Exec(`
		UPDATE countdowns SET
			title = ?, category = ?, calendar_type = ?, all_day = ?,
			target_year = ?, target_month = ?, target_day = ?, target_leap = ?,
			time_of_day = ?, start_solar_date = ?,
			recurrence_json = ?, reminders_json = ?,
			pinned = ?, note = ?, updated_at = ?
		WHERE id = ?
	`,
		c.Title, string(c.Category), string(c.CalendarType), boolToInt(c.AllDay),
		c.TargetYear, c.TargetMonth, c.TargetDay, boolToInt(c.TargetLeap),
		c.TimeOfDay, c.StartSolarDate,
		string(recJSON), string(remJSON),
		boolToInt(c.Pinned), c.Note, nowUnix, id,
	)
	if err != nil {
		return Detail{}, fmt.Errorf("更新倒计时失败: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return Detail{}, err
	}
	if affected == 0 {
		return Detail{}, fmt.Errorf("倒计时 #%d 不存在", id)
	}

	// 清除该条目从前一天起的所有已提醒日志，确保改期/改提醒后按新规则触发，历史日志不受影响。
	if _, err := tx.Exec(`DELETE FROM countdown_reminder_logs WHERE countdown_id = ? AND occurrence_at >= ?`, id, nowUnix-86400); err != nil {
		return Detail{}, fmt.Errorf("重置提醒日志失败: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return Detail{}, err
	}

	updated, err := s.getByID(id)
	if err != nil {
		return Detail{}, err
	}
	return Evaluate(updated, now), nil
}

// Delete 删除倒计时及其提醒日志。
func (s *Service) Delete(id int64) error {
	if id <= 0 {
		return fmt.Errorf("倒计时 ID 无效")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(`DELETE FROM countdown_reminder_logs WHERE countdown_id = ?`, id); err != nil {
		return fmt.Errorf("清理倒计时提醒日志失败: %w", err)
	}
	res, err := tx.Exec(`DELETE FROM countdowns WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("删除倒计时失败: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("倒计时 #%d 不存在", id)
	}
	return tx.Commit()
}

// SetPinned 切换仪表盘置顶状态。
func (s *Service) SetPinned(id int64, pinned bool) error {
	res, err := s.db.Exec(`UPDATE countdowns SET pinned = ?, updated_at = ? WHERE id = ?`, boolToInt(pinned), s.now().Unix(), id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("倒计时 #%d 不存在", id)
	}
	return nil
}

// Archive 归档倒计时。
func (s *Service) Archive(id int64) error {
	nowUnix := s.now().Unix()
	res, err := s.db.Exec(`UPDATE countdowns SET archived_at = ?, updated_at = ? WHERE id = ?`, nowUnix, nowUnix, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("倒计时 #%d 不存在", id)
	}
	return nil
}

// Unarchive 恢复已归档的倒计时。
func (s *Service) Unarchive(id int64) error {
	nowUnix := s.now().Unix()
	res, err := s.db.Exec(`UPDATE countdowns SET archived_at = 0, updated_at = ? WHERE id = ?`, nowUnix, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("倒计时 #%d 不存在", id)
	}
	return nil
}

// List 返回倒计时详情列表（默认排序：今天/临期优先，其次正数日，已结束/已归档靠后）。
func (s *Service) List(includeArchived bool) ([]Detail, error) {
	items, err := s.loadAll(includeArchived)
	if err != nil {
		return nil, err
	}
	now := s.now()
	out := make([]Detail, 0, len(items))
	for _, item := range items {
		out = append(out, Evaluate(item, now))
	}
	sortDetails(out)
	return out, nil
}

// DashboardList 返回满足仪表盘智能上墙条件的倒计时（已按紧迫度排序）。
func (s *Service) DashboardList() ([]Detail, error) {
	all, err := s.List(false)
	if err != nil {
		return nil, err
	}
	out := make([]Detail, 0, len(all))
	for _, d := range all {
		if d.DashboardEligible {
			out = append(out, d)
		}
	}
	sortDashboardDetails(out)
	return out, nil
}

// Occurrences 返回所有未归档倒计时在 [startDate, endDate] 闭区间内的月历投影。
func (s *Service) Occurrences(startDate, endDate string) ([]CalendarOccurrence, error) {
	sd, err := parseCivilDate(startDate)
	if err != nil {
		return nil, fmt.Errorf("起始日期无效: %w", err)
	}
	ed, err := parseCivilDate(endDate)
	if err != nil {
		return nil, fmt.Errorf("结束日期无效: %w", err)
	}
	if daysBetween(sd, ed) > 400 {
		return nil, fmt.Errorf("单次日历查询跨度不能超过 400 天")
	}

	items, err := s.loadAll(false)
	if err != nil {
		return nil, err
	}
	loc := s.now().Location()
	out := make([]CalendarOccurrence, 0)
	for _, item := range items {
		occs := OccurrencesInRange(item, sd, ed, loc)
		for _, o := range occs {
			out = append(out, CalendarOccurrence{
				CountdownID:  item.ID,
				Title:        item.Title,
				Category:     item.Category,
				Date:         o.Date.String(),
				TimeOfDay:    item.TimeOfDay,
				AllDay:       item.AllDay,
				CalendarType: item.CalendarType,
				LunarLabel:   o.LunarLabel,
				CycleNumber:  o.CycleNumber,
				Note:         item.Note,
			})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Date != out[j].Date {
			return out[i].Date < out[j].Date
		}
		if out[i].AllDay != out[j].AllDay {
			return out[i].AllDay
		}
		if out[i].TimeOfDay != out[j].TimeOfDay {
			return out[i].TimeOfDay < out[j].TimeOfDay
		}
		return out[i].CountdownID < out[j].CountdownID
	})
	return out, nil
}

// Search 按标题或备注模糊检索未归档倒计时（供 Ctrl+K 全局命令面板使用）。
func (s *Service) Search(query string, limit int) ([]Detail, error) {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return nil, nil
	}
	all, err := s.List(false)
	if err != nil {
		return nil, err
	}
	out := make([]Detail, 0)
	for _, d := range all {
		if strings.Contains(strings.ToLower(d.Title), q) || strings.Contains(strings.ToLower(d.Note), q) {
			out = append(out, d)
			if limit > 0 && len(out) >= limit {
				break
			}
		}
	}
	return out, nil
}

// ClaimDueReminders 扫描并原子认领当前时刻到点的提醒（写入 countdown_reminder_logs 去重）。
//
// 补发窗口口径：
//   - 全天事件或提前量 >= 1 天：提醒触发日当天 23:59:59 之前开机都能补发一次（防早上晚开机漏生日提醒）；
//   - 具体时刻且提前量 < 1 天：触发后 1 小时内补发（且不超过事件发生后 1 小时）。
func (s *Service) ClaimDueReminders(now time.Time) ([]DueReminder, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	items, err := s.loadAll(false)
	if err != nil {
		return nil, err
	}

	loc := now.Location()
	today := civilDateOf(now)
	nowUnix := now.Unix()
	var due []DueReminder

	for _, item := range items {
		if len(item.Reminders) == 0 {
			continue
		}
		var maxOffSec int64
		for _, r := range item.Reminders {
			if off := r.OffsetSec(); off > maxOffSec {
				maxOffSec = off
			}
		}
		leadDays := int(maxOffSec/86400) + 2
		winStart := today.addDays(-1)
		winEnd := today.addDays(leadDays)
		occs := OccurrencesInRange(item, winStart, winEnd, loc)

		for _, occ := range occs {
			for _, rem := range item.Reminders {
				offSec := rem.OffsetSec()
				remindAt := occ.At - offSec
				if nowUnix < remindAt {
					continue
				}
				// 补发截止时间
				var expireAt int64
				if item.AllDay || offSec >= 86400 {
					rt := time.Unix(remindAt, 0).In(loc)
					endOfRemindDay := time.Date(rt.Year(), rt.Month(), rt.Day(), 23, 59, 59, 0, loc).Unix()
					expireAt = endOfRemindDay
				} else {
					expireAt = remindAt + 3600
					if capAt := occ.At + 3600; expireAt > capAt {
						expireAt = capAt
					}
				}
				if nowUnix > expireAt {
					continue
				}

				// 原子 INSERT OR IGNORE 去重：仅首次抢占成功的调用方发通知
				res, err := s.db.Exec(`
					INSERT OR IGNORE INTO countdown_reminder_logs
						(countdown_id, occurrence_at, offset_sec, fired_at)
					VALUES (?, ?, ?, ?)
				`, item.ID, occ.At, offSec, nowUnix)
				if err != nil {
					return nil, fmt.Errorf("写入提醒去重日志失败: %w", err)
				}
				n, err := res.RowsAffected()
				if err != nil || n == 0 {
					continue
				}
				due = append(due, DueReminder{
					CountdownID:  item.ID,
					Title:        item.Title,
					Category:     item.Category,
					AllDay:       item.AllDay,
					OccurrenceAt: occ.At,
					SolarDate:    occ.Date.String(),
					TimeOfDay:    item.TimeOfDay,
					LunarLabel:   occ.LunarLabel,
					CycleNumber:  occ.CycleNumber,
					OffsetSec:    offSec,
					Reminder:     rem,
				})
			}
		}
	}
	return due, nil
}

func (s *Service) getByID(id int64) (Countdown, error) {
	row := s.db.QueryRow(`
		SELECT id, title, category, calendar_type, all_day,
		       target_year, target_month, target_day, target_leap,
		       time_of_day, start_solar_date,
		       recurrence_json, reminders_json,
		       pinned, note, created_at, updated_at, archived_at
		FROM countdowns WHERE id = ?
	`, id)
	return scanCountdown(row)
}

func (s *Service) loadAll(includeArchived bool) ([]Countdown, error) {
	q := `
		SELECT id, title, category, calendar_type, all_day,
		       target_year, target_month, target_day, target_leap,
		       time_of_day, start_solar_date,
		       recurrence_json, reminders_json,
		       pinned, note, created_at, updated_at, archived_at
		FROM countdowns
	`
	if !includeArchived {
		q += ` WHERE archived_at = 0`
	}
	q += ` ORDER BY id DESC`

	rows, err := s.db.Query(q)
	if err != nil {
		return nil, fmt.Errorf("读取倒计时列表失败: %w", err)
	}
	defer rows.Close()

	var out []Countdown
	for rows.Next() {
		c, err := scanCountdown(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanCountdown(r rowScanner) (Countdown, error) {
	var c Countdown
	var cat, cal, recJSON, remJSON string
	var allDay, leap, pinned int
	err := r.Scan(
		&c.ID, &c.Title, &cat, &cal, &allDay,
		&c.TargetYear, &c.TargetMonth, &c.TargetDay, &leap,
		&c.TimeOfDay, &c.StartSolarDate,
		&recJSON, &remJSON,
		&pinned, &c.Note, &c.CreatedAt, &c.UpdatedAt, &c.ArchivedAt,
	)
	if err != nil {
		return Countdown{}, err
	}
	c.Category = Category(cat)
	c.CalendarType = CalendarType(cal)
	c.AllDay = allDay != 0
	c.TargetLeap = leap != 0
	c.Pinned = pinned != 0
	if recJSON != "" {
		if err := json.Unmarshal([]byte(recJSON), &c.Recurrence); err != nil {
			c.Recurrence = RecurrenceRule{Mode: RepeatNone, EndType: EndNever}
		}
	}
	if remJSON != "" {
		if err := json.Unmarshal([]byte(remJSON), &c.Reminders); err != nil {
			c.Reminders = []Reminder{}
		}
	}
	if c.Reminders == nil {
		c.Reminders = []Reminder{}
	}
	return c, nil
}

func stateRank(state string) int {
	switch state {
	case StateToday:
		return 0
	case StateUpcoming:
		return 1
	case StateCountup:
		return 2
	case StateFinished:
		return 3
	default:
		return 4
	}
}

func sortDetails(list []Detail) {
	sort.Slice(list, func(i, j int) bool {
		a, b := list[i], list[j]
		ra, rb := stateRank(a.State), stateRank(b.State)
		if ra != rb {
			return ra < rb
		}
		if a.State == StateToday || a.State == StateUpcoming {
			if a.DaysRemaining != b.DaysRemaining {
				return a.DaysRemaining < b.DaysRemaining
			}
			if a.NextOccurrenceAt != b.NextOccurrenceAt {
				return a.NextOccurrenceAt < b.NextOccurrenceAt
			}
		}
		if a.State == StateCountup && a.ElapsedDays != b.ElapsedDays {
			return a.ElapsedDays < b.ElapsedDays
		}
		if a.Pinned != b.Pinned {
			return a.Pinned
		}
		return a.ID > b.ID
	})
}

func dashboardReasonRank(reason string) int {
	switch reason {
	case DashboardReasonToday:
		return 0
	case DashboardReasonSoon:
		return 1
	case DashboardReasonReminder:
		return 2
	default:
		return 3
	}
}

func sortDashboardDetails(list []Detail) {
	sort.Slice(list, func(i, j int) bool {
		a, b := list[i], list[j]
		ra, rb := dashboardReasonRank(a.DashboardReason), dashboardReasonRank(b.DashboardReason)
		if ra != rb {
			return ra < rb
		}
		if a.State != StateCountup && b.State != StateCountup {
			if a.DaysRemaining != b.DaysRemaining {
				return a.DaysRemaining < b.DaysRemaining
			}
			if a.NextOccurrenceAt != b.NextOccurrenceAt {
				return a.NextOccurrenceAt < b.NextOccurrenceAt
			}
		}
		if a.Pinned != b.Pinned {
			return a.Pinned
		}
		return a.ID > b.ID
	})
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

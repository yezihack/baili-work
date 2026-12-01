package badge

import (
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/yezihack/baili-work/internal/game"
)

// schemaSQL 只存获得记录；目录与判据留在代码中，避免配置与实现分裂。
// badge_id 作主键即幂等键：重复达标不改变获得时刻。
const schemaSQL = `
CREATE TABLE IF NOT EXISTS badge_awards (
  badge_id   TEXT PRIMARY KEY,
  awarded_at INTEGER NOT NULL,
  detail     TEXT NOT NULL DEFAULT ''
);
`

// Service 复用工作台库共享连接，不接管生命周期。
type Service struct {
	mu sync.Mutex
	db *sql.DB

	// streakSource 由装配层注入 TODO 的连续完成值，避免 badge 依赖 todo 包。
	streakSource func() (current int, best int)
}

// NewWithDB 幂等建表并返回徽章服务。db 为空时拒绝。
func NewWithDB(db *sql.DB) (*Service, error) {
	if db == nil {
		return nil, errors.New("共享数据库连接不能为空")
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("连接工作台库失败: %w", err)
	}
	s := &Service{db: db}
	if _, err := db.Exec(schemaSQL); err != nil {
		return nil, fmt.Errorf("初始化徽章表失败: %w", err)
	}
	return s, nil
}

// SetStreakSource 注入「连续完成」的最佳天数来源；未注入时该指标为 0。
func (s *Service) SetStreakSource(fn func() (current int, best int)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.streakSource = fn
}

// snapshot 一次查询出全部判定指标，避免每枚徽章各查一遍。
type snapshot struct {
	todosDone      int64
	importantDone  int64
	onTimeDone     int64
	focusSec       int64
	completionBest int64
	checkins       int64
	checkinBest    int64
	backfills      int64
	sameDayGoals   int64
	completedGoals int64
	renewals       int64
}

func (s *Service) snapshot() (snapshot, error) {
	var sn snapshot

	if err := s.db.QueryRow(`SELECT COUNT(*) FROM todos WHERE status='done' AND done_at>0`).Scan(&sn.todosDone); err != nil {
		return sn, fmt.Errorf("统计完成任务失败: %w", err)
	}
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM todos WHERE status='done' AND done_at>0 AND priority=3`).Scan(&sn.importantDone); err != nil {
		return sn, fmt.Errorf("统计重要任务失败: %w", err)
	}
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM todos WHERE status='done' AND done_at>0 AND due_at>0 AND done_at<=due_at`).Scan(&sn.onTimeDone); err != nil {
		return sn, fmt.Errorf("统计准时任务失败: %w", err)
	}

	var accruedSec, focusStones int64
	if err := s.db.QueryRow(`SELECT COALESCE(SUM(accrued_sec), 0) FROM game_focus_progress`).Scan(&accruedSec); err != nil {
		return sn, fmt.Errorf("统计专注进度失败: %w", err)
	}
	if err := s.db.QueryRow(`SELECT COALESCE(SUM(amount), 0) FROM game_ledger WHERE reason=? AND currency=? AND kind=?`,
		game.ReasonFocus, game.CurrencyStone, game.KindEarn).Scan(&focusStones); err != nil {
		return sn, fmt.Errorf("统计专注流水失败: %w", err)
	}
	if game.FocusStone > 0 {
		sn.focusSec = accruedSec + (focusStones/game.FocusStone)*game.FocusBlockSec
	} else {
		sn.focusSec = accruedSec
	}

	if s.streakSource != nil {
		_, best := s.streakSource()
		if best > 0 {
			sn.completionBest = int64(best)
		}
	}

	if err := s.db.QueryRow(`SELECT COUNT(*), COALESCE(MAX(streak), 0), COALESCE(SUM(CASE WHEN backfill=1 THEN 1 ELSE 0 END), 0) FROM checkin_records`).
		Scan(&sn.checkins, &sn.checkinBest, &sn.backfills); err != nil {
		return sn, fmt.Errorf("统计打卡记录失败: %w", err)
	}
	if err := s.db.QueryRow(`SELECT COALESCE(MAX(n), 0) FROM (SELECT COUNT(DISTINCT goal_id) AS n FROM checkin_records GROUP BY day)`).
		Scan(&sn.sameDayGoals); err != nil {
		return sn, fmt.Errorf("统计同日打卡目标失败: %w", err)
	}
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM checkin_goals g WHERE g.duration_days>0 AND (
		SELECT COUNT(DISTINCT r.day) FROM checkin_records r
		WHERE r.goal_id=g.id AND r.day>=g.start_day AND r.day<=g.end_day
	) >= g.duration_days`).Scan(&sn.completedGoals); err != nil {
		return sn, fmt.Errorf("统计达标打卡目标失败: %w", err)
	}
	if err := s.db.QueryRow(`SELECT COALESCE(SUM(renew_count), 0) FROM checkin_goals`).Scan(&sn.renewals); err != nil {
		return sn, fmt.Errorf("统计打卡续期次数失败: %w", err)
	}
	return sn, nil
}

func valueOf(sn snapshot, m metric) int64 {
	switch m {
	case metricTodosDone:
		return sn.todosDone
	case metricImportantDone:
		return sn.importantDone
	case metricOnTimeDone:
		return sn.onTimeDone
	case metricFocusSeconds:
		return sn.focusSec
	case metricBestCompletionStreak:
		return sn.completionBest
	case metricCheckinsTotal:
		return sn.checkins
	case metricCheckinBestStreak:
		return sn.checkinBest
	case metricCheckinBackfills:
		return sn.backfills
	case metricCheckinSameDay:
		return sn.sameDayGoals
	case metricCheckinCompletedGoal:
		return sn.completedGoals
	case metricCheckinRenewals:
		return sn.renewals
	default:
		return 0
	}
}

func progressOf(sn snapshot, def Definition) int64 {
	step := def.step
	if step <= 0 {
		step = 1
	}
	p := valueOf(sn, def.metric) / step
	if p < 0 {
		return 0
	}
	return p
}

func (s *Service) awards() (map[string]Award, error) {
	rows, err := s.db.Query(`SELECT badge_id, awarded_at, detail FROM badge_awards`)
	if err != nil {
		return nil, fmt.Errorf("读取徽章获得记录失败: %w", err)
	}
	defer rows.Close()
	out := make(map[string]Award)
	for rows.Next() {
		var a Award
		if err := rows.Scan(&a.BadgeID, &a.AwardedAt, &a.Detail); err != nil {
			return nil, fmt.Errorf("扫描徽章获得记录失败: %w", err)
		}
		out[a.BadgeID] = a
	}
	return out, rows.Err()
}

// List 返回徽章墙数据：目录顺序固定，进度按当前数据重算，已获状态取自获得记录。
func (s *Service) List() (Summary, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	sn, err := s.snapshot()
	if err != nil {
		return Summary{}, err
	}
	got, err := s.awards()
	if err != nil {
		return Summary{}, err
	}
	summary := Summary{Total: len(Catalog), Badges: make([]Status, 0, len(Catalog))}
	for _, def := range Catalog {
		st := Status{Definition: def, Progress: progressOf(sn, def)}
		if st.Progress > def.Target {
			st.Progress = def.Target
		}
		if a, ok := got[def.ID]; ok {
			st.Earned = true
			st.EarnedAt = a.AwardedAt
			summary.Earned++
		}
		summary.Badges = append(summary.Badges, st)
	}
	return summary, nil
}

// Evaluate 对当前已达标但尚未记录的徽章落库，返回本次新获得的 ID。
// 重复调用是安全的：badge_id 唯一，已获记录不会被覆盖。
func (s *Service) Evaluate() ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	sn, err := s.snapshot()
	if err != nil {
		return nil, err
	}
	got, err := s.awards()
	if err != nil {
		return nil, err
	}
	awardedAt := time.Now().Unix()
	earned := make([]string, 0)
	for _, def := range Catalog {
		if _, ok := got[def.ID]; ok {
			continue
		}
		if progressOf(sn, def) < def.Target {
			continue
		}
		res, err := s.db.Exec(`INSERT OR IGNORE INTO badge_awards(badge_id, awarded_at, detail) VALUES(?, ?, ?)`,
			def.ID, awardedAt, def.Description)
		if err != nil {
			return earned, fmt.Errorf("记录徽章 %s 失败: %w", def.ID, err)
		}
		if n, err := res.RowsAffected(); err == nil && n > 0 {
			earned = append(earned, def.ID)
		}
	}
	return earned, nil
}

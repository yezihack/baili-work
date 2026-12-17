package health

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/yezihack/baili-work/internal/store"
)

// AssetURLPrefix 是 Wails 资产服务器拦截健康模块本地背景/提示音的前缀。
const (
	AssetURLPrefix = "/__health_assets/"
	AssetBgPath    = AssetURLPrefix + "bg"
)

const healthSchemaSQL = `
CREATE TABLE IF NOT EXISTS health_logs (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    day          TEXT NOT NULL,
    task_id      TEXT NOT NULL,
    task_title   TEXT NOT NULL,
    task_icon    TEXT NOT NULL DEFAULT '',
    kind         TEXT NOT NULL,
    duration_sec INTEGER NOT NULL DEFAULT 0,
    created_at   INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_health_logs_day ON health_logs(day);
CREATE INDEX IF NOT EXISTS idx_health_logs_created ON health_logs(created_at DESC);

CREATE TABLE IF NOT EXISTS health_daily_work (
    day          TEXT PRIMARY KEY,
    work_seconds INTEGER NOT NULL DEFAULT 0,
    updated_at   INTEGER NOT NULL
);
`

type repo struct {
	st *store.Store
	db *sql.DB
}

func newRepo(st *store.Store) (*repo, error) {
	if st == nil {
		return &repo{}, nil
	}
	db := st.DB()
	if db == nil {
		return &repo{st: st}, nil
	}
	if _, err := db.Exec(healthSchemaSQL); err != nil {
		return nil, fmt.Errorf("初始化健康模块表结构失败: %w", err)
	}
	return &repo{st: st, db: db}, nil
}

func (r *repo) loadConfig() Config {
	def := DefaultConfig()
	if r == nil || r.st == nil {
		return def
	}
	raw, ok, err := r.st.GetSetting(store.SettingHealth)
	if err != nil || !ok || strings.TrimSpace(raw) == "" {
		return def
	}
	cfg := def
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return def
	}
	return normalizeConfig(cfg)
}

func (r *repo) saveConfig(cfg Config) error {
	if r == nil || r.st == nil {
		return nil
	}
	raw, err := json.Marshal(normalizeConfig(cfg))
	if err != nil {
		return fmt.Errorf("序列化健康配置失败: %w", err)
	}
	return r.st.PutSetting(store.SettingHealth, string(raw))
}

func (r *repo) appendLog(entry LogEntry) error {
	if r == nil || r.db == nil {
		return nil
	}
	_, err := r.db.Exec(
		`INSERT INTO health_logs (day, task_id, task_title, task_icon, kind, duration_sec, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		entry.Day, entry.TaskID, entry.TaskTitle, entry.TaskIcon, entry.Kind, entry.DurationSec, entry.CreatedAt,
	)
	return err
}

func (r *repo) addWorkSeconds(day string, deltaSec int, nowUnix int64) error {
	if r == nil || r.db == nil || deltaSec <= 0 {
		return nil
	}
	_, err := r.db.Exec(
		`INSERT INTO health_daily_work (day, work_seconds, updated_at)
		 VALUES (?, ?, ?)
		 ON CONFLICT(day) DO UPDATE SET
		     work_seconds = work_seconds + excluded.work_seconds,
		     updated_at = excluded.updated_at`,
		day, deltaSec, nowUnix,
	)
	return err
}

func (r *repo) queryDailyStats(day string) DailyStats {
	stats := DailyStats{Day: day}
	if r == nil || r.db == nil {
		return stats
	}

	rows, err := r.db.Query(
		`SELECT task_id, kind, COUNT(*) FROM health_logs WHERE day = ? GROUP BY task_id, kind`,
		day,
	)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var taskID, kind string
			var cnt int
			if scanErr := rows.Scan(&taskID, &kind, &cnt); scanErr != nil {
				continue
			}
			switch kind {
			case LogKindCompleted:
				stats.TotalRests += cnt
				switch taskID {
				case "sit":
					stats.SitBreaks += cnt
				case "water":
					stats.WaterCups += cnt
				case "eye":
					stats.EyeRests += cnt
				default:
					stats.CustomRests += cnt
				}
			case LogKindSnoozed:
				stats.TotalSnooze += cnt
			}
		}
	}

	var workSec int
	if err := r.db.QueryRow(`SELECT work_seconds FROM health_daily_work WHERE day = ?`, day).Scan(&workSec); err == nil {
		stats.WorkMinutes = workSec / 60
	}
	return stats
}

func (r *repo) queryTrend(today time.Time, days int) []DailyTrendPoint {
	if days <= 0 {
		days = 7
	}
	points := make([]DailyTrendPoint, 0, days)
	restByDay := make(map[string]int, days)
	workByDay := make(map[string]int, days)

	startDay := today.AddDate(0, 0, -(days - 1)).Format("2006-01-02")
	endDay := today.Format("2006-01-02")

	if r != nil && r.db != nil {
		if rows, err := r.db.Query(
			`SELECT day, COUNT(*) FROM health_logs WHERE kind = ? AND day >= ? AND day <= ? GROUP BY day`,
			LogKindCompleted, startDay, endDay,
		); err == nil {
			defer rows.Close()
			for rows.Next() {
				var d string
				var c int
				if rows.Scan(&d, &c) == nil {
					restByDay[d] = c
				}
			}
		}
		if rows, err := r.db.Query(
			`SELECT day, work_seconds FROM health_daily_work WHERE day >= ? AND day <= ?`,
			startDay, endDay,
		); err == nil {
			defer rows.Close()
			for rows.Next() {
				var d string
				var sec int
				if rows.Scan(&d, &sec) == nil {
					workByDay[d] = sec / 60
				}
			}
		}
	}

	for i := days - 1; i >= 0; i-- {
		d := today.AddDate(0, 0, -i).Format("2006-01-02")
		points = append(points, DailyTrendPoint{
			Day:         d,
			TotalRests:  restByDay[d],
			WorkMinutes: workByDay[d],
		})
	}
	return points
}

func (r *repo) queryRecentLogs(limit int) []LogEntry {
	if limit <= 0 {
		limit = 30
	}
	out := make([]LogEntry, 0, limit)
	if r == nil || r.db == nil {
		return out
	}
	rows, err := r.db.Query(
		`SELECT id, day, task_id, task_title, task_icon, kind, duration_sec, created_at
		 FROM health_logs ORDER BY created_at DESC, id DESC LIMIT ?`,
		limit,
	)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var e LogEntry
		if rows.Scan(&e.ID, &e.Day, &e.TaskID, &e.TaskTitle, &e.TaskIcon, &e.Kind, &e.DurationSec, &e.CreatedAt) == nil {
			out = append(out, e)
		}
	}
	return out
}

// AssetMiddleware 拦截 GET /__health_assets/bg 返回当前已配置的锁屏背景图片。
//
// 不接受路径参数（只读取配置里的白名单图片路径），彻底杜绝任意文件读取与路径穿越。
func (s *Service) AssetMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || !strings.HasPrefix(r.URL.Path, AssetURLPrefix) {
			next.ServeHTTP(w, r)
			return
		}
		if r.URL.Path != AssetBgPath {
			http.NotFound(w, r)
			return
		}
		bgPath := s.currentBgImagePath()
		if bgPath == "" {
			http.NotFound(w, r)
			return
		}
		ct, ok := AllowedImageContentType(bgPath)
		if !ok {
			http.NotFound(w, r)
			return
		}
		f, err := os.Open(bgPath)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		w.Header().Set("Content-Type", ct)
		w.Header().Set("Cache-Control", "no-store")
		http.ServeContent(w, r, "lock-bg", time.Time{}, f)
	})
}

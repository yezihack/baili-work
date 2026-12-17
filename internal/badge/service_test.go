package badge

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"github.com/yezihack/baili-work/internal/checkin"
	"github.com/yezihack/baili-work/internal/game"
	"github.com/yezihack/baili-work/internal/todo"
)

func newTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "badge-test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	// 复用各领域包的幂等建表，保证徽章读取的列名与真实装配一致。
	if _, err := todo.NewWithDB(db); err != nil {
		t.Fatalf("init todo schema: %v", err)
	}
	if _, err := game.NewWithDB(db); err != nil {
		t.Fatalf("init game schema: %v", err)
	}
	if _, err := checkin.NewWithDB(db); err != nil {
		t.Fatalf("init checkin schema: %v", err)
	}
	return db
}

func exec(t *testing.T, db *sql.DB, query string, args ...any) {
	t.Helper()
	if _, err := db.Exec(query, args...); err != nil {
		t.Fatalf("exec %q: %v", query, err)
	}
}

func hasID(ids []string, id string) bool {
	for _, v := range ids {
		if v == id {
			return true
		}
	}
	return false
}

func TestEvaluateIsIdempotentAndTracksProgress(t *testing.T) {
	db := newTestDB(t)
	now := time.Now().Unix()
	exec(t, db, `INSERT INTO todos(title, status, done_at, due_at, priority, created_at) VALUES(?, 'done', ?, ?, 3, ?)`,
		"重要任务", now, now+60, now)

	svc, err := NewWithDB(db)
	if err != nil {
		t.Fatalf("new badge service: %v", err)
	}
	svc.SetStreakSource(func() (int, int) { return 1, 7 })

	earned, err := svc.Evaluate()
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	if !hasID(earned, "todo-first-done") || !hasID(earned, "todo-streak-seven") {
		t.Fatalf("want first-done and streak badges, got %v", earned)
	}
	if hasID(earned, "todo-fifty-done") {
		t.Fatalf("unearned badge should not be granted: %v", earned)
	}

	before, err := svc.List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if before.Earned != 2 || before.Total != len(Catalog) {
		t.Fatalf("unexpected summary: %+v", before)
	}
	var firstAt int64
	for _, st := range before.Badges {
		if st.ID == "todo-first-done" {
			firstAt = st.EarnedAt
			if st.Progress != 1 || !st.Earned {
				t.Fatalf("unexpected first badge status: %+v", st)
			}
		}
		if st.ID == "todo-fifty-done" && (st.Earned || st.Progress != 1) {
			t.Fatalf("unexpected fifty badge status: %+v", st)
		}
	}
	if firstAt <= 0 {
		t.Fatalf("earned badge should have a timestamp")
	}

	again, err := svc.Evaluate()
	if err != nil {
		t.Fatalf("second evaluate: %v", err)
	}
	if len(again) != 0 {
		t.Fatalf("evaluate must be idempotent, got %v", again)
	}
	after, err := svc.List()
	if err != nil {
		t.Fatalf("list after re-evaluate: %v", err)
	}
	for _, st := range after.Badges {
		if st.ID == "todo-first-done" && st.EarnedAt != firstAt {
			t.Fatalf("re-evaluate must not overwrite earnedAt")
		}
	}
}

func TestCheckinBadgesSurviveUndo(t *testing.T) {
	db := newTestDB(t)
	today := time.Now()
	start := today.AddDate(0, 0, -6).Format("2006-01-02")
	end := today.Format("2006-01-02")
	exec(t, db, `INSERT INTO checkin_goals(title, duration_days, start_day, end_day, created_at) VALUES(?, 7, ?, ?, ?)`,
		"七日目标", start, end, today.Unix())
	for i := 0; i < 7; i++ {
		day := today.AddDate(0, 0, i-6).Format("2006-01-02")
		exec(t, db, `INSERT INTO checkin_records(goal_id, day, day_start, at, backfill, streak) VALUES(1, ?, ?, ?, 0, ?)`,
			day, today.Unix(), today.Unix(), i+1)
	}

	svc, err := NewWithDB(db)
	if err != nil {
		t.Fatalf("new badge service: %v", err)
	}
	earned, err := svc.Evaluate()
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	for _, id := range []string{"checkin-first", "checkin-streak-seven", "checkin-goal-complete"} {
		if !hasID(earned, id) {
			t.Fatalf("want %s, got %v", id, earned)
		}
	}

	// 模拟撤销：删除一条打卡记录后进度回退，但已获徽章必须保留。
	exec(t, db, `DELETE FROM checkin_records WHERE goal_id=1 AND day=?`, end)
	after, err := svc.List()
	if err != nil {
		t.Fatalf("list after undo: %v", err)
	}
	if after.Earned != 3 {
		t.Fatalf("badges must not be revoked, got %d of %d", after.Earned, after.Total)
	}
	for _, st := range after.Badges {
		if st.ID == "checkin-streak-seven" && (!st.Earned || st.Progress > 6) {
			t.Fatalf("unexpected streak status after undo: %+v", st)
		}
	}
}

func TestRenewalBadgesEarnByCumulativeCountAndSurviveReset(t *testing.T) {
	db := newTestDB(t)
	exec(t, db, `INSERT INTO checkin_goals(title, duration_days, start_day, end_day, created_at, renew_count)
		VALUES('续期目标', 7, '2026-01-01', '2026-01-07', 1, 0)`)

	svc, err := NewWithDB(db)
	if err != nil {
		t.Fatalf("new badge service: %v", err)
	}
	sum, err := svc.List()
	if err != nil {
		t.Fatalf("list badges: %v", err)
	}
	if sum.Total != 24 || len(sum.Badges) != 24 {
		t.Fatalf("catalog should contain 24 badges: %+v", sum.Total)
	}
	byID := map[string]Status{}
	for _, st := range sum.Badges {
		byID[st.ID] = st
	}
	if _, ok := byID["checkin-renew-one"]; !ok {
		t.Fatalf("renew badge missing from catalog")
	}
	if byID["checkin-renew-one"].Earned || byID["checkin-renew-ten"].Earned {
		t.Fatalf("no renewal badge should be earned yet")
	}

	exec(t, db, `UPDATE checkin_goals SET renew_count = 3`)
	earned, err := svc.Evaluate()
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	if !hasID(earned, "checkin-renew-one") || !hasID(earned, "checkin-renew-three") {
		t.Fatalf("first two renewal badges should be earned: %v", earned)
	}
	if hasID(earned, "checkin-renew-five") || hasID(earned, "checkin-renew-ten") {
		t.Fatalf("higher renewal badges should stay locked: %v", earned)
	}

	// 游戏重置只清历史流水，不动 renew_count；重评不重复发放。
	exec(t, db, `DELETE FROM checkin_records`)
	earned, err = svc.Evaluate()
	if err != nil || len(earned) != 0 {
		t.Fatalf("evaluate should be idempotent: %v err=%v", earned, err)
	}
	sum, _ = svc.List()
	if sum.Earned != 2 {
		t.Fatalf("two badges should remain earned: %d", sum.Earned)
	}
	for _, st := range sum.Badges {
		if st.ID == "checkin-renew-five" && (st.Earned || st.Progress != 3) {
			t.Fatalf("unexpected five-renew progress: %+v", st)
		}
	}
}

func TestFocusBadgeSurvivesReset(t *testing.T) {
	db := newTestDB(t)
	now := time.Now().Unix()
	exec(t, db, `INSERT INTO game_focus_progress(task_id, started_at, accrued_sec) VALUES(1, ?, ?)`, now, game.FocusBlockSec/2)
	exec(t, db, `INSERT INTO game_ledger(at, kind, currency, amount, reason, ref_type, ref_id, idem_key, priority, meta)
		VALUES(?, ?, ?, ?, ?, ?, 1, ?, 0, '')`, now, game.KindEarn, game.CurrencyStone, game.FocusStone, game.ReasonFocus, game.RefTypeTodo, "focus:test")

	svc, err := NewWithDB(db)
	if err != nil {
		t.Fatalf("new badge service: %v", err)
	}
	earned, err := svc.Evaluate()
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	if !hasID(earned, "todo-focus-day") {
		t.Fatalf("focus badge should be earned across blocks, got %v", earned)
	}

	// 模拟 GameReset：进度表清空，但荣誉记录仍在。
	exec(t, db, `DELETE FROM game_ledger`)
	exec(t, db, `DELETE FROM game_focus_progress`)
	after, err := svc.List()
	if err != nil {
		t.Fatalf("list after reset: %v", err)
	}
	for _, st := range after.Badges {
		if st.ID == "todo-focus-day" && (!st.Earned || st.Progress != 0) {
			t.Fatalf("reset must keep award and recompute progress, got %+v", st)
		}
	}
}

func TestBestConsecutiveDays(t *testing.T) {
	if got := bestConsecutiveDays(nil); got != 0 {
		t.Fatalf("empty days want 0, got %d", got)
	}
	days := []string{
		"2026-02-27", "2026-02-28", "2026-03-01", "2026-03-01", // 跨月 + 去重 = 3 天
		"2026-03-05", "2026-03-06", // 断档后 2 天
		"invalid",
	}
	if got := bestConsecutiveDays(days); got != 3 {
		t.Fatalf("bestConsecutiveDays want 3, got %d", got)
	}
}

func TestHealthBadgesEvaluateAndSurviveCleanup(t *testing.T) {
	db := newTestDB(t)
	svc, err := NewWithDB(db)
	if err != nil {
		t.Fatalf("new badge service: %v", err)
	}

	// 未建 health_logs 表（如健康模块关闭）时必须优雅降级，全部养生徽章进度为 0 且不报错。
	before, err := svc.List()
	if err != nil {
		t.Fatalf("list without health_logs should succeed: %v", err)
	}
	healthCount := 0
	for _, st := range before.Badges {
		if st.Category == CategoryHealth {
			healthCount++
			if st.Earned || st.Progress != 0 {
				t.Fatalf("health badge should start locked with 0 progress: %+v", st)
			}
		}
	}
	if healthCount != 8 {
		t.Fatalf("expected 8 health badges, got %d", healthCount)
	}

	// 创建 health_logs 表并写入真实休息/推迟数据
	exec(t, db, `
		CREATE TABLE IF NOT EXISTS health_logs (
			id           INTEGER PRIMARY KEY AUTOINCREMENT,
			day          TEXT NOT NULL,
			task_id      TEXT NOT NULL,
			task_title   TEXT NOT NULL,
			task_icon    TEXT NOT NULL DEFAULT '',
			kind         TEXT NOT NULL,
			duration_sec INTEGER NOT NULL DEFAULT 0,
			created_at   INTEGER NOT NULL
		)`)

	base := time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)
	// 连续 7 天每日完成 1 次久坐(180s) -> 触发 health-first-rest / health-streak-seven
	for i := 0; i < 7; i++ {
		d := base.AddDate(0, 0, i).Format("2006-01-02")
		exec(t, db, `INSERT INTO health_logs(day, task_id, task_title, task_icon, kind, duration_sec, created_at)
			VALUES(?, 'sit', '久坐提醒', 'sit', 'completed', 180, ?)`, d, base.Unix()+int64(i*86400))
	}
	// 当天补齐喝水与护眼 -> 触发 health-trifecta-day；再凑足 30 次久坐（总时长远超 60 分钟）-> 触发 health-sit-thirty & health-rest-hour
	day0 := base.Format("2006-01-02")
	for i := 0; i < 23; i++ {
		exec(t, db, `INSERT INTO health_logs(day, task_id, task_title, task_icon, kind, duration_sec, created_at)
			VALUES(?, 'sit', '久坐提醒', 'sit', 'completed', 180, ?)`, day0, base.Unix()+int64(i))
	}
	for i := 0; i < 50; i++ {
		exec(t, db, `INSERT INTO health_logs(day, task_id, task_title, task_icon, kind, duration_sec, created_at)
			VALUES(?, 'water', '喝水提醒', 'water', 'completed', 20, ?)`, day0, base.Unix()+int64(i))
		exec(t, db, `INSERT INTO health_logs(day, task_id, task_title, task_icon, kind, duration_sec, created_at)
			VALUES(?, 'eye', '护眼提醒', 'eye', 'completed', 20, ?)`, day0, base.Unix()+int64(i))
	}
	// 推迟 10 次 -> 触发趣味徽章「再写一行」
	for i := 0; i < 10; i++ {
		exec(t, db, `INSERT INTO health_logs(day, task_id, task_title, task_icon, kind, duration_sec, created_at)
			VALUES(?, 'sit', '久坐提醒', 'sit', 'snoozed', 300, ?)`, day0, base.Unix()+int64(i))
	}

	earned, err := svc.Evaluate()
	if err != nil {
		t.Fatalf("evaluate health badges: %v", err)
	}
	wantIDs := []string{
		"health-first-rest",
		"health-sit-thirty",
		"health-water-fifty",
		"health-eye-fifty",
		"health-rest-hour",
		"health-trifecta-day",
		"health-streak-seven",
		"health-snooze-ten",
	}
	for _, id := range wantIDs {
		if !hasID(earned, id) {
			t.Fatalf("expected health badge %q to be earned, got %v", id, earned)
		}
	}

	// 清空健康日志后已获徽章不可回收
	exec(t, db, `DELETE FROM health_logs`)
	after, err := svc.List()
	if err != nil {
		t.Fatalf("list after clearing health_logs: %v", err)
	}
	if after.Earned != len(wantIDs) {
		t.Fatalf("earned health badges must not be revoked: got %d want %d", after.Earned, len(wantIDs))
	}
}

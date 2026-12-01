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
	if sum.Total != 16 || len(sum.Badges) != 16 {
		t.Fatalf("catalog should contain 16 badges: %+v", sum.Total)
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

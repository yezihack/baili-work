package checkin

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

type fakeSink struct {
	credits   []Credit
	reversals []Record
}

func (f *fakeSink) Preview(streak int) (int64, int64) {
	return 2, 1
}

func (f *fakeSink) Credit(ctx AwardContext) (Credit, error) {
	var stone, cultivation int64 = 2, 1
	for _, stage := range ctx.Stages {
		switch stage {
		case StageStreak3:
			stone += 4
			cultivation += 2
		case StageMilestone:
			stone += 8
			cultivation += 4
		case StageCompletion:
			stone += 10
			cultivation += 5
		}
	}
	c := Credit{
		Stone:               stone,
		Cultivation:         cultivation,
		StoneLedgerID:       ctx.RecordID*10 + 1,
		CultivationLedgerID: ctx.RecordID*10 + 2,
	}
	f.credits = append(f.credits, c)
	return c, nil
}

func (f *fakeSink) Reverse(r Record, _ int64) error {
	f.reversals = append(f.reversals, r)
	return nil
}

func newTestService(t *testing.T) *Service {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "checkin-test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	svc, err := NewWithDB(db)
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	return svc
}

func dayOffset(days int) string {
	return time.Now().AddDate(0, 0, days).Format(dateLayout)
}

func TestGoalCheckinBackfillUndoAndProgress(t *testing.T) {
	svc := newTestService(t)
	sink := &fakeSink{}
	svc.SetAwardSink(sink)

	goal, err := svc.Add("每天读书", 7)
	if err != nil {
		t.Fatalf("add goal: %v", err)
	}
	if goal.EndDay != dayOffset(6) {
		t.Fatalf("unexpected end day %s", goal.EndDay)
	}
	// 把起点前移一天，验证补签与连续奖励。
	if _, err := svc.db.Exec("UPDATE checkin_goals SET start_day = ? WHERE id = ?", dayOffset(-1), goal.ID); err != nil {
		t.Fatalf("shift start: %v", err)
	}
	yesterday := dayOffset(-1)
	today := dayOffset(0)

	first, err := svc.Checkin(goal.ID, yesterday)
	if err != nil || !first.Backfill || first.Streak != 1 || first.Stone != 2 {
		t.Fatalf("unexpected backfill: %+v err=%v", first, err)
	}
	second, err := svc.Checkin(goal.ID, today)
	if err != nil || second.Streak != 2 || second.Stone != 2 {
		t.Fatalf("unexpected checkin: %+v err=%v", second, err)
	}
	if _, err := svc.Checkin(goal.ID, today); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("duplicate should fail: %v", err)
	}

	detail, err := svc.Detail(goal.ID)
	if err != nil {
		t.Fatalf("detail: %v", err)
	}
	if detail.CurrentStreak != 2 || detail.BestStreak != 2 || !detail.CheckedToday {
		t.Fatalf("unexpected detail: %+v", detail)
	}
	if detail.RemainingDays != 7 || detail.ElapsedDays != 2 {
		t.Fatalf("unexpected progress days: %+v", detail)
	}
	if detail.Progress <= 0.28 || detail.Progress > 0.29 {
		t.Fatalf("unexpected progress %.3f", detail.Progress)
	}

	if err := svc.Undo(second.ID); err != nil {
		t.Fatalf("undo: %v", err)
	}
	if len(sink.reversals) != 1 || sink.reversals[0].StoneLedgerID != second.StoneLedgerID {
		t.Fatalf("reversal should bind original ledger: %+v", sink.reversals)
	}
	reissued, err := svc.Checkin(goal.ID, today)
	if err != nil || reissued.ID == second.ID || reissued.StoneLedgerID == second.StoneLedgerID {
		t.Fatalf("recheckin must use fresh IDs: %+v err=%v", reissued, err)
	}
}

func TestGoalRangeHeatmapRenewArchiveAndReset(t *testing.T) {
	svc := newTestService(t)
	svc.SetAwardSink(&fakeSink{})

	goal, err := svc.Add("晨跑", 3)
	if err != nil {
		t.Fatalf("add: %v", err)
	}
	if _, err := svc.Checkin(goal.ID, dayOffset(-1)); !errors.Is(err, ErrOutOfRange) {
		t.Fatalf("pre-start should fail: %v", err)
	}
	if _, err := svc.Checkin(goal.ID, dayOffset(1)); !errors.Is(err, ErrOutOfRange) {
		t.Fatalf("future should fail: %v", err)
	}
	if _, err := svc.Checkin(goal.ID, dayOffset(0)); err != nil {
		t.Fatalf("today checkin: %v", err)
	}
	heat, err := svc.Heatmap()
	if err != nil || heat.Total != 1 || len(heat.Heatmap) != 371 {
		t.Fatalf("unexpected heatmap: total=%d cells=%d err=%v", heat.Total, len(heat.Heatmap), err)
	}

	if err := svc.Archive(goal.ID); err != nil {
		t.Fatalf("archive: %v", err)
	}
	if _, err := svc.Checkin(goal.ID, ""); !errors.Is(err, ErrGoalArchived) {
		t.Fatalf("archived goal should reject checkin: %v", err)
	}
	if err := svc.Unarchive(goal.ID); err != nil {
		t.Fatalf("unarchive: %v", err)
	}
	if err := svc.Renew(goal.ID); err != nil {
		t.Fatalf("renew: %v", err)
	}
	detail, _ := svc.Detail(goal.ID)
	if detail.Goal.StartDay != dayOffset(0) || detail.Goal.EndDay != dayOffset(2) {
		t.Fatalf("renew should reset dates: %+v", detail.Goal)
	}
	if detail.Goal.RenewCount != 1 {
		t.Fatalf("renew should count once: %+v", detail.Goal)
	}
	if len(detail.Records) != 1 {
		t.Fatalf("renew must keep history")
	}

	tx, err := svc.db.Begin()
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	if err := svc.ClearHistoryTx(tx); err != nil {
		t.Fatalf("clear history: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit: %v", err)
	}
	detail, _ = svc.Detail(goal.ID)
	if len(detail.Records) != 0 || detail.CurrentStreak != 0 {
		t.Fatalf("reset should clear history: %+v", detail)
	}
	if detail.Goal.StartDay != dayOffset(0) {
		t.Fatalf("reset should move start to today: %s", detail.Goal.StartDay)
	}
	if detail.Goal.RenewCount != 1 {
		t.Fatalf("reset should preserve renew count: %+v", detail.Goal)
	}
}

func TestRenewCountAccumulatesPerGoalAndMigratesLegacyDB(t *testing.T) {
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "renew-count.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	// 模拟旧库：建表时还没有 renew_count 列，且已有一条存量目标。
	if _, err := db.Exec(`
		CREATE TABLE checkin_goals (
			id INTEGER PRIMARY KEY AUTOINCREMENT, title TEXT NOT NULL,
			duration_days INTEGER NOT NULL, start_day TEXT NOT NULL,
			end_day TEXT NOT NULL, created_at INTEGER NOT NULL,
			archived_at INTEGER NOT NULL DEFAULT 0);
		INSERT INTO checkin_goals(title, duration_days, start_day, end_day, created_at)
		VALUES('存量目标', 3, '2026-01-01', '2026-01-03', 1)`); err != nil {
		t.Fatalf("seed legacy db: %v", err)
	}
	svc, err := NewWithDB(db)
	if err != nil {
		t.Fatalf("migrate legacy db: %v", err)
	}
	goals, err := svc.List(true)
	if err != nil || len(goals) != 1 || goals[0].Goal.RenewCount != 0 {
		t.Fatalf("legacy goal should start with zero renewals: %+v err=%v", goals, err)
	}
	for i := 1; i <= 3; i += 1 {
		if err := svc.Renew(goals[0].Goal.ID); err != nil {
			t.Fatalf("renew %d: %v", i, err)
		}
	}
	if err := svc.Renew(goals[0].Goal.ID + 99); err == nil {
		t.Fatalf("renew missing goal should fail")
	}
	detail, err := svc.Detail(goals[0].Goal.ID)
	if err != nil || detail.Goal.RenewCount != 3 {
		t.Fatalf("renew count should be 3: %+v err=%v", detail.Goal, err)
	}
	// 重启服务再次迁移，计数不应被重置。
	if _, err := NewWithDB(db); err != nil {
		t.Fatalf("reopen service: %v", err)
	}
	detail, _ = svc.Detail(goals[0].Goal.ID)
	if detail.Goal.RenewCount != 3 {
		t.Fatalf("reopen should preserve renew count: %+v", detail.Goal)
	}
}

func TestStageCreditsAreOncePerCycleAndUndoRearms(t *testing.T) {
	svc := newTestService(t)
	svc.SetAwardSink(&fakeSink{})

	goal, err := svc.Add("阶段奖励", 7)
	if err != nil {
		t.Fatalf("add: %v", err)
	}
	if _, err := svc.db.Exec("UPDATE checkin_goals SET start_day = ?, end_day = ? WHERE id = ?",
		dayOffset(-6), dayOffset(0), goal.ID); err != nil {
		t.Fatalf("shift range: %v", err)
	}
	check := func(off int, wantStone, wantCultivation int64) Record {
		t.Helper()
		rec, err := svc.Checkin(goal.ID, dayOffset(off))
		if err != nil || rec.Stone != wantStone || rec.Cultivation != wantCultivation {
			t.Fatalf("checkin %d: got %d/%d err=%v want %d/%d", off, rec.Stone, rec.Cultivation, err, wantStone, wantCultivation)
		}
		return rec
	}
	check(-6, 2, 1)
	check(-5, 2, 1)
	check(-4, 6, 3)               // 连续 3 天
	milestone := check(-3, 10, 5) // 半程 4/7
	check(-2, 2, 1)
	check(-1, 2, 1)
	last := check(0, 12, 6) // 全部 7 天完成

	if err := svc.Undo(last.ID); err != nil {
		t.Fatalf("undo completion: %v", err)
	}
	reissued := check(0, 12, 6)
	if err := svc.Undo(milestone.ID); err != nil {
		t.Fatalf("undo milestone: %v", err)
	}
	check(-3, 10, 5) // 半程重新解锁；连续 3 天仍由 -4 那次发放
	_ = reissued
}

func TestLegacyProgressSeedAndRenewReset(t *testing.T) {
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "legacy-progress.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	svc, err := NewWithDB(db)
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	svc.SetAwardSink(&fakeSink{})
	goal, err := svc.Add("存量目标", 7)
	if err != nil {
		t.Fatalf("add: %v", err)
	}
	if _, err := db.Exec("UPDATE checkin_goals SET start_day = ?, end_day = ? WHERE id = ?",
		dayOffset(-3), dayOffset(3), goal.ID); err != nil {
		t.Fatalf("shift range: %v", err)
	}
	for _, off := range []int{-2, -1, 0} {
		if _, err := svc.Checkin(goal.ID, dayOffset(off)); err != nil {
			t.Fatalf("seed checkin: %v", err)
		}
	}

	// 清掉本次运行产生的阶段状态，模拟旧版本升级首次启动。
	if _, err := db.Exec("DELETE FROM checkin_goal_progress WHERE goal_id = ?", goal.ID); err != nil {
		t.Fatalf("clear progress: %v", err)
	}
	if _, err := NewWithDB(db); err != nil {
		t.Fatalf("migrate service: %v", err)
	}
	var p goalProgress
	if err := db.QueryRow(`SELECT streak3_record_id, milestone_record_id, completion_record_id
		FROM checkin_goal_progress WHERE goal_id = ?`, goal.ID).Scan(&p.Streak3, &p.Milestone, &p.Completion); err != nil {
		t.Fatalf("read seeded progress: %v", err)
	}
	if p.Streak3 != legacyAwardedRecordID || p.Milestone != legacyAwardedRecordID || p.Completion != 0 {
		t.Fatalf("legacy seed should mark achieved without payout: %+v", p)
	}
	if err := svc.Renew(goal.ID); err != nil {
		t.Fatalf("renew: %v", err)
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM checkin_goal_progress WHERE goal_id = ?", goal.ID).Scan(&count); err != nil {
		t.Fatalf("count progress: %v", err)
	}
	if count != 0 {
		t.Fatalf("renew should clear progress for new cycle: %d", count)
	}
}

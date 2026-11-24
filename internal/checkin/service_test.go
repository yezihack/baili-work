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
	return int64(streak * 10), int64(streak * 5)
}

func (f *fakeSink) Credit(recordID, _ int64, streak int, _ string, _ int64) (Credit, error) {
	c := Credit{
		Stone:               int64(streak * 10),
		Cultivation:         int64(streak * 5),
		StoneLedgerID:       recordID*10 + 1,
		CultivationLedgerID: recordID*10 + 2,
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
	if err != nil || !first.Backfill || first.Streak != 1 || first.Stone != 10 {
		t.Fatalf("unexpected backfill: %+v err=%v", first, err)
	}
	second, err := svc.Checkin(goal.ID, today)
	if err != nil || second.Streak != 2 || second.Stone != 20 {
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
}

package todo

import (
	"errors"
	"testing"
	"time"
)

// fakeCheckinSink 记录发奖/冲正调用，金额故意用连续数放大小，便于断言快照。
type fakeCheckinSink struct {
	credits   []CheckinCredit
	reversals []CheckinRecord
}

func (f *fakeCheckinSink) PreviewCheckin(_, streak int) (int64, int64) {
	return int64(streak * 10), int64(streak * 5)
}

func (f *fakeCheckinSink) CreditCheckin(_, _ int64, _, streak int, _ string, _ int64) (CheckinCredit, error) {
	credit := CheckinCredit{
		Stone:               int64(streak * 10),
		Cultivation:         int64(streak * 5),
		StoneLedgerID:       int64(len(f.credits)*2 + 1),
		CultivationLedgerID: int64(len(f.credits)*2 + 2),
	}
	f.credits = append(f.credits, credit)
	return credit, nil
}

func (f *fakeCheckinSink) ReverseCheckin(record CheckinRecord, _ int64) error {
	f.reversals = append(f.reversals, record)
	return nil
}

func dayOffset(days int) string {
	return time.Now().AddDate(0, 0, days).Format(checkinDateLayout)
}

func TestCheckinPlanBackfillStreakAndUndo(t *testing.T) {
	svc := newTestService(t)
	sink := &fakeCheckinSink{}
	svc.SetCheckinAwardSink(sink)

	task, err := svc.Add("每日读书", 0)
	if err != nil {
		t.Fatalf("add task: %v", err)
	}
	if err := svc.SetCheckinPlan(task.ID, CheckinPeriodUnlimited); err != nil {
		t.Fatalf("set plan: %v", err)
	}
	// 开启周期默认从今天起；本用例把起点前移一天，验证补签仍受周期约束但可用。
	if _, err := svc.db.Exec("UPDATE todo_checkin_plans SET start_day = ? WHERE task_id = ?", dayOffset(-1), task.ID); err != nil {
		t.Fatalf("shift plan start: %v", err)
	}

	// 先补签昨天，再打今天：连续数为 1 → 2，奖励按当日快照递增。
	yesterday := dayOffset(-1)
	today := dayOffset(0)
	first, err := svc.Checkin(task.ID, yesterday)
	if err != nil {
		t.Fatalf("backfill: %v", err)
	}
	if !first.Backfill || first.Streak != 1 || first.Stone != 10 {
		t.Fatalf("unexpected backfill record: %+v", first)
	}
	second, err := svc.Checkin(task.ID, today)
	if err != nil {
		t.Fatalf("checkin today: %v", err)
	}
	if second.Backfill || second.Streak != 2 || second.Stone != 20 {
		t.Fatalf("unexpected today record: %+v", second)
	}
	if _, err := svc.Checkin(task.ID, today); !errors.Is(err, ErrCheckinDuplicate) {
		t.Fatalf("duplicate checkin should fail, got %v", err)
	}

	detail, err := svc.CheckinDetail(task.ID)
	if err != nil {
		t.Fatalf("detail: %v", err)
	}
	if detail.CurrentStreak != 2 || detail.BestStreak != 2 || !detail.CheckedToday {
		t.Fatalf("unexpected streak/detail: %+v", detail)
	}
	if detail.NextAward.Streak != 3 || detail.NextAward.Stone != 30 {
		t.Fatalf("unexpected next award: %+v", detail.NextAward)
	}
	if detail.RemainingDays != -1 {
		t.Fatalf("unlimited plan remaining should be -1, got %d", detail.RemainingDays)
	}

	if err := svc.UndoCheckin(second.ID); err != nil {
		t.Fatalf("undo: %v", err)
	}
	if len(sink.reversals) != 1 || sink.reversals[0].StoneLedgerID != second.StoneLedgerID {
		t.Fatalf("reversal should bind original ledger row: %+v", sink.reversals)
	}
	detail, _ = svc.CheckinDetail(task.ID)
	if detail.CurrentStreak != 1 || len(detail.Records) != 1 {
		t.Fatalf("undo should restore previous day as current: %+v", detail)
	}

	reissued, err := svc.Checkin(task.ID, today)
	if err != nil {
		t.Fatalf("recheckin after undo: %v", err)
	}
	if reissued.ID == second.ID || reissued.StoneLedgerID == second.StoneLedgerID {
		t.Fatalf("recheckin after undo must use fresh record and ledger IDs")
	}
}

func TestCheckinPlanRangeHeatmapAndReset(t *testing.T) {
	svc := newTestService(t)
	svc.SetCheckinAwardSink(&fakeCheckinSink{})

	task, err := svc.Add("三十天挑战", 0)
	if err != nil {
		t.Fatalf("add task: %v", err)
	}
	if err := svc.SetCheckinPlan(task.ID, 7); err != nil {
		t.Fatalf("set plan: %v", err)
	}
	plan, err := svc.checkinPlan(task.ID)
	if err != nil || plan == nil || plan.EndDay != dayOffset(6) {
		t.Fatalf("unexpected 7-day plan: %+v %v", plan, err)
	}
	// 周期开始前的日期不能补签，未来的日期不能提前打卡。
	if _, err := svc.Checkin(task.ID, dayOffset(-1)); !errors.Is(err, ErrCheckinOutOfRange) {
		t.Fatalf("pre-start backfill should fail: %v", err)
	}
	if _, err := svc.Checkin(task.ID, dayOffset(1)); !errors.Is(err, ErrCheckinOutOfRange) {
		t.Fatalf("future checkin should fail: %v", err)
	}
	if _, err := svc.Checkin(task.ID, dayOffset(0)); err != nil {
		t.Fatalf("checkin today: %v", err)
	}

	heat, err := svc.CheckinHeatmap()
	if err != nil || heat.Total != 1 || len(heat.Heatmap) != 371 {
		t.Fatalf("unexpected heatmap: total=%d cells=%d err=%v", heat.Total, len(heat.Heatmap), err)
	}

	// Reset 清历史但保留周期配置，并把起点挪到今天。
	tx, err := svc.db.Begin()
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	if err := svc.ClearCheckinsTx(tx); err != nil {
		t.Fatalf("clear checkins: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit: %v", err)
	}
	detail, _ := svc.CheckinDetail(task.ID)
	if len(detail.Records) != 0 || detail.CurrentStreak != 0 {
		t.Fatalf("reset should clear history: %+v", detail)
	}
	if detail.Plan == nil || detail.Plan.StartDay != dayOffset(0) {
		t.Fatalf("reset should keep plan with fresh start: %+v", detail.Plan)
	}

	if err := svc.Delete(task.ID); err != nil {
		t.Fatalf("delete task: %v", err)
	}
	var count int
	_ = svc.db.QueryRow("SELECT COUNT(*) FROM todo_checkin_plans WHERE task_id = ?", task.ID).Scan(&count)
	if count != 0 {
		t.Fatalf("task deletion should clean checkin plan")
	}
}

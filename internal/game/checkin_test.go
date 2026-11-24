package game

import (
	"database/sql"
	"testing"
)

func TestCheckinAwardIsFixedBaseWithStages(t *testing.T) {
	stone, cul := CheckinAward(99)
	if stone != CheckinBaseStone || cul != CheckinBaseCultivation {
		t.Fatalf("base award should not grow with streak: %d/%d", stone, cul)
	}
	cases := []struct {
		stages []string
		stone  int64
		cul    int64
	}{
		{[]string{CheckinStageBase}, 2, 1},
		{[]string{CheckinStageBase, CheckinStageStreak3}, 6, 3},
		{[]string{CheckinStageBase, CheckinStageMilestone}, 10, 5},
		{[]string{CheckinStageBase, CheckinStageCompletion}, 12, 6},
		{[]string{CheckinStageBase, CheckinStageStreak3, CheckinStageMilestone, CheckinStageCompletion}, 24, 12},
	}
	for _, c := range cases {
		stone, cul := CheckinAwardForStages(c.stages)
		if stone != c.stone || cul != c.cul {
			t.Fatalf("stages %v: got %d/%d want %d/%d", c.stages, stone, cul, c.stone, c.cul)
		}
	}
}

func TestCreditCheckinIsPerRecordAndReverseIsIdempotent(t *testing.T) {
	db := newTestDB(t)
	svc, err := NewWithDB(db)
	if err != nil {
		t.Fatalf("new service: %v", err)
	}

	input := CheckinCreditInput{
		RecordID: 101, GoalID: 7, Streak: 2, Day: "2026-11-24", At: 1000,
		Stages: []string{CheckinStageBase, CheckinStageStreak3},
	}
	first, err := svc.CreditCheckin(input)
	if err != nil || first.Stone != 6 || first.Cultivation != 3 {
		t.Fatalf("credit: %+v err=%v", first, err)
	}
	input.At = 2000
	again, err := svc.CreditCheckin(input)
	if err != nil || again.StoneLedgerID != first.StoneLedgerID {
		t.Fatalf("same record should reuse ledger: %+v err=%v", again, err)
	}
	input.RecordID = 102
	input.At = 2500
	reissued, err := svc.CreditCheckin(input)
	if err != nil || reissued.StoneLedgerID == first.StoneLedgerID {
		t.Fatalf("fresh record must get fresh ledger: %+v err=%v", reissued, err)
	}

	for _, c := range []CheckinCredit{first, reissued} {
		for i := 0; i < 2; i++ {
			if err := svc.ReverseCheckin(7, "2026-11-24", c.Stone, c.Cultivation,
				c.StoneLedgerID, c.CultivationLedgerID, 3000); err != nil {
				t.Fatalf("reverse: %v", err)
			}
		}
	}
	entries, _ := svc.Ledger(100)
	reversals := 0
	amounts := map[string]int64{}
	for _, e := range entries {
		if e.Reason == ReasonCheckinReversal {
			reversals++
			amounts[e.Currency] += e.Amount
		}
	}
	if reversals != 4 || amounts[CurrencyStone] != -12 || amounts[CurrencyCultivation] != -6 {
		t.Fatalf("unexpected reversals: %d %v", reversals, amounts)
	}
	profile, _ := svc.Profile()
	if profile.Stone != StarterStone || profile.Cultivation != 0 {
		t.Fatalf("reversal should net out checkin awards: %+v", profile)
	}
}

func TestResetInvokesCheckinResetHook(t *testing.T) {
	db := newTestDB(t)
	svc, err := NewWithDB(db)
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	called := false
	svc.SetCheckinReset(func(tx *sql.Tx) error {
		called = true
		_, err := tx.Exec("CREATE TABLE checkin_hook_probe(id INTEGER)")
		return err
	})
	if err := svc.Reset(); err != nil {
		t.Fatalf("reset: %v", err)
	}
	if !called {
		t.Fatalf("reset hook not called")
	}
	var name string
	if err := db.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name='checkin_hook_probe'").Scan(&name); err != nil {
		t.Fatalf("hook should run inside reset transaction: %v", err)
	}
}

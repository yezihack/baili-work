package game

import (
	"database/sql"
	"testing"
)

func TestCheckinAwardIncreasesAndCaps(t *testing.T) {
	cases := []struct {
		streak int
		stone  int64
		cul    int64
	}{
		{1, 10, 5},
		{2, 12, 6},
		{3, 14, 7},
		{6, 20, 10},
		{30, 20, 10},
	}
	for _, c := range cases {
		stone, cul := CheckinAward(1, c.streak)
		if stone != c.stone || cul != c.cul {
			t.Fatalf("streak %d: got %d/%d, want %d/%d", c.streak, stone, cul, c.stone, c.cul)
		}
	}
	if stone, _ := CheckinAward(3, 2); stone != 72 {
		t.Fatalf("priority 3 day 2 should be 72 stone, got %d", stone)
	}
}

func TestCreditCheckinIsIdempotentAndReverseAppendsOnce(t *testing.T) {
	db := newTestDB(t)
	svc, err := NewWithDB(db)
	if err != nil {
		t.Fatalf("new game service: %v", err)
	}

	first, err := svc.CreditCheckin(1001, 42, 3, 2, "2026-11-24", 1000)
	if err != nil {
		t.Fatalf("credit: %v", err)
	}
	if first.Stone != 72 || first.Cultivation != 48 {
		t.Fatalf("unexpected award: %+v", first)
	}
	again, err := svc.CreditCheckin(1001, 42, 3, 2, "2026-11-24", 2000)
	if err != nil {
		t.Fatalf("credit again: %v", err)
	}
	if again.StoneLedgerID != first.StoneLedgerID || again.CultivationLedgerID != first.CultivationLedgerID {
		t.Fatalf("same record should reuse original ledger rows: %+v vs %+v", first, again)
	}
	// 撤销后重新打卡是另一条记录，必须拿到全新流水，而不是命中旧幂等键。
	reissued, err := svc.CreditCheckin(1002, 42, 3, 2, "2026-11-24", 2500)
	if err != nil {
		t.Fatalf("credit reissued: %v", err)
	}
	if reissued.StoneLedgerID == first.StoneLedgerID {
		t.Fatalf("reissued checkin must not reuse reversed ledger row")
	}

	entries, _ := svc.Ledger(100)
	var earns int
	for _, e := range entries {
		if e.Reason == ReasonCheckin {
			earns++
		}
	}
	if earns != 4 {
		t.Fatalf("expected 4 checkin entries, got %d", earns)
	}

	for _, credit := range []CheckinCredit{first, reissued} {
		for i := 0; i < 2; i++ {
			if err := svc.ReverseCheckin(42, "2026-11-24", credit.Stone, credit.Cultivation,
				credit.StoneLedgerID, credit.CultivationLedgerID, 3000); err != nil {
				t.Fatalf("reverse: %v", err)
			}
		}
	}
	entries, _ = svc.Ledger(100)
	var reversals int
	var amounts = map[string]int64{}
	for _, e := range entries {
		if e.Reason == ReasonCheckinReversal {
			reversals++
			amounts[e.Currency] += e.Amount
		}
	}
	if reversals != 4 || amounts[CurrencyStone] != -144 || amounts[CurrencyCultivation] != -96 {
		t.Fatalf("unexpected reversals: count=%d amounts=%v", reversals, amounts)
	}

	profile, err := svc.Profile()
	if err != nil {
		t.Fatalf("profile: %v", err)
	}
	if profile.Stone != StarterStone || profile.Cultivation != 0 {
		t.Fatalf("reversal should net out checkin award: %+v", profile)
	}
}

func TestResetInvokesCheckinResetHookInsideTransaction(t *testing.T) {
	db := newTestDB(t)
	svc, err := NewWithDB(db)
	if err != nil {
		t.Fatalf("new game service: %v", err)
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
		t.Fatalf("reset should invoke checkin reset hook")
	}
	var name string
	if err := db.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name='checkin_hook_probe'").Scan(&name); err != nil {
		t.Fatalf("hook should run inside reset transaction: %v", err)
	}
}

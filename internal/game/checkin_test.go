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
		{99, 20, 10},
	}
	for _, c := range cases {
		stone, cul := CheckinAward(c.streak)
		if stone != c.stone || cul != c.cul {
			t.Fatalf("streak %d: got %d/%d want %d/%d", c.streak, stone, cul, c.stone, c.cul)
		}
	}
}

func TestCreditCheckinIsPerRecordAndReverseIsIdempotent(t *testing.T) {
	db := newTestDB(t)
	svc, err := NewWithDB(db)
	if err != nil {
		t.Fatalf("new service: %v", err)
	}

	first, err := svc.CreditCheckin(101, 7, 2, "2026-11-24", 1000)
	if err != nil || first.Stone != 12 || first.Cultivation != 6 {
		t.Fatalf("credit: %+v err=%v", first, err)
	}
	again, err := svc.CreditCheckin(101, 7, 2, "2026-11-24", 2000)
	if err != nil || again.StoneLedgerID != first.StoneLedgerID {
		t.Fatalf("same record should reuse ledger: %+v err=%v", again, err)
	}
	reissued, err := svc.CreditCheckin(102, 7, 2, "2026-11-24", 2500)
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
	if reversals != 4 || amounts[CurrencyStone] != -24 || amounts[CurrencyCultivation] != -12 {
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

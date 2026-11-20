package game

import (
	"testing"
)

// 重置只清修行进度：灵石/修为流水、兑换、中断日与专注进度清零，
// 重新播种起步灵石；奖励商店与 TODO 任务不受影响。
func TestResetClearsProgressAndKeepsRewards(t *testing.T) {
	svc, err := NewWithDB(newTestDB(t))
	if err != nil {
		t.Fatalf("new game service: %v", err)
	}
	now := nowUnix()
	if err := svc.CreditForDone([]int64{7}, func(int64) int { return 2 }, now, func(int64) int64 { return 0 }); err != nil {
		t.Fatalf("credit done: %v", err)
	}
	rewardID, err := svc.RewardAdd("测试奖励", 30, "coffee")
	if err != nil {
		t.Fatalf("add reward: %v", err)
	}
	if _, err := svc.Redeem(rewardID); err != nil {
		t.Fatalf("redeem: %v", err)
	}
	if _, err := svc.db.Exec(`INSERT INTO game_focus_progress(task_id, started_at, accrued_sec) VALUES(7, ?, ?)`, now, FocusBlockSec); err != nil {
		t.Fatalf("seed focus progress: %v", err)
	}
	if err := svc.BreakStreak(now); err != nil {
		t.Fatalf("break streak: %v", err)
	}
	svc.SetStreakSource(func() (int, int) { return 5, 9 })

	before, err := svc.Profile()
	if err != nil {
		t.Fatalf("profile before reset: %v", err)
	}
	if before.Stone != StarterStone+DoneAwards[2].Stone-30 || before.Cultivation != DoneAwards[2].Cultivation {
		t.Fatalf("unexpected profile before reset: %+v", before)
	}

	if err := svc.Reset(); err != nil {
		t.Fatalf("reset: %v", err)
	}
	after, err := svc.Profile()
	if err != nil {
		t.Fatalf("profile after reset: %v", err)
	}
	if after.Stone != StarterStone || after.Cultivation != 0 || after.Realm != "练气" {
		t.Fatalf("reset should restore starter profile, got %+v", after)
	}
	// 重置后连续完成不能继承重置前的旧任务记录，也不该显示旧的最佳天数。
	if after.CurrentStreak > 1 || after.BestStreak > 1 {
		t.Fatalf("streak should restart after reset, got %+v", after)
	}

	ledger, err := svc.Ledger(100)
	if err != nil {
		t.Fatalf("ledger after reset: %v", err)
	}
	if len(ledger) != 1 || ledger[0].Reason != ReasonStarter {
		t.Fatalf("want only one starter entry after reset, got %+v", ledger)
	}
	redemptions, err := svc.RedemptionList()
	if err != nil {
		t.Fatalf("redemptions after reset: %v", err)
	}
	if len(redemptions) != 0 {
		t.Fatalf("redemptions should be cleared, got %+v", redemptions)
	}
	var focusRows int
	if err := svc.db.QueryRow(`SELECT COUNT(*) FROM game_focus_progress`).Scan(&focusRows); err != nil {
		t.Fatalf("count focus progress: %v", err)
	}
	if focusRows != 0 {
		t.Fatalf("focus progress should be cleared, got %d rows", focusRows)
	}
	var breakRows int
	if err := svc.db.QueryRow(`SELECT COUNT(*) FROM game_streak_breaks`).Scan(&breakRows); err != nil {
		t.Fatalf("count breaks: %v", err)
	}
	if breakRows != 0 {
		t.Fatalf("streak breaks should be cleared, got %d rows", breakRows)
	}
	rewards, err := svc.RewardList(false)
	if err != nil {
		t.Fatalf("rewards after reset: %v", err)
	}
	found := false
	for _, reward := range rewards {
		if reward.Title == "测试奖励" {
			found = true
		}
	}
	if !found {
		t.Fatalf("reset must keep reward store, got %+v", rewards)
	}

	// 重置后再次完成同一任务同一天，应能重新记账（幂等键随流水一起清空）。
	if err := svc.CreditForDone([]int64{7}, func(int64) int { return 1 }, now, func(int64) int64 { return 0 }); err != nil {
		t.Fatalf("credit again after reset: %v", err)
	}
	again, err := svc.Profile()
	if err != nil {
		t.Fatalf("profile after re-credit: %v", err)
	}
	if again.Stone != StarterStone+DoneAwards[1].Stone || again.Cultivation != DoneAwards[1].Cultivation {
		t.Fatalf("re-credit after reset failed: %+v", again)
	}

	// 连续重置不重复发起步灵石。
	if err := svc.Reset(); err != nil {
		t.Fatalf("reset twice: %v", err)
	}
	entries, err := svc.Ledger(100)
	if err != nil {
		t.Fatalf("ledger after second reset: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("starter should be granted exactly once per reset, got %d entries", len(entries))
	}
}

package game

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"github.com/yezihack/baili-work/internal/todo"
)

func newTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "game-test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

// ledgerWithoutStarter 过滤掉启动播种的起步笔，便于断言「某操作未产生额外流水」。
func ledgerWithoutStarter(entries []LedgerEntry) []LedgerEntry {
	out := make([]LedgerEntry, 0, len(entries))
	for _, e := range entries {
		if e.Reason != ReasonStarter {
			out = append(out, e)
		}
	}
	return out
}

func TestMigrateIsIdempotentOnSharedBailiWorkDB(t *testing.T) {
	db := newTestDB(t)

	// 共用连接：先把 TODO 表建在同一个库里
	if _, err := todo.NewWithDB(db); err != nil {
		t.Fatalf("init todo schema: %v", err)
	}

	svc, err := NewWithDB(db)
	if err != nil {
		t.Fatalf("new game service: %v", err)
	}
	if err := svc.Migrate(); err != nil {
		t.Fatalf("migrate again must be idempotent: %v", err)
	}

	// 两张域的表都在同一个库，且 TODO 数据未受影响
	var name string
	if err := db.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name='todos'").Scan(&name); err != nil {
		t.Fatalf("todos table missing after game migrate: %v", err)
	}
	if err := db.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name='game_ledger'").Scan(&name); err != nil {
		t.Fatalf("game_ledger table missing: %v", err)
	}

	if _, err := svc.Profile(); err != nil {
		t.Fatalf("profile to materialize starter: %v", err)
	}
	entries, err := svc.Ledger(10)
	if err != nil {
		t.Fatalf("ledger on fresh db: %v", err)
	}
	if len(entries) != 1 || entries[0].Reason != ReasonStarter {
		t.Fatalf("fresh game db should have exactly one starter entry, got %+v", entries)
	}
}

// seedEntry 直接向流水账写一笔，用于测试 Profile 的派生行为（fixture，不替代公开接口断言）。
func seedEntry(t *testing.T, svc *Service, at int64, currency string, amount int64, reason, idem string) {
	t.Helper()
	_, err := svc.db.Exec(`
		INSERT INTO game_ledger(at, kind, currency, amount, reason, ref_type, ref_id, idem_key, priority, meta)
		VALUES(?, 'earn', ?, ?, ?, 'system', 0, ?, 0, '')`, at, currency, amount, reason, idem)
	if err != nil {
		t.Fatalf("seed ledger: %v", err)
	}
}

func TestProfileStartsWithStarterStoneAndIsIdempotent(t *testing.T) {
	svc, err := NewWithDB(newTestDB(t))
	if err != nil {
		t.Fatalf("new game service: %v", err)
	}

	p1, err := svc.Profile()
	if err != nil {
		t.Fatalf("profile: %v", err)
	}
	if p1.Stone != StarterStone || p1.Cultivation != 0 {
		t.Fatalf("fresh profile: stone=%d cultivation=%d, want %d/0", p1.Stone, p1.Cultivation, StarterStone)
	}
	if p1.Realm != "练气" || p1.RealmIndex != 0 {
		t.Fatalf("fresh realm: %s/%d", p1.Realm, p1.RealmIndex)
	}

	p2, err := svc.Profile()
	if err != nil {
		t.Fatalf("profile again: %v", err)
	}
	if p2.Stone != StarterStone {
		t.Fatalf("starter stone should be granted once, got %d", p2.Stone)
	}
	entries, _ := svc.Ledger(100)
	if len(entries) != 1 || entries[0].Reason != ReasonStarter {
		t.Fatalf("want exactly one starter entry, got %d entries: %+v", len(entries), entries)
	}
}

func TestProfileDerivesTotalsAndRealmBoundaries(t *testing.T) {
	svc, err := NewWithDB(newTestDB(t))
	if err != nil {
		t.Fatalf("new game service: %v", err)
	}
	// 先消化起步笔，避免干扰派生断言
	if _, err := svc.Profile(); err != nil {
		t.Fatalf("init profile: %v", err)
	}

	seedEntry(t, svc, 100, CurrencyStone, 200, ReasonTaskDone, "s1")
	seedEntry(t, svc, 101, CurrencyCultivation, 450, ReasonTaskDone, "c1")
	// 模拟一笔消费（负数）验证余额是净额派生
	_, err = svc.db.Exec(`INSERT INTO game_ledger(at,kind,currency,amount,reason,ref_type,ref_id,idem_key,priority,meta)
		VALUES(102,'spend','stone',-30,'redeem','redemption',1,'sp1',0,'')`)
	if err != nil {
		t.Fatalf("seed spend: %v", err)
	}

	p, err := svc.Profile()
	if err != nil {
		t.Fatalf("profile: %v", err)
	}
	if p.Stone != StarterStone+200-30 {
		t.Fatalf("stone=%d, want %d", p.Stone, StarterStone+200-30)
	}
	if p.Cultivation != 450 {
		t.Fatalf("cultivation=%d, want 450", p.Cultivation)
	}
	if p.Realm != "结丹" || p.RealmIndex != 2 {
		t.Fatalf("realm=%s/%d, want 结丹/2", p.Realm, p.RealmIndex)
	}
	if p.NextRealmAt != 3200 {
		t.Fatalf("nextRealmAt=%d, want 3200", p.NextRealmAt)
	}
	if p.RealmProgress <= 0 || p.RealmProgress >= 1 {
		t.Fatalf("realmProgress=%f, want (0,1)", p.RealmProgress)
	}
}

func TestProfileRealmThresholds(t *testing.T) {
	cases := []struct {
		cultivation int64
		realm       string
		index       int
		next        int64
	}{
		{0, "练气", 0, 100},
		{99, "练气", 0, 100},
		{100, "筑基", 1, 400},
		{399, "筑基", 1, 400},
		{400, "结丹", 2, 3200},
		{3199, "结丹", 2, 3200},
		{3200, "元婴", 3, 51200},
		{51199, "元婴", 3, 51200},
		{51200, "化神", 4, 0},
		{60000, "化神", 4, 0},
	}
	for _, tc := range cases {
		svc, err := NewWithDB(newTestDB(t))
		if err != nil {
			t.Fatalf("new game service: %v", err)
		}
		if _, err := svc.Profile(); err != nil {
			t.Fatalf("init profile: %v", err)
		}
		seedEntry(t, svc, 10, CurrencyCultivation, tc.cultivation, ReasonTaskDone, "c")
		p, err := svc.Profile()
		if err != nil {
			t.Fatalf("profile: %v", err)
		}
		if p.Realm != tc.realm || p.RealmIndex != tc.index || p.NextRealmAt != tc.next {
			t.Fatalf("cultivation=%d: got %s/%d/next=%d, want %s/%d/next=%d",
				tc.cultivation, p.Realm, p.RealmIndex, p.NextRealmAt, tc.realm, tc.index, tc.next)
		}
	}
}

func TestCreditForDoneAwardsByPriorityAndCascadesInOneCall(t *testing.T) {
	svc, err := NewWithDB(newTestDB(t))
	if err != nil {
		t.Fatalf("new game service: %v", err)
	}
	priorities := map[int64]int{1: 1, 2: 2, 3: 3}
	noDue := func(int64) int64 { return 0 }
	doneAt := int64(1_700_000_000)

	if err := svc.CreditForDone([]int64{1, 2, 3}, func(id int64) int { return priorities[id] }, doneAt, noDue); err != nil {
		t.Fatalf("credit done: %v", err)
	}
	p, err := svc.Profile()
	if err != nil {
		t.Fatalf("profile: %v", err)
	}
	// 级联三个任务一次发放：10+25+60 灵石，5+15+40 修为；未触发 starter（流水已非空）
	if p.Stone != StarterStone+95 || p.Cultivation != 60 {
		t.Fatalf("stone=%d cultivation=%d, want %d/60", p.Stone, p.Cultivation, StarterStone+95)
	}
	entries, _ := svc.Ledger(100)
	if len(entries) != 7 {
		t.Fatalf("want 7 entries (1 starter + 2 per task), got %d", len(entries))
	}
	for _, e := range entries {
		if e.Reason == ReasonStarter {
			continue
		}
		if e.Reason != ReasonTaskDone || e.RefType != RefTypeTodo || e.At != doneAt {
			t.Fatalf("bad entry: %+v", e)
		}
	}
}

func TestCreditForDoneIsIdempotentPerTaskAcrossDays(t *testing.T) {
	svc, err := NewWithDB(newTestDB(t))
	if err != nil {
		t.Fatalf("new game service: %v", err)
	}
	priorities := map[int64]int{7: 3}
	noDue := func(int64) int64 { return 0 }
	day1 := int64(1_700_000_000)

	credit := func(at int64) {
		t.Helper()
		if err := svc.CreditForDone([]int64{7}, func(id int64) int { return priorities[id] }, at, noDue); err != nil {
			t.Fatalf("credit done at %d: %v", at, err)
		}
	}
	credit(day1)
	credit(day1 + 3600)    // 同日重复：不重发
	credit(day1 + 24*3600) // 取消完成后跨天再完成：同样不重发
	p, _ := svc.Profile()
	if p.Stone != StarterStone+60 || p.Cultivation != 40 {
		t.Fatalf("repeat across days: stone=%d cultivation=%d, want %d/40", p.Stone, p.Cultivation, StarterStone+60)
	}
	entries, _ := svc.Ledger(100)
	if len(entries) != 3 { // 1 starter + 2 per task
		t.Fatalf("want 3 entries, got %d", len(entries))
	}
}

func TestCreditForDoneRecognizesLegacyDayKey(t *testing.T) {
	svc, err := NewWithDB(newTestDB(t))
	if err != nil {
		t.Fatalf("new game service: %v", err)
	}
	// 老版本按「任务 + 自然日」发过一笔，升级后不能因为键格式不同再补发。
	if _, err := svc.db.Exec(`
		INSERT INTO game_ledger(at,kind,currency,amount,reason,ref_type,ref_id,idem_key,priority,meta)
		VALUES(?, 'earn', 'stone', 10, 'task_done', 'todo', 9, 'done:9:2023-11-14:stone', 1, '')`,
		int64(1_700_000_000)); err != nil {
		t.Fatalf("seed legacy row: %v", err)
	}
	if err := svc.CreditForDone([]int64{9}, func(int64) int { return 1 }, 1_700_000_000+48*3600, func(int64) int64 { return 0 }); err != nil {
		t.Fatalf("credit after upgrade: %v", err)
	}
	p, _ := svc.Profile()
	if p.Stone != StarterStone+10 || p.Cultivation != 5 {
		t.Fatalf("legacy key should still count as paid: stone=%d cultivation=%d", p.Stone, p.Cultivation)
	}
}

func TestReverseDuplicateDoneAwardsAppendsOnce(t *testing.T) {
	svc, err := NewWithDB(newTestDB(t))
	if err != nil {
		t.Fatalf("new game service: %v", err)
	}
	base := int64(1_700_000_000)
	for i, pair := range []struct {
		currency string
		amount   int64
	}{{"stone", 10}, {"cultivation", 5}} {
		day := base + int64(i)*24*3600
		for j := 0; j < 2; j++ {
			at := day + int64(j)*3600
			key := fmt.Sprintf("done:7:%d:%s", at, pair.currency)
			if _, err := svc.db.Exec(`
				INSERT INTO game_ledger(at,kind,currency,amount,reason,ref_type,ref_id,idem_key,priority,meta)
				VALUES(?, 'earn', ?, ?, 'task_done', 'todo', 7, ?, 1, '')`,
				at, pair.currency, pair.amount, key); err != nil {
				t.Fatalf("seed duplicate: %v", err)
			}
		}
	}

	// 冲正两次，第二次靠 idem_key 去重，不应再产生负数流水。
	for i := 0; i < 2; i++ {
		if err := svc.reverseDuplicateDoneAwards(); err != nil {
			t.Fatalf("reverse #%d: %v", i, err)
		}
	}
	p, _ := svc.Profile()
	if p.Stone != StarterStone+10 || p.Cultivation != 5 {
		t.Fatalf("duplicates should be reversed once: stone=%d cultivation=%d", p.Stone, p.Cultivation)
	}
	var reversals int
	if err := svc.db.QueryRow(`SELECT COUNT(*) FROM game_ledger WHERE reason = ?`, ReasonTaskDoneReversal).Scan(&reversals); err != nil {
		t.Fatalf("count reversals: %v", err)
	}
	if reversals != 2 {
		t.Fatalf("want 2 reversal entries, got %d", reversals)
	}
}

func TestCreditForDoneOnTimeBonus(t *testing.T) {
	svc, err := NewWithDB(newTestDB(t))
	if err != nil {
		t.Fatalf("new game service: %v", err)
	}
	doneAt := int64(1_700_000_000)
	// 任务1：在截止前完成 → 灵石 10*1.2=12；任务2：逾期完成 → 灵石 25，无加成
	due := map[int64]int64{1: doneAt + 100, 2: doneAt - 100}
	priorities := map[int64]int{1: 1, 2: 2}
	if err := svc.CreditForDone([]int64{1, 2}, func(id int64) int { return priorities[id] }, doneAt,
		func(id int64) int64 { return due[id] }); err != nil {
		t.Fatalf("credit done: %v", err)
	}
	p, _ := svc.Profile()
	if p.Stone != StarterStone+12+25 {
		t.Fatalf("stone=%d, want %d (on-time bonus)", p.Stone, StarterStone+37)
	}
	if p.Cultivation != 5+15 {
		t.Fatalf("cultivation=%d, want 20 (no bonus)", p.Cultivation)
	}
}

func TestCreditForDoneUnknownPriorityFallsBackToLowest(t *testing.T) {
	svc, err := NewWithDB(newTestDB(t))
	if err != nil {
		t.Fatalf("new game service: %v", err)
	}
	if err := svc.CreditForDone([]int64{9}, func(int64) int { return 99 }, 1_700_000_000, func(int64) int64 { return 0 }); err != nil {
		t.Fatalf("credit done: %v", err)
	}
	p, _ := svc.Profile()
	if p.Stone != StarterStone+10 || p.Cultivation != 5 {
		t.Fatalf("stone=%d cultivation=%d, want %d/5", p.Stone, p.Cultivation, StarterStone+10)
	}
}

func TestCreditForFocusPaysPerCompletedBlock(t *testing.T) {
	svc, err := NewWithDB(newTestDB(t))
	if err != nil {
		t.Fatalf("new game service: %v", err)
	}
	// 第一次 12 小时：不足 24 小时，只累计不发
	if err := svc.CreditForFocus(42, 1_700_000_000, 12*60*60); err != nil {
		t.Fatalf("credit focus: %v", err)
	}
	p, _ := svc.Profile()
	if p.Stone != StarterStone || p.Cultivation != 0 {
		t.Fatalf("未满一块不应发奖: %+v", p)
	}
	// 第二次再 12 小时：累计满 24 小时，发 1 灵石 + 1 修为
	if err := svc.CreditForFocus(42, 1_700_004_200, 12*60*60); err != nil {
		t.Fatalf("credit focus again: %v", err)
	}
	p, _ = svc.Profile()
	if p.Stone != StarterStone+FocusStone || p.Cultivation != FocusCultivation {
		t.Fatalf("stone=%d cultivation=%d, want %d/%d", p.Stone, p.Cultivation, StarterStone+FocusStone, FocusCultivation)
	}
	entries, _ := svc.Ledger(100)
	if len(entries) != 3 {
		t.Fatalf("want 3 entries (1 starter + 2 currency), got %d", len(entries))
	}
	for _, e := range entries {
		if e.Reason == ReasonStarter {
			continue
		}
		if e.Reason != ReasonFocus || e.RefType != RefTypeTodo || e.RefID != 42 {
			t.Fatalf("bad focus entry: %+v", e)
		}
	}
}

func TestCreditForFocusIsIdempotentPerSession(t *testing.T) {
	svc, err := NewWithDB(newTestDB(t))
	if err != nil {
		t.Fatalf("new game service: %v", err)
	}
	startedAt := int64(1_700_000_000)
	if err := svc.CreditForFocus(42, startedAt, 24*60*60); err != nil {
		t.Fatalf("credit focus: %v", err)
	}
	// 同一会话重复结算：不重复累计、不重复发奖
	if err := svc.CreditForFocus(42, startedAt, 24*60*60); err != nil {
		t.Fatalf("credit focus again: %v", err)
	}
	p, _ := svc.Profile()
	if p.Stone != StarterStone+FocusStone || p.Cultivation != FocusCultivation {
		t.Fatalf("stone=%d cultivation=%d, want %d/%d", p.Stone, p.Cultivation, StarterStone+FocusStone, FocusCultivation)
	}
}

func TestCreditForFocusNoBonusForShortSession(t *testing.T) {
	svc, err := NewWithDB(newTestDB(t))
	if err != nil {
		t.Fatalf("new game service: %v", err)
	}
	// 差 1 秒不足一块：不发奖，但进度要如实累计，供下次会话接着算
	short := int64(24*60*60 - 1)
	if err := svc.CreditForFocus(42, 1_700_000_000, short); err != nil {
		t.Fatalf("credit focus: %v", err)
	}
	entries, _ := svc.Ledger(100)
	if extra := ledgerWithoutStarter(entries); len(extra) != 0 {
		t.Fatalf("short session should not create any ledger entry, got %+v", extra)
	}
	p, _ := svc.Profile()
	if p.Stone != StarterStone {
		t.Fatalf("stone=%d, want starter only", p.Stone)
	}
	var accrued int64
	if err := svc.db.QueryRow(`SELECT accrued_sec FROM game_focus_progress WHERE task_id=42`).Scan(&accrued); err != nil {
		t.Fatalf("read focus progress: %v", err)
	}
	if accrued != short {
		t.Fatalf("accrued=%d, want %d", accrued, short)
	}
}

func TestRewardCRUDArchiveAndPresetSeeding(t *testing.T) {
	svc, err := NewWithDB(newTestDB(t))
	if err != nil {
		t.Fatalf("new game service: %v", err)
	}
	// 预置项已由 Migrate 写入；具体条目数允许后续调整，但至少要有一项
	presets, err := svc.RewardList(false)
	if err != nil {
		t.Fatalf("list presets: %v", err)
	}
	if len(presets) == 0 {
		t.Fatalf("expected seeded preset rewards")
	}
	for _, r := range presets {
		if !r.Preset {
			t.Fatalf("seeded reward should be preset: %+v", r)
		}
	}

	id, err := svc.RewardAdd("自定义奖励", 30, "gift")
	if err != nil {
		t.Fatalf("add reward: %v", err)
	}
	if err := svc.RewardUpdate(id, "改名奖励", 40, "star", false); err != nil {
		t.Fatalf("update reward: %v", err)
	}
	list, _ := svc.RewardList(false)
	var found Reward
	for _, r := range list {
		if r.ID == id {
			found = r
		}
	}
	if found.Title != "改名奖励" || found.Cost != 40 || found.Icon != "star" || found.Preset {
		t.Fatalf("updated reward: %+v", found)
	}

	if err := svc.RewardArchive(id); err != nil {
		t.Fatalf("archive reward: %v", err)
	}
	list, _ = svc.RewardList(false)
	for _, r := range list {
		if r.ID == id {
			t.Fatalf("archived reward should be hidden by default")
		}
	}
	withArchived, _ := svc.RewardList(true)
	for _, r := range withArchived {
		if r.ID == id && !r.Archived {
			t.Fatalf("archived reward should show Archived=true")
		}
	}
}

func TestRewardAddRejectsInvalidInput(t *testing.T) {
	svc, err := NewWithDB(newTestDB(t))
	if err != nil {
		t.Fatalf("new game service: %v", err)
	}
	if _, err := svc.RewardAdd("  ", 10, ""); err == nil {
		t.Fatalf("blank title should be rejected")
	}
	if _, err := svc.RewardAdd("免费", 0, ""); err == nil {
		t.Fatalf("zero cost should be rejected")
	}
	if _, err := svc.RewardAdd("负价", -1, ""); err == nil {
		t.Fatalf("negative cost should be rejected")
	}
}

func TestRedeemDeductsStoneAndCreatesPendingRedemption(t *testing.T) {
	svc, err := NewWithDB(newTestDB(t))
	if err != nil {
		t.Fatalf("new game service: %v", err)
	}
	id, err := svc.RewardAdd("测试奖励", 60, "gift")
	if err != nil {
		t.Fatalf("add reward: %v", err)
	}
	// 起步灵石 50 不足以兑换 60，先补一笔使余额达到 150
	seedEntry(t, svc, 100, CurrencyStone, 100, ReasonTaskDone, "seed-stone")

	r, err := svc.Redeem(id)
	if err != nil {
		t.Fatalf("redeem: %v", err)
	}
	if r.Status != RedemptionPending || r.Cost != 60 || r.Title != "测试奖励" || r.ID == 0 {
		t.Fatalf("bad redemption: %+v", r)
	}
	p, _ := svc.Profile()
	if p.Stone != StarterStone+100-60 {
		t.Fatalf("stone=%d, want %d", p.Stone, StarterStone+100-60)
	}
	entries, _ := svc.Ledger(100)
	var spends int
	for _, e := range entries {
		if e.Kind == KindSpend && e.Reason == ReasonRedeem && e.Amount == -60 && e.RefType == RefTypeRedemption && e.RefID == r.ID {
			spends++
		}
	}
	if spends != 1 {
		t.Fatalf("want exactly one spend entry, got %d", spends)
	}

	list, err := svc.RedemptionList()
	if err != nil {
		t.Fatalf("redemption list: %v", err)
	}
	if len(list) != 1 || list[0].Status != RedemptionPending {
		t.Fatalf("bad redemption list: %+v", list)
	}

	if err := svc.RedemptionFulfill(r.ID); err != nil {
		t.Fatalf("fulfill: %v", err)
	}
	list, _ = svc.RedemptionList()
	if list[0].Status != RedemptionFulfilled || list[0].FulfilledAt == 0 {
		t.Fatalf("redemption not fulfilled: %+v", list[0])
	}
}

func TestRedeemRejectsInsufficientBalanceAtomically(t *testing.T) {
	svc, err := NewWithDB(newTestDB(t))
	if err != nil {
		t.Fatalf("new game service: %v", err)
	}
	id, err := svc.RewardAdd("太贵", StarterStone+1, "gift")
	if err != nil {
		t.Fatalf("add reward: %v", err)
	}
	if _, err := svc.Redeem(id); err == nil {
		t.Fatalf("insufficient balance must be rejected")
	}
	p, _ := svc.Profile()
	if p.Stone != StarterStone {
		t.Fatalf("stone changed after failed redeem: %d", p.Stone)
	}
	list, _ := svc.RedemptionList()
	if len(list) != 0 {
		t.Fatalf("failed redeem must not create redemption, got %d", len(list))
	}
	entries, _ := svc.Ledger(100)
	for _, e := range entries {
		if e.Kind == KindSpend {
			t.Fatalf("failed redeem must not create spend entry: %+v", e)
		}
	}
}

func TestRedeemTwiceCreatesTwoRedemptionsAndDeductsTwice(t *testing.T) {
	svc, err := NewWithDB(newTestDB(t))
	if err != nil {
		t.Fatalf("new game service: %v", err)
	}
	id, err := svc.RewardAdd("奖励", 20, "gift")
	if err != nil {
		t.Fatalf("add reward: %v", err)
	}
	r1, err := svc.Redeem(id)
	if err != nil {
		t.Fatalf("redeem: %v", err)
	}
	r2, err := svc.Redeem(id)
	if err != nil {
		t.Fatalf("redeem again: %v", err)
	}
	if r2.ID == r1.ID {
		t.Fatalf("each redeem should create its own redemption record")
	}
	p, _ := svc.Profile()
	if p.Stone != StarterStone-40 {
		t.Fatalf("stone should be deducted twice, got %d", p.Stone)
	}
	list, _ := svc.RedemptionList()
	if len(list) != 2 {
		t.Fatalf("want two redemptions, got %d", len(list))
	}
}

func TestRedeemRejectsArchivedOrMissingReward(t *testing.T) {
	svc, err := NewWithDB(newTestDB(t))
	if err != nil {
		t.Fatalf("new game service: %v", err)
	}
	id, _ := svc.RewardAdd("奖励", 10, "gift")
	if err := svc.RewardArchive(id); err != nil {
		t.Fatalf("archive: %v", err)
	}
	if _, err := svc.Redeem(id); err == nil {
		t.Fatalf("archived reward must not be redeemable")
	}
	if _, err := svc.Redeem(99999); err == nil {
		t.Fatalf("missing reward must not be redeemable")
	}
}

func TestProfileUsesInjectedStreakSource(t *testing.T) {
	svc, err := NewWithDB(newTestDB(t))
	if err != nil {
		t.Fatalf("new game service: %v", err)
	}
	svc.SetStreakSource(func() (int, int) { return 7, 21 })
	p, err := svc.Profile()
	if err != nil {
		t.Fatalf("profile: %v", err)
	}
	if p.CurrentStreak != 7 || p.BestStreak != 21 {
		t.Fatalf("streak=%d/%d, want 7/21", p.CurrentStreak, p.BestStreak)
	}
}

func TestBreakStreakZeroesCurrentWhenTodayOrYesterday(t *testing.T) {
	now := time.Now()
	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).Unix()
	yesterday := dayStart - 1
	twoDaysAgo := dayStart - 24*3600 - 1

	cases := []struct {
		name       string
		breakAt    int64
		wantStreak int
	}{
		{"today", now.Unix(), 0},
		{"yesterday", yesterday, 0},
		{"two days ago", twoDaysAgo, 7},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc, err := NewWithDB(newTestDB(t))
			if err != nil {
				t.Fatalf("new game service: %v", err)
			}
			svc.SetStreakSource(func() (int, int) { return 7, 21 })
			if err := svc.BreakStreak(tc.breakAt); err != nil {
				t.Fatalf("break streak: %v", err)
			}
			p, _ := svc.Profile()
			if p.CurrentStreak != tc.wantStreak {
				t.Fatalf("current streak=%d, want %d", p.CurrentStreak, tc.wantStreak)
			}
			if p.BestStreak != 21 {
				t.Fatalf("best streak should be preserved, got %d", p.BestStreak)
			}
		})
	}
}

// BreakStreak 不写流水账，因此中断不产生任何灵石/修为变动，也不污染流水 UI。
func TestBreakStreakDoesNotTouchLedger(t *testing.T) {
	svc, err := NewWithDB(newTestDB(t))
	if err != nil {
		t.Fatalf("new game service: %v", err)
	}
	if err := svc.BreakStreak(time.Now().Unix()); err != nil {
		t.Fatalf("break streak: %v", err)
	}
	entries, _ := svc.Ledger(100)
	if extra := ledgerWithoutStarter(entries); len(extra) != 0 {
		t.Fatalf("break should not create ledger entries, got %+v", extra)
	}
	p, _ := svc.Profile()
	if p.Stone != StarterStone || p.Cultivation != 0 {
		t.Fatalf("break should not change balances: stone=%d cultivation=%d", p.Stone, p.Cultivation)
	}
}

package app

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/rs/zerolog"

	"github.com/yezihack/baili-work/internal/game"
	"github.com/yezihack/baili-work/internal/store"
)

// newGameTestApp 装配一个带真实共享库的 App，仅填充修行 API 需要的依赖。
func newGameTestApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "game.db"), nil)
	if err != nil {
		t.Fatalf("打开测试库失败: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	gameSvc, err := game.NewWithDB(st.DB())
	if err != nil {
		t.Fatalf("初始化修行服务失败: %v", err)
	}
	return &App{store: st, game: gameSvc, log: zerolog.Nop()}, st
}

// 新用户的档案应有起步灵石、练气境界，重复读取不重复发放。
func TestGameProfileStarterIsIdempotent(t *testing.T) {
	a, _ := newGameTestApp(t)

	first, err := a.GameProfile()
	if err != nil {
		t.Fatalf("读取修行档案失败: %v", err)
	}
	if first.Stone != game.StarterStone || first.Cultivation != 0 || first.Realm != "练气" {
		t.Fatalf("新用户档案不正确: %+v", first)
	}

	second, err := a.GameProfile()
	if err != nil {
		t.Fatalf("再次读取修行档案失败: %v", err)
	}
	if second != first {
		t.Fatalf("重复读取不应改变档案: first=%+v second=%+v", first, second)
	}

	entries, err := a.GameLedger(100)
	if err != nil {
		t.Fatalf("读取灵石流水失败: %v", err)
	}
	starters := 0
	for _, e := range entries {
		if e.Reason == game.ReasonStarter {
			starters++
		}
	}
	if starters != 1 {
		t.Fatalf("起步灵石应只发一次，实际 %d 笔", starters)
	}
}

// 本地数据库不可用时，全部修行 API 明确报错而不是空跑。
func TestGameMethodsRejectUnavailableService(t *testing.T) {
	a := &App{log: zerolog.Nop()}

	checks := []struct {
		name string
		call func() error
	}{
		{"GameProfile", func() error { _, err := a.GameProfile(); return err }},
		{"GameLedger", func() error { _, err := a.GameLedger(10); return err }},
		{"GameRewardList", func() error { _, err := a.GameRewardList(false); return err }},
		{"GameRewardAdd", func() error { return a.GameRewardAdd("奖励", 10, "") }},
		{"GameRewardUpdate", func() error { return a.GameRewardUpdate(1, "奖励", 10, "", false) }},
		{"GameRedeem", func() error { _, err := a.GameRedeem(1); return err }},
		{"GameRedemptionList", func() error { _, err := a.GameRedemptionList(); return err }},
		{"GameRedemptionFulfill", func() error { return a.GameRedemptionFulfill(1) }},
		{"GameReset", func() error { return a.GameReset() }},
	}
	for _, c := range checks {
		if err := c.call(); !errors.Is(err, errGameUnavailable) {
			t.Errorf("%s 应返回 errGameUnavailable，实际: %v", c.name, err)
		}
	}
}

// 奖励的新增/修改/兑换/兑现全链路，扣款落在灵石余额与流水上。
func TestGameRewardRedeemAndFulfill(t *testing.T) {
	a, _ := newGameTestApp(t)

	if err := a.GameRewardAdd("自定义奖励", 40, "coffee"); err != nil {
		t.Fatalf("新增奖励失败: %v", err)
	}
	list, err := a.GameRewardList(false)
	if err != nil {
		t.Fatalf("读取奖励列表失败: %v", err)
	}
	if len(list) != 5 {
		t.Fatalf("应含 4 个预置 + 1 个自定义奖励，实际 %d", len(list))
	}
	reward := list[len(list)-1]
	if reward.Title != "自定义奖励" || reward.Cost != 40 {
		t.Fatalf("新增奖励内容不正确: %+v", reward)
	}

	if err := a.GameRewardUpdate(reward.ID, "午休", 30, "sun", false); err != nil {
		t.Fatalf("修改奖励失败: %v", err)
	}
	red, err := a.GameRedeem(reward.ID)
	if err != nil {
		t.Fatalf("兑换失败: %v", err)
	}
	if red.Status != game.RedemptionPending || red.Cost != 30 || red.Title != "午休" {
		t.Fatalf("兑换记录不正确: %+v", red)
	}

	profile, err := a.GameProfile()
	if err != nil {
		t.Fatalf("读取档案失败: %v", err)
	}
	if profile.Stone != game.StarterStone-30 {
		t.Fatalf("兑换应扣 30 灵石，实际 %d", profile.Stone)
	}

	if err := a.GameRedemptionFulfill(red.ID); err != nil {
		t.Fatalf("标记已兑现失败: %v", err)
	}
	redemptions, err := a.GameRedemptionList()
	if err != nil {
		t.Fatalf("读取兑换记录失败: %v", err)
	}
	if len(redemptions) != 1 || redemptions[0].Status != game.RedemptionFulfilled {
		t.Fatalf("兑现状态未落库: %+v", redemptions)
	}
}

// 只有写方法广播 game:updated；读方法与失败的写操作不广播。
func TestGameWriteMethodsEmitUpdated(t *testing.T) {
	a, _ := newGameTestApp(t)

	old := emitEvent
	var events []string
	emitEvent = func(_ context.Context, name string, _ ...interface{}) {
		events = append(events, name)
	}
	defer func() { emitEvent = old }()
	// 测试替身就位后才让 ctx 非空，避免走到真实 Wails runtime（普通 ctx 会 fatal）。
	a.ctx = context.Background()

	if _, err := a.GameProfile(); err != nil {
		t.Fatalf("GameProfile: %v", err)
	}
	if _, err := a.GameLedger(10); err != nil {
		t.Fatalf("GameLedger: %v", err)
	}
	if _, err := a.GameRewardList(false); err != nil {
		t.Fatalf("GameRewardList: %v", err)
	}
	if _, err := a.GameRedemptionList(); err != nil {
		t.Fatalf("GameRedemptionList: %v", err)
	}
	if len(events) != 0 {
		t.Fatalf("读方法不应广播事件，实际: %v", events)
	}

	// 失败的写操作不广播
	if err := a.GameRewardAdd("", 10, ""); err == nil {
		t.Fatal("空标题应报错")
	}
	if len(events) != 0 {
		t.Fatalf("失败的写操作不应广播事件，实际: %v", events)
	}

	steps := []struct {
		name string
		call func() error
	}{
		{"GameRewardAdd", func() error { return a.GameRewardAdd("写操作奖励", 10, "") }},
		{"GameRewardUpdate", func() error { return a.GameRewardUpdate(1, "写操作奖励", 10, "", false) }},
		{"GameRedeem", func() error { _, err := a.GameRedeem(1); return err }},
		{"GameRedemptionFulfill", func() error { return a.GameRedemptionFulfill(1) }},
	}
	for _, s := range steps {
		if err := s.call(); err != nil {
			t.Fatalf("%s: %v", s.name, err)
		}
	}
	if len(events) != len(steps) {
		t.Fatalf("应广播 %d 次，实际 %d 次: %v", len(steps), len(events), events)
	}
	for _, name := range events {
		if name != "game:updated" {
			t.Fatalf("事件名应为 game:updated，实际 %q", name)
		}
	}
}

package app

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/rs/zerolog"

	"github.com/yezihack/baili-work/internal/game"
	"github.com/yezihack/baili-work/internal/store"
	"github.com/yezihack/baili-work/internal/todo"
)

// newGameAwardTestApp 装配带真实共享库的 TODO + 修行服务，并接上 App 侧适配器。
func newGameAwardTestApp(t *testing.T) (*App, *todo.Service, *game.Service) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "award.db"), nil)
	if err != nil {
		t.Fatalf("打开测试库失败: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	gameSvc, err := game.NewWithDB(st.DB())
	if err != nil {
		t.Fatalf("初始化修行服务失败: %v", err)
	}
	todoSvc, err := todo.NewWithDB(st.DB())
	if err != nil {
		t.Fatalf("初始化 TODO 服务失败: %v", err)
	}
	todoSvc.SetAwardSink(NewGameAwardSink(gameSvc, zerolog.Nop()))
	return &App{store: st, todo: todoSvc, game: gameSvc, log: zerolog.Nop()}, todoSvc, gameSvc
}

// 完成任务按优先级发灵石/修为，准时额外 +20%；同日反复完成不重复发。
func TestGameAwardSinkCreditsDoneByPriorityAndDueAt(t *testing.T) {
	a, todoSvc, _ := newGameAwardTestApp(t)
	now := time.Now().Unix()

	low, err := todoSvc.AddWithPriority("低优先级", 0, 1, now+3600)
	if err != nil {
		t.Fatalf("新增低优先级任务失败: %v", err)
	}
	mid, err := todoSvc.AddWithPriority("中优先级", 0, 2, now-3600)
	if err != nil {
		t.Fatalf("新增中优先级任务失败: %v", err)
	}
	high, err := todoSvc.AddWithPriority("高优先级", 0, 3, 0)
	if err != nil {
		t.Fatalf("新增高优先级任务失败: %v", err)
	}

	for _, task := range []todo.Task{low, mid, high} {
		if err := todoSvc.ToggleDone(task.ID); err != nil {
			t.Fatalf("完成任务 %d 失败: %v", task.ID, err)
		}
	}

	p, err := a.GameProfile()
	if err != nil {
		t.Fatalf("读取档案失败: %v", err)
	}
	// 10×1.2 + 25 + 60 = 97 灵石；5 + 15 + 40 = 60 修为
	if p.Stone != game.StarterStone+97 || p.Cultivation != 60 {
		t.Fatalf("完成奖励计算错误: %+v", p)
	}

	// 同日撤销再完成不应重发
	if err := todoSvc.ToggleDone(high.ID); err != nil {
		t.Fatalf("撤销完成失败: %v", err)
	}
	if err := todoSvc.ToggleDone(high.ID); err != nil {
		t.Fatalf("再次完成失败: %v", err)
	}
	p2, err := a.GameProfile()
	if err != nil {
		t.Fatalf("再次读取档案失败: %v", err)
	}
	if p2.Stone != p.Stone || p2.Cultivation != p.Cultivation {
		t.Fatalf("同日重复完成不应重发: before=%+v after=%+v", p, p2)
	}
}

// 专注按跨会话累计每满 24 小时 +1 灵石 +1 修为，按会话起始时刻去重。
func TestGameAwardSinkSettlesFocusByStartedAt(t *testing.T) {
	a, _, _ := newGameAwardTestApp(t)
	sink := NewGameAwardSink(a.game, zerolog.Nop())

	// 第一次 12 小时：不足一块，只累计不发
	if err := sink.OnFocusSettled(todo.Task{ID: 42, StartedAt: 1700000000, Priority: 2}, 12*60*60); err != nil {
		t.Fatalf("结算专注失败: %v", err)
	}
	p, err := a.GameProfile()
	if err != nil {
		t.Fatalf("读取档案失败: %v", err)
	}
	if p.Stone != game.StarterStone || p.Cultivation != 0 {
		t.Fatalf("未满一块不应发奖: %+v", p)
	}

	// 新会话再 12 小时：累计满一块，发 1 灵石 + 1 修为
	if err := sink.OnFocusSettled(todo.Task{ID: 42, StartedAt: 1700003600, Priority: 2}, 12*60*60); err != nil {
		t.Fatalf("结算专注失败: %v", err)
	}
	p, err = a.GameProfile()
	if err != nil {
		t.Fatalf("读取档案失败: %v", err)
	}
	if p.Stone != game.StarterStone+game.FocusStone || p.Cultivation != game.FocusCultivation {
		t.Fatalf("累计满 24 小时的专注奖励错误: %+v", p)
	}

	// 同一会话重复结算：不重复累计、不重发
	if err := sink.OnFocusSettled(todo.Task{ID: 42, StartedAt: 1700003600, Priority: 2}, 12*60*60); err != nil {
		t.Fatalf("重复结算失败: %v", err)
	}
	p2, err := a.GameProfile()
	if err != nil {
		t.Fatalf("再次读取档案失败: %v", err)
	}
	if p2 != p {
		t.Fatalf("同一会话重复结算不应重发: before=%+v after=%+v", p, p2)
	}

	// 再一个新会话满 24 小时：再发一块
	if err := sink.OnFocusSettled(todo.Task{ID: 42, StartedAt: 1700007200, Priority: 2}, 24*60*60); err != nil {
		t.Fatalf("新会话结算失败: %v", err)
	}
	p3, err := a.GameProfile()
	if err != nil {
		t.Fatalf("第三次读取档案失败: %v", err)
	}
	if p3.Stone != p.Stone+game.FocusStone || p3.Cultivation != p.Cultivation+game.FocusCultivation {
		t.Fatalf("新会话满一块奖励错误: %+v", p3)
	}
}

// 负向状态只中断连续完成，不改灵石/修为，也不往流水里写伪记录。
func TestGameAwardSinkBreaksStreakWithoutCurrencyChange(t *testing.T) {
	a, todoSvc, gameSvc := newGameAwardTestApp(t)
	gameSvc.SetStreakSource(func() (int, int) { return 5, 9 })

	task, err := todoSvc.Add("失败任务", 0)
	if err != nil {
		t.Fatalf("新增任务失败: %v", err)
	}
	if err := todoSvc.SetStatus(task.ID, todo.StatusFailed); err != nil {
		t.Fatalf("标记失败失败: %v", err)
	}

	p, err := a.GameProfile()
	if err != nil {
		t.Fatalf("读取档案失败: %v", err)
	}
	if p.Stone != game.StarterStone || p.Cultivation != 0 {
		t.Fatalf("负向状态不应改变余额: %+v", p)
	}
	if p.CurrentStreak != 0 || p.BestStreak != 9 {
		t.Fatalf("中断后当前连续完成应归零、最佳保留: %+v", p)
	}

	entries, err := a.GameLedger(100)
	if err != nil {
		t.Fatalf("读取流水失败: %v", err)
	}
	if len(entries) != 1 || entries[0].Reason != game.ReasonStarter {
		t.Fatalf("中断不应产生流水: %+v", entries)
	}
}

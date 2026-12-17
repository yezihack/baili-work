package countdown

import (
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func newTestService(t *testing.T, now time.Time) *Service {
	t.Helper()
	svc, err := New(filepath.Join(t.TempDir(), "countdown.db"))
	if err != nil {
		t.Fatalf("New service failed: %v", err)
	}
	svc.nowFn = func() time.Time { return now }
	t.Cleanup(func() { _ = svc.Close() })
	return svc
}

func TestServiceCRUDDashboardAndCalendar(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	now := time.Date(2026, 12, 17, 10, 0, 0, 0, loc)
	svc := newTestService(t, now)

	added, err := svc.Add(Input{
		Title:        "团队周会",
		Category:     CategorySchedule,
		CalendarType: CalendarSolar,
		AllDay:       false,
		TargetYear:   2026, TargetMonth: 12, TargetDay: 18,
		TimeOfDay:  "14:00",
		Recurrence: RecurrenceRule{Mode: RepeatCustom, Freq: FreqWeek, Interval: 1, Weekdays: []int{5}, EndType: EndCount, EndCount: 3},
		Reminders:  []Reminder{{Preset: "15m"}, {Preset: "at_start"}},
		Note:       "每周五同步",
	})
	if err != nil {
		t.Fatalf("Add failed: %v", err)
	}
	if added.ID <= 0 || added.State != StateUpcoming || added.DaysRemaining != 1 {
		t.Fatalf("unexpected added detail: %+v", added)
	}

	// 仪表盘应命中（1 天后）
	dash, err := svc.DashboardList()
	if err != nil || len(dash) != 1 || dash[0].ID != added.ID {
		t.Fatalf("DashboardList = (%+v, %v), want 1 item", dash, err)
	}

	// 月历投影应落 2026-12-18、2026-12-25、2027-01-01
	cal, err := svc.Occurrences("2026-12-01", "2027-01-10")
	if err != nil {
		t.Fatalf("Occurrences failed: %v", err)
	}
	if len(cal) != 3 || cal[0].Date != "2026-12-18" || cal[1].Date != "2026-12-25" || cal[2].Date != "2027-01-01" {
		t.Fatalf("unexpected calendar occurrences: %+v", cal)
	}

	// 归档后退出默认列表与仪表盘
	if err := svc.Archive(added.ID); err != nil {
		t.Fatalf("Archive failed: %v", err)
	}
	active, _ := svc.List(false)
	all, _ := svc.List(true)
	dashAfter, _ := svc.DashboardList()
	if len(active) != 0 || len(all) != 1 || all[0].State != StateArchived || len(dashAfter) != 0 {
		t.Fatalf("archive state mismatch: active=%d all=%d dash=%d", len(active), len(all), len(dashAfter))
	}

	// 恢复 + 检索 + 置顶 + 删除
	if err := svc.Unarchive(added.ID); err != nil {
		t.Fatalf("Unarchive failed: %v", err)
	}
	if err := svc.SetPinned(added.ID, true); err != nil {
		t.Fatalf("SetPinned failed: %v", err)
	}
	hits, err := svc.Search("周会", 5)
	if err != nil || len(hits) != 1 || !hits[0].Pinned {
		t.Fatalf("Search = (%+v, %v), want 1 pinned hit", hits, err)
	}
	if err := svc.Delete(added.ID); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	remaining, _ := svc.List(true)
	if len(remaining) != 0 {
		t.Fatalf("expected 0 items after delete, got %d", len(remaining))
	}
}

func TestClaimDueRemindersExactlyOnceAndRestartSafe(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	dbPath := filepath.Join(t.TempDir(), "remind.db")
	now := time.Date(2026, 12, 17, 11, 30, 0, 0, loc)

	svc, err := New(dbPath)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	svc.nowFn = func() time.Time { return now }

	// 全天生日（09:00 基准）：11:30 开机仍应补发一次，且绝不重发
	created, err := svc.Add(Input{
		Title:        "全天生日",
		Category:     CategoryBirthday,
		CalendarType: CalendarSolar,
		AllDay:       true,
		TargetYear:   2026, TargetMonth: 12, TargetDay: 17,
		Reminders: []Reminder{{Preset: "at_start"}},
	})
	if err != nil {
		t.Fatalf("Add failed: %v", err)
	}

	// 并发 10 协程抢占：合计必须恰好认领 1 次
	var totalFired atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			due, err := svc.ClaimDueReminders(now)
			if err != nil {
				t.Errorf("ClaimDueReminders err: %v", err)
				return
			}
			totalFired.Add(int64(len(due)))
		}()
	}
	wg.Wait()
	if got := totalFired.Load(); got != 1 {
		t.Fatalf("concurrent ClaimDueReminders total = %d, want 1", got)
	}

	// 模拟应用重启：关闭并重新打开同一 DB，同一天再次检查绝不重弹
	_ = svc.Close()
	svc2, err := New(dbPath)
	if err != nil {
		t.Fatalf("reopen failed: %v", err)
	}
	defer svc2.Close()
	svc2.nowFn = func() time.Time { return now }

	dueAgain, err := svc2.ClaimDueReminders(now.Add(5 * time.Minute))
	if err != nil || len(dueAgain) != 0 {
		t.Fatalf("after restart expected 0 duplicate reminders, got %+v (err=%v)", dueAgain, err)
	}

	// 编辑时间后（改为 12:00 具体时刻、提前 30 分钟 -> 11:30 触发）：新发生点可正常触发
	if _, err := svc2.Update(created.ID, Input{
		Title:        "改期日程",
		Category:     CategorySchedule,
		CalendarType: CalendarSolar,
		AllDay:       false,
		TargetYear:   2026, TargetMonth: 12, TargetDay: 17,
		TimeOfDay: "12:00",
		Reminders: []Reminder{{Preset: "30m"}},
	}); err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	dueEdited, err := svc2.ClaimDueReminders(now)
	if err != nil || len(dueEdited) != 1 || dueEdited[0].OffsetSec != 1800 {
		t.Fatalf("after reschedule expected 1 reminder (30m), got %+v (err=%v)", dueEdited, err)
	}
}

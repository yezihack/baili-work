package app

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rs/zerolog"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/yezihack/baili-work/internal/config"
	"github.com/yezihack/baili-work/internal/countdown"
	"github.com/yezihack/baili-work/internal/modules"
	"github.com/yezihack/baili-work/internal/store"
)

func TestCountdownBindingsEventsAndSearch(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "cd.db"), store.DefaultKeyProvider)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()

	cdSvc, err := countdown.NewWithDB(st.DB())
	if err != nil {
		t.Fatal(err)
	}

	var events []string
	origEmit := emitEvent
	emitEvent = func(_ context.Context, name string, _ ...interface{}) {
		events = append(events, name)
	}
	t.Cleanup(func() { emitEvent = origEmit })

	a := &App{
		ctx:       context.Background(),
		cfg:       config.Default(),
		log:       zerolog.Nop(),
		store:     st,
		countdown: cdSvc,
		modules:   modules.Default(),
	}

	added, err := a.CountdownAdd(countdown.Input{
		Title:        "妈妈生日",
		Category:     countdown.CategoryBirthday,
		CalendarType: countdown.CalendarLunar,
		AllDay:       true,
		TargetYear:   1975, TargetMonth: 8, TargetDay: 15,
		Recurrence: countdown.RecurrenceRule{Mode: countdown.RepeatYearly, EndType: countdown.EndNever},
		Reminders:  []countdown.Reminder{{Preset: "1w"}, {Preset: "1d"}},
		Pinned:     true,
		Note:       "买蛋糕",
	})
	if err != nil {
		t.Fatalf("CountdownAdd failed: %v", err)
	}
	if len(events) != 1 || events[0] != "countdown:updated" {
		t.Fatalf("expected countdown:updated event, got %v", events)
	}

	// 全局搜索命中，关闭 Todo 模块后自动屏蔽
	hits := a.WorkbenchSearch("妈妈", 5)
	if len(hits.Hits) != 1 || hits.Hits[0].Kind != "countdown" || hits.Hits[0].ViewKey != "todo-countdown" {
		t.Fatalf("WorkbenchSearch unexpected hits: %+v", hits.Hits)
	}
	a.modules.Todo = false
	if hitsOff := a.WorkbenchSearch("妈妈", 5); len(hitsOff.Hits) != 0 {
		t.Fatalf("expected 0 hits when Todo module disabled, got %+v", hitsOff.Hits)
	}
	a.modules.Todo = true

	// 置顶项应进入仪表盘列表
	dash, err := a.CountdownDashboard()
	if err != nil || len(dash) != 1 || dash[0].ID != added.ID {
		t.Fatalf("CountdownDashboard = (%+v, %v)", dash, err)
	}

	// 归档与删除均广播 countdown:updated
	if err := a.CountdownArchive(added.ID); err != nil {
		t.Fatal(err)
	}
	if err := a.CountdownDelete(added.ID); err != nil {
		t.Fatal(err)
	}
	if len(events) != 3 {
		t.Fatalf("expected 3 countdown:updated events, got %v", events)
	}
}

func TestCheckCountdownRemindersLocalizedAndDeduped(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "remind.db"), store.DefaultKeyProvider)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()

	cdSvc, err := countdown.NewWithDB(st.DB())
	if err != nil {
		t.Fatal(err)
	}

	loc := time.FixedZone("CST", 8*3600)
	now := time.Date(2026, 12, 17, 10, 0, 0, 0, loc)

	if _, err := cdSvc.Add(countdown.Input{
		Title:        "发布日",
		Category:     countdown.CategoryCountdown,
		CalendarType: countdown.CalendarSolar,
		AllDay:       true,
		TargetYear:   2026, TargetMonth: 12, TargetDay: 17,
		Reminders: []countdown.Reminder{{Preset: "at_start"}},
	}); err != nil {
		t.Fatal(err)
	}

	var sent []wailsruntime.NotificationOptions
	var emitted []CountdownReminderEvent
	origNotif := sendDesktopNotification
	origEmit := emitEvent
	sendDesktopNotification = func(_ context.Context, opts wailsruntime.NotificationOptions) error {
		sent = append(sent, opts)
		return nil
	}
	emitEvent = func(_ context.Context, name string, data ...interface{}) {
		if name == "countdown:remind" && len(data) == 1 {
			if ev, ok := data[0].(CountdownReminderEvent); ok {
				emitted = append(emitted, ev)
			}
		}
	}
	t.Cleanup(func() {
		sendDesktopNotification = origNotif
		emitEvent = origEmit
	})

	a := &App{
		ctx:            context.Background(),
		cfg:            config.Default(),
		log:            zerolog.Nop(),
		countdown:      cdSvc,
		resolvedLocale: LocaleEn,
	}

	a.checkCountdownReminders(now)
	a.checkCountdownReminders(now.Add(time.Minute)) // 第二次不应重发

	if len(sent) != 1 || len(emitted) != 1 {
		t.Fatalf("expected exactly 1 notification & 1 event, got sent=%d emitted=%d", len(sent), len(emitted))
	}
	if sent[0].Title != "Countdown Reminder" || !strings.Contains(sent[0].Body, "Starting now") {
		t.Fatalf("unexpected EN reminder text: title=%q body=%q", sent[0].Title, sent[0].Body)
	}

	// 验证三语文案均不为空且含年龄/周年后缀
	sample := countdown.DueReminder{
		Title:       "Mom",
		Category:    countdown.CategoryBirthday,
		AllDay:      true,
		SolarDate:   "2026-12-18",
		CycleNumber: 55,
		OffsetSec:   86400,
	}
	for _, tc := range []struct {
		loc  string
		want string
	}{
		{LocaleZhCN, "满 55 岁"},
		{LocaleEn, "turns 55"},
		{LocaleJa, "55 歳"},
	} {
		title, body := formatCountdownReminderText(tc.loc, sample)
		if title == "" || !strings.Contains(body, tc.want) {
			t.Errorf("locale %s formatted (%q, %q), expected substring %q", tc.loc, title, body, tc.want)
		}
	}
}

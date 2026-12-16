package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rs/zerolog"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/yezihack/baili-work/internal/ainews"
	"github.com/yezihack/baili-work/internal/config"
	"github.com/yezihack/baili-work/internal/store"
)

func TestAINewsResetPollerBaselineAndTransitions(t *testing.T) {
	var stage atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, s-maxage=60")
		switch stage.Load() {
		case 0:
			// 首轮：已有历史事件 ev-old
			_, _ = w.Write([]byte(`{"schemaVersion":1,"count":1,"events":[{"id":"ev-old","type":"direct_reset","label":"全员重置","displayLabel":"额度重置","status":"confirmed","title":"旧重置事件","scope":"","createdAt":"2026-12-10T00:00:00Z","updatedAt":"2026-12-10T01:00:00Z","posts":[],"url":"https://aihot.news/codex-reset"}],"activities":[]}`))
		case 1:
			// 第二轮：新增一条 announced 事件 ev-new
			_, _ = w.Write([]byte(`{"schemaVersion":1,"count":2,"events":[{"id":"ev-new","type":"reset_credit","label":"发重置卡","displayLabel":"发重置卡","presentation":{"status":"announced","scopeKnown":true,"scopeLabel":"Pro 用户","kindExplicit":true,"timeInferred":false},"status":"announced","title":"Codex 即将发重置卡","scope":"Pro 用户","createdAt":"2026-12-16T00:00:00Z","updatedAt":"2026-12-16T00:00:00Z","posts":[],"url":"https://aihot.news/codex-reset"},{"id":"ev-old","type":"direct_reset","label":"全员重置","displayLabel":"额度重置","status":"confirmed","title":"旧重置事件","scope":"","createdAt":"2026-12-10T00:00:00Z","updatedAt":"2026-12-10T01:00:00Z","posts":[],"url":"https://aihot.news/codex-reset"}],"activities":[]}`))
		default:
			// 第三轮：ev-new 变为 confirmed
			_, _ = w.Write([]byte(`{"schemaVersion":1,"count":2,"events":[{"id":"ev-new","type":"reset_credit","label":"发重置卡","displayLabel":"发重置卡","presentation":{"status":"confirmed","scopeKnown":true,"scopeLabel":"Pro 用户","kindExplicit":true,"timeInferred":false},"status":"confirmed","title":"Codex 重置卡已发放","scope":"Pro 用户","createdAt":"2026-12-16T00:00:00Z","updatedAt":"2026-12-16T01:00:00Z","posts":[],"url":"https://aihot.news/codex-reset"},{"id":"ev-old","type":"direct_reset","label":"全员重置","displayLabel":"额度重置","status":"confirmed","title":"旧重置事件","scope":"","createdAt":"2026-12-10T00:00:00Z","updatedAt":"2026-12-10T01:00:00Z","posts":[],"url":"https://aihot.news/codex-reset"}],"activities":[]}`))
		}
	}))
	defer srv.Close()

	now := time.Date(2026, 12, 16, 8, 0, 0, 0, time.UTC)
	st, err := store.Open(filepath.Join(t.TempDir(), "notify.db"), store.DefaultKeyProvider)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()

	newsSvc, err := ainews.New(nil, ainews.WithBaseURL(srv.URL), ainews.WithClock(func() time.Time { return now }))
	if err != nil {
		t.Fatal(err)
	}

	var sent []wailsruntime.NotificationOptions
	origSend := sendDesktopNotification
	origEmit := emitEvent
	sendDesktopNotification = func(_ context.Context, opts wailsruntime.NotificationOptions) error {
		sent = append(sent, opts)
		return nil
	}
	emitEvent = func(_ context.Context, _ string, _ ...interface{}) {}
	t.Cleanup(func() {
		sendDesktopNotification = origSend
		emitEvent = origEmit
	})

	a := &App{
		ctx:    context.Background(),
		cfg:    config.Default(),
		log:    zerolog.Nop(),
		store:  st,
		aiNews: newsSvc,
	}

	// 首轮建立基线：不发通知
	if alerts := a.pollAINewsResetsOnce([]string{"codex"}); len(alerts) != 0 || len(sent) != 0 {
		t.Fatalf("首轮基线同步不应发通知: alerts=%+v sent=%+v", alerts, sent)
	}

	// 第二轮出现新事件：发 1 条通知
	stage.Store(1)
	now = now.Add(5 * time.Minute)
	alerts := a.pollAINewsResetsOnce([]string{"codex"})
	if len(alerts) != 1 || alerts[0].EventID != "ev-new" || len(sent) != 1 {
		t.Fatalf("新增事件应触发 1 条通知: alerts=%+v sent=%+v", alerts, sent)
	}

	// 无状态变化再次轮询：不重复发通知
	now = now.Add(5 * time.Minute)
	if alerts := a.pollAINewsResetsOnce([]string{"codex"}); len(alerts) != 0 || len(sent) != 1 {
		t.Fatalf("状态未变化不应重复通知: alerts=%+v sent=%+v", alerts, sent)
	}

	// 第三轮状态升格为 confirmed：再触发 1 条确认通知
	stage.Store(2)
	now = now.Add(5 * time.Minute)
	alerts = a.pollAINewsResetsOnce([]string{"codex"})
	if len(alerts) != 1 || alerts[0].Status != "confirmed" || len(sent) != 2 {
		t.Fatalf("状态升格 confirmed 应触发通知: alerts=%+v sent=%+v", alerts, sent)
	}
}

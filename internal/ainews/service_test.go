package ainews

import (
	"bytes"
	"compress/gzip"
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "ainews.db"))
	if err != nil {
		t.Fatalf("打开测试库失败: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func writeGzipJSON(w http.ResponseWriter, status int, payload string) {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	_, _ = gz.Write([]byte(payload))
	_ = gz.Close()
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Encoding", "gzip")
	w.WriteHeader(status)
	_, _ = w.Write(buf.Bytes())
}

func TestNodesStructure(t *testing.T) {
	nodes := Nodes()
	if len(nodes) != 1 {
		t.Fatalf("期望 1 个父分组，实际 %d", len(nodes))
	}
	g := nodes[0]
	if g.ID != GroupID || len(g.Children) != 4 {
		t.Fatalf("分组 ID=%q 子页面数=%d，期望 %q 与 4", g.ID, len(g.Children), GroupID)
	}
}

func TestListItemsGzipCacheAnd304(t *testing.T) {
	var calls atomic.Int32
	var lastIfNoneMatch atomic.Value

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			w.WriteHeader(http.StatusNotAcceptable)
			return
		}
		if r.Header.Get("User-Agent") != DefaultUserAgent {
			t.Errorf("User-Agent = %q, want %q", r.Header.Get("User-Agent"), DefaultUserAgent)
		}
		calls.Add(1)
		inm := r.Header.Get("If-None-Match")
		lastIfNoneMatch.Store(inm)

		w.Header().Set("Cache-Control", "public, max-age=60, s-maxage=120")
		w.Header().Set("ETag", `W/"v1-items-abc"`)
		if inm == `W/"v1-items-abc"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		writeGzipJSON(w, http.StatusOK, `{
			"schemaVersion": 1,
			"query": {"mode":"selected","category":null,"window":"7d","q":null,"by":"timeline","ordering":"timelineDesc"},
			"items": [{
				"id":"it1","title":"测试标题","originalTitle":"Test Title","summary":"摘要内容",
				"source":{"name":"AIHOT"},"links":{"aihot":"https://aihot.news/items/it1","original":"https://example.com/1"},
				"publishedAt":"2026-12-15T10:00:00Z","discoveredAt":"2026-12-15T10:05:00Z",
				"category":"ai-models","score":88,"selected":true,"reason":"值得关注"
			}],
			"page": {"count":1,"hasMore":true,"nextCursor":"cur-2"}
		}`)
	}))
	defer srv.Close()

	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	db := openTestDB(t)
	svc, err := New(db, WithBaseURL(srv.URL), WithClock(func() time.Time { return now }))
	if err != nil {
		t.Fatalf("New 失败: %v", err)
	}

	// 首次请求走网络并解压 gzip
	res1, err := svc.ListItems(context.Background(), ListItemsOptions{Mode: "selected", Window: "7d"})
	if err != nil {
		t.Fatalf("首次 ListItems 失败: %v", err)
	}
	if calls.Load() != 1 || res1.Cache.FromCache {
		t.Fatalf("首次请求应直连源站: calls=%d fromCache=%v", calls.Load(), res1.Cache.FromCache)
	}
	if len(res1.Items) != 1 || res1.Items[0].Score == nil || *res1.Items[0].Score != 88 || res1.Page.NextCursor != "cur-2" {
		t.Fatalf("解析结果不符合预期: %+v", res1)
	}

	// 未过期内再次请求命中缓存，不发 HTTP 请求
	now = now.Add(30 * time.Second)
	res2, err := svc.ListItems(context.Background(), ListItemsOptions{Mode: "selected", Window: "7d"})
	if err != nil {
		t.Fatalf("缓存 ListItems 失败: %v", err)
	}
	if calls.Load() != 1 || !res2.Cache.FromCache || res2.Cache.Stale {
		t.Fatalf("应直接命中未过期缓存: calls=%d cache=%+v", calls.Load(), res2.Cache)
	}

	// 超过 s-maxage 后携带 If-None-Match，收到 304 刷新缓存并保留正文
	now = now.Add(150 * time.Second)
	res3, err := svc.ListItems(context.Background(), ListItemsOptions{Mode: "selected", Window: "7d"})
	if err != nil {
		t.Fatalf("304 校验失败: %v", err)
	}
	if calls.Load() != 2 || lastIfNoneMatch.Load().(string) != `W/"v1-items-abc"` {
		t.Fatalf("应携带 ETag 重校验: calls=%d inm=%v", calls.Load(), lastIfNoneMatch.Load())
	}
	if len(res3.Items) != 1 || res3.Items[0].Title != "测试标题" {
		t.Fatalf("304 后正文丢失: %+v", res3)
	}

	// 重建 Service（模拟重启应用），应从 SQLite L2 缓存命中
	svc2, err := New(db, WithBaseURL(srv.URL), WithClock(func() time.Time { return now.Add(10 * time.Second) }))
	if err != nil {
		t.Fatalf("重建 Service 失败: %v", err)
	}
	res4, err := svc2.ListItems(context.Background(), ListItemsOptions{Mode: "selected", Window: "7d"})
	if err != nil {
		t.Fatalf("重启后 L2 缓存读取失败: %v", err)
	}
	if calls.Load() != 2 || !res4.Cache.FromCache {
		t.Fatalf("重启后应命中 SQLite 缓存: calls=%d cache=%+v", calls.Load(), res4.Cache)
	}
}

func TestRateLimitCooldownAndStaleFallback(t *testing.T) {
	var fail atomic.Bool
	var calls atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if fail.Load() {
			w.Header().Set("Retry-After", "45")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"status":429,"detail":"too many requests","retryAfter":45}`))
			return
		}
		w.Header().Set("Cache-Control", "public, s-maxage=60")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"schemaVersion":1,"count":1,"items":[{"rank":1,"id":"h1","storyPublicId":"s1","title":"热点1","source":{"name":"X"},"links":{"aihot":"https://aihot.news/items/h1","original":"https://x.com/1"},"sourceCount":3,"signalCount":9,"participantCount":12,"sourceNames":["X"],"latestAt":"2026-12-15T10:00:00Z"}]}`))
	}))
	defer srv.Close()

	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	svc, err := New(nil, WithBaseURL(srv.URL), WithClock(func() time.Time { return now }))
	if err != nil {
		t.Fatalf("New 失败: %v", err)
	}

	if _, err := svc.HotTopics(context.Background(), "zh", false); err != nil {
		t.Fatalf("首次 HotTopics 失败: %v", err)
	}

	// 过期后上游返回 429：应降级返回陈旧缓存并开启 45s 冷静期
	fail.Store(true)
	now = now.Add(2 * time.Minute)
	res, err := svc.HotTopics(context.Background(), "zh", false)
	if err != nil {
		t.Fatalf("有缓存时 429 应降级返回陈旧副本而非报错: %v", err)
	}
	if !res.Cache.Stale || res.Cache.Warning == "" || len(res.Items) != 1 {
		t.Fatalf("陈旧降级元信息不符: %+v", res.Cache)
	}

	// 冷静期内访问无缓存的新端点应直接被本地冷静期拦截，不发 HTTP
	prevCalls := calls.Load()
	if _, err := svc.ListDailies(context.Background(), 10, "zh", false); err == nil {
		t.Fatal("冷静期内无缓存端点应返回限流提示")
	}
	if calls.Load() != prevCalls {
		t.Fatalf("冷静期内不应再请求上游: before=%d after=%d", prevCalls, calls.Load())
	}
}

func TestEndpointsAndInputValidation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/stories/story-123":
			_, _ = w.Write([]byte(`{"schemaVersion":1,"story":{"publicId":"story-123","title":"事件标题","status":"active","sourceCount":2,"reportCount":3,"firstReportAt":"2026-12-14T00:00:00Z","latestAt":"2026-12-15T00:00:00Z","latest":"最新进展","digest":"综述文本","digestUpdatedAt":"2026-12-15T00:00:00Z","links":{"aihot":"https://aihot.news/story/story-123"},"reports":[],"storyline":[],"related":[]}}`))
		case "/api/v1/dailies/2026-12-15":
			_, _ = w.Write([]byte(`{"schemaVersion":1,"report":{"date":"2026-12-15","generatedAt":"2026-12-15T00:00:00Z","windowStart":"2026-12-14T00:00:00Z","windowEnd":"2026-12-15T00:00:00Z","links":{"aihot":"https://aihot.news/daily/2026-12-15"},"lead":{"title":"头条","leadParagraph":"导语"},"sections":[],"flashes":[],"highlights":[]}}`))
		case "/api/v1/weeklies":
			_, _ = w.Write([]byte(`{"schemaVersion":1,"count":1,"items":[{"week":"2026-W50","periodStart":"2026-12-07","periodEnd":"2026-12-13","generatedAt":"2026-12-14T00:00:00Z","headline":"周报标题","links":{"aihot":"https://aihot.news/weekly/2026-W50"}}]}`))
		case "/api/v1/monthlies/2026-11":
			_, _ = w.Write([]byte(`{"schemaVersion":1,"report":{"month":"2026-11","periodStart":"2026-11-01","periodEnd":"2026-11-30","generatedAt":"2026-12-01T00:00:00Z","windowStart":"2026-11-01T00:00:00Z","windowEnd":"2026-12-01T00:00:00Z","links":{"aihot":"https://aihot.news/monthly/2026-11"},"headline":"月报头条","overview":"概览","sections":[]}}`))
		case "/api/v1/antigravity-resets/recent":
			_, _ = w.Write([]byte(`{"schemaVersion":1,"timezone":"Asia/Shanghai","today":"2026-12-15","checkedAt":"2026-12-15T12:00:00+08:00","historyFrom":"2026-12-08T00:00:00+08:00","count":1,"events":[{"id":"ev1","type":"direct_reset","label":"全员重置","displayLabel":"额度重置","status":"confirmed","title":"重置完成","scope":"","createdAt":"2026-12-15T08:00:00+08:00","updatedAt":"2026-12-15T08:00:00+08:00","posts":[],"url":"https://aihot.news/antigravity-reset"}],"activities":[],"monitor":{"status":"healthy","heldWindowCount":0,"pendingCount":0,"reviewCount":0}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	svc, err := New(nil, WithBaseURL(srv.URL))
	if err != nil {
		t.Fatalf("New 失败: %v", err)
	}

	ctx := context.Background()
	if st, err := svc.GetStory(ctx, "story-123", "zh", false); err != nil || st.Story.Title != "事件标题" {
		t.Fatalf("GetStory 失败: %+v err=%v", st, err)
	}
	if dr, err := svc.GetDaily(ctx, "2026-12-15", "zh", false); err != nil || dr.Report.Lead == nil || dr.Report.Lead.Title != "头条" {
		t.Fatalf("GetDaily 失败: %+v err=%v", dr, err)
	}
	if wl, err := svc.ListPeriods(ctx, "weekly", 12, "zh", false); err != nil || len(wl.Items) != 1 || wl.Items[0].ID != "2026-W50" {
		t.Fatalf("ListPeriods weekly 失败: %+v err=%v", wl, err)
	}
	if mr, err := svc.GetPeriod(ctx, "monthly", "2026-11", "zh", false); err != nil || mr.Report.ID != "2026-11" {
		t.Fatalf("GetPeriod monthly 失败: %+v err=%v", mr, err)
	}
	if rs, err := svc.GetResets(ctx, "antigravity", true, false); err != nil || rs.Provider != "antigravity" || len(rs.Events) != 1 {
		t.Fatalf("GetResets 失败: %+v err=%v", rs, err)
	}

	// 参数校验防御
	if _, err := svc.ListItems(ctx, ListItemsOptions{Query: "a"}); err == nil {
		t.Fatal("1 字符搜索应被拒绝")
	}
	if _, err := svc.GetStory(ctx, "../etc/passwd", "zh", false); err == nil {
		t.Fatal("非法 publicId 应被拒绝")
	}
	if _, err := svc.GetDaily(ctx, "2026/12/15", "zh", false); err == nil {
		t.Fatal("非法日期格式应被拒绝")
	}
	if _, err := svc.GetPeriod(ctx, "weekly", "2026-12", "zh", false); err == nil {
		t.Fatal("非法周次格式应被拒绝")
	}
	if _, err := svc.GetResets(ctx, "unknown", true, false); err == nil {
		t.Fatal("未知重置目标应被拒绝")
	}
}

package ai

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yezihack/baili-work/internal/config"
)

const okChatBody = `{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"OK"}}]}`

// newStubServer 起一个假的 OpenAI 兼容端点，响应完全由调用方指定，并统计请求次数。
// 全部测试都不触网、不依赖真实密钥。
func newStubServer(t *testing.T, status int, headers map[string]string, body string) (string, *atomic.Int32) {
	t.Helper()
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		for k, v := range headers {
			w.Header().Set(k, v)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv.URL, &calls
}

func testEndpoint(name string, index int, baseURL, key, model string) Endpoint {
	return Endpoint{
		Name:  name,
		Index: index,
		Config: config.AI{
			Protocol:   config.ProtocolOpenAI,
			BaseURL:    baseURL,
			APIKey:     key,
			Model:      model,
			TimeoutSec: 5,
		},
	}
}

func testInfo() endpointInfo {
	return newEndpointInfo(config.AI{Protocol: config.ProtocolOpenAI, BaseURL: "https://x/v1", APIKey: "k", Model: "m"})
}

func chatOne(t *testing.T, r *Router) (string, string, error) {
	t.Helper()
	return r.ChatWithMeta(context.Background(), []Message{{Role: "user", Content: "hi"}})
}

// 回归：OpenRouter 的 X-RateLimit-Reset 是毫秒 epoch，必须按绝对时间解析，
// 且 free-models-per-day 属于账号级配额（同 Key 换模型无效）。
func TestParseRateLimitResetHeaderAndAccountWide(t *testing.T) {
	resetAt := time.Now().Add(2 * time.Hour).Truncate(time.Millisecond)
	he := &HTTPError{
		StatusCode: http.StatusTooManyRequests,
		Header:     http.Header{"X-RateLimit-Reset": []string{fmt.Sprint(resetAt.UnixMilli())}},
		Body:       `{"error":{"message":"Rate limit exceeded: free-models-per-day","code":429}}`,
	}
	rl := parseRateLimit(he, testInfo())
	if rl == nil {
		t.Fatal("429 应识别为限速错误")
	}
	if !rl.AccountWide {
		t.Fatal("free-models-per-day 应判定为账号级配额")
	}
	if d := rl.ResetAt.Sub(resetAt); d > time.Second || d < -time.Second {
		t.Fatalf("冷却截止时间应按毫秒 epoch 解析，期望 %v，实际 %v", resetAt, rl.ResetAt)
	}
	if !strings.Contains(rl.Reason, "账号级") {
		t.Fatalf("冷却原因应可读，实际: %q", rl.Reason)
	}
}

// 回归：有些代理会丢掉响应头，但错误体 error.metadata.headers 里仍带着限速信息。
// 用户实际遇到的 OpenRouter 报错正是这种形态（大整数不能被 float64 破坏）。
func TestParseRateLimitFallsBackToBodyMetadata(t *testing.T) {
	resetAt := time.Now().Add(3 * time.Hour).Truncate(time.Millisecond)
	body := fmt.Sprintf(`{"error":{"message":"Rate limit exceeded: free-models-per-day. Add 10 credits to unlock 1000 free model requests per day","code":429,"metadata":{"headers":{"X-RateLimit-Limit":"50","X-RateLimit-Remaining":"0","X-RateLimit-Reset":"%d"},"limit_source":"openrouter_free_tier_daily"}}}`, resetAt.UnixMilli())
	rl := parseRateLimit(&HTTPError{StatusCode: 429, Body: body}, testInfo())
	if rl == nil {
		t.Fatal("错误体含 code 429 应识别为限速")
	}
	if d := rl.ResetAt.Sub(resetAt); d > time.Second || d < -time.Second {
		t.Fatalf("应从 metadata.headers 还原重置时间，期望 %v，实际 %v", resetAt, rl.ResetAt)
	}
	if !rl.AccountWide {
		t.Fatal("limit_source=openrouter_free_tier_daily 应判定为账号级")
	}
}

// 覆盖 Retry-After、默认 5 分钟、以及已过期时间戳的兜底。
func TestParseRateLimitFallbacks(t *testing.T) {
	cases := []struct {
		name   string
		header http.Header
		body   string
		want   time.Duration
	}{
		{"Retry-After 秒数", http.Header{"Retry-After": []string{"120"}}, `{"error":{"message":"rate limit"}}`, 120 * time.Second},
		{"无任何提示", nil, `{"error":{"message":"rate limit"}}`, defaultCooldown},
		{
			"重置时间已过期",
			http.Header{"X-RateLimit-Reset": []string{fmt.Sprint(time.Now().Add(-time.Hour).UnixMilli())}},
			`{"error":{"message":"rate limit"}}`, defaultCooldown,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rl := parseRateLimit(&HTTPError{StatusCode: 429, Header: tc.header, Body: tc.body}, testInfo())
			if rl == nil {
				t.Fatal("应识别为限速错误")
			}
			got := time.Until(rl.ResetAt)
			if got < tc.want-2*time.Second || got > tc.want+2*time.Second {
				t.Fatalf("冷却时长不符，期望约 %v，实际 %v", tc.want, got)
			}
		})
	}
}

// 回归：非限速错误必须原样返回，不能被误判成「换个模型重试」而掩盖配置问题。
func TestClassifyErrorKeepsOrdinaryFailures(t *testing.T) {
	err := classifyError(&HTTPError{StatusCode: 500, Body: "upstream exploded"}, testInfo())
	if err == nil || !strings.Contains(err.Error(), "HTTP 500") {
		t.Fatalf("普通错误应保持原文案，实际: %v", err)
	}
	var rl *RateLimitError
	if errors.As(err, &rl) {
		t.Fatal("500 不应被识别为限速错误")
	}
}

func TestRouterFailsOverAndSkipsCooldownOnNextCall(t *testing.T) {
	resetMs := time.Now().Add(time.Hour).UnixMilli()
	limitedURL, limitedCalls := newStubServer(t, 429,
		map[string]string{"X-RateLimit-Reset": fmt.Sprint(resetMs)},
		`{"error":{"message":"Provider rate limit","code":429}}`)
	healthyURL, healthyCalls := newStubServer(t, 200, nil, okChatBody)

	r, err := NewRouter([]Endpoint{
		testEndpoint("一号", 0, limitedURL, "key-a", "model-a"),
		testEndpoint("二号", 1, healthyURL, "key-b", "model-b"),
	})
	if err != nil {
		t.Fatalf("构造轮询客户端失败: %v", err)
	}
	text, used, err := chatOne(t, r)
	if err != nil || text != "OK" {
		t.Fatalf("应在本次请求内自动切到二号，text=%q err=%v", text, err)
	}
	if used != "二号" {
		t.Fatalf("应返回实际使用的模型名，实际: %q", used)
	}
	if limitedCalls.Load() != 1 || healthyCalls.Load() != 1 {
		t.Fatalf("首个模型应只试一次，实际: limited=%d healthy=%d", limitedCalls.Load(), healthyCalls.Load())
	}
	st := r.Status()
	if len(st) != 2 || st[0].Available || st[0].CooldownUntil == "" {
		t.Fatalf("一号应被标注为冷却中，实际: %+v", st)
	}
	if !st[1].Available {
		t.Fatalf("二号应保持可用，实际: %+v", st[1])
	}

	// 第二次请求必须直接跳过已冷却的一号，不再重复撞墙。
	if _, _, err := chatOne(t, r); err != nil {
		t.Fatalf("第二次请求不应失败: %v", err)
	}
	if limitedCalls.Load() != 1 || healthyCalls.Load() != 2 {
		t.Fatalf("冷却项不应被再次请求，实际: limited=%d healthy=%d", limitedCalls.Load(), healthyCalls.Load())
	}
}

// 回归：账号级日限要冷却整个同 Key 分组，避免同账号下其它 :free 模型逐个撞墙。
func TestRouterAccountWideCooldownSkipsSameKey(t *testing.T) {
	resetMs := time.Now().Add(time.Hour).UnixMilli()
	limitedURL, limitedCalls := newStubServer(t, 429,
		map[string]string{
			"X-RateLimit-Limit":     "50",
			"X-RateLimit-Remaining": "0",
			"X-RateLimit-Reset":     fmt.Sprint(resetMs),
		},
		`{"error":{"message":"Rate limit exceeded: free-models-per-day","code":429,"metadata":{"limit_source":"openrouter_free_tier_daily"}}}`)
	healthyURL, healthyCalls := newStubServer(t, 200, nil, okChatBody)

	r, err := NewRouter([]Endpoint{
		testEndpoint("免费A", 0, limitedURL, "same-key", "a:free"),
		testEndpoint("免费B", 1, limitedURL, "same-key", "b:free"),
		testEndpoint("备用账号", 2, healthyURL, "other-key", "c:free"),
	})
	if err != nil {
		t.Fatalf("构造轮询客户端失败: %v", err)
	}
	_, used, err := chatOne(t, r)
	if err != nil || used != "备用账号" {
		t.Fatalf("应一次跳到不同账号的第三个候选，used=%q err=%v", used, err)
	}
	if limitedCalls.Load() != 1 {
		t.Fatalf("同分组的第二个模型不应再发请求，实际请求数: %d", limitedCalls.Load())
	}
	if healthyCalls.Load() != 1 {
		t.Fatalf("备用账号应被调用一次，实际: %d", healthyCalls.Load())
	}
}

func TestRouterNonRateLimitErrorDoesNotFailover(t *testing.T) {
	brokenURL, brokenCalls := newStubServer(t, 500, nil, `{"error":{"message":"boom"}}`)
	healthyURL, healthyCalls := newStubServer(t, 200, nil, okChatBody)
	r, err := NewRouter([]Endpoint{
		testEndpoint("坏", 0, brokenURL, "k1", "m1"),
		testEndpoint("好", 1, healthyURL, "k2", "m2"),
	})
	if err != nil {
		t.Fatalf("构造轮询客户端失败: %v", err)
	}
	if _, _, err := chatOne(t, r); err == nil || !strings.Contains(err.Error(), "HTTP 500") {
		t.Fatalf("500 应直接报错并保持原文案，实际: %v", err)
	}
	if healthyCalls.Load() != 0 || brokenCalls.Load() != 1 {
		t.Fatalf("非限速错误不应触发切换，broken=%d healthy=%d", brokenCalls.Load(), healthyCalls.Load())
	}
}

func TestRouterAllCooldownReturnsReadableError(t *testing.T) {
	resetMs := time.Now().Add(time.Hour).UnixMilli()
	urlA, _ := newStubServer(t, 429,
		map[string]string{"X-RateLimit-Reset": fmt.Sprint(resetMs)},
		`{"error":{"message":"rate limit","code":429}}`)
	urlB, _ := newStubServer(t, 429,
		map[string]string{"X-RateLimit-Reset": fmt.Sprint(resetMs)},
		`{"error":{"message":"rate limit","code":429}}`)
	r, err := NewRouter([]Endpoint{
		testEndpoint("A", 0, urlA, "k1", "m1"),
		testEndpoint("B", 1, urlB, "k2", "m2"),
	})
	if err != nil {
		t.Fatalf("构造轮询客户端失败: %v", err)
	}
	if _, _, err := chatOne(t, r); err == nil ||
		!strings.Contains(err.Error(), "冷却") || !strings.Contains(err.Error(), "恢复") {
		t.Fatalf("全部模型限速时应给出可操作的错误，实际: %v", err)
	}
	r.Clear()
	for _, s := range r.Status() {
		if !s.Available {
			t.Fatalf("清除冷却后应全部恢复可用，实际: %+v", s)
		}
	}
}

// 冷却到期后应自动恢复，无需用户手动清除。
func TestRouterCooldownExpiresAutomatically(t *testing.T) {
	resetMs := time.Now().Add(time.Hour).UnixMilli()
	url, _ := newStubServer(t, 429,
		map[string]string{"X-RateLimit-Reset": fmt.Sprint(resetMs)},
		`{"error":{"message":"rate limit","code":429}}`)
	r, err := NewRouter([]Endpoint{testEndpoint("A", 0, url, "k", "m")})
	if err != nil {
		t.Fatalf("构造轮询客户端失败: %v", err)
	}
	if _, _, err := chatOne(t, r); err == nil {
		t.Fatal("全部模型限速时应返回错误")
	}
	fakeNow := time.Now()
	r.now = func() time.Time { return fakeNow }
	if r.Status()[0].Available {
		t.Fatal("冷却期内应标记为不可用")
	}
	fakeNow = fakeNow.Add(2 * time.Hour)
	if !r.Status()[0].Available {
		t.Fatal("超过重置时间后应自动恢复可用")
	}
}

// 回归：OpenRouter 会下架免费模型，此时返回 404 而非 429。
// 若不把这类错误当作候选级故障转移，列表里第一个失效模型会永久挡住
// 后面所有可用候选——用户明明在设置页看到「连接正常」却补全失败。
func TestRouterFailsOverWhenModelUnavailable(t *testing.T) {
	deadURL, deadCalls := newStubServer(t, http.StatusNotFound, nil,
		`{"error":{"message":"recursive/flint-v1.0:free is no longer available on OpenRouter: no provider serves this model anymore","code":404}}`)
	healthyURL, healthyCalls := newStubServer(t, 200, nil, okChatBody)

	r, err := NewRouter([]Endpoint{
		testEndpoint("已下线", 0, deadURL, "k1", "dead-model:free"),
		testEndpoint("可用", 1, healthyURL, "k2", "good-model"),
	})
	if err != nil {
		t.Fatalf("构造轮询客户端失败: %v", err)
	}
	text, used, err := chatOne(t, r)
	if err != nil || text != "OK" || used != "可用" {
		t.Fatalf("应在本次请求内切到可用候选，text=%q used=%q err=%v", text, used, err)
	}
	if deadCalls.Load() != 1 || healthyCalls.Load() != 1 {
		t.Fatalf("每个候选应各调用一次，dead=%d healthy=%d", deadCalls.Load(), healthyCalls.Load())
	}
	st := r.Status()
	if len(st) != 2 || st[0].Available || !strings.Contains(st[0].Reason, "下线") {
		t.Fatalf("已下线候选应被标注冷却原因，实际: %+v", st)
	}
	if !st[1].Available {
		t.Fatalf("可用候选不应被冷却，实际: %+v", st[1])
	}

	// 第二次请求直接跳过被冷却的失效模型，不再重复撞 404。
	if _, _, err := chatOne(t, r); err != nil {
		t.Fatalf("第二次请求不应失败: %v", err)
	}
	if deadCalls.Load() != 1 || healthyCalls.Load() != 2 {
		t.Fatalf("失效候选不应被再次请求，dead=%d healthy=%d", deadCalls.Load(), healthyCalls.Load())
	}
}

func TestClassifyErrorRecognizesModelUnavailable(t *testing.T) {
	err := classifyError(&HTTPError{
		StatusCode: http.StatusNotFound,
		Body:       `{"error":{"message":"x/y:free is no longer available on OpenRouter: no provider serves this model anymore","code":404}}`,
	}, testInfo())
	var mu *ModelUnavailableError
	if !errors.As(err, &mu) {
		t.Fatalf("模型下线的 404 应识别为候选级故障，实际: %v", err)
	}
	var rl *RateLimitError
	if errors.As(err, &rl) {
		t.Fatal("模型下线不应被误判为限速")
	}
	if d := time.Until(mu.ResetAt); d <= 0 || d > modelUnavailableCooldown {
		t.Fatalf("冷却时长应在 (0, %v] 内，实际 %v", modelUnavailableCooldown, d)
	}
}

// 设置页「测试连接」失败会冻结候选：冻结必须像限速一样被 pick 跳过，
// 且测试成功解冻后立即恢复使用。
func TestRouterFreezeAndUnfreeze(t *testing.T) {
	firstURL, firstCalls := newStubServer(t, 200, nil, okChatBody)
	secondURL, secondCalls := newStubServer(t, 200, nil, okChatBody)
	r, err := NewRouter([]Endpoint{
		testEndpoint("一号", 0, firstURL, "k1", "m1"),
		testEndpoint("二号", 1, secondURL, "k2", "m2"),
	})
	if err != nil {
		t.Fatalf("构造轮询客户端失败: %v", err)
	}

	if !r.Freeze(0, time.Now().Add(time.Hour), "测试连接失败") {
		t.Fatal("应找到下标 0 的候选")
	}
	_, used, err := chatOne(t, r)
	if err != nil || used != "二号" {
		t.Fatalf("应自动改用二号，used=%q err=%v", used, err)
	}
	if firstCalls.Load() != 0 || secondCalls.Load() != 1 {
		t.Fatalf("被冻结候选不应再被调用，first=%d second=%d", firstCalls.Load(), secondCalls.Load())
	}
	st := r.Status()
	if st[0].Available || !strings.Contains(st[0].Reason, "测试连接失败") {
		t.Fatalf("冻结状态应如实反映在设置页，实际: %+v", st[0])
	}

	r.Unfreeze(0)
	if !r.Status()[0].Available {
		t.Fatal("解冻后应恢复可用")
	}
	if _, used, err := chatOne(t, r); err != nil || used != "一号" {
		t.Fatalf("解冻后应重新使用一号，used=%q err=%v", used, err)
	}
}

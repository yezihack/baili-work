package investledger

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// 模拟东方财富偶发 EOF：前两次直接断开 TCP，第三次返回正常 JSON。
func TestGetRetriesTransientEOF(t *testing.T) {
	var attempts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if attempts.Add(1) < 3 {
			conn, _, err := w.(http.Hijacker).Hijack()
			if err == nil {
				_ = conn.Close()
			}
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"total":1}}`))
	}))
	defer server.Close()

	p := NewEastmoneyProvider(ProviderOptions{Client: &http.Client{Timeout: 3 * time.Second}})
	body, err := p.get(context.Background(), server.URL, nil)
	if err != nil {
		t.Fatalf("偶发 EOF 后应重试成功，实际失败: %v", err)
	}
	if got := attempts.Load(); got != 3 {
		t.Fatalf("期望重试到第三次成功，实际请求次数 %d", got)
	}
	if !strings.Contains(string(body), `"total":1`) {
		t.Fatalf("返回内容不正确: %s", body)
	}
}

// 服务端明确拒绝时不应重试，避免放大无效请求。
func TestGetDoesNotRetryClientError(t *testing.T) {
	var attempts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts.Add(1)
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer server.Close()

	p := NewEastmoneyProvider(ProviderOptions{Client: &http.Client{Timeout: 3 * time.Second}})
	if _, err := p.get(context.Background(), server.URL, nil); err == nil {
		t.Fatal("HTTP 400 应返回错误")
	}
	if got := attempts.Load(); got != 1 {
		t.Fatalf("HTTP 400 不应重试，实际请求次数 %d", got)
	}
}

// 持续断连时应停止在有限次数内，并保留原始错误上下文。
func TestGetStopsAfterMaxRetries(t *testing.T) {
	var attempts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts.Add(1)
		conn, _, err := w.(http.Hijacker).Hijack()
		if err == nil {
			_ = conn.Close()
		}
	}))
	defer server.Close()

	p := NewEastmoneyProvider(ProviderOptions{Client: &http.Client{Timeout: 3 * time.Second}})
	_, err := p.get(context.Background(), server.URL, nil)
	if err == nil || !strings.Contains(err.Error(), "请求行情数据失败") {
		t.Fatalf("应返回带上下文的错误，实际: %v", err)
	}
	if got := attempts.Load(); got != 3 {
		t.Fatalf("最多请求 3 次，实际 %d", got)
	}
}

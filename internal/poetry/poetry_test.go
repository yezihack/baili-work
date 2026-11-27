package poetry

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return &Client{
		endpoint: srv.URL + "/api/poems/random?lang=zh-Hans",
		http:     &http.Client{},
	}
}

func TestRandomSuccess(t *testing.T) {
	const body = `{"data":{"id":329806,"title":"感皇恩","content":["九日菊花迟，茱萸却早。","嫩蕊浓香自妍好。"],"author":{"id":4291,"name":"李纲"},"dynasty":{"id":8,"name":"宋"},"type":{"id":20,"name":"宋词"}},"lang":"zh-Hans"}`

	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("accept"); got != "application/json" {
			t.Errorf("accept = %q, want application/json", got)
		}
		if got := r.URL.Query().Get("lang"); got != "zh-Hans" {
			t.Errorf("lang = %q, want zh-Hans", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	})

	p, err := c.Random(context.Background())
	if err != nil {
		t.Fatalf("Random() error = %v", err)
	}
	if p.ID != 329806 || p.Title != "感皇恩" || p.Author != "李纲" || p.Dynasty != "宋" || p.Type != "宋词" {
		t.Fatalf("Random() = %+v, unexpected fields", p)
	}
	if len(p.Content) != 2 || p.Content[0] != "九日菊花迟，茱萸却早。" {
		t.Fatalf("Random() content = %#v", p.Content)
	}
}

func TestRandomSkipsBlankLines(t *testing.T) {
	const body = `{"data":{"title":"静夜思","content":["床前明月光，","  ","疑是地上霜。"],"author":{"name":"李白"},"dynasty":{"name":"唐"}}}`
	c := testClient(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(body))
	})

	p, err := c.Random(context.Background())
	if err != nil {
		t.Fatalf("Random() error = %v", err)
	}
	if len(p.Content) != 2 {
		t.Fatalf("content = %#v, want 2 non-blank lines", p.Content)
	}
}

func TestRandomFailures(t *testing.T) {
	tests := []struct {
		name string
		code int
		body string
	}{
		{name: "http status", code: http.StatusServiceUnavailable, body: `{}`},
		{name: "invalid json", code: http.StatusOK, body: `{not json`},
		{name: "empty poem", code: http.StatusOK, body: `{"data":{"title":"","content":[]}}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := testClient(t, func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.code)
				_, _ = w.Write([]byte(tt.body))
			})
			if _, err := c.Random(context.Background()); err == nil {
				t.Fatal("Random() error = nil, want failure")
			} else if strings.TrimSpace(err.Error()) == "" {
				t.Fatal("Random() returned empty error message")
			}
		})
	}
}

func TestRandomNilClient(t *testing.T) {
	var c *Client
	if _, err := c.Random(context.Background()); err == nil {
		t.Fatal("Random() error = nil, want failure")
	}
}

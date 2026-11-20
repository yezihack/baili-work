package favorites

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestFetchRepoMetaFrom(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/owner/name" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Header.Get("Accept") != "application/vnd.github+json" {
			t.Errorf("missing Accept header")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"full_name":"owner/name",
			"description":"A useful tool",
			"language":"Go",
			"stargazers_count":1234,
			"forks_count":56,
			"topics":["cli","tool"],
			"html_url":"https://github.com/owner/name"
		}`))
	}))
	defer srv.Close()

	meta, err := fetchRepoMetaFrom(context.Background(), srv.Client(), srv.URL, "owner/name")
	if err != nil {
		t.Fatalf("fetchRepoMetaFrom error = %v", err)
	}
	if meta.Description != "A useful tool" || meta.Language != "Go" {
		t.Errorf("meta = %+v", meta)
	}
	if meta.Stars != 1234 || meta.Forks != 56 || len(meta.Topics) != 2 {
		t.Errorf("meta = %+v", meta)
	}
	if meta.HTMLURL != "https://github.com/owner/name" {
		t.Errorf("html url = %q", meta.HTMLURL)
	}
}

func TestFetchRepoMetaFrom_Errors(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		headers map[string]string
		wantErr error
	}{
		{"not found", http.StatusNotFound, nil, ErrRepoNotFound},
		{"rate limited", http.StatusForbidden, map[string]string{"X-RateLimit-Remaining": "0"}, ErrRateLimited},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				for k, v := range tt.headers {
					w.Header().Set(k, v)
				}
				w.WriteHeader(tt.status)
			}))
			defer srv.Close()

			_, err := fetchRepoMetaFrom(context.Background(), srv.Client(), srv.URL, "owner/name")
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestFetchRepoMetaFrom_RejectsInvalidRepo(t *testing.T) {
	// 非法 repo 应在发请求前被拒绝，避免拼接任意 URL。
	_, err := fetchRepoMetaFrom(context.Background(), nil, "https://api.github.com", "owner/../../evil")
	if err == nil {
		t.Fatal("expected error for invalid repo")
	}
}

func TestFetchRepoMetaFrom_ContextCancel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_, err := fetchRepoMetaFrom(ctx, srv.Client(), srv.URL, "owner/name")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("error = %v, want DeadlineExceeded", err)
	}
}

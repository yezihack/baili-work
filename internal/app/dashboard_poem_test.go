package app

import (
	"context"
	"errors"
	"testing"

	"github.com/rs/zerolog"

	"github.com/yezihack/baili-work/internal/poetry"
)

type fakePoetrySource struct {
	poem poetry.Poem
	err  error
}

func (f fakePoetrySource) Random(_ context.Context) (poetry.Poem, error) {
	return f.poem, f.err
}

func TestGetDashboardPoemSuccess(t *testing.T) {
	a := &App{
		log: zerolog.Nop(),
		poetryClient: fakePoetrySource{poem: poetry.Poem{
			Title: "静夜思", Author: "李白", Dynasty: "唐", Type: "唐诗",
			Content: []string{"床前明月光，", "疑是地上霜。"},
		}},
	}

	got := a.GetDashboardPoem()
	if !got.Available {
		t.Fatalf("Available = false, message = %q", got.Message)
	}
	if got.Title != "静夜思" || got.Author != "李白" || got.Dynasty != "唐" || got.Type != "唐诗" {
		t.Fatalf("unexpected poem: %+v", got)
	}
	if len(got.Content) != 2 || got.FetchedAt == "" {
		t.Fatalf("unexpected content/fetchedAt: %+v", got)
	}
}

func TestGetDashboardPoemDegrades(t *testing.T) {
	tests := []struct {
		name string
		app  *App
	}{
		{name: "nil source", app: &App{log: zerolog.Nop()}},
		{name: "fetch failed", app: &App{log: zerolog.Nop(), poetryClient: fakePoetrySource{err: errors.New("网络不可用")}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.app.GetDashboardPoem()
			if got.Available {
				t.Fatal("Available = true, want false")
			}
			if got.Message == "" {
				t.Fatal("Message is empty, want a readable reason")
			}
			if got.Content == nil {
				t.Fatal("Content is nil, want empty slice for JSON rendering")
			}
		})
	}
}

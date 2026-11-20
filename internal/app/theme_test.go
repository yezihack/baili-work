package app

import "testing"

func TestNormalizeThemeMode(t *testing.T) {
	cases := map[string]string{
		"dark":   "dark",
		"light":  "light",
		"auto":   "auto",
		"system": "auto", // 旧值兼容迁移
		"":       "auto",
		"bogus":  "auto",
	}
	for in, want := range cases {
		if got := normalizeThemeMode(in); got != want {
			t.Errorf("normalizeThemeMode(%q) = %q, want %q", in, got, want)
		}
	}
}

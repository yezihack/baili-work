//go:build windows

package winui

import (
	"testing"

	"golang.org/x/sys/windows"
)

func TestParseUTF16MultiString(t *testing.T) {
	first, _ := windows.UTF16FromString("zh-CN")
	second, _ := windows.UTF16FromString("en-US")
	buf := append(append([]uint16{}, first...), second...)
	buf = append(buf, 0)

	got := parseUTF16MultiString(buf)
	if len(got) != 2 || got[0] != "zh-CN" || got[1] != "en-US" {
		t.Fatalf("parseUTF16MultiString() = %#v, want [zh-CN en-US]", got)
	}
}

func TestSystemLocaleTagsReturnsNonEmptyOnWindows(t *testing.T) {
	tags := SystemLocaleTags()
	if len(tags) == 0 || tags[0] == "" {
		t.Fatalf("SystemLocaleTags() returned empty on Windows: %#v", tags)
	}
}

package winui

import "testing"

func TestParseOSRelease(t *testing.T) {
	ubuntu := `
PRETTY_NAME="Ubuntu 24.04.2 LTS"
NAME="Ubuntu"
VERSION_ID="24.04"
`
	if got := parseOSRelease(ubuntu); got != "Ubuntu 24.04.2 LTS" {
		t.Fatalf("got %q, want %q", got, "Ubuntu 24.04.2 LTS")
	}

	fallback := `
# comment
NAME='Arch Linux'
VERSION_ID=rolling
`
	if got := parseOSRelease(fallback); got != "Arch Linux rolling" {
		t.Fatalf("got %q, want %q", got, "Arch Linux rolling")
	}

	if got := parseOSRelease(""); got != "" {
		t.Fatalf("got %q, want empty", got)
	}
}

func TestFormatDarwinVersion(t *testing.T) {
	if got := formatDarwinVersion("macOS\n", "15.3.1\n", "24D70\n"); got != "macOS 15.3.1 (24D70)" {
		t.Fatalf("got %q, want %q", got, "macOS 15.3.1 (24D70)")
	}
	if got := formatDarwinVersion("", "14.7", ""); got != "macOS 14.7" {
		t.Fatalf("got %q, want %q", got, "macOS 14.7")
	}
	if got := formatDarwinVersion("", "", ""); got != "" {
		t.Fatalf("got %q, want empty", got)
	}
}
